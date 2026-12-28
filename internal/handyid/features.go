package handyid

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// ChecksumVersion1 is the first and only checksum algorithm version: a
// Damm-style check symbol derived from a fixed 20x20 totally anti-symmetric
// quasigroup, with initial state bound to total code length.
const ChecksumVersion1 = 1

// ChecksumWidth is the number of checksum characters appended to data when
// the optional checksum feature is enabled (1).
const ChecksumWidth = 1

// FeatureToggle is an explicit enabled/disabled state for optional
// non-encoding features such as candidate correction suggestions.
type FeatureToggle struct {
	Enabled bool `json:"enabled,omitempty"`
}

// ChecksumOptions configures the optional checksum feature. When Enabled is
// false (or the pointer is nil), IDs use the original format v1 layout with
// no checksum and unchanged capacity. Version 0 selects [ChecksumVersion1].
type ChecksumOptions struct {
	Enabled bool `json:"enabled,omitempty"`
	Version int  `json:"version,omitempty"`
}

// SignatureOptions configures the optional short producer signature (ID tag)
// layout. The signing key is never stored in Options or Structured Seeds.
// Length 0 selects DefaultIDSignatureLength (4); Placement "" selects
// SignaturePlacementAfterChecksum. When checksum is disabled, placement must
// be after_checksum (the layout is simply unid + signature).
type SignatureOptions struct {
	Enabled   bool   `json:"enabled,omitempty"`
	Length    int    `json:"length,omitempty"`
	Placement string `json:"placement,omitempty"`
}

var (
	// ErrChecksumNotEnabled is returned by ValidateChecksum when the supplied
	// options do not enable the checksum feature.
	ErrChecksumNotEnabled = errors.New("handyid: checksum feature is not enabled")
	// ErrChecksumMismatch is returned when a checksum-enabled ID does not
	// match its checksum character.
	ErrChecksumMismatch = errors.New("handyid: checksum mismatch")
	// ErrInvalidCharacter is returned for a character outside the configured
	// alphabet.
	ErrInvalidCharacter = errors.New("handyid: invalid character")
	// ErrUnsupportedChecksumBase is returned when the configured alphabet
	// size has no verified checksum quasigroup (the checksum feature supports
	// alphabet size 20).
	ErrUnsupportedChecksumBase = errors.New("handyid: unsupported checksum alphabet size")
	// ErrUnsupportedChecksumVersion is returned for unknown checksum versions.
	ErrUnsupportedChecksumVersion = errors.New("handyid: unsupported checksum version")
	// ErrUnknownFormatVersion is returned when a profile requests a format
	// version other than the only released version (1). It exists so future
	// format changes fail explicitly instead of being misread.
	ErrUnknownFormatVersion = errors.New("handyid: unknown format version")
	// ErrProfileRequired is returned when a profile key ID is required but
	// missing.
	ErrProfileRequired = errors.New("handyid: key ID is required")
	// ErrUnknownKeyID is returned when a key ID is not present in the profile
	// file.
	ErrUnknownKeyID = errors.New("handyid: unknown key ID")
	// ErrInvalidProfile is returned for malformed or inconsistent profile
	// files or profile/format mismatches.
	ErrInvalidProfile = errors.New("handyid: invalid profile")
	// ErrReadabilityViolation is returned when an ID violates the configured
	// Readability Optimization rules.
	ErrReadabilityViolation = errors.New("handyid: readability constraint violated")
	// ErrInvalidReadability is returned for invalid readability options.
	ErrInvalidReadability = errors.New("handyid: invalid readability options")
	// ErrReadabilityCapacity is returned when readability rules leave zero
	// valid strings for a configured length segment.
	ErrReadabilityCapacity = errors.New("handyid: readability rules leave zero capacity in a length segment")
	// ErrInvalidIDSignaturePlacement is returned when the configured signature
	// placement is unsupported or used without the checksum feature.
	ErrInvalidIDSignaturePlacement = errors.New("handyid: invalid signature placement")
	// ErrSignatureNotEnabled is returned when a signed-ID method is called on
	// a Generator whose Options did not enable the signature feature.
	ErrSignatureNotEnabled = errors.New("handyid: signature feature is not enabled")
	// ErrIDSignatureKeyRequired is returned by unsigned EncodeSlot/DecodeSlot
	// methods when the signature feature is enabled and a signing/verifying
	// key is required via SignSlot/VerifySignedID instead.
	ErrIDSignatureKeyRequired = errors.New("handyid: signature key required; use SignSlot/VerifySignedID")
	// ErrStructuredSeedOptionsConflict is returned when a Structured Seed is
	// supplied together with explicit non-zero Options that do not match the
	// configuration stored in that seed. Decoding never silently overrides the
	// seed's own configuration.
	ErrStructuredSeedOptionsConflict = errors.New("handyid: explicit options conflict with structured seed configuration")
	// ErrInvalidEnhancedProfile is returned for contradictory Enhanced profile
	// settings (for example Enhanced with checksum disabled or consecutive
	// identical characters allowed).
	ErrInvalidEnhancedProfile = errors.New("handyid: invalid enhanced profile settings")
	// ErrInvalidMasterSeed is returned when user-supplied master seed material
	// is not exactly 128 bits (16 bytes, or 32 lowercase hex characters).
	ErrInvalidMasterSeed = errors.New("handyid: master seed must be exactly 128 bits")
	// ErrCryptographicSeedRequired is returned when Cryptographic mode is
	// requested without a high-entropy Structured Seed (128-bit Master Seed),
	// or with a seed migrated from legacy seed material.
	ErrCryptographicSeedRequired = errors.New("handyid: cryptographic mode requires a high-entropy structured seed")
	// ErrCryptographicDomain is returned when the enclosing binary FF1 domain
	// is smaller than the required minimum (2^n < 1,000,000).
	ErrCryptographicDomain = errors.New("handyid: cryptographic mode domain is too small")
	// ErrUnsupportedCryptographicSuite is returned for an unknown or
	// unsupported cryptographic suite identifier in a Structured Seed.
	ErrUnsupportedCryptographicSuite = errors.New("handyid: unsupported cryptographic suite")
)

