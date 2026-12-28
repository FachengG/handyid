package handyid

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const (
	// StructuredSeedSignatureAlgorithm is the only supported Structured Seed
	// signature algorithm (standard Ed25519, RFC 8032).
	StructuredSeedSignatureAlgorithm = "ed25519"
	// StructuredSeedSignatureVersion is the canonical Ed25519 signature block
	// format and signing-input version.
	StructuredSeedSignatureVersion = "v1"
	// StructuredSeedSignatureDomain separates HandyID Structured Seed Ed25519
	// signing messages from any other use of the same key.
	StructuredSeedSignatureDomain = "HandyID-StructuredSeed-Ed25519-v1"
	// StructuredSeedSignatureSize is the Ed25519 signature length in bytes.
	StructuredSeedSignatureSize = ed25519.SignatureSize
)

var (
	// ErrInvalidPrivateKey is returned for a malformed Ed25519 private key.
	ErrInvalidPrivateKey = errors.New("handyid: invalid ed25519 private key")
	// ErrInvalidPublicKey is returned for a malformed Ed25519 public key.
	ErrInvalidPublicKey = errors.New("handyid: invalid ed25519 public key")
	// ErrTrustedPublicKeyRequired is returned when verifying a signed
	// Structured Seed without supplying an independently trusted public key.
	ErrTrustedPublicKeyRequired = errors.New("handyid: trusted ed25519 public key is required to verify a signed seed")
	// ErrSignatureVerificationFailed is returned when the Ed25519 signature
	// does not verify under the supplied trusted public key.
	ErrSignatureVerificationFailed = errors.New("handyid: structured seed signature verification failed")
	// ErrUnsupportedSignatureAlgorithm is returned for an unknown signature
	// block algorithm identifier.
	ErrUnsupportedSignatureAlgorithm = errors.New("handyid: unsupported structured seed signature algorithm")
	// ErrUnsupportedSignatureVersion is returned for an unsupported signature
	// block version.
	ErrUnsupportedSignatureVersion = errors.New("handyid: unsupported structured seed signature version")
	// ErrMalformedSignatureBlock is returned for a structurally invalid
	// signature block (bad fields, bad encoding, wrong signature size).
	ErrMalformedSignatureBlock = errors.New("handyid: malformed structured seed signature block")
)

// SignatureVerificationState distinguishes all signature verification cases;
// it is never collapsed into a boolean.
type SignatureVerificationState string

const (
	// SignatureStateUnsigned: the Structured Seed has no signature block.
	SignatureStateUnsigned SignatureVerificationState = "unsigned"
	// SignatureStateSignedNotVerified: the seed is signed but no trusted
	// public key was supplied, so provenance is unverified.
	SignatureStateSignedNotVerified SignatureVerificationState = "signed_not_verified"
	// SignatureStateValid: the signature verified under the trusted key.
	SignatureStateValid SignatureVerificationState = "valid"
	// SignatureStateInvalid: the signature failed verification (wrong key or
	// modified content/metadata).
	SignatureStateInvalid SignatureVerificationState = "invalid"
	// SignatureStateUnsupportedAlgorithm: unsupported signature algorithm.
	SignatureStateUnsupportedAlgorithm SignatureVerificationState = "unsupported_algorithm"
	// SignatureStateUnsupportedVersion: unsupported signature block version.
	SignatureStateUnsupportedVersion SignatureVerificationState = "unsupported_version"
	// SignatureStateMalformed: malformed signature block data.
	SignatureStateMalformed SignatureVerificationState = "malformed"
)

// SignatureVerification is the explicit result of verifying a Structured
// Seed signature. Valid is true only for a verified signature under the
// supplied trusted public key.
type SignatureVerification struct {
	State     SignatureVerificationState `json:"state"`
	Signed    bool                       `json:"signed"`
	Verified  bool                       `json:"verified"`
	Algorithm string                     `json:"algorithm,omitempty"`
	Version   string                     `json:"version,omitempty"`
	KeyID     string                     `json:"key_id,omitempty"`
	Reason    string                     `json:"reason,omitempty"`
}

type structuredSignature struct {
	algorithm string
	version   string
	keyID     string
	signature []byte
}

func (sig *structuredSignature) serialize() string {
	keyIDEncoded := base64.RawURLEncoding.EncodeToString([]byte(sig.keyID))
	sigEncoded := base64.RawURLEncoding.EncodeToString(sig.signature)
	return sig.algorithm + ":" + sig.version + ":" + keyIDEncoded + ":" + sigEncoded
}

