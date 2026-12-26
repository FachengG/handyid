package handyid

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"fmt"
	"math/big"
)

// Optional Cryptographic mode (format v1 external layout).
//
// Cryptographic mode keeps the format v1 code layout, alphabet, length
// segments, checksum, readability, Structured Seed and signature behavior, but
// replaces the deterministic format v1 encoding permutation with a keyed
// format-preserving permutation over the exact legal ID domain:
//
//   - The legal final ID set L_C is ranked bijectively into [0, N-1] using the
//     existing checksum/readability-aware rank/unrank machinery (Rank_C and
//     Unrank_C).
//   - FF1 (NIST SP 800-38G, 10 rounds, AES-256, radix 2) defines a
//     pseudorandom permutation on the enclosing binary domain [0, 2^n-1] where
//     n = ceil(log2(N)).
//   - Cycle walking restricts that permutation to [0, N-1]: repeatedly apply
//     FF1 (or its inverse) until the rank falls inside [0, N-1].
//
// Encoding is ID = Unrank_C(CycleWalk(FF1_K, slot-1)); decoding recovers
// slot = CycleWalk(FF1_K^-1, Rank_C(ID)) + 1. Every legal ID maps to exactly
// one slot and back; checksum and readability constraints are enforced by
// Rank_C and Unrank_C and are never bypassed by the permutation.
//
// The PRP key is derived from the Structured Seed's 128-bit Master Seed with
// HKDF-SHA-256 using a dedicated salt and info context that includes the
// SHA-256 digest of the canonical Structured Seed configuration, so the key is
// domain-separated from the format v1 encoding seed and from Ed25519 signing.
// Cryptographic mode requires a Structured Seed with a high-entropy Master
// Seed; arbitrary legacy seed strings are rejected.
//
// Cryptographic mode reduces predictability of unobserved Slot-to-ID
// mappings. It does not enlarge the ID domain, does not protect mappings the
// attacker has already observed, and IDs remain identifiers rather than
// access-control credentials.
const (
	// CryptographicVersion identifies the cryptographic mode parameters.
	CryptographicVersion = 1
	// CryptographicSuite is the canonical suite identifier stored in
	// Structured Seeds and exposed in Format metadata.
	CryptographicSuite = "ff1-cyclewalk-v1"
	// CryptographicAlgorithm is the primitive label exposed in Format metadata.
	CryptographicAlgorithm = "ff1-aes256"
	// CryptographicRounds is the fixed NIST SP 800-38G FF1 round count.
	CryptographicRounds = 10
	// CryptographicKeyBytes is the AES-256 PRP key length in bytes.
	CryptographicKeyBytes = 32
	// CryptographicMinDomain is the minimum enclosing binary FF1 domain size
	// required by NIST SP 800-38G Rev.1 2pd (public draft): 2^n >= 1,000,000.
	CryptographicMinDomain = 1000000
	// CryptographicTweak is the fixed FF1 tweak (ASCII) that domain-separates
	// HandyID FF1 inputs from any other FF1 use.
	CryptographicTweak = "handyid-v1-cryptographic-prp:ff1-cyclewalk-v1"

	cryptographicKeySalt       = "handyid-cryptographic-prp-v1"
	cryptographicKeyInfoPrefix = "handyid-v1-ff1-cyclewalk-v1"
)

// ff1Cipher is an immutable FF1 PRP instance for one radix and tweak. It is
// safe for concurrent use by multiple goroutines.
type ff1Cipher struct {
	block  cipher.Block
	radix  int
	tweak  []byte
	powers []*big.Int
}