// featureOptionsEnabled reports whether any optional feature is explicitly
// enabled. When false, all existing format v1 paths run unchanged.
func featureOptionsEnabled(options Options) bool {
	if options.Enhanced || options.Cryptographic {
		return true
	}
	checksum := options.Checksum != nil && options.Checksum.Enabled
	readability := options.Readability != nil && options.Readability.Enabled
	signature := options.Signature != nil && options.Signature.Enabled
	return checksum || readability || signature
}

func resolveSignatureOptions(options Options) (SignatureOptions, error) {
	if options.Signature == nil || !options.Signature.Enabled {
		return SignatureOptions{}, nil
	}
	resolved := *options.Signature
	if resolved.Length == 0 {
		resolved.Length = DefaultIDSignatureLength
	}
	if resolved.Length < 1 || resolved.Length > MaxIDSignatureLength {
		return SignatureOptions{}, fmt.Errorf("%w: length must be in 1..%d (got %d)",
			ErrInvalidIDSignatureLength, MaxIDSignatureLength, resolved.Length)
	}
	if resolved.Placement == "" {
		resolved.Placement = SignaturePlacementAfterChecksum
	}
	if resolved.Placement != SignaturePlacementAfterChecksum && resolved.Placement != SignaturePlacementBeforeChecksum {
		return SignatureOptions{}, fmt.Errorf("%w: %q", ErrInvalidIDSignaturePlacement, resolved.Placement)
	}
	checksumEnabled := options.Checksum != nil && options.Checksum.Enabled
	if resolved.Placement == SignaturePlacementBeforeChecksum && !checksumEnabled {
		return SignatureOptions{}, fmt.Errorf("%w: before_checksum requires the checksum feature", ErrInvalidIDSignaturePlacement)
	}
	return resolved, nil
}

