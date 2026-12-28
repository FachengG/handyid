package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/FachengG/handyid"
)

func TestCLIStructuredSeedRejectsExplicitFeatureFlags(t *testing.T) {
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.EnhancedOptions())
	if err != nil {
		t.Fatalf("StructureSeed: %v", err)
	}
	seedString := structured.String()
	producerKey := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))

	flagCases := []struct {
		name string
		args []string
	}{
		{"max-consecutive-same", []string{"-max-consecutive-same", "1"}},
		{"max-occurrences", []string{"-max-occurrences", "2"}},
		{"forbidden-pattern", []string{"-forbidden-pattern", "TT"}},
		{"check-checksum-boundary", []string{"-check-checksum-boundary"}},
		{"candidate-correction", []string{"-candidate-correction"}},
		{"producer-signature-length", []string{"-producer-key", producerKey, "-producer-signature-length", "4"}},
		{"profile-file", []string{"-profile-file", "profiles.json"}},
		{"key-id", []string{"-key-id", "K001"}},
	}

	for _, tc := range flagCases {
		for _, paths := range []struct {
			name     string
			seedArgs []string
		}{
			{"structured-seed", append([]string{"-structured-seed", seedString}, tc.args...)},
			{"structured -seed", append([]string{"-seed", seedString}, tc.args...)},
		} {
			for _, command := range []struct {
				name string
				args []string
			}{
				{"encode", []string{"-slot", "1"}},
				{"decode", []string{"-code", "JaD3"}},
				{"validate", []string{"-code", "JaD3"}},
			} {
				args := append([]string{command.name}, paths.seedArgs...)
				args = append(args, command.args...)
				code, stdout, stderr := runCLI(args...)
				if code != 2 || stdout != "" || !strings.Contains(stderr, "cannot be combined") {
					t.Fatalf("%s/%s/%s: exit=%d stdout=%q stderr=%q", command.name, paths.name, tc.name, code, stdout, stderr)
				}
			}
		}
	}
}

