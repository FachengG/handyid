//go:build js && wasm
// +build js,wasm

// WebAssembly (GOOS=js GOARCH=wasm) bridge for handyid.
//
// Go's wasm_exec.js loads this module; main registers the low-level functions
// on globalThis.__handyid and blocks forever. The JavaScript wrapper in
// bindings/js/handyid.mjs layers an ergonomic API, error types, and BigInt
// slot handling on top. Slots cross the bridge as decimal strings so 64-bit
// slots above 2^53 never lose precision in JavaScript.
package main

import (
	"encoding/json"
	"errors"
	"strconv"
	"syscall/js"

	"github.com/FachengG/handyid"
)

func main() {
	api := map[string]interface{}{
		"encode":                       js.FuncOf(encode),
		"decode":                       js.FuncOf(decode),
		"validate":                     js.FuncOf(validate),
		"valid":                        js.FuncOf(valid),
		"alphabet":                     js.FuncOf(alphabet),
		"normalize":                    js.FuncOf(normalize),
		"constants":                    js.FuncOf(constants),
		"totalSlots":                   js.FuncOf(totalSlots),
		"capacityWithFeatures":         js.FuncOf(capacityWithFeatures),
		"capacityWithFeatures128":      js.FuncOf(capacityWithFeatures128),
		"shuffledAlphabetWithFeatures": js.FuncOf(shuffledAlphabetWithFeatures),
		"encodeWithFeatures":           js.FuncOf(encodeWithFeatures),
		"decodeWithFeatures":           js.FuncOf(decodeWithFeatures),
		"validateCodeWithFeatures":     js.FuncOf(validateCodeWithFeatures),
		"validateChecksum":             js.FuncOf(validateChecksum),
		"suggestCorrectionsJSON":       js.FuncOf(suggestCorrectionsJSON),
		"profileActiveKeyID":           js.FuncOf(profileActiveKeyID),
		"profileEncode":                js.FuncOf(profileEncode),
		"profileDecode":                js.FuncOf(profileDecode),
		"seedStructure":                js.FuncOf(seedStructure),
		"seedGenerate":                 js.FuncOf(seedGenerate),
		"seedMigrate":                  js.FuncOf(seedMigrate),
		"seedInspectJSON":              js.FuncOf(seedInspectJSON),
		"seedEncode":                   js.FuncOf(seedEncode),
		"seedDecode":                   js.FuncOf(seedDecode),
		"seedValidate":                 js.FuncOf(seedValidate),
		"seedKeygen":                   js.FuncOf(seedKeygen),
		"seedSign":                     js.FuncOf(seedSign),
		"seedVerifyJSON":               js.FuncOf(seedVerifyJSON),
		"seedRemoveSignature":          js.FuncOf(seedRemoveSignature),
	}
	js.Global().Set("__handyid", js.ValueOf(api))
	select {}
}

func ok(fields map[string]interface{}) map[string]interface{} {
	fields["ok"] = true
	return fields
}

func failure(code, message string) map[string]interface{} {
	return map[string]interface{}{
		"ok":      false,
		"error":   code,
		"message": message,
	}
}

