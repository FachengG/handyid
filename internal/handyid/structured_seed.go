package handyid

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	// StructuredSeedVersion is the Structured Seed structure and canonical
	// configuration serialization version.
	StructuredSeedVersion = 1
	// StructuredSeedIdentifier is the special identifier placed after the
	// random part. HIDSEED1 identifies HandyID Structured Seed structure v1
	// and configuration serialization v1. Future revisions use HIDSEED2, etc.
	StructuredSeedIdentifier = "HIDSEED1"
	// StructuredSeedIdentifierPrefix is the reserved prefix used to detect
	// structured seeds and reject unsupported future versions explicitly.
	StructuredSeedIdentifierPrefix = "HIDSEED"
	// StructuredSeedRandomBytes is the Master Seed length in bytes (128 bits).
	// New Structured Seeds always carry exactly 16 bytes, serialized as 32
	// lowercase hexadecimal characters.
	StructuredSeedRandomBytes = 16
	// StructuredSeedAlgorithm identifies the frozen format v1 encoding
	// algorithm and parameters (seed shuffle, four-round Feistel, coefficient
	// modulus 1000003). Unknown algorithm identifiers are rejected explicitly.
	StructuredSeedAlgorithm = "handyid-v1"
	// StructuredSeedHKDFSalt and StructuredSeedHKDFInfo domain-separate the
	// HKDF-SHA-256 derivation from the 128-bit Master Seed to the effective
	// format v1 encoding seed string. Legacy migrated seeds preserve their
	// original material directly instead.
	StructuredSeedHKDFSalt = "handyid-structured-seed-v1"
	StructuredSeedHKDFInfo = "handyid-v1-encoding-seed"
)

var (
	// ErrInvalidStructuredSeed is returned for malformed Structured Seeds
	// (bad field count, bad delimiters, non-canonical configuration, invalid
	// base64/hex, truncated/trailing data).
	ErrInvalidStructuredSeed = errors.New("handyid: invalid structured seed")
	// ErrNotStructuredSeed is returned by ParseStructuredSeed when the input
	// does not have the Structured Seed shape at all (for example a legacy
	// plain seed with no fields or with a missing special identifier). Such
	// errors also match ErrInvalidStructuredSeed via errors.Is.
	ErrNotStructuredSeed = errors.New("handyid: input is not a structured seed")
	// ErrUnsupportedSeedVersion is returned when a Structured Seed uses an
	// unknown structure/configuration version or special identifier.
	ErrUnsupportedSeedVersion = errors.New("handyid: unsupported structured seed version")
	// ErrUnsupportedEncodingAlgorithm is returned when a Structured Seed
	// names an unknown encoding algorithm identifier.
	ErrUnsupportedEncodingAlgorithm = errors.New("handyid: unsupported encoding algorithm")
	// ErrStructuredSeedHashMismatch is returned when the SHA-256 integrity
	// digest does not match the preceding Structured Seed payload.
	ErrStructuredSeedHashMismatch = errors.New("handyid: structured seed integrity check failed")
	// ErrUnsupportedSeedConfigField is returned when a Structured Seed
	// configuration contains an unknown field that could affect encoding.
	ErrUnsupportedSeedConfigField = errors.New("handyid: unsupported structured seed configuration field")
)

// notStructuredSeedError reports that the input does not have the Structured
// Seed shape. It matches both [ErrNotStructuredSeed] and
// [ErrInvalidStructuredSeed] via errors.Is without relying on multiple %w verbs
// (Go 1.18 compatibility).
type notStructuredSeedError struct {
	detail string
}

func newNotStructuredSeedError(detail string) error {
	return &notStructuredSeedError{detail: detail}
}

func (e *notStructuredSeedError) Error() string {
	if e.detail == "" {
		return ErrNotStructuredSeed.Error()
	}
	return ErrNotStructuredSeed.Error() + ": " + e.detail
}

func (e *notStructuredSeedError) Unwrap() error {
	return ErrInvalidStructuredSeed
}

func (e *notStructuredSeedError) Is(target error) bool {
	return target == ErrNotStructuredSeed
}

// SeedKind distinguishes legacy caller-supplied seeds from Structured Seeds.
type SeedKind string

const (
	// SeedKindLegacy is an original HandyID seed string used verbatim.
	SeedKindLegacy SeedKind = "legacy"
	// SeedKindStructured is a Structured Seed with identifier, canonical
	// configuration, and SHA-256 integrity digest.
	SeedKindStructured SeedKind = "structured"
)

// StructuredSeedChecksumConfig is the canonical checksum feature state.
type StructuredSeedChecksumConfig struct {
	Enabled bool `json:"enabled"`
	Version int  `json:"version"`
}

// StructuredSeedReadabilityConfig is the canonical Readability Optimization
// state. Repeated-character restrictions and forbidden patterns are part of
// this single canonical feature (no duplicate configuration fields).
type StructuredSeedReadabilityConfig struct {
	Enabled                         bool     `json:"enabled"`
	MaxConsecutiveSame              int      `json:"max_consecutive_same"`
	MaxTotalOccurrencesPerCharacter int      `json:"max_total_occurrences_per_character"`
	ForbiddenPatterns               []string `json:"forbidden_patterns"`
	CheckChecksumBoundary           bool     `json:"check_checksum_boundary"`
}

