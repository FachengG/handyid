package handyid

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// ProfileSchemaVersionV1 is the current local profile JSON schema version.
// Readers accept an absent schema_version as 1 and reject newer schema
// versions explicitly so future evolution cannot be silently misread.
// Unknown JSON fields within a known schema version are ignored for additive
// forward compatibility.
const ProfileSchemaVersionV1 = 1

// SeedProfile describes one local seed profile. KeyID is a local label used
// to select the profile explicitly; it is not a secret and is never embedded
// in identifiers. Seed is the caller-owned seed used to derive format v1
// codes (plus explicitly enabled optional features).
//
// FormatVersion is always 1 in the current release; future format changes
// will introduce a new value so historical profiles fail explicitly instead
// of being decoded with the wrong algorithm.
type SeedProfile struct {
	KeyID         string              `json:"key_id"`
	FormatVersion int                 `json:"format_version"`
	Seed          string              `json:"seed"`
	Alphabet      string              `json:"alphabet,omitempty"`
	MinLength     int                 `json:"min_length,omitempty"`
	MaxLength     int                 `json:"max_length,omitempty"`
	Checksum      *ChecksumOptions    `json:"checksum,omitempty"`
	Readability   *ReadabilityOptions `json:"readability,omitempty"`
	Cryptographic bool                `json:"cryptographic,omitempty"`
}

// ProfileFile is the on-disk JSON schema for local seed profiles.
type ProfileFile struct {
	SchemaVersion int           `json:"schema_version,omitempty"`
	ActiveKeyID   string        `json:"active_key_id"`
	Profiles      []SeedProfile `json:"profiles"`
}

// ProfileStore is an immutable, validated set of local seed profiles loaded
// from a local JSON file. It is safe for concurrent use. Errors never include
// seed material.
type ProfileStore struct {
	activeKeyID string
	profiles    []SeedProfile
	byKeyID     map[string]int
}

// LoadSeedProfiles reads and validates a local JSON seed profile file.
func LoadSeedProfiles(path string) (*ProfileStore, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: open profile file %s: %s", ErrInvalidProfile, path, err.Error())
	}
	defer func() { _ = file.Close() }()
	return LoadSeedProfilesReader(file)
}

// LoadSeedProfilesReader reads and validates a JSON profile document from r.
func LoadSeedProfilesReader(r io.Reader) (*ProfileStore, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: read profile data: %s", ErrInvalidProfile, err.Error())
	}
	return ParseSeedProfiles(data)
}

// ParseSeedProfiles parses and validates a JSON profile document.
func ParseSeedProfiles(data []byte) (*ProfileStore, error) {
	var file ProfileFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%w: parse profile JSON: %s", ErrInvalidProfile, err.Error())
	}
	if file.SchemaVersion != 0 && file.SchemaVersion != ProfileSchemaVersionV1 {
		return nil, fmt.Errorf("%w: unsupported profile schema_version %d (supported: %d)",
			ErrInvalidProfile, file.SchemaVersion, ProfileSchemaVersionV1)
	}
	if len(file.Profiles) == 0 {
		return nil, fmt.Errorf("%w: profile file contains no profiles", ErrInvalidProfile)
	}
	store := &ProfileStore{
		activeKeyID: file.ActiveKeyID,
		profiles:    make([]SeedProfile, 0, len(file.Profiles)),
		byKeyID:     make(map[string]int, len(file.Profiles)),
	}
	for i, profile := range file.Profiles {
		if err := validateSeedProfile(profile); err != nil {
			return nil, err
		}
		if _, exists := store.byKeyID[profile.KeyID]; exists {
			return nil, fmt.Errorf("%w: duplicate key_id %q", ErrInvalidProfile, profile.KeyID)
		}
		store.byKeyID[profile.KeyID] = i
		store.profiles = append(store.profiles, cloneSeedProfile(profile))
	}
	if store.activeKeyID != "" {
		if _, ok := store.byKeyID[store.activeKeyID]; !ok {
			return nil, fmt.Errorf("%w: active_key_id %q is not defined in profiles",
				ErrInvalidProfile, store.activeKeyID)
		}
	}
	return store, nil
}

func cloneSeedProfile(profile SeedProfile) SeedProfile {
	cloned := profile
	if profile.Checksum != nil {
		value := *profile.Checksum
		cloned.Checksum = &value
	}
	if profile.Readability != nil {
		value := profile.Readability.clone()
		cloned.Readability = &value
	}
	return cloned
}

func (p SeedProfile) options() Options {
	options := Options{
		Alphabet:      p.Alphabet,
		MinLength:     p.MinLength,
		MaxLength:     p.MaxLength,
		Cryptographic: p.Cryptographic,
	}
	if p.Checksum != nil && p.Checksum.Enabled {
		value := *p.Checksum
		options.Checksum = &value
	}
	if p.Readability != nil && p.Readability.Enabled {
		value := p.Readability.clone()
		options.Readability = &value
	}
	return options
}

