package handyid_test

import (
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"

	. "github.com/FachengG/handyid"
)

type featureVectorFile struct {
	FormatVersion   int `json:"format_version"`
	ChecksumVersion int `json:"checksum_version"`
	Alphabet        string
	EnhancedProfile struct {
		MinLength       int               `json:"min_length"`
		MaxLength       int               `json:"max_length"`
		WidthCapacities map[string]string `json:"width_capacities"`
		TotalSlots      string            `json:"total_slots"`
	} `json:"enhanced_profile"`
	EnhancedVectors []struct {
		Name  string `json:"name"`
		Seed  string `json:"seed"`
		Slots []struct {
			Slot string `json:"slot"`
			Code string `json:"code"`
		} `json:"slots"`
	} `json:"enhanced_vectors"`
	ValidationCases []struct {
		Name    string `json:"name"`
		Code    string `json:"code"`
		Options struct {
			Enhanced    bool `json:"enhanced"`
			Checksum    bool `json:"checksum"`
			Readability bool `json:"readability"`
			MinLength   int  `json:"minLength"`
			MaxLength   int  `json:"maxLength"`
		} `json:"options"`
		Valid bool   `json:"valid"`
		Kind  string `json:"kind"`
	} `json:"validation_cases"`
}

// TestFormatV1FeatureVectors locks Enhanced segment boundaries, fixed-seed
// Enhanced outputs, and seedless Basic/checksum/Enhanced validation cases
// against testdata/format_v1_feature_vectors.json. Regenerating this file is
// only allowed with a new FormatVersion.
func TestFormatV1FeatureVectors(t *testing.T) {
	data, err := os.ReadFile("../testdata/format_v1_feature_vectors.json")
	if err != nil {
		t.Fatalf("read feature vectors: %v", err)
	}
	var file featureVectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("parse feature vectors: %v", err)
	}
	if file.FormatVersion != FormatVersion || file.Alphabet != BaseAlphabet || file.ChecksumVersion != ChecksumVersion1 {
		t.Fatalf("feature vector header mismatch: %+v", file)
	}
	if file.EnhancedProfile.MinLength != EnhancedMinLength || file.EnhancedProfile.MaxLength != EnhancedMaxLength {
		t.Fatalf("enhanced profile bounds = %d..%d, want %d..%d",
			file.EnhancedProfile.MinLength, file.EnhancedProfile.MaxLength,
			EnhancedMinLength, EnhancedMaxLength)
	}
	wantTotal, ok := new(big.Int).SetString("16024522975128986079", 10)
	if !ok || wantTotal.String() != file.EnhancedProfile.TotalSlots {
		t.Fatalf("enhanced total_slots = %q", file.EnhancedProfile.TotalSlots)
	}
	gotTotal, err := CapacityForOptionsBig(EnhancedOptions())
	if err != nil || gotTotal.String() != file.EnhancedProfile.TotalSlots {
		t.Fatalf("CapacityForOptionsBig(Enhanced) = %v, %v; want %s", gotTotal, err, file.EnhancedProfile.TotalSlots)
	}
	for widthText, want := range file.EnhancedProfile.WidthCapacities {
		width := int(widthText[0] - '0')
		if len(widthText) > 1 {
			width = 10*(int(widthText[0]-'0')) + int(widthText[1]-'0')
		}
		got, err := CapacityAtWidth(EnhancedOptions(), width)
		if err != nil || got.String() != want {
			t.Fatalf("CapacityAtWidth(Enhanced, %s) = %v, %v; want %s", widthText, got, err, want)
		}
	}

	for _, vector := range file.EnhancedVectors {
		generator, err := NewWithOptions(vector.Seed, EnhancedOptions())
		if err != nil {
			t.Fatalf("%s: NewWithOptions: %v", vector.Name, err)
		}
		for _, entry := range vector.Slots {
			slot, ok := new(big.Int).SetString(entry.Slot, 10)
			if !ok {
				t.Fatalf("%s: invalid slot %q", vector.Name, entry.Slot)
			}
			code, err := generator.EncodeSlotBig(slot)
			if err != nil || code != entry.Code {
				t.Fatalf("%s slot %s: EncodeSlotBig = %q, %v; want %q", vector.Name, entry.Slot, code, err, entry.Code)
			}
			decoded, err := generator.DecodeSlotBig(entry.Code)
			if err != nil || decoded.Cmp(slot) != 0 {
				t.Fatalf("%s code %s: DecodeSlotBig = %v, %v; want %s", vector.Name, entry.Code, decoded, err, entry.Slot)
			}
		}
	}

	for _, test := range file.ValidationCases {
		options := Options{
			Enhanced:  test.Options.Enhanced,
			MinLength: test.Options.MinLength,
			MaxLength: test.Options.MaxLength,
		}
		if test.Options.Checksum {
			options.Checksum = &ChecksumOptions{Enabled: true}
		}
		if test.Options.Readability {
			options.Readability = &ReadabilityOptions{Enabled: true}
		}
		_, err := ValidateCode(test.Code, options)
		if test.Valid && err != nil {
			t.Errorf("%s (%q): ValidateCode error = %v, want valid", test.Name, test.Code, err)
		}
		if test.Valid {
			continue
		}
		if err == nil {
			t.Errorf("%s (%q): ValidateCode succeeded, want %s error", test.Name, test.Code, test.Kind)
			continue
		}
		var codeErr *CodeError
		if !errors.As(err, &codeErr) {
			t.Errorf("%s (%q): error type = %T, want *CodeError (%v)", test.Name, test.Code, err, err)
			continue
		}
		if codeErr.Kind != test.Kind {
			t.Errorf("%s (%q): CodeError.Kind = %q, want %q", test.Name, test.Code, codeErr.Kind, test.Kind)
		}
	}
}
