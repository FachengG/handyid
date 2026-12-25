// Command handyid is a small command-line front end to the handyid library.
// Every subcommand prints one JSON object to stdout (or stderr on failure) so
// it can be driven from interface{} language through a subprocess. The same source is
// cross-compiled to native binaries and to a WASI WebAssembly module.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"

	"github.com/FachengG/handyid"
)

const programName = "handyid"

// buildVersion may be overridden at build time with
// -ldflags "-X main.buildVersion=<value>".
var buildVersion = "dev"

type errorBody struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stdout)
		return 0
	}
	switch args[0] {
	case "encode":
		return runEncode(args[1:], stdout, stderr)
	case "decode":
		return runDecode(args[1:], stdout, stderr)
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "alphabet":
		return runAlphabet(args[1:], stdout, stderr)
	case "normalize":
		return runNormalize(args[1:], stdout, stderr)
	case "version":
		return writeJSON(stdout, map[string]interface{}{
			"name":           programName,
			"format_version": handyid.FormatVersion,
			"go_version":     runtime.Version(),
			"build_version":  buildVersion,
		})
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		return writeError(stderr, "usage", fmt.Sprintf("unknown command %q", args[0]), 2)
	}
}

func usage(w io.Writer) {
	_, _ = fmt.Fprintf(w, `%s — deterministic, reversible, handwriting-friendly short IDs

Usage:
  %s encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
  %s decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
  %s validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
  %s alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
  %s normalize -code CODE
  %s version

Output is one JSON object per call. Decode/validate include both "slot"
(number) and "slot_text" (decimal string) so JavaScript callers can avoid
precision loss for slots above 2^53.
`, programName, programName, programName, programName, programName, programName, programName)
}

func newFlagSet(name string) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	return set
}

func parseFlags(set *flag.FlagSet, args []string, stderr io.Writer) (int, bool) {
	if err := set.Parse(args); err != nil {
		return writeError(stderr, "usage", err.Error(), 2), false
	}
	if set.NArg() > 0 {
		return writeError(stderr, "usage", fmt.Sprintf("unexpected argument %q", set.Arg(0)), 2), false
	}
	return 0, true
}

func runEncode(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid encode")
	seed := set.String("seed", "", "caller-owned seed")
	slot := set.Int64("slot", 0, "1-based slot")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
	if code, ok := parseFlags(set, args, stderr); !ok {
		return code
	}
	options := handyid.Options{Alphabet: *alphabet, MinLength: *minLength, MaxLength: *maxLength}
	generator, err := handyid.NewWithOptions(*seed, options)
	if err != nil {
		return writeLibError(stderr, err)
	}
	encoded, err := generator.EncodeSlot(*slot)
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeJSON(stdout, map[string]interface{}{
		"ok":   true,
		"code": encoded,
	})
}

func runDecode(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid decode")
	seed := set.String("seed", "", "caller-owned seed")
	code := set.String("code", "", "exact code to reverse")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
	if exitCode, ok := parseFlags(set, args, stderr); !ok {
		return exitCode
	}
	options := handyid.Options{Alphabet: *alphabet, MinLength: *minLength, MaxLength: *maxLength}
	slot, err := handyid.DecodeWithOptions(*seed, options, *code)
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeSlotJSON(stdout, *code, slot)
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid validate")
	seed := set.String("seed", "", "caller-owned seed")
	raw := set.String("code", "", "code to validate")
	trim := set.Bool("trim", false, "trim surrounding whitespace before validating")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
	if exitCode, ok := parseFlags(set, args, stderr); !ok {
		return exitCode
	}
	options := handyid.Options{Alphabet: *alphabet, MinLength: *minLength, MaxLength: *maxLength}
	validator, err := handyid.NewValidatorWithOptions(*seed, options)
	if err != nil {
		return writeLibError(stderr, err)
	}
	var normalized string
	var slot int64
	if *trim {
		normalized, slot, err = validator.ValidateInput(*raw)
	} else {
		normalized = *raw
		slot, err = validator.Validate(*raw)
	}
	if errors.Is(err, handyid.ErrInvalidCode) {
		return writeJSONStatus(stdout, 1, map[string]interface{}{
			"valid":   false,
			"code":    normalized,
			"error":   errorCode(err),
			"message": err.Error(),
		})
	}
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeJSON(stdout, map[string]interface{}{
		"valid":     true,
		"code":      normalized,
		"slot":      slot,
		"slot_text": strconv.FormatInt(slot, 10),
	})
}

func runAlphabet(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid alphabet")
	seed := set.String("seed", "", "caller-owned seed")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
	if exitCode, ok := parseFlags(set, args, stderr); !ok {
		return exitCode
	}
	options := handyid.Options{Alphabet: *alphabet, MinLength: *minLength, MaxLength: *maxLength}
	generator, err := handyid.NewWithOptions(*seed, options)
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeJSON(stdout, map[string]interface{}{
		"ok":       true,
		"seed":     generator.Seed(),
		"alphabet": generator.Alphabet(),
	})
}

func runNormalize(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid normalize")
	code := set.String("code", "", "text to trim around")
	if exitCode, ok := parseFlags(set, args, stderr); !ok {
		return exitCode
	}
	return writeJSON(stdout, map[string]interface{}{
		"ok":   true,
		"code": handyid.Normalize(*code),
	})
}

func writeSlotJSON(w io.Writer, code string, slot int64) int {
	return writeJSON(w, map[string]interface{}{
		"ok":        true,
		"code":      code,
		"slot":      slot,
		"slot_text": strconv.FormatInt(slot, 10),
	})
}

func errorCode(err error) string {
	switch {
	case errors.Is(err, handyid.ErrInvalidSeed):
		return "invalid_seed"
	case errors.Is(err, handyid.ErrExhausted):
		return "exhausted"
	case errors.Is(err, handyid.ErrInvalidCode):
		return "invalid_code"
	case errors.Is(err, handyid.ErrInvalidAlphabet):
		return "invalid_alphabet"
	case errors.Is(err, handyid.ErrInvalidLength):
		return "invalid_length"
	default:
		return "error"
	}
}

func writeLibError(w io.Writer, err error) int {
	return writeError(w, errorCode(err), err.Error(), 1)
}

func writeError(w io.Writer, code, message string, status int) int {
	return writeJSONStatus(w, status, errorBody{OK: false, Error: code, Message: message})
}

func writeJSON(w io.Writer, value interface{}) int {
	return writeJSONStatus(w, 0, value)
}

func writeJSONStatus(w io.Writer, status int, value interface{}) int {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return 1
	}
	return status
}
