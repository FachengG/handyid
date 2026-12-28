// Command handyid is a small command-line front end to the handyid library.
// Every subcommand prints one JSON object to stdout (or stderr on failure) so
// it can be driven from interface{} language through a subprocess. The same source is
// cross-compiled to native binaries and to a WASI WebAssembly module.
package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"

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

// multiStringFlag collects a repeatable flag and also accepts comma-separated
// values when the flag name is used once.
type multiStringFlag []string

func (m *multiStringFlag) String() string { return strings.Join(*m, ",") }

func (m *multiStringFlag) Set(value string) error {
	if value == "" {
		return nil
	}
	for _, part := range strings.Split(value, ",") {
		if part != "" {
			*m = append(*m, part)
		}
	}
	return nil
}

// featureFlags registers the optional feature flags shared by commands. All
// optional features are disabled by default; passing -checksum or
// -readability explicitly enables them.
type featureFlags struct {
	checksum                   bool
	checksumVersion            int
	readability                bool
	maxConsecutiveSame         int
	maxOccurrences             int
	forbiddenPatterns          multiStringFlag
	checkChecksumBoundary      bool
	profileFile                string
	keyID                      string
	structuredSeed             string
	candidateCorrection        bool
	enhanced                   bool
	cryptographic              bool
	signaturePublicKey         string
	allowUnverifiedSig         bool
	producerKey                string
	producerSignatureLen       int
	producerSignaturePlacement string
}

func (f *featureFlags) register(set *flag.FlagSet) {
	set.BoolVar(&f.checksum, "checksum", false, "enable the optional checksum feature (disabled by default)")
	set.IntVar(&f.checksumVersion, "checksum-version", 0, "checksum algorithm version (0 = default 1; requires -checksum)")
	set.BoolVar(&f.readability, "readability", false, "enable optional Readability Optimization (disabled by default)")
	set.IntVar(&f.maxConsecutiveSame, "max-consecutive-same", 0, "max consecutive identical characters when readability is enabled (0 = default 2)")
	set.IntVar(&f.maxOccurrences, "max-occurrences", 0, "max total occurrences per character when readability is enabled (0 = unlimited)")
	set.Var(&f.forbiddenPatterns, "forbidden-pattern", "forbidden substring pattern when readability is enabled (repeatable or comma-separated)")
	set.BoolVar(&f.checkChecksumBoundary, "check-checksum-boundary", false, "apply consecutive-repeat checks across the Data/Checksum boundary")
	set.StringVar(&f.profileFile, "profile-file", "", "optional local JSON seed profile file")
	set.StringVar(&f.keyID, "key-id", "", "explicit profile key ID (required when decoding with a profile file)")
	set.StringVar(&f.structuredSeed, "structured-seed", "", "Structured Seed string (recovers random material and feature configuration)")
	set.BoolVar(&f.candidateCorrection, "candidate-correction", false, "store candidate correction as an enabled preference (does not change encoding)")
	set.BoolVar(&f.enhanced, "enhanced", false, "use the fixed Enhanced profile (checksum + no adjacent identical characters across the entire ID, total length 4..16)")
	set.BoolVar(&f.cryptographic, "cryptographic", false, "enable the optional Cryptographic mode (FF1/AES-256 cycle walking; requires a high-entropy Structured Seed)")
	set.StringVar(&f.signaturePublicKey, "signature-public-key", "", "trusted Ed25519 public key (base64url) for verifying signed Structured Seeds")
	set.BoolVar(&f.allowUnverifiedSig, "allow-unverified-signature", false, "explicitly allow encoding/decoding with an unverified signed Structured Seed")
	set.StringVar(&f.producerKey, "producer-key", "", "shared base64url/base64/hex key for the short producer signature tag")
	set.IntVar(&f.producerSignatureLen, "producer-signature-length", 0, "short producer signature tag length (0 = default 4; requires -producer-key)")
	set.StringVar(&f.producerSignaturePlacement, "producer-signature-placement", "", "short signature placement: after_checksum (default) or before_checksum")
}

func (f *featureFlags) apply(base handyid.Options) handyid.Options {
	if f.enhanced {
		base.Enhanced = true
	}
	if f.cryptographic {
		base.Cryptographic = true
	}
	if f.checksum {
		base.Checksum = &handyid.ChecksumOptions{Enabled: true, Version: f.checksumVersion}
	}
	if f.readability {
		patterns := append([]string(nil), f.forbiddenPatterns...)
		base.Readability = &handyid.ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              f.maxConsecutiveSame,
			MaxTotalOccurrencesPerCharacter: f.maxOccurrences,
			ForbiddenPatterns:               patterns,
			CheckChecksumBoundary:           f.checkChecksumBoundary,
		}
	}
	if f.candidateCorrection {
		base.CandidateCorrection = &handyid.FeatureToggle{Enabled: true}
	}
	if f.producerKey != "" || f.producerSignatureLen != 0 || f.producerSignaturePlacement != "" {
		base.Signature = &handyid.SignatureOptions{
			Enabled:   true,
			Length:    f.producerSignatureLen,
			Placement: f.producerSignaturePlacement,
		}
	}
	return base
}

func parseProducerKey(value string) ([]byte, error) {
	if value == "" {
		return nil, fmt.Errorf("%w: -producer-key is required", handyid.ErrInvalidIDSignatureKey)
	}
	if decoded, err := base64.RawURLEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.StdEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	if decoded, err := hex.DecodeString(value); err == nil {
		return decoded, nil
	}
	return nil, fmt.Errorf("%w: -producer-key must be base64url, base64, or hex", handyid.ErrInvalidIDSignatureKey)
}

func (f *featureFlags) encodeWithGenerator(generator *handyid.Generator, slot int64) (string, error) {
	if f.producerKey == "" {
		return generator.EncodeSlot(slot)
	}
	key, err := parseProducerKey(f.producerKey)
	if err != nil {
		return "", err
	}
	return generator.SignSlot(slot, key)
}

func (f *featureFlags) decodeWithGenerator(generator *handyid.Generator, code string) (int64, error) {
	if f.producerKey == "" {
		return generator.DecodeSlot(code)
	}
	key, err := parseProducerKey(f.producerKey)
	if err != nil {
		return 0, err
	}
	return generator.DecodeSignedSlot(code, key)
}

