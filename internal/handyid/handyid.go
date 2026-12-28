// Package handyid generates short, deterministic, reversible identifiers that
// are designed for humans to read, dictate, type, and copy by hand with as few
// mistakes as possible.
//
// Many real systems still pass identifiers through people — takeaway order
// tickets, clothing labels, delivery slips, invoice references, and so on. A
// random-looking code is only a side effect here: the primary goal is reducing
// human transcription error. The default alphabet keeps digits and mixed-case
// letters whose glyphs are easy to distinguish when printed or handwritten
// (digits 3, 4, 5, 7 plus visually distinct letters; look-alikes such as 0/O/o,
// 1/I/i/L/l, 2/Z/z, 6/G/b, 8/B, 9/g, S/s, U/u, V/v, and K/k are excluded).
// Codes start at four characters and grow only as each 20^n length segment fills.
//
// By default a [Generator] maps a 1-based integer slot to a 4..12 character
// code (custom length bounds are available through [Options]) and maps the
// code back to the same slot. Callers supply their own seed; the seed
// shuffles the alphabet and derives the coefficients of a four-round Feistel
// permutation over base-N digits. The mapping is a bijection within every
// code-length segment, so codes are unique, gapless, stable forever, and need
// no hash, salt, collision retry, or runtime randomness.
//
// # Typical use
//
//	g := handyid.New("42")
//	code, err := g.EncodeSlot(1) // "y4PR"
//	slot, err := g.DecodeSlot("y4PR") // 1
//
// # Custom alphabets
//
// If the default alphabet does not fit a product or region, construct a
// generator with your own alphabet. The same recoverability and bijection
// guarantees still hold; only the set of characters changes:
//
//	g, err := handyid.NewWithAlphabet("42", "0123456789ABCDEF")
//	code, err := g.EncodeSlot(1)
//	slot, err := g.DecodeSlot(code) // returns 1
//
// Custom alphabets are printable ASCII characters, at least two unique
// characters, with no spaces; capacity overflow (too large an alphabet for
// the configured length bounds) is rejected. Custom length bounds are also
// available through [Options]. Treat the alphabet, length bounds, and seed as
// part of the deployed format and persist them alongside stored identifiers.
//
// # Validation and reverse lookup
//
// [Validator] binds a seed (and optional alphabet) to validation and decoding:
// given a code (for example user input), Validate or ValidateInput trims and
// checks it and reverses it back to the 1-based slot. One-shot helpers
// [Encode] and [Decode] do the same for the default alphabet, at the cost of
// re-deriving the seed state on every call.
//
// Seeds are logical namespaces, not error-detecting tags: for the same
// alphabet, every seed shuffles the same characters, so a well-formed code from
// another seed passes syntax validation and simply decodes to a different slot.
// Callers that use multiple seeds should route codes by component prefix or
// context first; when cross-seed codes must be rejected, enable the optional
// short producer signature with a distinct producer key per seed/component.
// Format v1 has no checksum: changing a character to another character in the
// alphabet decodes to a different slot rather than failing, so confirm decoded
// slots against your entity store.
//
// # Format stability
//
// Format v1 ([FormatVersion] == 1) is frozen. Once identifiers generated with
// a seed are persisted, neither the seed nor the algorithm may change in
// place; introduce a new format version and migrate old values instead.
//
// A [Generator] and [Validator] are immutable after construction and safe for
// concurrent use by multiple goroutines. Without [Options.Cryptographic], codes
// are identifiers rather than secrets or authorization credentials: anyone who
// knows the seed and alphabet can enumerate and decode them. With Cryptographic
// mode enabled and a high-entropy Structured Seed, IDs use a keyed
// FF1/AES-256 + Cycle Walking permutation and can serve as opaque token-style
// identifiers within the documented domain and key-management limits; still
// enforce authorization separately and protect the Master Seed.
package handyid

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

const (
	// BaseAlphabet is the default handwriting-friendly identifier alphabet.
	// It uses visually distinct digits and uppercase/lowercase letters.
	// It excludes commonly confused glyphs and case pairs: 0/O/o, 1/I/i/L/l,
	// 2/Z/z, 6/G/b, 8/B, 9/g, S/s, U/u, V/v, and K/k.
	// The alphabet is case-sensitive.
	BaseAlphabet = "3457DFHJPRTaefhjnrty"
	// MinLength and MaxLength bound every code. Allocation fills the entire
	// 4-character space before growing to 5, 6, and up to 12 characters.
	MinLength = 4
	MaxLength = 12
	// minAllowedLength and maxAllowedLength are internal safety bounds for
	// custom Options length ranges; they are deliberately unexported.
	minAllowedLength = 1
	maxAllowedLength = 32
	// FormatVersion identifies the deterministic alphabet shuffle, coefficient
	// derivation, and four-round Feistel construction. Changing the algorithm
	// or a caller seed requires a new version and migration of persisted IDs.
	FormatVersion = 1
	// alphabetSize is the number of symbols in BaseAlphabet (20). It is typed
	// as int64 so all slot and capacity arithmetic stays explicitly int64.
	alphabetSize int64 = int64(len(BaseAlphabet))
	// feistelRounds is the number of Feistel rounds in format v1. Four rounds
	// are enough to make the slot-to-code mapping look random while keeping
	// the inverse exact and cheap.
	feistelRounds = 4
	// coefficientModulus keeps the per-round polynomial coefficients small
	// enough that intermediate int64 products never overflow.
	coefficientModulus = 1000003
	// maxInt64 guards the defensive overflow checks in DecodeSlot and in
	// custom-alphabet capacity validation.
	maxInt64 = int64(1<<63 - 1)
)

// TotalSlots is the number of addressable 1-based slots for the default format
// v1 alphabet and the default 4..12 length bounds. It is computed once at
// package initialization from len(BaseAlphabet) and MinLength..MaxLength by
// the same capacity loop used for custom options; there is no hand-maintained
// per-width constant list. It fits comfortably in int64 and is the largest
// valid slot for the default alphabet.
var TotalSlots = mustDefaultTotalSlots()

