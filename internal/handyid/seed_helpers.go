package handyid

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrSignatureNotPresent is returned when a signature is required but the
	// Structured Seed is unsigned.
	ErrSignatureNotPresent = errors.New("handyid: structured seed is not signed")
	// ErrSignatureKeyIDMismatch is returned when a signed Structured Seed's
	// bound Key ID does not match any supplied expected Key ID (any-of match;
	// see [ParseVerifiedStructuredSeed]).
	ErrSignatureKeyIDMismatch = errors.New("handyid: structured seed signature key ID mismatch")
	// ErrEmptySignatureKeyID is returned by
	// GenerateSignedStructuredSeedWithKey when the caller supplies an empty
	// Key ID. [StructuredSeed.SignEd25519] still accepts an empty Key ID for
	// backward compatibility.
	ErrEmptySignatureKeyID = errors.New("handyid: signature key ID is required")
)

// OptionsConflictError describes a mismatch between a Structured Seed's stored
// canonical configuration and caller-supplied Options. It wraps
// [ErrStructuredSeedOptionsConflict] so errors.Is matches that sentinel, and
// exposes the seed profile, the canonical options profile, and deterministic
// human-readable differences for diagnostics.
type OptionsConflictError struct {
	SeedProfile    string
	OptionsProfile string
	Differences    []string
}

// Error returns a detailed diagnostic message including the seed profile, the
// options profile, and all differences.
func (e OptionsConflictError) Error() string {
	if len(e.Differences) == 0 {
		return fmt.Sprintf("%s: seed profile %q, options profile %q",
			ErrStructuredSeedOptionsConflict, e.SeedProfile, e.OptionsProfile)
	}
	return fmt.Sprintf("%s: seed profile %q, options profile %q, differences: %s",
		ErrStructuredSeedOptionsConflict, e.SeedProfile, e.OptionsProfile,
		strings.Join(e.Differences, "; "))
}

// Unwrap returns [ErrStructuredSeedOptionsConflict] so errors.Is matches it.
func (e OptionsConflictError) Unwrap() error {
	return ErrStructuredSeedOptionsConflict
}

// OK reports whether the signature was verified under the supplied trusted
// public key. Only State == SignatureStateValid with Verified true is OK.
func (v SignatureVerification) OK() bool {
	return v.State == SignatureStateValid && v.Verified
}

// RequireValid converts a verification result into a strict error:
//   - OK results return nil.
//   - Unsigned seeds return an error wrapping ErrSignatureNotPresent.
//   - Signed but unverified, invalid, malformed, or unsupported results return
//     an error wrapping ErrSignatureVerificationFailed.
//
// The returned error includes the verification state (and reason, when
// present) for diagnostics.
func (v SignatureVerification) RequireValid() error {
	if v.OK() {
		return nil
	}
	if v.State == "" || v.State == SignatureStateUnsigned {
		if v.Reason != "" {
			return fmt.Errorf("%w: state=%s: %s", ErrSignatureNotPresent, v.State, v.Reason)
		}
		return fmt.Errorf("%w: state=%s", ErrSignatureNotPresent, v.State)
	}
	if v.Reason != "" {
		return fmt.Errorf("%w: state=%s: %s", ErrSignatureVerificationFailed, v.State, v.Reason)
	}
	return fmt.Errorf("%w: state=%s", ErrSignatureVerificationFailed, v.State)
}

// SignEd25519WithKeyPair returns a signed copy of this Structured Seed and the
// public-key fingerprint used as the signature Key ID. The Key ID is derived
// automatically from privateKey's public key via [Ed25519KeyFingerprint].
//
// The original seed is not modified. SignEd25519 remains available for callers
// that need an explicit Key ID; a non-empty Key ID is recommended because it
// helps key lookup during verification (it is never proof of trust).
func (s *StructuredSeed) SignEd25519WithKeyPair(privateKey ed25519.PrivateKey) (*StructuredSeed, string, error) {
	if err := validateEd25519PrivateKey(privateKey); err != nil {
		return nil, "", err
	}
	publicKey, ok := privateKey.Public().(ed25519.PublicKey)
	if !ok {
		return nil, "", ErrInvalidPublicKey
	}
	keyID, err := Ed25519KeyFingerprint(publicKey)
	if err != nil {
		return nil, "", err
	}
	signed, err := s.SignEd25519(privateKey, keyID)
	if err != nil {
		return nil, "", err
	}
	return signed, keyID, nil
}

