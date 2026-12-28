package handyid

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strconv"
)

// ReadabilityOptions configures the optional Readability Optimization
// feature. It is disabled by default. When disabled, no filtering or mapping
// change is applied and HandyID behaves exactly like the original format v1.
//
// When Enabled is true, readability rules constrain the complete final
// generated ID (the Data plus the checksum character when checksum is enabled;
// without checksum the final ID is just the Data):
//   - MaxConsecutiveSame limits consecutive identical characters in the whole
//     final ID (0 selects the default 2, so "RRR" is rejected while "RR" is
//     allowed; set 1 to reject "RR" as well).
//   - MaxTotalOccurrencesPerCharacter limits how often one character may
//     appear in the whole final ID, including the checksum character (0 =
//     unlimited).
//   - ForbiddenPatterns lists substrings that must not appear anywhere in the
//     whole final ID, including across the Data/Checksum boundary.
//   - CheckChecksumBoundary is always effective whenever checksum is enabled:
//     all readability checks cover the whole final ID, including the trailing
//     checksum character. The option field remains for compatibility and to
//     reject an explicit true when checksum is disabled.
//
// Readability uses a deterministic rank/unrank mapping over the constrained
// final-ID space. The mapping is a bijection over valid final IDs: invalid
// candidates (for example adjacent identical characters, forbidden patterns
// crossing into the checksum, or occurrence overflows caused by the checksum)
// are skipped in order and never emitted. It never edits or replaces
// characters after encoding. Enabling readability can reduce capacity.
type ReadabilityOptions struct {
	Enabled                         bool     `json:"enabled,omitempty"`
	MaxConsecutiveSame              int      `json:"max_consecutive_same,omitempty"`
	MaxTotalOccurrencesPerCharacter int      `json:"max_total_occurrences_per_character,omitempty"`
	ForbiddenPatterns               []string `json:"forbidden_patterns,omitempty"`
	CheckChecksumBoundary           bool     `json:"check_checksum_boundary,omitempty"`
}

func (o ReadabilityOptions) clone() ReadabilityOptions {
	copied := o
	if len(o.ForbiddenPatterns) > 0 {
		copied.ForbiddenPatterns = append([]string(nil), o.ForbiddenPatterns...)
	} else {
		copied.ForbiddenPatterns = nil
	}
	return copied
}

// readabilityAC is an Aho-Corasick automaton over raw alphabet symbol indices
// (0..base-1) that rejects any Data string containing a forbidden pattern.
type readabilityAC struct {
	base     int
	next     [][]int
	terminal []bool
}

func newACRow(base int) []int {
	row := make([]int, base)
	for i := range row {
		row[i] = -1
	}
	return row
}

func buildReadabilityAC(patterns []string, rawIndex *[256]int16, base int) (*readabilityAC, error) {
	ac := &readabilityAC{
		base:     base,
		next:     [][]int{newACRow(base)},
		terminal: []bool{false},
	}
	for _, pattern := range patterns {
		if pattern == "" {
			return nil, fmt.Errorf("%w: forbidden pattern must not be empty", ErrInvalidReadability)
		}
		node := 0
		for i := 0; i < len(pattern); i++ {
			idx := int(rawIndex[pattern[i]])
			if idx < 0 {
				return nil, fmt.Errorf("%w: forbidden pattern %q contains character %q outside the alphabet",
					ErrInvalidReadability, pattern, pattern[i])
			}
			nextNode := ac.next[node][idx]
			if nextNode == -1 {
				nextNode = len(ac.next)
				ac.next[node][idx] = nextNode
				ac.next = append(ac.next, newACRow(base))
				ac.terminal = append(ac.terminal, false)
			}
			node = nextNode
		}
		ac.terminal[node] = true
	}
	fail := make([]int, len(ac.next))
	queue := make([]int, 0, len(ac.next))
	for c := 0; c < base; c++ {
		child := ac.next[0][c]
		if child == -1 {
			ac.next[0][c] = 0
		} else {
			fail[child] = 0
			queue = append(queue, child)
		}
	}
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		if ac.terminal[fail[node]] {
			ac.terminal[node] = true
		}
		for c := 0; c < base; c++ {
			child := ac.next[node][c]
			if child == -1 {
				ac.next[node][c] = ac.next[fail[node]][c]
			} else {
				fail[child] = ac.next[fail[node]][c]
				queue = append(queue, child)
			}
		}
	}
	return ac, nil
}

