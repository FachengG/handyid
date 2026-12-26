package handyid_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func checksumOptions() Options {
	return Options{Checksum: &ChecksumOptions{Enabled: true}}
}

func TestPublicOptionalFeaturesDefaultDisabled(t *testing.T) {
	// Original v1 golden values remain exact with zero Options.
	g, err := NewWithOptions("handyid-example-a", Options{})
	if err != nil {
		t.Fatal(err)
	}
	code, err := g.EncodeSlot(1)
	if err != nil || code != "yDaJ" {
		t.Fatalf("default encode = %q, %v; want yDaJ", code, err)
	}
	if g.Format().Version != 1 || g.Format().ChecksumEnabled || g.Format().ReadabilityEnabled {
		t.Fatalf("default format = %+v", g.Format())
	}
	if slot, err := g.DecodeSlot(code); err != nil || slot != 1 {
		t.Fatalf("default decode = %d, %v", slot, err)
	}
	// Two-character v1 custom-length code still works and carries no checksum.
	short, err := NewWithOptions("42", Options{MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	shortCode, err := short.EncodeSlot(1)
	if err != nil || len(shortCode) != 2 {
		t.Fatalf("short default code = %q, %v", shortCode, err)
	}
	if _, err := ValidateChecksum(shortCode, Options{}); !errors.Is(err, ErrChecksumNotEnabled) {
		t.Fatalf("checksum should be disabled by default: %v", err)
	}
}

func TestPublicChecksumFeature(t *testing.T) {
	options := checksumOptions()
	generator, err := NewWithOptions("handyid-example-a", options)
	if err != nil {
		t.Fatal(err)
	}
	if !generator.Format().ChecksumEnabled || generator.Format().Version != 1 ||
		generator.Format().ChecksumWidth != 1 || generator.Format().ChecksumVersion != 1 {
		t.Fatalf("checksum format metadata = %+v", generator.Format())
	}
	const capacity = 215_578_947_368_000
	if generator.TotalSlots() != capacity {
		t.Fatalf("checksum capacity = %d, want %d", generator.TotalSlots(), capacity)
	}
	if total, err := CapacityForOptions(options); err != nil || total != capacity {
		t.Fatalf("CapacityForOptions = %d, %v", total, err)
	}
	code, err := generator.EncodeSlot(42)
	if err != nil || len(code) != 4 {
		t.Fatalf("checksum encode = %q, %v", code, err)
	}
	if slot, err := generator.DecodeSlot(code); err != nil || slot != 42 {
		t.Fatalf("checksum decode = %d, %v", slot, err)
	}
	validation, err := ValidateChecksum(code, options)
	if err != nil || !validation.Valid || !validation.ChecksumOK || validation.Length != 4 || validation.DataLength != 3 {
		t.Fatalf("ValidateChecksum = %+v, %v", validation, err)
	}
	mutated := []byte(code)
	if mutated[0] == '3' {
		mutated[0] = '4'
	} else {
		mutated[0] = '3'
	}
	if _, err := ValidateChecksum(string(mutated), options); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("mutated ValidateChecksum error = %v", err)
	}
	if _, err := generator.DecodeSlot(string(mutated)); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("mutated DecodeSlot error = %v", err)
	}
	if generator.ValidCode(string(mutated)) {
		t.Fatal("ValidCode accepted mutated checksum code")
	}
	// Custom total lengths: 5-char total = 4 data + 1 checksum.
	five, err := NewWithOptions("handyid-example-a", Options{
		MinLength: 5, MaxLength: 5,
		Checksum: &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	fiveCode, err := five.EncodeSlot(1)
	if err != nil || len(fiveCode) != 5 {
		t.Fatalf("5-char total code = %q, %v", fiveCode, err)
	}
	if slot, err := five.DecodeSlot(fiveCode); err != nil || slot != 1 {
		t.Fatalf("5-char decode = %d, %v", slot, err)
	}
	if _, err := NewWithOptions("s", Options{MinLength: 1, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true}}); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("min length 1 with checksum error = %v", err)
	}
	if _, err := NewWithOptions("s", Options{Alphabet: "0123456789ABCDEF", Checksum: &ChecksumOptions{Enabled: true}}); !errors.Is(err, ErrUnsupportedChecksumBase) {
		t.Fatalf("unsupported checksum base error = %v", err)
	}
}

