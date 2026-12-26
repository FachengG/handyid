package handyid_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestEd25519KeyGenerationAndExportImport(t *testing.T) {
	pub, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if len(pub) != ed25519.PublicKeySize || len(priv) != ed25519.PrivateKeySize {
		t.Fatalf("key sizes = %d/%d", len(pub), len(priv))
	}
	pubText, err := EncodeEd25519PublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	parsedPub, err := ParseEd25519PublicKey(pubText)
	if err != nil || string(parsedPub) != string(pub) {
		t.Fatalf("public key roundtrip: %v", err)
	}
	privText, err := EncodeEd25519PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	parsedPriv, err := ParseEd25519PrivateKey(privText)
	if err != nil || string(parsedPriv) != string(priv) {
		t.Fatalf("private key roundtrip: %v", err)
	}
	fp1, err := Ed25519KeyFingerprint(pub)
	if err != nil || !strings.HasPrefix(fp1, "ed25519:") {
		t.Fatalf("fingerprint = %q, %v", fp1, err)
	}
	otherKey2, _, _ := GenerateEd25519KeyPair()
	fp2, _ := Ed25519KeyFingerprint(otherKey2)
	if fp1 == fp2 {
		t.Fatal("different keys produced the same fingerprint")
	}
	if _, err := ParseEd25519PublicKey("not-a-key"); !errors.Is(err, ErrInvalidPublicKey) {
		t.Fatalf("bad public key error = %v", err)
	}
	if _, err := ParseEd25519PrivateKey(base64.RawURLEncoding.EncodeToString(make([]byte, 16))); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("short private key error = %v", err)
	}
	if _, err := EncodeEd25519PublicKey(ed25519.PublicKey{1, 2}); !errors.Is(err, ErrInvalidPublicKey) {
		t.Fatalf("short encode public key error = %v", err)
	}
	if _, err := EncodeEd25519PrivateKey(ed25519.PrivateKey{1, 2}); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("short encode private key error = %v", err)
	}
}

