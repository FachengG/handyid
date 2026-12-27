package ff1

import (
	"errors"
	"testing"
)

func TestDomainMinimumLengthTableAndBoundaries(t *testing.T) {
	want := map[int]int{
		2: 20, 3: 13, 8: 7, 10: 6, 16: 5, 26: 5, 36: 4, 62: 4, 256: 3, 1000: 2, 65536: 2,
	}
	for radix, minLen := range want {
		if got := domainMinLen(radix); got != minLen {
			t.Errorf("domainMinLen(%d) = %d, want %d", radix, got, minLen)
		}
		if err := validateDomain(radix, minLen); err != nil {
			t.Errorf("validateDomain(%d, %d) = %v, want nil", radix, minLen, err)
		}
		if minLen > 2 {
			if err := validateDomain(radix, minLen-1); !errors.Is(err, ErrDomainTooSmall) {
				t.Errorf("validateDomain(%d, %d) = %v, want ErrDomainTooSmall", radix, minLen-1, err)
			}
		}
	}
}

func TestValidationLengthAndEncodingHelpers(t *testing.T) {
	for _, n := range []int{0, 1, -1} {
		if err := validateInputLength(n); !errors.Is(err, ErrInputTooShort) {
			t.Errorf("validateInputLength(%d) = %v, want ErrInputTooShort", n, err)
		}
	}
	if err := validateInputLength(2); err != nil {
		t.Fatalf("validateInputLength(2) = %v", err)
	}
	if err := validateTweakLength(0); err != nil {
		t.Fatalf("validateTweakLength(0) = %v", err)
	}
	if bBytes(10, 5) != 3 || bBytes(2, 64) != 8 || bBytes(65536, 2) != 4 {
		t.Fatalf("unexpected bBytes results: %d %d %d", bBytes(10, 5), bBytes(2, 64), bBytes(65536, 2))
	}
	if dBytes(1) != 8 || dBytes(16) != 20 || dBytes(17) != 24 {
		t.Fatalf("unexpected dBytes results: %d %d %d", dBytes(1), dBytes(16), dBytes(17))
	}
	if qPad(0, 1) != 14 || qPad(7, 3) != 5 {
		t.Fatalf("unexpected qPad results: %d %d", qPad(0, 1), qPad(7, 3))
	}
}
