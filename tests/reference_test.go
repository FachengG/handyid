package handyid_test

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"math/big"
	"strconv"
	"testing"

	. "github.com/FachengG/handyid"
)

// refGen is an independent, straightforward implementation of format v1 used
// only by tests. It uses math/big for the round function and capacity math so
// it does not share the production int64 arithmetic paths.
type refGen struct {
	alphabet string
	base     int64
	k2, k1   [4]int64
	k0, salt [4]int64
}

func newRefGen(seed, rawAlphabet string) *refGen {
	if rawAlphabet == "" {
		rawAlphabet = BaseAlphabet
	}
	chars := []byte(rawAlphabet)
	counter := uint64(0)
	for i := len(chars) - 1; i > 0; i-- {
		digest := sha256.Sum256([]byte(seed + ":shuffle:" + strconv.FormatUint(counter, 10)))
		counter++
		j := int(binary.BigEndian.Uint64(digest[:8]) % uint64(i+1))
		chars[i], chars[j] = chars[j], chars[i]
	}
	ref := &refGen{alphabet: string(chars), base: int64(len(rawAlphabet))}
	for round := 0; round < 4; round++ {
		digest := sha256.Sum256([]byte(seed + ":" + strconv.Itoa(round)))
		ref.k2[round] = int64(binary.BigEndian.Uint32(digest[0:4]))%1000003 + 1
		ref.k1[round] = int64(binary.BigEndian.Uint32(digest[4:8]))%1000003 + 1
		ref.k0[round] = int64(binary.BigEndian.Uint32(digest[8:12])) % 1000003
		ref.salt[round] = int64(binary.BigEndian.Uint32(digest[12:16]))%1000003 + 1
	}
	return ref
}

func (r *refGen) round(x, mod int64, round int) int64 {
	xi := big.NewInt(x)
	m := big.NewInt(mod)
	square := new(big.Int).Mod(new(big.Int).Mul(xi, xi), m)
	result := new(big.Int).Mod(new(big.Int).Mul(square, big.NewInt(r.k2[round])), m)
	linear := new(big.Int).Mod(new(big.Int).Mul(xi, big.NewInt(r.k1[round])), m)
	result.Add(result, linear)
	result.Add(result, big.NewInt(r.k0[round]))
	result.Add(result, big.NewInt(int64(round)*r.salt[round]))
	result.Mod(result, m)
	return result.Int64()
}

func (r *refGen) moduli(width int) (int64, int64) {
	left, right := int64(1), int64(1)
	for i := 0; i < width/2; i++ {
		left *= r.base
	}
	for i := 0; i < width-width/2; i++ {
		right *= r.base
	}
	return left, right
}

func (r *refGen) feistel(index int64, width int) int64 {
	leftMod, rightMod := r.moduli(width)
	a := index / rightMod
	b := index % rightMod
	aMod, bMod := leftMod, rightMod
	for round := 0; round < 4; round++ {
		f := r.round(b, aMod, round) % aMod
		a, b = b, (a+f)%aMod
		aMod, bMod = bMod, aMod
	}
	return a*rightMod + b
}

func (r *refGen) feistelInverse(value int64, width int) int64 {
	leftMod, rightMod := r.moduli(width)
	a := value / rightMod
	b := value % rightMod
	for round := 3; round >= 0; round-- {
		aMod := leftMod
		if round%2 == 1 {
			aMod = rightMod
		}
		f := r.round(a, aMod, round) % aMod
		prev := (b - f) % aMod
		if prev < 0 {
			prev += aMod
		}
		a, b = prev, a
	}
	return a*rightMod + b
}

func (r *refGen) totalSlots() *big.Int {
	total := new(big.Int)
	capacity := big.NewInt(1)
	base := big.NewInt(r.base)
	for i := 0; i < MinLength; i++ {
		capacity.Mul(capacity, base)
	}
	for width := MinLength; width <= MaxLength; width++ {
		total.Add(total, capacity)
		if width < MaxLength {
			capacity.Mul(capacity, base)
		}
	}
	return total
}

func (r *refGen) encode(slot int64) (string, bool) {
	total := r.totalSlots()
	if slot < 1 || big.NewInt(slot).Cmp(total) > 0 {
		return "", false
	}
	remaining := big.NewInt(slot - 1)
	capacity := new(big.Int).SetInt64(1)
	base := big.NewInt(r.base)
	for i := 0; i < MinLength; i++ {
		capacity.Mul(capacity, base)
	}
	for width := MinLength; width <= MaxLength; width++ {
		if remaining.Cmp(capacity) < 0 {
			index := r.feistel(remaining.Int64(), width)
			out := make([]byte, width)
			for i := width - 1; i >= 0; i-- {
				out[i] = r.alphabet[index%r.base]
				index /= r.base
			}
			return string(out), true
		}
		remaining.Sub(remaining, capacity)
		if width < MaxLength {
			capacity.Mul(capacity, base)
		}
	}
	return "", false
}