// StructuredSeedFeatureToggle is the explicit enabled/disabled state for a
// non-encoding preference such as candidate correction.
type StructuredSeedFeatureToggle struct {
	Enabled bool `json:"enabled"`
}

// StructuredSeedCryptographicConfig is the canonical Cryptographic mode
// feature state stored in a Structured Seed. The field is omitted entirely
// when Cryptographic mode is disabled so existing canonical configurations and
// digests stay unchanged. Suite identifies the permutation construction and
// must be CryptographicSuite in this version.
type StructuredSeedCryptographicConfig struct {
	Enabled bool   `json:"enabled"`
	Suite   string `json:"suite"`
}

// StructuredSeedSignatureConfig is the canonical short producer signature
// layout stored in a Structured Seed. The signing key is never stored here.
// The field is omitted entirely when the signature feature is disabled so old
// canonical configurations and digests remain byte-for-byte unchanged.
type StructuredSeedSignatureConfig struct {
	Enabled   bool   `json:"enabled"`
	Length    int    `json:"length"`
	Placement string `json:"placement"`
}

// StructuredSeedFeatures is the complete feature configuration stored in a
// Structured Seed. All features default to disabled.
type StructuredSeedFeatures struct {
	Checksum            StructuredSeedChecksumConfig       `json:"checksum"`
	Readability         StructuredSeedReadabilityConfig    `json:"readability"`
	CandidateCorrection StructuredSeedFeatureToggle        `json:"candidate_correction"`
	Cryptographic       *StructuredSeedCryptographicConfig `json:"cryptographic,omitempty"`
	Signature           *StructuredSeedSignatureConfig     `json:"signature,omitempty"`
}

// User-facing profile names stored in Structured Seed configuration.
const (
	ProfileBasic    = "basic"
	ProfileEnhanced = "enhanced"
	ProfileCustom   = "custom"
)

// StructuredSeedConfig is the canonical configuration stored in a Structured
// Seed. Fields are serialized in declaration order with normalized values.
type StructuredSeedConfig struct {
	FormatVersion int                    `json:"format_version"`
	Profile       string                 `json:"profile"`
	Algorithm     string                 `json:"algorithm"`
	Alphabet      string                 `json:"alphabet"`
	MinLength     int                    `json:"min_length"`
	MaxLength     int                    `json:"max_length"`
	Features      StructuredSeedFeatures `json:"features"`
	// LegacySeedMaterial is an optional base64url-encoded original legacy seed
	// kept only for explicit legacy migration reproduction. Normal seeds omit
	// it (empty). The field is redacted from Configuration()/InspectJSON().
	LegacySeedMaterial string `json:"legacy_seed_material,omitempty"`
}

// StructuredSeed is a validated, immutable Structured Seed. Serialized layout:
//
//	<master_seed_hex>.<HIDSEED1>.<config_b64url>.<sha256_hex>
//
// which is Random Part + Special Identifier + Configuration + SHA-256 digest
// in that order. The digest covers the ASCII payload before the final dot.
type StructuredSeed struct {
	randomMaterial []byte
	config         StructuredSeedConfig
	hash           string
	signature      *structuredSignature
	serialized     string
}

// ParseResult is returned by ParseSeed, which handles both legacy seeds and
// Structured Seeds while preserving legacy interpretation.
type ParseResult struct {
	Kind       SeedKind
	LegacySeed string
	Structured *StructuredSeed
}

// looksLikeStructuredSeed reports whether value carries the reserved special
// identifier in the Structured Seed field position. Seeds without this marker
// are always treated as ordinary legacy seeds.
func looksLikeStructuredSeed(value string) bool {
	parts := strings.Split(value, ".")
	return len(parts) >= 2 && strings.HasPrefix(parts[1], StructuredSeedIdentifierPrefix)
}

func isZeroOptions(options Options) bool {
	return options.Alphabet == "" && options.MinLength == 0 && options.MaxLength == 0 &&
		options.Checksum == nil && options.Readability == nil && options.CandidateCorrection == nil &&
		options.Signature == nil && !options.Enhanced && !options.Cryptographic
}

func structuredSeedOptionsMatch(structured *StructuredSeed, options Options) (bool, error) {
	config, err := CanonicalStructuredConfig(options)
	if err != nil {
		return false, err
	}
	current := structured.Configuration()
	current.LegacySeedMaterial = ""
	config.LegacySeedMaterial = ""
	a, err := json.Marshal(config)
	if err != nil {
		return false, err
	}
	b, err := json.Marshal(current)
	if err != nil {
		return false, err
	}
	return bytes.Equal(a, b), nil
}

