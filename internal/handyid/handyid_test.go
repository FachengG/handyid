package handyid

import (
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"testing"
)

func mustEncode(t *testing.T, generator *Generator, slot int64) string {
	t.Helper()
	code, err := generator.EncodeSlot(slot)
	if err != nil {
		t.Fatalf("EncodeSlot(%d): %v", slot, err)
	}
	return code
}

func pow22(exponent int) int64 {
	value := int64(1)
	for i := 0; i < exponent; i++ {
		value *= alphabetSize
	}
	return value
}

// TestConstantsAndAlphabetContract freezes the public format v1 constants and
// checks the alphabet's human-handwriting properties.
func TestConstantsAndAlphabetContract(t *testing.T) {
	if BaseAlphabet != "3457DFHJPRTaefhjnrty" {
		t.Fatalf("BaseAlphabet = %q", BaseAlphabet)
	}
	if len(BaseAlphabet) != 20 {
		t.Fatalf("len(BaseAlphabet) = %d, want 20", len(BaseAlphabet))
	}
	if MinLength != 4 || MaxLength != 12 {
		t.Fatalf("length bounds = %d..%d, want 4..12", MinLength, MaxLength)
	}
	if FormatVersion != 1 {
		t.Fatalf("FormatVersion = %d, want 1", FormatVersion)
	}
	if TotalSlots != 4_311_578_947_360_000 {
		t.Fatalf("TotalSlots = %d, want 4311578947360000", TotalSlots)
	}
	// TotalSlots must equal the sum of every 20^width segment.
	var sum int64
	for width := MinLength; width <= MaxLength; width++ {
		sum += pow22(width)
	}
	if sum != TotalSlots {
		t.Fatalf("sum(20^4..20^12) = %d, TotalSlots = %d", sum, TotalSlots)
	}

	// The alphabet must contain no duplicate characters and no look-alike
	// glyphs that are hard to distinguish when written or typed by hand.
	seen := make(map[byte]bool, len(BaseAlphabet))
	for i := 0; i < len(BaseAlphabet); i++ {
		ch := BaseAlphabet[i]
		if ch < 0x21 || ch > 0x7e {
			t.Fatalf("alphabet character %q is not printable ASCII", ch)
		}
		if seen[ch] {
			t.Fatalf("duplicate alphabet character %q", ch)
		}
		seen[ch] = true
	}
	for _, banned := range "012689BGbGgIiLlOoSsUuVvZzKk" {
		if strings.IndexByte(BaseAlphabet, byte(banned)) >= 0 {
			t.Fatalf("alphabet contains look-alike character %q", banned)
		}
	}
	for _, allowedDigit := range "3457" {
		if strings.IndexByte(BaseAlphabet, byte(allowedDigit)) < 0 {
			t.Fatalf("alphabet is missing digit %q", allowedDigit)
		}
	}
}

// TestFormatMetadata checks the read-only format description. Format is
// descriptive metadata only; it cannot be used to mutate v1 behavior.
func TestFormatMetadata(t *testing.T) {
	want := Format{
		Version:            1,
		Alphabet:           "3457DFHJPRTaefhjnrty",
		MinLength:          4,
		MaxLength:          12,
		Rounds:             4,
		CoefficientModulus: 1000003,
		TotalSlots:         4_311_578_947_360_000,
	}
	if got := FormatV1(); got != want {
		t.Fatalf("FormatV1() = %+v, want %+v", got, want)
	}
	generator := New("format-metadata-seed")
	if got := generator.Format(); got != want {
		t.Fatalf("Generator.Format() = %+v, want %+v", got, want)
	}
	if New("another-seed").Format() != want {
		t.Fatal("Generator.Format must be identical across seeds")
	}
	// Mutating the returned copy must not affect the library's frozen format.
	copied := generator.Format()
	copied.Alphabet = "mutated"
	copied.MinLength = 1
	if copied.Alphabet != "mutated" || copied.MinLength != 1 {
		t.Fatal("Format copy was not mutable metadata")
	}
	if FormatV1() != want || generator.Format() != want {
		t.Fatal("mutating Format copy changed library format")
	}
}

// TestSeedValidationAndPanics checks both the error-returning and panicking
// constructors plus the verbatim seed semantics.
func TestSeedValidationAndPanics(t *testing.T) {
	invalidSeeds := []string{"", " ", "\t\n", "\u00a0"}
	for _, seed := range invalidSeeds {
		if err := ValidateSeed(seed); !errors.Is(err, ErrInvalidSeed) {
			t.Fatalf("ValidateSeed(%q) = %v, want ErrInvalidSeed", seed, err)
		}
		generator, err := NewChecked(seed)
		if !errors.Is(err, ErrInvalidSeed) || generator != nil {
			t.Fatalf("NewChecked(%q) = %v, %v; want nil, ErrInvalidSeed", seed, generator, err)
		}
	}

	for _, seed := range []string{"a", " seed ", "中文种子", "neutral-test-seed"} {
		if err := ValidateSeed(seed); err != nil {
			t.Fatalf("ValidateSeed(%q) = %v, want nil", seed, err)
		}
		if _, err := NewChecked(seed); err != nil {
			t.Fatalf("NewChecked(%q) = %v, want nil", seed, err)
		}
	}

	// Seeds are used verbatim: surrounding spaces are significant and are not
	// silently trimmed.
	padded := New(" seed ")
	if padded.Seed() != " seed " {
		t.Fatalf("Seed() = %q, want %q", padded.Seed(), " seed ")
	}
	if padded.Alphabet() == New("seed").Alphabet() {
		t.Fatal("padded and unpadded seeds must not share a shuffled alphabet")
	}

	for _, seed := range invalidSeeds {
		func() {
			defer func() {
				recovered := recover()
				if recovered == nil {
					t.Fatalf("New(%q) did not panic", seed)
				}
				err, ok := recovered.(error)
				if !ok || !errors.Is(err, ErrInvalidSeed) {
					t.Fatalf("New(%q) panic = %v, want ErrInvalidSeed", seed, recovered)
				}
			}()
			New(seed)
		}()
	}
}

