package main

import (
	"strings"
	"testing"

	"github.com/FachengG/handyid"
)

func TestCLISeedInspectPlainFields(t *testing.T) {
	code, stdout, stderr := runCLI("seed", "inspect", "-seed", "42")
	if code != 0 || stderr != "" {
		t.Fatalf("inspect exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	want := map[string]interface{}{
		"ok":                          true,
		"encoding":                    "v1",
		"kind":                        "legacy",
		"legacy":                      true,
		"valid":                       true,
		"plain_ready":                 true,
		"needs_trim":                  false,
		"profile":                     "basic",
		"alphabet":                    handyid.BaseAlphabet,
		"min_length":                  float64(4),
		"max_length":                  float64(12),
		"total_slots":                 float64(4311578947360000),
		"total_slots_text":            "4311578947360000",
		"total_slots_overflows_int64": false,
		"checksum":                    false,
		"readability":                 false,
		"enhanced":                    false,
		"producer_signature":          false,
		"cryptographic":               false,
	}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("inspect plain %q = %v, want %v\nfull: %v", key, got[key], value, got)
		}
	}
}

func TestCLISeedInspectPlainWhitespace(t *testing.T) {
	code, stdout, stderr := runCLI("seed", "inspect", "-seed", " 42 ")
	if code != 0 || stderr != "" {
		t.Fatalf("inspect whitespace exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	if got["ok"] != true || got["kind"] != "legacy" || got["legacy"] != true || got["encoding"] != "v1" {
		t.Fatalf("whitespace inspect legacy keys = %v", got)
	}
	if got["valid"] != true || got["plain_ready"] != false || got["needs_trim"] != true {
		t.Fatalf("whitespace inspect validity = %v", got)
	}
	if got["profile"] != "basic" || got["alphabet"] != handyid.BaseAlphabet ||
		got["min_length"] != float64(4) || got["max_length"] != float64(12) ||
		got["total_slots"] != float64(4311578947360000) ||
		got["total_slots_text"] != "4311578947360000" ||
		got["total_slots_overflows_int64"] != false {
		t.Fatalf("whitespace inspect metadata = %v", got)
	}
}

func TestCLISeedInspectStructuredEnhancedFields(t *testing.T) {
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.EnhancedOptions())
	if err != nil {
		t.Fatalf("StructureSeed: %v", err)
	}
	code, stdout, stderr := runCLI("seed", "inspect", "-seed", structured.String())
	if code != 0 || stderr != "" {
		t.Fatalf("inspect structured exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	// Existing structured output keys remain present.
	if got["ok"] != true || got["kind"] != "structured" || got["structured"] != true ||
		got["encoding"] != "v1" || got["legacy"] != false ||
		got["version"] != float64(1) || got["identifier"] != "HIDSEED1" ||
		got["algorithm"] != "handyid-v1" || got["hash_valid"] != true ||
		got["signature_present"] != false || got["signature_status"] != "unsigned" {
		t.Fatalf("structured existing keys = %v", got)
	}
	if got["hash"] != structured.Hash() || got["configuration"] == nil {
		t.Fatalf("structured hash/configuration = %v", got)
	}
	// Enriched SeedInfo fields.
	want := map[string]interface{}{
		"valid":                       true,
		"plain_ready":                 false,
		"needs_trim":                  false,
		"profile":                     "enhanced",
		"alphabet":                    handyid.BaseAlphabet,
		"min_length":                  float64(4),
		"max_length":                  float64(16),
		"total_slots":                 float64(0),
		"total_slots_text":            "16024522975128986079",
		"total_slots_overflows_int64": true,
		"checksum":                    true,
		"readability":                 true,
		"enhanced":                    true,
		"producer_signature":          false,
		"cryptographic":               false,
	}
	for key, value := range want {
		if got[key] != value {
			t.Fatalf("inspect structured %q = %v, want %v\nfull: %v", key, got[key], value, got)
		}
	}
}

func TestCLISeedInspectInvalidSeedError(t *testing.T) {
	code, stdout, stderr := runCLI("seed", "inspect", "-seed", "   ")
	if code != 1 || stdout != "" {
		t.Fatalf("invalid inspect exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	errObj := decodeObject(t, stderr)
	if errObj["ok"] != false || errObj["error"] != "invalid_seed" {
		t.Fatalf("invalid inspect error = %v", errObj)
	}

	code, stdout, stderr = runCLI("seed", "inspect", "-seed", "a.HIDSEED1.b")
	if code != 1 || stdout != "" {
		t.Fatalf("malformed structured inspect exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	errObj = decodeObject(t, stderr)
	if errObj["ok"] != false || errObj["error"] != "invalid_structured_seed" {
		t.Fatalf("malformed structured inspect error = %v", errObj)
	}
}

func TestCLISeedInspectFeatureFlags(t *testing.T) {
	options := handyid.EnhancedOptions()
	options.Signature = &handyid.SignatureOptions{
		Enabled:   true,
		Length:    8,
		Placement: handyid.SignaturePlacementAfterChecksum,
	}
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", options)
	if err != nil {
		t.Fatalf("StructureSeed: %v", err)
	}
	code, stdout, stderr := runCLI("seed", "inspect", "-seed", structured.String())
	if code != 0 || stderr != "" {
		t.Fatalf("inspect producer seed exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	if got["producer_signature"] != true || got["cryptographic"] != false || got["enhanced"] != true {
		t.Fatalf("producer signature fields = %v", got)
	}

	cryptographic, err := handyid.GenerateStructuredSeed(handyid.CryptographicOptions())
	if err != nil {
		t.Fatalf("GenerateStructuredSeed cryptographic: %v", err)
	}
	code, stdout, stderr = runCLI("seed", "inspect", "-seed", cryptographic.String())
	if code != 0 || stderr != "" {
		t.Fatalf("inspect cryptographic exit=%d stderr=%q", code, stderr)
	}
	got = decodeObject(t, stdout)
	if got["cryptographic"] != true || got["producer_signature"] != false || got["profile"] != "custom" {
		t.Fatalf("cryptographic fields = %v", got)
	}
}

func TestCLISeedInspectTamperedSignatureStillValid(t *testing.T) {
	structured, err := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.EnhancedOptions())
	if err != nil {
		t.Fatalf("StructureSeed: %v", err)
	}
	publicKey, privateKey, err := handyid.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatalf("GenerateEd25519KeyPair: %v", err)
	}
	_ = publicKey
	signed, err := structured.SignEd25519(privateKey, "v110-key")
	if err != nil {
		t.Fatalf("SignEd25519: %v", err)
	}
	parts := strings.Split(signed.String(), ".")
	block := strings.Split(parts[4], ":")
	signature := block[3]
	if signature[0] == 'A' {
		block[3] = "B" + signature[1:]
	} else {
		block[3] = "A" + signature[1:]
	}
	parts[4] = strings.Join(block, ":")
	tampered := strings.Join(parts, ".")

	code, stdout, stderr := runCLI("seed", "inspect", "-seed", tampered)
	if code != 0 || stderr != "" {
		t.Fatalf("inspect tampered signature exit=%d stderr=%q", code, stderr)
	}
	got := decodeObject(t, stdout)
	if got["kind"] != "structured" || got["structured"] != true || got["valid"] != true ||
		got["signature_present"] != true || got["signature_status"] != "signed_not_verified" ||
		got["signature_key_id"] != "v110-key" {
		t.Fatalf("tampered signature inspect = %v", got)
	}
}