// applyEnhancedOptions expands the fixed Enhanced profile into its canonical
// feature settings and rejects contradictory settings explicitly.
func applyEnhancedOptions(options Options) (Options, error) {
	if !options.Enhanced {
		return options, nil
	}
	minAllowed := 2
	if options.MinLength == 0 {
		options.MinLength = 4
	}
	if options.MaxLength == 0 {
		options.MaxLength = 16
	}
	if options.MinLength < minAllowed || options.MaxLength > 16 || options.MinLength > options.MaxLength {
		return Options{}, fmt.Errorf(
			"%w: enhanced total lengths must satisfy %d <= min <= max <= 16 (got %d..%d)",
			ErrInvalidLength, minAllowed, options.MinLength, options.MaxLength)
	}
	if options.Checksum == nil {
		options.Checksum = &ChecksumOptions{Enabled: true, Version: ChecksumVersion1}
	} else {
		if !options.Checksum.Enabled {
			return Options{}, fmt.Errorf("%w: enhanced profile requires the checksum feature", ErrInvalidEnhancedProfile)
		}
		version := options.Checksum.Version
		if version == 0 {
			version = ChecksumVersion1
		}
		if version != ChecksumVersion1 {
			return Options{}, fmt.Errorf("%w: enhanced profile supports checksum version %d only",
				ErrUnsupportedChecksumVersion, version)
		}
		options.Checksum = &ChecksumOptions{Enabled: true, Version: version}
	}
	if options.Readability == nil {
		options.Readability = &ReadabilityOptions{
			Enabled:               true,
			MaxConsecutiveSame:    1,
			CheckChecksumBoundary: true,
		}
	} else {
		if !options.Readability.Enabled {
			return Options{}, fmt.Errorf("%w: enhanced profile requires Readability Optimization", ErrInvalidEnhancedProfile)
		}
		ro := options.Readability.clone()
		if ro.MaxConsecutiveSame == 0 {
			ro.MaxConsecutiveSame = 1
		}
		if ro.MaxConsecutiveSame != 1 {
			return Options{}, fmt.Errorf(
				"%w: enhanced profile requires max_consecutive_same=1 (got %d)",
				ErrInvalidEnhancedProfile, ro.MaxConsecutiveSame)
		}
		ro.CheckChecksumBoundary = true
		options.Readability = &ro
	}
	return options, nil
}

// featureConfig holds validated optional-feature state attached to a
// Generator. It is immutable after construction.
type featureConfig struct {
	checksumEnabled  bool
	checksumVersion  int
	checksum         *checksumContext
	readability      *readabilityPlan
	cryptographic    bool
	checksumWidth    int
	minDataWidth     int
	maxDataWidth     int
	signatureEnabled bool
	signatureOptions SignatureOptions
}

// validateFeatureAlphabetChars validates an alphabet for feature-enabled
// encodings. The base size rules (for example alphabet size 20 when checksum
// is enabled) are validated separately.
func validateFeatureAlphabetChars(alphabet string) error {
	if len(alphabet) < 2 {
		return fmt.Errorf("%w: alphabet must contain at least 2 characters", ErrInvalidAlphabet)
	}
	var seen [256]bool
	for i := 0; i < len(alphabet); i++ {
		ch := alphabet[i]
		if ch < 0x21 || ch > 0x7e {
			return fmt.Errorf("%w: character %q is not printable ASCII without spaces", ErrInvalidAlphabet, ch)
		}
		if seen[ch] {
			return fmt.Errorf("%w: duplicate character %q", ErrInvalidAlphabet, ch)
		}
		seen[ch] = true
	}
	return nil
}

// validateFeatureDataSpace checks that the data-width range fits the original
// int64 Feistel arithmetic and slot capacity, using the same mathematical
// constraints as format v1.
func validateFeatureDataSpace(base int64, minData, maxData int) error {
	if base < 2 || minData < 1 || maxData < minData || maxData > maxAllowedLength {
		return fmt.Errorf("%w: invalid feature data width range %d..%d for base %d",
			ErrInvalidLength, minData, maxData, base)
	}
	return nil
}

// validateOptionsForConfig validates Options without constructing a
// generator or requiring secret seed material. It is used for canonical
// Structured Seed validation.
func validateOptionsForConfig(options Options) error {
	if featureOptionsEnabled(options) {
		_, _, _, _, err := buildFeatureConfig(options)
		return err
	}
	minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
	if err != nil {
		return err
	}
	_, _, _, err = validateAlphabet(options.Alphabet, minLength, maxLength)
	return err
}

