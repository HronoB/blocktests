package chain

import (
	"blocktests/internal/collections"
	"math/big"
	"time"
)

var (
	Genesis = HashBlock{
		Version:    "0.0",
		Created:    time.Time{},
		Difficulty: 0,
		Body:       make([]Transaction, 0),
		PrevHash:   [32]byte{},
		Digest:     [32]byte{},
		Nonce:      [32]byte{},
		CurrHash:   [32]byte{},
	}
)

var (
	MaxTransactionsInBlock = 256
)

func GetCoinbase(blockNumber uint64, rec collections.PublicKey) Transaction {
	var result Transaction
	result.Sender = RewardCoinbase
	result.Receiver = rec
	result.Fee = 0
	result.Sum = 100_000 / (blockNumber + 2)
	return result
}

func GetFees(block InnerBlock, rec collections.PublicKey) Transaction {
	var result Transaction
	result.Sender = RewardFees
	result.Receiver = rec
	result.Fee = 0
	result.Sum = 0
	for i := range len(block.Body) {
		result.Sum += block.Body[i].Fee
	}
	return result
}

func BlockDifficulty(data [32]byte) uint {
	var result uint
	hsh := big.NewInt(0).SetBytes(data[:])
	for i := range hsh.BitLen() {
		if hsh.Bit(i) == 1 {
			break
		}
		result++
	}
	return result
}

type ExtendedBlock struct {
	HashBlock

	Status GlobalTransactionsState

	Accumulated big.Int
	BlockNumber uint64
	previous    *ExtendedBlock
}

func (self *ExtendedBlock) Previous() *ExtendedBlock {
	return self.previous
}
func (self *ExtendedBlock) SetPrevious(prev *ExtendedBlock) {
	self.previous = prev
}