// readabilityDPKey is the complete finite-state key for general constrained
// counting. counts is a byte string of per-symbol usage counts included when
// MaxTotalOccurrencesPerCharacter is active.
type readabilityDPKey struct {
	rem           int
	lastRaw       int
	runLen        int
	acState       int
	checksumState int
	counts        string
}

// compressedKey is the symmetric state used when only consecutive-repeat and
// per-character occurrence limits apply (no forbidden patterns, no boundary
// check). hist[c] is the number of characters other than the last one with c
// remaining uses; lastCap is the remaining uses of the last character.
type compressedKey struct {
	rem     int
	lastCap int
	runLen  int
	hist    string
}

type readabilityPlan struct {
	options                  ReadabilityOptions
	alphabet                 string
	base                     int
	rawIndex                 [256]int16
	maxConsecutive           int
	maxOccurrences           int // 0 = unlimited
	configuredMaxConsecutive int // original limit applied to full final IDs (including signatures)
	configuredMaxOccurrences int // original occurrence limit (0 = unlimited)
	checkBoundary            bool
	table                    *[20][20]byte // non-nil only when checksum feature enabled
	ac                       *readabilityAC
	compressed               bool
	widthCounts              []*big.Int
	total                    *big.Int
	memoGeneral              map[readabilityDPKey]*big.Int
	memoCompressed           map[compressedKey]*big.Int
}

