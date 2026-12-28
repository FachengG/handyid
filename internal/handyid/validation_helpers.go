package handyid

// ValidateEnhancedCode validates a code's length, alphabet, checksum, and
// whole-ID no-adjacent-identical-character rules for the fixed Enhanced
// profile without requiring a seed or constructing a Generator.
//
// It is equivalent to ValidateCode(code, EnhancedOptions()). It does not trim
// surrounding whitespace; pass raw user input to
// [ValidateEnhancedCodeNormalized] (or call [Normalize] first). For Basic
// format-level checks use ValidateCode(code, BasicOptions()) or ValidCode;
// Enhanced total lengths include the checksum (default 4..16).
func ValidateEnhancedCode(code string) (FormatValidation, error) {
	return ValidateCode(code, EnhancedOptions())
}

// ValidEnhancedCode reports whether code is valid under the fixed Enhanced
// profile (see ValidateEnhancedCode). It returns false for invalid codes. It
// does not trim surrounding whitespace; use [ValidEnhancedCodeNormalized] for
// raw user input.
func ValidEnhancedCode(code string) bool {
	_, err := ValidateEnhancedCode(code)
	return err == nil
}

// ValidateEnhancedCodeNormalized trims surrounding whitespace (see Normalize,
// case is preserved) and then validates the result for the fixed Enhanced
// profile. It is equivalent to ValidateEnhancedCode(Normalize(code)) and is
// suitable for raw user input.
func ValidateEnhancedCodeNormalized(code string) (FormatValidation, error) {
	return ValidateEnhancedCode(Normalize(code))
}

// ValidEnhancedCodeNormalized reports whether code is valid under the fixed
// Enhanced profile after trimming surrounding whitespace (see
// ValidateEnhancedCodeNormalized). It returns false for invalid codes.
func ValidEnhancedCodeNormalized(code string) bool {
	_, err := ValidateEnhancedCodeNormalized(code)
	return err == nil
}

// ValidateCodeNormalized trims surrounding whitespace (see Normalize, case is
// preserved) and then validates the result with ValidateCode. Use this for raw
// user input; ValidateCode itself does not trim.
func ValidateCodeNormalized(code string, options Options) (FormatValidation, error) {
	return ValidateCode(Normalize(code), options)
}

// ValidCodeNormalized reports whether code is valid for options after trimming
// surrounding whitespace (see ValidateCodeNormalized). It returns false for
// invalid codes or invalid options. ValidateCode itself does not trim.
func ValidCodeNormalized(code string, options Options) bool {
	_, err := ValidateCodeNormalized(code, options)
	return err == nil
}