var (
	// ErrInvalidCode is returned by DecodeSlot, Validate, ValidateInput, and
	// Decode when a code's length is outside 4..12 or it contains a character
	// outside the generator's alphabet.
	ErrInvalidCode = errors.New("handyid: invalid identifier code")
	// ErrExhausted is returned by all encoding paths (EncodeSlot, EncodeSlotBig,
	// Encode, EncodeWithAlphabet, EncodeWithOptions, SignSlot, SignSlotBig) for
	// slots outside [1, TotalSlots] (for a custom alphabet or feature
	// configuration, outside its computed capacity). Encode paths return a
	// *CodeError with Kind CodeErrorKindExhausted wrapping ErrExhausted, so
	// errors.Is still matches ErrExhausted and errors.As exposes the structured
	// error; encode-path errors do not match ErrInvalidCode.
	ErrExhausted = errors.New("handyid: identifier slot space exhausted")
	// ErrInvalidSeed is returned by constructors and one-shot helpers when the
	// seed is empty or contains only whitespace.
	ErrInvalidSeed = errors.New("handyid: seed is required")
	// ErrInvalidLength is returned for unusable custom length bounds.
	ErrInvalidLength = errors.New("handyid: invalid length bounds")
	// ErrInvalidAlphabet is returned when a custom alphabet is unusable:
	// fewer than 2 characters, duplicate characters, characters outside
	// printable ASCII (0x21..0x7E, so no spaces), or an alphabet too large for
	// the configured length range to fit in int64.
	ErrInvalidAlphabet = errors.New("handyid: invalid alphabet")
)

// Options customizes a generator. The zero value selects the default format
// v1 alphabet ([BaseAlphabet]) with the default 4..12 character codes.
//
// Options does not change the algorithm (seed shuffle, four-round Feistel,
// length segments); it only replaces the set of characters. Every generator
// built from the same seed and alphabet is deterministic and exactly
// reversible. Persist the alphabet alongside the seed if you use a custom one.
type Options struct {
	// Alphabet is the raw, unshuffled set of code characters. Empty selects
	// [BaseAlphabet]. Custom alphabets must contain at least two unique
	// printable ASCII characters without spaces, and must fit the total slot
	// capacity in int64.
	Alphabet string
	// MinLength and MaxLength bound code lengths. Zero selects the defaults
	// (MinLength = 4, MaxLength = 12). Custom bounds must satisfy
	// 1 <= MinLength <= MaxLength <= 32 and keep
	// the computed slot capacity and round arithmetic within int64.
	//
	// When Checksum is enabled, lengths are total ID lengths including the
	// checksum character, so MinLength must be at least 2.
	MinLength int
	MaxLength int
	// Checksum optionally enables the checksum feature. Nil or Enabled=false
	// keeps the original format v1 layout with no checksum and unchanged
	// output/capacity.
	Checksum *ChecksumOptions
	// Readability optionally enables Readability Optimization. Nil or
	// Enabled=false keeps the original format v1 mapping unchanged.
	Readability *ReadabilityOptions
	// CandidateCorrection is a non-encoding preference stored in Structured
	// Seeds and profiles. It never changes Encode or Decode output; candidate
	// suggestions are always requested explicitly through SuggestCorrections.
	CandidateCorrection *FeatureToggle
	// Enhanced selects the fixed Enhanced user profile: format v1 encoding
	// with the checksum feature, no two identical adjacent characters across
	// the entire final ID (including the checksum boundary), default total
	// length 4..16, and all rules stored in Structured Seeds. The zero value
	// (false) is the Basic profile with all optional features disabled.
	Enhanced bool
	// Signature optionally enables the short producer signature (ID tag) and
	// stores its layout (length and placement relative to checksum). The
	// signing key is never part of Options or Structured Seeds; pass it to
	// SignSlot/VerifySignedID. Nil or Enabled=false keeps existing behavior.
	Signature *SignatureOptions
	// Cryptographic enables the optional Cryptographic mode (disabled by
	// default). It keeps the format v1 external layout, alphabet, length
	// segments, checksum, readability and Structured Seed behavior, but
	// replaces the deterministic format v1 permutation with FF1 (NIST SP
	// 800-38G, AES-256) plus cycle walking over the exact legal-ID rank
	// domain. It requires a Structured Seed with a 128-bit high-entropy
	// Master Seed and composes independently with checksum, readability,
	// Enhanced and Structured Seed signatures.
	Cryptographic bool
}

