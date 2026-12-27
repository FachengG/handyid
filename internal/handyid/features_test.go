package handyid

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestChecksumTable20Properties(t *testing.T) {
	const n = 20
	for i := 0; i < n; i++ {
		var rowCount [n]int
		var colCount [n]int
		for j := 0; j < n; j++ {
			v := checksumTable20[i][j]
			if v >= n {
				t.Fatalf("Q[%d][%d] = %d out of range", i, j, v)
			}
			rowCount[v]++
			colCount[v]++
		}
		for v := 0; v < n; v++ {
			if rowCount[v] != 1 {
				t.Fatalf("row %d contains symbol %d %d times, want once", i, v, rowCount[v])
			}
			if colCount[v] != 1 {
				t.Fatalf("column %d contains symbol %d %d times, want once", i, v, colCount[v])
			}
		}
		if checksumTable20[i][i] != 0 {
			t.Fatalf("diagonal Q[%d][%d] = %d, want 0", i, i, checksumTable20[i][i])
		}
	}
	triples := 0
	for c := 0; c < n; c++ {
		for x := 0; x < n; x++ {
			for y := 0; y < n; y++ {
				if x == y {
					continue
				}
				left := checksumTable20[checksumTable20[c][x]][y]
				right := checksumTable20[checksumTable20[c][y]][x]
				if left == right {
					t.Fatalf("anti-symmetry failed for c=%d x=%d y=%d: both %d", c, x, y, left)
				}
				triples++
			}
		}
	}
	if triples != 20*20*19 {
		t.Fatalf("checked %d triples, want %d", triples, 20*20*19)
	}
}

func TestChecksumContextFundamentals(t *testing.T) {
	if _, err := newChecksumContext("0123456789ABCDEF", 1); !errors.Is(err, ErrUnsupportedChecksumBase) {
		t.Fatalf("base 16 checksum error = %v, want ErrUnsupportedChecksumBase", err)
	}
	if _, err := newChecksumContext(BaseAlphabet, 2); !errors.Is(err, ErrUnsupportedChecksumVersion) {
		t.Fatalf("checksum version 2 error = %v, want ErrUnsupportedChecksumVersion", err)
	}
	ctx, err := newChecksumContext(BaseAlphabet, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range []string{"345", "DFH", "JPR", "Tae", "fhn", "rty", "333", "777"} {
		check := ctx.checkSymbol([]byte(data))
		code := data + string(check)
		if !ctx.verify([]byte(code)) {
			t.Fatalf("generated code %q did not verify", code)
		}
		for pos := 0; pos < len(code); pos++ {
			for i := 0; i < len(BaseAlphabet); i++ {
				if BaseAlphabet[i] == code[pos] {
					continue
				}
				mutated := []byte(code)
				mutated[pos] = BaseAlphabet[i]
				if ctx.verify(mutated) {
					t.Fatalf("substitution at %d of %q to %q verified", pos, code, mutated)
				}
			}
		}
	}
}

func TestChecksumFeatureFourCharFullEnumeration(t *testing.T) {
	ctx, err := newChecksumContext(BaseAlphabet, ChecksumVersion1)
	if err != nil {
		t.Fatal(err)
	}
	options := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
	}
	generator, err := NewWithOptions("exhaustive-checksum-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	if generator.total != 8000 {
		t.Fatalf("4-char checksum capacity = %d, want 8000", generator.total)
	}
	seen := make(map[string]int64, 8000)
	singleTotal, singleMissed := 0, 0
	swapTotal, swapChanged, swapMissed := 0, 0, 0
	doubleTotal, doubleMissed := 0, 0

	for slot := int64(1); slot <= 8000; slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("EncodeSlot(%d): %v", slot, err)
		}
		if len(code) != 4 {
			t.Fatalf("EncodeSlot(%d) = %q length %d", slot, code, len(code))
		}
		if previous, exists := seen[code]; exists {
			t.Fatalf("duplicate code %q for slots %d and %d", code, previous, slot)
		}
		seen[code] = slot
		if !generator.ValidCode(code) {
			t.Fatalf("ValidCode(%q) = false", code)
		}
		if validation, err := ValidateCode(code, options); err != nil || !validation.Valid || !validation.ChecksumOK {
			t.Fatalf("ValidateCode(%q) = %+v, %v", code, validation, err)
		}
		if _, err := ValidateChecksum(code, options); err != nil {
			t.Fatalf("ValidateChecksum(%q): %v", code, err)
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("DecodeSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
		}
		if !ctx.verify([]byte(code)) {
			t.Fatalf("generated code %q failed checksum", code)
		}

		base := []byte(code)
		mutated := make([]byte, 4)
		for pos := 0; pos < 4; pos++ {
			for a := 0; a < len(BaseAlphabet); a++ {
				if BaseAlphabet[a] == base[pos] {
					continue
				}
				copy(mutated, base)
				mutated[pos] = BaseAlphabet[a]
				singleTotal++
				if ctx.verify(mutated) {
					singleMissed++
				}
			}
		}
		for pos := 0; pos+1 < 4; pos++ {
			swapTotal++
			if base[pos] == base[pos+1] {
				continue
			}
			swapChanged++
			copy(mutated, base)
			mutated[pos], mutated[pos+1] = mutated[pos+1], mutated[pos]
			if ctx.verify(mutated) {
				swapMissed++
			}
		}
		for p1 := 0; p1 < 4; p1++ {
			for p2 := p1 + 1; p2 < 4; p2++ {
				for a := 0; a < len(BaseAlphabet); a++ {
					if BaseAlphabet[a] == base[p1] {
						continue
					}
					for b := 0; b < len(BaseAlphabet); b++ {
						if BaseAlphabet[b] == base[p2] {
							continue
						}
						copy(mutated, base)
						mutated[p1] = BaseAlphabet[a]
						mutated[p2] = BaseAlphabet[b]
						doubleTotal++
						if ctx.verify(mutated) {
							doubleMissed++
						}
					}
				}
			}
		}
	}
	if len(seen) != 8000 {
		t.Fatalf("unique codes = %d, want 8000", len(seen))
	}
	if singleTotal != 608000 || singleMissed != 0 {
		t.Fatalf("single substitution: total=%d missed=%d, want 608000/0", singleTotal, singleMissed)
	}
	if swapTotal != 8000*3 || swapMissed != 0 {
		t.Fatalf("adjacent swap: total=%d changed=%d missed=%d", swapTotal, swapChanged, swapMissed)
	}
	if doubleTotal != 17328000 {
		t.Fatalf("double substitution total = %d, want 17328000", doubleTotal)
	}
	t.Logf("checksum 4-char enumeration: codes=8000 single=%d/%d swapped=%d/%d/%d double=%d missed=%d rate=%.6f",
		singleTotal, singleMissed, swapTotal, swapChanged, swapMissed,
		doubleTotal, doubleMissed, float64(doubleMissed)/float64(doubleTotal))
	if doubleMissed == doubleTotal {
		t.Fatal("double substitution test cannot detect any error")
	}
}

