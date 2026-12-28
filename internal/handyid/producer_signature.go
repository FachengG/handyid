package handyid

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
)

// Short producer signature (tag) constants. A signed ID appends or inserts a
// fixed-length tag relative to the optional checksum according to the
// configured placement:
//
//	unid + checksum + tag   (placement after_checksum, default)
//	unid + tag + checksum   (placement before_checksum)
//	unid + tag              (no checksum)
//
// Both checksum and signature are computed from the unid characters only, so
// their values are independent of placement and of each other. The signature
// tag is a bucket of a keyed HMAC-SHA-256 hash ring:
//
//	start = HMAC-SHA-256(key, domain || ... || unid) mod base^length
//	index = start mod C
//	tag   = Unrank_C(index)
//
// C is the exact number of readability-valid length-N tag strings that make the
// complete final generated ID valid under the configured layout, prefix state,
// fixed trailing checksum (when placed after the tag), boundaries, occurrences,
// forbidden patterns, and tag-internal adjacency. Mapping the hash-ring bucket
// through rank/unrank skips every invalid position globally (no brute-force
// scan). Verification repeats the same deterministic calculation from the key,
// unid, and configuration and compares the tag in constant time; no database is
// needed.
const (
	IDSignatureAlgorithm = "hmac-sha256-hash-ring-v1"
	IDSignatureVersion   = 1
	IDSignatureDomain    = "HandyID-ShortIDSignature-v1"

	SignaturePlacementAfterChecksum  = "after_checksum"
	SignaturePlacementBeforeChecksum = "before_checksum"

	DefaultIDSignatureLength = 4
	MaxIDSignatureLength     = 32
	MinIDSignatureKeyBytes   = 16
)

// Security strength: tag entropy is min(256, log2(C)) where C <= base^length
// (bounded by readability-valid suffixes). The default length 4 (base 20:
// at most 20^4 = 160,000 buckets, ~17.3 bits) is only a lightweight
// provenance/source check for online verification with strict attempt limits;
// it is NOT safe for offline verification. For adequate offline brute-force
// resistance require at least 128 bits, i.e. length >= ceil(128/log2(base))
// (default base 20 needs length 30; 20^30 is ~129.7 bits; max length 32
// reaches ~138.3 bits at base 20, so alphabets of size >= 16 can reach 128
// bits within the supported range). Defending against online attacks remains a
// separate rate-limiting/banning concern.

var (
	// ErrInvalidIDSignatureKey is returned when the short-signature key is
	// missing or shorter than MinIDSignatureKeyBytes.
	ErrInvalidIDSignatureKey = errors.New("handyid: invalid short ID signature key")
	// ErrInvalidIDSignatureLength is returned for an unsupported short
	// signature length.
	ErrInvalidIDSignatureLength = errors.New("handyid: invalid short ID signature length")
	// ErrIDSignatureExhausted is returned when the configured readability
	// rules leave zero valid signature suffixes for the requested length.
	ErrIDSignatureExhausted = errors.New("handyid: short ID signature has no readable suffix")
	// ErrIDSignatureVerificationFailed is returned when a signed ID does not
	// verify under the supplied key and configuration.
	ErrIDSignatureVerificationFailed = errors.New("handyid: short ID signature verification failed")
)

// VerifiedSignedID is the result of verifying and decoding a signed ID.
type VerifiedSignedID struct {
	// Code is the complete final signed ID in the configured layout.
	Code string
	// Unid is the encoded data part (without checksum or signature).
	Unid string
	// Checksum is the checksum character (empty when checksum is disabled).
	Checksum string
	// Core is the canonical unsigned core: unid + checksum (if enabled).
	Core string
	// Tag is the short signature suffix.
	Tag string
	// Slot is the recovered 1-based slot.
	Slot *big.Int
}

func validateIDSignatureKey(key []byte) error {
	if len(key) < MinIDSignatureKeyBytes {
		return fmt.Errorf("%w: need at least %d bytes (got %d)",
			ErrInvalidIDSignatureKey, MinIDSignatureKeyBytes, len(key))
	}
	return nil
}

func (g *Generator) requireSignatureFeature() (SignatureOptions, error) {
	if g.features == nil || !g.features.signatureEnabled {
		return SignatureOptions{}, ErrSignatureNotEnabled
	}
	return g.features.signatureOptions, nil
}

