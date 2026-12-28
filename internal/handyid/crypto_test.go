package handyid

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
)

func ff1Digits(t *testing.T, text string, radix int) []int {
	t.Helper()
	digits := make([]int, len(text))
	for i := 0; i < len(text); i++ {
		ch := text[i]
		var value int
		switch {
		case ch >= '0' && ch <= '9':
			value = int(ch - '0')
		case ch >= 'a' && ch <= 'z':
			value = int(ch-'a') + 10
		default:
			t.Fatalf("invalid digit %q", ch)
		}
		if value >= radix {
			t.Fatalf("digit %q out of radix %d", ch, radix)
		}
		digits[i] = value
	}
	return digits
}

func ff1Text(digits []int) string {
	out := make([]byte, len(digits))
	for i, digit := range digits {
		if digit < 10 {
			out[i] = byte('0' + digit)
		} else {
			out[i] = byte('a' + digit - 10)
		}
	}
	return string(out)
}

func intSliceBytes(values []int) []byte {
	out := make([]byte, len(values))
	for i, value := range values {
		out[i] = byte(value)
	}
	return out
}

// TestFF1NISTVectors checks the FF1 implementation against NIST SP 800-38G
// sample vectors (AES-128/192/256, radix 10 and 36).
func TestFF1NISTVectors(t *testing.T) {
	vectors := []struct {
		name, keyHex, tweakHex, radix, plaintext, ciphertext string
	}{
		{"AES128 sample 1", "2B7E151628AED2A6ABF7158809CF4F3C", "", "10", "0123456789", "2433477484"},
		{"AES128 sample 2", "2B7E151628AED2A6ABF7158809CF4F3C", "39383736353433323130", "10", "0123456789", "6124200773"},
		{"AES128 sample 3", "2B7E151628AED2A6ABF7158809CF4F3C", "3737373770717273373737", "36", "0123456789abcdefghi", "a9tv40mll9kdu509eum"},
		{"AES192 sample 4", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F", "", "10", "0123456789", "2830668132"},
		{"AES192 sample 5", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F", "39383736353433323130", "10", "0123456789", "2496655549"},
		{"AES192 sample 6", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F", "3737373770717273373737", "36", "0123456789abcdefghi", "xbj3kv35jrawxv32ysr"},
		{"AES256 sample 7", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F7F036D6F04FC6A94", "", "10", "0123456789", "6657667009"},
		{"AES256 sample 8", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F7F036D6F04FC6A94", "39383736353433323130", "10", "0123456789", "1001623463"},
		{"AES256 sample 9", "2B7E151628AED2A6ABF7158809CF4F3CEF4359D8D580AA4F7F036D6F04FC6A94", "3737373770717273373737", "36", "0123456789abcdefghi", "xs8a0azh2avyalyzuwd"},
	}
	for _, vector := range vectors {
		t.Run(vector.name, func(t *testing.T) {
			key, err := hex.DecodeString(vector.keyHex)
			if err != nil {
				t.Fatal(err)
			}
			tweak, err := hex.DecodeString(vector.tweakHex)
			if err != nil {
				t.Fatal(err)
			}
			radix := 0
			for i := 0; i < len(vector.radix); i++ {
				radix = radix*10 + int(vector.radix[i]-'0')
			}
			cipher, err := newFF1Cipher(key, radix, tweak)
			if err != nil {
				t.Fatal(err)
			}
			plaintext := ff1Digits(t, vector.plaintext, radix)
			got, err := cipher.encrypt(plaintext)
			if err != nil {
				t.Fatalf("encrypt: %v", err)
			}
			if ff1Text(got) != vector.ciphertext {
				t.Fatalf("encrypt = %s, want %s", ff1Text(got), vector.ciphertext)
			}
			decrypted, err := cipher.decrypt(got)
			if err != nil {
				t.Fatalf("decrypt: %v", err)
			}
			if !bytes.Equal(intSliceBytes(decrypted), intSliceBytes(plaintext)) {
				t.Fatalf("decrypt = %s, want %s", ff1Text(decrypted), vector.plaintext)
			}
		})
	}
}

func TestFF1BinaryRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x42}, CryptographicKeyBytes)
	cipher, err := newFF1Cipher(key, 2, []byte(CryptographicTweak))
	if err != nil {
		t.Fatal(err)
	}
	for length := 20; length <= 127; length++ {
		original := make([]int, length)
		for i := range original {
			original[i] = (i * 7) % 2
		}
		encrypted, err := cipher.encrypt(original)
		if err != nil {
			t.Fatalf("length %d encrypt: %v", length, err)
		}
		for _, digit := range encrypted {
			if digit != 0 && digit != 1 {
				t.Fatalf("length %d: encrypted digit %d out of binary range", length, digit)
			}
		}
		decrypted, err := cipher.decrypt(encrypted)
		if err != nil {
			t.Fatalf("length %d decrypt: %v", length, err)
		}
		if !bytes.Equal(intSliceBytes(decrypted), intSliceBytes(original)) {
			t.Fatalf("length %d binary round trip mismatch", length)
		}
	}
}

func TestCryptoRankUnrankExhaustiveSmall(t *testing.T) {
	// Use the existing feature rank/unrank helpers without Cryptographic mode to
	// exhaustively lock the exact legal-ID ranking including readability and
	// checksum boundary constraints.
	cases := []struct {
		name    string
		options Options
	}{
		{
			name: "custom alphabet readability",
			options: Options{
				Alphabet:  "ABC",
				MinLength: 2,
				MaxLength: 4,
				Readability: &ReadabilityOptions{
					Enabled:            true,
					MaxConsecutiveSame: 2,
				},
			},
		},
		{
			name: "checksum and readability boundary",
			options: Options{
				MinLength: 4,
				MaxLength: 4,
				Checksum:  &ChecksumOptions{Enabled: true, Version: ChecksumVersion1},
				Readability: &ReadabilityOptions{
					Enabled:               true,
					MaxConsecutiveSame:    1,
					CheckChecksumBoundary: true,
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			generator, err := newFeatureGenerator("rank-unrank-seed", tc.options, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			total := generator.TotalSlotsBig()
			if !total.IsInt64() || total.Int64() > 200000 {
				t.Fatalf("unexpectedly large exhaustive domain %s", total.String())
			}
			seen := make(map[string]struct{}, total.Int64())
			for i := int64(0); i < total.Int64(); i++ {
				rank := big.NewInt(i)
				id, err := generator.cryptoUnrank(rank)
				if err != nil {
					t.Fatalf("cryptoUnrank(%d): %v", i, err)
				}
				if _, duplicate := seen[id]; duplicate {
					t.Fatalf("duplicate ID %q at rank %d", id, i)
				}
				seen[id] = struct{}{}
				if !generator.featureValidCode(id) {
					t.Fatalf("cryptoUnrank(%d) produced invalid ID %q", i, id)
				}
				back, err := generator.cryptoRank(id)
				if err != nil {
					t.Fatalf("cryptoRank(%q): %v", id, err)
				}
				if back.Cmp(rank) != 0 {
					t.Fatalf("cryptoRank(cryptoUnrank(%d)) = %s", i, back.String())
				}
			}
			if len(seen) != int(total.Int64()) {
				t.Fatalf("unique legal IDs = %d, want %s", len(seen), total.String())
			}
		})
	}
}

// testAffinePermutation is a tiny invertible permutation on n-bit strings
// used only to exhaustively exercise cycle walking on small domains; the real
// internal/ff1 cipher enforces a strict radix^n >= 1,000,000 domain floor.
type testAffinePermutation struct {
	a, b, inv, mask, modulus *big.Int
}

func newTestAffinePermutation(bits uint) *testAffinePermutation {
	modulus := new(big.Int).Lsh(big.NewInt(1), bits)
	mask := new(big.Int).Sub(new(big.Int).Set(modulus), big.NewInt(1))
	a := big.NewInt(65537) // odd, invertible modulo powers of two
	b := big.NewInt(12345)
	inv := new(big.Int).ModInverse(a, modulus)
	return &testAffinePermutation{a: a, b: b, inv: inv, mask: mask, modulus: modulus}
}

func testBitsToInt(values []int) *big.Int {
	value := new(big.Int)
	for _, bit := range values {
		value.Lsh(value, 1)
		if bit != 0 {
			value.SetBit(value, 0, 1)
		}
	}
	return value
}

func testIntToBits(value *big.Int, width int) []int {
	out := make([]int, width)
	for i := 0; i < width; i++ {
		out[width-1-i] = int(value.Bit(i))
	}
	return out
}

func (p *testAffinePermutation) encrypt(values []int) ([]int, error) {
	x := testBitsToInt(values)
	x.Mul(x, p.a)
	x.Add(x, p.b)
	x.And(x, p.mask)
	return testIntToBits(x, len(values)), nil
}

func (p *testAffinePermutation) decrypt(values []int) ([]int, error) {
	x := testBitsToInt(values)
	x.Sub(x, p.b)
	x.Mod(x, p.modulus)
	x.Mul(x, p.inv)
	x.And(x, p.mask)
	return testIntToBits(x, len(values)), nil
}

func TestCryptoCycleWalkSmallDomains(t *testing.T) {
	for _, size := range []int{3, 4, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 100, 127, 128, 129, 255, 256, 257, 1000} {
		bits := new(big.Int).Sub(big.NewInt(int64(size)), big.NewInt(1)).BitLen()
		generator := &Generator{
			crypto:       newTestAffinePermutation(uint(bits)),
			cryptoBits:   bits,
			featureTotal: big.NewInt(int64(size)),
		}
		seen := make(map[int64]struct{}, size)
		for rank := 0; rank < size; rank++ {
			forward, err := generator.cycleWalk(big.NewInt(int64(rank)), false)
			if err != nil {
				t.Fatalf("N=%d rank=%d forward: %v", size, rank, err)
			}
			if !forward.IsInt64() || forward.Sign() < 0 || forward.Int64() >= int64(size) {
				t.Fatalf("N=%d rank=%d forward=%s out of range", size, rank, forward.String())
			}
			if _, duplicate := seen[forward.Int64()]; duplicate {
				t.Fatalf("N=%d duplicate forward rank %s", size, forward.String())
			}
			seen[forward.Int64()] = struct{}{}
			back, err := generator.cycleWalk(forward, true)
			if err != nil {
				t.Fatalf("N=%d forward rank %s inverse: %v", size, forward.String(), err)
			}
			if !back.IsInt64() || back.Int64() != int64(rank) {
				t.Fatalf("N=%d rank=%d cycle walk inverse = %s", size, rank, back.String())
			}
		}
		if len(seen) != size {
			t.Fatalf("N=%d unique outputs = %d", size, len(seen))
		}
	}
}

func TestCryptoCycleWalkFF1StrictDomainSample(t *testing.T) {
	cipher, err := newFF1Cipher(bytes.Repeat([]byte{0x5a}, CryptographicKeyBytes), 2, []byte(CryptographicTweak))
	if err != nil {
		t.Fatal(err)
	}
	size := int64(CryptographicMinDomain)
	bits := new(big.Int).Sub(big.NewInt(size), big.NewInt(1)).BitLen()
	if bits < 20 {
		t.Fatalf("unexpected bits %d", bits)
	}
	generator := &Generator{
		crypto:       cipher,
		cryptoBits:   bits,
		featureTotal: big.NewInt(size),
	}
	for _, rank := range []int64{0, 1, 2, 42, 12345, size / 2, size - 2, size - 1} {
		forward, err := generator.cycleWalk(big.NewInt(rank), false)
		if err != nil {
			t.Fatalf("rank %d forward: %v", rank, err)
		}
		if forward.Sign() < 0 || forward.Cmp(big.NewInt(size)) >= 0 {
			t.Fatalf("rank %d forward %s out of range", rank, forward.String())
		}
		back, err := generator.cycleWalk(forward, true)
		if err != nil {
			t.Fatalf("rank %d inverse: %v", rank, err)
		}
		if back.Int64() != rank {
			t.Fatalf("rank %d cycle walk inverse = %s", rank, back.String())
		}
	}
}

func TestCryptoDomainPolicy(t *testing.T) {
	if _, err := CapacityForOptions(Options{MinLength: 4, MaxLength: 4, Cryptographic: true}); !errors.Is(err, ErrCryptographicDomain) {
		t.Fatalf("small-domain cryptographic capacity error = %v, want ErrCryptographicDomain", err)
	}
	capacity, err := CapacityForOptions(Options{MinLength: 5, MaxLength: 5, Cryptographic: true})
	if err != nil || capacity != 3_200_000 {
		t.Fatalf("minimum-domain cryptographic capacity = %d, %v", capacity, err)
	}
	if _, err := NewWithOptions("legacy-seed", Options{Cryptographic: true}); !errors.Is(err, ErrCryptographicSeedRequired) {
		t.Fatalf("legacy seed with cryptographic mode error = %v, want ErrCryptographicSeedRequired", err)
	}
	if _, err := MigrateLegacySeed("legacy-seed", Options{Cryptographic: true}); !errors.Is(err, ErrCryptographicSeedRequired) {
		t.Fatalf("migrated legacy seed with cryptographic mode error = %v, want ErrCryptographicSeedRequired", err)
	}
	if _, err := GenerateStructuredSeed(Options{Cryptographic: true}); err != nil {
		t.Fatalf("GenerateStructuredSeed cryptographic: %v", err)
	}
	if _, err := GenerateStructuredSeed(Options{MinLength: 4, MaxLength: 4, Cryptographic: true}); !errors.Is(err, ErrCryptographicDomain) {
		t.Fatalf("GenerateStructuredSeed small cryptographic domain error = %v", err)
	}
}

func TestCryptoStructuredSeedSchema(t *testing.T) {
	master := "000102030405060708090a0b0c0d0e0f"
	structured, err := StructureSeed(master, Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	config := structured.Configuration()
	if config.Features.Cryptographic == nil || !config.Features.Cryptographic.Enabled ||
		config.Features.Cryptographic.Suite != CryptographicSuite {
		t.Fatalf("cryptographic config = %+v", config.Features.Cryptographic)
	}
	if config.Profile != ProfileCustom {
		t.Fatalf("cryptographic profile = %q, want custom", config.Profile)
	}
	parsed, err := ParseStructuredSeed(structured.String())
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.Verify(); err != nil {
		t.Fatal(err)
	}
	if !parsed.Options().Cryptographic {
		t.Fatal("parsed options did not enable cryptographic mode")
	}
	if parsed.String() != structured.String() {
		t.Fatal("structured seed serialization changed after round trip")
	}
	inspect, err := structured.InspectJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(inspect, CryptographicSuite) {
		t.Fatalf("InspectJSON missing cryptographic suite: %s", inspect)
	}
	// Disabled cryptographic mode is omitted so legacy canonical bytes and
	// digests remain identical.
	plain, err := StructureSeed(master, Options{})
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(plain.String(), ".")
	configBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(configBytes), "cryptographic") {
		t.Fatalf("disabled cryptographic field appeared in canonical config: %s", configBytes)
	}
	// Unknown suite must fail explicitly.
	badParts := strings.Split(structured.String(), ".")
	badConfigBytes, err := base64.RawURLEncoding.DecodeString(badParts[2])
	if err != nil {
		t.Fatal(err)
	}
	badConfig := strings.Replace(string(badConfigBytes), CryptographicSuite, "ff2-unknown", 1)
	badParts[2] = base64.RawURLEncoding.EncodeToString([]byte(badConfig))
	if _, err := ParseStructuredSeed(strings.Join(badParts, ".")); !errors.Is(err, ErrUnsupportedCryptographicSuite) {
		t.Fatalf("unknown suite error = %v, want ErrUnsupportedCryptographicSuite", err)
	}
}

func TestCryptoBasicRoundTripAndFormat(t *testing.T) {
	master := "00112233445566778899aabbccddeeff"
	structured, err := StructureSeed(master, Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	format := generator.Format()
	if !format.Cryptographic || format.CryptographicSuite != CryptographicSuite ||
		format.CryptographicAlgorithm != CryptographicAlgorithm ||
		format.CryptographicRounds != CryptographicRounds ||
		format.CryptographicDomainBits != 52 {
		t.Fatalf("cryptographic format = %+v", format)
	}
	if format.TotalSlots != TotalSlots || generator.TotalSlots() != TotalSlots {
		t.Fatalf("cryptographic capacity = %d/%d, want %d", format.TotalSlots, generator.TotalSlots(), TotalSlots)
	}
	slots := []int64{1, 2, 3, 4, 42, 159999, 160000, 160001, TotalSlots / 2, TotalSlots - 1, TotalSlots}
	seen := make(map[string]int64, len(slots))
	for _, slot := range slots {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("EncodeSlot(%d): %v", slot, err)
		}
		if _, duplicate := seen[code]; duplicate {
			t.Fatalf("duplicate code %q for slot %d", code, slot)
		}
		seen[code] = slot
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("DecodeSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	plainStructured, err := StructureSeed(master, Options{})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := plainStructured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	plainCode, err := plain.EncodeSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	cryptoCode, err := generator.EncodeSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	if plainCode == cryptoCode {
		t.Fatal("cryptographic mode must not reuse legacy permutation output")
	}
	other, err := StructureSeed("ffeeddccbbaa99887766554433221100", Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	otherGenerator, err := other.Generator()
	if err != nil {
		t.Fatal(err)
	}
	otherCode, err := otherGenerator.EncodeSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	if otherCode == cryptoCode {
		t.Fatal("different master seeds produced identical cryptographic code")
	}
}

func TestCryptoEnhancedAndComposedFeatures(t *testing.T) {
	cases := []struct {
		name        string
		options     Options
		wantSlots   *big.Int
		sampleSlots []string
	}{
		{
			name: "enhanced",
			options: Options{
				Enhanced:      true,
				Cryptographic: true,
			},
			wantSlots:   big.NewInt(0).SetInt64(0), // compared with non-crypto capacity below
			sampleSlots: []string{"1", "2", "42", "159999", "160000", "160001", "9999999"},
		},
		{
			name: "checksum plus readability boundary custom lengths",
			options: Options{
				MinLength:     5,
				MaxLength:     8,
				Checksum:      &ChecksumOptions{Enabled: true, Version: ChecksumVersion1},
				Readability:   &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1, CheckChecksumBoundary: true},
				Cryptographic: true,
			},
			wantSlots:   nil,
			sampleSlots: []string{"1", "2", "42", "100000"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nonCryptoOptions := tc.options
			nonCryptoOptions.Cryptographic = false
			nonCryptoCapacity, err := CapacityForOptionsBig(nonCryptoOptions)
			if err != nil {
				t.Fatal(err)
			}
			structured, err := GenerateStructuredSeed(tc.options)
			if err != nil {
				t.Fatal(err)
			}
			generator, err := structured.Generator()
			if err != nil {
				t.Fatal(err)
			}
			if generator.TotalSlotsBig().Cmp(nonCryptoCapacity) != 0 {
				t.Fatalf("capacity changed by cryptographic mode: %s vs %s",
					generator.TotalSlotsBig().String(), nonCryptoCapacity.String())
			}
			if !generator.Format().Cryptographic {
				t.Fatal("format did not report cryptographic mode")
			}
			seen := make(map[string]struct{})
			for _, slotText := range tc.sampleSlots {
				slot, ok := new(big.Int).SetString(slotText, 10)
				if !ok {
					t.Fatalf("bad test slot %q", slotText)
				}
				code, err := generator.EncodeSlotBig(slot)
				if err != nil {
					t.Fatalf("EncodeSlotBig(%s): %v", slotText, err)
				}
				if _, duplicate := seen[code]; duplicate {
					t.Fatalf("duplicate code %q", code)
				}
				seen[code] = struct{}{}
				if validation, err := ValidateCode(code, tc.options); err != nil || !validation.Valid {
					t.Fatalf("ValidateCode(%q) = %+v, %v", code, validation, err)
				}
				decoded, err := generator.DecodeSlotBig(code)
				if err != nil || decoded.Cmp(slot) != 0 {
					t.Fatalf("DecodeSlotBig(%q) = %s, %v; want %s", code, decoded.String(), err, slotText)
				}
			}
			// Maximum slot boundary.
			maxCode, err := generator.EncodeSlotBig(generator.TotalSlotsBig())
			if err != nil {
				t.Fatalf("encode max slot: %v", err)
			}
			decoded, err := generator.DecodeSlotBig(maxCode)
			if err != nil || decoded.Cmp(generator.TotalSlotsBig()) != 0 {
				t.Fatalf("decode max slot = %s, %v", decoded.String(), err)
			}
		})
	}
}

func TestCryptoCustomAlphabetAndReadability(t *testing.T) {
	options := Options{
		Alphabet:      "0123456789ABCDEF",
		MinLength:     4,
		MaxLength:     6,
		Readability:   &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 2, MaxTotalOccurrencesPerCharacter: 3},
		Cryptographic: true,
	}
	structured, err := GenerateStructuredSeed(options)
	if err != nil {
		t.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 2, 999, 65536, 1000000, 5000000} {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("EncodeSlot(%d): %v", slot, err)
		}
		if !generator.ValidCode(code) {
			t.Fatalf("invalid generated code %q", code)
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("DecodeSlot(%q) = %d, %v; want %d", code, decoded, err, slot)
		}
	}
	bad, err := generator.EncodeSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	mutated := []byte(bad)
	if mutated[0] == '0' {
		mutated[0] = '1'
	} else {
		mutated[0] = '0'
	}
	if _, err := generator.DecodeSlot(string(mutated)); !errors.Is(err, ErrReadabilityViolation) && !errors.Is(err, ErrInvalidCode) {
		// A mutated character may still satisfy readability, so it may decode
		// to a valid different slot; it must never decode to the original slot.
		// Optional producer signatures can reject tampered codes when required.
		if slot, derr := generator.DecodeSlot(string(mutated)); derr == nil && slot == 1 {
			t.Fatalf("mutated code %q decoded back to slot 1", mutated)
		}
	}
}

func TestCryptoProfileIntegration(t *testing.T) {
	structured, err := GenerateStructuredSeed(Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	seedText, _ := json.Marshal(structured.String())
	profileJSON := []byte(`{"schema_version":1,"active_key_id":"K1","profiles":[{"key_id":"K1","format_version":1,"seed":` + string(seedText) + `,"cryptographic":true}]}`)
	store, err := ParseSeedProfiles(profileJSON)
	if err != nil {
		t.Fatal(err)
	}
	code, err := store.EncodeWithKeyID("K1", 42)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := store.DecodeWithKeyID("K1", code)
	if err != nil || slot != 42 {
		t.Fatalf("profile decode = %d, %v", slot, err)
	}
}

func TestCryptoConcurrentAndDeterministic(t *testing.T) {
	structured, err := GenerateStructuredSeed(Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	generator, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	code, err := generator.EncodeSlot(12345)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := generator.EncodeSlot(12345)
			if err != nil || got != code {
				errs <- fmt.Errorf("concurrent encode = %q, %v; want %q", got, err, code)
				return
			}
			slot, err := generator.DecodeSlot(code)
			if err != nil || slot != 12345 {
				errs <- fmt.Errorf("concurrent decode = %d, %v", slot, err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	// Fresh structured seed object produces the same deterministic code.
	fresh, err := ParseStructuredSeed(structured.String())
	if err != nil {
		t.Fatal(err)
	}
	freshGenerator, err := fresh.Generator()
	if err != nil {
		t.Fatal(err)
	}
	freshCode, err := freshGenerator.EncodeSlot(12345)
	if err != nil || freshCode != code {
		t.Fatalf("fresh generator code = %q, %v; want %q", freshCode, err, code)
	}
}
