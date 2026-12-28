# Optional Features, Configuration & Operations

handyID has **one public encoding format: V1**. All capabilities are optional features, disabled by default, and never silently activated.

## Quick start: enable Enhanced with one switch

Enhanced is intentionally easy to turn on — it is a single explicit switch over V1:

- Go: `handyid.NewWithOptions(seed, handyid.Options{Enhanced: true})` (or `handyid.EnhancedOptions()`)
- JSON feature settings: `{"enhanced":true}`
- CLI: `handyid encode -seed SEED -slot 1 -enhanced`
- Python: `FeatureGenerator(seed, enhanced=True)`; JS: `encodeWithFeatures(seed, 1, undefined, {enhanced: true})`; C/C++: settings `{"enhanced":true}`; Java/C#: `ENHANCED_SETTINGS` / `EnhancedSettings`

One `enhanced=true` automatically enables the checksum character and the whole-ID no-adjacent-identical-character rule (total length 4–16), without enabling Ed25519 or requiring any other flag. Default remains `enhanced=false` (Basic V1).

Seed choice: use a high-entropy secret Master Seed when outputs must be unpredictable; if secrecy is not required, a familiar, memorable legacy seed is fine. Ids remain deterministic regardless.

## Optional Cryptographic mode (`cryptographic=true`)

Cryptographic mode keeps the existing external layout, alphabet, length segments, checksum, readability, Structured Seed, and signature behavior; it replaces only the slot-to-legal-ID permutation:

- Encoding: `slot - 1` is the zero-based legal-ID rank; `Rank_C` / `Unrank_C` cover the exact legal ID set (including checksum and readability boundary constraints). NIST SP 800-38G FF1 (AES-256, 10 rounds, radix=2, length `n = ceil(log2(N))`) permutes `[0, 2^n-1]`; Cycle Walking restricts the result to `[0, N-1]`.
- Decoding: validate length/alphabet/checksum/readability -> `Rank_C` -> inverse FF1 Cycle Walking -> recover `slot = rank + 1`.
- Key: HKDF-SHA-256 derives a 32-byte AES-256 key from the Structured Seed's 128-bit Master Seed; salt=`handyid-cryptographic-prp-v1`, info=`handyid-v1-ff1-cyclewalk-v1` + `0x00` + SHA-256 of the canonical Structured Seed config; fixed tweak=`handyid-v1-cryptographic-prp:ff1-cyclewalk-v1`. It does not reuse the encoding seed or the Ed25519 signing key.
- Requirement: a high-entropy Structured Seed (`GenerateStructuredSeed` / `StructureSeed` with a 128-bit Master Seed). Plain legacy seeds and `MigrateLegacySeed` seeds return `cryptographic_seed_required`.
- Minimum domain: NIST SP 800-38G Rev.1 2pd (public draft) requires `2^n >= 1,000,000`; smaller domains return `cryptographic_domain` explicitly. Default Basic 4–12 has `N = 4,311,578,947,360,000`, `n = 52`; Enhanced 4–16 has `n = 64`; a 4-character-only 160,000 domain is rejected. There is no silent fallback to the previous permutation.
- Capacity is unchanged: Cryptographic mode changes only the permutation; `TotalSlots` / `CapacityForOptions*` stay the same. Output lengths are no longer shortest-first: slots are permuted across the entire legal-ID rank domain, so an ID can use any allowed length and is predominantly at the configured maximum (default 4–12: about 95% of ranks are in the 12-character segment). It composes independently with checksum, readability, Enhanced, candidate correction, and Ed25519. Structured Seed `features.cryptographic` is `{"enabled":true,"suite":"ff1-cyclewalk-v1"}` and is omitted entirely when disabled so legacy canonical bytes stay identical; unknown suites return `unsupported_cryptographic_suite`.
- APIs: Go `Options{Cryptographic:true}` / `handyid.CryptographicOptions()`, `Format.Cryptographic*`; JSON settings `{"cryptographic":true}`; CLI `-cryptographic`; Python `cryptographic=True`; JS `{ cryptographic: true }`; C/C++/Java/C# settings JSON / `CRYPTOGRAPHIC_SETTINGS` / `CryptographicSettings`. Profile JSON adds optional `"cryptographic": true` (the profile `seed` must be a Structured Seed string).
- Example: Go generates a Structured Seed with `handyid.GenerateStructuredSeed(handyid.Options{Cryptographic:true})` (or `StructureSeed`), then uses `NewWithOptions(structuredString, handyid.Options{})` or `structured.Generator()`; CLI `handyid seed generate -cryptographic`, then `handyid encode -structured-seed <seed> -slot 42`.
- Security boundary and token use: FF1 is a standard cryptographic primitive, but the Cycle Walking/Rank/Unrank composition and the whole HandyID construction are not NIST-certified. With a high-entropy Structured Seed and a sufficiently large domain, IDs are keyed pseudorandom identifiers and can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, replay handling, transport protection, and key rotation. The PRP does not enlarge the ID domain (short IDs remain weak or enumerable), does not protect already-observed mappings, does not prevent chosen-slot queries, is deterministic (no per-token randomness), and seed/key leakage exposes every mapping; IDs still require separate authorization and are not a substitute for password hashing, MACs, signatures, or credential storage. All existing golden vectors stay unchanged.

## Profiles

| Profile | How to select | Default total ID length | Checksum | Adjacent restriction |
|---|---|---|---|---|
| Basic | zero `Options{}` (default) | 4–12 | off | off |
| Enhanced | `Options{Enhanced: true}` / `-enhanced` / `{"enhanced":true}` | 4–16 | on (1 char) | no two identical adjacent characters across the entire final ID, including checksum boundary |
| Custom | explicit feature options | defaults 4–12 | per option | per option |

Enhanced is a fixed preset over V1: it is equivalent to enabling checksum v1 and Readability with `max_consecutive_same=1, check_checksum_boundary=true`. Contradictory Enhanced settings (checksum disabled, repeats allowed, min length < 2, max > 16) return `invalid_enhanced_profile` / `invalid_length`. Enhanced does not enable Ed25519. In Go, `EnhancedOptions()` returns the profile marker `Options{Enhanced: true}` and leaves the pointer subfields `Checksum`, `Readability`, `CandidateCorrection`, and `Signature` nil and sets `Cryptographic` to false; option resolution expands the marker to the fixed Enhanced settings. Do not mutate the returned value's subfields in place; construct explicit `Options` fields (or copy and set them) for custom feature settings.

Capacity values (default alphabet, 20 chars):

- Plain V1 4–12 total: `4,311,578,947,360,000`
- Checksum feature 4–12 total (data width 3–11): `215,578,947,368,000`
- Checksum aligned `MinLength=5, MaxLength=13` (data width 4–12): `4,311,578,947,360,000`
- Checksum 4–16 total: `34,492,631,578,947,368,000`
- Readability only, `max_consecutive_same=1` and no checksum, 4–12 total: `2,459,238,798,954,780`
- Enhanced 4–12 total: `122,961,936,936,618`
- Enhanced 4–16 (checksum + no adjacent equality, default): `16,024,522,975,128,986,079`

### Short ID examples (`seed = "42"`, slot `1`)

| Configuration | CLI flags | Short ID | Decomposition |
| --- | --- | --- | --- |
| Basic (default) | (none) | `y4PR` | `unid` `y4PR` |
| Checksum, default bounds 4–12 | `-checksum` | `43Ra` | `unid` `43R` + checksum `a` |
| Checksum aligned to the 4-char unid | `-checksum -min-length 5 -max-length 13` | `y4PRf` | `unid` `y4PR` + checksum `f` |
| Enhanced | `-enhanced` | `r4JF` | 3 data chars + checksum |
| Readability only, no adjacent equal | `-readability -max-consecutive-same 1` | `3FfH` | `unid` `3FfH` |

`handyid` below is the CLI binary (the WASI build uses the same flags); it prints JSON:

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}
handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}
handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}
handyid encode -seed 42 -slot 1 -readability -max-consecutive-same 1
# {"code":"3FfH","ok":true}
handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code r4JF -enhanced
# {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code TTTT -readability -max-consecutive-same 1
# {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}
```

The adjacent-character rule rejects `TTTT` even though every character is in the alphabet and the length is valid. Equivalent Go API outputs:

```go
gBasic := handyid.New("42")
code, _ := gBasic.EncodeSlot(1)
fmt.Println(code) // "y4PR" (string)

