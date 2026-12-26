package handyid_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestBoundaryLengthsAndCapacityLimits(t *testing.T) {
	// Enhanced minimum total length 2 (one data + one checksum), including
	// boundary no-adjacent-character rule.
	two, err := NewWithOptions("enhanced-two", Options{Enhanced: true, MinLength: 2, MaxLength: 2})
	if err != nil {
		t.Fatal(err)
	}
	if two.TotalSlots() == 0 || two.TotalSlots() > 20 {
		t.Fatalf("enhanced length-2 capacity = %d, want 1..20", two.TotalSlots())
	}
	for slot := int64(1); slot <= two.TotalSlots(); slot++ {
		code, err := two.EncodeSlot(slot)
		if err != nil || len(code) != 2 || code[0] == code[1] {
			t.Fatalf("enhanced length-2 slot %d = %q, %v", slot, code, err)
		}
		if decoded, err := two.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("enhanced length-2 decode %q = %d, %v", code, decoded, err)
		}
	}
	// Readability without checksum supports total length 1; occurrence cap
	// above width is equivalent to unlimited.
	one, err := NewWithOptions("read-one", Options{
		Alphabet: "AB", MinLength: 1, MaxLength: 1,
		Readability: &ReadabilityOptions{Enabled: true, MaxTotalOccurrencesPerCharacter: 99},
	})
	if err != nil || one.TotalSlots() != 2 {
		t.Fatalf("length-1 readability = %d, %v; want 2", one.TotalSlots(), err)
	}
	for slot := int64(1); slot <= 2; slot++ {
		code, err := one.EncodeSlot(slot)
		if err != nil || len(code) != 1 {
			t.Fatalf("length-1 encode %d = %q, %v", slot, code, err)
		}
		if decoded, err := one.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("length-1 decode = %d, %v", decoded, err)
		}
	}
	// Two-int64 limit: checksum data width 29 (total length 30) fits; data
	// width 30 (total length 31) overflows 2^127-1.
	maxFit := Options{Checksum: &ChecksumOptions{Enabled: true}, MinLength: 30, MaxLength: 30}
	capBig, err := CapacityForOptionsBig(maxFit)
	if err != nil || capBig.String() == "" {
		t.Fatalf("length-30 checksum capacity: %v", err)
	}
	v128, err := CapacityForOptions128(maxFit)
	if err != nil || v128.FitsInt64() || v128.String() != capBig.String() {
		t.Fatalf("length-30 Int128 = %+v, %v; want %s", v128, err, capBig)
	}
	length30, err := NewWithOptions("len30-seed", maxFit)
	if err != nil {
		t.Fatalf("length-30 config: %v", err)
	}
	code30, err := length30.EncodeSlotBig(big.NewInt(1))
	if err != nil || len(code30) != 30 {
		t.Fatalf("length-30 encode = %q, %v", code30, err)
	}
	if slot, err := length30.DecodeSlotBig(code30); err != nil || slot.Int64() != 1 {
		t.Fatalf("length-30 decode = %v, %v", slot, err)
	}
	overflow := Options{Checksum: &ChecksumOptions{Enabled: true}, MinLength: 31, MaxLength: 31}
	if _, err := NewWithOptions("len31-seed", overflow); !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("length-31 error = %v, want ErrCapacityOverflow", err)
	}
	if _, err := CapacityForOptions128(overflow); !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("length-31 capacity error = %v, want ErrCapacityOverflow", err)
	}
	// Readability clamps consecutive limit above max width and occurrence cap
	// above width to unlimited; capacities match uncapped.
	unbounded, err := NewWithOptions("clamp-seed", Options{
		Alphabet: "ABC", MinLength: 3, MaxLength: 3,
		Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	cappedHuge, err := NewWithOptions("clamp-seed", Options{
		Alphabet: "ABC", MinLength: 3, MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled: true, MaxConsecutiveSame: 999, MaxTotalOccurrencesPerCharacter: 999,
		},
	})
	if err != nil || cappedHuge.TotalSlots() != 27 || unbounded.TotalSlots() != 27 {
		t.Fatalf("clamped readability capacity = %d / %d, want 27", cappedHuge.TotalSlots(), unbounded.TotalSlots())
	}
}

