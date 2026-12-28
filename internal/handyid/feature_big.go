package handyid

import (
	"errors"
	"fmt"
	"math/big"
)

// Big-integer Feistel permutation used by the optional-feature encoding path.
// Format v1's original int64 path in handyid.go is untouched; this path makes
// enhanced policies (for example total length up to 16 with a checksum) and
// large custom capacities representable without int64 overflow.

func (g *Generator) roundValueBig(value, modulus *big.Int, round int) *big.Int {
	x := new(big.Int).Mod(value, modulus)
	square := new(big.Int).Mul(x, x)
	square.Mod(square, modulus)
	square.Mul(square, big.NewInt(g.coeffs[round].k2))
	square.Mod(square, modulus)
	linear := new(big.Int).Mul(x, big.NewInt(g.coeffs[round].k1))
	linear.Mod(linear, modulus)
	result := square.Add(square, linear)
	result.Add(result, big.NewInt(g.coeffs[round].k0))
	result.Add(result, big.NewInt(int64(round)*g.coeffs[round].salt))
	result.Mod(result, modulus)
	return result
}

func (g *Generator) moduliBig(width int) (leftMod, rightMod *big.Int) {
	leftDigits := width / 2
	rightDigits := width - leftDigits
	base := big.NewInt(g.base)
	leftMod = new(big.Int).Exp(base, big.NewInt(int64(leftDigits)), nil)
	rightMod = new(big.Int).Exp(base, big.NewInt(int64(rightDigits)), nil)
	return leftMod, rightMod
}

func (g *Generator) permuteFeatureBig(index *big.Int, width int) *big.Int {
	leftMod, rightMod := g.moduliBig(width)
	a := new(big.Int).Quo(index, rightMod)
	b := new(big.Int).Mod(index, rightMod)
	aMod, bMod := leftMod, rightMod
	for round := 0; round < feistelRounds; round++ {
		f := g.roundValueBig(b, aMod, round)
		f.Mod(f, aMod)
		sum := new(big.Int).Add(a, f)
		sum.Mod(sum, aMod)
		a, b = b, sum
		aMod, bMod = bMod, aMod
	}
	result := new(big.Int).Mul(a, rightMod)
	result.Add(result, b)
	return result
}

func (g *Generator) permuteFeatureInverseBig(value *big.Int, width int) *big.Int {
	leftMod, rightMod := g.moduliBig(width)
	a := new(big.Int).Quo(value, rightMod)
	b := new(big.Int).Mod(value, rightMod)
	for round := feistelRounds - 1; round >= 0; round-- {
		aMod := leftMod
		if round%2 == 1 {
			aMod = rightMod
		}
		f := g.roundValueBig(a, aMod, round)
		f.Mod(f, aMod)
		prev := new(big.Int).Sub(b, f)
		prev.Mod(prev, aMod)
		a, b = prev, a
	}
	result := new(big.Int).Mul(a, rightMod)
	result.Add(result, b)
	return result
}

// TotalSlotsBig returns the capacity for any configuration. For the original
// format v1 it equals [Generator.TotalSlots]; for optional-feature and
// enhanced profiles it can exceed int64.
func (g *Generator) TotalSlotsBig() *big.Int {
	if g.features != nil && g.featureTotal != nil {
		return new(big.Int).Set(g.featureTotal)
	}
	return big.NewInt(g.total)
}

// EncodeSlotBig encodes an arbitrary-precision 1-based slot. It accepts the
// full capacity for optional-feature and enhanced profiles. For generators
// without optional features the slot must fit in int64 and be within
// [1, TotalSlots()].
//
// Slots outside the addressable range, including nil or non-positive values,
// return a *CodeError with Kind [CodeErrorKindExhausted] wrapping
// [ErrExhausted]: Error() equals the legacy ErrExhausted text, errors.Is
// matches ErrExhausted, and errors.As works. Encode-path exhausted errors do
// not match [ErrInvalidCode].
func (g *Generator) EncodeSlotBig(slot *big.Int) (string, error) {
	if g.features != nil && g.features.signatureEnabled {
		return "", ErrIDSignatureKeyRequired
	}
	return g.encodeSlotBigInternal(slot)
}