// Format is read-only metadata describing the rules a Generator implements.
// It exists so callers can inspect or validate the format instead of
// hardcoding constants in application code.
//
// For the default alphabet and lengths, Format equals [FormatV1]. For custom
// alphabet or length bounds, Alphabet, MinLength, MaxLength, and TotalSlots
// reflect that configuration; Version still reports the algorithm version. Format values are descriptive metadata, not runtime
// tuning knobs: changing the alphabet, length bounds, rounds, or coefficient
// modulus changes every generated code. Callers customize a component through
// its seed and, when needed, the alphabet in [Options].
type Format struct {
	// Version is the format version (1 for format v1).
	Version int
	// Alphabet is the configured raw (unshuffled) alphabet.
	Alphabet string
	// MinLength and MaxLength bound code lengths.
	MinLength int
	MaxLength int
	// Rounds is the number of Feistel rounds.
	Rounds int
	// CoefficientModulus is the modulus applied to round coefficients.
	CoefficientModulus int64
	// TotalSlots is the number of addressable 1-based slots for this
	// configuration when the capacity fits in int64. It is exact for the
	// original format v1 and for every fitting custom or feature-enabled
	// configuration. When the capacity exceeds int64 (for example Enhanced
	// profile lengths up to 16), TotalSlots is 0. Use TotalSlotsText or the
	// [Format.TotalSlotsBig], [Format.TotalSlotsOverflowsInt64],
	// [Generator.TotalSlotsBig], [Generator.TotalSlotsOverflowsInt64], and
	// [Generator.MaxInt64Slot] helpers to inspect overflows and full ranges.
	TotalSlots int64
	// ChecksumEnabled reports whether the optional checksum feature is on.
	ChecksumEnabled bool
	// ChecksumVersion is the checksum algorithm version (0 when disabled).
	ChecksumVersion int
	// ChecksumWidth is the number of appended checksum characters (0 or 1).
	ChecksumWidth int
	// ReadabilityEnabled reports whether Readability Optimization is on.
	ReadabilityEnabled bool
	// MaxConsecutiveSame is the effective consecutive-repeat limit (0 when
	// readability is disabled).
	MaxConsecutiveSame int
	// MaxTotalOccurrencesPerCharacter is the effective per-character
	// occurrence limit (0 = unlimited or readability disabled).
	MaxTotalOccurrencesPerCharacter int
	// ForbiddenPatternsCount is the number of configured forbidden patterns.
	ForbiddenPatternsCount int
	// CheckChecksumBoundary reports whether consecutive-repeat checks include
	// the Data/Checksum boundary. It is always true when checksum and
	// MaxConsecutiveSame are enabled, because the check applies to the whole
	// final generated ID.
	CheckChecksumBoundary bool
	// Enhanced reports whether the fixed Enhanced profile is active.
	Enhanced bool
	// Cryptographic reports whether the optional Cryptographic mode is active.
	Cryptographic bool
	// CryptographicSuite is the active cryptographic suite identifier
	// ("ff1-cyclewalk-v1"), or empty when Cryptographic mode is disabled.
	CryptographicSuite string
	// CryptographicAlgorithm is the active cryptographic primitive label
	// ("ff1-aes256"), or empty when Cryptographic mode is disabled.
	CryptographicAlgorithm string
	// CryptographicRounds is the FF1 round count (10) when Cryptographic mode
	// is active, or 0 when disabled.
	CryptographicRounds int
	// CryptographicDomainBits is n = ceil(log2(N)) for the enclosing binary
	// FF1 domain when Cryptographic mode is active, or 0 when disabled.
	CryptographicDomainBits int
	// SignatureEnabled reports whether the short producer signature feature is
	// enabled by Options.
	SignatureEnabled bool
	// SignatureAlgorithm is the short signature construction identifier
	// ("hmac-sha256-hash-ring-v1"), or empty when disabled.
	SignatureAlgorithm string
	// SignatureLength is the configured tag length in characters (1..32).
	SignatureLength int
	// SignaturePlacement is "after_checksum" (default) or "before_checksum"
	// when checksum and signature are both enabled.
	SignaturePlacement string
	// TotalSlotsText is the exact decimal capacity for feature-enabled
	// configurations (empty for the original format v1 path). When the
	// capacity exceeds int64, TotalSlots is 0 and TotalSlotsText holds the
	// exact capacity as a decimal string; use [Format.TotalSlotsBig] to parse
	// it.
	TotalSlotsText string
}

// FormatV1 returns the frozen default format v1 metadata ([FormatVersion] == 1).
func FormatV1() Format {
	return Format{
		Version:            FormatVersion,
		Alphabet:           BaseAlphabet,
		MinLength:          MinLength,
		MaxLength:          MaxLength,
		Rounds:             feistelRounds,
		CoefficientModulus: coefficientModulus,
		TotalSlots:         TotalSlots,
	}
}

// Generator is a deterministic pseudo-random permutation (PRP) generator bound
// to one caller-supplied seed and alphabet. It is immutable after construction
// and safe for concurrent use by multiple goroutines.
//
// Two generators created with the same seed and alphabet always produce
// identical [Generator.Alphabet] and identical codes for the same slots.
// Different seeds produce different shuffled alphabets (probability of
// collision is negligible) and therefore different code sequences.
type Generator struct {
	// seed is the caller-owned seed used verbatim (no trimming).
	seed string
	// baseAlphabet is the configured, unshuffled alphabet.
	baseAlphabet string
	// alphabet is baseAlphabet after the seed-driven Fisher-Yates shuffle.
	alphabet string
	// base is len(baseAlphabet): the numeric base of every code digit.
	base int64
	// minLength and maxLength bound code lengths for this generator.
	minLength int
	maxLength int
	// coeffs holds the four per-round polynomial coefficients derived from
	// the seed via SHA-256.
	coeffs [feistelRounds]roundCoeffs
	// total is the exclusive upper bound of valid slots for this alphabet.
	total int64
	// format is the read-only metadata returned by Format.
	format Format
	// features is nil unless optional features are explicitly enabled. When
	// nil, every method follows the original format v1 code path unchanged.
	features *featureConfig
	// featureTotal is the arbitrary-precision capacity when features are on.
	featureTotal *big.Int
	// crypto is the format-preserving permutation used by the optional
	// Cryptographic mode (backed by internal/ff1); nil unless Cryptographic
	// mode is enabled.
	crypto ff1Permutation
	// cryptoBits is n = ceil(log2(N)) for the enclosing binary FF1 domain.
	cryptoBits int
}

// roundCoeffs holds the deterministic coefficients of one Feistel round.
// k2, k1, and salt are in [1, coefficientModulus]; k0 is in
// [0, coefficientModulus-1].
type roundCoeffs struct {
	k2, k1, k0, salt int64
}

// ValidateSeed reports whether seed is usable: it must contain at least one
// non-whitespace character. The seed itself is not trimmed or case-folded;
// callers should pass a stable, explicitly declared constant.
func ValidateSeed(seed string) error {
	if looksLikeStructuredSeed(seed) {
		_, err := ParseStructuredSeed(seed)
		return err
	}
	if strings.TrimSpace(seed) == "" {
		return ErrInvalidSeed
	}
	return nil
}

// resolveLengths applies defaults and validates length bounds.
func resolveLengths(minLength, maxLength int) (int, int, error) {
	if minLength == 0 {
		minLength = MinLength
	}
	if maxLength == 0 {
		maxLength = MaxLength
	}
	if minLength < minAllowedLength || maxLength > maxAllowedLength || minLength > maxLength {
		return 0, 0, fmt.Errorf(
			"%w: lengths must satisfy %d <= min <= max <= %d (got %d..%d)",
			ErrInvalidLength, minAllowedLength, maxAllowedLength, minLength, maxLength)
	}
	return minLength, maxLength, nil
}