func parseSignatureBlock(field string) (*structuredSignature, error) {
	parts := strings.Split(field, ":")
	if len(parts) != 4 {
		return nil, fmt.Errorf("%w: expected algorithm:version:keyid:signature", ErrMalformedSignatureBlock)
	}
	algorithm, version, keyIDEncoded, sigEncoded := parts[0], parts[1], parts[2], parts[3]
	if algorithm != StructuredSeedSignatureAlgorithm {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedSignatureAlgorithm, algorithm)
	}
	if version != StructuredSeedSignatureVersion {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedSignatureVersion, version)
	}
	keyIDBytes, err := base64.RawURLEncoding.DecodeString(keyIDEncoded)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid key ID encoding", ErrMalformedSignatureBlock)
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(sigEncoded)
	if err != nil || len(sigBytes) != StructuredSeedSignatureSize {
		return nil, fmt.Errorf("%w: signature must decode to exactly %d bytes",
			ErrMalformedSignatureBlock, StructuredSeedSignatureSize)
	}
	return &structuredSignature{
		algorithm: algorithm,
		version:   version,
		keyID:     string(keyIDBytes),
		signature: append([]byte(nil), sigBytes...),
	}, nil
}

func validateSignatureBlock(sig *structuredSignature) error {
	if sig == nil {
		return nil
	}
	if sig.algorithm != StructuredSeedSignatureAlgorithm {
		return fmt.Errorf("%w: %q", ErrUnsupportedSignatureAlgorithm, sig.algorithm)
	}
	if sig.version != StructuredSeedSignatureVersion {
		return fmt.Errorf("%w: %q", ErrUnsupportedSignatureVersion, sig.version)
	}
	if len(sig.signature) != StructuredSeedSignatureSize {
		return fmt.Errorf("%w: signature must be exactly %d bytes",
			ErrMalformedSignatureBlock, StructuredSeedSignatureSize)
	}
	return nil
}

func appendLengthPrefixed(dst, value []byte) []byte {
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	dst = append(dst, length[:]...)
	dst = append(dst, value...)
	return dst
}

// ed25519SigningMessage builds the unambiguous canonical signing input:
//
//	domain separator bytes
//	|| u32be(len(algorithm)) || algorithm
//	|| u32be(len(version))   || version
//	|| u32be(len(keyID))     || keyID bytes
//	|| u32be(len(core))      || canonical 4-field core bytes
//
// The 64-byte signature itself is excluded. The SHA-256 digest is part of the
// signed core, and all signature metadata is bound to the signature.
func ed25519SigningMessage(core, algorithm, version, keyID string) []byte {
	message := make([]byte, 0, len(StructuredSeedSignatureDomain)+len(core)+len(keyID)+64)
	message = append(message, []byte(StructuredSeedSignatureDomain)...)
	message = appendLengthPrefixed(message, []byte(algorithm))
	message = appendLengthPrefixed(message, []byte(version))
	message = appendLengthPrefixed(message, []byte(keyID))
	message = appendLengthPrefixed(message, []byte(core))
	return message
}

// HasSignature reports whether this Structured Seed carries an Ed25519
// signature block.
func (s *StructuredSeed) HasSignature() bool {
	return s != nil && s.signature != nil
}

// SignatureAlgorithm returns "ed25519" for signed seeds, else "".
func (s *StructuredSeed) SignatureAlgorithm() string {
	if !s.HasSignature() {
		return ""
	}
	return s.signature.algorithm
}

// SignatureVersion returns the signature block version ("v1"), else "".
func (s *StructuredSeed) SignatureVersion() string {
	if !s.HasSignature() {
		return ""
	}
	return s.signature.version
}

// SignatureKeyID returns the optional Key ID bound into a signed Structured
// Seed (it is a lookup aid, never proof of trust).
func (s *StructuredSeed) SignatureKeyID() string {
	if !s.HasSignature() {
		return ""
	}
	return s.signature.keyID
}

// SignatureBytes returns a copy of the 64-byte Ed25519 signature, or nil.
func (s *StructuredSeed) SignatureBytes() []byte {
	if !s.HasSignature() {
		return nil
	}
	return append([]byte(nil), s.signature.signature...)
}