// GenerateSignedStructuredSeed generates a new Structured Seed for options, a
// fresh Ed25519 key pair, and signs the seed with that key pair using the
// public-key fingerprint as the signature Key ID.
//
// The returned private key is caller-owned secret material and is never stored
// in the Structured Seed. Callers are responsible for zeroing the returned
// private key slice (for example by clearing each byte) once it is no longer
// needed. Use [GenerateSignedStructuredSeedString] when the private key does
// not need to leave the function; it clears its temporary private key before
// returning.
func GenerateSignedStructuredSeed(options Options) (*StructuredSeed, ed25519.PrivateKey, ed25519.PublicKey, string, error) {
	seed, err := GenerateStructuredSeed(options)
	if err != nil {
		return nil, nil, nil, "", err
	}
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		return nil, nil, nil, "", err
	}
	signed, keyID, err := seed.SignEd25519WithKeyPair(privateKey)
	if err != nil {
		return nil, nil, nil, "", err
	}
	return signed, privateKey, publicKey, keyID, nil
}

// GenerateSignedStructuredSeedString generates a new Structured Seed for
// options and a fresh Ed25519 key pair, signs the seed with the key pair using
// the public-key fingerprint as the signature Key ID, and returns the
// serialized Structured Seed string, the encoded public key (see
// [EncodeEd25519PublicKey]), and the Key ID.
//
// The temporary private key is zeroed before this function returns. Callers
// that need the private key itself should use [GenerateSignedStructuredSeed]
// and clear it after use.
func GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error) {
	seed, privateKey, publicKey, keyID, err := GenerateSignedStructuredSeed(options)
	if err != nil {
		return "", "", "", err
	}
	defer func() {
		for i := range privateKey {
			privateKey[i] = 0
		}
	}()
	encodedPublicKey, err = EncodeEd25519PublicKey(publicKey)
	if err != nil {
		return "", "", "", err
	}
	return seed.String(), encodedPublicKey, keyID, nil
}

// GenerateSignedStructuredSeedWithKey generates a new Structured Seed for
// options and signs it with the caller-supplied Ed25519 private key and Key ID.
//
// keyID must be non-empty; an empty Key ID returns an error wrapping
// [ErrEmptySignatureKeyID]. Prefer a stable lookup label, for example
// Ed25519KeyFingerprint of the corresponding public key. [StructuredSeed.SignEd25519]
// and [StructuredSeed.SignEd25519WithKeyPair] remain available for callers
// that need the lower-level signing API.
func GenerateSignedStructuredSeedWithKey(options Options, privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error) {
	if keyID == "" {
		return nil, fmt.Errorf("%w: pass a non-empty key ID, or use SignEd25519WithKeyPair to derive the fingerprint", ErrEmptySignatureKeyID)
	}
	seed, err := GenerateStructuredSeed(options)
	if err != nil {
		return nil, err
	}
	return seed.SignEd25519(privateKey, keyID)
}