func errorCode(err error) string {
	// CodeError synthetically matches ErrInvalidCode in addition to its
	// specific kind sentinel; classify the underlying legacy cause so feature
	// error codes (checksum, readability, length, character) stay unchanged.
	var codeErr *handyid.CodeError
	if errors.As(err, &codeErr) && codeErr != nil {
		if cause := codeErr.Unwrap(); cause != nil {
			err = cause
		}
	}
	switch {
	case errors.Is(err, handyid.ErrInvalidSeed):
		return "invalid_seed"
	case errors.Is(err, handyid.ErrExhausted):
		return "exhausted"
	case errors.Is(err, handyid.ErrInvalidCode):
		return "invalid_code"
	case errors.Is(err, handyid.ErrInvalidAlphabet):
		return "invalid_alphabet"
	case errors.Is(err, handyid.ErrInvalidLength):
		return "invalid_length"
	case errors.Is(err, handyid.ErrChecksumMismatch):
		return "checksum_mismatch"
	case errors.Is(err, handyid.ErrChecksumNotEnabled):
		return "checksum_not_enabled"
	case errors.Is(err, handyid.ErrInvalidCharacter):
		return "invalid_character"
	case errors.Is(err, handyid.ErrUnsupportedChecksumBase):
		return "unsupported_checksum_base"
	case errors.Is(err, handyid.ErrUnsupportedChecksumVersion):
		return "unsupported_checksum_version"
	case errors.Is(err, handyid.ErrReadabilityViolation):
		return "readability_violation"
	case errors.Is(err, handyid.ErrInvalidReadability):
		return "invalid_readability"
	case errors.Is(err, handyid.ErrReadabilityCapacity):
		return "readability_capacity"
	case errors.Is(err, handyid.ErrUnknownFormatVersion):
		return "unknown_format_version"
	case errors.Is(err, handyid.ErrProfileRequired):
		return "profile_required"
	case errors.Is(err, handyid.ErrUnknownKeyID):
		return "unknown_key_id"
	case errors.Is(err, handyid.ErrInvalidProfile):
		return "invalid_profile"
	case errors.Is(err, handyid.ErrInvalidStructuredSeed):
		return "invalid_structured_seed"
	case errors.Is(err, handyid.ErrUnsupportedSeedVersion):
		return "unsupported_seed_version"
	case errors.Is(err, handyid.ErrUnsupportedEncodingAlgorithm):
		return "unsupported_encoding_algorithm"
	case errors.Is(err, handyid.ErrStructuredSeedHashMismatch):
		return "structured_seed_hash_mismatch"
	case errors.Is(err, handyid.ErrUnsupportedSeedConfigField):
		return "unsupported_seed_config_field"
	case errors.Is(err, handyid.ErrStructuredSeedOptionsConflict):
		return "structured_seed_options_conflict"
	case errors.Is(err, handyid.ErrInvalidEnhancedProfile):
		return "invalid_enhanced_profile"
	case errors.Is(err, handyid.ErrInvalidMasterSeed):
		return "invalid_master_seed"
	case errors.Is(err, handyid.ErrSignatureVerificationFailed):
		return "signature_verification_failed"
	case errors.Is(err, handyid.ErrTrustedPublicKeyRequired):
		return "trusted_public_key_required"
	case errors.Is(err, handyid.ErrInvalidPrivateKey):
		return "invalid_private_key"
	case errors.Is(err, handyid.ErrInvalidPublicKey):
		return "invalid_public_key"
	case errors.Is(err, handyid.ErrUnsupportedSignatureAlgorithm):
		return "unsupported_signature_algorithm"
	case errors.Is(err, handyid.ErrUnsupportedSignatureVersion):
		return "unsupported_signature_version"
	case errors.Is(err, handyid.ErrMalformedSignatureBlock):
		return "malformed_signature_block"
	case errors.Is(err, handyid.ErrCapacityOverflow):
		return "capacity_overflow"
	case errors.Is(err, handyid.ErrCryptographicSeedRequired):
		return "cryptographic_seed_required"
	case errors.Is(err, handyid.ErrCryptographicDomain):
		return "cryptographic_domain"
	case errors.Is(err, handyid.ErrUnsupportedCryptographicSuite):
		return "unsupported_cryptographic_suite"
	default:
		return "internal"
	}
}

func optionalAlphabetArg(args []js.Value, index int) (string, bool) {
	if len(args) <= index || args[index].Type() == js.TypeUndefined {
		return "", true
	}
	if args[index].Type() != js.TypeString {
		return "", false
	}
	return args[index].String(), true
}

func lengthArgOrZero(args []js.Value, index int) (int, bool) {
	if len(args) <= index || args[index].Type() == js.TypeUndefined || args[index].Type() == js.TypeNull {
		return 0, true
	}
	if args[index].Type() != js.TypeNumber {
		return 0, false
	}
	value := args[index].Float()
	if value != float64(int(value)) || value < -2147483648 || value > 2147483647 {
		return 0, false
	}
	return int(value), true
}

func optionsFromArgs(alphabetArg, minArg, maxArg int, args []js.Value) (handyid.Options, string) {
	alphabet, ok := optionalAlphabetArg(args, alphabetArg)
	if !ok {
		return handyid.Options{}, "invalid_alphabet"
	}
	minLength, ok := lengthArgOrZero(args, minArg)
	if !ok {
		return handyid.Options{}, "invalid_length"
	}
	maxLength, ok := lengthArgOrZero(args, maxArg)
	if !ok {
		return handyid.Options{}, "invalid_length"
	}
	return handyid.Options{Alphabet: alphabet, MinLength: minLength, MaxLength: maxLength}, ""
}

