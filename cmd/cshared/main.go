//go:build cgo
// +build cgo

// Command cshared builds the C ABI shared library for handyid:
//
//	CGO_ENABLED=1 go build -buildmode=c-shared -o libhandyid.so ./cmd/cshared
//
// cgo also writes a raw header next to the library; the maintained,
// const-correct public header lives at bindings/c/handyid.h and is copied into
// dist/c/handyid.h by scripts/build-dist.sh. The exported functions are
// stateless: each call derives the seed state, allocates nothing on the C side,
// and never retains Go pointers across calls.
package main

/*
#include <stddef.h>

// Status codes returned by encode/decode/validate/normalize/alphabet.
#define HANDYID_OK 0
#define HANDYID_ERR_INVALID_SEED -1
#define HANDYID_ERR_EXHAUSTED -2
#define HANDYID_ERR_INVALID_CODE -3
#define HANDYID_ERR_BUFFER_TOO_SMALL -4
#define HANDYID_ERR_INTERNAL -5
#define HANDYID_ERR_INVALID_ALPHABET -6
#define HANDYID_ERR_INVALID_LENGTH -7
#define HANDYID_ERR_CHECKSUM_MISMATCH -8
#define HANDYID_ERR_INVALID_CHARACTER -9
#define HANDYID_ERR_UNSUPPORTED_CHECKSUM_BASE -11
#define HANDYID_ERR_UNSUPPORTED_CHECKSUM_VERSION -12
#define HANDYID_ERR_UNKNOWN_FORMAT_VERSION -13
#define HANDYID_ERR_PROFILE_REQUIRED -14
#define HANDYID_ERR_UNKNOWN_KEY_ID -15
#define HANDYID_ERR_INVALID_PROFILE -16
#define HANDYID_ERR_READABILITY_VIOLATION -17
#define HANDYID_ERR_INVALID_READABILITY -18
#define HANDYID_ERR_READABILITY_CAPACITY -19
#define HANDYID_ERR_CHECKSUM_NOT_ENABLED -20
#define HANDYID_ERR_INVALID_STRUCTURED_SEED -21
#define HANDYID_ERR_UNSUPPORTED_SEED_VERSION -22
#define HANDYID_ERR_UNSUPPORTED_ENCODING_ALGORITHM -23
#define HANDYID_ERR_STRUCTURED_SEED_HASH_MISMATCH -24
#define HANDYID_ERR_UNSUPPORTED_SEED_CONFIG_FIELD -25
#define HANDYID_ERR_STRUCTURED_SEED_OPTIONS_CONFLICT -26
#define HANDYID_ERR_INVALID_ENHANCED_PROFILE -27
#define HANDYID_ERR_INVALID_MASTER_SEED -28
#define HANDYID_ERR_SIGNATURE_VERIFICATION_FAILED -29
#define HANDYID_ERR_TRUSTED_PUBLIC_KEY_REQUIRED -30
#define HANDYID_ERR_INVALID_PRIVATE_KEY -31
#define HANDYID_ERR_INVALID_PUBLIC_KEY -32
#define HANDYID_ERR_UNSUPPORTED_SIGNATURE_ALGORITHM -33
#define HANDYID_ERR_UNSUPPORTED_SIGNATURE_VERSION -34
#define HANDYID_ERR_MALFORMED_SIGNATURE_BLOCK -35
#define HANDYID_ERR_CAPACITY_OVERFLOW -36
#define HANDYID_ERR_CRYPTOGRAPHIC_SEED_REQUIRED -37
#define HANDYID_ERR_CRYPTOGRAPHIC_DOMAIN -38
#define HANDYID_ERR_UNSUPPORTED_CRYPTOGRAPHIC_SUITE -39
*/
import "C"

import (
	"encoding/json"
	"errors"
	"unsafe"

	"github.com/FachengG/handyid"
)

