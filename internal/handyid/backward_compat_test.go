package handyid

import (
	"bytes"
	"testing"
)

func TestSignatureFeatureDefaultBehaviorAndOldSeedsUnchanged(t *testing.T) {
	seed := "backward-compat-seed"

	basic, err := NewWithOptions(seed, Options{})
	if err != nil {
		t.Fatal(err)
	}
	disabled := &SignatureOptions{
		Enabled:   false,
		Length:    4,
		Placement: SignaturePlacementBeforeChecksum,
	}
	basicWithDisabledSignature, err := NewWithOptions(seed, Options{Signature: disabled})
	if err != nil {
		t.Fatal(err)
	}
	if basic.Format() != basicWithDisabledSignature.Format() {
		t.Fatalf("disabled signature changed Format: %+v vs %+v", basic.Format(), basicWithDisabledSignature.Format())
	}
	for _, slot := range []int64{1, 2, 42, 1000, basic.TotalSlots()} {
		a, err := basic.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		b, err := basicWithDisabledSignature.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		if a != b {
			t.Fatalf("disabled signature changed code for slot %d: %q vs %q", slot, a, b)
		}
	}
	if basic.Format().SignatureEnabled || basic.Format().SignatureLength != 0 || basic.Format().SignaturePlacement != "" {
		t.Fatalf("default Format unexpectedly reports signature metadata: %+v", basic.Format())
	}

	// Enhanced outputs must be identical with signature nil vs explicitly disabled.
	enhanced, err := NewWithOptions(seed, EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	disabledEnhancedOptions := EnhancedOptions()
	disabledEnhancedOptions.Signature = &SignatureOptions{Enabled: false}
	enhancedDisabled, err := NewWithOptions(seed, disabledEnhancedOptions)
	if err != nil {
		t.Fatal(err)
	}
	if enhanced.Format() != enhancedDisabled.Format() || enhanced.TotalSlots() != enhancedDisabled.TotalSlots() {
		t.Fatal("disabled signature changed Enhanced capacity/format")
	}
	for slot := int64(1); slot <= 100; slot++ {
		a, _ := enhanced.EncodeSlot(slot)
		b, _ := enhancedDisabled.EncodeSlot(slot)
		if a != b {
			t.Fatalf("disabled signature changed Enhanced code %d: %q vs %q", slot, a, b)
		}
	}

	// Old JSON feature settings without signature and with a disabled signature
	// object must both behave like the original configuration.
	oldJSON, err := ParseFeatureSettingsJSON(`{"enhanced":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if oldJSON.Signature != nil {
		t.Fatalf("old feature settings produced signature options: %+v", oldJSON.Signature)
	}
	disabledJSON, err := ParseFeatureSettingsJSON(`{"signature":{"enabled":false,"length":4,"placement":"after_checksum"}}`)
	if err != nil {
		t.Fatal(err)
	}
	fromDisabledJSON, err := NewWithOptions(seed, disabledJSON)
	if err != nil {
		t.Fatal(err)
	}
	if fromDisabledJSON.Format() != basic.Format() {
		t.Fatalf("disabled JSON signature changed basic Format: %+v", fromDisabledJSON.Format())
	}
	for slot := int64(1); slot <= 10; slot++ {
		a, _ := basic.EncodeSlot(slot)
		b, _ := fromDisabledJSON.EncodeSlot(slot)
		if a != b {
			t.Fatalf("disabled JSON signature changed basic code %d: %q vs %q", slot, a, b)
		}
	}

	// Old Structured Seed canonical configuration JSON must remain byte-for-byte
	// unchanged: no features.signature field when disabled.
	oldCanonical := `{"format_version":1,"profile":"enhanced","algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","min_length":4,"max_length":16,"features":{"checksum":{"enabled":true,"version":1},"readability":{"enabled":true,"max_consecutive_same":1,"max_total_occurrences_per_character":0,"forbidden_patterns":[],"check_checksum_boundary":true},"candidate_correction":{"enabled":false}}}`
	cfg, err := CanonicalStructuredConfig(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := canonicalConfigBytes(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if string(canonical) != oldCanonical {
		t.Fatalf("canonical Enhanced config changed:\n got %s\nwant %s", canonical, oldCanonical)
	}
	if bytes.Contains(canonical, []byte("signature")) {
		t.Fatalf("disabled signature leaked into canonical config: %s", canonical)
	}
	// A Structured Seed generated with old options must carry no signature block
	// in its configuration and must round-trip unchanged.
	structured, err := StructureSeed("0123456789abcdef0123456789abcdef", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	reparsed, err := ParseStructuredSeed(structured.String())
	if err != nil {
		t.Fatal(err)
	}
	if reparsed.String() != structured.String() || reparsed.Configuration().Features.Signature != nil {
		t.Fatal("old Structured Seed did not round-trip unchanged")
	}
}
