package handyid_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

func TestPublicCryptographicRequiresHighEntropyStructuredSeed(t *testing.T) {
	if _, err := NewWithOptions("human-readable-seed", Options{Cryptographic: true}); !errors.Is(err, ErrCryptographicSeedRequired) {
		t.Fatalf("legacy seed cryptographic error = %v, want ErrCryptographicSeedRequired", err)
	}
	if _, err := MigrateLegacySeed("human-readable-seed", Options{Cryptographic: true}); !errors.Is(err, ErrCryptographicSeedRequired) {
		t.Fatalf("migrated legacy seed cryptographic error = %v, want ErrCryptographicSeedRequired", err)
	}
	if _, err := GenerateStructuredSeed(Options{Cryptographic: true, MinLength: 4, MaxLength: 4}); !errors.Is(err, ErrCryptographicDomain) {
		t.Fatalf("small cryptographic domain error = %v, want ErrCryptographicDomain", err)
	}
	if _, err := CapacityForOptions(Options{Cryptographic: true, MinLength: 4, MaxLength: 4}); !errors.Is(err, ErrCryptographicDomain) {
		t.Fatalf("small cryptographic capacity error = %v, want ErrCryptographicDomain", err)
	}
	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", Options{Cryptographic: true})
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
		format.CryptographicDomainBits == 0 {
		t.Fatalf("cryptographic format = %+v", format)
	}
	code, err := generator.EncodeSlot(42)
	if err != nil {
		t.Fatal(err)
	}
	if slot, err := generator.DecodeSlot(code); err != nil || slot != 42 {
		t.Fatalf("decode = %d, %v; want 42", slot, err)
	}
	validator := generator.Validator()
	if slot, err := validator.Validate(code); err != nil || slot != 42 {
		t.Fatalf("validator = %d, %v", slot, err)
	}
}

func TestPublicCryptographicSignatureAndComposition(t *testing.T) {
	options := Options{
		Enhanced:      true,
		Cryptographic: true,
	}
	structured, err := GenerateStructuredSeed(options)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, privateKey, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := structured.SignEd25519(privateKey, "K-CRYPTO")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseStructuredSeed(signed.String())
	if err != nil {
		t.Fatal(err)
	}
	verification, err := parsed.VerifySignature(publicKey)
	if err != nil || verification.State != SignatureStateValid {
		t.Fatalf("signature verification = %+v, %v", verification, err)
	}
	generator, err := parsed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int64{1, 2, 42, 159999, 160000, 99999999} {
		code, err := generator.EncodeSlot(slot)
		if err != nil {
			t.Fatalf("encode %d: %v", slot, err)
		}
		if slot%3 == 0 {
			if _, err := ValidateCode(code, options); err != nil {
				t.Fatalf("ValidateCode(%q): %v", code, err)
			}
		}
		decoded, err := generator.DecodeSlot(code)
		if err != nil || decoded != slot {
			t.Fatalf("decode = %d, %v; want %d", decoded, err, slot)
		}
	}
}

func TestPublicCryptographicChecksumAndErrors(t *testing.T) {
	options := Options{
		MinLength:     5,
		MaxLength:     8,
		Checksum:      &ChecksumOptions{Enabled: true, Version: ChecksumVersion1},
		Readability:   &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1, CheckChecksumBoundary: true},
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
	code, err := generator.EncodeSlot(100)
	if err != nil {
		t.Fatal(err)
	}
	if validation, err := ValidateCode(code, options); err != nil || !validation.Valid {
		t.Fatalf("ValidateCode = %+v, %v", validation, err)
	}
	// Corrupt the checksum character.
	mutated := []byte(code)
	last := len(mutated) - 1
	if mutated[last] == '3' {
		mutated[last] = '4'
	} else {
		mutated[last] = '3'
	}
	if _, err := generator.DecodeSlot(string(mutated)); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("checksum mutation error = %v, want ErrChecksumMismatch", err)
	}
	if _, err := generator.DecodeSlot(code + strings.Repeat("X", 10)); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("length error = %v, want ErrInvalidLength", err)
	}
	if _, err := generator.DecodeSlot("!" + code[1:]); !errors.Is(err, ErrInvalidCharacter) {
		t.Fatalf("character error = %v, want ErrInvalidCharacter", err)
	}
	// Wrong structured seed may still pass syntax/checksum/readability rules
	// because checksum is seed-independent, but must not decode to the same
	// slot as the original generator.
	other, err := GenerateStructuredSeed(options)
	if err != nil {
		t.Fatal(err)
	}
	otherGenerator, err := other.Generator()
	if err != nil {
		t.Fatal(err)
	}
	if otherSlot, err := otherGenerator.DecodeSlot(code); err == nil && otherSlot == 100 {
		t.Fatal("wrong cryptographic seed decoded code to original slot")
	}
	// Readability violation is rejected before rank/inverse permutation.
	violation := []byte(code)
	violation[0] = violation[1]
	if _, err := generator.DecodeSlot(string(violation)); err == nil {
		t.Fatalf("readability-violating code %q decoded successfully", violation)
	}
}

