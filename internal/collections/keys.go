package collections

import (
	"math/big"
	"math/rand/v2"
)

type PrivateKey struct {
	p1, p2 *big.Int
	n, eul *big.Int
	e, d   *big.Int
}
type PublicKey struct {
	Mod, Ein big.Int
}

func (key PublicKey) Equal(other PublicKey) int {
	if key.Mod.Cmp(&other.Mod) != 0 {
		return 0
	}
	if key.Ein.Cmp(&other.Ein) != 0 {
		return 0
	}
	return 1
}

func (key PublicKey) Hash() uint64 { //(late) todo: Probably extremely slow
	m1 := big.NewInt(0).SetUint64(^uint64(0))
	m2 := big.NewInt(0).SetUint64(^uint64(0))
	m1.And(m1, &key.Ein)
	m2.And(m2, &key.Mod)
	return m1.Uint64() ^ m2.Uint64()
}

func (key *PrivateKey) GetPublic() PublicKey {
	var result PublicKey
	result.Ein = *big.NewInt(0).Set(key.e)
	result.Mod = *big.NewInt(0).Set(key.n)
	return result
}

func (key *PrivateKey) Sign(digest *big.Int) *big.Int {
	nDigest := big.NewInt(0).Set(digest)
	nDigest.Mod(nDigest, key.n)
	return BigIntPower(nDigest, key.d, key.n)
}
func (key *PublicKey) Validate(digest []byte, sign *big.Int) int {
	if key.Mod.BitLen() == 0 || key.Mod.Cmp(sign) < 0 {
		return 0
	}
	nDigest := big.NewInt(0).SetBytes(digest)
	val := BigIntPower(sign, &key.Ein, &key.Mod)
	if nDigest.Cmp(val) != 0 {
		return 0
	}
	return 1
}

func GeneratePrivate(rand2 *rand.Rand, bytes int) PrivateKey {

	result := PrivateKey{}

	for true {
		result.p1 = RandomBigInt(rand2, bytes/2)
		if TestPrime(result.p1, rand2) == 1 {
			break
		}
	}
	for true {
		result.p2 = RandomBigInt(rand2, bytes/2)
		if TestPrime(result.p2, rand2) == 1 {
			break
		}
	}

	result.n = big.NewInt(0).Mul(result.p1, result.p2)
	result.eul = big.NewInt(0).Mul(
		big.NewInt(0).Sub(big.NewInt(0).Set(result.p1), big.NewInt(1)),
		big.NewInt(0).Sub(big.NewInt(0).Set(result.p2), big.NewInt(1)))

	for {
		chance := RandomBigInt(rand2, bytes)
		xx := big.NewInt(0)
		yy := big.NewInt(0)
		gd := big.NewInt(0).GCD(xx, yy, chance, result.eul)
		if gd.Cmp(big.NewInt(1)) != 0 {
			continue
		}
		result.e = chance
		result.d = xx
		result.d.Mod(result.d, result.eul)

		test := big.NewInt(0).Mul(result.e, result.d)
		test.Mod(test, result.eul)
		if test.Cmp(big.NewInt(1)) != 0 {
			panic("Bad reverse")
		}
		break
	}

	return result
}
