package handyid

import (
	"fmt"
	"sort"
)

// CorrectionStatus is the machine-readable outcome of [SuggestCorrections].
type CorrectionStatus string

const (
	// CorrectionValid means the input already passes the configured checks.
	CorrectionValid CorrectionStatus = "VALID"
	// CorrectionNoCandidate means the input was well-formed but no candidate
	// passed.
	CorrectionNoCandidate CorrectionStatus = "NO_CANDIDATE"
	// CorrectionUniqueCandidate means exactly one candidate passed.
	CorrectionUniqueCandidate CorrectionStatus = "UNIQUE_CANDIDATE"
	// CorrectionMultipleCandidates means more than one candidate passed;
	// callers must not pick one automatically.
	CorrectionMultipleCandidates CorrectionStatus = "MULTIPLE_CANDIDATES"
	// CorrectionInvalidLength means the input length is outside the allowed
	// bounds and no expected length enabled insertion/deletion recovery.
	CorrectionInvalidLength CorrectionStatus = "INVALID_LENGTH"
	// CorrectionInvalidCharacter means the input contains a character outside
	// the alphabet and no substitution candidate passed.
	CorrectionInvalidCharacter CorrectionStatus = "INVALID_CHARACTER"
)

// Candidate source operation names returned in CorrectionCandidate.Operation.
const (
	CorrectionOpSubstitution    = "substitution"
	CorrectionOpAdjacentSwap    = "adjacent_swap"
	CorrectionOpNonAdjacentSwap = "non_adjacent_swap"
	CorrectionOpInsertion       = "insertion"
	CorrectionOpDeletion        = "deletion"
)

// CorrectionOptions configures [SuggestCorrections]. The embedded Options
// selects alphabet, length bounds, and optional checksum/readability features.
// ExpectedLength, when non-zero, tells the suggester what total code length
// the caller expects, enabling one-character insertion (len+1) or deletion
// (len-1) candidates. Without ExpectedLength, insertion/deletion are never
// guessed.
type CorrectionOptions struct {
	Options
	ExpectedLength     int
	IncludeNonAdjacent bool
}

// CorrectionCandidate is one checksum/readability-valid code near the input.
type CorrectionCandidate struct {
	Code           string `json:"code"`
	Operation      string `json:"operation"`
	Position       int    `json:"position,omitempty"`        // 1-based edited position
	TargetPosition int    `json:"target_position,omitempty"` // 1-based second position for swaps
	Character      string `json:"character,omitempty"`       // inserted/replacement symbol
}

// CorrectionResult is the complete, deterministic suggestion result.
type CorrectionResult struct {
	Input             string                `json:"input"`
	Status            CorrectionStatus      `json:"status"`
	Candidates        []CorrectionCandidate `json:"candidates"`
	Count             int                   `json:"count"`
	Unique            bool                  `json:"unique"`
	ChecksumValidated bool                  `json:"checksum_validated"`
}

type correctionContext struct {
	config        *featureConfig
	alphabet      string
	minLength     int
	maxLength     int
	checksumOn    bool
	readabilityOn bool
}

// newCorrectionContext resolves Options for suggestion validation, including
// the original feature-disabled v1 configuration.
func newCorrectionContext(options Options) (*correctionContext, error) {
	if featureOptionsEnabled(options) {
		config, minLength, maxLength, _, err := buildFeatureConfig(options)
		if err != nil {
			return nil, err
		}
		alphabet := options.Alphabet
		if alphabet == "" {
			alphabet = BaseAlphabet
		}
		return &correctionContext{
			config:        config,
			alphabet:      alphabet,
			minLength:     minLength,
			maxLength:     maxLength,
			checksumOn:    config.checksumEnabled,
			readabilityOn: config.readability != nil,
		}, nil
	}
	minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
	if err != nil {
		return nil, err
	}
	alphabet, _, _, err := validateAlphabet(options.Alphabet, minLength, maxLength)
	if err != nil {
		return nil, err
	}
	return &correctionContext{
		alphabet:  alphabet,
		minLength: minLength,
		maxLength: maxLength,
	}, nil
}

func (c *correctionContext) valid(code string) bool {
	if len(code) < c.minLength || len(code) > c.maxLength {
		return false
	}
	for i := 0; i < len(code); i++ {
		if alphabetIndex(c.alphabet, code[i]) < 0 {
			return false
		}
	}
	if c.config == nil {
		return true
	}
	var data string
	var checksumByte byte
	if c.checksumOn {
		if !c.config.checksum.verify([]byte(code)) {
			return false
		}
		data = code[:len(code)-1]
		checksumByte = code[len(code)-1]
	} else {
		data = code
	}
	if c.readabilityOn {
		if err := c.config.readability.check([]byte(data), checksumByte); err != nil {
			return false
		}
	}
	return true
}

type candidateKey struct {
	operation int
	position  int
	target    int
	character string
	code      string
}

func operationRank(op string) int {
	switch op {
	case CorrectionOpSubstitution:
		return 0
	case CorrectionOpAdjacentSwap:
		return 1
	case CorrectionOpNonAdjacentSwap:
		return 2
	case CorrectionOpInsertion:
		return 3
	case CorrectionOpDeletion:
		return 4
	default:
		return 5
	}
}

