package handyid_test

import (
	"errors"
	"fmt"

	"github.com/FachengG/handyid"
)

func ExampleGenerator_EncodeSlot() {
	generator := handyid.New("42")
	for slot := int64(1); slot <= 3; slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			panic(err)
		}
		fmt.Println(slot, code)
	}
	slot, err := generator.DecodeSlot("y4PR")
	fmt.Println(slot, err)
	// Output:
	// 1 y4PR
	// 2 Hae3
	// 3 hr4t
	// 1 <nil>
}

func ExampleDecode() {
	// One-shot reverse lookup for a seed and a code.
	slot, err := handyid.Decode("42", "Hae3")
	fmt.Println(slot, err)
	// Output:
	// 2 <nil>
}

func ExampleValidator_ValidateInput() {
	validator, err := handyid.NewValidator("42")
	if err != nil {
		panic(err)
	}
	code, slot, err := validator.ValidateInput("  y4PR\n")
	fmt.Printf("%s -> %d (%v)\n", code, slot, err)
	fmt.Println(validator.Valid("Hae3"), validator.Valid("ab"))

	_, _, err = validator.ValidateInput("  57dF ")
	fmt.Println(errors.Is(err, handyid.ErrInvalidCode))
	// Output:
	// y4PR -> 1 (<nil>)
	// true false
	// true
}

func Example_wrongSeed() {
	// A code from seed A is syntactically valid under seed B, but it does NOT
	// fail: it silently decodes to a different slot. Route codes by component
	// prefix/context, use a dedicated alphabet per component, or enable the
	// optional short producer signature with a distinct key per component if
	// cross-seed codes must be rejected.
	seedA := handyid.New("42")
	seedB := handyid.New("example-seed-b")
	code, _ := seedA.EncodeSlot(42)
	slotUnderB, err := seedB.DecodeSlot(code)
	fmt.Println(code, err == nil, slotUnderB != 42)
	// Output:
	// JaD3 true true
}
