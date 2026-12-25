package handyid_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

// FuzzEncodeDecodeRoundTrip asserts the core bijection invariant for arbitrary
// seeds and slots: valid slots produce in-range codes that decode back to the
// same slot, and out-of-range slots return ErrExhausted.
func FuzzEncodeDecodeRoundTrip(f *testing.F) {
	for _, seed := range []string{"handyid-example-a", "handyid-example-b", "fuzz-seed"} {
		for _, slot := range []int64{
			math.MinInt64, -1, 0, 1, 2, 42, 234256, 234257, 5387888,
			TotalSlots - 1, TotalSlots, TotalSlots + 1, math.MaxInt64,
		} {
			f.Add(seed, slot)
		}
	}
	f.Fuzz(func(t *testing.T, seed string, slot int64) {
		if len(seed) > 512 || ValidateSeed(seed) != nil {
			t.Skip()
		}
		generator := New(seed)
		code, err := generator.EncodeSlot(slot)
		if slot < 1 || slot > TotalSlots {
			if !errors.Is(err, ErrExhausted) {
				t.Fatalf("EncodeSlot(%d) err = %v, want ErrExhausted", slot, err)
			}
			if code != "" {
				t.Fatalf("EncodeSlot(%d) code = %q, want empty", slot, code)
			}
			return
		}
		if err != nil {
			t.Fatalf("EncodeSlot(%d) err = %v", slot, err)
		}
		if len(code) < MinLength || len(code) > MaxLength {
			t.Fatalf("EncodeSlot(%d) code %q length = %d", slot, code, len(code))
		}
		if !generator.ValidCode(code) || !ValidCode(code) {
			t.Fatalf("EncodeSlot(%d) code %q failed validation", slot, code)
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("DecodeSlot(EncodeSlot(%d)=%q) = %d, %v; want %d, nil", slot, code, decoded, err, slot)
		}
		oneShot, err := Encode(seed, slot)
		if err != nil || oneShot != code {
			t.Fatalf("Encode(%q, %d) = %q, %v; want %q", seed, slot, oneShot, err, code)
		}
	})
}

// FuzzDecodeSlot asserts that DecodeSlot never panics and that any successful
// decode is exactly reversible by EncodeSlot. Invalid codes always return
// ErrInvalidCode and slot 0.
func FuzzDecodeSlot(f *testing.F) {
	seeds := []string{"handyid-example-a", "handyid-example-b", "fuzz-seed"}
	codes := []string{
		"yDaJ", "jyaT", "3Tet", "y4PR", "faRy", "fnDTfahh3TRy",
		"", "a", "579", "579D", "579D0", "579D ", " 579D", "579D\n",
		"777778", "7777777777777", "éééé", "\x00\x00\x00\x00",
		strings.Repeat("5", 13),
	}
	for _, seed := range seeds {
		for _, code := range codes {
			f.Add(seed, code)
		}
	}
	f.Fuzz(func(t *testing.T, seed, code string) {
		if len(seed) > 512 || ValidateSeed(seed) != nil {
			t.Skip()
		}
		generator := New(seed)
		slot, err := generator.DecodeSlot(code)
		if err != nil {
			if !errors.Is(err, ErrInvalidCode) {
				t.Fatalf("DecodeSlot(%q) err = %v, want ErrInvalidCode", code, err)
			}
			if slot != 0 {
				t.Fatalf("DecodeSlot(%q) slot = %d on error, want 0", code, slot)
			}
			if generator.Validator().Valid(code) {
				t.Fatalf("validator.Valid(%q) = true for rejected code", code)
			}
			return
		}
		if slot < 1 || slot > TotalSlots {
			t.Fatalf("DecodeSlot(%q) = %d, outside [1, %d]", code, slot, TotalSlots)
		}
		if len(code) < MinLength || len(code) > MaxLength {
			t.Fatalf("DecodeSlot accepted %q with length %d", code, len(code))
		}
		if !generator.ValidCode(code) {
			t.Fatalf("DecodeSlot accepted %q but generator.ValidCode is false", code)
		}
		encoded, err := generator.EncodeSlot(slot)
		if err != nil || encoded != code {
			t.Fatalf("EncodeSlot(%d) = %q, %v; want original code %q", slot, encoded, err, code)
		}
		oneShotSlot, err := Decode(seed, code)
		if err != nil || oneShotSlot != slot {
			t.Fatalf("Decode(%q, %q) = %d, %v; want %d, nil", seed, code, oneShotSlot, err, slot)
		}
	})
}
