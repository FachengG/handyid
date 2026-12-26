package handyid_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func parseSeedParts(t *testing.T, serialized string) (randomText, identifier, configText, hashText string) {
	t.Helper()
	parts := strings.Split(serialized, ".")
	if len(parts) != 4 {
		t.Fatalf("structured seed has %d fields, want 4: %q", len(parts), serialized)
	}
	return parts[0], parts[1], parts[2], parts[3]
}

func TestStructuredSeedLayoutHashAndDeterminism(t *testing.T) {
	const randomMaterial = "0123456789abcdef"
	structured, err := StructureSeed(randomMaterial, Options{})
	if err != nil {
		t.Fatal(err)
	}
	serialized := structured.String()
	randomText, identifier, configText, hashText := parseSeedParts(t, serialized)
	if identifier != "HIDSEED1" {
		t.Fatalf("identifier = %q, want HIDSEED1", identifier)
	}
	randomBytes, err := hex.DecodeString(randomText)
	if err != nil || len(randomBytes) != StructuredSeedRandomBytes || string(randomBytes) != randomMaterial {
		t.Fatalf("random part = %q, %v; want %q", randomBytes, err, randomMaterial)
	}
	configBytes, err := base64.RawURLEncoding.DecodeString(configText)
	if err != nil {
		t.Fatalf("config base64: %v", err)
	}
	wantConfig := `{"format_version":1,"profile":"basic","algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","min_length":4,"max_length":12,"features":{"checksum":{"enabled":false,"version":0},"readability":{"enabled":false,"max_consecutive_same":2,"max_total_occurrences_per_character":0,"forbidden_patterns":[],"check_checksum_boundary":false},"candidate_correction":{"enabled":false}}}`
	if string(configBytes) != wantConfig {
		t.Fatalf("canonical config =\n%s\nwant\n%s", configBytes, wantConfig)
	}
	// Independent SHA-256 verification over RANDOM_PART.IDENTIFIER.CONFIG.
	payload := randomText + "." + identifier + "." + configText
	digest := sha256.Sum256([]byte(payload))
	wantHash := hex.EncodeToString(digest[:])
	if hashText != wantHash {
		t.Fatalf("hash = %q, want %q", hashText, wantHash)
	}
	if structured.Hash() != wantHash || structured.Version() != 1 ||
		structured.SpecialIdentifier() != "HIDSEED1" {
		t.Fatalf("metadata = hash %q version %d id %q", structured.Hash(), structured.Version(), structured.SpecialIdentifier())
	}
	// Same input + same configuration is deterministic.
	again, err := StructureSeed(randomMaterial, Options{})
	if err != nil || again.String() != serialized {
		t.Fatalf("non-deterministic structured seed: %q vs %q (%v)", again.String(), serialized, err)
	}
	// Explicit zero-equivalent defaults produce the same canonical config/hash.
	explicitDefaults, err := StructureSeed(randomMaterial, Options{
		Alphabet:    BaseAlphabet,
		MinLength:   MinLength,
		MaxLength:   MaxLength,
		Checksum:    &ChecksumOptions{Enabled: false},
		Readability: &ReadabilityOptions{Enabled: false, MaxConsecutiveSame: 1},
	})
	if err != nil || explicitDefaults.String() != serialized {
		t.Fatalf("explicit disabled defaults changed seed: %q vs %q (%v)", explicitDefaults.String(), serialized, err)
	}
	// Different random material changes the seed.
	other, err := StructureSeed("fedcba9876543210", Options{})
	if err != nil || other.String() == serialized {
		t.Fatalf("different random material produced same seed")
	}
	// Parsing recovers exact random material and configuration.
	parsed, err := ParseStructuredSeed(serialized)
	if err != nil {
		t.Fatal(err)
	}
	if string(parsed.RandomPart()) != randomMaterial || string(parsed.MasterSeed()) != randomMaterial {
		t.Fatalf("parsed master seed = %q / %q", parsed.RandomPart(), parsed.MasterSeed())
	}
	if parsed.SeedValue() == randomMaterial || len(parsed.SeedValue()) != 64 {
		t.Fatalf("parsed SeedValue = %q, want 64-char HKDF-derived seed", parsed.SeedValue())
	}
	if parsed.Configuration().Algorithm != StructuredSeedAlgorithm || parsed.Configuration().FormatVersion != 1 {
		t.Fatalf("parsed config = %+v", parsed.Configuration())
	}
	if err := parsed.Verify(); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	// Inspect output never contains random material.
	inspect, err := parsed.InspectJSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(inspect, randomMaterial) {
		t.Fatal("inspect output leaked random material")
	}
}