func TestBoundaryChecksumAndValidationScopes(t *testing.T) {
	options := Options{
		MinLength: 4, MaxLength: 4,
		Checksum:    &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1, CheckChecksumBoundary: true},
	}
	ctxCheck, err := NewWithOptions("scope-seed", Options{MinLength: 4, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	_ = ctxCheck
	// Build a checksum-valid code whose data violates readability: ValidateChecksum
	// checks only layout/checksum, ValidateCode checks all enabled rules.
	plain, err := NewWithOptions("scope-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	validCode, err := plain.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateChecksum(validCode, options); err != nil {
		t.Fatalf("ValidateChecksum on readability-valid code: %v", err)
	}
	// Craft checksum-valid triple-repeat data with the checksum context.
	// Find any valid code from checksum-only config whose data has adjacent
	// equal characters and thus fails readability.
	checksumOnly, err := NewWithOptions("scope-seed", Options{
		MinLength: 4, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	var violating string
	for slot := int64(1); slot <= 8000 && violating == ""; slot++ {
		code, err := checksumOnly.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ValidateCode(code, options); errors.Is(err, ErrReadabilityViolation) {
			violating = code
		}
	}
	if violating == "" {
		t.Fatal("could not find readability-violating checksum-valid code")
	}
	if _, err := ValidateChecksum(violating, options); err != nil {
		t.Fatalf("ValidateChecksum must ignore readability rules: %v", err)
	}
	if _, err := ValidateCode(violating, options); !errors.Is(err, ErrReadabilityViolation) {
		t.Fatalf("ValidateCode violating error = %v", err)
	}
	// Checksum version 0 defaults to version 1; nonzero unsupported base/version
	// boundaries fail explicitly.
	for _, opts := range []Options{
		{Checksum: &ChecksumOptions{Enabled: true, Version: -1}},
		{Checksum: &ChecksumOptions{Enabled: true, Version: 2}},
		{Checksum: &ChecksumOptions{Enabled: true}, Alphabet: strings.Repeat("a", 19)},
	} {
		if _, err := NewWithOptions("x", opts); err == nil {
			t.Fatalf("invalid checksum option accepted: %+v", opts)
		}
	}
}

func TestBoundaryStructuredSeedInputsAndConfigs(t *testing.T) {
	// Exact 16-byte legacy seed migration must reproduce legacy V1 output.
	const legacy16 = "0123456789abcdef"
	migrated16, err := MigrateLegacySeed(legacy16, BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !migrated16.LegacySeedMaterialPresent() || migrated16.SeedValue() != legacy16 {
		t.Fatalf("16-byte migration lost legacy material: present=%v value=%q",
			migrated16.LegacySeedMaterialPresent(), migrated16.SeedValue())
	}
	genMigrated, err := migrated16.Generator()
	if err != nil {
		t.Fatal(err)
	}
	legacyGen := New(legacy16)
	for _, slot := range []int64{1, 42, 8001} {
		want, _ := legacyGen.EncodeSlot(slot)
		got, err := genMigrated.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("16-byte migrated slot %d = %q, %v; want %q", slot, got, err, want)
		}
	}
	// Whitespace-only 16-byte master material is rejected.
	if _, err := StructureSeed(strings.Repeat(" ", 16), Options{}); !errors.Is(err, ErrInvalidMasterSeed) {
		t.Fatalf("whitespace 16-byte master error = %v", err)
	}
	// Invalid canonical configuration variants (even with correctly recomputed
	// SHA-256) are rejected explicitly.
	base, err := StructureSeed(legacy16, EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(base.String(), ".")
	if len(parts) != 4 {
		t.Fatalf("base seed fields = %d", len(parts))
	}
	originalConfig := base.Configuration()
	makeRaw := func(config StructuredSeedConfig) string {
		raw, _ := json.Marshal(config)
		configB64 := base64.RawURLEncoding.EncodeToString(raw)
		payload := parts[0] + "." + parts[1] + "." + configB64
		digest := sha256.Sum256([]byte(payload))
		return payload + "." + hex.EncodeToString(digest[:])
	}
	mutators := map[string]func(*StructuredSeedConfig){
		"unknown profile":               func(c *StructuredSeedConfig) { c.Profile = "other" },
		"unsupported algorithm":         func(c *StructuredSeedConfig) { c.Algorithm = "unknown-v1" },
		"enhanced checksum disabled":    func(c *StructuredSeedConfig) { c.Features.Checksum.Enabled = false },
		"enhanced repeats allowed":      func(c *StructuredSeedConfig) { c.Features.Readability.MaxConsecutiveSame = 2 },
		"enhanced no boundary check":    func(c *StructuredSeedConfig) { c.Features.Readability.CheckChecksumBoundary = false },
		"enhanced readability disabled": func(c *StructuredSeedConfig) { c.Features.Readability.Enabled = false },
		"disabled checksum with version": func(c *StructuredSeedConfig) {
			c.Profile = ProfileBasic
			c.Features.Checksum = StructuredSeedChecksumConfig{Enabled: false, Version: 1}
			c.Features.Readability = StructuredSeedReadabilityConfig{
				Enabled: false, MaxConsecutiveSame: 2, ForbiddenPatterns: []string{},
			}
		},
		"basic with candidate preference": func(c *StructuredSeedConfig) {
			c.Profile = ProfileBasic
			c.Features.Checksum = StructuredSeedChecksumConfig{}
			c.Features.Readability = StructuredSeedReadabilityConfig{
				Enabled: false, MaxConsecutiveSame: 2, ForbiddenPatterns: []string{},
			}
			c.Features.CandidateCorrection.Enabled = true
		},
		"invalid legacy material base64": func(c *StructuredSeedConfig) { c.LegacySeedMaterial = "!!!" },
	}
	for name, mutate := range mutators {
		config := originalConfig
		config.Features.Readability.ForbiddenPatterns = append([]string{}, originalConfig.Features.Readability.ForbiddenPatterns...)
		mutate(&config)
		if _, err := ParseStructuredSeed(makeRaw(config)); err == nil {
			t.Fatalf("config mutation %q accepted", name)
		}
	}
	// Malformed seed string field boundaries.
	badSeeds := []string{
		"", "a.b.c", strings.Join(parts, ".") + ".extra",
		"A" + parts[0][1:] + "." + parts[1] + "." + parts[2] + "." + parts[3],
		parts[0][:30] + "." + parts[1] + "." + parts[2] + "." + parts[3],
		parts[0] + ".OTHER." + parts[2] + "." + parts[3],
		parts[0] + ".HIDSEED2." + parts[2] + "." + parts[3],
		parts[0] + "." + parts[1] + "." + parts[2] + "." + strings.ToUpper(parts[3]),
		parts[0] + "." + parts[1] + ".!!!." + parts[3],
	}
	for _, bad := range badSeeds {
		if _, err := ParseStructuredSeed(bad); err == nil {
			t.Fatalf("malformed seed accepted: %q", bad)
		}
	}
	// Missing profile file error is explicit.
	if _, err := LoadSeedProfiles("/nonexistent/handyid-profiles.json"); !errors.Is(err, ErrInvalidProfile) {
		t.Fatalf("missing profile file error = %v", err)
	}
	// Profile file schema 0 accepted (treated as 1).
	if _, err := ParseSeedProfiles([]byte(`{"schema_version":0,"profiles":[{"key_id":"K","format_version":1,"seed":"s"}]}`)); err != nil {
		t.Fatalf("schema_version 0 profile: %v", err)
	}
}

func TestBoundaryEd25519SignatureInputs(t *testing.T) {
	pub, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	base, err := StructureSeed("0123456789abcdef", Options{})
	if err != nil {
		t.Fatal(err)
	}
	// Removing a signature from an unsigned seed is a no-op.
	removedUnsigned, err := base.RemoveSignature()
	if err != nil || removedUnsigned.String() != base.String() {
		t.Fatalf("RemoveSignature unsigned = %q, %v", removedUnsigned, err)
	}
	if res, err := base.VerifySignature(pub); err != nil || res.State != SignatureStateUnsigned {
		t.Fatalf("unsigned VerifySignature with key = %+v, %v", res, err)
	}
	if seed, res, err := ParseAndVerifyStructuredSeed(base.String(), nil); err != nil || seed == nil || res.State != SignatureStateUnsigned {
		t.Fatalf("ParseAndVerify unsigned = %+v, %+v, %v", seed, res, err)
	}
	// Key ID metadata is opaque UTF-8, bound by the signature, and round-trips.
	const keyID = "设备:key/1=?"
	signed, err := base.SignEd25519(priv, keyID)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseStructuredSeed(signed.String())
	if err != nil || parsed.SignatureKeyID() != keyID {
		t.Fatalf("key ID roundtrip: %q, %v", parsed.SignatureKeyID(), err)
	}
	if res, err := parsed.VerifySignature(pub); err != nil || !res.Verified || res.KeyID != keyID {
		t.Fatalf("verify with UTF-8 key ID = %+v, %v", res, err)
	}
	// Malformed private key: wrong length and seed/public mismatch.
	if _, err := base.SignEd25519(ed25519.PrivateKey(make([]byte, 63)), ""); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("63-byte private key error = %v", err)
	}
	badPriv := append([]byte(nil), priv...)
	badPriv[40] ^= 0x01
	if _, err := base.SignEd25519(ed25519.PrivateKey(badPriv), ""); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("mismatched private key error = %v", err)
	}
	// Signature block must carry exactly 64 bytes; 63/65 are malformed.
	parts := strings.Split(signed.String(), ".")
	block := strings.Split(parts[4], ":")
	badBlock := func(sigBytes []byte) string {
		copyParts := append([]string{}, parts...)
		b := append([]string{}, block...)
		b[3] = base64.RawURLEncoding.EncodeToString(sigBytes)
		copyParts[4] = strings.Join(b, ":")
		return strings.Join(copyParts, ".")
	}
	if _, err := ParseStructuredSeed(badBlock(parsed.SignatureBytes()[:63])); !errors.Is(err, ErrMalformedSignatureBlock) {
		t.Fatalf("63-byte signature error = %v", err)
	}
	if _, err := ParseStructuredSeed(badBlock(append(parsed.SignatureBytes(), 0))); !errors.Is(err, ErrMalformedSignatureBlock) {
		t.Fatalf("65-byte signature error = %v", err)
	}
	// Invalid UTF-8 / short public key rejected.
	if _, err := parsed.VerifySignature(ed25519.PublicKey(make([]byte, 31))); !errors.Is(err, ErrInvalidPublicKey) {
		t.Fatalf("31-byte public key error = %v", err)
	}
	// Generate independent keys and verify wrong key rejected.
	pub2, _, _ := GenerateEd25519KeyPair()
	if res, err := parsed.VerifySignature(pub2); !errors.Is(err, ErrSignatureVerificationFailed) || res.State != SignatureStateInvalid {
		t.Fatalf("wrong key result = %+v, %v", res, err)
	}
}
