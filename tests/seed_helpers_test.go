package handyid_test

import (
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestSeedHelpersSignatureVerificationRequireValid(t *testing.T) {
	cases := []struct {
		name         string
		verification SignatureVerification
		wantOK       bool
		wantErr      error
		wantContains []string
	}{
		{
			name: "valid",
			verification: SignatureVerification{
				State:    SignatureStateValid,
				Signed:   true,
				Verified: true,
				Reason:   "signature verified with trusted public key",
			},
			wantOK: true,
		},
		{
			name: "valid state not verified",
			verification: SignatureVerification{
				State:    SignatureStateValid,
				Signed:   true,
				Verified: false,
			},
			wantErr:      ErrSignatureVerificationFailed,
			wantContains: []string{"state=valid"},
		},
		{
			name: "unsigned",
			verification: SignatureVerification{
				State: SignatureStateUnsigned,
			},
			wantErr:      ErrSignatureNotPresent,
			wantContains: []string{"state=unsigned"},
		},
		{
			name: "signed not verified",
			verification: SignatureVerification{
				State:  SignatureStateSignedNotVerified,
				Signed: true,
				Reason: "trusted public key was not provided",
			},
			wantErr:      ErrSignatureVerificationFailed,
			wantContains: []string{"state=signed_not_verified", "trusted public key was not provided"},
		},
		{
			name: "invalid",
			verification: SignatureVerification{
				State:  SignatureStateInvalid,
				Signed: true,
				Reason: "signature does not match",
			},
			wantErr:      ErrSignatureVerificationFailed,
			wantContains: []string{"state=invalid", "signature does not match"},
		},
		{
			name: "unsupported algorithm signed",
			verification: SignatureVerification{
				State:  SignatureStateUnsupportedAlgorithm,
				Signed: true,
			},
			wantErr:      ErrSignatureVerificationFailed,
			wantContains: []string{"state=unsupported_algorithm"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.verification.OK(); got != tc.wantOK {
				t.Fatalf("OK() = %v, want %v", got, tc.wantOK)
			}
			err := tc.verification.RequireValid()
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("RequireValid() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RequireValid() = %v, want errors.Is %v", err, tc.wantErr)
			}
			other := ErrSignatureNotPresent
			if tc.wantErr == ErrSignatureNotPresent {
				other = ErrSignatureVerificationFailed
			}
			if errors.Is(err, other) {
				t.Fatalf("RequireValid() = %v, must not match %v", err, other)
			}
			for _, part := range tc.wantContains {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("RequireValid() error %q missing %q", err, part)
				}
			}
		})
	}
}

func TestSeedHelpersSignEd25519WithKeyPairRoundtrip(t *testing.T) {
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	wrongPublicKey, _, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	base, err := StructureSeed("0123456789abcdef", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if base.HasSignature() {
		t.Fatal("base seed unexpectedly signed")
	}
	signed, keyID, err := base.SignEd25519WithKeyPair(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if keyID == "" {
		t.Fatal("SignEd25519WithKeyPair returned empty key ID")
	}
	wantFingerprint, err := Ed25519KeyFingerprint(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if keyID != wantFingerprint {
		t.Fatalf("keyID = %q, want fingerprint %q", keyID, wantFingerprint)
	}
	if base.HasSignature() {
		t.Fatal("SignEd25519WithKeyPair mutated the original seed")
	}
	if !signed.HasSignature() || signed.SignatureKeyID() != keyID {
		t.Fatalf("signed seed keyID = %q, want %q", signed.SignatureKeyID(), keyID)
	}
	verification, err := signed.VerifySignature(publicKey)
	if err != nil {
		t.Fatalf("VerifySignature: %v", err)
	}
	if !verification.OK() || verification.State != SignatureStateValid || verification.KeyID != keyID {
		t.Fatalf("verification = %+v", verification)
	}

	parsed, err := ParseVerifiedStructuredSeed(signed.String(), publicKey)
	if err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed: %v", err)
	}
	if parsed.String() != signed.String() {
		t.Fatalf("parsed seed = %q, want %q", parsed.String(), signed.String())
	}
	withExpectedKeyID, err := ParseVerifiedStructuredSeed(signed.String(), publicKey, keyID)
	if err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed with expected key ID: %v", err)
	}
	if withExpectedKeyID.Hash() != signed.Hash() {
		t.Fatal("parsed seed hash changed")
	}
	if _, err := ParseVerifiedStructuredSeed(signed.String(), publicKey, "some-other-key"); !errors.Is(err, ErrSignatureKeyIDMismatch) {
		t.Fatalf("expected key ID mismatch error, got %v", err)
	}
	if _, err := ParseVerifiedStructuredSeed(signed.String(), wrongPublicKey); !errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("wrong public key error = %v, want ErrSignatureVerificationFailed", err)
	}
	if _, err := ParseVerifiedStructuredSeed(signed.String(), nil); !errors.Is(err, ErrTrustedPublicKeyRequired) {
		t.Fatalf("nil public key error = %v, want ErrTrustedPublicKeyRequired", err)
	}
	if _, err := ParseVerifiedStructuredSeed(base.String(), publicKey); !errors.Is(err, ErrSignatureNotPresent) {
		t.Fatalf("unsigned seed error = %v, want ErrSignatureNotPresent", err)
	}
	if _, err := ParseVerifiedStructuredSeed(base.String(), nil); !errors.Is(err, ErrSignatureNotPresent) {
		t.Fatalf("unsigned seed with nil key error = %v, want ErrSignatureNotPresent", err)
	}
	if _, err := ParseVerifiedStructuredSeed("not.a.seed", publicKey); !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("malformed seed error = %v, want ErrInvalidStructuredSeed", err)
	}

	baseGen, err := base.Generator()
	if err != nil {
		t.Fatal(err)
	}
	parsedGen, err := parsed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 8001} {
		want, err := baseGen.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		got, err := parsedGen.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("slot %d code = %q, %v; want %q", slot, got, err, want)
		}
	}

	if _, _, err := base.SignEd25519WithKeyPair(ed25519.PrivateKey(make([]byte, 8))); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("invalid private key error = %v, want ErrInvalidPrivateKey", err)
	}
}

