package handyid

import (
	"bytes"
	"errors"
	"sync"
	"testing"

	ff1 "github.com/FachengG/handyid/internal/ff1"
)

func TestFF1StrictValidationAndDomainPolicy(t *testing.T) {
	for _, keyLen := range []int{16, 24, 32} {
		if _, err := newFF1Cipher(bytes.Repeat([]byte{0x11}, keyLen), 10, nil); err != nil {
			t.Fatalf("valid key size %d rejected: %v", keyLen, err)
		}
	}
	for _, keyLen := range []int{0, 1, 15, 17, 23, 25, 31, 33, 64} {
		_, err := newFF1Cipher(bytes.Repeat([]byte{0x11}, keyLen), 10, nil)
		if !errors.Is(err, ff1.ErrInvalidKeySize) {
			t.Fatalf("key size %d error = %v, want ErrInvalidKeySize", keyLen, err)
		}
	}
	for _, radix := range []int{-1, 0, 1, 65537} {
		_, err := newFF1Cipher(bytes.Repeat([]byte{0x11}, 16), radix, nil)
		if !errors.Is(err, ff1.ErrInvalidRadix) {
			t.Fatalf("radix %d error = %v, want ErrInvalidRadix", radix, err)
		}
	}
	for _, radix := range []int{2, 10, 256, 65536} {
		if _, err := newFF1Cipher(bytes.Repeat([]byte{0x11}, 16), radix, nil); err != nil {
			t.Fatalf("radix %d rejected: %v", radix, err)
		}
	}

	cipher, err := newFF1Cipher(bytes.Repeat([]byte{0x22}, 32), 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{0, 1} {
		if _, err := cipher.encrypt(make([]int, n)); !errors.Is(err, ff1.ErrInputTooShort) {
			t.Fatalf("length %d encrypt error = %v, want ErrInputTooShort", n, err)
		}
		if _, err := cipher.decrypt(make([]int, n)); !errors.Is(err, ff1.ErrInputTooShort) {
			t.Fatalf("length %d decrypt error = %v, want ErrInputTooShort", n, err)
		}
	}
	if _, err := cipher.encrypt([]int{0, 1, 2, 3, 4}); !errors.Is(err, ff1.ErrDomainTooSmall) {
		t.Fatalf("radix 10 length 5 error = %v, want ErrDomainTooSmall", err)
	}
	if _, err := cipher.encrypt([]int{0, 1, 2, 3, 10}); !errors.Is(err, ff1.ErrSymbolOutOfRange) {
		t.Fatalf("out-of-range symbol error = %v, want ErrSymbolOutOfRange", err)
	}
	// radix 10 length 6 (10^6 = 1,000,000 exactly) and radix 2 length 20
	// (2^20 = 1,048,576) are accepted domain boundaries.
	if _, err := cipher.encrypt([]int{0, 1, 2, 3, 4, 5}); err != nil {
		t.Fatalf("radix 10 length 6 rejected: %v", err)
	}
	binaryCipher, err := newFF1Cipher(bytes.Repeat([]byte{0x33}, 16), 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := binaryCipher.encrypt(make([]int, 19)); !errors.Is(err, ff1.ErrDomainTooSmall) {
		t.Fatalf("radix 2 length 19 error = %v, want ErrDomainTooSmall", err)
	}
	if _, err := binaryCipher.encrypt(make([]int, 20)); err != nil {
		t.Fatalf("radix 2 length 20 rejected: %v", err)
	}
	var nilCipher *ff1Cipher
	if _, err := nilCipher.encrypt([]int{0, 1}); !errors.Is(err, ff1.ErrUninitializedCipher) {
		t.Fatalf("nil cipher encrypt error = %v, want ErrUninitializedCipher", err)
	}
}

func TestFF1InputIsolationTweakSemanticsAndConcurrency(t *testing.T) {
	key := bytes.Repeat([]byte{0x44}, 32)
	tweak := bytes.Repeat([]byte{0x55}, 7)
	cipher, err := newFF1Cipher(key, 10, tweak)
	if err != nil {
		t.Fatal(err)
	}
	// Constructor and per-call state must not retain mutable key/tweak slices.
	for i := range key {
		key[i] = 0
	}
	for i := range tweak {
		tweak[i] = 0
	}
	original := []int{0, 1, 2, 3, 4, 5}
	input := append([]int(nil), original...)
	encrypted, err := cipher.encrypt(input)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(intSliceBytes(input), intSliceBytes(original)) {
		t.Fatal("encrypt mutated input")
	}
	if len(encrypted) != len(input) {
		t.Fatalf("ciphertext length = %d, want %d", len(encrypted), len(input))
	}
	if len(encrypted) > 0 && &encrypted[0] == &input[0] {
		t.Fatal("ciphertext aliases input")
	}
	for _, d := range encrypted {
		if d < 0 || d >= 10 {
			t.Fatalf("ciphertext digit %d out of radix", d)
		}
	}
	decrypted, err := cipher.decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(intSliceBytes(decrypted), intSliceBytes(original)) {
		t.Fatalf("round trip = %v, want %v", decrypted, original)
	}

	// nil and empty tweaks are equivalent, and leading zeros are preserved.
	emptyCipher, err := newFF1Cipher(bytes.Repeat([]byte{0x66}, 16), 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	leadingZero := []int{0, 0, 1, 2, 3, 4}
	ctNil, err := emptyCipher.encrypt(leadingZero)
	if err != nil {
		t.Fatal(err)
	}
	ctEmpty, err := emptyCipher.encrypt(leadingZero)
	if err != nil || !bytes.Equal(intSliceBytes(ctNil), intSliceBytes(ctEmpty)) || len(ctNil) != len(leadingZero) {
		t.Fatalf("nil/empty tweak mismatch: %v vs %v, %v", ctNil, ctEmpty, err)
	}
	pt, err := emptyCipher.decrypt(ctNil)
	if err != nil || !bytes.Equal(intSliceBytes(pt), intSliceBytes(leadingZero)) {
		t.Fatalf("leading-zero round trip = %v, %v", pt, err)
	}

	// Concurrent calls on one shared cipher must be deterministic and race-free.
	const workers = 8
	var wg sync.WaitGroup
	results := make([][]int, workers)
	errs := make([]error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = cipher.encrypt(original)
		}(i)
	}
	wg.Wait()
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("worker %d error: %v", i, errs[i])
		}
		if !bytes.Equal(intSliceBytes(results[i]), intSliceBytes(encrypted)) {
			t.Fatalf("worker %d nondeterministic result %v, want %v", i, results[i], encrypted)
		}
	}
}