func TestChecksumFeatureVariableLengthsAndCapacity(t *testing.T) {
	defaultOptions := Options{Checksum: &ChecksumOptions{Enabled: true}}
	total, err := CapacityForOptions(defaultOptions)
	if err != nil {
		t.Fatal(err)
	}
	// sum(20^3..20^11) for total lengths 4..12.
	if total != 215_578_947_368_000 {
		t.Fatalf("default checksum capacity = %d, want 215578947368000", total)
	}
	// Original v1 capacity is untouched.
	if v1Total, err := CapacityForOptions(Options{}); err != nil || v1Total != TotalSlots {
		t.Fatalf("v1 capacity = %d, %v; want %d", v1Total, err, TotalSlots)
	}
	generator, err := NewWithOptions("variable-length-seed", defaultOptions)
	if err != nil {
		t.Fatal(err)
	}
	if generator.TotalSlots() != total {
		t.Fatalf("generator total = %d, want %d", generator.TotalSlots(), total)
	}
	// Segment boundaries for data widths 3..11 (total lengths 4..12).
	offset := int64(0)
	capacity := int64(8000)
	for length := 4; length <= 12; length++ {
		first := offset + 1
		last := offset + capacity
		firstCode, err := generator.EncodeSlot(first)
		if err != nil || len(firstCode) != length {
			t.Fatalf("length %d first slot %d: %q, %v", length, first, firstCode, err)
		}
		lastCode, err := generator.EncodeSlot(last)
		if err != nil || len(lastCode) != length {
			t.Fatalf("length %d last slot %d: %q, %v", length, last, lastCode, err)
		}
		for _, pair := range []struct {
			slot int64
			code string
		}{{first, firstCode}, {last, lastCode}} {
			decoded, err := generator.DecodeSlot(pair.code)
			if err != nil || decoded != pair.slot {
				t.Fatalf("length %d decode %q = %d, %v; want %d", length, pair.code, decoded, err, pair.slot)
			}
		}
		offset = last
		capacity *= 20
	}
	if offset != total {
		t.Fatalf("summed capacity = %d, want %d", offset, total)
	}
	if _, err := generator.EncodeSlot(0); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot 0 error = %v", err)
	}
	if _, err := generator.EncodeSlot(total + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot total+1 error = %v", err)
	}
	// Min total length must be >=2 (one data + one checksum).
	if _, err := NewWithOptions("s", Options{MinLength: 1, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true}}); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("min length 1 checksum error = %v, want ErrInvalidLength", err)
	}
	// Two-character layout = 1 data + 1 checksum works.
	two, err := NewWithOptions("two", Options{MinLength: 2, MaxLength: 2, Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	twoCode, err := two.EncodeSlot(1)
	if err != nil || len(twoCode) != 2 {
		t.Fatalf("two-char code = %q, %v", twoCode, err)
	}
	if slot, err := two.DecodeSlot(twoCode); err != nil || slot != 1 {
		t.Fatalf("two-char decode = %d, %v", slot, err)
	}
	// Total length 16 (15 data + checksum) is supported through the
	// arbitrary-precision feature API; int64 CapacityForOptions reports
	// overflow explicitly while CapacityForOptionsBig returns the exact value.
	sixteenOptions := Options{MinLength: 4, MaxLength: 16, Checksum: &ChecksumOptions{Enabled: true}}
	if _, err := CapacityForOptions(sixteenOptions); !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("int64 capacity for length 16 error = %v, want ErrCapacityOverflow", err)
	}
	bigTotal, err := CapacityForOptionsBig(sixteenOptions)
	if err != nil || bigTotal.String() != "34492631578947368000" {
		t.Fatalf("big capacity length 16 = %v, %v", bigTotal, err)
	}
	sixteen, err := NewWithOptions("sixteen-seed", sixteenOptions)
	if err != nil {
		t.Fatalf("length 16 checksum config: %v", err)
	}
	if sixteen.TotalSlotsBig().Cmp(bigTotal) != 0 {
		t.Fatalf("generator total = %s, want %s", sixteen.TotalSlotsBig(), bigTotal)
	}
	lastSlot := new(big.Int).Set(bigTotal)
	lastCode, err := sixteen.EncodeSlotBig(lastSlot)
	if err != nil || len(lastCode) != 16 {
		t.Fatalf("16-char last slot code = %q, %v", lastCode, err)
	}
	decodedLast, err := sixteen.DecodeSlotBig(lastCode)
	if err != nil || decodedLast.Cmp(lastSlot) != 0 {
		t.Fatalf("16-char last decode = %v, %v; want %s", decodedLast, err, lastSlot)
	}
}