// buildFeatureConfig validates Options with at least one optional feature
// enabled and computes the effective data width range and capacity.
func buildFeatureConfig(options Options) (*featureConfig, int, int, *big.Int, error) {
	resolvedOptions, err := applyEnhancedOptions(options)
	if err != nil {
		return nil, 0, 0, nil, err
	}
	options = resolvedOptions
	minLength := options.MinLength
	maxLength := options.MaxLength
	if minLength == 0 {
		minLength = MinLength
	}
	if maxLength == 0 {
		maxLength = MaxLength
	}
	if minLength < minAllowedLength || maxLength > maxAllowedLength || minLength > maxLength {
		return nil, 0, 0, nil, fmt.Errorf(
			"%w: lengths must satisfy %d <= min <= max <= %d (got %d..%d)",
			ErrInvalidLength, minAllowedLength, maxAllowedLength, minLength, maxLength)
	}
	alphabet := options.Alphabet
	if alphabet == "" {
		alphabet = BaseAlphabet
	}
	if err := validateFeatureAlphabetChars(alphabet); err != nil {
		return nil, 0, 0, nil, err
	}
	base := int64(len(alphabet))
	checksumEnabled := options.Checksum != nil && options.Checksum.Enabled
	readabilityEnabled := options.Readability != nil && options.Readability.Enabled
	cryptographicEnabled := options.Cryptographic
	signatureOptions, err := resolveSignatureOptions(options)
	if err != nil {
		return nil, 0, 0, nil, err
	}
	signatureEnabled := signatureOptions.Enabled
	if !checksumEnabled && !readabilityEnabled && !cryptographicEnabled && !signatureEnabled {
		return nil, 0, 0, nil, errors.New("handyid: internal feature config requires an enabled feature")
	}

	config := &featureConfig{
		checksumEnabled:  checksumEnabled,
		cryptographic:    cryptographicEnabled,
		signatureEnabled: signatureEnabled,
		signatureOptions: signatureOptions,
	}
	var minData, maxData int
	if checksumEnabled {
		if minLength < 2 {
			return nil, 0, 0, nil, fmt.Errorf(
				"%w: checksum-enabled IDs need min length >= 2 (one data + one checksum; got %d)",
				ErrInvalidLength, minLength)
		}
		version := options.Checksum.Version
		if version == 0 {
			version = ChecksumVersion1
		}
		checksumCtx, err := newChecksumContext(alphabet, version)
		if err != nil {
			return nil, 0, 0, nil, err
		}
		config.checksum = checksumCtx
		config.checksumVersion = version
		config.checksumWidth = ChecksumWidth
		minData = minLength - 1
		maxData = maxLength - 1
	} else {
		minData = minLength
		maxData = maxLength
	}
	config.minDataWidth = minData
	config.maxDataWidth = maxData
	if err := validateFeatureDataSpace(base, minData, maxData); err != nil {
		return nil, 0, 0, nil, err
	}

	var total *big.Int
	if readabilityEnabled {
		var table *[20][20]byte
		if config.checksum != nil {
			table = config.checksum.table
		}
		plan, err := newReadabilityPlan(*options.Readability, alphabet, table, minData, maxData)
		if err != nil {
			return nil, 0, 0, nil, err
		}
		config.readability = plan
		total = new(big.Int).Set(plan.total)
		for width := minData; width <= maxData; width++ {
			count := plan.widthCounts[width]
			if count == nil || count.Sign() <= 0 {
				return nil, 0, 0, nil, fmt.Errorf("%w: readability capacity for data width %d is zero",
					ErrInvalidLength, width)
			}
		}
	} else {
		total = new(big.Int)
		bigBase := big.NewInt(base)
		capacity := new(big.Int).Exp(bigBase, big.NewInt(int64(minData)), nil)
		for width := minData; width <= maxData; width++ {
			total.Add(total, capacity)
			if width < maxData {
				capacity.Mul(capacity, bigBase)
			}
		}
	}
	if total == nil || total.Sign() <= 0 {
		return nil, 0, 0, nil, fmt.Errorf("%w: computed capacity is not positive", ErrCapacityOverflow)
	}
	if total.BitLen() > 127 {
		return nil, 0, 0, nil, fmt.Errorf("%w: computed capacity %s", ErrCapacityOverflow, total)
	}
	if cryptographicEnabled {
		bits := new(big.Int).Sub(total, big.NewInt(1)).BitLen()
		domain := new(big.Int).Lsh(big.NewInt(1), uint(bits))
		if bits < 2 || domain.Cmp(big.NewInt(CryptographicMinDomain)) < 0 {
			return nil, 0, 0, nil, fmt.Errorf(
				"%w: %s legal IDs needs binary FF1 domain 2^%d = %s, below minimum %d",
				ErrCryptographicDomain, total.String(), bits, domain.String(), CryptographicMinDomain)
		}
	}
	return config, minLength, maxLength, total, nil
}