const (
	statusOK                            = C.int(0)
	statusInvalidSeed                   = C.int(-1)
	statusExhausted                     = C.int(-2)
	statusInvalidCode                   = C.int(-3)
	statusBufferTooSmall                = C.int(-4)
	statusInternal                      = C.int(-5)
	statusInvalidAlphabet               = C.int(-6)
	statusInvalidLength                 = C.int(-7)
	statusChecksumMismatch              = C.int(-8)
	statusInvalidCharacter              = C.int(-9)
	statusUnsupportedChecksumBase       = C.int(-11)
	statusUnsupportedChecksumVersion    = C.int(-12)
	statusUnknownFormatVersion          = C.int(-13)
	statusProfileRequired               = C.int(-14)
	statusUnknownKeyID                  = C.int(-15)
	statusInvalidProfile                = C.int(-16)
	statusReadabilityViolation          = C.int(-17)
	statusInvalidReadability            = C.int(-18)
	statusReadabilityCapacity           = C.int(-19)
	statusChecksumNotEnabled            = C.int(-20)
	statusInvalidStructuredSeed         = C.int(-21)
	statusUnsupportedSeedVersion        = C.int(-22)
	statusUnsupportedEncodingAlgorithm  = C.int(-23)
	statusStructuredSeedHashMismatch    = C.int(-24)
	statusUnsupportedSeedConfigField    = C.int(-25)
	statusStructuredSeedOptionsConflict = C.int(-26)
	statusInvalidEnhancedProfile        = C.int(-27)
	statusInvalidMasterSeed             = C.int(-28)
	statusSignatureVerificationFailed   = C.int(-29)
	statusTrustedPublicKeyRequired      = C.int(-30)
	statusInvalidPrivateKey             = C.int(-31)
	statusInvalidPublicKey              = C.int(-32)
	statusUnsupportedSignatureAlgorithm = C.int(-33)
	statusUnsupportedSignatureVersion   = C.int(-34)
	statusMalformedSignatureBlock       = C.int(-35)
	statusCapacityOverflow              = C.int(-36)
	statusCryptographicSeedRequired     = C.int(-37)
	statusCryptographicDomain           = C.int(-38)
	statusUnsupportedCryptographicSuite = C.int(-39)
)

func main() {}

func goString(ptr *C.char) (string, bool) {
	if ptr == nil {
		return "", false
	}
	return C.GoString(ptr), true
}

func statusFor(err error) C.int {
	// CodeError synthetically matches ErrInvalidCode in addition to its
	// specific kind sentinel; classify the underlying legacy cause so feature
	// statuses (checksum, readability, length, character) stay unchanged.
	var codeErr *handyid.CodeError
	if errors.As(err, &codeErr) && codeErr != nil {
		if cause := codeErr.Unwrap(); cause != nil {
			err = cause
		}
	}
	switch {
	case err == nil:
		return statusOK
	case errors.Is(err, handyid.ErrInvalidSeed):
		return statusInvalidSeed
	case errors.Is(err, handyid.ErrExhausted):
		return statusExhausted
	case errors.Is(err, handyid.ErrInvalidCode):
		return statusInvalidCode
	case errors.Is(err, handyid.ErrInvalidAlphabet):
		return statusInvalidAlphabet
	case errors.Is(err, handyid.ErrInvalidLength):
		return statusInvalidLength
	case errors.Is(err, handyid.ErrChecksumMismatch):
		return statusChecksumMismatch
	case errors.Is(err, handyid.ErrInvalidCharacter):
		return statusInvalidCharacter
	case errors.Is(err, handyid.ErrUnsupportedChecksumBase):
		return statusUnsupportedChecksumBase
	case errors.Is(err, handyid.ErrUnsupportedChecksumVersion):
		return statusUnsupportedChecksumVersion
	case errors.Is(err, handyid.ErrUnknownFormatVersion):
		return statusUnknownFormatVersion
	case errors.Is(err, handyid.ErrProfileRequired):
		return statusProfileRequired
	case errors.Is(err, handyid.ErrUnknownKeyID):
		return statusUnknownKeyID
	case errors.Is(err, handyid.ErrInvalidProfile):
		return statusInvalidProfile
	case errors.Is(err, handyid.ErrReadabilityViolation):
		return statusReadabilityViolation
	case errors.Is(err, handyid.ErrInvalidReadability):
		return statusInvalidReadability
	case errors.Is(err, handyid.ErrReadabilityCapacity):
		return statusReadabilityCapacity
	case errors.Is(err, handyid.ErrChecksumNotEnabled):
		return statusChecksumNotEnabled
	case errors.Is(err, handyid.ErrInvalidStructuredSeed):
		return statusInvalidStructuredSeed
	case errors.Is(err, handyid.ErrUnsupportedSeedVersion):
		return statusUnsupportedSeedVersion
	case errors.Is(err, handyid.ErrUnsupportedEncodingAlgorithm):
		return statusUnsupportedEncodingAlgorithm
	case errors.Is(err, handyid.ErrStructuredSeedHashMismatch):
		return statusStructuredSeedHashMismatch
	case errors.Is(err, handyid.ErrUnsupportedSeedConfigField):
		return statusUnsupportedSeedConfigField
	case errors.Is(err, handyid.ErrStructuredSeedOptionsConflict):
		return statusStructuredSeedOptionsConflict
	case errors.Is(err, handyid.ErrInvalidEnhancedProfile):
		return statusInvalidEnhancedProfile
	case errors.Is(err, handyid.ErrInvalidMasterSeed):
		return statusInvalidMasterSeed
	case errors.Is(err, handyid.ErrSignatureVerificationFailed):
		return statusSignatureVerificationFailed
	case errors.Is(err, handyid.ErrTrustedPublicKeyRequired):
		return statusTrustedPublicKeyRequired
	case errors.Is(err, handyid.ErrInvalidPrivateKey):
		return statusInvalidPrivateKey
	case errors.Is(err, handyid.ErrInvalidPublicKey):
		return statusInvalidPublicKey
	case errors.Is(err, handyid.ErrUnsupportedSignatureAlgorithm):
		return statusUnsupportedSignatureAlgorithm
	case errors.Is(err, handyid.ErrUnsupportedSignatureVersion):
		return statusUnsupportedSignatureVersion
	case errors.Is(err, handyid.ErrMalformedSignatureBlock):
		return statusMalformedSignatureBlock
	case errors.Is(err, handyid.ErrCapacityOverflow):
		return statusCapacityOverflow
	case errors.Is(err, handyid.ErrCryptographicSeedRequired):
		return statusCryptographicSeedRequired
	case errors.Is(err, handyid.ErrCryptographicDomain):
		return statusCryptographicDomain
	case errors.Is(err, handyid.ErrUnsupportedCryptographicSuite):
		return statusUnsupportedCryptographicSuite
	default:
		return statusInternal
	}
}