func TestEd25519StructuredSeedSigningAndVerification(t *testing.T) {
	pub, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	wrongPub, _, _ := GenerateEd25519KeyPair()
	base, err := StructureSeed("0123456789abcdef", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if base.HasSignature() {
		t.Fatal("new Structured Seed must be unsigned by default")
	}
	if strings.Count(base.String(), ".") != 3 {
		t.Fatalf("unsigned seed must have exactly 4 fields, got %q", base.String())
	}
	// Unsigned verification is not an error and reports unsigned.
	if res, err := base.VerifySignature(pub); err != nil || res.State != SignatureStateUnsigned || res.Verified || res.Signed {
		t.Fatalf("unsigned verify = %+v, %v", res, err)
	}
	if res, err := base.VerifySignature(nil); err != nil || res.State != SignatureStateUnsigned {
		t.Fatalf("unsigned verify nil key = %+v, %v", res, err)
	}
	// Signing is an explicit independent operation.
	keyID, _ := Ed25519KeyFingerprint(pub)
	signed, err := base.SignEd25519(priv, keyID)
	if err != nil {
		t.Fatal(err)
	}
	if !signed.HasSignature() || signed.SignatureAlgorithm() != "ed25519" ||
		signed.SignatureVersion() != "v1" || signed.SignatureKeyID() != keyID ||
		len(signed.SignatureBytes()) != 64 {
		t.Fatalf("signed metadata = alg %q ver %q keyID %q siglen %d",
			signed.SignatureAlgorithm(), signed.SignatureVersion(), signed.SignatureKeyID(),
			len(signed.SignatureBytes()))
	}
	// Signing never changes master seed, configuration, hash, or IDs.
	if string(signed.MasterSeed()) != string(base.MasterSeed()) ||
		signed.Hash() != base.Hash() ||
		signed.Configuration().Profile != base.Configuration().Profile {
		t.Fatal("signing changed Master Seed, hash, or configuration")
	}
	genBase, err := base.Generator()
	if err != nil {
		t.Fatal(err)
	}
	genSigned, err := signed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 8001, 123456} {
		a, _ := genBase.EncodeSlot(slot)
		b, err := genSigned.EncodeSlot(slot)
		if err != nil || a != b {
			t.Fatalf("signing changed ID at slot %d: %q vs %q (%v)", slot, a, b, err)
		}
	}
	// Private key is never present in the exported signed seed.
	privText, _ := EncodeEd25519PrivateKey(priv)
	if strings.Contains(signed.String(), privText) || strings.Contains(signed.String(), string(priv)) {
		t.Fatal("private key leaked into exported Structured Seed")
	}
	// Signed seed remains recognizable/parseable without a public key.
	serialized := signed.String()
	parts := strings.Split(serialized, ".")
	if len(parts) != 5 || !strings.HasPrefix(parts[4], "ed25519:v1:") {
		t.Fatalf("signed seed fields = %v", parts)
	}
	parsed, err := ParseStructuredSeed(serialized)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.HasSignature() {
		t.Fatal("signature lost in parse")
	}
	// With no trusted public key: signed but not verified.
	if res, err := parsed.VerifySignature(nil); !errors.Is(err, ErrTrustedPublicKeyRequired) ||
		res.State != SignatureStateSignedNotVerified || !res.Signed || res.Verified {
		t.Fatalf("signed without key = %+v, %v", res, err)
	}
	// Valid verification.
	if res, err := parsed.VerifySignature(pub); err != nil || res.State != SignatureStateValid || !res.Verified || res.KeyID != keyID {
		t.Fatalf("valid verify = %+v, %v", res, err)
	}
	// Wrong key fails explicitly; never downgraded to unsigned.
	if res, err := parsed.VerifySignature(wrongPub); !errors.Is(err, ErrSignatureVerificationFailed) ||
		res.State != SignatureStateInvalid || res.Verified || !res.Signed {
		t.Fatalf("wrong key verify = %+v, %v", res, err)
	}
	if _, _, err := ParseAndVerifyStructuredSeed(serialized, wrongPub); !errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("ParseAndVerify wrong key = %v", err)
	}
	if _, res, err := ParseAndVerifyStructuredSeed(serialized, pub); err != nil || res.State != SignatureStateValid {
		t.Fatalf("ParseAndVerify valid = %+v, %v", res, err)
	}
	if res, err := parsed.VerifySignature(ed25519.PublicKey{1, 2}); !errors.Is(err, ErrInvalidPublicKey) || res.Verified {
		t.Fatalf("malformed public key verify = %+v, %v", res, err)
	}
	// Signing with a different key does not alter IDs or config.
	otherKey2, signingKey2, _ := GenerateEd25519KeyPair()
	signed2, err := base.SignEd25519(signingKey2, "")
	if err != nil {
		t.Fatal(err)
	}
	genSigned2, _ := signed2.Generator()
	code2, _ := genSigned2.EncodeSlot(42)
	code1, _ := genBase.EncodeSlot(42)
	if code1 != code2 {
		t.Fatal("changing signing key changed generated ID")
	}
	if res, err := signed2.VerifySignature(otherKey2); err != nil || res.State != SignatureStateValid {
		t.Fatalf("resigned verify = %+v, %v", res, err)
	}
	if res, _ := signed2.VerifySignature(pub); res.Verified {
		t.Fatal("old public key verified new signature")
	}
	// Re-sign replaces signature.
	resigned, err := signed.SignEd25519(signingKey2, "")
	if err != nil {
		t.Fatal(err)
	}
	if res, err := resigned.VerifySignature(otherKey2); err != nil || !res.Verified {
		t.Fatalf("re-signed verify = %+v, %v", res, err)
	}
	// Explicit removal of signature returns identical unsigned core/IDs.
	removed, err := signed.RemoveSignature()
	if err != nil {
		t.Fatal(err)
	}
	if removed.HasSignature() || removed.String() != base.String() || removed.Hash() != base.Hash() {
		t.Fatal("removing signature changed unsigned core")
	}
	// A later signature on unsigned seed remains possible.
	if _, err := base.SignEd25519(priv, ""); err != nil {
		t.Fatalf("signing unsigned base: %v", err)
	}
}