// validateAlphabet checks a configured alphabet and computes its total slot
// capacity across the configured length segments. The default alphabet and
// default lengths take a fast path to the precomputed defaults.
func validateAlphabet(alphabet string, minLength, maxLength int) (raw string, base int64, total int64, err error) {
	if alphabet == "" {
		alphabet = BaseAlphabet
	}
	if alphabet == BaseAlphabet && minLength == MinLength && maxLength == MaxLength {
		return BaseAlphabet, alphabetSize, TotalSlots, nil
	}
	if len(alphabet) < 2 {
		return "", 0, 0, fmt.Errorf("%w: alphabet must contain at least 2 characters", ErrInvalidAlphabet)
	}
	seen := make(map[byte]struct{}, len(alphabet))
	for i := 0; i < len(alphabet); i++ {
		ch := alphabet[i]
		if ch < 0x21 || ch > 0x7e {
			return "", 0, 0, fmt.Errorf("%w: character %q is not printable ASCII without spaces", ErrInvalidAlphabet, ch)
		}
		if _, duplicate := seen[ch]; duplicate {
			return "", 0, 0, fmt.Errorf("%w: duplicate character %q", ErrInvalidAlphabet, ch)
		}
		seen[ch] = struct{}{}
	}
	base = int64(len(alphabet))
	halfDigits := (maxLength + 1) / 2
	halfMod := int64(1)
	for i := 0; i < halfDigits; i++ {
		if halfMod > maxInt64/base {
			return "", 0, 0, fmt.Errorf("%w: alphabet %q with lengths %d..%d overflows int64 round arithmetic", ErrInvalidLength, alphabet, minLength, maxLength)
		}
		halfMod *= base
	}
	if halfMod > maxInt64/halfMod {
		return "", 0, 0, fmt.Errorf("%w: alphabet %q with max length %d exceeds safe int64 round arithmetic", ErrInvalidLength, alphabet, maxLength)
	}
	total, ok := capacityForBase(base, minLength, maxLength)
	if !ok {
		return "", 0, 0, fmt.Errorf("%w: alphabet %q with lengths %d..%d exceeds int64 slot capacity", ErrInvalidAlphabet, alphabet, minLength, maxLength)
	}
	return alphabet, base, total, nil
}

// capacityForBase computes sum(base^minLength..base^maxLength) with explicit
// int64 overflow checks. The same loop drives default and custom capacities.
func capacityForBase(base int64, minLength, maxLength int) (int64, bool) {
	capacity := int64(1)
	for i := 0; i < minLength; i++ {
		if capacity > maxInt64/base {
			return 0, false
		}
		capacity *= base
	}
	total := int64(0)
	for width := minLength; width <= maxLength; width++ {
		if total > maxInt64-capacity {
			return 0, false
		}
		total += capacity
		if width < maxLength {
			if capacity > maxInt64/base {
				return 0, false
			}
			capacity *= base
		}
	}
	return total, true
}

// mustDefaultTotalSlots computes the default format capacity at package init.
func mustDefaultTotalSlots() int64 {
	total, ok := capacityForBase(alphabetSize, MinLength, MaxLength)
	if !ok {
		panic("handyid: default format capacity overflows int64")
	}
	return total
}

// CapacityForAlphabet returns the number of addressable 1-based slots for
// alphabet across the default 4..12 character length bounds.
func CapacityForAlphabet(alphabet string) (int64, error) {
	return CapacityForOptions(Options{Alphabet: alphabet})
}

// CapacityForOptions returns the number of addressable 1-based slots for the
// supplied alphabet and length options.
func CapacityForOptions(options Options) (int64, error) {
	if featureOptionsEnabled(options) {
		_, _, _, total, err := buildFeatureConfig(options)
		if err != nil {
			return 0, err
		}
		if !total.IsInt64() {
			return 0, fmt.Errorf("%w: feature capacity %s exceeds int64; use CapacityForOptions128", ErrCapacityOverflow, total)
		}
		return total.Int64(), nil
	}
	minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
	if err != nil {
		return 0, err
	}
	_, _, total, err := validateAlphabet(options.Alphabet, minLength, maxLength)
	if err != nil {
		return 0, err
	}
	return total, nil
}

// CapacityForOptions128 returns the capacity as a two-int64 assembled value.
// Values that fit in int64 have High == 0 and Low >= 0. Configurations whose
// capacity exceeds 2^127-1 return ErrCapacityOverflow.
func CapacityForOptions128(options Options) (Int128, error) {
	if !featureOptionsEnabled(options) {
		total, err := CapacityForOptions(options)
		if err != nil {
			return Int128{}, err
		}
		return Int128{High: 0, Low: total}, nil
	}
	_, _, _, total, err := buildFeatureConfig(options)
	if err != nil {
		return Int128{}, err
	}
	return Int128FromBig(total)
}

// CapacityForOptionsBig returns the arbitrary-precision capacity for Options,
// including Enhanced profiles whose 16-character segment exceeds int64. The
// current optional-feature configuration limit is two int64 halves
// (0..2^127-1); larger capacities return ErrCapacityOverflow.
func CapacityForOptionsBig(options Options) (*big.Int, error) {
	if !featureOptionsEnabled(options) {
		total, err := CapacityForOptions(options)
		if err != nil {
			return nil, err
		}
		return big.NewInt(total), nil
	}
	_, _, _, total, err := buildFeatureConfig(options)
	if err != nil {
		return nil, err
	}
	return new(big.Int).Set(total), nil
}

// BasicOptions returns the Basic profile Options: original format v1 with all
// optional features disabled.
func BasicOptions() Options { return Options{} }

// EnhancedOptions returns the fixed Enhanced profile Options: checksum on,
// no two identical adjacent characters across the entire final ID, total
// length defaults 4..16.
//
// The returned Options sets Enhanced=true and leaves Checksum and Readability
// nil as profile markers; option resolution (NewWithOptions, ValidateCode, and
// related APIs) expands them to the fixed Enhanced settings. Treat the
// returned value as a marker and do not mutate its subfields in place;
// construct an explicit Options value when you need custom feature settings.
func EnhancedOptions() Options { return Options{Enhanced: true} }

