package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestCLIShortProducerSignatureEncodeDecode(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	code, stdout, stderr := runCLI("encode", "-seed", "cli-sign-seed", "-slot", "42", "-enhanced", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed encode exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)["code"].(string)
	code, stdout, stderr = runCLI("encode", "-seed", "cli-sign-seed", "-slot", "42", "-enhanced")
	if code != 0 || stderr != "" {
		t.Fatalf("plain encode exit=%d stderr=%q", code, stderr)
	}
	plain := decodeObject(t, stdout)["code"].(string)
	if len(encoded) != len(plain)+DefaultSignatureLengthForTest {
		t.Fatalf("signed code %q length = %d, want plain %q + 4", encoded, len(encoded), plain)
	}
	if !strings.HasPrefix(encoded, plain) {
		t.Fatalf("signed code %q does not start with core %q", encoded, plain)
	}
	for i := 0; i+1 < len(encoded); i++ {
		if encoded[i] == encoded[i+1] {
			t.Fatalf("signed code %q has adjacent duplicate at %d", encoded, i)
		}
	}

	code, stdout, stderr = runCLI("decode", "-seed", "cli-sign-seed", "-code", encoded, "-enhanced", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("signed decode exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["slot"] != float64(42) || got["slot_text"] != "42" {
		t.Fatalf("signed decode output = %v", got)
	}

	// Custom signature length and a wrong key must fail.
	code, stdout, stderr = runCLI("encode", "-seed", "cli-sign-seed", "-slot", "42", "-enhanced",
		"-producer-key", key, "-producer-signature-length", "3")
	if code != 0 || stderr != "" {
		t.Fatalf("length-3 encode exit=%d stderr=%q", code, stderr)
	}
	encoded3 := decodeObject(t, stdout)["code"].(string)
	if len(encoded3) != len(plain)+3 {
		t.Fatalf("length-3 code len = %d, want %d", len(encoded3), len(plain)+3)
	}
	code, _, stderr = runCLI("decode", "-seed", "cli-sign-seed", "-code", encoded3, "-enhanced",
		"-producer-key", key, "-producer-signature-length", "3")
	if code != 0 || stderr != "" {
		t.Fatalf("length-3 decode exit=%d stderr=%q", code, stderr)
	}
	wrongKey := base64.RawURLEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))
	code, stdout, stderr = runCLI("decode", "-seed", "cli-sign-seed", "-code", encoded, "-enhanced", "-producer-key", wrongKey)
	if code == 0 {
		t.Fatalf("wrong key decode unexpectedly succeeded: %s", stdout)
	}
	if !strings.Contains(stderr, "id_signature_verification_failed") {
		t.Fatalf("wrong key stderr = %q", stderr)
	}
	code, _, stderr = runCLI("encode", "-seed", "cli-sign-seed", "-slot", "1", "-producer-signature-length", "4")
	if code == 0 || !strings.Contains(stderr, "producer-key") {
		t.Fatalf("missing key exit=%d stderr=%q", code, stderr)
	}

	// before_checksum layout: unid + sign + checksum.
	code, stdout, stderr = runCLI("encode", "-seed", "cli-sign-seed", "-slot", "42", "-enhanced",
		"-producer-key", key, "-producer-signature-placement", "before_checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("before_checksum encode exit=%d stderr=%q", code, stderr)
	}
	before := decodeObject(t, stdout)["code"].(string)
	unid := plain[:len(plain)-1]
	checksum := plain[len(plain)-1:]
	if len(before) != len(plain)+4 || before[:len(unid)] != unid || before[len(before)-1:] != checksum {
		t.Fatalf("before_checksum layout = %q, want %q + 4-char tag + %q", before, unid, checksum)
	}
	code, stdout, stderr = runCLI("decode", "-seed", "cli-sign-seed", "-code", before, "-enhanced",
		"-producer-key", key, "-producer-signature-placement", "before_checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("before_checksum decode exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["slot"] != float64(42) {
		t.Fatalf("before_checksum decode output = %v", got)
	}
	code, _, _ = runCLI("decode", "-seed", "cli-sign-seed", "-code", before, "-enhanced", "-producer-key", key)
	if code == 0 {
		t.Fatal("before_checksum code verified under after_checksum layout")
	}
}

const DefaultSignatureLengthForTest = 4

func TestCLIStructuredSeedSignatureLayoutRoundTrip(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	code, stdout, stderr := runCLI("seed", "generate", "-seed", "0123456789abcdef0123456789abcdef",
		"-enhanced", "-producer-signature-length", "3", "-producer-signature-placement", "before_checksum")
	if code != 0 || stderr != "" {
		t.Fatalf("seed generate exit=%d stderr=%q", code, stderr)
	}
	seedOut := decodeObject(t, stdout)
	structured := seedOut["structured_seed"].(string)
	config := seedOut["configuration"].(map[string]interface{})
	features := config["features"].(map[string]interface{})
	sig := features["signature"].(map[string]interface{})
	if sig["enabled"] != true || sig["length"] != float64(3) || sig["placement"] != "before_checksum" {
		t.Fatalf("persisted signature config = %v", sig)
	}
	if strings.Contains(structured, key) {
		t.Fatal("structured seed must never contain the signing key")
	}

	code, stdout, stderr = runCLI("encode", "-structured-seed", structured, "-slot", "42", "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("structured signed encode exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)["code"].(string)

	code, stdout, stderr = runCLI("decode", "-structured-seed", structured, "-code", encoded, "-producer-key", key)
	if code != 0 || stderr != "" {
		t.Fatalf("structured signed decode exit=%d stderr=%q", code, stderr)
	}
	if got := decodeObject(t, stdout); got["slot"] != float64(42) {
		t.Fatalf("structured signed decode output = %v", got)
	}
	code, _, stderr = runCLI("decode", "-structured-seed", structured, "-code", encoded)
	if code == 0 || !strings.Contains(stderr, "id_signature_key_required") {
		t.Fatalf("missing key on structured signed decode exit=%d stderr=%q", code, stderr)
	}
}