func (f *featureFlags) featureRequested() bool {
	return f.enhanced || f.cryptographic || f.checksum || f.readability ||
		f.producerKey != "" || f.producerSignatureLen != 0 || f.producerSignaturePlacement != "" ||
		f.candidateCorrection || f.maxConsecutiveSame != 0 || f.maxOccurrences != 0 ||
		len(f.forbiddenPatterns) > 0 || f.checkChecksumBoundary || f.profileFile != ""
}

// structuredSeedConflictMessage reports the usage error for combining a
// structured seed (via -structured-seed or a structured-shaped -seed) with
// explicit seed/feature/alphabet/length flags. It is evaluated before
// flag-dependency checks so every conflicting flag reports the conflict.
func structuredSeedConflictMessage(features *featureFlags, seed, alphabet string, minLength, maxLength int) string {
	explicit := alphabet != "" || minLength != 0 || maxLength != 0 || features.hasExplicitFeatureConfig()
	if features.structuredSeed != "" && (seed != "" || explicit) {
		return "-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags"
	}
	if seed != "" && handyid.IsStructuredSeed(seed) && explicit {
		return "a structured -seed cannot be combined with explicit feature/alphabet/length flags"
	}
	return ""
}

// validateSignedCode verifies a producer-signed ID for the validate command.
func validateSignedCode(features *featureFlags, generator *handyid.Generator, normalized string, structured bool, stdout, stderr io.Writer) int {
	if !generator.Format().SignatureEnabled {
		return writeLibError(stderr, handyid.ErrSignatureNotEnabled)
	}
	if features.producerKey == "" {
		return writeLibError(stderr, handyid.ErrIDSignatureKeyRequired)
	}
	key, err := parseProducerKey(features.producerKey)
	if err != nil {
		return writeLibError(stderr, err)
	}
	verified, err := generator.VerifySignedID(normalized, key)
	if err != nil {
		if errors.Is(err, handyid.ErrIDSignatureVerificationFailed) ||
			errors.Is(err, handyid.ErrIDSignatureExhausted) ||
			errors.Is(err, handyid.ErrInvalidCode) ||
			errors.Is(err, handyid.ErrInvalidLength) ||
			errors.Is(err, handyid.ErrInvalidCharacter) ||
			errors.Is(err, handyid.ErrChecksumMismatch) ||
			errors.Is(err, handyid.ErrReadabilityViolation) {
			return writeJSONStatus(stdout, 1, map[string]interface{}{
				"valid":   false,
				"code":    normalized,
				"error":   errorCode(err),
				"message": err.Error(),
			})
		}
		return writeLibError(stderr, err)
	}
	if !verified.Slot.IsInt64() {
		return writeLibError(stderr, handyid.ErrExhausted)
	}
	slot := verified.Slot.Int64()
	format := generator.Format()
	response := map[string]interface{}{
		"valid":            true,
		"code":             normalized,
		"slot":             slot,
		"slot_text":        strconv.FormatInt(slot, 10),
		"format_version":   handyid.FormatVersion,
		"checksum_ok":      format.ChecksumEnabled,
		"readability_ok":   true,
		"checksum":         verified.Checksum,
		"length":           len(verified.Core),
		"data_length":      len(verified.Unid),
		"checksum_version": format.ChecksumVersion,
		"signature_ok":     true,
		"tag":              verified.Tag,
	}
	if structured {
		response["structured_seed"] = true
	}
	return writeJSON(stdout, response)
}

// hasExplicitFeatureConfig reports whether any feature-configuration flag was
// supplied on the command line. A Structured Seed carries the complete
// feature configuration (including producer-signature layout), so combining it
// with any of these flags is rejected rather than silently ignoring them.
// -producer-key and the signature verification policy flags remain allowed.
func (f *featureFlags) hasExplicitFeatureConfig() bool {
	return f.checksum ||
		f.checksumVersion != 0 ||
		f.enhanced ||
		f.cryptographic ||
		f.readability ||
		f.maxConsecutiveSame != 0 ||
		f.maxOccurrences != 0 ||
		len(f.forbiddenPatterns) > 0 ||
		f.checkChecksumBoundary ||
		f.candidateCorrection ||
		f.profileFile != "" ||
		f.keyID != "" ||
		f.producerSignatureLen != 0 ||
		f.producerSignaturePlacement != ""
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
	case "suggest-corrections":
		return runSuggestCorrections(args[1:], stdout, stderr)
	case "seed":
		return runSeed(args[1:], stdout, stderr)
	case "alphabet":
		return runAlphabet(args[1:], stdout, stderr)
	case "normalize":
		return runNormalize(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		return runHelp(args[1:], stdout, stderr)
	case "version", "--version", "-V":
		return writeJSON(stdout, map[string]interface{}{
			"name":           programName,
			"format_version": handyid.FormatVersion,
			"go_version":     runtime.Version(),
			"build_version":  buildVersion,
		})
	default:
		return writeError(stderr, "usage", fmt.Sprintf("unknown command %q", args[0]), 2)
	}
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stdout)
		return 0
	}
	switch args[0] {
	case "encode":
		return runEncode([]string{"-h"}, stdout, stderr)
	case "decode":
		return runDecode([]string{"-h"}, stdout, stderr)
	case "validate":
		return runValidate([]string{"-h"}, stdout, stderr)
	case "suggest-corrections":
		return runSuggestCorrections([]string{"-h"}, stdout, stderr)
	case "seed":
		if len(args) > 1 {
			return runSeed([]string{args[1], "-h"}, stdout, stderr)
		}
		return runSeed([]string{"-h"}, stdout, stderr)
	case "alphabet":
		return runAlphabet([]string{"-h"}, stdout, stderr)
	case "normalize":
		return runNormalize([]string{"-h"}, stdout, stderr)
	case "version":
		_, _ = fmt.Fprintln(stdout, "Usage: handyid version\n\nPrint version and format metadata as JSON.")
		return 0
	case "help":
		usage(stdout)
		return 0
	default:
		return writeError(stderr, "usage", fmt.Sprintf("unknown help topic %q", args[0]), 2)
	}
}