// CryptographicOptions returns Options with only the optional Cryptographic
// mode enabled. Combine with Enhanced or other features by setting
// Options.Cryptographic directly alongside them. Cryptographic mode requires
// a high-entropy Structured Seed with a 128-bit Master Seed.
func CryptographicOptions() Options { return Options{Cryptographic: true} }

// New creates a generator using the default alphabet. It panics with
// [ErrInvalidSeed] if seed is empty or whitespace-only; use [NewChecked] to
// receive an error instead.
//
// The seed is used verbatim: leading or trailing whitespace in a non-blank
// seed changes the generated alphabet and codes. Do not change a component's
// seed after persisted identifiers exist; introduce a new format version
// instead.
func New(seed string) *Generator {
	generator, err := NewChecked(seed)
	if err != nil {
		panic(err)
	}
	return generator
}

// NewChecked is like [New] but returns [ErrInvalidSeed] instead of panicking
// when seed is empty or whitespace-only.
func NewChecked(seed string) (*Generator, error) {
	return NewWithOptions(seed, Options{})
}

// NewWithAlphabet creates a generator with a custom alphabet. An empty
// alphabet selects [BaseAlphabet]. It returns [ErrInvalidSeed] or
// [ErrInvalidAlphabet] (wrapped with details) on invalid input.
func NewWithAlphabet(seed, alphabet string) (*Generator, error) {
	return NewWithOptions(seed, Options{Alphabet: alphabet})
}

// NewWithOptions creates a generator for the supplied seed and options.
// The zero-value Options selects the default format v1 alphabet. It returns
// [ErrInvalidSeed] for unusable seeds and [ErrInvalidAlphabet] for unusable
// custom alphabets.
func NewWithOptions(seed string, options Options) (*Generator, error) {
	if structured, matched, err := resolveSeedInput(seed, options); matched {
		if err != nil {
			return nil, err
		}
		return structured.Generator()
	}
	if err := ValidateSeed(seed); err != nil {
		return nil, err
	}
	if options.Cryptographic {
		return nil, fmt.Errorf("%w: use a Structured Seed with a 128-bit Master Seed", ErrCryptographicSeedRequired)
	}
	if featureOptionsEnabled(options) {
		return newFeatureGenerator(seed, options, nil, nil)
	}
	minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
	if err != nil {
		return nil, err
	}
	baseAlphabet, base, total, err := validateAlphabet(options.Alphabet, minLength, maxLength)
	if err != nil {
		return nil, err
	}
	generator := &Generator{
		seed:         seed,
		baseAlphabet: baseAlphabet,
		alphabet:     shuffleAlphabet(baseAlphabet, seed),
		base:         base,
		minLength:    minLength,
		maxLength:    maxLength,
		total:        total,
		format: Format{
			Version:            FormatVersion,
			Alphabet:           baseAlphabet,
			MinLength:          minLength,
			MaxLength:          maxLength,
			Rounds:             feistelRounds,
			CoefficientModulus: coefficientModulus,
			TotalSlots:         total,
		},
	}
	// Derive four rounds of polynomial coefficients from SHA-256(seed:round).
	// Every coefficient is reduced modulo coefficientModulus so products stay
	// in int64 range; the +1 salts avoid degenerate zero coefficients. These
	// coefficients depend only on the seed, not on the alphabet.
	for round := 0; round < feistelRounds; round++ {
		digest := sha256.Sum256([]byte(seed + ":" + strconv.Itoa(round)))
		generator.coeffs[round] = roundCoeffs{
			k2:   int64(binary.BigEndian.Uint32(digest[0:4]))%coefficientModulus + 1,
			k1:   int64(binary.BigEndian.Uint32(digest[4:8]))%coefficientModulus + 1,
			k0:   int64(binary.BigEndian.Uint32(digest[8:12])) % coefficientModulus,
			salt: int64(binary.BigEndian.Uint32(digest[12:16]))%coefficientModulus + 1,
		}
	}
	return generator, nil
}

// shuffleAlphabet returns a deterministic Fisher-Yates permutation of
// alphabet. Each swap index comes from the first 8 bytes (big-endian) of
// SHA-256(seed + ":shuffle:" + decimal counter), with counter starting at 0 so
// the shuffle depends only on the seed and never on runtime randomness.
func shuffleAlphabet(alphabet, seed string) string {
	chars := []byte(alphabet)
	counter := uint64(0)
	next := func() uint64 {
		digest := sha256.Sum256([]byte(seed + ":shuffle:" + strconv.FormatUint(counter, 10)))
		counter++
		return binary.BigEndian.Uint64(digest[:8])
	}
	// Walk from the end to index 1; i == 0 needs no swap because only one
	// element remains.
	for i := len(chars) - 1; i > 0; i-- {
		j := int(next() % uint64(i+1))
		chars[i], chars[j] = chars[j], chars[i]
	}
	return string(chars)
}

// mod returns value modulo modulus in the non-negative range
// [0, modulus). Go's % keeps the sign of the dividend, which would break the
// Feistel inverse for negative differences.
func mod(value, modulus int64) int64 {
	value %= modulus
	if value < 0 {
		value += modulus
	}
	return value
}

// roundValue is the deterministic nonlinear round function f(x) of the
// Feistel network: a quadratic polynomial modulo modulus with seed-derived
// coefficients and a round-dependent additive salt.
func (g *Generator) roundValue(value, modulus int64, round int) int64 {
	x := mod(value, modulus)
	square := (x * x) % modulus
	coeff := g.coeffs[round]
	return (square*coeff.k2%modulus + x*coeff.k1%modulus + coeff.k0 + int64(round)*coeff.salt) % modulus
}

// moduli returns the digit capacities of the two balanced halves of a
// code of the given width: leftMod = base^floor(width/2) and
// rightMod = base^ceil(width/2). Their product is base^width, the segment size.
func (g *Generator) moduli(width int) (leftMod, rightMod int64) {
	leftDigits := width / 2
	rightDigits := width - leftDigits
	leftMod, rightMod = 1, 1
	for i := 0; i < leftDigits; i++ {
		leftMod *= g.base
	}
	for i := 0; i < rightDigits; i++ {
		rightMod *= g.base
	}
	return leftMod, rightMod
}