gChecksum, _ := handyid.NewWithOptions("42", handyid.Options{
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gChecksum.EncodeSlot(1)
fmt.Println(code) // "43Ra" (string)

gAligned, _ := handyid.NewWithOptions("42", handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gAligned.EncodeSlot(1)
fmt.Println(code) // "y4PRf" (string)

gEnhanced, _ := handyid.NewWithOptions("42", handyid.Options{Enhanced: true})
code, _ = gEnhanced.EncodeSlot(1)
fmt.Println(code) // "r4JF" (string)

gReadable, _ := handyid.NewWithOptions("42", handyid.Options{
	Readability: &handyid.ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
})
code, _ = gReadable.EncodeSlot(1)
fmt.Println(code) // "3FfH" (string)
```

### Capacity effect of the adjacent-character rule

Enabling adjacent-identical-character detection (Enhanced, or readability `max_consecutive_same=1`) shrinks the number of valid IDs at every length:

| Total length | Plain V1 segment (`20^length`) | Enhanced segment (1 checksum char + no adjacent equal) |
| --- | --- | --- |
| 4 | `160,000` | `6,840` |
| 5 | `3,200,000` | `130,321` |
| 12 | `4,096,000,000,000,000` | `116,490,256,415,280` |

For base 20, a data string with no adjacent identical characters grows by about 19 choices instead of 20 per extra character (`20 * 19^(n-1)` before checksum filtering), and the checksum must also differ from its neighbor. With checksum enabled, one character of the configured total length is reserved for the checksum (for example Enhanced total length 4 has only 3 data characters). Therefore each length segment fills ("is consumed") much faster and IDs move to longer lengths sooner; the total capacity for the same length range is much smaller. Enhanced's default 4–16 total (`16,024,522,975,128,986,079`) is larger than plain 4–12 (`4,311,578,947,360,000`) only because Enhanced defaults to max total length 16 rather than 12; at the same 4–12 range, Enhanced has `122,961,936,936,618` valid IDs.

```go
plain, _ := handyid.CapacityForOptions(handyid.Options{})
fmt.Println(plain) // 4311578947360000 (int64)

checksumCap, _ := handyid.CapacityForOptions(handyid.Options{
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
fmt.Println(checksumCap) // 215578947368000 (int64)

readableCap, _ := handyid.CapacityForOptions(handyid.Options{
	Readability: &handyid.ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
})
fmt.Println(readableCap) // 2459238798954780 (int64)

enhancedCap, _ := handyid.CapacityForOptionsBig(handyid.Options{Enhanced: true})
fmt.Println(enhancedCap) // 16024522975128986079 (*big.Int)

enhanced12Cap, _ := handyid.CapacityForOptionsBig(handyid.Options{
	Enhanced: true, MinLength: 4, MaxLength: 12,
})
fmt.Println(enhanced12Cap) // 122961936936618 (*big.Int)
```

## Capacity representation (> int64)

Inputs and outputs of the capacity APIs:

- **Inputs**: alphabet (empty string / `NULL` selects `BaseAlphabet`), `min_length`/`max_length` (`0` selects defaults `4`/`12`), and feature settings. Go takes `Options{Alphabet, MinLength, MaxLength, Checksum, Readability, Enhanced, Signature, Cryptographic}`; the C ABI takes `alphabet`, `min_length`, `max_length`, and `settings_json` (the same feature settings JSON as encode/decode): `handyid_capacity_for_options(alphabet, min_length, max_length, settings_json, &total)` / `handyid_capacity_for_options_128(alphabet, min_length, max_length, settings_json, &high, &low)`.
- **Outputs**: status + capacity. Int64-only APIs return one `int64` (or fail with `ErrCapacityOverflow` / `capacity_overflow` when it does not fit). The `*_128` APIs return two **signed int64** halves, `High` and `Low` (Go `Int128{High, Low}`; C `long long* high_out, long long* low_out`; C++ `handyid::Int128{high, low}`; Java `long[]{high, low}`; C# `HandyId.Int128(High, Low)`).

When the capacity fits int64, `High == 0` and `Low >= 0` (`FitsInt64()` is true; use the single-int64 API). Otherwise `Low` is signed but must be reinterpreted as an unsigned 64-bit two's-complement value:

`value = High * 2^64 + uint64(Low)`

High-level bindings return one reconstructed value: Python `capacity_for_options(...)` / `FeatureGenerator.total_slots()` return Python `int`; JS `capacityForOptions(...)` returns `BigInt`. Reconstruct manually from `(high, low)`:

- Python: `(high << 64) + (low & ((1 << 64) - 1))`
- JS: `(BigInt(high) << 64n) + BigInt.asUintN(64, BigInt(low))`
- Go:

```go
value := new(big.Int).SetInt64(high)
value.Lsh(value, 64)
value.Add(value, new(big.Int).SetUint64(uint64(low)))
```

Real outputs (default alphabet, seed-independent):

| Configuration | High | Low | `FitsInt64()` | Reconstructed capacity |
| --- | ---: | ---: | --- | ---: |
| Basic 4–12 | `0` | `4311578947360000` | true | `4311578947360000` |
| Checksum 4–12 | `0` | `215578947368000` | true | `215578947368000` |
| Enhanced 4–16 | `0` | `-2422221098580565537` | false | `16024522975128986079` |
| Checksum 4–16 | `1` | `-2400856568471735232` | false | `34492631578947368000` |

`High == 0` with a negative `Low` still represents a capacity above int64, because `uint64(Low)` is large. The temporary limit is two int64 halves, non-negative range `0..2^127-1`; larger configurations return `capacity_overflow` (`ErrCapacityOverflow`). APIs:

- Go: `Int128{High, Low}`, `CapacityForOptions128`, `CapacityForOptionsBig`; `Int128` helpers `Big() *big.Int`, `String() string`, `FitsInt64() bool`, `Int64() int64`. `CapacityForOptions` returns `ErrCapacityOverflow` when the value does not fit int64.
- C: `handyid_capacity_for_options(... long long* total_out)` for int64 values; `handyid_capacity_for_options_128(... long long* high_out, long long* low_out)` for two-int64 values.
- Python: `capacity_for_options(...)` and `FeatureGenerator.total_slots()` return a Python `int` reconstructed from the two int64 halves.
- JS: `capacityForOptions(...)` returns a `BigInt` reconstructed from the two int64 halves.
- C++: `capacityForOptions128(...)` returns `handyid::Int128{high, low}` (`capacityForOptions` remains int64-only).
- Java: `capacityForOptions128(...)` returns `long[] {high, low}` (existing `capacityForOptions` remains int64-only).
- C#: `CapacityForOptions128(...)` returns `HandyId.Int128(High, Low)` with `FitsInt64`, `ToBigInteger()`, `ToString()` (existing `CapacityForOptions` remains int64-only).

### Format overflow, width segments, and profile constants (Go)

Profile constants: `BasicMinLength = 4`, `BasicMaxLength = 12`, `BasicTotalSlots = 4311578947360000`, `EnhancedMinLength = 4`, `EnhancedMaxLength = 16`; `SeedKindInvalid = "invalid"`. `BasicMinLength`, `BasicMaxLength`, `BasicTotalSlots`, `EnhancedMinLength`, `EnhancedMaxLength`, and `SeedKindInvalid` are compile-time constants; `BasicTotalSlots` is an `int64` constant equal to `TotalSlots` (tests enforce equality).

`Format.TotalSlots` remains `0` when capacity exceeds `int64` for backward compatibility; `Format.TotalSlotsText` holds the exact decimal. `Generator.TotalSlots()` also returns `0` for overflow-capable formats (for example Enhanced 4–16 returns `0`); use `TotalSlotsBig()`, `MaxInt64Slot()`, and `SlotFitsInt64()` instead. Use `Format.TotalSlotsOverflowsInt64() bool` and `Format.TotalSlotsBig() (*big.Int, error)` instead of reading `TotalSlots` alone. On `Generator`, use `TotalSlotsBig() *big.Int`, `TotalSlotsOverflowsInt64() bool`, `MaxInt64Slot() int64` (`min(total, math.MaxInt64)`), and `SlotFitsInt64(*big.Int) bool` (positive, at most capacity, and int64-representable). Basic formats always fit `int64` with exact `TotalSlots`. Verified: Basic `FormatV1()` has `TotalSlots = 4311578947360000`, empty `TotalSlotsText`, `TotalSlotsOverflowsInt64() == false`; Enhanced 4–16 has `TotalSlots = 0`, `TotalSlotsText = "16024522975128986079"`, `TotalSlotsOverflowsInt64() == true`, `TotalSlotsBig() = 16024522975128986079`; Checksum 4–16 has `TotalSlotsText = "34492631578947368000"`.

Width segment APIs: `WidthSegment{Width int; Capacity, FirstSlot, LastSlot *big.Int}`, package `WidthSegments(options)`, `CapacityAtWidth(options, width)`, `CapacityAtWidthInt64(options, width)`, and `Generator.WidthSegments()`, `CapacityAtWidth(width)`, `FirstSlotForWidth(width)`, `SlotWidth(slot)`, `SlotWidthBig(slot)`, `WidthRange(width)`. Widths outside the configured range return an error wrapping `ErrInvalidLength`; `FirstSlotForWidth`/`SlotWidth`/`SlotWidthBig` return `ErrSequentialSlotOrderUnavailable` in Cryptographic mode, and `SlotWidthBig` returns `ErrExhausted` for nil/non-positive/out-of-range slots (with `SlotWidth` delegating to it). `Width` is the configured **total ID length including checksum and excluding any producer signature tag** (the tag is appended after the core). `FirstSlot`/`LastSlot` are inclusive 1-based cumulative boundaries, `nil` in Cryptographic mode even though `Capacity` stays exact. Overflow-safe convenience helpers: `WidthSegment.CapacityInt64()`, `FirstSlotInt64()`, `LastSlotInt64()` return `(int64, bool)` and are nil-safe (false for a nil receiver or value outside `int64`); `Generator.WidthRange(width)` returns `(firstSlot, lastSlot int64, ok bool)` with `ok` false for a nil generator, out-of-range width, Cryptographic mode, or a non-int64 boundary (a final segment can have `FirstSlotInt64` succeed while `LastSlotInt64` fails; for Enhanced width 16 the first slot `843395946148059520` fits while the last slot `16024522975128986079` does not); `CapacityAtWidthInt64` returns an error wrapping `ErrCapacityOverflow` when the width capacity exceeds `int64`. `WidthSegments` recomputes fresh `big.Int` values on every call; cache the result on hot paths. Verified Enhanced 4–16: width 4 capacity `6840` (`1..6840`), width 5 `130321` (`6841..137161`), width 6 `2476440` (`137162..2613601`), width 12 `116490256415280` (`6471680521339..122961936936618`); sum 4–16 `16024522975128986079`, sum 4–12 `122961936936618`. Verified helpers: Enhanced width 4 `CapacityInt64() == (6840, true)`, `FirstSlotInt64() == (1, true)`, `LastSlotInt64() == (6840, true)`; `WidthRange(4) == (1, 6840, true)`; `WidthRange(12) == (6471680521339, 122961936936618, true)`; `WidthRange(3)` has `ok == false`; Cryptographic mode `WidthRange(4)` has `ok == false`; `CapacityAtWidthInt64(EnhancedOptions(), 16)` wraps `ErrCapacityOverflow`; `CapacityAtWidthInt64(EnhancedOptions(), 3)` wraps `ErrInvalidLength`. Other verified width-4 capacities: Checksum 4–12 `8000`, readability-only `maxConsecutiveSame=1` `137180`, Basic `160000` (Basic width 5 `3200000`). See `docs/GO-API.md` for runnable examples.

## Checksum feature (also part of Enhanced)

- Alphabet size 20 only; other sizes return `unsupported_checksum_base`.
- Algorithm version 1: Damm-style symbol over a fixed 20×20 totally anti-symmetric quasigroup table (order 4 × order 5 product). Each row/column is a permutation of 0..19, diagonal is 0, and `Q[Q[c][x]][y] != Q[Q[c][y]][x]` for all `c`, `x != y`.
- Initial state is bound to total code length: `initial = totalLength % 20`.
- Data symbols are mapped through the configured **raw** alphabet order (not shuffled); checksum does not depend on seed. The checksum is seed-independent and cannot detect a seed mismatch; to reject cross-seed codes use the per-component short producer signature (see below) or Ed25519-signed Structured Seeds for seed provenance.
- Encode: append one checksum character; total data width = total length − 1. Decode verifies checksum before data inversion.
- Detects all single-character substitutions and all adjacent transpositions (including data/checksum boundary); two-character errors are not guaranteed (4-char exhaustive measured miss rate 5.2632%). Checksum does not validate seed, database existence, encryption, or malicious forgery.

Config JSON/C ABI settings: `{"checksum":{"enabled":true,"version":1}}`.

## Readability Optimization

Options: `ReadabilityOptions` / JSON `{"readability":{"enabled":true,"max_consecutive_same":2,"max_total_occurrences_per_character":0,"forbidden_patterns":["RRR"],"check_checksum_boundary":false}}`.

All readability checks apply to the **complete final generated ID** (the data characters plus the trailing checksum character when checksum is enabled), not only to the data segment. When checksum is disabled the final ID is the data segment.

- `max_consecutive_same`: maximum run of identical characters across the whole final ID; 0 selects default 2 (so `RRR` forbidden, `RR` allowed). Set `1` to forbid adjacent equal characters anywhere in the final ID, including the data/checksum boundary.
- `max_total_occurrences_per_character`: per-character limit across the whole final ID, including the checksum character (0 = unlimited).
- `forbidden_patterns`: substrings forbidden anywhere in the whole final ID, including patterns ending at or crossing into the checksum character; characters must belong to the alphabet; patterns are sorted/deduplicated in canonical config.
- `check_checksum_boundary`: retained for compatibility (explicit true without checksum is rejected). Whenever checksum and readability are enabled, all readability checks automatically cover the checksum character, so omitting or setting this field to false never weakens the whole-ID constraint. Enhanced sets `max_consecutive_same=1` and covers the whole final ID as well.
- Implementation: deterministic rank/unrank over the constrained **valid final-ID space** using finite-state DP/Aho-Corasick automaton + affine bijection over valid ranks. Candidates that violate any rule (adjacent duplicates at the data/checksum boundary, a forbidden pattern completed by the checksum, or an occurrence limit exceeded because of the checksum) are skipped during deterministic enumeration, but valid final IDs are assigned contiguous ranks and the mapping remains a bijection: `decode(encode(slot)) == slot` with no database lookup and no retry loop. No rejection sampling and no post-generation character edits. Capacity is the sum of exact per-width valid-string counts. Zero-capacity segment returns `readability_capacity`; a slot beyond capacity returns `exhausted`. A constraint with `max_occurrences` + no patterns + no checksum boundary uses a symmetric compressed DP; other combinations use general state DP. Cryptographic mode permutes ranks over the same valid-ID set; Ed25519 signatures are attached only to Structured Seeds and never change or append to IDs, so generated IDs with signing enabled still satisfy all readability rules.

Validation helpers (Go): `ValidateEnhancedCode(code)` / `ValidEnhancedCode(code)` validate the fixed Enhanced profile without a seed (equivalent to `ValidateCode(code, EnhancedOptions())`) and do **not** trim; `ValidateEnhancedCodeNormalized(code)` / `ValidEnhancedCodeNormalized(code)` trim surrounding whitespace with `Normalize` and validate. `ValidateCodeNormalized(code, options)` / `ValidCodeNormalized(code, options)` likewise trim before `ValidateCode`. `Normalize`/`strings.TrimSpace` semantics trim U+0085 but not U+FEFF (JavaScript's `trim()` differs). Checks run in order and stop at the first failure: length → character → checksum → readability. `ValidateChecksum` checks checksum format and symbol only (no seed, no readability) and returns `*CodeError` for length/character/checksum-symbol failures (configuration errors such as disabled checksum remain plain sentinels). Invalid-code errors from decode/validation paths (`DecodeSlot`, `ValidateCode`, `ValidateChecksum`, `ValidateEnhancedCode`, ...) are `*CodeError` with `Kind` (`CodeErrorKindLength`, `CodeErrorKindCharacter`, `CodeErrorKindChecksum`, `CodeErrorKindReadability`, `CodeErrorKindExhausted`), `Position` (1-based byte position for character/readability errors), `Character` (raw byte), `CharacterRune` (decoded UTF-8 rune at `Position`, or 0 when unavailable/invalid; for example `"éabc"` reports `Position` 1, `Character` `0xC3`, `CharacterRune` `'é'`, while the legacy message shows `'Ã'`), `AllowedAlphabet`, `MinLength`, `MaxLength`, `ChecksumVersion`; readability violations also fill `Position`/`Character`/`CharacterRune` (Enhanced `"3337"` reports `Kind` readability, `Position` 2, `Character` `'3'`, `CharacterRune` `'3'`). Legacy error text and `errors.Is` sentinel matches (including `ErrInvalidCode`) are preserved, and CLI error classifications are unchanged. Encode-path out-of-range errors from `EncodeSlot`, `EncodeSlotBig`, `SignSlot`/`SignSlotBig`, `Encode`, `EncodeWithAlphabet`, and `EncodeWithOptions` are also `*CodeError` with `Kind` `CodeErrorKindExhausted`, keep the legacy `handyid: identifier slot space exhausted` text, match `ErrExhausted` via `errors.Is`, and do **not** match `ErrInvalidCode` (decode-path exhausted errors keep matching both). Verified examples: `ValidateEnhancedCode("r4JF")` is valid; `ValidateEnhancedCode("3337")` returns `handyid: readability constraint violated: character '3' repeats more than 1 times consecutively`; `ValidEnhancedCode("3337")` is false; `ValidEnhancedCodeNormalized(" r4JF ")` is true. See `docs/GO-API.md` for the full decision table and `CodeError` examples.

### Decoding with a Structured Seed (features are embedded)

A Structured Seed records the full configuration (`alphabet`, `min_length`, `max_length`, and enabled `features` such as `readability` or producer signature layout). When using `-structured-seed`, do **not** repeat those feature/alphabet/length flags: `encode`/`decode`/`validate` read them from the seed. The CLI rejects combining `-structured-seed` with `-seed` or any explicit configuration flag — `-seed`, `-alphabet`, `-min-length`, `-max-length`, `-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern`, `-check-checksum-boundary`, `-candidate-correction`, `-profile-file`, `-key-id`, `-producer-signature-length`, and `-producer-signature-placement` — with `usage`: `-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`. A structured seed passed via `-seed` is also rejected when combined with those flags (`usage`: `a structured -seed cannot be combined with explicit feature/alphabet/length flags`). In `encode`/`decode`/`validate`, the conflict is reported first even when `-checksum-version` or `-producer-signature-length/-producer-signature-placement` is supplied without its prerequisite flag; `suggest-corrections` uses the shorter message `-structured-seed cannot be combined with explicit feature/alphabet/length flags` (and still reports `-checksum-version requires -checksum` first when that prerequisite is missing). `-producer-key`, `-signature-public-key`, and `-allow-unverified-signature` remain allowed with a structured seed; the producer signature key is supplied at encode/decode/validate time while the layout comes from the seed (`validate` verifies signed structured-seed IDs and returns `signature_ok`/`tag`).

```bash
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(handyid seed generate -seed "$MASTER" -readability -max-consecutive-same 1 | jq -r .structured_seed)
handyid encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"hRtf","ok":true}
handyid decode -structured-seed "$STRUCTURED" -code hRtf
# {"code":"hRtf","ok":true,"slot":1,"slot_text":"1"}
handyid decode -structured-seed "$STRUCTURED" -code TTTT
# {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}
handyid decode -structured-seed "$STRUCTURED" -code hRtf -readability -max-consecutive-same 1
# {"ok":false,"error":"usage","message":"-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags"}
```

For a legacy seed such as `-seed 42`, decoding must still pass the matching feature flags (`handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13` or `handyid decode -seed 42 -code TTTT -readability -max-consecutive-same 1`); the Structured Seed path does not need them.

## Candidate Corrections (explicit only)

`SuggestCorrections(input, CorrectionOptions)` / CLI `suggest-corrections`. Never runs inside Encode/Decode, never modifies input, never auto-picks.

Candidates generated: single-character substitution, adjacent swap, optional non-adjacent swap (heuristic, separate operation label), and one-character insertion/deletion only when `ExpectedLength` explicitly names a valid length differing by one. All candidates must satisfy length, alphabet, enabled checksum, and enabled readability rules. Deduplicated and deterministically sorted. Status: `VALID`, `UNIQUE_CANDIDATE`, `MULTIPLE_CANDIDATES`, `NO_CANDIDATE`, `INVALID_LENGTH`, `INVALID_CHARACTER`. `checksum_validated=false` when checksum feature is off. A single checksum does not guarantee unique correction.

## Local Seed Profiles

JSON file schema (`schema_version` optional, currently 1; unknown fields ignored for forward compatibility):

```json
{
  "schema_version": 1,
  "active_key_id": "K002",
  "profiles": [
    {"key_id":"K001","format_version":1,"seed":"old-seed","min_length":4,"max_length":12},
    {"key_id":"K002","format_version":1,"seed":"new-seed",
     "checksum":{"enabled":true,"version":1},
     "readability":{"enabled":true,"max_consecutive_same":1,"check_checksum_boundary":true}}
  ]
}
```

- `key_id` explicitly selects the profile; no seed guessing or automatic fallback, no server/KMS. Decoding always requires an explicit `key_id`; encoding/validation/corrections may use the configured `active_key_id` when `key-id` is omitted.
- `format_version` must be 1; unknown versions return `unknown_format_version`.
- Missing key ID → `profile_required`; unknown → `unknown_key_id`; malformed/duplicate/unknown active → `invalid_profile`.
- Seed bytes are never included in error messages or logs. Recommend storing the file with permissions `0600`.
- APIs: Go `LoadSeedProfiles`, `LoadSeedProfilesReader`, `ParseSeedProfiles`, `ProfileStore.GetSeedProfile/EncodeWithKeyID/DecodeWithKeyID/DecodeWithFormatVersion/OptionsForProfile`; CLI `-profile-file profiles.json -key-id K001`; bindings `profileActiveKeyID/profileEncode/profileDecode`.
- Historical decoding requires explicit key ID; checksum/readability success never proves seed correctness.

## Structured Seeds

Serialized layout (single line, dot-delimited, unambiguous fields):

`<master_seed_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<ed25519_signature_block>]`

1. **Random Part**: exactly 128-bit (16-byte) Master Seed; canonical 32 lowercase hex characters. `GenerateStructuredSeed` uses the OS CSPRNG to generate exactly 16 random bytes (128 bits); user-supplied master material must be 16 raw bytes or canonical 32 lowercase hex characters. Serialization/parsing round-trips all 16 bytes. Master Seed is never logged or included in error messages or Inspect output.
2. **Special Identifier**: `HIDSEED1` (structure + config serialization version 1; future revisions use `HIDSEEDn` and fail explicitly with `unsupported_seed_version`). Seeds without the identifier in the second dot field are legacy seeds and keep legacy handling.
3. **Configuration**: canonical single-line JSON encoded base64url (unpadded). Fields order: `format_version` (1), `profile` (`basic|enhanced|custom`), `algorithm` (`handyid-v1`), `alphabet`, `min_length`, `max_length`, `features` (`checksum`, `readability`, `candidate_correction`, optional `cryptographic` omitted when disabled), optional `legacy_seed_material` (base64url, only for migrated legacy seeds; redacted from views). Unknown JSON fields are rejected (`unsupported_seed_config_field`); non-canonical serialization rejected. Unknown encoding algorithm → `unsupported_encoding_algorithm`. Profiles must be consistent; Enhanced requires checksum+no-adjacent rules; Basic requires all optional features disabled; cryptographic mode requires `features.cryptographic={"enabled":true,"suite":"ff1-cyclewalk-v1"}` and a non-migrated 128-bit Master Seed.
4. **SHA-256 Integrity Hash**: full 64 lowercase hex characters over the exact ASCII payload `master_seed_hex32.HIDSEED1.config_b64url`. Detect accidental modification; unkeyed SHA-256 is not authentication and cannot prevent forged recomputation alone.
5. **Optional Ed25519 Signature Block**: omitted entirely when unsigned; no placeholder bytes.

Key derivation: New Structured Seeds derive the effective encoding seed string as hex of 32-byte HKDF-SHA-256 output (`IKM = 16-byte Master Seed`, salt `handyid-structured-seed-v1`, info `handyid-v1-encoding-seed`). Legacy migration preserves original legacy seed bytes separately in canonical config so previous outputs reproduce byte-for-byte.

Operations:
- Go: `StructureSeed`, `StructureSeedFromMasterSeed`, `GenerateStructuredSeed`, `MigrateLegacySeed`, `ParseStructuredSeed`, `ParseSeed`, `IsStructuredSeed`, `StructuredSeed.Generator/Verify/InspectJSON/Options/Configuration/MasterSeed/SeedValue/...`.
- `ParseStructuredSeed` rejects malformed, truncated, extra fields, bad hex/base64, non-canonical config, hash mismatch, unsupported seed/algorithm versions, unknown config fields.
- `ParseSeed` distinguishes legacy vs structured by explicit second-field `HIDSEED` identifier; legacy strings return `SeedKindLegacy` unchanged.
- Passing a Structured Seed string to `NewWithOptions`/`NewChecked`/`ValidateSeed` auto-routes through structured parsing only when the identifier is present; explicit non-zero Options must canonically match embedded configuration or return `structured_seed_options_conflict`. Legacy strings without identifier behave exactly as before.

Treat the serialized Structured Seed as an **opaque, versioned format**: persist/transport `String()` and inspect/parse via `ParseStructuredSeed`/`ParseSeed`/`ParseVerifiedStructuredSeed` plus methods (`HasSignature`, `SignatureKeyID`, `Configuration`, `Options`, `Hash`, `Version`, `SpecialIdentifier`, `LegacySeedMaterialPresent`) rather than asserting on literal `HIDSEED1` or `ed25519:v1:` string fragments; future revisions use `HIDSEEDn` and fail with `unsupported_seed_version` until supported. `IsStructuredSeed` is only a shape predicate, not validation.

Method roles: `Options()` reconstructs the canonical `Options` from the embedded config (for use with `NewWithOptions`/`CapacityForOptions`/`ValidateCode` etc.); `Configuration()` returns a diagnostic/redacted `StructuredSeedConfig` copy (legacy seed material masked; `LegacySeedMaterialPresent()` reports its presence); `Generator()` builds a `Generator` directly from the parsed seed (re-running `Verify()` on the stored payload; call it directly after `ParseVerifiedStructuredSeed`/`VerifySignature` to avoid repeated verification); `GeneratorForOptions(options)` validates canonical equality (`ValidateOptions` returns `*OptionsConflictError` wrapping `ErrStructuredSeedOptionsConflict` with `SeedProfile`, `OptionsProfile`, and field-level `Differences`; `DiffOptions(options)` returns the deterministic difference strings) then calls `Generator()`. `NewWithOptions(structuredString, Options{})` auto-accepts the embedded configuration (zero Options), while `NewWithOptions(parsed.String(), EnhancedOptions())` supplies non-zero Options and asserts a canonical match. Note `BasicOptions()` is also zero `Options`, so `NewWithOptions(parsed.String(), BasicOptions())` auto-accepts an Enhanced seed while `parsed.MatchesOptions(BasicOptions())` is false; prefer `MatchesOptions`/`GeneratorForOptions` + `Generator()`.
- CLI: `seed generate [-seed MASTER] [feature flags]`, `seed migrate -seed LEGACY`, `seed inspect -seed VALUE [-public-key KEY]`, plus `-structured-seed VALUE` / structured `-seed` with signature policy flags on encode/decode/validate; `suggest-corrections`. `seed inspect` uses `InspectSeed` and emits one JSON object combining classification with the diagnostic fields (`valid`, `plain_ready`, `needs_trim`, `profile`, `alphabet`, `min_length`, `max_length`, `total_slots`, `total_slots_text`, `total_slots_overflows_int64`, `checksum`, `readability`, `enhanced`, `producer_signature`, `cryptographic`). Verified plain output (`seed inspect -seed 42`): `{"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}`. `seed inspect -seed " 42 "` has the same fields except `needs_trim:true` and `plain_ready:false` (with `valid:true`). A Structured Enhanced seed adds the Structured Seed keys (`structured`, `version`, `identifier`, `configuration`, `hash`, `hash_valid`, `algorithm`, `signature_present`, `signature_status`, ...) and reports `kind:"structured"`, `legacy:false`, `profile:"enhanced"`, `checksum:true`, `readability:true`, `enhanced:true`, `min_length:4`, `max_length:16`, `total_slots:0`, `total_slots_text:"16024522975128986079"`, `total_slots_overflows_int64:true`, `plain_ready:false`, `needs_trim:false`, `valid:true`. Invalid non-empty seeds still return an error (exit 1); an empty `-seed` is a usage error (exit 2). `valid`/`signature_present` are structural only: `InspectSeed` does not verify the Ed25519 signature (a tampered signature still reports `valid:true` and `signature_present:true`); the CLI's `signature_status`/`signature_verified` fields reflect `VerifySignature` only when `-public-key` is supplied. Use `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` for provenance.
- CLI plain seed: `handyid seed generate-plain` (no flags) prints `{"ok":true,"plain_seed":"379800191d33484c2414945a7ef032a5"}` (verified sample; fresh 32 lowercase hex characters from 16 random bytes each run). A plain seed is for Basic namespace/permutation randomization only, not a secret key; Cryptographic mode still requires a Structured Seed.

### Plain seeds and seed helpers

In Basic and Enhanced modes the seed is a namespace/permutation parameter, **not a secret key**. Plain seeds are used verbatim (no trimming or case folding): surrounding whitespace changes every code. `NormalizeSeed` trims surrounding Unicode whitespace only (`strings.TrimSpace` semantics: trims U+0085, not U+FEFF); `ValidatePlainSeed` is strict and returns errors wrapping their sentinels with actionable hints: structured shape → `ErrPlainSeedRequired` (`handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed`), blank → `ErrInvalidSeed`, non-blank surrounding whitespace → `ErrSeedWhitespace` (`handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended`); interior spaces allowed; `HIDSEED1ABC` is plain because it lacks a dot-delimited `HIDSEED` field. Test these errors with `errors.Is`. `NewPlainChecked` builds a Basic default generator (default alphabet, 4..12, no optional features), propagates the `ValidatePlainSeed` hints unchanged, and never auto-routes structured shapes (`NewPlainChecked("42")` slot 1 → `y4PR`). Migration: `NewChecked`/`New` accept padded plain seeds verbatim (creating a different namespace), whereas `NewPlainChecked(" 42 ")` fails with `ErrSeedWhitespace`; when trimming is intended, call `NewPlainChecked(NormalizeSeed(input))` (case is preserved). `GeneratePlainSeed` (Go) / `generatePlainSeed()` (JS) / `generate_plain_seed()` (Python) create a random plain seed of 32 lowercase hex characters (not a secret key). `InspectSeed` returns diagnostic `SeedInfo` (`Kind`, `Valid`, `PlainReady`, `Profile`, `Alphabet`, `MinLength`, `MaxLength`, `Structured`, `HasEd25519Signature`, `SignatureKeyID`, `Cryptographic`, `ProducerSignature`, `NeedsTrim`, `Checksum`, `Readability`, `Enhanced`, `TotalSlots`, `TotalSlotsText`, `TotalSlotsOverflowsInt64`): `Valid` means a classifiable valid legacy or structured entry (a padded plain seed is still `Valid=true` with `NeedsTrim=true`); `PlainReady` is true exactly when `Kind == "legacy"`, `Valid`, and `!NeedsTrim` (`Valid && !NeedsTrim && !Structured`), i.e. safe for `NewPlainChecked` without trimming. A valid plain seed has `Profile="basic"`, 4..12 lengths, `TotalSlots=4311578947360000`, `TotalSlotsText="4311578947360000"`, and `TotalSlotsOverflowsInt64=false`; a Structured Enhanced seed has `Checksum`/`Readability`/`Enhanced` true, `TotalSlots=0`, `TotalSlotsText="16024522975128986079"`, and `TotalSlotsOverflowsInt64=true`; malformed Structured Seeds and invalid seeds leave the derived feature/capacity fields at zero. Seed classification: `IsStructuredSeed` is the shape predicate only; `ParseSeed` classifies and parses (legacy unchanged, malformed structured errors); `ParseStructuredSeed` on non-structured input (wrong field count or missing identifier) returns an error matching both `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed` (`handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got N`); `ValidateSeed` checks validity including structured parsing; `ValidatePlainSeed` and `NewPlainChecked` are plain-only strict helpers; `InspectSeed` reports metadata without seed material. `InspectSeed` is structural only and does **not** verify Ed25519: `Valid=true` + `HasEd25519Signature=true` only means the serialization/SHA-256 digest are consistent and a signature block is present; a tampered signature seed still reports `Valid=true`/`HasEd25519Signature=true`; use `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` for provenance. Verified: `InspectSeed(" 42 ")` → `Kind="legacy", Valid=true, PlainReady=false, Profile="basic", MinLength=4, MaxLength=12, NeedsTrim=true, TotalSlots=4311578947360000, TotalSlotsText="4311578947360000"`; `InspectSeed("42")` → `PlainReady=true, NeedsTrim=false`; blank input → `Kind="invalid", NeedsTrim=true` + `ErrInvalidSeed`; Enhanced Structured Seed → `Valid=true, Checksum=true, Readability=true, Enhanced=true, TotalSlots=0, TotalSlotsText="16024522975128986079", TotalSlotsOverflowsInt64=true`.

### Structured seed helper flow (Go)

Recommended flow: `parsed, verification, err := ParseAndVerifyStructuredSeed(value, trustedPublicKey)`; require `err == nil` and check `verification.OK()` / `verification.RequireValid()` (unsigned seeds wrap `ErrSignatureNotPresent`; signed-but-unverified/invalid wrap `ErrSignatureVerificationFailed`) and optionally `verification.KeyID`; check `parsed.MatchesOptions(options)` or call `parsed.GeneratorForOptions(options)` (mismatch returns `*OptionsConflictError` with `SeedProfile`, `OptionsProfile`, and field-level `Differences`, wrapping `ErrStructuredSeedOptionsConflict`; `DiffOptions(options)` returns the same deterministic difference strings; `BasicOptions()` matches only Basic-profile seeds); then use `parsed.Generator()` / `generator.Validator()` (`Generator()` re-runs `Verify()` on the stored payload; after `ParseVerifiedStructuredSeed`/`VerifySignature`, calling `Generator()` directly avoids repeated verification). `ParseAndVerifyStructuredSeed` alone returns `err == nil` for unsigned seeds, so use strict `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)`: multiple `expectedKeyID` values are any-of matched (key rotation), no values skip the Key ID check, and an explicit `""` matches only an empty bound Key ID; errors wrap `ErrSignatureNotPresent` for unsigned seeds, `ErrTrustedPublicKeyRequired` for a nil public key on a signed seed, `ErrInvalidPublicKey` for a malformed public key, `ErrSignatureVerificationFailed` with state/reason for a wrong key or invalid signature, `ErrSignatureKeyIDMismatch` (message lists got and all expected values) on Key ID mismatch, and `ErrNotStructuredSeed` + `ErrInvalidStructuredSeed` when the input is not structured. `SignEd25519WithKeyPair(privateKey)` returns a signed seed and automatically derived Key ID (`Ed25519KeyFingerprint` format `ed25519:<base64url(sha256(pub))>`); `SignEd25519(privateKey, keyID)` still accepts empty `keyID` for compatibility but a non-empty Key ID or the helper is recommended. `GenerateSignedStructuredSeed(options)` creates a seed, fresh key pair, and fingerprint Key ID signature (callers should clear the returned private key); `GenerateSignedStructuredSeedString(options)` returns `(structured, encodedPublicKey, keyID, err)` and clears its temporary private key before returning; `GenerateSignedStructuredSeedWithKey(options, privateKey, keyID)` signs a new seed with an existing key and rejects an empty `keyID` with an error wrapping `ErrEmptySignatureKeyID`. Accessors `StructuredSeedFeatures.CryptographicEnabled()` / `ProducerSignatureEnabled()` and `StructuredSeedConfig.CryptographicEnabled()` / `ProducerSignatureEnabled()` are nil-safe; `HasSignature`/`SignatureKeyID`/`VerifySignature` describe the Ed25519 seed-provenance signature, while `Features.Signature` / `ProducerSignatureEnabled()` describe the short producer ID tag feature. **Trust model:** if the public key is stored alongside the seed in the same database and an attacker can replace both, local verification cannot detect substitution; provision the trusted public key out-of-band (config/code/separate store) where that matters. `expectedKeyID` is signed metadata only, not cryptographically bound to the public-key fingerprint; trust comes from Ed25519 verification under the trusted public key. Verification methods differ: `StructuredSeed.Verify()` checks serialization/SHA-256 consistency only; `VerifySignature(publicKey)` checks Ed25519 (unsigned → `unsigned` + nil error; nil key on signed → `ErrTrustedPublicKeyRequired`; wrong key → `invalid` + `ErrSignatureVerificationFailed`); `ParseAndVerifyStructuredSeed` returns nil error for unsigned seeds (check `OK()`/`RequireValid()`); `ParseVerifiedStructuredSeed` is strict (`ErrSignatureNotPresent` for unsigned, `ErrSignatureKeyIDMismatch` on Key ID mismatch). **Migration:** diagnostic messages include hints/differences, and the Key ID mismatch text uses uppercase `key ID`; match outcomes with `errors.Is`/`errors.As` (`ErrNotStructuredSeed`, `ErrInvalidStructuredSeed`, `ErrSignatureKeyIDMismatch`, `ErrStructuredSeedOptionsConflict`) instead of comparing message text. See `docs/GO-API.md` for the comparison table, runnable examples, and `SECURITY.md` for storage guidance.

Sign-once → discard/clear private key → store public key out-of-band → verify later cookbook:

1. **Signing side (run once).** When the private key does not need to leave the call, use `structuredSeed, publicKeyText, keyID, err := handyid.GenerateSignedStructuredSeedString(handyid.EnhancedOptions())`; the helper generates the seed and a fresh key pair, signs with the fingerprint Key ID, encodes the public key, and clears its temporary private key before returning. Alternatively use `signed, privateKey, publicKey, keyID, err := handyid.GenerateSignedStructuredSeed(handyid.EnhancedOptions())`, or `seed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions()); signed, keyID, _ := seed.SignEd25519WithKeyPair(privateKey)`. Export the public key with `publicKeyText, _ := handyid.EncodeEd25519PublicKey(publicKey)` and persist `signed.String()` (or the one-shot `structuredSeed` string) with your data.
2. **Discard/clear the private key and store public key out-of-band.** Store `publicKeyText` and `keyID` in configuration/code or a separate trust store (not in the same attacker-writable row as the seed). If no re-signing/key rotation is needed, overwrite/discard the private-key slice (`for i := range privateKey { privateKey[i] = 0 }; privateKey = nil`, or Go 1.21+ `clear(privateKey)`; Go cannot guarantee all compiler/runtime copies are zeroized, so prefer a dedicated signing environment).
3. **Verify later (another process/service).** Load `trustedPublicKey, _ := handyid.ParseEd25519PublicKey(publicKeyText)`, then `parsed, err := handyid.ParseVerifiedStructuredSeed(signed.String(), trustedPublicKey, keyID)`; alternatively `parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(signed.String(), trustedPublicKey)` and require `err == nil && verification.RequireValid() == nil` plus `verification.KeyID == keyID` when a Key ID policy is desired. Then use `parsed.GeneratorForOptions(options)` / `parsed.Generator()` and `generator.Validator()`.
4. **Same-DB substitution caveat.** If the public key is stored in the same database as the seed and an attacker can replace both, local verification cannot detect substitution; keep the trust anchor separate where that matters.

## Optional Ed25519 Signature

Independent optional feature; disabled by default; not part of Enhanced; never stored in IDs and never changes IDs, ID length, or capacity. Uses stdlib `crypto/ed25519` (RFC 8032), 64-byte signature.

Block format (fifth dot field): `ed25519:v1:<key_id_b64url>:<signature_b64url>`.

Canonical signing input (all variable fields length-prefixed with u32 big-endian):
`"HandyID-StructuredSeed-Ed25519-v1" || u32len(alg)||alg || u32len(version)||version || u32len(keyID)||keyID || u32len(core)||core`, where `core` is the exact 4-field string `master.HIDSEED1.config.hash` (signature excluded, SHA-256 included). Metadata changes invalidate the signature; recomputing SHA-256 after modifying core still fails Ed25519.

Key handling:
- Private key never stored in Structured Seeds, exports, logs, or errors.
- Generate with OS CSPRNG (`GenerateEd25519KeyPair` / `seed keygen`); export/import canonical base64url public (32 bytes) and private (64 bytes) keys explicitly.
- Key ID is optional signed metadata/lookup aid only; `Ed25519KeyFingerprint` returns `ed25519:<base64url(SHA-256(publicKey))>` as a deterministic lookup aid. `SignEd25519WithKeyPair(privateKey)` derives that Key ID automatically; `SignEd25519(privateKey, keyID)` keeps an explicit (or empty, for compatibility) Key ID. `GenerateSignedStructuredSeed` and `GenerateSignedStructuredSeedString` create pre-signed seeds with a fresh key pair (`GenerateSignedStructuredSeedString` clears its temporary private key before returning; callers of `GenerateSignedStructuredSeed` should clear the returned private key); `GenerateSignedStructuredSeedWithKey` signs with an existing key and rejects an empty `keyID` with an error wrapping `ErrEmptySignatureKeyID`. A Key ID is never proof of identity or trust.
- Verifier must obtain the trusted public key out-of-band; embedded key IDs/untrusted keys are never trusted automatically. If the public key is stored alongside the seed in the same database and an attacker can replace both, local verification cannot detect substitution; use a separate trust anchor where that matters (see `SECURITY.md`).
- Strict helpers: `SignatureVerification.OK()` is true only for a valid verified signature; `RequireValid()` rejects unsigned (`ErrSignatureNotPresent`) and signed-but-invalid/unverified results (`ErrSignatureVerificationFailed`). `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)` requires a valid signature; multiple `expectedKeyID` values are any-of matched (key rotation), no values skip the Key ID check, and an explicit `""` matches only an empty bound Key ID. It rejects unsigned seeds with `ErrSignatureNotPresent`, returns `ErrTrustedPublicKeyRequired` for a nil public key on a signed seed, `ErrInvalidPublicKey` for a malformed public key, `ErrSignatureVerificationFailed` (with state/reason) for a wrong key or invalid signature, `ErrSignatureKeyIDMismatch` (listing got and all expected values) on Key ID mismatch, and `ErrNotStructuredSeed` + `ErrInvalidStructuredSeed` for non-structured input. `ParseAndVerifyStructuredSeed` still returns `err == nil` for an unsigned seed (state `unsigned`); check `OK()`/`RequireValid()` or use `ParseVerifiedStructuredSeed`. `MatchesOptions`/`ValidateOptions`/`DiffOptions`/`GeneratorForOptions` compare options canonically against the embedded config (`ValidateOptions` returns `*OptionsConflictError` with `SeedProfile`, `OptionsProfile`, and `Differences`; `DiffOptions` returns the deterministic difference strings).

Verification states (`VerifySignature` / `seed verify` / `SeedVerifyJson`): `unsigned` (no signature, not an error), `signed_not_verified` (signed, no trusted public key supplied; error `trusted_public_key_required`), `valid`, `invalid` (wrong key or modified content; error `signature_verification_failed`), plus parser errors `unsupported_signature_algorithm`, `unsupported_signature_version`, `malformed_signature_block`. Never silently downgrade invalid/unsupported signed seed to unsigned. CLI encode/decode with signed seed requires `-signature-public-key` unless explicit `-allow-unverified-signature`; invalid signatures always fail. `seed remove-signature` is explicit and warns provenance proof is removed. Signing/re-signing/removing signature/key rotation does not change IDs.

Security boundaries: Ed25519 does not encrypt the seed; anyone with seed material can use it; valid signature proves possession of the matching private key, not real-world identity; SHA-256 and checksum are not authentication. HKDF-SHA-256 uses HMAC-SHA-256 internally for key derivation, but there is no separate HMAC Authentication Tag and no extra authenticating ID characters or ID length increase.

## Short Producer Signature (ID tag; opt-in, online verification)

The short producer signature is an optional, **disabled-by-default** feature (`Options.Signature` / JSON `{"signature":{"enabled":true,"length":4,"placement":"after_checksum"}}`) that adds a fixed-length **tag** to the generated ID. When it is nil or `enabled=false`, existing Basic/Enhanced outputs, capacity, `Generator.Format` zeros, Structured Seed canonical configuration bytes/digests, and legacy seeds are unchanged. It is a keyed HMAC-SHA-256 hash-ring bucket, not a full asymmetric signature, and is intended for server-side/online verification with strict rate limiting (for example reject/ban a client after 10 failed attempts).

### Layout and configuration

With `unid` = encoded data part, the supported final layouts are:

| Configuration | Final generated ID |
| --- | --- |
| neither | `unid` |
| checksum only | `unid + checksum` |
| signature only | `unid + sign` |
| both, `placement = "after_checksum"` (default) | `unid + checksum + sign` |
| both, `placement = "before_checksum"` | `unid + sign + checksum` |

- **Checksum and signature each depend only on `unid`**: the checksum is the existing Damm check symbol computed from unid, and the signature HMAC input contains `unid` only (never checksum or placement). Their values are therefore independent of each other and of placement.
- `SignatureOptions`: `Enabled bool`, `Length int` (`0` = default `4`; valid `1..32`), `Placement string` (`""` = `after_checksum`; `after_checksum` or `before_checksum`; `before_checksum` requires checksum enabled).
- **Structured Seed persistence / forward compatibility**: the chosen layout is stored as `features.signature = {"enabled":true,"length":N,"placement":"..."}` so decoding can recover the layout. The field is omitted entirely when the signature feature is disabled; existing Structured Seeds without it parse unchanged and keep byte-identical canonical configuration/digests. Old versions reject the new field rather than misinterpreting it. The signing key is never stored in Options or Structured Seeds.
- `Generator.Format()` reports `SignatureEnabled`, `SignatureAlgorithm`, `SignatureLength`, and `SignaturePlacement`.
- `Options.MinLength`/`MaxLength` still bound the unsigned core length (`unid`, plus checksum when enabled); the signature tag adds `SignatureLength` characters to the final total length.

### Concrete layout examples

All rows use seed `"42"`, slot `1`, and the shared demo producer key whose bytes are `0x00..0x0f` (`000102030405060708090a0b0c0d0e0f`, base64url `AAECAwQFBgcICQoLDA0ODw`). Pass the base64url form to the CLI (`KEY=AAECAwQFBgcICQoLDA0ODw`, then `-producer-key "$KEY"`); in Go decode the bytes into a key variable. Base64url is recommended: the CLI tries base64url before base64 and hex, so a hex-looking key can be misparsed as base64url (for example `000102030405060708090a0b0c0d0e0f` yields `y4PReTRH` instead of `y4PRT3TD`).

| Configuration (`Options.Signature` / flags) | Final ID | Decomposition |
| --- | --- | --- |
| Signature only, default bounds 4–12, length 4 | `y4PRT3TD` | `unid` `y4PR` + tag `T3TD` |
| Checksum + signature, `after_checksum` (default), `MinLength=5, MaxLength=13`, length 4 | `y4PRfT3TD` | `unid` `y4PR` + checksum `f` + tag `T3TD` |
| Signature + checksum, `before_checksum`, `MinLength=5, MaxLength=13`, length 4 | `y4PRT3TDf` | `unid` `y4PR` + tag `T3TD` + checksum `f` |
| Checksum default bounds 4–12 + signature `after_checksum`, length 4 | `43RaTRhr` | `unid` `43R` + checksum `a` + tag `TRhr` |
| Checksum default bounds 4–12 + signature `before_checksum`, length 4 | `43RTRhra` | `unid` `43R` + tag `TRhr` + checksum `a` |
| Enhanced + signature `after_checksum`, default Enhanced bounds 4–16, length 4 | `r4JFHnh3` | `unid` `r4J` + checksum `F` + tag `Hnh3` |

CLI:

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
handyid encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}
handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true}
handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true}
handyid encode -seed 42 -slot 1 -enhanced -producer-key "$KEY"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}
handyid decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}
```

Go API (`SignSlot` / `VerifySignedID` / `DecodeSignedSlot`):

```go
const keyHex = "000102030405060708090a0b0c0d0e0f"
key, _ := hex.DecodeString(keyHex)