// SuggestCorrections returns candidate codes near input. It is never invoked
// automatically by Encode or Decode and never modifies input.
//
// Supported generation:
//   - single-character substitution (L × (base-1) candidates),
//   - adjacent character swap (L-1 candidates),
//   - non-adjacent swap when IncludeNonAdjacent is true (heuristic, labeled
//     non_adjacent_swap),
//   - one-character insertion/deletion only when ExpectedLength explicitly
//     names a valid length differing by one.
//
// A candidate must satisfy the configured length, alphabet, and any enabled
// checksum and readability rules. When checksum is disabled, candidates
// cannot be checksum-verified; Result.ChecksumValidated is false.
// Candidates are deduplicated and sorted deterministically by operation,
// position, target position, character, then code.
func SuggestCorrections(input string, options CorrectionOptions) (CorrectionResult, error) {
	context, err := newCorrectionContext(options.Options)
	if err != nil {
		return CorrectionResult{Input: input}, err
	}
	result := CorrectionResult{
		Input:             input,
		Candidates:        []CorrectionCandidate{},
		ChecksumValidated: context.checksumOn,
	}
	minLength := context.minLength
	maxLength := context.maxLength
	alphabet := context.alphabet
	lengthValid := len(input) >= minLength && len(input) <= maxLength

	hasInvalidChar := false
	for i := 0; i < len(input); i++ {
		if alphabetIndex(alphabet, input[i]) < 0 {
			hasInvalidChar = true
			break
		}
	}
	if lengthValid && !hasInvalidChar && context.valid(input) {
		result.Status = CorrectionValid
		return result, nil
	}

	expected := options.ExpectedLength
	if expected < 0 || (expected != 0 && (expected < minLength || expected > maxLength)) {
		return result, fmt.Errorf("%w: expected length %d is outside the allowed range %d..%d",
			ErrInvalidLength, expected, minLength, maxLength)
	}

	seen := make(map[string]struct{})
	keys := make([]candidateKey, 0)
	add := func(code, operation string, position, target int, character string) {
		if _, exists := seen[code]; exists {
			return
		}
		if !context.valid(code) {
			return
		}
		seen[code] = struct{}{}
		keys = append(keys, candidateKey{
			operation: operationRank(operation),
			position:  position,
			target:    target,
			character: character,
			code:      code,
		})
	}

	if lengthValid {
		buf := []byte(input)
		for i := 0; i < len(buf); i++ {
			original := buf[i]
			for j := 0; j < len(alphabet); j++ {
				ch := alphabet[j]
				if ch == original {
					continue
				}
				buf[i] = ch
				add(string(buf), CorrectionOpSubstitution, i+1, 0, string(ch))
			}
			buf[i] = original
		}
		for i := 0; i+1 < len(buf); i++ {
			if buf[i] == buf[i+1] {
				continue
			}
			buf[i], buf[i+1] = buf[i+1], buf[i]
			add(string(buf), CorrectionOpAdjacentSwap, i+1, i+2, "")
			buf[i], buf[i+1] = buf[i+1], buf[i]
		}
		if options.IncludeNonAdjacent {
			for i := 0; i < len(buf); i++ {
				for j := i + 2; j < len(buf); j++ {
					if buf[i] == buf[j] {
						continue
					}
					buf[i], buf[j] = buf[j], buf[i]
					add(string(buf), CorrectionOpNonAdjacentSwap, i+1, j+1, "")
					buf[i], buf[j] = buf[j], buf[i]
				}
			}
		}
	}

	if expected != 0 {
		switch {
		case expected == len(input)+1:
			for pos := 0; pos <= len(input); pos++ {
				for j := 0; j < len(alphabet); j++ {
					ch := alphabet[j]
					buf := make([]byte, len(input)+1)
					copy(buf[:pos], input[:pos])
					buf[pos] = ch
					copy(buf[pos+1:], input[pos:])
					add(string(buf), CorrectionOpInsertion, pos+1, 0, string(ch))
				}
			}
		case expected == len(input)-1:
			if len(input) > 0 {
				for pos := 0; pos < len(input); pos++ {
					buf := make([]byte, len(input)-1)
					copy(buf[:pos], input[:pos])
					copy(buf[pos:], input[pos+1:])
					add(string(buf), CorrectionOpDeletion, pos+1, 0, "")
				}
			}
		}
	}

	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.operation != b.operation {
			return a.operation < b.operation
		}
		if a.position != b.position {
			return a.position < b.position
		}
		if a.target != b.target {
			return a.target < b.target
		}
		if a.character != b.character {
			return a.character < b.character
		}
		return a.code < b.code
	})

	rankToName := []string{
		CorrectionOpSubstitution,
		CorrectionOpAdjacentSwap,
		CorrectionOpNonAdjacentSwap,
		CorrectionOpInsertion,
		CorrectionOpDeletion,
	}
	for _, key := range keys {
		op := "unknown"
		if key.operation >= 0 && key.operation < len(rankToName) {
			op = rankToName[key.operation]
		}
		result.Candidates = append(result.Candidates, CorrectionCandidate{
			Code:           key.code,
			Operation:      op,
			Position:       key.position,
			TargetPosition: key.target,
			Character:      key.character,
		})
	}
	result.Count = len(result.Candidates)
	switch {
	case result.Count == 1:
		result.Status = CorrectionUniqueCandidate
		result.Unique = true
	case result.Count > 1:
		result.Status = CorrectionMultipleCandidates
	default:
		switch {
		case !lengthValid && expected == 0:
			result.Status = CorrectionInvalidLength
		case hasInvalidChar:
			result.Status = CorrectionInvalidCharacter
		default:
			result.Status = CorrectionNoCandidate
		}
	}
	return result, nil
}
