# handyID Go API and usage guide

Detailed Go API reference, format metadata, customization, validation rules, limitations,
and security notes. See
[DESIGN.md](../DESIGN.md) for the algorithm specification and
[bindings/README.md](../bindings/README.md) for other languages.

## API summary

### Constants, errors, and types

<table align="center">
  <thead>
    <tr>
      <th align="center">Name</th>
      <th align="center">Meaning</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>BaseAlphabet</code></td>
      <td align="center"><code>&quot;3457DFHJPRTaefhjnrty&quot;</code> — default 20-character, case-sensitive alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>MinLength</code>, <code>MaxLength</code></td>
      <td align="center"><code>4</code>, <code>12</code> (default length bounds; custom <code>Options</code> bounds must stay within <code>1..32</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>FormatVersion</code></td>
      <td align="center"><code>1</code> (frozen)</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlots</code></td>
      <td align="center"><code>4311578947360000</code> = <code>sum(20^4..20^12)</code>; largest valid slot for the default alphabet; derived from <code>BaseAlphabet</code> and the length bounds by summing <code>base^width</code> over one length range</td>
    </tr>
    <tr>
      <td align="center"><code>ErrInvalidSeed</code></td>
      <td align="center">seed is empty or whitespace-only</td>
    </tr>
    <tr>
      <td align="center"><code>ErrInvalidLength</code></td>
      <td align="center">custom length bounds are outside <code>1..32</code>, <code>min &gt; max</code>, or would overflow round arithmetic</td>
    </tr>
    <tr>
      <td align="center"><code>ErrExhausted</code></td>
      <td align="center">slot is outside <code>[1, Format().TotalSlots]</code></td>
    </tr>
    <tr>
      <td align="center"><code>ErrInvalidCode</code></td>
      <td align="center">code has wrong length or contains a character outside the alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>ErrInvalidAlphabet</code></td>
      <td align="center">custom alphabet is unusable (too short, duplicate, non-printable, or overflows capacity)</td>
    </tr>
    <tr>
      <td align="center"><code>Options</code></td>
      <td align="center">constructor options; <code>Alphabet</code>, <code>MinLength</code>, <code>MaxLength</code> defaults select <code>BaseAlphabet</code> and <code>4..12</code>; optional <code>Checksum</code>, <code>Readability</code>, <code>CandidateCorrection</code>, <code>Enhanced</code>, and <code>Cryptographic</code> are documented in the Optional Feature API section</td>
    </tr>
    <tr>
      <td align="center"><code>Format</code></td>
      <td align="center">read-only metadata: version, raw alphabet, length bounds, rounds, coefficient modulus, computed <code>TotalSlots</code>, optional feature state, and cryptographic suite metadata</td>
    </tr>
    <tr>
      <td align="center"><code>CryptographicSuite</code>, <code>CryptographicAlgorithm</code>, <code>CryptographicVersion</code>, <code>CryptographicRounds</code>, <code>CryptographicMinDomain</code>, <code>CryptographicTweak</code></td>
      <td align="center">cryptographic mode constants: <code>"ff1-cyclewalk-v1"</code>, <code>"ff1-aes256"</code>, <code>1</code>, <code>10</code>, <code>1000000</code>, and the fixed FF1 tweak</td>
    </tr>
  </tbody>
</table>

### Package functions

<table align="center">
  <thead>
    <tr>
      <th align="center">Function</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>FormatV1() Format</code></td>
      <td align="center">Frozen default format metadata</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateSeed(seed string) error</code></td>
      <td align="center">Check that seed has a non-whitespace character</td>
    </tr>
    <tr>
      <td align="center"><code>CapacityForAlphabet(alphabet string) (int64, error)</code></td>
      <td align="center">Compute capacity for an alphabet over the default 4..12 bounds (<code>&quot;&quot;</code> selects default); returns <code>ErrInvalidAlphabet</code> for invalid alphabets</td>
    </tr>
    <tr>
      <td align="center"><code>CapacityForOptions(options Options) (int64, error)</code></td>
      <td align="center">Compute capacity for an alphabet plus <code>MinLength</code>/<code>MaxLength</code> options</td>
    </tr>
    <tr>
      <td align="center"><code>New(seed string) *Generator</code></td>
      <td align="center">Default alphabet; panics with <code>ErrInvalidSeed</code> for a blank seed</td>
    </tr>
    <tr>
      <td align="center"><code>NewChecked(seed string) (*Generator, error)</code></td>
      <td align="center">Error-returning default constructor</td>
    </tr>
    <tr>
      <td align="center"><code>NewWithAlphabet(seed, alphabet string) (*Generator, error)</code></td>
      <td align="center">Custom alphabet (<code>&quot;&quot;</code> selects default)</td>
    </tr>
    <tr>
      <td align="center"><code>NewWithOptions(seed string, options Options) (*Generator, error)</code></td>
      <td align="center">General constructor</td>
    </tr>
    <tr>
      <td align="center"><code>Encode(seed string, slot int64) (string, error)</code></td>
      <td align="center">One-shot encode with default alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>Decode(seed, code string) (int64, error)</code></td>
      <td align="center">One-shot reverse lookup with default alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>EncodeWithAlphabet(seed, alphabet string, slot int64) (string, error)</code></td>
      <td align="center">One-shot encode with custom alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>EncodeWithOptions(seed string, options Options, slot int64) (string, error)</code></td>
      <td align="center">One-shot encode with custom alphabet and/or length bounds</td>
    </tr>
    <tr>
      <td align="center"><code>DecodeWithAlphabet(seed, alphabet, code string) (int64, error)</code></td>
      <td align="center">One-shot reverse lookup with custom alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>DecodeWithOptions(seed string, options Options, code string) (int64, error)</code></td>
      <td align="center">One-shot reverse lookup with custom alphabet and/or length bounds</td>
    </tr>
    <tr>
      <td align="center"><code>NewValidator(seed string) (*Validator, error)</code></td>
      <td align="center">Seed-bound validator, default alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>NewValidatorWithAlphabet(seed, alphabet string) (*Validator, error)</code></td>
      <td align="center">Seed-bound validator, custom alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>NewValidatorWithOptions(seed string, options Options) (*Validator, error)</code></td>
      <td align="center">General validator constructor</td>
    </tr>
    <tr>
      <td align="center"><code>Normalize(code string) string</code></td>
      <td align="center">Trim surrounding whitespace only; case preserved; does not validate</td>
    </tr>
    <tr>
      <td align="center"><code>ValidCode(code string) bool</code></td>
      <td align="center">Format-level check against <code>BaseAlphabet</code> (not seed-bound)</td>
    </tr>
  </tbody>
</table>

### `Generator`

<table align="center">
  <thead>
    <tr>
      <th align="center">Method</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>Seed() string</code></td>
      <td align="center">Caller-supplied seed (used verbatim)</td>
    </tr>
    <tr>
      <td align="center"><code>ConfiguredAlphabet() string</code></td>
      <td align="center">Raw alphabet configured for this generator</td>
    </tr>
    <tr>
      <td align="center"><code>Alphabet() string</code></td>
      <td align="center">Seed-shuffled alphabet actually used by codes</td>
    </tr>
    <tr>
      <td align="center"><code>Format() Format</code></td>
      <td align="center">Format metadata, with configured alphabet, effective <code>MinLength</code>/<code>MaxLength</code>, and computed <code>TotalSlots</code></td>
    </tr>
    <tr>
      <td align="center"><code>Validator() *Validator</code></td>
      <td align="center">Validator reusing this generator's derived seed state</td>
    </tr>
    <tr>
      <td align="center"><code>EncodeSlot(slot int64) (string, error)</code></td>
      <td align="center">1-based slot → code; <code>ErrExhausted</code> out of range</td>
    </tr>
    <tr>
      <td align="center"><code>DecodeSlot(code string) (int64, error)</code></td>
      <td align="center">Code → 1-based slot; <code>ErrInvalidCode</code> with details</td>
    </tr>
    <tr>
      <td align="center"><code>ValidCode(code string) bool</code></td>
      <td align="center">Seed-bound format check</td>
    </tr>
  </tbody>
</table>

### `Validator`

<table align="center">
  <thead>
    <tr>
      <th align="center">Method</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>Seed() string</code>, <code>Alphabet() string</code></td>
      <td align="center">Bound seed and shuffled alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>Validate(code string) (int64, error)</code></td>
      <td align="center">Exact validation and reverse lookup (no trimming)</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateInput(input string) (code string, slot int64, err error)</code></td>
      <td align="center">Trim surrounding whitespace, validate, reverse; returns normalized candidate and slot (<code>0</code> on error)</td>
    </tr>
    <tr>
      <td align="center"><code>Valid(code string) bool</code></td>
      <td align="center">Boolean exact validation for this seed and alphabet</td>
    </tr>
  </tbody>
</table>

All `Generator` and `Validator` values are immutable after construction and safe for
concurrent use. `New` panics on an invalid seed; use `NewChecked` or the `New*` error
returning constructors for untrusted or configurable input.

## Default format at a glance (customizable)

<table align="center">
  <thead>
    <tr>
      <th align="center">Property</th>
      <th align="center">Value</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Alphabet</td>
      <td align="center">Default <code>3457DFHJPRTaefhjnrty</code> (20 chars, case-sensitive) — configurable in all bindings</td>
    </tr>
    <tr>
      <td align="center">Code length</td>
      <td align="center">Default <code>4..12</code> — configurable via <code>Options{MinLength, MaxLength}</code> in Go or <code>-min-length/-max-length</code> in the CLI (1..32, int64-safe); fills the shortest configured length first</td>
    </tr>
    <tr>
      <td align="center">Segment capacity</td>
      <td align="center">Default <code>20^width</code> slots per width; computed from your configured alphabet and lengths</td>
    </tr>
    <tr>
      <td align="center">Total capacity</td>
      <td align="center">Default <code>4,311,578,947,360,000</code> slots (<code>sum(20^4..20^12)</code>); recomputed for custom alphabet/lengths</td>
    </tr>
    <tr>
      <td align="center">Slot indexing</td>
      <td align="center">1-based; <code>0</code>, negatives, and values above <code>TotalSlots</code> are rejected</td>
    </tr>
    <tr>
      <td align="center">Seed</td>
      <td align="center">caller-owned, used verbatim; empty/whitespace-only rejected</td>
    </tr>
    <tr>
      <td align="center">Alphabet shuffle</td>
      <td align="center">deterministic Fisher–Yates using SHA-256(<code>seed + &quot;:shuffle:&quot; + counter</code>)</td>
    </tr>
    <tr>
      <td align="center">Slot permutation</td>
      <td align="center">four-round Feistel PRP over base-N digits (default base 20) with SHA-256-derived coefficients</td>
    </tr>
    <tr>
      <td align="center">Runtime randomness</td>
      <td align="center">none (no <code>math/rand</code>, clock, map order, or process entropy)</td>
    </tr>
    <tr>
      <td align="center">Inverse</td>
      <td align="center">exact for every configured width and segment boundary; default 4–12 tested exhaustively at boundaries</td>
    </tr>
  </tbody>
</table>

The complete specification, pseudocode, proofs, and tradeoffs are in
[DESIGN.md](../DESIGN.md).

## Customization: alphabet and length bounds

### Custom alphabets

If the default alphabet does not suit a product, region, or device label, configure your
own raw character set. Rules:

- At least **2 unique** printable ASCII characters (`0x21..0x7E`); no spaces, tabs,
  control characters, or non-ASCII bytes.
- Capacity is computed for the format's length bounds as
  `sum(base^MinLength..base^MaxLength)` (4..12 in format v1) and must fit in `int64`.
  **Base 37 is the maximum**; base 38 overflows and returns `ErrInvalidAlphabet`.
- The configured alphabet is the **raw** set; the library shuffles it per seed. Do not
  pass a previously shuffled alphabet.
- An empty alphabet selects `BaseAlphabet`.

```go
total, err := handyid.CapacityForAlphabet("0123456789ABCDEF")
fmt.Println(total, err) // 300239975153664 <nil>

g, err := handyid.NewWithAlphabet("42", "0123456789ABCDEF")
if err != nil {
	panic(err)
}
fmt.Println(g.Alphabet()) // "46213DCBA87590EF" (seed-shuffled)
code, _ := g.EncodeSlot(42)
fmt.Println(code) // "3137"
slot, _ := g.DecodeSlot(code)
fmt.Println(slot) // 42
fmt.Println(g.Format().TotalSlots) // 300239975153664
```

One-shot helpers: `EncodeWithAlphabet("42", "0123456789ABCDEF", 42)` and
`DecodeWithAlphabet("42", "0123456789ABCDEF", "3137")`. Validators:
`NewValidatorWithAlphabet(seed, alphabet)`. A small binary alphabet is also valid:

```go
b, _ := handyid.NewWithAlphabet("42", "01")
fmt.Println(b.Format().TotalSlots) // 8176 = sum(2^4..2^12)
```

### Custom length bounds (Go)

`Options.MinLength` and `Options.MaxLength` change the length range (zero values select
the defaults 4 and 12). The seed `42` and default alphabet are used below:

```go
opts := handyid.Options{MinLength: 2, MaxLength: 4}
g, err := handyid.NewWithOptions("42", opts)
if err != nil {
	panic(err)
}
fmt.Println(g.Format().MinLength, g.Format().MaxLength) // 2 4
fmt.Println(g.Format().TotalSlots)                      // 168400 = 20^2 + 20^3 + 20^4
total, _ := handyid.CapacityForOptions(opts)
fmt.Println(total) // 168400

hexOpts := handyid.Options{Alphabet: "0123456789ABCDEF", MinLength: 2, MaxLength: 4}
hexTotal, _ := handyid.CapacityForOptions(hexOpts)
fmt.Println(hexTotal) // 69888 = 16^2 + 16^3 + 16^4
hexCode, _ := handyid.EncodeWithOptions("42", hexOpts, 42)
slot, _ := handyid.DecodeWithOptions("42", hexOpts, hexCode)
fmt.Println(slot) // 42
```

Bounds must satisfy `1 <= MinLength <= MaxLength <= 32`, and must keep both the slot
capacity and the Feistel round arithmetic inside `int64`. Constructors return `ErrInvalidLength` for invalid bounds or
round-arithmetic overflow (for example `MaxLength: 100`, or `MaxLength: 15` with the
default base-20 alphabet), and `ErrInvalidAlphabet` when the slot capacity overflows.
`MinLength`/`MaxLength` defaults are used when a field is zero. Length bounds are part
of the deployed format along with the seed and alphabet; persist them and keep them
stable. The C ABI (`*_with_options`), CLI flags, and every language binding expose both
custom alphabets and custom length bounds; the Go library is the reference implementation.

**The seed, the configured alphabet, and custom length bounds are part of the deployed
format.** Persist them alongside stored identifiers. A custom alphabet or length range
changes capacity and every code for the same slot; omitting the alphabet when decoding
yields `ErrInvalidCode` if the characters differ, or (if the sets overlap or match) a
different slot if the seed differs.

## Wrong-seed warning

**Seeds are namespaces, not error-detecting tags. A wrong seed is not detected.** For
the same alphabet, every seed shuffles the same characters, so a well-formed code from
another seed passes format validation and decodes to a **different slot** instead of
failing:

```go
g42 := handyid.New("42")
code, _ := g42.EncodeSlot(1) // "y4PR"

g43 := handyid.New("43")
slot, err := g43.DecodeSlot(code)
fmt.Println(slot, err) // 48746 <nil> — successful decode, wrong slot
```

Never mix seeds for the same identifier kind. If one process handles multiple identifier
kinds, give each a distinct **component prefix** (for example `order_`, `device_`) or
route by API context so the owning generator/validator is selected before decoding. Use
the same prefix-and-seed mapping at every write and read boundary.

## Validation: three different checks

1. **Format validity** — is the input within the configured `MinLength..MaxLength`
   (default `4..12`) and drawn from the configured alphabet? This is the check that helps
   people catch a misread glyph or wrong case.
   `ValidCode`, `Generator.ValidCode`, `Validator.Valid`, and `DecodeSlot`/`Validate`
   enforce it. `DecodeSlot` errors are actionable: they name the offending character and
   position (when applicable), the allowed alphabet, the length range, and case
   sensitivity. For example, `0`, `O`, `o`, `1`, `l`, `I`, `B`, `8`, `9`, `g`, `b`, and
   lowercase `d` are not in the default alphabet.
2. **Seed-bound decoding** — given the owning seed and configured alphabet, recover the
   1-based slot. The same input can be format-valid under the wrong seed but decode to a
   different slot. `Validate` / `ValidateInput` perform this step; `ValidateInput` trims
   surrounding whitespace first (case is preserved).
3. **Domain validity** — does that slot actually exist in your system? The library knows
   nothing about your devices, orders, or records. After decoding, the caller checks its
   entity store / allocation range. A format-valid code can decode to a nonexistent slot
   (for example a mistyped allowed character under the correct seed, or a code from
   another seed/application); treat a missing domain record as a failed lookup and ask
   the user to re-check the code.

```go
v, _ := handyid.NewValidator("42")

// 1. Format validity + 2. seed-bound decoding:
slot, err := v.Validate("y4PR") // 1, nil
if errors.Is(err, handyid.ErrInvalidCode) {
	// The error message lists the allowed alphabet so the user can spot a misread.
}

// "57DF" is format-valid under seed 42, but it decodes to a different slot:
slot, _ = v.Validate("57DF") // 138194 (not 1)

// 3. Domain validity is the caller's responsibility:
// exists := store.HasSlot(slot)
// if !exists { tell the user to check the code }
```

## Limitations and design tradeoffs

These are intentional, documented properties of format v1.

- **Wrong seed is not detected.** Mixing seeds yields the wrong slot, not an error. Use
  component prefixes or route context. See the warning above. This is the single most
  important operational rule.
- **No checksum or check digit in default Basic v1.** A code is a permutation, not an integrity tag. The optional checksum feature (including Enhanced) adds one checksum character by explicit opt-in; see the Optional Feature API section below.
  Replacing one character with another character from the allowed alphabet produces a
  different, valid slot rather than an error. Only invalid length, invalid characters,
  and wrong case are rejected. Do **not** change v1 to add a checksum; an optional future
  presentation layer could distinguish a **Raw ID** (the v1 code) from a **Display ID**
  (for example a code plus a check suffix) for printable labels, but that is future work
  and is not part of v1.
- **Not for secrets or security unless Cryptographic mode is enabled.** Without
  `cryptographic=true`, SHA-256-derived parameters give a deterministic, well-distributed
  mapping — **not cryptographic secrecy**. The seed is a namespace parameter, not a secret
  key. Codes in that configuration are suitable for public/internal human-readable
  identifiers and for visual scrambling of sequential slots; they are **not** suitable for
  authentication tokens, password-reset tokens, authorization capabilities, or any token
  that must resist an active attacker. Anyone who knows the seed and alphabet can
  enumerate all codes and decode every code. Keep the seed private if you do not want
  outsiders to generate or decode your codes, and enforce authorization separately.
  Enabling Cryptographic mode replaces that permutation with keyed FF1/AES-256 + Cycle
  Walking (see the Optional Feature API section); with a high-entropy Structured Seed and
  a sufficiently large domain, IDs become cryptographically unpredictable and can be used
  as token-style opaque identifiers when the application also implements authorization,
  expiry/revocation, replay handling, transport protection, and key rotation.
- **Case sensitivity.** The default alphabet mixes uppercase and lowercase. Some case
  pairs are easy to confuse in handwriting. The historically difficult `K/k` pair was
  removed from the default alphabet; other mixed-case letters remain because they provide
  the 20-character capacity. The v1 alphabet is **frozen** — do not edit it. Revisit case
  handling only in a future optional feature version after real-usage testing.
- **Modulo bias in the shuffle.** The deterministic Fisher–Yates shuffle uses
  `next % (i+1)` on a 64-bit SHA-256 output, so swap indices have a slight statistical
  bias. This is accepted as a tradeoff. It does not affect the bijection, uniqueness,
  reversibility, or stability of the mapping.
- **Integer bounds and overflow errors.** All arithmetic is `int64`. Custom alphabets
  are limited to base 37 for the default 4..12 range because the total slot space for
  base 38 overflows `int64`; base 38 is rejected with `ErrInvalidAlphabet` rather than
  wrapping. At the default base 20 and width 12, the largest `x*x` in the round function
  is `4,095,999,872,000,001`; at the worst allowed base (37) and width (12), it is still
  below `MaxInt64`. Custom length bounds add two checks: the length range must be within
  1..32 and `min <= max`, and `base^ceil(maxLength/2)` squared must fit in `int64` for
  round arithmetic. With the default base-20 alphabet this allows `MaxLength` up to 14;
  larger values (such as 15 or 100) return `ErrInvalidLength` instead of risking overflow.
  The coefficient modulus keeps products small; `DecodeSlot` and capacity validation
  include defensive overflow guards. The format was also checked against an independent
  reference implementation, with tests covering odd and even widths (see
  [DESIGN.md](../DESIGN.md)).
- **The library does not allocate identifiers or own seeds.** It provides the algorithm
  only. Callers decide how slots are assigned, validate domain existence, keep seeds
  stable, and persist the seed, custom alphabet, and any custom length bounds alongside
  stored IDs.
- **Seed + options = deployed format.** Changing the seed, alphabet, or custom length
  bounds changes codes and may change capacity; keep them stable and persist them.
- **Length bounds are part of the format.** The default length bounds use
  `MinLength = 4`, `MaxLength = 12`; the Go API can configure custom bounds through
  `Options`. Capacity and segment offsets are computed from the bounds by one range loop
  (rather than hardcoded per-width totals). Anything that would exceed `int64`
  capacity or round-arithmetic bounds fails closed with an error, never a wrap or
  panic.

## Security notes

- **Codes are identifiers; use them according to the enabled mode.** Without
  `cryptographic=true`, anyone who knows the seed and alphabet can enumerate all codes and
  decode any code; do not use such codes as secrets or authorization credentials, and
  enforce authorization separately. With `cryptographic=true`, IDs are keyed by a
  dedicated FF1/AES-256 PRP derived from a high-entropy Structured Seed: they can be used
  as opaque token-style identifiers when the domain is large enough and the application
  implements authorization, expiry/revocation, replay handling, transport protection, and
  key rotation. The mode still does not enlarge the ID domain (short IDs remain weak or
  enumerable), does not hide observed mappings, and fails completely if the Master Seed or
  derived key leaks.
- **SHA-256-derived parameters are not a MAC or encryption.** Without `cryptographic=true`, the construction is not a MAC, signature, encryption scheme, or password hash. In
  cryptographic mode HKDF-SHA-256 derives the dedicated AES-256 PRP key from the 128-bit
  Master Seed; the construction is still a PRP, not a MAC/signature/encryption scheme,
  and is not an NIST-certified whole construction.
- **Wrong seed is not detected; default Basic has no checksum.** The optional checksum feature detects accidental input mistakes only and does not validate the seed. A well-formed code from another
  seed, or with one allowed character changed, decodes to a different valid slot. Use
  component prefixes/route context and verify decoded slots against your entity store.
- **Case is significant.** `Normalize` trims surrounding Unicode whitespace only; it
  never folds case. Use `Validator.ValidateInput` or `Normalize` before `DecodeSlot` when
  accepting pasted text, and validate raw input length before normalization if you need
  to bound caller-supplied whitespace.
- **Input work is bounded.** Code length is checked (4..12) before arithmetic. Custom
  alphabet validation is linear in alphabet length and rejects overflow.
- **Small dependency surface.** Go standard library only. The C ABI is stateless, uses
  caller-provided buffers with explicit length checks, and retains no Go pointers across
  calls.
- Report security issues privately as described in [SECURITY.md](../SECURITY.md).


---

# Optional Feature API (single format V1)

All optional features are disabled by default. Existing V1 functions and golden vectors are unchanged. Implementation lives under `internal/handyid`; package `handyid` is the public facade.

## Options and profiles

```go
type Options struct {
    Alphabet string
    MinLength, MaxLength int
    Checksum *ChecksumOptions       // {Enabled bool; Version int}
    Readability *ReadabilityOptions // {Enabled, MaxConsecutiveSame, MaxTotalOccurrencesPerCharacter, ForbiddenPatterns, CheckChecksumBoundary}; all readability checks apply to the complete final ID (including checksum)
    CandidateCorrection *FeatureToggle // non-encoding preference
    Enhanced bool                   // fixed preset: checksum + no adjacent identical chars across entire ID, total length 4..16
    Cryptographic bool              // keyed FF1/AES-256 + Cycle Walking; requires a high-entropy Structured Seed
}

func BasicOptions() Options        // zero Options
func EnhancedOptions() Options     // Options{Enhanced: true}
func CryptographicOptions() Options // Options{Cryptographic: true}
```

`NewWithOptions`, `EncodeWithOptions`, `DecodeWithOptions`, `NewValidatorWithOptions`, `CapacityForOptions`, `CapacityForOptionsBig`, `CapacityForOptions128`, `ValidateCode`, `ValidateChecksum`, `SuggestCorrections`, `FormatV1`, and `Generator.Format()` include extended metadata (`ChecksumEnabled`, `ChecksumVersion`, `ChecksumWidth`, `ReadabilityEnabled`, `MaxConsecutiveSame`, `MaxTotalOccurrencesPerCharacter`, `ForbiddenPatternsCount`, `CheckChecksumBoundary`, `Enhanced`, `Cryptographic`, `CryptographicSuite`, `CryptographicAlgorithm`, `CryptographicRounds`, `CryptographicDomainBits`, `TotalSlotsText`). `Generator` adds `TotalSlots()`, `TotalSlotsBig()`, `EncodeSlotBig(*big.Int)`, `DecodeSlotBig(string)` (feature capacities may exceed int64). Short producer signature methods on `Generator`: `SignSlot(slot int64, key []byte) (string, error)`, `SignSlotBig(*big.Int, []byte) (string, error)`, `VerifySignedID(code string, key []byte) (*VerifiedSignedID, error)`, `DecodeSignedSlot(code string, key []byte) (int64, error)`, and `DecodeSignedSlotBig(code string, []byte) (*big.Int, error)`; layout comes from `Options.Signature` (`Enabled`, `Length` default 4 in 1..32, `Placement` `after_checksum`/`before_checksum`). `VerifiedSignedID` contains `Code`, `Unid`, `Checksum`, `Core`, `Tag`, `Slot`. Checksum and signature depend only on `unid`; supported layouts are `unid`, `unid+checksum`, `unid+sign`, `unid+checksum+sign`, `unid+sign+checksum`. Signature layout is stored in Structured Seed `features.signature` (`enabled`, `length`, `placement`) and omitted when disabled for backward compatibility. When signature is enabled, unsigned `EncodeSlot`/`DecodeSlot` return `ErrIDSignatureKeyRequired`; key requires at least 16 bytes; see `docs/FEATURES.md` for DP rank/unrank tag selection, exact-error semantics, offline entropy thresholds, and online rate-limit notes.

## Capacity (> int64)

```go
type Int128 struct { High, Low int64 }
value = High*2^64 + uint64(Low) // non-negative; temporary limit 0..2^127-1
func CapacityForOptions128(options Options) (Int128, error)
```

`Int128` helpers: `Big() *big.Int`, `String() string`, `FitsInt64()` (`High == 0 && Low >= 0`: single int64 suffices), `Int64()` (valid when `FitsInt64`). Larger capacities use two int64 halves; values above 2^127-1 return `ErrCapacityOverflow` (`capacity_overflow`). Values (default alphabet): V1 4..12 = `4311578947360000`; checksum 4..12 = `215578947368000`; checksum 4..16 = `34492631578947368000`; Enhanced 4..16 = `16024522975128986079`.

## Validation / corrections

```go
func ValidateCode(code string, options Options) (FormatValidation, error)
func ValidateChecksum(code string, options Options) (ChecksumValidation, error)
func ParseFeatureSettingsJSON(settingsJSON string) (Options, error) // supports enhanced/cryptographic/checksum/readability JSON; empty = no features
func SuggestCorrections(input string, options CorrectionOptions) (CorrectionResult, error)
```

`FormatValidation` fields: `Valid, Code, Data, Checksum, ChecksumOK, ReadabilityOK, Length, DataLength, ChecksumVersion`. `ChecksumValidation` fields: `Valid, Code, Data, Checksum, ChecksumOK, Length, DataLength, ChecksumVersion` (checksum-only; does not apply readability rules). `CorrectionOptions` embeds `Options` plus `ExpectedLength int`, `IncludeNonAdjacent bool`. Result fields: `Input`, `Status` (`VALID`, `NO_CANDIDATE`, `UNIQUE_CANDIDATE`, `MULTIPLE_CANDIDATES`, `INVALID_LENGTH`, `INVALID_CHARACTER`), `Candidates` (`Code`, `Operation` = substitution/adjacent_swap/non_adjacent_swap/insertion/deletion, positions, character), `Count`, `Unique`, `ChecksumValidated`.

## Local profiles

```go
func LoadSeedProfiles(path string) (*ProfileStore, error)
func LoadSeedProfilesReader(r io.Reader) (*ProfileStore, error)
func ParseSeedProfiles(data []byte) (*ProfileStore, error)
// ProfileStore methods: ActiveKeyID, Profiles, GetSeedProfile/GetProfileByKeyID,
// EncodeWithKeyID(keyID, slot), DecodeWithKeyID(keyID, code),
// DecodeWithFormatVersion(1, keyID, code), OptionsForProfile(keyID)
```

Profile JSON schema, permissions, errors and no-seed-logging rules are documented in [FEATURES.md](FEATURES.md).

## Structured Seeds

```go
func StructureSeed(randomMaterial string, options Options) (*StructuredSeed, error) // 16 raw bytes or 32 lowercase hex
func StructureSeedFromMasterSeed(masterSeed []byte, options Options) (*StructuredSeed, error)
func GenerateStructuredSeed(options Options) (*StructuredSeed, error) // OS CSPRNG 16-byte Master Seed
func GenerateStructuredSeedString(options Options) (string, error)
func MigrateLegacySeed(legacySeed string, options Options) (*StructuredSeed, error)
func ParseStructuredSeed(value string) (*StructuredSeed, error)
func ImportStructuredSeed(serialized string) (*StructuredSeed, error)
func ParseSeed(value string) (ParseResult, error) // Kind legacy|structured
func IsStructuredSeed(value string) bool
func CanonicalStructuredConfig(options Options) (StructuredSeedConfig, error)
```

`StructuredSeed` is immutable; methods: `String/Serialize`, `Verify`, `Generator`, `InspectJSON`, `MasterSeed`, `RandomPart`, `SeedValue`, `Configuration`, `Hash`, `Version`, `SpecialIdentifier`, `LegacySeedMaterialPresent`, `HasSignature`, `SignatureAlgorithm`, `SignatureVersion`, `SignatureKeyID`, `SignatureBytes`, plus signing/verification methods below. `Configuration()` returns a copy with `legacy_seed_material` masked (`LegacySeedMaterialPresent()` reports its presence without exposing the material). Layout: `<master_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<signature_block>]`. New seeds derive the encoding seed via HKDF-SHA-256; migrated legacy seeds preserve original legacy material so legacy outputs reproduce exactly. With `Options.Cryptographic` enabled the structured configuration contains `features.cryptographic = {"enabled":true,"suite":"ff1-cyclewalk-v1"}` (omitted entirely when disabled); the generator's PRP key is derived from the 16-byte Master Seed and the canonical configuration digest, not from `SeedValue()`. Migrated legacy seeds cannot enable cryptographic mode (`ErrCryptographicSeedRequired`). Passing a Structured Seed string with `HIDSEED` identifier to `NewWithOptions/New/NewChecked/ValidateSeed` routes through structured parsing; explicit non-zero Options must canonically match embedded config or return `ErrStructuredSeedOptionsConflict`.

## Cryptographic mode

```go
const (
    CryptographicVersion   = 1
    CryptographicSuite     = "ff1-cyclewalk-v1"
    CryptographicAlgorithm = "ff1-aes256"
    CryptographicRounds    = 10
    CryptographicKeyBytes  = 32
    CryptographicMinDomain = 1000000
    CryptographicTweak     = "handyid-v1-cryptographic-prp:ff1-cyclewalk-v1"
)
```

Cryptographic mode (`Options{Cryptographic: true}`, JSON `{"cryptographic":true}`, CLI
`-cryptographic`) replaces the default permutation with a keyed permutation over the
exact legal-ID set. `slot - 1` is ranked by `Rank_C` / `Unrank_C` (which include checksum
and readability boundary constraints), permuted by NIST SP 800-38G FF1 (AES-256, 10
rounds, radix 2, length `n = ceil(log2 N)` over `[0, 2^n-1]`), and restricted to
`[0, N-1]` by Cycle Walking. Decoding validates length/alphabet/checksum/readability,
computes `Rank_C`, applies inverse FF1 Cycle Walking, and recovers `slot = rank + 1`.
Capacity, external ID form, and all other optional features are unchanged.

- **Seed requirement:** `Options.Cryptographic` requires a high-entropy Structured Seed
  with a 128-bit Master Seed (`GenerateStructuredSeed`, `StructureSeed`, or an equivalent
  serialized Structured Seed). Passing a legacy seed string or a migrated legacy seed
  returns `ErrCryptographicSeedRequired` (`cryptographic_seed_required`).
- **Minimum domain:** the enclosing binary FF1 domain must satisfy `2^n >= 1,000,000`
  (NIST SP 800-38G Rev.1 2pd draft); otherwise construction/capacity returns
  `ErrCryptographicDomain` (`cryptographic_domain`) with no fallback to the old
  permutation. Default 4–12: `N = 4311578947360000`, `n = 52`; Enhanced 4–16: `n = 64`;
  a 4-character-only 160,000 domain is rejected.
- **Key derivation:** 32-byte AES-256 key = HKDF-SHA-256(IKM = 16-byte Master Seed,
  salt = `handyid-cryptographic-prp-v1`, info = `handyid-v1-ff1-cyclewalk-v1` || `0x00`
  || SHA-256(canonical Structured Seed config)); fixed FF1 tweak above. Never uses the
  encoding seed or the Ed25519 private key.
- **Length distribution:** because the permutation runs over the entire legal-ID rank
  domain, Cryptographic mode does not fill shortest IDs first; outputs can use any
  allowed length and are predominantly at the configured maximum (default 4–12: about
  95% are 12 characters).
- **Composition:** works independently with checksum, readability, Enhanced, candidate
  correction, and Ed25519; `Format` reports `Cryptographic`, `CryptographicSuite`,
  `CryptographicAlgorithm`, `CryptographicRounds`, `CryptographicDomainBits`.
- **Token use and limits:** with a high-entropy Structured Seed and a sufficiently large
  domain, IDs are keyed pseudorandom identifiers and can be used as opaque token-style
  identifiers when the application also implements authorization, expiry/revocation,
  replay handling, transport protection, and key rotation. FF1 is a standard primitive,
  but the Cycle Walking/rank/unrank composition is not an NIST-certified whole
  construction; the mode does not enlarge the domain (short IDs remain weak/enumerable),
  does not hide observed mappings, is deterministic (no per-token randomness), leaks all
  mappings if the Master Seed/key leaks, and is not a substitute for password hashing,
  MACs, signatures, or access control.

```go
seed, _ := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f",
    handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1)       // "PTPHtneHR3j3"
slot, _ := g.DecodeSlot(code)    // 1

// Combine with Enhanced (both apply; capacity stays Enhanced's capacity):
combined, _ := handyid.GenerateStructuredSeed(handyid.Options{
    Enhanced: true, Cryptographic: true,
})
_ = combined
```

## Optional Ed25519 signature

```go
func GenerateEd25519KeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error)
func EncodeEd25519PublicKey(ed25519.PublicKey) (string, error)
func ParseEd25519PublicKey(string) (ed25519.PublicKey, error)
func EncodeEd25519PrivateKey(ed25519.PrivateKey) (string, error) // security-sensitive
func ParseEd25519PrivateKey(string) (ed25519.PrivateKey, error)
func Ed25519KeyFingerprint(ed25519.PublicKey) (string, error)
func (s *StructuredSeed) SignEd25519(privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error)
func (s *StructuredSeed) RemoveSignature() (*StructuredSeed, error)
func (s *StructuredSeed) VerifySignature(publicKey ed25519.PublicKey) (SignatureVerification, error)
func ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error)
```

`SignatureVerification` fields: `State` (`SignatureVerificationState`), `Signed, Verified bool`, `Algorithm, Version, KeyID, Reason string`. Signature block (optional fifth field): `ed25519:v1:<key_id_b64url>:<signature_b64url>`; 64-byte RFC 8032 Ed25519 signature over domain-separated length-prefixed metadata + 4-field core. Verification states: `unsigned`, `signed_not_verified`, `valid`, `invalid` (plus parser errors `unsupported_signature_algorithm`, `unsupported_signature_version`, `malformed_signature_block`). Errors: `ErrSignatureVerificationFailed`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPrivateKey`, `ErrInvalidPublicKey`, `ErrUnsupportedSignatureAlgorithm`, `ErrUnsupportedSignatureVersion`, `ErrMalformedSignatureBlock`. See [FEATURES.md](FEATURES.md) for canonical signing input and trust model.

## Error values

`ErrCapacityOverflow`, `ErrChecksumNotEnabled`, `ErrChecksumMismatch`, `ErrInvalidCharacter`, `ErrUnsupportedChecksumBase`, `ErrUnsupportedChecksumVersion`, `ErrUnknownFormatVersion`, `ErrProfileRequired`, `ErrUnknownKeyID`, `ErrInvalidProfile`, `ErrReadabilityViolation`, `ErrInvalidReadability`, `ErrReadabilityCapacity`, `ErrStructuredSeedOptionsConflict`, `ErrInvalidEnhancedProfile`, `ErrInvalidMasterSeed`, `ErrCryptographicSeedRequired`, `ErrCryptographicDomain`, `ErrUnsupportedCryptographicSuite`, `ErrInvalidStructuredSeed`, `ErrUnsupportedSeedVersion`, `ErrUnsupportedEncodingAlgorithm`, `ErrStructuredSeedHashMismatch`, `ErrUnsupportedSeedConfigField`, plus Ed25519 errors above.