sigOnly := handyid.Options{
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
}
gSig, _ := handyid.NewWithOptions("42", sigOnly)
code, _ := gSig.SignSlot(1, key)
fmt.Println(code) // "y4PRT3TD" (string)
verified, _ := gSig.VerifySignedID(code, key)
fmt.Println(verified.Unid)     // "y4PR" (string)
fmt.Println(verified.Checksum) // "" (string)
fmt.Println(verified.Tag)      // "T3TD" (string)
fmt.Println(verified.Slot)     // 1 (*big.Int)

sigAfter := handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "after_checksum"},
}
gAfter, _ := handyid.NewWithOptions("42", sigAfter)
code, _ = gAfter.SignSlot(1, key)
fmt.Println(code) // "y4PRfT3TD" (string)
slot, _ := gAfter.DecodeSignedSlot(code, key)
fmt.Println(slot) // 1 (int64)

sigBefore := handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "before_checksum"},
}
gBefore, _ := handyid.NewWithOptions("42", sigBefore)
code, _ = gBefore.SignSlot(1, key)
fmt.Println(code) // "y4PRT3TDf" (string)
verified, _ = gBefore.VerifySignedID(code, key)
fmt.Println(verified.Unid)     // "y4PR" (string)
fmt.Println(verified.Checksum) // "f" (string)
fmt.Println(verified.Tag)      // "T3TD" (string)
```

The default-checksum layouts (`43RaTRhr` / `43RTRhra`) and Enhanced + signature (`r4JFHnh3`) use the same API with `ChecksumOptions{Enabled: true}` (default bounds) or `Options{Enhanced: true}` plus `SignatureOptions{Enabled: true, Length: 4}`.

### Whole-ID readability and algorithmic tag selection (no brute force)

All readability rules (`max_consecutive_same`, `max_total_occurrences_per_character`, `forbidden_patterns`) apply to the complete final generated string in the configured order, including:

- `unid` start/internal/end;
- the `unid` ↔ `checksum` boundary (`after_checksum`);
- the `checksum` ↔ `sign` boundary (`after_checksum`);
- the `unid` ↔ `sign` boundary and `sign` ↔ `checksum` boundary (`before_checksum`);
- all positions inside the signature tag through its final character.

Tag selection is an exact DP rank/unrank calculation, not a brute-force scan:

1. Derive the hash-ring bucket `start = HMAC-SHA-256(key, domain || algorithm || version || length || unid) mod base^length`.
2. Compute `C`, the exact number of readability-valid length-`Length` tag strings for the configured layout, prefix state, and (for `before_checksum`) fixed trailing checksum. `C` counts valid continuations of the already-consumed prefix while enforcing boundary adjacency, consecutive runs, occurrence limits, forbidden patterns crossing into the tag/checksum, and tag/checksum internal rules. `C` is computed by memoized finite-state DP (with a symmetric compressed DP where applicable).
3. Map the bucket into the valid suffix space with `index = start mod C`, then `tag = Unrank_C(index)` using the configured alphabet order. Invalid tag positions (for example adjacent duplicates or boundary collisions) are skipped globally by ranking—equivalent to jumping to the next valid position without linear probing.
4. If `C == 0` (the rules leave no valid tag suffix of the configured length), return `ErrIDSignatureExhausted` (`id_signature_exhausted`) instead of emitting an invalid ID.

Verification splits the fixed-length suffix according to the stored layout, validates the core/checksum and complete final-ID readability, repeats the same deterministic bucket → rank/unrank calculation from the key and `unid` alone, and compares the tag in constant time. It needs no database, no stored offset/nonce, and is stable across processes.

### API and CLI

- Go API: `Generator.SignSlot(slot, key)`, `Generator.SignSlotBig(slotBig, key)`, `Generator.VerifySignedID(code, key)`, `Generator.DecodeSignedSlot(code, key)`, `Generator.DecodeSignedSlotBig(code, key)`. The signature length and placement come from `Options.Signature`. When this feature is enabled, unsigned `EncodeSlot`/`DecodeSlot` return `ErrIDSignatureKeyRequired`; use the signed methods.
- `VerifiedSignedID` carries `Code`, `Unid`, `Checksum`, `Core` (`unid+checksum`), `Tag`, and `Slot`.
- Key: shared producer key of at least 16 bytes (32 random bytes recommended), separate from seeds and Ed25519 keys; key management and attempt limits/bans are the application's responsibility.
- CLI: `handyid encode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement after_checksum|before_checksum]` produces a signed ID; `handyid decode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement ...]` verifies and recovers the slot; `handyid validate ... -producer-key KEY` verifies signed IDs (including structured seeds with producer-signature layout) and reports `signature_ok`/`tag`. Pass `KEY` as base64url (recommended): the CLI tries base64url first, then base64, then hex, so a hex-looking key may be decoded as base64url to a different key. `-producer-signature-length/-placement` require `-producer-key`. `-profile-file` cannot be combined with `-producer-key` for `encode`/`decode`/`validate` (`-producer-key is not supported with -profile-file`); `suggest-corrections` accepts a profile file and ignores `-producer-key`. `-producer-key` remains allowed with `-structured-seed` / structured `-seed` (the signature layout comes from the seed); `-producer-signature-length/-placement` are rejected with a structured seed.

### Cross-seed behavior and key isolation

Seed mapping is namespace-based, not an authenticated binding: a well-formed code minted under another seed decodes deterministically to a different slot under the current seed, and format/checksum validation does not establish seed provenance. The short producer signature can reject such codes only when each seed/component uses a **distinct producer key**: wrong-key or tampered tags fail with `id_signature_verification_failed`. The signature authenticates `unid` under the producer key, not the seed; if one key is shared across seeds, a wrong-seed code still verifies and decodes to another slot, so use a distinct producer key per seed/component when wrong-seed codes must be rejected. Checksum is seed-independent. For structured seed provenance use Ed25519-signed Structured Seeds verified with a trusted public key.

Verified CLI examples with `KEYA=AAECAwQFBgcICQoLDA0ODw` (seed `42`) and `KEYB=EBESExQVFhcYGRobHB0eHw` (seed `43`):

```sh
KEYA=AAECAwQFBgcICQoLDA0ODw
KEYB=EBESExQVFhcYGRobHB0eHw

