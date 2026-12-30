package node

import (
	"blocktests/internal/chain"
	"blocktests/internal/collections"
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
type SystemTransactions = collections.Treap[*chain.Transaction]
type Session struct {
	myself Host
	myKey  collections.PrivateKey

	globalMutex      sync.Mutex
	mux              *http.ServeMux
	lightweightTasks sync.WaitGroup

	alive     atomic.Int32
	logger    *io.PipeWriter
	logReader *io.PipeReader

	addedHosts     []Host
	confirmedHosts map[string]Host

	blockStorage map[[32]byte]*chain.ExtendedBlock

	blocksHanging   []chain.HashBlock
	blocksIncoming  collections.Treap[*chain.HashBlock]
	currentlyMining *chain.InnerBlock

	transactionsBuffer collections.UnorderedQueue[chain.Transaction]

	branchMutex         sync.Mutex
	currentBranch       chain.ExtendedBlock
	currentBalances     SystemBalances
	transactionsApplied SystemTransactions
}

func (sess *Session) SetDefaults() {

	sess.transactionsBuffer = collections.NewUnorderedQueue(func(trx chain.Transaction) int64 {
		return big.NewInt(0).And(&trx.Sign, big.NewInt(math.MaxInt64)).Int64()
	})
	sess.blocksIncoming = collections.NewTreap[*chain.HashBlock]()

	sess.confirmedHosts = make(map[string]Host)
	sess.addedHosts = make([]Host, 0)

	sess.blockStorage = make(map[[32]byte]*chain.ExtendedBlock, 0)

	sess.currentBalances = collections.NewPersistentMap[collections.PublicKey, uint64]()
	sess.transactionsApplied = collections.NewTreap[*chain.Transaction]()
}
func NewSession(port int) *Session {

	var result Session
	result.SetDefaults()

	result.myKey = collections.GeneratePrivate(rand.New(rand.NewPCG(
		uint64(time.Now().UnixNano()), uint64(time.Now().UnixNano()))), 256/8)
	result.myself.Key = result.myKey.GetPublic()
	result.myself.Port = port
	result.myself.Ipaddress = net.ParseIP("127.0.0.1")

	result.mux = http.NewServeMux()

	extGenesis := chain.ExtendedBlock{
		HashBlock:   chain.Genesis,
		Accumulated: *big.NewInt(0),
	}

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
