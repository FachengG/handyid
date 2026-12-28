package handyid

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"

	ff1 "github.com/FachengG/handyid/internal/ff1"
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

// ff1Cipher adapts the in-tree strict NIST SP 800-38G FF1 implementation in
// internal/ff1 (adapted from github.com/FachengG/fpe v1.0.0, same author) to
// HandyID's integer-digit interface. It is immutable and safe for concurrent
// use; per-call buffers are allocated inside the FF1 core.
type ff1Cipher struct {
	cipher *ff1.Cipher
	tweak  []byte
}

// ff1Permutation is the internal shape used by cycle walking; production uses
// *ff1Cipher. Test-only permutations can exercise small domains.
type ff1Permutation interface {
	encrypt([]int) ([]int, error)
	decrypt([]int) ([]int, error)
}

func newFF1Cipher(key []byte, radix int, tweak []byte) (*ff1Cipher, error) {
	cipher, err := ff1.NewCipher(radix, key)
	if err != nil {
		return nil, fmt.Errorf("handyid: ff1: %w", err)
	}
	return &ff1Cipher{
		cipher: cipher,
		tweak:  append([]byte(nil), tweak...),
	}, nil
}

func ff1IntsToSymbols(values []int) ([]uint16, error) {
	symbols := make([]uint16, len(values))
	for i, value := range values {
		if value < 0 || value > 65535 {
			return nil, fmt.Errorf("handyid: ff1: symbol at index %d is outside valid range [0, 65536)", i)
		}
		symbols[i] = uint16(value)
	}
	return symbols, nil
}

func ff1SymbolsToInts(symbols []uint16) []int {
	values := make([]int, len(symbols))
	for i, symbol := range symbols {
		values[i] = int(symbol)
	}
	return values
}

// encrypt applies validated FF1 encryption to x and returns a fresh digit
// slice. Invalid keys/radices/lengths/symbols and domains below
// radix^n >= 1,000,000 return errors wrapping an internal/ff1 sentinel.
func (c *ff1Cipher) encrypt(x []int) ([]int, error) {
	if c == nil || c.cipher == nil {
		return nil, fmt.Errorf("handyid: ff1: %w", ff1.ErrUninitializedCipher)
	}
	symbols, err := ff1IntsToSymbols(x)
	if err != nil {
		return nil, err
	}
	out, err := c.cipher.Encrypt(symbols, c.tweak)
	if err != nil {
		return nil, fmt.Errorf("handyid: ff1 encrypt: %w", err)
	}
	return ff1SymbolsToInts(out), nil
}

// decrypt applies validated FF1 decryption to x and returns a fresh digit
// slice.
func (c *ff1Cipher) decrypt(x []int) ([]int, error) {
	if c == nil || c.cipher == nil {
		return nil, fmt.Errorf("handyid: ff1: %w", ff1.ErrUninitializedCipher)
	}
	symbols, err := ff1IntsToSymbols(x)
	if err != nil {
		return nil, err
	}
	out, err := c.cipher.Decrypt(symbols, c.tweak)
	if err != nil {
		return nil, fmt.Errorf("handyid: ff1 decrypt: %w", err)
	}
	return ff1SymbolsToInts(out), nil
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
func (g *Generator) cycleWalk(rank *big.Int, decrypt bool) (*big.Int, error) {
	current := new(big.Int).Set(rank)
	for {
		bits := g.cryptoBitsFromInt(current)
		var nextBits []int
		var err error
		if decrypt {
			nextBits, err = g.crypto.decrypt(bits)
		} else {
			nextBits, err = g.crypto.encrypt(bits)
		}
		if err != nil {
			return nil, err
		}
		next := g.cryptoIntFromBits(nextBits)
		if next.Cmp(g.featureTotal) < 0 {
			return next, nil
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
	return "", g.encodeExhaustedError()
}

// cryptoRank maps a legal final ID back to its zero-based rank in [0, N-1],
// validating length, alphabet, checksum and readability rules first. It does
// not apply any legacy permutation.
func (g *Generator) cryptoRank(code string) (*big.Int, error) {
	cfg := g.features
	if len(code) < g.minLength || len(code) > g.maxLength {
		return nil, errInvalidLengthRange(len(code), g.minLength, g.maxLength, g.baseAlphabet)
	}
	for i := 0; i < len(code); i++ {
		if indexOfByte(g.baseAlphabet, code[i]) < 0 {
			return nil, errInvalidCharacterAt(code, code[i], i, g.baseAlphabet, g.minLength, g.maxLength)
		}
	}
	var data string
	var checksumByte byte
	if cfg.checksumEnabled {
		if !cfg.checksum.verify([]byte(code)) {
			return nil, errChecksumMismatchFor(g.baseAlphabet, g.minLength, g.maxLength, cfg.checksumVersion)
		}
		data = code[:len(code)-1]
		checksumByte = code[len(code)-1]
	} else {
		data = code
	}
	if cfg.readability != nil {
		if err := cfg.readability.check([]byte(data), checksumByte); err != nil {
			return nil, newReadabilityCodeError(err, code, g.baseAlphabet, g.minLength, g.maxLength)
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
			if errors.Is(err, ErrReadabilityViolation) {
				return nil, newReadabilityCodeError(err, code, g.baseAlphabet, g.minLength, g.maxLength)
			}
			return nil, err
		}
		return offset.Add(offset, local), nil
	}
	bigBase := big.NewInt(g.base)
	local := new(big.Int)
	for i := 0; i < len(data); i++ {
		pos := indexOfByte(g.alphabet, data[i])
		if pos < 0 {
			return nil, errInvalidCharacterAt(code, data[i], i, g.alphabet, g.minLength, g.maxLength)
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
		return "", g.encodeExhaustedError()
	}
	rank := new(big.Int).Sub(slot, big.NewInt(1))
	permuted, err := g.cycleWalk(rank, false)
	if err != nil {
		return "", err
	}
	code, err := g.cryptoUnrank(permuted)
	if err != nil {
		if errors.Is(err, ErrExhausted) {
			return "", g.encodeExhaustedError()
		}
		return "", err
	}
	return code, nil
}

// decodeCryptographicSlotBig implements the Cryptographic mode decode path:
// final ID -> Rank_C -> inverse cycle-walked FF1 -> slot.
func (g *Generator) decodeCryptographicSlotBig(code string) (*big.Int, error) {
	rank, err := g.cryptoRank(code)
	if err != nil {
		return nil, err
	}
	if rank.Sign() < 0 || rank.Cmp(g.featureTotal) >= 0 {
		return nil, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
	}
	original, err := g.cycleWalk(rank, true)
	if err != nil {
		return nil, err
	}
	slot := original.Add(original, big.NewInt(1))
	if slot.Sign() <= 0 || slot.Cmp(g.featureTotal) > 0 {
		return nil, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
	}
	return slot, nil
}