func TestSeedHelpersGenerateSignedStructuredSeed(t *testing.T) {
	seed, privateKey, publicKey, keyID, err := GenerateSignedStructuredSeed(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(privateKey) != ed25519.PrivateKeySize || len(publicKey) != ed25519.PublicKeySize {
		t.Fatalf("key sizes = %d/%d", len(privateKey), len(publicKey))
	}
	if keyID == "" || !strings.HasPrefix(keyID, "ed25519:") {
		t.Fatalf("keyID = %q", keyID)
	}
	fingerprint, err := Ed25519KeyFingerprint(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if keyID != fingerprint {
		t.Fatalf("keyID = %q, want %q", keyID, fingerprint)
	}
	if derived, ok := privateKey.Public().(ed25519.PublicKey); !ok || string(derived) != string(publicKey) {
		t.Fatal("private key does not correspond to returned public key")
	}
	verification, err := seed.VerifySignature(publicKey)
	if err != nil || !verification.OK() || verification.KeyID != keyID {
		t.Fatalf("verification = %+v, %v", verification, err)
	}
	if _, err := ParseVerifiedStructuredSeed(seed.String(), publicKey, keyID); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed: %v", err)
	}
	if !seed.MatchesOptions(EnhancedOptions()) {
		t.Fatal("generated signed seed does not match EnhancedOptions")
	}
	if _, err := seed.GeneratorForOptions(EnhancedOptions()); err != nil {
		t.Fatalf("GeneratorForOptions: %v", err)
	}

	// With a caller-supplied fixed key pair and explicit Key ID.
	fixedPublic, fixedPrivate, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	fixed, err := GenerateSignedStructuredSeedWithKey(EnhancedOptions(), fixedPrivate, "deployment-key-1")
	if err != nil {
		t.Fatal(err)
	}
	if fixed.SignatureKeyID() != "deployment-key-1" {
		t.Fatalf("fixed seed keyID = %q", fixed.SignatureKeyID())
	}
	verification, err = fixed.VerifySignature(fixedPublic)
	if err != nil || !verification.OK() || verification.KeyID != "deployment-key-1" {
		t.Fatalf("fixed verification = %+v, %v", verification, err)
	}
	if _, err := ParseVerifiedStructuredSeed(fixed.String(), fixedPublic, "deployment-key-1"); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed fixed: %v", err)
	}
	if _, err := ParseVerifiedStructuredSeed(fixed.String(), fixedPublic, "other-key"); !errors.Is(err, ErrSignatureKeyIDMismatch) {
		t.Fatalf("fixed expected key ID mismatch error = %v", err)
	}
	if _, err := GenerateSignedStructuredSeedWithKey(EnhancedOptions(), ed25519.PrivateKey(make([]byte, 8)), "key"); !errors.Is(err, ErrInvalidPrivateKey) {
		t.Fatalf("GenerateSignedStructuredSeedWithKey invalid key error = %v", err)
	}
}

