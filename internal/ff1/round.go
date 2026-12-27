// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
// Per-call scratch buffers and the single-round Feistel glue for FF1
// (SP 800-38G Rev.1 Alg. 5-6, steps 6.i-6.iv).

package ff1

import (
	"crypto/cipher"
	"math/big"
)

// callScratch holds the mutable buffers needed by one FF1 call. A fresh
// callScratch is allocated per Encrypt/Decrypt call; it is never shared
// between calls and never stored on the cipher, so concurrent calls share no
// mutable state.
type callScratch struct {
	t int    // tweak length used to size q
	b int    // encoded-number width in bytes
	d int    // S length in bytes
	z int    // zero padding bytes in Q, from qPad(t, b)
	q []byte // Q buffer: tweak || 0^z || counter || b-byte number
	s []byte // S expansion output, length d
}

// newCallScratch preallocates the per-call buffers for a call with tweak
// length t, encoded-number width b (see bBytes), and S length d (see
// dBytes). q has length t + z + 1 + b, a multiple of 16 by construction of
// z = qPad(t, b); s has length d.
func newCallScratch(t, b, d int) *callScratch {
	z := qPad(t, b)
	return &callScratch{
		t: t,
		b: b,
		d: d,
		z: z,
		q: make([]byte, t+z+1+b),
		s: make([]byte, d),
	}
}

// roundY performs steps 6.i-6.iv for one Feistel round:
//
//	Q = T || 0^z || [i]1 || [num]b
//	R = PRF(P || Q)
//	S = first d bytes of R || CIPH(R XOR [1]16) || ...
//	y = NUM(S)
//
// num is the integer value of the current right half (encrypt) or left half
// (decrypt). It must satisfy 0 <= num < 2^(8b) and is not mutated. tweak must
// be the same t-byte tweak and b the same width used to build s; a mismatch
// violates internal invariants and panics. i is the round index (0..9).
//
// The returned y is a newly allocated big.Int holding the unsigned
// big-endian value of S. s.q and s.s are overwritten by the call; callers
// must not retain them.
func (s *callScratch) roundY(block cipher.Block, p [16]byte, tweak []byte, b, i int, num *big.Int) *big.Int {
	if len(tweak) != s.t || b != s.b {
		panic("fpe: internal error: round scratch mismatch")
	}
	buildQ(s.q, tweak, b, s.z, i, num)
	var r [16]byte
	prf(block, p, s.q, &r)
	expandS(block, r, s.d, s.s)
	return new(big.Int).SetBytes(s.s)
}
