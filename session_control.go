package main

import (
	"fmt"
	"io"
	"math/big"
	"math/rand/v2"
	"net"
	"net/http"
	"sync"
	"time"
)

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

	blockStorage  map[[32]byte]ExtendedBlock
	currentBranch ExtendedBlock

	blocksIncoming     []HashBlock
	transactionsBuffer Queue[Transaction]
}

func (sess *Session) GetCurrentBranch() ExtendedBlock {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()
	return sess.currentBranch
}

func (sess *Session) Stop() {
	sess.globalMutex.Lock()
	sess.alive = 0
	sess.globalMutex.Unlock()
}

func (sess *Session) SuggestBlock(block *HashBlock) {
	sess.globalMutex.Lock()
	sess.blocksIncoming = append(sess.blocksIncoming, *block)
	sess.globalMutex.Unlock()
}

func NewSession(port int) *Session {
	var result Session
	result.myKey = GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().Nanosecond()), 12314)), 256)
	result.myself.Key = result.myKey.GetPublic()
	result.myself.Port = port
	result.myself.Ipaddress = net.ParseIP("127.0.0.1")

	result.mux = http.NewServeMux()
	result.confirmedHosts = make(map[string]Host, 0)
	result.addedHosts = make([]Host, 0)

	result.blockStorage = make(map[[32]byte]ExtendedBlock, 0)
	extGenesis := ExtendedBlock{
		HashBlock:   Genesis,
		accumulated: *big.NewInt(0),
		previous:    nil,
	}
	result.currentBranch = extGenesis
	result.blockStorage[extGenesis.curr_hash] = extGenesis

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

	go func() {
		http.ListenAndServe(fmt.Sprintf(":%d", sess.myself.Port), sess.mux)
	}()
}

func (sess *Session) AppendTransaction(trx *Transaction) {
	sess.globalMutex.Lock()
	sess.transactionsBuffer.Push(*trx)
	sess.globalMutex.Unlock()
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

func (sess *Session) Maintain() int {
	if len(sess.addedHosts) > 0 {
		sess.HandshakeHost(&sess.addedHosts[len(sess.addedHosts)-1])
		sess.globalMutex.Lock()
		sess.addedHosts = sess.addedHosts[:len(sess.addedHosts)-1]
		sess.globalMutex.Unlock()
		return 1
	}
	if len(sess.blocksIncoming) > 0 {

		sess.globalMutex.Lock()
		sess.blocksIncoming = sess.blocksIncoming[:len(sess.blocksIncoming)-1]
		sess.globalMutex.Unlock()
		return 1
	}
	return 0
}
