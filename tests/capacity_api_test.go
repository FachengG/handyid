package handyid_test

import (
	"errors"
	"math"
	"math/big"
	"testing"

	. "github.com/FachengG/handyid"
)

func bigString(v *big.Int) string {
	if v == nil {
		return "<nil>"
	}
	return v.String()
}

func mustBig(t *testing.T, s string) *big.Int {
	t.Helper()
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		t.Fatalf("bad decimal %q", s)
	}
	return v
}

func findSegment(t *testing.T, segments []WidthSegment, width int) WidthSegment {
	t.Helper()
	for _, segment := range segments {
		if segment.Width == width {
			return segment
		}
	}
	t.Fatalf("width %d not found in segments", width)
	return WidthSegment{}
}

func TestFormatTotalSlotsBigAndOverflow(t *testing.T) {
	basicFormat := FormatV1()
	if basicFormat.TotalSlotsOverflowsInt64() {
		t.Fatal("FormatV1 TotalSlotsOverflowsInt64 = true, want false")
	}
	basicBig, err := basicFormat.TotalSlotsBig()
	if err != nil || basicBig.Cmp(big.NewInt(TotalSlots)) != 0 {
		t.Fatalf("FormatV1 TotalSlotsBig = %v, %v; want %d", basicBig, err, TotalSlots)
	}

	// Manual overflow and invalid metadata.
	overflowFormat := Format{TotalSlots: 0, TotalSlotsText: "9223372036854775808"}
	if !overflowFormat.TotalSlotsOverflowsInt64() {
		t.Fatal("manual overflow format not reported as overflow")
	}
	if got, err := overflowFormat.TotalSlotsBig(); err != nil || got.String() != "9223372036854775808" {
		t.Fatalf("overflow TotalSlotsBig = %s, %v", bigString(got), err)
	}
	invalidFormat := Format{TotalSlots: 123, TotalSlotsText: "not-a-number"}
	if invalidFormat.TotalSlotsOverflowsInt64() {
		t.Fatal("invalid text with non-zero TotalSlots reported overflow")
	}
	if _, err := invalidFormat.TotalSlotsBig(); err == nil {
		t.Fatal("invalid TotalSlotsText did not return an error")
	}
	fitTextFormat := Format{TotalSlots: 0, TotalSlotsText: "9223372036854775807"}
	if fitTextFormat.TotalSlotsOverflowsInt64() {
		t.Fatal("MaxInt64 TotalSlotsText reported overflow")
	}
	if got, err := fitTextFormat.TotalSlotsBig(); err != nil || got.Int64() != math.MaxInt64 {
		t.Fatalf("MaxInt64 TotalSlotsBig = %v, %v", got, err)
	}
	negativeTextFormat := Format{TotalSlotsText: "-1"}
	if !negativeTextFormat.TotalSlotsOverflowsInt64() {
		t.Fatal("negative TotalSlotsText not reported as not fitting non-negative int64")
	}
}

