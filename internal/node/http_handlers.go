package node

import (
	"blocktests/internal/chain"
	"blocktests/internal/collections"
	"encoding/json"
	"math/big"
	"net/http"
	"slices"
	"time"
)

func (sess *Session) HandshakeHandler(w http.ResponseWriter, r *http.Request) {

	var other Host
	err := json.NewDecoder(r.Body).Decode(&other)
	if err != nil {
		return
	}

	sess.ConfirmHost(&other)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&sess.myself)
}

func (sess *Session) TransactionHandler(w http.ResponseWriter, r *http.Request) {
	var req chain.Transaction

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return
	}

	sess.AppendTransaction(&req)

	w.WriteHeader(http.StatusCreated)
}

func (sess *Session) MinedBlockHandler(w http.ResponseWriter, r *http.Request) {
	var req chain.HashBlock

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		return
	}

	sess.SuggestBlock(&req)
	w.WriteHeader(http.StatusAccepted)
}

type JsonMainChainRequest struct {
	Anchor [32]byte
	Delta  int64
}

func (sess *Session) RequestMainChainHandler(w http.ResponseWriter, r *http.Request) {
	var req JsonMainChainRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		return
	}

	latesBranch := sess.GetCurrentBranch()

	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	blockPointer := latesBranch.CurrHash
	fullBranch := make([][32]byte, 0)
	for {
		fullBranch = append(fullBranch, blockPointer)
		if blockPointer == req.Anchor {
			break
		}
		if slices.Equal(blockPointer[:], chain.Genesis.CurrHash[:]) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		blockPointer = sess.blockStorage[sess.blockStorage[blockPointer].PrevHash].CurrHash
	}

	response := make([]chain.ExtendedBlock, 0)
	if req.Delta < 0 {
		extBlockPointer := *sess.blockStorage[blockPointer]
		if extBlockPointer.IsGenesis() {
			extBlockPointer = *sess.blockStorage[latesBranch.CurrHash]
		}
		for range -req.Delta + 1 {
			response = append(response, extBlockPointer)
			if extBlockPointer.IsGenesis() {
				break
			}
			extBlockPointer = *sess.blockStorage[extBlockPointer.PrevHash]
		}
		slices.Reverse(response)
	} else {
		slices.Reverse(fullBranch)
		fullBranch = fullBranch[:min(int64(len(fullBranch)), req.Delta+1)]
		for i := range len(fullBranch) {
			response = append(response, *sess.blockStorage[fullBranch[i]])
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (sess *Session) ShareOtherHostsHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(sess.GetConfirmedHostsList())
}

type JsonSystemInfo struct {
	ExpectedFee           int64
	MainBranchAccumulated big.Int
}

func (sess *Session) RequestSystemInfoHandler(w http.ResponseWriter, r *http.Request) {
	var result JsonSystemInfo
	result.ExpectedFee = 100
	currentBranch := sess.GetCurrentBranch()
	result.MainBranchAccumulated = currentBranch.Accumulated
	json.NewEncoder(w).Encode(&result)
}

type JsonWalletInfo struct {
	LastAccess time.Time
	Balance    uint64
}

func (sess *Session) RequestWalletInfoHandler(w http.ResponseWriter, r *http.Request) {

	var req collections.PublicKey
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return
	}

	sess.branchMutex.Lock()
	balance, ok := sess.currentBalances.Get(req)
	sess.branchMutex.Unlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var result JsonWalletInfo
	result.LastAccess = time.Time{}
	result.Balance = balance

	json.NewEncoder(w).Encode(result)
}
