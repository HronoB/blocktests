package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math/big"
	"math/rand/v2"
	"slices"
	"time"
)

var (
	Genesis = HashBlock{
		version:    "0.0",
		created:    time.Time{},
		difficulty: 0,
		body:       nil,
		prev_hash:  [32]byte{},
		digest:     [32]byte{},
		nonce:      [32]byte{},
		curr_hash:  [32]byte{},
	}
	RewardCoinbase = PublicKey{
		Mod: big.NewInt(1),
		Ein: nil,
	}
	RewardFees = PublicKey{
		Mod: big.NewInt(2),
		Ein: nil,
	}
)

type Transaction struct {
	Sender   PublicKey
	Receiver PublicKey
	Sign     big.Int
	Created  time.Time

	Sum uint64
	Fee uint64
}

func (trx *Transaction) Equal(other Transaction) int {
	if trx.Created != other.Created || trx.Sum != other.Sum || trx.Fee != other.Fee {
		return 0
	}

	if trx.Sender.Equal(other.Sender) == 0 {
		return 0
	}
	if trx.Receiver.Equal(other.Receiver) == 0 {
		return 0
	}
	if trx.Sign.Cmp(&other.Sign) != 0 {
		return 0
	}
	return 1
}

func GetCoinbase(blockNumber uint64, rec PublicKey) Transaction {
	var result Transaction
	result.Sender = RewardCoinbase
	result.Receiver = rec
	result.Fee = 0
	result.Sum = 100_000 / (blockNumber + 100)
	return result
}
func GetFees(block InnerBlock, rec PublicKey) Transaction {
	var result Transaction
	result.Sender = RewardFees
	result.Receiver = rec
	result.Fee = 0
	result.Sum = 0
	for i := range len(block.body) {
		result.Sum += block.body[i].Fee
	}
	return result
}

func (trx *Transaction) RawHash() [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, trx.Sender.Mod.Bytes()...)
	buffer = append(buffer, trx.Sender.Ein.Bytes()...)
	buffer = append(buffer, trx.Receiver.Mod.Bytes()...)
	buffer = append(buffer, trx.Receiver.Ein.Bytes()...)

	buffer = append(buffer, trx.Sign.Bytes()...)
	buffer = append(buffer, trx.Created.String()...)

	binary.LittleEndian.AppendUint64(buffer, trx.Sum)
	binary.LittleEndian.AppendUint64(buffer, trx.Fee)

	return sha256.Sum256(buffer)
}

func GetTrxHashV1(trx *Transaction) [32]byte {
	buffer := make([]byte, 0)

	buffer = append(buffer, trx.Sender.Mod.Bytes()...)
	buffer = append(buffer, trx.Sender.Ein.Bytes()...)
	buffer = append(buffer, trx.Receiver.Mod.Bytes()...)
	buffer = append(buffer, trx.Receiver.Ein.Bytes()...)

	buffer = append(buffer, trx.Sign.Bytes()...)
	buffer = append(buffer, trx.Created.String()...)
	binary.LittleEndian.AppendUint64(buffer, trx.Sum)
	binary.LittleEndian.AppendUint64(buffer, trx.Fee)

	return sha256.Sum256(buffer)
}

type InnerBlock struct {
	version string
	created time.Time

	difficulty uint
	body       []Transaction
	fees       PublicKey

	prev_hash [32]byte
}

func GetInnerBlockHashV1(block *InnerBlock) [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, []byte(block.version)...)
	buffer = append(buffer, []byte(block.created.String())...)

	buffer = append(buffer, block.fees.Ein.Bytes()...)
	buffer = append(buffer, block.fees.Mod.Bytes()...)

	binary.LittleEndian.AppendUint32(buffer, uint32(block.difficulty))

	for i := 0; i < 32; i += 8 {
		buffer = append(buffer, byte(block.difficulty>>i))
	}
	buffer = append(buffer, block.prev_hash[:]...)

	var trxs [32]byte
	for i := range len(block.body) {
		hsh := GetTrxHashV1(&block.body[i])
		for j := range 32 {
			trxs[j] ^= hsh[i]
		}
	}

	buffer = append(buffer, trxs[:]...)

	result := sha256.Sum256(buffer)
	return result
}

type HashBlock struct {
	InnerBlock
	digest [32]byte

	nonce     [32]byte
	curr_hash [32]byte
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

func (block *HashBlock) IsGenesis() bool {
	if slices.Equal(block.curr_hash[:], Genesis.curr_hash[:]) {
		return true
	}
	return false
}

func (block *HashBlock) ValidateHash() bool {
	if block.IsGenesis() {
		return true
	}
	var nDigest = GetInnerBlockHashV1(&block.InnerBlock)
	var nHash = append(nDigest[:], block.nonce[:]...)
	if sha256.Sum256(nHash) != block.curr_hash {
		return false
	}
	if block.body == nil {
		return false
	}
	return true
}

type GlobalTransactionsState int

const (
	NotChecked GlobalTransactionsState = 0
	Valid      GlobalTransactionsState = 1
	Invalid    GlobalTransactionsState = 2
)

type ExtendedBlock struct {
	HashBlock

	status GlobalTransactionsState

	accumulated big.Int
	blockNumber uint64
	previous    *ExtendedBlock
}

func (inner *InnerBlock) ToHashBlock() HashBlock {
	var result HashBlock

	result.InnerBlock = *inner
	result.digest = GetInnerBlockHashV1(inner)

	return result
}

func FindNonce(block *HashBlock, maxAttempts int, rand2 *rand.Rand) int {
	buffer := make([]byte, 0)
	buffer = append(buffer, block.digest[:]...)
	buffer = append(buffer, make([]byte, 32)...)

	for range maxAttempts {
		for i := 32; i < 64; i += 8 {
			binary.LittleEndian.PutUint64(buffer[i:i+8], rand2.Uint64())
		}
		hsh := sha256.Sum256(buffer)

		if BlockDifficulty(hsh) >= block.difficulty {
			block.nonce = [32]byte(buffer[32:])
			return 1
		}
	}
	return 0
}
