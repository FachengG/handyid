// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
package ff1

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

// Cipher is an immutable, concurrency-safe FF1 cipher bound to one radix and
// one AES key. Use [NewCipher] to construct it. The zero value and a nil
// receiver are not usable: their methods return [ErrUninitializedCipher].
type Cipher struct {
	radix int
	block cipher.Block
}

// NewCipher validates key and radix and returns a ready [Cipher].
//
// key must be 16, 24, or 32 bytes (AES-128, AES-192, or AES-256); any other
// length returns [ErrInvalidKeySize]. radix must be in [2, 65536]; any other
// value returns [ErrInvalidRadix]. The key is validated before the radix.
//
// The key slice is consumed during AES key expansion and never retained:
// mutating key after NewCipher returns has no effect on the cipher. The
// returned Cipher is immutable and safe for concurrent use.
func NewCipher(radix int, key []byte) (*Cipher, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	if err := validateRadix(radix); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		// Defensive: unreachable after validateKey, which accepts only
		// 16-, 24-, and 32-byte keys.
		return nil, fmt.Errorf("%w: AES key expansion failed for %d-byte key", ErrInvalidKeySize, len(key))
	}
	return &Cipher{radix: radix, block: block}, nil
}

// Encrypt encrypts plaintext, a numeral string in base c.radix, with the
// per-call tweak.
//
// Validation runs in a fixed order: first the receiver must be initialized
// (otherwise [ErrUninitializedCipher]); then the plaintext length n must
// satisfy 2 <= n <= 2^32-1 (otherwise [ErrInputTooShort] or
// [ErrInputTooLong]), followed by the tweak length check (at most 2^32-1,
// otherwise [ErrTweakTooLong]); then every plaintext symbol must be in
// [0, radix-1] (otherwise [ErrSymbolOutOfRange] at the first offending
// index); finally the domain must satisfy radix^n >= 1,000,000 (otherwise
// [ErrDomainTooSmall]). Nil and empty tweaks are equivalent.
//
// plaintext and tweak are never modified. The returned slice has length n,
// preserves leading zeros, is freshly allocated, and never aliases plaintext
// or cipher state. On error the result is nil. Encrypt is deterministic and
// safe for concurrent use.
func (c *Cipher) Encrypt(plaintext []uint16, tweak []byte) ([]uint16, error) {
	if c == nil || c.block == nil || c.radix < 2 || c.radix > 65536 {
		return nil, fmt.Errorf("%w: Cipher is nil or zero value", ErrUninitializedCipher)
	}
	n := len(plaintext)
	if err := validateInputLength(n); err != nil {
		return nil, err
	}
	if err := validateTweakLength(len(tweak)); err != nil {
		return nil, err
	}
	if err := validateNumerals(c.radix, plaintext); err != nil {
		return nil, err
	}
	if err := validateDomain(c.radix, n); err != nil {
		return nil, err
	}
	return encryptCore(c.block, c.radix, n, len(tweak), plaintext, tweak), nil
}

// Decrypt decrypts ciphertext, a numeral string in base c.radix, with the
// per-call tweak. Valid decryption is the exact inverse of [Cipher.Encrypt].
//
// Validation uses the same fixed order as Encrypt: initialized receiver
// ([ErrUninitializedCipher]); length n in [2, 2^32-1] ([ErrInputTooShort],
// [ErrInputTooLong]); tweak length at most 2^32-1 ([ErrTweakTooLong]);
// symbols in [0, radix-1] ([ErrSymbolOutOfRange]); domain radix^n >= 1,000,000
// ([ErrDomainTooSmall]).
//
// ciphertext and tweak are never modified. The returned slice has length n,
// preserves leading zeros, is freshly allocated, and never aliases
// ciphertext or cipher state. On error the result is nil. Decrypt is
// deterministic and safe for concurrent use.
func (c *Cipher) Decrypt(ciphertext []uint16, tweak []byte) ([]uint16, error) {
	if c == nil || c.block == nil || c.radix < 2 || c.radix > 65536 {
		return nil, fmt.Errorf("%w: Cipher is nil or zero value", ErrUninitializedCipher)
	}
	n := len(ciphertext)
	if err := validateInputLength(n); err != nil {
		return nil, err
	}
	if err := validateTweakLength(len(tweak)); err != nil {
		return nil, err
	}
	if err := validateNumerals(c.radix, ciphertext); err != nil {
		return nil, err
	}
	if err := validateDomain(c.radix, n); err != nil {
		return nil, err
	}
	return decryptCore(c.block, c.radix, n, len(tweak), ciphertext, tweak), nil
}