func (g *Generator) encodeSlotBigInternal(slot *big.Int) (string, error) {
	if g.features == nil {
		if slot == nil || !slot.IsInt64() {
			return "", g.encodeExhaustedError()
		}
		return g.EncodeSlot(slot.Int64())
	}
	return g.encodeFeatureSlotBig(slot)
}

func (g *Generator) encodeFeatureSlotBig(slot *big.Int) (string, error) {
	if slot == nil || slot.Sign() <= 0 || slot.Cmp(g.featureTotal) > 0 {
		return "", g.encodeExhaustedError()
	}
	cfg := g.features
	if cfg.cryptographic {
		return g.encodeCryptographicSlotBig(slot)
	}
	remaining := new(big.Int).Sub(slot, big.NewInt(1))
	bigBase := big.NewInt(g.base)
	if cfg.readability != nil {
		width := cfg.minDataWidth
		var local *big.Int
		for {
			count := cfg.readability.widthCounts[width]
			if remaining.Cmp(count) < 0 {
				local = new(big.Int).Set(remaining)
				break
			}
			remaining.Sub(remaining, count)
			width++
			if width > cfg.maxDataWidth {
				return "", g.encodeExhaustedError()
			}
		}
		permuted := cfg.readability.permute(local, width, g.seed)
		data, err := cfg.readability.unrank(permuted, width, g.alphabet)
		if err != nil {
			if errors.Is(err, ErrExhausted) {
				return "", g.encodeExhaustedError()
			}
			return "", err
		}
		return g.attachChecksum(data), nil
	}
	capacity := new(big.Int).Exp(bigBase, big.NewInt(int64(cfg.minDataWidth)), nil)
	width := cfg.minDataWidth
	var local *big.Int
	for {
		if remaining.Cmp(capacity) < 0 {
			local = new(big.Int).Set(remaining)
			break
		}
		remaining.Sub(remaining, capacity)
		width++
		if width > cfg.maxDataWidth {
			return "", g.encodeExhaustedError()
		}
		capacity.Mul(capacity, bigBase)
	}
	index := g.permuteFeatureBig(local, width)
	out := make([]byte, width)
	value := new(big.Int).Set(index)
	digit := new(big.Int)
	for i := width - 1; i >= 0; i-- {
		value.DivMod(value, bigBase, digit)
		out[i] = g.alphabet[digit.Int64()]
	}
	return g.attachChecksum(string(out)), nil
}

func (g *Generator) encodeFeatureSlot(slot int64) (string, error) {
	if slot < 1 {
		return "", g.encodeExhaustedError()
	}
	return g.encodeFeatureSlotBig(big.NewInt(slot))
}

// DecodeSlotBig decodes a code to an arbitrary-precision 1-based slot.
func (g *Generator) DecodeSlotBig(code string) (*big.Int, error) {
	if g.features != nil && g.features.signatureEnabled {
		return nil, ErrIDSignatureKeyRequired
	}
	return g.decodeSlotBigInternal(code)
}

func (g *Generator) decodeSlotBigInternal(code string) (*big.Int, error) {
	if g.features == nil {
		slot, err := g.DecodeSlot(code)
		if err != nil {
			return nil, err
		}
		return big.NewInt(slot), nil
	}
	return g.decodeFeatureSlotBig(code)
}

func (g *Generator) decodeFeatureSlot(code string) (int64, error) {
	slot, err := g.decodeFeatureSlotBig(code)
	if err != nil {
		return 0, err
	}
	if !slot.IsInt64() {
		return 0, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
	}
	return slot.Int64(), nil
}