// resolveSeedInput centralizes seed input handling for constructors: strings
// carrying the special identifier are parsed, verified, and decoded with their
// stored configuration; all other strings remain ordinary legacy seeds.
func resolveSeedInput(seed string, options Options) (*StructuredSeed, bool, error) {
	if !looksLikeStructuredSeed(seed) {
		return nil, false, nil
	}
	structured, err := ParseStructuredSeed(seed)
	if err != nil {
		return nil, true, err
	}
	if !isZeroOptions(options) {
		match, err := structuredSeedOptionsMatch(structured, options)
		if err != nil {
			return nil, true, err
		}
		if !match {
			return nil, true, ErrStructuredSeedOptionsConflict
		}
	}
	return structured, true, nil
}

func canonicalReadabilityDisabled() StructuredSeedReadabilityConfig {
	return StructuredSeedReadabilityConfig{
		Enabled:                         false,
		MaxConsecutiveSame:              2,
		MaxTotalOccurrencesPerCharacter: 0,
		ForbiddenPatterns:               []string{},
		CheckChecksumBoundary:           false,
	}
}

// CanonicalStructuredConfig converts Options into the canonical configuration
// stored in a Structured Seed, resolving defaults and validating all values.
func CanonicalStructuredConfig(options Options) (StructuredSeedConfig, error) {
	resolved, err := applyEnhancedOptions(options)
	if err != nil {
		return StructuredSeedConfig{}, err
	}
	options = resolved
	profile := ProfileBasic
	if options.Enhanced {
		profile = ProfileEnhanced
	} else if featureOptionsEnabled(options) ||
		(options.CandidateCorrection != nil && options.CandidateCorrection.Enabled) {
		profile = ProfileCustom
	}
	config := StructuredSeedConfig{
		FormatVersion: StructuredSeedVersion,
		Profile:       profile,
		Algorithm:     StructuredSeedAlgorithm,
		Features: StructuredSeedFeatures{
			Checksum:            StructuredSeedChecksumConfig{Enabled: false, Version: 0},
			Readability:         canonicalReadabilityDisabled(),
			CandidateCorrection: StructuredSeedFeatureToggle{Enabled: options.CandidateCorrection != nil && options.CandidateCorrection.Enabled},
		},
	}
	if options.Cryptographic {
		config.Features.Cryptographic = &StructuredSeedCryptographicConfig{
			Enabled: true,
			Suite:   CryptographicSuite,
		}
	}
	if featureOptionsEnabled(options) {
		featureCfg, minLength, maxLength, _, err := buildFeatureConfig(options)
		if err != nil {
			return StructuredSeedConfig{}, err
		}
		alphabet := options.Alphabet
		if alphabet == "" {
			alphabet = BaseAlphabet
		}
		config.Alphabet = alphabet
		config.MinLength = minLength
		config.MaxLength = maxLength
		if featureCfg.checksumEnabled {
			config.Features.Checksum = StructuredSeedChecksumConfig{
				Enabled: true,
				Version: featureCfg.checksumVersion,
			}
		}
		if featureCfg.readability != nil {
			plan := featureCfg.readability
			patterns := plan.options.ForbiddenPatterns
			if patterns == nil {
				patterns = []string{}
			}
			config.Features.Readability = StructuredSeedReadabilityConfig{
				Enabled:                         true,
				MaxConsecutiveSame:              plan.maxConsecutive,
				MaxTotalOccurrencesPerCharacter: plan.maxOccurrences,
				ForbiddenPatterns:               append([]string{}, patterns...),
				CheckChecksumBoundary:           plan.checkBoundary,
			}
		}
		if featureCfg.signatureEnabled {
			config.Features.Signature = &StructuredSeedSignatureConfig{
				Enabled:   true,
				Length:    featureCfg.signatureOptions.Length,
				Placement: featureCfg.signatureOptions.Placement,
			}
		}
	} else {
		minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
		if err != nil {
			return StructuredSeedConfig{}, err
		}
		alphabet, _, _, err := validateAlphabet(options.Alphabet, minLength, maxLength)
		if err != nil {
			return StructuredSeedConfig{}, err
		}
		config.Alphabet = alphabet
		config.MinLength = minLength
		config.MaxLength = maxLength
	}
	return config, nil
}

func canonicalConfigBytes(config StructuredSeedConfig) ([]byte, error) {
	if config.FormatVersion != StructuredSeedVersion {
		return nil, fmt.Errorf("%w: format_version %d", ErrUnsupportedSeedVersion, config.FormatVersion)
	}
	if config.Algorithm != StructuredSeedAlgorithm {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedEncodingAlgorithm, config.Algorithm)
	}
	switch config.Profile {
	case ProfileBasic, ProfileEnhanced, ProfileCustom:
	default:
		return nil, fmt.Errorf("%w: profile %q", ErrInvalidStructuredSeed, config.Profile)
	}
	if config.LegacySeedMaterial != "" {
		if config.Features.Cryptographic != nil && config.Features.Cryptographic.Enabled {
			return nil, fmt.Errorf("%w: migrated legacy seeds cannot enable cryptographic mode", ErrCryptographicSeedRequired)
		}
		if _, err := base64.RawURLEncoding.DecodeString(config.LegacySeedMaterial); err != nil {
			return nil, fmt.Errorf("%w: invalid legacy seed material", ErrInvalidStructuredSeed)
		}
	}
	options, err := config.options()
	if err != nil {
		return nil, err
	}
	if err := validateOptionsForConfig(options); err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(config); err != nil {
		return nil, err
	}
	// Encoder appends one newline; remove it for canonical single-line JSON.
	raw := buffer.Bytes()
	if len(raw) > 0 && raw[len(raw)-1] == '\n' {
		raw = raw[:len(raw)-1]
	}
	return raw, nil
}