// writeCString copies value plus a NUL terminator into out. It never writes
// past outLen bytes and returns -4 when out is NULL or too small.
func writeCString(out *C.char, outLen C.size_t, value string) C.int {
	if out == nil {
		return statusBufferTooSmall
	}
	needed := uint64(len(value)) + 1
	if uint64(outLen) < needed {
		return statusBufferTooSmall
	}
	dst := (*[1 << 30]byte)(unsafe.Pointer(out))[: len(value)+1 : len(value)+1]
	copy(dst, value)
	dst[len(value)] = 0
	return statusOK
}

// newGeneratorWithOptions builds a generator from C seed, optional alphabet,
// and optional length bounds (0 selects the default 4..12).
func newGeneratorWithOptions(seed, alphabet *C.char, minLength, maxLength C.int) (*handyid.Generator, C.int) {
	seedValue, ok := goString(seed)
	if !ok {
		return nil, statusInvalidSeed
	}
	options := handyid.Options{
		MinLength: int(minLength),
		MaxLength: int(maxLength),
	}
	if alphabet != nil {
		options.Alphabet = C.GoString(alphabet)
	}
	generator, err := handyid.NewWithOptions(seedValue, options)
	if err != nil {
		return nil, statusFor(err)
	}
	return generator, statusOK
}

func newGenerator(seed, alphabet *C.char) (*handyid.Generator, C.int) {
	return newGeneratorWithOptions(seed, alphabet, 0, 0)
}

func encodeWithOptions(seed, alphabet *C.char, minLength, maxLength C.int, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	generator, status := newGeneratorWithOptions(seed, alphabet, minLength, maxLength)
	if status != statusOK {
		return status
	}
	code, err := generator.EncodeSlot(int64(slot))
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, code)
}

func encodeWith(seed, alphabet *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	return encodeWithOptions(seed, alphabet, 0, 0, slot, out, outLen)
}

func decodeWithOptions(seed, alphabet *C.char, minLength, maxLength C.int, code *C.char, slotOut *C.longlong) C.int {
	generator, status := newGeneratorWithOptions(seed, alphabet, minLength, maxLength)
	if status != statusOK {
		return status
	}
	codeValue, ok := goString(code)
	if !ok {
		return statusInvalidCode
	}
	slot, err := generator.DecodeSlot(codeValue)
	if err != nil {
		return statusFor(err)
	}
	if slotOut != nil {
		*slotOut = C.longlong(slot)
	}
	return statusOK
}

func decodeWith(seed, alphabet, code *C.char, slotOut *C.longlong) C.int {
	return decodeWithOptions(seed, alphabet, 0, 0, code, slotOut)
}

func validateWithOptions(seed, alphabet *C.char, minLength, maxLength C.int, input *C.char, trim C.int, slotOut *C.longlong, normalizedOut *C.char, normalizedLen C.size_t) C.int {
	generator, status := newGeneratorWithOptions(seed, alphabet, minLength, maxLength)
	if status != statusOK {
		return status
	}
	inputValue, ok := goString(input)
	if !ok {
		inputValue = ""
	}
	candidate := inputValue
	if trim != 0 {
		candidate = handyid.Normalize(inputValue)
	}
	if normalizedOut != nil {
		if status := writeCString(normalizedOut, normalizedLen, candidate); status != statusOK {
			return status
		}
	}
	slot, err := generator.DecodeSlot(candidate)
	if err != nil {
		return statusFor(err)
	}
	if slotOut != nil {
		*slotOut = C.longlong(slot)
	}
	return statusOK
}

func validateWith(seed, alphabet, input *C.char, trim C.int, slotOut *C.longlong, normalizedOut *C.char, normalizedLen C.size_t) C.int {
	return validateWithOptions(seed, alphabet, 0, 0, input, trim, slotOut, normalizedOut, normalizedLen)
}

