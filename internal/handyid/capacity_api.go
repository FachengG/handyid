package handyid

import (
	"errors"
	"fmt"
	"math/big"
)

// ErrSequentialSlotOrderUnavailable is returned by slot-order helpers such as
// FirstSlotForWidth and SlotWidth when Cryptographic mode is active, because
// the Format metadata and the range of valid slots are not sequentially
// ordered. Its Error() text is "handyid: sequential slot width order is
// unavailable in cryptographic mode".
var ErrSequentialSlotOrderUnavailable = errors.New("handyid: sequential slot width order is unavailable in cryptographic mode")

var maxInt64Big = big.NewInt(maxInt64)

// TotalSlotsOverflowsInt64 reports whether Format.TotalSlotsText holds a
// capacity that does not fit in a non-negative int64. Original format v1
// formats with an empty TotalSlotsText and fitting TotalSlots return false;
// Enhanced and other large-capacity formats whose capacity exceeds int64
// return true.
func (f Format) TotalSlotsOverflowsInt64() bool {
	if f.TotalSlotsText == "" {
		return false
	}
	value, ok := new(big.Int).SetString(f.TotalSlotsText, 10)
	if !ok {
		// Backward-compatible fallback: TotalSlots == 0 with non-empty text
		// means the overflow capacity was not representable as int64.
		return f.TotalSlots == 0
	}
	return value.Sign() < 0 || value.Cmp(maxInt64Big) > 0
}

// TotalSlotsBig returns the exact capacity of f as a fresh *big.Int. When
// TotalSlotsText is non-empty it is parsed as decimal; otherwise TotalSlots is
// used. An invalid TotalSlotsText returns an error.
func (f Format) TotalSlotsBig() (*big.Int, error) {
	if f.TotalSlotsText != "" {
		value, ok := new(big.Int).SetString(f.TotalSlotsText, 10)
		if !ok {
			return nil, fmt.Errorf("handyid: invalid TotalSlotsText %q", f.TotalSlotsText)
		}
		return value, nil
	}
	return big.NewInt(f.TotalSlots), nil
}

// TotalSlotsOverflowsInt64 reports whether this generator's total capacity
// exceeds int64. It is equivalent to comparing TotalSlotsBig with MaxInt64.
func (g *Generator) TotalSlotsOverflowsInt64() bool {
	return g.TotalSlotsBig().Cmp(maxInt64Big) > 0
}

// MaxInt64Slot returns the largest 1-based slot addressable by the int64 slot
// APIs, which is min(total capacity, math.MaxInt64). For capacities that fit
// in int64 it equals the total capacity; for larger capacities it equals
// math.MaxInt64. Use EncodeSlotBig/DecodeSlotBig for slots above it.
func (g *Generator) MaxInt64Slot() int64 {
	total := g.TotalSlotsBig()
	if total.Cmp(maxInt64Big) > 0 {
		return maxInt64
	}
	return total.Int64()
}

// SlotFitsInt64 reports whether slot is a valid 1-based slot for this
// generator that can be passed to the int64 slot APIs: slot must be non-nil,
// positive, at most the total capacity, and representable as a non-negative
// int64 (at most math.MaxInt64).
func (g *Generator) SlotFitsInt64(slot *big.Int) bool {
	if slot == nil || slot.Sign() <= 0 || !slot.IsInt64() {
		return false
	}
	return slot.Cmp(g.TotalSlotsBig()) <= 0
}

// WidthSegment describes one configured total ID length in [Generator]'s
// length range.
//
// Width is the configured TOTAL ID length: it includes the checksum character
// when the checksum feature is enabled and excludes any producer signature tag
// (the core ID length used for encoding/decoding before signing).
//
// Capacity is the exact number of valid IDs at that total width under the
// configured options. For a checksum-enabled format it counts final IDs (one
// checksum per data string); for readability-constrained formats it counts
// only strings satisfying every readability rule, including checksum-boundary
// rules; for Cryptographic mode it count the exact legal-ID set and is
// independent of the permutation.
//
// FirstSlot and LastSlot are 1-based inclusive cumulative slot boundaries for
// non-cryptographic mode. They are nil when Cryptographic mode is active
// because FF1 cycle walking does not preserve sequential width order. They are
// also nil for a synthetic zero-capacity width (not produced by the current
// option validation).
type WidthSegment struct {
	Width     int
	Capacity  *big.Int
	FirstSlot *big.Int
	LastSlot  *big.Int
}

// CapacityInt64 returns the segment capacity as an int64. It is nil-safe: a
// nil receiver, a nil Capacity, or a capacity outside int64 returns (0, false).
func (s *WidthSegment) CapacityInt64() (int64, bool) {
	if s == nil || s.Capacity == nil || !s.Capacity.IsInt64() {
		return 0, false
	}
	return s.Capacity.Int64(), true
}