func TestCLIStructuredSeedAllowsProducerKeyAndRoundTrip(t *testing.T) {
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.EnhancedOptions())
	if err != nil {
		t.Fatalf("StructureSeed: %v", err)
	}
	seedString := structured.String()

	code, stdout, stderr := runCLI("encode", "-structured-seed", seedString, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("structured-seed encode exit=%d stderr=%q", code, stderr)
	}
	encoded, _ := decodeObject(t, stdout)["code"].(string)
	if encoded == "" {
		t.Fatalf("encode missing code: %s", stdout)
	}
	code, stdout, stderr = runCLI("decode", "-structured-seed", seedString, "-code", encoded)
	if code != 0 || stderr != "" {
		t.Fatalf("structured-seed decode exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["slot"] != float64(42) {
		t.Fatalf("decode output = %v", got)
	}
	code, stdout, stderr = runCLI("validate", "-structured-seed", seedString, "-code", encoded)
	if code != 0 || stderr != "" {
		t.Fatalf("structured-seed validate exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["valid"] != true || got["slot"] != float64(42) {
		t.Fatalf("validate output = %v", got)
	}

	// Structured Seed with producer signature enabled accepts -producer-key.
	code, stdout, stderr = runCLI("seed", "generate", "-seed", "0123456789abcdef0123456789abcdef",
		"-enhanced", "-producer-signature-length", "3")
	if code != 0 || stderr != "" {
		t.Fatalf("seed generate exit=%d stderr=%q", code, stderr)
	}
	signedSeed, _ := decodeObject(t, stdout)["structured_seed"].(string)
	key := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	code, stdout, stderr = runCLI("encode", "-structured-seed", signedSeed, "-slot", "7", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("producer-key encode exit=%d stderr=%q", code, stderr)
	}
	signedCode, _ := decodeObject(t, stdout)["code"].(string)
	code, stdout, stderr = runCLI("decode", "-structured-seed", signedSeed, "-code", signedCode, "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("producer-key decode exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["slot"] != float64(7) {
		t.Fatalf("producer-key decode output = %v", got)
	}
}

func TestCLISeedGeneratePlain(t *testing.T) {
	isLowerHex32 := func(s string) bool {
		if len(s) != 32 {
			return false
		}
		for i := 0; i < len(s); i++ {
			c := s[i]
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return false
			}
		}
		return true
	}

	var seeds [2]string
	for i := range seeds {
		code, stdout, stderr := runCLI("seed", "generate-plain")
		if code != 0 || stderr != "" {
			t.Fatalf("seed generate-plain exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		got := decodeObject(t, stdout)
		if got["ok"] != true {
			t.Fatalf("seed generate-plain output = %v", got)
		}
		plainSeed, _ := got["plain_seed"].(string)
		if !isLowerHex32(plainSeed) {
			t.Fatalf("plain_seed = %q, want 32 lowercase hex characters", plainSeed)
		}
		seeds[i] = plainSeed
	}
	if seeds[0] == seeds[1] {
		t.Fatalf("two seed generate-plain calls returned the same seed %q", seeds[0])
	}

	code, stdout, stderr := runCLI("--help")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "generate-plain") {
		t.Fatalf("top-level help missing generate-plain: exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("seed", "--help")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "generate-plain") {
		t.Fatalf("seed help missing generate-plain: exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("seed", "generate-plain", "-h")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Usage: handyid seed generate-plain") {
		t.Fatalf("seed generate-plain -h: exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
}

func TestCLIValidateProducerSignedIDs(t *testing.T) {
	key := "AAECAwQFBgcICQoLDA0ODw"
	wrongKey := base64.RawURLEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))

	// Signature-only layout from a plain seed.
	code, stdout, stderr := runCLI("encode", "-seed", "42", "-slot", "1", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed encode exit=%d stderr=%q", code, stderr)
	}
	signed, _ := decodeObject(t, stdout)["code"].(string)
	if signed != "y4PRT3TD" {
		t.Fatalf("signed code = %q, want y4PRT3TD", signed)
	}
	code, stdout, stderr = runCLI("validate", "-seed", "42", "-code", signed, "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed validate exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	if got["valid"] != true || got["slot"] != float64(1) || got["signature_ok"] != true || got["tag"] != "T3TD" {
		t.Fatalf("signed validate output = %v", got)
	}
	code, stdout, stderr = runCLI("validate", "-seed", "42", "-code", signed, "-producer-key", wrongKey)
	if code != 1 || stderr != "" {
		t.Fatalf("wrong-key validate exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["valid"] != false || got["error"] != "id_signature_verification_failed" {
		t.Fatalf("wrong-key validate output = %v", got)
	}

	// Checksum + signature layout.
	code, stdout, stderr = runCLI("encode", "-seed", "42", "-slot", "1", "-checksum",
		"-min-length", "5", "-max-length", "13", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("checksum+signed encode exit=%d stderr=%q", code, stderr)
	}
	signedChecksum, _ := decodeObject(t, stdout)["code"].(string)
	if signedChecksum != "y4PRfT3TD" {
		t.Fatalf("checksum+signed code = %q, want y4PRfT3TD", signedChecksum)
	}
	code, stdout, stderr = runCLI("validate", "-seed", "42", "-code", signedChecksum, "-checksum",
		"-min-length", "5", "-max-length", "13", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("checksum+signed validate exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["valid"] != true || got["slot"] != float64(1) || got["signature_ok"] != true {
		t.Fatalf("checksum+signed validate output = %v", got)
	}

	// Structured Seed with embedded producer signature.
	code, stdout, stderr = runCLI("seed", "generate", "-seed", "0123456789abcdef0123456789abcdef",
		"-enhanced", "-producer-signature-length", "3")
	if code != 0 || stderr != "" {
		t.Fatalf("seed generate exit=%d stderr=%q", code, stderr)
	}
	signedSeed, _ := decodeObject(t, stdout)["structured_seed"].(string)
	code, stdout, stderr = runCLI("encode", "-structured-seed", signedSeed, "-slot", "7", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed structured encode exit=%d stderr=%q", code, stderr)
	}
	structuredCode, _ := decodeObject(t, stdout)["code"].(string)
	code, stdout, stderr = runCLI("validate", "-structured-seed", signedSeed, "-code", structuredCode, "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed structured validate exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["valid"] != true || got["slot"] != float64(7) || got["structured_seed"] != true || got["signature_ok"] != true {
		t.Fatalf("signed structured validate output = %v", got)
	}
	code, stdout, stderr = runCLI("validate", "-structured-seed", signedSeed, "-code", structuredCode)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "id_signature_key_required") {
		t.Fatalf("missing-key validate exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIStructuredSeedConflictPrecedesFlagDependencies(t *testing.T) {
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	seedString := structured.String()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"checksum-version", []string{"-checksum-version", "1"}},
		{"producer-signature-length", []string{"-producer-signature-length", "4"}},
		{"producer-signature-placement", []string{"-producer-signature-placement", "before_checksum"}},
		{"seed", []string{"-seed", "42"}},
		{"alphabet", []string{"-alphabet", "01"}},
		{"min-length", []string{"-min-length", "5"}},
		{"max-length", []string{"-max-length", "13"}},
		{"checksum", []string{"-checksum"}},
		{"enhanced", []string{"-enhanced"}},
		{"cryptographic", []string{"-cryptographic"}},
		{"readability", []string{"-readability"}},
	} {
		for _, command := range []struct {
			name string
			args []string
		}{
			{"encode", []string{"-slot", "1"}},
			{"decode", []string{"-code", "JaD3"}},
			{"validate", []string{"-code", "JaD3"}},
		} {
			args := append([]string{command.name, "-structured-seed", seedString}, tc.args...)
			args = append(args, command.args...)
			code, stdout, stderr := runCLI(args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, "cannot be combined") {
				t.Fatalf("%s/%s: exit=%d stdout=%q stderr=%q", command.name, tc.name, code, stdout, stderr)
			}
		}
	}
}