func alphabetWithOptions(seed, alphabet *C.char, minLength, maxLength C.int, out *C.char, outLen C.size_t) C.int {
	generator, status := newGeneratorWithOptions(seed, alphabet, minLength, maxLength)
	if status != statusOK {
		return status
	}
	return writeCString(out, outLen, generator.Alphabet())
}

func alphabetWith(seed, alphabet *C.char, out *C.char, outLen C.size_t) C.int {
	return alphabetWithOptions(seed, alphabet, 0, 0, out, outLen)
}

func totalSlotsForOptions(alphabet *C.char, minLength, maxLength C.int, totalOut *C.longlong) C.int {
	custom := ""
	if alphabet != nil {
		custom = C.GoString(alphabet)
	}
	total, err := handyid.CapacityForOptions(handyid.Options{
		Alphabet:  custom,
		MinLength: int(minLength),
		MaxLength: int(maxLength),
	})
	if err != nil {
		return statusFor(err)
	}
	if totalOut != nil {
		*totalOut = C.longlong(total)
	}
	return statusOK
}

// handyid_format_version returns the frozen algorithm version (1).
//
//export handyid_format_version
func handyid_format_version() C.int {
	return C.int(handyid.FormatVersion)
}

// handyid_min_length returns the minimum code length (4).
//
//export handyid_min_length
func handyid_min_length() C.int {
	return C.int(handyid.MinLength)
}

// handyid_max_length returns the maximum code length (12).
//
//export handyid_max_length
func handyid_max_length() C.int {
	return C.int(handyid.MaxLength)
}

// handyid_total_slots returns the slot capacity of the default alphabet.
//
//export handyid_total_slots
func handyid_total_slots() C.longlong {
	return C.longlong(handyid.TotalSlots)
}

// handyid_total_slots_for_alphabet computes the slot capacity for an optional
// custom alphabet and stores it in total_out. A NULL or empty alphabet selects
// the default alphabet. It returns HANDYID_OK (0),
// HANDYID_ERR_INVALID_ALPHABET (-6), or HANDYID_ERR_INTERNAL (-5).
//
//export handyid_total_slots_for_alphabet
func handyid_total_slots_for_alphabet(alphabet *C.char, totalOut *C.longlong) C.int {
	return totalSlotsForOptions(alphabet, 0, 0, totalOut)
}

// handyid_validate_seed returns 1 for a valid seed: a non-blank plain seed
// (used verbatim) or a valid Structured Seed. Malformed Structured Seed
// shapes return 0.
//
//export handyid_validate_seed
func handyid_validate_seed(seed *C.char) C.int {
	seedValue, ok := goString(seed)
	if !ok || handyid.ValidateSeed(seedValue) != nil {
		return 0
	}
	return 1
}

// handyid_base_alphabet writes the shared default alphabet to out and returns
// HANDYID_OK, or HANDYID_ERR_BUFFER_TOO_SMALL (-4).
//
//export handyid_base_alphabet
func handyid_base_alphabet(out *C.char, outLen C.size_t) C.int {
	return writeCString(out, outLen, handyid.BaseAlphabet)
}

// handyid_alphabet writes the seed-shuffled default alphabet to out.
//
//export handyid_alphabet
func handyid_alphabet(seed *C.char, out *C.char, outLen C.size_t) C.int {
	return alphabetWith(seed, nil, out, outLen)
}

// handyid_shuffled_alphabet writes the seed-shuffled alphabet for an optional
// custom alphabet to out. A NULL or empty alphabet selects the default.
//
//export handyid_shuffled_alphabet
func handyid_shuffled_alphabet(seed *C.char, alphabet *C.char, out *C.char, outLen C.size_t) C.int {
	return alphabetWith(seed, alphabet, out, outLen)
}

// handyid_encode writes the 4..12 character code for slot using the default
// alphabet into out.
//
//export handyid_encode
func handyid_encode(seed *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	return encodeWith(seed, nil, slot, out, outLen)
}

// handyid_encode_with_alphabet writes the code for slot using an optional
// custom alphabet into out. A NULL or empty alphabet selects the default.
//
//export handyid_encode_with_alphabet
func handyid_encode_with_alphabet(seed *C.char, alphabet *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	return encodeWith(seed, alphabet, slot, out, outLen)
}

// handyid_decode reverses code under seed using the default alphabet, writing
// the 1-based slot to slot_out when non-NULL.
//
//export handyid_decode
func handyid_decode(seed *C.char, code *C.char, slotOut *C.longlong) C.int {
	return decodeWith(seed, nil, code, slotOut)
}

// handyid_decode_with_alphabet reverses code under seed and an optional custom
// alphabet. A NULL or empty alphabet selects the default.
//
//export handyid_decode_with_alphabet
func handyid_decode_with_alphabet(seed *C.char, alphabet *C.char, code *C.char, slotOut *C.longlong) C.int {
	return decodeWith(seed, alphabet, code, slotOut)
}

