package chain

import (
	"crypto/sha256"
	"encoding/binary"
	"time"
)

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

func (inner *InnerBlock) ToHashBlock() HashBlock {
	var result HashBlock

	result.InnerBlock = *inner
	result.Digest = GetInnerBlockHashV1(inner)

	return result
}
