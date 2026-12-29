package collections

import (
	"math/big"
	"math/rand/v2"
)

var BIG_CONST = []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(3)}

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