func (s *StructuredSeed) unsignedCore() string {
	if s == nil {
		return ""
	}
	parts := strings.Split(s.serialized, ".")
	if len(parts) >= 4 {
		return strings.Join(parts[:4], ".")
	}
	return s.serialized
}

func (s *StructuredSeed) inspectionSignatureStatus() string {
	if !s.HasSignature() {
		return string(SignatureStateUnsigned)
	}
	return string(SignatureStateSignedNotVerified)
}

// GenerateEd25519KeyPair generates a standard Ed25519 key pair using the
// operating system CSPRNG. The private key is returned only to the caller and
// is never stored in a Structured Seed.
func GenerateEd25519KeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("handyid: generate ed25519 key pair: %w", err)
	}
	return publicKey, privateKey, nil
}

// EncodeEd25519PublicKey encodes a 32-byte Ed25519 public key as canonical
// unpadded base64url for export/distribution.
func EncodeEd25519PublicKey(publicKey ed25519.PublicKey) (string, error) {
	if err := validateEd25519PublicKey(publicKey); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(publicKey), nil
}

// ParseEd25519PublicKey decodes an exported canonical base64url public key.
func ParseEd25519PublicKey(encoded string) (ed25519.PublicKey, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(decoded) != ed25519.PublicKeySize {
		return nil, ErrInvalidPublicKey
	}
	publicKey := ed25519.PublicKey(append([]byte(nil), decoded...))
	if err := validateEd25519PublicKey(publicKey); err != nil {
		return nil, err
	}
	return publicKey, nil
}

// EncodeEd25519PrivateKey encodes a 64-byte Ed25519 private key as canonical
// base64url. This is an explicitly security-sensitive operation: never embed
// the result in exported Structured Seeds or log it.
func EncodeEd25519PrivateKey(privateKey ed25519.PrivateKey) (string, error) {
	if err := validateEd25519PrivateKey(privateKey); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(privateKey), nil
}

// ParseEd25519PrivateKey decodes a 64-byte Ed25519 private key (base64url).
func ParseEd25519PrivateKey(encoded string) (ed25519.PrivateKey, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(decoded) != ed25519.PrivateKeySize {
		return nil, ErrInvalidPrivateKey
	}
	privateKey := ed25519.PrivateKey(append([]byte(nil), decoded...))
	if err := validateEd25519PrivateKey(privateKey); err != nil {
		return nil, err
	}
	return privateKey, nil
}

// Ed25519KeyFingerprint returns a deterministic public-key fingerprint usable
// as an optional Key ID lookup aid: "ed25519:" + base64url(SHA-256(publicKey)).
// It identifies a key but does not establish trust or real-world identity.
func Ed25519KeyFingerprint(publicKey ed25519.PublicKey) (string, error) {
	if err := validateEd25519PublicKey(publicKey); err != nil {
		return "", err
	}
	digest := sha256.Sum256(publicKey)
	return StructuredSeedSignatureAlgorithm + ":" + base64.RawURLEncoding.EncodeToString(digest[:]), nil
}

func validateEd25519PublicKey(publicKey ed25519.PublicKey) error {
	if len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidPublicKey, len(publicKey), ed25519.PublicKeySize)
	}
	return nil
}

func validateEd25519PrivateKey(privateKey ed25519.PrivateKey) error {
	if len(privateKey) != ed25519.PrivateKeySize {
		return fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidPrivateKey, len(privateKey), ed25519.PrivateKeySize)
	}
	derived := ed25519.NewKeyFromSeed(privateKey[:ed25519.SeedSize])
	if !bytes.Equal(derived, privateKey) {
		return fmt.Errorf("%w: key does not match its seed", ErrInvalidPrivateKey)
	}
	return nil
}