// TestAlphabetShuffleProperties verifies that each seed produces a distinct
// permutation of BaseAlphabet, and that equal seeds are deterministic.
func TestAlphabetShuffleProperties(t *testing.T) {
	seeds := []string{
		"handyid-example-a",
		"handyid-example-b",
		"package-test-seed-a",
		"a",
		"A", // case-sensitive seeds are distinct
	}
	sortedBase := sortedBytes(BaseAlphabet)
	seen := make(map[string]string, len(seeds))
	for _, seed := range seeds {
		generator := New(seed)
		alphabet := generator.Alphabet()
		if len(alphabet) != len(BaseAlphabet) {
			t.Fatalf("seed %q alphabet %q has length %d, want %d", seed, alphabet, len(alphabet), len(BaseAlphabet))
		}
		if alphabet == BaseAlphabet {
			t.Fatalf("seed %q must shuffle the alphabet", seed)
		}
		if got := sortedBytes(alphabet); got != sortedBase {
			t.Fatalf("seed %q alphabet is not a permutation of BaseAlphabet: %q", seed, alphabet)
		}
		if otherSeed, ok := seen[alphabet]; ok {
			t.Fatalf("seeds %q and %q share shuffled alphabet %q", otherSeed, seed, alphabet)
		}
		seen[alphabet] = seed
		if again := New(seed).Alphabet(); again != alphabet {
			t.Fatalf("seed %q alphabet not deterministic: %q != %q", seed, again, alphabet)
		}
	}
}

func sortedBytes(value string) string {
	bytes := []byte(value)
	sort.Slice(bytes, func(i, j int) bool { return bytes[i] < bytes[j] })
	return string(bytes)
}

// TestRoundTripEveryWidthAndBoundaries checks every width segment 4..12:
// code length, alphabet membership, uniqueness, decode inverse, segment
// boundaries, and the exact total capacity.
func TestRoundTripEveryWidthAndBoundaries(t *testing.T) {
	generator := New("package-test-seed-a")
	seen := make(map[string]int64)
	offset := int64(0)
	capacity := pow22(MinLength)
	var previousMax int64
	for width := MinLength; width <= MaxLength; width++ {
		first := offset + 1
		last := offset + capacity
		probes := []int64{first, first + 1, first + capacity/2, last - 1, last}
		for _, slot := range probes {
			code := mustEncode(t, generator, slot)
			if len(code) != width {
				t.Fatalf("slot %d code %q len=%d, want %d", slot, code, len(code), width)
			}
			for i := 0; i < len(code); i++ {
				if strings.IndexByte(generator.Alphabet(), code[i]) < 0 {
					t.Fatalf("slot %d code %q uses character %q outside the seed alphabet", slot, code, code[i])
				}
				if strings.IndexByte(BaseAlphabet, code[i]) < 0 {
					t.Fatalf("slot %d code %q uses character %q outside BaseAlphabet", slot, code, code[i])
				}
			}
			if !generator.ValidCode(code) || !ValidCode(code) {
				t.Fatalf("slot %d code %q failed validators", slot, code)
			}
			decoded, err := generator.DecodeSlot(code)
			if err != nil || decoded != slot {
				t.Fatalf("DecodeSlot(EncodeSlot(%d)=%q) = %d, %v; want %d, nil", slot, code, decoded, err, slot)
			}
			if previous, ok := seen[code]; ok && previous != slot {
				t.Fatalf("duplicate code %q for slots %d and %d", code, previous, slot)
			}
			seen[code] = slot
		}
		firstCode := mustEncode(t, generator, first)
		lastCode := mustEncode(t, generator, last)
		if firstCode == lastCode {
			t.Fatalf("width %d first/last code collide: %q", width, firstCode)
		}
		if previousMax > 0 {
			maxCode := mustEncode(t, generator, previousMax)
			if len(maxCode) != width-1 {
				t.Fatalf("previous segment max code %q len=%d, want %d", maxCode, len(maxCode), width-1)
			}
		}
		previousMax = last
		offset = last
		capacity *= alphabetSize
	}
	if offset != TotalSlots {
		t.Fatalf("cumulative capacity = %d, want TotalSlots %d", offset, TotalSlots)
	}
	if got := len(mustEncode(t, generator, 1)); got != MinLength {
		t.Fatalf("slot 1 code length = %d, want %d", got, MinLength)
	}
	if got := len(mustEncode(t, generator, TotalSlots)); got != MaxLength {
		t.Fatalf("last slot code length = %d, want %d", got, MaxLength)
	}
}