// deriveFeatureCoeffs matches format v1's seed-to-coefficient derivation.
func deriveFeatureCoeffs(seed string) [feistelRounds]roundCoeffs {
	var coeffs [feistelRounds]roundCoeffs
	for round := 0; round < feistelRounds; round++ {
		digest := sha256.Sum256([]byte(seed + ":" + strconv.Itoa(round)))
		coeffs[round] = roundCoeffs{
			k2:   int64(binary.BigEndian.Uint32(digest[0:4]))%coefficientModulus + 1,
			k1:   int64(binary.BigEndian.Uint32(digest[4:8]))%coefficientModulus + 1,
			k0:   int64(binary.BigEndian.Uint32(digest[8:12])) % coefficientModulus,
			salt: int64(binary.BigEndian.Uint32(digest[12:16]))%coefficientModulus + 1,
		}
	}
	return coeffs
}

// newFeatureGenerator builds a Generator with optional features enabled. When
// Cryptographic mode is enabled, cryptoMasterSeed must be the Structured
// Seed's 128-bit Master Seed and cryptoConfigDigest its canonical
// configuration SHA-256 digest.
func newFeatureGenerator(seed string, options Options, cryptoMasterSeed, cryptoConfigDigest []byte) (*Generator, error) {
	if err := ValidateSeed(seed); err != nil {
		return nil, err
	}
	resolvedOptions, err := applyEnhancedOptions(options)
	if err != nil {
		return nil, err
	}
	options = resolvedOptions
	config, minLength, maxLength, totalBig, err := buildFeatureConfig(options)
	if err != nil {
		return nil, err
	}
	var total int64
	if totalBig.IsInt64() {
		total = totalBig.Int64()
	}
	baseAlphabet := options.Alphabet
	if baseAlphabet == "" {
		baseAlphabet = BaseAlphabet
	}
	format := Format{
		Version:            FormatVersion,
		Alphabet:           baseAlphabet,
		MinLength:          minLength,
		MaxLength:          maxLength,
		Rounds:             feistelRounds,
		CoefficientModulus: coefficientModulus,
		TotalSlots:         total,
		TotalSlotsText:     totalBig.String(),
		Enhanced:           options.Enhanced,
	}
	if config.checksumEnabled {
		format.ChecksumEnabled = true
		format.ChecksumVersion = config.checksumVersion
		format.ChecksumWidth = config.checksumWidth
	}
	if config.readability != nil {
		format.ReadabilityEnabled = true
		format.MaxConsecutiveSame = config.readability.maxConsecutive
		format.MaxTotalOccurrencesPerCharacter = config.readability.maxOccurrences
		format.ForbiddenPatternsCount = len(config.readability.options.ForbiddenPatterns)
		format.CheckChecksumBoundary = config.readability.checkBoundary
	}
	if config.signatureEnabled {
		format.SignatureEnabled = true
		format.SignatureAlgorithm = IDSignatureAlgorithm
		format.SignatureLength = config.signatureOptions.Length
		format.SignaturePlacement = config.signatureOptions.Placement
	}
	generator := &Generator{
		seed:         seed,
		baseAlphabet: baseAlphabet,
		alphabet:     shuffleAlphabet(baseAlphabet, seed),
		base:         int64(len(baseAlphabet)),
		minLength:    minLength,
		maxLength:    maxLength,
		coeffs:       deriveFeatureCoeffs(seed),
		total:        total,
		format:       format,
		features:     config,
		featureTotal: totalBig,
	}
	if config.cryptographic {
		if len(cryptoMasterSeed) != StructuredSeedRandomBytes {
			return nil, fmt.Errorf("%w: use a Structured Seed with a 128-bit Master Seed", ErrCryptographicSeedRequired)
		}
		crypto, err := newCryptographicCipher(cryptoMasterSeed, cryptoConfigDigest)
		if err != nil {
			return nil, err
		}
		bits := new(big.Int).Sub(totalBig, big.NewInt(1)).BitLen()
		generator.crypto = crypto
		generator.cryptoBits = bits
		format.Cryptographic = true
		format.CryptographicSuite = CryptographicSuite
		format.CryptographicAlgorithm = CryptographicAlgorithm
		format.CryptographicRounds = CryptographicRounds
		format.CryptographicDomainBits = bits
		generator.format = format
	}
	return generator, nil
}