// handyid_validate checks input under seed with the default alphabet. When
// trim is non-zero, surrounding whitespace is removed first (case preserved).
//
//export handyid_validate
func handyid_validate(seed *C.char, input *C.char, trim C.int, slotOut *C.longlong, normalizedOut *C.char, normalizedLen C.size_t) C.int {
	return validateWith(seed, nil, input, trim, slotOut, normalizedOut, normalizedLen)
}

// handyid_validate_with_alphabet is like handyid_validate with an optional
// custom alphabet. A NULL or empty alphabet selects the default.
//
//export handyid_validate_with_alphabet
func handyid_validate_with_alphabet(seed *C.char, alphabet *C.char, input *C.char, trim C.int, slotOut *C.longlong, normalizedOut *C.char, normalizedLen C.size_t) C.int {
	return validateWith(seed, alphabet, input, trim, slotOut, normalizedOut, normalizedLen)
}

// handyid_normalize writes input with surrounding whitespace trimmed to out.
//
//export handyid_normalize
func handyid_normalize(input *C.char, out *C.char, outLen C.size_t) C.int {
	inputValue, ok := goString(input)
	if !ok {
		inputValue = ""
	}
	return writeCString(out, outLen, handyid.Normalize(inputValue))
}

// handyid_valid_code returns 1 when code is 4..12 characters from the default
// alphabet, and 0 otherwise.
//
//export handyid_valid_code
func handyid_valid_code(code *C.char) C.int {
	codeValue, ok := goString(code)
	if !ok || !handyid.ValidCode(codeValue) {
		return 0
	}
	return 1
}

// handyid_total_slots_for_options computes slot capacity for optional custom
// alphabet and length bounds (0 selects defaults), writing it to total_out.
//
//export handyid_total_slots_for_options
func handyid_total_slots_for_options(alphabet *C.char, minLength, maxLength C.int, totalOut *C.longlong) C.int {
	return totalSlotsForOptions(alphabet, minLength, maxLength, totalOut)
}

// handyid_shuffled_alphabet_with_options writes the seed-shuffled alphabet for
// optional custom alphabet and length bounds.
//
//export handyid_shuffled_alphabet_with_options
func handyid_shuffled_alphabet_with_options(seed, alphabet *C.char, minLength, maxLength C.int, out *C.char, outLen C.size_t) C.int {
	return alphabetWithOptions(seed, alphabet, minLength, maxLength, out, outLen)
}

// handyid_encode_with_options writes the code for slot using optional custom
// alphabet and length bounds.
//
//export handyid_encode_with_options
func handyid_encode_with_options(seed, alphabet *C.char, minLength, maxLength C.int, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	return encodeWithOptions(seed, alphabet, minLength, maxLength, slot, out, outLen)
}

// handyid_decode_with_options reverses a code using optional custom alphabet
// and length bounds.
//
//export handyid_decode_with_options
func handyid_decode_with_options(seed, alphabet *C.char, minLength, maxLength C.int, code *C.char, slotOut *C.longlong) C.int {
	return decodeWithOptions(seed, alphabet, minLength, maxLength, code, slotOut)
}

// handyid_validate_with_options validates and reverses an input using optional
// custom alphabet and length bounds.
//
//export handyid_validate_with_options
func handyid_validate_with_options(seed, alphabet *C.char, minLength, maxLength C.int, input *C.char, trim C.int, slotOut *C.longlong, normalizedOut *C.char, normalizedLen C.size_t) C.int {
	return validateWithOptions(seed, alphabet, minLength, maxLength, input, trim, slotOut, normalizedOut, normalizedLen)
}

// --- Optional feature exports (single format v1) ---

func cStringOrEmpty(value *C.char) string {
	text, ok := goString(value)
	if !ok {
		return ""
	}
	return text
}

// featureOptions builds handyid.Options from the shared C arguments and the
// optional settings JSON document.
func featureOptions(alphabet *C.char, minLength, maxLength C.int, settings *C.char) (handyid.Options, C.int) {
	options := handyid.Options{
		Alphabet:  cStringOrEmpty(alphabet),
		MinLength: int(minLength),
		MaxLength: int(maxLength),
	}
	settingsText, _ := goString(settings)
	parsed, err := handyid.ParseFeatureSettingsJSON(settingsText)
	if err != nil {
		return handyid.Options{}, statusFor(err)
	}
	options.Enhanced = parsed.Enhanced
	options.Cryptographic = parsed.Cryptographic
	options.Checksum = parsed.Checksum
	options.Readability = parsed.Readability
	return options, statusOK
}

// handyid_checksum_default_version returns the default checksum version (1).
//
//export handyid_checksum_default_version
func handyid_checksum_default_version() C.int {
	return C.int(handyid.ChecksumVersion1)
}

// handyid_checksum_width returns the checksum width (1) when enabled.
//
//export handyid_checksum_width
func handyid_checksum_width() C.int {
	return C.int(handyid.ChecksumWidth)
}