func writeCommandHelp(w io.Writer, set *flag.FlagSet) {
	_, _ = fmt.Fprintf(w, "Usage: %s [flags]\n\nFlags:\n", set.Name())
	set.SetOutput(w)
	set.PrintDefaults()
	set.SetOutput(io.Discard)
}

func usage(w io.Writer) {
	_, _ = fmt.Fprintf(w, `%s — deterministic, reversible, handwriting-friendly short IDs

Format: single format v1. Basic is the default profile; optional features are disabled unless explicitly
enabled. -enhanced selects the fixed Enhanced profile (checksum, no adjacent
identical characters across the entire ID, total length 4..16).
Features: -checksum adds one checksum character (total length includes it;
capacity is reduced), -readability applies constrained rank/unrank encoding
with the configured rules, -cryptographic enables FF1/AES-256 cycle walking
over the exact legal-ID rank domain (requires a high-entropy Structured Seed),
and a local JSON profile file maps key IDs to seeds and feature settings.

Usage:
  %s encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
               [-checksum] [-checksum-version N] [-readability] [-cryptographic]
               [-max-consecutive-same N] [-max-occurrences N]
               [-forbidden-pattern P ...] [-check-checksum-boundary]
               [-profile-file profiles.json [-key-id K001]]
  %s decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
               [-checksum] [-checksum-version N] [-readability] [-cryptographic]
               [-max-consecutive-same N] [-max-occurrences N]
               [-forbidden-pattern P ...] [-check-checksum-boundary]
               [-profile-file profiles.json -key-id K001]
  %s validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
               [-checksum] [-checksum-version N] [-readability] [-cryptographic]
               [-max-consecutive-same N] [-max-occurrences N]
               [-forbidden-pattern P ...] [-check-checksum-boundary]
               [-profile-file profiles.json [-key-id K001]]
  %s suggest-corrections -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
               [-checksum] [-checksum-version N] [-readability] [-cryptographic]
               [-max-consecutive-same N] [-max-occurrences N]
               [-forbidden-pattern P ...] [-check-checksum-boundary]
               [-expected-length N] [-include-non-adjacent]
               [-profile-file profiles.json [-key-id K001]]
  %s seed generate -seed USER_RANDOM [-alphabet ALPHABET] [-min-length N] [-max-length N]
               [-checksum] [-readability] ...
  %s seed generate-plain         generate a random plain seed (32 hex characters) for Basic
               namespace randomization; a plain seed is not a secret key
  %s seed migrate  -seed LEGACY [-alphabet ALPHABET] [-min-length N] [-max-length N] ...
  %s seed inspect  -seed SEED_OR_STRUCTURED [-public-key KEY]
  %s seed keygen
  %s seed sign     -seed STRUCTURED -private-key KEY [-key-id ID]
  %s seed verify   -seed STRUCTURED [-public-key KEY]
  %s seed remove-signature -seed STRUCTURED
  %s alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
  %s normalize -code CODE
  %s version
  %s help [COMMAND]              command help; <command> -h/--help also works

Output is one JSON object per call. Decode/validate include both "slot"
(number) and "slot_text" (decimal string). Profiles are selected explicitly by
-key-id; decoding a historical ID with a profile never guesses a seed.
A plain seed is used for Basic namespace randomization, not as a secret key.

Examples:
  handyid encode -seed 42 -slot 42
  handyid decode -seed 42 -code JaD3
  handyid validate -seed 42 -code ' JaD3 ' -trim
  handyid encode -seed 42 -slot 1 -enhanced
  handyid suggest-corrections -code JaD3 -enhanced
  handyid seed generate -seed 0123456789abcdef -enhanced
  handyid seed keygen
  handyid seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
  handyid seed verify -seed "$SIGNED" -public-key "$PUBLIC"
  handyid encode -structured-seed "$STRUCTURED" -slot 1 -producer-key "$KEY"
  handyid decode -structured-seed "$STRUCTURED" -code "$CODE" -producer-key "$KEY"
`, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName, programName)
}

func newFlagSet(name string) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	return set
}

func parseFlags(set *flag.FlagSet, args []string, stdout, stderr io.Writer) (int, bool) {
	if err := set.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeCommandHelp(stdout, set)
			return 0, false
		}
		return writeError(stderr, "usage", err.Error(), 2), false
	}
	if set.NArg() > 0 {
		return writeError(stderr, "usage", fmt.Sprintf("unexpected argument %q", set.Arg(0)), 2), false
	}
	return 0, true
}

// selectProfile loads a profile file and explicitly selects keyID. For
// encoding/validation an empty keyID may use active_key_id; decoding requires
// an explicit key ID.
func selectProfile(path, keyID string, allowActive bool) (*handyid.ProfileStore, handyid.SeedProfile, error) {
	store, err := handyid.LoadSeedProfiles(path)
	if err != nil {
		return nil, handyid.SeedProfile{}, err
	}
	selected := keyID
	if selected == "" {
		if !allowActive {
			return nil, handyid.SeedProfile{}, handyid.ErrProfileRequired
		}
		selected = store.ActiveKeyID()
	}
	profile, err := store.GetSeedProfile(selected)
	if err != nil {
		return nil, handyid.SeedProfile{}, err
	}
	return store, profile, nil
}

// parseStructuredForCLI parses a Structured Seed and enforces signature policy
// when the seed carries an Ed25519 signature. Missing trusted public key
// requires explicit -allow-unverified-signature; invalid signatures always fail.
func parseStructuredForCLI(value, publicKeyText string, allowUnverified bool) (*handyid.StructuredSeed, error) {
	seed, err := handyid.ParseStructuredSeed(value)
	if err != nil {
		return nil, err
	}
	if !seed.HasSignature() {
		return seed, nil
	}
	if publicKeyText == "" {
		if allowUnverified {
			return seed, nil
		}
		return nil, handyid.ErrTrustedPublicKeyRequired
	}
	publicKey, err := handyid.ParseEd25519PublicKey(publicKeyText)
	if err != nil {
		return nil, err
	}
	if _, err := seed.VerifySignature(publicKey); err != nil {
		return nil, err
	}
	return seed, nil
}

