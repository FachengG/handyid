package handyid_test

import (
	"errors"
	"fmt"
	"math/big"
	"testing"

	. "github.com/FachengG/handyid"
)

func assertCodeError(t *testing.T, err error, kind string) *CodeError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want *CodeError kind %q", kind)
	}
	var codeErr *CodeError
	if !errors.As(err, &codeErr) {
		t.Fatalf("error %T (%v) is not *CodeError", err, err)
	}
	if codeErr.Kind != kind {
		t.Fatalf("CodeError.Kind = %q, want %q (error: %v)", codeErr.Kind, kind, err)
	}
	return codeErr
}

func TestBasicDecodeSlotStructuredErrors(t *testing.T) {
	gen := New("code-error-basic-seed")

	_, err := gen.DecodeSlot("y4")
	codeErr := assertCodeError(t, err, CodeErrorKindLength)
	if codeErr.Position != 0 || codeErr.Character != 0 {
		t.Fatalf("length CodeError position/character = %d/%d, want 0/0", codeErr.Position, codeErr.Character)
	}
	if codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != MinLength || codeErr.MaxLength != MaxLength {
		t.Fatalf("length CodeError fields = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("length error sentinels: err=%v", err)
	}
	if !errors.Is(err, ErrInvalidCode) || errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("length error matched unexpected sentinel: %v", err)
	}
	wantLengthText := "handyid: invalid identifier code: length 2 is outside the allowed range 4..12; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)"
	if err.Error() != wantLengthText {
		t.Fatalf("length error text = %q, want %q", err.Error(), wantLengthText)
	}

	_, err = gen.DecodeSlot("y4PX")
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 4 || codeErr.Character != 'X' {
		t.Fatalf("character CodeError position/character = %d/%q, want 4/'X'", codeErr.Position, codeErr.Character)
	}
	if codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != MinLength || codeErr.MaxLength != MaxLength {
		t.Fatalf("character CodeError fields = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("character error sentinels: err=%v", err)
	}
	wantCharacterText := "handyid: invalid identifier code: character 'X' at position 4 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)"
	if err.Error() != wantCharacterText {
		t.Fatalf("character error text = %q, want %q", err.Error(), wantCharacterText)
	}

	// Custom alphabet and bounds are reported in CodeError fields and text.
	custom, err := NewWithAlphabet("code-error-custom-seed", "0123456789")
	if err != nil {
		t.Fatal(err)
	}
	_, err = custom.DecodeSlot("00X0")
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 3 || codeErr.Character != 'X' || codeErr.AllowedAlphabet != "0123456789" {
		t.Fatalf("custom character CodeError = %+v", codeErr)
	}
	if codeErr.MinLength != MinLength || codeErr.MaxLength != MaxLength {
		t.Fatalf("custom bounds = %d..%d", codeErr.MinLength, codeErr.MaxLength)
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("custom character sentinels: %v", err)
	}
}

func mutateAlphabetByte(code string, alphabet string) string {
	if len(code) == 0 {
		return code
	}
	out := []byte(code)
	if alphabet[0] != out[0] {
		out[0] = alphabet[0]
	} else {
		out[0] = alphabet[1]
	}
	return string(out)
}

func TestEnhancedDecodeSlotStructuredErrors(t *testing.T) {
	options := EnhancedOptions()
	gen, err := NewWithOptions("code-error-enhanced-seed", options)
	if err != nil {
		t.Fatal(err)
	}

	_, err = gen.DecodeSlot("y4P")
	codeErr := assertCodeError(t, err, CodeErrorKindLength)
	if codeErr.Position != 0 || codeErr.Character != 0 || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 16 {
		t.Fatalf("enhanced length CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("enhanced length sentinels: %v", err)
	}
	wantLengthText := "handyid: invalid length bounds: length 3 is outside the allowed range 4..16"
	if err.Error() != wantLengthText {
		t.Fatalf("enhanced length text = %q, want %q", err.Error(), wantLengthText)
	}

	_, err = gen.DecodeSlot("y4PX")
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 4 || codeErr.Character != 'X' || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 16 {
		t.Fatalf("enhanced character CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("enhanced character sentinels: %v", err)
	}
	wantCharacterText := "handyid: invalid character: character 'X' at position 4 is not in the allowed alphabet 3457DFHJPRTaefhjnrty"
	if err.Error() != wantCharacterText {
		t.Fatalf("enhanced character text = %q, want %q", err.Error(), wantCharacterText)
	}

	// Valid Enhanced code then corrupt a character: checksum must fail first.
	valid, err := gen.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	mutated := mutateAlphabetByte(valid, BaseAlphabet)
	if mutated == valid {
		t.Fatal("mutation did not change code")
	}
	_, err = gen.DecodeSlot(mutated)
	codeErr = assertCodeError(t, err, CodeErrorKindChecksum)
	if codeErr.Position != 0 || codeErr.Character != 0 || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 16 || codeErr.ChecksumVersion != ChecksumVersion1 {
		t.Fatalf("enhanced checksum CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrChecksumMismatch) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("enhanced checksum sentinels: %v", err)
	}
	if err.Error() != "handyid: checksum mismatch" {
		t.Fatalf("enhanced checksum text = %q", err.Error())
	}

	// ValidateCode uses the same structured errors and preserve legacy text.
	_, err = ValidateCode(mutated, options)
	codeErr = assertCodeError(t, err, CodeErrorKindChecksum)
	if codeErr.ChecksumVersion != ChecksumVersion1 || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 16 {
		t.Fatalf("ValidateCode enhanced checksum CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrChecksumMismatch) || err.Error() != "handyid: checksum mismatch" {
		t.Fatalf("ValidateCode enhanced checksum err = %v", err)
	}

	_, err = ValidateCode("y4P", options)
	codeErr = assertCodeError(t, err, CodeErrorKindLength)
	if !errors.Is(err, ErrInvalidLength) || codeErr.MinLength != 4 || codeErr.MaxLength != 16 {
		t.Fatalf("ValidateCode enhanced length = %+v, %v", codeErr, err)
	}
	if err.Error() != "handyid: invalid length bounds: length 3 is outside the allowed range 4..16" {
		t.Fatalf("ValidateCode enhanced length text = %q", err.Error())
	}

	_, err = ValidateCode("y4PX", options)
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 4 || codeErr.Character != 'X' || !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("ValidateCode enhanced character = %+v, %v", codeErr, err)
	}
	if err.Error() != "handyid: invalid character: character 'X' at position 4 is not in the allowed alphabet 3457DFHJPRTaefhjnrty" {
		t.Fatalf("ValidateCode enhanced character text = %q", err.Error())
	}
}

func TestReadabilityViolationStructuredErrors(t *testing.T) {
	options := Options{Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}}
	gen, err := NewWithOptions("code-error-readability-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	const violating = "3345"
	_, err = gen.DecodeSlot(violating)
	codeErr := assertCodeError(t, err, CodeErrorKindReadability)
	if codeErr.Position != 2 || codeErr.Character != '3' || codeErr.CharacterRune != '3' ||
		codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 12 || codeErr.ChecksumVersion != 0 {
		t.Fatalf("readability decode CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrReadabilityViolation) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("readability sentinels: %v", err)
	}
	wantText := "handyid: readability constraint violated: character '3' repeats more than 1 times consecutively"
	if err.Error() != wantText {
		t.Fatalf("readability text = %q, want %q", err.Error(), wantText)
	}

	_, err = ValidateCode(violating, options)
	codeErr = assertCodeError(t, err, CodeErrorKindReadability)
	if codeErr.Position != 2 || codeErr.Character != '3' || codeErr.CharacterRune != '3' ||
		codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != 4 || codeErr.MaxLength != 12 {
		t.Fatalf("readability ValidateCode CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrReadabilityViolation) || err.Error() != wantText {
		t.Fatalf("ValidateCode readability err = %v, text %q", err, err.Error())
	}
}

func TestEnhancedReadabilityCodeErrorPosition(t *testing.T) {
	options := EnhancedOptions()
	_, err := ValidateCode("3337", options)
	codeErr := assertCodeError(t, err, CodeErrorKindReadability)
	if codeErr.Position != 2 || codeErr.Character != '3' || codeErr.CharacterRune != '3' {
		t.Fatalf("Enhanced ValidateCode(3337) CodeError = %+v, want position 2 character '3' rune '3'", codeErr)
	}
	if !errors.Is(err, ErrReadabilityViolation) || !errors.Is(err, ErrInvalidCode) || errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("Enhanced readability sentinels: %v", err)
	}
	wantText := "handyid: readability constraint violated: character '3' repeats more than 1 times consecutively"
	if err.Error() != wantText {
		t.Fatalf("Enhanced readability text = %q, want %q", err.Error(), wantText)
	}

	gen, err := NewWithOptions("code-error-enhanced-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	_, err = gen.DecodeSlot("3337")
	codeErr = assertCodeError(t, err, CodeErrorKindReadability)
	if codeErr.Position != 2 || codeErr.Character != '3' || codeErr.CharacterRune != '3' {
		t.Fatalf("Enhanced DecodeSlot(3337) CodeError = %+v, want position 2 character '3' rune '3'", codeErr)
	}
	if err.Error() != wantText {
		t.Fatalf("Enhanced DecodeSlot readability text = %q, want %q", err.Error(), wantText)
	}
}

func TestValidationOrderStructuredErrors(t *testing.T) {
	options := EnhancedOptions()
	gen, err := NewWithOptions("code-error-order-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		code string
		kind string
	}{
		{"length before character", "!!", CodeErrorKindLength},
		{"character before checksum and readability", "333!", CodeErrorKindCharacter},
		{"checksum before readability", "3334", CodeErrorKindChecksum},
		{"readability last", "3337", CodeErrorKindReadability},
	}
	for _, test := range cases {
		_, err := ValidateCode(test.code, options)
		assertCodeError(t, err, test.kind)
		_, err = gen.DecodeSlot(test.code)
		assertCodeError(t, err, test.kind)
	}
}

func TestCharacterErrorRuneUTF8(t *testing.T) {
	const code = "éabc"
	if _, err := ValidateCode(code, Options{}); err == nil {
		t.Fatal("ValidateCode(éabc) succeeded, want character error")
	} else {
		codeErr := assertCodeError(t, err, CodeErrorKindCharacter)
		if codeErr.Position != 1 || codeErr.Character != 0xC3 || codeErr.CharacterRune != 'é' {
			t.Fatalf("ValidateCode(éabc) CodeError = %+v, want position 1 byte 0xC3 rune 'é'", codeErr)
		}
		if !errors.Is(err, ErrInvalidCharacter) || !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("ValidateCode(éabc) sentinels: %v", err)
		}
	}
	gen := New("code-error-utf8-seed")
	_, err := gen.DecodeSlot(code)
	codeErr := assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 1 || codeErr.Character != 0xC3 || codeErr.CharacterRune != 'é' {
		t.Fatalf("DecodeSlot(éabc) CodeError = %+v, want position 1 byte 0xC3 rune 'é'", codeErr)
	}
	if !errors.Is(err, ErrInvalidCharacter) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("DecodeSlot(éabc) sentinels: %v", err)
	}
	// ASCII character errors keep the byte and report the matching rune.
	_, err = gen.DecodeSlot("y4PX")
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 4 || codeErr.Character != 'X' || codeErr.CharacterRune != 'X' {
		t.Fatalf("DecodeSlot(y4PX) CodeError = %+v, want position 4 character/rune 'X'", codeErr)
	}
}

func TestEncodeExhaustedStructuredErrors(t *testing.T) {
	assertEncodeExhausted := func(t *testing.T, err error) {
		t.Helper()
		codeErr := assertCodeError(t, err, CodeErrorKindExhausted)
		if codeErr.Error() != ErrExhausted.Error() {
			t.Fatalf("encode exhausted Error() = %q, want %q", codeErr.Error(), ErrExhausted.Error())
		}
		if !errors.Is(err, ErrExhausted) {
			t.Fatalf("encode exhausted does not match ErrExhausted: %v", err)
		}
		if errors.Is(err, ErrInvalidCode) {
			t.Fatalf("encode exhausted unexpectedly matches ErrInvalidCode: %v", err)
		}
		if errors.Is(err, ErrInvalidCharacter) || errors.Is(err, ErrInvalidLength) ||
			errors.Is(err, ErrChecksumMismatch) || errors.Is(err, ErrReadabilityViolation) {
			t.Fatalf("encode exhausted matched unexpected sentinel: %v", err)
		}
	}

	gen := New("code-error-encode-seed")
	_, err := gen.EncodeSlot(0)
	assertEncodeExhausted(t, err)
	_, err = gen.EncodeSlot(gen.TotalSlots() + 1)
	assertEncodeExhausted(t, err)
	_, err = Encode("code-error-encode-seed", 0)
	assertEncodeExhausted(t, err)
	_, err = gen.EncodeSlotBig(big.NewInt(0))
	assertEncodeExhausted(t, err)
	_, err = gen.EncodeSlotBig(big.NewInt(-1))
	assertEncodeExhausted(t, err)
	_, err = gen.EncodeSlotBig(nil)
	assertEncodeExhausted(t, err)
	_, err = gen.EncodeSlotBig(new(big.Int).Add(big.NewInt(gen.TotalSlots()), big.NewInt(1)))
	assertEncodeExhausted(t, err)

	// Feature paths (Enhanced capacity exceeds int64).
	enhanced, err := NewWithOptions("code-error-encode-enhanced-seed", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if enhanced.TotalSlots() != 0 || !enhanced.TotalSlotsOverflowsInt64() {
		t.Fatalf("Enhanced TotalSlots = %d, overflow = %v; want 0/true", enhanced.TotalSlots(), enhanced.TotalSlotsOverflowsInt64())
	}
	if code, err := enhanced.EncodeSlot(1); err != nil || code == "" {
		t.Fatalf("Enhanced EncodeSlot(1) = %q, %v", code, err)
	}
	_, err = enhanced.EncodeSlot(0)
	assertEncodeExhausted(t, err)
	_, err = enhanced.EncodeSlotBig(big.NewInt(0))
	assertEncodeExhausted(t, err)
	_, err = enhanced.EncodeSlotBig(new(big.Int).Add(enhanced.TotalSlotsBig(), big.NewInt(1)))
	assertEncodeExhausted(t, err)
	_, err = EncodeWithOptions("code-error-encode-enhanced-seed", EnhancedOptions(), 0)
	assertEncodeExhausted(t, err)
}

func TestBasicValidateCodeStructuredErrors(t *testing.T) {
	_, err := ValidateCode("y4", Options{})
	codeErr := assertCodeError(t, err, CodeErrorKindLength)
	if codeErr.Position != 0 || codeErr.Character != 0 || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 12 {
		t.Fatalf("basic ValidateCode length CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidLength) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("basic ValidateCode length sentinels: %v", err)
	}
	wantLengthText := "handyid: invalid length bounds: length 2 is outside the allowed range 4..12"
	if err.Error() != wantLengthText {
		t.Fatalf("basic ValidateCode length text = %q, want %q", err.Error(), wantLengthText)
	}

	_, err = ValidateCode("y4PX", Options{})
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 4 || codeErr.Character != 'X' || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 4 || codeErr.MaxLength != 12 {
		t.Fatalf("basic ValidateCode character CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCharacter) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("basic ValidateCode character sentinels: %v", err)
	}
	wantCharacterText := "handyid: invalid character: character 'X' at position 4 is not in the allowed alphabet 3457DFHJPRTaefhjnrty"
	if err.Error() != wantCharacterText {
		t.Fatalf("basic ValidateCode character text = %q, want %q", err.Error(), wantCharacterText)
	}
}

func TestCryptographicDecodeStructuredErrors(t *testing.T) {
	checksumOptions := Options{
		MinLength:     5,
		MaxLength:     8,
		Checksum:      &ChecksumOptions{Enabled: true, Version: ChecksumVersion1},
		Cryptographic: true,
	}
	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", checksumOptions)
	if err != nil {
		t.Fatal(err)
	}
	gen, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	code, err := gen.EncodeSlot(100)
	if err != nil {
		t.Fatal(err)
	}

	_, err = gen.DecodeSlot(code + "XXXX")
	codeErr := assertCodeError(t, err, CodeErrorKindLength)
	if codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != 5 || codeErr.MaxLength != 8 {
		t.Fatalf("crypto length CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidLength) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("crypto length sentinels: %v", err)
	}
	wantLengthText := fmt.Sprintf("handyid: invalid length bounds: length %d is outside the allowed range 5..8", len(code)+4)
	if err.Error() != wantLengthText {
		t.Fatalf("crypto length text = %q, want %q", err.Error(), wantLengthText)
	}

	_, err = gen.DecodeSlot("!" + code[1:])
	codeErr = assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 1 || codeErr.Character != '!' || codeErr.AllowedAlphabet != BaseAlphabet ||
		codeErr.MinLength != 5 || codeErr.MaxLength != 8 {
		t.Fatalf("crypto character CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrInvalidCharacter) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("crypto character sentinels: %v", err)
	}
	wantCharacterText := "handyid: invalid character: character '!' at position 1 is not in the allowed alphabet 3457DFHJPRTaefhjnrty"
	if err.Error() != wantCharacterText {
		t.Fatalf("crypto character text = %q, want %q", err.Error(), wantCharacterText)
	}

	mutated := mutateAlphabetByte(code, BaseAlphabet)
	_, err = gen.DecodeSlot(mutated)
	codeErr = assertCodeError(t, err, CodeErrorKindChecksum)
	if codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != 5 || codeErr.MaxLength != 8 ||
		codeErr.ChecksumVersion != ChecksumVersion1 {
		t.Fatalf("crypto checksum CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrChecksumMismatch) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("crypto checksum sentinels: %v", err)
	}
	if err.Error() != "handyid: checksum mismatch" {
		t.Fatalf("crypto checksum text = %q", err.Error())
	}

	_, err = ValidateCode(mutated, checksumOptions)
	codeErr = assertCodeError(t, err, CodeErrorKindChecksum)
	if codeErr.ChecksumVersion != ChecksumVersion1 || codeErr.MinLength != 5 || codeErr.MaxLength != 8 {
		t.Fatalf("crypto ValidateCode checksum CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("crypto ValidateCode checksum sentinel: %v", err)
	}

	// Readability violation in Cryptographic mode (no checksum).
	readabilityOptions := Options{
		Readability:   &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
		Cryptographic: true,
	}
	readabilitySeed, err := StructureSeed("000102030405060708090a0b0c0d0e0f", readabilityOptions)
	if err != nil {
		t.Fatal(err)
	}
	readabilityGen, err := readabilitySeed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	_, err = readabilityGen.DecodeSlot("3345")
	codeErr = assertCodeError(t, err, CodeErrorKindReadability)
	if codeErr.AllowedAlphabet != BaseAlphabet || codeErr.MinLength != 4 || codeErr.MaxLength != 12 {
		t.Fatalf("crypto readability CodeError = %+v", codeErr)
	}
	if !errors.Is(err, ErrReadabilityViolation) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("crypto readability sentinels: %v", err)
	}
	if err.Error() != "handyid: readability constraint violated: character '3' repeats more than 1 times consecutively" {
		t.Fatalf("crypto readability text = %q", err.Error())
	}
}

func TestCodeErrorSentinelMatching(t *testing.T) {
	// A nested CodeError still unwraps to its cause and matches Kind sentinels.
	gen := New("code-error-sentinel-seed")
	_, err := gen.DecodeSlot("!!")
	var codeErr *CodeError
	if !errors.As(err, &codeErr) {
		t.Fatalf("error = %v, not *CodeError", err)
	}
	if errors.Is(err, nil) {
		t.Fatal("errors.Is(err, nil) = true")
	}
	if !errors.Is(err, ErrInvalidCode) || !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("length sentinel mismatch: %v", err)
	}
	if errors.Is(err, ErrExhausted) || errors.Is(err, ErrChecksumMismatch) ||
		errors.Is(err, ErrReadabilityViolation) || errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("unexpected sentinel match: %v", err)
	}
	if codeErr.Kind != CodeErrorKindLength {
		t.Fatalf("kind = %q", codeErr.Kind)
	}
}

func TestCharacterErrorInvalidUTF8Rune(t *testing.T) {
	const code = "\xc3abc"
	_, err := ValidateCode(code, Options{})
	codeErr := assertCodeError(t, err, CodeErrorKindCharacter)
	if codeErr.Position != 1 || codeErr.Character != 0xC3 || codeErr.CharacterRune != 0 {
		t.Fatalf("invalid UTF-8 CodeError = %+v, want position 1 byte 0xC3 rune 0", codeErr)
	}
}

func TestSignedEncodeAndDecodeExhaustedCodeErrors(t *testing.T) {
	options := EnhancedOptions()
	options.Signature = &SignatureOptions{Enabled: true, Length: 4}
	generator, err := NewWithOptions("42", options)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte("0123456789abcdef")

	_, err = generator.SignSlot(0, key)
	codeErr := assertCodeError(t, err, CodeErrorKindExhausted)
	if err.Error() != ErrExhausted.Error() || !errors.Is(err, ErrExhausted) || errors.Is(err, ErrInvalidCode) {
		t.Fatalf("SignSlot(0) error = %v / %+v", err, codeErr)
	}

	_, err = generator.SignSlotBig(big.NewInt(-1), key)
	codeErr = assertCodeError(t, err, CodeErrorKindExhausted)
	if err.Error() != ErrExhausted.Error() || !errors.Is(err, ErrExhausted) || errors.Is(err, ErrInvalidCode) {
		t.Fatalf("SignSlotBig(-1) error = %v / %+v", err, codeErr)
	}

	// Enhanced 4..16 capacity exceeds int64; a signed ID for slot
	// MaxInt64+1 is valid for DecodeSignedSlotBig but overflows DecodeSignedSlot.
	aboveInt64 := new(big.Int).Add(big.NewInt(9223372036854775807), big.NewInt(1))
	code, err := generator.SignSlotBig(aboveInt64, key)
	if err != nil {
		t.Fatalf("SignSlotBig(MaxInt64+1): %v", err)
	}
	decodedBig, err := generator.DecodeSignedSlotBig(code, key)
	if err != nil || decodedBig.Cmp(aboveInt64) != 0 {
		t.Fatalf("DecodeSignedSlotBig = %v, %v; want %v", decodedBig, err, aboveInt64)
	}
	_, err = generator.DecodeSignedSlot(code, key)
	codeErr = assertCodeError(t, err, CodeErrorKindExhausted)
	if !errors.Is(err, ErrExhausted) || !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("DecodeSignedSlot overflow sentinels: %v", err)
	}
}