// ParseVerifiedStructuredSeed parses value and strictly verifies its Ed25519
// signature under publicKey.
//
// A nil error means the seed parsed, its signature is valid under publicKey,
// and, when one or more expectedKeyID values are supplied, the signature's
// bound Key ID equals at least one of them (any-of matching, which supports key
// rotation). Supplying no expectedKeyID disables the Key ID comparison.
// Supplying a single empty string ("") is explicit and matches only a
// signature whose bound Key ID is empty; it does not disable the check.
//
// A non-nil error preserves the underlying sentinels:
//   - malformed seeds or signatures return the parse/verification error;
//   - unsigned seeds return an error wrapping [ErrSignatureNotPresent];
//   - a missing trusted public key returns an error wrapping
//     [ErrTrustedPublicKeyRequired];
//   - a malformed public key returns an error wrapping [ErrInvalidPublicKey];
//   - wrong keys or invalid signatures return an error wrapping
//     [ErrSignatureVerificationFailed] and include the verification state and
//     reason;
//   - a Key ID mismatch returns an error wrapping [ErrSignatureKeyIDMismatch]
//     and includes the signed Key ID and all expected Key IDs.
func ParseVerifiedStructuredSeed(value string, publicKey ed25519.PublicKey, expectedKeyID ...string) (*StructuredSeed, error) {
	seed, err := ParseStructuredSeed(value)
	if err != nil {
		return nil, err
	}
	verification, verifyErr := seed.VerifySignature(publicKey)
	if !verification.OK() {
		if verifyErr != nil && !errors.Is(verifyErr, ErrSignatureVerificationFailed) {
			return nil, verificationErrorWithDetail(verifyErr, verification)
		}
		return nil, verification.RequireValid()
	}
	if len(expectedKeyID) > 0 {
		matched := false
		for _, expected := range expectedKeyID {
			if verification.KeyID == expected {
				matched = true
				break
			}
		}
		if !matched {
			wants := make([]string, len(expectedKeyID))
			for i, expected := range expectedKeyID {
				wants[i] = fmt.Sprintf("%q", expected)
			}
			return nil, fmt.Errorf("%w: got %q want one of [%s]",
				ErrSignatureKeyIDMismatch, verification.KeyID, strings.Join(wants, ", "))
		}
	}
	return seed, nil
}

// verificationErrorWithDetail wraps err with the verification state and reason
// while preserving errors.Is behavior for err's sentinel chain.
func verificationErrorWithDetail(err error, verification SignatureVerification) error {
	if verification.Reason != "" {
		return fmt.Errorf("%w: state=%s: %s", err, verification.State, verification.Reason)
	}
	return fmt.Errorf("%w: state=%s", err, verification.State)
}

// MatchesOptions reports whether options resolve to exactly the canonical
// configuration stored in this Structured Seed. Migrated legacy seed material
// is ignored for comparison, matching the option-conflict rules of
// [NewWithOptions]. Note that BasicOptions() is the zero Options value and
// therefore matches only basic-profile seeds, not seeds with enabled features.
func (s *StructuredSeed) MatchesOptions(options Options) bool {
	if s == nil {
		return false
	}
	match, err := structuredSeedOptionsMatch(s, options)
	return err == nil && match
}

// ValidateOptions returns nil when options match this Structured Seed's
// canonical configuration. A mismatch returns a *OptionsConflictError wrapping
// [ErrStructuredSeedOptionsConflict] with the seed profile, the options
// profile, and deterministic differences. Invalid options are returned as
// their underlying validation error.
func (s *StructuredSeed) ValidateOptions(options Options) error {
	if s == nil {
		return ErrInvalidStructuredSeed
	}
	canonical, err := CanonicalStructuredConfig(options)
	if err != nil {
		return err
	}
	differences := diffStructuredConfigs(s.config, canonical)
	if len(differences) == 0 {
		return nil
	}
	return &OptionsConflictError{
		SeedProfile:    s.config.Profile,
		OptionsProfile: canonical.Profile,
		Differences:    differences,
	}
}

// DiffOptions returns deterministic, human-readable differences between this
// Structured Seed's canonical configuration and the canonical configuration
// resolved from options. An empty slice means the options match, consistent
// with [StructuredSeed.MatchesOptions] and [StructuredSeed.ValidateOptions].
// Migrated legacy seed material is ignored, matching the option-conflict rules
// of [NewWithOptions].
//
// Differences cover the alphabet (default versus custom value), MinLength and
// MaxLength bounds, profile (including Enhanced), checksum, readability and its
// parameters, cryptographic mode, producer signature layout, and candidate
// correction. If options are invalid, the result contains a single entry
// describing the validation error; ValidateOptions returns that error directly.
func (s *StructuredSeed) DiffOptions(options Options) []string {
	if s == nil {
		return []string{"seed: nil structured seed"}
	}
	canonical, err := CanonicalStructuredConfig(options)
	if err != nil {
		return []string{"options: " + err.Error()}
	}
	return diffStructuredConfigs(s.config, canonical)
}

