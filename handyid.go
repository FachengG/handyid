// Package handyid is the public API surface for HandyID.
//
// The implementation lives in internal/handyid. Existing format v1 APIs are
// preserved; optional features (checksum, readability, corrections, local
// profiles, Structured Seeds, optional Ed25519 signatures, and the optional
// Cryptographic mode) are disabled by default.
package handyid

import (
	"crypto/ed25519"
	"io"
	"math/big"

	core "github.com/FachengG/handyid/internal/handyid"
)

type Int128 = core.Int128

type ChecksumOptions = core.ChecksumOptions
type ChecksumValidation = core.ChecksumValidation
type CorrectionCandidate = core.CorrectionCandidate
type CorrectionOptions = core.CorrectionOptions
type CorrectionResult = core.CorrectionResult
type CorrectionStatus = core.CorrectionStatus
type FeatureToggle = core.FeatureToggle
type Format = core.Format
type FormatValidation = core.FormatValidation
type Generator = core.Generator
type Options = core.Options
type ParseResult = core.ParseResult
type ProfileFile = core.ProfileFile
type ProfileStore = core.ProfileStore
type ReadabilityOptions = core.ReadabilityOptions
type SeedKind = core.SeedKind
type SeedProfile = core.SeedProfile
type SignatureVerification = core.SignatureVerification
type SignatureVerificationState = core.SignatureVerificationState
type StructuredSeed = core.StructuredSeed
type StructuredSeedChecksumConfig = core.StructuredSeedChecksumConfig
type StructuredSeedConfig = core.StructuredSeedConfig
type StructuredSeedCryptographicConfig = core.StructuredSeedCryptographicConfig
type StructuredSeedFeatureToggle = core.StructuredSeedFeatureToggle
type StructuredSeedFeatures = core.StructuredSeedFeatures
type StructuredSeedReadabilityConfig = core.StructuredSeedReadabilityConfig
type StructuredSeedSignatureConfig = core.StructuredSeedSignatureConfig
type SignatureOptions = core.SignatureOptions
type Validator = core.Validator
type VerifiedSignedID = core.VerifiedSignedID

const BaseAlphabet = core.BaseAlphabet
const ChecksumVersion1 = core.ChecksumVersion1
const ChecksumVersionV1 = core.ChecksumVersionV1
const ChecksumWidth = core.ChecksumWidth
const CorrectionInvalidCharacter = core.CorrectionInvalidCharacter
const CorrectionInvalidLength = core.CorrectionInvalidLength
const CorrectionMultipleCandidates = core.CorrectionMultipleCandidates
const CorrectionNoCandidate = core.CorrectionNoCandidate
const CorrectionOpAdjacentSwap = core.CorrectionOpAdjacentSwap
const CorrectionOpDeletion = core.CorrectionOpDeletion
const CorrectionOpInsertion = core.CorrectionOpInsertion
const CorrectionOpNonAdjacentSwap = core.CorrectionOpNonAdjacentSwap
const CorrectionOpSubstitution = core.CorrectionOpSubstitution
const CorrectionUniqueCandidate = core.CorrectionUniqueCandidate
const CorrectionValid = core.CorrectionValid
const CryptographicAlgorithm = core.CryptographicAlgorithm
const CryptographicKeyBytes = core.CryptographicKeyBytes
const CryptographicMinDomain = core.CryptographicMinDomain
const CryptographicRounds = core.CryptographicRounds
const CryptographicSuite = core.CryptographicSuite
const CryptographicTweak = core.CryptographicTweak
const CryptographicVersion = core.CryptographicVersion
const FormatVersion = core.FormatVersion
const MaxLength = core.MaxLength
const MinLength = core.MinLength
const ProfileBasic = core.ProfileBasic
const ProfileCustom = core.ProfileCustom
const ProfileEnhanced = core.ProfileEnhanced
const ProfileSchemaVersionV1 = core.ProfileSchemaVersionV1
const SeedKindLegacy = core.SeedKindLegacy
const SeedKindStructured = core.SeedKindStructured
const SignatureStateInvalid = core.SignatureStateInvalid
const SignatureStateMalformed = core.SignatureStateMalformed
const SignatureStateSignedNotVerified = core.SignatureStateSignedNotVerified
const SignatureStateUnsigned = core.SignatureStateUnsigned
const SignatureStateUnsupportedAlgorithm = core.SignatureStateUnsupportedAlgorithm
const SignatureStateUnsupportedVersion = core.SignatureStateUnsupportedVersion
const SignatureStateValid = core.SignatureStateValid
const StructuredSeedAlgorithm = core.StructuredSeedAlgorithm
const StructuredSeedHKDFInfo = core.StructuredSeedHKDFInfo
const StructuredSeedHKDFSalt = core.StructuredSeedHKDFSalt
const StructuredSeedIdentifier = core.StructuredSeedIdentifier
const StructuredSeedIdentifierPrefix = core.StructuredSeedIdentifierPrefix
const StructuredSeedRandomBytes = core.StructuredSeedRandomBytes
const StructuredSeedSignatureAlgorithm = core.StructuredSeedSignatureAlgorithm
const StructuredSeedSignatureDomain = core.StructuredSeedSignatureDomain
const StructuredSeedSignatureSize = core.StructuredSeedSignatureSize
const StructuredSeedSignatureVersion = core.StructuredSeedSignatureVersion
const StructuredSeedVersion = core.StructuredSeedVersion