func newFF1Cipher(key []byte, radix int, tweak []byte) (*ff1Cipher, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("handyid: ff1 key must be 16, 24, or 32 bytes (got %d)", len(key))
	}
	if radix < 2 || radix > 65536 {
		return nil, fmt.Errorf("handyid: ff1 radix must be in 2..65536 (got %d)", radix)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	// Cryptographic mode uses radix 2 with n <= 127 bits, so half lengths are
	// at most 64. Cache radix^0..radix^65 to keep round arithmetic allocation
	// light while remaining exact for arbitrary-exp uses.
	powers := make([]*big.Int, 66)
	powers[0] = big.NewInt(1)
	bigRadix := big.NewInt(int64(radix))
	for i := 1; i < len(powers); i++ {
		powers[i] = new(big.Int).Mul(powers[i-1], bigRadix)
	}
	return &ff1Cipher{
		block:  block,
		radix:  radix,
		tweak:  append([]byte(nil), tweak...),
		powers: powers,
	}, nil
}

func (c *ff1Cipher) power(exp int) *big.Int {
	if exp >= 0 && exp < len(c.powers) {
		return c.powers[exp]
	}
	return new(big.Int).Exp(big.NewInt(int64(c.radix)), big.NewInt(int64(exp)), nil)
}

// digitsValue converts a base-radix digit slice to a non-negative big.Int.
func (c *ff1Cipher) digitsValue(digits []int) *big.Int {
	value := new(big.Int)
	bigRadix := big.NewInt(int64(c.radix))
	for _, digit := range digits {
		value.Mul(value, bigRadix)
		value.Add(value, big.NewInt(int64(digit)))
	}
	return value
}

// valueDigits converts value to exactly width base-radix digits (zero padded).
// The caller guarantees value < radix^width.
func (c *ff1Cipher) valueDigits(value *big.Int, width int) []int {
	out := make([]int, width)
	remaining := new(big.Int).Set(value)
	bigRadix := big.NewInt(int64(c.radix))
	quotient := new(big.Int)
	remainder := new(big.Int)
	for pos := width - 1; pos >= 0; pos-- {
		quotient.QuoRem(remaining, bigRadix, remainder)
		out[pos] = int(remainder.Int64())
		remaining = quotient
	}
	return out
}

// byteLength returns ceil(ceil(v * log2(radix)) / 8) exactly: the byte length
// needed to hold the largest v-digit base-radix value.
func (c *ff1Cipher) byteLength(digits int) int {
	if digits <= 0 {
		return 0
	}
	maximum := new(big.Int).Sub(c.power(digits), big.NewInt(1))
	return (maximum.BitLen() + 7) / 8
}

func buildFF1P(radix, n, u, tweakLen int) [16]byte {
	var p [16]byte
	p[0] = 0x01
	p[1] = 0x02
	p[2] = 0x01
	r := uint32(radix)
	p[3] = byte(r >> 16)
	p[4] = byte(r >> 8)
	p[5] = byte(r)
	p[6] = 0x0a
	p[7] = byte(u % 256)
	p[8] = byte(uint32(n) >> 24)
	p[9] = byte(uint32(n) >> 16)
	p[10] = byte(uint32(n) >> 8)
	p[11] = byte(uint32(n))
	p[12] = byte(uint32(tweakLen) >> 24)
	p[13] = byte(uint32(tweakLen) >> 16)
	p[14] = byte(uint32(tweakLen) >> 8)
	p[15] = byte(uint32(tweakLen))
	return p
}

// cbcMAC computes AES CBC-MAC with a zero IV over p followed by q where
// len(q) is a multiple of 16 bytes, returning the last ciphertext block.
func (c *ff1Cipher) cbcMAC(p [16]byte, q []byte) [16]byte {
	var prev [16]byte
	var work [16]byte
	c.block.Encrypt(prev[:], p[:])
	for offset := 0; offset < len(q); offset += aes.BlockSize {
		for i := 0; i < aes.BlockSize; i++ {
			work[i] = q[offset+i] ^ prev[i]
		}
		c.block.Encrypt(prev[:], work[:])
	}
	return prev
}

