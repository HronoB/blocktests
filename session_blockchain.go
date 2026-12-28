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
	sess.transactionsBuffer.Push(*trx)
	sess.globalMutex.Unlock()
}

func (sess *Session) AbortPrepareTransactions() {
	return //todo
}

func PreValidateTransaction(trx *Transaction) bool {
	if trx.Created.After(time.Now()) {
		return false
	}
	if trx.Created.Before(time.Now().Add(-10 * time.Minute)) {
		return false
	}
	transactionDigest := trx.RawHash()
	if trx.Sender.Validate(transactionDigest[:], &trx.Sign) == 0 {
		return false
	}
	return true
}

func (sess *Session) PrepareTransactions() {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	var result InnerBlock

	result.version = "0.1"
	result.created = time.Now()
	result.difficulty = 20
	result.prev_hash = sess.currentBranch.curr_hash

	sess.currentlyMining = &result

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

	if BlockDifficulty(block.curr_hash) < 20 {
		return
	}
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
	extBlock.blockNumber = previous.blockNumber + 1
	extBlock.previous = sess.blockStorage[block.prev_hash]
	extBlock.status = NotChecked

	sess.blockStorage[extBlock.curr_hash] = &extBlock

	sess.ConsiderAsNewMain(extBlock)

}