func (g *Generator) decodeFeatureSlotBig(code string) (*big.Int, error) {
	cfg := g.features
	if cfg.cryptographic {
		return g.decodeCryptographicSlotBig(code)
	}
	if len(code) < g.minLength || len(code) > g.maxLength {
		return nil, errInvalidLengthRange(len(code), g.minLength, g.maxLength, g.baseAlphabet)
	}
	for i := 0; i < len(code); i++ {
		if indexOfByte(g.baseAlphabet, code[i]) < 0 {
			return nil, errInvalidCharacterAt(code, code[i], i, g.baseAlphabet, g.minLength, g.maxLength)
		}
	}
	var data string
	var checksumByte byte
	if cfg.checksumEnabled {
		if !cfg.checksum.verify([]byte(code)) {
			return nil, errChecksumMismatchFor(g.baseAlphabet, g.minLength, g.maxLength, cfg.checksumVersion)
		}
		data = code[:len(code)-1]
		checksumByte = code[len(code)-1]
	} else {
		data = code
	}
	width := len(data)
	if cfg.readability != nil {
		if err := cfg.readability.check([]byte(data), checksumByte); err != nil {
			return nil, newReadabilityCodeError(err, code, g.baseAlphabet, g.minLength, g.maxLength)
		}
		rank, err := cfg.readability.rank([]byte(data), width, g.alphabet)
		if err != nil {
			if errors.Is(err, ErrReadabilityViolation) {
				return nil, newReadabilityCodeError(err, code, g.baseAlphabet, g.minLength, g.maxLength)
			}
			return nil, err
		}
		local, err := cfg.readability.inversePermute(rank, width, g.seed)
		if err != nil {
			return nil, err
		}
		offset := new(big.Int)
		for w := cfg.minDataWidth; w < width; w++ {
			offset.Add(offset, cfg.readability.widthCounts[w])
		}
		slot := offset.Add(offset, local)
		slot.Add(slot, big.NewInt(1))
		if slot.Cmp(g.featureTotal) > 0 {
			return nil, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
		}
		return slot, nil
	}
	bigBase := big.NewInt(g.base)
	encoded := new(big.Int)
	for i := 0; i < len(data); i++ {
		pos := indexOfByte(g.alphabet, data[i])
		if pos < 0 {
			return nil, errInvalidCharacterAt(code, data[i], i, g.alphabet, g.minLength, g.maxLength)
		}
		encoded.Mul(encoded, bigBase)
		encoded.Add(encoded, big.NewInt(int64(pos)))
	}
	index := g.permuteFeatureInverseBig(encoded, width)
	offset := new(big.Int)
	widthCapacity := new(big.Int).Exp(bigBase, big.NewInt(int64(cfg.minDataWidth)), nil)
	for w := cfg.minDataWidth; w < width; w++ {
		offset.Add(offset, widthCapacity)
		widthCapacity.Mul(widthCapacity, bigBase)
	}
	slot := offset.Add(offset, index)
	slot.Add(slot, big.NewInt(1))
	if slot.Sign() <= 0 || slot.Cmp(g.featureTotal) > 0 {
		return nil, newExhaustedCodeError(ErrExhausted, g.baseAlphabet, g.minLength, g.maxLength)
	}
	return slot, nil
}

func errInvalidLengthRange(got, minLength, maxLength int, alphabet string) error {
	cause := fmt.Errorf("%w: length %d is outside the allowed range %d..%d",
		ErrInvalidLength, got, minLength, maxLength)
	return newCodeError(CodeErrorKindLength, cause, alphabet, minLength, maxLength)
}

func errInvalidCharacterAt(code string, ch byte, index int, alphabet string, minLength, maxLength int) error {
	cause := fmt.Errorf("%w: character %q at position %d is not in the allowed alphabet %s",
		ErrInvalidCharacter, ch, index+1, alphabet)
	return newCharacterCodeError(cause, code, alphabet, index+1, ch, minLength, maxLength)
}

func errChecksumMismatchFor(alphabet string, minLength, maxLength, version int) error {
	return newChecksumCodeError(fmt.Errorf("%w", ErrChecksumMismatch), alphabet, minLength, maxLength, version)
}

func indexOfByte(text string, ch byte) int {
	for i := 0; i < len(text); i++ {
		if text[i] == ch {
			return i
		}
	}
	return -1
}