func diffStructuredConfigs(seed, options StructuredSeedConfig) []string {
	var diffs []string
	if seed.Alphabet != options.Alphabet {
		diffs = append(diffs, fmt.Sprintf("alphabet: seed %s, options %s",
			describeAlphabet(seed.Alphabet), describeAlphabet(options.Alphabet)))
	}
	if seed.MinLength != options.MinLength {
		diffs = append(diffs, fmt.Sprintf("min_length: seed %d, options %d",
			seed.MinLength, options.MinLength))
	}
	if seed.MaxLength != options.MaxLength {
		diffs = append(diffs, fmt.Sprintf("max_length: seed %d, options %d",
			seed.MaxLength, options.MaxLength))
	}
	if seed.Profile != options.Profile {
		diffs = append(diffs, fmt.Sprintf("profile: seed %q, options %q",
			seed.Profile, options.Profile))
	}
	seedEnhanced := seed.Profile == ProfileEnhanced
	optionsEnhanced := options.Profile == ProfileEnhanced
	if seedEnhanced != optionsEnhanced {
		diffs = append(diffs, fmt.Sprintf("enhanced: seed %t, options %t",
			seedEnhanced, optionsEnhanced))
	}
	if seed.Features.Checksum.Enabled != options.Features.Checksum.Enabled {
		diffs = append(diffs, fmt.Sprintf("checksum.enabled: seed %t, options %t",
			seed.Features.Checksum.Enabled, options.Features.Checksum.Enabled))
	} else if seed.Features.Checksum.Enabled &&
		seed.Features.Checksum.Version != options.Features.Checksum.Version {
		diffs = append(diffs, fmt.Sprintf("checksum.version: seed %d, options %d",
			seed.Features.Checksum.Version, options.Features.Checksum.Version))
	}
	seedReadability := seed.Features.Readability
	optionsReadability := options.Features.Readability
	if seedReadability.Enabled != optionsReadability.Enabled {
		diffs = append(diffs, fmt.Sprintf("readability.enabled: seed %t, options %t",
			seedReadability.Enabled, optionsReadability.Enabled))
	} else if seedReadability.Enabled {
		if seedReadability.MaxConsecutiveSame != optionsReadability.MaxConsecutiveSame {
			diffs = append(diffs, fmt.Sprintf("readability.max_consecutive_same: seed %d, options %d",
				seedReadability.MaxConsecutiveSame, optionsReadability.MaxConsecutiveSame))
		}
		if seedReadability.MaxTotalOccurrencesPerCharacter != optionsReadability.MaxTotalOccurrencesPerCharacter {
			diffs = append(diffs, fmt.Sprintf("readability.max_total_occurrences_per_character: seed %d, options %d",
				seedReadability.MaxTotalOccurrencesPerCharacter, optionsReadability.MaxTotalOccurrencesPerCharacter))
		}
		if !equalStringSlices(seedReadability.ForbiddenPatterns, optionsReadability.ForbiddenPatterns) {
			diffs = append(diffs, fmt.Sprintf("readability.forbidden_patterns: seed %s, options %s",
				formatStringSlice(seedReadability.ForbiddenPatterns), formatStringSlice(optionsReadability.ForbiddenPatterns)))
		}
		if seedReadability.CheckChecksumBoundary != optionsReadability.CheckChecksumBoundary {
			diffs = append(diffs, fmt.Sprintf("readability.check_checksum_boundary: seed %t, options %t",
				seedReadability.CheckChecksumBoundary, optionsReadability.CheckChecksumBoundary))
		}
	}
	seedCrypto := seed.Features.Cryptographic
	optionsCrypto := options.Features.Cryptographic
	seedCryptoEnabled := seedCrypto != nil && seedCrypto.Enabled
	optionsCryptoEnabled := optionsCrypto != nil && optionsCrypto.Enabled
	if seedCryptoEnabled != optionsCryptoEnabled {
		diffs = append(diffs, fmt.Sprintf("cryptographic.enabled: seed %t, options %t",
			seedCryptoEnabled, optionsCryptoEnabled))
	} else if seedCryptoEnabled {
		seedSuite, optionsSuite := "", ""
		if seedCrypto != nil {
			seedSuite = seedCrypto.Suite
		}
		if optionsCrypto != nil {
			optionsSuite = optionsCrypto.Suite
		}
		if seedSuite != optionsSuite {
			diffs = append(diffs, fmt.Sprintf("cryptographic.suite: seed %q, options %q",
				seedSuite, optionsSuite))
		}
	}
	seedSignature := seed.Features.Signature
	optionsSignature := options.Features.Signature
	seedSignatureEnabled := seedSignature != nil && seedSignature.Enabled
	optionsSignatureEnabled := optionsSignature != nil && optionsSignature.Enabled
	if seedSignatureEnabled != optionsSignatureEnabled {
		diffs = append(diffs, fmt.Sprintf("signature.enabled: seed %t, options %t",
			seedSignatureEnabled, optionsSignatureEnabled))
	} else if seedSignatureEnabled {
		if seedSignature.Length != optionsSignature.Length {
			diffs = append(diffs, fmt.Sprintf("signature.length: seed %d, options %d",
				seedSignature.Length, optionsSignature.Length))
		}
		if seedSignature.Placement != optionsSignature.Placement {
			diffs = append(diffs, fmt.Sprintf("signature.placement: seed %q, options %q",
				seedSignature.Placement, optionsSignature.Placement))
		}
	}
	if seed.Features.CandidateCorrection.Enabled != options.Features.CandidateCorrection.Enabled {
		diffs = append(diffs, fmt.Sprintf("candidate_correction.enabled: seed %t, options %t",
			seed.Features.CandidateCorrection.Enabled, options.Features.CandidateCorrection.Enabled))
	}
	return diffs
}