// handyid_capacity_for_options computes capacity for optional features. The
// settings JSON document holds {"checksum":{"enabled":true,...},
// "readability":{"enabled":true,...}}. Empty settings disables all features
// and equals the original v1 capacity. min_length/max_length are total lengths
// (including checksum when enabled); 0 selects defaults 4/12.
//
//export handyid_capacity_for_options
func handyid_capacity_for_options(alphabet *C.char, minLength, maxLength C.int, settings *C.char, totalOut *C.longlong) C.int {
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	total, err := handyid.CapacityForOptions(options)
	if err != nil {
		return statusFor(err)
	}
	if totalOut != nil {
		*totalOut = C.longlong(total)
	}
	return statusOK
}

// handyid_shuffled_alphabet_with_features writes the seed-shuffled alphabet
// for the given configuration (the shuffle algorithm itself is unchanged).
//
//export handyid_shuffled_alphabet_with_features
func handyid_shuffled_alphabet_with_features(seed, alphabet *C.char, minLength, maxLength C.int, settings *C.char, out *C.char, outLen C.size_t) C.int {
	seedValue, _ := goString(seed)
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	generator, err := handyid.NewWithOptions(seedValue, options)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, generator.Alphabet())
}

// handyid_encode_with_features writes the code for a 1-based int64 slot with
// optional features enabled through the settings JSON document.
//
//export handyid_encode_with_features
func handyid_encode_with_features(seed, alphabet *C.char, minLength, maxLength C.int, settings *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	seedValue, _ := goString(seed)
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	generator, err := handyid.NewWithOptions(seedValue, options)
	if err != nil {
		return statusFor(err)
	}
	code, err := generator.EncodeSlot(int64(slot))
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, code)
}

// handyid_decode_with_features reverses a code using optional features.
//
//export handyid_decode_with_features
func handyid_decode_with_features(seed, alphabet *C.char, minLength, maxLength C.int, settings *C.char, code *C.char, slotOut *C.longlong) C.int {
	seedValue, _ := goString(seed)
	codeValue, ok := goString(code)
	if !ok {
		return statusInvalidCode
	}
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	generator, err := handyid.NewWithOptions(seedValue, options)
	if err != nil {
		return statusFor(err)
	}
	slot, err := generator.DecodeSlot(codeValue)
	if err != nil {
		return statusFor(err)
	}
	if slotOut != nil {
		*slotOut = C.longlong(slot)
	}
	return statusOK
}

// handyid_validate_code_with_features validates length, alphabet, and any
// enabled checksum/readability rules without a seed.
//
//export handyid_validate_code_with_features
func handyid_validate_code_with_features(code, alphabet *C.char, minLength, maxLength C.int, settings *C.char) C.int {
	codeValue, ok := goString(code)
	if !ok {
		return statusInvalidCharacter
	}
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	_, err := handyid.ValidateCode(codeValue, options)
	if err != nil {
		return statusFor(err)
	}
	return statusOK
}

// handyid_validate_checksum validates only the checksum-enabled layout and
// checksum character without a seed. Returns HANDYID_ERR_CHECKSUM_NOT_ENABLED
// (-20) when checksum is not enabled in settings.
//
//export handyid_validate_checksum
func handyid_validate_checksum(code, alphabet *C.char, minLength, maxLength C.int, settings *C.char) C.int {
	codeValue, ok := goString(code)
	if !ok {
		return statusInvalidCharacter
	}
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	_, err := handyid.ValidateChecksum(codeValue, options)
	if err != nil {
		return statusFor(err)
	}
	return statusOK
}

// handyid_suggest_corrections_json writes the JSON-encoded CorrectionResult.
// The settings JSON document selects optional features. expected_length is 0
// or the expected total code length; include_non_adjacent enables the
// heuristic non-adjacent swap candidates.
//
//export handyid_suggest_corrections_json
func handyid_suggest_corrections_json(input, alphabet *C.char, minLength, maxLength C.int, settings *C.char, expectedLength, includeNonAdjacent C.int, out *C.char, outLen C.size_t) C.int {
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	result, err := handyid.SuggestCorrections(cStringOrEmpty(input), handyid.CorrectionOptions{
		Options:            options,
		ExpectedLength:     int(expectedLength),
		IncludeNonAdjacent: includeNonAdjacent != 0,
	})
	if err != nil {
		return statusFor(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return statusInternal
	}
	return writeCString(out, outLen, string(encoded))
}

// handyid_profile_active_key_id writes the profile file's active_key_id.
//
//export handyid_profile_active_key_id
func handyid_profile_active_key_id(path *C.char, out *C.char, outLen C.size_t) C.int {
	pathValue, ok := goString(path)
	if !ok {
		return statusInvalidProfile
	}
	store, err := handyid.LoadSeedProfiles(pathValue)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, store.ActiveKeyID())
}

