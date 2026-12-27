// Adapted from github.com/FachengG/fpe v1.0.0 (same author).
// Validation helpers for the fpe package.
//
// Every helper is a pure function over immutable inputs: no exported
// identifiers, no package-level mutable state, no floating-point types or
// functions, and no allocation on the success path. Errors wrap exactly one
// sentinel from errors.go with fmt.Errorf("%w: ...", ErrX) and mention only
// lengths, indices, radix values, and limits — never key, tweak, plaintext,
// or ciphertext material.
//
// The helpers do not enforce validation order among themselves; the API layer
// calls them in the required order: cipher initialized -> input length ->
// tweak length -> symbol validity -> domain floor -> compute. The radix-taking
// helpers assume the caller has already accepted radix via validateRadix.

package ff1

import "fmt"

const (
	// minRadix and maxRadix bound a valid radix: 2 <= radix <= 65536.
	minRadix = 2
	maxRadix = 65536

	// minInputLength is the SP 800-38G lower bound on input length: n >= 2.
	minInputLength = 2

	// maxInputLength is the largest supported input length. SP 800-38G
	// requires n < 2^32, so n may be at most 2^32 - 1. Typed int64 so the
	// value is representable on 32-bit platforms.
	maxInputLength = int64(1<<32 - 1)

	// maxTweakLength is the largest supported tweak length in bytes. The
	// 4-byte [t]4 encoding requires t < 2^32, so t may be at most 2^32 - 1.
	// Typed int64 so the value is representable on 32-bit platforms.
	maxTweakLength = int64(1<<32 - 1)

	// strictMinDomain is the SP 800-38G Rev.1 (2nd public draft) domain
	// floor: radix^n >= 1,000,000. It is the only mode this package exposes.
	strictMinDomain = 1_000_000
)

// validateRadix reports whether radix is in [minRadix, maxRadix]. Failure
// wraps ErrInvalidRadix with the value and the allowed range.
func validateRadix(radix int) error {
	if radix < minRadix || radix > maxRadix {
		return fmt.Errorf("%w: radix %d must be in [%d, %d]", ErrInvalidRadix, radix, minRadix, maxRadix)
	}
	return nil
}

// validateKey reports whether key has an AES-128, AES-192, or AES-256 length
// (16, 24, or 32 bytes). Failure wraps ErrInvalidKeySize and mentions only the
// length, never any key bytes.
func validateKey(key []byte) error {
	switch len(key) {
	case 16, 24, 32:
		return nil
	}
	return fmt.Errorf("%w: key length %d must be 16, 24, or 32 bytes", ErrInvalidKeySize, len(key))
}

// validateInputLength checks the length-only rules for a message of n symbols:
//
//   - n < 2 (including n = 0, 1, and negative values defensively) ->
//     ErrInputTooShort;
//   - n > 2^32 - 1 -> ErrInputTooLong.
//
// The comparison against maxInputLength widens n to int64, so it is exact on
// both 32-bit and 64-bit platforms. The domain floor is checked separately by
// validateDomain.
func validateInputLength(n int) error {
	if n < minInputLength {
		return fmt.Errorf("%w: input length %d is below minimum %d", ErrInputTooShort, n, minInputLength)
	}
	if int64(n) > maxInputLength {
		return fmt.Errorf("%w: input length %d exceeds maximum %d", ErrInputTooLong, n, maxInputLength)
	}
	return nil
}

// validateTweakLength checks that a tweak of t bytes satisfies t <= 2^32 - 1,
// the limit imposed by the 4-byte [t]4 field. Any t >= 2^32 wraps
// ErrTweakTooLong. Callers pass t >= 0 (a len result).
func validateTweakLength(t int) error {
	if int64(t) > maxTweakLength {
		return fmt.Errorf("%w: tweak length %d exceeds maximum %d", ErrTweakTooLong, t, maxTweakLength)
	}
	return nil
}

// validateDomain enforces the strict domain floor radix^n >= 1,000,000 using
// exact integer arithmetic. It is equivalent to n >= domainMinLen(radix) for
// every radix in [2, 65536]; n < 2 is defensively rejected too (since
// domainMinLen is always at least 2). Failure wraps ErrDomainTooSmall with the
// radix, input length, minimum length, and floor.
//
// The caller must have validated radix already. validateDomain does not check
// the upper length bound; validateInputLength does.
func validateDomain(radix, n int) error {
	minLen := minLenForDomain(radix, strictMinDomain)
	if n < minLen {
		return fmt.Errorf("%w: input length %d is below minimum %d for radix %d: radix^n must be >= %d",
			ErrDomainTooSmall, n, minLen, radix, strictMinDomain)
	}
	return nil
}

// validateNumerals checks that every numeral of x is in [0, radix) using
// uint32 comparisons (so radix 65536 accepts every uint16 value). A nil or
// empty slice is valid. On the first offending numeral it returns an error
// wrapping ErrSymbolOutOfRange that reports only the zero-based index and the
// valid range [0, radix), never the offending value. It is allocation-free for
// all inputs and never modifies x.
//
// The caller must have validated radix already.
func validateNumerals(radix int, x []uint16) error {
	r := uint32(radix)
	for i, d := range x {
		if uint32(d) >= r {
			return fmt.Errorf("%w: symbol at index %d is outside valid range [0, %d)", ErrSymbolOutOfRange, i, radix)
		}
	}
	return nil
}

// domainMinLen returns the smallest n >= 2 with radix^n >= 1,000,000, the
// minimum input length allowed for radix by the strict domain floor. The
// caller must have validated radix already.
func domainMinLen(radix int) int {
	return minLenForDomain(radix, strictMinDomain)
}