const IDSignatureAlgorithm = core.IDSignatureAlgorithm
const IDSignatureVersion = core.IDSignatureVersion
const IDSignatureDomain = core.IDSignatureDomain
const DefaultIDSignatureLength = core.DefaultIDSignatureLength
const MaxIDSignatureLength = core.MaxIDSignatureLength
const MinIDSignatureKeyBytes = core.MinIDSignatureKeyBytes
const SignaturePlacementAfterChecksum = core.SignaturePlacementAfterChecksum
const SignaturePlacementBeforeChecksum = core.SignaturePlacementBeforeChecksum

var ErrCapacityOverflow = core.ErrCapacityOverflow

var ErrChecksumMismatch = core.ErrChecksumMismatch
var ErrChecksumNotEnabled = core.ErrChecksumNotEnabled
var ErrCryptographicDomain = core.ErrCryptographicDomain
var ErrCryptographicSeedRequired = core.ErrCryptographicSeedRequired
var ErrExhausted = core.ErrExhausted
var ErrInvalidAlphabet = core.ErrInvalidAlphabet
var ErrInvalidCharacter = core.ErrInvalidCharacter
var ErrInvalidCode = core.ErrInvalidCode
var ErrInvalidEnhancedProfile = core.ErrInvalidEnhancedProfile
var ErrInvalidLength = core.ErrInvalidLength
var ErrInvalidMasterSeed = core.ErrInvalidMasterSeed
var ErrInvalidPrivateKey = core.ErrInvalidPrivateKey
var ErrInvalidProfile = core.ErrInvalidProfile
var ErrInvalidPublicKey = core.ErrInvalidPublicKey
var ErrInvalidReadability = core.ErrInvalidReadability
var ErrInvalidSeed = core.ErrInvalidSeed
var ErrInvalidStructuredSeed = core.ErrInvalidStructuredSeed
var ErrMalformedSignatureBlock = core.ErrMalformedSignatureBlock
var ErrProfileRequired = core.ErrProfileRequired
var ErrReadabilityCapacity = core.ErrReadabilityCapacity
var ErrReadabilityViolation = core.ErrReadabilityViolation
var ErrSignatureVerificationFailed = core.ErrSignatureVerificationFailed
var ErrInvalidIDSignatureKey = core.ErrInvalidIDSignatureKey
var ErrInvalidIDSignatureLength = core.ErrInvalidIDSignatureLength
var ErrInvalidIDSignaturePlacement = core.ErrInvalidIDSignaturePlacement
var ErrIDSignatureExhausted = core.ErrIDSignatureExhausted
var ErrIDSignatureVerificationFailed = core.ErrIDSignatureVerificationFailed
var ErrSignatureNotEnabled = core.ErrSignatureNotEnabled
var ErrIDSignatureKeyRequired = core.ErrIDSignatureKeyRequired
var ErrStructuredSeedHashMismatch = core.ErrStructuredSeedHashMismatch
var ErrStructuredSeedOptionsConflict = core.ErrStructuredSeedOptionsConflict
var ErrTrustedPublicKeyRequired = core.ErrTrustedPublicKeyRequired
var ErrUnknownFormatVersion = core.ErrUnknownFormatVersion
var ErrUnknownKeyID = core.ErrUnknownKeyID
var ErrUnsupportedChecksumBase = core.ErrUnsupportedChecksumBase
var ErrUnsupportedChecksumVersion = core.ErrUnsupportedChecksumVersion
var ErrUnsupportedCryptographicSuite = core.ErrUnsupportedCryptographicSuite
var ErrUnsupportedEncodingAlgorithm = core.ErrUnsupportedEncodingAlgorithm
var ErrUnsupportedSeedConfigField = core.ErrUnsupportedSeedConfigField
var ErrUnsupportedSeedVersion = core.ErrUnsupportedSeedVersion
var ErrUnsupportedSignatureAlgorithm = core.ErrUnsupportedSignatureAlgorithm
var ErrUnsupportedSignatureVersion = core.ErrUnsupportedSignatureVersion
var TotalSlots = core.TotalSlots

func BasicOptions() Options { return core.BasicOptions() }

func CryptographicOptions() Options { return core.CryptographicOptions() }

func CanonicalStructuredConfig(options Options) (StructuredSeedConfig, error) {
	return core.CanonicalStructuredConfig(options)
}

func CapacityForAlphabet(alphabet string) (int64, error) { return core.CapacityForAlphabet(alphabet) }

func CapacityForOptions(options Options) (int64, error) { return core.CapacityForOptions(options) }

func CapacityForOptionsBig(options Options) (*big.Int, error) {
	return core.CapacityForOptionsBig(options)
}