// permuteSlot applies a four-round Feistel permutation to a zero-based slot
// index within one fixed-width segment. It splits index into a left half a
// (mod leftMod) and right half b (mod rightMod), then alternates half-widths
// over four rounds. Because every round is invertible, the result is a
// bijection over [0, base^width) for interface{} round function.
func (g *Generator) permuteSlot(index int64, width int) int64 {
	leftMod, rightMod := g.moduli(width)
	a := index / rightMod
	b := index % rightMod
	aMod, bMod := leftMod, rightMod
	for round := 0; round < feistelRounds; round++ {
		f := g.roundValue(b, aMod, round) % aMod
		a, b = b, (a+f)%aMod
		aMod, bMod = bMod, aMod
	}
	return a*rightMod + b
}

// permuteSlotInverse reverses permuteSlot exactly. It replays the Feistel
// rounds in reverse order: in round r the forward step produced the current
// a from the current b and the previous a, so the previous a is recovered as
// mod(b - f(a), aMod). Rounds are replayed from 3 down to 0.
func (g *Generator) permuteSlotInverse(value int64, width int) int64 {
	leftMod, rightMod := g.moduli(width)
	a := value / rightMod
	b := value % rightMod
	for round := feistelRounds - 1; round >= 0; round-- {
		// The modulus used by round r depends on the parity of r because
		// the halves swap each round: even rounds operate on leftMod, odd
		// rounds on rightMod (matching the forward swap order).
		aMod := leftMod
		if round%2 == 1 {
			aMod = rightMod
		}
		f := g.roundValue(a, aMod, round) % aMod
		previousA := mod(b-f, aMod)
		a, b = previousA, a
	}
	return a*rightMod + b
}

// Seed returns the caller-supplied seed binding this generator's format.
func (g *Generator) Seed() string {
	return g.seed
}

// ConfiguredAlphabet returns the raw (unshuffled) alphabet this generator was
// created with: [BaseAlphabet] by default, or the custom alphabet.
func (g *Generator) ConfiguredAlphabet() string {
	return g.baseAlphabet
}

// Format returns read-only metadata describing the format this generator
// implements. For the default alphabet and lengths it equals [FormatV1]; for
// custom options, Alphabet, MinLength, MaxLength, and TotalSlots reflect the
// effective configuration. For configurations whose capacity exceeds int64,
// TotalSlots is 0 and TotalSlotsText holds the exact decimal capacity.
func (g *Generator) Format() Format {
	return g.format
}

// Alphabet returns the deterministic shuffle of the configured alphabet for
// this seed. Every code produced by this generator uses only these characters.
func (g *Generator) Alphabet() string {
	return g.alphabet
}

// Validator returns a seed-bound [Validator] that reuses this generator's
// already-derived seed and alphabet state without re-hashing.
func (g *Generator) Validator() *Validator {
	return &Validator{generator: g}
}

// EncodeSlot returns the stable code for a 1-based slot. Slots below 1 or above
// the generator's slot capacity ([Format].TotalSlots, or [TotalSlots] for the
// default alphabet) return a *CodeError with Kind [CodeErrorKindExhausted]
// wrapping [ErrExhausted]: Error() equals the legacy ErrExhausted text,
// errors.Is matches ErrExhausted, errors.As exposes the structured error, and
// encode-path exhausted errors do not match [ErrInvalidCode]. Feature
// configurations whose capacity exceeds int64 use [Generator.EncodeSlotBig]
// (TotalSlots is 0 for them).
//
// Slots fill the shortest configured width first, then the next width, and
// so on up to the configured maximum length. Within a width segment, the
// slot's zero-based local index is permuted through the seed's Feistel PRP and
// rendered as fixed-width base-N digits over the shuffled alphabet.
func (g *Generator) EncodeSlot(slot int64) (string, error) {
	if g.features != nil {
		if g.features.signatureEnabled {
			return "", ErrIDSignatureKeyRequired
		}
		return g.encodeFeatureSlot(slot)
	}
	if slot < 1 || slot > g.total {
		return "", g.encodeExhaustedError()
	}
	// remaining is the zero-based slot index after skipping all shorter
	// width segments. capacity starts at base^MinLength and grows by base per
	// width.
	remaining := slot - 1
	capacity := int64(1)
	for i := 0; i < g.minLength; i++ {
		capacity *= g.base
	}
	for width := g.minLength; width <= g.maxLength; width++ {
		if remaining < capacity {
			index := g.permuteSlot(remaining, width)
			out := make([]byte, width)
			// Most significant digit first: fill from the right so the
			// short division loop writes digits in order.
			for i := width - 1; i >= 0; i-- {
				out[i] = g.alphabet[index%g.base]
				index /= g.base
			}
			return string(out), nil
		}
		// This width segment is full; move to the next width. Skip the
		// multiply after the final width so capacity can never overflow.
		remaining -= capacity
		if width < g.maxLength {
			capacity *= g.base
		}
	}
	// Unreachable because slot <= g.total, kept as a defensive guard.
	return "", g.encodeExhaustedError()
}