func TestEncodeSlotOutOfRangeExhausted(t *testing.T) {
	generator := New("package-test-seed-a")
	for _, slot := range []int64{0, -1, -42, math.MinInt64, TotalSlots + 1, math.MaxInt64} {
		code, err := generator.EncodeSlot(slot)
		if !errors.Is(err, ErrExhausted) {
			t.Fatalf("EncodeSlot(%d) err = %v, want ErrExhausted", slot, err)
		}
		if code != "" {
			t.Fatalf("EncodeSlot(%d) code = %q, want empty", slot, code)
		}
	}
}

func TestCapacityBoundaries(t *testing.T) {
	generator := New("boundary-test-seed")
	cases := []struct {
		slot  int64
		width int
	}{
		{1, 4},
		{160000, 4},  // last 4-character slot
		{160001, 5},  // first 5-character slot
		{3360000, 5}, // last 5-character slot
		{3360001, 6}, // first 6-character slot
		{TotalSlots, MaxLength},
	}
	for _, tc := range cases {
		code := mustEncode(t, generator, tc.slot)
		if len(code) != tc.width {
			t.Fatalf("slot %d code %q len=%d, want %d", tc.slot, code, len(code), tc.width)
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != tc.slot {
			t.Fatalf("slot %d code %q decoded to %d, %v", tc.slot, code, decoded, err)
		}
	}
	// The cumulative offset before the 12-character segment must match the
	// closed form used by the boundary tests.
	var beforeTwelve int64
	for width := MinLength; width < MaxLength; width++ {
		beforeTwelve += pow22(width)
	}
	if firstTwelve := beforeTwelve + 1; len(mustEncode(t, generator, firstTwelve)) != MaxLength {
		t.Fatalf("first 12-character slot %d did not produce a 12-character code", firstTwelve)
	}
}

// TestSequentialSamplingUniqueAndReversible exercises a long sequential run,
// wide slot offsets, and the tail of the slot space.
func TestSequentialSamplingUniqueAndReversible(t *testing.T) {
	generator := New("sequence-test-seed")
	seen := make(map[string]int64, 22000)
	check := func(slot int64) {
		t.Helper()
		code := mustEncode(t, generator, slot)
		if previous, ok := seen[code]; ok && previous != slot {
			t.Fatalf("duplicate code %q at slots %d and %d", code, previous, slot)
		}
		seen[code] = slot
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("reverse slot %d code %q -> %d, %v", slot, code, decoded, err)
		}
	}
	for slot := int64(1); slot <= 20000; slot++ {
		check(slot)
	}
	// Sample beyond the first segment and at every width offset.
	for width := MinLength; width <= MaxLength; width++ {
		for sample := int64(1); sample <= 50; sample++ {
			check(sample << uint(width))
		}
	}
	// Sample the very end of the 12-character segment.
	for offset := int64(0); offset < 200; offset++ {
		check(TotalSlots - offset)
	}
}

func TestDecodeSlotRejectsInvalidCodes(t *testing.T) {
	generator := New("package-test-seed-a")
	invalidCodes := []string{
		"", "a", "579", "abcde!", "777778", "7777777777777",
		"579D0", "579D ", " 579D", "579D\n", "\t579D",
		"579Dé", "éééé", "579D$", "\x00\x00\x00\x00",
		"499D", "8888", "0000", "1111", "BBBB", "SSSS", "ZZZZ", "OOOO", "IIII",
	}
	for _, code := range invalidCodes {
		slot, err := generator.DecodeSlot(code)
		if !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("DecodeSlot(%q) err = %v, want ErrInvalidCode", code, err)
		}
		if slot != 0 {
			t.Fatalf("DecodeSlot(%q) slot = %d, want 0", code, slot)
		}
	}

	// Shuffled alphabets are permutations of the same 22 characters, so a
	// code from another seed passes syntax checks and simply maps to a
	// different slot under this generator (optional producer signature with
	// distinct per-component keys can reject cross-seed codes when required).
	other := New("package-test-seed-b")
	otherCode := mustEncode(t, other, 42)
	if !generator.ValidCode(otherCode) || !ValidCode(otherCode) {
		t.Fatalf("cross-seed code %q should still be syntactically valid", otherCode)
	}
	crossSlot, err := generator.DecodeSlot(otherCode)
	if err != nil {
		t.Fatalf("DecodeSlot(cross-seed %q) err = %v, want nil", otherCode, err)
	}
	if crossSlot == 42 {
		t.Fatalf("cross-seed code %q unexpectedly decoded back to slot 42", otherCode)
	}
	if ownSlot, err := other.DecodeSlot(otherCode); err != nil || ownSlot != 42 {
		t.Fatalf("owning generator DecodeSlot(%q) = %d, %v; want 42, nil", otherCode, ownSlot, err)
	}

	// Boundary lengths: exactly 4 and 12 are accepted; 3 and 13 are not.
	validFour := strings.Repeat(string(generator.Alphabet()[0]), MinLength)
	if _, err := generator.DecodeSlot(strings.Repeat(string(generator.Alphabet()[0]), MinLength-1)); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("3-character code err = %v, want ErrInvalidCode", err)
	}
	if _, err := generator.DecodeSlot(strings.Repeat(string(generator.Alphabet()[0]), MaxLength+1)); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("13-character code err = %v, want ErrInvalidCode", err)
	}
	if slot, err := generator.DecodeSlot(validFour); err != nil || slot < 1 || slot > TotalSlots {
		t.Fatalf("DecodeSlot(%q) = %d, %v", validFour, slot, err)
	}
	validTwelve := strings.Repeat(string(generator.Alphabet()[0]), MaxLength)
	if slot, err := generator.DecodeSlot(validTwelve); err != nil || slot < 1 || slot > TotalSlots {
		t.Fatalf("DecodeSlot(%q) = %d, %v", validTwelve, slot, err)
	}
}

