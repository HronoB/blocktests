package chain

import (
	"blocktests/internal/collections"
	"crypto/sha256"
	"encoding/binary"
	"math/big"
	"time"
)

const (
	MaxTransactionTime = 2 * time.Minute
)

var (
	RewardCoinbase = collections.PublicKey{
		Mod: *big.NewInt(1),
		Ein: *big.NewInt(0),
	}
	RewardFees = collections.PublicKey{
		Mod: *big.NewInt(2),
		Ein: *big.NewInt(0),
	}
)

type Transaction struct {
	Sender   collections.PublicKey
	Receiver collections.PublicKey
	Sign     big.Int
	Created  time.Time

	Sum uint64
	Fee uint64
}

func (trx *Transaction) Compare(other *Transaction) int {
	byDate := trx.Created.Compare(other.Created)
	if byDate != 0 {
		return byDate
	}
	return trx.Sign.Cmp(&other.Sign)
}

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

func (trx *Transaction) RawHash(salt uint64) [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, trx.Sender.Mod.Bytes()...)
	buffer = append(buffer, trx.Sender.Ein.Bytes()...)
	buffer = append(buffer, trx.Receiver.Mod.Bytes()...)
	buffer = append(buffer, trx.Receiver.Ein.Bytes()...)

	buffer = binary.LittleEndian.AppendUint64(buffer, uint64(trx.Created.UnixNano()))

	buffer = binary.LittleEndian.AppendUint64(buffer, trx.Sum)
	buffer = binary.LittleEndian.AppendUint64(buffer, trx.Fee)

	buffer = binary.LittleEndian.AppendUint64(buffer, salt)

	return sha256.Sum256(buffer)
}

func (trx *Transaction) Digest() big.Int {
	rawHash := trx.RawHash(0)
	result := big.NewInt(0).SetBytes(rawHash[:])

	result.Mod(result, &trx.Sender.Mod)
	return *result
}

type GlobalTransactionsState int

const (
	NotChecked GlobalTransactionsState = 0
	Valid      GlobalTransactionsState = 1
	Invalid    GlobalTransactionsState = 2
)