// DecodeSlot reverses [Generator.EncodeSlot] exactly for valid code whose
// length is within the generator's configured MinLength..MaxLength over the
// configured alphabet. It returns [ErrInvalidCode] for wrong lengths,
// characters outside the alphabet, and malformed input. Every successful
// decode yields a slot in [1, TotalSlots] (or [Generator.TotalSlotsBig] when
// the capacity exceeds int64).
//
// Validation checks run in this order and stop at the first failure: length,
// character, checksum (when enabled), readability (when enabled). Invalid
// input returns a *CodeError whose Kind identifies the failing stage with
// legacy-compatible Error() text and errors.Is matches for ErrInvalidCode and
// the kind sentinel. Position is the 1-based byte position, Character is the
// offending byte, and CharacterRune is the decoded UTF-8 rune when applicable.
//
// Invalid-code errors state the allowed length range, the offending
// character/position when applicable, and the full allowed alphabet, so
// callers can tell a user which characters were valid (for example to catch a
// misread look-alike glyph or wrong case).
//
// Because every seed shuffles the same configured characters, a well-formed
// code minted under a different seed is not rejected syntactically; this
// generator decodes it to a different slot (the character order differs).
// Callers that mix seeds must route codes using their component prefix/context
// instead of relying on decode failure; enable the optional short producer
// signature with a distinct producer key per seed/component if cross-seed codes
// must be rejected.
//
// Whitespace is not trimmed; callers that accept untrusted text should apply
// [Normalize] first or use [Validator.ValidateInput].
func (g *Generator) DecodeSlot(code string) (int64, error) {
	if g.features != nil {
		if g.features.signatureEnabled {
			return 0, ErrIDSignatureKeyRequired
		}
		return g.decodeFeatureSlot(code)
	}
	// Reject lengths outside the configured bounds before interface{} arithmetic.
	if len(code) < g.minLength || len(code) > g.maxLength {
		return 0, g.invalidCodeError(code, CodeErrorKindLength, 0, 0,
			"length %d is outside the allowed range %d..%d", len(code), g.minLength, g.maxLength)
	}
	// Parse the code as a base-N integer over the seed-shuffled alphabet.
	// Any character outside this generator's alphabet rejects the code.
	var encoded int64
	for i := 0; i < len(code); i++ {
		pos := strings.IndexByte(g.alphabet, code[i])
		if pos < 0 {
			return 0, g.invalidCodeError(code, CodeErrorKindCharacter, i+1, code[i],
				"character %q at position %d is not in the alphabet", code[i], i+1)
		}
		// Defensive overflow check; validation keeps the slot space within
		// int64, but the guard keeps the function total.
		if encoded > (maxInt64-int64(pos))/g.base {
			return 0, g.invalidCodeError(code, CodeErrorKindExhausted, 0, 0, "code overflows the slot space")
		}
		encoded = encoded*g.base + int64(pos)
	}
	// Compute base^len(code) and reject digits that overflow the width.
	capacity := int64(1)
	for i := 0; i < len(code); i++ {
		if capacity > maxInt64/g.base {
			return 0, g.invalidCodeError(code, CodeErrorKindExhausted, 0, 0, "code overflows the slot space")
		}
		capacity *= g.base
	}
	if encoded >= capacity {
		return 0, g.invalidCodeError(code, CodeErrorKindExhausted, 0, 0, "code overflows the slot space")
	}
	// Invert the Feistel permutation to recover the zero-based local index
	// within this width segment.
	index := g.permuteSlotInverse(encoded, len(code))
	// Subtract the cumulative capacity of all shorter segments to turn the
	// local index back into a global 1-based slot.
	offset := int64(0)
	widthCapacity := int64(1)
	for i := 0; i < g.minLength; i++ {
		widthCapacity *= g.base
	}
	for width := g.minLength; width < len(code); width++ {
		offset += widthCapacity
		widthCapacity *= g.base
	}
	if offset > maxInt64-index {
		return 0, g.invalidCodeError(code, CodeErrorKindExhausted, 0, 0, "code overflows the slot space")
	}
	return offset + index + 1, nil
}

// invalidCodeError wraps [ErrInvalidCode] with a human-actionable explanation
// that includes the configured alphabet, which helps people spot misread
// look-alike characters or wrong capitalization when entering a code. The
// returned *CodeError carries structured kind, position, character, rune, and
// bounds fields while preserving the exact legacy error text and sentinel
// matches.
func (g *Generator) invalidCodeError(code, kind string, position int, character byte, format string, args ...interface{}) error {
	reason := fmt.Sprintf(format, args...)
	cause := fmt.Errorf(
		"%w: %s; allowed characters: %s (length %d..%d, case-sensitive)",
		ErrInvalidCode, reason, g.baseAlphabet, g.minLength, g.maxLength)
	if kind == CodeErrorKindCharacter {
		return newCharacterCodeError(cause, code, g.baseAlphabet, position, character, g.minLength, g.maxLength)
	}
	if kind == CodeErrorKindExhausted {
		return newExhaustedCodeError(cause, g.baseAlphabet, g.minLength, g.maxLength)
	}
	return newCodeError(kind, cause, g.baseAlphabet, g.minLength, g.maxLength)
}

// Normalize returns the canonical comparison form of a code: surrounding
// whitespace is trimmed and case is preserved because the alphabets are
// case-sensitive. It does not validate the code.
func Normalize(code string) string {
	return strings.TrimSpace(code)
}

// ValidCode reports whether code is 4..12 characters from [BaseAlphabet]. It
// is a format-level check for the default alphabet and does not verify that
// code belongs to a particular seed; use [Generator.ValidCode],
// [Validator.Valid], or [Generator.DecodeSlot] for seed-bound validation.
func ValidCode(code string) bool {
	return validAgainst(code, BaseAlphabet, MinLength, MaxLength)
}

// ValidCode reports whether code is within this generator's configured
// MinLength..MaxLength and uses only this generator's seed-shuffled alphabet. Every code for which [Generator.DecodeSlot] succeeds
// satisfies this check, and every code that passes this check decodes to some
// slot in [1, Format().TotalSlots].
//
// For the default alphabet, every shuffled alphabet is a permutation of
// [BaseAlphabet], so this accepts the same strings as the package-level
// [ValidCode]. For a custom alphabet it accepts the corresponding custom
// character set.
//
// This method is seed-bound and requires a Generator. For a seedless format
// check with the same options, use the package-level [ValidateCode] (or
// [ValidateEnhancedCode] for the fixed Enhanced preset); package [ValidCode]
// covers only the Basic default 4..12 format and default alphabet.
func (g *Generator) ValidCode(code string) bool {
	if g.features != nil {
		return g.featureValidCode(code)
	}
	return validAgainst(code, g.alphabet, g.minLength, g.maxLength)
}

// validAgainst checks the shared length bounds and that every byte belongs to
// alphabet. Alphabets are ASCII by construction.
func validAgainst(code, alphabet string, minLength, maxLength int) bool {
	if len(code) < minLength || len(code) > maxLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(alphabet, code[i]) < 0 {
			return false
		}
	}
	return true
}