// handyid_profile_encode encodes an int64 slot using the explicit key_id
// profile from a local JSON profile file.
//
//export handyid_profile_encode
func handyid_profile_encode(path, keyID *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	pathValue, okPath := goString(path)
	keyIDValue, okKey := goString(keyID)
	if !okPath || !okKey {
		return statusInvalidProfile
	}
	store, err := handyid.LoadSeedProfiles(pathValue)
	if err != nil {
		return statusFor(err)
	}
	code, err := store.EncodeWithKeyID(keyIDValue, int64(slot))
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, code)
}

// handyid_profile_decode decodes code using an explicit key_id profile and an
// explicit format version (currently only 1).
//
//export handyid_profile_decode
func handyid_profile_decode(path, keyID *C.char, formatVersion C.int, code *C.char, slotOut *C.longlong) C.int {
	pathValue, okPath := goString(path)
	keyIDValue, okKey := goString(keyID)
	codeValue, okCode := goString(code)
	if !okPath || !okKey || !okCode {
		return statusInvalidProfile
	}
	store, err := handyid.LoadSeedProfiles(pathValue)
	if err != nil {
		return statusFor(err)
	}
	slot, err := store.DecodeWithFormatVersion(int(formatVersion), keyIDValue, codeValue)
	if err != nil {
		return statusFor(err)
	}
	if slotOut != nil {
		*slotOut = C.longlong(slot)
	}
	return statusOK
}

// --- Structured Seed exports ---

// handyid_seed_structure builds a Structured Seed from user-supplied random
// material and the given encoding/feature configuration.
//
//export handyid_seed_structure
func handyid_seed_structure(randomMaterial, alphabet *C.char, minLength, maxLength C.int, settings *C.char, out *C.char, outLen C.size_t) C.int {
	material, ok := goString(randomMaterial)
	if !ok {
		return statusInvalidSeed
	}
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	seed, err := handyid.StructureSeed(material, options)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, seed.String())
}

// handyid_seed_generate creates a Structured Seed using CSPRNG random
// material (256 bits) and the given configuration.
//
//export handyid_seed_generate
func handyid_seed_generate(alphabet *C.char, minLength, maxLength C.int, settings *C.char, out *C.char, outLen C.size_t) C.int {
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	seed, err := handyid.GenerateStructuredSeed(options)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, seed.String())
}

// handyid_seed_migrate converts a legacy seed string into a Structured Seed
// preserving its exact random material and applying the supplied configuration.
//
//export handyid_seed_migrate
func handyid_seed_migrate(legacySeed, alphabet *C.char, minLength, maxLength C.int, settings *C.char, out *C.char, outLen C.size_t) C.int {
	legacy, ok := goString(legacySeed)
	if !ok {
		return statusInvalidSeed
	}
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	seed, err := handyid.MigrateLegacySeed(legacy, options)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, seed.String())
}

// handyid_seed_inspect_json writes a JSON description of a legacy or
// Structured Seed without revealing random material.
//
//export handyid_seed_inspect_json
func handyid_seed_inspect_json(value *C.char, out *C.char, outLen C.size_t) C.int {
	text, ok := goString(value)
	if !ok {
		return statusInvalidStructuredSeed
	}
	parsed, err := handyid.ParseSeed(text)
	if err != nil {
		return statusFor(err)
	}
	if parsed.Kind == handyid.SeedKindLegacy {
		encoded, err := json.Marshal(map[string]interface{}{
			"kind":     string(handyid.SeedKindLegacy),
			"legacy":   true,
			"encoding": "v1",
		})
		if err != nil {
			return statusInternal
		}
		return writeCString(out, outLen, string(encoded))
	}
	inspect, err := parsed.Structured.InspectJSON()
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, inspect)
}

// handyid_seed_encode encodes an int64 slot using the configuration and
// random material stored in a Structured Seed.
//
//export handyid_seed_encode
func handyid_seed_encode(structuredSeed *C.char, slot C.longlong, out *C.char, outLen C.size_t) C.int {
	text, ok := goString(structuredSeed)
	if !ok {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(text)
	if err != nil {
		return statusFor(err)
	}
	generator, err := seed.Generator()
	if err != nil {
		return statusFor(err)
	}
	code, err := generator.EncodeSlot(int64(slot))
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, code)
}