func TestSeedHelpersMatchesOptionsAndGeneratorForOptions(t *testing.T) {
	enhancedSeed, err := StructureSeed("matches-enhanced", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	checksumOnly := Options{Checksum: &ChecksumOptions{Enabled: true, Version: 1}}
	if !enhancedSeed.MatchesOptions(EnhancedOptions()) {
		t.Fatal("Enhanced seed should match EnhancedOptions")
	}
	if enhancedSeed.MatchesOptions(BasicOptions()) {
		t.Fatal("Enhanced seed must not match BasicOptions")
	}
	if enhancedSeed.MatchesOptions(checksumOnly) {
		t.Fatal("Enhanced seed must not match checksum-only options")
	}
	if err := enhancedSeed.ValidateOptions(EnhancedOptions()); err != nil {
		t.Fatalf("ValidateOptions matching: %v", err)
	}
	for _, options := range []Options{BasicOptions(), checksumOnly} {
		err := enhancedSeed.ValidateOptions(options)
		if !errors.Is(err, ErrStructuredSeedOptionsConflict) {
			t.Fatalf("ValidateOptions mismatch error = %v, want ErrStructuredSeedOptionsConflict", err)
		}
	}
	if err := enhancedSeed.ValidateOptions(Options{Alphabet: "x"}); !errors.Is(err, ErrInvalidAlphabet) {
		t.Fatalf("ValidateOptions invalid options error = %v, want ErrInvalidAlphabet", err)
	}
	if enhancedSeed.MatchesOptions(Options{Alphabet: "x"}) {
		t.Fatal("invalid options must not match")
	}

	generator, err := enhancedSeed.GeneratorForOptions(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	directGenerator, err := enhancedSeed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	newWithOptions, err := NewWithOptions(enhancedSeed.String(), EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 12345} {
		want, err := directGenerator.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		got, err := generator.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("GeneratorForOptions slot %d = %q, %v; want %q", slot, got, err, want)
		}
		viaNew, err := newWithOptions.EncodeSlot(slot)
		if err != nil || viaNew != want {
			t.Fatalf("NewWithOptions slot %d = %q, %v; want %q", slot, viaNew, err, want)
		}
		decoded, err := generator.DecodeSlot(got)
		if err != nil || decoded != slot {
			t.Fatalf("GeneratorForOptions decode = %d, %v; want %d", decoded, err, slot)
		}
	}
	if generator, err := enhancedSeed.GeneratorForOptions(BasicOptions()); err == nil || generator != nil || !errors.Is(err, ErrStructuredSeedOptionsConflict) {
		t.Fatalf("GeneratorForOptions mismatch = %v, %v; want ErrStructuredSeedOptionsConflict", generator, err)
	}

	basicSeed, err := StructureSeed("matches-basic-16", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !basicSeed.MatchesOptions(BasicOptions()) {
		t.Fatal("Basic seed should match BasicOptions")
	}
	if basicSeed.MatchesOptions(EnhancedOptions()) {
		t.Fatal("Basic seed must not match EnhancedOptions")
	}
	if basicGenerator, err := basicSeed.GeneratorForOptions(BasicOptions()); err != nil || basicGenerator == nil {
		t.Fatalf("basic GeneratorForOptions = %v, %v", basicGenerator, err)
	}

	// Migrated legacy seeds compare by canonical configuration; legacy seed
	// material is preserved separately and ignored for option matching.
	migratedBasic, err := MigrateLegacySeed("legacy", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !migratedBasic.MatchesOptions(BasicOptions()) {
		t.Fatal("migrated basic legacy seed should match BasicOptions")
	}
	if migratedBasic.MatchesOptions(EnhancedOptions()) {
		t.Fatal("migrated basic legacy seed must not match EnhancedOptions")
	}
	migratedGen, err := migratedBasic.GeneratorForOptions(BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	legacyGen := New("legacy")
	for _, slot := range []int64{1, 42, 8000} {
		want, err := legacyGen.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		got, err := migratedGen.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("migrated legacy slot %d = %q, %v; want %q", slot, got, err, want)
		}
	}
	migratedEnhanced, err := MigrateLegacySeed("legacy", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !migratedEnhanced.MatchesOptions(EnhancedOptions()) {
		t.Fatal("migrated enhanced legacy seed should match EnhancedOptions")
	}
	if migratedEnhanced.MatchesOptions(BasicOptions()) {
		t.Fatal("migrated enhanced legacy seed must not match BasicOptions")
	}
	migratedEnhancedGen, err := migratedEnhanced.GeneratorForOptions(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	expectedEnhancedGen, err := NewWithOptions(migratedEnhanced.String(), EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 8000} {
		want, err := expectedEnhancedGen.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		got, err := migratedEnhancedGen.EncodeSlot(slot)
		if err != nil || got != want {
			t.Fatalf("migrated enhanced slot %d = %q, %v; want %q", slot, got, err, want)
		}
	}

	var nilSeed *StructuredSeed
	if nilSeed.MatchesOptions(BasicOptions()) {
		t.Fatal("nil seed must not match options")
	}
	if err := nilSeed.ValidateOptions(BasicOptions()); !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("nil seed ValidateOptions error = %v, want ErrInvalidStructuredSeed", err)
	}
	if generator, err := nilSeed.GeneratorForOptions(BasicOptions()); generator != nil || !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("nil seed GeneratorForOptions = %v, %v", generator, err)
	}
}

func TestSeedHelpersFeatureAccessors(t *testing.T) {
	var zeroFeatures StructuredSeedFeatures
	if zeroFeatures.CryptographicEnabled() {
		t.Fatal("zero features cryptographic should be disabled")
	}
	if zeroFeatures.ProducerSignatureEnabled() {
		t.Fatal("zero features producer signature should be disabled")
	}

	disabled := StructuredSeedFeatures{
		Cryptographic: &StructuredSeedCryptographicConfig{Enabled: false, Suite: CryptographicSuite},
		Signature:     &StructuredSeedSignatureConfig{Enabled: false, Length: 8, Placement: SignaturePlacementAfterChecksum},
	}
	if disabled.CryptographicEnabled() || disabled.ProducerSignatureEnabled() {
		t.Fatal("explicitly disabled features reported enabled")
	}

	enabled := StructuredSeedFeatures{
		Cryptographic: &StructuredSeedCryptographicConfig{Enabled: true, Suite: CryptographicSuite},
		Signature:     &StructuredSeedSignatureConfig{Enabled: true, Length: 8, Placement: SignaturePlacementAfterChecksum},
	}
	if !enabled.CryptographicEnabled() {
		t.Fatal("enabled cryptographic feature reported disabled")
	}
	if !enabled.ProducerSignatureEnabled() {
		t.Fatal("enabled producer signature feature reported disabled")
	}

	config := StructuredSeedConfig{Features: enabled}
	if !config.CryptographicEnabled() || !config.ProducerSignatureEnabled() {
		t.Fatal("config accessors did not delegate to features")
	}
	emptyConfig := StructuredSeedConfig{}
	if emptyConfig.CryptographicEnabled() || emptyConfig.ProducerSignatureEnabled() {
		t.Fatal("zero config reported features enabled")
	}
}

func TestSeedHelpersOptionsConflictErrorAndDiffOptions(t *testing.T) {
	// Same-profile MinLength/MaxLength differences.
	customSeed, err := StructureSeed("0123456789abcdef", Options{
		Alphabet:  "0123456789",
		MinLength: 2,
		MaxLength: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	otherBounds := Options{Alphabet: "0123456789", MinLength: 3, MaxLength: 5}
	diffs := customSeed.DiffOptions(otherBounds)
	if len(diffs) != 2 || !strings.Contains(diffs[0], "min_length") || !strings.Contains(diffs[1], "max_length") {
		t.Fatalf("same-profile bounds diffs = %q, want deterministic min_length/max_length", diffs)
	}
	err = customSeed.ValidateOptions(otherBounds)
	if !errors.Is(err, ErrStructuredSeedOptionsConflict) {
		t.Fatalf("ValidateOptions bounds mismatch = %v, want ErrStructuredSeedOptionsConflict", err)
	}
	var conflict *OptionsConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("ValidateOptions error type = %T, want *OptionsConflictError", err)
	}
	if conflict.SeedProfile != ProfileBasic || conflict.OptionsProfile != ProfileBasic {
		t.Fatalf("conflict profiles = %q/%q, want basic/basic", conflict.SeedProfile, conflict.OptionsProfile)
	}
	if len(conflict.Differences) != 2 {
		t.Fatalf("conflict differences = %q", conflict.Differences)
	}
	for _, part := range []string{"differences:", "seed profile \"basic\"", "min_length: seed 2, options 3", "max_length: seed 4, options 5"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("conflict error %q missing %q", err, part)
		}
	}
	if customSeed.MatchesOptions(otherBounds) {
		t.Fatal("MatchesOptions must stay false when ValidateOptions reports conflict")
	}

	// Alphabet differences (custom vs custom and default vs custom).
	alphabetSeed, err := StructureSeed("0123456789abcdef", Options{Alphabet: "0123456789"})
	if err != nil {
		t.Fatal(err)
	}
	alphabetDiffs := alphabetSeed.DiffOptions(Options{Alphabet: "abcdefghij"})
	if len(alphabetDiffs) != 1 || !strings.Contains(alphabetDiffs[0], "alphabet: seed custom \"0123456789\", options custom \"abcdefghij\"") {
		t.Fatalf("alphabet diffs = %q", alphabetDiffs)
	}
	defaultDiffs := alphabetSeed.DiffOptions(BasicOptions())
	joinedDefault := strings.Join(defaultDiffs, "\n")
	if !strings.Contains(joinedDefault, `alphabet: seed custom "0123456789", options default "`+BaseAlphabet+`"`) {
		t.Fatalf("default/custom alphabet diffs = %q", defaultDiffs)
	}

	// Feature differences: profile, enhanced, checksum, readability.
	enhancedSeed, err := StructureSeed("diff-enhanced-16", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	err = enhancedSeed.ValidateOptions(BasicOptions())
	if !errors.Is(err, ErrStructuredSeedOptionsConflict) {
		t.Fatalf("enhanced ValidateOptions basic = %v", err)
	}
	if !errors.As(err, &conflict) {
		t.Fatalf("enhanced conflict type = %T", err)
	}
	if conflict.SeedProfile != ProfileEnhanced || conflict.OptionsProfile != ProfileBasic {
		t.Fatalf("enhanced conflict profiles = %q/%q", conflict.SeedProfile, conflict.OptionsProfile)
	}
	joined := strings.Join(conflict.Differences, "\n")
	for _, part := range []string{"profile:", "enhanced:", "checksum.enabled:", "readability.enabled:"} {
		if !strings.Contains(joined, part) {
			t.Fatalf("enhanced conflict differences %q missing %q", conflict.Differences, part)
		}
	}
	if !strings.Contains(err.Error(), "differences: ") {
		t.Fatalf("enhanced conflict error missing differences: %v", err)
	}

	// Readability parameters.
	readabilitySeed, err := StructureSeed("0123456789abcdef", Options{
		MinLength: 4,
		MaxLength: 5,
		Checksum:  &ChecksumOptions{Enabled: true, Version: 1},
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              1,
			MaxTotalOccurrencesPerCharacter: 2,
			ForbiddenPatterns:               []string{"345"},
			CheckChecksumBoundary:           true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	readabilityDiffs := strings.Join(readabilitySeed.DiffOptions(Options{
		MinLength: 4,
		MaxLength: 5,
		Checksum:  &ChecksumOptions{Enabled: true, Version: 1},
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              2,
			MaxTotalOccurrencesPerCharacter: 3,
			ForbiddenPatterns:               []string{"457"},
			CheckChecksumBoundary:           false,
		},
	}), "\n")
	for _, part := range []string{
		"readability.max_consecutive_same:",
		"readability.max_total_occurrences_per_character:",
		"readability.forbidden_patterns:",
	} {
		if !strings.Contains(readabilityDiffs, part) {
			t.Fatalf("readability diffs %q missing %q", readabilityDiffs, part)
		}
	}

	// Producer signature layout.
	signatureSeed, err := StructureSeed("0123456789abcdef", Options{
		Signature: &SignatureOptions{Enabled: true, Length: 4, Placement: SignaturePlacementAfterChecksum},
	})
	if err != nil {
		t.Fatal(err)
	}
	lengthDiffs := strings.Join(signatureSeed.DiffOptions(Options{
		Signature: &SignatureOptions{Enabled: true, Length: 6, Placement: SignaturePlacementAfterChecksum},
	}), "\n")
	if !strings.Contains(lengthDiffs, "signature.length: seed 4, options 6") {
		t.Fatalf("signature length diffs = %q", lengthDiffs)
	}
	disabledDiffs := strings.Join(signatureSeed.DiffOptions(BasicOptions()), "\n")
	if !strings.Contains(disabledDiffs, "signature.enabled: seed true, options false") {
		t.Fatalf("signature disabled diffs = %q", disabledDiffs)
	}
	checksumSignatureSeed, err := StructureSeed("0123456789abcdef", Options{
		Checksum:  &ChecksumOptions{Enabled: true, Version: 1},
		Signature: &SignatureOptions{Enabled: true, Length: 4, Placement: SignaturePlacementAfterChecksum},
	})
	if err != nil {
		t.Fatal(err)
	}
	placementDiffs := strings.Join(checksumSignatureSeed.DiffOptions(Options{
		Checksum:  &ChecksumOptions{Enabled: true, Version: 1},
		Signature: &SignatureOptions{Enabled: true, Length: 4, Placement: SignaturePlacementBeforeChecksum},
	}), "\n")
	if !strings.Contains(placementDiffs, "signature.placement:") {
		t.Fatalf("signature placement diffs = %q", placementDiffs)
	}

	// Candidate correction, cryptographic mode, and checksum diffs.
	candidateSeed, err := StructureSeed("0123456789abcdef", Options{
		CandidateCorrection: &FeatureToggle{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(candidateSeed.DiffOptions(BasicOptions()), "\n"); !strings.Contains(got, "candidate_correction.enabled: seed true, options false") {
		t.Fatalf("candidate correction diffs = %q", got)
	}
	basicSeed, err := StructureSeed("0123456789abcdef", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(basicSeed.DiffOptions(Options{Cryptographic: true}), "\n"); !strings.Contains(got, "cryptographic.enabled: seed false, options true") {
		t.Fatalf("cryptographic diffs = %q", got)
	}
	if got := strings.Join(basicSeed.DiffOptions(Options{Checksum: &ChecksumOptions{Enabled: true}}), "\n"); !strings.Contains(got, "checksum.enabled: seed false, options true") {
		t.Fatalf("checksum diffs = %q", got)
	}

	// Migrated legacy seeds ignore preserved legacy material for matching and
	// diffs, consistent with MatchesOptions.
	migrated, err := MigrateLegacySeed("legacy-diff-seed", BasicOptions())
	if err != nil {
		t.Fatal(err)
	}
	if diff := migrated.DiffOptions(BasicOptions()); len(diff) != 0 {
		t.Fatalf("migrated basic DiffOptions = %q, want empty", diff)
	}
	if err := migrated.ValidateOptions(BasicOptions()); err != nil {
		t.Fatalf("migrated basic ValidateOptions: %v", err)
	}
	if diff := migrated.DiffOptions(EnhancedOptions()); len(diff) == 0 {
		t.Fatal("migrated basic vs Enhanced DiffOptions = empty, want differences")
	}

	// Invalid options return their validation error unchanged, not a conflict.
	err = enhancedSeed.ValidateOptions(Options{Alphabet: "x"})
	if !errors.Is(err, ErrInvalidAlphabet) || errors.Is(err, ErrStructuredSeedOptionsConflict) {
		t.Fatalf("invalid options ValidateOptions = %v, want ErrInvalidAlphabet only", err)
	}
	var invalidConflict *OptionsConflictError
	if errors.As(err, &invalidConflict) {
		t.Fatalf("invalid options returned OptionsConflictError: %v", err)
	}
	if diff := enhancedSeed.DiffOptions(Options{Alphabet: "x"}); len(diff) != 1 || !strings.Contains(diff[0], "options:") {
		t.Fatalf("invalid options DiffOptions = %q", diff)
	}

	var nilSeed *StructuredSeed
	if diff := nilSeed.DiffOptions(BasicOptions()); len(diff) == 0 {
		t.Fatal("nil seed DiffOptions = empty")
	}
}

func TestSeedHelpersParseVerifiedKeyIDRotationAndDetails(t *testing.T) {
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	wrongPublicKey, _, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	base, err := StructureSeed("verify-keyid-160", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	signed, err := base.SignEd25519(privateKey, "key-1")
	if err != nil {
		t.Fatal(err)
	}

	// Multiple expected Key IDs accept any-of match (key rotation).
	for _, expected := range [][]string{
		{"key-1"},
		{"old-key", "key-1", "new-key"},
		{"key-1", "key-1"},
	} {
		if _, err := ParseVerifiedStructuredSeed(signed.String(), publicKey, expected...); err != nil {
			t.Fatalf("ParseVerifiedStructuredSeed(%q): %v", expected, err)
		}
	}
	_, err = ParseVerifiedStructuredSeed(signed.String(), publicKey, "key-2", "key-3")
	if !errors.Is(err, ErrSignatureKeyIDMismatch) {
		t.Fatalf("rotation mismatch error = %v, want ErrSignatureKeyIDMismatch", err)
	}
	for _, part := range []string{`got "key-1"`, `"key-2"`, `"key-3"`} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("rotation mismatch error %q missing %q", err, part)
		}
	}

	// Empty Key ID remains supported by SignEd25519, and an explicit empty
	// expectedKeyID matches only an empty bound Key ID.
	emptySigned, err := base.SignEd25519(privateKey, "")
	if err != nil {
		t.Fatal(err)
	}
	if emptySigned.SignatureKeyID() != "" {
		t.Fatalf("empty-signed keyID = %q", emptySigned.SignatureKeyID())
	}
	if _, err := ParseVerifiedStructuredSeed(emptySigned.String(), publicKey); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed empty signed without expected Key ID: %v", err)
	}
	if _, err := ParseVerifiedStructuredSeed(emptySigned.String(), publicKey, ""); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed explicit empty expected Key ID: %v", err)
	}
	if _, err := ParseVerifiedStructuredSeed(emptySigned.String(), publicKey, "other", ""); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed any-of including empty Key ID: %v", err)
	}
	_, err = ParseVerifiedStructuredSeed(emptySigned.String(), publicKey, "nonempty")
	if !errors.Is(err, ErrSignatureKeyIDMismatch) || !strings.Contains(err.Error(), `got ""`) {
		t.Fatalf("empty Key ID mismatch = %v", err)
	}
	_, err = ParseVerifiedStructuredSeed(signed.String(), publicKey, "")
	if !errors.Is(err, ErrSignatureKeyIDMismatch) || !strings.Contains(err.Error(), `want one of [""]`) {
		t.Fatalf("non-empty Key ID vs explicit empty = %v", err)
	}

	// Wrong key includes state/reason and preserves ErrSignatureVerificationFailed.
	_, err = ParseVerifiedStructuredSeed(signed.String(), wrongPublicKey)
	if !errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("wrong-key error = %v, want ErrSignatureVerificationFailed", err)
	}
	for _, part := range []string{"state=invalid", "signature does not match"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("wrong-key error %q missing %q", err, part)
		}
	}
	if errors.Is(err, ErrTrustedPublicKeyRequired) || errors.Is(err, ErrInvalidPublicKey) || errors.Is(err, ErrSignatureKeyIDMismatch) {
		t.Fatalf("wrong-key error matched unrelated sentinel: %v", err)
	}

	// Nil public key preserves ErrTrustedPublicKeyRequired (not verification failed).
	_, err = ParseVerifiedStructuredSeed(signed.String(), nil)
	if !errors.Is(err, ErrTrustedPublicKeyRequired) || errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("nil-key error = %v, want ErrTrustedPublicKeyRequired only", err)
	}
	for _, part := range []string{"state=signed_not_verified", "trusted public key was not provided"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("nil-key error %q missing %q", err, part)
		}
	}

	// Malformed public key preserves ErrInvalidPublicKey with state detail.
	_, err = ParseVerifiedStructuredSeed(signed.String(), ed25519.PublicKey([]byte{1, 2, 3}))
	if !errors.Is(err, ErrInvalidPublicKey) || errors.Is(err, ErrSignatureVerificationFailed) {
		t.Fatalf("malformed-key error = %v, want ErrInvalidPublicKey only", err)
	}
	if !strings.Contains(err.Error(), "state=invalid") {
		t.Fatalf("malformed-key error %q missing state", err)
	}

	// Unsigned seeds still report ErrSignatureNotPresent.
	_, err = ParseVerifiedStructuredSeed(base.String(), publicKey)
	if !errors.Is(err, ErrSignatureNotPresent) || !strings.Contains(err.Error(), "state=unsigned") {
		t.Fatalf("unsigned error = %v, want ErrSignatureNotPresent with state", err)
	}

	// Non-structured input matches both sentinels.
	_, err = ParseVerifiedStructuredSeed("not.a.seed", publicKey)
	if !errors.Is(err, ErrInvalidStructuredSeed) || !errors.Is(err, ErrNotStructuredSeed) {
		t.Fatalf("malformed seed error = %v, want both structured seed sentinels", err)
	}
}

func TestSeedHelpersGenerateSignedStructuredSeedStringAndEmptyKeyID(t *testing.T) {
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := GenerateSignedStructuredSeedWithKey(EnhancedOptions(), privateKey, "")
	if !errors.Is(err, ErrEmptySignatureKeyID) {
		t.Fatalf("empty keyID error = %v, want ErrEmptySignatureKeyID", err)
	}
	if signed != nil {
		t.Fatal("empty keyID unexpectedly returned a seed")
	}
	if _, err := GenerateSignedStructuredSeedWithKey(EnhancedOptions(), privateKey, "  "); err != nil {
		// Whitespace-only IDs are non-empty strings and remain accepted.
		t.Fatalf("whitespace Key ID unexpectedly rejected: %v", err)
	}

	// SignEd25519 itself still accepts an empty Key ID for compatibility.
	base, err := StructureSeed("signed-string-16", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	compat, err := base.SignEd25519(privateKey, "")
	if err != nil {
		t.Fatalf("SignEd25519 empty keyID: %v", err)
	}
	verification, err := compat.VerifySignature(publicKey)
	if err != nil || !verification.OK() || verification.KeyID != "" {
		t.Fatalf("compat verification = %+v, %v", verification, err)
	}

	structured, encodedPublicKey, keyID, err := GenerateSignedStructuredSeedString(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if structured == "" || encodedPublicKey == "" || keyID == "" {
		t.Fatalf("GenerateSignedStructuredSeedString returned empty output: %q %q %q", structured, encodedPublicKey, keyID)
	}
	decodedPublicKey, err := ParseEd25519PublicKey(encodedPublicKey)
	if err != nil {
		t.Fatalf("ParseEd25519PublicKey: %v", err)
	}
	fingerprint, err := Ed25519KeyFingerprint(decodedPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if keyID != fingerprint {
		t.Fatalf("keyID = %q, want fingerprint %q", keyID, fingerprint)
	}
	parsed, err := ParseStructuredSeed(structured)
	if err != nil {
		t.Fatalf("ParseStructuredSeed: %v", err)
	}
	if !parsed.MatchesOptions(EnhancedOptions()) {
		t.Fatal("generated signed string seed does not match EnhancedOptions")
	}
	seedVerification, err := parsed.VerifySignature(decodedPublicKey)
	if err != nil || !seedVerification.OK() || seedVerification.KeyID != keyID {
		t.Fatalf("VerifySignature = %+v, %v", seedVerification, err)
	}
	if _, err := ParseVerifiedStructuredSeed(structured, decodedPublicKey, keyID); err != nil {
		t.Fatalf("ParseVerifiedStructuredSeed: %v", err)
	}

	if seed, pub, id, err := GenerateSignedStructuredSeedString(Options{Alphabet: "x"}); err == nil || seed != "" || pub != "" || id != "" {
		t.Fatalf("invalid options result = %q %q %q %v", seed, pub, id, err)
	} else if !errors.Is(err, ErrInvalidAlphabet) {
		t.Fatalf("invalid options error = %v, want ErrInvalidAlphabet", err)
	}
}

func TestSeedHelpersParseStructuredSeedNotStructuredErrors(t *testing.T) {
	for _, input := range []string{
		"",
		"plain-seed",
		"a.b",
		"a.b.c",
		"rand.OTHER.cfg.hash",
		"nothidseed",
		"a.b.c.d.e",
		"a.b.c.d.ed25519:v1:YQ:AAAA",
	} {
		_, err := ParseStructuredSeed(input)
		if err == nil {
			t.Fatalf("ParseStructuredSeed(%q) = nil error", input)
		}
		if !errors.Is(err, ErrNotStructuredSeed) {
			t.Fatalf("ParseStructuredSeed(%q) error = %v, want ErrNotStructuredSeed", input, err)
		}
		if !errors.Is(err, ErrInvalidStructuredSeed) {
			t.Fatalf("ParseStructuredSeed(%q) error = %v, want ErrInvalidStructuredSeed", input, err)
		}
		if !strings.Contains(err.Error(), "not a structured seed") {
			t.Fatalf("ParseStructuredSeed(%q) error %q missing phrase", input, err)
		}
	}

	valid, err := StructureSeed("structured-err16", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(valid.String(), ".")
	if len(parts) != 4 {
		t.Fatalf("valid seed field count = %d", len(parts))
	}
	// Hash mismatch is a structured-shape error, not ErrNotStructuredSeed.
	tamperedHash := parts[0] + "." + parts[1] + "." + parts[2] + "." + strings.Repeat("0", len(parts[3]))
	if tamperedHash == valid.String() {
		tamperedHash = parts[0] + "." + parts[1] + "." + parts[2] + "." + strings.Repeat("1", len(parts[3]))
	}
	if _, err := ParseStructuredSeed(tamperedHash); !errors.Is(err, ErrStructuredSeedHashMismatch) || errors.Is(err, ErrNotStructuredSeed) {
		t.Fatalf("hash mismatch error = %v", err)
	}
	// Unsupported HIDSEED version remains ErrUnsupportedSeedVersion.
	unsupported := parts[0] + ".HIDSEED2." + parts[2] + "." + parts[3]
	if _, err := ParseStructuredSeed(unsupported); !errors.Is(err, ErrUnsupportedSeedVersion) || errors.Is(err, ErrNotStructuredSeed) {
		t.Fatalf("unsupported version error = %v", err)
	}
	// Malformed fields with the reserved identifier are not ErrNotStructuredSeed.
	if _, err := ParseStructuredSeed("zz.HIDSEED1.bad.bad"); !errors.Is(err, ErrInvalidStructuredSeed) || errors.Is(err, ErrNotStructuredSeed) {
		t.Fatalf("malformed structured error = %v", err)
	}
	// Plain seeds still parse as legacy through ParseSeed.
	result, err := ParseSeed("plain-legacy-seed")
	if err != nil || result.Kind != SeedKindLegacy || result.LegacySeed != "plain-legacy-seed" {
		t.Fatalf("ParseSeed plain = %+v, %v", result, err)
	}
}

func TestStructuredSeedConfigurationCopyIsDeep(t *testing.T) {
	options := Options{Signature: &SignatureOptions{Enabled: true, Length: 4}}
	seed, err := StructureSeed("000102030405060708090a0b0c0d0e0f", options)
	if err != nil {
		t.Fatal(err)
	}
	config := seed.Configuration()
	if config.Features.Signature == nil {
		t.Fatal("expected producer signature config")
	}
	config.Features.Signature.Enabled = false
	config.Features.Signature.Length = 1
	if !seed.Configuration().ProducerSignatureEnabled() {
		t.Fatal("mutating Configuration() changed seed producer signature feature")
	}
	if got := seed.Configuration().Features.Signature.Length; got != 4 {
		t.Fatalf("seed signature length = %d after Configuration() mutation, want 4", got)
	}
	if err := seed.Verify(); err != nil {
		t.Fatalf("seed Verify after Configuration() mutation: %v", err)
	}
}