func TestStructuredSeedCSPRNGGeneration(t *testing.T) {
	a, err := GenerateStructuredSeed(Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateStructuredSeed(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if a.String() == b.String() || string(a.RandomPart()) == string(b.RandomPart()) {
		t.Fatal("two generated structured seeds are identical")
	}
	if len(a.RandomPart()) != StructuredSeedRandomBytes {
		t.Fatalf("random bytes = %d, want %d", len(a.RandomPart()), StructuredSeedRandomBytes)
	}
	parsed, err := ParseStructuredSeed(a.String())
	if err != nil || parsed.Hash() != a.Hash() {
		t.Fatalf("parse generated seed: %v", err)
	}
}

func TestStructuredSeedLegacyCompatibilityAndMigration(t *testing.T) {
	legacy := "handyid-example-a"
	legacyGen := New(legacy)
	migrated, err := MigrateLegacySeed(legacy, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if migrated.SeedValue() != legacy {
		t.Fatalf("migrated seed value = %q, want %q", migrated.SeedValue(), legacy)
	}
	config := migrated.Configuration()
	if config.Features.Checksum.Enabled || config.Features.Readability.Enabled ||
		config.Features.CandidateCorrection.Enabled {
		t.Fatalf("migrated default config enabled a feature: %+v", config)
	}
	structuredGen, err := migrated.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 2, 42, 8000, 160001} {
		want, err := legacyGen.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		got, err := structuredGen.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("slot %d migrated = %q, %v; legacy %q", slot, got, err, want)
		}
		if restored, err := structuredGen.DecodeSlot(want); err != nil || restored != slot {
			t.Fatalf("slot %d decode = %d, %v", slot, restored, err)
		}
	}
	// ParseSeed detects legacy vs structured explicitly.
	parsedLegacy, err := ParseSeed(legacy)
	if err != nil || parsedLegacy.Kind != SeedKindLegacy || parsedLegacy.LegacySeed != legacy || parsedLegacy.Structured != nil {
		t.Fatalf("ParseSeed legacy = %+v, %v", parsedLegacy, err)
	}
	parsedStructured, err := ParseSeed(migrated.String())
	if err != nil || parsedStructured.Kind != SeedKindStructured || parsedStructured.Structured == nil {
		t.Fatalf("ParseSeed structured = %+v, %v", parsedStructured, err)
	}
	// A seed carrying the special identifier is routed through the structured
	// path by existing constructors, while seeds without the identifier keep
	// the exact legacy interpretation.
	direct, err := NewChecked(migrated.String())
	if err != nil {
		t.Fatal(err)
	}
	if direct.Seed() != legacy {
		t.Fatalf("structured auto-detect seed = %q, want legacy material %q", direct.Seed(), legacy)
	}
	for _, slot := range []int64{1, 42, 8001} {
		want, _ := legacyGen.EncodeSlot(slot)
		got, err := direct.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("structured auto-detect slot %d = %q, %v; want %q", slot, got, err, want)
		}
	}
	// Explicit Options that conflict with the embedded config are rejected;
	// matching or zero Options are accepted.
	if _, err := NewWithOptions(migrated.String(), Options{MinLength: 5, MaxLength: 5}); !errors.Is(err, ErrStructuredSeedOptionsConflict) {
		t.Fatalf("conflicting options error = %v, want ErrStructuredSeedOptionsConflict", err)
	}
	if _, err := NewWithOptions(migrated.String(), Options{}); err != nil {
		t.Fatalf("zero options with structured seed: %v", err)
	}
	// Legacy seeds without the identifier are never reinterpreted.
	plain, err := NewChecked("plain-legacy-seed")
	if err != nil || plain.Seed() != "plain-legacy-seed" {
		t.Fatalf("legacy seed interpretation changed: %v", err)
	}
}

