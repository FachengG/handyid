package handyid_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestBasicProfileBackwardsCompatibility(t *testing.T) {
	if BasicOptions() != (Options{}) {
		t.Fatalf("BasicOptions() = %+v, want zero Options", BasicOptions())
	}
	for _, seed := range []string{"42", "handyid-example-a", "handyid-format-v1-vector-seed"} {
		legacy := New(seed)
		basic, err := NewWithOptions(seed, BasicOptions())
		if err != nil {
			t.Fatal(err)
		}
		if basic.Format().Enhanced || basic.Format().ChecksumEnabled || basic.Format().ReadabilityEnabled {
			t.Fatalf("basic format = %+v", basic.Format())
		}
		for _, slot := range []int64{1, 2, 42, 8000, 8001, 160001} {
			want, err := legacy.EncodeSlot(slot)
			if err != nil {
				t.Fatal(err)
			}
			got, err := basic.EncodeSlot(slot)
			if err != nil || got != want {
				t.Fatalf("basic seed %q slot %d = %q, %v; want %q", seed, slot, got, err, want)
			}
		}
	}
}

func TestEnhancedProfileDefaultsAndContradictions(t *testing.T) {
	generator, err := NewWithOptions("enhanced-master", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	format := generator.Format()
	if !format.Enhanced || !format.ChecksumEnabled || format.ChecksumVersion != 1 ||
		!format.ReadabilityEnabled || format.MaxConsecutiveSame != 1 ||
		!format.CheckChecksumBoundary || format.MinLength != 4 || format.MaxLength != 16 {
		t.Fatalf("enhanced format = %+v", format)
	}
	// Contradictory settings are rejected explicitly.
	contradictions := []Options{
		{Enhanced: true, MinLength: 1, MaxLength: 4},
		{Enhanced: true, MinLength: 4, MaxLength: 17},
		{Enhanced: true, MinLength: 8, MaxLength: 6},
		{Enhanced: true, Checksum: &ChecksumOptions{Enabled: false}},
		{Enhanced: true, Checksum: &ChecksumOptions{Enabled: true, Version: 9}},
		{Enhanced: true, Readability: &ReadabilityOptions{Enabled: false}},
		{Enhanced: true, Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 2}},
		{Enhanced: true, Alphabet: "0123456789ABCDEF"},
	}
	for _, options := range contradictions {
		if _, err := NewWithOptions("enhanced-master", options); err == nil {
			t.Fatalf("contradictory Enhanced options accepted: %+v", options)
		}
	}
	// Explicit compatible settings are accepted.
	if _, err := NewWithOptions("enhanced-master", Options{
		Enhanced:  true,
		MinLength: 4, MaxLength: 16,
		Checksum: &ChecksumOptions{Enabled: true, Version: 1},
		Readability: &ReadabilityOptions{
			Enabled:               true,
			MaxConsecutiveSame:    1,
			CheckChecksumBoundary: true,
		},
	}); err != nil {
		t.Fatalf("explicit compatible Enhanced options rejected: %v", err)
	}
}