func TestChecksumValidationErrorsAndSeedIndependence(t *testing.T) {
	options := Options{Checksum: &ChecksumOptions{Enabled: true}}
	generator, err := NewWithOptions("seed-a", options)
	if err != nil {
		t.Fatal(err)
	}
	code, err := generator.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	// Seed-independence of checksum validation and wrong-seed decoding.
	other, err := NewWithOptions("seed-b", options)
	if err != nil {
		t.Fatal(err)
	}
	if !other.ValidCode(code) {
		t.Fatal("checksum must be seed-independent")
	}
	slotOther, err := other.DecodeSlot(code)
	if err != nil {
		t.Fatalf("wrong seed decode returned error: %v", err)
	}
	if slotOther == 42 {
		t.Fatal("different seeds decoded the same slot")
	}
	// Mutating any one character fails checksum.
	base := []byte(code)
	for pos := 0; pos < len(base); pos++ {
		replacement := byte('3')
		if base[pos] == replacement {
			replacement = '4'
		}
		if strings.IndexByte(BaseAlphabet, replacement) < 0 {
			replacement = BaseAlphabet[0]
			if base[pos] == replacement {
				replacement = BaseAlphabet[1]
			}
		}
		mutated := append([]byte(nil), base...)
		mutated[pos] = replacement
		if _, err := ValidateChecksum(string(mutated), options); !errors.Is(err, ErrChecksumMismatch) {
			t.Fatalf("mutated checksum error = %v, want ErrChecksumMismatch", err)
		}
		if _, err := ValidateCode(string(mutated), options); !errors.Is(err, ErrChecksumMismatch) {
			t.Fatalf("mutated ValidateCode error = %v, want ErrChecksumMismatch", err)
		}
		if _, err := generator.DecodeSlot(string(mutated)); !errors.Is(err, ErrChecksumMismatch) {
			t.Fatalf("mutated decode error = %v, want ErrChecksumMismatch", err)
		}
	}
	// Distinct validation errors.
	if _, err := ValidateChecksum("345", options); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("short error = %v", err)
	}
	if _, err := ValidateChecksum("***"+"3", options); !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("invalid char error = %v", err)
	}
	if _, err := ValidateChecksum(code, Options{}); !errors.Is(err, ErrChecksumNotEnabled) {
		t.Fatalf("checksum disabled error = %v", err)
	}
	// Unsupported base/version.
	if _, err := NewWithOptions("s", Options{Alphabet: "0123456789ABCDEF", Checksum: &ChecksumOptions{Enabled: true}}); !errors.Is(err, ErrUnsupportedChecksumBase) {
		t.Fatalf("base 16 error = %v", err)
	}
	if _, err := NewWithOptions("s", Options{Checksum: &ChecksumOptions{Enabled: true, Version: 9}}); !errors.Is(err, ErrUnsupportedChecksumVersion) {
		t.Fatalf("version 9 error = %v", err)
	}
	// Custom 20-character alphabet works and keeps raw-order checksum symbols.
	custom := "0123456789abcdefghij"
	customGen, err := NewWithOptions("seed-a", Options{Alphabet: custom, Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	customCode, err := customGen.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	if set := strings.Trim(customCode, custom); set != "" {
		t.Fatalf("custom code %q contains outside characters", customCode)
	}
	if slot, err := customGen.DecodeSlot(customCode); err != nil || slot != 42 {
		t.Fatalf("custom decode = %d, %v", slot, err)
	}
	if _, err := ValidateChecksum(customCode, Options{Alphabet: custom, Checksum: &ChecksumOptions{Enabled: true}}); err != nil {
		t.Fatalf("custom ValidateChecksum: %v", err)
	}
}

func TestFeatureDisabledLeavesOriginalOutputsIdentical(t *testing.T) {
	seeds := []string{"handyid-example-a", "handyid-example-b", "42"}
	for _, seed := range seeds {
		base := New(seed)
		for _, slot := range []int64{1, 2, 42, 7999, 8000, 8001, 159999} {
			want, err := base.EncodeSlot(slot)
			if err != nil {
				t.Fatal(err)
			}
			for name, options := range map[string]Options{
				"zero":                 {},
				"checksum disabled":    {Checksum: &ChecksumOptions{Enabled: false, Version: 1}},
				"readability disabled": {Readability: &ReadabilityOptions{Enabled: false, MaxConsecutiveSame: 1, ForbiddenPatterns: []string{"FFF"}}},
				"both disabled":        {Checksum: &ChecksumOptions{Enabled: false}, Readability: &ReadabilityOptions{Enabled: false}},
			} {
				generator, err := NewWithOptions(seed, options)
				if err != nil {
					t.Fatalf("%s NewWithOptions: %v", name, err)
				}
				got, err := generator.EncodeSlot(slot)
				if err != nil || got != want {
					t.Fatalf("%s slot %d = %q, %v; want %q", name, slot, got, err, want)
				}
				slotDecoded, err := generator.DecodeSlot(want)
				if err != nil || slotDecoded != slot {
					t.Fatalf("%s decode = %d, %v; want %d", name, slotDecoded, err, slot)
				}
				if generator.Format().ChecksumEnabled || generator.Format().ReadabilityEnabled {
					t.Fatalf("%s Format reports enabled feature: %+v", name, generator.Format())
				}
			}
		}
	}
	// Custom alphabet/lengths with features disabled equal original behavior.
	opts := Options{Alphabet: "0123456789ABCDEF", MinLength: 2, MaxLength: 4}
	oldGen, err := NewWithOptions("42", opts)
	if err != nil {
		t.Fatal(err)
	}
	plainGen, err := NewWithOptions("42", Options{Alphabet: "0123456789ABCDEF", MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 42, 1000} {
		a, _ := oldGen.EncodeSlot(slot)
		b, _ := plainGen.EncodeSlot(slot)
		if a != b {
			t.Fatalf("custom alphabet slot %d mismatch: %q vs %q", slot, a, b)
		}
	}
}

func TestReadabilityExhaustiveSmallAlphabets(t *testing.T) {
	// Base 3, width 3, default max consecutive=2: all 27 minus AAA/BBB/CCC = 24.
	options := Options{
		Alphabet:  "ABC",
		MinLength: 3,
		MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled: true,
		},
	}
	generator, err := NewWithOptions("readability-seed", options)
	if err != nil {
		t.Fatal(err)
	}
	if generator.TotalSlots() != 24 {
		t.Fatalf("base3 no-triple capacity = %d, want 24", generator.TotalSlots())
	}
	assertExhaustiveReadability(t, generator, options, 24, 3, func(code string) bool {
		return !strings.Contains(code, "AAA") && !strings.Contains(code, "BBB") && !strings.Contains(code, "CCC")
	})

	// MaxConsecutiveSame=1 forbids all adjacent repeats: 3 * 2 * 2 = 12.
	optionsNoDouble := Options{
		Alphabet:  "ABC",
		MinLength: 3,
		MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled:            true,
			MaxConsecutiveSame: 1,
		},
	}
	noDouble, err := NewWithOptions("readability-seed", optionsNoDouble)
	if err != nil {
		t.Fatal(err)
	}
	if noDouble.TotalSlots() != 12 {
		t.Fatalf("base3 no-double capacity = %d, want 12", noDouble.TotalSlots())
	}
	assertExhaustiveReadability(t, noDouble, optionsNoDouble, 12, 3, func(code string) bool {
		for i := 0; i+1 < len(code); i++ {
			if code[i] == code[i+1] {
				return false
			}
		}
		return true
	})

	// Default no-triple removes 4 triple strings and pattern "AB" removes 8
	// occurrences (ABx and xAB, disjoint for width 3) -> 64 - 12 = 52.
	optionsPattern := Options{
		Alphabet:  "ABCD",
		MinLength: 3,
		MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled:           true,
			ForbiddenPatterns: []string{"AB"},
		},
	}
	pattern, err := NewWithOptions("pattern-seed", optionsPattern)
	if err != nil {
		t.Fatal(err)
	}
	if pattern.TotalSlots() != 52 {
		t.Fatalf("pattern capacity = %d, want 52", pattern.TotalSlots())
	}
	assertExhaustiveReadability(t, pattern, optionsPattern, 52, 3, func(code string) bool {
		return !strings.Contains(code, "AB")
	})

	// Max occurrence 1 over base4 width4 = 4! = 24 (compressed DP engine).
	optionsOnce := Options{
		Alphabet:  "ABCD",
		MinLength: 4,
		MaxLength: 4,
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxTotalOccurrencesPerCharacter: 1,
		},
	}
	once, err := NewWithOptions("once-seed", optionsOnce)
	if err != nil {
		t.Fatal(err)
	}
	if once.TotalSlots() != 24 {
		t.Fatalf("max-occurrence-1 capacity = %d, want 24", once.TotalSlots())
	}
	assertExhaustiveReadability(t, once, optionsOnce, 24, 4, func(code string) bool {
		counts := map[byte]int{}
		for i := 0; i < len(code); i++ {
			counts[code[i]]++
			if counts[code[i]] > 1 {
				return false
			}
		}
		return true
	})

	// Max occurrence 2 over base3 width3 = 27 - 3 = 24.
	optionsCap2 := Options{
		Alphabet:  "ABC",
		MinLength: 3,
		MaxLength: 3,
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxTotalOccurrencesPerCharacter: 2,
		},
	}
	cap2, err := NewWithOptions("cap2-seed", optionsCap2)
	if err != nil {
		t.Fatal(err)
	}
	if cap2.TotalSlots() != 24 {
		t.Fatalf("max-occurrence-2 capacity = %d, want 24", cap2.TotalSlots())
	}
	assertExhaustiveReadability(t, cap2, optionsCap2, 24, 3, func(code string) bool {
		counts := map[byte]int{}
		for i := 0; i < len(code); i++ {
			counts[code[i]]++
			if counts[code[i]] > 2 {
				return false
			}
		}
		return true
	})
}

