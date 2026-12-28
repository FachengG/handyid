package handyid

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const (
	// BasicMinLength is the minimum code length for the Basic profile. It
	// equals [MinLength] and exists as an explicit Basic-only name; together
	// with [BasicMaxLength] and [BaseAlphabet] it defines the Basic slot space
	// counted by [BasicTotalSlots].
	BasicMinLength = MinLength
	// BasicMaxLength is the maximum code length for the Basic profile. It
	// equals [MaxLength] and exists as an explicit Basic-only name; together
	// with [BasicMinLength] and [BaseAlphabet] it defines the Basic slot space
	// counted by [BasicTotalSlots].
	BasicMaxLength = MaxLength
	// EnhancedMinLength is the default minimum total code length for the
	// Enhanced profile (including the checksum character).
	EnhancedMinLength = 4
	// EnhancedMaxLength is the default maximum total code length for the
	// Enhanced profile (including the checksum character and excluding any
	// producer signature tag).
	EnhancedMaxLength = 16
)

// basicTotalSlotsText is the canonical decimal representation of
// BasicTotalSlots, reported in [SeedInfo.TotalSlotsText] for valid plain
// seeds. It is a constant string so it cannot drift from BasicTotalSlots.
const basicTotalSlotsText = "4311578947360000"

// BasicTotalSlots is the number of addressable 1-based slots for the Basic
// profile: the default alphabet [BaseAlphabet] (20 characters) with the
// [BasicMinLength]..[BasicMaxLength] bounds (4..12, equal to [MinLength] and
// [MaxLength]). It equals 4311578947360000, the sum of 20^width for width
// 4..12, and exists as an explicit Basic-only name.
//
// BasicTotalSlots is a compile-time constant (an int64, not a variable) so it
// can be used in constant expressions. It must equal [TotalSlots], which is
// computed once at package initialization from the same bounds by the shared
// capacity loop; tests enforce that equality so drift is caught. Custom
// alphabets, custom length bounds, and optional features have their own
// per-generator capacity (see [Format.TotalSlots], [Format.TotalSlotsText],
// [Generator.TotalSlotsBig], and [CapacityForOptionsBig]).
const BasicTotalSlots int64 = 4311578947360000

const (
	// SeedKindInvalid classifies an empty or whitespace-only seed in
	// [InspectSeed]. It is never returned by [ParseSeed], which reports an
	// error for invalid seeds instead.
	SeedKindInvalid SeedKind = "invalid"
)

var (
	// ErrPlainSeedRequired is returned by [ValidatePlainSeed] and
	// [NewPlainChecked] when the input has the shape of a Structured Seed
	// (its second dot-delimited field starts with the reserved "HIDSEED"
	// identifier prefix), even if the string is not a valid Structured Seed.
	ErrPlainSeedRequired = errors.New("handyid: plain (non-structured) seed required")
	// ErrSeedWhitespace is returned by [ValidatePlainSeed] and
	// [NewPlainChecked] when a non-blank seed has leading or trailing
	// whitespace. Seeds are used verbatim, so surrounding whitespace would
	// silently change generated codes.
	ErrSeedWhitespace = errors.New("handyid: seed must not have leading or trailing whitespace")
)

// NormalizeSeed returns seed with leading and trailing Unicode whitespace
// removed via strings.TrimSpace. It does not validate the seed, fold case, or
// otherwise change its interior characters. Callers that want to reject (not
// silently normalize) surrounding whitespace should use [ValidatePlainSeed].
func NormalizeSeed(seed string) string {
	return strings.TrimSpace(seed)
}