// FirstSlotInt64 returns the 1-based first cumulative slot of the segment as
// an int64. It is nil-safe: a nil receiver, a nil FirstSlot (as in
// Cryptographic mode or a zero-capacity segment), or a value outside int64
// returns (0, false).
func (s *WidthSegment) FirstSlotInt64() (int64, bool) {
	if s == nil || s.FirstSlot == nil || !s.FirstSlot.IsInt64() {
		return 0, false
	}
	return s.FirstSlot.Int64(), true
}

// LastSlotInt64 returns the 1-based last cumulative slot of the segment as an
// int64. It is nil-safe: a nil receiver, a nil LastSlot (as in Cryptographic
// mode or a zero-capacity segment), or a value outside int64 returns
// (0, false).
func (s *WidthSegment) LastSlotInt64() (int64, bool) {
	if s == nil || s.LastSlot == nil || !s.LastSlot.IsInt64() {
		return 0, false
	}
	return s.LastSlot.Int64(), true
}

// widthSegmentCapacity returns a fresh exact capacity for width under config.
// config may be nil for Basic (feature-disabled) formats.
func widthSegmentCapacity(base int64, width int, config *featureConfig) *big.Int {
	dataWidth := width
	if config != nil && config.checksumWidth > 0 {
		dataWidth -= config.checksumWidth
	}
	if config != nil && config.readability != nil && dataWidth >= 0 && dataWidth < len(config.readability.widthCounts) {
		if count := config.readability.widthCounts[dataWidth]; count != nil {
			return new(big.Int).Set(count)
		}
	}
	return new(big.Int).Exp(big.NewInt(base), big.NewInt(int64(dataWidth)), nil)
}

func buildWidthSegments(base int64, minLength, maxLength int, config *featureConfig) []WidthSegment {
	segments := make([]WidthSegment, 0, maxLength-minLength+1)
	cryptographic := config != nil && config.cryptographic
	cumulative := new(big.Int)
	one := big.NewInt(1)
	for width := minLength; width <= maxLength; width++ {
		capacity := widthSegmentCapacity(base, width, config)
		segment := WidthSegment{Width: width, Capacity: capacity}
		if !cryptographic && capacity.Sign() > 0 {
			first := new(big.Int).Add(cumulative, one)
			cumulative.Add(cumulative, capacity)
			last := new(big.Int).Set(cumulative)
			segment.FirstSlot = first
			segment.LastSlot = last
		}
		segments = append(segments, segment)
	}
	return segments
}

// WidthSegments returns exact per-width capacity segments for options. Width
// is the configured total ID length (including checksum, excluding producer
// signature tag). For non-cryptographic formats FirstSlot/LastSlot are 1-based
// inclusive cumulative slot boundaries; for Cryptographic mode they are nil.
// Invalid options return the same validation errors as NewWithOptions or
// CapacityForOptionsBig. It recomputes fresh big.Int values on each call;
// cache the result on hot paths.
func WidthSegments(options Options) ([]WidthSegment, error) {
	if featureOptionsEnabled(options) {
		config, minLength, maxLength, _, err := buildFeatureConfig(options)
		if err != nil {
			return nil, err
		}
		base := int64(len(BaseAlphabet))
		if options.Alphabet != "" {
			base = int64(len(options.Alphabet))
		}
		return buildWidthSegments(base, minLength, maxLength, config), nil
	}
	minLength, maxLength, err := resolveLengths(options.MinLength, options.MaxLength)
	if err != nil {
		return nil, err
	}
	_, base, _, err := validateAlphabet(options.Alphabet, minLength, maxLength)
	if err != nil {
		return nil, err
	}
	return buildWidthSegments(base, minLength, maxLength, nil), nil
}

// CapacityAtWidth returns the exact number of valid IDs at the configured
// total ID width for options. Width includes the checksum character when
// enabled and excludes any producer signature tag. A width outside the
// resolved MinLength..MaxLength range returns an error wrapping ErrInvalidLength.
func CapacityAtWidth(options Options, width int) (*big.Int, error) {
	segments, err := WidthSegments(options)
	if err != nil {
		return nil, err
	}
	for _, segment := range segments {
		if segment.Width == width {
			return new(big.Int).Set(segment.Capacity), nil
		}
	}
	return nil, fmt.Errorf("%w: width %d is outside the allowed range %d..%d",
		ErrInvalidLength, width, segments[0].Width, segments[len(segments)-1].Width)
}

// CapacityAtWidthInt64 returns the exact number of valid IDs at the configured
// total ID width for options as an int64. Width includes the checksum character
// when enabled and excludes any producer signature tag. A width outside the
// resolved MinLength..MaxLength range returns an error wrapping ErrInvalidLength.
// A capacity that exceeds int64 returns an error wrapping ErrCapacityOverflow.
func CapacityAtWidthInt64(options Options, width int) (int64, error) {
	capacity, err := CapacityAtWidth(options, width)
	if err != nil {
		return 0, err
	}
	if !capacity.IsInt64() {
		return 0, fmt.Errorf("%w: width %d capacity %s does not fit in int64",
			ErrCapacityOverflow, width, capacity.String())
	}
	return capacity.Int64(), nil
}