func (g *Generator) attachChecksum(data string) string {
	if g.features == nil || !g.features.checksumEnabled {
		return data
	}
	check := g.features.checksum.checkSymbol([]byte(data))
	return data + string(check)
}

func (g *Generator) featureValidCode(code string) bool {
	cfg := g.features
	if len(code) < g.minLength || len(code) > g.maxLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(g.baseAlphabet, code[i]) < 0 {
			return false
		}
	}
	var data string
	var checksumByte byte
	if cfg.checksumEnabled {
		if !cfg.checksum.verify([]byte(code)) {
			return false
		}
		data = code[:len(code)-1]
		checksumByte = code[len(code)-1]
	} else {
		data = code
	}
	if cfg.readability != nil {
		if err := cfg.readability.check([]byte(data), checksumByte); err != nil {
			return false
		}
	}
	return true
}

// ChecksumValidation describes the result of [ValidateChecksum].
type ChecksumValidation struct {
	Valid           bool
	Code            string
	Data            string
	Checksum        string
	ChecksumOK      bool
	Length          int
	DataLength      int
	ChecksumVersion int
}

// ValidateChecksum checks the checksum-enabled encoding layout without
// requiring a seed. It validates total length, alphabet membership, and the
// checksum symbol only; it does not require or inspect a seed and does not
// apply readability rules (use a Generator/Validator with the same Options to
// verify readability-constrained IDs end to end).
func ValidateChecksum(code string, options Options) (ChecksumValidation, error) {
	result := ChecksumValidation{Code: code, Length: len(code)}
	if options.Checksum == nil || !options.Checksum.Enabled {
		return result, ErrChecksumNotEnabled
	}
	config, minLength, maxLength, _, err := buildFeatureConfig(options)
	if err != nil {
		return result, err
	}
	result.ChecksumVersion = config.checksumVersion
	alphabet := options.Alphabet
	if alphabet == "" {
		alphabet = BaseAlphabet
	}
	if len(code) < minLength || len(code) > maxLength {
		return result, newCodeError(CodeErrorKindLength, fmt.Errorf("%w: length %d is outside the allowed range %d..%d",
			ErrInvalidLength, len(code), minLength, maxLength), alphabet, minLength, maxLength)
	}
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(alphabet, code[i]) < 0 {
			return result, newCharacterCodeError(fmt.Errorf("%w: character %q at position %d is not in the allowed alphabet %s",
				ErrInvalidCharacter, code[i], i+1, alphabet), code, alphabet, i+1, code[i], minLength, maxLength)
		}
	}
	result.Data = code[:len(code)-1]
	result.Checksum = code[len(code)-1:]
	result.DataLength = len(result.Data)
	result.ChecksumOK = config.checksum.verify([]byte(code))
	if !result.ChecksumOK {
		return result, newChecksumCodeError(ErrChecksumMismatch, alphabet, minLength, maxLength, config.checksumVersion)
	}
	result.Valid = true
	return result, nil
}

// featureSettingsJSON is the JSON document accepted by optional-feature
// bindings and CLI helpers. Unknown fields are ignored for forward
// compatibility.
type featureSettingsJSON struct {
	Enhanced      bool                `json:"enhanced,omitempty"`
	Cryptographic bool                `json:"cryptographic,omitempty"`
	Checksum      *ChecksumOptions    `json:"checksum,omitempty"`
	Readability   *ReadabilityOptions `json:"readability,omitempty"`
	Signature     *SignatureOptions   `json:"signature,omitempty"`
}

// ParseFeatureSettingsJSON parses an optional-feature settings JSON document
// of the form {"checksum":{...},"readability":{...}}. Unknown fields are
// ignored for forward compatibility; empty input selects no features.
func ParseFeatureSettingsJSON(settingsJSON string) (Options, error) {
	return parseFeatureSettingsJSON(settingsJSON)
}