func TestPublicCryptographicCapacityUnchanged(t *testing.T) {
	cases := []Options{
		{Cryptographic: true},
		{Enhanced: true, Cryptographic: true},
		{Cryptographic: true, Checksum: &ChecksumOptions{Enabled: true}},
		{Cryptographic: true, Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}},
		{Alphabet: "0123456789ABCDEF", MinLength: 4, MaxLength: 6, Cryptographic: true},
	}
	for _, options := range cases {
		plain := options
		plain.Cryptographic = false
		plainCapacity, err := CapacityForOptionsBig(plain)
		if err != nil {
			t.Fatalf("plain capacity for %+v: %v", options, err)
		}
		cryptoCapacity, err := CapacityForOptionsBig(options)
		if err != nil {
			t.Fatalf("crypto capacity for %+v: %v", options, err)
		}
		if plainCapacity.Cmp(cryptoCapacity) != 0 {
			t.Fatalf("capacity changed: plain %s crypto %s", plainCapacity.String(), cryptoCapacity.String())
		}
	}
}

type cryptographicVectorFile struct {
	FormatVersion int    `json:"format_version"`
	Suite         string `json:"suite"`
	Algorithm     string `json:"algorithm"`
	Vectors       []struct {
		Name           string `json:"name"`
		MasterSeedHex  string `json:"master_seed_hex"`
		Alphabet       string `json:"alphabet"`
		MinLength      int    `json:"min_length"`
		MaxLength      int    `json:"max_length"`
		Enhanced       bool   `json:"enhanced"`
		Checksum       bool   `json:"checksum"`
		Readability    bool   `json:"readability"`
		ReadabilityMax int    `json:"readability_max_consecutive_same"`
		DomainBits     int    `json:"domain_bits"`
		Capacity       string `json:"capacity"`
		Slots          []struct {
			Slot string `json:"slot"`
			Code string `json:"code"`
		} `json:"slots"`
	} `json:"vectors"`
}