func stringArg(args []js.Value, index int) (string, bool) {
	if len(args) <= index || args[index].Type() != js.TypeString {
		return "", false
	}
	return args[index].String(), true
}

func boolArgOrFalse(args []js.Value, index int) bool {
	if len(args) <= index || args[index].Type() != js.TypeBoolean {
		return false
	}
	return args[index].Bool()
}

func encode(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	slotText, okSlot := stringArg(args, 1)
	if !okSlot {
		return failure("invalid_slot", "slot must be a decimal string")
	}
	slot, err := strconv.ParseInt(slotText, 10, 64)
	if err != nil {
		return failure("invalid_slot", "slot must be a signed 64-bit integer")
	}
	options, optionCode := optionsFromArgs(2, 3, 4, args)
	if optionCode != "" {
		return failure(optionCode, "invalid options argument")
	}
	encoded, err := handyid.EncodeWithOptions(seed, options, slot)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"code": encoded})
}

func decode(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	code, okCode := stringArg(args, 1)
	if !okCode {
		return failure("invalid_code", "code must be a string")
	}
	options, optionCode := optionsFromArgs(2, 3, 4, args)
	if optionCode != "" {
		return failure(optionCode, "invalid options argument")
	}
	slot, err := handyid.DecodeWithOptions(seed, options, code)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"slot": strconv.FormatInt(slot, 10)})
}

func validate(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	input, okInput := stringArg(args, 1)
	if !okInput {
		return failure("invalid_code", "input must be a string")
	}
	trim := boolArgOrFalse(args, 2)
	options, optionCode := optionsFromArgs(3, 4, 5, args)
	if optionCode != "" {
		return failure(optionCode, "invalid options argument")
	}
	validator, err := handyid.NewValidatorWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	var normalized string
	var slot int64
	if trim {
		normalized, slot, err = validator.ValidateInput(input)
	} else {
		normalized = input
		slot, err = validator.Validate(input)
	}
	if err != nil {
		response := failure(errorCode(err), err.Error())
		response["code"] = normalized
		return response
	}
	return ok(map[string]interface{}{
		"code": normalized,
		"slot": strconv.FormatInt(slot, 10),
	})
}

func valid(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	code, okCode := stringArg(args, 1)
	if !okCode {
		return ok(map[string]interface{}{"valid": false})
	}
	options, optionCode := optionsFromArgs(2, 3, 4, args)
	if optionCode != "" {
		return failure(optionCode, "invalid options argument")
	}
	generator, err := handyid.NewWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"valid": generator.ValidCode(code)})
}

func alphabet(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	options, optionCode := optionsFromArgs(1, 2, 3, args)
	if optionCode != "" {
		return failure(optionCode, "invalid options argument")
	}
	generator, err := handyid.NewWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"alphabet": generator.Alphabet()})
}

func totalSlots(_ js.Value, args []js.Value) interface{} {
	alphabetValue, okAlphabet := optionalAlphabetArg(args, 0)
	if !okAlphabet {
		return failure("invalid_alphabet", "alphabet must be a string")
	}
	minLength, okMin := lengthArgOrZero(args, 1)
	if !okMin {
		return failure("invalid_length", "minLength must be an integer")
	}
	maxLength, okMax := lengthArgOrZero(args, 2)
	if !okMax {
		return failure("invalid_length", "maxLength must be an integer")
	}
	total, err := handyid.CapacityForOptions(handyid.Options{
		Alphabet:  alphabetValue,
		MinLength: minLength,
		MaxLength: maxLength,
	})
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"total": strconv.FormatInt(total, 10)})
}

func normalize(_ js.Value, args []js.Value) interface{} {
	input, okInput := stringArg(args, 0)
	if !okInput {
		input = ""
	}
	return ok(map[string]interface{}{"code": handyid.Normalize(input)})
}

func constants(_ js.Value, _ []js.Value) interface{} {
	return ok(map[string]interface{}{
		"format_version":           handyid.FormatVersion,
		"min_length":               handyid.MinLength,
		"max_length":               handyid.MaxLength,
		"total_slots":              strconv.FormatInt(handyid.TotalSlots, 10),
		"base_alphabet":            handyid.BaseAlphabet,
		"checksum_default_version": handyid.ChecksumVersion1,
		"checksum_width":           handyid.ChecksumWidth,
	})
}