handyid encode -seed 42 -slot 1 -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 43 -slot 1 -producer-key "$KEYB"
# {"code":"JhfD7DDn","ok":true}

handyid decode -seed 42 -code JhfD7DDn -producer-key "$KEYA"
# stderr: {"ok":false,"error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed"} (exit 1)

# Shared key across seeds still verifies a wrong-seed code and decodes another slot
# (enable the producer signature with a distinct per-seed key to reject it):
handyid decode -seed 43 -code y4PRT3TD -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true,"slot":48746,"slot_text":"48746"}
```

With the default 4-character tag (~17.3 bits at base 20), this is a lightweight online provenance check with strict attempt limits; offline verification needs at least 128 bits of tag entropy (`length >= 30` at base 20) or Ed25519-signed Structured Seeds. The producer signature does not replace authorization.

### Security strength and offline verification (important)

Tag entropy is at most `min(256, log2(C)) <= min(256, length * log2(base))` bits (`base` = alphabet size); readability constraints can reduce `C` below `base^length`.

- The default **4 characters** over default base 20 has at most `20^4 = 160,000` buckets, about **17.3 bits** (3 chars: 8,000, about 13.0 bits). It is intended only as a lightweight **source/provenance check** for online verification with strict attempt limits/banning. It is **not** adequate for offline verification and is not attack prevention by itself.
- For **safe offline verification with adequate brute-force complexity**, require at least **128 bits** of tag entropy: `length >= ceil(128 / log2(base))`. With default base 20 this is **30 characters** (`20^30 ≈ 2^129.7`; 29 characters is ~125.3 bits, below 128); base 32 needs 26 characters (`2^130`); base 64 needs 22 characters (`2^132`). Readability constraints may reduce `C` and therefore effective bits slightly; choose a longer length if exact 128-bit margin is required. The HMAC-SHA-256 tag has at most 256 bits of entropy; max length is 32, so alphabets of size >= 16 can reach 128 bits within the supported range.
- Defending against online attacks (repeated guesses, credential stuffing, replay, rate limiting, banning after N failures) is a **separate topic** from tag length; use a strong shared key, TLS, expiry/replay controls, and strict rate limits/bans regardless of length.

## CLI Summary

- Existing commands unchanged: `encode`, `decode`, `validate`, `alphabet`, `normalize`, `version`.
- Optional feature flags: `-alphabet`, `-min-length`, `-max-length`, `-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern` (repeatable/comma), `-check-checksum-boundary`, `-candidate-correction`, `-structured-seed`, `-profile-file`, `-key-id`, `-signature-public-key`, `-allow-unverified-signature`, `-producer-key`, `-producer-signature-length`, `-producer-signature-placement`.
- Structured Seed / structured `-seed` reject all explicit feature/alphabet/length flags listed above except `-producer-key`, `-signature-public-key`, and `-allow-unverified-signature`; `-producer-signature-length/-placement` are stored in the seed's layout and must not be repeated (see "Decoding with a Structured Seed").
- `suggest-corrections -code CODE [...] [-expected-length N] [-include-non-adjacent]`.
- `seed generate|generate-plain|migrate|inspect|keygen|sign|verify|remove-signature`.
- `-producer-key`: pass base64url (recommended); the CLI tries base64url before base64 and hex.
- Length flags for checksum-enabled configurations are **total ID lengths including the checksum character**.

## Language bindings

Optional-feature wrappers are available in Go, C ABI, C++, Python, JavaScript/WASM, Java, C#, CLI/WASI. See the language READMEs under `bindings/` for exact signatures and runnable examples.

### JavaScript lite validator (`handyid/validate`) and plain seeds

`import { ALPHABET, CHECKSUM_VERSION, MIN_LENGTH, MAX_LENGTH, ENHANCED_MIN_LENGTH, ENHANCED_MAX_LENGTH, BASIC_MIN_LENGTH, BASIC_MAX_LENGTH, validateCode, validCode, validateCodeNormalized, validCodeNormalized, validateEnhancedCode, validEnhancedCode, validateEnhancedCodeNormalized, validEnhancedCodeNormalized, normalizeCode, ValidationError } from "handyid/validate"` provides a pure synchronous ESM validator with no WASM or dependencies, supporting only the default base-20 alphabet and this option subset: Basic format v1 (length 4..12, alphabet membership); checksum v1 (`checksum: true`, default total length 4..12); readability consecutive-repeat rule (`readability: true` with `maxConsecutiveSame`, default 2, `0` → 2, `1` forbids adjacent identical characters; readability-only sub-options are ignored when readability is disabled, matching the main binding); Enhanced (`enhanced: true`: checksum + no adjacent identical characters, default total length 4..16); and custom `minLength`/`maxLength`. Exported length constants: `MIN_LENGTH = 4`, `MAX_LENGTH = 12`, `ENHANCED_MIN_LENGTH = 4`, `ENHANCED_MAX_LENGTH = 16`, `BASIC_MIN_LENGTH = 4`, `BASIC_MAX_LENGTH = 12` (plus `ALPHABET` and `CHECKSUM_VERSION`). Unsupported options throw `ValidationError` with `code === "unsupported_lite_option"`: custom alphabets, cryptographic mode, signatures, and—when readability is enabled—`maxTotalOccurrencesPerCharacter > 0`, non-empty `forbiddenPatterns`, and `checkChecksumBoundary`. `validateCode` returns the same result shape as the main binding (`{valid:true, code, data, checksum, checksumOk, readabilityOk, length, dataLength, checksumVersion}`) and throws `ValidationError` (`invalid_length`, `invalid_character`, `checksum_mismatch`, `readability_violation`, ...). `validateCode`/`validateEnhancedCode` never trim implicitly; `validateCode`, `validateEnhancedCode`, `normalizeCode`, `validateCodeNormalized`, and `validateEnhancedCodeNormalized` throw `TypeError` for non-string input. `validateCodeNormalized`/`validateEnhancedCodeNormalized` trim with `normalizeCode` (Go `strings.TrimSpace` semantics: trims U+0085 but not U+FEFF, unlike JavaScript `trim()`) before validating. `validCode`, `validEnhancedCode`, `validCodeNormalized`, and `validEnhancedCodeNormalized` accept any value and return `false` for non-string inputs (null/undefined/number/object/etc.) instead of throwing; configuration and unsupported-option errors still throw for string inputs. `ValidationError` adds `characterRune` (decoded Unicode rune at the offending byte position, falling back to the raw byte character when the bytes are not valid UTF-8; for example `"éabc"` gives position 1, `character` `"Ã"`, `characterRune` `"é"`; `"3337"` gives position 2, `character` `"3"`, `characterRune` `"3"`), `minLength`, `maxLength` (all code validation errors), and `checksumVersion` (checksum errors); `character` keeps the raw byte string, and all fields are also on the frozen `.details` object.

```js
import {
  ALPHABET,
  normalizeCode,
  validCode,
  validCodeNormalized,
  validEnhancedCode,
  validEnhancedCodeNormalized,
  validateCode,
} from "handyid/validate";