func runEncode(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid encode")
	seed := set.String("seed", "", "caller-owned seed")
	slot := set.Int64("slot", 0, "1-based slot")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4; includes checksum when enabled)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12; includes checksum when enabled)")
	var features featureFlags
	features.register(set)
	if code, ok := parseFlags(set, args, stdout, stderr); !ok {
		return code
	}
	if msg := structuredSeedConflictMessage(&features, *seed, *alphabet, *minLength, *maxLength); msg != "" {
		return writeError(stderr, "usage", msg, 2)
	}
	if features.checksumVersion != 0 && !features.checksum {
		return writeError(stderr, "usage", "-checksum-version requires -checksum", 2)
	}
	if (features.producerSignatureLen != 0 || features.producerSignaturePlacement != "") && features.producerKey == "" {
		return writeError(stderr, "usage", "-producer-signature-length/-producer-signature-placement require -producer-key", 2)
	}
	if features.structuredSeed != "" {
		if *seed != "" || *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(features.structuredSeed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		encoded, err := features.encodeWithGenerator(generator, *slot)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{"ok": true, "code": encoded})
	}
	// A structured string passed via -seed follows the structured path
	// (including signature policy); ordinary legacy seeds continue unchanged.
	if handyid.IsStructuredSeed(*seed) {
		if *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "a structured -seed cannot be combined with explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(*seed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		encoded, err := features.encodeWithGenerator(generator, *slot)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{"ok": true, "code": encoded})
	}
	if features.profileFile != "" {
		if features.producerKey != "" {
			return writeError(stderr, "usage", "-producer-key is not supported with -profile-file", 2)
		}
		store, profile, err := selectProfile(features.profileFile, features.keyID, true)
		if err != nil {
			return writeLibError(stderr, err)
		}
		encoded, err := store.EncodeWithKeyID(profile.KeyID, *slot)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok":             true,
			"code":           encoded,
			"format_version": handyid.FormatVersion,
			"key_id":         profile.KeyID,
		})
	}
	options := features.apply(handyid.Options{
		Alphabet:  *alphabet,
		MinLength: *minLength,
		MaxLength: *maxLength,
	})
	generator, err := handyid.NewWithOptions(*seed, options)
	if err != nil {
		return writeLibError(stderr, err)
	}
	encoded, err := features.encodeWithGenerator(generator, *slot)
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
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4; includes checksum when enabled)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12; includes checksum when enabled)")
	var features featureFlags
	features.register(set)
	if exitCode, ok := parseFlags(set, args, stdout, stderr); !ok {
		return exitCode
	}
	if msg := structuredSeedConflictMessage(&features, *seed, *alphabet, *minLength, *maxLength); msg != "" {
		return writeError(stderr, "usage", msg, 2)
	}
	if features.checksumVersion != 0 && !features.checksum {
		return writeError(stderr, "usage", "-checksum-version requires -checksum", 2)
	}
	if (features.producerSignatureLen != 0 || features.producerSignaturePlacement != "") && features.producerKey == "" {
		return writeError(stderr, "usage", "-producer-signature-length/-producer-signature-placement require -producer-key", 2)
	}
	if features.structuredSeed != "" {
		if *seed != "" || *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(features.structuredSeed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		slot, err := features.decodeWithGenerator(generator, *code)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeSlotJSON(stdout, *code, slot)
	}
	if handyid.IsStructuredSeed(*seed) {
		if *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "a structured -seed cannot be combined with explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(*seed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		slot, err := features.decodeWithGenerator(generator, *code)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeSlotJSON(stdout, *code, slot)
	}
	if features.profileFile != "" {
		if features.producerKey != "" {
			return writeError(stderr, "usage", "-producer-key is not supported with -profile-file", 2)
		}
		store, profile, err := selectProfile(features.profileFile, features.keyID, false)
		if err != nil {
			return writeLibError(stderr, err)
		}
		slot, err := store.DecodeWithFormatVersion(handyid.FormatVersion, profile.KeyID, *code)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok":             true,
			"code":           *code,
			"slot":           slot,
			"slot_text":      strconv.FormatInt(slot, 10),
			"format_version": handyid.FormatVersion,
			"key_id":         profile.KeyID,
		})
	}
	options := features.apply(handyid.Options{
		Alphabet:  *alphabet,
		MinLength: *minLength,
		MaxLength: *maxLength,
	})
	if features.producerKey != "" {
		generator, err := handyid.NewWithOptions(*seed, options)
		if err != nil {
			return writeLibError(stderr, err)
		}
		slot, err := features.decodeWithGenerator(generator, *code)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeSlotJSON(stdout, *code, slot)
	}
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
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4; includes checksum when enabled)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = max 12; includes checksum when enabled)")
	var features featureFlags
	features.register(set)
	if exitCode, ok := parseFlags(set, args, stdout, stderr); !ok {
		return exitCode
	}
	if msg := structuredSeedConflictMessage(&features, *seed, *alphabet, *minLength, *maxLength); msg != "" {
		return writeError(stderr, "usage", msg, 2)
	}
	if features.checksumVersion != 0 && !features.checksum {
		return writeError(stderr, "usage", "-checksum-version requires -checksum", 2)
	}
	if (features.producerSignatureLen != 0 || features.producerSignaturePlacement != "") && features.producerKey == "" {
		return writeError(stderr, "usage", "-producer-signature-length/-producer-signature-placement require -producer-key", 2)
	}
	if features.structuredSeed != "" {
		if *seed != "" || *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(features.structuredSeed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		normalized := *raw
		if *trim {
			normalized = handyid.Normalize(*raw)
		}
		options := structured.Options()
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		signatureConfigured := options.Signature != nil && options.Signature.Enabled
		if signatureConfigured || features.producerKey != "" {
			return validateSignedCode(&features, generator, normalized, true, stdout, stderr)
		}
		validation, err := handyid.ValidateCode(normalized, options)
		if err != nil {
			if errors.Is(err, handyid.ErrInvalidCode) || errors.Is(err, handyid.ErrInvalidLength) ||
				errors.Is(err, handyid.ErrInvalidCharacter) || errors.Is(err, handyid.ErrChecksumMismatch) ||
				errors.Is(err, handyid.ErrReadabilityViolation) {
				return writeJSONStatus(stdout, 1, map[string]interface{}{
					"valid":          false,
					"code":           normalized,
					"error":          errorCode(err),
					"message":        err.Error(),
					"checksum_ok":    validation.ChecksumOK,
					"readability_ok": validation.ReadabilityOK,
				})
			}
			return writeLibError(stderr, err)
		}
		slot, err := generator.DecodeSlot(normalized)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"valid":            true,
			"code":             normalized,
			"slot":             slot,
			"slot_text":        strconv.FormatInt(slot, 10),
			"format_version":   handyid.FormatVersion,
			"checksum_ok":      validation.ChecksumOK,
			"readability_ok":   validation.ReadabilityOK,
			"checksum":         validation.Checksum,
			"length":           validation.Length,
			"data_length":      validation.DataLength,
			"checksum_version": validation.ChecksumVersion,
			"structured_seed":  true,
		})
	}
	if handyid.IsStructuredSeed(*seed) {
		if *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "a structured -seed cannot be combined with explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(*seed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		normalized := *raw
		if *trim {
			normalized = handyid.Normalize(*raw)
		}
		options := structured.Options()
		generator, err := structured.Generator()
		if err != nil {
			return writeLibError(stderr, err)
		}
		signatureConfigured := options.Signature != nil && options.Signature.Enabled
		if signatureConfigured || features.producerKey != "" {
			return validateSignedCode(&features, generator, normalized, true, stdout, stderr)
		}
		validation, err := handyid.ValidateCode(normalized, options)
		if err != nil {
			if errors.Is(err, handyid.ErrInvalidCode) || errors.Is(err, handyid.ErrInvalidLength) ||
				errors.Is(err, handyid.ErrInvalidCharacter) || errors.Is(err, handyid.ErrChecksumMismatch) ||
				errors.Is(err, handyid.ErrReadabilityViolation) {
				return writeJSONStatus(stdout, 1, map[string]interface{}{
					"valid": false, "code": normalized, "error": errorCode(err), "message": err.Error(),
				})
			}
			return writeLibError(stderr, err)
		}
		slot, err := generator.DecodeSlot(normalized)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"valid": true, "code": normalized, "slot": slot,
			"slot_text": strconv.FormatInt(slot, 10), "format_version": handyid.FormatVersion,
			"checksum_ok": validation.ChecksumOK, "readability_ok": validation.ReadabilityOK,
			"structured_seed": true,
		})
	}
	var options handyid.Options
	usingProfile := features.profileFile != ""
	var profile handyid.SeedProfile
	var store *handyid.ProfileStore
	if usingProfile {
		var err error
		store, profile, err = selectProfile(features.profileFile, features.keyID, true)
		if err != nil {
			return writeLibError(stderr, err)
		}
		options, err = store.OptionsForProfile(profile.KeyID)
		if err != nil {
			return writeLibError(stderr, err)
		}
	} else {
		options = features.apply(handyid.Options{
			Alphabet:  *alphabet,
			MinLength: *minLength,
			MaxLength: *maxLength,
		})
	}
	normalized := *raw
	if *trim {
		normalized = handyid.Normalize(*raw)
	}
	if usingProfile && features.producerKey != "" {
		return writeError(stderr, "usage", "-producer-key is not supported with -profile-file", 2)
	}
	if usingProfile || features.featureRequested() {
		if options.Signature != nil && options.Signature.Enabled {
			generator, err := handyid.NewWithOptions(*seed, options)
			if err != nil {
				return writeLibError(stderr, err)
			}
			return validateSignedCode(&features, generator, normalized, false, stdout, stderr)
		}
		validation, err := handyid.ValidateCode(normalized, options)
		if err != nil {
			if errors.Is(err, handyid.ErrInvalidCode) || errors.Is(err, handyid.ErrInvalidLength) ||
				errors.Is(err, handyid.ErrInvalidCharacter) || errors.Is(err, handyid.ErrChecksumMismatch) ||
				errors.Is(err, handyid.ErrReadabilityViolation) {
				return writeJSONStatus(stdout, 1, map[string]interface{}{
					"valid":          false,
					"code":           normalized,
					"error":          errorCode(err),
					"message":        err.Error(),
					"checksum_ok":    validation.ChecksumOK,
					"readability_ok": validation.ReadabilityOK,
				})
			}
			return writeLibError(stderr, err)
		}
		response := map[string]interface{}{
			"valid":            true,
			"code":             normalized,
			"format_version":   handyid.FormatVersion,
			"checksum_ok":      validation.ChecksumOK,
			"readability_ok":   validation.ReadabilityOK,
			"checksum":         validation.Checksum,
			"length":           validation.Length,
			"data_length":      validation.DataLength,
			"checksum_version": validation.ChecksumVersion,
		}
		// Include slot when a seed or profile is supplied so full decode
		// verification can happen; seedless validation only checks the format.
		var slot int64
		var decodeErr error
		decodeRequested := false
		if usingProfile {
			slot, decodeErr = store.DecodeWithFormatVersion(handyid.FormatVersion, profile.KeyID, normalized)
			decodeRequested = true
			response["key_id"] = profile.KeyID
		} else if *seed != "" {
			generator, err := handyid.NewWithOptions(*seed, options)
			if err != nil {
				return writeLibError(stderr, err)
			}
			slot, decodeErr = generator.DecodeSlot(normalized)
			decodeRequested = true
		}
		if decodeRequested {
			if decodeErr != nil {
				return writeLibError(stderr, decodeErr)
			}
			response["slot"] = slot
			response["slot_text"] = strconv.FormatInt(slot, 10)
		}
		return writeJSON(stdout, response)
	}
	// Original format v1 validation path (all optional features disabled).
	oldOptions := handyid.Options{Alphabet: *alphabet, MinLength: *minLength, MaxLength: *maxLength}
	validator, err := handyid.NewValidatorWithOptions(*seed, oldOptions)
	if err != nil {
		return writeLibError(stderr, err)
	}
	var normalizedV1 string
	var slot int64
	if *trim {
		normalizedV1, slot, err = validator.ValidateInput(*raw)
	} else {
		normalizedV1 = *raw
		slot, err = validator.Validate(*raw)
	}
	if errors.Is(err, handyid.ErrInvalidCode) {
		return writeJSONStatus(stdout, 1, map[string]interface{}{
			"valid":   false,
			"code":    normalizedV1,
			"error":   errorCode(err),
			"message": err.Error(),
		})
	}
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeJSON(stdout, map[string]interface{}{
		"valid":     true,
		"code":      normalizedV1,
		"slot":      slot,
		"slot_text": strconv.FormatInt(slot, 10),
	})
}