// --- Optional feature exports ---

func featureOptionsFromArgs(args []js.Value, alphabetIndex, settingsIndex int) (handyid.Options, string) {
	alphabet, ok := optionalAlphabetArg(args, alphabetIndex)
	if !ok {
		return handyid.Options{}, "invalid_alphabet"
	}
	minLength, ok := lengthArgOrZero(args, alphabetIndex+1)
	if !ok {
		return handyid.Options{}, "invalid_length"
	}
	maxLength, ok := lengthArgOrZero(args, alphabetIndex+2)
	if !ok {
		return handyid.Options{}, "invalid_length"
	}
	settingsText := ""
	if len(args) > settingsIndex && args[settingsIndex].Type() != js.TypeUndefined && args[settingsIndex].Type() != js.TypeNull {
		if args[settingsIndex].Type() != js.TypeString {
			return handyid.Options{}, "invalid_readability"
		}
		settingsText = args[settingsIndex].String()
	}
	options, err := handyid.ParseFeatureSettingsJSON(settingsText)
	if err != nil {
		return handyid.Options{}, errorCode(err)
	}
	options.Alphabet = alphabet
	options.MinLength = minLength
	options.MaxLength = maxLength
	return options, ""
}

func capacityWithFeatures(_ js.Value, args []js.Value) interface{} {
	options, code := featureOptionsFromArgs(args, 0, 3)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	total, err := handyid.CapacityForOptions(options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"total": strconv.FormatInt(total, 10)})
}

func shuffledAlphabetWithFeatures(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	generator, err := handyid.NewWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"alphabet": generator.Alphabet()})
}

func encodeWithFeatures(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	slotText, okSlot := stringArg(args, 1)
	if !okSlot {
		return failure("exhausted", "slot must be a decimal string")
	}
	slot, err := strconv.ParseInt(slotText, 10, 64)
	if err != nil {
		return failure("exhausted", "slot must be a signed 64-bit integer")
	}
	options, code := featureOptionsFromArgs(args, 2, 5)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	generator, err := handyid.NewWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	encoded, err := generator.EncodeSlot(slot)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"code": encoded})
}

func decodeWithFeatures(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_seed", "seed must be a string")
	}
	codeValue, okCode := stringArg(args, 1)
	if !okCode {
		return failure("invalid_code", "code must be a string")
	}
	options, code := featureOptionsFromArgs(args, 2, 5)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	generator, err := handyid.NewWithOptions(seed, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	slot, err := generator.DecodeSlot(codeValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"slot": strconv.FormatInt(slot, 10)})
}

func validateCodeWithFeatures(_ js.Value, args []js.Value) interface{} {
	codeValue, okCode := stringArg(args, 0)
	if !okCode {
		return failure("invalid_character", "code must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	validation, err := handyid.ValidateCode(codeValue, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{
		"valid":            true,
		"code":             validation.Code,
		"data":             validation.Data,
		"checksum":         validation.Checksum,
		"checksum_ok":      validation.ChecksumOK,
		"readability_ok":   validation.ReadabilityOK,
		"length":           validation.Length,
		"data_length":      validation.DataLength,
		"checksum_version": validation.ChecksumVersion,
	})
}

func validateChecksum(_ js.Value, args []js.Value) interface{} {
	codeValue, okCode := stringArg(args, 0)
	if !okCode {
		return failure("invalid_character", "code must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	validation, err := handyid.ValidateChecksum(codeValue, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{
		"valid":            true,
		"code":             validation.Code,
		"data":             validation.Data,
		"checksum":         validation.Checksum,
		"checksum_ok":      validation.ChecksumOK,
		"length":           validation.Length,
		"data_length":      validation.DataLength,
		"checksum_version": validation.ChecksumVersion,
	})
}

