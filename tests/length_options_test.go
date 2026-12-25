package handyid_test

import (
	"errors"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestConfigurableLengthBounds(t *testing.T) {
	generator, err := NewWithOptions("42", Options{MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	format := generator.Format()
	if format.MinLength != 2 || format.MaxLength != 4 {
		t.Fatalf("Format lengths = %d..%d, want 2..4", format.MinLength, format.MaxLength)
	}
	var expectedTotal int64
	capacity := int64(1)
	for i := 0; i < 2; i++ {
		capacity *= alphabetSize
	}
	for width := 2; width <= 4; width++ {
		expectedTotal += capacity
		capacity *= alphabetSize
	}
	if format.TotalSlots != expectedTotal {
		t.Fatalf("TotalSlots = %d, want %d", format.TotalSlots, expectedTotal)
	}
	seen := make(map[string]int64)
	offset := int64(0)
	capacity = alphabetSize * alphabetSize
	for width := 2; width <= 4; width++ {
		for _, slot := range []int64{offset + 1, offset + capacity} {
			code := mustEncode(t, generator, slot)
			if len(code) != width {
				t.Fatalf("slot %d code %q len=%d, want %d", slot, code, len(code), width)
			}
			if previous, ok := seen[code]; ok && previous != slot {
				t.Fatalf("duplicate code %q", code)
			}
			seen[code] = slot
			decoded, err := generator.DecodeSlot(code)
			if err != nil || decoded != slot {
				t.Fatalf("DecodeSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
			}
		}
		offset += capacity
		capacity *= alphabetSize
	}
	if offset != expectedTotal {
		t.Fatalf("offset = %d, want %d", offset, expectedTotal)
	}
	if _, err := generator.EncodeSlot(0); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot 0 err = %v", err)
	}
	if _, err := generator.EncodeSlot(expectedTotal + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot total+1 err = %v", err)
	}
	// Out-of-range length is rejected with the configured range in the message.
	_, err = generator.DecodeSlot("y4PR") // 4 chars, but not valid for this config? length 4 is allowed
	_ = err
	_, err = generator.DecodeSlot("y4PRX")
	if !errors.Is(err, ErrInvalidCode) || !strings.Contains(err.Error(), "2..4") {
		t.Fatalf("length error = %v, want 2..4 hint", err)
	}
	if generator.ValidCode("y") || generator.ValidCode("y4PRX") {
		t.Fatal("ValidCode accepted out-of-range length")
	}
	if !generator.ValidCode("y4") {
		t.Fatal("ValidCode rejected in-range length")
	}
	validator, err := NewValidatorWithOptions("42", Options{MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	code, slot, err := validator.ValidateInput("  " + seenCode(seen, 1) + " ")
	if err != nil || slot != 1 || code != seenCode(seen, 1) {
		t.Fatalf("ValidateInput = %q, %d, %v", code, slot, err)
	}
	// One-shot helpers honor options.
	oneShot, err := EncodeWithOptions("42", Options{MinLength: 2, MaxLength: 4}, 1)
	if err != nil || oneShot != seenCode(seen, 1) {
		t.Fatalf("EncodeWithOptions = %q, %v", oneShot, err)
	}
	if back, err := DecodeWithOptions("42", Options{MinLength: 2, MaxLength: 4}, oneShot); err != nil || back != 1 {
		t.Fatalf("DecodeWithOptions = %d, %v", back, err)
	}
}

func seenCode(seen map[string]int64, slot int64) string {
	for code, s := range seen {
		if s == slot {
			return code
		}
	}
	return ""
}

func TestConfigurableLengthsWithCustomAlphabet(t *testing.T) {
	options := Options{Alphabet: "0123456789ABCDEF", MinLength: 2, MaxLength: 4}
	generator, err := NewWithOptions("42", options)
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	const wantTotal = 16*16 + 16*16*16 + 16*16*16*16
	if got := generator.Format().TotalSlots; got != wantTotal {
		t.Fatalf("TotalSlots = %d, want %d", got, wantTotal)
	}
	if got, err := CapacityForOptions(options); err != nil || got != wantTotal {
		t.Fatalf("CapacityForOptions = %d, %v; want %d", got, err, wantTotal)
	}
	for _, slot := range []int64{1, 256, 257, 4352, 4353, wantTotal} {
		code := mustEncode(t, generator, slot)
		if decoded, err := generator.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("roundtrip %d %q -> %d, %v", slot, code, decoded, err)
		}
	}
	// Defaults can be overridden independently.
	partial, err := NewWithOptions("42", Options{MinLength: 2})
	if err != nil {
		t.Fatal(err)
	}
	if partial.Format().MinLength != 2 || partial.Format().MaxLength != MaxLength {
		t.Fatalf("partial options Format = %+v", partial.Format())
	}
}

func TestInvalidLengthBounds(t *testing.T) {
	cases := []Options{
		{MinLength: 5, MaxLength: 3},
		{MinLength: -1},
		{MaxLength: -1},
		{MinLength: -1, MaxLength: 4},
		{MinLength: 4, MaxLength: maxAllowedLength + 1},
		{MaxLength: 15}, // default 20-symbol alphabet with width 15 overflows round arithmetic
	}
	for _, options := range cases {
		generator, err := NewWithOptions("42", options)
		if !errors.Is(err, ErrInvalidLength) || generator != nil {
			t.Fatalf("NewWithOptions(%+v) = %v, %v; want nil, ErrInvalidLength", options, generator, err)
		}
	}
	// Base 37 with default lengths remains valid; extending past 12 overflows.
	if _, err := CapacityForAlphabet(printableAlphabet(37)); err != nil {
		t.Fatalf("base 37 default length: %v", err)
	}
	if _, err := CapacityForOptions(Options{Alphabet: printableAlphabet(37), MaxLength: 14}); !errors.Is(err, ErrInvalidLength) && !errors.Is(err, ErrInvalidAlphabet) {
		t.Fatalf("base 37 max length 14 err = %v, want invalid length/alphabet", err)
	}
	// Binary supports up to maxAllowedLength safely with a small computed total.
	binary, err := NewWithOptions("42", Options{Alphabet: "01", MinLength: 1, MaxLength: 32})
	if err != nil {
		t.Fatalf("binary 1..32: %v", err)
	}
	if got := binary.Format().TotalSlots; got != (int64(1)<<33)-2 {
		t.Fatalf("binary total = %d, want %d", got, (int64(1)<<33)-2)
	}
}
