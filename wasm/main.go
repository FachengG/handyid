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
	"errors"
	"strconv"
	"syscall/js"

	"github.com/FachengG/handyid"
)

func main() {
	api := map[string]interface{}{
		"encode":     js.FuncOf(encode),
		"decode":     js.FuncOf(decode),
		"validate":   js.FuncOf(validate),
		"valid":      js.FuncOf(valid),
		"alphabet":   js.FuncOf(alphabet),
		"normalize":  js.FuncOf(normalize),
		"constants":  js.FuncOf(constants),
		"totalSlots": js.FuncOf(totalSlots),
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
	default:
		return "internal"
	}
}

// optionalAlphabetArg reads an optional custom alphabet argument at index.
// Missing or undefined arguments select the default alphabet (""); empty
// strings also select the default. Non-string values are rejected.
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
		"format_version": handyid.FormatVersion,
		"min_length":     handyid.MinLength,
		"max_length":     handyid.MaxLength,
		"total_slots":    strconv.FormatInt(handyid.TotalSlots, 10),
		"base_alphabet":  handyid.BaseAlphabet,
	})
}