func TestReferenceImplementationMatchesGenerator(t *testing.T) {
	cases := []struct {
		seed     string
		alphabet string
	}{
		{"42", ""},
		{"handyid-example-a", ""},
		{"handyid-format-v1-vector-seed", ""},
		{"42", "0123456789ABCDEF"},
		{"42", "01"},
		{"reference-seed", printableAlphabet(37)},
	}
	for _, tc := range cases {
		generator, err := NewWithAlphabet(tc.seed, tc.alphabet)
		if err != nil {
			t.Fatalf("NewWithAlphabet(%q, %q): %v", tc.seed, tc.alphabet, err)
		}
		ref := newRefGen(tc.seed, tc.alphabet)
		if generator.Alphabet() != ref.alphabet {
			t.Fatalf("seed %q alphabet mismatch: %q != %q", tc.seed, generator.Alphabet(), ref.alphabet)
		}
		if big.NewInt(generator.Format().TotalSlots).Cmp(ref.totalSlots()) != 0 {
			t.Fatalf("seed %q capacity mismatch", tc.seed)
		}
		base := int64(len(ref.alphabet))
		offset := int64(0)
		capacity := int64(1)
		for i := 0; i < MinLength; i++ {
			capacity *= base
		}
		for width := MinLength; width <= MaxLength; width++ {
			for _, slot := range []int64{offset + 1, offset + 2, offset + capacity/3, offset + capacity} {
				want, ok := ref.encode(slot)
				if !ok {
					t.Fatalf("reference rejected valid slot %d", slot)
				}
				got := mustEncode(t, generator, slot)
				if got != want {
					t.Fatalf("seed %q alphabet %q width %d slot %d: generator %q != reference %q",
						tc.seed, tc.alphabet, width, slot, got, want)
				}
			}
			offset += capacity
			capacity *= base
		}
	}
}

func TestReferenceFeistelInverseOddAndEvenWidths(t *testing.T) {
	for _, alphabet := range []string{"", "01", printableAlphabet(37)} {
		ref := newRefGen("feistel-inverse-seed", alphabet)
		generator, err := NewWithAlphabet("feistel-inverse-seed", alphabet)
		if err != nil {
			t.Fatal(err)
		}
		base := int64(len(ref.alphabet))
		offset := int64(0)
		capacity := int64(1)
		for i := 0; i < MinLength; i++ {
			capacity *= base
		}
		for width := MinLength; width <= MaxLength; width++ {
			leftMod, rightMod := ref.moduli(width)
			segment := leftMod * rightMod
			probes := []int64{0, 1, segment / 2, segment/3 + 7, segment - 1}
			for _, index := range probes {
				forward := ref.feistel(index, width)
				if inverse := ref.feistelInverse(forward, width); inverse != index {
					t.Fatalf("reference width %d index %d: inverse %d", width, index, inverse)
				}
				slot := offset + index + 1
				want, ok := ref.encode(slot)
				if !ok {
					t.Fatalf("reference rejected slot %d", slot)
				}
				got := mustEncode(t, generator, slot)
				if got != want {
					t.Fatalf("width %d slot %d: generator %q != reference %q", width, slot, got, want)
				}
				decoded, err := generator.DecodeSlot(got)
				if err != nil || decoded != slot {
					t.Fatalf("width %d slot %d: DecodeSlot(%q) = %d, %v", width, slot, got, decoded, err)
				}
			}
			offset += capacity
			capacity *= base
		}
	}
}

func TestInt64ArithmeticBounds(t *testing.T) {
	var maxBase int64
	for base := 2; base <= 60; base++ {
		if _, err := CapacityForAlphabet(printableAlphabet(base)); err == nil {
			maxBase = int64(base)
		}
	}
	if maxBase != 37 {
		t.Fatalf("max supported alphabet base = %d, want 37", maxBase)
	}
	// Largest half-width modulus for the largest supported base at width 12.
	half := int64(1)
	for i := 0; i < MaxLength/2; i++ {
		half *= maxBase
	}
	if half > math.MaxInt64/half {
		t.Fatalf("half modulus %d overflows in x*x", half)
	}
	// Worst intermediate polynomial terms stay well within int64.
	worst := new(big.Int).Mul(big.NewInt(half), big.NewInt(half))
	worst.Mod(worst, big.NewInt(half))
	worst.Mul(worst, big.NewInt(1000003))
	worst.Add(worst, new(big.Int).Mul(big.NewInt(half), big.NewInt(1000003)))
	worst.Add(worst, big.NewInt(1000003+3*1000003))
	if worst.Cmp(big.NewInt(math.MaxInt64)) > 0 {
		t.Fatalf("worst round intermediate %s exceeds MaxInt64", worst)
	}
	// base^n total capacity for the max base fits int64; adding one more
	// printable character overflows and is rejected.
	if _, err := CapacityForAlphabet(printableAlphabet(37)); err != nil {
		t.Fatalf("base 37 capacity: %v", err)
	}
	if _, err := CapacityForAlphabet(printableAlphabet(38)); err == nil {
		t.Fatal("base 38 capacity unexpectedly accepted")
	}
}