func describeAlphabet(alphabet string) string {
	if alphabet == BaseAlphabet {
		return fmt.Sprintf("default %q", alphabet)
	}
	return fmt.Sprintf("custom %q", alphabet)
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func formatStringSlice(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// GeneratorForOptions validates that options match this Structured Seed's
// configuration and then returns its Generator without reparsing the
// serialized seed. A mismatch returns a *OptionsConflictError wrapping
// [ErrStructuredSeedOptionsConflict].
//
// Generator() re-runs Verify() on the stored payload. Callers that already
// parsed the seed with [ParseVerifiedStructuredSeed] (or otherwise verified
// its digest and signature) can call Generator() directly to skip repeated
// verification. This helper does not verify the optional Ed25519 signature;
// use ParseVerifiedStructuredSeed or VerifySignature for provenance.
func (s *StructuredSeed) GeneratorForOptions(options Options) (*Generator, error) {
	if err := s.ValidateOptions(options); err != nil {
		return nil, err
	}
	return s.Generator()
}

// CryptographicEnabled reports whether the optional Cryptographic mode feature
// is present and enabled.
func (f StructuredSeedFeatures) CryptographicEnabled() bool {
	return f.Cryptographic != nil && f.Cryptographic.Enabled
}

// ProducerSignatureEnabled reports whether the optional short producer
// signature (ID tag) feature is present and enabled. This is distinct from the
// Structured Seed's own Ed25519 signature (HasSignature/SignatureKeyID).
func (f StructuredSeedFeatures) ProducerSignatureEnabled() bool {
	return f.Signature != nil && f.Signature.Enabled
}

// CryptographicEnabled reports whether the configuration enables the optional
// Cryptographic mode feature.
func (c StructuredSeedConfig) CryptographicEnabled() bool {
	return c.Features.CryptographicEnabled()
}

// ProducerSignatureEnabled reports whether the configuration enables the
// optional short producer signature feature. This is distinct from the
// Structured Seed's own Ed25519 signature.
func (c StructuredSeedConfig) ProducerSignatureEnabled() bool {
	return c.Features.ProducerSignatureEnabled()
}
