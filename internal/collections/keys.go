package collections

import (
	"math/big"
	"math/rand/v2"
)

var BIG_CONST = []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(3)}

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
	nDigest := big.NewInt(0).SetBytes(digest)
	nDigest.Mod(nDigest, &key.Mod)
	val := BigIntPower(sign, &key.Ein, &key.Mod)
	if nDigest.Cmp(val) == 0 {
		return 1
	}
	return 0
}

func BigIntPower(a, pw, md *big.Int) *big.Int {
	base := big.NewInt(0).Set(a)
	result := big.NewInt(1)
	power := big.NewInt(0).Set(pw)

	for power.Cmp(big.NewInt(0)) != 0 {
		if power.Bit(0) == 1 {
			result.Mul(result, base)
			result.Mod(result, md)
		}
		base.Mul(base, base)
		base.Mod(base, md)
		power.Rsh(power, 1)
	}
	return result
}

func TestPrime(val *big.Int, rand2 *rand.Rand) int {
	if val.Cmp(BIG_CONST[2]) == 0 || val.Cmp(BIG_CONST[3]) == 0 {
		return 1
	}
	if val.Bit(0) == 0 || val.Cmp(BIG_CONST[1]) == 0 {
		return 0
	}

	sb := big.NewInt(0).Sub(val, BIG_CONST[1])
	d := 0
	for i := range sb.BitLen() {
		if sb.Bit(i) == 1 {
			break
		}
		d++
	}
	odd := big.NewInt(0).Rsh(big.NewInt(0).Set(sb), uint(d))
	for range 50 {
		base := RandomBigInt(rand2, (val.BitLen()-1)/8+1)
		base.Mod(base, big.NewInt(0).Sub(val, BIG_CONST[3]))
		base.Add(base, big.NewInt(2))
		base = BigIntPower(base, odd, val)

		if base.Cmp(BIG_CONST[1]) == 0 || base.Cmp(sb) == 0 {
			continue
		}
		for i := range d + 1 {
			if i == d {
				return 0
			}
			if base.Cmp(BIG_CONST[1]) == 0 {
				return 0
			}
			if base.Cmp(sb) == 0 {
				break
			}
			base.Mul(base, base)
			base.Mod(base, val)
		}
	}
	return 1
}

func RandomBigInt(rand2 *rand.Rand, bytes int) *big.Int {
	buffer := make([]byte, bytes)

	for i := range bytes {
		buffer[i] = byte(rand2.IntN(256))
	}
	res := big.NewInt(0).SetBytes(buffer)

	return res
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