func newReadabilityPlan(options ReadabilityOptions, alphabet string, table *[20][20]byte,
	minDataWidth, maxDataWidth int) (*readabilityPlan, error) {
	if !options.Enabled {
		return nil, nil
	}
	maxConsecutive := options.MaxConsecutiveSame
	if maxConsecutive == 0 {
		maxConsecutive = 2
	}
	if maxConsecutive < 1 {
		return nil, fmt.Errorf("%w: max_consecutive_same must be >= 1 (got %d)",
			ErrInvalidReadability, options.MaxConsecutiveSame)
	}
	configuredMaxConsecutive := maxConsecutive
	if maxConsecutive > maxDataWidth+1 {
		maxConsecutive = maxDataWidth + 1
	}
	// Readability checks constrain the complete final generated ID. Whenever
	// checksum is enabled, every readability rule includes the checksum
	// character, so boundary checking is always effective. The option field
	// remains for compatibility and explicit misuse detection.
	explicitBoundary := options.CheckChecksumBoundary
	if table != nil {
		options.CheckChecksumBoundary = true
	}
	maxOccurrences := options.MaxTotalOccurrencesPerCharacter
	if maxOccurrences < 0 {
		return nil, fmt.Errorf("%w: max_total_occurrences_per_character must be >= 0 (got %d)",
			ErrInvalidReadability, maxOccurrences)
	}
	configuredMaxOccurrences := maxOccurrences
	if configuredMaxOccurrences > maxDataWidth+1+MaxIDSignatureLength {
		configuredMaxOccurrences = 0 // cannot bind even with a maximum-length signature
	}
	maxFinalWidth := maxDataWidth
	if table != nil {
		maxFinalWidth++
	}
	if maxOccurrences > maxFinalWidth {
		maxOccurrences = 0 // never binds on the unsigned core ID
	}
	if explicitBoundary && table == nil {
		return nil, fmt.Errorf("%w: check_checksum_boundary requires the checksum feature to be enabled",
			ErrInvalidReadability)
	}
	plan := &readabilityPlan{
		options:                  options.clone(),
		alphabet:                 alphabet,
		base:                     len(alphabet),
		maxConsecutive:           maxConsecutive,
		maxOccurrences:           maxOccurrences,
		configuredMaxConsecutive: configuredMaxConsecutive,
		configuredMaxOccurrences: configuredMaxOccurrences,
		checkBoundary:            options.CheckChecksumBoundary,
		table:                    table,
		widthCounts:              make([]*big.Int, maxDataWidth+1),
		total:                    new(big.Int),
		memoGeneral:              make(map[readabilityDPKey]*big.Int),
		memoCompressed:           make(map[compressedKey]*big.Int),
	}
	for i := range plan.rawIndex {
		plan.rawIndex[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		plan.rawIndex[alphabet[i]] = int16(i)
	}
	if len(options.ForbiddenPatterns) > 0 {
		patterns := append([]string(nil), options.ForbiddenPatterns...)
		sort.Strings(patterns)
		deduped := patterns[:0]
		for i, pattern := range patterns {
			if i == 0 || pattern != patterns[i-1] {
				deduped = append(deduped, pattern)
			}
		}
		plan.options.ForbiddenPatterns = append([]string(nil), deduped...)
		ac, err := buildReadabilityAC(deduped, &plan.rawIndex, plan.base)
		if err != nil {
			return nil, err
		}
		plan.ac = ac
	}
	plan.compressed = plan.maxOccurrences > 0 && plan.ac == nil && !plan.checkBoundary
	for width := minDataWidth; width <= maxDataWidth; width++ {
		count := plan.totalCount(width)
		if count.Sign() == 0 {
			return nil, fmt.Errorf("%w: data width %d has zero valid strings",
				ErrReadabilityCapacity, width)
		}
		plan.widthCounts[width] = count
		plan.total.Add(plan.total, count)
	}
	return plan, nil
}

// totalCount returns the number of readability-valid Data strings of width w.
func (p *readabilityPlan) totalCount(width int) *big.Int {
	if width <= 0 {
		return new(big.Int)
	}
	if p.compressed {
		if p.maxOccurrences <= 0 {
			return new(big.Int)
		}
		hist := make([]byte, p.maxOccurrences+1)
		hist[p.maxOccurrences] = byte(p.base - 1)
		sub := p.countCompressed(width-1, p.maxOccurrences-1, 1, string(hist))
		return new(big.Int).Mul(sub, big.NewInt(int64(p.base)))
	}
	checksumState := 0
	if p.checkBoundary {
		checksumState = (width + 1) % p.base
	}
	return p.countGeneral(width, -1, 0, 0, checksumState, make([]byte, p.base))
}

func (p *readabilityPlan) countGeneral(rem, lastRaw, runLen, acState, checksumState int, counts []byte) *big.Int {
	key := readabilityDPKey{
		rem:           rem,
		lastRaw:       lastRaw,
		runLen:        runLen,
		acState:       acState,
		checksumState: checksumState,
	}
	if p.maxOccurrences > 0 {
		key.counts = string(counts)
	}
	if memo, ok := p.memoGeneral[key]; ok {
		return memo
	}
	var result *big.Int
	if rem == 0 {
		valid := true
		if p.checkBoundary {
			checksumRaw := checksumState
			if checksumRaw < 0 || checksumRaw >= p.base {
				valid = false
			}
			if valid && lastRaw == checksumRaw && runLen+1 > p.maxConsecutive {
				valid = false
			}
			if valid && p.maxOccurrences > 0 && int(counts[checksumRaw]) >= p.maxOccurrences {
				valid = false
			}
			if valid && p.ac != nil {
				nextAC := p.ac.next[acState][checksumRaw]
				if p.ac.terminal[nextAC] {
					valid = false
				}
			}
		}
		result = big.NewInt(1)
		if !valid {
			result = new(big.Int)
		}
		p.memoGeneral[key] = result
		return result
	}
	result = new(big.Int)
	var nextCounts []byte
	if p.maxOccurrences > 0 {
		nextCounts = make([]byte, p.base)
	}
	for raw := 0; raw < p.base; raw++ {
		if p.maxOccurrences > 0 && int(counts[raw]) >= p.maxOccurrences {
			continue
		}
		if lastRaw == raw && runLen >= p.maxConsecutive {
			continue
		}
		nextAC := 0
		if p.ac != nil {
			nextAC = p.ac.next[acState][raw]
			if p.ac.terminal[nextAC] {
				continue
			}
		}
		nextChecksum := checksumState
		if p.checkBoundary {
			nextChecksum = int(p.table[checksumState][raw])
		}
		nextRun := 1
		if lastRaw == raw {
			nextRun = runLen + 1
		}
		if p.maxOccurrences > 0 {
			copy(nextCounts, counts)
			nextCounts[raw]++
		}
		sub := p.countGeneral(rem-1, raw, nextRun, nextAC, nextChecksum, nextCounts)
		result.Add(result, sub)
	}
	p.memoGeneral[key] = result
	return result
}

func (p *readabilityPlan) countCompressed(rem, lastCap, runLen int, hist string) *big.Int {
	key := compressedKey{rem: rem, lastCap: lastCap, runLen: runLen, hist: hist}
	if memo, ok := p.memoCompressed[key]; ok {
		return memo
	}
	if rem == 0 {
		one := big.NewInt(1)
		p.memoCompressed[key] = one
		return one
	}
	result := new(big.Int)
	if lastCap > 0 && runLen < p.maxConsecutive {
		result.Add(result, p.countCompressed(rem-1, lastCap-1, runLen+1, hist))
	}
	buckets := []byte(hist)
	for c := 1; c <= p.maxOccurrences; c++ {
		choices := int(buckets[c])
		if choices == 0 {
			continue
		}
		nextHist := append([]byte(nil), buckets...)
		nextHist[c]--
		nextHist[lastCap]++
		sub := p.countCompressed(rem-1, c-1, 1, string(nextHist))
		contribution := new(big.Int).Mul(sub, big.NewInt(int64(choices)))
		result.Add(result, contribution)
	}
	p.memoCompressed[key] = result
	return result
}

// readabilityViolationError carries structured details for a readability rule
// violation while preserving the legacy Error() text and the
// ErrReadabilityViolation sentinel chain. Position is the 1-based byte
// position of the offending character and Character is the offending byte.
type readabilityViolationError struct {
	Position  int
	Character byte
	cause     error
}

func (e *readabilityViolationError) Error() string { return e.cause.Error() }

func (e *readabilityViolationError) Unwrap() error { return e.cause }

func newReadabilityViolation(position int, character byte, format string, args ...interface{}) error {
	return &readabilityViolationError{
		Position:  position,
		Character: character,
		cause:     fmt.Errorf(format, args...),
	}
}

// readabilityViolationDetails extracts the structured position and character
// carried by a readability violation, if present.
func readabilityViolationDetails(err error) (position int, character byte, ok bool) {
	var violation *readabilityViolationError
	if errors.As(err, &violation) {
		return violation.Position, violation.Character, true
	}
	return 0, 0, false
}

// checkWholeIDString verifies an entire generated ID string against every
// configured readability rule using the caller's original limits. This covers
// data, checksum, and any appended signature/tag characters. Violations carry
// the 1-based byte position and offending byte; Position is the position of
// the repeated character for consecutive-repeat violations, the offending
// occurrence for max-occurrence violations, and the end position for
// forbidden patterns.
func (p *readabilityPlan) checkWholeIDString(code string) error {
	if p == nil {
		return nil
	}
	counts := make([]byte, p.base)
	lastRaw := -1
	runLen := 0
	acState := 0
	maxConsecutive := p.configuredMaxConsecutive
	maxOccurrences := p.configuredMaxOccurrences
	for i := 0; i < len(code); i++ {
		ch := code[i]
		raw := int(p.rawIndex[ch])
		if raw < 0 {
			return newReadabilityViolation(i+1, ch,
				"%w: character %q is outside the alphabet", ErrReadabilityViolation, ch)
		}
		if maxOccurrences > 0 && int(counts[raw]) >= maxOccurrences {
			return newReadabilityViolation(i+1, ch,
				"%w: character %q exceeds maximum occurrences %d",
				ErrReadabilityViolation, ch, maxOccurrences)
		}
		if lastRaw == raw {
			if runLen >= maxConsecutive {
				return newReadabilityViolation(i+1, ch,
					"%w: character %q repeats more than %d times consecutively",
					ErrReadabilityViolation, ch, maxConsecutive)
			}
			runLen++
		} else {
			runLen = 1
		}
		lastRaw = raw
		if p.ac != nil {
			acState = p.ac.next[acState][raw]
			if p.ac.terminal[acState] {
				return newReadabilityViolation(i+1, ch,
					"%w: forbidden pattern detected ending at position %d",
					ErrReadabilityViolation, i+1)
			}
		}
		counts[raw]++
	}
	return nil
}

// check verifies the complete final ID (Data plus the checksum character when
// checksum is enabled) against all readability rules. checksum may be 0 when
// checksum is disabled.
func (p *readabilityPlan) check(data []byte, checksum byte) error {
	if p == nil {
		return nil
	}
	if p.checkBoundary {
		full := make([]byte, 0, len(data)+1)
		full = append(full, data...)
		full = append(full, checksum)
		return p.checkWholeIDString(string(full))
	}
	return p.checkWholeIDString(string(data))
}

type readabilityState struct {
	lastRaw       int
	runLen        int
	acState       int
	checksumState int
	counts        []byte
}

func (p *readabilityPlan) initialState(width int) readabilityState {
	st := readabilityState{lastRaw: -1}
	if p.maxOccurrences > 0 {
		st.counts = make([]byte, p.base)
	}
	if p.checkBoundary {
		st.checksumState = (width + 1) % p.base
	}
	return st
}

// candidateCount returns the number of valid completions after placing raw at
// position pos of width, along with the updated prefix state.
func (p *readabilityPlan) candidateCount(width, pos int, st readabilityState, raw int) (*big.Int, readabilityState, bool) {
	if raw < 0 || raw >= p.base {
		return nil, st, false
	}
	if p.maxOccurrences > 0 && int(st.counts[raw]) >= p.maxOccurrences {
		return nil, st, false
	}
	if st.lastRaw == raw && st.runLen >= p.maxConsecutive {
		return nil, st, false
	}
	next := st
	if p.maxOccurrences > 0 {
		next.counts = append([]byte(nil), st.counts...)
		next.counts[raw]++
	}
	if st.lastRaw == raw {
		next.runLen++
	} else {
		next.runLen = 1
	}
	next.lastRaw = raw
	if p.ac != nil {
		next.acState = p.ac.next[st.acState][raw]
		if p.ac.terminal[next.acState] {
			return nil, st, false
		}
	}
	if p.checkBoundary {
		next.checksumState = int(p.table[st.checksumState][raw])
	}
	remAfter := width - pos - 1
	if p.compressed {
		if remAfter == 0 {
			return big.NewInt(1), next, true
		}
		hist := make([]byte, p.maxOccurrences+1)
		for j := 0; j < p.base; j++ {
			if j == raw {
				continue
			}
			remainingCap := p.maxOccurrences - int(next.counts[j])
			hist[remainingCap]++
		}
		lastCap := p.maxOccurrences - int(next.counts[raw])
		return p.countCompressed(remAfter, lastCap, next.runLen, string(hist)), next, true
	}
	count := p.countGeneral(remAfter, raw, next.runLen, next.acState, next.checksumState, next.counts)
	if count.Sign() == 0 {
		return count, next, false
	}
	return count, next, true
}

// unrank maps a rank in [0, count(width)) to the lexicographically ranked
// valid Data string under the shuffled alphabet order.
func (p *readabilityPlan) unrank(rank *big.Int, width int, shuffled string) (string, error) {
	if rank == nil || rank.Sign() < 0 || rank.Cmp(p.widthCounts[width]) >= 0 {
		return "", ErrExhausted
	}
	remaining := new(big.Int).Set(rank)
	out := make([]byte, width)
	st := p.initialState(width)
	for pos := 0; pos < width; pos++ {
		chosen := false
		for i := 0; i < len(shuffled); i++ {
			ch := shuffled[i]
			raw := int(p.rawIndex[ch])
			count, next, ok := p.candidateCount(width, pos, st, raw)
			if !ok {
				continue
			}
			if remaining.Cmp(count) < 0 {
				out[pos] = ch
				st = next
				chosen = true
				break
			}
			remaining.Sub(remaining, count)
		}
		if !chosen {
			return "", ErrExhausted
		}
	}
	if remaining.Sign() != 0 {
		return "", ErrExhausted
	}
	return string(out), nil
}

// rank maps a readability-valid Data string back to its rank. It returns
// ErrReadabilityViolation when the Data string violates the configured rules.
func (p *readabilityPlan) rank(data []byte, width int, shuffled string) (*big.Int, error) {
	if len(data) != width {
		return nil, ErrInvalidLength
	}
	rank := new(big.Int)
	st := p.initialState(width)
	for pos := 0; pos < width; pos++ {
		target := data[pos]
		found := false
		for i := 0; i < len(shuffled); i++ {
			ch := shuffled[i]
			raw := int(p.rawIndex[ch])
			count, next, ok := p.candidateCount(width, pos, st, raw)
			if ch == target {
				if !ok {
					return nil, newReadabilityViolation(pos+1, target, "%w", ErrReadabilityViolation)
				}
				st = next
				found = true
				break
			}
			if ok {
				rank.Add(rank, count)
			}
		}
		if !found {
			return nil, newReadabilityViolation(pos+1, target, "%w", ErrReadabilityViolation)
		}
	}
	if rank.Cmp(p.widthCounts[width]) >= 0 {
		var last byte
		if len(data) > 0 {
			last = data[len(data)-1]
		}
		return nil, newReadabilityViolation(width, last, "%w", ErrReadabilityViolation)
	}
	return rank, nil
}

// readabilityPermutationCoeffs derives deterministic affine permutation
// coefficients a*x+b mod n from the seed and data width. a is coprime to n.
func readabilityPermutationCoeffs(seed string, width int, n *big.Int) (a, b *big.Int) {
	if n.Cmp(big.NewInt(1)) <= 0 {
		return big.NewInt(1), new(big.Int)
	}
	digest := sha256.Sum256([]byte(seed + ":readability-perm:" + strconv.Itoa(width)))
	hi := binary.BigEndian.Uint64(digest[0:8])
	lo := binary.BigEndian.Uint64(digest[8:16])
	hashA := new(big.Int).SetUint64(hi)
	hashA.Lsh(hashA, 64)
	hashA.Or(hashA, new(big.Int).SetUint64(lo))
	a = new(big.Int).Mod(hashA, n)
	if a.Sign() == 0 {
		a.SetInt64(1)
	}
	gcd := new(big.Int)
	one := big.NewInt(1)
	for attempts := 0; attempts < 4096; attempts++ {
		gcd.GCD(nil, nil, a, n)
		if gcd.Cmp(one) == 0 {
			break
		}
		a.Add(a, one)
		if a.Cmp(n) >= 0 {
			a.SetInt64(1)
		}
	}
	gcd.GCD(nil, nil, a, n)
	if gcd.Cmp(one) != 0 {
		a.SetInt64(1)
	}
	hashB := new(big.Int).SetUint64(binary.BigEndian.Uint64(digest[16:24]))
	b = new(big.Int).Mod(hashB, n)
	return a, b
}

func (p *readabilityPlan) permute(index *big.Int, width int, seed string) *big.Int {
	n := p.widthCounts[width]
	if n.Cmp(big.NewInt(1)) <= 0 {
		return new(big.Int)
	}
	a, b := readabilityPermutationCoeffs(seed, width, n)
	result := new(big.Int).Mul(a, index)
	result.Add(result, b)
	result.Mod(result, n)
	return result
}

func (p *readabilityPlan) inversePermute(value *big.Int, width int, seed string) (*big.Int, error) {
	n := p.widthCounts[width]
	if n.Cmp(big.NewInt(1)) <= 0 {
		return new(big.Int), nil
	}
	a, b := readabilityPermutationCoeffs(seed, width, n)
	inverse := new(big.Int).ModInverse(a, n)
	if inverse == nil {
		return nil, errors.New("handyid: internal readability permutation is not invertible")
	}
	diff := new(big.Int).Sub(value, b)
	diff.Mod(diff, n)
	result := new(big.Int).Mul(inverse, diff)
	result.Mod(result, n)
	return result, nil
}