// Encode is a one-shot convenience wrapper that derives a default-format
// generator from seed and encodes slot. It returns [ErrInvalidSeed] for
// unusable seeds and a *CodeError with Kind [CodeErrorKindExhausted] wrapping
// [ErrExhausted] for out-of-range slots (see [Generator.EncodeSlot]). Reuse a
// [Generator] for repeated calls.
func Encode(seed string, slot int64) (string, error) {
	generator, err := NewChecked(seed)
	if err != nil {
		return "", err
	}
	return generator.EncodeSlot(slot)
}

// Decode is a one-shot convenience wrapper that derives a default-format
// generator from seed and reverse-maps code back to its 1-based slot. It
// returns [ErrInvalidSeed] for unusable seeds and [ErrInvalidCode] when code
// is not valid for that seed's shuffled alphabet. Reuse a [Generator] or
// [Validator] for repeated calls.
func Decode(seed, code string) (int64, error) {
	generator, err := NewChecked(seed)
	if err != nil {
		return 0, err
	}
	return generator.DecodeSlot(code)
}

// EncodeWithAlphabet is a one-shot wrapper for a custom alphabet. An empty
// alphabet selects [BaseAlphabet].
func EncodeWithAlphabet(seed, alphabet string, slot int64) (string, error) {
	generator, err := NewWithAlphabet(seed, alphabet)
	if err != nil {
		return "", err
	}
	return generator.EncodeSlot(slot)
}

// DecodeWithAlphabet is a one-shot reverse lookup for a custom alphabet. An
// empty alphabet selects [BaseAlphabet].
func DecodeWithAlphabet(seed, alphabet, code string) (int64, error) {
	generator, err := NewWithAlphabet(seed, alphabet)
	if err != nil {
		return 0, err
	}
	return generator.DecodeSlot(code)
}

// EncodeWithOptions is a one-shot wrapper for custom alphabet/length or
// feature options. Out-of-range slots return the same *CodeError with Kind
// [CodeErrorKindExhausted] as [Generator.EncodeSlot].
func EncodeWithOptions(seed string, options Options, slot int64) (string, error) {
	generator, err := NewWithOptions(seed, options)
	if err != nil {
		return "", err
	}
	return generator.EncodeSlot(slot)
}

// DecodeWithOptions is a one-shot reverse lookup for custom options.
func DecodeWithOptions(seed string, options Options, code string) (int64, error) {
	generator, err := NewWithOptions(seed, options)
	if err != nil {
		return 0, err
	}
	return generator.DecodeSlot(code)
}

// Validator binds a seed (and alphabet) to validation and reverse lookup. It
// is a thin, immutable, concurrency-safe facade over a [Generator].
type Validator struct {
	generator *Generator
}

// NewValidator creates a validator bound to seed using the default alphabet.
// It returns [ErrInvalidSeed] if seed is empty or whitespace-only.
func NewValidator(seed string) (*Validator, error) {
	validator, err := NewValidatorWithOptions(seed, Options{})
	if err != nil {
		return nil, err
	}
	return validator, nil
}

// NewValidatorWithAlphabet creates a validator bound to seed and a custom
// alphabet. An empty alphabet selects [BaseAlphabet].
func NewValidatorWithAlphabet(seed, alphabet string) (*Validator, error) {
	return NewValidatorWithOptions(seed, Options{Alphabet: alphabet})
}

// NewValidatorWithOptions creates a validator bound to seed and options.
func NewValidatorWithOptions(seed string, options Options) (*Validator, error) {
	generator, err := NewWithOptions(seed, options)
	if err != nil {
		return nil, err
	}
	return &Validator{generator: generator}, nil
}

// Seed returns the seed this validator is bound to.
func (v *Validator) Seed() string {
	return v.generator.Seed()
}

// Alphabet returns the seed-shuffled alphabet accepted by this validator.
func (v *Validator) Alphabet() string {
	return v.generator.Alphabet()
}

// Validate checks code exactly (no trimming) against the configured alphabet
// and reverses it back to its 1-based slot under this validator's seed. It
// returns [ErrInvalidCode] if code has the wrong length or contains a
// character outside the alphabet.
//
// A well-formed code from a different seed with the same alphabet is
// syntactically valid and decodes to a different slot; use component prefixes
// or context to select the owning validator before calling Validate. Enable the
// optional short producer signature with a distinct producer key per
// seed/component when cross-seed codes must be rejected.
func (v *Validator) Validate(code string) (int64, error) {
	return v.generator.DecodeSlot(code)
}

// ValidateInput trims surrounding whitespace from raw input (see [Normalize],
// case is preserved), validates the trimmed code, and reverse-maps it back to
// its 1-based slot. It returns the normalized code alongside the slot; on error
// the returned slot is 0 and the returned code is the normalized candidate that
// failed validation.
func (v *Validator) ValidateInput(input string) (code string, slot int64, err error) {
	code = Normalize(input)
	slot, err = v.generator.DecodeSlot(code)
	if err != nil {
		return code, 0, err
	}
	return code, slot, nil
}

// Valid reports whether code is a valid exact code for this validator's seed
// and alphabet. It is equivalent to Validate(code) succeeding.
func (v *Validator) Valid(code string) bool {
	return v.generator.ValidCode(code)
}

// Component seeds are declared by callers; the generator is seed-agnostic and
// declares no production seeds of its own.

// TotalSlots returns the number of addressable 1-based slots for this
// generator's configured alphabet, length bounds, and optional features.
//
// The result is exact when the capacity fits in int64. When the capacity
// exceeds int64 (for example Enhanced profile lengths up to 16), TotalSlots
// returns 0: use [Generator.TotalSlotsBig], [Generator.TotalSlotsOverflowsInt64],
// [Generator.MaxInt64Slot], or the [Generator.Format] TotalSlotsText /
// [Format.TotalSlotsBig] helpers to obtain the exact capacity, and
// [Generator.EncodeSlotBig]/[Generator.DecodeSlotBig] for the full slot range.
func (g *Generator) TotalSlots() int64 { return g.total }