func (c StructuredSeedConfig) options() (Options, error) {
	if c.FormatVersion != StructuredSeedVersion {
		return Options{}, fmt.Errorf("%w: format_version %d", ErrUnsupportedSeedVersion, c.FormatVersion)
	}
	if c.Algorithm != StructuredSeedAlgorithm {
		return Options{}, fmt.Errorf("%w: %q", ErrUnsupportedEncodingAlgorithm, c.Algorithm)
	}
	switch c.Profile {
	case ProfileBasic, ProfileEnhanced, ProfileCustom:
	default:
		return Options{}, fmt.Errorf("%w: profile %q", ErrInvalidStructuredSeed, c.Profile)
	}
	options := Options{
		Alphabet:  c.Alphabet,
		MinLength: c.MinLength,
		MaxLength: c.MaxLength,
	}
	if c.Features.Checksum.Enabled {
		version := c.Features.Checksum.Version
		if version == 0 {
			return Options{}, fmt.Errorf("%w: enabled checksum requires an explicit version",
				ErrInvalidStructuredSeed)
		}
		options.Checksum = &ChecksumOptions{Enabled: true, Version: version}
	} else if c.Features.Checksum.Version != 0 {
		return Options{}, fmt.Errorf("%w: disabled checksum must have version 0", ErrInvalidStructuredSeed)
	}
	readability := c.Features.Readability
	if readability.Enabled {
		if readability.MaxConsecutiveSame < 1 {
			return Options{}, fmt.Errorf("%w: readability max_consecutive_same must be >= 1",
				ErrInvalidReadability)
		}
		if readability.MaxTotalOccurrencesPerCharacter < 0 {
			return Options{}, fmt.Errorf("%w: readability max_total_occurrences_per_character must be >= 0",
				ErrInvalidReadability)
		}
		patterns := append([]string{}, readability.ForbiddenPatterns...)
		options.Readability = &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              readability.MaxConsecutiveSame,
			MaxTotalOccurrencesPerCharacter: readability.MaxTotalOccurrencesPerCharacter,
			ForbiddenPatterns:               patterns,
			CheckChecksumBoundary:           readability.CheckChecksumBoundary,
		}
	} else if readability.MaxConsecutiveSame != 2 || readability.MaxTotalOccurrencesPerCharacter != 0 ||
		len(readability.ForbiddenPatterns) != 0 || readability.CheckChecksumBoundary {
		return Options{}, fmt.Errorf("%w: disabled readability must use canonical defaults",
			ErrInvalidStructuredSeed)
	}
	options.CandidateCorrection = &FeatureToggle{Enabled: c.Features.CandidateCorrection.Enabled}
	if c.Features.Cryptographic != nil {
		if !c.Features.Cryptographic.Enabled {
			return Options{}, fmt.Errorf("%w: disabled cryptographic feature must be omitted", ErrInvalidStructuredSeed)
		}
		if c.Features.Cryptographic.Suite != CryptographicSuite {
			return Options{}, fmt.Errorf("%w: %q", ErrUnsupportedCryptographicSuite, c.Features.Cryptographic.Suite)
		}
		options.Cryptographic = true
	}
	if c.Features.Signature != nil {
		sig := c.Features.Signature
		if !sig.Enabled {
			return Options{}, fmt.Errorf("%w: disabled signature feature must be omitted", ErrInvalidStructuredSeed)
		}
		if sig.Length < 1 || sig.Length > MaxIDSignatureLength {
			return Options{}, fmt.Errorf("%w: length must be in 1..%d (got %d)",
				ErrInvalidIDSignatureLength, MaxIDSignatureLength, sig.Length)
		}
		if sig.Placement != SignaturePlacementAfterChecksum && sig.Placement != SignaturePlacementBeforeChecksum {
			return Options{}, fmt.Errorf("%w: %q", ErrInvalidIDSignaturePlacement, sig.Placement)
		}
		options.Signature = &SignatureOptions{
			Enabled:   true,
			Length:    sig.Length,
			Placement: sig.Placement,
		}
	}
	switch c.Profile {
	case ProfileEnhanced:
		if !c.Features.Checksum.Enabled || c.Features.Checksum.Version != ChecksumVersion1 {
			return Options{}, fmt.Errorf("%w: enhanced profile requires checksum enabled", ErrInvalidEnhancedProfile)
		}
		if !readability.Enabled || readability.MaxConsecutiveSame != 1 || !readability.CheckChecksumBoundary {
			return Options{}, fmt.Errorf("%w: enhanced profile requires no adjacent identical characters across the entire ID",
				ErrInvalidEnhancedProfile)
		}
		options.Enhanced = true
	case ProfileBasic:
		if c.Features.Checksum.Enabled || readability.Enabled || c.Features.CandidateCorrection.Enabled ||
			c.Features.Signature != nil || options.Cryptographic {
			return Options{}, fmt.Errorf("%w: basic profile must have all optional features disabled",
				ErrInvalidStructuredSeed)
		}
	case ProfileCustom:
		if !featureOptionsEnabled(options) && !c.Features.CandidateCorrection.Enabled {
			return Options{}, fmt.Errorf("%w: custom profile needs at least one configured preference",
				ErrInvalidStructuredSeed)
		}
	}
	return options, nil
}

