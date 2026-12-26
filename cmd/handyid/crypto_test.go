package main

import (
	"strings"
	"testing"
)

func TestCLICryptographicFeature(t *testing.T) {
	code, stdout, stderr := runCLI("seed", "generate", "-seed", "000102030405060708090a0b0c0d0e0f", "-cryptographic")
	if code != 0 || stderr != "" {
		t.Fatalf("seed generate cryptographic exit=%d stderr=%q", code, stderr)
	}
	generated := decodeObject(t, stdout)
	structuredSeed, ok := generated["structured_seed"].(string)
	if !ok || structuredSeed == "" {
		t.Fatalf("seed generate output missing structured_seed: %v", generated)
	}
	code, stdout, stderr = runCLI("encode", "-structured-seed", structuredSeed, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("cryptographic encode exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	cryptoCode, _ := encoded["code"].(string)
	if cryptoCode == "" {
		t.Fatalf("cryptographic encode output = %v", encoded)
	}
	code, stdout, stderr = runCLI("decode", "-structured-seed", structuredSeed, "-code", cryptoCode)
	if code != 0 || stderr != "" {
		t.Fatalf("cryptographic decode exit=%d stderr=%q", code, stderr)
	}
	if decoded := decodeObject(t, stdout); decoded["slot"] != float64(42) {
		t.Fatalf("cryptographic decode output = %v", decoded)
	}
	code, stdout, stderr = runCLI("validate", "-structured-seed", structuredSeed, "-code", cryptoCode)
	if code != 0 || stderr != "" {
		t.Fatalf("cryptographic validate exit=%d stderr=%q", code, stderr)
	}
	if valid := decodeObject(t, stdout); valid["valid"] != true {
		t.Fatalf("cryptographic validate output = %v", valid)
	}
	// Cryptographic mode requires a high-entropy Structured Seed.
	code, stdout, stderr = runCLI("encode", "-seed", "legacy-seed", "-slot", "1", "-cryptographic")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "cryptographic_seed_required") {
		t.Fatalf("legacy cryptographic encode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI("seed", "migrate", "-seed", "legacy-seed", "-cryptographic")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "cryptographic_seed_required") {
		t.Fatalf("migrate cryptographic exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Small cryptographic domains fail explicitly.
	code, stdout, stderr = runCLI("seed", "generate", "-seed", "000102030405060708090a0b0c0d0e0f",
		"-cryptographic", "-min-length", "4", "-max-length", "4")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "cryptographic_domain") {
		t.Fatalf("small domain exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// The flag is documented.
	_, help, _ := runCLI("help")
	if !strings.Contains(help, "-cryptographic") {
		t.Fatalf("help missing -cryptographic: %s", help)
	}
}