func runSuggestCorrections(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid suggest-corrections")
	code := set.String("code", "", "candidate code to check and suggest corrections for")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4; includes checksum when enabled)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12; includes checksum when enabled)")
	expectedLength := set.Int("expected-length", 0, "optional expected total code length (enables insertion/deletion)")
	includeNonAdjacent := set.Bool("include-non-adjacent", false, "also try non-adjacent swaps (heuristic)")
	var features featureFlags
	features.register(set)
	if exitCode, ok := parseFlags(set, args, stdout, stderr); !ok {
		return exitCode
	}
	if features.checksumVersion != 0 && !features.checksum {
		return writeError(stderr, "usage", "-checksum-version requires -checksum", 2)
	}
	var options handyid.Options
	if features.structuredSeed != "" {
		if *alphabet != "" || *minLength != 0 || *maxLength != 0 || features.hasExplicitFeatureConfig() {
			return writeError(stderr, "usage", "-structured-seed cannot be combined with explicit feature/alphabet/length flags", 2)
		}
		structured, err := parseStructuredForCLI(features.structuredSeed, features.signaturePublicKey, features.allowUnverifiedSig)
		if err != nil {
			return writeLibError(stderr, err)
		}
		options = structured.Options()
	} else if features.profileFile != "" {
		store, profile, err := selectProfile(features.profileFile, features.keyID, true)
		if err != nil {
			return writeLibError(stderr, err)
		}
		options, err = store.OptionsForProfile(profile.KeyID)
		if err != nil {
			return writeLibError(stderr, err)
		}
	} else {
		options = features.apply(handyid.Options{
			Alphabet:  *alphabet,
			MinLength: *minLength,
			MaxLength: *maxLength,
		})
	}
	result, err := handyid.SuggestCorrections(*code, handyid.CorrectionOptions{
		Options:            options,
		ExpectedLength:     *expectedLength,
		IncludeNonAdjacent: *includeNonAdjacent,
	})
	if err != nil {
		return writeLibError(stderr, err)
	}
	return writeJSON(stdout, result)
}