func (g *Generator) idSignatureRing(length int) *big.Int {
	return new(big.Int).Exp(big.NewInt(g.base), big.NewInt(int64(length)), nil)
}

func (g *Generator) idSignatureStartBucket(unid string, key []byte, length int, ring *big.Int) *big.Int {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(IDSignatureDomain))
	mac.Write([]byte{0})
	mac.Write([]byte(IDSignatureAlgorithm))
	mac.Write([]byte{0})
	mac.Write([]byte{byte(IDSignatureVersion)})
	mac.Write([]byte{byte(length)})
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(unid)))
	mac.Write(lenBuf[:])
	mac.Write([]byte(unid))
	digest := mac.Sum(nil)
	bucket := new(big.Int).SetBytes(digest)
	return bucket.Mod(bucket, ring)
}

func (g *Generator) encodeIDSignatureBucket(bucket *big.Int, length int) string {
	value := new(big.Int).Set(bucket)
	out := make([]byte, length)
	bigBase := big.NewInt(g.base)
	remainder := new(big.Int)
	for i := length - 1; i >= 0; i-- {
		value.QuoRem(value, bigBase, remainder)
		out[i] = g.baseAlphabet[remainder.Int64()]
	}
	return string(out)
}

func (g *Generator) validWholeIDForSignature(code string) error {
	if g.features != nil && g.features.readability != nil {
		return g.features.readability.checkWholeIDString(code)
	}
	for i := 0; i < len(code); i++ {
		if indexOfByte(g.baseAlphabet, code[i]) < 0 {
			return fmt.Errorf("%w: character %q is outside the alphabet", ErrInvalidCharacter, code[i])
		}
	}
	return nil
}

// signatureTagForLayout derives the readable tag for unid under the generator's
// configured signature placement. checksum is the checksum character (empty if
// checksum is disabled).
func (g *Generator) signatureTagForLayout(unid, checksum string, key []byte, length int, ring *big.Int) (string, error) {
	rawBucket := g.idSignatureStartBucket(unid, key, length, ring)
	if g.features == nil || g.features.readability == nil {
		return g.encodeIDSignatureBucket(rawBucket, length), nil
	}
	placement := g.features.signatureOptions.Placement
	prefix := unid
	tail := ""
	if placement == SignaturePlacementAfterChecksum {
		prefix = unid + checksum
	} else {
		tail = checksum
	}
	plan := g.features.readability
	cont := newReadabilityContinuationWithTail(plan, tail)
	st, err := cont.stateAfterString(prefix)
	if err != nil {
		return "", err
	}
	total := cont.count(length, st)
	if total.Sign() == 0 {
		return "", fmt.Errorf("%w: no readable signature suffix of length %d for layout %s",
			ErrIDSignatureExhausted, length, placement)
	}
	index := new(big.Int).Mod(rawBucket, total)
	return cont.unrank(index, length, g.baseAlphabet, st)
}

func (g *Generator) splitCoreUnidChecksum(core string) (string, string, error) {
	if g.features == nil {
		return core, "", nil
	}
	if g.features.checksumEnabled {
		if len(core) < 2 {
			return "", "", fmt.Errorf("%w: checksum-enabled core is too short", ErrInvalidLength)
		}
		return core[:len(core)-1], core[len(core)-1:], nil
	}
	return core, "", nil
}

func (g *Generator) assembleSignedID(unid, checksum, tag string) string {
	if g.features != nil && g.features.signatureOptions.Placement == SignaturePlacementBeforeChecksum && checksum != "" {
		return unid + tag + checksum
	}
	return unid + checksum + tag
}

func (g *Generator) parseSignedID(code string) (unid, checksum, tag string, err error) {
	layout, err := g.requireSignatureFeature()
	if err != nil {
		return "", "", "", err
	}
	n := layout.Length
	overhead := n
	checksumEnabled := g.features != nil && g.features.checksumEnabled
	if checksumEnabled {
		overhead++
	}
	if len(code) <= overhead {
		return "", "", "", ErrIDSignatureVerificationFailed
	}
	unidLen := len(code) - overhead
	beforeChecksum := checksumEnabled && layout.Placement == SignaturePlacementBeforeChecksum
	if beforeChecksum {
		return code[:unidLen], code[unidLen+n:], code[unidLen : unidLen+n], nil
	}
	unid = code[:unidLen]
	if checksumEnabled {
		checksum = code[unidLen : unidLen+1]
		tag = code[unidLen+1:]
	} else {
		tag = code[unidLen:]
	}
	return unid, checksum, tag, nil
}