// ValidatePlainSeed checks that seed is a usable plain (non-structured) Basic
// seed. It rejects, in order:
//
//   - any string with the Structured Seed shape (the second dot-delimited
//     field starts with "HIDSEED"), including malformed Structured Seeds and
//     Structured Seed serializations, with an error matching
//     [ErrPlainSeedRequired] via errors.Is and including guidance to use
//     [InspectSeed] or [ParseStructuredSeed];
//   - empty or whitespace-only strings with [ErrInvalidSeed];
//   - non-blank strings with leading or trailing Unicode whitespace with an
//     error matching [ErrSeedWhitespace] via errors.Is and including guidance
//     to call [NormalizeSeed] when trimming is intended.
//
// Any other string is accepted verbatim without trimming or case folding, so
// seeds with interior whitespace are valid. Because Structured Seed detection
// is positional, a string such as "HIDSEED1ABC" (no dot-delimited HIDSEED
// field) is a valid plain seed.
//
// The returned errors wrap their sentinel values with actionable hints;
// callers should test them with errors.Is rather than comparing error values
// directly. [NewPlainChecked] propagates these errors unchanged.
func ValidatePlainSeed(seed string) error {
	if looksLikeStructuredSeed(seed) {
		return fmt.Errorf("%w: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed", ErrPlainSeedRequired)
	}
	if strings.TrimSpace(seed) == "" {
		return ErrInvalidSeed
	}
	if strings.TrimSpace(seed) != seed {
		return fmt.Errorf("%w: use NormalizeSeed(seed) if trimming is intended", ErrSeedWhitespace)
	}
	return nil
}

// NewPlainChecked creates a Basic profile generator (default alphabet,
// default 4..12 length bounds, all optional features disabled) from a plain
// seed. The seed is validated with [ValidatePlainSeed] and used verbatim; it
// never auto-routes to a Structured Seed, and any Structured Seed shape is
// rejected with an error matching [ErrPlainSeedRequired]. Invalid or
// whitespace-padded seeds return errors matching [ErrInvalidSeed] or
// [ErrSeedWhitespace] respectively. ValidatePlainSeed's wrapped hints are
// propagated unchanged.
func NewPlainChecked(seed string) (*Generator, error) {
	if err := ValidatePlainSeed(seed); err != nil {
		return nil, err
	}
	return NewWithOptions(seed, Options{})
}