// expandY builds the first d bytes of R || AES(K, R xor [1]) || AES(K, R xor [2]) ...
// where [j] is the 16-byte big-endian encoding of the block index j.
func (c *ff1Cipher) expandY(r [16]byte, d int) []byte {
	blockCount := (d + aes.BlockSize - 1) / aes.BlockSize
	out := make([]byte, 0, blockCount*aes.BlockSize)
	out = append(out, r[:]...)
	for j := 1; j < blockCount; j++ {
		var input, encrypted [aes.BlockSize]byte
		copy(input[:], r[:])
		last := uint64(input[8])<<56 | uint64(input[9])<<48 | uint64(input[10])<<40 |
			uint64(input[11])<<32 | uint64(input[12])<<24 | uint64(input[13])<<16 |
			uint64(input[14])<<8 | uint64(input[15])
		value := last ^ uint64(j)
		input[8] = byte(value >> 56)
		input[9] = byte(value >> 48)
		input[10] = byte(value >> 40)
		input[11] = byte(value >> 32)
		input[12] = byte(value >> 24)
		input[13] = byte(value >> 16)
		input[14] = byte(value >> 8)
		input[15] = byte(value)
		c.block.Encrypt(encrypted[:], input[:])
		out = append(out, encrypted[:]...)
	}
	return out[:d]
}

// roundY computes the FF1 round output y for round i and the current other
// half. b is the fixed byte length of the encoded half and padLen is the
// zero padding inserted between the tweak and the round byte.
func (c *ff1Cipher) roundY(p [16]byte, i int, b int, half []int, padLen int) *big.Int {
	t := len(c.tweak)
	q := make([]byte, t+padLen+1+b)
	copy(q, c.tweak)
	q[t+padLen] = byte(i)
	c.digitsValue(half).FillBytes(q[t+padLen+1 : t+padLen+1+b])
	r := c.cbcMAC(p, q)
	d := 4*((b+3)/4) + 4
	return new(big.Int).SetBytes(c.expandY(r, d))
}

// encrypt applies FF1 encryption to x, returning a new digit slice. len(x)
// must be at least 2.
func (c *ff1Cipher) encrypt(x []int) []int {
	n := len(x)
	u := n / 2
	v := n - u
	p := buildFF1P(c.radix, n, u, len(c.tweak))
	b := c.byteLength(v)
	padLen := (aes.BlockSize - (len(c.tweak)+b+1)%aes.BlockSize) % aes.BlockSize
	a := append([]int(nil), x[:u]...)
	bh := append([]int(nil), x[u:]...)
	for round := 0; round < CryptographicRounds; round++ {
		width := u
		if round%2 == 1 {
			width = v
		}
		modulus := c.power(width)
		y := c.roundY(p, round, b, bh, padLen)
		y.Mod(y, modulus)
		next := c.digitsValue(a)
		next.Add(next, y)
		next.Mod(next, modulus)
		cD := c.valueDigits(next, width)
		a = bh
		bh = cD
	}
	return append(a, bh...)
}

// decrypt applies FF1 decryption to x, returning a new digit slice.
func (c *ff1Cipher) decrypt(x []int) []int {
	n := len(x)
	u := n / 2
	v := n - u
	p := buildFF1P(c.radix, n, u, len(c.tweak))
	b := c.byteLength(v)
	padLen := (aes.BlockSize - (len(c.tweak)+b+1)%aes.BlockSize) % aes.BlockSize
	a := append([]int(nil), x[:u]...)
	bh := append([]int(nil), x[u:]...)
	for round := CryptographicRounds - 1; round >= 0; round-- {
		width := u
		if round%2 == 1 {
			width = v
		}
		modulus := c.power(width)
		// In the forward round the PRF consumed the right half before the
		// swap, which is the current left half while reversing.
		y := c.roundY(p, round, b, a, padLen)
		y.Mod(y, modulus)
		next := c.digitsValue(bh)
		next.Sub(next, y)
		next.Mod(next, modulus)
		prevA := c.valueDigits(next, width)
		a, bh = prevA, a
	}
	return append(a, bh...)
}

