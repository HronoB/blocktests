package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"math/rand/v2"
	"net"
	"net/http"
	"sync"
	"time"
)

type SystemBalances = PersistentMap[PublicKey, uint64]
type Session struct {
	myself Host
	myKey  PrivateKey

	globalMutex sync.Mutex
	mux         *http.ServeMux

	alive     int
	logger    io.Writer
	logReader io.Reader

	addedHosts     []Host
	confirmedHosts map[string]Host

	blockStorage  map[[32]byte]*ExtendedBlock
	currentBranch ExtendedBlock

	blocksIncoming  Queue[HashBlock]
	currentlyMining *InnerBlock

	transactionsBuffer UnorderedQueue[Transaction]
	currentBalances    SystemBalances
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.alive = 0
	sess.globalMutex.Unlock()
}

func (sess *Session) SuggestBlock(block *HashBlock) {
	sess.globalMutex.Lock()
	sess.blocksIncoming.PushFront(*block)
	sess.globalMutex.Unlock()
}
func (sess *Session) SetDefaults() {

	sess.transactionsBuffer.hash = func(trx Transaction) int64 {
		return big.NewInt(0).And(&trx.Sign, big.NewInt(math.MaxInt64)).Int64()
	}

	sess.confirmedHosts = make(map[string]Host, 0)
	sess.addedHosts = make([]Host, 0)

	sess.blockStorage = make(map[[32]byte]*ExtendedBlock, 0)
}
func NewSession(port int) *Session {

	var result Session
	result.SetDefaults()

	result.myKey = GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().Nanosecond()), 12314)), 256)
	result.myself.Key = result.myKey.GetPublic()
	result.myself.Port = port
	result.myself.Ipaddress = net.ParseIP("127.0.0.1")

	result.mux = http.NewServeMux()

	extGenesis := ExtendedBlock{
		HashBlock:   Genesis,
		accumulated: *big.NewInt(0),
		previous:    nil,
	}
	result.currentBranch = extGenesis
	result.blockStorage[extGenesis.curr_hash] = &extGenesis

	result.alive = 1

	result.logReader, result.logger = io.Pipe()

	result.SetHandlers()

	return &result
}

func (sess *Session) SetHandlers() {
	sess.mux.HandleFunc("/handshake", sess.HandshakeHandler)

	sess.mux.HandleFunc("/inbound/transaction", sess.TransactionHandler)
	sess.mux.HandleFunc("/inbound/spreadblock", sess.MinedBlockHandler)

	sess.mux.HandleFunc("/info/mainchain", sess.RequestMainChainHandler)
	sess.mux.HandleFunc("/info/otherhosts", sess.ShareOtherHostsHandler)
	sess.mux.HandleFunc("/info/systeminfo", sess.RequestSystemInfoHandler)
	sess.mux.HandleFunc("/info/wallet", sess.RequestWalletInfoHandler)

	go func() {
		http.ListenAndServe(fmt.Sprintf(":%d", sess.myself.Port), sess.mux)
	}()
}

func (sess *Session) SuggestHost(addr net.IP, port int) {
	sess.globalMutex.Lock()
	sess.addedHosts = append(sess.addedHosts, Host{Ipaddress: addr, Port: port})
	sess.globalMutex.Unlock()
}

func (sess *Session) ConfirmHost(other *Host) {
	sess.globalMutex.Lock()
	sess.confirmedHosts[other.GetAddress()] = *other
	fmt.Fprintf(sess.logger, "DEBUG added host %s\n", other.GetAddress())
	sess.globalMutex.Unlock()

}

func (sess *Session) PropagateOwnBlock(ext *ExtendedBlock) {
	defer sess.globalMutex.Lock()
	sess.globalMutex.Unlock()

	wg := sync.WaitGroup{}
	handshakeMutex := sync.Mutex{}
	for _, host := range sess.confirmedHosts {
		wg.Go(func() {
			client := http.Client{Timeout: 200 * time.Millisecond}
			body, _ := json.Marshal(*ext)
			for range 3 {
				_, ok := client.Post(host.GetHttp("/"),
					"application/json", bytes.NewReader(body))
				if ok == nil {
					break
				}
				handshakeMutex.Lock()
				sess.HandshakeHost(&host)
				handshakeMutex.Unlock()
			}
		})
	}
	wg.Wait()
}

func (sess *Session) Maintain() int {
	sess.globalMutex.Lock()
	if len(sess.addedHosts) > 0 {
		toHandshake := &sess.addedHosts[len(sess.addedHosts)-1]
		sess.addedHosts = sess.addedHosts[:len(sess.addedHosts)-1]
		sess.globalMutex.Unlock()

		sess.HandshakeHost(toHandshake)
		return 1
	}
	if sess.blocksIncoming.Length() > 0 {
		toTest := sess.blocksIncoming.PopBack()
		sess.globalMutex.Unlock()

		sess.ValidateBlock(toTest)
		return 1
	}
	if sess.currentlyMining == nil && !sess.transactionsBuffer.Empty() &&
		sess.transactionsBuffer.que.Length() > 20 {
		sess.globalMutex.Unlock()

		sess.PrepareTransactions()

		return 1
	}
	sess.globalMutex.Unlock()
	return 0
}
