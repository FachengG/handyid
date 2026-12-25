package handyid_test

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

// TestExhaustiveSmallConfigAllSlots checks that every slot in a tiny slot space
// produces every possible code of each width exactly once (bijection and
// gapless coverage, not just uniqueness).
func TestExhaustiveSmallConfigAllSlots(t *testing.T) {
	cases := []struct {
		alphabet string
		min      int
		max      int
	}{
		{"ab", 1, 2},
		{"abc", 1, 2},
		{"0123456789", 1, 2},
	}
	for _, tc := range cases {
		generator, err := NewWithOptions("exhaustive-seed", Options{
			Alphabet:  tc.alphabet,
			MinLength: tc.min,
			MaxLength: tc.max,
		})
		if err != nil {
			t.Fatalf("NewWithOptions(%+v): %v", tc, err)
		}
		total := 0
		for width := tc.min; width <= tc.max; width++ {
			widthTotal := 1
			for i := 0; i < width; i++ {
				widthTotal *= len(tc.alphabet)
			}
			total += widthTotal
		}
		if got := generator.Format().TotalSlots; got != int64(total) {
			t.Fatalf("%+v TotalSlots = %d, want %d", tc, got, total)
		}
		byWidth := make(map[int]map[string]int)
		for slot := int64(1); slot <= int64(total); slot++ {
			code := mustEncode(t, generator, slot)
			width := len(code)
			if width < tc.min || width > tc.max {
				t.Fatalf("%+v slot %d width %d out of range", tc, slot, width)
			}
			if byWidth[width] == nil {
				byWidth[width] = make(map[string]int)
			}
			if prev, dup := byWidth[width][code]; dup {
				t.Fatalf("%+v duplicate code %q for slots %d and %d", tc, code, prev, slot)
			}
			byWidth[width][code] = int(slot)
			decoded, err := generator.DecodeSlot(code)
			if err != nil || decoded != slot {
				t.Fatalf("%+v DecodeSlot(%q) = %d, %v; want %d", tc, code, decoded, err, slot)
			}
		}
		for width := tc.min; width <= tc.max; width++ {
			expected := 1
			for i := 0; i < width; i++ {
				expected *= len(tc.alphabet)
			}
			if len(byWidth[width]) != expected {
				t.Fatalf("%+v width %d produced %d codes, want %d", tc, width, len(byWidth[width]), expected)
			}
		}
		if _, err := generator.EncodeSlot(int64(total + 1)); !errors.Is(err, ErrExhausted) {
			t.Fatalf("%+v exhausted error = %v", tc, err)
		}
	}
}

func TestRandomizedRoundTripsAndUniqueness(t *testing.T) {
	configs := []Options{
		{},
		{Alphabet: "0123456789ABCDEF"},
		{Alphabet: "01", MinLength: 4, MaxLength: 20},
		{MinLength: 2, MaxLength: 4},
		{Alphabet: "abcdefghijklmnopqrstuvwxyz", MinLength: 3, MaxLength: 5},
	}
	rng := rand.New(rand.NewSource(12345))
	for ci, options := range configs {
		generator, err := NewWithOptions(fmt.Sprintf("random-seed-%d", ci), options)
		if err != nil {
			t.Fatalf("config %d: %v", ci, err)
		}
		total := generator.Format().TotalSlots
		seen := make(map[string]int64)
		for i := 0; i < 500; i++ {
			slot := rng.Int63n(total) + 1
			code := mustEncode(t, generator, slot)
			if !generator.ValidCode(code) {
				t.Fatalf("config %d slot %d code %q failed ValidCode", ci, slot, code)
			}
			if previous, ok := seen[code]; ok && previous != slot {
				t.Fatalf("config %d duplicate code %q", ci, code)
			}
			seen[code] = slot
			decoded, err := generator.DecodeSlot(code)
			if err != nil || decoded != slot {
				t.Fatalf("config %d DecodeSlot(%q) = %d, %v; want %d", ci, code, decoded, err, slot)
			}
			for _, ch := range []byte(code) {
				if strings.IndexByte(generator.ConfiguredAlphabet(), ch) < 0 {
					t.Fatalf("config %d code %q contains char %q outside alphabet", ci, code, ch)
				}
			}
		}
	}
}

