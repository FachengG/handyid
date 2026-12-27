package handyid

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func testSignatureKey(t *testing.T) []byte {
	t.Helper()
	return []byte("0123456789abcdef0123456789abcdef")
}

func hasAdjacentDuplicateChars(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == s[i+1] {
			return true
		}
	}
	return false
}

func enableSignature(t *testing.T, options Options, length int, placement string) Options {
	t.Helper()
	options.Signature = &SignatureOptions{Enabled: true, Length: length, Placement: placement}
	return options
}

func TestShortSignatureSkipsInvalidPositionsAndVerifies(t *testing.T) {
	key := testSignatureKey(t)
	otherKey := []byte("fedcba9876543210fedcba9876543210")
	options := enableSignature(t, EnhancedOptions(), 4, "")
	generator, err := NewWithOptions("short-sig-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	if !generator.Format().SignatureEnabled || generator.Format().SignatureLength != 4 ||
		generator.Format().SignaturePlacement != SignaturePlacementAfterChecksum {
		t.Fatalf("format signature metadata = %+v", generator.Format())
	}
	ring := generator.idSignatureRing(DefaultIDSignatureLength)
	remapped := 0
	for slot := int64(1); slot <= 300; slot++ {
		core, err := generator.encodeSlotBigInternal(bigInt(slot))
		if err != nil {
			t.Fatal(err)
		}
		unid, checksum, err := generator.splitCoreUnidChecksum(core)
		if err != nil {
			t.Fatal(err)
		}
		rawBucket := generator.idSignatureStartBucket(unid, key, DefaultIDSignatureLength, ring)
		directTag := generator.encodeIDSignatureBucket(rawBucket, DefaultIDSignatureLength)
		if generator.validWholeIDForSignature(core+directTag) != nil {
			remapped++
		}
		expectedTag, err := generator.signatureTagForLayout(unid, checksum, key, DefaultIDSignatureLength, ring)
		if err != nil {
			t.Fatalf("no valid tag candidate for slot %d core %q: %v", slot, core, err)
		}
		if generator.validWholeIDForSignature(core+expectedTag) != nil {
			t.Fatalf("expected tag %q is not readable for core %q", expectedTag, core)
		}
		code, err := generator.SignSlot(slot, key)
		if err != nil {
			t.Fatalf("SignSlot(%d): %v", slot, err)
		}
		if code != core+expectedTag {
			t.Fatalf("slot %d code = %q, want core+readable tag %q", slot, code, core+expectedTag)
		}
		if len(code) != len(core)+DefaultIDSignatureLength {
			t.Fatalf("signed length = %d, want %d", len(code), len(core)+DefaultIDSignatureLength)
		}
		if hasAdjacentDuplicateChars(code) {
			t.Fatalf("signed code %q has adjacent duplicate characters", code)
		}
		result, err := generator.VerifySignedID(code, key)
		if err != nil {
			t.Fatalf("VerifySignedID(%q): %v", code, err)
		}
		if result.Slot.Int64() != slot || result.Core != core || result.Unid != unid ||
			result.Checksum != checksum || len(result.Tag) != DefaultIDSignatureLength {
			t.Fatalf("verify %q = %+v, want slot %d core %q", code, result, slot, core)
		}
		if decoded, err := generator.DecodeSignedSlot(code, key); err != nil || decoded != slot {
			t.Fatalf("DecodeSignedSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
		}
		if _, err := generator.VerifySignedID(code, otherKey); !errors.Is(err, ErrIDSignatureVerificationFailed) {
			t.Fatalf("wrong key verify error = %v, want ErrIDSignatureVerificationFailed", err)
		}
		tampered := []byte(code)
		replacement := byte('3')
		if tampered[len(tampered)-1] == replacement {
			replacement = '4'
		}
		tampered[len(tampered)-1] = replacement
		if _, err := generator.VerifySignedID(string(tampered), key); !errors.Is(err, ErrIDSignatureVerificationFailed) {
			t.Fatalf("tampered verify error = %v, want ErrIDSignatureVerificationFailed", err)
		}
		// Unsigned EncodeSlot/DecodeSlot must refuse to silently omit/ignore the tag.
		if _, err := generator.EncodeSlot(slot); !errors.Is(err, ErrIDSignatureKeyRequired) {
			t.Fatalf("EncodeSlot with signature enabled = %v, want ErrIDSignatureKeyRequired", err)
		}
		if _, err := generator.DecodeSlot(code); !errors.Is(err, ErrIDSignatureKeyRequired) {
			t.Fatalf("DecodeSlot with signature enabled = %v, want ErrIDSignatureKeyRequired", err)
		}
	}
	if remapped == 0 {
		t.Fatal("test did not exercise any invalid tag position remapping")
	}
}

func TestShortSignatureCustomLengthAndValidation(t *testing.T) {
	key := testSignatureKey(t)
	for _, length := range []int{3, 4, 5, 30} {
		options := enableSignature(t, EnhancedOptions(), length, "")
		generator, err := NewWithOptions("short-sig-length", options)
		if err != nil {
			t.Fatalf("length %d config: %v", length, err)
		}
		code, err := generator.SignSlot(42, key)
		if err != nil {
			t.Fatalf("length %d sign: %v", length, err)
		}
		core, _ := generator.encodeSlotBigInternal(bigInt(42))
		if len(code) != len(core)+length {
			t.Fatalf("length %d code len = %d, want %d", length, len(code), len(core)+length)
		}
		if hasAdjacentDuplicateChars(code) {
			t.Fatalf("length %d code %q has adjacent duplicates", length, code)
		}
		result, err := generator.VerifySignedID(code, key)
		if err != nil || result.Slot.Int64() != 42 {
			t.Fatalf("length %d verify = %+v, %v", length, result, err)
		}
	}
	valid, err := NewWithOptions("short-sig-length", enableSignature(t, EnhancedOptions(), 4, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := valid.SignSlot(1, key[:MinIDSignatureKeyBytes-1]); !errors.Is(err, ErrInvalidIDSignatureKey) {
		t.Fatalf("short key error = %v, want ErrInvalidIDSignatureKey", err)
	}
	if _, err := NewWithOptions("short-sig-length", enableSignature(t, EnhancedOptions(), -1, "")); !errors.Is(err, ErrInvalidIDSignatureLength) {
		t.Fatalf("negative length error = %v, want ErrInvalidIDSignatureLength", err)
	}
	if _, err := NewWithOptions("short-sig-length", enableSignature(t, EnhancedOptions(), MaxIDSignatureLength+1, "")); !errors.Is(err, ErrInvalidIDSignatureLength) {
		t.Fatalf("too-long length error = %v, want ErrInvalidIDSignatureLength", err)
	}
	code, _ := valid.SignSlot(1, key)
	wrongLength, err := NewWithOptions("short-sig-length", enableSignature(t, EnhancedOptions(), 3, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wrongLength.VerifySignedID(code, key); !errors.Is(err, ErrIDSignatureVerificationFailed) {
		t.Fatalf("wrong configured verify length error = %v, want ErrIDSignatureVerificationFailed", err)
	}
	noSig, _ := NewWithOptions("short-sig-length", EnhancedOptions())
	if _, err := noSig.SignSlot(1, key); !errors.Is(err, ErrSignatureNotEnabled) {
		t.Fatalf("signature disabled SignSlot error = %v, want ErrSignatureNotEnabled", err)
	}
}

func TestShortSignatureAppliesAllReadabilityRulesToCompleteID(t *testing.T) {
	key := testSignatureKey(t)
	options := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              2,
			MaxTotalOccurrencesPerCharacter: 2,
			ForbiddenPatterns:               []string{"RR", "7D"},
		},
		Signature: &SignatureOptions{Enabled: true, Length: 4},
	}
	generator, err := NewWithOptions("short-sig-rules", options)
	if err != nil {
		t.Fatal(err)
	}
	for slot := int64(1); slot <= 100; slot++ {
		code, err := generator.SignSlot(slot, key)
		if err != nil {
			t.Fatalf("SignSlot(%d): %v", slot, err)
		}
		if strings.Contains(code, "RR") || strings.Contains(code, "7D") {
			t.Fatalf("signed code %q contains forbidden pattern", code)
		}
		counts := map[byte]int{}
		run := 1
		for i := 0; i < len(code); i++ {
			if i > 0 && code[i] == code[i-1] {
				run++
			} else {
				run = 1
			}
			if run > 2 {
				t.Fatalf("signed code %q exceeds consecutive limit", code)
			}
			counts[code[i]]++
			if counts[code[i]] > 2 {
				t.Fatalf("signed code %q exceeds occurrence limit for %q", code, code[i])
			}
		}
		result, err := generator.VerifySignedID(code, key)
		if err != nil || result.Slot.Int64() != slot {
			t.Fatalf("verify %q = %+v, %v; want slot %d", code, result, err, slot)
		}
	}
}

func TestShortSignatureLayoutsAndChecksumIndependence(t *testing.T) {
	key := testSignatureKey(t)
	for _, tc := range []struct {
		name      string
		checksum  bool
		placement string
		wantOrder string
	}{
		{name: "signature-only", checksum: false, placement: "", wantOrder: "unid+sign"},
		{name: "checksum+sign-after", checksum: true, placement: SignaturePlacementAfterChecksum, wantOrder: "unid+checksum+sign"},
		{name: "unid+sign+checksum", checksum: true, placement: SignaturePlacementBeforeChecksum, wantOrder: "unid+sign+checksum"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := EnhancedOptions()
			options.MinLength, options.MaxLength = 4, 4
			if !tc.checksum {
				options = Options{MinLength: 4, MaxLength: 4, Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}}
				options.Checksum = nil
			} else {
				options.Enhanced = false
				options.Checksum = &ChecksumOptions{Enabled: true, Version: 1}
				options.Readability = &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1, CheckChecksumBoundary: true}
			}
			options = enableSignature(t, options, 4, tc.placement)
			generator, err := NewWithOptions("layout-seed", options)
			if err != nil {
				t.Fatal(err)
			}
			var unidChecksum map[int64]string
			if tc.checksum {
				unidChecksum = map[int64]string{}
			}
			for _, slot := range []int64{1, 2, 7, 42, 1000} {
				code, err := generator.SignSlot(slot, key)
				if err != nil {
					t.Fatalf("%s slot %d sign: %v", tc.wantOrder, slot, err)
				}
				if tc.placement == SignaturePlacementBeforeChecksum {
					if !tc.checksum {
						t.Fatal("bad test setup")
					}
					unid := code[:len(code)-5]
					tag := code[len(code)-5 : len(code)-1]
					checksum := code[len(code)-1:]
					if len(tag) != 4 || len(checksum) != 1 {
						t.Fatalf("%s layout wrong: %q", tc.wantOrder, code)
					}
					if unidChecksum != nil {
						// checksum is computed from unid only; independent of tag order
						if got := string(generator.features.checksum.checkSymbol([]byte(unid))); got != checksum {
							t.Fatalf("checksum %q != expected %q for unid %q", checksum, got, unid)
						}
						if prev, ok := unidChecksum[slot]; ok && prev != checksum {
							t.Fatalf("checksum changed for slot %d: %q vs %q", slot, prev, checksum)
						}
						unidChecksum[slot] = checksum
					}
				} else if tc.checksum {
					coreLen := len(code) - 4
					unid := code[:coreLen-1]
					checksum := code[coreLen-1 : coreLen]
					if got := string(generator.features.checksum.checkSymbol([]byte(unid))); got != checksum {
						t.Fatalf("checksum %q != expected %q for unid %q", checksum, got, unid)
					}
					if prev, ok := unidChecksum[slot]; ok && prev != checksum {
						t.Fatalf("checksum changed for slot %d: %q vs %q", slot, prev, checksum)
					}
					unidChecksum[slot] = checksum
				}
				if hasAdjacentDuplicateChars(code) {
					t.Fatalf("%s code %q has adjacent duplicates", tc.wantOrder, code)
				}
				result, err := generator.VerifySignedID(code, key)
				if err != nil || result.Slot.Int64() != slot {
					t.Fatalf("%s verify %q = %+v, %v; want slot %d", tc.wantOrder, code, result, err, slot)
				}
				if len(result.Tag) != 4 {
					t.Fatalf("tag length = %d, want 4", len(result.Tag))
				}
			}
		})
	}
	// before_checksum without checksum must fail configuration validation.
	bad := Options{MinLength: 4, MaxLength: 4, Signature: &SignatureOptions{Enabled: true, Length: 4, Placement: SignaturePlacementBeforeChecksum}}
	if _, err := NewWithOptions("bad-layout", bad); !errors.Is(err, ErrInvalidIDSignaturePlacement) {
		t.Fatalf("before_checksum without checksum error = %v, want ErrInvalidIDSignaturePlacement", err)
	}
}

func TestShortSignatureExhaustionAndCryptoComposition(t *testing.T) {
	key := testSignatureKey(t)
	impossible, err := NewWithOptions("short-sig-exhaust", Options{
		Alphabet:  "AB",
		MinLength: 2,
		MaxLength: 2,
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              1,
			MaxTotalOccurrencesPerCharacter: 1,
		},
		Signature: &SignatureOptions{Enabled: true, Length: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := impossible.SignSlot(1, key); !errors.Is(err, ErrIDSignatureExhausted) {
		t.Fatalf("impossible signature error = %v, want ErrIDSignatureExhausted", err)
	}

	cryptoOptions := enableSignature(t, EnhancedOptions(), 4, SignaturePlacementAfterChecksum)
	cryptoOptions.Cryptographic = true
	structured, err := StructureSeed("0123456789abcdef0123456789abcdef", cryptoOptions)
	if err != nil {
		t.Fatal(err)
	}
	if structured.Configuration().Features.Signature == nil ||
		structured.Configuration().Features.Signature.Length != 4 ||
		structured.Configuration().Features.Signature.Placement != SignaturePlacementAfterChecksum {
		t.Fatalf("structured seed signature config = %+v", structured.Configuration().Features.Signature)
	}
	cryptoGenerator, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	code, err := cryptoGenerator.SignSlot(42, key)
	if err != nil {
		t.Fatal(err)
	}
	if hasAdjacentDuplicateChars(code) {
		t.Fatalf("crypto signed code %q has adjacent duplicates", code)
	}
	result, err := cryptoGenerator.VerifySignedID(code, key)
	if err != nil || result.Slot.Int64() != 42 {
		t.Fatalf("crypto signed verify = %+v, %v", result, err)
	}
}

func TestStructuredSeedSignatureConfigRoundTripAndBackwardCompatibility(t *testing.T) {
	key := testSignatureKey(t)
	options := enableSignature(t, EnhancedOptions(), 3, SignaturePlacementBeforeChecksum)
	seed, err := StructureSeed("0123456789abcdef0123456789abcdef", options)
	if err != nil {
		t.Fatal(err)
	}
	cfg := seed.Configuration()
	if cfg.Features.Signature == nil || cfg.Features.Signature.Length != 3 ||
		cfg.Features.Signature.Placement != SignaturePlacementBeforeChecksum {
		t.Fatalf("structured signature config = %+v", cfg.Features.Signature)
	}
	reparsed, err := ParseStructuredSeed(seed.String())
	if err != nil {
		t.Fatal(err)
	}
	recovered := reparsed.Options()
	if recovered.Signature == nil || !recovered.Signature.Enabled ||
		recovered.Signature.Length != 3 || recovered.Signature.Placement != SignaturePlacementBeforeChecksum {
		t.Fatalf("recovered signature options = %+v", recovered.Signature)
	}
	generator, err := reparsed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	code, err := generator.SignSlot(9, key)
	if err != nil {
		t.Fatal(err)
	}
	result, err := generator.VerifySignedID(code, key)
	if err != nil || result.Slot.Int64() != 9 {
		t.Fatalf("reparsed verify = %+v, %v", result, err)
	}

	// Old Structured Seed without a signature field must still parse and its
	// canonical configuration bytes must not gain a signature field.
	oldOptions := EnhancedOptions()
	oldSeed, err := StructureSeed("fedcba9876543210fedcba9876543210", oldOptions)
	if err != nil {
		t.Fatal(err)
	}
	oldConfig := oldSeed.Configuration()
	if oldConfig.Features.Signature != nil {
		t.Fatalf("unsigned seed unexpectedly has signature config: %+v", oldConfig.Features.Signature)
	}
	if strings.Contains(strings.ToLower(oldSeed.String()), "signature") {
		t.Fatalf("old seed serialization unexpectedly contains signature: %s", oldSeed.String())
	}
}

func bigInt(v int64) *big.Int { return big.NewInt(v) }