func suggestCorrectionsJSON(_ js.Value, args []js.Value) interface{} {
	input, okInput := stringArg(args, 0)
	if !okInput {
		return failure("invalid_character", "input must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	expectedLength, okExpected := lengthArgOrZero(args, 5)
	if !okExpected {
		return failure("invalid_length", "expectedLength must be an integer")
	}
	result, err := handyid.SuggestCorrections(input, handyid.CorrectionOptions{
		Options:            options,
		ExpectedLength:     expectedLength,
		IncludeNonAdjacent: boolArgOrFalse(args, 6),
	})
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return failure("internal", "failed to encode correction result")
	}
	return ok(map[string]interface{}{"json": string(encoded)})
}

func profileActiveKeyID(_ js.Value, args []js.Value) interface{} {
	path, okPath := stringArg(args, 0)
	if !okPath {
		return failure("invalid_profile", "path must be a string")
	}
	store, err := handyid.LoadSeedProfiles(path)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"key_id": store.ActiveKeyID()})
}

func profileEncode(_ js.Value, args []js.Value) interface{} {
	path, okPath := stringArg(args, 0)
	keyID, okKey := stringArg(args, 1)
	slotText, okSlot := stringArg(args, 2)
	if !okPath || !okKey {
		return failure("invalid_profile", "path and keyID must be strings")
	}
	if !okSlot {
		return failure("exhausted", "slot must be a decimal string")
	}
	slot, err := strconv.ParseInt(slotText, 10, 64)
	if err != nil {
		return failure("exhausted", "slot must be a signed 64-bit integer")
	}
	store, err := handyid.LoadSeedProfiles(path)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	code, err := store.EncodeWithKeyID(keyID, slot)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"code": code})
}

func profileDecode(_ js.Value, args []js.Value) interface{} {
	path, okPath := stringArg(args, 0)
	keyID, okKey := stringArg(args, 1)
	formatVersion, okFormat := lengthArgOrZero(args, 2)
	codeValue, okCode := stringArg(args, 3)
	if !okPath || !okKey {
		return failure("invalid_profile", "path and keyID must be strings")
	}
	if !okFormat {
		return failure("unknown_format_version", "formatVersion must be an integer")
	}
	if !okCode {
		return failure("invalid_code", "code must be a string")
	}
	store, err := handyid.LoadSeedProfiles(path)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	slot, err := store.DecodeWithFormatVersion(formatVersion, keyID, codeValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"slot": strconv.FormatInt(slot, 10)})
}

// --- Structured Seed exports ---

func seedStructure(_ js.Value, args []js.Value) interface{} {
	randomMaterial, okRandom := stringArg(args, 0)
	if !okRandom {
		return failure("invalid_seed", "randomMaterial must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	seed, err := handyid.StructureSeed(randomMaterial, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"seed": seed.String()})
}

func seedGenerate(_ js.Value, args []js.Value) interface{} {
	options, code := featureOptionsFromArgs(args, 0, 3)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	seed, err := handyid.GenerateStructuredSeed(options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"seed": seed.String()})
}

func seedMigrate(_ js.Value, args []js.Value) interface{} {
	legacy, okLegacy := stringArg(args, 0)
	if !okLegacy {
		return failure("invalid_seed", "legacySeed must be a string")
	}
	options, code := featureOptionsFromArgs(args, 1, 4)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	seed, err := handyid.MigrateLegacySeed(legacy, options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"seed": seed.String()})
}

func seedInspectJSON(_ js.Value, args []js.Value) interface{} {
	value, okValue := stringArg(args, 0)
	if !okValue {
		return failure("invalid_structured_seed", "value must be a string")
	}
	parsed, err := handyid.ParseSeed(value)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	if parsed.Kind == handyid.SeedKindLegacy {
		encoded, err := json.Marshal(map[string]interface{}{
			"kind":     string(handyid.SeedKindLegacy),
			"legacy":   true,
			"encoding": "v1",
		})
		if err != nil {
			return failure("internal", "failed to encode inspect result")
		}
		return ok(map[string]interface{}{"json": string(encoded)})
	}
	inspect, err := parsed.Structured.InspectJSON()
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"json": inspect})
}

func seedEncode(_ js.Value, args []js.Value) interface{} {
	seedValue, okSeed := stringArg(args, 0)
	slotText, okSlot := stringArg(args, 1)
	if !okSeed {
		return failure("invalid_structured_seed", "seed must be a string")
	}
	if !okSlot {
		return failure("exhausted", "slot must be a decimal string")
	}
	slot, err := strconv.ParseInt(slotText, 10, 64)
	if err != nil {
		return failure("exhausted", "slot must be a signed 64-bit integer")
	}
	seed, err := handyid.ParseStructuredSeed(seedValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	generator, err := seed.Generator()
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	code, err := generator.EncodeSlot(slot)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"code": code})
}

