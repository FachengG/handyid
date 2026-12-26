package handyid

import (
	"errors"
	"fmt"
	"math/big"
)

// Int128 is a non-negative 128-bit integer assembled from two int64 halves.
// Values that fit in int64 use High == 0 and Low >= 0; larger values use the
// two's-complement bit pattern of Low plus High as the upper 64 bits:
//
//	value = High * 2^64 + uint64(Low)
//
// This is the temporary maximum representation (two int64 halves) for
// capacities that exceed int64. Values above 2^127-1 are rejected with
// [ErrCapacityOverflow].
type Int128 struct {
	High int64
	Low  int64
}

var (
	// ErrCapacityOverflow is returned when a computed capacity exceeds the
	// temporary two-int64 (128-bit, non-negative up to 2^127-1) limit.
	ErrCapacityOverflow = errors.New("handyid: capacity exceeds two int64 (128-bit) limit")
	maxInt128Big        = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
)

// Int128FromBig converts a non-negative big.Int to Int128. Values larger than
// 2^127-1 return ErrCapacityOverflow.
func Int128FromBig(value *big.Int) (Int128, error) {
	if value == nil || value.Sign() < 0 || value.Cmp(maxInt128Big) > 0 {
		return Int128{}, ErrCapacityOverflow
	}
	high := new(big.Int).Rsh(value, 64)
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	low := new(big.Int).And(value, mask)
	return Int128{
		High: int64(high.Uint64()),
		Low:  int64(low.Uint64()),
	}, nil
}

// Big converts Int128 back to a non-negative big.Int.
func (v Int128) Big() *big.Int {
	high := new(big.Int).SetInt64(v.High)
	high.Lsh(high, 64)
	low := new(big.Int).SetUint64(uint64(v.Low))
	return high.Add(high, low)
}

// String returns the decimal representation.
func (v Int128) String() string { return v.Big().String() }

// FitsInt64 reports whether the value can be represented as a non-negative
// int64 (High == 0 and Low >= 0).
func (v Int128) FitsInt64() bool { return v.High == 0 && v.Low >= 0 }

// Int64 returns the value as int64 when FitsInt64 is true; otherwise 0.
func (v Int128) Int64() int64 {
	if !v.FitsInt64() {
		return 0
	}
	return v.Low
}

// String implements fmt.Stringer for debugging.
func (v Int128) GoString() string {
	return fmt.Sprintf("Int128{High:%d, Low:%d}", v.High, v.Low)
}
