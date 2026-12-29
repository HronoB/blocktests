package node

import (
	"blocktests/internal/chain"
	"blocktests/internal/collections"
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
	"sync/atomic"
	"time"
)

type SystemBalances = collections.PersistentMap[collections.PublicKey, uint64]
type Session struct {
	myself Host
	myKey  collections.PrivateKey

	globalMutex      sync.Mutex
	mux              *http.ServeMux
	lightweightTasks sync.WaitGroup

	alive     atomic.Int32
	logger    io.Writer
	logReader io.Reader

	addedHosts     []Host
	confirmedHosts map[string]Host

	blockStorage map[[32]byte]*chain.ExtendedBlock

	blocksIncoming  collections.Queue[chain.HashBlock]
	currentlyMining *chain.InnerBlock

	transactionsBuffer collections.UnorderedQueue[chain.Transaction]

	branchMutex         sync.Mutex
	currentBranch       chain.ExtendedBlock
	currentBalances     SystemBalances
	transactionsApplied collections.PersistentMap[chain.ByteArray, *struct{}]
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.alive.Store(0)
	sess.globalMutex.Unlock()
}

func (sess *Session) GetConfirmedHostsList() []Host {
	sess.globalMutex.Lock()
	hosts := make([]Host, len(sess.confirmedHosts))
	counter := 0
	for _, v := range sess.confirmedHosts {
		hosts[counter] = v
		counter++
	}
	sess.globalMutex.Unlock()
	return hosts
}

func (sess *Session) SuggestBlock(block *chain.HashBlock) {
	sess.globalMutex.Lock()
	sess.blocksIncoming.PushFront(*block)
	sess.globalMutex.Unlock()
}
func (sess *Session) SetDefaults() {

	sess.transactionsBuffer = collections.NewUnorderedQueue(func(trx chain.Transaction) int64 {
		return big.NewInt(0).And(&trx.Sign, big.NewInt(math.MaxInt64)).Int64()
	})
	sess.blocksIncoming = collections.NewQueue[chain.HashBlock]()

	sess.confirmedHosts = make(map[string]Host)
	sess.addedHosts = make([]Host, 0)

	sess.blockStorage = make(map[[32]byte]*chain.ExtendedBlock, 0)
}
func NewSession(port int) *Session {

	var result Session
	result.SetDefaults()

	result.myKey = collections.GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano()))), 256)
	result.myself.Key = result.myKey.GetPublic()
	result.myself.Port = port
	result.myself.Ipaddress = net.ParseIP("127.0.0.1")

	result.mux = http.NewServeMux()

	extGenesis := chain.ExtendedBlock{
		HashBlock:   chain.Genesis,
		Accumulated: *big.NewInt(0),
	}

	result.currentBalances = collections.NewPersistentMap[collections.PublicKey, uint64]()
	result.currentBranch = extGenesis
	result.blockStorage[extGenesis.CurrHash] = &extGenesis

	result.alive.Store(1)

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
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()
	toAdd := Host{Ipaddress: addr, Port: port}
	if _, exists := sess.confirmedHosts[toAdd.GetAddress()]; exists {
		return
	}
	sess.addedHosts = append(sess.addedHosts, toAdd)
}

func (sess *Session) ConfirmHost(other *Host) {
	sess.globalMutex.Lock()
	sess.confirmedHosts[other.GetAddress()] = *other
	sess.globalMutex.Unlock()
}

func (sess *Session) PropagateOwnBlock(ext *chain.ExtendedBlock) {
	sess.globalMutex.Lock()

	wg := sync.WaitGroup{}
	handshakeMutex := sync.Mutex{}

	for _, host := range sess.confirmedHosts {
		wg.Go(func() {
			client := http.Client{Timeout: 200 * time.Millisecond}
			body, _ := json.Marshal(ext.HashBlock)
			for range 3 {

				_, err := client.Post(host.GetHttp("inbound/spreadblock"),
					"application/json", bytes.NewReader(body))
				if err == nil {
					break
				}

				handshakeMutex.Lock()
				sess.HandshakeHost(&host)
				handshakeMutex.Unlock()
			}
		})
	}

	sess.globalMutex.Unlock()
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
		_, alreadyAdded := sess.blockStorage[toTest.CurrHash]
		sess.globalMutex.Unlock()
		if !alreadyAdded {
			if candidateForMain := sess.ValidateBlock(toTest); candidateForMain != nil {
				sess.lightweightTasks.Go(func() {
					sess.ResendBlock(candidateForMain)
				})
				sess.ConsiderAsNewMain(candidateForMain)
			}
		}
		return 1
	}
	if sess.currentlyMining == nil {
		sess.globalMutex.Unlock()

		sess.PrepareTransactions()

		return 1
	}
	sess.globalMutex.Unlock()
	return 0
}
