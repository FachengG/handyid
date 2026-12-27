// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
// FF1 PRF primitives: the fixed P block, Q block construction, the CBC-MAC
// PRF, and counter-mode S expansion (SP 800-38G Rev.1 Alg. 4-6; 2016
// Alg. 6-8).
//
// Every function in this file uses forward AES only (cipher.Block.Encrypt):
// never inverse AES, and never a cipher.BlockMode/CBC object whose state
// could be shared. All scratch buffers are owned by the caller (see
// callScratch), so no mutable state is shared across calls.

package ff1

import (
	"crypto/cipher"
	"encoding/binary"
	"math/big"
)

// buildP returns the 16-byte block
//
//	P = [1]1 || [2]1 || [1]1 || [radix]3 || [10]1 || [u mod 256]1 || [n]4 || [t]4
//
// with every multi-byte field in big-endian order. P[7] keeps the low 8 bits
// of u; u >= 256 is truncated modulo 256, not rejected.
//
// The caller pre-validates radix in [2, 65536] and n, t < 2^32, so the
// 3-byte radix field and the 4-byte n and t fields always fit.
func buildP(radix, u, n, t int) [16]byte {
	var p [16]byte
	p[0] = 0x01
	p[1] = 0x02
	p[2] = 0x01
	r := uint32(radix)
	p[3] = byte(r >> 16)
	p[4] = byte(r >> 8)
	p[5] = byte(r)
	p[6] = 0x0A
	p[7] = byte(u)
	binary.BigEndian.PutUint32(p[8:12], uint32(n))
	binary.BigEndian.PutUint32(p[12:16], uint32(t))
	return p
}

// qPad returns the number z of zero padding bytes in a Q block:
//
//	z = (16 - ((t + b + 1) mod 16)) mod 16
//
// so t + z + b + 1 is a multiple of 16. The result is in [0, 15] for all
// non-negative tweakLen and b. The sum is computed in uint64 so it cannot
// overflow on 32-bit platforms.
func qPad(tweakLen, b int) int {
	m := (uint64(tweakLen) + uint64(b) + 1) & 15
	return int((16 - m) & 15)
}

// buildQ writes the Q block for round i into q:
//
//	Q = T || [0]^z || [i]1 || [NUM_radix(value)]b
//
// where T is tweak (length t = len(tweak)) and z is the zero-padding length
// returned by qPad(t, b). q must have length t + z + 1 + b, which is a
// multiple of 16 by construction of z.
//
// value is encoded big-endian, left-padded with zero bytes to exactly b bytes
// via fixedBytes; callers must ensure 0 <= value < 2^(8b). Neither tweak nor
// value is mutated. A layout or range mismatch indicates a programmer error
// (internal invariant), never a user-input condition, and panics.
func buildQ(q, tweak []byte, b, z, i int, value *big.Int) {
	t := len(tweak)
	if z < 0 || z > 15 || b < 1 || len(q) != t+z+1+b || len(q)%16 != 0 {
		panic("fpe: internal error: inconsistent Q block layout")
	}
	if value.Sign() < 0 || value.BitLen() > 8*b {
		panic("fpe: internal error: Q value does not fit in b bytes")
	}
	copy(q, tweak)
	for k := t; k < t+z; k++ {
		q[k] = 0
	}
	q[t+z] = byte(i)
	copy(q[t+z+1:], fixedBytes(value, b))
}

// prf computes the FF1 PRF (SP 800-38G Rev.1 Alg. 4; 2016 Alg. 6):
//
//	Y = 0^16
//	for each 16-byte block Xj of P || Q:
//	    Y = CIPH_K(Y XOR Xj)
//	out = Y
//
// p is the 16-byte P block and q is Q. Because P is exactly one aligned
// 16-byte block, it is processed first directly from p; q is then consumed in
// 16-byte blocks. len(q) must be a multiple of 16 (guaranteed by qPad and
// buildQ); otherwise the call panics as an internal invariant violation.
//
// Only forward AES (block.Encrypt) is used. No chaining state survives the
// call. out must be non-nil and must not be part of p or q.
func prf(block cipher.Block, p [16]byte, q []byte, out *[16]byte) {
	if len(q)%16 != 0 {
		panic("fpe: internal error: PRF input is not block aligned")
	}
	// First block: Y = CIPH(0^16 XOR P) = CIPH(P).
	block.Encrypt(out[:], p[:])
	var in [16]byte
	for off := 0; off < len(q); off += 16 {
		for k := 0; k < 16; k++ {
			in[k] = out[k] ^ q[off+k]
		}
		block.Encrypt(out[:], in[:])
	}
}

// expandS computes the first d bytes of
//
//	S = R || CIPH(R XOR [1]16) || CIPH(R XOR [2]16) || ...
//
// where R is the 16-byte PRF output r and [j]16 is the 16-byte big-endian
// encoding of the block counter j (upper 8 bytes zero, lower 8 bytes
// uint64(j)). Block 0 is R itself, so expandS makes ceil(d/16)-1 AES calls:
// none for d <= 16, one for 17 <= d <= 32, and so on.
//
// dst must have length at least d; dst[:d] receives S. Only forward AES
// (block.Encrypt) is used. A negative d or a dst shorter than d is a
// programmer error (internal invariant) and panics.
func expandS(block cipher.Block, r [16]byte, d int, dst []byte) {
	if d < 0 || len(dst) < d {
		panic("fpe: internal error: invalid S expansion buffer")
	}
	dst = dst[:d]
	if d == 0 {
		return
	}
	if d <= 16 {
		copy(dst, r[:d])
		return
	}
	copy(dst[:16], r[:])
	var ctr, in, out [16]byte
	j := uint64(1)
	for off := 16; off < d; off += 16 {
		binary.BigEndian.PutUint64(ctr[8:], j)
		for k := 0; k < 16; k++ {
			in[k] = r[k] ^ ctr[k]
		}
		block.Encrypt(out[:], in[:])
		copy(dst[off:], out[:])
		j++
	}
}