// TestTamperingMapsToDifferentSlot documents that format v1 is a permutation,
// not an error-detecting checksum: replacing interface{} character with another
// character from the seed alphabet still decodes, but to a different slot.
// Replacing it with a character outside the seed alphabet is rejected.
// Optional producer signatures can reject tampered/cross-seed codes when needed.
func TestTamperingMapsToDifferentSlot(t *testing.T) {
	generator := New("package-test-seed-a")
	original := mustEncode(t, generator, 42)
	tampered := 0
	for position := 0; position < len(original); position++ {
		for i := 0; i < len(generator.Alphabet()); i++ {
			replacement := generator.Alphabet()[i]
			if replacement == original[position] {
				continue
			}
			mutated := []byte(original)
			mutated[position] = replacement
			slot, err := generator.DecodeSlot(string(mutated))
			if err != nil {
				t.Fatalf("DecodeSlot(tampered %q) err = %v", mutated, err)
			}
			if slot == 42 {
				t.Fatalf("tampered code %q decoded to the original slot 42", mutated)
			}
			if slot < 1 || slot > TotalSlots {
				t.Fatalf("tampered code %q decoded to out-of-range slot %d", mutated, slot)
			}
			reencoded, err := generator.EncodeSlot(slot)
			if err != nil || reencoded != string(mutated) {
				t.Fatalf("re-encode slot %d = %q, %v; want %q", slot, reencoded, err, mutated)
			}
			tampered++
		}
	}
	if tampered == 0 {
		t.Fatal("no tampered codes tested")
	}
	mutated := []byte(original)
	mutated[0] = '0' // look-alike glyph outside BaseAlphabet
	if _, err := generator.DecodeSlot(string(mutated)); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("DecodeSlot(%q) err = %v, want ErrInvalidCode", mutated, err)
	}
}

func TestValidCodeFunctions(t *testing.T) {
	valid := []string{"57DF", "DFHJPRTaefhj", "hjntry57DF", BaseAlphabet[:MaxLength], "y4PR"}
	for _, code := range valid {
		if !ValidCode(code) {
			t.Fatalf("ValidCode(%q) = false, want true", code)
		}
	}
	invalid := []string{
		"", "579", "579Dx", "579D0", " 579D", "579D ", "579D\n", "579Dé",
		"777778", "abcd", "BBBB", "0000", "SSSS", "ZZZZ", "DFHJKPRTabef", "KKKK", "kkkk",
		"579D", "9999", "VVVV", "vvvv",
		strings.Repeat("5", MaxLength+1),
	}
	for _, code := range invalid {
		if ValidCode(code) {
			t.Fatalf("ValidCode(%q) = true, want false", code)
		}
	}

	generator := New("package-test-seed-a")
	for slot := int64(1); slot <= 500; slot++ {
		code := mustEncode(t, generator, slot)
		if !generator.ValidCode(code) || !ValidCode(code) {
			t.Fatalf("slot %d code %q failed validation", slot, code)
		}
		if !generator.Validator().Valid(code) {
			t.Fatalf("validator rejected valid code %q", code)
		}
	}
	// Shuffled alphabets are permutations of BaseAlphabet, so both
	// validators accept and reject the same strings for format v1.
	for _, code := range []string{"0000", "BBBB", "abcd", "ZZZZ", "579D", "jk9P"} {
		if generator.ValidCode(code) != ValidCode(code) {
			t.Fatalf("generator.ValidCode(%q) = %v, ValidCode = %v", code, generator.ValidCode(code), ValidCode(code))
		}
		if generator.Validator().Valid(code) != generator.ValidCode(code) {
			t.Fatalf("validator.Valid(%q) disagrees with generator.ValidCode", code)
		}
	}
}

func TestDeterminismAcrossFreshInstances(t *testing.T) {
	seeds := []string{"handyid-example-a", "handyid-example-b", "handyid-example-c", "determinism-seed"}
	slots := []int64{1, 2, 42, 234256, 234257, 5387888, 612142982419761, TotalSlots - 1, TotalSlots}
	for _, seed := range seeds {
		reference := New(seed)
		for _, slot := range slots {
			want := mustEncode(t, reference, slot)
			if repeat := mustEncode(t, reference, slot); repeat != want {
				t.Fatalf("seed %q slot %d not stable within instance: %q != %q", seed, slot, repeat, want)
			}
			if fresh := mustEncode(t, New(seed), slot); fresh != want {
				t.Fatalf("seed %q slot %d not stable across instances: %q != %q", seed, slot, fresh, want)
			}
		}
	}
	// Different seeds should not produce the same code for slot 1 in this set.
	codes := make(map[string]string, len(seeds))
	for _, seed := range seeds {
		code := mustEncode(t, New(seed), 1)
		if other, ok := codes[code]; ok {
			t.Fatalf("seeds %q and %q both map slot 1 to %q", other, seed, code)
		}
		codes[code] = seed
	}
}