func TestPublicReadabilityFeature(t *testing.T) {
	options := Options{
		MinLength: 4,
		MaxLength: 4,
		Readability: &ReadabilityOptions{
			Enabled:            true,
			MaxConsecutiveSame: 2,
		},
	}
	generator, err := NewWithOptions("readability-public", options)
	if err != nil {
		t.Fatal(err)
	}
	if !generator.Format().ReadabilityEnabled || generator.Format().MaxConsecutiveSame != 2 ||
		generator.Format().Version != 1 || generator.Format().ChecksumEnabled {
		t.Fatalf("readability format = %+v", generator.Format())
	}
	if generator.TotalSlots() >= 160000 {
		t.Fatalf("readability capacity %d should be less than 160000", generator.TotalSlots())
	}
	seen := map[string]int64{}
	for slot := int64(1); slot <= generator.TotalSlots(); slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if len(code) != 4 {
			t.Fatalf("code %q length %d", code, len(code))
		}
		for i := 0; i+2 < len(code); i++ {
			if code[i] == code[i+1] && code[i+1] == code[i+2] {
				t.Fatalf("code %q has triple repeat", code)
			}
		}
		if _, dup := seen[code]; dup {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = slot
		if decoded, err := generator.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v", code, decoded, err)
		}
	}
	if int64(len(seen)) != generator.TotalSlots() {
		t.Fatalf("unique codes %d != capacity %d", len(seen), generator.TotalSlots())
	}
	// Readability + checksum + boundary.
	comboOptions := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{
			Enabled:               true,
			MaxConsecutiveSame:    2,
			CheckChecksumBoundary: true,
		},
	}
	combo, err := NewWithOptions("combo-seed", comboOptions)
	if err != nil {
		t.Fatal(err)
	}
	for slot := int64(1); slot <= 50; slot++ {
		code, err := combo.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i+2 < len(code); i++ {
			if code[i] == code[i+1] && code[i+1] == code[i+2] {
				t.Fatalf("combo code %q has triple repeat", code)
			}
		}
		if _, err := ValidateChecksum(code, checksumOptions()); err != nil {
			t.Fatalf("combo checksum: %v", err)
		}
		if validation, err := ValidateCode(code, comboOptions); err != nil || !validation.Valid || !validation.ChecksumOK || !validation.ReadabilityOK {
			t.Fatalf("combo ValidateCode %q = %+v, %v", code, validation, err)
		}
		if decoded, err := combo.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("combo decode %q = %d, %v", code, decoded, err)
		}
	}
}

