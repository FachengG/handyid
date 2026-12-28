package handyid_test

import (
	"errors"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestValidateEnhancedCodeAndNormalized(t *testing.T) {
	result, err := ValidateEnhancedCode("r4JF")
	if err != nil || !result.Valid || !ValidEnhancedCode("r4JF") {
		t.Fatalf("ValidateEnhancedCode(r4JF) = %+v, %v", result, err)
	}
	if ValidEnhancedCode("3337") {
		t.Fatal("ValidEnhancedCode(3337) = true, want false")
	}
	_, err = ValidateEnhancedCode("3337")
	var codeErr *CodeError
	if !errors.As(err, &codeErr) || codeErr.Kind != CodeErrorKindReadability {
		t.Fatalf("ValidateEnhancedCode(3337) error = %v, want readability CodeError", err)
	}

	// ValidateCode does not trim; ValidateCodeNormalized trims surrounding
	// whitespace while preserving case.
	if _, err := ValidateEnhancedCode("  r4JF "); err == nil {
		t.Fatal("ValidateEnhancedCode accepted untrimmed input")
	}
	if ValidEnhancedCode("  r4JF ") {
		t.Fatal("ValidEnhancedCode accepted untrimmed input")
	}
	normalized, err := ValidateCodeNormalized("  r4JF\n", EnhancedOptions())
	if err != nil || !normalized.Valid || normalized.Code != "r4JF" {
		t.Fatalf("ValidateCodeNormalized = %+v, %v", normalized, err)
	}
	if _, err := ValidateCodeNormalized("r4jf", EnhancedOptions()); err == nil {
		t.Fatal("ValidateCodeNormalized accepted wrong case")
	}

	// ValidateEnhancedCodeNormalized trims surrounding whitespace and then
	// validates with the fixed Enhanced profile.
	enhancedNormalized, err := ValidateEnhancedCodeNormalized("  r4JF\n")
	if err != nil || !enhancedNormalized.Valid || enhancedNormalized.Code != "r4JF" ||
		enhancedNormalized.Length != len("r4JF") {
		t.Fatalf("ValidateEnhancedCodeNormalized = %+v, %v", enhancedNormalized, err)
	}
	if !ValidEnhancedCodeNormalized(" \tr4JF ") {
		t.Fatal("ValidEnhancedCodeNormalized rejected padded valid code")
	}
	for _, invalid := range []string{"r4jf", "3337", " 3337 ", "", "   "} {
		if ValidEnhancedCodeNormalized(invalid) {
			t.Fatalf("ValidEnhancedCodeNormalized(%q) = true, want false", invalid)
		}
	}
	_, err = ValidateEnhancedCodeNormalized(" 3337 ")
	if !errors.As(err, &codeErr) || codeErr.Kind != CodeErrorKindReadability {
		t.Fatalf("ValidateEnhancedCodeNormalized(3337) error = %v, want readability CodeError", err)
	}
}

func TestValidCodeNormalized(t *testing.T) {
	// Basic options: default alphabet, 4..12, no features.
	if !ValidCodeNormalized(" y4PR ", BasicOptions()) {
		t.Fatal("ValidCodeNormalized(Basic) rejected padded valid code")
	}
	if ValidCodeNormalized(" y4pr ", BasicOptions()) {
		t.Fatal("ValidCodeNormalized(Basic) accepted wrong case")
	}
	if ValidCodeNormalized(" y4PRy4PRy4PRy ", BasicOptions()) {
		t.Fatal("ValidCodeNormalized(Basic) accepted too-long code")
	}
	if ValidCodeNormalized(" \t\n ", BasicOptions()) {
		t.Fatal("ValidCodeNormalized(Basic) accepted blank input")
	}

	// Enhanced options: normalized validation agrees with the Enhanced helper.
	for _, code := range []string{"r4JF", "  r4JF\n", "\tr4JF "} {
		if !ValidCodeNormalized(code, EnhancedOptions()) {
			t.Fatalf("ValidCodeNormalized(Enhanced, %q) = false, want true", code)
		}
	}
	for _, code := range []string{"3337", " 3337 ", "r4jf", " r4jf "} {
		if ValidCodeNormalized(code, EnhancedOptions()) {
			t.Fatalf("ValidCodeNormalized(Enhanced, %q) = true, want false", code)
		}
	}

	// Invalid options report false rather than panicking.
	if ValidCodeNormalized(" y4PR ", Options{MinLength: 12, MaxLength: 4}) {
		t.Fatal("ValidCodeNormalized accepted invalid length options")
	}
}