func TestEnhancedEncodingConstraintsAndLengths(t *testing.T) {
	generator, err := NewWithOptions("enhanced-master", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	total := generator.TotalSlotsBig()
	plain, err := NewWithOptions("enhanced-master", Options{
		Checksum:  &ChecksumOptions{Enabled: true},
		MinLength: 4, MaxLength: 16,
	})
	if err != nil {
		t.Fatal(err)
	}
	plainTotal, _ := CapacityForOptionsBig(Options{MinLength: 4, MaxLength: 16, Checksum: &ChecksumOptions{Enabled: true}})
	if total.Cmp(plainTotal) >= 0 {
		t.Fatalf("Enhanced capacity %s should be below checksum-only capacity %s", total, plainTotal)
	}
	if plain.TotalSlotsBig().Cmp(plainTotal) != 0 {
		t.Fatalf("plain big capacity = %s, want %s", plain.TotalSlotsBig(), plainTotal)
	}
	// No two identical adjacent characters anywhere in the final ID
	// (including Data/Checksum boundary); checksum validates.
	slots := []*big.Int{
		big.NewInt(1), big.NewInt(2), big.NewInt(42), big.NewInt(7999), big.NewInt(8000),
		big.NewInt(8001), big.NewInt(168000), big.NewInt(168001),
	}
	for _, slot := range slots {
		if slot.Cmp(total) > 0 {
			continue
		}
		code, err := generator.EncodeSlotBig(slot)
		if err != nil {
			t.Fatalf("encode %s: %v", slot, err)
		}
		for i := 0; i+1 < len(code); i++ {
			if code[i] == code[i+1] {
				t.Fatalf("enhanced code %q has adjacent identical characters at %d", code, i)
			}
		}
		if _, err := ValidateChecksum(code, Options{Checksum: &ChecksumOptions{Enabled: true}}); err != nil {
			t.Fatalf("enhanced code %q checksum: %v", code, err)
		}
		decoded, err := generator.DecodeSlotBig(code)
		if err != nil || decoded.Cmp(slot) != 0 {
			t.Fatalf("decode %q = %v, %v; want %s", code, decoded, err, slot)
		}
	}
	// 16-character IDs are reachable through the arbitrary-precision API.
	last := new(big.Int).Set(total)
	lastCode, err := generator.EncodeSlotBig(last)
	if err != nil || len(lastCode) != 16 {
		t.Fatalf("last enhanced code = %q, %v; want length 16", lastCode, err)
	}
	decodedLast, err := generator.DecodeSlotBig(lastCode)
	if err != nil || decodedLast.Cmp(last) != 0 {
		t.Fatalf("last enhanced decode = %v, %v; want %s", decodedLast, err, last)
	}
	for i := 0; i+1 < len(lastCode); i++ {
		if lastCode[i] == lastCode[i+1] {
			t.Fatalf("last enhanced code %q violates adjacent rule", lastCode)
		}
	}
	// Int64 convenience API reports overflow explicitly.
	if _, err := generator.DecodeSlot(lastCode); !errors.Is(err, ErrExhausted) {
		t.Fatalf("int64 decode big slot error = %v", err)
	}
	// Decoding with a different/incompatible configuration fails.
	basic, _ := NewWithOptions("enhanced-master", Options{})
	if _, err := basic.DecodeSlot(lastCode); err == nil {
		t.Fatal("basic config decoded enhanced code")
	}
	// Enhanced code capacity deterministic across decodes.
	if _, err := ValidateCode(lastCode, EnhancedOptions()); err != nil {
		t.Fatalf("ValidateCode enhanced: %v", err)
	}
}

func TestEnhancedStructuredSeedProfileAndRecovery(t *testing.T) {
	structured, err := StructureSeed("enhanced-master1", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	config := structured.Configuration()
	if config.Profile != ProfileEnhanced || !config.Features.Checksum.Enabled ||
		config.Features.Checksum.Version != 1 ||
		!config.Features.Readability.Enabled ||
		config.Features.Readability.MaxConsecutiveSame != 1 ||
		!config.Features.Readability.CheckChecksumBoundary ||
		config.MinLength != 4 || config.MaxLength != 16 {
		t.Fatalf("enhanced structured config = %+v", config)
	}
	if len(structured.MasterSeed()) != 16 {
		t.Fatalf("master seed length = %d, want 16", len(structured.MasterSeed()))
	}
	// Export/import preserves all 128 bits and reproduces IDs.
	serialized := structured.String()
	parsed, err := ParseStructuredSeed(serialized)
	if err != nil {
		t.Fatal(err)
	}
	if string(parsed.MasterSeed()) != string(structured.MasterSeed()) {
		t.Fatalf("master seed changed across import")
	}
	parts := strings.Split(serialized, ".")
	if len(parts[0]) != 32 {
		t.Fatalf("random part = %q, want 32 hex chars", parts[0])
	}
	if parts[0] != hex.EncodeToString(structured.MasterSeed()) {
		t.Fatalf("random part hex mismatch")
	}
	genA, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	genB, err := parsed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 8001, 100000} {
		codeA, err := genA.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		codeB, err := genB.EncodeSlot(slot)
		if err != nil || codeB != codeA {
			t.Fatalf("slot %d recovered %q vs %q (%v)", slot, codeB, codeA, err)
		}
	}
	// Explicit conflicting options cannot override embedded enhanced config.
	if _, err := NewWithOptions(serialized, Options{}); err != nil {
		t.Fatalf("auto-detect enhanced structured seed: %v", err)
	}
	if _, err := NewWithOptions(serialized, BasicOptions()); !errors.Is(err, ErrStructuredSeedOptionsConflict) {
		// BasicOptions equals zero Options, which means "use embedded config".
		if _, err2 := NewWithOptions(serialized, Options{MinLength: 4, MaxLength: 12}); !errors.Is(err2, ErrStructuredSeedOptionsConflict) {
			t.Fatalf("conflicting options error = %v", err2)
		}
	}
	// Configuration JSON includes profile enhanced and constraints.
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"profile":"enhanced"`) ||
		!strings.Contains(string(raw), `"max_consecutive_same":1`) ||
		!strings.Contains(string(raw), `"check_checksum_boundary":true`) {
		t.Fatalf("enhanced config JSON = %s", raw)
	}
	// Basic structured seed config marks profile basic.
	basicSeed, err := StructureSeed("basic-master-123", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if basicSeed.Configuration().Profile != ProfileBasic {
		t.Fatalf("basic profile = %q", basicSeed.Configuration().Profile)
	}
}
