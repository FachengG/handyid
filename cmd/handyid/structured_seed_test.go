package main

import (
	"strings"
	"testing"
)

func TestCLIStructuredSeedGenerateInspectAndRecovery(t *testing.T) {
	// Generate a Structured Seed from user-supplied random material with
	// checksum and readability enabled.
	code, stdout, stderr := runCLI("seed", "generate", "-seed", "0123456789abcdef",
		"-checksum", "-readability", "-max-consecutive-same", "2",
		"-min-length", "4", "-max-length", "4", "-candidate-correction")
	if code != 0 || stderr != "" {
		t.Fatalf("seed generate exit=%d stderr=%q", code, stderr)
	}
	generated := decodeObject(t, stdout)
	structuredSeed, _ := generated["structured_seed"].(string)
	if generated["ok"] != true || structuredSeed == "" {
		t.Fatalf("seed generate output = %v", generated)
	}
	parts := strings.Split(structuredSeed, ".")
	if len(parts) != 4 || parts[1] != "HIDSEED1" || len(parts[3]) != 64 {
		t.Fatalf("structured seed layout = %q", structuredSeed)
	}
	configuration, _ := generated["configuration"].(map[string]interface{})
	if configuration["algorithm"] != "handyid-v1" || configuration["min_length"] != float64(4) {
		t.Fatalf("configuration = %v", configuration)
	}
	features := configuration["features"].(map[string]interface{})
	if features["candidate_correction"].(map[string]interface{})["enabled"] != true ||
		features["checksum"].(map[string]interface{})["enabled"] != true ||
		features["readability"].(map[string]interface{})["enabled"] != true {
		t.Fatalf("features = %v", features)
	}
	// Inspect does not reveal random material and reports valid hash.
	code, stdout, stderr = runCLI("seed", "inspect", "-seed", structuredSeed)
	if code != 0 || stderr != "" {
		t.Fatalf("seed inspect exit=%d stderr=%q", code, stderr)
	}
	if strings.Contains(stdout, "0123456789abcdef") {
		t.Fatalf("inspect leaked random material: %s", stdout)
	}
	inspect := decodeObject(t, stdout)
	if inspect["kind"] != "structured" || inspect["hash_valid"] != true ||
		inspect["identifier"] != "HIDSEED1" || inspect["version"] != float64(1) {
		t.Fatalf("inspect output = %v", inspect)
	}
	// Legacy inspect still reports legacy.
	code, stdout, stderr = runCLI("seed", "inspect", "-seed", "legacy-random")
	if code != 0 || stderr != "" || decodeObject(t, stdout)["kind"] != "legacy" {
		t.Fatalf("legacy inspect exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// Encode/decode through -structured-seed recovers configuration and random
	// material without any feature flags.
	code, stdout, stderr = runCLI("encode", "-structured-seed", structuredSeed, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("structured encode exit=%d stderr=%q", code, stderr)
	}
	code1 := decodeObject(t, stdout)["code"].(string)
	if len(code1) != 4 {
		t.Fatalf("structured code = %q", code1)
	}
	// No triple repeats because the stored readability config is applied.
	for i := 0; i+2 < len(code1); i++ {
		if code1[i] == code1[i+1] && code1[i+1] == code1[i+2] {
			t.Fatalf("structured code %q violates stored readability config", code1)
		}
	}
	code, stdout, stderr = runCLI("decode", "-structured-seed", structuredSeed, "-code", code1)
	if code != 0 || stderr != "" {
		t.Fatalf("structured decode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("structured decode output = %v", decodeObject(t, stdout))
	}
	// Passing the structured seed to -seed also routes through structured
	// parsing and reproduces the same output.
	code, stdout, stderr = runCLI("encode", "-seed", structuredSeed, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("structured via -seed exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["code"] != code1 {
		t.Fatalf("structured via -seed produced different code")
	}
	// Encoding the same slot with the configuration disabled gives a
	// different code (config is bound to the seed).
	code, stdout, _ = runCLI("encode", "-seed", "0123456789abcdef", "-slot", "42",
		"-min-length", "4", "-max-length", "4")
	if code != 0 {
		t.Fatal("plain encode failed")
	}
	if decodeObject(t, stdout)["code"] == code1 {
		t.Fatal("structured feature config had no effect")
	}
	// Conflicting explicit flags with structured-seed are rejected.
	code, stdout, stderr = runCLI("encode", "-structured-seed", structuredSeed, "-slot", "1", "-checksum")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "cannot be combined") {
		t.Fatalf("conflict exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Tampered structured seed is rejected (hash mismatch).
	tampered := structuredSeed[:len(structuredSeed)-1] + "0"
	if tampered == structuredSeed {
		tampered = structuredSeed[:len(structuredSeed)-1] + "1"
	}
	code, stdout, stderr = runCLI("seed", "inspect", "-seed", tampered)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "integrity") {
		t.Fatalf("tampered inspect exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI("decode", "-structured-seed", tampered, "-code", code1)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "integrity") {
		t.Fatalf("tampered decode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIStructuredSeedMigration(t *testing.T) {
	const legacy = "handyid-example-a"
	// Legacy output before migration.
	code, stdout, stderr := runCLI("encode", "-seed", legacy, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatal(stderr)
	}
	legacyCode := decodeObject(t, stdout)["code"].(string)
	// Migrate explicitly.
	code, stdout, stderr = runCLI("seed", "migrate", "-seed", legacy)
	if code != 0 || stderr != "" {
		t.Fatalf("seed migrate exit=%d stderr=%q", code, stderr)
	}
	migrated := decodeObject(t, stdout)
	migratedSeed := migrated["structured_seed"].(string)
	config := migrated["configuration"].(map[string]interface{})
	features := config["features"].(map[string]interface{})
	if features["checksum"].(map[string]interface{})["enabled"] != false ||
		features["readability"].(map[string]interface{})["enabled"] != false {
		t.Fatalf("migrated features should be disabled: %v", features)
	}
	// Migrated structured seed reproduces legacy output exactly.
	code, stdout, stderr = runCLI("encode", "-structured-seed", migratedSeed, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("migrated encode exit=%d stderr=%q", code, stderr)
	}
	if decodeObject(t, stdout)["code"] != legacyCode {
		t.Fatalf("migrated output differs: %v vs %q", decodeObject(t, stdout), legacyCode)
	}
	code, stdout, stderr = runCLI("decode", "-structured-seed", migratedSeed, "-code", legacyCode)
	if code != 0 || stderr != "" || decodeObject(t, stdout)["slot"] != float64(42) {
		t.Fatalf("migrated decode exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	// Generate without -seed uses CSPRNG 128-bit Master Seed.
	code, stdout, stderr = runCLI("seed", "generate")
	if code != 0 || stderr != "" {
		t.Fatalf("CSPRNG seed generate exit=%d stderr=%q", code, stderr)
	}
	cspSeed := decodeObject(t, stdout)["structured_seed"].(string)
	parts := strings.Split(cspSeed, ".")
	if len(parts) != 4 || len(parts[0]) != 32 {
		t.Fatalf("CSPRNG structured seed = %q", cspSeed)
	}
	// Migrate still requires -seed.
	code, stdout, stderr = runCLI("seed", "migrate")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "usage") {
		t.Fatalf("seed migrate missing seed exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIEd25519StructuredSeedSignature(t *testing.T) {
	code, stdout, stderr := runCLI("seed", "keygen")
	if code != 0 || stderr != "" {
		t.Fatalf("keygen exit=%d stderr=%q", code, stderr)
	}
	keys := decodeObject(t, stdout)
	pub, _ := keys["public_key"].(string)
	priv, _ := keys["private_key"].(string)
	if pub == "" || priv == "" || keys["key_fingerprint"] == "" {
		t.Fatalf("keygen output = %v", keys)
	}
	// Second key pair for wrong-key testing.
	code, stdout2, _ := runCLI("seed", "keygen")
	if code != 0 {
		t.Fatal("second keygen failed")
	}
	wrongPub := decodeObject(t, stdout2)["public_key"].(string)

	// Unsigned structured seed via deterministic master material.
	code, stdout, stderr = runCLI("seed", "generate", "-seed", "0123456789abcdef", "-enhanced")
	if code != 0 || stderr != "" {
		t.Fatalf("generate exit=%d stderr=%q", code, stderr)
	}
	unsignedSeed := decodeObject(t, stdout)["structured_seed"].(string)
	code, stdout, stderr = runCLI("encode", "-structured-seed", unsignedSeed, "-slot", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("unsigned encode exit=%d stderr=%q", code, stderr)
	}
	unsignedCode := decodeObject(t, stdout)["code"].(string)

	// Sign explicitly; signing is disabled by default.
	code, stdout, stderr = runCLI("seed", "sign", "-seed", unsignedSeed,
		"-private-key", priv, "-key-id", "cli-key-1")
	if code != 0 || stderr != "" {
		t.Fatalf("sign exit=%d stderr=%q", code, stderr)
	}
	signedOutput := decodeObject(t, stdout)
	signedSeed := signedOutput["structured_seed"].(string)
	if signedOutput["signature_algorithm"] != "ed25519" ||
		signedOutput["signature_version"] != "v1" ||
		strings.Count(signedSeed, ".") != 4 {
		t.Fatalf("sign output = %v", signedOutput)
	}
	if strings.Contains(signedSeed, priv) {
		t.Fatal("private key leaked into signed seed")
	}
	// Signed seed still encodes/decodes identically when allowed with a
	// trusted public key.
	code, stdout, stderr = runCLI("encode", "-structured-seed", signedSeed,
		"-signature-public-key", pub, "-slot", "42")
	if code != 0 || stderr != "" || decodeObject(t, stdout)["code"] != unsignedCode {
		t.Fatalf("signed encode exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	// Signed seed without trusted public key is blocked unless explicit
	// override is passed.
	code, stdout, stderr = runCLI("encode", "-structured-seed", signedSeed, "-slot", "42")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "trusted_public_key_required") {
		t.Fatalf("signed encode without key exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI("encode", "-structured-seed", signedSeed,
		"-allow-unverified-signature", "-slot", "42")
	if code != 0 || stderr != "" || decodeObject(t, stdout)["code"] != unsignedCode {
		t.Fatalf("override encode exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	// Auto-detected structured seed via -seed enforces the same signature policy.
	code, stdout, stderr = runCLI("encode", "-seed", signedSeed, "-slot", "42")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "trusted_public_key_required") {
		t.Fatalf("auto signed encode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Wrong public key blocks decode with signature verification failure.
	code, stdout, stderr = runCLI("decode", "-structured-seed", signedSeed,
		"-signature-public-key", wrongPub, "-code", unsignedCode)
	if code != 1 || stdout != "" || !strings.Contains(stderr, "signature_verification_failed") {
		t.Fatalf("wrong key decode exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	// Verify command states.
	code, stdout, stderr = runCLI("seed", "verify", "-seed", signedSeed, "-public-key", pub)
	if code != 0 || stderr != "" {
		t.Fatalf("verify valid exit=%d stderr=%q", code, stderr)
	}
	verified := decodeObject(t, stdout)
	if verified["state"] != "valid" || verified["verified"] != true ||
		verified["signed"] != true || verified["key_id"] != "cli-key-1" {
		t.Fatalf("verify valid output = %v", verified)
	}
	code, stdout, stderr = runCLI("seed", "verify", "-seed", signedSeed)
	if code != 0 || stderr != "" {
		t.Fatalf("verify no key exit=%d stderr=%q", code, stderr)
	}
	noKey := decodeObject(t, stdout)
	if noKey["state"] != "signed_not_verified" || noKey["verified"] != false {
		t.Fatalf("verify no key output = %v", noKey)
	}
	code, stdout, _ = runCLI("seed", "verify", "-seed", signedSeed, "-public-key", wrongPub)
	if code != 1 {
		t.Fatalf("verify wrong key exit=%d, want 1", code)
	}
	if result := decodeObject(t, stdout); result["state"] != "invalid" || result["verified"] != false {
		t.Fatalf("verify wrong key output = %v", result)
	}
	code, stdout, _ = runCLI("seed", "verify", "-seed", unsignedSeed, "-public-key", pub)
	if code != 0 {
		t.Fatalf("verify unsigned exit=%d", code)
	}
	if result := decodeObject(t, stdout); result["state"] != "unsigned" || result["verified"] != false {
		t.Fatalf("verify unsigned output = %v", result)
	}
	// Inspect reports signature metadata and optional verification.
	code, stdout, stderr = runCLI("seed", "inspect", "-seed", signedSeed, "-public-key", pub)
	if code != 0 || stderr != "" {
		t.Fatalf("inspect signed exit=%d stderr=%q", code, stderr)
	}
	inspect := decodeObject(t, stdout)
	if inspect["signature_present"] != true || inspect["signature_status"] != "valid" ||
		inspect["signature_verified"] != true || inspect["signature_key_id"] != "cli-key-1" {
		t.Fatalf("inspect signed output = %v", inspect)
	}
	// Tampered signature byte fails verification.
	parts := strings.Split(signedSeed, ".")
	block := strings.Split(parts[4], ":")
	sig := block[3]
	if sig[0] == 'A' {
		block[3] = "B" + sig[1:]
	} else {
		block[3] = "A" + sig[1:]
	}
	parts[4] = strings.Join(block, ":")
	tampered := strings.Join(parts, ".")
	code, stdout, _ = runCLI("seed", "verify", "-seed", tampered, "-public-key", pub)
	if code != 1 {
		t.Fatalf("tampered verify exit=%d, want 1", code)
	}
	if result := decodeObject(t, stdout); result["state"] != "invalid" {
		t.Fatalf("tampered verify output = %v", result)
	}
	// Explicit signature removal returns the exact unsigned seed.
	code, stdout, stderr = runCLI("seed", "remove-signature", "-seed", signedSeed)
	if code != 0 || stderr != "" {
		t.Fatalf("remove-signature exit=%d stderr=%q", code, stderr)
	}
	removed := decodeObject(t, stdout)
	if removed["structured_seed"] != unsignedSeed || removed["signature_removed"] != true {
		t.Fatalf("remove-signature output = %v", removed)
	}
}
