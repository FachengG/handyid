package handyid_test

import (
	"errors"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestSeedAPIConstants(t *testing.T) {
	if BasicMinLength != 4 {
		t.Fatalf("BasicMinLength = %d, want 4", BasicMinLength)
	}
	if MinLength != 4 {
		t.Fatalf("MinLength = %d, want 4", MinLength)
	}
	if BasicMaxLength != 12 {
		t.Fatalf("BasicMaxLength = %d, want 12", BasicMaxLength)
	}
	if MaxLength != 12 {
		t.Fatalf("MaxLength = %d, want 12", MaxLength)
	}
	// Compile-time const assertion: assigning BasicTotalSlots to a const fails
	// to compile if BasicTotalSlots ever drifts back to a var.
	const basicTotalSlotsConst int64 = BasicTotalSlots
	if basicTotalSlotsConst != 4311578947360000 {
		t.Fatalf("BasicTotalSlots = %d, want 4311578947360000", basicTotalSlotsConst)
	}
	if BasicTotalSlots != TotalSlots {
		t.Fatalf("BasicTotalSlots = %d, want TotalSlots %d", BasicTotalSlots, TotalSlots)
	}
	if EnhancedMinLength != 4 || EnhancedMaxLength != 16 {
		t.Fatalf("Enhanced lengths = %d..%d, want 4..16", EnhancedMinLength, EnhancedMaxLength)
	}
	if SeedKindInvalid != SeedKind("invalid") {
		t.Fatalf("SeedKindInvalid = %q, want invalid", SeedKindInvalid)
	}
	format := FormatV1()
	if format.MinLength != BasicMinLength {
		t.Fatalf("FormatV1 min length = %d, want %d", format.MinLength, BasicMinLength)
	}
	if format.MaxLength != BasicMaxLength {
		t.Fatalf("FormatV1 max length = %d, want %d", format.MaxLength, BasicMaxLength)
	}
	if format.TotalSlots != BasicTotalSlots {
		t.Fatalf("FormatV1 total slots = %d, want %d", format.TotalSlots, BasicTotalSlots)
	}
}

func TestNormalizeSeedTrimsOnly(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"42", "42"},
		{" 42 ", "42"},
		{"\t a b \n", "a b"},
		{"   ", ""},
		{"", ""},
		{"HIDSEED1ABC", "HIDSEED1ABC"},
		{" a.HIDSEED1.b ", "a.HIDSEED1.b"},
	}
	for _, tc := range cases {
		if got := NormalizeSeed(tc.in); got != tc.want {
			t.Fatalf("NormalizeSeed(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// NormalizeSeed does not validate: malformed structured shapes pass through.
	if got := NormalizeSeed("  x.HIDSEED1  "); got != "x.HIDSEED1" {
		t.Fatalf("NormalizeSeed structured shape = %q", got)
	}
}

func TestValidatePlainSeed(t *testing.T) {
	structured, err := StructureSeed("0123456789abcdef", Options{})
	if err != nil {
		t.Fatal(err)
	}

	accepted := []string{
		"42",
		"a b",             // interior whitespace is allowed
		"HIDSEED1ABC",     // no dot-delimited HIDSEED field: plain
		"no-dot-HIDSEED1", // contains HIDSEED but has no field position: plain
	}
	for _, seed := range accepted {
		if err := ValidatePlainSeed(seed); err != nil {
			t.Fatalf("ValidatePlainSeed(%q) = %v, want nil", seed, err)
		}
	}

	rejected := []struct {
		name string
		seed string
		want error
	}{
		{"structured valid", structured.String(), ErrPlainSeedRequired},
		{"structured shape malformed", "a.HIDSEED1.b", ErrPlainSeedRequired},
		{"structured unsupported version shape", "a.HIDSEED2.b", ErrPlainSeedRequired},
		{"structured prefix shape", "a.HIDSEEDISH.b", ErrPlainSeedRequired},
		{"structured signed", structured.String() + ".sig", ErrPlainSeedRequired},
		{"empty", "", ErrInvalidSeed},
		{"spaces only", "   ", ErrInvalidSeed},
		{"tabs only", "\t\n", ErrInvalidSeed},
		{"leading space", " 42", ErrSeedWhitespace},
		{"trailing space", "42 ", ErrSeedWhitespace},
		{"both spaces", " 42 ", ErrSeedWhitespace},
		{"leading newline", "\n42", ErrSeedWhitespace},
		{"trailing tab", "42\t", ErrSeedWhitespace},
	}
	for _, tc := range rejected {
		err := ValidatePlainSeed(tc.seed)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: ValidatePlainSeed(%q) = %v, want %v", tc.name, tc.seed, err, tc.want)
		}
	}

	// Sentinel errors carry actionable hints while still matching errors.Is.
	structuredErr := ValidatePlainSeed(structured.String())
	for _, hint := range []string{"Structured Seed shape", "InspectSeed", "ParseStructuredSeed"} {
		if !strings.Contains(structuredErr.Error(), hint) {
			t.Fatalf("ValidatePlainSeed(structured) = %q, want hint %q", structuredErr, hint)
		}
	}
	whitespaceErr := ValidatePlainSeed(" 42 ")
	for _, hint := range []string{"NormalizeSeed", "trimming"} {
		if !strings.Contains(whitespaceErr.Error(), hint) {
			t.Fatalf("ValidatePlainSeed( 42 ) = %q, want hint %q", whitespaceErr, hint)
		}
	}
	if !errors.Is(whitespaceErr, ErrSeedWhitespace) {
		t.Fatalf("ValidatePlainSeed( 42 ) = %q, want ErrSeedWhitespace", whitespaceErr)
	}

	// A whitespace-only string is blank before it is whitespace-padded.
	if err := ValidatePlainSeed("   "); errors.Is(err, ErrSeedWhitespace) {
		t.Fatalf("ValidatePlainSeed(blank) = %v, want ErrInvalidSeed", err)
	}
}

func TestNewPlainCheckedMatchesBasic(t *testing.T) {
	generator, err := NewPlainChecked("42")
	if err != nil {
		t.Fatalf("NewPlainChecked(42): %v", err)
	}
	expected, err := NewChecked("42")
	if err != nil {
		t.Fatalf("NewChecked(42): %v", err)
	}
	plain, err := NewWithOptions("42", Options{})
	if err != nil {
		t.Fatalf("NewWithOptions(42): %v", err)
	}
	for _, other := range []*Generator{expected, plain} {
		if generator.Format() != other.Format() || generator.Alphabet() != other.Alphabet() ||
			generator.TotalSlots() != other.TotalSlots() {
			t.Fatalf("NewPlainChecked format/alphabet/total differ from Basic default")
		}
		for slot := int64(1); slot <= 100; slot++ {
			got, err := generator.EncodeSlot(slot)
			if err != nil {
				t.Fatalf("EncodeSlot(%d): %v", slot, err)
			}
			want, err := other.EncodeSlot(slot)
			if err != nil {
				t.Fatalf("reference EncodeSlot(%d): %v", slot, err)
			}
			if got != want {
				t.Fatalf("EncodeSlot(%d) = %q, want %q", slot, got, want)
			}
		}
	}
	code, err := generator.EncodeSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	if code != "y4PR" {
		t.Fatalf("EncodeSlot(1) for seed 42 = %q, want y4PR", code)
	}
}

func TestNewPlainCheckedBoundaries(t *testing.T) {
	// HIDSEED1ABC has no dot-delimited HIDSEED field, so it is a plain seed.
	for _, seed := range []string{"HIDSEED1ABC", "a b", "no-dot-HIDSEED1"} {
		generator, err := NewPlainChecked(seed)
		if err != nil {
			t.Fatalf("NewPlainChecked(%q) = %v, want nil", seed, err)
		}
		reference, err := NewChecked(seed)
		if err != nil {
			t.Fatalf("NewChecked(%q): %v", seed, err)
		}
		if generator.Format() != reference.Format() || generator.Alphabet() != reference.Alphabet() {
			t.Fatalf("NewPlainChecked(%q) differs from NewChecked", seed)
		}
	}

	structured, err := GenerateStructuredSeed(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	rejected := []struct {
		seed string
		want error
	}{
		{structured.String(), ErrPlainSeedRequired},
		{"a.HIDSEED1.b", ErrPlainSeedRequired},
		{"a.HIDSEED2.b", ErrPlainSeedRequired},
		{"", ErrInvalidSeed},
		{"   ", ErrInvalidSeed},
		{" 42", ErrSeedWhitespace},
		{"42 ", ErrSeedWhitespace},
		{" 42 ", ErrSeedWhitespace},
	}
	for _, tc := range rejected {
		generator, err := NewPlainChecked(tc.seed)
		if !errors.Is(err, tc.want) {
			t.Fatalf("NewPlainChecked(%q) error = %v, want %v", tc.seed, err, tc.want)
		}
		if generator != nil {
			t.Fatalf("NewPlainChecked(%q) returned non-nil generator with error", tc.seed)
		}
	}
	// NewPlainChecked propagates ValidatePlainSeed's wrapped hints unchanged.
	_, err = NewPlainChecked(structured.String())
	if err == nil || !strings.Contains(err.Error(), "InspectSeed") || !strings.Contains(err.Error(), "ParseStructuredSeed") {
		t.Fatalf("NewPlainChecked(structured) error = %q, want Structured Seed hint", err)
	}
	_, err = NewPlainChecked(" 42 ")
	if err == nil || !strings.Contains(err.Error(), "NormalizeSeed") || !strings.Contains(err.Error(), "trimming") {
		t.Fatalf("NewPlainChecked( 42 ) error = %q, want whitespace hint", err)
	}

	// ValidatePlainSeed and NewPlainChecked agree on the same classification.
	for _, seed := range []string{"42", "HIDSEED1ABC", "42 ", " 42 ", "", "a.HIDSEED1.b"} {
		validateErr := ValidatePlainSeed(seed)
		_, constructErr := NewPlainChecked(seed)
		if (validateErr == nil) != (constructErr == nil) {
			t.Fatalf("ValidatePlainSeed(%q)=%v disagrees with NewPlainChecked error=%v", seed, validateErr, constructErr)
		}
	}
}

func TestGeneratePlainSeed(t *testing.T) {
	first, err := GeneratePlainSeed()
	if err != nil {
		t.Fatalf("GeneratePlainSeed: %v", err)
	}
	second, err := GeneratePlainSeed()
	if err != nil {
		t.Fatalf("GeneratePlainSeed second: %v", err)
	}
	if len(first) != 32 {
		t.Fatalf("len(seed) = %d, want 32", len(first))
	}
	isLowerHex := func(value string) bool {
		for i := 0; i < len(value); i++ {
			ch := value[i]
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
				return false
			}
		}
		return true
	}
	if !isLowerHex(first) {
		t.Fatalf("GeneratePlainSeed = %q, want lowercase hex", first)
	}
	if !isLowerHex(second) {
		t.Fatalf("second GeneratePlainSeed = %q, want lowercase hex", second)
	}
	if first == second {
		t.Fatalf("two GeneratePlainSeed calls returned the same value %q", first)
	}
	if err := ValidatePlainSeed(first); err != nil {
		t.Fatalf("generated plain seed rejected: %v", err)
	}
	if _, err := NewPlainChecked(first); err != nil {
		t.Fatalf("NewPlainChecked(generated seed): %v", err)
	}
}

func TestInspectSeedPlain(t *testing.T) {
	info, err := InspectSeed("42")
	if err != nil {
		t.Fatalf("InspectSeed(42): %v", err)
	}
	want := SeedInfo{
		Kind:                     SeedKindLegacy,
		Valid:                    true,
		Profile:                  ProfileBasic,
		Alphabet:                 BaseAlphabet,
		MinLength:                MinLength,
		MaxLength:                MaxLength,
		Structured:               false,
		HasEd25519Signature:      false,
		SignatureKeyID:           "",
		Cryptographic:            false,
		ProducerSignature:        false,
		NeedsTrim:                false,
		PlainReady:               true,
		Checksum:                 false,
		Readability:              false,
		Enhanced:                 false,
		TotalSlots:               BasicTotalSlots,
		TotalSlotsText:           "4311578947360000",
		TotalSlotsOverflowsInt64: false,
	}
	if info != want {
		t.Fatalf("InspectSeed(42) =\n%+v\nwant\n%+v", info, want)
	}
	if _, err := NewPlainChecked("42"); err != nil {
		t.Fatalf("PlainReady seed rejected by NewPlainChecked: %v", err)
	}

	// Plain seeds keep ValidateSeed's verbatim semantics: surrounding
	// whitespace is accepted but flagged via NeedsTrim, and the seed is not
	// PlainReady because NewPlainChecked rejects it unless normalized.
	for _, seed := range []string{" 42 ", "\t42", "42\n"} {
		info, err := InspectSeed(seed)
		if err != nil {
			t.Fatalf("InspectSeed(%q): %v", seed, err)
		}
		if !info.Valid || info.Kind != SeedKindLegacy || !info.NeedsTrim || info.PlainReady ||
			info.Profile != ProfileBasic || info.Alphabet != BaseAlphabet ||
			info.MinLength != MinLength || info.MaxLength != MaxLength ||
			info.Structured || info.TotalSlots != BasicTotalSlots ||
			info.TotalSlotsText != "4311578947360000" || info.TotalSlotsOverflowsInt64 {
			t.Fatalf("InspectSeed(%q) = %+v, want valid legacy with NeedsTrim and not PlainReady", seed, info)
		}
		if _, err := NewPlainChecked(seed); !errors.Is(err, ErrSeedWhitespace) {
			t.Fatalf("NewPlainChecked(%q) error = %v, want ErrSeedWhitespace for non-PlainReady seed", seed, err)
		}
	}

	for _, seed := range []string{"a b", "HIDSEED1ABC", "no-dot-HIDSEED1"} {
		info, err := InspectSeed(seed)
		if err != nil {
			t.Fatalf("InspectSeed(%q): %v", seed, err)
		}
		if !info.Valid || info.Kind != SeedKindLegacy || info.NeedsTrim || !info.PlainReady ||
			info.Structured || info.Checksum || info.Readability || info.Enhanced ||
			info.TotalSlots != BasicTotalSlots || info.TotalSlotsText != "4311578947360000" ||
			info.TotalSlotsOverflowsInt64 {
			t.Fatalf("InspectSeed(%q) = %+v, want valid untrimmed PlainReady plain legacy", seed, info)
		}
		if _, err := NewPlainChecked(seed); err != nil {
			t.Fatalf("NewPlainChecked(%q) rejected PlainReady seed: %v", seed, err)
		}
	}
}

func TestInspectSeedInvalid(t *testing.T) {
	for _, seed := range []string{"", "   ", "\t\n"} {
		info, err := InspectSeed(seed)
		if !errors.Is(err, ErrInvalidSeed) {
			t.Fatalf("InspectSeed(%q) error = %v, want ErrInvalidSeed", seed, err)
		}
		if info.Kind != SeedKindInvalid || info.Valid || info.Structured || !info.NeedsTrim ||
			info.PlainReady || info.Checksum || info.Readability || info.Enhanced ||
			info.TotalSlots != 0 || info.TotalSlotsText != "" || info.TotalSlotsOverflowsInt64 {
			t.Fatalf("InspectSeed(%q) = %+v, want invalid NeedsTrim with zero derived fields", seed, info)
		}
	}
}

func TestInspectSeedStructuredBasic(t *testing.T) {
	structured, err := StructureSeed("0123456789abcdef", Options{})
	if err != nil {
		t.Fatal(err)
	}
	info, err := InspectSeed(structured.String())
	if err != nil {
		t.Fatalf("InspectSeed(structured): %v", err)
	}
	want := SeedInfo{
		Kind:                     SeedKindStructured,
		Valid:                    true,
		Profile:                  ProfileBasic,
		Alphabet:                 BaseAlphabet,
		MinLength:                4,
		MaxLength:                12,
		Structured:               true,
		HasEd25519Signature:      false,
		SignatureKeyID:           "",
		Cryptographic:            false,
		ProducerSignature:        false,
		NeedsTrim:                false,
		PlainReady:               false,
		Checksum:                 false,
		Readability:              false,
		Enhanced:                 false,
		TotalSlots:               BasicTotalSlots,
		TotalSlotsText:           "4311578947360000",
		TotalSlotsOverflowsInt64: false,
	}
	if info != want {
		t.Fatalf("InspectSeed(structured basic) =\n%+v\nwant\n%+v", info, want)
	}
}

func TestInspectSeedStructuredEnhancedSigned(t *testing.T) {
	structured, err := GenerateStructuredSeed(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	_ = publicKey
	signed, err := structured.SignEd25519(privateKey, "inspect-key-1")
	if err != nil {
		t.Fatal(err)
	}
	info, err := InspectSeed(signed.String())
	if err != nil {
		t.Fatalf("InspectSeed(signed enhanced): %v", err)
	}
	want := SeedInfo{
		Kind:                     SeedKindStructured,
		Valid:                    true,
		Profile:                  ProfileEnhanced,
		Alphabet:                 BaseAlphabet,
		MinLength:                4,
		MaxLength:                16,
		Structured:               true,
		HasEd25519Signature:      true,
		SignatureKeyID:           "inspect-key-1",
		Cryptographic:            false,
		ProducerSignature:        false,
		NeedsTrim:                false,
		PlainReady:               false,
		Checksum:                 true,
		Readability:              true,
		Enhanced:                 true,
		TotalSlots:               0,
		TotalSlotsText:           "16024522975128986079",
		TotalSlotsOverflowsInt64: true,
	}
	if info != want {
		t.Fatalf("InspectSeed(signed enhanced) =\n%+v\nwant\n%+v", info, want)
	}
	total, err := CapacityForOptionsBig(EnhancedOptions())
	if err != nil {
		t.Fatalf("CapacityForOptionsBig(EnhancedOptions): %v", err)
	}
	if total.String() != want.TotalSlotsText || total.IsInt64() {
		t.Fatalf("Enhanced capacity = %s (IsInt64=%v), want %s overflowing int64", total, total.IsInt64(), want.TotalSlotsText)
	}

	// Unsigned enhanced seed reports no Ed25519 signature and empty key ID.
	unsignedInfo, err := InspectSeed(structured.String())
	if err != nil {
		t.Fatalf("InspectSeed(unsigned enhanced): %v", err)
	}
	if unsignedInfo.HasEd25519Signature || unsignedInfo.SignatureKeyID != "" {
		t.Fatalf("unsigned enhanced signature info = %+v", unsignedInfo)
	}
	if unsignedInfo.Profile != ProfileEnhanced || unsignedInfo.MinLength != 4 || unsignedInfo.MaxLength != 16 {
		t.Fatalf("unsigned enhanced profile info = %+v", unsignedInfo)
	}
}

func TestInspectSeedStructuredFeatureFlags(t *testing.T) {
	cryptographic, err := GenerateStructuredSeed(CryptographicOptions())
	if err != nil {
		t.Fatal(err)
	}
	cryptoInfo, err := InspectSeed(cryptographic.String())
	if err != nil {
		t.Fatalf("InspectSeed(cryptographic): %v", err)
	}
	if !cryptoInfo.Valid || !cryptoInfo.Structured || !cryptoInfo.Cryptographic || cryptoInfo.ProducerSignature {
		t.Fatalf("cryptographic info = %+v", cryptoInfo)
	}
	if cryptoInfo.Profile != ProfileCustom {
		t.Fatalf("cryptographic profile = %q, want %q", cryptoInfo.Profile, ProfileCustom)
	}
	if cryptoInfo.PlainReady || cryptoInfo.Checksum || cryptoInfo.Readability || cryptoInfo.Enhanced {
		t.Fatalf("cryptographic feature/capacity flags = %+v", cryptoInfo)
	}
	if cryptoInfo.TotalSlotsText == "" {
		t.Fatalf("cryptographic TotalSlotsText empty: %+v", cryptoInfo)
	}

	signedOptions := EnhancedOptions()
	signedOptions.Signature = &SignatureOptions{Enabled: true, Length: 8, Placement: SignaturePlacementAfterChecksum}
	producer, err := GenerateStructuredSeed(signedOptions)
	if err != nil {
		t.Fatal(err)
	}
	producerInfo, err := InspectSeed(producer.String())
	if err != nil {
		t.Fatalf("InspectSeed(producer signature): %v", err)
	}
	if !producerInfo.Valid || !producerInfo.ProducerSignature || producerInfo.Cryptographic {
		t.Fatalf("producer signature info = %+v", producerInfo)
	}
	if producerInfo.HasEd25519Signature {
		t.Fatalf("producer signature ID feature must not set seed Ed25519 signature flag: %+v", producerInfo)
	}
	if producerInfo.Profile != ProfileEnhanced || producerInfo.MinLength != 4 || producerInfo.MaxLength != 16 {
		t.Fatalf("producer signature profile info = %+v", producerInfo)
	}
	if producerInfo.PlainReady || !producerInfo.Checksum || !producerInfo.Readability || !producerInfo.Enhanced ||
		producerInfo.TotalSlots != 0 || producerInfo.TotalSlotsText != "16024522975128986079" ||
		!producerInfo.TotalSlotsOverflowsInt64 {
		t.Fatalf("producer signature feature/capacity info = %+v", producerInfo)
	}
}

func TestInspectSeedStructuredMalformed(t *testing.T) {
	cases := []string{
		"a.HIDSEED1.b",
		"a.HIDSEED2.b",
		"0123456789abcdef.HIDSEED1.bad.bad",
	}
	for _, seed := range cases {
		info, err := InspectSeed(seed)
		if err == nil {
			t.Fatalf("InspectSeed(%q) error = nil, want parse error", seed)
		}
		if info.Kind != SeedKindStructured || info.Valid || !info.Structured || info.NeedsTrim ||
			info.PlainReady || info.Checksum || info.Readability || info.Enhanced ||
			info.TotalSlots != 0 || info.TotalSlotsText != "" || info.TotalSlotsOverflowsInt64 {
			t.Fatalf("InspectSeed(%q) = %+v, want invalid structured with zero derived fields", seed, info)
		}
	}

	// One corrupted-but-structured example must match the underlying parser
	// error sentinel so callers can use errors.Is.
	_, err := InspectSeed("a.HIDSEED1.b")
	if !errors.Is(err, ErrInvalidStructuredSeed) {
		t.Fatalf("InspectSeed(a.HIDSEED1.b) error = %v, want ErrInvalidStructuredSeed", err)
	}
}

func TestInspectSeedDoesNotLeakSeedMaterial(t *testing.T) {
	const master = "0123456789abcdef0123456789abcdef"
	structured, err := StructureSeed(master, Options{})
	if err != nil {
		t.Fatal(err)
	}
	info, err := InspectSeed(structured.String())
	if err != nil {
		t.Fatal(err)
	}
	// SeedInfo contains no raw seed fields; guard against accidental text
	// exposure of Structured Seed master material in diagnostics.
	rendered := strings.Join([]string{info.Profile, info.Alphabet, info.SignatureKeyID}, " ")
	if info.Alphabet == "" || strings.Contains(rendered, master) {
		t.Fatalf("InspectSeed metadata leaked or omitted alphabet: %+v", info)
	}
}