// cryptographicKey derives the dedicated AES-256 PRP key from the Structured
// Seed Master Seed and the canonical configuration digest.
func cryptographicKey(masterSeed, configDigest []byte) []byte {
	info := make([]byte, 0, len(cryptographicKeyInfoPrefix)+1+len(configDigest))
	info = append(info, cryptographicKeyInfoPrefix...)
	info = append(info, 0)
	info = append(info, configDigest...)
	return hkdfSHA256(masterSeed, []byte(cryptographicKeySalt), info, CryptographicKeyBytes)
}

// newCryptographicCipher derives the binary-radix FF1 engine for a Structured
// Seed Master Seed and canonical configuration digest.
func newCryptographicCipher(masterSeed, configDigest []byte) (*ff1Cipher, error) {
	if len(masterSeed) != StructuredSeedRandomBytes {
		return nil, fmt.Errorf("%w: cryptographic mode requires a 128-bit Master Seed", ErrCryptographicSeedRequired)
	}
	if len(configDigest) != sha256.Size {
		return nil, fmt.Errorf("handyid: internal cryptographic config digest must be %d bytes", sha256.Size)
	}
	key := cryptographicKey(masterSeed, configDigest)
	return newFF1Cipher(key, 2, []byte(CryptographicTweak))
}

func (g *Generator) cryptoBitsFromInt(value *big.Int) []int {
	bits := make([]int, g.cryptoBits)
	for i := 0; i < g.cryptoBits; i++ {
		bits[g.cryptoBits-1-i] = int(value.Bit(i))
	}
	return bits
}

func (g *Generator) cryptoIntFromBits(bits []int) *big.Int {
	value := new(big.Int)
	for _, bit := range bits {
		value.Lsh(value, 1)
		if bit != 0 {
			value.SetBit(value, 0, 1)
		}
	}
	return value
}

// cycleWalk restricts the FF1 permutation on [0, 2^bits-1] to the legal rank
// domain [0, N-1]. Each step applies FF1 (or its inverse) until the result is
// a legal rank. Because FF1 is a permutation, the induced map on [0, N-1] is a
// bijection; no arbitrary iteration cap is applied because a cap could reject
// valid inputs and break the permutation.
func (g *Generator) cycleWalk(rank *big.Int, decrypt bool) *big.Int {
	current := new(big.Int).Set(rank)
	for {
		bits := g.cryptoBitsFromInt(current)
		var nextBits []int
		if decrypt {
			nextBits = g.crypto.decrypt(bits)
		} else {
			nextBits = g.crypto.encrypt(bits)
		}
		next := g.cryptoIntFromBits(nextBits)
		if next.Cmp(g.featureTotal) < 0 {
			return next
		}
		current = next
	}
}

// featureWidthCount returns the exact number of legal Data strings (or final
// IDs with checksum implicitly) for a data width under the configured
// optional features.
func (g *Generator) featureWidthCount(width int) *big.Int {
	cfg := g.features
	if cfg.readability != nil {
		return new(big.Int).Set(cfg.readability.widthCounts[width])
	}
	return new(big.Int).Exp(big.NewInt(g.base), big.NewInt(int64(width)), nil)
}