func TestPublicSuggestCorrections(t *testing.T) {
	options := checksumOptions()
	generator, err := NewWithOptions("handyid-example-a", options)
	if err != nil {
		t.Fatal(err)
	}
	code, err := generator.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	// Valid input is reported as VALID and is not modified.
	valid, err := SuggestCorrections(code, CorrectionOptions{Options: options})
	if err != nil || valid.Status != CorrectionValid || valid.Count != 0 || !valid.ChecksumValidated {
		t.Fatalf("valid suggestion = %+v, %v", valid, err)
	}
	// Single substitution yields candidates but never mutates input or forces
	// a single ambiguous answer.
	mutated := []byte(code)
	mutated[1] = '3'
	if mutated[1] == code[1] {
		mutated[1] = '4'
	}
	input := string(mutated)
	result, err := SuggestCorrections(input, CorrectionOptions{Options: options})
	if err != nil {
		t.Fatal(err)
	}
	if result.Input != input || result.Count == 0 || result.ChecksumValidated != true {
		t.Fatalf("suggestion result = %+v", result)
	}
	if result.Count == 1 && (result.Status != CorrectionUniqueCandidate || !result.Unique) {
		t.Fatalf("unique status mismatch: %+v", result)
	}
	if result.Count > 1 && (result.Status != CorrectionMultipleCandidates || result.Unique) {
		t.Fatalf("multiple status mismatch: %+v", result)
	}
	foundOriginal := false
	for _, candidate := range result.Candidates {
		if candidate.Code == code {
			foundOriginal = true
		}
		if _, err := generator.DecodeSlot(candidate.Code); err != nil {
			t.Fatalf("candidate %q invalid: %v", candidate.Code, err)
		}
	}
	if !foundOriginal {
		t.Fatalf("original %q missing from suggestions for %q", code, input)
	}
	// Without checksum enabled, suggestions still work but are not marked
	// checksum-validated.
	plain, err := SuggestCorrections("yDaJ", CorrectionOptions{Options: Options{MinLength: 4, MaxLength: 4}})
	if err != nil || plain.ChecksumValidated {
		t.Fatalf("plain suggestion = %+v, %v", plain, err)
	}
	if plain.Status != CorrectionValid {
		t.Fatalf("plain valid suggestion status = %s", plain.Status)
	}
	// Readability filters candidates: disabled pattern or repeated chars are
	// not suggested.
	readOptions := Options{
		MinLength:   4,
		MaxLength:   4,
		Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
	}
	readGen, err := NewWithOptions("read-seed", readOptions)
	if err != nil {
		t.Fatal(err)
	}
	readCode, _ := readGen.EncodeSlot(7)
	readMutated := []byte(readCode)
	readMutated[0] = readMutated[1]
	filtered, err := SuggestCorrections(string(readMutated), CorrectionOptions{Options: readOptions})
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range filtered.Candidates {
		for i := 0; i+1 < len(candidate.Code); i++ {
			if candidate.Code[i] == candidate.Code[i+1] {
				t.Fatalf("readability-violating candidate %q suggested", candidate.Code)
			}
		}
	}
	// Expected length insertion recovers a shorter code.
	inserted, err := SuggestCorrections("345", CorrectionOptions{Options: Options{MinLength: 4, MaxLength: 4}, ExpectedLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	if inserted.Count == 0 && inserted.Status != CorrectionNoCandidate {
		t.Fatalf("insertion status = %+v", inserted)
	}
	if _, err := SuggestCorrections("345", CorrectionOptions{Options: options, ExpectedLength: 1}); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("bad expected length error = %v", err)
	}
}

func TestPublicSeedProfilesAndHistoricalSeeds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	document := `{
  "schema_version": 1,
  "active_key_id": "K002",
  "profiles": [
    {
      "key_id": "K001",
      "format_version": 1,
      "seed": "historical-old-seed",
      "alphabet": "3457DFHJPRTaefhjnrty",
      "min_length": 4,
      "max_length": 12
    },
    {
      "key_id": "K002",
      "format_version": 1,
      "seed": "new-seed",
      "checksum": {"enabled": true, "version": 1}
    },
    {
      "key_id": "K003",
      "format_version": 1,
      "seed": "readable-seed",
      "min_length": 4,
      "max_length": 4,
      "readability": {
        "enabled": true,
        "max_consecutive_same": 2,
        "forbidden_patterns": ["FFF"]
      }
    }
  ]
}`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := LoadSeedProfiles(path)
	if err != nil {
		t.Fatalf("LoadSeedProfiles: %v", err)
	}
	if store.ActiveKeyID() != "K002" || len(store.Profiles()) != 3 {
		t.Fatalf("store metadata = %q, %d profiles", store.ActiveKeyID(), len(store.Profiles()))
	}
	profile, err := store.GetSeedProfile("K001")
	if err != nil || profile.FormatVersion != 1 || profile.Seed != "historical-old-seed" {
		t.Fatalf("GetSeedProfile(K001) = %+v, %v", profile, err)
	}
	if _, err := store.GetSeedProfile(""); !errors.Is(err, ErrProfileRequired) {
		t.Fatalf("empty key ID error = %v", err)
	}
	if _, err := store.GetSeedProfile("K999"); !errors.Is(err, ErrUnknownKeyID) {
		t.Fatalf("unknown key ID error = %v", err)
	}

	// Historical V1 ID under K001 is unchanged.
	oldGenerator, err := NewWithOptions("historical-old-seed", Options{})
	if err != nil {
		t.Fatal(err)
	}
	oldCode, err := oldGenerator.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := store.DecodeWithFormatVersion(1, "K001", oldCode)
	if err != nil || decoded != 42 {
		t.Fatalf("historical decode = %d, %v; want 42", decoded, err)
	}
	if _, err := store.DecodeWithFormatVersion(2, "K001", oldCode); !errors.Is(err, ErrUnknownFormatVersion) {
		t.Fatalf("format version 2 error = %v", err)
	}

	// K002 is checksum enabled (single format v1 + feature).
	newCode, err := store.EncodeWithKeyID("K002", 42)
	if err != nil || len(newCode) != 4 {
		t.Fatalf("K002 encode = %q, %v", newCode, err)
	}
	if _, err := ValidateChecksum(newCode, Options{Checksum: &ChecksumOptions{Enabled: true}}); err != nil {
		t.Fatalf("K002 checksum validation: %v", err)
	}
	decodedNew, err := store.DecodeWithKeyID("K002", newCode)
	if err != nil || decodedNew != 42 {
		t.Fatalf("K002 decode = %d, %v", decodedNew, err)
	}

	// K003 is readability enabled.
	readCode, err := store.EncodeWithKeyID("K003", 42)
	if err != nil || strings.Contains(readCode, "FFF") {
		t.Fatalf("K003 encode = %q, %v", readCode, err)
	}
	if decodedRead, err := store.DecodeWithKeyID("K003", readCode); err != nil || decodedRead != 42 {
		t.Fatalf("K003 decode = %d, %v", decodedRead, err)
	}

	// Invalid profile documents and seed non-disclosure.
	bad := []string{
		`{"profiles":[]}`,
		`{"active_key_id":"NOPE","profiles":[{"key_id":"K","format_version":1,"seed":"s"}]}`,
		`{"profiles":[{"key_id":"K","format_version":2,"seed":"s"}]}`,
		`{"profiles":[{"key_id":"","format_version":1,"seed":"s"}]}`,
		`{"profiles":[{"key_id":"K","format_version":1,"seed":"   "}]}`,
		`{"profiles":[{"key_id":"K","format_version":1,"seed":"s","checksum":{"enabled":true,"version":9}}]}`,
		`{"profiles":[{"key_id":"K","format_version":1,"seed":"s"},{"key_id":"K","format_version":1,"seed":"t"}]}`,
		`{"schema_version":99,"profiles":[{"key_id":"K","format_version":1,"seed":"s"}]}`,
	}
	for _, doc := range bad {
		if _, err := ParseSeedProfiles([]byte(doc)); err == nil {
			t.Fatalf("accepted invalid profile document: %s", doc)
		}
	}
	// Forward-compatible schema additions are ignored; seeds never leak.
	if _, err := ParseSeedProfiles([]byte(`{"schema_version":1,"future":true,"profiles":[{"key_id":"K","format_version":1,"seed":"s","future":1}]}`)); err != nil {
		t.Fatalf("forward-compatible profile rejected: %v", err)
	}
	_, err = ParseSeedProfiles([]byte(`{"profiles":[{"key_id":"K","format_version":2,"seed":"secret-value"}]}`))
	if err == nil || strings.Contains(err.Error(), "secret-value") {
		t.Fatalf("profile error leaked seed or did not fail: %v", err)
	}
}

