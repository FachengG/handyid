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
*/
import "C"

import (
	"errors"
	"unsafe"

	"github.com/FachengG/handyid"
)

const (
	statusOK              = C.int(0)
	statusInvalidSeed     = C.int(-1)
	statusExhausted       = C.int(-2)
	statusInvalidCode     = C.int(-3)
	statusBufferTooSmall  = C.int(-4)
	statusInternal        = C.int(-5)
	statusInvalidAlphabet = C.int(-6)
	statusInvalidLength   = C.int(-7)
)

func main() {}

func goString(ptr *C.char) (string, bool) {
	if ptr == nil {
		return "", false
	}
	return C.GoString(ptr), true
}

func statusFor(err error) C.int {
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

// handyid_validate_seed returns 1 when seed contains a non-whitespace
// character and 0 otherwise.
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