func assertExhaustiveReadability(t *testing.T, generator *Generator, options Options, capacity int64, width int, valid func(string) bool) {
	t.Helper()
	seen := make(map[string]int64, capacity)
	for slot := int64(1); slot <= capacity; slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("EncodeSlot(%d): %v", slot, err)
		}
		if len(code) != width {
			t.Fatalf("EncodeSlot(%d) = %q length %d, want %d", slot, code, len(code), width)
		}
		if !valid(code) {
			t.Fatalf("EncodeSlot(%d) = %q violates readability rules", slot, code)
		}
		if previous, exists := seen[code]; exists {
			t.Fatalf("duplicate code %q for slots %d and %d", code, previous, slot)
		}
		seen[code] = slot
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("DecodeSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
		}
		if !generator.ValidCode(code) {
			t.Fatalf("ValidCode(%q) = false", code)
		}
		if validation, err := ValidateCode(code, options); err != nil || !validation.Valid || !validation.ReadabilityOK {
			t.Fatalf("ValidateCode(%q) = %+v, %v", code, validation, err)
		}
	}
	if int64(len(seen)) != capacity {
		t.Fatalf("unique codes = %d, want %d", len(seen), capacity)
	}
	if _, err := generator.EncodeSlot(capacity + 1); !errors.Is(err, ErrExhausted) {
		t.Fatalf("slot capacity+1 error = %v", err)
	}
}

