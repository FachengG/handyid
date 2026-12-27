// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
package ff1

import "errors"

// Sentinel errors returned (wrapped with %w) by this package. Callers should
// test them with errors.Is and must not match on error strings. Error messages
// contain only lengths, indices, radix values, and limits — never key, tweak,
// plaintext, or ciphertext material.
var (
	// ErrInvalidKeySize reports an AES key length other than 16, 24, or 32 bytes.
	ErrInvalidKeySize = errors.New("fpe: invalid AES key size")
	// ErrInvalidRadix reports a radix outside [2, 65536].
	ErrInvalidRadix = errors.New("fpe: invalid radix")
	// ErrInputTooShort reports an input with fewer than two symbols.
	ErrInputTooShort = errors.New("fpe: input is too short")
	// ErrInputTooLong reports an input with 2^32 or more symbols.
	ErrInputTooLong = errors.New("fpe: input is too long")
	// ErrDomainTooSmall reports an input whose radix^n domain is below the
	// strict minimum of 1,000,000 (SP 800-38G Rev.1 Second Public Draft).
	ErrDomainTooSmall = errors.New("fpe: input domain is too small")
	// ErrSymbolOutOfRange reports a numeric symbol outside [0, radix-1].
	ErrSymbolOutOfRange = errors.New("fpe: symbol is outside the radix")
	// ErrSymbolNotInAlphabet reports a string rune that is not in the
	// configured alphabet.
	ErrSymbolNotInAlphabet = errors.New("fpe: symbol is not in the alphabet")
	// ErrInvalidAlphabet reports an invalid StringCipher alphabet: invalid
	// UTF-8, duplicate runes, or a rune count outside [2, 65536].
	ErrInvalidAlphabet = errors.New("fpe: invalid alphabet")
	// ErrInvalidUTF8 reports string input that is not valid UTF-8.
	ErrInvalidUTF8 = errors.New("fpe: input is not valid UTF-8")
	// ErrTweakTooLong reports a tweak with 2^32 or more bytes.
	ErrTweakTooLong = errors.New("fpe: tweak is too long")
	// ErrUninitializedCipher reports use of a nil or zero-value Cipher,
	// StringCipher, or ByteCipher.
	ErrUninitializedCipher = errors.New("fpe: cipher is not initialized")
)