func TestPublicSuggestCorrectionsInsertionDeletionAndNonAdjacent(t *testing.T) {
	options := Options{MinLength: 4, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true}}
	generator, err := NewWithOptions("correction-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	code, err := generator.EncodeSlot(99)
	if err != nil {
		t.Fatal(err)
	}
	// Missing one character: input too short; explicit expected length enables
	// insertion candidates and must recover the original code.
	missing := code[:1] + code[2:]
	result, err := SuggestCorrections(missing, CorrectionOptions{Options: options, ExpectedLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	foundInsert := false
	for _, candidate := range result.Candidates {
		if candidate.Code == code && candidate.Operation == CorrectionOpInsertion {
			foundInsert = true
		}
	}
	if !foundInsert {
		t.Fatalf("original code %q not recovered by insertion suggestions for %q: %+v", code, missing, result)
	}
	// Extra one character: input too long; explicit expected length enables
	// deletion candidates.
	extra := code + string(BaseAlphabet[0])
	result, err = SuggestCorrections(extra, CorrectionOptions{Options: options, ExpectedLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	foundDelete := false
	for _, candidate := range result.Candidates {
		if candidate.Code == code && candidate.Operation == CorrectionOpDeletion {
			foundDelete = true
		}
	}
	if !foundDelete {
		t.Fatalf("original code %q not recovered by deletion suggestions for %q: %+v", code, extra, result)
	}
	// Without expected length, insertion/deletion are never guessed.
	noExpected, err := SuggestCorrections(missing, CorrectionOptions{Options: options})
	if err != nil {
		t.Fatal(err)
	}
	if noExpected.Status != CorrectionInvalidLength || noExpected.Count != 0 {
		t.Fatalf("missing without expected length = %+v", noExpected)
	}
	// Non-adjacent swap is only generated when explicitly enabled and is
	// labeled as its own heuristic operation.
	swapped := []byte(code)
	swapped[0], swapped[3] = swapped[3], swapped[0]
	if string(swapped) != code {
		without, err := SuggestCorrections(string(swapped), CorrectionOptions{Options: options})
		if err != nil {
			t.Fatal(err)
		}
		for _, candidate := range without.Candidates {
			if candidate.Operation == CorrectionOpNonAdjacentSwap {
				t.Fatalf("non-adjacent swap emitted without IncludeNonAdjacent: %+v", candidate)
			}
		}
		with, err := SuggestCorrections(string(swapped), CorrectionOptions{Options: options, IncludeNonAdjacent: true})
		if err != nil {
			t.Fatal(err)
		}
		foundSwap := false
		for _, candidate := range with.Candidates {
			if candidate.Code == code && candidate.Operation == CorrectionOpNonAdjacentSwap {
				foundSwap = true
			}
		}
		if !foundSwap {
			t.Fatalf("original code %q not recovered by non-adjacent swap suggestion: %+v", code, with)
		}
	}
}