func TestNormalizeUnicodeWhitespace(t *testing.T) {
	cases := map[string]string{
		"\u00a0 y4PR \u00a0": "y4PR",
		"\u3000 y4PR \u3000": "y4PR",
		"\u2028 y4PR \u2029": "y4PR",
		"\r\n\ty4PR\t\r\n":   "y4PR",
		" y4pr ":             "y4pr", // case is never folded
		"y 4PR":              "y 4PR",
	}
	for input, want := range cases {
		if got := Normalize(input); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestInvalidCodeErrorHints(t *testing.T) {
	generator := New("42")
	_, err := generator.DecodeSlot("y4PX") // X not in default alphabet
	if !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("err = %v, want ErrInvalidCode", err)
	}
	message := err.Error()
	for _, want := range []string{"'X'", "position 4", BaseAlphabet, "4..12", "case-sensitive"} {
		if !strings.Contains(message, want) {
			t.Fatalf("error %q does not contain %q", message, want)
		}
	}
	_, err = generator.DecodeSlot("y4")
	if !errors.Is(err, ErrInvalidCode) || !strings.Contains(err.Error(), "2") || !strings.Contains(err.Error(), "4..12") {
		t.Fatalf("length error = %v", err)
	}
	custom, err := NewWithOptions("42", Options{Alphabet: "0123456789ABCDEF", MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	_, err = custom.DecodeSlot("GG")
	if !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("custom invalid err = %v", err)
	}
	for _, want := range []string{"'G'", "position 1", "0123456789ABCDEF", "2..4"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("custom error %q does not contain %q", err.Error(), want)
		}
	}
}

func TestSeedUnicodeWhitespaceAndErrors(t *testing.T) {
	for _, blank := range []string{"", " ", "\t\n", "\u00a0", "\u3000"} {
		if _, err := NewChecked(blank); !errors.Is(err, ErrInvalidSeed) {
			t.Fatalf("NewChecked(%q) = %v, want ErrInvalidSeed", blank, err)
		}
		if _, err := NewWithOptions(blank, Options{Alphabet: "aab"}); !errors.Is(err, ErrInvalidSeed) {
			t.Fatalf("NewWithOptions(%q, bad alphabet) = %v, want ErrInvalidSeed precedence", blank, err)
		}
	}
	seeds := []string{"42", " 42", "42 ", "🔑-seed", "中文种子"}
	alphabets := make(map[string]string)
	for _, seed := range seeds {
		first := New(seed)
		second := New(seed)
		if first.Alphabet() != second.Alphabet() || mustEncode(t, first, 42) != mustEncode(t, second, 42) {
			t.Fatalf("seed %q is not deterministic", seed)
		}
		if other, ok := alphabets[first.Alphabet()]; ok {
			t.Fatalf("seeds %q and %q share alphabet %q", other, seed, first.Alphabet())
		}
		alphabets[first.Alphabet()] = seed
	}
	if New(" 42").Alphabet() == New("42").Alphabet() || New("42 ").Alphabet() == New("42").Alphabet() {
		t.Fatal("seed whitespace must be preserved verbatim")
	}
}

func TestCapacityForOptionsBoundaries(t *testing.T) {
	cases := []struct {
		options Options
		want    int64
		wantErr error
	}{
		{Options{}, TotalSlots, nil},
		{Options{MinLength: 2, MaxLength: 4}, 20*20 + 20*20*20 + 20*20*20*20, nil},
		{Options{Alphabet: "ab", MinLength: 1, MaxLength: 2}, 2 + 4, nil},
		{Options{Alphabet: printableAlphabet(40), MinLength: 2, MaxLength: 4}, 40*40 + 40*40*40 + 40*40*40*40, nil},
		{Options{Alphabet: printableAlphabet(38)}, 0, ErrInvalidAlphabet},
		{Options{Alphabet: printableAlphabet(40)}, 0, ErrInvalidLength},
		{Options{MinLength: 5, MaxLength: 3}, 0, ErrInvalidLength},
		{Options{MaxLength: 15}, 0, ErrInvalidLength},
	}
	for _, tc := range cases {
		got, err := CapacityForOptions(tc.options)
		if tc.wantErr != nil {
			if !errors.Is(err, tc.wantErr) || got != 0 {
				t.Fatalf("CapacityForOptions(%+v) = %d, %v; want 0, %v", tc.options, got, err, tc.wantErr)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("CapacityForOptions(%+v) = %d, %v; want %d, nil", tc.options, got, err, tc.want)
		}
	}
}