func seedDecode(_ js.Value, args []js.Value) interface{} {
	seedValue, okSeed := stringArg(args, 0)
	codeValue, okCode := stringArg(args, 1)
	if !okSeed || !okCode {
		return failure("invalid_structured_seed", "seed and code must be strings")
	}
	seed, err := handyid.ParseStructuredSeed(seedValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	generator, err := seed.Generator()
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	slot, err := generator.DecodeSlot(codeValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"slot": strconv.FormatInt(slot, 10)})
}

func seedValidate(_ js.Value, args []js.Value) interface{} {
	seedValue, okSeed := stringArg(args, 0)
	codeValue, okCode := stringArg(args, 1)
	if !okSeed || !okCode {
		return failure("invalid_structured_seed", "seed and code must be strings")
	}
	seed, err := handyid.ParseStructuredSeed(seedValue)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	if _, err := handyid.ValidateCode(codeValue, seed.Options()); err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"valid": true})
}

func seedKeygen(_ js.Value, _ []js.Value) interface{} {
	publicKey, privateKey, err := handyid.GenerateEd25519KeyPair()
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	publicText, err := handyid.EncodeEd25519PublicKey(publicKey)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	privateText, err := handyid.EncodeEd25519PrivateKey(privateKey)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	fingerprint, err := handyid.Ed25519KeyFingerprint(publicKey)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{
		"public_key": publicText, "private_key": privateText, "key_fingerprint": fingerprint,
	})
}

func seedSign(_ js.Value, args []js.Value) interface{} {
	seedText, okSeed := stringArg(args, 0)
	privateText, okKey := stringArg(args, 1)
	if !okSeed || !okKey {
		return failure("invalid_structured_seed", "seed and private key must be strings")
	}
	keyID := ""
	if len(args) > 2 && args[2].Type() == js.TypeString {
		keyID = args[2].String()
	}
	seed, err := handyid.ParseStructuredSeed(seedText)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	privateKey, err := handyid.ParseEd25519PrivateKey(privateText)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	signed, err := seed.SignEd25519(privateKey, keyID)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{
		"seed": signed.String(), "algorithm": signed.SignatureAlgorithm(),
		"version": signed.SignatureVersion(), "key_id": signed.SignatureKeyID(),
	})
}

func seedVerifyJSON(_ js.Value, args []js.Value) interface{} {
	seedText, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_structured_seed", "seed must be a string")
	}
	publicText := ""
	if len(args) > 1 && args[1].Type() == js.TypeString {
		publicText = args[1].String()
	}
	seed, err := handyid.ParseStructuredSeed(seedText)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	var publicKey []byte
	if publicText != "" {
		parsed, err := handyid.ParseEd25519PublicKey(publicText)
		if err != nil {
			return failure(errorCode(err), err.Error())
		}
		publicKey = parsed
	}
	verification, verifyErr := seed.VerifySignature(publicKey)
	encoded, err := json.Marshal(verification)
	if err != nil {
		return failure("internal", "failed to encode verification result")
	}
	response := map[string]interface{}{"json": string(encoded)}
	if verifyErr != nil {
		response["ok"] = false
		response["error"] = errorCode(verifyErr)
		response["message"] = verifyErr.Error()
		return response
	}
	return ok(response)
}

func seedRemoveSignature(_ js.Value, args []js.Value) interface{} {
	seedText, okSeed := stringArg(args, 0)
	if !okSeed {
		return failure("invalid_structured_seed", "seed must be a string")
	}
	seed, err := handyid.ParseStructuredSeed(seedText)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	removed := seed.HasSignature()
	unsigned, err := seed.RemoveSignature()
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{"seed": unsigned.String(), "removed": removed})
}

func capacityWithFeatures128(_ js.Value, args []js.Value) interface{} {
	options, code := featureOptionsFromArgs(args, 0, 3)
	if code != "" {
		return failure(code, "invalid options argument")
	}
	value, err := handyid.CapacityForOptions128(options)
	if err != nil {
		return failure(errorCode(err), err.Error())
	}
	return ok(map[string]interface{}{
		"high": strconv.FormatInt(value.High, 10),
		"low":  strconv.FormatInt(value.Low, 10),
	})
}