func runSeed(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return writeError(stderr, "usage", "seed requires a subcommand: generate, generate-plain, migrate, inspect, keygen, sign, verify, remove-signature", 2)
	}
	action := args[0]
	if action == "help" || action == "-h" || action == "--help" {
		_, _ = fmt.Fprint(stdout, `Usage: handyid seed <subcommand> [flags]

Subcommands:
  generate          create a Structured Seed from user random material or CSPRNG
  generate-plain    generate a random plain seed (32 lowercase hex characters) for
                    Basic namespace randomization; a plain seed is not a secret key
  migrate           wrap a legacy seed into a Structured Seed
  inspect           parse and inspect a legacy or Structured Seed
  keygen            generate an Ed25519 signing key pair
  sign              append an Ed25519 signature to a Structured Seed
  verify            verify a Structured Seed signature with a trusted public key
  remove-signature  remove a signature block from a Structured Seed

Use "handyid seed <subcommand> -h" or "handyid help seed <subcommand>" for flags.
`)
		return 0
	}
	switch action {
	case "generate-plain":
		set := newFlagSet("handyid seed generate-plain")
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		plainSeed, err := handyid.GeneratePlainSeed()
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok":         true,
			"plain_seed": plainSeed,
		})
	case "generate", "migrate":
		set := newFlagSet("handyid seed " + action)
		seedValue := set.String("seed", "", "user-supplied random material (required)")
		alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
		minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
		maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
		var features featureFlags
		features.register(set)
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		if *seedValue == "" && action == "migrate" {
			return writeError(stderr, "usage", "-seed LEGACY is required for migrate", 2)
		}
		if features.checksumVersion != 0 && !features.checksum {
			return writeError(stderr, "usage", "-checksum-version requires -checksum", 2)
		}
		if features.profileFile != "" || features.structuredSeed != "" {
			return writeError(stderr, "usage", "seed generate/migrate does not accept profile or structured-seed flags", 2)
		}
		options := features.apply(handyid.Options{
			Alphabet:  *alphabet,
			MinLength: *minLength,
			MaxLength: *maxLength,
		})
		var structured *handyid.StructuredSeed
		var err error
		if action == "generate" {
			if *seedValue == "" {
				structured, err = handyid.GenerateStructuredSeed(options)
			} else {
				structured, err = handyid.StructureSeed(*seedValue, options)
			}
		} else {
			structured, err = handyid.MigrateLegacySeed(*seedValue, options)
		}
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok":              true,
			"structured_seed": structured.String(),
			"format_version":  handyid.FormatVersion,
			"hash":            structured.Hash(),
			"configuration":   structured.Configuration(),
		})
	case "keygen":
		publicKey, privateKey, err := handyid.GenerateEd25519KeyPair()
		if err != nil {
			return writeLibError(stderr, err)
		}
		publicText, err := handyid.EncodeEd25519PublicKey(publicKey)
		if err != nil {
			return writeLibError(stderr, err)
		}
		privateText, err := handyid.EncodeEd25519PrivateKey(privateKey)
		if err != nil {
			return writeLibError(stderr, err)
		}
		fingerprint, err := handyid.Ed25519KeyFingerprint(publicKey)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok":              true,
			"public_key":      publicText,
			"private_key":     privateText,
			"key_fingerprint": fingerprint,
			"warning":         "keep the private key secret; it is never stored in Structured Seeds",
		})
	case "sign":
		set := newFlagSet("handyid seed sign")
		seedText := set.String("seed", "", "unsigned or signed Structured Seed string")
		privateKeyText := set.String("private-key", "", "Ed25519 private key (base64url, security-sensitive)")
		keyID := set.String("key-id", "", "optional signature Key ID metadata")
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		if *seedText == "" || *privateKeyText == "" {
			return writeError(stderr, "usage", "-seed and -private-key are required", 2)
		}
		seed, err := handyid.ParseStructuredSeed(*seedText)
		if err != nil {
			return writeLibError(stderr, err)
		}
		privateKey, err := handyid.ParseEd25519PrivateKey(*privateKeyText)
		if err != nil {
			return writeLibError(stderr, err)
		}
		signed, err := seed.SignEd25519(privateKey, *keyID)
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok": true, "structured_seed": signed.String(),
			"signature_algorithm": signed.SignatureAlgorithm(),
			"signature_version":   signed.SignatureVersion(),
			"signature_key_id":    signed.SignatureKeyID(),
		})
	case "verify":
		set := newFlagSet("handyid seed verify")
		seedText := set.String("seed", "", "legacy or Structured Seed string")
		publicKeyText := set.String("public-key", "", "trusted Ed25519 public key (base64url)")
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		if *seedText == "" {
			return writeError(stderr, "usage", "-seed is required", 2)
		}
		if !handyid.IsStructuredSeed(*seedText) {
			if err := handyid.ValidateSeed(*seedText); err != nil {
				return writeLibError(stderr, err)
			}
			return writeJSON(stdout, map[string]interface{}{
				"ok": true, "kind": "legacy", "state": string(handyid.SignatureStateUnsigned),
				"signed": false, "verified": false,
			})
		}
		seed, err := handyid.ParseStructuredSeed(*seedText)
		if err != nil {
			return writeLibError(stderr, err)
		}
		var publicKey []byte
		if *publicKeyText != "" {
			parsed, err := handyid.ParseEd25519PublicKey(*publicKeyText)
			if err != nil {
				return writeLibError(stderr, err)
			}
			publicKey = parsed
		}
		result, verifyErr := seed.VerifySignature(publicKey)
		response := map[string]interface{}{
			"ok":        true,
			"kind":      "structured",
			"state":     string(result.State),
			"signed":    result.Signed,
			"verified":  result.Verified,
			"algorithm": result.Algorithm,
			"version":   result.Version,
			"key_id":    result.KeyID,
			"reason":    result.Reason,
		}
		if verifyErr != nil && !errors.Is(verifyErr, handyid.ErrTrustedPublicKeyRequired) {
			response["ok"] = false
			response["error"] = errorCode(verifyErr)
			response["message"] = verifyErr.Error()
			return writeJSONStatus(stdout, 1, response)
		}
		return writeJSON(stdout, response)
	case "remove-signature":
		set := newFlagSet("handyid seed remove-signature")
		seedText := set.String("seed", "", "signed Structured Seed string")
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		if *seedText == "" {
			return writeError(stderr, "usage", "-seed is required", 2)
		}
		seed, err := handyid.ParseStructuredSeed(*seedText)
		if err != nil {
			return writeLibError(stderr, err)
		}
		removed := seed.HasSignature()
		unsigned, err := seed.RemoveSignature()
		if err != nil {
			return writeLibError(stderr, err)
		}
		return writeJSON(stdout, map[string]interface{}{
			"ok": true, "structured_seed": unsigned.String(), "signature_removed": removed,
			"warning": "the provenance signature was removed; the seed is no longer signed",
		})
	case "inspect":
		set := newFlagSet("handyid seed inspect")
		seedValue := set.String("seed", "", "legacy or Structured Seed string to inspect")
		publicKeyText := set.String("public-key", "", "optional trusted Ed25519 public key to report verification state")
		if code, ok := parseFlags(set, args[1:], stdout, stderr); !ok {
			return code
		}
		if *seedValue == "" {
			return writeError(stderr, "usage", "-seed is required", 2)
		}
		info, err := handyid.InspectSeed(*seedValue)
		if err != nil {
			return writeLibError(stderr, err)
		}
		response := map[string]interface{}{
			"ok":       true,
			"encoding": "v1",
			"kind":     string(info.Kind),
			"legacy":   info.Kind == handyid.SeedKindLegacy,
		}
		addSeedInfoFields(response, info)
		if info.Kind == handyid.SeedKindLegacy {
			return writeJSON(stdout, response)
		}
		result, err := handyid.ParseSeed(*seedValue)
		if err != nil {
			return writeLibError(stderr, err)
		}
		structured := result.Structured
		signatureStatus := string(handyid.SignatureStateUnsigned)
		if structured.HasSignature() {
			signatureStatus = string(handyid.SignatureStateSignedNotVerified)
		}
		extra := map[string]interface{}{
			"structured":        true,
			"version":           structured.Version(),
			"identifier":        structured.SpecialIdentifier(),
			"profile":           structured.Configuration().Profile,
			"algorithm":         structured.Configuration().Algorithm,
			"hash":              structured.Hash(),
			"hash_valid":        true,
			"signature_present": structured.HasSignature(),
			"signature_status":  signatureStatus,
			"configuration":     structured.Configuration(),
		}
		for key, value := range extra {
			response[key] = value
		}
		if structured.HasSignature() {
			response["signature_algorithm"] = structured.SignatureAlgorithm()
			response["signature_version"] = structured.SignatureVersion()
			response["signature_key_id"] = structured.SignatureKeyID()
		}
		if *publicKeyText != "" {
			publicKey, err := handyid.ParseEd25519PublicKey(*publicKeyText)
			if err != nil {
				return writeLibError(stderr, err)
			}
			verification, _ := structured.VerifySignature(publicKey)
			response["signature_status"] = string(verification.State)
			response["signature_verified"] = verification.Verified
		}
		return writeJSON(stdout, response)
	default:
		return writeError(stderr, "usage", fmt.Sprintf("unknown seed subcommand %q", action), 2)
	}
}

