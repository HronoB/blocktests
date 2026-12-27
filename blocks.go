package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math/big"
	"math/rand/v2"
	"time"
)

type Transaction struct {
	sender   PublicKey
	receiver PublicKey
	sign     big.Int
	created  time.Time

	sum uint64
	fee uint64
}

func GetTrxHashV1(trx *Transaction) [32]byte {
	buffer := make([]byte, 0)

	buffer = append(buffer, trx.sender.Mod.Bytes()...)
	buffer = append(buffer, trx.sender.Ein.Bytes()...)
	buffer = append(buffer, trx.receiver.Mod.Bytes()...)
	buffer = append(buffer, trx.receiver.Ein.Bytes()...)

	buffer = append(buffer, trx.sign.Bytes()...)
	buffer = append(buffer, trx.created.String()...)
	binary.LittleEndian.AppendUint64(buffer, trx.sum)
	binary.LittleEndian.AppendUint64(buffer, trx.fee)

	return sha256.Sum256(buffer)
}

type InnerBlock struct {
	version string
	created time.Time

	difficulty uint
	body       []Transaction

	prev_hash [32]byte
}

func GetInnerBlockHashV1(block *InnerBlock) [32]byte {
	buffer := make([]byte, 0)
	buffer = append(buffer, []byte(block.version)...)
	buffer = append(buffer, []byte(block.created.String())...)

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

type ExtendedBlock struct {
	HashBlock

	accumulated big.Int
	previous    *ExtendedBlock
}

func CreateHashBlock(data []Transaction, prev *HashBlock) HashBlock {
	var result HashBlock
	var inner InnerBlock

	inner.version = "0.1"
	inner.created = time.Now()
	inner.difficulty = 20
	inner.body = data
	inner.prev_hash = prev.curr_hash

	result.InnerBlock = inner
	result.digest = GetInnerBlockHashV1(&inner)

	return result
}

func FindNonce(block *HashBlock, maxAttempts int, rand2 *rand.Rand) int {
	buffer := make([]byte, 0)
	buffer = append(buffer, make([]byte, 32)...)
	buffer = append(buffer, block.digest[:]...)

	bitset := big.NewInt(0)
	for range maxAttempts {
		for i := 32; i < 64; i += 8 {
			binary.LittleEndian.PutUint64(buffer[i:i+8], rand2.Uint64())
		}
		hsh := sha256.Sum256(buffer)
		bitset.SetBytes(hsh[:])

		var valid uint = 1
		for i := range block.difficulty {
			if bitset.Bit(int(i)) == 1 {
				valid = 0
				break
			}
		}
		if valid == 1 {
			block.nonce = [32]byte(buffer[32:])
			return 1
		}
	}
	return 0
}