// validateSeedProfile verifies a single profile without exposing its seed in
// any error message.
func validateSeedProfile(profile SeedProfile) error {
	if profile.KeyID == "" {
		return fmt.Errorf("%w: profile key_id is required", ErrInvalidProfile)
	}
	if profile.Seed == "" || ValidateSeed(profile.Seed) != nil {
		return fmt.Errorf("%w: profile %q has an invalid seed", ErrInvalidProfile, profile.KeyID)
	}
	if profile.FormatVersion != FormatVersion {
		return fmt.Errorf("%w: profile %q format_version %d (supported: %d)",
			ErrUnknownFormatVersion, profile.KeyID, profile.FormatVersion, FormatVersion)
	}
	if _, err := NewWithOptions(profile.Seed, profile.options()); err != nil {
		return fmt.Errorf("%w: profile %q: %s", ErrInvalidProfile, profile.KeyID, err.Error())
	}
	return nil
}

// ActiveKeyID returns the configured active key ID (possibly empty).
func (s *ProfileStore) ActiveKeyID() string { return s.activeKeyID }

// Profiles returns a copy of all profiles.
func (s *ProfileStore) Profiles() []SeedProfile {
	out := make([]SeedProfile, len(s.profiles))
	for i, profile := range s.profiles {
		out[i] = cloneSeedProfile(profile)
	}
	return out
}

// GetSeedProfile returns the profile with keyID. An empty key ID returns
// [ErrProfileRequired]; an unknown key ID returns [ErrUnknownKeyID].
func (s *ProfileStore) GetSeedProfile(keyID string) (SeedProfile, error) {
	if s == nil {
		return SeedProfile{}, ErrInvalidProfile
	}
	if keyID == "" {
		return SeedProfile{}, ErrProfileRequired
	}
	index, ok := s.byKeyID[keyID]
	if !ok {
		return SeedProfile{}, fmt.Errorf("%w: %q", ErrUnknownKeyID, keyID)
	}
	return cloneSeedProfile(s.profiles[index]), nil
}

// GetProfileByKeyID is an alias for [ProfileStore.GetSeedProfile].
func (s *ProfileStore) GetProfileByKeyID(keyID string) (SeedProfile, error) {
	return s.GetSeedProfile(keyID)
}

// EncodeWithKeyID encodes a 1-based slot using the profile explicitly
// selected by keyID and its configured optional features.
func (s *ProfileStore) EncodeWithKeyID(keyID string, slot int64) (string, error) {
	profile, err := s.GetSeedProfile(keyID)
	if err != nil {
		return "", err
	}
	generator, err := NewWithOptions(profile.Seed, profile.options())
	if err != nil {
		return "", err
	}
	return generator.EncodeSlot(slot)
}

// DecodeWithKeyID decodes code using the profile explicitly selected by
// keyID. It never guesses a seed or tries other profiles. For a profile with
// checksum enabled, checksum validation runs before the data mapping is
// inverted.
func (s *ProfileStore) DecodeWithKeyID(keyID, code string) (int64, error) {
	profile, err := s.GetSeedProfile(keyID)
	if err != nil {
		return 0, err
	}
	return s.decodeProfile(profile, code)
}

// DecodeWithFormatVersion decodes code after checking that the explicitly
// requested formatVersion equals the profile's format_version (currently 1).
func (s *ProfileStore) DecodeWithFormatVersion(formatVersion int, keyID, code string) (int64, error) {
	if formatVersion != FormatVersion {
		return 0, fmt.Errorf("%w: %d", ErrUnknownFormatVersion, formatVersion)
	}
	profile, err := s.GetSeedProfile(keyID)
	if err != nil {
		return 0, err
	}
	if profile.FormatVersion != formatVersion {
		return 0, fmt.Errorf("%w: profile %q is format v%d, requested v%d",
			ErrInvalidProfile, keyID, profile.FormatVersion, formatVersion)
	}
	return s.decodeProfile(profile, code)
}

func (s *ProfileStore) decodeProfile(profile SeedProfile, code string) (int64, error) {
	generator, err := NewWithOptions(profile.Seed, profile.options())
	if err != nil {
		return 0, err
	}
	return generator.DecodeSlot(code)
}

// OptionsForProfile returns the validated Options for an explicitly selected
// key ID. It is useful for seedless validation and correction suggestions.
func (s *ProfileStore) OptionsForProfile(keyID string) (Options, error) {
	profile, err := s.GetSeedProfile(keyID)
	if err != nil {
		return Options{}, err
	}
	return profile.options(), nil
}