func computeStructuredDigest(payload string) string {
	digest := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(digest[:])
}

func newStructuredSeedFromParts(randomMaterial []byte, config StructuredSeedConfig) (*StructuredSeed, error) {
	if len(randomMaterial) != StructuredSeedRandomBytes {
		return nil, fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidMasterSeed, len(randomMaterial), StructuredSeedRandomBytes)
	}
	if strings.TrimSpace(string(randomMaterial)) == "" {
		return nil, fmt.Errorf("%w: master seed material must not be whitespace-only", ErrInvalidMasterSeed)
	}
	configBytes, err := canonicalConfigBytes(config)
	if err != nil {
		return nil, err
	}
	randomCopy := append([]byte(nil), randomMaterial...)
	randomText := hex.EncodeToString(randomCopy)
	configText := base64.RawURLEncoding.EncodeToString(configBytes)
	payload := randomText + "." + StructuredSeedIdentifier + "." + configText
	digest := computeStructuredDigest(payload)
	return &StructuredSeed{
		randomMaterial: randomCopy,
		config:         config,
		hash:           digest,
		serialized:     payload + "." + digest,
	}, nil
}

func randomMasterSeed() ([]byte, error) {
	for {
		buffer := make([]byte, StructuredSeedRandomBytes)
		if _, err := rand.Read(buffer); err != nil {
			return nil, fmt.Errorf("handyid: generate secure master seed: %w", err)
		}
		if strings.TrimSpace(string(buffer)) != "" && !looksLikeStructuredSeed(string(buffer)) {
			return buffer, nil
		}
	}
}

// parseMasterSeedInput accepts either raw 16-byte master material or its
// canonical 32 lowercase hex representation.
func parseMasterSeedInput(input string) ([]byte, error) {
	if len(input) == StructuredSeedRandomBytes {
		material := []byte(input)
		if strings.TrimSpace(string(material)) == "" {
			return nil, fmt.Errorf("%w: master seed must not be whitespace-only", ErrInvalidMasterSeed)
		}
		return material, nil
	}
	if len(input) == StructuredSeedRandomBytes*2 {
		for i := 0; i < len(input); i++ {
			ch := input[i]
			if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
				return nil, fmt.Errorf("%w: hex master seed must be 32 lowercase hex characters",
					ErrInvalidMasterSeed)
			}
		}
		decoded, err := hex.DecodeString(input)
		if err != nil || len(decoded) != StructuredSeedRandomBytes {
			return nil, ErrInvalidMasterSeed
		}
		if strings.TrimSpace(string(decoded)) == "" {
			return nil, fmt.Errorf("%w: master seed must not be whitespace-only", ErrInvalidMasterSeed)
		}
		return decoded, nil
	}
	return nil, fmt.Errorf("%w: got %d bytes; pass 16 raw bytes or 32 lowercase hex characters",
		ErrInvalidMasterSeed, len(input))
}

// GenerateStructuredSeed creates a Structured Seed with 32 bytes of CSPRNG
// random material and the configuration described by options. All optional
// features are disabled when options leaves them nil/disabled.
func GenerateStructuredSeed(options Options) (*StructuredSeed, error) {
	material, err := randomMasterSeed()
	if err != nil {
		return nil, err
	}
	config, err := CanonicalStructuredConfig(options)
	if err != nil {
		return nil, err
	}
	return newStructuredSeedFromParts(material, config)
}

// GenerateStructuredSeedString is a convenience wrapper returning the
// serialized Structured Seed string.
func GenerateStructuredSeedString(options Options) (string, error) {
	seed, err := GenerateStructuredSeed(options)
	if err != nil {
		return "", err
	}
	return seed.String(), nil
}

// StructureSeed builds a Structured Seed from user-supplied 128-bit master
// seed material (16 raw bytes, or 32 lowercase hex characters). The material
// is preserved exactly; export the returned string and store it safely.
func StructureSeed(randomMaterial string, options Options) (*StructuredSeed, error) {
	material, err := parseMasterSeedInput(randomMaterial)
	if err != nil {
		return nil, err
	}
	return StructureSeedFromMasterSeed(material, options)
}

