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

// FuzzStructuredSeedParse ensures arbitrary seed-like strings can never panic
// the parser and that any accepted Structured Seed round-trips canonically,
// verifies its digest, and yields consistent Options/Generator state.
func FuzzStructuredSeedParse(f *testing.F) {
	seed, err := StructureSeed("0123456789abcdef0123456789abcdef", EnhancedOptions())
	if err != nil {
		f.Fatalf("seed setup: %v", err)
	}
	valid := seed.String()
	parts := strings.Split(valid, ".")
	for _, sample := range []string{
		"", "a.b", "rand.HIDSEED1.bad.hash", valid,
		valid + ".trailing", strings.Replace(valid, ".", "..", 1),
		parts[0] + "." + parts[1] + "." + parts[2] + "." + strings.Repeat("0", len(parts[3])),
	} {
		f.Add(sample)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		parsed, err := ParseStructuredSeed(input)
		if err != nil {
			return
		}
		if err := parsed.Verify(); err != nil {
			t.Fatalf("accepted seed %q failed Verify: %v", input, err)
		}
		if parsed.String() != input {
			t.Fatalf("accepted seed did not round-trip canonically: got %q want %q", parsed.String(), input)
		}
		_ = parsed.Configuration()
		_ = parsed.Options()
		_, _ = parsed.Generator()
	})
}

// FuzzFeatureSettingsJSON ensures arbitrary JSON-like settings never panic the
// parser and that valid parsed settings either construct a generator or return
// a controlled validation error.
func FuzzFeatureSettingsJSON(f *testing.F) {
	for _, sample := range []string{
		``, `{}`, `{"enhanced":true}`, `{"checksum":{"enabled":true,"version":1}}`,
		`{"readability":{"enabled":true,"max_consecutive_same":1}}`,
		`{"cryptographic":true}`, `{"signature":{"enabled":true,"length":4}}`,
		`{"signature":{"enabled":true,"length":0,"placement":"before_checksum"}}`,
		`{"signature":{"enabled":false}}`, `null`, `{"unknown":1}`,
	} {
		f.Add(sample)
	}
	f.Fuzz(func(t *testing.T, settings string) {
		if len(settings) > 4096 {
			t.Skip()
		}
		options, err := ParseFeatureSettingsJSON(settings)
		if err != nil {
			return
		}
		generator, err := NewWithOptions("fuzz-feature-settings-seed", options)
		if err != nil || generator == nil {
			return
		}
		// Constructing with a valid configuration must not panic on either an
		// unsigned or signature-configured encode call.
		_, _ = generator.EncodeSlot(1)
		if options.Signature != nil && options.Signature.Enabled {
			if _, err := generator.SignSlot(1, []byte("0123456789abcdef0123456789abcdef")); err != nil {
				// Exhausted/impossible readability combinations are controlled errors.
				if !errors.Is(err, ErrIDSignatureExhausted) && !errors.Is(err, ErrReadabilityCapacity) {
					if !errors.Is(err, ErrSignatureNotEnabled) && !errors.Is(err, ErrIDSignatureKeyRequired) {
						t.Fatalf("unexpected SignSlot error for valid parsed settings: %v", err)
					}
				}
			}
		}
	})
}

// FuzzSignedIDVerify ensures arbitrary signed-code inputs never panic
// verification and that any successful verification is consistent and
// repeatable.
func FuzzSignedIDVerify(f *testing.F) {
	key := []byte("0123456789abcdef0123456789abcdef")
	options := EnhancedOptions()
	options.Signature = &SignatureOptions{Enabled: true, Length: 4}
	generator, err := NewWithOptions("fuzz-signed-seed", options)
	if err != nil {
		f.Fatalf("signed setup: %v", err)
	}
	valid, err := generator.SignSlot(42, key)
	if err != nil {
		f.Fatalf("signed encode setup: %v", err)
	}
	for _, sample := range []string{valid, "", "y4PR", valid[:len(valid)-1], valid + "3", strings.Repeat("3", 200)} {
		f.Add(sample)
	}
	f.Fuzz(func(t *testing.T, code string) {
		if len(code) > 512 {
			t.Skip()
		}
		result, err := generator.VerifySignedID(code, key)
		if err != nil {
			if !errors.Is(err, ErrIDSignatureVerificationFailed) {
				t.Fatalf("unexpected VerifySignedID error for %q: %v", code, err)
			}
			return
		}
		if result.Code != code || result.Core != result.Unid+result.Checksum {
			t.Fatalf("inconsistent verified result for %q: %+v", code, result)
		}
		if result.Slot == nil || result.Slot.Sign() <= 0 || result.Slot.Cmp(generator.TotalSlotsBig()) > 0 {
			t.Fatalf("verified slot out of range for %q: %v", code, result.Slot)
		}
		again, err := generator.VerifySignedID(code, key)
		if err != nil || again.Slot.Cmp(result.Slot) != 0 || again.Tag != result.Tag {
			t.Fatalf("verification not deterministic for %q: %+v, %v", code, again, err)
		}
	})
}
