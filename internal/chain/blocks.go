package chain

import (
	"blocktests/internal/collections"
	"crypto/sha256"
	"encoding/binary"
	"math/big"
	"math/rand/v2"
	"slices"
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
	RewardCoinbase = collections.PublicKey{
		Mod: *big.NewInt(1),
		Ein: *big.NewInt(0),
	}
	RewardFees = collections.PublicKey{
		Mod: *big.NewInt(2),
		Ein: *big.NewInt(0),
	}
)

const (
	MaxTransactionTime = 2 * time.Minute
)

type ByteArray [32]byte

func (self ByteArray) Hash() uint64 {
	var result uint64
	for i := range 4 {
		result ^= binary.LittleEndian.Uint64(self[i*8 : i*8+8])
	}
	return result
}
func (self ByteArray) Equal(other ByteArray) int {
	if self == other {
		return 1
	}
	return 0
}

type Transaction struct {
	Sender   collections.PublicKey
	Receiver collections.PublicKey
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

func (trx *Transaction) RawHash() [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, trx.Sender.Mod.Bytes()...)
	buffer = append(buffer, trx.Sender.Ein.Bytes()...)
	buffer = append(buffer, trx.Receiver.Mod.Bytes()...)
	buffer = append(buffer, trx.Receiver.Ein.Bytes()...)

	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(trx.Created.Unix()))

	buffer = binary.LittleEndian.AppendUint64(buffer, trx.Sum)
	buffer = binary.LittleEndian.AppendUint64(buffer, trx.Fee)

	return sha256.Sum256(buffer)
}

type InnerBlock struct {
	Version string
	Created time.Time

	Difficulty uint
	Body       []Transaction

	PrevHash [32]byte
}

func GetInnerBlockHashV1(block *InnerBlock) [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, []byte(block.Version)...)

	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(block.Created.Unix()))
	buffer = binary.LittleEndian.AppendUint32(buffer, uint32(block.Difficulty))

	for i := 0; i < 32; i += 8 {
		buffer = append(buffer, byte(block.Difficulty>>i))
	}
	buffer = append(buffer, block.PrevHash[:]...)

	var trxs [32]byte
	for i := range len(block.Body) {
		hsh := block.Body[i].RawHash()
		for j := range 32 {
			trxs[j] ^= hsh[j]
		}
	}

	buffer = append(buffer, trxs[:]...)

	result := sha256.Sum256(buffer)
	return result
}

type HashBlock struct {
	InnerBlock
	Digest   [32]byte
	Nonce    [32]byte
	CurrHash [32]byte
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
	if slices.Equal(block.CurrHash[:], Genesis.CurrHash[:]) {
		return true
	}
	return false
}

func (block *HashBlock) ValidateHash() bool {
	if block.IsGenesis() {
		return true
	}
	var nDigest = GetInnerBlockHashV1(&block.InnerBlock)
	var nHash = append(nDigest[:], block.Nonce[:]...)
	if sha256.Sum256(nHash) != block.CurrHash {
		return false
	}
	if block.Body == nil {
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

func (inner *InnerBlock) ToHashBlock() HashBlock {
	var result HashBlock

	result.InnerBlock = *inner
	result.Digest = GetInnerBlockHashV1(inner)

	return result
}

func FindNonce(block *HashBlock, maxAttempts int, rand2 *rand.Rand) int {
	buffer := make([]byte, 0)
	buffer = append(buffer, block.Digest[:]...)
	buffer = append(buffer, make([]byte, 32)...)

	for range maxAttempts {
		for i := 32; i < 64; i += 8 {
			binary.LittleEndian.PutUint64(buffer[i:i+8], rand2.Uint64())
		}
		hsh := sha256.Sum256(buffer)

		if BlockDifficulty(hsh) >= block.Difficulty {
			block.Nonce = [32]byte(buffer[32:])
			block.CurrHash = hsh
			return 1
		}
	}
	return 0
}