// StructureSeedFromMasterSeed builds a Structured Seed from exactly 16 bytes
// of master seed material.
func StructureSeedFromMasterSeed(masterSeed []byte, options Options) (*StructuredSeed, error) {
	if len(masterSeed) != StructuredSeedRandomBytes {
		return nil, fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidMasterSeed, len(masterSeed), StructuredSeedRandomBytes)
	}
	config, err := CanonicalStructuredConfig(options)
	if err != nil {
		return nil, err
	}
	return newStructuredSeedFromParts(masterSeed, config)
}

// MigrateLegacySeed explicitly converts an original legacy seed string into
// a Structured Seed while preserving its exact random material bytes. With
// zero Options (all features disabled) the migrated Structured Seed reproduces
// the original HandyID v1 outputs exactly.
func MigrateLegacySeed(legacySeed string, options Options) (*StructuredSeed, error) {
	if err := ValidateSeed(legacySeed); err != nil {
		return nil, err
	}
	if options.Cryptographic {
		return nil, fmt.Errorf("%w: migrated legacy seeds cannot enable cryptographic mode", ErrCryptographicSeedRequired)
	}
	config, err := CanonicalStructuredConfig(options)
	if err != nil {
		return nil, err
	}
	var master []byte
	if len([]byte(legacySeed)) == StructuredSeedRandomBytes {
		// Preserve exact 16-byte legacy material as the Master Seed too.
		master = []byte(legacySeed)
	} else {
		master, err = randomMasterSeed()
		if err != nil {
			return nil, err
		}
	}
	// Always retain the original legacy seed bytes so SeedValue reproduces
	// legacy V1 output exactly (new seeds derive via HKDF instead).
	config.LegacySeedMaterial = base64.RawURLEncoding.EncodeToString([]byte(legacySeed))
	return newStructuredSeedFromParts(master, config)
}

// ParseStructuredSeed parses and validates a Structured Seed string. It never
// falls back to legacy interpretation. Any corruption, hash mismatch, unknown
// mandatory field, unsupported identifier/algorithm, or configuration error
// is rejected explicitly.
//
// Inputs that do not have the Structured Seed shape (wrong field count, or a
// missing special identifier) return an error matching both
// [ErrNotStructuredSeed] and [ErrInvalidStructuredSeed] via errors.Is; its
// message includes "not a structured seed". Malformed structured inputs that
// carry the reserved identifier report their specific error sentinel as
// before.
func ParseStructuredSeed(value string) (*StructuredSeed, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 4 && len(parts) != 5 {
		return nil, newNotStructuredSeedError(fmt.Sprintf("expected 4 or 5 dot-delimited fields, got %d", len(parts)))
	}
	randomText, identifier, configText, hashText := parts[0], parts[1], parts[2], parts[3]
	if identifier != StructuredSeedIdentifier && !strings.HasPrefix(identifier, StructuredSeedIdentifierPrefix) {
		return nil, newNotStructuredSeedError(fmt.Sprintf("missing or invalid special identifier %q", identifier))
	}
	var signature *structuredSignature
	if len(parts) == 5 {
		parsedSignature, err := parseSignatureBlock(parts[4])
		if err != nil {
			return nil, err
		}
		if parsedSignature.serialize() != parts[4] {
			return nil, fmt.Errorf("%w: signature block is not canonically serialized", ErrMalformedSignatureBlock)
		}
		signature = parsedSignature
	}
	if identifier != StructuredSeedIdentifier {
		if strings.HasPrefix(identifier, StructuredSeedIdentifierPrefix) {
			return nil, fmt.Errorf("%w: identifier %q", ErrUnsupportedSeedVersion, identifier)
		}
		return nil, newNotStructuredSeedError(fmt.Sprintf("missing or invalid special identifier %q", identifier))
	}
	if len(randomText) != StructuredSeedRandomBytes*2 {
		return nil, fmt.Errorf("%w: master seed must be 32 lowercase hex characters", ErrInvalidStructuredSeed)
	}
	for i := 0; i < len(randomText); i++ {
		ch := randomText[i]
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return nil, fmt.Errorf("%w: master seed must be 32 lowercase hex characters", ErrInvalidStructuredSeed)
		}
	}
	randomMaterial, err := hex.DecodeString(randomText)
	if err != nil || len(randomMaterial) != StructuredSeedRandomBytes {
		return nil, fmt.Errorf("%w: invalid random part", ErrInvalidStructuredSeed)
	}
	if strings.TrimSpace(string(randomMaterial)) == "" {
		return nil, fmt.Errorf("%w: master seed material is whitespace-only", ErrInvalidStructuredSeed)
	}
	configBytes, err := base64.RawURLEncoding.DecodeString(configText)
	if err != nil || len(configBytes) == 0 {
		return nil, fmt.Errorf("%w: invalid configuration encoding", ErrInvalidStructuredSeed)
	}
	var config StructuredSeedConfig
	decoder := json.NewDecoder(bytes.NewReader(configBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("%w: unsupported or malformed configuration field: %s",
			ErrUnsupportedSeedConfigField, err.Error())
	}
	if decoder.More() {
		return nil, fmt.Errorf("%w: trailing configuration data", ErrInvalidStructuredSeed)
	}
	// Enforce canonical serialization so logically identical configurations
	// always use the same bytes and digest.
	canonicalBytes, err := canonicalConfigBytes(config)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(canonicalBytes, configBytes) {
		return nil, fmt.Errorf("%w: configuration is not canonically serialized", ErrInvalidStructuredSeed)
	}
	payload := randomText + "." + identifier + "." + configText
	expected := computeStructuredDigest(payload)
	if len(hashText) != 64 {
		return nil, fmt.Errorf("%w: integrity digest must be 64 lowercase hex characters",
			ErrInvalidStructuredSeed)
	}
	for i := 0; i < len(hashText); i++ {
		ch := hashText[i]
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return nil, fmt.Errorf("%w: integrity digest must be lowercase hex", ErrInvalidStructuredSeed)
		}
	}
	if subtle.ConstantTimeCompare([]byte(expected), []byte(hashText)) != 1 {
		return nil, ErrStructuredSeedHashMismatch
	}
	core := payload + "." + expected
	serialized := core
	if signature != nil {
		serialized = core + "." + signature.serialize()
	}
	return &StructuredSeed{
		randomMaterial: append([]byte(nil), randomMaterial...),
		config:         config,
		hash:           expected,
		signature:      signature,
		serialized:     serialized,
	}, nil
}

