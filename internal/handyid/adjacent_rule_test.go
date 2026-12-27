package handyid

import (
	"math/big"
	"testing"
)

func TestWholeStringAdjacentUnrankSkipsInvalidCandidatesInOrder(t *testing.T) {
	options := Options{
		MinLength: 4,
		MaxLength: 4,
		Checksum:  &ChecksumOptions{Enabled: true},
		Readability: &ReadabilityOptions{
			Enabled:            true,
			MaxConsecutiveSame: 1,
		},
	}
	resolved, err := applyEnhancedOptions(options)
	if err != nil {
		t.Fatal(err)
	}
	config, _, _, _, err := buildFeatureConfig(resolved)
	if err != nil {
		t.Fatal(err)
	}
	plan := config.readability
	if plan == nil || !plan.checkBoundary {
		t.Fatal("whole-string max_consecutive_same=1 did not enable checksum-boundary checking")
	}
	shuffled := shuffleAlphabet(BaseAlphabet, "adjacent-unrank-seed")
	width := 3
	// Enumerate every data string in shuffled-alphabet lexicographic order,
	// attach its checksum, and keep only whole-string legal candidates. This
	// is the exact sequential scan the rank/unrank mapping must reproduce.
	var expected []string
	total := 1
	for i := 0; i < width; i++ {
		total *= len(shuffled)
	}
	for n := 0; n < total; n++ {
		var data [3]byte
		value := n
		for pos := width - 1; pos >= 0; pos-- {
			data[pos] = shuffled[value%len(shuffled)]
			value /= len(shuffled)
		}
		checksum := config.checksum.checkSymbol(data[:])
		if err := plan.check(data[:], checksum); err != nil {
			continue
		}
		expected = append(expected, string(data[:])+string(checksum))
	}
	if len(expected) == 0 || len(expected) == total {
		t.Fatalf("unexpected expected legal candidate count %d of %d", len(expected), total)
	}
	if plan.widthCounts[width].Cmp(big.NewInt(int64(len(expected)))) != 0 {
		t.Fatalf("width count = %s, want %d", plan.widthCounts[width], len(expected))
	}
	for rank := 0; rank < len(expected); rank++ {
		data, err := plan.unrank(big.NewInt(int64(rank)), width, shuffled)
		if err != nil {
			t.Fatalf("unrank %d: %v", rank, err)
		}
		code := data + string(config.checksum.checkSymbol([]byte(data)))
		if code != expected[rank] {
			t.Fatalf("unrank %d = %q, want next legal candidate %q", rank, code, expected[rank])
		}
		if hasAdjacentSameByte(code) {
			t.Fatalf("unrank %d produced adjacent duplicate in %q", rank, code)
		}
	}
	// Ensure the test really encountered boundary collisions during the scan.
	boundaryCollisions := 0
	for n := 0; n < total; n++ {
		var data [3]byte
		value := n
		for pos := width - 1; pos >= 0; pos-- {
			data[pos] = shuffled[value%len(shuffled)]
			value /= len(shuffled)
		}
		if data[0] == data[1] || data[1] == data[2] {
			continue
		}
		if config.checksum.checkSymbol(data[:]) == data[2] {
			boundaryCollisions++
		}
	}
	if boundaryCollisions == 0 {
		t.Fatal("test did not observe any checksum-boundary collisions")
	}
}

func hasAdjacentSameByte(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == s[i+1] {
			return true
		}
	}
	return false
}
