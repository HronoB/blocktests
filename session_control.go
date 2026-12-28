package main

import (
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

func (sess *Session) AbortPrepareTransactions() {
	return //todo
}

func (sess *Session) PrepareTransactions() {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

}

func (sess *Session) ValidateTransactions(block HashBlock) bool {
	return true //todo
}
func (sess *Session) ConsiderAsNewMain(block ExtendedBlock) {
	//todo
}

func (sess *Session) ValidateBlock(block HashBlock) {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	if !block.ValidateHash() {
		return
	}
	if _, exists := sess.blockStorage[block.prev_hash]; !exists {
		return //todo: check if missing parent
	}
	previous := sess.blockStorage[block.prev_hash]
	if previous.created.After(block.created) {
		return
	}
	if !sess.ValidateTransactions(block) {
		return
	}

	var extBlock ExtendedBlock
	extBlock.HashBlock = block

	accumulatedDiff := big.NewInt(1)
	accumulatedDiff.Rsh(accumulatedDiff, BlockDifficulty(block.curr_hash))
	extBlock.accumulated = *accumulatedDiff
	extBlock.previous = sess.blockStorage[block.prev_hash]

	sess.blockStorage[extBlock.curr_hash] = &extBlock

	sess.ConsiderAsNewMain(extBlock)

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
	if sess.currentlyMining == nil && !sess.transactionsBuffer.Empty() {
		sess.globalMutex.Unlock()

		sess.PrepareTransactions()

		return 1
	}
	return 0
}
