// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
// FF1 core encryption and decryption over integer state
// (SP 800-38G Rev.1 Alg. 5-6; 2016 Alg. 7-8).
//
// A and B are kept as big.Int values instead of numeral strings between
// rounds. Because STR_radix^m(c) followed by NUM_radix is the identity on
// c in [0, radix^m), this is mathematically equivalent to the literal
// algorithm and avoids converting digits every round. Digits are produced
// only once, in the final step.

package ff1

import (
	"crypto/cipher"
	"math/big"
)

// encryptCore runs FF1.Encrypt (SP 800-38G Rev.1 Alg. 5) on validated input.
//
// The caller (cipher.go) must pre-validate: radix in [2, 65536]; n >= 2;
// n, t < 2^32; len(tweak) == t; len(x) == n; every x[k] in [0, radix).
// The core performs no user-input validation and does not panic for any input
// satisfying this contract.
//
// x and tweak are never mutated. The result is a fresh length-n slice of
// numerals that never aliases x. All state (including Q and S buffers) is
// local to the call and only forward AES is used, so concurrent calls sharing
// one cipher.Block (for example the block returned by aes.NewCipher) are safe.
func encryptCore(block cipher.Block, radix, n, t int, x []uint16, tweak []byte) []uint16 {
	u := n / 2
	v := n - u
	b := bBytes(radix, v)
	d := dBytes(b)
	s := newCallScratch(t, b, d)
	p := buildP(radix, u, n, t)

	a := numRadix(radix, x[:u])
	bval := numRadix(radix, x[u:])
	modU := powRadix(radix, u)
	modV := powRadix(radix, v)

	// Rounds i = 0..9. On even i the modulus is radix^u, on odd i radix^v;
	// Q encodes the current right half B before each round.
	for i := 0; i < 10; i++ {
		y := s.roundY(block, p, tweak, b, i, bval)
		var c *big.Int
		if i&1 == 0 {
			c = modAdd(a, y, modU)
		} else {
			c = modAdd(a, y, modV)
		}
		a, bval = bval, c
	}
	return append(strRadix(radix, u, a), strRadix(radix, v, bval)...)
}

// decryptCore runs FF1.Decrypt (SP 800-38G Rev.1 Alg. 6) on validated input.
//
// The contract is identical to encryptCore: the caller pre-validates radix,
// n, t, len(tweak) == t, len(x) == n, and every numeral. Neither x nor tweak
// is mutated and the returned slice is fresh. decrypted output of
// encryptCore is the original input for every valid input.
func decryptCore(block cipher.Block, radix, n, t int, x []uint16, tweak []byte) []uint16 {
	u := n / 2
	v := n - u
	b := bBytes(radix, v)
	d := dBytes(b)
	s := newCallScratch(t, b, d)
	p := buildP(radix, u, n, t)

	a := numRadix(radix, x[:u])
	bval := numRadix(radix, x[u:])
	modU := powRadix(radix, u)
	modV := powRadix(radix, v)

	// Rounds i = 9..0. Q encodes the current left half A before each round.
	for i := 9; i >= 0; i-- {
		y := s.roundY(block, p, tweak, b, i, a)
		var c *big.Int
		if i&1 == 0 {
			c = modSub(bval, y, modU)
		} else {
			c = modSub(bval, y, modV)
		}
		a, bval = c, a
	}
	return append(strRadix(radix, u, a), strRadix(radix, v, bval)...)
}