// addSeedInfoFields adds the diagnostic fields shared by legacy and Structured
// Seed inspection output.
func addSeedInfoFields(response map[string]interface{}, info handyid.SeedInfo) {
	response["valid"] = info.Valid
	response["plain_ready"] = info.PlainReady
	response["needs_trim"] = info.NeedsTrim
	response["profile"] = info.Profile
	response["alphabet"] = info.Alphabet
	response["min_length"] = info.MinLength
	response["max_length"] = info.MaxLength
	response["total_slots"] = info.TotalSlots
	response["total_slots_text"] = info.TotalSlotsText
	response["total_slots_overflows_int64"] = info.TotalSlotsOverflowsInt64
	response["checksum"] = info.Checksum
	response["readability"] = info.Readability
	response["enhanced"] = info.Enhanced
	response["producer_signature"] = info.ProducerSignature
	response["cryptographic"] = info.Cryptographic
}

func runAlphabet(args []string, stdout, stderr io.Writer) int {
	set := newFlagSet("handyid alphabet")
	seed := set.String("seed", "", "caller-owned seed")
	alphabet := set.String("alphabet", "", "optional custom alphabet (empty = default)")
	minLength := set.Int("min-length", 0, "optional minimum code length (0 = default 4)")
	maxLength := set.Int("max-length", 0, "optional maximum code length (0 = default 12)")
	if exitCode, ok := parseFlags(set, args, stdout, stderr); !ok {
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
	if exitCode, ok := parseFlags(set, args, stdout, stderr); !ok {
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
	// Decode/validation CodeErrors report a synthetic match for ErrInvalidCode
	// in addition to their specific kind sentinel (encode-path exhausted
	// CodeErrors deliberately do not match ErrInvalidCode). Classify the
	// underlying legacy cause so existing error codes stay unchanged.
	var codeErr *handyid.CodeError
	if errors.As(err, &codeErr) && codeErr != nil {
		if cause := codeErr.Unwrap(); cause != nil {
			err = cause
		}
	}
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
	case errors.Is(err, handyid.ErrInvalidCharacter):
		return "invalid_character"
	case errors.Is(err, handyid.ErrChecksumMismatch):
		return "checksum_mismatch"
	case errors.Is(err, handyid.ErrChecksumNotEnabled):
		return "checksum_not_enabled"
	case errors.Is(err, handyid.ErrUnsupportedChecksumBase):
		return "unsupported_checksum_base"
	case errors.Is(err, handyid.ErrUnsupportedChecksumVersion):
		return "unsupported_checksum_version"
	case errors.Is(err, handyid.ErrReadabilityViolation):
		return "readability_violation"
	case errors.Is(err, handyid.ErrInvalidReadability):
		return "invalid_readability"
	case errors.Is(err, handyid.ErrReadabilityCapacity):
		return "readability_capacity"
	case errors.Is(err, handyid.ErrUnknownFormatVersion):
		return "unknown_format_version"
	case errors.Is(err, handyid.ErrProfileRequired):
		return "profile_required"
	case errors.Is(err, handyid.ErrUnknownKeyID):
		return "unknown_key_id"
	case errors.Is(err, handyid.ErrInvalidProfile):
		return "invalid_profile"
	case errors.Is(err, handyid.ErrInvalidStructuredSeed):
		return "invalid_structured_seed"
	case errors.Is(err, handyid.ErrUnsupportedSeedVersion):
		return "unsupported_seed_version"
	case errors.Is(err, handyid.ErrUnsupportedEncodingAlgorithm):
		return "unsupported_encoding_algorithm"
	case errors.Is(err, handyid.ErrStructuredSeedHashMismatch):
		return "structured_seed_hash_mismatch"
	case errors.Is(err, handyid.ErrUnsupportedSeedConfigField):
		return "unsupported_seed_config_field"
	case errors.Is(err, handyid.ErrStructuredSeedOptionsConflict):
		return "structured_seed_options_conflict"
	case errors.Is(err, handyid.ErrInvalidEnhancedProfile):
		return "invalid_enhanced_profile"
	case errors.Is(err, handyid.ErrInvalidMasterSeed):
		return "invalid_master_seed"
	case errors.Is(err, handyid.ErrCryptographicSeedRequired):
		return "cryptographic_seed_required"
	case errors.Is(err, handyid.ErrCryptographicDomain):
		return "cryptographic_domain"
	case errors.Is(err, handyid.ErrUnsupportedCryptographicSuite):
		return "unsupported_cryptographic_suite"
	case errors.Is(err, handyid.ErrInvalidPrivateKey):
		return "invalid_private_key"
	case errors.Is(err, handyid.ErrInvalidPublicKey):
		return "invalid_public_key"
	case errors.Is(err, handyid.ErrTrustedPublicKeyRequired):
		return "trusted_public_key_required"
	case errors.Is(err, handyid.ErrSignatureVerificationFailed):
		return "signature_verification_failed"
	case errors.Is(err, handyid.ErrUnsupportedSignatureAlgorithm):
		return "unsupported_signature_algorithm"
	case errors.Is(err, handyid.ErrUnsupportedSignatureVersion):
		return "unsupported_signature_version"
	case errors.Is(err, handyid.ErrMalformedSignatureBlock):
		return "malformed_signature_block"
	case errors.Is(err, handyid.ErrInvalidIDSignatureKey):
		return "invalid_id_signature_key"
	case errors.Is(err, handyid.ErrInvalidIDSignatureLength):
		return "invalid_id_signature_length"
	case errors.Is(err, handyid.ErrInvalidIDSignaturePlacement):
		return "invalid_id_signature_placement"
	case errors.Is(err, handyid.ErrSignatureNotEnabled):
		return "signature_not_enabled"
	case errors.Is(err, handyid.ErrIDSignatureKeyRequired):
		return "id_signature_key_required"
	case errors.Is(err, handyid.ErrIDSignatureExhausted):
		return "id_signature_exhausted"
	case errors.Is(err, handyid.ErrIDSignatureVerificationFailed):
		return "id_signature_verification_failed"
	case errors.Is(err, handyid.ErrCapacityOverflow):
		return "capacity_overflow"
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
