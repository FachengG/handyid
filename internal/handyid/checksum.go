package handyid

import (
	"fmt"
)

// ChecksumVersionV1 is the frozen checksum algorithm version used by format
// feature: a Damm-style check symbol derived from a fixed totally anti-symmetric
// quasigroup of order 20 with the initial state bound to the total code
// length.
const ChecksumVersionV1 = 1

// checksumTable20 is a fixed totally anti-symmetric quasigroup (TASQ) of
// order 20. It is the direct product of the order-4 TASQ and the order-5 TASQ
// below, with symbol i mapped to (i/5, i%5):
//
//	order 4: {{0,2,3,1},{2,0,1,3},{3,1,0,2},{1,3,2,0}}
//	order 5: {{0,1,2,3,4},{2,0,3,4,1},{1,4,0,2,3},{4,3,1,0,2},{3,2,4,1,0}}
//
// Every row and column is a permutation of 0..19, the diagonal is zero
// (Q[x][x] = 0), and for every c and x != y,
// Q[Q[c][x]][y] != Q[Q[c][y]][x]. The table is embedded here and never
// generated at runtime.
var checksumTable20 = [20][20]byte{
	{0, 1, 2, 3, 4, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 5, 6, 7, 8, 9},
	{2, 0, 3, 4, 1, 12, 10, 13, 14, 11, 17, 15, 18, 19, 16, 7, 5, 8, 9, 6},
	{1, 4, 0, 2, 3, 11, 14, 10, 12, 13, 16, 19, 15, 17, 18, 6, 9, 5, 7, 8},
	{4, 3, 1, 0, 2, 14, 13, 11, 10, 12, 19, 18, 16, 15, 17, 9, 8, 6, 5, 7},
	{3, 2, 4, 1, 0, 13, 12, 14, 11, 10, 18, 17, 19, 16, 15, 8, 7, 9, 6, 5},
	{10, 11, 12, 13, 14, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 18, 19},
	{12, 10, 13, 14, 11, 2, 0, 3, 4, 1, 7, 5, 8, 9, 6, 17, 15, 18, 19, 16},
	{11, 14, 10, 12, 13, 1, 4, 0, 2, 3, 6, 9, 5, 7, 8, 16, 19, 15, 17, 18},
	{14, 13, 11, 10, 12, 4, 3, 1, 0, 2, 9, 8, 6, 5, 7, 19, 18, 16, 15, 17},
	{13, 12, 14, 11, 10, 3, 2, 4, 1, 0, 8, 7, 9, 6, 5, 18, 17, 19, 16, 15},
	{15, 16, 17, 18, 19, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 10, 11, 12, 13, 14},
	{17, 15, 18, 19, 16, 7, 5, 8, 9, 6, 2, 0, 3, 4, 1, 12, 10, 13, 14, 11},
	{16, 19, 15, 17, 18, 6, 9, 5, 7, 8, 1, 4, 0, 2, 3, 11, 14, 10, 12, 13},
	{19, 18, 16, 15, 17, 9, 8, 6, 5, 7, 4, 3, 1, 0, 2, 14, 13, 11, 10, 12},
	{18, 17, 19, 16, 15, 8, 7, 9, 6, 5, 3, 2, 4, 1, 0, 13, 12, 14, 11, 10},
	{5, 6, 7, 8, 9, 15, 16, 17, 18, 19, 10, 11, 12, 13, 14, 0, 1, 2, 3, 4},
	{7, 5, 8, 9, 6, 17, 15, 18, 19, 16, 12, 10, 13, 14, 11, 2, 0, 3, 4, 1},
	{6, 9, 5, 7, 8, 16, 19, 15, 17, 18, 11, 14, 10, 12, 13, 1, 4, 0, 2, 3},
	{9, 8, 6, 5, 7, 19, 18, 16, 15, 17, 14, 13, 11, 10, 12, 4, 3, 1, 0, 2},
	{8, 7, 9, 6, 5, 18, 17, 19, 16, 15, 13, 12, 14, 11, 10, 3, 2, 4, 1, 0},
}

// checksumContext is an immutable, precomputed view of a checksum alphabet.
// It is safe for concurrent use.
type checksumContext struct {
	version  int
	alphabet string
	base     int
	table    *[20][20]byte
	index    [256]int16
}

func normalizeChecksumVersion(version int) (int, error) {
	switch version {
	case 0, ChecksumVersionV1:
		return ChecksumVersionV1, nil
	default:
		return 0, fmt.Errorf("%w: %d", ErrUnsupportedChecksumVersion, version)
	}
}

// newChecksumContext validates the checksum version and alphabet base and
// builds a symbol-index lookup table. Only base 20 (the default alphabet size)
// is supported; other bases return ErrUnsupportedChecksumBase rather than
// falling back to an unrelated table.
func newChecksumContext(alphabet string, version int) (*checksumContext, error) {
	resolvedVersion, err := normalizeChecksumVersion(version)
	if err != nil {
		return nil, err
	}
	if len(alphabet) != 20 {
		return nil, fmt.Errorf(
			"%w: checksum version %d supports alphabet size 20, got %d",
			ErrUnsupportedChecksumBase, resolvedVersion, len(alphabet))
	}
	ctx := &checksumContext{
		version:  resolvedVersion,
		alphabet: alphabet,
		base:     len(alphabet),
		table:    &checksumTable20,
	}
	for i := range ctx.index {
		ctx.index[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		ctx.index[alphabet[i]] = int16(i)
	}
	return ctx, nil
}

// initial returns the length-bound starting state for a total code length.
// Binding the initial state to the total length distinguishes leading zero
// symbols across length segments while keeping the quasigroup error-detection
// properties (each row of the Latin square is still a permutation).
func (c *checksumContext) initial(totalLength int) int {
	return totalLength % c.base
}

// checkSymbol computes the single checksum symbol for data. The total code
// length passed to initial is len(data)+1.
func (c *checksumContext) checkSymbol(data []byte) byte {
	state := c.initial(len(data) + 1)
	for _, ch := range data {
		state = int(c.table[state][c.index[ch]])
	}
	return c.alphabet[state]
}

// verify reports whether code (data + check symbol) ends in the accepting
// state 0. Every byte of code must belong to the checksum alphabet.
func (c *checksumContext) verify(code []byte) bool {
	state := c.initial(len(code))
	for _, ch := range code {
		idx := c.index[ch]
		if idx < 0 {
			return false
		}
		state = int(c.table[state][idx])
	}
	return state == 0
}

// alphabetIndex returns the symbol index of ch in alphabet or -1.
func alphabetIndex(alphabet string, ch byte) int {
	for i := 0; i < len(alphabet); i++ {
		if alphabet[i] == ch {
			return i
		}
	}
	return -1
}