// ImportStructuredSeed is an alias for ParseStructuredSeed.
func ImportStructuredSeed(serialized string) (*StructuredSeed, error) {
	return ParseStructuredSeed(serialized)
}

// ParseSeed distinguishes a Structured Seed from a legacy seed. Legacy seeds
// are returned verbatim with their historical interpretation unchanged.
// Structured detection is field-based: a dot-delimited second field beginning
// with the reserved "HIDSEED" identifier is treated as a Structured Seed
// candidate and validated strictly (so corrupted structured seeds are rejected,
// not silently treated as legacy material).
func ParseSeed(value string) (ParseResult, error) {
	parts := strings.Split(value, ".")
	if len(parts) >= 2 && strings.HasPrefix(parts[1], StructuredSeedIdentifierPrefix) {
		structured, err := ParseStructuredSeed(value)
		if err != nil {
			return ParseResult{}, err
		}
		return ParseResult{Kind: SeedKindStructured, Structured: structured}, nil
	}
	if err := ValidateSeed(value); err != nil {
		return ParseResult{}, err
	}
	return ParseResult{Kind: SeedKindLegacy, LegacySeed: value}, nil
}

// RandomPart returns a copy of the raw seed/random material bytes.
func (s *StructuredSeed) RandomPart() []byte {
	if s == nil {
		return nil
	}
	return append([]byte(nil), s.randomMaterial...)
}

// MasterSeed returns a copy of the 16-byte (128-bit) Master Seed.
func (s *StructuredSeed) MasterSeed() []byte {
	if s == nil {
		return nil
	}
	return append([]byte(nil), s.randomMaterial...)
}

// hkdfSHA256 implements RFC 5869 HKDF using HMAC-SHA-256 for extract and
// expand. It is used for deterministic key derivation from the 128-bit Master
// Seed; SHA-256 itself is provided by the standard library.
func hkdfSHA256(ikm, salt, info []byte, length int) []byte {
	if len(salt) == 0 {
		salt = make([]byte, sha256.Size)
	}
	extract := hmac.New(sha256.New, salt)
	extract.Write(ikm)
	prk := extract.Sum(nil)
	okm := make([]byte, 0, length)
	var previous []byte
	for counter := byte(1); len(okm) < length; counter++ {
		expand := hmac.New(sha256.New, prk)
		expand.Write(previous)
		expand.Write(info)
		expand.Write([]byte{counter})
		previous = expand.Sum(nil)
		remaining := length - len(okm)
		if remaining > len(previous) {
			remaining = len(previous)
		}
		okm = append(okm, previous[:remaining]...)
	}
	return okm
}

func deriveStructuredEncodingSeed(masterSeed []byte) string {
	okm := hkdfSHA256(masterSeed, []byte(StructuredSeedHKDFSalt), []byte(StructuredSeedHKDFInfo), 32)
	return hex.EncodeToString(okm)
}

// SeedValue returns the effective seed string used for format v1 derivation.
// New Structured Seeds derive a 32-byte value from the 128-bit Master Seed
// with HKDF-SHA-256 (domain-separated salt/info). Explicitly migrated legacy
// seeds preserve their original legacy seed bytes for byte-for-byte
// backwards compatibility.
func (s *StructuredSeed) SeedValue() string {
	if s == nil {
		return ""
	}
	if s.config.LegacySeedMaterial != "" {
		if decoded, err := base64.RawURLEncoding.DecodeString(s.config.LegacySeedMaterial); err == nil {
			return string(decoded)
		}
	}
	return deriveStructuredEncodingSeed(s.randomMaterial)
}