console.log(ALPHABET.length); // 20 (number)
console.log(validCode("y4PR")); // true (boolean)
console.log(validEnhancedCode("r4JF")); // true (boolean)
console.log(validEnhancedCode("3337")); // false (boolean)
console.log(validEnhancedCodeNormalized(" r4JF ")); // true (boolean)
console.log(validCodeNormalized(" y4PR ")); // true (boolean)
console.log(normalizeCode(" y4PR ")); // "y4PR" (string)
console.log(validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }).valid); // true (boolean)

// For any frontend value (null/undefined/number/etc.), use a wrapper:
const isValidUNID = (value) =>
  validEnhancedCode(typeof value === "string" ? value : String(value ?? ""));
console.log(isValidUNID("r4JF"), isValidUNID(null), isValidUNID(123)); // true false false (boolean, boolean, boolean)
```

Plain seeds in bindings: main JS binding `handyid.generatePlainSeed()` is synchronous and returns 32 lowercase hex characters from `globalThis.crypto.getRandomValues(16)`; missing Web Crypto throws `HandyIDError` with code `runtime_error`. Python `handyid.generate_plain_seed()` returns `secrets.token_hex(16)` (32 lowercase hex characters). Both randomize a Basic namespace/permutation and are **not secret keys**; Cryptographic mode still requires a Structured Seed.

## Stability and conformance vectors

Format v1 is frozen: the default alphabet, Basic mapping, checksum v1 symbol table, Enhanced profile semantics, and existing golden vectors do not change. Every optional capability is opt-in and preserves existing outputs, capacity, and canonical Structured Seed bytes when disabled. Conformance data: `testdata/format_v1_vectors.json` (Basic v1 golden vectors shared across Go, bindings, and CLI); `testdata/format_v1_feature_vectors.json` (Enhanced fixed-seed vectors for seeds `42`, `handyid-example-a`, and `ai18n` at segment boundaries such as `6840`/`6841` and `137161`/`137162` and the last 4–16 slot `16024522975128986079`, Enhanced per-width capacities, and Basic/checksum/Enhanced validation cases with error kinds); and `testdata/cryptographic_v1_vectors.json` (Cryptographic-mode vectors). Within this repository, only the Go tests (`tests/feature_vectors_test.go`) consume `format_v1_feature_vectors.json` directly and the JS lite validator is tested against the same default-alphabet/checksum/Enhanced cases with a verbatim copy of the frozen checksum v1 table; other bindings can consume the published file or test equivalent cases. Go tests `tests/vectors_test.go`, `tests/feature_vectors_test.go`, and `tests/cryptographic_test.go` enforce the Go contract. Update the JS lite validator table together with the core and tests if a future checksum version is introduced.
