package main

import (
	"math/big"
	"time"
)

func (sess *Session) GetCurrentBranch() ExtendedBlock {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()
	return sess.currentBranch
}

func (sess *Session) AppendTransaction(trx *Transaction) {
	sess.globalMutex.Lock()
	sess.transactionsBuffer.PushFront(*trx)
	sess.globalMutex.Unlock()
}

func (sess *Session) AbortPrepareTransactions() {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	for i := range len(sess.currentlyMining.body) {
		sess.transactionsBuffer.PushBack(sess.currentlyMining.body[i])
	}
	sess.currentlyMining = nil

}

func PreValidateTransaction(block *InnerBlock, trx *Transaction) bool {
	if trx.Created.After(block.created) {
		return false
	}
	if trx.Created.Before(block.created.Add(-10 * time.Minute)) {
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
	if balance < trx.Sum+trx.Fee {
		return false
	}
	state.Set(trx.Sender, balance-(trx.Sum+trx.Fee))
	state.Set(trx.Sender, balance+trx.Sum)
	return true
}

func ValidateAndApplyBlock(state *SystemBalances, block *ExtendedBlock) bool {
	if len(block.body) <= 2 {
		return false
	}
	coinB := GetCoinbase(block.blockNumber, block.body[len(block.body)-2].Receiver)
	feesB := GetFees(block.InnerBlock, block.body[len(block.body)-1].Receiver)
	if block.body[len(block.body)-2].Equal(coinB) != 1 {
		return false
	}
	if block.body[len(block.body)-1].Equal(feesB) != 1 {
		return false
	}
	for i := range len(block.body) - 2 {
		valid := ValidateAndApplyTransaction(state, &block.body[i])
		if !valid {
			return false
		}
	}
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
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	var result InnerBlock

	result.version = "0.1"
	result.created = time.Now()
	result.difficulty = 20
	result.prev_hash = sess.currentBranch.curr_hash

	result.body = sess.FindEligibleSet(&result)
	if len(result.body) == 0 {
		return
	}

	result.body = append(result.body,
		GetFees(result, sess.myself.Key))
	result.body = append(result.body,
		GetCoinbase(sess.currentBranch.blockNumber, sess.myself.Key))

	sess.currentlyMining = &result
}

func (sess *Session) ValidateTransactionsOnRandom(block HashBlock) bool {
	for i := range len(block.body) {
		if !PreValidateTransaction(&block.InnerBlock, &block.body[i]) {
			return false
		}
	}
	return true
}
func (sess *Session) ConsiderAsNewMain(block *ExtendedBlock) {
	if block.status == Invalid {
		return
	}
	if block.accumulated.Cmp(&sess.currentBranch.accumulated) <= 0 {
		return
	}
	blockPointer := block.curr_hash
	chain := make([][32]byte, 0)
	for {
		chain = append(chain, blockPointer)
		fullBlock := sess.blockStorage[blockPointer]
		if fullBlock.status == Invalid { // (late) todo: Should probably use epoches
			break
		}
		if fullBlock.IsGenesis() {
			break
		}
		blockPointer = fullBlock.prev_hash
	}
	if sess.blockStorage[chain[len(chain)-1]].status == Invalid {
		for i := range len(chain) {
			sess.blockStorage[chain[i]].status = Invalid
		}
		return
	}
	var balances SystemBalances
	balances = NewPersistentMap[PublicKey, uint64]()

	for i := len(chain) - 2; i >= 0; i-- {
		valid := ValidateAndApplyBlock(&balances, sess.blockStorage[chain[i]])
		if !valid {
			sess.blockStorage[chain[i]].status = Invalid
			return
		}
		sess.blockStorage[chain[i]].status = Valid
	}

	sess.currentBranch = *block
	sess.currentBalances = balances
	sess.currentlyMining = nil
}

func (sess *Session) AddPreValidatedBlock(block *HashBlock) *ExtendedBlock {

	var extBlock ExtendedBlock
	extBlock.HashBlock = *block
	previous := sess.blockStorage[block.prev_hash]

	accumulatedDiff := big.NewInt(1)
	accumulatedDiff.Rsh(accumulatedDiff, BlockDifficulty(block.curr_hash))
	extBlock.accumulated = *accumulatedDiff
	extBlock.blockNumber = previous.blockNumber + 1
	extBlock.previous = sess.blockStorage[block.prev_hash]
	extBlock.status = NotChecked

	sess.blockStorage[extBlock.curr_hash] = &extBlock

	return &extBlock
}

func (sess *Session) ValidateBlock(block HashBlock) {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	if BlockDifficulty(block.curr_hash) < 20 {
		return
	}
	if !block.ValidateHash() {
		return
	}
	if _, exists := sess.blockStorage[block.prev_hash]; !exists {
		return // (late) todo: check if missing parent
	}
	previous := sess.blockStorage[block.prev_hash]
	if previous.created.After(block.created) {
		return
	}
	if !sess.ValidateTransactionsOnRandom(block) {
		return
	}

	extBlock := sess.AddPreValidatedBlock(&block)

	sess.ConsiderAsNewMain(extBlock)

}

func SendBlockTo(block HashBlock, host Host) {

}