func TestEd25519SignatureTamperingAndMalformedBlocks(t *testing.T) {
	pub, priv, _ := GenerateEd25519KeyPair()
	base, err := StructureSeed("0123456789abcdef", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	signed, err := base.SignEd25519(priv, "device-key-1")
	if err != nil {
		t.Fatal(err)
	}
	serialized := signed.String()
	parts := strings.Split(serialized, ".")
	if len(parts) != 5 {
		t.Fatalf("fields = %d", len(parts))
	}
	// Modifying key ID metadata invalidates the signature.
	blockParts := strings.Split(parts[4], ":")
	if len(blockParts) != 4 {
		t.Fatalf("block = %q", parts[4])
	}
	tamperedKeyID := append([]string{}, parts...)
	blockParts[2] = base64.RawURLEncoding.EncodeToString([]byte("device-key-2"))
	tamperedKeyID[4] = strings.Join(blockParts, ":")
	tamperedSeed, err := ParseStructuredSeed(strings.Join(tamperedKeyID, "."))
	if err != nil {
		t.Fatalf("tampered key ID parse: %v", err)
	}
	if res, err := tamperedSeed.VerifySignature(pub); !errors.Is(err, ErrSignatureVerificationFailed) ||
		res.State != SignatureStateInvalid || res.KeyID != "device-key-2" {
		t.Fatalf("tampered key ID verify = %+v, %v", res, err)
	}
	// Unsupported signature version / algorithm / malformed block rejected.
	unsupportedVersion := append([]string{}, parts...)
	bp := strings.Split(parts[4], ":")
	bp[1] = "v9"
	unsupportedVersion[4] = strings.Join(bp, ":")
	if _, err := ParseStructuredSeed(strings.Join(unsupportedVersion, ".")); !errors.Is(err, ErrUnsupportedSignatureVersion) {
		t.Fatalf("unsupported signature version error = %v", err)
	}
	unsupportedAlg := append([]string{}, parts...)
	bp = strings.Split(parts[4], ":")
	bp[0] = "rsa-pss"
	unsupportedAlg[4] = strings.Join(bp, ":")
	if _, err := ParseStructuredSeed(strings.Join(unsupportedAlg, ".")); !errors.Is(err, ErrUnsupportedSignatureAlgorithm) {
		t.Fatalf("unsupported signature alg error = %v", err)
	}
	malformed := []string{
		"ed25519:v1:abc",
		"ed25519:v1:abc:!!!notbase64",
		"ed25519:v1:abc:" + base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
		"ed25519:v1:abc:" + base64.RawURLEncoding.EncodeToString(make([]byte, 64)) + "==",
	}
	for _, block := range malformed {
		bad := append([]string{}, parts...)
		bad[4] = block
		if _, err := ParseStructuredSeed(strings.Join(bad, ".")); !errors.Is(err, ErrMalformedSignatureBlock) {
			t.Fatalf("malformed block %q error = %v, want ErrMalformedSignatureBlock", block, err)
		}
	}
	// Modifying signature bytes fails verification.
	badSig := append([]string{}, parts...)
	bp = strings.Split(parts[4], ":")
	sigBytes, _ := base64.RawURLEncoding.DecodeString(bp[3])
	sigBytes[0] ^= 0xff
	bp[3] = base64.RawURLEncoding.EncodeToString(sigBytes)
	badSig[4] = strings.Join(bp, ":")
	badSigSeed, err := ParseStructuredSeed(strings.Join(badSig, "."))
	if err != nil {
		t.Fatal(err)
	}
	if res, err := badSigSeed.VerifySignature(pub); !errors.Is(err, ErrSignatureVerificationFailed) || res.State != SignatureStateInvalid {
		t.Fatalf("tampered signature verify = %+v, %v", res, err)
	}
	// Tamper core fields and recompute a valid SHA-256 digest: Ed25519 must
	// still reject the seed (SHA-256 recalculation cannot forge signature).
	newRandom := "fedcba9876543210"
	newRandomHex := hex.EncodeToString([]byte(newRandom))
	payload := newRandomHex + "." + parts[1] + "." + parts[2]
	digest := sha256.Sum256([]byte(payload))
	modifiedCore := payload + "." + hex.EncodeToString(digest[:]) + "." + parts[4]
	modified, err := ParseStructuredSeed(modifiedCore)
	if err != nil {
		t.Fatalf("rehashed modified core parse: %v", err)
	}
	if res, err := modified.VerifySignature(pub); !errors.Is(err, ErrSignatureVerificationFailed) || res.State != SignatureStateInvalid {
		t.Fatalf("rehashed modified core verify = %+v, %v", res, err)
	}
	// Tamper configuration with recomputed hash: signature also fails.
	configBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	var config StructuredSeedConfig
	if err := json.Unmarshal(configBytes, &config); err != nil {
		t.Fatal(err)
	}
	config.Alphabet = "0123456789abcdefghij"
	changedConfig, _ := json.Marshal(config)
	configText := base64.RawURLEncoding.EncodeToString(changedConfig)
	payload = parts[0] + "." + parts[1] + "." + configText
	digest = sha256.Sum256([]byte(payload))
	modifiedConfigCore := payload + "." + hex.EncodeToString(digest[:]) + "." + parts[4]
	modifiedConfig, err := ParseStructuredSeed(modifiedConfigCore)
	if err != nil {
		t.Fatalf("rehashed modified config parse: %v", err)
	}
	if res, err := modifiedConfig.VerifySignature(pub); !errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("rehashed modified config verify = %+v, %v", res, err)
	}
	// Tampering random/config/hash without recomputation fails SHA-256 first.
	for _, index := range []int{0, 2, 3} {
		bad := append([]string{}, parts...)
		bad[index] = bad[index][:len(bad[index])-1] + "A"
		if bad[index] == parts[index] {
			bad[index] = bad[index][:len(bad[index])-1] + "B"
		}
		if _, err := ParseStructuredSeed(strings.Join(bad, ".")); err == nil {
			t.Fatalf("tampered core field %d accepted", index)
		}
	}
	// Inspect reports signature metadata/status without claiming verification.
	inspect, err := signed.InspectJSON()
	if err != nil {
		t.Fatal(err)
	}
	var inspectMap map[string]interface{}
	if err := json.Unmarshal([]byte(inspect), &inspectMap); err != nil {
		t.Fatal(err)
	}
	if inspectMap["signature_present"] != true ||
		inspectMap["signature_status"] != string(SignatureStateSignedNotVerified) ||
		inspectMap["signature_algorithm"] != "ed25519" ||
		inspectMap["signature_key_id"] != "device-key-1" {
		t.Fatalf("inspect signature metadata = %v", inspectMap)
	}
	if strings.Contains(inspect, base64.RawURLEncoding.EncodeToString(signed.SignatureBytes())) {
		t.Fatal("inspect should not expose raw signature bytes")
	}
	unsignedInspect, _ := base.InspectJSON()
	var unsignedMap map[string]interface{}
	if err := json.Unmarshal([]byte(unsignedInspect), &unsignedMap); err != nil {
		t.Fatal(err)
	}
	if unsignedMap["signature_present"] != false ||
		unsignedMap["signature_status"] != string(SignatureStateUnsigned) {
		t.Fatalf("unsigned inspect = %v", unsignedMap)
	}
}

