package handyid

import (
	"errors"
	"unicode/utf8"
)

// Code error kinds reported by [CodeError.Kind]. A structured CodeError is
// returned by decoder and validator paths for invalid codes, and by encode
// paths for out-of-range slots, so callers can inspect the failure
// programmatically without parsing error text. The Error() text of a CodeError
// is identical to the underlying legacy error message, and errors.Is still
// matches the original sentinel errors.
const (
	// CodeErrorKindLength means the code length is outside MinLength..MaxLength.
	CodeErrorKindLength = "length"
	// CodeErrorKindCharacter means a character is outside the allowed alphabet.
	CodeErrorKindCharacter = "character"
	// CodeErrorKindChecksum means a checksum-enabled code failed its checksum.
	CodeErrorKindChecksum = "checksum"
	// CodeErrorKindReadability means a code violated a readability rule.
	CodeErrorKindReadability = "readability"
	// CodeErrorKindExhausted means the code or slot overflowed the slot space.
	CodeErrorKindExhausted = "exhausted"
)

// CodeError is a structured error returned by Generator decode paths,
// EncodeSlot/EncodeSlotBig encode paths, ValidateCode, and related validation
// APIs. It preserves the exact legacy Error() text and the relevant errors.Is
// sentinel matches.
//
// Validation checks run in this order and stop at the first failure: length,
// character, checksum (when enabled), readability (when enabled). When no
// optional features are enabled, Basic format v1 validation runs length, then
// character. Kind reports the failing stage using the CodeErrorKind*
// constants.
//
// For decode and validation errors, errors.Is matches ErrInvalidCode and the
// specific kind sentinel such as ErrInvalidLength, ErrInvalidCharacter,
// ErrChecksumMismatch, or ErrReadabilityViolation. Encode-path exhausted
// errors returned by EncodeSlot, EncodeSlotBig, or out-of-range feature
// encoding return Kind [CodeErrorKindExhausted], match [ErrExhausted], and
// deliberately do not match [ErrInvalidCode]. Decode-path exhausted errors
// (malformed codes overflowing the slot space) keep matching both
// [ErrInvalidCode] and [ErrExhausted].
//
// Position is the 1-based byte position of the offending character for
// character and readability errors, and 0 when not applicable. Character is
// the offending byte for character and readability errors and 0 otherwise.
// CharacterRune is the decoded UTF-8 rune at Position in the source code
// string when it is known and valid: for ASCII it equals rune(Character), and
// for multi-byte UTF-8 input it is the full user-visible rune (for example
// 'é' rather than the lead byte 0xC3). It is 0 when not applicable or when
// the byte at Position is not valid UTF-8; Character keeps the raw byte for
// backward compatibility. AllowedAlphabet reports the configured alphabet
// when known. MinLength and MaxLength report the effective total code length
// bounds. ChecksumVersion is the effective checksum version for checksum
// errors (0 otherwise).
type CodeError struct {
	Kind            string
	Position        int
	Character       byte
	CharacterRune   rune
	AllowedAlphabet string
	MinLength       int
	MaxLength       int
	ChecksumVersion int
	encodeExhausted bool
	cause           error
}

// Error returns the underlying legacy error text unchanged.
func (e *CodeError) Error() string {
	if e == nil || e.cause == nil {
		return ""
	}
	return e.cause.Error()
}

// Unwrap exposes the underlying cause so errors.Is/errors.As continue to match
// all legacy wrapped sentinels.
func (e *CodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// Is reports whether target matches this error. For decode and validation
// errors it matches ErrInvalidCode for every CodeError, the legacy cause
// chain, and the specific sentinel associated with Kind so existing
// errors.Is checks keep working. Encode-path exhausted errors match
// ErrExhausted and the cause chain but not ErrInvalidCode.
func (e *CodeError) Is(target error) bool {
	if target == nil {
		return false
	}
	if target == ErrInvalidCode {
		return e == nil || !e.encodeExhausted
	}
	if e == nil {
		return false
	}
	if e.cause != nil && errors.Is(e.cause, target) {
		return true
	}
	switch e.Kind {
	case CodeErrorKindLength:
		return target == ErrInvalidLength
	case CodeErrorKindCharacter:
		return target == ErrInvalidCharacter
	case CodeErrorKindChecksum:
		return target == ErrChecksumMismatch
	case CodeErrorKindReadability:
		return target == ErrReadabilityViolation
	case CodeErrorKindExhausted:
		return target == ErrExhausted
	}
	return false
}

func newCodeError(kind string, cause error, alphabet string, minLength, maxLength int) *CodeError {
	return &CodeError{
		Kind:            kind,
		AllowedAlphabet: alphabet,
		MinLength:       minLength,
		MaxLength:       maxLength,
		cause:           cause,
	}
}

// characterRuneAt decodes the first UTF-8 rune of code starting at the 1-based
// byte position. It returns 0 when position is out of range or the byte there
// does not start a valid UTF-8 sequence.
func characterRuneAt(code string, position int) rune {
	if position < 1 || position > len(code) {
		return 0
	}
	r, size := utf8.DecodeRuneInString(code[position-1:])
	if r == utf8.RuneError && size == 1 {
		return 0
	}
	return r
}

func newCharacterCodeError(cause error, code, alphabet string, position int, character byte, minLength, maxLength int) *CodeError {
	e := newCodeError(CodeErrorKindCharacter, cause, alphabet, minLength, maxLength)
	e.Position = position
	e.Character = character
	e.CharacterRune = characterRuneAt(code, position)
	return e
}

func newChecksumCodeError(cause error, alphabet string, minLength, maxLength, version int) *CodeError {
	e := newCodeError(CodeErrorKindChecksum, cause, alphabet, minLength, maxLength)
	e.ChecksumVersion = version
	return e
}

func newReadabilityCodeError(cause error, code, alphabet string, minLength, maxLength int) *CodeError {
	e := newCodeError(CodeErrorKindReadability, cause, alphabet, minLength, maxLength)
	if position, character, ok := readabilityViolationDetails(cause); ok {
		e.Position = position
		e.Character = character
		e.CharacterRune = characterRuneAt(code, position)
	}
	return e
}

func newExhaustedCodeError(cause error, alphabet string, minLength, maxLength int) *CodeError {
	return newCodeError(CodeErrorKindExhausted, cause, alphabet, minLength, maxLength)
}

func newEncodeExhaustedCodeError(cause error, alphabet string, minLength, maxLength int) *CodeError {
	e := newExhaustedCodeError(cause, alphabet, minLength, maxLength)
	e.encodeExhausted = true
	return e
}

// encodeExhaustedError returns the structured out-of-range encode error for
// this generator. It wraps ErrExhausted, preserves the legacy ErrExhausted
// message, and does not match ErrInvalidCode.
func (g *Generator) encodeExhaustedError() *CodeError {
	return newEncodeExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
}