func TestReadabilityWithChecksumAndBoundary(t *testing.T) {
	baseOptions := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{
			Enabled: true,
		},
	}
	withoutBoundary, err := NewWithOptions("boundary-seed", baseOptions)
	if err != nil {
		t.Fatal(err)
	}
	boundaryOptions := baseOptions
	boundaryOptions.Readability = &ReadabilityOptions{
		Enabled:               true,
		CheckChecksumBoundary: true,
	}
	withBoundary, err := NewWithOptions("boundary-seed", boundaryOptions)
	if err != nil {
		t.Fatal(err)
	}
	// Readability rules always constrain the whole final ID (Data + Checksum),
	// so omitting or setting CheckChecksumBoundary changes neither capacity nor
	// accepted codes.
	if withoutBoundary.TotalSlots() != withBoundary.TotalSlots() {
		t.Fatalf("whole-ID boundary capacity %d != explicit boundary capacity %d",
			withoutBoundary.TotalSlots(), withBoundary.TotalSlots())
	}
	if !withoutBoundary.Format().CheckChecksumBoundary {
		t.Fatal("whole-ID readability did not report CheckChecksumBoundary")
	}
	seen := make(map[string]struct{}, withBoundary.TotalSlots())
	for slot := int64(1); slot <= withBoundary.TotalSlots(); slot++ {
		code, err := withBoundary.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if strings.Contains(code, "000") {
			t.Fatal("unexpected")
		}
		// Entire code (Data + Checksum) must not contain three equal in a row.
		for i := 0; i+2 < len(code); i++ {
			if code[i] == code[i+1] && code[i+1] == code[i+2] {
				t.Fatalf("code %q violates boundary consecutive rule at %d", code, i)
			}
		}
		if codeA, err := withoutBoundary.EncodeSlot(slot); err != nil || codeA != code {
			t.Fatalf("implicit boundary encode %d = %q, %v; want %q", slot, codeA, err, code)
		}
		if _, exists := seen[code]; exists {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = struct{}{}
		if _, err := ValidateChecksum(code, baseOptions); err != nil {
			t.Fatalf("checksum failed for %q: %v", code, err)
		}
		if validation, err := ValidateCode(code, boundaryOptions); err != nil || !validation.Valid || !validation.ReadabilityOK {
			t.Fatalf("ValidateCode(%q) = %+v, %v", code, validation, err)
		}
		decoded, err := withBoundary.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	// Find a checksum-valid code whose only readability violation is a
	// triple run across the Data/Checksum boundary; both configurations must
	// reject it because readability covers the whole final ID.
	ctx, _ := newChecksumContext(BaseAlphabet, ChecksumVersion1)
	var boundaryViolation string
	for a := 0; a < len(BaseAlphabet) && boundaryViolation == ""; a++ {
		for b := 0; b < len(BaseAlphabet) && boundaryViolation == ""; b++ {
			if a == b {
				continue
			}
			data := []byte{BaseAlphabet[a], BaseAlphabet[b], BaseAlphabet[b]}
			checksum := ctx.checkSymbol(data)
			if checksum == data[2] {
				boundaryViolation = string(data) + string(checksum)
			}
		}
	}
	if boundaryViolation == "" {
		t.Fatal("could not find a boundary-only triple-run violation")
	}
	for name, gen := range map[string]*Generator{"implicit": withoutBoundary, "explicit": withBoundary} {
		if gen.ValidCode(boundaryViolation) {
			t.Fatalf("%s ValidCode accepted boundary-only violation %q", name, boundaryViolation)
		}
		if _, err := gen.DecodeSlot(boundaryViolation); !errors.Is(err, ErrReadabilityViolation) {
			t.Fatalf("%s boundary-only decode error = %v, want ErrReadabilityViolation", name, err)
		}
	}
	// A checksum-valid code that violates readability must be rejected with
	// ErrReadabilityViolation.
	violatingData := "RRR"
	violating := violatingData + string(ctx.checkSymbol([]byte(violatingData)))
	if _, err := withBoundary.DecodeSlot(violating); !errors.Is(err, ErrReadabilityViolation) {
		t.Fatalf("violating decode error = %v, want ErrReadabilityViolation", err)
	}
	if _, err := ValidateCode(violating, boundaryOptions); !errors.Is(err, ErrReadabilityViolation) {
		t.Fatalf("violating ValidateCode error = %v, want ErrReadabilityViolation", err)
	}
	if withBoundary.ValidCode(violating) {
		t.Fatal("ValidCode accepted readability violation")
	}
	// The same code decodes under a checksum-only configuration.
	checksumOnly, err := NewWithOptions("boundary-seed", Options{MinLength: 4, MaxLength: 4, Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checksumOnly.DecodeSlot(violating); err != nil {
		t.Fatalf("checksum-only decode of %q: %v", violating, err)
	}
}

func TestReadabilityMultiWidthCapacityAndDeterministicSamples(t *testing.T) {
	options := Options{
		MinLength: 3,
		MaxLength: 6,
		Readability: &ReadabilityOptions{
			Enabled:                         true,
			MaxConsecutiveSame:              2,
			MaxTotalOccurrencesPerCharacter: 2,
			CheckChecksumBoundary:           false,
		},
	}
	generator, err := NewWithOptions("multi-width-readability", options)
	if err != nil {
		t.Fatal(err)
	}
	total := generator.TotalSlots()
	if total <= 0 {
		t.Fatalf("capacity %d", total)
	}
	// Sample deterministically across all slots, including boundaries and ends.
	for _, slot := range []int64{1, 2, 3, total / 2, total - 1, total} {
		if slot < 1 {
			continue
		}
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if len(code) < 3 || len(code) > 6 {
			t.Fatalf("code %q length %d", code, len(code))
		}
		if err := checkReadabilityInvariants(code, 2, 2); err != nil {
			t.Fatalf("code %q violated rules: %v", code, err)
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	// Different seeds produce different codes but both valid and reversible.
	other, err := NewWithOptions("multi-width-readability-other", options)
	if err != nil {
		t.Fatal(err)
	}
	if other.TotalSlots() != total {
		t.Fatalf("capacity depends on seed: %d vs %d", other.TotalSlots(), total)
	}
	codeA, _ := generator.EncodeSlot(42)
	codeB, _ := other.EncodeSlot(42)
	if codeA == codeB {
		t.Fatal("different seeds produced identical code")
	}
	if slot, err := other.DecodeSlot(codeB); err != nil || slot != 42 {
		t.Fatalf("other decode = %d, %v", slot, err)
	}
}

func checkReadabilityInvariants(code string, maxConsecutive, maxOccurrences int) error {
	run := 0
	var last byte
	counts := map[byte]int{}
	for i := 0; i < len(code); i++ {
		if i > 0 && code[i] == last {
			run++
		} else {
			run = 1
		}
		if run > maxConsecutive {
			return errors.New("consecutive repeat limit exceeded")
		}
		last = code[i]
		counts[code[i]]++
		if maxOccurrences > 0 && counts[code[i]] > maxOccurrences {
			return errors.New("occurrence limit exceeded")
		}
	}
	return nil
}

func TestReadabilityWithChecksumDisabledAndCustomAlphabet(t *testing.T) {
	options := Options{
		Alphabet:  "ABCDEF",
		MinLength: 4,
		MaxLength: 4,
		Readability: &ReadabilityOptions{
			Enabled:            true,
			MaxConsecutiveSame: 1,
			ForbiddenPatterns:  []string{"AB"},
		},
	}
	generator, err := NewWithOptions("no-checksum-readability", options)
	if err != nil {
		t.Fatal(err)
	}
	total := generator.TotalSlots()
	if total >= 6*6*6*6 {
		t.Fatalf("readability should reduce capacity, got %d", total)
	}
	for slot := int64(1); slot <= total && slot <= 200; slot++ {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(code, "AB") {
			t.Fatalf("code %q contains forbidden pattern", code)
		}
		for i := 0; i+1 < len(code); i++ {
			if code[i] == code[i+1] {
				t.Fatalf("code %q has adjacent duplicate", code)
			}
		}
		if decoded, err := generator.DecodeSlot(code); err != nil || decoded != slot {
			t.Fatalf("decode %q = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	if _, err := ValidateChecksum("AAAA", options); !errors.Is(err, ErrChecksumNotEnabled) {
		t.Fatalf("ValidateChecksum error = %v", err)
	}
}

func TestReadabilityValidationErrorsAndCapacityExhaustion(t *testing.T) {
	// Zero capacity segment is reported explicitly.
	_, err := NewWithOptions("s", Options{
		Alphabet:  "AB",
		MinLength: 2,
		MaxLength: 2,
		Readability: &ReadabilityOptions{
			Enabled:           true,
			ForbiddenPatterns: []string{"A", "B"},
		},
	})
	if !errors.Is(err, ErrReadabilityCapacity) {
		t.Fatalf("zero capacity error = %v, want ErrReadabilityCapacity", err)
	}
	// Invalid readability settings.
	invalid := []ReadabilityOptions{
		{Enabled: true, MaxConsecutiveSame: -1},
		{Enabled: true, MaxTotalOccurrencesPerCharacter: -2},
		{Enabled: true, ForbiddenPatterns: []string{""}},
		{Enabled: true, ForbiddenPatterns: []string{"***"}},
		{Enabled: true, CheckChecksumBoundary: true}, // checksum disabled
	}
	for _, opts := range invalid {
		if _, err := NewWithOptions("s", Options{Readability: &opts}); !errors.Is(err, ErrInvalidReadability) {
			t.Fatalf("invalid readability %+v error = %v, want ErrInvalidReadability", opts, err)
		}
	}
	// Readability options without Enabled=true are ignored (feature off).
	generator, err := NewWithOptions("s", Options{
		Readability: &ReadabilityOptions{MaxConsecutiveSame: -5, ForbiddenPatterns: []string{""}},
	})
	if err != nil {
		t.Fatalf("disabled readability settings should be ignored: %v", err)
	}
	plain := New("s")
	code, _ := plain.EncodeSlot(1)
	if got, _ := generator.EncodeSlot(1); got != code {
		t.Fatalf("disabled readability changed output: %q vs %q", got, code)
	}
}

func TestReadabilityCompressedDPMatchesGeneralBruteForce(t *testing.T) {
	// Compare compressed DP engine against general DP engine on a small case.
	alphabet := "ABC"
	var table *[20][20]byte // no checksum for this small base-3 comparison
	// General engine: force non-compressed by adding a pattern that never
	// matches (all characters length? pattern longer than width so unreachable).
	width := 4
	general, err := newReadabilityPlan(ReadabilityOptions{
		Enabled:                         true,
		MaxConsecutiveSame:              2,
		MaxTotalOccurrencesPerCharacter: 2,
		ForbiddenPatterns:               []string{"CCCCCC"},
	}, alphabet, table, width, width)
	if err != nil {
		t.Fatal(err)
	}
	compressed, err := newReadabilityPlan(ReadabilityOptions{
		Enabled:                         true,
		MaxConsecutiveSame:              2,
		MaxTotalOccurrencesPerCharacter: 2,
	}, alphabet, table, width, width)
	if err != nil {
		t.Fatal(err)
	}
	if compressed.total.Cmp(general.total) != 0 {
		t.Fatalf("compressed total %s != general total %s", compressed.total, general.total)
	}
	// Deterministic ranks round-trip through both plans and agree in count.
	for i := 0; i < 200; i++ {
		rank := new(big.Int).SetInt64(int64(i))
		if rank.Cmp(compressed.total) >= 0 {
			break
		}
		dataA, err := compressed.unrank(rank, width, alphabet)
		if err != nil {
			t.Fatal(err)
		}
		dataB, err := general.unrank(rank, width, alphabet)
		if err != nil {
			t.Fatal(err)
		}
		if dataA != dataB {
			t.Fatalf("rank %d unrank differs: %q vs %q", i, dataA, dataB)
		}
		back, err := compressed.rank([]byte(dataA), width, alphabet)
		if err != nil || back.Cmp(rank) != 0 {
			t.Fatalf("rank roundtrip %d = %v, %v", i, back, err)
		}
	}
}

func TestHKDFSHA256RFC5869Vector(t *testing.T) {
	ikm := bytesRepeat(0x0b, 22)
	salt := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c}
	info := []byte{0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9}
	got := hkdfSHA256(ikm, salt, info, 42)
	want := []byte{
		0x3c, 0xb2, 0x5f, 0x25, 0xfa, 0xac, 0xd5, 0x7a, 0x90, 0x43, 0x4f, 0x64, 0xd0, 0x36, 0x2f, 0x2a,
		0x2d, 0x2d, 0x0a, 0x90, 0xcf, 0x1a, 0x5a, 0x4c, 0x5d, 0xb0, 0x2d, 0x56, 0xec, 0xc4, 0xc5, 0xbf,
		0x34, 0x00, 0x72, 0x08, 0xd5, 0xb8, 0x87, 0x18, 0x58, 0x65,
	}
	if !bytesEqual(got, want) {
		t.Fatalf("HKDF-SHA256 RFC 5869 test vector mismatch:\n got %x\nwant %x", got, want)
	}
}

func bytesRepeat(value byte, count int) []byte {
	out := make([]byte, count)
	for i := range out {
		out[i] = value
	}
	return out
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCapacity128TwoInt64Assembly(t *testing.T) {
	// Values fitting int64 use High == 0 and a non-negative Low.
	small, err := CapacityForOptions128(Options{Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	if small.High != 0 || small.Low != 215_578_947_368_000 || !small.FitsInt64() ||
		small.Int64() != 215_578_947_368_000 || small.String() != "215578947368000" {
		t.Fatalf("small Int128 = %+v (string %s)", small, small.String())
	}
	// Enhanced default capacity exceeds int64: assembled from two int64 halves.
	enhanced, err := CapacityForOptions128(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if enhanced.High != 0 || enhanced.Low >= 0 || enhanced.FitsInt64() {
		t.Fatalf("enhanced Int128 = %+v, want High=0 and negative signed Low bit pattern", enhanced)
	}
	if enhanced.String() != "16024522975128986079" {
		t.Fatalf("enhanced capacity = %s, want 16024522975128986079", enhanced.String())
	}
	if enhanced.Big().String() != enhanced.String() {
		t.Fatalf("Int128 Big/String mismatch")
	}
	if _, err := CapacityForOptions(EnhancedOptions()); !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("int64 Enhanced capacity error = %v, want ErrCapacityOverflow", err)
	}
	// Two int64 halves reconstruct exactly: High*2^64 + uint64(Low).
	reconstructed := new(big.Int).Lsh(big.NewInt(enhanced.High), 64)
	reconstructed.Add(reconstructed, new(big.Int).SetUint64(uint64(enhanced.Low)))
	if reconstructed.String() != enhanced.String() {
		t.Fatalf("two int64 reconstruction = %s, want %s", reconstructed, enhanced.String())
	}
	// Overflow beyond two int64 halves (2^127-1) is rejected explicitly.
	maxExact := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
	if _, err := Int128FromBig(maxExact); err != nil {
		t.Fatalf("max 128-bit value rejected: %v", err)
	}
	tooBig := new(big.Int).Lsh(big.NewInt(1), 127)
	if _, err := Int128FromBig(tooBig); !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("2^127 error = %v, want ErrCapacityOverflow", err)
	}
	// A custom large alphabet/length configuration exceeding 2^127-1 fails
	// with ErrCapacityOverflow.
	var largeAlphabet strings.Builder
	for c := byte(0x21); c <= 0x7e; c++ {
		largeAlphabet.WriteByte(c)
	}
	_, err = NewWithOptions("seed", Options{
		Alphabet:  largeAlphabet.String(),
		MinLength: 20, MaxLength: 20,
		Readability: &ReadabilityOptions{Enabled: true},
	})
	if !errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("over-128-bit config error = %v, want ErrCapacityOverflow", err)
	}
}