// WidthSegments returns exact per-width capacity segments for this generator's
// configured total lengths. Width includes the checksum character when enabled
// and excludes any producer signature tag. FirstSlot/LastSlot are nil in
// Cryptographic mode. It recomputes fresh big.Int values on each call; cache
// the returned segments if called on a hot path.
func (g *Generator) WidthSegments() []WidthSegment {
	return buildWidthSegments(g.base, g.minLength, g.maxLength, g.features)
}

// WidthRange returns the inclusive 1-based first and last cumulative slots of
// the segment for configured total ID width. Width includes the checksum
// character when enabled and excludes any producer signature tag. ok is false
// when g is nil, width is outside g's configured length range, Cryptographic
// mode is active (slot order is not sequential), or either boundary does not
// fit in int64.
func (g *Generator) WidthRange(width int) (firstSlot, lastSlot int64, ok bool) {
	if g == nil || width < g.minLength || width > g.maxLength {
		return 0, 0, false
	}
	if g.features != nil && g.features.cryptographic {
		return 0, 0, false
	}
	for _, segment := range g.WidthSegments() {
		if segment.Width != width {
			continue
		}
		first, firstOK := segment.FirstSlotInt64()
		last, lastOK := segment.LastSlotInt64()
		if !firstOK || !lastOK {
			return 0, 0, false
		}
		return first, last, true
	}
	return 0, 0, false
}

// CapacityAtWidth returns the exact number of valid IDs at the configured
// total ID width for this generator. Width includes the checksum character
// when enabled and excludes any producer signature tag. An out-of-range width
// returns an error wrapping ErrInvalidLength.
func (g *Generator) CapacityAtWidth(width int) (*big.Int, error) {
	if width < g.minLength || width > g.maxLength {
		return nil, fmt.Errorf("%w: width %d is outside the allowed range %d..%d",
			ErrInvalidLength, width, g.minLength, g.maxLength)
	}
	return widthSegmentCapacity(g.base, width, g.features), nil
}

// FirstSlotForWidth returns the 1-based first cumulative slot of the segment
// for total ID width. It returns ErrSequentialSlotOrderUnavailable in
// Cryptographic mode and an error wrapping ErrInvalidLength for an out-of-range
// width. The returned *big.Int is a fresh copy. Width includes the checksum
// character when enabled and excludes any producer signature tag. If a
// configured width has zero capacity, FirstSlot is nil.
func (g *Generator) FirstSlotForWidth(width int) (*big.Int, error) {
	if width < g.minLength || width > g.maxLength {
		return nil, fmt.Errorf("%w: width %d is outside the allowed range %d..%d",
			ErrInvalidLength, width, g.minLength, g.maxLength)
	}
	if g.features != nil && g.features.cryptographic {
		return nil, ErrSequentialSlotOrderUnavailable
	}
	for _, segment := range g.WidthSegments() {
		if segment.Width == width {
			if segment.FirstSlot == nil {
				return nil, nil
			}
			return new(big.Int).Set(segment.FirstSlot), nil
		}
	}
	return nil, nil
}

// SlotWidth returns the configured total ID width segment that contains the
// 1-based slot in non-cryptographic mode. It returns
// ErrSequentialSlotOrderUnavailable in Cryptographic mode and ErrExhausted
// when slot is below 1 or above the generator's slot capacity. The width is
// the total ID width: it includes the checksum character when enabled and
// excludes any producer signature tag. It delegates to [Generator.SlotWidthBig].
func (g *Generator) SlotWidth(slot int64) (int, error) {
	return g.SlotWidthBig(big.NewInt(slot))
}

// SlotWidthBig returns the configured total ID width segment that contains the
// 1-based slot in non-cryptographic mode. It returns
// ErrSequentialSlotOrderUnavailable in Cryptographic mode and ErrExhausted
// when slot is nil, below 1, or above the generator's slot capacity. The width
// is the total ID width: it includes the checksum character when enabled and
// excludes any producer signature tag. Use this variant for slot addresses
// above math.MaxInt64.
func (g *Generator) SlotWidthBig(slot *big.Int) (int, error) {
	if g.features != nil && g.features.cryptographic {
		return 0, ErrSequentialSlotOrderUnavailable
	}
	if slot == nil || slot.Sign() <= 0 {
		return 0, ErrExhausted
	}
	for _, segment := range g.WidthSegments() {
		if segment.LastSlot == nil {
			continue
		}
		if slot.Cmp(segment.LastSlot) <= 0 {
			return segment.Width, nil
		}
	}
	return 0, ErrExhausted
}
