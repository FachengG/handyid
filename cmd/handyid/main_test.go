package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func decodeObject(t *testing.T, raw string) map[string]interface{} {
	t.Helper()
	var value map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	return value
}

func TestCLIEncodeDecodeValidate(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-seed", "handyid-example-a", "-slot", "1")
	if code != 0 || stderr != "" {
		t.Fatalf("encode exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	if encoded["ok"] != true || encoded["code"] != "yDaJ" {
		t.Fatalf("encode output = %v", encoded)
	}

	code, stdout, stderr = runCLI("decode", "-seed", "handyid-example-a", "-code", "yDaJ")
	if code != 0 || stderr != "" {
		t.Fatalf("decode exit=%d stderr=%q", code, stderr)
	}
	decoded := decodeObject(t, stdout)
	if decoded["slot"] != float64(1) || decoded["slot_text"] != "1" || decoded["code"] != "yDaJ" {
		t.Fatalf("decode output = %v", decoded)
	}

	code, stdout, stderr = runCLI("validate", "-seed", "handyid-example-a", "-code", "jyaT")
	if code != 0 || stderr != "" {
		t.Fatalf("validate exit=%d stderr=%q", code, stderr)
	}
	valid := decodeObject(t, stdout)
	if valid["valid"] != true || valid["slot"] != float64(2) || valid["code"] != "jyaT" {
		t.Fatalf("validate output = %v", valid)
	}

	// Invalid code: exit 1, JSON on stdout with valid=false.
	code, stdout, stderr = runCLI("validate", "-seed", "handyid-example-a", "-code", "579d")
	if code != 1 || stderr != "" {
		t.Fatalf("invalid validate exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	invalid := decodeObject(t, stdout)
	if invalid["valid"] != false || invalid["error"] != "invalid_code" {
		t.Fatalf("invalid validate output = %v", invalid)
	}

	// -trim removes surrounding whitespace; without it the same input fails.
	code, stdout, _ = runCLI("validate", "-seed", "handyid-example-a", "-code", " \tyDaJ\n", "-trim")
	if code != 0 {
		t.Fatalf("trim validate exit=%d", code)
	}
	trimmed := decodeObject(t, stdout)
	if trimmed["code"] != "yDaJ" || trimmed["slot"] != float64(1) || trimmed["valid"] != true {
		t.Fatalf("trim validate output = %v", trimmed)
	}
	code, _, _ = runCLI("validate", "-seed", "handyid-example-a", "-code", " yDaJ")
	if code != 1 {
		t.Fatalf("untrimmed validate exit=%d, want 1", code)
	}
}

func TestCLILargeSlotsStayPreciseInSlotText(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-seed", "handyid-format-v1-vector-seed", "-slot", "4311578947360000")
	if code != 0 || stderr != "" {
		t.Fatalf("encode large slot exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	if encoded["code"] != "fnDTfahh3TRy" {
		t.Fatalf("large slot encode = %v", encoded)
	}
	code, stdout, stderr = runCLI("decode", "-seed", "handyid-format-v1-vector-seed", "-code", "fnDTfahh3TRy")
	if code != 0 || stderr != "" {
		t.Fatalf("decode large slot exit=%d stderr=%q", code, stderr)
	}
	decoded := decodeObject(t, stdout)
	if decoded["slot_text"] != "4311578947360000" {
		t.Fatalf("slot_text = %v", decoded["slot_text"])
	}
}

func TestCLIAlphabetNormalizeVersionHelp(t *testing.T) {
	code, stdout, _ := runCLI("alphabet", "-seed", "handyid-example-a")
	if code != 0 {
		t.Fatalf("alphabet exit=%d", code)
	}
	alphabet := decodeObject(t, stdout)
	if alphabet["alphabet"] != "3jfen5HtRDrTyJF4P7ha" {
		t.Fatalf("alphabet output = %v", alphabet)
	}

	code, stdout, _ = runCLI("normalize", "-code", " \t57DF\n")
	if code != 0 {
		t.Fatalf("normalize exit=%d", code)
	}
	normalized := decodeObject(t, stdout)
	if normalized["code"] != "57DF" {
		t.Fatalf("normalize output = %v", normalized)
	}

	code, stdout, _ = runCLI("version")
	if code != 0 {
		t.Fatalf("version exit=%d", code)
	}
	version := decodeObject(t, stdout)
	if version["name"] != "handyid" || version["format_version"] != float64(1) {
		t.Fatalf("version output = %v", version)
	}

	for _, arg := range []string{"", "help", "-h", "--help"} {
		var args []string
		if arg != "" {
			args = []string{arg}
		}
		code, stdout, stderr := runCLI(args...)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "Usage:") {
			t.Fatalf("usage (%q) exit=%d stdout=%q stderr=%q", arg, code, stdout, stderr)
		}
	}
}

func TestCLICustomAlphabet(t *testing.T) {
	const alphabet = "0123456789ABCDEF"
	code, stdout, stderr := runCLI("encode", "-seed", "42", "-slot", "42", "-alphabet", alphabet)
	if code != 0 || stderr != "" {
		t.Fatalf("encode custom exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	customCode, _ := encoded["code"].(string)
	if customCode == "" || strings.ContainsAny(customCode, "GHIJKLMNOPQRSTUVWXYZ") {
		t.Fatalf("unexpected custom code %v", encoded)
	}
	code, stdout, stderr = runCLI("decode", "-seed", "42", "-code", customCode, "-alphabet", alphabet)
	if code != 0 || stderr != "" {
		t.Fatalf("decode custom exit=%d stderr=%q", code, stderr)
	}
	decoded := decodeObject(t, stdout)
	if decoded["slot"] != float64(42) {
		t.Fatalf("decode custom output = %v", decoded)
	}
	code, _, _ = runCLI("validate", "-seed", "42", "-code", " "+customCode+" ", "-trim", "-alphabet", alphabet)
	if code != 0 {
		t.Fatalf("validate custom exit=%d", code)
	}
	code, stdout, _ = runCLI("alphabet", "-seed", "42", "-alphabet", alphabet)
	if code != 0 {
		t.Fatalf("alphabet custom exit=%d", code)
	}
	shuffled := decodeObject(t, stdout)
	if shuffled["alphabet"] == nil || shuffled["alphabet"] == alphabet {
		t.Fatalf("custom alphabet was not shuffled: %v", shuffled)
	}
	// Invalid custom alphabet (duplicates / 38 printable chars overflow).
	code, _, stderr = runCLI("encode", "-seed", "42", "-slot", "1", "-alphabet", "aab")
	if code != 1 || !strings.Contains(stderr, "invalid_alphabet") {
		t.Fatalf("duplicate alphabet exit=%d stderr=%q", code, stderr)
	}
	longAlphabet := ""
	for ch := byte(0x21); ch <= 0x7e && len(longAlphabet) < 38; ch++ {
		longAlphabet += string(ch)
	}
	code, _, stderr = runCLI("encode", "-seed", "42", "-slot", "1", "-alphabet", longAlphabet)
	if code != 1 || !strings.Contains(stderr, "invalid_alphabet") {
		t.Fatalf("overflow alphabet exit=%d stderr=%q", code, stderr)
	}
}

func TestCLICustomLengths(t *testing.T) {
	code, stdout, stderr := runCLI("encode", "-seed", "42", "-slot", "1", "-min-length", "2", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("encode short exit=%d stderr=%q", code, stderr)
	}
	encoded := decodeObject(t, stdout)
	shortCode, _ := encoded["code"].(string)
	if len(shortCode) != 2 {
		t.Fatalf("short code = %q (len %d), want 2", shortCode, len(shortCode))
	}
	code, stdout, stderr = runCLI("decode", "-seed", "42", "-code", shortCode, "-min-length", "2", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("decode short exit=%d stderr=%q", code, stderr)
	}
	if decoded := decodeObject(t, stdout); decoded["slot"] != float64(1) {
		t.Fatalf("decode short output = %v", decoded)
	}
	// Default length bounds reject the short code and include the configured range.
	code, _, stderr = runCLI("decode", "-seed", "42", "-code", shortCode)
	if code != 1 || !strings.Contains(stderr, "4..12") {
		t.Fatalf("default decode short exit=%d stderr=%q", code, stderr)
	}
	code, _, stderr = runCLI("encode", "-seed", "42", "-slot", "1", "-min-length", "5", "-max-length", "3")
	if code != 1 || !strings.Contains(stderr, "invalid_length") {
		t.Fatalf("invalid lengths exit=%d stderr=%q", code, stderr)
	}
	code, stdout, stderr = runCLI("alphabet", "-seed", "42", "-min-length", "2", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("alphabet short exit=%d stderr=%q", code, stderr)
	}
	if shuffled := decodeObject(t, stdout); shuffled["alphabet"] == nil {
		t.Fatalf("alphabet short output = %v", shuffled)
	}
	code, stdout, stderr = runCLI("validate", "-seed", "42", "-code", " "+shortCode+" ", "-trim", "-min-length", "2", "-max-length", "4")
	if code != 0 || stderr != "" {
		t.Fatalf("validate short exit=%d stderr=%q", code, stderr)
	}
	if validated := decodeObject(t, stdout); validated["valid"] != true || validated["slot"] != float64(1) {
		t.Fatalf("validate short output = %v", validated)
	}
}

func TestCLIErrors(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		exit   int
		stream string
		code   string
	}{
		{"unknown command", []string{"frobnicate"}, 2, "stderr", "usage"},
		{"bad flag", []string{"encode", "-slot", "not-a-number"}, 2, "stderr", "usage"},
		{"extra positional arg", []string{"encode", "-seed", "handyid-example-a", "-slot", "1", "extra"}, 2, "stderr", "usage"},
		{"empty seed encode", []string{"encode", "-seed", "", "-slot", "1"}, 1, "stderr", "invalid_seed"},
		{"blank seed decode", []string{"decode", "-seed", "   ", "-code", "jk9P"}, 1, "stderr", "invalid_seed"},
		{"slot zero", []string{"encode", "-seed", "handyid-example-a", "-slot", "0"}, 1, "stderr", "exhausted"},
		{"slot too large", []string{"encode", "-seed", "handyid-example-a", "-slot", "4311578947360001"}, 1, "stderr", "exhausted"},
		{"invalid code decode", []string{"decode", "-seed", "handyid-example-a", "-code", "579d"}, 1, "stderr", "invalid_code"},
		{"blank seed alphabet", []string{"alphabet", "-seed", ""}, 1, "stderr", "invalid_seed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(tc.args...)
			if code != tc.exit {
				t.Fatalf("exit = %d, want %d (stdout=%q stderr=%q)", code, tc.exit, stdout, stderr)
			}
			var stream string
			if tc.stream == "stderr" {
				stream = stderr
				if stdout != "" {
					t.Fatalf("stdout = %q, want empty", stdout)
				}
			} else {
				stream = stdout
			}
			body := decodeObject(t, stream)
			if body["error"] != tc.code || body["ok"] != false {
				t.Fatalf("error body = %v, want code %q", body, tc.code)
			}
		})
	}
}

func TestCLICommandHelpDiscoverability(t *testing.T) {
	// Top-level help includes workflow examples and points to command help.
	code, stdout, stderr := runCLI("--help")
	if code != 0 || stderr != "" {
		t.Fatalf("--help exit=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"Examples:", "handyid encode -seed 42 -slot 42", "help [COMMAND]", "seed sign"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("top-level help missing %q:\n%s", want, stdout)
		}
	}
	code, stdout, stderr = runCLI("help")
	if code != 0 || stderr != "" || stdout == "" {
		t.Fatalf("help exit=%d stderr=%q", code, stderr)
	}

	// Command-level -h/--help prints human-readable flags to stdout and exits 0.
	code, stdout, stderr = runCLI("encode", "-h")
	if code != 0 || stderr != "" {
		t.Fatalf("encode -h exit=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"Usage: handyid encode [flags]", "-seed", "-slot", "-producer-key", "1-based slot"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("encode help missing %q:\n%s", want, stdout)
		}
	}
	code, stdout, stderr = runCLI("help", "decode")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "-code") {
		t.Fatalf("help decode exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("help", "seed", "sign")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "-private-key") {
		t.Fatalf("help seed sign exit=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	code, stdout, stderr = runCLI("seed", "--help")
	if code != 0 || stderr != "" {
		t.Fatalf("seed --help exit=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{"generate", "migrate", "inspect", "keygen", "sign", "verify", "remove-signature"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("seed help missing subcommand %q:\n%s", want, stdout)
		}
	}
	code, _, stderr = runCLI("seed")
	if code != 2 || !strings.Contains(stderr, "keygen") || !strings.Contains(stderr, "remove-signature") {
		t.Fatalf("seed without subcommand exit=%d stderr=%q", code, stderr)
	}
	code, _, stderr = runCLI("help", "does-not-exist")
	if code != 2 || !strings.Contains(stderr, "unknown help topic") {
		t.Fatalf("unknown help topic exit=%d stderr=%q", code, stderr)
	}
}