func (g *Generator) appendIDSignature(core string, key []byte, layout SignatureOptions) (string, error) {
	if err := validateIDSignatureKey(key); err != nil {
		return "", err
	}
	unid, checksum, err := g.splitCoreUnidChecksum(core)
	if err != nil {
		return "", err
	}
	ring := g.idSignatureRing(layout.Length)
	tag, err := g.signatureTagForLayout(unid, checksum, key, layout.Length, ring)
	if err != nil {
		return "", err
	}
	final := g.assembleSignedID(unid, checksum, tag)
	if err := g.validWholeIDForSignature(final); err != nil {
		return "", fmt.Errorf("%w: %s", ErrIDSignatureExhausted, err.Error())
	}
	return final, nil
}

// SignSlot encodes slot and returns the final signed ID using the signature
// layout configured in Options.Signature. Checksum (if enabled) and signature
// are computed from the unid data part only. The complete final ID in the
// configured layout satisfies all configured readability rules; if no valid
// tag suffix exists for the configured length it returns ErrIDSignatureExhausted.
// Slots below 1 or above the configured capacity return a *CodeError with Kind
// CodeErrorKindExhausted wrapping ErrExhausted; encode-path exhausted errors do
// not match ErrInvalidCode.
func (g *Generator) SignSlot(slot int64, key []byte) (string, error) {
	if slot < 1 {
		return "", g.encodeExhaustedError()
	}
	return g.SignSlotBig(big.NewInt(slot), key)
}

// SignSlotBig is the arbitrary-precision form of SignSlot.
func (g *Generator) SignSlotBig(slot *big.Int, key []byte) (string, error) {
	layout, err := g.requireSignatureFeature()
	if err != nil {
		return "", err
	}
	if err := validateIDSignatureKey(key); err != nil {
		return "", err
	}
	core, err := g.encodeSlotBigInternal(slot)
	if err != nil {
		return "", err
	}
	return g.appendIDSignature(core, key, layout)
}

// VerifySignedID verifies a signed ID in the configured layout using the shared
// producer key, validates the complete final ID against all readability rules,
// and recovers the slot.
func (g *Generator) VerifySignedID(code string, key []byte) (*VerifiedSignedID, error) {
	layout, err := g.requireSignatureFeature()
	if err != nil {
		return nil, err
	}
	if err := validateIDSignatureKey(key); err != nil {
		return nil, err
	}
	unid, checksum, tag, err := g.parseSignedID(code)
	if err != nil {
		return nil, err
	}
	core := unid + checksum
	slot, err := g.decodeSlotBigInternal(core)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid core ID: %s", ErrIDSignatureVerificationFailed, err.Error())
	}
	if err := g.validWholeIDForSignature(code); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrIDSignatureVerificationFailed, err.Error())
	}
	ring := g.idSignatureRing(layout.Length)
	expectedTag, err := g.signatureTagForLayout(unid, checksum, key, layout.Length, ring)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrIDSignatureVerificationFailed, err.Error())
	}
	if subtle.ConstantTimeCompare([]byte(tag), []byte(expectedTag)) != 1 {
		return nil, ErrIDSignatureVerificationFailed
	}
	return &VerifiedSignedID{
		Code:     code,
		Unid:     unid,
		Checksum: checksum,
		Core:     core,
		Tag:      tag,
		Slot:     slot,
	}, nil
}

// DecodeSignedSlot verifies a signed ID and returns its int64 slot.
func (g *Generator) DecodeSignedSlot(code string, key []byte) (int64, error) {
	result, err := g.VerifySignedID(code, key)
	if err != nil {
		return 0, err
	}
	if !result.Slot.IsInt64() {
		return 0, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
	}
	return result.Slot.Int64(), nil
}

// DecodeSignedSlotBig verifies a signed ID and returns its arbitrary-precision
// slot.
func (g *Generator) DecodeSignedSlotBig(code string, key []byte) (*big.Int, error) {
	result, err := g.VerifySignedID(code, key)
	if err != nil {
		return nil, err
	}
	return new(big.Int).Set(result.Slot), nil
}