func TestGeneratorTotalSlotsOverflowAndInt64Bounds(t *testing.T) {
	basic, err := NewWithOptions("capacity-basic", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if basic.TotalSlotsOverflowsInt64() {
		t.Fatal("basic TotalSlotsOverflowsInt64 = true")
	}
	if basic.Format().TotalSlotsOverflowsInt64() {
		t.Fatal("basic Format.TotalSlotsOverflowsInt64 = true")
	}
	if got := basic.MaxInt64Slot(); got != TotalSlots {
		t.Fatalf("basic MaxInt64Slot = %d, want %d", got, TotalSlots)
	}
	if !basic.SlotFitsInt64(big.NewInt(TotalSlots)) {
		t.Fatal("basic SlotFitsInt64(TotalSlots) = false")
	}
	if basic.SlotFitsInt64(big.NewInt(TotalSlots + 1)) {
		t.Fatal("basic SlotFitsInt64(TotalSlots+1) = true")
	}
	if basic.SlotFitsInt64(big.NewInt(0)) || basic.SlotFitsInt64(big.NewInt(-1)) || basic.SlotFitsInt64(nil) {
		t.Fatal("basic SlotFitsInt64 accepted non-positive or nil slot")
	}

	enhanced, err := NewWithOptions("capacity-enhanced", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if !enhanced.TotalSlotsOverflowsInt64() {
		t.Fatal("enhanced TotalSlotsOverflowsInt64 = false")
	}
	if !enhanced.Format().TotalSlotsOverflowsInt64() {
		t.Fatal("enhanced Format.TotalSlotsOverflowsInt64 = false")
	}
	if enhanced.Format().TotalSlots != 0 {
		t.Fatalf("enhanced Format.TotalSlots = %d, want 0 overflow marker", enhanced.Format().TotalSlots)
	}
	if got := enhanced.Format().TotalSlotsText; got != "16024522975128986079" {
		t.Fatalf("enhanced TotalSlotsText = %q", got)
	}
	enhancedBig, err := enhanced.Format().TotalSlotsBig()
	if err != nil || enhancedBig.String() != "16024522975128986079" {
		t.Fatalf("enhanced Format.TotalSlotsBig = %v, %v", enhancedBig, err)
	}
	if got := enhanced.MaxInt64Slot(); got != math.MaxInt64 {
		t.Fatalf("enhanced MaxInt64Slot = %d, want MaxInt64", got)
	}
	if !enhanced.SlotFitsInt64(big.NewInt(math.MaxInt64)) {
		t.Fatal("enhanced SlotFitsInt64(MaxInt64) = false")
	}
	tooBig := new(big.Int).Add(big.NewInt(math.MaxInt64), big.NewInt(1))
	if enhanced.SlotFitsInt64(tooBig) {
		t.Fatal("enhanced SlotFitsInt64(MaxInt64+1) = true")
	}
	if enhanced.SlotFitsInt64(big.NewInt(0)) || enhanced.SlotFitsInt64(big.NewInt(-1)) || enhanced.SlotFitsInt64(nil) {
		t.Fatal("enhanced SlotFitsInt64 accepted non-positive or nil slot")
	}

	// A feature format whose capacity fits int64 reports no overflow.
	checksum, err := NewWithOptions("capacity-checksum", Options{Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	if checksum.TotalSlotsOverflowsInt64() || checksum.Format().TotalSlotsOverflowsInt64() {
		t.Fatal("checksum capacity fitting int64 reported overflow")
	}
	checksumTotal, err := checksum.Format().TotalSlotsBig()
	if err != nil || !checksumTotal.IsInt64() || checksumTotal.Int64() != checksum.TotalSlots() {
		t.Fatalf("checksum TotalSlotsBig = %v, %v; TotalSlots = %d", checksumTotal, err, checksum.TotalSlots())
	}
	if got := checksum.MaxInt64Slot(); got != checksum.TotalSlots() {
		t.Fatalf("checksum MaxInt64Slot = %d, want %d", got, checksum.TotalSlots())
	}
}

func TestWidthSegmentsBasic(t *testing.T) {
	segments, err := WidthSegments(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 9 {
		t.Fatalf("basic segments = %d, want 9", len(segments))
	}
	for i, segment := range segments {
		wantWidth := 4 + i
		if segment.Width != wantWidth {
			t.Fatalf("segment %d width = %d, want %d", i, segment.Width, wantWidth)
		}
		wantCapacity := new(big.Int).Exp(big.NewInt(20), big.NewInt(int64(wantWidth)), nil)
		if segment.Capacity.Cmp(wantCapacity) != 0 {
			t.Fatalf("width %d capacity = %s, want %s", wantWidth, segment.Capacity, wantCapacity)
		}
		if segment.FirstSlot == nil || segment.LastSlot == nil {
			t.Fatalf("width %d missing slot boundaries", wantWidth)
		}
	}
	w4 := findSegment(t, segments, 4)
	if w4.Capacity.String() != "160000" || w4.FirstSlot.String() != "1" || w4.LastSlot.String() != "160000" {
		t.Fatalf("width 4 segment = %+v (capacity=%s first=%s last=%s)", w4, w4.Capacity, w4.FirstSlot, w4.LastSlot)
	}
	w5 := findSegment(t, segments, 5)
	if w5.Capacity.String() != "3200000" || w5.FirstSlot.String() != "160001" || w5.LastSlot.String() != "3360000" {
		t.Fatalf("width 5 segment = capacity=%s first=%s last=%s", w5.Capacity, w5.FirstSlot, w5.LastSlot)
	}

	gen, err := NewWithOptions("segments-basic", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := gen.WidthSegments()
	if len(got) != len(segments) {
		t.Fatalf("generator segments = %d, want %d", len(got), len(segments))
	}
	for i := range got {
		assertSameSegment(t, "basic generator", got[i], segments[i])
	}

	custom, err := WidthSegments(Options{Alphabet: "0123456789", MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(custom) != 3 {
		t.Fatalf("custom segments = %d, want 3", len(custom))
	}
	wantCaps := []string{"100", "1000", "10000"}
	for i, segment := range custom {
		if segment.Width != 2+i || segment.Capacity.String() != wantCaps[i] {
			t.Fatalf("custom segment %d = %+v", i, segment)
		}
	}
}

func assertSameSegment(t *testing.T, label string, got, want WidthSegment) {
	t.Helper()
	if got.Width != want.Width {
		t.Fatalf("%s width %d != %d", label, got.Width, want.Width)
	}
	if (got.Capacity == nil) != (want.Capacity == nil) || (got.Capacity != nil && got.Capacity.Cmp(want.Capacity) != 0) {
		t.Fatalf("%s width %d capacity %s != %s", label, got.Width, bigString(got.Capacity), bigString(want.Capacity))
	}
	if (got.FirstSlot == nil) != (want.FirstSlot == nil) || (got.FirstSlot != nil && got.FirstSlot.Cmp(want.FirstSlot) != 0) {
		t.Fatalf("%s width %d first %s != %s", label, got.Width, bigString(got.FirstSlot), bigString(want.FirstSlot))
	}
	if (got.LastSlot == nil) != (want.LastSlot == nil) || (got.LastSlot != nil && got.LastSlot.Cmp(want.LastSlot) != 0) {
		t.Fatalf("%s width %d last %s != %s", label, got.Width, bigString(got.LastSlot), bigString(want.LastSlot))
	}
}

func TestWidthSegmentsFeatureCapacities(t *testing.T) {
	enhancedOptions := EnhancedOptions()
	segments, err := WidthSegments(enhancedOptions)
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 13 {
		t.Fatalf("enhanced segments = %d, want 13 (widths 4..16)", len(segments))
	}
	if segments[0].Width != 4 || segments[len(segments)-1].Width != 16 {
		t.Fatalf("enhanced segment range = %d..%d", segments[0].Width, segments[len(segments)-1].Width)
	}
	w4 := findSegment(t, segments, 4)
	if w4.Capacity.String() != "6840" || w4.FirstSlot.String() != "1" || w4.LastSlot.String() != "6840" {
		t.Fatalf("enhanced width 4 = cap %s first %s last %s", w4.Capacity, w4.FirstSlot, w4.LastSlot)
	}
	w5 := findSegment(t, segments, 5)
	if w5.Capacity.String() != "130321" || w5.FirstSlot.String() != "6841" || w5.LastSlot.String() != "137161" {
		t.Fatalf("enhanced width 5 = cap %s first %s last %s", w5.Capacity, w5.FirstSlot, w5.LastSlot)
	}
	w12 := findSegment(t, segments, 12)
	if w12.Capacity.String() != "116490256415280" {
		t.Fatalf("enhanced width 12 capacity = %s", w12.Capacity)
	}
	sum4to12 := new(big.Int)
	for _, segment := range segments {
		if segment.Width <= 12 {
			sum4to12.Add(sum4to12, segment.Capacity)
		}
	}
	if sum4to12.String() != "122961936936618" {
		t.Fatalf("enhanced 4..12 sum = %s", sum4to12)
	}
	total := new(big.Int)
	for _, segment := range segments {
		total.Add(total, segment.Capacity)
	}
	if total.String() != "16024522975128986079" {
		t.Fatalf("enhanced total = %s", total)
	}
	if v, err := CapacityForOptionsBig(enhancedOptions); err != nil || v.Cmp(total) != 0 {
		t.Fatalf("CapacityForOptionsBig enhanced = %v, %v; want %s", v, err, total)
	}

	checksumOptions := Options{Checksum: &ChecksumOptions{Enabled: true}}
	checksumSegments, err := WidthSegments(checksumOptions)
	if err != nil {
		t.Fatal(err)
	}
	checksumW4 := findSegment(t, checksumSegments, 4)
	if checksumW4.Capacity.String() != "8000" || checksumW4.FirstSlot.String() != "1" || checksumW4.LastSlot.String() != "8000" {
		t.Fatalf("checksum width 4 = cap %s first %s last %s", checksumW4.Capacity, checksumW4.FirstSlot, checksumW4.LastSlot)
	}
	checksumW5 := findSegment(t, checksumSegments, 5)
	if checksumW5.Capacity.String() != "160000" || checksumW5.FirstSlot.String() != "8001" {
		t.Fatalf("checksum width 5 = cap %s first %s", checksumW5.Capacity, checksumW5.FirstSlot)
	}

	readabilityOptions := Options{Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}}
	readabilitySegments, err := WidthSegments(readabilityOptions)
	if err != nil {
		t.Fatal(err)
	}
	readabilityW4 := findSegment(t, readabilitySegments, 4)
	if readabilityW4.Capacity.String() != "137180" {
		t.Fatalf("readability no-checksum width 4 = %s, want 137180", readabilityW4.Capacity)
	}
	if readabilityW4.FirstSlot.String() != "1" || readabilityW4.LastSlot.String() != "137180" {
		t.Fatalf("readability width 4 bounds = %s..%s", readabilityW4.FirstSlot, readabilityW4.LastSlot)
	}

	// Generator.WidthSegments must match the package-level function.
	gen, err := NewWithOptions("segments-enhanced", enhancedOptions)
	if err != nil {
		t.Fatal(err)
	}
	genSegments := gen.WidthSegments()
	if len(genSegments) != len(segments) {
		t.Fatalf("generator enhanced segments = %d, want %d", len(genSegments), len(segments))
	}
	for i := range genSegments {
		assertSameSegment(t, "enhanced generator", genSegments[i], segments[i])
	}

	// Sum of segment capacities equals total capacity for several feature mixes.
	cases := []Options{
		EnhancedOptions(),
		{Cryptographic: true},
		{Enhanced: true, Cryptographic: true},
		{Cryptographic: true, Checksum: &ChecksumOptions{Enabled: true}},
		{Cryptographic: true, Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}},
		{Alphabet: "0123456789ABCDEF", MinLength: 4, MaxLength: 6, Cryptographic: true},
		{Signature: &SignatureOptions{Enabled: true}},
	}
	for i, options := range cases {
		segs, err := WidthSegments(options)
		if err != nil {
			t.Fatalf("case %d WidthSegments(%+v): %v", i, options, err)
		}
		sum := new(big.Int)
		for _, segment := range segs {
			sum.Add(sum, segment.Capacity)
		}
		want, err := CapacityForOptionsBig(options)
		if err != nil {
			t.Fatalf("case %d CapacityForOptionsBig: %v", i, err)
		}
		if sum.Cmp(want) != 0 {
			t.Fatalf("case %d segment sum %s != capacity %s", i, sum, want)
		}
	}
}

func TestWidthSegmentsCryptographicNoSequentialOrder(t *testing.T) {
	options := Options{Cryptographic: true}
	segments, err := WidthSegments(options)
	if err != nil {
		t.Fatal(err)
	}
	for _, segment := range segments {
		if segment.Capacity == nil || segment.Capacity.Sign() <= 0 {
			t.Fatalf("crypto width %d capacity = %v", segment.Width, segment.Capacity)
		}
		if segment.FirstSlot != nil || segment.LastSlot != nil {
			t.Fatalf("crypto width %d has sequential bounds %v..%v", segment.Width, segment.FirstSlot, segment.LastSlot)
		}
	}
	w4 := findSegment(t, segments, 4)
	if w4.Capacity.String() != "160000" {
		t.Fatalf("crypto width 4 capacity = %s", w4.Capacity)
	}

	structured, err := StructureSeed("000102030405060708090a0b0c0d0e0f", options)
	if err != nil {
		t.Fatal(err)
	}
	gen, err := structured.Generator()
	if err != nil {
		t.Fatal(err)
	}
	if genSegments := gen.WidthSegments(); len(genSegments) != len(segments) {
		t.Fatalf("crypto generator segments = %d, want %d", len(genSegments), len(segments))
	} else {
		for i := range genSegments {
			assertSameSegment(t, "crypto generator", genSegments[i], segments[i])
		}
	}
	if _, err := gen.FirstSlotForWidth(4); !errors.Is(err, ErrSequentialSlotOrderUnavailable) {
		t.Fatalf("crypto FirstSlotForWidth error = %v, want ErrSequentialSlotOrderUnavailable", err)
	}
	if _, err := gen.FirstSlotForWidth(99); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("crypto FirstSlotForWidth(99) error = %v, want ErrInvalidLength", err)
	}
	if width, err := gen.SlotWidth(1); !errors.Is(err, ErrSequentialSlotOrderUnavailable) {
		t.Fatalf("crypto SlotWidth = %d, %v; want ErrSequentialSlotOrderUnavailable", width, err)
	}
	if _, err := gen.CapacityAtWidth(4); err != nil {
		t.Fatalf("crypto CapacityAtWidth(4): %v", err)
	}
	if _, err := gen.CapacityAtWidth(99); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("crypto CapacityAtWidth(99) error = %v, want ErrInvalidLength", err)
	}
	if cap, err := CapacityAtWidth(options, 4); err != nil || cap.String() != "160000" {
		t.Fatalf("package CapacityAtWidth crypto 4 = %v, %v", cap, err)
	}
	if seg := findSegment(t, segments, 4); seg.FirstSlot != nil || seg.LastSlot != nil {
		t.Fatalf("crypto segment bounds not nil: %+v", seg)
	}
}

func TestCapacityAtWidth(t *testing.T) {
	cases := []struct {
		name    string
		options Options
		width   int
		want    string
	}{
		{"basic4", Options{}, 4, "160000"},
		{"basic5", Options{}, 5, "3200000"},
		{"enhanced4", EnhancedOptions(), 4, "6840"},
		{"enhanced5", EnhancedOptions(), 5, "130321"},
		{"enhanced12", EnhancedOptions(), 12, "116490256415280"},
		{"checksum4", Options{Checksum: &ChecksumOptions{Enabled: true}}, 4, "8000"},
		{"readability4", Options{Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}}, 4, "137180"},
		{"custom", Options{Alphabet: "0123456789", MinLength: 2, MaxLength: 4}, 3, "1000"},
	}
	for _, tc := range cases {
		got, err := CapacityAtWidth(tc.options, tc.width)
		if err != nil || got.String() != tc.want {
			t.Fatalf("%s: CapacityAtWidth(%d) = %s, %v; want %s", tc.name, tc.width, bigString(got), err, tc.want)
		}
		gen, err := NewWithOptions("capacity-width-seed", tc.options)
		if err != nil {
			t.Fatalf("%s: NewWithOptions: %v", tc.name, err)
		}
		genGot, err := gen.CapacityAtWidth(tc.width)
		if err != nil || genGot.String() != tc.want {
			t.Fatalf("%s: Generator.CapacityAtWidth(%d) = %s, %v; want %s", tc.name, tc.width, bigString(genGot), err, tc.want)
		}
	}
	for _, options := range []Options{{}, EnhancedOptions(), Options{Checksum: &ChecksumOptions{Enabled: true}}} {
		if _, err := CapacityAtWidth(options, 3); !errors.Is(err, ErrInvalidLength) {
			t.Fatalf("CapacityAtWidth(%+v, 3) error = %v, want ErrInvalidLength", options, err)
		}
		if _, err := CapacityAtWidth(options, 99); !errors.Is(err, ErrInvalidLength) {
			t.Fatalf("CapacityAtWidth(%+v, 99) error = %v, want ErrInvalidLength", options, err)
		}
	}
	gen, err := NewWithOptions("capacity-width-seed", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gen.CapacityAtWidth(3); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("Generator.CapacityAtWidth(3) error = %v, want ErrInvalidLength", err)
	}
	if _, err := gen.CapacityAtWidth(13); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("Generator.CapacityAtWidth(13) error = %v, want ErrInvalidLength", err)
	}
}

func TestWidthSegmentInt64Helpers(t *testing.T) {
	segments, err := WidthSegments(Options{})
	if err != nil {
		t.Fatal(err)
	}
	w4 := findSegment(t, segments, 4)
	if capacity, ok := w4.CapacityInt64(); !ok || capacity != 160000 {
		t.Fatalf("w4 CapacityInt64 = %d, %v; want 160000, true", capacity, ok)
	}
	if first, ok := w4.FirstSlotInt64(); !ok || first != 1 {
		t.Fatalf("w4 FirstSlotInt64 = %d, %v; want 1, true", first, ok)
	}
	if last, ok := w4.LastSlotInt64(); !ok || last != 160000 {
		t.Fatalf("w4 LastSlotInt64 = %d, %v; want 160000, true", last, ok)
	}

	var nilSegment *WidthSegment
	if capacity, ok := nilSegment.CapacityInt64(); ok || capacity != 0 {
		t.Fatalf("nil segment CapacityInt64 = %d, %v", capacity, ok)
	}
	if first, ok := nilSegment.FirstSlotInt64(); ok || first != 0 {
		t.Fatalf("nil segment FirstSlotInt64 = %d, %v", first, ok)
	}
	if last, ok := nilSegment.LastSlotInt64(); ok || last != 0 {
		t.Fatalf("nil segment LastSlotInt64 = %d, %v", last, ok)
	}
	empty := WidthSegment{Width: 4}
	if _, ok := empty.CapacityInt64(); ok {
		t.Fatal("nil Capacity reported ok")
	}
	if _, ok := empty.FirstSlotInt64(); ok {
		t.Fatal("nil FirstSlot reported ok")
	}
	if _, ok := empty.LastSlotInt64(); ok {
		t.Fatal("nil LastSlot reported ok")
	}

	cryptoSegments, err := WidthSegments(Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	crypto4 := findSegment(t, cryptoSegments, 4)
	if capacity, ok := crypto4.CapacityInt64(); !ok || capacity != 160000 {
		t.Fatalf("crypto4 CapacityInt64 = %d, %v", capacity, ok)
	}
	if _, ok := crypto4.FirstSlotInt64(); ok {
		t.Fatal("crypto4 FirstSlotInt64 reported ok")
	}
	if _, ok := crypto4.LastSlotInt64(); ok {
		t.Fatal("crypto4 LastSlotInt64 reported ok")
	}

	enhancedSegments, err := WidthSegments(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	enhanced16 := findSegment(t, enhancedSegments, 16)
	if _, ok := enhanced16.CapacityInt64(); ok {
		t.Fatal("enhanced width 16 capacity unexpectedly fits int64")
	}
	if _, ok := enhanced16.LastSlotInt64(); ok {
		t.Fatal("enhanced width 16 last slot unexpectedly fits int64")
	}

	tooBig := new(big.Int).Add(big.NewInt(math.MaxInt64), big.NewInt(1))
	overflow := WidthSegment{
		Width:     1,
		Capacity:  new(big.Int).Set(tooBig),
		FirstSlot: new(big.Int).Set(tooBig),
		LastSlot:  new(big.Int).Set(tooBig),
	}
	if _, ok := overflow.CapacityInt64(); ok {
		t.Fatal("overflow CapacityInt64 reported ok")
	}
	if _, ok := overflow.FirstSlotInt64(); ok {
		t.Fatal("overflow FirstSlotInt64 reported ok")
	}
	if _, ok := overflow.LastSlotInt64(); ok {
		t.Fatal("overflow LastSlotInt64 reported ok")
	}
}

func TestGeneratorWidthRangeAndCapacityAtWidthInt64(t *testing.T) {
	basic, err := NewWithOptions("width-range-basic", Options{})
	if err != nil {
		t.Fatal(err)
	}
	basicRanges := []struct {
		width int
		first int64
		last  int64
		ok    bool
	}{
		{4, 1, 160000, true},
		{5, 160001, 3360000, true},
		{12, TotalSlots - 4096000000000000 + 1, TotalSlots, true},
		{3, 0, 0, false},
		{13, 0, 0, false},
	}
	for _, tc := range basicRanges {
		first, last, ok := basic.WidthRange(tc.width)
		if ok != tc.ok || (ok && (first != tc.first || last != tc.last)) {
			t.Fatalf("basic WidthRange(%d) = %d..%d, %v; want %d..%d, %v",
				tc.width, first, last, ok, tc.first, tc.last, tc.ok)
		}
	}

	enhanced, err := NewWithOptions("width-range-enhanced", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if first, last, ok := enhanced.WidthRange(5); !ok || first != 6841 || last != 137161 {
		t.Fatalf("enhanced WidthRange(5) = %d..%d, %v", first, last, ok)
	}
	if _, _, ok := enhanced.WidthRange(16); ok {
		t.Fatal("enhanced WidthRange(16) reported ok for int64-overflow segment")
	}
	if _, _, ok := enhanced.WidthRange(3); ok {
		t.Fatal("enhanced WidthRange(3) reported ok")
	}

	checksum, err := NewWithOptions("width-range-checksum", Options{Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	if first, last, ok := checksum.WidthRange(4); !ok || first != 1 || last != 8000 {
		t.Fatalf("checksum WidthRange(4) = %d..%d, %v", first, last, ok)
	}
	if first, last, ok := checksum.WidthRange(5); !ok || first != 8001 || last != 168000 {
		t.Fatalf("checksum WidthRange(5) = %d..%d, %v", first, last, ok)
	}

	signature, err := NewWithOptions("width-range-signature", Options{Signature: &SignatureOptions{Enabled: true, Length: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if first, last, ok := signature.WidthRange(4); !ok || first != 1 || last != 160000 {
		t.Fatalf("signature WidthRange(4) = %d..%d, %v (producer tag must be excluded)", first, last, ok)
	}

	custom, err := NewWithOptions("width-range-custom", Options{Alphabet: "0123456789", MinLength: 2, MaxLength: 4})
	if err != nil {
		t.Fatal(err)
	}
	if first, last, ok := custom.WidthRange(3); !ok || first != 101 || last != 1100 {
		t.Fatalf("custom WidthRange(3) = %d..%d, %v", first, last, ok)
	}

	cryptoSeed, err := StructureSeed("0123456789abcdef", Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	cryptoGen, err := cryptoSeed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := cryptoGen.WidthRange(4); ok {
		t.Fatal("crypto WidthRange(4) reported ok")
	}

	var nilGen *Generator
	if _, _, ok := nilGen.WidthRange(4); ok {
		t.Fatal("nil Generator WidthRange reported ok")
	}

	// CapacityAtWidthInt64
	intCases := []struct {
		name    string
		options Options
		width   int
		want    int64
	}{
		{"basic4", Options{}, 4, 160000},
		{"enhanced4", EnhancedOptions(), 4, 6840},
		{"checksum4", Options{Checksum: &ChecksumOptions{Enabled: true}}, 4, 8000},
		{"readability4", Options{Readability: &ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1}}, 4, 137180},
		{"crypto4", Options{Cryptographic: true}, 4, 160000},
		{"custom3", Options{Alphabet: "0123456789", MinLength: 2, MaxLength: 4}, 3, 1000},
	}
	for _, tc := range intCases {
		got, err := CapacityAtWidthInt64(tc.options, tc.width)
		if err != nil || got != tc.want {
			t.Fatalf("%s CapacityAtWidthInt64(%d) = %d, %v; want %d", tc.name, tc.width, got, err, tc.want)
		}
	}
	if got, err := CapacityAtWidthInt64(EnhancedOptions(), 16); !errors.Is(err, ErrCapacityOverflow) || got != 0 {
		t.Fatalf("CapacityAtWidthInt64 enhanced 16 = %d, %v; want ErrCapacityOverflow", got, err)
	}
	if _, err := CapacityAtWidthInt64(EnhancedOptions(), 3); !errors.Is(err, ErrInvalidLength) || errors.Is(err, ErrCapacityOverflow) {
		t.Fatalf("CapacityAtWidthInt64 out of range error = %v, want ErrInvalidLength", err)
	}
	if _, err := CapacityAtWidthInt64(Options{Alphabet: "x"}, 4); !errors.Is(err, ErrInvalidAlphabet) {
		t.Fatalf("CapacityAtWidthInt64 invalid options error = %v, want ErrInvalidAlphabet", err)
	}
}

func TestSlotWidthBig(t *testing.T) {
	basic, err := NewWithOptions("slot-width-big-basic", Options{})
	if err != nil {
		t.Fatal(err)
	}
	bigCases := []struct {
		slot *big.Int
		want int
	}{
		{big.NewInt(1), 4},
		{big.NewInt(160000), 4},
		{big.NewInt(160001), 5},
		{big.NewInt(TotalSlots), 12},
	}
	for _, tc := range bigCases {
		got, err := basic.SlotWidthBig(tc.slot)
		if err != nil || got != tc.want {
			t.Fatalf("basic SlotWidthBig(%s) = %d, %v; want %d", tc.slot, got, err, tc.want)
		}
		if delegated, err := basic.SlotWidth(tc.slot.Int64()); err != nil || delegated != got {
			t.Fatalf("SlotWidth(%d) = %d, %v; want delegation %d", tc.slot.Int64(), delegated, err, got)
		}
	}
	for _, bad := range []*big.Int{
		nil,
		big.NewInt(0),
		big.NewInt(-1),
		new(big.Int).Add(big.NewInt(TotalSlots), big.NewInt(1)),
	} {
		if _, err := basic.SlotWidthBig(bad); !errors.Is(err, ErrExhausted) {
			t.Fatalf("basic SlotWidthBig(%v) error = %v, want ErrExhausted", bad, err)
		}
	}

	enhanced, err := NewWithOptions("slot-width-big-enhanced", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	enhancedTotal, err := CapacityForOptionsBig(EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	if width, err := enhanced.SlotWidthBig(enhancedTotal); err != nil || width != 16 {
		t.Fatalf("enhanced SlotWidthBig(total) = %d, %v; want 16", width, err)
	}
	if _, err := enhanced.SlotWidthBig(new(big.Int).Add(enhancedTotal, big.NewInt(1))); !errors.Is(err, ErrExhausted) {
		t.Fatalf("enhanced SlotWidthBig(total+1) error = %v, want ErrExhausted", err)
	}
	if width, err := enhanced.SlotWidthBig(big.NewInt(math.MaxInt64)); err != nil || width < 4 || width > 16 {
		t.Fatalf("enhanced SlotWidthBig(MaxInt64) = %d, %v", width, err)
	}

	// Checksum width includes the checksum character.
	checksum, err := NewWithOptions("slot-width-big-checksum", Options{Checksum: &ChecksumOptions{Enabled: true}})
	if err != nil {
		t.Fatal(err)
	}
	if width, err := checksum.SlotWidthBig(big.NewInt(8000)); err != nil || width != 4 {
		t.Fatalf("checksum SlotWidthBig(8000) = %d, %v; want 4", width, err)
	}
	if width, err := checksum.SlotWidthBig(big.NewInt(8001)); err != nil || width != 5 {
		t.Fatalf("checksum SlotWidthBig(8001) = %d, %v; want 5", width, err)
	}

	// Producer signature tag is excluded from the reported width.
	signature, err := NewWithOptions("slot-width-big-signature", Options{Signature: &SignatureOptions{Enabled: true, Length: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if width, err := signature.SlotWidthBig(big.NewInt(160001)); err != nil || width != 5 {
		t.Fatalf("signature SlotWidthBig(160001) = %d, %v; want 5", width, err)
	}

	cryptoSeed, err := StructureSeed("0123456789abcdef", Options{Cryptographic: true})
	if err != nil {
		t.Fatal(err)
	}
	cryptoGen, err := cryptoSeed.Generator()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cryptoGen.SlotWidthBig(big.NewInt(1)); !errors.Is(err, ErrSequentialSlotOrderUnavailable) {
		t.Fatalf("crypto SlotWidthBig error = %v, want ErrSequentialSlotOrderUnavailable", err)
	}
}

func TestFirstSlotForWidthAndSlotWidth(t *testing.T) {
	basic, err := NewWithOptions("slot-width-basic", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if first, err := basic.FirstSlotForWidth(4); err != nil || first.String() != "1" {
		t.Fatalf("basic FirstSlotForWidth(4) = %v, %v; want 1", first, err)
	}
	if first, err := basic.FirstSlotForWidth(5); err != nil || first.String() != "160001" {
		t.Fatalf("basic FirstSlotForWidth(5) = %v, %v; want 160001", first, err)
	}
	// Returned values must be copies.
	first, _ := basic.FirstSlotForWidth(4)
	first.SetInt64(999)
	if again, _ := basic.FirstSlotForWidth(4); again.String() != "1" {
		t.Fatalf("FirstSlotForWidth returned aliased value: %s", again)
	}
	if _, err := basic.FirstSlotForWidth(3); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("basic FirstSlotForWidth(3) error = %v, want ErrInvalidLength", err)
	}
	if _, err := basic.FirstSlotForWidth(13); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("basic FirstSlotForWidth(13) error = %v, want ErrInvalidLength", err)
	}

	slotWidthCases := []struct {
		slot int64
		want int
	}{
		{1, 4},
		{160000, 4},
		{160001, 5},
		{3360000, 5},
		{TotalSlots, 12},
	}
	for _, tc := range slotWidthCases {
		got, err := basic.SlotWidth(tc.slot)
		if err != nil || got != tc.want {
			t.Fatalf("basic SlotWidth(%d) = %d, %v; want %d", tc.slot, got, err, tc.want)
		}
	}
	for _, bad := range []int64{0, -1, TotalSlots + 1} {
		if width, err := basic.SlotWidth(bad); !errors.Is(err, ErrExhausted) {
			t.Fatalf("basic SlotWidth(%d) = %d, %v; want ErrExhausted", bad, width, err)
		}
	}

	enhanced, err := NewWithOptions("slot-width-enhanced", EnhancedOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		slot int64
		want int
	}{
		{1, 4},
		{6840, 4},
		{6841, 5},
		{137161, 5},
		{137162, 6},
	} {
		got, err := enhanced.SlotWidth(tc.slot)
		if err != nil || got != tc.want {
			t.Fatalf("enhanced SlotWidth(%d) = %d, %v; want %d", tc.slot, got, err, tc.want)
		}
	}
	if first, err := enhanced.FirstSlotForWidth(5); err != nil || first.String() != "6841" {
		t.Fatalf("enhanced FirstSlotForWidth(5) = %v, %v; want 6841", first, err)
	}
	if width, err := enhanced.SlotWidth(math.MaxInt64); err != nil || width < 4 || width > 16 {
		t.Fatalf("enhanced SlotWidth(MaxInt64) = %d, %v", width, err)
	}
	if _, err := enhanced.FirstSlotForWidth(17); !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("enhanced FirstSlotForWidth(17) error = %v, want ErrInvalidLength", err)
	}

	// Signature tag length is excluded from the reported core width segment.
	signature, err := NewWithOptions("slot-width-signature", Options{Signature: &SignatureOptions{Enabled: true, Length: 4}})
	if err != nil {
		t.Fatal(err)
	}
	if width, err := signature.SlotWidth(1); err != nil || width != 4 {
		t.Fatalf("signature SlotWidth(1) = %d, %v; want 4", width, err)
	}
	if width, err := signature.SlotWidth(160001); err != nil || width != 5 {
		t.Fatalf("signature SlotWidth(160001) = %d, %v; want 5", width, err)
	}
	if first, err := signature.FirstSlotForWidth(5); err != nil || first.String() != "160001" {
		t.Fatalf("signature FirstSlotForWidth(5) = %v, %v", first, err)
	}
}