// SignEd25519 returns a copy of this Structured Seed with an appended Ed25519
// signature block signed by privateKey. keyID is metadata bound into the
// signing input (use Ed25519KeyFingerprint as a lookup aid if desired).
// Signing never changes the Master Seed, configuration, SHA-256 digest, or
// generated IDs. If the seed already has a signature it is replaced.
//
// An empty keyID is accepted for backward compatibility with the v1 signature
// block format, but a non-empty Key ID is recommended for lookup/diagnostics;
// see [StructuredSeed.SignEd25519WithKeyPair] for automatic fingerprint
// derivation, and note that [GenerateSignedStructuredSeedWithKey] rejects an
// empty keyID.
func (s *StructuredSeed) SignEd25519(privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error) {
	if err := s.Verify(); err != nil {
		return nil, err
	}
	if err := validateEd25519PrivateKey(privateKey); err != nil {
		return nil, err
	}
	core := s.unsignedCore()
	algorithm := StructuredSeedSignatureAlgorithm
	version := StructuredSeedSignatureVersion
	message := ed25519SigningMessage(core, algorithm, version, keyID)
	signature := ed25519.Sign(privateKey, message)
	if len(signature) != StructuredSeedSignatureSize {
		return nil, ErrMalformedSignatureBlock
	}
	sig := &structuredSignature{
		algorithm: algorithm,
		version:   version,
		keyID:     keyID,
		signature: append([]byte(nil), signature...),
	}
	return &StructuredSeed{
		randomMaterial: append([]byte(nil), s.randomMaterial...),
		config:         s.config,
		hash:           s.hash,
		signature:      sig,
		serialized:     core + "." + sig.serialize(),
	}, nil
}

// RemoveSignature returns an unsigned copy of this Structured Seed when it is
// signed. The Master Seed, configuration, SHA-256 digest, and generated IDs
// are unchanged. This explicit operation removes provenance proof; callers
// should warn users before saving the unsigned result.
func (s *StructuredSeed) RemoveSignature() (*StructuredSeed, error) {
	if s == nil {
		return nil, ErrInvalidStructuredSeed
	}
	if err := s.Verify(); err != nil {
		return nil, err
	}
	if s.signature == nil {
		return s, nil
	}
	core := s.unsignedCore()
	return &StructuredSeed{
		randomMaterial: append([]byte(nil), s.randomMaterial...),
		config:         s.config,
		hash:           s.hash,
		serialized:     core,
	}, nil
}

// VerifySignature verifies the optional Ed25519 signature block using an
// independently trusted public key.
//
// States:
//   - unsigned seed: State unsigned, Verified=false, error nil.
//   - signed seed with no public key: State signed_not_verified,
//     Verified=false, error ErrTrustedPublicKeyRequired.
//   - malformed public key: State invalid, error ErrInvalidPublicKey.
//   - valid signature: State valid, Verified=true, error nil.
//   - invalid signature / wrong key / tampered metadata or content: State
//     invalid, Verified=false, error ErrSignatureVerificationFailed.
//
// Unsigned seeds are never rejected merely for being unsigned, and invalid or
// unsupported signatures are never downgraded to unsigned.
func (s *StructuredSeed) VerifySignature(publicKey ed25519.PublicKey) (SignatureVerification, error) {
	if err := s.Verify(); err != nil {
		return SignatureVerification{State: SignatureStateMalformed, Reason: err.Error()}, err
	}
	if s.signature == nil {
		return SignatureVerification{State: SignatureStateUnsigned, Signed: false, Verified: false}, nil
	}
	result := SignatureVerification{
		State:     SignatureStateSignedNotVerified,
		Signed:    true,
		Verified:  false,
		Algorithm: s.signature.algorithm,
		Version:   s.signature.version,
		KeyID:     s.signature.keyID,
	}
	if len(publicKey) == 0 {
		result.Reason = "trusted public key was not provided; provenance is not verified"
		return result, ErrTrustedPublicKeyRequired
	}
	if err := validateEd25519PublicKey(publicKey); err != nil {
		result.State = SignatureStateInvalid
		result.Reason = err.Error()
		return result, err
	}
	core := s.unsignedCore()
	message := ed25519SigningMessage(core, s.signature.algorithm, s.signature.version, s.signature.keyID)
	if !ed25519.Verify(publicKey, message, s.signature.signature) {
		result.State = SignatureStateInvalid
		result.Reason = "signature does not match trusted public key and signed content"
		return result, ErrSignatureVerificationFailed
	}
	result.State = SignatureStateValid
	result.Verified = true
	result.Reason = "signature verified with trusted public key"
	return result, nil
}

// ParseAndVerifyStructuredSeed parses a Structured Seed and returns its
// explicit signature verification result. Unsigned seeds return the unsigned
// state; signed seeds require a trusted public key (otherwise
// ErrTrustedPublicKeyRequired), and invalid signatures return
// ErrSignatureVerificationFailed.
func ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error) {
	seed, err := ParseStructuredSeed(value)
	if err != nil {
		return nil, SignatureVerification{State: SignatureStateMalformed, Reason: err.Error()}, err
	}
	verification, err := seed.VerifySignature(publicKey)
	return seed, verification, err
}