func TestStructuredSeedFeatureRecoveryAndIsolation(t *testing.T) {
	cases := []struct {
		name    string
		options Options
		check   func(t *testing.T, code string)
	}{
		{
			name:    "default disabled",
			options: Options{},
			check: func(t *testing.T, code string) {
				if len(code) != 4 {
					t.Fatalf("default code = %q", code)
				}
			},
		},
		{
			name:    "checksum",
			options: Options{Checksum: &ChecksumOptions{Enabled: true, Version: 1}},
			check: func(t *testing.T, code string) {
				if len(code) != 4 {
					t.Fatalf("checksum code = %q", code)
				}
			},
		},
		{
			name: "readability",
			options: Options{
				MinLength: 4, MaxLength: 4,
				Readability: &ReadabilityOptions{
					Enabled:                         true,
					MaxConsecutiveSame:              2,
					MaxTotalOccurrencesPerCharacter: 2,
					ForbiddenPatterns:               []string{"345", "345", "777"},
				},
			},
			check: func(t *testing.T, code string) {
				for i := 0; i+2 < len(code); i++ {
					if code[i] == code[i+1] && code[i+1] == code[i+2] {
						t.Fatalf("readability code %q has triple repeat", code)
					}
				}
			},
		},
		{
			name: "checksum+readability+boundary",
			options: Options{
				MinLength: 4, MaxLength: 4,
				Checksum: &ChecksumOptions{Enabled: true},
				Readability: &ReadabilityOptions{
					Enabled:               true,
					MaxConsecutiveSame:    2,
					CheckChecksumBoundary: true,
				},
				CandidateCorrection: &FeatureToggle{Enabled: true},
			},
			check: func(t *testing.T, code string) {
				for i := 0; i+2 < len(code); i++ {
					if code[i] == code[i+1] && code[i+1] == code[i+2] {
						t.Fatalf("combined code %q has triple repeat", code)
					}
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config, err := CanonicalStructuredConfig(tc.options)
			if err != nil {
				t.Fatal(err)
			}
			structured, err := StructureSeed("feature-recover1", tc.options)
			if err != nil {
				t.Fatal(err)
			}
			// Feature configuration is stored in the structured seed.
			serialized := structured.String()
			parsed, err := ParseStructuredSeed(serialized)
			if err != nil {
				t.Fatal(err)
			}
			gotConfig := parsed.Configuration()
			// Compare via JSON because slices are not comparable.
			a, _ := json.Marshal(gotConfig.Features)
			b, _ := json.Marshal(config.Features)
			if string(a) != string(b) {
				t.Fatalf("recovered features = %s, want %s", a, b)
			}
			restored, err := parsed.Generator()
			if err != nil {
				t.Fatal(err)
			}
			// Compare through the recovered configuration and derived encoding
			// seed (legacy literal seed strings are covered separately by the
			// migration compatibility test).
			original, err := NewWithOptions(parsed.SeedValue(), parsed.Options())
			if err != nil {
				t.Fatal(err)
			}
			for _, slot := range []int64{1, 7, 42, 100} {
				code, err := original.EncodeSlot(slot)
				if err != nil {
					t.Fatal(err)
				}
				tc.check(t, code)
				restoredCode, err := restored.EncodeSlot(slot)
				if err != nil || restoredCode != code {
					t.Fatalf("slot %d restored %q, want %q (%v)", slot, restoredCode, code, err)
				}
				decoded, err := restored.DecodeSlot(code)
				if err != nil || decoded != slot {
					t.Fatalf("slot %d decode = %d, %v", slot, decoded, err)
				}
			}
			// Incorrect configuration (all features disabled) must not be
			// silently substituted: checksum-enabled code should not decode to
			// the same slot under the disabled configuration (and usually fails).
			if tc.options.Checksum != nil && tc.options.Checksum.Enabled {
				plain, err := NewWithOptions(parsed.SeedValue(), Options{MinLength: 4, MaxLength: 4})
				if err != nil {
					t.Fatal(err)
				}
				code, _ := original.EncodeSlot(42)
				if plainSlot, err := plain.DecodeSlot(code); err == nil && plainSlot == 42 {
					t.Fatalf("checksum code %q decoded to same slot under disabled config", code)
				}
			}
		})
	}
	// Forbidden patterns canonicalization: sorted, deduplicated, [] non-nil.
	structured, err := StructureSeed("pattern-random16", Options{
		Readability: &ReadabilityOptions{Enabled: true, ForbiddenPatterns: []string{"tt", "aa", "tt"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	patterns := structured.Configuration().Features.Readability.ForbiddenPatterns
	if len(patterns) != 2 || patterns[0] != "aa" || patterns[1] != "tt" {
		t.Fatalf("canonical patterns = %#v", patterns)
	}
	// Candidate correction preference is stored but does not change encoding.
	cc, err := StructureSeed("cc-random-123456", Options{CandidateCorrection: &FeatureToggle{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	plainCC, _ := StructureSeed("cc-random-123456", Options{})
	if cc.String() == plainCC.String() {
		t.Fatal("candidate correction preference was not serialized")
	}
	g1, _ := cc.Generator()
	g2, _ := plainCC.Generator()
	c1, _ := g1.EncodeSlot(1)
	c2, _ := g2.EncodeSlot(1)
	if c1 != c2 {
		t.Fatalf("candidate correction preference changed encoding: %q vs %q", c1, c2)
	}
}

func TestStructuredSeedErrorsAndTamperDetection(t *testing.T) {
	structured, err := StructureSeed("tamper-random-16", Options{
		MinLength: 4, MaxLength: 4,
		Checksum: &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	valid := structured.String()
	randomText, identifier, configText, hashText := parseSeedParts(t, valid)

	// Tamper random part without updating hash.
	tamperedRandom := strings.Replace(valid, randomText, hex.EncodeToString([]byte("fedcba9876543210")), 1)
	if _, err := ParseStructuredSeed(tamperedRandom); !errors.Is(err, ErrStructuredSeedHashMismatch) {
		t.Fatalf("tampered random error = %v, want hash mismatch", err)
	}
	// Tamper configuration by toggling disabled checksum without updating hash.
	var config StructuredSeedConfig
	decoded, _ := base64.RawURLEncoding.DecodeString(configText)
	if err := json.Unmarshal(decoded, &config); err != nil {
		t.Fatal(err)
	}
	config.Features.Checksum.Enabled = false
	config.Features.Checksum.Version = 0
	changedBytes, _ := json.Marshal(config)
	tamperedConfig := randomText + "." + identifier + "." +
		base64.RawURLEncoding.EncodeToString(changedBytes) + "." + hashText
	if _, err := ParseStructuredSeed(tamperedConfig); err == nil {
		t.Fatal("tampered configuration accepted")
	}
	// Tamper hash itself.
	tamperedHash := valid[:len(valid)-len(hashText)] + strings.Repeat("0", 64)
	if tamperedHash == valid {
		tamperedHash = valid[:len(valid)-len(hashText)] + strings.Repeat("1", 64)
	}
	if _, err := ParseStructuredSeed(tamperedHash); !errors.Is(err, ErrStructuredSeedHashMismatch) {
		t.Fatalf("tampered hash error = %v, want hash mismatch", err)
	}
	// Truncated / extra fields / bad delimiter.
	for _, bad := range []string{
		"",
		"nothidseed",
		randomText + "." + identifier + "." + configText,
		randomText + "." + identifier + "." + configText + "." + hashText + ".extra",
		randomText + ":" + identifier + "." + configText + "." + hashText,
		randomText + ".." + configText + "." + hashText,
		"." + identifier + "." + configText + "." + hashText,
	} {
		if _, err := ParseStructuredSeed(bad); err == nil {
			t.Fatalf("malformed seed accepted: %q", bad)
		}
	}
	// Unsupported identifier/version.
	if _, err := ParseStructuredSeed(randomText + ".HIDSEED2." + configText + "." + hashText); !errors.Is(err, ErrUnsupportedSeedVersion) {
		t.Fatalf("unsupported version error = %v", err)
	}
	if _, err := ParseStructuredSeed(randomText + ".OTHER." + configText + "." + hashText); !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("invalid identifier error = %v", err)
	}
	// Invalid base64 / whitespace-only random.
	if _, err := ParseStructuredSeed("!!!." + identifier + "." + configText + "." + hashText); !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("bad random base64 error = %v", err)
	}
	// Unknown field in configuration must be rejected explicitly even if hash
	// is recomputed.
	unknownConfig := `{"format_version":1,"profile":"basic","algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","min_length":4,"max_length":4,"features":{"checksum":{"enabled":true,"version":1},"readability":{"enabled":false,"max_consecutive_same":2,"max_total_occurrences_per_character":0,"forbidden_patterns":[],"check_checksum_boundary":false},"candidate_correction":{"enabled":false},"future_mandatory":{"enabled":true}}}`
	unknownB64 := base64.RawURLEncoding.EncodeToString([]byte(unknownConfig))
	payload := randomText + "." + identifier + "." + unknownB64
	digest := sha256.Sum256([]byte(payload))
	unknownSeed := payload + "." + hex.EncodeToString(digest[:])
	if _, err := ParseStructuredSeed(unknownSeed); !errors.Is(err, ErrUnsupportedSeedConfigField) {
		t.Fatalf("unknown config field error = %v", err)
	}
	// Unknown algorithm rejected even with valid hash.
	wrongAlgo := strings.Replace(unknownConfig, `"future_mandatory":{"enabled":true}`, `"future_mandatory":null`, 1)
	wrongAlgo = strings.Replace(wrongAlgo, `"algorithm":"handyid-v1"`, `"algorithm":"unknown-v9"`, 1)
	wrongAlgo = strings.Replace(wrongAlgo, `,"future_mandatory":null`, ``, 1)
	wrongB64 := base64.RawURLEncoding.EncodeToString([]byte(wrongAlgo))
	payload = randomText + "." + identifier + "." + wrongB64
	digest = sha256.Sum256([]byte(payload))
	wrongAlgoSeed := payload + "." + hex.EncodeToString(digest[:])
	if _, err := ParseStructuredSeed(wrongAlgoSeed); !errors.Is(err, ErrUnsupportedEncodingAlgorithm) {
		t.Fatalf("unknown algorithm error = %v", err)
	}
	// Non-canonical whitespace/formatting with valid hash is rejected.
	canonicalBytes, err := base64.RawURLEncoding.DecodeString(configText)
	if err != nil {
		t.Fatal(err)
	}
	nonCanonical := strings.Replace(string(canonicalBytes), `,"algorithm"`, `, "algorithm"`, 1)
	if nonCanonical == string(canonicalBytes) {
		t.Fatal("failed to create non-canonical config")
	}
	ncB64 := base64.RawURLEncoding.EncodeToString([]byte(nonCanonical))
	payload = randomText + "." + identifier + "." + ncB64
	digest = sha256.Sum256([]byte(payload))
	ncSeed := payload + "." + hex.EncodeToString(digest[:])
	if _, err := ParseStructuredSeed(ncSeed); !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("non-canonical config error = %v", err)
	}
	// Invalid feature configuration rejected at construction time.
	if _, err := StructureSeed("0123456789abcdef", Options{Readability: &ReadabilityOptions{Enabled: true, CheckChecksumBoundary: true}}); !errors.Is(err, ErrInvalidReadability) {
		t.Fatalf("invalid combo error = %v", err)
	}
	if _, err := StructureSeed("   ", Options{}); !errors.Is(err, ErrInvalidMasterSeed) {
		t.Fatalf("blank random error = %v, want ErrInvalidMasterSeed", err)
	}
	if _, err := StructureSeed("too-short", Options{}); !errors.Is(err, ErrInvalidMasterSeed) {
		t.Fatalf("wrong-length random error = %v, want ErrInvalidMasterSeed", err)
	}
}

func TestProfileReaderAndStructuredLegacyRedaction(t *testing.T) {
	document := `{"schema_version":1,"active_key_id":"K1","profiles":[{"key_id":"K1","format_version":1,"seed":"reader-seed"}]}`
	store, err := LoadSeedProfilesReader(strings.NewReader(document))
	if err != nil || store.ActiveKeyID() != "K1" {
		t.Fatalf("LoadSeedProfilesReader = %v, %v", store, err)
	}
	if _, err := store.GetProfileByKeyID("K1"); err != nil {
		t.Fatalf("GetProfileByKeyID alias: %v", err)
	}
	// Explicit legacy migration keeps exact output but redacts legacy seed
	// material from public configuration views and InspectJSON.
	migrated, err := MigrateLegacySeed("handyid-example-a", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !migrated.LegacySeedMaterialPresent() {
		t.Fatal("migrated seed should carry legacy material marker")
	}
	if migrated.Configuration().LegacySeedMaterial != "" {
		t.Fatal("Configuration leaked legacy seed material")
	}
	inspect, err := migrated.InspectJSON()
	if err != nil || strings.Contains(inspect, "handyid-example-a") {
		t.Fatalf("InspectJSON leaked legacy material or failed: %v\n%s", err, inspect)
	}
	if migrated.SeedValue() != "handyid-example-a" {
		t.Fatalf("migrated SeedValue = %q", migrated.SeedValue())
	}
	// ImportStructuredSeed is an alias for ParseStructuredSeed.
	imported, err := ImportStructuredSeed(migrated.String())
	if err != nil || imported.Hash() != migrated.Hash() {
		t.Fatalf("ImportStructuredSeed = %v, %v", imported, err)
	}
	// Master seed input must be exactly 16 raw bytes or 32 lowercase hex.
	for _, badMaster := range []string{
		"0123456789ABCDEF0123456789ABCDEF",  // uppercase not canonical
		"0123456789abcde",                   // too short
		"0123456789abcdef0123456789abcdef0", // 33 chars
	} {
		if _, err := StructureSeed(badMaster, Options{}); !errors.Is(err, ErrInvalidMasterSeed) {
			t.Fatalf("bad master %q error = %v, want ErrInvalidMasterSeed", badMaster, err)
		}
	}
	// Malformed structured-looking seed is rejected rather than treated as legacy.
	if _, err := ParseSeed("rand.HIDSEED1.bad.hash"); err == nil {
		t.Fatal("malformed structured marker accepted")
	}
}
