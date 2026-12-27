package handyid_test

import (
	"errors"
	"testing"

	. "github.com/FachengG/handyid"
)

func hasAdjacentDuplicate(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == s[i+1] {
			return true
		}
	}
	return false
}

func dataHasAdjacentDuplicate(data string) bool {
	return hasAdjacentDuplicate(data)
}

// findBoundaryCollision returns a checksum-valid code whose data segment has no
// adjacent duplicates but whose checksum character equals the final data
// character. Such a candidate is exactly the collision the whole-string rule
// must skip.
func findBoundaryCollision(t *testing.T, seed string, totalLength int) string {
	t.Helper()
	gen, err := NewWithOptions(seed, Options{
		MinLength: totalLength,
		MaxLength: totalLength,
		Checksum:  &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	for slot := int64(1); slot <= gen.TotalSlots(); slot++ {
		code, err := gen.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		data := code[:len(code)-1]
		if !dataHasAdjacentDuplicate(data) && code[len(code)-2] == code[len(code)-1] {
			return code
		}
	}
	t.Fatalf("no boundary collision found for length %d", totalLength)
	return ""
}

func TestWholeStringAdjacentRuleSkipsChecksumCollisions(t *testing.T) {
	const seed = "adjacent-boundary-seed"
	options := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{
			Enabled:            true,
			MaxConsecutiveSame: 1,
			// CheckChecksumBoundary intentionally omitted: the whole-string
			// no-adjacent rule must include the checksum automatically.
		},
	}
	generator, err := NewWithOptions(seed, options)
	if err != nil {
		t.Fatal(err)
	}
	if !generator.Format().CheckChecksumBoundary {
		t.Fatal("whole-string max_consecutive_same=1 did not enable checksum-boundary checking")
	}

	// Enumerate the unconstrained checksum-valid candidates in the same
	// shuffled-alphabet order used by constrained ranking. Filtering them in
	// order shows both that collisions exist and that they are skipped in
	// sequence rather than remapped or prefixed.
	baseline, err := NewWithOptions(seed, Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]struct{}, generator.TotalSlots())
	var boundaryCollisions []string
	for slot := int64(1); slot <= baseline.TotalSlots(); slot++ {
		code, err := baseline.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		data := code[:len(code)-1]
		if dataHasAdjacentDuplicate(data) {
			continue
		}
		if code[len(code)-2] == code[len(code)-1] {
			boundaryCollisions = append(boundaryCollisions, code)
			continue
		}
		expected[code] = struct{}{}
	}
	if len(boundaryCollisions) == 0 {
		t.Fatal("test did not exercise any checksum-boundary collision")
	}
	if generator.TotalSlots() != int64(len(expected)) {
		t.Fatalf("capacity = %d, want %d legal whole-string candidates", generator.TotalSlots(), len(expected))
	}

	seen := make(map[string]struct{}, len(expected))
	for slot := int64(1); slot <= generator.TotalSlots(); slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if hasAdjacentDuplicate(code) {
			t.Fatalf("slot %d emitted %q with adjacent identical characters", slot, code)
		}
		if _, ok := expected[code]; !ok {
			t.Fatalf("slot %d emitted %q which is not a legal whole-string candidate", slot, code)
		}
		if !generator.ValidCode(code) {
			t.Fatalf("ValidCode rejected generated code %q", code)
		}
		if _, dup := seen[code]; dup {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = struct{}{}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	if int64(len(seen)) != int64(len(expected)) {
		t.Fatalf("emitted %d codes, want %d legal candidates", len(seen), len(expected))
	}

	// Every colliding candidate is rejected and never emitted.
	for _, collision := range boundaryCollisions {
		if generator.ValidCode(collision) {
			t.Fatalf("ValidCode accepted boundary-collision candidate %q", collision)
		}
		if _, err := generator.DecodeSlot(collision); err == nil {
			t.Fatalf("DecodeSlot accepted boundary-collision candidate %q", collision)
		}
		if _, dup := seen[collision]; dup {
			t.Fatalf("encoder emitted boundary-collision candidate %q", collision)
		}
	}

	// Exhaustion has a clear, typed error instead of an unbounded retry loop.
	if _, err := generator.EncodeSlot(generator.TotalSlots() + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot beyond capacity error = %v, want ErrExhausted", err)
	}
}

func TestWholeStringAdjacentRuleWithCryptographicAndSignature(t *testing.T) {
	options := Options{
		MinLength:     4,
		MaxLength:     6,
		Checksum:      &ChecksumOptions{Enabled: true},
		Readability:   &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
		Cryptographic: true,
	}
	structured, err := StructureSeed("0123456789abcdef0123456789abcdef", options)
	if err != nil {
		t.Fatal(err)
	}
	if !structured.Configuration().Features.Readability.CheckChecksumBoundary {
		t.Fatal("structured seed did not persist the automatic whole-string boundary rule")
	}
	_, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := structured.SignEd25519(privateKey, "adjacent-key")
	if err != nil {
		t.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	signedGenerator, err := signed.Generator()
	if err != nil {
		t.Fatal(err)
	}

	collision := findBoundaryCollision(t, "adjacent-crypto-collision", 5)
	if generator.ValidCode(collision) {
		t.Fatalf("cryptographic generator accepted boundary-collision candidate %q", collision)
	}
	if _, err := generator.DecodeSlot(collision); err == nil {
		t.Fatalf("cryptographic generator decoded boundary-collision candidate %q", collision)
	}

	total := generator.TotalSlots()
	if total <= 0 {
		t.Fatalf("capacity = %d", total)
	}
	slots := []int64{1, 2, 3, 42, 7999, 8000, 8001, 159999, 160000, 160001, total / 2, total - 1, total}
	for i := int64(0); i < 512; i++ {
		slots = append(slots, (i*7919)%total+1)
	}
	seen := make(map[string]struct{}, len(slots))
	testedSlots := make(map[int64]struct{}, len(slots))
	for _, slot := range slots {
		if _, dupSlot := testedSlots[slot]; dupSlot {
			continue
		}
		testedSlots[slot] = struct{}{}
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if hasAdjacentDuplicate(code) {
			t.Fatalf("crypto slot %d emitted %q with adjacent identical characters", slot, code)
		}
		signedCode, err := signedGenerator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("signed encode %d: %v", slot, err)
		}
		if signedCode != code {
			t.Fatalf("signature changed ID for slot %d: %q != %q", slot, signedCode, code)
		}
		if _, dup := seen[code]; dup {
			t.Fatalf("duplicate crypto code %q", code)
		}
		seen[code] = struct{}{}
		if decoded, err := signedGenerator.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	// Big-int APIs should agree on the last slot of the domain.
	bigSlot := generator.TotalSlotsBig()
	last, err := generator.EncodeSlotBig(bigSlot)
	if err != nil {
		t.Fatal(err)
	}
	if hasAdjacentDuplicate(last) {
		t.Fatalf("last crypto code %q has adjacent identical characters", last)
	}
	decodedBig, err := signedGenerator.DecodeSlotBig(last)
	if err != nil || decodedBig.Cmp(bigSlot) != 0 {
		t.Fatalf("big decode %q = %v, %v; want %s", last, decodedBig, err, bigSlot)
	}
}

func TestReadabilityZeroCapacityReturnsExplicitError(t *testing.T) {
	_, err := NewWithOptions("impossible-readability", Options{
		Alphabet:  "AB",
		MinLength: 3,
		MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxTotalOccurrencesPerCharacter: 1,
		},
	})
	if !errors.Is(err, ErrReadabilityCapacity) {
		t.Fatalf("zero-capacity config error = %v, want ErrReadabilityCapacity", err)
	}
}

func TestWholeIDReadabilityAppliesAllRulesIncludingChecksum(t *testing.T) {
	const seed = "whole-id-readability-seed"
	readability := &ReadabilityOptions{
		Enabled:                         true,
		MaxConsecutiveSame:              2,
		MaxTotalOccurrencesPerCharacter: 2,
		ForbiddenPatterns:               []string{"R7"},
	}
	options := Options{
		MinLength:   4,
		MaxLength:   4,
		Checksum:    &ChecksumOptions{Enabled: true},
		Readability: readability,
	}
	generator, err := NewWithOptions(seed, options)
	if err != nil {
		t.Fatal(err)
	}
	if !generator.Format().CheckChecksumBoundary {
		t.Fatal("whole-ID readability did not enable checksum coverage")
	}
	baseline, err := NewWithOptions(seed, Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	dataOnlyValid := func(data string) bool {
		counts := map[byte]int{}
		run := 1
		for i := 0; i < len(data); i++ {
			if i > 0 && data[i] == data[i-1] {
				run++
			} else {
				run = 1
			}
			if run > readability.MaxConsecutiveSame {
				return false
			}
			counts[data[i]]++
			if counts[data[i]] > readability.MaxTotalOccurrencesPerCharacter {
				return false
			}
		}
		for _, pattern := range readability.ForbiddenPatterns {
			for i := 0; i+len(pattern) <= len(data); i++ {
				if data[i:i+len(pattern)] == pattern {
					return false
				}
			}
		}
		return true
	}
	wholeIDValid := func(code string) bool {
		counts := map[byte]int{}
		run := 1
		for i := 0; i < len(code); i++ {
			if i > 0 && code[i] == code[i-1] {
				run++
			} else {
				run = 1
			}
			if run > readability.MaxConsecutiveSame {
				return false
			}
			counts[code[i]]++
			if counts[code[i]] > readability.MaxTotalOccurrencesPerCharacter {
				return false
			}
		}
		for _, pattern := range readability.ForbiddenPatterns {
			for i := 0; i+len(pattern) <= len(code); i++ {
				if code[i:i+len(pattern)] == pattern {
					return false
				}
			}
		}
		return true
	}
	expected := make(map[string]struct{})
	var checksumOccurrenceViolations, checksumPatternViolations, checksumRunViolations []string
	for slot := int64(1); slot <= baseline.TotalSlots(); slot++ {
		code, err := baseline.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		data := code[:len(code)-1]
		if !wholeIDValid(code) {
			if dataOnlyValid(data) {
				last := code[len(code)-2]
				checksum := code[len(code)-1]
				switch {
				case last == checksum:
					checksumRunViolations = append(checksumRunViolations, code)
				case len(readability.ForbiddenPatterns) > 0 && code[len(code)-2:] == readability.ForbiddenPatterns[0]:
					checksumPatternViolations = append(checksumPatternViolations, code)
				default:
					checksumOccurrenceViolations = append(checksumOccurrenceViolations, code)
				}
			}
			continue
		}
		expected[code] = struct{}{}
	}
	if len(checksumRunViolations) == 0 || len(checksumPatternViolations) == 0 || len(checksumOccurrenceViolations) == 0 {
		t.Fatalf("test did not exercise all checksum-boundary violation classes: run=%d pattern=%d occurrence=%d",
			len(checksumRunViolations), len(checksumPatternViolations), len(checksumOccurrenceViolations))
	}
	if generator.TotalSlots() != int64(len(expected)) {
		t.Fatalf("capacity = %d, want %d whole-ID valid codes", generator.TotalSlots(), len(expected))
	}
	seen := make(map[string]struct{}, len(expected))
	for slot := int64(1); slot <= generator.TotalSlots(); slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if !wholeIDValid(code) {
			t.Fatalf("slot %d emitted %q violating whole-ID readability", slot, code)
		}
		if _, ok := expected[code]; !ok {
			t.Fatalf("slot %d emitted unexpected code %q", slot, code)
		}
		if _, dup := seen[code]; dup {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = struct{}{}
		if !generator.ValidCode(code) {
			t.Fatalf("ValidCode rejected generated code %q", code)
		}
		if decoded, err := generator.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	for name, violations := range map[string][]string{
		"consecutive-run":   checksumRunViolations,
		"forbidden-pattern": checksumPatternViolations,
		"occurrence":        checksumOccurrenceViolations,
	} {
		for _, code := range violations {
			if generator.ValidCode(code) {
				t.Fatalf("%s ValidCode accepted checksum violation %q", name, code)
			}
			if _, err := generator.DecodeSlot(code); err == nil {
				t.Fatalf("%s DecodeSlot accepted checksum violation %q", name, code)
			}
			if _, dup := seen[code]; dup {
				t.Fatalf("%s encoder emitted checksum violation %q", name, code)
			}
		}
	}
}
