// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
// Exact integer arithmetic helpers for FF1 (SP 800-38G Rev.1 Alg. 5-6).
//
// Every helper in this file is integer-only: no floating-point types or
// functions are used anywhere. All functions assume their callers have
// pre-validated parameters (radix in [2, 65536], non-negative exponents,
// numerals in [0, radix), values in range for fixed-width encodings, and a
// positive modulus) and therefore do not panic for valid internal contracts.

package ff1

import "math/big"

// minLenForDomain returns the smallest integer n >= 2 such that
// radix^n >= floor. It uses an exact integer loop with no floating point and
// cannot overflow: before each multiplication it checks whether multiplying
// would exceed floor, and clamps the accumulator to floor in that case.
//
// Callers pass floor > 0 and radix >= 2 (SP 800-38G domain floors are 100 and
// 1,000,000). For floor <= 1 the result is the clamp value 2.
func minLenForDomain(radix int, floor uint64) int {
	r := uint64(radix)
	// p tracks radix^n, clamped so p <= floor; it therefore never overflows.
	p := uint64(1)
	n := 0
	for p < floor {
		if p > floor/r {
			// p*r > floor: one more multiplication definitely reaches the
			// floor, and assigning floor avoids any uint64 overflow.
			p = floor
		} else {
			p *= r
		}
		n++
	}
	if n < 2 {
		n = 2
	}
	return n
}

// bBytes returns b = ceil(BITLEN(radix^v - 1) / 8), the number of bytes
// required to represent every value in [0, radix^v). This is the exact integer
// form of the 2016 formula ceil(ceil(v*log2(radix))/8) and is computed with
// big.Int, never with floating point.
//
// Callers pass radix >= 2 and v >= 1. The result is at least 1.
func bBytes(radix, v int) int {
	p := powRadix(radix, v)
	p.Sub(p, big.NewInt(1)) // BITLEN(radix^v - 1)
	return (p.BitLen() + 7) / 8
}

// dBytes returns d = 4*ceil(b/4) + 4, computed as 4*((b+3)/4) + 4.
//
// For every b >= 0 the result is a multiple of 4 and satisfies d >= b + 4.
// Callers pass b >= 1 (a byte length produced by bBytes).
func dBytes(b int) int {
	return 4*((b+3)/4) + 4
}

// powRadix returns a newly allocated big.Int holding radix^exp.
//
// Callers pass radix >= 2 and exp >= 0; exp 0 yields 1. Neither argument is a
// pointer, so no caller state is shared or mutated.
func powRadix(radix, exp int) *big.Int {
	return new(big.Int).Exp(big.NewInt(int64(radix)), big.NewInt(int64(exp)), nil)
}

// numRadix computes NUM_radix(x): the integer value of the most-significant-
// digit-first numeral slice x, i.e.
//
//	x[0]*radix^(len(x)-1) + x[1]*radix^(len(x)-2) + ... + x[len(x)-1].
//
// It returns a newly allocated big.Int. A nil or empty x yields 0. Every
// x[i] must be in [0, radix) (callers pre-validate); x is never mutated.
func numRadix(radix int, x []uint16) *big.Int {
	acc := new(big.Int)
	mul := big.NewInt(int64(radix))
	var digit big.Int
	for _, d := range x {
		acc.Mul(acc, mul)
		digit.SetUint64(uint64(d))
		acc.Add(acc, &digit)
	}
	return acc
}

// strRadix computes STR_radix^width(x): exactly width most-significant-digit-
// first numerals representing x, with leading zeros preserved. It returns a
// newly allocated slice of length width (length 0 when width is 0).
//
// x must satisfy 0 <= x < radix^width (callers pre-validate). x is copied
// before division and is never mutated.
func strRadix(radix, width int, x *big.Int) []uint16 {
	out := make([]uint16, width)
	if width == 0 {
		return out
	}
	work := new(big.Int).Set(x) // private copy so the caller's x is untouched
	div := big.NewInt(int64(radix))
	var rem big.Int
	for i := width - 1; i >= 0; i-- {
		work.QuoRem(work, div, &rem)
		out[i] = uint16(rem.Uint64())
	}
	return out
}

// fixedBytes returns a newly allocated, big-endian, fixed-width encoding of
// the non-negative integer x, left-padded with zero bytes to exactly width
// bytes. Leading zero bytes are always retained.
//
// x must satisfy 0 <= x < 2^(8*width) (callers pre-validate); x is never
// mutated.
func fixedBytes(x *big.Int, width int) []byte {
	out := make([]byte, width)
	return x.FillBytes(out)
}

// modAdd returns (x + y) mod mod as a newly allocated big.Int in [0, mod),
// using the Euclidean (always non-negative) remainder. x and y may be larger
// than mod. mod must be positive; none of x, y, or mod is mutated.
func modAdd(x, y, mod *big.Int) *big.Int {
	z := new(big.Int).Add(x, y)
	return z.Mod(z, mod)
}

// modSub returns (x - y) mod mod as a newly allocated big.Int in [0, mod),
// using the Euclidean (always non-negative) remainder, so x < y wraps around
// to a non-negative value. x and y may be larger than mod. mod must be
// positive; none of x, y, or mod is mutated.
func modSub(x, y, mod *big.Int) *big.Int {
	z := new(big.Int).Sub(x, y)
	return z.Mod(z, mod)
}