// parseFeatureSettingsJSON parses optional feature settings JSON. Empty input
// selects no features.
func parseFeatureSettingsJSON(settingsJSON string) (Options, error) {
	if strings.TrimSpace(settingsJSON) == "" {
		return Options{}, nil
	}
	var settings featureSettingsJSON
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
		return Options{}, fmt.Errorf("%w: %s", ErrInvalidReadability, err.Error())
	}
	options := Options{Enhanced: settings.Enhanced, Cryptographic: settings.Cryptographic, Checksum: settings.Checksum, Readability: settings.Readability, Signature: settings.Signature}
	if options.Readability != nil {
		cloned := options.Readability.clone()
		options.Readability = &cloned
	}
	if options.Signature != nil {
		cloned := *options.Signature
		options.Signature = &cloned
	}
	return options, nil
}

// FormatValidation describes seedless validation of a code under Options.
type FormatValidation struct {
	Valid           bool
	Code            string
	Data            string
	Checksum        string
	ChecksumOK      bool
	ReadabilityOK   bool
	Length          int
	DataLength      int
	ChecksumVersion int
}

// ValidateCode validates a code's length, alphabet, and any enabled optional
// feature checks (checksum and readability) without requiring or using a
// seed. Feature-disabled Options validate the original format v1 length and
// alphabet only.
//
// Validation checks run in this order and stop at the first failure: length,
// character, checksum (when enabled), readability (when enabled). Failures
// return a *CodeError whose Kind identifies the failing stage; readability and
// character errors also report the 1-based byte Position, offending Character
// byte, and decoded CharacterRune when the input is valid UTF-8.
func ValidateCode(code string, options Options) (FormatValidation, error) {
	result := FormatValidation{Code: code, Length: len(code), ReadabilityOK: true}
	if !featureOptionsEnabled(options) {
		minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
		if err != nil {
			return result, err
		}
		alphabet, _, _, err := validateAlphabet(options.Alphabet, minLength, maxLength)
		if err != nil {
			return result, err
		}
		if len(code) < minLength || len(code) > maxLength {
			cause := fmt.Errorf("%w: length %d is outside the allowed range %d..%d",
				ErrInvalidLength, len(code), minLength, maxLength)
			return result, newCodeError(CodeErrorKindLength, cause, alphabet, minLength, maxLength)
		}
		for i := 0; i < len(code); i++ {
			if strings.IndexByte(alphabet, code[i]) < 0 {
				cause := fmt.Errorf("%w: character %q at position %d is not in the allowed alphabet %s",
					ErrInvalidCharacter, code[i], i+1, alphabet)
				return result, newCharacterCodeError(cause, code, alphabet, i+1, code[i], minLength, maxLength)
			}
		}
		result.Valid = true
		return result, nil
	}
	config, minLength, maxLength, _, err := buildFeatureConfig(options)
	if err != nil {
		return result, err
	}
	alphabet := options.Alphabet
	if alphabet == "" {
		alphabet = BaseAlphabet
	}
	if len(code) < minLength || len(code) > maxLength {
		cause := fmt.Errorf("%w: length %d is outside the allowed range %d..%d",
			ErrInvalidLength, len(code), minLength, maxLength)
		return result, newCodeError(CodeErrorKindLength, cause, alphabet, minLength, maxLength)
	}
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(alphabet, code[i]) < 0 {
			cause := fmt.Errorf("%w: character %q at position %d is not in the allowed alphabet %s",
				ErrInvalidCharacter, code[i], i+1, alphabet)
			return result, newCharacterCodeError(cause, code, alphabet, i+1, code[i], minLength, maxLength)
		}
	}
	if config.checksumEnabled {
		result.ChecksumVersion = config.checksumVersion
		result.Data = code[:len(code)-1]
		result.Checksum = code[len(code)-1:]
		result.DataLength = len(result.Data)
		result.ChecksumOK = config.checksum.verify([]byte(code))
		if !result.ChecksumOK {
			return result, newChecksumCodeError(fmt.Errorf("%w", ErrChecksumMismatch), alphabet, minLength, maxLength, config.checksumVersion)
		}
	} else {
		result.Data = code
		result.DataLength = len(code)
	}
	if config.readability != nil {
		var checksumByte byte
		if config.checksumEnabled {
			checksumByte = code[len(code)-1]
		}
		if err := config.readability.check([]byte(result.Data), checksumByte); err != nil {
			result.ReadabilityOK = false
			return result, newReadabilityCodeError(err, code, alphabet, minLength, maxLength)
		}
	}
	result.Valid = true
	return result, nil
}