func TestEd25519SignatureIsIndependentFeatureAndPreservesLegacy(t *testing.T) {
	pub, priv, _ := GenerateEd25519KeyPair()
	// Migrated legacy seed preserves exact V1 outputs with and without signing.
	migrated, err := MigrateLegacySeed("handyid-example-a", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	signed, err := migrated.SignEd25519(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	legacy := New("handyid-example-a")
	for name, seed := range map[string]*StructuredSeed{"unsigned": migrated, "signed": signed} {
		gen, err := seed.Generator()
		if err != nil {
			t.Fatal(err)
		}
		for _, slot := range []int64{1, 2, 42, 8001} {
			want, _ := legacy.EncodeSlot(slot)
			got, err := gen.EncodeSlot(slot)
			if err != nil || got != want {
				t.Fatalf("%s slot %d = %q, %v; legacy %q", name, slot, got, err, want)
			}
		}
	}
	if res, err := signed.VerifySignature(pub); err != nil || !res.Verified {
		t.Fatalf("signed migration verify = %+v, %v", res, err)
	}
	// Signing an Enhanced seed does not alter Enhanced configuration/capacity.
	enhanced, err := StructureSeed("enhanced-master1", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	signedEnhanced, err := enhanced.SignEd25519(priv, "enhanced-key")
	if err != nil {
		t.Fatal(err)
	}
	if signedEnhanced.Configuration().Profile != ProfileEnhanced ||
		!signedEnhanced.Configuration().Features.Checksum.Enabled ||
		!signedEnhanced.Configuration().Features.Readability.Enabled ||
		signedEnhanced.Configuration().Features.Readability.MaxConsecutiveSame != 1 {
		t.Fatalf("signed enhanced config = %+v", signedEnhanced.Configuration())
	}
	genA, _ := enhanced.Generator()
	genB, _ := signedEnhanced.Generator()
	if genA.TotalSlotsBig().Cmp(genB.TotalSlotsBig()) != 0 {
		t.Fatal("signing changed Enhanced capacity")
	}
	// Signing disabled by default: Options has no signing key field and new
	// seeds are unsigned.
	if enhanced.HasSignature() {
		t.Fatal("new Enhanced seed must be unsigned by default")
	}
}