// LegacySeedMaterialPresent reports whether this Structured Seed carries
// preserved legacy seed material for migration compatibility.
func (s *StructuredSeed) LegacySeedMaterialPresent() bool {
	return s != nil && s.config.LegacySeedMaterial != ""
}

// Configuration returns a copy of the canonical configuration.
func (s *StructuredSeed) Configuration() StructuredSeedConfig {
	if s == nil {
		return StructuredSeedConfig{}
	}
	config := s.config
	config.Features.Readability.ForbiddenPatterns = append([]string{}, s.config.Features.Readability.ForbiddenPatterns...)
	if s.config.Features.Cryptographic != nil {
		cryptographic := *s.config.Features.Cryptographic
		config.Features.Cryptographic = &cryptographic
	}
	if s.config.Features.Signature != nil {
		signature := *s.config.Features.Signature
		config.Features.Signature = &signature
	}
	// Never expose preserved legacy seed material through configuration views.
	config.LegacySeedMaterial = ""
	return config
}

// Options returns the Options reconstructed from this Structured Seed's
// configuration. Encoding and decoding must use these options, never a global
// configuration.
func (s *StructuredSeed) Options() Options {
	options, _ := s.config.options()
	return options
}

// Hash returns the stored lowercase hex SHA-256 integrity digest.
func (s *StructuredSeed) Hash() string {
	if s == nil {
		return ""
	}
	return s.hash
}

// Version returns the Structured Seed structure version (1).
func (s *StructuredSeed) Version() int { return StructuredSeedVersion }

// SpecialIdentifier returns the Structured Seed identifier ("HIDSEED1").
func (s *StructuredSeed) SpecialIdentifier() string { return StructuredSeedIdentifier }

// String returns the canonical serialized Structured Seed.
func (s *StructuredSeed) String() string {
	if s == nil {
		return ""
	}
	return s.serialized
}

// Serialize is an alias for String.
func (s *StructuredSeed) Serialize() string { return s.String() }

// Verify recomputes the canonical payload and SHA-256 digest and confirms it
// matches the stored digest. It does not modify the seed.
func (s *StructuredSeed) Verify() error {
	if s == nil {
		return ErrInvalidStructuredSeed
	}
	configBytes, err := canonicalConfigBytes(s.config)
	if err != nil {
		return err
	}
	randomText := hex.EncodeToString(s.randomMaterial)
	configText := base64.RawURLEncoding.EncodeToString(configBytes)
	payload := randomText + "." + StructuredSeedIdentifier + "." + configText
	digest := computeStructuredDigest(payload)
	if subtle.ConstantTimeCompare([]byte(digest), []byte(s.hash)) != 1 {
		return ErrStructuredSeedHashMismatch
	}
	core := payload + "." + digest
	expected := core
	if s.signature != nil {
		if err := validateSignatureBlock(s.signature); err != nil {
			return err
		}
		expected = core + "." + s.signature.serialize()
	}
	if s.serialized != expected {
		return ErrStructuredSeedHashMismatch
	}
	return nil
}

// Generator validates the Structured Seed and reconstructs the exact encoding
// environment from its random material and stored configuration.
func (s *StructuredSeed) Generator() (*Generator, error) {
	if err := s.Verify(); err != nil {
		return nil, err
	}
	options := s.Options()
	if options.Cryptographic {
		if s.config.LegacySeedMaterial != "" {
			return nil, fmt.Errorf("%w: migrated legacy seeds cannot enable cryptographic mode", ErrCryptographicSeedRequired)
		}
		configBytes, err := canonicalConfigBytes(s.config)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256(configBytes)
		return newFeatureGenerator(s.SeedValue(), options, s.randomMaterial, digest[:])
	}
	return NewWithOptions(s.SeedValue(), options)
}

// IsStructuredSeed reports whether value carries the reserved structured seed
// identifier field. Seeds without it are legacy seeds.
func IsStructuredSeed(value string) bool {
	return looksLikeStructuredSeed(value)
}

// InspectJSON returns a JSON document describing the seed configuration
// without revealing the random material. It is suitable for display/logging
// of active configuration (never log the full serialized seed).
func (s *StructuredSeed) InspectJSON() (string, error) {
	if err := s.Verify(); err != nil {
		return "", err
	}
	masked := s.Configuration()
	payload := map[string]interface{}{
		"kind":              string(SeedKindStructured),
		"version":           s.Version(),
		"identifier":        s.SpecialIdentifier(),
		"algorithm":         s.config.Algorithm,
		"profile":           masked.Profile,
		"hash":              s.hash,
		"hash_valid":        true,
		"signature_present": s.HasSignature(),
		"signature_status":  s.inspectionSignatureStatus(),
		"configuration":     masked,
	}
	if s.signature != nil {
		payload["signature_algorithm"] = s.signature.algorithm
		payload["signature_version"] = s.signature.version
		if s.signature.keyID != "" {
			payload["signature_key_id"] = s.signature.keyID
		}
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
