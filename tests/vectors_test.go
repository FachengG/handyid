package handyid_test

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	. "github.com/FachengG/handyid"
)

// Slots are stored as decimal strings so the JSON contract stays lossless in
// JavaScript, where integers above 2^53 cannot be represented exactly.
type vectorFile struct {
	FormatVersion int    `json:"format_version"`
	Alphabet      string `json:"alphabet"`
	MinLength     int    `json:"min_length"`
	MaxLength     int    `json:"max_length"`
	TotalSlots    string `json:"total_slots"`
	Vectors       []struct {
		Name     string `json:"name"`
		Seed     string `json:"seed"`
		Alphabet string `json:"alphabet"`
		Slots    []struct {
			Slot string `json:"slot"`
			Code string `json:"code"`
		} `json:"slots"`
	} `json:"vectors"`
}

// TestFormatV1GoldenVectors locks format v1 against testdata/format_v1_vectors.json.
// The same file is the cross-language contract for C/WASM/CLI bindings and for
// other independent implementations. Regenerating the vectors
// is only allowed as part of a new FormatVersion.
func TestFormatV1GoldenVectors(t *testing.T) {
	data, err := os.ReadFile("../testdata/format_v1_vectors.json")
	if err != nil {
		t.Fatalf("read golden vectors: %v", err)
	}
	var file vectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("parse golden vectors: %v", err)
	}
	if file.FormatVersion != FormatVersion {
		t.Fatalf("vector format_version = %d, want %d", file.FormatVersion, FormatVersion)
	}
	if file.Alphabet != BaseAlphabet {
		t.Fatalf("vector alphabet = %q, want %q", file.Alphabet, BaseAlphabet)
	}
	if file.MinLength != MinLength || file.MaxLength != MaxLength {
		t.Fatalf("vector lengths = %d..%d, want %d..%d", file.MinLength, file.MaxLength, MinLength, MaxLength)
	}
	if file.TotalSlots != strconv.FormatInt(TotalSlots, 10) {
		t.Fatalf("vector total_slots = %q, want %d", file.TotalSlots, TotalSlots)
	}
	if len(file.Vectors) == 0 {
		t.Fatal("golden vectors file is empty")
	}
	for _, vector := range file.Vectors {
		t.Run(vector.Name, func(t *testing.T) {
			generator, err := NewChecked(vector.Seed)
			if err != nil {
				t.Fatalf("NewChecked(%q): %v", vector.Seed, err)
			}
			if generator.Alphabet() != vector.Alphabet {
				t.Fatalf("alphabet = %q, want %q", generator.Alphabet(), vector.Alphabet)
			}
			validator := generator.Validator()
			for _, entry := range vector.Slots {
				slotValue, err := strconv.ParseInt(entry.Slot, 10, 64)
				if err != nil {
					t.Fatalf("parse vector slot %q: %v", entry.Slot, err)
				}
				code, err := generator.EncodeSlot(slotValue)
				if err != nil {
					t.Fatalf("EncodeSlot(%d): %v", slotValue, err)
				}
				if code != entry.Code {
					t.Fatalf("EncodeSlot(%d) = %q, want %q", slotValue, code, entry.Code)
				}
				slot, err := generator.DecodeSlot(entry.Code)
				if err != nil || slot != slotValue {
					t.Fatalf("DecodeSlot(%q) = %d, %v; want %d, nil", entry.Code, slot, err, slotValue)
				}
				oneShotCode, err := Encode(vector.Seed, slotValue)
				if err != nil || oneShotCode != entry.Code {
					t.Fatalf("Encode(%q, %d) = %q, %v; want %q", vector.Seed, slotValue, oneShotCode, err, entry.Code)
				}
				oneShotSlot, err := Decode(vector.Seed, entry.Code)
				if err != nil || oneShotSlot != slotValue {
					t.Fatalf("Decode(%q, %q) = %d, %v; want %d", vector.Seed, entry.Code, oneShotSlot, err, slotValue)
				}
				if !validator.Valid(entry.Code) {
					t.Fatalf("validator.Valid(%q) = false", entry.Code)
				}
				normalized, slot, err := validator.ValidateInput(" \t" + entry.Code + "\n")
				if err != nil || normalized != entry.Code || slot != slotValue {
					t.Fatalf("ValidateInput(%q) = %q, %d, %v; want %q, %d, nil",
						" \t"+entry.Code+"\n", normalized, slot, err, entry.Code, slotValue)
				}
			}
		})
	}
}
