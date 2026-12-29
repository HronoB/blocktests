package chain

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"slices"
)

type HashBlock struct {
	InnerBlock
	Digest   [32]byte
	Nonce    [32]byte
	CurrHash [32]byte
}

func (block *HashBlock) Compare(other *HashBlock) int {
	return block.Created.Compare(other.Created)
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