func TestConcurrentUse(t *testing.T) {
	const seed = "concurrent-test-seed"
	generator := New(seed)
	validator := generator.Validator()
	expectedAlphabet := generator.Alphabet()
	const slotCount = 64
	expectedCodes := make([]string, slotCount+1)
	expectedSlots := make(map[string]int64, slotCount)
	for slot := int64(1); slot <= slotCount; slot++ {
		code := mustEncode(t, generator, slot)
		expectedCodes[slot] = code
		expectedSlots[code] = slot
	}

	const goroutines = 16
	const iterations = 200
	var wg sync.WaitGroup
	errCh := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := New(seed)
			if local.Alphabet() != expectedAlphabet {
				errCh <- errors.New("concurrent alphabet mismatch")
				return
			}
			for iteration := 0; iteration < iterations; iteration++ {
				for slot := int64(1); slot <= slotCount; slot++ {
					code, err := generator.EncodeSlot(slot)
					if err != nil || code != expectedCodes[slot] {
						errCh <- errors.New("concurrent encode mismatch")
						return
					}
					decoded, err := generator.DecodeSlot(code)
					if err != nil || decoded != slot {
						errCh <- errors.New("concurrent decode mismatch")
						return
					}
					if !generator.ValidCode(code) || !validator.Valid(code) {
						errCh <- errors.New("concurrent validation mismatch")
						return
					}
					normalized, gotSlot, err := validator.ValidateInput(" " + code + " ")
					if err != nil || normalized != code || gotSlot != slot {
						errCh <- errors.New("concurrent ValidateInput mismatch")
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

func TestOneShotHelpers(t *testing.T) {
	const seed = "handyid-example-a"
	code, err := Encode(seed, 1)
	if err != nil || code != "yDaJ" {
		t.Fatalf("Encode = %q, %v; want yDaJ, nil", code, err)
	}
	slot, err := Decode(seed, "yDaJ")
	if err != nil || slot != 1 {
		t.Fatalf("Decode = %d, %v; want 1, nil", slot, err)
	}
	if _, err := Encode("", 1); !errors.Is(err, ErrInvalidSeed) {
		t.Fatalf("Encode empty seed err = %v, want ErrInvalidSeed", err)
	}
	if _, err := Encode(seed, 0); !errors.Is(err, ErrExhausted) {
		t.Fatalf("Encode slot 0 err = %v, want ErrExhausted", err)
	}
	if _, err := Decode("", "yDaJ"); !errors.Is(err, ErrInvalidSeed) {
		t.Fatalf("Decode empty seed err = %v, want ErrInvalidSeed", err)
	}
	if _, err := Decode(seed, "!!!"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("Decode invalid code err = %v, want ErrInvalidCode", err)
	}
	generator := New(seed)
	for slot := int64(1); slot <= 100; slot++ {
		oneShot, err := Encode(seed, slot)
		if err != nil {
			t.Fatalf("Encode(%d): %v", slot, err)
		}
		if want := mustEncode(t, generator, slot); oneShot != want {
			t.Fatalf("Encode(%d) = %q, want %q", slot, oneShot, want)
		}
		back, err := Decode(seed, oneShot)
		if err != nil || back != slot {
			t.Fatalf("Decode(%q) = %d, %v; want %d", oneShot, back, err, slot)
		}
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"jk9P":         "jk9P",
		"  jk9P\n":     "jk9P",
		"\tjk9P  ":     "jk9P",
		"\n\t jk9P \t": "jk9P",
		"jk9p":         "jk9p", // case is preserved
		"jk 9P":        "jk 9P",
		"":             "",
		"   \t\n":      "",
		"579D\r\n":     "579D",
		" \u00a0579D ": "579D",
	}
	for input, want := range cases {
		if got := Normalize(input); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCustomAlphabetRoundTripAndCapacity(t *testing.T) {
	const customAlphabet = "0123456789ABCDEF"
	generator, err := NewWithAlphabet("42", customAlphabet)
	if err != nil {
		t.Fatalf("NewWithAlphabet: %v", err)
	}
	if generator.Seed() != "42" {
		t.Fatalf("Seed() = %q", generator.Seed())
	}
	if generator.ConfiguredAlphabet() != customAlphabet {
		t.Fatalf("ConfiguredAlphabet() = %q, want %q", generator.ConfiguredAlphabet(), customAlphabet)
	}
	format := generator.Format()
	if format.Alphabet != customAlphabet {
		t.Fatalf("Format().Alphabet = %q, want %q", format.Alphabet, customAlphabet)
	}
	var expectedTotal int64
	capacity := int64(1)
	base := int64(len(customAlphabet))
	for i := 0; i < MinLength; i++ {
		capacity *= base
	}
	for width := MinLength; width <= MaxLength; width++ {
		expectedTotal += capacity
		capacity *= base
	}
	if format.TotalSlots != expectedTotal {
		t.Fatalf("Format().TotalSlots = %d, want %d", format.TotalSlots, expectedTotal)
	}
	if format.Version != FormatVersion || format.MinLength != MinLength || format.MaxLength != MaxLength ||
		format.Rounds != feistelRounds || format.CoefficientModulus != coefficientModulus {
		t.Fatalf("unexpected custom format metadata: %+v", format)
	}
	if generator.Alphabet() == customAlphabet || sortedBytes(generator.Alphabet()) != sortedBytes(customAlphabet) {
		t.Fatalf("custom alphabet was not shuffled as a permutation: %q", generator.Alphabet())
	}

	// Every width segment must round-trip and use only custom characters.
	seen := make(map[string]int64)
	offset := int64(0)
	capacity = powForBase(base, MinLength)
	for width := MinLength; width <= MaxLength; width++ {
		first := offset + 1
		last := offset + capacity
		for _, slot := range []int64{first, first + 1, first + capacity/2, last - 1, last} {
			code := mustEncode(t, generator, slot)
			if len(code) != width {
				t.Fatalf("slot %d code %q len=%d, want %d", slot, code, len(code), width)
			}
			for i := 0; i < len(code); i++ {
				if strings.IndexByte(customAlphabet, code[i]) < 0 {
					t.Fatalf("slot %d code %q uses %q outside custom alphabet", slot, code, code[i])
				}
			}
			if !generator.ValidCode(code) {
				t.Fatalf("generator.ValidCode(%q) = false", code)
			}
			if ValidCode(code) && strings.ContainsAny(code, "0123468") {
				t.Fatalf("unexpected default ValidCode acceptance for %q", code)
			}
			decoded, err := generator.DecodeSlot(code)
			if err != nil || decoded != slot {
				t.Fatalf("DecodeSlot(%q) = %d, %v; want %d, nil", code, decoded, err, slot)
			}
			if previous, ok := seen[code]; ok && previous != slot {
				t.Fatalf("duplicate custom code %q for slots %d and %d", code, previous, slot)
			}
			seen[code] = slot
		}
		offset = last
		capacity *= base
	}
	if offset != expectedTotal {
		t.Fatalf("custom cumulative capacity = %d, want %d", offset, expectedTotal)
	}
	if _, err := generator.EncodeSlot(0); !errors.Is(err, ErrExhausted) {
		t.Fatalf("custom EncodeSlot(0) err = %v, want ErrExhausted", err)
	}
	if _, err := generator.EncodeSlot(expectedTotal + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("custom EncodeSlot(total+1) err = %v, want ErrExhausted", err)
	}
	// The default generator must reject characters/format outside BaseAlphabet.
	sample := mustEncode(t, generator, 42)
	if _, err := New("42").DecodeSlot(sample); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("default generator accepted custom code %q", sample)
	}
}

func powForBase(base int64, exponent int) int64 {
	value := int64(1)
	for i := 0; i < exponent; i++ {
		value *= base
	}
	return value
}

func printableAlphabet(n int) string {
	var builder strings.Builder
	for ch := byte(0x21); ch <= 0x7e && builder.Len() < n; ch++ {
		builder.WriteByte(ch)
	}
	return builder.String()
}

func TestCustomAlphabetSmallAndMaximumBase(t *testing.T) {
	// A tiny binary alphabet has a small computed slot space: sum(2^4..2^12).
	binary, err := NewWithAlphabet("binary-seed", "01")
	if err != nil {
		t.Fatalf("binary alphabet: %v", err)
	}
	const binaryTotal = int64(8176)
	if got := binary.Format().TotalSlots; got != binaryTotal {
		t.Fatalf("binary TotalSlots = %d, want %d", got, binaryTotal)
	}
	last := mustEncode(t, binary, binaryTotal)
	if len(last) != MaxLength {
		t.Fatalf("binary last code %q len=%d, want %d", last, len(last), MaxLength)
	}
	if decoded, err := binary.DecodeSlot(last); err != nil || decoded != binaryTotal {
		t.Fatalf("binary last code %q -> %d, %v; want %d", last, decoded, err, binaryTotal)
	}
	if _, err := binary.EncodeSlot(binaryTotal + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("binary total+1 err = %v, want ErrExhausted", err)
	}

	// Maximum base whose 4..12 slot space still fits in int64 is 37.
	base37 := printableAlphabet(37)
	generator37, err := NewWithAlphabet("base-37-seed", base37)
	if err != nil {
		t.Fatalf("base 37 alphabet: %v", err)
	}
	total37 := generator37.Format().TotalSlots
	if total37 <= 0 {
		t.Fatalf("base 37 TotalSlots = %d", total37)
	}
	code37 := mustEncode(t, generator37, total37)
	if len(code37) != MaxLength {
		t.Fatalf("base 37 last code %q len=%d, want %d", code37, len(code37), MaxLength)
	}
	if decoded, err := generator37.DecodeSlot(code37); err != nil || decoded != total37 {
		t.Fatalf("base 37 round-trip: %d, %v; want %d", decoded, err, total37)
	}
	// Base 38 overflows int64 capacity and must be rejected, not silently wrap.
	if _, err := NewWithAlphabet("base-38-seed", printableAlphabet(38)); !errors.Is(err, ErrInvalidAlphabet) {
		t.Fatalf("base 38 err = %v, want ErrInvalidAlphabet", err)
	}
}

func TestCapacityForAlphabet(t *testing.T) {
	if got, err := CapacityForAlphabet(""); err != nil || got != TotalSlots {
		t.Fatalf("CapacityForAlphabet(empty) = %d, %v; want %d, nil", got, err, TotalSlots)
	}
	if got, err := CapacityForAlphabet(BaseAlphabet); err != nil || got != TotalSlots {
		t.Fatalf("CapacityForAlphabet(BaseAlphabet) = %d, %v; want %d, nil", got, err, TotalSlots)
	}
	if got, err := CapacityForAlphabet("01"); err != nil || got != 8176 {
		t.Fatalf("CapacityForAlphabet(01) = %d, %v; want 8176, nil", got, err)
	}
	hexTotal, err := CapacityForAlphabet("0123456789ABCDEF")
	if err != nil {
		t.Fatalf("CapacityForAlphabet(hex): %v", err)
	}
	var wantHex int64
	for width := MinLength; width <= MaxLength; width++ {
		wantHex += powForBase(16, width)
	}
	if hexTotal != wantHex {
		t.Fatalf("hex capacity = %d, want %d", hexTotal, wantHex)
	}
	for _, bad := range []string{"a", "aab", "AB CD", "ABé", printableAlphabet(38)} {
		if got, err := CapacityForAlphabet(bad); !errors.Is(err, ErrInvalidAlphabet) || got != 0 {
			t.Fatalf("CapacityForAlphabet(%q) = %d, %v; want 0, ErrInvalidAlphabet", bad, got, err)
		}
	}
}

func TestInvalidCustomAlphabets(t *testing.T) {
	cases := map[string]string{
		"single character":  "a",
		"duplicate char":    "aab",
		"duplicate mixed":   "a1b1",
		"space":             "AB CD",
		"tab":               "AB\tCD",
		"newline":           "AB\nCD",
		"control":           "AB\x01CD",
		"non-ascii":         "ABéCD",
		"capacity overflow": printableAlphabet(38),
	}
	for name, alphabet := range cases {
		t.Run(name, func(t *testing.T) {
			generator, err := NewWithAlphabet("seed", alphabet)
			if !errors.Is(err, ErrInvalidAlphabet) || generator != nil {
				t.Fatalf("NewWithAlphabet(%q) = %v, %v; want nil, ErrInvalidAlphabet", alphabet, generator, err)
			}
			validator, err := NewValidatorWithAlphabet("seed", alphabet)
			if !errors.Is(err, ErrInvalidAlphabet) || validator != nil {
				t.Fatalf("NewValidatorWithAlphabet(%q) = %v, %v; want nil, ErrInvalidAlphabet", alphabet, validator, err)
			}
		})
	}
	// Seed validation happens before alphabet validation.
	if _, err := NewWithAlphabet("   ", "aab"); !errors.Is(err, ErrInvalidSeed) {
		t.Fatalf("blank seed with bad alphabet err = %v, want ErrInvalidSeed", err)
	}
}

func TestCustomAlphabetValidatorAndOneShotHelpers(t *testing.T) {
	const alphabet = "abcdefghijklmnopqrstuvwxyz"
	validator, err := NewValidatorWithAlphabet("42", alphabet)
	if err != nil {
		t.Fatalf("NewValidatorWithAlphabet: %v", err)
	}
	if validator.Seed() != "42" {
		t.Fatalf("Seed() = %q", validator.Seed())
	}
	code, err := EncodeWithAlphabet("42", alphabet, 42)
	if err != nil {
		t.Fatalf("EncodeWithAlphabet: %v", err)
	}
	if len(code) != MinLength {
		t.Fatalf("code %q len=%d, want %d", code, len(code), MinLength)
	}
	slot, err := DecodeWithAlphabet("42", alphabet, code)
	if err != nil || slot != 42 {
		t.Fatalf("DecodeWithAlphabet(%q) = %d, %v; want 42, nil", code, slot, err)
	}
	normalized, slot, err := validator.ValidateInput(" \t" + code + "\n")
	if err != nil || normalized != code || slot != 42 {
		t.Fatalf("ValidateInput = %q, %d, %v; want %q, 42, nil", normalized, slot, err, code)
	}
	if !validator.Valid(code) {
		t.Fatalf("Valid(%q) = false", code)
	}
	if validator.Valid("PPP") || validator.Valid(strings.ToUpper(code)) {
		t.Fatalf("validator accepted invalid custom code")
	}
	// Empty alphabet means default format v1 for one-shot helpers.
	defaultCode, err := EncodeWithAlphabet("42", "", 1)
	if err != nil {
		t.Fatalf("EncodeWithAlphabet empty: %v", err)
	}
	if defaultCode != "y4PR" {
		t.Fatalf("EncodeWithAlphabet empty = %q, want y4PR", defaultCode)
	}
	defaultSlot, err := DecodeWithAlphabet("42", "", defaultCode)
	if err != nil || defaultSlot != 1 {
		t.Fatalf("DecodeWithAlphabet empty = %d, %v; want 1, nil", defaultSlot, err)
	}
	// Default format rejects characters outside BaseAlphabet (binary digits).
	binaryCode, err := EncodeWithAlphabet("42", "01", 1)
	if err != nil {
		t.Fatalf("EncodeWithAlphabet binary: %v", err)
	}
	if _, err := Decode("42", binaryCode); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("default Decode accepted binary code %q", binaryCode)
	}
}

func TestValidator(t *testing.T) {
	for _, seed := range []string{"", " ", "\t\n", "\u00a0"} {
		validator, err := NewValidator(seed)
		if !errors.Is(err, ErrInvalidSeed) || validator != nil {
			t.Fatalf("NewValidator(%q) = %v, %v; want nil, ErrInvalidSeed", seed, validator, err)
		}
	}

	seed := "validator-test-seed"
	generator := New(seed)
	code1 := mustEncode(t, generator, 1)
	code2 := mustEncode(t, generator, 2)
	validator, err := NewValidator(seed)
	if err != nil {
		t.Fatalf("NewValidator: %v", err)
	}
	if validator.Seed() != seed {
		t.Fatalf("Seed() = %q, want %q", validator.Seed(), seed)
	}
	if validator.Alphabet() != generator.Alphabet() {
		t.Fatalf("Alphabet() = %q, want %q", validator.Alphabet(), generator.Alphabet())
	}
	fromGenerator := generator.Validator()
	if fromGenerator.Seed() != validator.Seed() || fromGenerator.Alphabet() != validator.Alphabet() {
		t.Fatal("generator.Validator() does not match NewValidator()")
	}

	slot, err := validator.Validate(code1)
	if err != nil || slot != 1 {
		t.Fatalf("Validate(%s) = %d, %v; want 1, nil", code1, slot, err)
	}
	if !validator.Valid(code1) {
		t.Fatalf("Valid(%s) = false", code1)
	}
	if validator.Valid(" "+code1) || validator.Valid("579d") || validator.Valid("") || validator.Valid(code1[:3]) {
		t.Fatal("Valid accepted an invalid code")
	}
	if _, err := validator.Validate(" " + code1); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("Validate untrimmed err = %v, want ErrInvalidCode", err)
	}
	if _, err := validator.Validate("579d"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("Validate invalid character err = %v, want ErrInvalidCode", err)
	}

	normalized, slot, err := validator.ValidateInput(" \t" + code1 + "\n")
	if err != nil || normalized != code1 || slot != 1 {
		t.Fatalf("ValidateInput(trimmed %s) = %q, %d, %v; want %s, 1, nil", code1, normalized, slot, err, code1)
	}
	normalized, slot, err = validator.ValidateInput(" 579d ")
	if !errors.Is(err, ErrInvalidCode) || normalized != "579d" || slot != 0 {
		t.Fatalf("ValidateInput(579d) = %q, %d, %v; want 579d, 0, ErrInvalidCode", normalized, slot, err)
	}
	normalized, slot, err = validator.ValidateInput("   ")
	if !errors.Is(err, ErrInvalidCode) || normalized != "" || slot != 0 {
		t.Fatalf("ValidateInput(blank) = %q, %d, %v; want empty, 0, ErrInvalidCode", normalized, slot, err)
	}
	if slot, err := validator.Validate(code2); err != nil || slot != 2 {
		t.Fatalf("Validate(%s) = %d, %v; want 2, nil", code2, slot, err)
	}

	// Validator agrees with the generator for a spread of slots and widths.
	for _, testSlot := range []int64{1, 2, 3, 42, 234256, 234257, 5387888, TotalSlots} {
		code := mustEncode(t, generator, testSlot)
		gotSlot, err := validator.Validate(code)
		if err != nil || gotSlot != testSlot {
			t.Fatalf("Validate(%q) = %d, %v; want %d, nil", code, gotSlot, err, testSlot)
		}
		if !validator.Valid(code) {
			t.Fatalf("Valid(%q) = false", code)
		}
	}

	// A different seed's validator accepts the same syntax but reverses a
	// cross-seed code to a different slot rather than rejecting it (optional
	// producer signature with distinct per-component keys can reject it).
	otherValidator, err := NewValidator("package-test-seed-b")
	if err != nil {
		t.Fatal(err)
	}
	otherCode := mustEncode(t, New("package-test-seed-b"), 42)
	if !validator.Valid(otherCode) || !otherValidator.Valid(otherCode) {
		t.Fatalf("cross-seed code %q should pass syntax validation", otherCode)
	}
	wrongSlot, err := validator.Validate(otherCode)
	if err != nil {
		t.Fatalf("Validate(cross-seed %q) err = %v, want nil", otherCode, err)
	}
	if wrongSlot == 42 {
		t.Fatalf("cross-seed validation unexpectedly recovered slot 42 from %q", otherCode)
	}
	rightSlot, err := otherValidator.Validate(otherCode)
	if err != nil || rightSlot != 42 {
		t.Fatalf("owning validator Validate(%q) = %d, %v; want 42, nil", otherCode, rightSlot, err)
	}
}
