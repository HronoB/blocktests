package main

import (
	"math/big"
	"time"
)

func (sess *Session) GetCurrentBranch() ExtendedBlock {
	defer sess.branchMutex.Unlock()
	sess.branchMutex.Lock()
	return sess.currentBranch
}

func (sess *Session) AppendTransaction(trx *Transaction) {
	sess.globalMutex.Lock()
	sess.transactionsBuffer.PushFront(*trx)
	sess.globalMutex.Unlock()
}

func (sess *Session) AbortPrepareTransactions() {
	if sess.currentlyMining == nil {
		return
	}
	for i := range len(sess.currentlyMining.Body) {
		sess.transactionsBuffer.PushBack(sess.currentlyMining.Body[i])
	}
	sess.currentlyMining = nil

}

func PreValidateTransaction(block *InnerBlock, trx *Transaction) bool {
	if trx.Created.After(block.Created) {
		return false
	}
	if trx.Created.Before(block.Created.Add(-MaxTransactionTime)) {
		return false
	}
	transactionDigest := trx.RawHash()
	if trx.Sender.Validate(transactionDigest[:], &trx.Sign) == 0 {
		return false
	}
	return true
}

func ValidateAndApplyTransaction(state *SystemBalances, trx *Transaction) bool {
	balance, ok := state.Get(trx.Sender)
	if !ok {
		return false
	}
	if (trx.Sum+trx.Fee < trx.Sum) || (trx.Sum+trx.Fee < trx.Fee) {
		return false
	}
	if balance < trx.Sum+trx.Fee {
		return false
	}
	state.Set(trx.Sender, balance-(trx.Sum+trx.Fee))
	balanceReceiver, _ := state.Get(trx.Receiver)
	state.Set(trx.Receiver, balanceReceiver+trx.Sum)
	return true
}

func ValidateAndApplyBlock(state *SystemBalances, block *ExtendedBlock) bool {
	if block.IsGenesis() {
		return true
	}
	if len(block.Body) < 2 {
		return false
	}
	feesB := GetFees(block.InnerBlock, block.Body[len(block.Body)-2].Receiver)
	coinB := GetCoinbase(block.BlockNumber-1, block.Body[len(block.Body)-1].Receiver)
	if block.Body[len(block.Body)-2].Equal(feesB) != 1 {
		return false
	}
	if block.Body[len(block.Body)-1].Equal(coinB) != 1 {
		return false
	}
	for i := range len(block.Body) - 2 {
		valid := ValidateAndApplyTransaction(state, &block.Body[i])
		if !valid {
			return false
		}
	}
	balanceF, _ := state.Get(feesB.Receiver)
	state.Set(feesB.Receiver, balanceF+feesB.Sum)
	balanceC, _ := state.Get(coinB.Receiver)
	state.Set(coinB.Receiver, balanceC+coinB.Sum)

	return true
}

func (sess *Session) FindEligibleSet(block *InnerBlock) []Transaction {
	result := make([]Transaction, 0)
	newBalance := sess.currentBalances.Next()
	var desiredFee uint64 = 100

	for !sess.transactionsBuffer.Empty() {
		candidate := sess.transactionsBuffer.PopBack()
		if !PreValidateTransaction(block, &candidate) {
			continue
		}
		if candidate.Fee < desiredFee {
			continue
		}
		if !ValidateAndApplyTransaction(&newBalance, &candidate) {
			continue
		}
		result = append(result, candidate)
	}

	return result
}

func (sess *Session) PrepareTransactions() {
	defer sess.branchMutex.Unlock()
	defer sess.globalMutex.Unlock()
	sess.branchMutex.Lock()
	sess.globalMutex.Lock()

	var result InnerBlock

	result.Version = "0.1"
	result.Created = time.Now()
	result.Difficulty = 20
	result.PrevHash = sess.currentBranch.CurrHash

	result.Body = sess.FindEligibleSet(&result)

	result.Body = append(result.Body,
		GetFees(result, sess.myself.Key))
	result.Body = append(result.Body,
		GetCoinbase(sess.currentBranch.BlockNumber, sess.myself.Key))

	sess.currentlyMining = &result
}

func (sess *Session) ValidateTransactionsOnRandom(block HashBlock) bool {
	if len(block.Body) < 2 {
		return false
	}
	for i := range len(block.Body) - 2 {
		if !PreValidateTransaction(&block.InnerBlock, &block.Body[i]) {
			return false
		}
	}
	return true
}
func (sess *Session) ConsiderAsNewMain(block *ExtendedBlock) {
	defer sess.branchMutex.Unlock()
	defer sess.globalMutex.Unlock()
	sess.branchMutex.Lock()
	sess.globalMutex.Lock()

	if block.Status == Invalid {
		return
	}
	if block.Accumulated.Cmp(&sess.currentBranch.Accumulated) <= 0 {
		return
	}
	blockPointer := block.CurrHash
	chain := make([][32]byte, 0)
	for {
		chain = append(chain, blockPointer)
		fullBlock := sess.blockStorage[blockPointer]
		if fullBlock.Status == Invalid { // (late) todo: Should probably use epoches
			break
		}
		if fullBlock.IsGenesis() {
			break
		}
		blockPointer = fullBlock.PrevHash
	}
	if sess.blockStorage[chain[len(chain)-1]].Status == Invalid {
		for i := range len(chain) {
			sess.blockStorage[chain[i]].Status = Invalid
		}
		return
	}
	var balances SystemBalances
	balances = NewPersistentMap[PublicKey, uint64]()

	for i := len(chain) - 1; i >= 0; i-- {
		valid := ValidateAndApplyBlock(&balances, sess.blockStorage[chain[i]])
		if !valid {
			sess.blockStorage[chain[i]].Status = Invalid
			return
		}
		sess.blockStorage[chain[i]].Status = Valid
	}

	sess.currentBranch = *block
	sess.currentBalances = balances
	sess.AbortPrepareTransactions()
}

func (sess *Session) AddPreValidatedBlock(block *HashBlock) *ExtendedBlock {

	var extBlock ExtendedBlock
	extBlock.HashBlock = *block
	previous := sess.blockStorage[block.PrevHash]

	accumulatedDiff := big.NewInt(1)
	accumulatedDiff.Lsh(accumulatedDiff, BlockDifficulty(block.CurrHash))
	accumulatedDiff = accumulatedDiff.Add(accumulatedDiff, &previous.Accumulated)
	extBlock.Accumulated = *accumulatedDiff
	extBlock.BlockNumber = previous.BlockNumber + 1
	extBlock.previous = sess.blockStorage[block.PrevHash]
	extBlock.Status = NotChecked

	sess.blockStorage[extBlock.CurrHash] = &extBlock

	return &extBlock
}

func (sess *Session) ValidateBlock(block HashBlock) *ExtendedBlock {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	if BlockDifficulty(block.CurrHash) < 20 {
		return nil
	}
	if !block.ValidateHash() {
		return nil
	}
	if !block.IsGenesis() && block.CurrHash == block.PrevHash {
		return nil
	}
	if _, exists := sess.blockStorage[block.PrevHash]; !exists {
		return nil // (late) todo: check if missing parent
	}
	previous := sess.blockStorage[block.PrevHash]
	if previous.Created.After(block.Created) {
		return nil
	}
	if !sess.ValidateTransactionsOnRandom(block) {
		return nil
	}

	extBlock := sess.AddPreValidatedBlock(&block)

	return extBlock
}