func Decode(seed string, code string) (int64, error) { return core.Decode(seed, code) }

func DecodeWithAlphabet(seed string, alphabet string, code string) (int64, error) {
	return core.DecodeWithAlphabet(seed, alphabet, code)
}

func DecodeWithOptions(seed string, options Options, code string) (int64, error) {
	return core.DecodeWithOptions(seed, options, code)
}

func Ed25519KeyFingerprint(publicKey ed25519.PublicKey) (string, error) {
	return core.Ed25519KeyFingerprint(publicKey)
}

func Encode(seed string, slot int64) (string, error) { return core.Encode(seed, slot) }

func EncodeEd25519PrivateKey(privateKey ed25519.PrivateKey) (string, error) {
	return core.EncodeEd25519PrivateKey(privateKey)
}

func EncodeEd25519PublicKey(publicKey ed25519.PublicKey) (string, error) {
	return core.EncodeEd25519PublicKey(publicKey)
}

func EncodeWithAlphabet(seed string, alphabet string, slot int64) (string, error) {
	return core.EncodeWithAlphabet(seed, alphabet, slot)
}

func EncodeWithOptions(seed string, options Options, slot int64) (string, error) {
	return core.EncodeWithOptions(seed, options, slot)
}

func EnhancedOptions() Options { return core.EnhancedOptions() }

func FormatV1() Format { return core.FormatV1() }

func GenerateEd25519KeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	return core.GenerateEd25519KeyPair()
}

func GenerateStructuredSeed(options Options) (*StructuredSeed, error) {
	return core.GenerateStructuredSeed(options)
}

func GenerateStructuredSeedString(options Options) (string, error) {
	return core.GenerateStructuredSeedString(options)
}

func ImportStructuredSeed(serialized string) (*StructuredSeed, error) {
	return core.ImportStructuredSeed(serialized)
}

func IsStructuredSeed(value string) bool { return core.IsStructuredSeed(value) }

func LoadSeedProfiles(path string) (*ProfileStore, error) { return core.LoadSeedProfiles(path) }

func LoadSeedProfilesReader(r io.Reader) (*ProfileStore, error) {
	return core.LoadSeedProfilesReader(r)
}

func MigrateLegacySeed(legacySeed string, options Options) (*StructuredSeed, error) {
	return core.MigrateLegacySeed(legacySeed, options)
}

func New(seed string) *Generator { return core.New(seed) }

func NewChecked(seed string) (*Generator, error) { return core.NewChecked(seed) }

func NewValidator(seed string) (*Validator, error) { return core.NewValidator(seed) }

func NewValidatorWithAlphabet(seed string, alphabet string) (*Validator, error) {
	return core.NewValidatorWithAlphabet(seed, alphabet)
}

func NewValidatorWithOptions(seed string, options Options) (*Validator, error) {
	return core.NewValidatorWithOptions(seed, options)
}

func NewWithAlphabet(seed string, alphabet string) (*Generator, error) {
	return core.NewWithAlphabet(seed, alphabet)
}

func NewWithOptions(seed string, options Options) (*Generator, error) {
	return core.NewWithOptions(seed, options)
}

func Normalize(code string) string { return core.Normalize(code) }

func ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error) {
	return core.ParseAndVerifyStructuredSeed(value, publicKey)
}

func ParseEd25519PrivateKey(encoded string) (ed25519.PrivateKey, error) {
	return core.ParseEd25519PrivateKey(encoded)
}

func ParseEd25519PublicKey(encoded string) (ed25519.PublicKey, error) {
	return core.ParseEd25519PublicKey(encoded)
}

func ParseFeatureSettingsJSON(settingsJSON string) (Options, error) {
	return core.ParseFeatureSettingsJSON(settingsJSON)
}

func ParseSeed(value string) (ParseResult, error) { return core.ParseSeed(value) }

func ParseSeedProfiles(data []byte) (*ProfileStore, error) { return core.ParseSeedProfiles(data) }

func ParseStructuredSeed(value string) (*StructuredSeed, error) {
	return core.ParseStructuredSeed(value)
}

func StructureSeed(randomMaterial string, options Options) (*StructuredSeed, error) {
	return core.StructureSeed(randomMaterial, options)
}

func StructureSeedFromMasterSeed(masterSeed []byte, options Options) (*StructuredSeed, error) {
	return core.StructureSeedFromMasterSeed(masterSeed, options)
}

func SuggestCorrections(input string, options CorrectionOptions) (CorrectionResult, error) {
	return core.SuggestCorrections(input, options)
}

func ValidCode(code string) bool { return core.ValidCode(code) }

func ValidateChecksum(code string, options Options) (ChecksumValidation, error) {
	return core.ValidateChecksum(code, options)
}

func ValidateCode(code string, options Options) (FormatValidation, error) {
	return core.ValidateCode(code, options)
}

func ValidateSeed(seed string) error { return core.ValidateSeed(seed) }

func CapacityForOptions128(options Options) (Int128, error) {
	return core.CapacityForOptions128(options)
}
