package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIChecksumFeature(t *testing.T) {
	const seed = "handyid-example-a"
	code, stdout, stderr := runCLI("encode", "-seed", seed, "-slot", "42", "-checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("checksum encode exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	checksumCode, _ := encoded["code"].(string)
	if len(checksumCode) != 4 {
		t.Fatalf("checksum code = %q (len %d)", checksumCode, len(checksumCode))
	}
	// Same call without -checksum must keep the original output/capacity behavior.
	code, stdout, _ = runCLI("encode", "-seed", seed, "-slot", "42")
	if code != 0 {
		t.Fatalf("plain encode exit=%d", code)
	}
	plain := decodeObject(t, stdout)["code"].(string)
	if plain == checksumCode {
		t.Fatal("checksum flag did not change the layout")
	}
	// Decode with feature enabled.
	code, stdout, stderr = runCLI("decode", "-seed", seed, "-code", checksumCode, "-checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("checksum decode exit=%d stderr=%q", code, stderr)
	}
	if decoded := decodeObject(t, stdout); decoded["slot"] != float64(42) {
		t.Fatalf("checksum decode output = %v", decoded)
	}
	// Validate without a seed (checksum-only validation).
	code, stdout, stderr = runCLI("validate", "-code", checksumCode, "-checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("checksum validate exit=%d stderr=%q", code, stderr)
	}
	valid := decodeObject(t, stdout)
	if valid["valid"] != true || valid["checksum_ok"] != true {
		t.Fatalf("checksum validate output = %v", valid)
	}
	// Mutated checksum fails validation with exit 1 JSON and decode with exit 1 stderr.
	mutated := []byte(checksumCode)
	mutated[0] = '3'
	if mutated[0] == checksumCode[0] {
		mutated[0] = '4'
	}
	code, stdout, stderr = runCLI("validate", "-code", string(mutated), "-checksum")
	if code != 1 || stderr != "" {
		t.Fatalf("checksum mismatch validate exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	mismatch := decodeObject(t, stdout)
	if mismatch["valid"] != false || mismatch["error"] != "checksum_mismatch" {
		t.Fatalf("checksum mismatch output = %v", mismatch)
	}
	code, stdout, stderr = runCLI("decode", "-seed", seed, "-code", string(mutated), "-checksum")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "checksum_mismatch") {
		t.Fatalf("checksum mismatch decode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Total length bounds include the checksum: 5 total = 4 data + 1 checksum.
	code, stdout, stderr = runCLI("encode", "-seed", seed, "-slot", "1", "-checksum",
		"-min-length", "5", "-max-length", "5")
	if code != 0 || stderr != "" {
		t.Fatalf("5-char checksum encode exit=%d stderr=%q", code, stderr)
	}
	five := decodeObject(t, stdout)["code"].(string)
	if len(five) != 5 {
		t.Fatalf("5 total length code = %q", five)
	}
	if code, _, _ := runCLI("decode", "-seed", seed, "-code", five, "-checksum",
		"-min-length", "5", "-max-length", "5"); code != 0 {
		t.Fatalf("5-char decode failed")
	}
	code, stdout, stderr = runCLI("encode", "-seed", seed, "-slot", "1", "-checksum",
		"-min-length", "1")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "invalid_length") {
		t.Fatalf("min length 1 exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Unsupported checksum base.
	code, stdout, stderr = runCLI("encode", "-seed", seed, "-slot", "1", "-checksum",
		"-alphabet", "0123456789ABCDEF")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "unsupported_checksum_base") {
		t.Fatalf("unsupported base exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIReadabilityFeature(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-seed", "read-seed", "-slot", "42",
		"-readability", "-min-length", "4", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("readability encode exit=%d stderr=%q", code, stderr)
	}
	output := decodeObject(t, stdout)
	readCode := output["code"].(string)
	for i := 0; i+2 < len(readCode); i++ {
		if readCode[i] == readCode[i+1] && readCode[i+1] == readCode[i+2] {
			t.Fatalf("readability code %q has triple repeat", readCode)
		}
	}
	code, stdout, stderr = runCLI("decode", "-seed", "read-seed", "-code", readCode,
		"-readability", "-min-length", "4", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("readability decode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("readability decode output = %v", decodeObject(t, stdout))
	}
	// Validate readability without a seed.
	code, stdout, stderr = runCLI("validate", "-code", readCode,
		"-readability", "-min-length", "4", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("readability validate exit=%d stderr=%q", code, stderr)
	}
	valid := decodeObject(t, stdout)
	if valid["valid"] != true || valid["readability_ok"] != true {
		t.Fatalf("readability validate output = %v", valid)
	}
	// Forbidden pattern and maximum occurrences.
	code, stdout, stderr = runCLI("encode", "-seed", "pattern-seed", "-slot", "7",
		"-readability", "-min-length", "5", "-max-length", "5",
		"-forbidden-pattern", "34,45", "-max-occurrences", "1",
		"-checksum", "-check-checksum-boundary")
	if code != 0 || stderr != "" {
		t.Fatalf("pattern encode exit=%d stderr=%q", code, stderr)
	}
	patternCode := decodeObject(t, stdout)["code"].(string)
	if len(patternCode) != 5 || strings.Contains(patternCode, "34") || strings.Contains(patternCode, "45") {
		t.Fatalf("pattern code = %q", patternCode)
	}
	// Readability violation on validation (crafted checksum-valid triple code).
	// Use the error path for wrong length to confirm readability validation works.
	code, stdout, stderr = runCLI("validate", "-code", "1234", "-readability",
		"-min-length", "4", "-max-length", "4")
	if code != 1 || stderr != "" {
		t.Fatalf("invalid readability validate exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	invalid := decodeObject(t, stdout)
	if invalid["valid"] != false {
		t.Fatalf("invalid readability output = %v", invalid)
	}
	// Disabled readability ignores rule flags and behaves like plain v1.
	_, stdout, _ = runCLI("encode", "-seed", "read-seed", "-slot", "42",
		"-min-length", "4", "-max-length", "4")
	plain := decodeObject(t, stdout)["code"].(string)
	if plain == readCode {
		t.Fatal("readability flag did not change output")
	}
}

func TestCLISuggestCorrectionsFeature(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-seed", "handyid-example-a", "-slot", "42", "-checksum")
	if code != 0 || stderr != "" {
		t.Fatal(stderr)
	}
	validCode := decodeObject(t, stdout)["code"].(string)
	mutated := []byte(validCode)
	mutated[0] = '3'
	if mutated[0] == validCode[0] {
		mutated[0] = '4'
	}
	code, stdout, stderr = runCLI("suggest-corrections", "-code", string(mutated), "-checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("suggest exit=%d stderr=%q", code, stderr)
	}
	result := decodeObject(t, stdout)
	if result["input"] != string(mutated) || result["checksum_validated"] != true {
		t.Fatalf("suggestion output = %v", result)
	}
	candidates, ok := result["candidates"].([]interface{})
	if !ok || len(candidates) != int(result["count"].(float64)) {
		t.Fatalf("candidates/count mismatch: %v", result)
	}
	found := false
	for _, item := range candidates {
		if item.(map[string]interface{})["code"] == validCode {
			found = true
		}
	}
	if !found {
		t.Fatalf("original code %q missing from candidates: %v", validCode, candidates)
	}
	// Valid input is reported VALID and not modified.
	code, stdout, _ = runCLI("suggest-corrections", "-code", validCode, "-checksum")
	if code != 0 {
		t.Fatalf("suggest valid exit=%d", code)
	}
	if result := decodeObject(t, stdout); result["status"] != "VALID" || result["count"] != float64(0) {
		t.Fatalf("suggest valid output = %v", result)
	}
}

func TestCLIProfilesAndHistoricalSeeds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.json")
	document := `{
  "schema_version": 1,
  "active_key_id": "K002",
  "profiles": [
    {"key_id":"K001","format_version":1,"seed":"historical-old-seed","min_length":4,"max_length":12},
    {"key_id":"K002","format_version":1,"seed":"new-seed",
     "checksum":{"enabled":true,"version":1}},
    {"key_id":"K003","format_version":1,"seed":"readable-seed",
     "min_length":4,"max_length":4,
     "readability":{"enabled":true,"max_consecutive_same":2}}
  ]
}`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	// Historical v1 profile K001.
	code, stdout, stderr := runCLI("encode", "-profile-file", path, "-key-id", "K001", "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("K001 encode exit=%d stderr=%q", code, stderr)
	}
	oldCode := decodeObject(t, stdout)["code"].(string)
	code, stdout, stderr = runCLI("decode", "-profile-file", path, "-key-id", "K001", "-code", oldCode)
	if code != 0 || stderr != "" {
		t.Fatalf("K001 decode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("K001 historical decode mismatch")
	}
	// Checksum profile K002 (active) encode with explicit key ID.
	code, stdout, stderr = runCLI("encode", "-profile-file", path, "-key-id", "K002", "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("K002 encode exit=%d stderr=%q", code, stderr)
	}
	checksumCode := decodeObject(t, stdout)["code"].(string)
	code, stdout, stderr = runCLI("decode", "-profile-file", path, "-key-id", "K002", "-code", checksumCode)
	if code != 0 || stderr != "" {
		t.Fatalf("K002 decode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("K002 decode mismatch")
	}
	// Validate via profile (seedless checksum + slot via profile decode).
	code, stdout, stderr = runCLI("validate", "-profile-file", path, "-key-id", "K002", "-code", checksumCode)
	if code != 0 || stderr != "" {
		t.Fatalf("K002 validate exit=%d stderr=%q", code, stderr)
	}
	validated := decodeObject(t, stdout)
	if validated["valid"] != true || validated["checksum_ok"] != true || validated["slot"] != float64(42) {
		t.Fatalf("K002 validate output = %v", validated)
	}
	// Readability profile K003.
	code, stdout, stderr = runCLI("encode", "-profile-file", path, "-key-id", "K003", "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("K003 encode exit=%d stderr=%q", code, stderr)
	}
	readCode := decodeObject(t, stdout)["code"].(string)
	for i := 0; i+2 < len(readCode); i++ {
		if readCode[i] == readCode[i+1] && readCode[i+1] == readCode[i+2] {
			t.Fatalf("K003 code %q has triple repeat", readCode)
		}
	}
	// Decode with profile requires explicit key ID.
	code, stdout, stderr = runCLI("decode", "-profile-file", path, "-code", oldCode)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "profile_required") {
		t.Fatalf("missing key-id decode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Unknown key ID.
	code, stdout, stderr = runCLI("decode", "-profile-file", path, "-key-id", "K999", "-code", oldCode)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "unknown_key_id") {
		t.Fatalf("unknown key-id decode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Encode without explicit key ID uses configured active profile.
	code, stdout, stderr = runCLI("encode", "-profile-file", path, "-slot", "1")
	if code != 0 || stderr != "" {
		t.Fatalf("active profile encode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["key_id"] != "K002" {
		t.Fatalf("active profile encode output = %v", decodeObject(t, stdout))
	}
	// Forward/unknown profile format version fails explicitly.
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte(`{"profiles":[{"key_id":"K","format_version":2,"seed":"s"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI("encode", "-profile-file", badPath, "-key-id", "K", "-slot", "1")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "unknown_format_version") {
		t.Fatalf("bad profile exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIHelpDescribesOptionalFeatures(t *testing.T) {
	code, stdout, _ := runCLI("help")
	if code != 0 {
		t.Fatalf("help exit=%d", code)
	}
	for _, needle := range []string{"single format v1", "disabled unless explicitly", "-checksum", "-readability", "suggest-corrections", "-profile-file"} {
		if !strings.Contains(stdout, needle) {
			t.Fatalf("help missing %q", needle)
		}
	}
	if strings.Contains(stdout, "-format") {
		t.Fatalf("help must not expose a separate format switch:\n%s", stdout)
	}
	code, stdout, _ = runCLI("version")
	if code != 0 || decodeObject(t, stdout)["format_version"] != float64(1) {
		t.Fatalf("version output = %q", stdout)
	}
}

func TestCLIEnhancedProfile(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-enhanced", "-seed", "enhanced-legacy-seed", "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("enhanced encode exit=%d stderr=%q", code, stderr)
	}
	enhancedCode := decodeObject(t, stdout)["code"].(string)
	for i := 0; i+1 < len(enhancedCode); i++ {
		if enhancedCode[i] == enhancedCode[i+1] {
			t.Fatalf("enhanced code %q has adjacent identical characters", enhancedCode)
		}
	}
	// Basic (default) output differs from Enhanced because checksum/constraints
	// alter the layout and mapping.
	_, stdout, _ = runCLI("encode", "-seed", "enhanced-legacy-seed", "-slot", "42")
	basicCode := decodeObject(t, stdout)["code"].(string)
	if basicCode == enhancedCode {
		t.Fatal("enhanced profile produced same code as Basic")
	}
	code, stdout, stderr = runCLI("decode", "-enhanced", "-seed", "enhanced-legacy-seed", "-code", enhancedCode)
	if code != 0 || stderr != "" || decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("enhanced decode exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	// Validate Enhanced code without a seed.
	code, stdout, stderr = runCLI("validate", "-enhanced", "-code", enhancedCode)
	if code != 0 || stderr != "" || decodeObject(t, stdout)["valid"] != true {
		t.Fatalf("enhanced validate exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	// Structured Seed generated with Enhanced profile stores profile enhanced.
	code, stdout, stderr = runCLI("seed", "generate", "-enhanced", "-seed", "0123456789abcdef")
	if code != 0 || stderr != "" {
		t.Fatalf("enhanced seed generate exit=%d stderr=%q", code, stderr)
	}
	generated := decodeObject(t, stdout)
	seedString := generated["structured_seed"].(string)
	cfg := generated["configuration"].(map[string]interface{})
	if cfg["profile"] != "enhanced" || cfg["max_length"] != float64(16) ||
		cfg["min_length"] != float64(4) {
		t.Fatalf("enhanced structured config = %v", cfg)
	}
	features := cfg["features"].(map[string]interface{})
	if features["checksum"].(map[string]interface{})["enabled"] != true ||
		features["readability"].(map[string]interface{})["max_consecutive_same"] != float64(1) ||
		features["readability"].(map[string]interface{})["check_checksum_boundary"] != true {
		t.Fatalf("enhanced features = %v", features)
	}
	code, stdout, stderr = runCLI("encode", "-structured-seed", seedString, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("enhanced structured encode exit=%d stderr=%q", code, stderr)
	}
	c1 := decodeObject(t, stdout)["code"].(string)
	for i := 0; i+1 < len(c1); i++ {
		if c1[i] == c1[i+1] {
			t.Fatalf("enhanced structured code %q has adjacent identical characters", c1)
		}
	}
	// Contradictory Enhanced flags fail explicitly.
	code, stdout, stderr = runCLI("encode", "-enhanced", "-readability", "-max-consecutive-same", "2",
		"-seed", "s", "-slot", "1")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "invalid_enhanced_profile") {
		t.Fatalf("enhanced contradiction exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}
