package node

import (
	"blocktests/internal/chain"
	"blocktests/internal/collections"
	"math/big"
	"time"
)

func (sess *Session) AbortPrepareTransactions() {
	if sess.currentlyMining == nil {
		return
	}
	for i := range len(sess.currentlyMining.Body) {
		sess.transactionsBuffer.PushBack(sess.currentlyMining.Body[i])
	}
	sess.currentlyMining = nil

}

func PreValidateTransaction(block *chain.InnerBlock, trx *chain.Transaction) bool {
	if trx.Created.After(block.Created) {
		return false
	}
	if trx.Created.Before(block.Created.Add(-chain.MaxTransactionTime)) {
		return false
	}
	transactionDigest := trx.Digest()
	if trx.Sender.Validate(transactionDigest.Bytes(), &trx.Sign) == 0 {
		return false
	}
	return true
}

func ValidateAndApplyTransaction(state *SystemBalances, dedup *SystemTransactions,
	trx *chain.Transaction) bool {

	balance, ok := state.Get(trx.Sender)
	if !ok {
		return false
	}
	if dedup.Find(trx) != nil {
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

func ValidateThenApplyBlock(state *SystemBalances, dedup *SystemTransactions,
	block *chain.ExtendedBlock) bool {
	tempDedup := collections.NewTreap[*chain.Transaction]()
	tempBalance := state.Next()

	if block.IsGenesis() {
		return true
	}
	if len(block.Body) < 2 {
		return false
	}
	feesB := chain.GetFees(block.InnerBlock, block.Body[len(block.Body)-2].Receiver)
	coinB := chain.GetCoinbase(block.BlockNumber-1, block.Body[len(block.Body)-1].Receiver)
	if block.Body[len(block.Body)-2].Equal(feesB) != 1 {
		return false
	}
	if block.Body[len(block.Body)-1].Equal(coinB) != 1 {
		return false
	}
	for i := range len(block.Body) - 2 {
		valid := ValidateAndApplyTransaction(&tempBalance, dedup, &block.Body[i])
		if tempDedup.Find(&block.Body[i]) != nil {
			return false
		}
		tempDedup.Insert(&block.Body[i])
		if !valid {
			return false
		}
	}
	balanceF, _ := tempBalance.Get(feesB.Receiver)
	tempBalance.Set(feesB.Receiver, balanceF+feesB.Sum)
	balanceC, _ := tempBalance.Get(coinB.Receiver)
	tempBalance.Set(coinB.Receiver, balanceC+coinB.Sum)

	tempBalance.Compress(nil)
	for _, elem := range tempDedup.ToSlice() {
		dedup.Insert(elem)
	}
	for !dedup.Empty() {
		oldest := *dedup.Begin()
		if oldest.Created.Before(block.Created.Add(-chain.MaxTransactionTime)) {
			dedup.Remove(oldest)
		} else {
			break
		}
	}

	return true
}

func (sess *Session) FindEligibleSet(block *chain.InnerBlock) []chain.Transaction {
	result := make([]chain.Transaction, 0)
	newBalance := sess.currentBalances.Next()
	var desiredFee uint64 = 100

	localMap := collections.NewTreap[*chain.Transaction]()
	for !sess.transactionsBuffer.Empty() {
		if len(result)+2 == chain.MaxTransactionsInBlock {
			break
		}
		candidate := sess.transactionsBuffer.PopBack()
		if !PreValidateTransaction(block, &candidate) {
			continue
		}
		if candidate.Fee < desiredFee {
			continue
		}
		if sess.transactionsApplied.Find(&candidate) != nil {
			continue
		}
		if localMap.Find(&candidate) != nil {
			continue
		}
		if !ValidateAndApplyTransaction(&newBalance, &sess.transactionsApplied, &candidate) {
			continue
		}
		result = append(result, candidate)
		localMap.Insert(&candidate)
	}

	return result
}

func (sess *Session) PrepareTransactions() {
	defer sess.branchMutex.Unlock()
	defer sess.globalMutex.Unlock()
	sess.branchMutex.Lock()
	sess.globalMutex.Lock()

	var result chain.InnerBlock

	result.Version = "0.1"
	result.Created = time.Now()
	result.Difficulty = 20
	result.PrevHash = sess.currentBranch.CurrHash

	result.Body = sess.FindEligibleSet(&result)

	result.Body = append(result.Body,
		chain.GetFees(result, sess.myself.Key))
	result.Body = append(result.Body,
		chain.GetCoinbase(sess.currentBranch.BlockNumber, sess.myself.Key))

	sess.currentlyMining = &result
}

func PreValidateBlock(block chain.HashBlock) bool {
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

func (sess *Session) ConsiderAsNewMain(block *chain.ExtendedBlock) {
	defer sess.branchMutex.Unlock()
	defer sess.globalMutex.Unlock()
	sess.branchMutex.Lock()
	sess.globalMutex.Lock()

	if block.Status == chain.Invalid {
		return
	}
	if block.Accumulated.Cmp(&sess.currentBranch.Accumulated) <= 0 {
		return
	}
	if block.PrevHash == sess.currentBranch.CurrHash {
		valid := ValidateThenApplyBlock(&sess.currentBalances, &sess.transactionsApplied, block)
		if valid {
			sess.currentBranch = *block
		}
		sess.AbortPrepareTransactions()
		return
	}
	blockPointer := block.CurrHash
	backwardsChain := make([][32]byte, 0)
	for {
		backwardsChain = append(backwardsChain, blockPointer)
		fullBlock := sess.blockStorage[blockPointer]
		if fullBlock.Status == chain.Invalid { // (late) todo: Should probably use epoches
			break
		}
		if fullBlock.IsGenesis() {
			break
		}
		blockPointer = fullBlock.PrevHash
	}
	if sess.blockStorage[backwardsChain[len(backwardsChain)-1]].Status == chain.Invalid {
		for i := range len(backwardsChain) {
			sess.blockStorage[backwardsChain[i]].Status = chain.Invalid
		}
		return
	}
	var balances SystemBalances
	balances = collections.NewPersistentMap[collections.PublicKey, uint64]()
	appliedAlready := collections.NewTreap[*chain.Transaction]()

	for i := len(backwardsChain) - 1; i >= 0; i-- {
		valid := ValidateThenApplyBlock(&balances, &appliedAlready,
			sess.blockStorage[backwardsChain[i]])
		if !valid {
			sess.blockStorage[backwardsChain[i]].Status = chain.Invalid
			return
		}
		sess.blockStorage[backwardsChain[i]].Status = chain.Valid
	}

	sess.currentBranch = *block
	sess.currentBalances = balances
	sess.transactionsApplied = appliedAlready
	sess.AbortPrepareTransactions()
}

func (sess *Session) AddPreValidatedBlock(block *chain.HashBlock) *chain.ExtendedBlock {

	var extBlock chain.ExtendedBlock
	extBlock.HashBlock = *block
	previous := sess.blockStorage[block.PrevHash]

	accumulatedDiff := big.NewInt(1)
	accumulatedDiff.Lsh(accumulatedDiff, chain.BlockDifficulty(block.CurrHash))
	accumulatedDiff = accumulatedDiff.Add(accumulatedDiff, &previous.Accumulated)
	extBlock.Accumulated = *accumulatedDiff
	extBlock.BlockNumber = previous.BlockNumber + 1
	extBlock.SetPrevious(sess.blockStorage[block.PrevHash])
	extBlock.Status = chain.NotChecked

	sess.blockStorage[extBlock.CurrHash] = &extBlock

	return &extBlock
}

func (sess *Session) ValidateBlock(block chain.HashBlock) *chain.ExtendedBlock {
	defer sess.globalMutex.Unlock()
	sess.globalMutex.Lock()

	if block.Difficulty < 20 { //todo: dynamic difficulty
		return nil
	}
	if chain.BlockDifficulty(block.CurrHash) < block.Difficulty {
		return nil
	}
	if !block.ValidateHash() {
		return nil
	}
	if !block.IsGenesis() && block.CurrHash == block.PrevHash {
		return nil
	}
	if _, exists := sess.blockStorage[block.PrevHash]; !exists {
		sess.blocksHanging = append(sess.blocksHanging, block)
		return nil
	}
	previous := sess.blockStorage[block.PrevHash]
	if previous.Created.After(block.Created) {
		return nil
	}
	if !PreValidateBlock(block) {
		return nil
	}

	extBlock := sess.AddPreValidatedBlock(&block)

	return extBlock
}