// handyid_seed_decode decodes a code using the configuration and random
// material stored in a Structured Seed.
//
//export handyid_seed_decode
func handyid_seed_decode(structuredSeed, code *C.char, slotOut *C.longlong) C.int {
	text, ok := goString(structuredSeed)
	codeText, okCode := goString(code)
	if !ok || !okCode {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(text)
	if err != nil {
		return statusFor(err)
	}
	generator, err := seed.Generator()
	if err != nil {
		return statusFor(err)
	}
	slot, err := generator.DecodeSlot(codeText)
	if err != nil {
		return statusFor(err)
	}
	if slotOut != nil {
		*slotOut = C.longlong(slot)
	}
	return statusOK
}

// handyid_seed_validate validates a code against a Structured Seed's stored
// configuration without returning a slot.
//
//export handyid_seed_validate
func handyid_seed_validate(structuredSeed, code *C.char) C.int {
	text, ok := goString(structuredSeed)
	codeText, okCode := goString(code)
	if !ok || !okCode {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(text)
	if err != nil {
		return statusFor(err)
	}
	if _, err := handyid.ValidateCode(codeText, seed.Options()); err != nil {
		return statusFor(err)
	}
	return statusOK
}

// --- Optional Ed25519 Structured Seed signature exports ---

// handyid_seed_keygen generates an Ed25519 key pair and writes the public and
// private keys as canonical base64url strings. Private keys are only returned
// through this explicit operation and are never stored in Structured Seeds.
//
//export handyid_seed_keygen
func handyid_seed_keygen(publicOut *C.char, publicLen C.size_t, privateOut *C.char, privateLen C.size_t) C.int {
	publicKey, privateKey, err := handyid.GenerateEd25519KeyPair()
	if err != nil {
		return statusFor(err)
	}
	publicText, err := handyid.EncodeEd25519PublicKey(publicKey)
	if err != nil {
		return statusFor(err)
	}
	privateText, err := handyid.EncodeEd25519PrivateKey(privateKey)
	if err != nil {
		return statusFor(err)
	}
	if status := writeCString(publicOut, publicLen, publicText); status != statusOK {
		return status
	}
	return writeCString(privateOut, privateLen, privateText)
}

// handyid_seed_sign signs a Structured Seed with an Ed25519 private key
// (base64url) and writes the signed seed string with a fifth signature block.
//
//export handyid_seed_sign
func handyid_seed_sign(seedText, privateKeyText, keyID *C.char, out *C.char, outLen C.size_t) C.int {
	value, okSeed := goString(seedText)
	privateText, okKey := goString(privateKeyText)
	if !okSeed || !okKey {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(value)
	if err != nil {
		return statusFor(err)
	}
	privateKey, err := handyid.ParseEd25519PrivateKey(privateText)
	if err != nil {
		return statusFor(err)
	}
	keyIDValue, _ := goString(keyID)
	signed, err := seed.SignEd25519(privateKey, keyIDValue)
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, signed.String())
}

// handyid_seed_verify_json verifies the optional signature block using an
// optional trusted Ed25519 public key (base64url) and writes a JSON
// SignatureVerification object (state, signed, verified, algorithm, version,
// key_id, reason).
//
//export handyid_seed_verify_json
func handyid_seed_verify_json(seedText, publicKeyText *C.char, out *C.char, outLen C.size_t) C.int {
	value, okSeed := goString(seedText)
	if !okSeed {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(value)
	if err != nil {
		return statusFor(err)
	}
	publicText, _ := goString(publicKeyText)
	var publicKey []byte
	if publicText != "" {
		parsed, err := handyid.ParseEd25519PublicKey(publicText)
		if err != nil {
			return statusFor(err)
		}
		publicKey = parsed
	}
	verification, verifyErr := seed.VerifySignature(publicKey)
	encoded, err := json.Marshal(verification)
	if err != nil {
		return statusInternal
	}
	if status := writeCString(out, outLen, string(encoded)); status != statusOK {
		return status
	}
	if verifyErr != nil {
		return statusFor(verifyErr)
	}
	return statusOK
}

// handyid_seed_remove_signature explicitly removes the signature block from a
// Structured Seed while preserving its core, Master Seed, and configuration.
//
//export handyid_seed_remove_signature
func handyid_seed_remove_signature(seedText *C.char, out *C.char, outLen C.size_t) C.int {
	value, ok := goString(seedText)
	if !ok {
		return statusInvalidStructuredSeed
	}
	seed, err := handyid.ParseStructuredSeed(value)
	if err != nil {
		return statusFor(err)
	}
	unsigned, err := seed.RemoveSignature()
	if err != nil {
		return statusFor(err)
	}
	return writeCString(out, outLen, unsigned.String())
}

// handyid_capacity_for_options_128 computes capacity for optional features and
// returns it as two int64 halves (High and Low). If the value fits int64,
// High is 0 and Low is the ordinary non-negative value. Values above 2^127-1
// return HANDYID_ERR_CAPACITY_OVERFLOW.
//
//export handyid_capacity_for_options_128
func handyid_capacity_for_options_128(alphabet *C.char, minLength, maxLength C.int, settings *C.char, highOut *C.longlong, lowOut *C.longlong) C.int {
	options, status := featureOptions(alphabet, minLength, maxLength, settings)
	if status != statusOK {
		return status
	}
	value, err := handyid.CapacityForOptions128(options)
	if err != nil {
		return statusFor(err)
	}
	if highOut != nil {
		*highOut = C.longlong(value.High)
	}
	if lowOut != nil {
		*lowOut = C.longlong(value.Low)
	}
	return statusOK
}