// GeneratePlainSeed returns a fresh random plain Basic seed: 16 bytes from
// crypto/rand encoded as 32 lowercase hexadecimal characters.
//
// The value randomizes the Basic profile's alphabet permutation and namespace;
// it is not a secret key and provides no cryptographic mode guarantees. Use
// [GenerateStructuredSeed] when you need a 128-bit Master Seed for
// Cryptographic mode or feature configuration embedded in the seed.
func GeneratePlainSeed() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("handyid: generate plain seed: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}

// SeedInfo is a diagnostic classification of a seed string returned by
// [InspectSeed].
//
// For plain (legacy) Basic seeds, Profile is [ProfileBasic], Alphabet is
// [BaseAlphabet], and MinLength/MaxLength are [MinLength]/[MaxLength].
// TotalSlots is [BasicTotalSlots] with TotalSlotsText equal to its decimal
// form; Checksum, Readability, and Enhanced are false.
//
// For Structured Seeds, Profile, Alphabet, and lengths come from the stored
// configuration, Cryptographic and ProducerSignature report the stored feature
// flags, and Checksum/Readability/Enhanced report the effective optional
// features (the Enhanced profile implies both Checksum and Readability).
// TotalSlotsText is the exact decimal capacity computed from the stored
// options; TotalSlots holds it when it fits in int64 and is 0 otherwise, in
// which case TotalSlotsOverflowsInt64 is true (for example the default
// Enhanced profile). HasEd25519Signature and SignatureKeyID describe an
// optional Ed25519 signature over the Structured Seed itself (not the producer
// ID signature feature).
//
// Malformed Structured Seeds and invalid plain seeds leave the derived feature
// and capacity fields at their zero values.
type SeedInfo struct {
	// Kind classifies the seed as legacy (plain), structured, or invalid.
	Kind SeedKind
	// Valid reports whether the seed is a classifiable valid legacy or
	// structured entry. A non-blank plain seed with leading or trailing
	// whitespace is still Valid with NeedsTrim set, even though
	// [NewPlainChecked] rejects it unless normalized; use PlainReady for the
	// strict usability check. Malformed Structured Seeds and
	// empty/whitespace-only plain seeds are invalid.
	Valid bool
	// Profile is the profile name: "basic", "enhanced", or "custom" for
	// Structured Seeds, and "basic" for valid plain seeds.
	Profile string
	// Alphabet is the configured raw (unshuffled) alphabet.
	Alphabet string
	// MinLength and MaxLength are the configured total code length bounds.
	MinLength int
	MaxLength int
	// Structured reports whether the string has the Structured Seed shape.
	Structured bool
	// HasEd25519Signature reports whether a structurally valid Structured
	// Seed carries an Ed25519 signature block. It does NOT verify the
	// signature: InspectSeed does not take a public key, so a tampered
	// signature block can still set HasEd25519Signature=true and Valid=true.
	// Use [ParseVerifiedStructuredSeed] or
	// [StructuredSeed.VerifySignature] plus RequireValid for signature
	// verification.
	HasEd25519Signature bool
	// SignatureKeyID is the key ID stored in the Structured Seed signature
	// block, or empty when unsigned.
	SignatureKeyID string
	// Cryptographic reports whether the Structured Seed enables Cryptographic
	// mode.
	Cryptographic bool
	// ProducerSignature reports whether the Structured Seed enables the short
	// producer ID signature feature.
	ProducerSignature bool
	// NeedsTrim reports that the raw string has leading or trailing
	// whitespace (or is blank). Plain seeds are accepted verbatim by
	// ValidateSeed, so surrounding whitespace changes the encoding; use
	// NormalizeSeed before constructing a generator if trim is intended.
	NeedsTrim bool
	// PlainReady is true exactly when Kind is [SeedKindLegacy], Valid is true,
	// and NeedsTrim is false: the seed can be passed to [NewPlainChecked]
	// without trimming. It is equivalent to Valid && !NeedsTrim && !Structured.
	PlainReady bool
	// Checksum reports whether the effective configuration enables the
	// checksum feature. Always false for plain seeds; true for Structured
	// Seeds whose checksum feature is enabled, including the Enhanced profile.
	Checksum bool
	// Readability reports whether the effective configuration enables
	// Readability Optimization. Always false for plain seeds; true for
	// Structured Seeds whose readability feature is enabled, including the
	// Enhanced profile.
	Readability bool
	// Enhanced reports whether the fixed Enhanced profile is active. Always
	// false for plain seeds. A true Enhanced value implies Checksum and
	// Readability are also true.
	Enhanced bool
	// TotalSlots is the exact total number of addressable 1-based slots when
	// it fits in int64, and 0 when TotalSlotsOverflowsInt64 is true or the
	// seed is invalid. It equals [BasicTotalSlots] for valid plain seeds.
	TotalSlots int64
	// TotalSlotsText is the exact decimal total capacity without int64
	// limitations (for example "4311578947360000" for plain seeds), or empty
	// for invalid seeds. For Structured Seeds it corresponds to
	// [Format.TotalSlotsText]; plain seeds always report the BasicTotalSlots
	// decimal (Format.TotalSlotsText is empty for plain formats).
	TotalSlotsText string
	// TotalSlotsOverflowsInt64 reports that the exact capacity in
	// TotalSlotsText does not fit in a non-negative int64; TotalSlots is 0 in
	// that case. Use big.Int arithmetic (for example via
	// [CapacityForOptionsBig]) when this is true.
	TotalSlotsOverflowsInt64 bool
}

// InspectSeed classifies value as a plain (legacy) seed, a Structured Seed, or
// an invalid seed and returns descriptive metadata.
//
//   - Structured-shaped strings (second dot-delimited field starting with
//     "HIDSEED") are parsed strictly with [ParseStructuredSeed]. On parse
//     error, InspectSeed returns SeedInfo{Kind: SeedKindStructured, Structured:
//     true, Valid: false} and the parse error.
//   - Empty or whitespace-only non-structured strings return
//     SeedInfo{Kind: SeedKindInvalid, Valid: false, Structured: false,
//     NeedsTrim: true} and [ErrInvalidSeed].
//   - Other plain strings are valid legacy Basic seeds with ProfileBasic,
//     BaseAlphabet, and MinLength..MaxLength. Surrounding whitespace does not
//     invalidate a non-blank plain seed (matching [ValidateSeed]) but sets
//     NeedsTrim.
//
// InspectSeed is a diagnostic inspector: unlike [ParseSeed], which returns the
// parsed legacy or Structured Seed and rejects malformed input, InspectSeed
// never returns seed material and always classifies the input (returning
// SeedInfo even alongside an error). Use ParseSeed when you need the seed
// value to construct a Generator; use InspectSeed to report how a seed string
// would be interpreted.
//
// InspectSeed never modifies the seed and never returns seed material.
func InspectSeed(value string) (SeedInfo, error) {
	if looksLikeStructuredSeed(value) {
		seed, err := ParseStructuredSeed(value)
		if err != nil {
			return SeedInfo{
				Kind:       SeedKindStructured,
				Valid:      false,
				Structured: true,
				NeedsTrim:  strings.TrimSpace(value) != value || strings.TrimSpace(value) == "",
			}, err
		}
		config := seed.Configuration()
		profile := config.Profile
		if profile == "" {
			profile = ProfileBasic
		}
		alphabet := config.Alphabet
		if alphabet == "" {
			alphabet = BaseAlphabet
		}
		minLength := config.MinLength
		if minLength == 0 {
			minLength = MinLength
		}
		maxLength := config.MaxLength
		if maxLength == 0 {
			maxLength = MaxLength
		}
		options := seed.Options()
		enhanced := options.Enhanced
		checksum := enhanced || (options.Checksum != nil && options.Checksum.Enabled)
		readability := enhanced || (options.Readability != nil && options.Readability.Enabled)
		totalSlots := int64(0)
		totalSlotsText := ""
		overflows := false
		if total, capErr := CapacityForOptionsBig(options); capErr == nil && total != nil {
			totalSlotsText = total.String()
			if total.IsInt64() {
				totalSlots = total.Int64()
			} else {
				overflows = true
			}
		}
		return SeedInfo{
			Kind:                     SeedKindStructured,
			Valid:                    true,
			Profile:                  profile,
			Alphabet:                 alphabet,
			MinLength:                minLength,
			MaxLength:                maxLength,
			Structured:               true,
			HasEd25519Signature:      seed.HasSignature(),
			SignatureKeyID:           seed.SignatureKeyID(),
			Cryptographic:            config.Features.Cryptographic != nil && config.Features.Cryptographic.Enabled,
			ProducerSignature:        config.Features.Signature != nil && config.Features.Signature.Enabled,
			NeedsTrim:                false,
			Checksum:                 checksum,
			Readability:              readability,
			Enhanced:                 enhanced,
			TotalSlots:               totalSlots,
			TotalSlotsText:           totalSlotsText,
			TotalSlotsOverflowsInt64: overflows,
		}, nil
	}
	if strings.TrimSpace(value) == "" {
		return SeedInfo{
			Kind:       SeedKindInvalid,
			Valid:      false,
			Structured: false,
			NeedsTrim:  strings.TrimSpace(value) == "",
		}, ErrInvalidSeed
	}
	needsTrim := strings.TrimSpace(value) != value
	return SeedInfo{
		Kind:                     SeedKindLegacy,
		Valid:                    true,
		Profile:                  ProfileBasic,
		Alphabet:                 BaseAlphabet,
		MinLength:                MinLength,
		MaxLength:                MaxLength,
		Structured:               false,
		NeedsTrim:                needsTrim,
		PlainReady:               !needsTrim,
		Checksum:                 false,
		Readability:              false,
		Enhanced:                 false,
		TotalSlots:               BasicTotalSlots,
		TotalSlotsText:           basicTotalSlotsText,
		TotalSlotsOverflowsInt64: false,
	}, nil
}