func TestCryptographicV1GoldenVectors(t *testing.T) {
	data, err := os.ReadFile("../testdata/cryptographic_v1_vectors.json")
	if err != nil {
		t.Fatalf("read cryptographic vectors: %v", err)
	}
	var file cryptographicVectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.FormatVersion != FormatVersion {
		t.Fatalf("vector format_version = %d, want %d", file.FormatVersion, FormatVersion)
	}
	if file.Suite != CryptographicSuite || file.Algorithm != CryptographicAlgorithm {
		t.Fatalf("vector suite/algorithm = %q/%q", file.Suite, file.Algorithm)
	}
	if len(file.Vectors) == 0 {
		t.Fatal("cryptographic vectors file is empty")
	}
	for _, vector := range file.Vectors {
		t.Run(vector.Name, func(t *testing.T) {
			master, err := hex.DecodeString(vector.MasterSeedHex)
			if err != nil {
				t.Fatal(err)
			}
			options := Options{
				Alphabet:      vector.Alphabet,
				MinLength:     vector.MinLength,
				MaxLength:     vector.MaxLength,
				Enhanced:      vector.Enhanced,
				Cryptographic: true,
			}
			if vector.Checksum {
				options.Checksum = &ChecksumOptions{Enabled: true, Version: ChecksumVersion1}
			}
			if vector.Readability {
				options.Readability = &ReadabilityOptions{
					Enabled:               true,
					MaxConsecutiveSame:    vector.ReadabilityMax,
					CheckChecksumBoundary: vector.Enhanced,
				}
			}
			structured, err := StructureSeedFromMasterSeed(master, options)
			if err != nil {
				t.Fatal(err)
			}
			generator, err := structured.Generator()
			if err != nil {
				t.Fatal(err)
			}
			if generator.Format().CryptographicDomainBits != vector.DomainBits {
				t.Fatalf("domain bits = %d, want %d", generator.Format().CryptographicDomainBits, vector.DomainBits)
			}
			if generator.TotalSlotsBig().String() != vector.Capacity {
				t.Fatalf("capacity = %s, want %s", generator.TotalSlotsBig().String(), vector.Capacity)
			}
			for _, entry := range vector.Slots {
				slot, ok := new(big.Int).SetString(entry.Slot, 10)
				if !ok {
					t.Fatalf("bad slot %q", entry.Slot)
				}
				code, err := generator.EncodeSlotBig(slot)
				if err != nil {
					t.Fatalf("EncodeSlotBig(%s): %v", entry.Slot, err)
				}
				if code != entry.Code {
					t.Fatalf("EncodeSlotBig(%s) = %q, want %q", entry.Slot, code, entry.Code)
				}
				decoded, err := generator.DecodeSlotBig(code)
				if err != nil || decoded.Cmp(slot) != 0 {
					t.Fatalf("DecodeSlotBig(%q) = %s, %v; want %s", code, decoded.String(), err, entry.Slot)
				}
			}
		})
	}
}

func TestCryptographicStructuredSeedJSONShape(t *testing.T) {
	structured, err := GenerateStructuredSeed(Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(structured.SpecialIdentifier(), "HIDSEED") {
		t.Fatalf("special identifier = %q", structured.SpecialIdentifier())
	}
	config, err := CanonicalStructuredConfig(Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	if config.Features.Cryptographic == nil || config.Features.Cryptographic.Suite != CryptographicSuite {
		t.Fatalf("canonical config cryptographic = %+v", config.Features.Cryptographic)
	}
}

func TestPublicCryptographicSamplingAndOneShot(t *testing.T) {
	options := Options{Cryptographic: true}
	structured, err := StructureSeed("00112233445566778899aabbccddeeff", options)
	if err != nil {
		t.Fatal(err)
	}
	seedText := structured.String()
	generator, err := NewWithOptions(seedText, options)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]struct{}, 300)
	for slot := int64(1); slot <= 300; slot++ {
		code, err := EncodeWithOptions(seedText, Options{}, slot)
		if err != nil {
			t.Fatalf("one-shot encode %d: %v", slot, err)
		}
		if _, duplicate := seen[code]; duplicate {
			t.Fatalf("duplicate code %q", code)
		}
		seen[code] = struct{}{}
		direct, err := generator.EncodeSlot(slot)
		if err != nil || direct != code {
			t.Fatalf("generator/direct mismatch at %d: %q vs %q (%v)", slot, direct, code, err)
		}
		decoded, err := DecodeWithOptions(seedText, Options{}, code)
		if err != nil || decoded != slot {
			t.Fatalf("one-shot decode %q = %d, %v", code, decoded, err)
		}
	}
	validator, err := NewValidatorWithOptions(seedText, options)
	if err != nil {
		t.Fatal(err)
	}
	if slot, err := validator.Validate(EncodeSlotMust(t, generator, 42)); err != nil || slot != 42 {
		t.Fatalf("validator = %d, %v", slot, err)
	}
	parsed, err := ParseFeatureSettingsJSON(`{"cryptographic":true}`)
	if err != nil || !parsed.Cryptographic {
		t.Fatalf("ParseFeatureSettingsJSON = %+v, %v", parsed, err)
	}
}

func EncodeSlotMust(t *testing.T, generator *Generator, slot int64) string {
	t.Helper()
	code, err := generator.EncodeSlot(slot)
	if err != nil {
		t.Fatalf("EncodeSlot(%d): %v", slot, err)
	}
	return code
}