// cryptoUnrank maps a zero-based legal-ID rank in [0, N-1] to its final ID
// string (including the checksum characters when enabled), without applying
// any legacy permutation.
func (g *Generator) cryptoUnrank(rank *big.Int) (string, error) {
	cfg := g.features
	remaining := new(big.Int).Set(rank)
	var data string
	for width := cfg.minDataWidth; width <= cfg.maxDataWidth; width++ {
		count := g.featureWidthCount(width)
		if remaining.Cmp(count) < 0 {
			if cfg.readability != nil {
				unranked, err := cfg.readability.unrank(remaining, width, g.alphabet)
				if err != nil {
					return "", err
				}
				data = unranked
			} else {
				out := make([]byte, width)
				value := new(big.Int).Set(remaining)
				bigBase := big.NewInt(g.base)
				quotient := new(big.Int)
				remainder := new(big.Int)
				for pos := width - 1; pos >= 0; pos-- {
					quotient.QuoRem(value, bigBase, remainder)
					out[pos] = g.alphabet[remainder.Int64()]
					value = quotient
				}
				data = string(out)
			}
			return g.attachChecksum(data), nil
		}
		remaining.Sub(remaining, count)
	}
	return "", ErrExhausted
}

// cryptoRank maps a legal final ID back to its zero-based rank in [0, N-1],
// validating length, alphabet, checksum and readability rules first. It does
// not apply any legacy permutation.
func (g *Generator) cryptoRank(code string) (*big.Int, error) {
	cfg := g.features
	if len(code) < g.minLength || len(code) > g.maxLength {
		return nil, errInvalidLengthRange(len(code), g.minLength, g.maxLength)
	}
	for i := 0; i < len(code); i++ {
		if indexOfByte(g.baseAlphabet, code[i]) < 0 {
			return nil, errInvalidCharacterAt(code[i], i, g.baseAlphabet)
		}
	}
	var data string
	var checksumByte byte
	if cfg.checksumEnabled {
		if !cfg.checksum.verify([]byte(code)) {
			return nil, ErrChecksumMismatch
		}
		data = code[:len(code)-1]
		checksumByte = code[len(code)-1]
	} else {
		data = code
	}
	if cfg.readability != nil {
		if err := cfg.readability.check([]byte(data), checksumByte); err != nil {
			return nil, err
		}
	}
	width := len(data)
	offset := new(big.Int)
	for w := cfg.minDataWidth; w < width; w++ {
		offset.Add(offset, g.featureWidthCount(w))
	}
	if cfg.readability != nil {
		local, err := cfg.readability.rank([]byte(data), width, g.alphabet)
		if err != nil {
			return nil, err
		}
		return offset.Add(offset, local), nil
	}
	bigBase := big.NewInt(g.base)
	local := new(big.Int)
	for i := 0; i < len(data); i++ {
		pos := indexOfByte(g.alphabet, data[i])
		if pos < 0 {
			return nil, errInvalidCharacterAt(data[i], i, g.alphabet)
		}
		local.Mul(local, bigBase)
		local.Add(local, big.NewInt(int64(pos)))
	}
	return offset.Add(offset, local), nil
}

// encodeCryptographicSlotBig implements the Cryptographic mode encode path:
// slot-1 -> cycle-walked FF1 rank -> Unrank_C -> final ID.
func (g *Generator) encodeCryptographicSlotBig(slot *big.Int) (string, error) {
	if slot == nil || slot.Sign() <= 0 || slot.Cmp(g.featureTotal) > 0 {
		return "", ErrExhausted
	}
	rank := new(big.Int).Sub(slot, big.NewInt(1))
	permuted := g.cycleWalk(rank, false)
	return g.cryptoUnrank(permuted)
}

// decodeCryptographicSlotBig implements the Cryptographic mode decode path:
// final ID -> Rank_C -> inverse cycle-walked FF1 -> slot.
func (g *Generator) decodeCryptographicSlotBig(code string) (*big.Int, error) {
	rank, err := g.cryptoRank(code)
	if err != nil {
		return nil, err
	}
	if rank.Sign() < 0 || rank.Cmp(g.featureTotal) >= 0 {
		return nil, ErrExhausted
	}
	original := g.cycleWalk(rank, true)
	slot := original.Add(original, big.NewInt(1))
	if slot.Sign() <= 0 || slot.Cmp(g.featureTotal) > 0 {
		return nil, ErrExhausted
	}
	return slot, nil
}
