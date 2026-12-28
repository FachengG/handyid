# handyID Go API and usage guide

Detailed Go API reference, format metadata, customization, validation rules, limitations,
and security notes. See
[DESIGN.md](../DESIGN.md) for the algorithm specification and
[bindings/README.md](../bindings/README.md) for other languages.

## API summary

### Validation at a glance (seedless)

`ValidateCode(code, options)` and its variants check format and enabled feature rules
without a seed. They do not prove seed ownership and do not check whether the decoded
slot exists in your store.

<table align="center">
  <thead>
    <tr>
      <th align="center">Want to check</th>
      <th align="center">Use</th>
      <th align="center">Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Basic default format only</td>
      <td align="center"><code>ValidCode(code)</code> / <code>ValidateCode(code, BasicOptions())</code></td>
      <td align="center">Default alphabet, length 4..12, alphabet/length only; no checksum or readability rules</td>
    </tr>
    <tr>
      <td align="center">Fixed Enhanced profile</td>
      <td align="center"><code>ValidateEnhancedCode(code)</code> / <code>ValidEnhancedCode(code)</code></td>
      <td align="center">Equivalent to <code>ValidateCode(code, EnhancedOptions())</code>; checksum v1 + no adjacent identical characters, total length 4..16; does <strong>not</strong> trim</td>
    </tr>
    <tr>
      <td align="center">Enhanced with surrounding whitespace</td>
      <td align="center"><code>ValidateEnhancedCodeNormalized(code)</code> / <code>ValidEnhancedCodeNormalized(code)</code></td>
      <td align="center">Trims with <code>Normalize</code> (case preserved), then validates the fixed Enhanced profile</td>
    </tr>
    <tr>
      <td align="center">Custom feature options</td>
      <td align="center"><code>ValidateCode(code, options)</code></td>
      <td align="center">Returns <code>FormatValidation</code>; no trimming; returns <code>*CodeError</code> for code failures where applicable</td>
    </tr>
    <tr>
      <td align="center">Pasted input with surrounding whitespace</td>
      <td align="center"><code>ValidateCodeNormalized(code, options)</code> / <code>ValidCodeNormalized(code, options)</code></td>
      <td align="center">Trims with <code>Normalize</code> (case preserved), then validates</td>
    </tr>
    <tr>
      <td align="center">Checksum only</td>
      <td align="center"><code>ValidateChecksum(code, options)</code></td>
      <td align="center">Checksum format and check symbol; does not apply readability rules</td>
    </tr>
    <tr>
      <td align="center">Seed-bound code</td>
      <td align="center"><code>Validator.Validate(code)</code> / <code>Generator.DecodeSlot(code)</code></td>
      <td align="center">Validates format/features and recovers the 1-based slot; still does not check domain existence</td>
    </tr>
    <tr>
      <td align="center">Seed-bound pasted input</td>
      <td align="center"><code>Validator.ValidateInput(input)</code></td>
      <td align="center">Trims surrounding whitespace, validates, and decodes</td>
    </tr>
  </tbody>
</table>

`handyid.ValidCode` is the Basic seedless check only (default alphabet, length 4..12),
so a checksum-invalid code can still pass it: `ValidCode("43Re")` is `true` while
`ValidEnhancedCode("43Re")` is `false`.

Validation checks run in a fixed order and stop at the first failure: **length**, then
**character**, then **checksum** (when enabled), then **readability** (when enabled). The
failing stage is reported by `CodeError.Kind`. Bare validation functions
(`ValidateCode`, `ValidCode`, `ValidateEnhancedCode`, `ValidEnhancedCode`,
`ValidateChecksum`, `Validator.Validate`) do not trim; use the `*Normalized` variants for
pasted input. `Normalize` and `NormalizeSeed` use Go `strings.TrimSpace` semantics: they
trim Unicode whitespace including U+0085 but not U+FEFF. JavaScript's `trim()` differs (it
trims U+FEFF but not U+0085); the JS lite validator's `normalizeCode` follows the Go
`strings.TrimSpace` behavior.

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
      <td align="center"><code>BasicMinLength</code>, <code>BasicMaxLength</code>, <code>BasicTotalSlots</code></td>
      <td align="center"><code>4</code>, <code>12</code>, <code>4311578947360000</code> — compile-time constants for the Basic profile (<code>BasicTotalSlots</code> is a typed <code>int64</code> constant); it equals <code>TotalSlots</code> (computed once at package initialization; tests enforce equality)</td>
    </tr>
    <tr>
      <td align="center"><code>EnhancedMinLength</code>, <code>EnhancedMaxLength</code></td>
      <td align="center"><code>4</code>, <code>16</code> — Enhanced default total lengths including checksum and excluding any producer signature tag</td>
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
      <td align="center"><code>SeedKindInvalid</code></td>
      <td align="center"><code>&quot;invalid&quot;</code> — <code>InspectSeed</code> classification for empty or whitespace-only seeds</td>
    </tr>
    <tr>
      <td align="center"><code>ErrInvalidSeed</code></td>
      <td align="center">seed is empty or whitespace-only</td>
    </tr>
    <tr>
      <td align="center"><code>ErrPlainSeedRequired</code>, <code>ErrSeedWhitespace</code></td>
      <td align="center">plain-only seed validation/construction error: input has the Structured Seed shape, or a non-blank seed has leading/trailing whitespace. Returned errors wrap these sentinels with actionable hints (see <code>ValidatePlainSeed</code>); test with <code>errors.Is</code></td>
    </tr>
    <tr>
      <td align="center"><code>ErrNotStructuredSeed</code></td>
      <td align="center"><code>ParseStructuredSeed</code> input does not have the Structured Seed shape (wrong field count or missing special identifier); errors also match <code>ErrInvalidStructuredSeed</code> via <code>errors.Is</code></td>
    </tr>
    <tr>
      <td align="center"><code>ErrEmptySignatureKeyID</code></td>
      <td align="center"><code>GenerateSignedStructuredSeedWithKey</code> was called with an empty Key ID</td>
    </tr>
    <tr>
      <td align="center"><code>ErrSequentialSlotOrderUnavailable</code></td>
      <td align="center">sequential slot-width helpers (<code>FirstSlotForWidth</code>, <code>SlotWidth</code>) are unavailable in Cryptographic mode</td>
    </tr>
    <tr>
      <td align="center"><code>CodeErrorKindLength</code>, <code>CodeErrorKindCharacter</code>, <code>CodeErrorKindChecksum</code>, <code>CodeErrorKindReadability</code>, <code>CodeErrorKindExhausted</code></td>
      <td align="center"><code>&quot;length&quot;</code>, <code>&quot;character&quot;</code>, <code>&quot;checksum&quot;</code>, <code>&quot;readability&quot;</code>, <code>&quot;exhausted&quot;</code> — <code>CodeError.Kind</code> values</td>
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
      <td align="center">constructor options; <code>Alphabet</code>, <code>MinLength</code>, <code>MaxLength</code> defaults select <code>BaseAlphabet</code> and <code>4..12</code>; optional <code>Checksum</code>, <code>Readability</code>, <code>CandidateCorrection</code>, <code>Enhanced</code>, <code>Signature</code>, and <code>Cryptographic</code> are documented in the Optional Feature API section</td>
    </tr>
    <tr>
      <td align="center"><code>Format</code></td>
      <td align="center">read-only metadata: version, raw alphabet, length bounds, rounds, coefficient modulus, computed <code>TotalSlots</code>, <code>TotalSlotsText</code>, <code>TotalSlotsOverflowsInt64()</code>, <code>TotalSlotsBig()</code>, optional feature state, and cryptographic suite metadata. <code>TotalSlots</code> is <code>0</code> when capacity exceeds <code>int64</code>; use the overflow-safe accessors instead; see <a href="#capacity-int64-overflow-and-width-segments">Capacity, int64 overflow, and width segments</a></td>
    </tr>
    <tr>
      <td align="center"><code>SeedInfo</code>, <code>WidthSegment</code>, <code>CodeError</code></td>
      <td align="center">diagnostic seed classification, per-width capacity segment, and structured invalid-code/encode-exhausted error (documented below)</td>
    </tr>
    <tr>
      <td align="center"><code>OptionsConflictError</code></td>
      <td align="center">structured options-mismatch diagnostic with <code>SeedProfile</code>, <code>OptionsProfile</code>, and <code>Differences []string</code>; <code>Unwrap()</code> returns <code>ErrStructuredSeedOptionsConflict</code> for <code>errors.Is</code></td>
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
      <td align="center">Check that seed is valid: a non-blank plain seed (used verbatim) or a valid Structured Seed; malformed Structured Seed shapes return an error</td>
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
    <tr>
      <td align="center"><code>NormalizeSeed(seed string) string</code></td>
      <td align="center">Trim surrounding Unicode whitespace (<code>strings.TrimSpace</code>) only; no validation or case folding</td>
    </tr>
    <tr>
      <td align="center"><code>ValidatePlainSeed(seed string) error</code></td>
      <td align="center">Plain-only strict validation: rejects Structured Seed shapes and surrounding whitespace with errors wrapping <code>ErrPlainSeedRequired</code> / <code>ErrSeedWhitespace</code> and actionable hints; accepts other seeds verbatim</td>
    </tr>
    <tr>
      <td align="center"><code>NewPlainChecked(seed string) (*Generator, error)</code></td>
      <td align="center">Plain-only Basic default generator (default alphabet, 4..12, no optional features)</td>
    </tr>
    <tr>
      <td align="center"><code>GeneratePlainSeed() (string, error)</code></td>
      <td align="center">Fresh random plain seed: 16 CSPRNG bytes as 32 lowercase hex characters; not a secret key</td>
    </tr>
    <tr>
      <td align="center"><code>InspectSeed(value string) (SeedInfo, error)</code></td>
      <td align="center">Classify a seed as plain, structured, or invalid and return diagnostic metadata (including <code>PlainReady</code>, feature flags, and exact capacity fields) without seed material. Structural/hash inspection only: <code>Valid=true</code> + <code>HasEd25519Signature=true</code> does <strong>not</strong> verify the Ed25519 signature; use <code>ParseVerifiedStructuredSeed</code> or <code>VerifySignature(...).RequireValid()</code> for provenance</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateEnhancedCode(code string) (FormatValidation, error)</code></td>
      <td align="center">Seedless Enhanced validation; equivalent to <code>ValidateCode(code, EnhancedOptions())</code>; does not trim</td>
    </tr>
    <tr>
      <td align="center"><code>ValidEnhancedCode(code string) bool</code></td>
      <td align="center">Boolean seedless Enhanced validation; does not trim</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateEnhancedCodeNormalized(code string) (FormatValidation, error)</code></td>
      <td align="center"><code>ValidateEnhancedCode(Normalize(code))</code>: trims surrounding whitespace, case preserved</td>
    </tr>
    <tr>
      <td align="center"><code>ValidEnhancedCodeNormalized(code string) bool</code></td>
      <td align="center">Boolean <code>ValidateEnhancedCodeNormalized</code></td>
    </tr>
    <tr>
      <td align="center"><code>ValidateCodeNormalized(code string, options Options) (FormatValidation, error)</code></td>
      <td align="center"><code>ValidateCode(Normalize(code), options)</code>: trims surrounding whitespace, case preserved</td>
    </tr>
    <tr>
      <td align="center"><code>ValidCodeNormalized(code string, options Options) bool</code></td>
      <td align="center">Boolean <code>ValidateCodeNormalized</code> (uses the same trimming semantics)</td>
    </tr>
    <tr>
      <td align="center"><code>WidthSegments(options Options) ([]WidthSegment, error)</code></td>
      <td align="center">Exact per-width capacity segments for configured total lengths</td>
    </tr>
    <tr>
      <td align="center"><code>CapacityAtWidth(options Options, width int) (*big.Int, error)</code></td>
      <td align="center">Exact capacity at one configured total ID width</td>
    </tr>
    <tr>
      <td align="center"><code>CapacityAtWidthInt64(options Options, width int) (int64, error)</code></td>
      <td align="center">Exact capacity at one configured total ID width as an <code>int64</code>; returns an error wrapping <code>ErrCapacityOverflow</code> when it does not fit or <code>ErrInvalidLength</code> for an out-of-range width</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error)</code></td>
      <td align="center">One-shot signed Structured Seed generation: generates a seed and fresh Ed25519 key pair, signs with the fingerprint Key ID, encodes the public key, and clears the temporary private key before returning</td>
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
      <td align="center">Format metadata, with configured alphabet, effective <code>MinLength</code>/<code>MaxLength</code>, and computed <code>TotalSlots</code> (<code>0</code> when capacity exceeds <code>int64</code>; use <code>TotalSlotsText</code>/<code>TotalSlotsOverflowsInt64()</code>/<code>TotalSlotsBig()</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>Validator() *Validator</code></td>
      <td align="center">Validator reusing this generator's derived seed state</td>
    </tr>
    <tr>
      <td align="center"><code>EncodeSlot(slot int64) (string, error)</code></td>
      <td align="center">1-based slot → code; out-of-range slots return <code>*CodeError</code> with <code>Kind</code> <code>CodeErrorKindExhausted</code> wrapping <code>ErrExhausted</code> (does not match <code>ErrInvalidCode</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>DecodeSlot(code string) (int64, error)</code></td>
      <td align="center">Code → 1-based slot; <code>*CodeError</code> (wrapping <code>ErrInvalidCode</code>) with details</td>
    </tr>
    <tr>
      <td align="center"><code>ValidCode(code string) bool</code></td>
      <td align="center">Seed-bound format check</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlots() int64</code>, <code>TotalSlotsBig() *big.Int</code></td>
      <td align="center"><code>TotalSlots()</code> is the legacy int64 view and returns <code>0</code> when capacity exceeds <code>int64</code>; use <code>TotalSlotsBig()</code>, <code>TotalSlotsOverflowsInt64()</code>, <code>MaxInt64Slot()</code>, or <code>SlotFitsInt64()</code> for overflow-capable formats</td>
    </tr>
    <tr>
      <td align="center"><code>EncodeSlotBig(slot *big.Int) (string, error)</code>, <code>DecodeSlotBig(code string) (*big.Int, error)</code></td>
      <td align="center">Arbitrary-precision slot encode/decode for capacities above int64; out-of-range encode slots return <code>*CodeError</code> with <code>Kind</code> <code>CodeErrorKindExhausted</code> wrapping <code>ErrExhausted</code></td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlotsOverflowsInt64() bool</code>, <code>MaxInt64Slot() int64</code>, <code>SlotFitsInt64(slot *big.Int) bool</code></td>
      <td align="center">Overflow-safe capacity and int64 slot-range checks</td>
    </tr>
    <tr>
      <td align="center"><code>WidthSegments() []WidthSegment</code>, <code>CapacityAtWidth(width int) (*big.Int, error)</code></td>
      <td align="center">Exact per-width capacities for this generator. <code>WidthSegments</code> recomputes fresh <code>big.Int</code> values on each call; cache the result on hot paths</td>
    </tr>
    <tr>
      <td align="center"><code>FirstSlotForWidth(width int) (*big.Int, error)</code>, <code>SlotWidth(slot int64) (int, error)</code></td>
      <td align="center">Sequential width-segment boundaries and slot-width lookup; unavailable (<code>ErrSequentialSlotOrderUnavailable</code>) in Cryptographic mode. <code>SlotWidth</code> delegates to <code>SlotWidthBig</code></td>
    </tr>
    <tr>
      <td align="center"><code>SlotWidthBig(slot *big.Int) (int, error)</code></td>
      <td align="center">Width-segment lookup for arbitrary-precision slots (above <code>math.MaxInt64</code>); returns <code>ErrSequentialSlotOrderUnavailable</code> in Cryptographic mode and <code>ErrExhausted</code> for nil/non-positive/out-of-range slots</td>
    </tr>
    <tr>
      <td align="center"><code>WidthRange(width int) (firstSlot, lastSlot int64, ok bool)</code></td>
      <td align="center">Inclusive 1-based int64 slot range for a configured total ID width; <code>ok</code> is false for a nil receiver, out-of-range width, Cryptographic mode, or a boundary that does not fit in <code>int64</code></td>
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
hexAlphabet := "0123456789ABCDEF"
total, err := handyid.CapacityForAlphabet(hexAlphabet)
fmt.Println(total, err) // 300239975153664 <nil> (int64, error)

g, err := handyid.NewWithAlphabet("42", hexAlphabet)
if err != nil {
	panic(err)
}
fmt.Println(g.Alphabet()) // "46213DCBA87590EF" (string) — seed-shuffled
code, _ := g.EncodeSlot(42)
fmt.Println(code) // "3137" (string)
slot, _ := g.DecodeSlot(code)
fmt.Println(slot) // 42 (int64)
fmt.Println(g.Format().TotalSlots) // 300239975153664 (int64)
```

One-shot helpers: `EncodeWithAlphabet("42", hexAlphabet, 42)` and
`DecodeWithAlphabet("42", hexAlphabet, "3137")`. Validators:
`NewValidatorWithAlphabet(seed, alphabet)`. A small binary alphabet is also valid:

```go
b, _ := handyid.NewWithAlphabet("42", "01")
fmt.Println(b.Format().TotalSlots) // 8176 (int64) = sum(2^4..2^12)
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
fmt.Println(g.Format().MinLength, g.Format().MaxLength) // 2 4 (int, int)
fmt.Println(g.Format().TotalSlots)                      // 168400 (int64) = 20^2 + 20^3 + 20^4
total, _ := handyid.CapacityForOptions(opts)
fmt.Println(total) // 168400 (int64)

hexAlphabet := "0123456789ABCDEF"
hexOpts := handyid.Options{Alphabet: hexAlphabet, MinLength: 2, MaxLength: 4}
hexTotal, _ := handyid.CapacityForOptions(hexOpts)
fmt.Println(hexTotal) // 69888 (int64) = 16^2 + 16^3 + 16^4
hexCode, _ := handyid.EncodeWithOptions("42", hexOpts, 42)
slot, _ := handyid.DecodeWithOptions("42", hexOpts, hexCode)
fmt.Println(slot) // 42 (int64)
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
different slot if the seed differs. When cross-seed codes must be rejected rather than
merely decoded, enable the optional short producer signature with a distinct producer
key per seed/component.

## Capacity, int64 overflow, and width segments

`CapacityForOptions` returns `ErrCapacityOverflow` when capacity does not fit `int64`;
use `CapacityForOptionsBig` (`*big.Int`) or the two-int64 `CapacityForOptions128`
(`Int128{High, Low}`) when it may overflow. Basic default formats always fit in `int64`.

For `Format` metadata, `TotalSlots` remains `0` when capacity exceeds `int64` for
backward compatibility; `TotalSlotsText` holds the exact decimal capacity. Use the new
overflow-safe accessors instead of reading `TotalSlots` alone:

- `Format.TotalSlotsOverflowsInt64() bool`
- `Format.TotalSlotsBig() (*big.Int, error)`
- `Generator.TotalSlotsOverflowsInt64() bool`
- `Generator.MaxInt64Slot() int64` — `min(total capacity, math.MaxInt64)`
- `Generator.SlotFitsInt64(slot *big.Int) bool` — `slot` is positive, at most capacity,
  and representable as a non-negative `int64`

`Generator.TotalSlots()` also returns `0` when capacity exceeds `int64` (for example an
Enhanced 4–16 generator returns `0`); use `TotalSlotsBig()`, `MaxInt64Slot()`, and
`SlotFitsInt64()` instead of relying on `Generator.TotalSlots()` for overflow-capable
formats.

Overflow-safe int64 convenience helpers:

- `(*WidthSegment).CapacityInt64() (int64, bool)`, `FirstSlotInt64() (int64, bool)`, and
  `LastSlotInt64() (int64, bool)` are nil-safe; each returns `(0, false)` for a nil
  receiver, a nil field (for example Cryptographic-mode slot boundaries), or a value
  outside `int64`.
- `Generator.WidthRange(width int) (firstSlot, lastSlot int64, ok bool)` returns the
  inclusive 1-based slot range of one width segment; `ok` is `false` for a nil
  generator, a width outside the configured range, Cryptographic mode, or a boundary
  that does not fit in `int64`. A final segment can have `FirstSlotInt64` succeed while
  `LastSlotInt64` fails (for example Enhanced width 16: first slot
  `843395946148059520` fits, last slot `16024522975128986079` does not).
- `CapacityAtWidthInt64(options, width) (int64, error)` returns an error wrapping
  `ErrInvalidLength` for an out-of-range width and `ErrCapacityOverflow` when the
  width capacity exceeds `int64`.
- `Generator.SlotWidthBig(slot *big.Int) (int, error)` is the arbitrary-precision width
  lookup; `SlotWidth(slot int64)` delegates to it.
- `WidthSegments` (package and method) recomputes fresh `big.Int` values on every call;
  cache the result on hot paths.

Verified capacity helper outputs (default alphabet): Enhanced width 4
`CapacityInt64() == (6840, true)`, `FirstSlotInt64() == (1, true)`,
`LastSlotInt64() == (6840, true)`; `WidthRange(4) == (1, 6840, true)`;
`WidthRange(12) == (6471680521339, 122961936936618, true)`; `WidthRange(3)` has
`ok == false`; Cryptographic mode `WidthRange(4)` has `ok == false`;
`CapacityAtWidthInt64(EnhancedOptions(), 16)` returns an error matching
`ErrCapacityOverflow`; `CapacityAtWidthInt64(EnhancedOptions(), 3)` returns an error
matching `ErrInvalidLength`.

```go
opts := handyid.EnhancedOptions()
g, _ := handyid.NewWithOptions("42", opts)

w4, _ := handyid.CapacityAtWidthInt64(opts, 4)
fmt.Println(w4) // 6840 (int64)

first5, last5, ok := g.WidthRange(5)
fmt.Println(first5, last5, ok) // 6841 137161 true (int64, int64, bool)

segments := g.WidthSegments()
cap4, capOK := segments[0].CapacityInt64()
fmt.Println(cap4, capOK) // 6840 true (int64, bool)

_, err := handyid.CapacityAtWidthInt64(opts, 16)
fmt.Println(errors.Is(err, handyid.ErrCapacityOverflow)) // true (bool)
```

Verified `Format` values (default alphabet):

| Format | `TotalSlots` | `TotalSlotsText` | `TotalSlotsOverflowsInt64()` | `TotalSlotsBig()` |
| --- | ---: | --- | --- | ---: |
| `FormatV1()` / Basic 4–12 | `4311578947360000` | `""` | false | `4311578947360000` |
| Checksum 4–16 | `0` | `34492631578947368000` | true | `34492631578947368000` |
| Enhanced 4–16 | `0` | `16024522975128986079` | true | `16024522975128986079` |

```go
f := handyid.FormatV1()
fmt.Println(f.TotalSlots, f.TotalSlotsOverflowsInt64()) // 4311578947360000 false (int64, bool)

opts := handyid.EnhancedOptions()
g, _ := handyid.NewWithOptions("42", opts)
ef := g.Format()
fmt.Println(ef.TotalSlots, ef.TotalSlotsText, ef.TotalSlotsOverflowsInt64()) // 0 16024522975128986079 true (int64, string, bool)
exact, _ := ef.TotalSlotsBig()
fmt.Println(exact) // 16024522975128986079 (*big.Int)
fmt.Println(g.TotalSlotsOverflowsInt64(), g.MaxInt64Slot()) // true 9223372036854775807 (bool, int64)
fmt.Println(g.TotalSlots()) // 0 (int64) — legacy int64 view; use TotalSlotsBig/MaxInt64Slot/SlotFitsInt64
fmt.Println(g.SlotFitsInt64(big.NewInt(6840)), g.SlotFitsInt64(big.NewInt(9223372036854775807))) // true true (bool, bool)
fmt.Println(g.SlotFitsInt64(new(big.Int).SetUint64(9223372036854775808))) // false (bool)
```

### Width segments

`WidthSegment{Width int; Capacity, FirstSlot, LastSlot *big.Int}` describes one
configured total ID length. `Width` is the configured **total ID length including the
checksum character** and **excluding any producer signature tag** (the tag adds fixed
characters after the core). `Capacity` is exact; `FirstSlot` and `LastSlot` are inclusive
1-based cumulative boundaries for non-cryptographic formats and `nil` in Cryptographic
mode.

- Package: `WidthSegments(options Options) ([]WidthSegment, error)`,
  `CapacityAtWidth(options Options, width int) (*big.Int, error)`.
- Generator: `WidthSegments() []WidthSegment`, `CapacityAtWidth(width int) (*big.Int, error)`,
  `FirstSlotForWidth(width int) (*big.Int, error)`, `SlotWidth(slot int64) (int, error)`,
  `SlotWidthBig(slot *big.Int) (int, error)`, and
  `WidthRange(width int) (firstSlot, lastSlot int64, ok bool)`. `WidthSegments` recomputes
  on each call; cache it on hot paths.
- A width outside the configured `MinLength..MaxLength` range returns an error wrapping
  `ErrInvalidLength`.
- In Cryptographic mode, `Capacity` is still exact, `FirstSlot`/`LastSlot` are `nil`, and
  `FirstSlotForWidth`/`SlotWidth` return `ErrSequentialSlotOrderUnavailable` because slot
  order is not sequential by width. `SlotWidth` also returns `ErrExhausted` for slots
  outside the capacity.
- `SlotWidth` accepts `int64` slots and delegates to `SlotWidthBig(*big.Int)`; use
  `SlotWidthBig`/`SlotFitsInt64`/`EncodeSlotBig` for larger slots.

Verified Enhanced 4–16 width segments (default alphabet, seed-independent):

| Width | `Capacity` | `FirstSlot` | `LastSlot` |
| ---: | ---: | ---: | ---: |
| 4 | `6840` | `1` | `6840` |
| 5 | `130321` | `6841` | `137161` |
| 6 | `2476440` | `137162` | `2613601` |
| 12 | `116490256415280` | `6471680521339` | `122961936936618` |

The Enhanced 4–16 total is `16024522975128986079`; Enhanced 4–12 sum is
`122961936936618`. Other verified width-4 capacities: Checksum 4–12 = `8000`
(1 data + 1 checksum character); Readability only with `maxConsecutiveSame=1` and no
checksum = `137180`; Basic 4 = `160000`; Basic 5 = `3200000`.

```go
opts := handyid.EnhancedOptions()
g, _ := handyid.NewWithOptions("42", opts)

seg, _ := handyid.CapacityAtWidth(opts, 4)
fmt.Println(seg) // 6840 (*big.Int)

first5, _ := g.FirstSlotForWidth(5)
fmt.Println(first5) // 6841 (*big.Int)

w4, _ := g.SlotWidth(6840)
w5, _ := g.SlotWidth(6841)
fmt.Println(w4, w5) // 4 5 (int, int)

segments, _ := handyid.WidthSegments(opts)
fmt.Println(len(segments), segments[0].Width, segments[0].Capacity) // 13 4 6840 (int, int, *big.Int)

_, err := g.FirstSlotForWidth(3)
fmt.Println(err, errors.Is(err, handyid.ErrInvalidLength)) // handyid: invalid length bounds: width 3 is outside the allowed range 4..16 true (error, bool)
```

Cryptographic mode keeps exact capacities but removes sequential slot boundaries:

```go
master := "000102030405060708090a0b0c0d0e0f"
cryptSeed, _ := handyid.StructureSeed(master, handyid.CryptographicOptions())
cg, _ := cryptSeed.Generator()
segments := cg.WidthSegments()
fmt.Println(segments[0].Width, segments[0].Capacity, segments[0].FirstSlot, segments[0].LastSlot) // 4 160000 <nil> <nil> (int, *big.Int, *big.Int, *big.Int)

_, err := cg.FirstSlotForWidth(5)
fmt.Println(err, errors.Is(err, handyid.ErrSequentialSlotOrderUnavailable)) // handyid: sequential slot width order is unavailable in cryptographic mode true (error, bool)
_, err = cg.SlotWidth(1)
fmt.Println(err) // handyid: sequential slot width order is unavailable in cryptographic mode (error)
```

## Plain seeds, trimming, and seed classification

A plain (legacy) seed is a **namespace and permutation parameter, not a secret key**.
In Basic and Enhanced modes it is not cryptographic; use a high-entropy Structured Seed
with `Options.Cryptographic` when you need keyed unpredictability. Plain seeds are used
**verbatim**: no trimming or case folding. Surrounding whitespace changes the encoding
silently — `New(" 42 ").EncodeSlot(1)` produces `tfaT`, while `New("42").EncodeSlot(1)`
produces `y4PR`.

| Operation | Semantics | Examples (verified) |
| --- | --- | --- |
| `IsStructuredSeed(value)` | Shape predicate only: true when the second dot-delimited field starts with `HIDSEED` | `"42"` false; `"abc.HIDSEED1.x"` true; `"HIDSEED1ABC"` false |
| `ParseSeed(value)` | Classify and parse: plain seeds return `ParseResult{Kind: legacy, LegacySeed: value}` unchanged; structured-shaped values parse strictly | `ParseSeed("42")` → kind `legacy`; `ParseSeed("abc.HIDSEED1.x")` → error `handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got 3` (matches `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`) |
| `ValidateSeed(value)` | Validity including Structured Seed parsing; non-blank plain seeds accepted verbatim | `ValidateSeed(" 42 ")` nil; `ValidateSeed("abc.HIDSEED1.x")` parse error (same error as above) |
| `ValidatePlainSeed(value)` | Plain-only strict: structured shape → error wrapping `ErrPlainSeedRequired` with a Structured Seed hint; blank → `ErrInvalidSeed`; non-blank with surrounding whitespace → error wrapping `ErrSeedWhitespace` with a `NormalizeSeed` hint; interior spaces allowed; input used verbatim | `"abc.HIDSEED1.x"` → `handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed`; `" 42 "` → `handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended`; `""` → `handyid: seed is required`; `"HIDSEED1ABC"` and `"a b"` → nil |
| `NewPlainChecked(seed)` | Plain-only Basic generator (default alphabet, 4..12, no optional features); never auto-routes structured shapes; propagates `ValidatePlainSeed` errors and hints unchanged | `NewPlainChecked("42")` slot 1 → `y4PR`; structured-shaped, padded, or blank input returns the errors above |
| `InspectSeed(value)` | Diagnostic classification; never modifies the seed or returns seed material; diagnostic fields are structural only (see the signature caveat below) | `InspectSeed(" 42 ")` → `SeedInfo{Kind:"legacy", Valid:true, PlainReady:false, Profile:"basic", MinLength:4, MaxLength:12, Structured:false, NeedsTrim:true, TotalSlots:4311578947360000, TotalSlotsText:"4311578947360000", TotalSlotsOverflowsInt64:false}`, nil; blank → `Kind:"invalid"`, `Valid:false`, `NeedsTrim:true` + `ErrInvalidSeed`; malformed structured shape → `Kind:"structured"`, `Structured:true`, `Valid:false` + parse error (wrong field count matches `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`) |

`SeedInfo` fields: `Kind`, `Valid`, `PlainReady`, `Profile`, `Alphabet`, `MinLength`,
`MaxLength`, `Structured`, `HasEd25519Signature`, `SignatureKeyID`, `Cryptographic`,
`ProducerSignature`, `NeedsTrim`, `Checksum`, `Readability`, `Enhanced`, `TotalSlots`,
`TotalSlotsText`, `TotalSlotsOverflowsInt64`.

- `Valid` reports a classifiable valid legacy or Structured entry. A non-blank plain seed
  with surrounding whitespace is still `Valid=true` with `NeedsTrim=true`; it is not safe
  for `NewPlainChecked` without trimming.
- `PlainReady` is true exactly when `Kind == "legacy"`, `Valid` is true, and `NeedsTrim`
  is false (equivalent to `Valid && !NeedsTrim && !Structured`): the seed can be passed to
  `NewPlainChecked` without trimming.
- A valid plain seed has `Profile` `"basic"`, `Alphabet` `BaseAlphabet`, lengths 4..12,
  `Checksum`/`Readability`/`Enhanced` false, `TotalSlots` `4311578947360000`,
  `TotalSlotsText` `"4311578947360000"`, and `TotalSlotsOverflowsInt64` false.
- A valid Structured Seed takes profile, alphabet, and lengths from the stored
  configuration; `Checksum`/`Readability`/`Enhanced` report the effective optional
  features (the Enhanced profile sets all three), and `TotalSlots`/`TotalSlotsText`/
  `TotalSlotsOverflowsInt64` report its capacity (Enhanced 4–16: `TotalSlots` `0`,
  `TotalSlotsText` `"16024522975128986079"`, `TotalSlotsOverflowsInt64` true).
  `HasEd25519Signature`/`SignatureKeyID` describe the seed-provenance Ed25519 signature,
  while `ProducerSignature` reports the producer ID tag feature.
- Malformed Structured Seeds and invalid plain seeds leave the derived feature and
  capacity fields at their zero values.

`InspectSeed` is a structural inspector: it does not take a public key and does **not**
verify the Ed25519 signature. For a Structured Seed, `Valid=true` with
`HasEd25519Signature=true` means only that the serialization/SHA-256 digest are internally
consistent and a signature block is present; a tampered signature seed still reports
`Valid=true` and `HasEd25519Signature=true`. Use `ParseVerifiedStructuredSeed`, or
`StructuredSeed.VerifySignature(...)` followed by `RequireValid()`, for signature
provenance. Use `InspectSeed` for diagnostics and `ParseSeed` when you need the seed value
to construct a generator.

`NormalizeSeed(seed)` trims surrounding Unicode whitespace only (no validation, no case
folding); `strings.TrimSpace` semantics trim U+0085 but not U+FEFF. Use it when trimming
is intended, and `ValidatePlainSeed`/`NewPlainChecked` to reject padded input. `New`,
`NewChecked`, `NewWithOptions`, and `ValidateSeed` keep their existing verbatim-seed and
structured auto-routing behavior. **Migration:** `NewChecked` and `New` accept a padded
plain seed verbatim (creating a different namespace than the trimmed seed);
`NewPlainChecked` rejects the same input with an error wrapping `ErrSeedWhitespace` and
suggests `NormalizeSeed`. If trimming is intended, call
`NewPlainChecked(handyid.NormalizeSeed(input))` (or normalize explicitly before calling
`ValidatePlainSeed`); case is never folded.

```go
fmt.Println(handyid.IsStructuredSeed("42"), handyid.IsStructuredSeed("abc.HIDSEED1.x"), handyid.IsStructuredSeed("HIDSEED1ABC")) // false true false (bool, bool, bool)
fmt.Println(handyid.ValidatePlainSeed("HIDSEED1ABC"), handyid.ValidatePlainSeed("a b")) // <nil> <nil> (error, error)

err := handyid.ValidatePlainSeed(" 42 ")
fmt.Println(err, errors.Is(err, handyid.ErrSeedWhitespace)) // handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended true (error, bool)
err = handyid.ValidatePlainSeed("abc.HIDSEED1.x")
fmt.Println(err, errors.Is(err, handyid.ErrPlainSeedRequired)) // handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed true (error, bool)

g, err := handyid.NewPlainChecked("42")
code, _ := g.EncodeSlot(1)
fmt.Println(code, err) // y4PR <nil> (string, error)

padded, _ := handyid.New(" 42 ").EncodeSlot(1)
fmt.Println(padded) // tfaT (string)
fmt.Println(handyid.NormalizeSeed(" 42 ")) // 42 (string)

// Migration: NewChecked accepts padded input verbatim; NewPlainChecked rejects it.
legacyPadded, _ := handyid.NewChecked(" 42 ")
legacyCode, _ := legacyPadded.EncodeSlot(1)
fmt.Println(legacyCode) // tfaT (string)
_, err = handyid.NewPlainChecked(" 42 ")
fmt.Println(errors.Is(err, handyid.ErrSeedWhitespace)) // true (bool)
if err != nil {
    fmt.Println(err) // handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended (error)
}
trimmed, err := handyid.NewPlainChecked(handyid.NormalizeSeed(" 42 "))
trimmedCode, _ := trimmed.EncodeSlot(1)
fmt.Println(trimmedCode, err) // y4PR <nil> (string, error)

info, err := handyid.InspectSeed(" 42 ")
fmt.Println(info.Kind, info.Valid, info.PlainReady, info.NeedsTrim, err) // legacy true false true <nil> (SeedKind, bool, bool, bool, error)
fmt.Println(info.TotalSlots, info.TotalSlotsText, info.TotalSlotsOverflowsInt64) // 4311578947360000 4311578947360000 false (int64, string, bool)

_, err = handyid.ParseSeed("abc.HIDSEED1.x")
fmt.Println(err) // handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got 3 (error)
err = handyid.ValidateSeed("abc.HIDSEED1.x")
fmt.Println(err) // handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got 3 (error)
```

`GeneratePlainSeed()` returns 16 bytes from `crypto/rand` encoded as 32 lowercase hex
characters. It is non-deterministic and **not a secret key**; it only randomizes a Basic
namespace/permutation. Use `GenerateStructuredSeed` for Cryptographic mode or embedded
feature settings. CLI equivalent: `handyid seed generate-plain`.

CLI seed inspection uses the same diagnostics: `handyid seed inspect -seed VALUE`
(optionally `-public-key KEY`) emits a JSON object combining classification with the
`SeedInfo` fields (`valid`, `plain_ready`, `needs_trim`, `profile`, `alphabet`,
`min_length`, `max_length`, `total_slots`, `total_slots_text`,
`total_slots_overflows_int64`, `checksum`, `readability`, `enhanced`,
`producer_signature`, `cryptographic`). See [FEATURES.md](FEATURES.md) for verified
outputs and the signature-inspection caveat.

## Cross-seed behavior and wrong-seed mitigation

Seed mapping is namespace-based, not an authenticated binding. For the same alphabet,
every seed shuffles the same characters, so a well-formed code minted under another seed
passes format validation and decodes deterministically to a **different slot**; format and
checksum validation alone do not establish seed provenance. When cross-seed codes must be
rejected, enable the optional short producer signature with a distinct producer key per
seed/component:

```go
g42 := handyid.New("42")
code, _ := g42.EncodeSlot(1) // "y4PR" (string)

g43 := handyid.New("43")
slot, err := g43.DecodeSlot(code)
fmt.Println(slot, err) // 48746 <nil> (int64, error) — successful decode, wrong slot; optional producer signature can reject it
```

Never mix seeds for the same identifier kind. If one process handles multiple identifier
kinds, give each a distinct **component prefix** (for example `order_`, `device_`) or
route by API context so the owning generator/validator is selected before decoding. Use
the same prefix-and-seed mapping at every write and read boundary.

If the trust model must reject codes minted for another component/seed, enable the
optional short producer signature (ID tag) with a **distinct producer key per
seed/component** (or derive per-component keys from your secret/seed material). Wrong-key
or tampered tags fail verification with `id_signature_verification_failed` (`errors.Is(err,
handyid.ErrIDSignatureVerificationFailed)`). The checksum is seed-independent, and sharing
one producer key across seeds still verifies a wrong-seed code and decodes it to another
slot, so keys must be isolated per seed/component. For structured seed provenance use
Ed25519-signed Structured Seeds verified with a trusted public key. A 4-character tag is a
lightweight online check (~17.3 bits at base 20); offline verification needs at least 128
bits of tag entropy (30 characters at base 20) or Ed25519. The producer signature
authenticates the unid under the key and does not replace authorization.

Verified Go API example (`keyA` bytes `0x00..0x0f`, `keyB` bytes `0x10..0x1f`):

```go
keyA, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
keyB, _ := hex.DecodeString("101112131415161718191a1b1c1d1e1f")
sigOpts := handyid.Options{Signature: &handyid.SignatureOptions{Enabled: true, Length: 4}}

g42Sig, _ := handyid.NewWithOptions("42", sigOpts)
g43Sig, _ := handyid.NewWithOptions("43", sigOpts)
codeA, _ := g42Sig.SignSlot(1, keyA) // "y4PRT3TD" (string)
codeB, _ := g43Sig.SignSlot(1, keyB) // "JhfD7DDn" (string)

_, verifyErr := g42Sig.VerifySignedID(codeB, keyA)
fmt.Println(verifyErr) // handyid: short ID signature verification failed (error)
fmt.Println(errors.Is(verifyErr, handyid.ErrIDSignatureVerificationFailed)) // true (bool)

// Shared key across seeds: a wrong-seed code still verifies and decodes to another slot
// (enable the producer signature with a distinct per-seed key to reject it).
sharedSlot, _ := g43Sig.DecodeSignedSlot(codeA, keyA)
fmt.Println(sharedSlot) // 48746 (int64)
```

The same flows via CLI (`KEYA=AAECAwQFBgcICQoLDA0ODw`, `KEYB=EBESExQVFhcYGRobHB0eHw`):

```sh
KEYA=AAECAwQFBgcICQoLDA0ODw
KEYB=EBESExQVFhcYGRobHB0eHw

handyid encode -seed 42 -slot 1 -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true}
handyid encode -seed 43 -slot 1 -producer-key "$KEYB"
# {"code":"JhfD7DDn","ok":true}
handyid decode -seed 42 -code JhfD7DDn -producer-key "$KEYA"
# stderr: {"ok":false,"error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed"} (exit 1)
handyid decode -seed 43 -code y4PRT3TD -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true,"slot":48746,"slot_text":"48746"}
```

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
   different slot; enable the optional short producer signature with a distinct producer
   key per seed/component when cross-seed codes must be rejected. `Validate` /
   `ValidateInput` perform this step; `ValidateInput` trims surrounding whitespace first
   (case is preserved).
3. **Domain validity** — does that slot actually exist in your system? The library knows
   nothing about your devices, orders, or records. After decoding, the caller checks its
   entity store / allocation range. A format-valid code can decode to a nonexistent slot
   (for example a mistyped allowed character under the correct seed, or a code from
   another seed/application); treat a missing domain record as a failed lookup and ask
   the user to re-check the code.

```go
v, _ := handyid.NewValidator("42")

// 1. Format validity + 2. seed-bound decoding:
slot, err := v.Validate("y4PR") // 1 <nil> (int64, error)
if errors.Is(err, handyid.ErrInvalidCode) {
	// The error message lists the allowed alphabet so the user can spot a misread.
}

// "57DF" is format-valid under seed 42, but it decodes to a different slot
// (optional producer signature with a distinct per-component key can reject it):
slot, _ = v.Validate("57DF") // 138194 (int64) (not 1)

// 3. Domain validity is the caller's responsibility:
// exists := store.HasSlot(slot)
// if !exists { tell the user to check the code }
```

### Seedless validation helpers

`ValidateEnhancedCode` / `ValidEnhancedCode` validate the fixed Enhanced profile
without constructing a generator or supplying a seed; they do **not** trim, so pasted
input uses `ValidateEnhancedCodeNormalized` / `ValidEnhancedCodeNormalized`.
`ValidateCodeNormalized` / `ValidCodeNormalized` trim surrounding whitespace (case
preserved; `Normalize`/`strings.TrimSpace` semantics, trimming U+0085 but not U+FEFF)
before `ValidateCode`. Validation order is length → character → checksum → readability;
see the `CodeError` section for the structured failing stage and position.

```go
fmt.Println(handyid.ValidEnhancedCode("r4JF")) // true (bool)
fmt.Println(handyid.ValidEnhancedCode("3337")) // false (bool)
fmt.Println(handyid.ValidEnhancedCode(" r4JF "), handyid.ValidEnhancedCodeNormalized(" r4JF ")) // false true (bool, bool)

_, err := handyid.ValidateEnhancedCode("3337")
fmt.Println(err) // handyid: readability constraint violated: character '3' repeats more than 1 times consecutively (error)

fmt.Println(handyid.ValidCode("43Re"), handyid.ValidEnhancedCode("43Re")) // true false (bool, bool)

v, err := handyid.ValidateCodeNormalized(" r4JF ", handyid.EnhancedOptions())
fmt.Println(v.Valid, v.Code, v.Data, v.Checksum, err) // true r4JF r4J F <nil> (bool, string, string, string, error)

v, err = handyid.ValidateEnhancedCodeNormalized(" r4JF ")
fmt.Println(v.Valid, v.Code, err) // true r4JF <nil> (bool, string, error)
fmt.Println(handyid.ValidCodeNormalized(" y4PR ", handyid.BasicOptions())) // true (bool)
```

Without normalization, `ValidateCode(" r4JF ", handyid.EnhancedOptions())` and
`ValidateEnhancedCode(" r4JF ")` reject the leading space with
`handyid: invalid character: character ' ' at position 1 is not in the allowed alphabet
3457DFHJPRTaefhjnrty`.

### Structured invalid-code errors (`CodeError`)

Decode/validation paths (including `DecodeSlot`, `ValidateCode`, `ValidateChecksum`,
and `ValidateEnhancedCode`) return `*CodeError` for invalid codes, and encode paths
return `*CodeError` for out-of-range slots. The error text is unchanged from the legacy
errors. Use `errors.As` to inspect structured context programmatically.

```go
type CodeError struct {
    Kind            string // CodeErrorKindLength|Character|Checksum|Readability|Exhausted
    Position        int    // 1-based byte position for character and readability errors, otherwise 0
    Character       byte   // offending byte for character and readability errors, otherwise 0
    CharacterRune   rune   // decoded UTF-8 rune at Position when valid; 0 otherwise
    AllowedAlphabet string // configured alphabet when known
    MinLength       int    // effective total length bounds
    MaxLength       int
    ChecksumVersion int    // effective checksum version for checksum errors, otherwise 0
}
```

Validation checks run in order and stop at the first failure: **length**, **character**,
**checksum** (when enabled), **readability** (when enabled). Basic validation runs length
then character. `Kind` identifies the failing stage.

- `Position` is the 1-based **byte** position in the input string; `Character` is the raw
  offending byte (first byte of the UTF-8 sequence). `CharacterRune` is the decoded
  user-visible rune starting at that byte: for ASCII it equals `rune(Character)`; for
  multi-byte UTF-8 input it is the full rune (for example `'é'` rather than the lead byte
  `0xC3`); it is `0` when unavailable or the bytes are not valid UTF-8. The legacy error
  message still prints the raw byte.
- Readability violations also fill `Position`, `Character`, and `CharacterRune` (for
  example Enhanced `"3337"` reports `Kind` readability, `Position` 2, `Character` `'3'`,
  `CharacterRune` `'3'`). For multi-byte input such as `"éabc"` under Enhanced/Basic,
  `Position` is 1, `Character` is `0xC3`, and `CharacterRune` is `'é'`; the legacy message
  displays `'Ã'` for the raw lead byte.

`Error()` returns the legacy message; `Unwrap()` exposes the cause. For decode and
validation errors, `Is(target)` matches `ErrInvalidCode`, the legacy cause chain, and the
kind-specific sentinel: `length` → `ErrInvalidLength`, `character` →
`ErrInvalidCharacter`, `checksum` → `ErrChecksumMismatch`, `readability` →
`ErrReadabilityViolation`, `exhausted` → `ErrExhausted`. Decode-path exhausted errors
(malformed input overflowing the slot space) match both `ErrInvalidCode` and
`ErrExhausted`.

Encode-path exhausted errors from `EncodeSlot`, `EncodeSlotBig`, `SignSlot`/`SignSlotBig` (out of
range), `Encode`, `EncodeWithAlphabet`, and `EncodeWithOptions` are also `*CodeError` with `Kind`
`CodeErrorKindExhausted`: `Error()` is the unchanged `handyid: identifier slot space
exhausted`, `errors.Is(err, ErrExhausted)` is true, `errors.As` works, and they do **not**
match `ErrInvalidCode`. CLI error classifications remain unchanged because the CLI
unwraps the legacy cause.

```go
g := handyid.New("42")
_, err := g.DecodeSlot("579d")
fmt.Println(err) // handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive) (error)

var codeErr *handyid.CodeError
if errors.As(err, &codeErr) {
    fmt.Println(codeErr.Kind, codeErr.Position, string(codeErr.Character), string(codeErr.CharacterRune)) // character 3 9 9 (string, int, string, string)
    fmt.Println(codeErr.AllowedAlphabet, codeErr.MinLength, codeErr.MaxLength) // 3457DFHJPRTaefhjnrty 4 12 (string, int, int)
}
fmt.Println(errors.Is(err, handyid.ErrInvalidCode), errors.Is(err, handyid.ErrInvalidCharacter)) // true true (bool, bool)

gChecksum, _ := handyid.NewWithOptions("42", handyid.Options{
    Checksum: &handyid.ChecksumOptions{Enabled: true},
})
_, err = gChecksum.DecodeSlot("43Re")
fmt.Println(err) // handyid: checksum mismatch (error)
if errors.As(err, &codeErr) {
    fmt.Println(codeErr.Kind, codeErr.ChecksumVersion) // checksum 1 (string, int)
}
fmt.Println(errors.Is(err, handyid.ErrChecksumMismatch)) // true (bool)

gEnhanced, _ := handyid.NewWithOptions("42", handyid.EnhancedOptions())
_, err = gEnhanced.DecodeSlot("3337")
fmt.Println(err) // handyid: readability constraint violated: character '3' repeats more than 1 times consecutively (error)
if errors.As(err, &codeErr) {
    fmt.Println(codeErr.Kind, codeErr.Position, string(codeErr.Character), string(codeErr.CharacterRune), codeErr.MinLength, codeErr.MaxLength) // readability 2 3 3 4 16 (string, int, string, string, int, int)
}
fmt.Println(errors.Is(err, handyid.ErrReadabilityViolation)) // true (bool)

// Multi-byte UTF-8: Position is the 1-based byte offset; Character keeps the raw
// lead byte (0xC3, printed as 'Ã' in the legacy message); CharacterRune is the
// decoded user-visible rune.
_, err = handyid.ValidateEnhancedCode("éabc")
fmt.Println(err) // handyid: invalid character: character 'Ã' at position 1 is not in the allowed alphabet 3457DFHJPRTaefhjnrty (error)
if errors.As(err, &codeErr) {
    fmt.Println(codeErr.Kind, codeErr.Position, codeErr.Character, string(codeErr.CharacterRune)) // character 1 195 é (string, int, uint8, string)
}

// Encode-path exhausted errors are structured too, but do not match ErrInvalidCode.
_, err = g.EncodeSlot(0)
fmt.Println(err) // handyid: identifier slot space exhausted (error)
if errors.As(err, &codeErr) {
    fmt.Println(codeErr.Kind, errors.Is(err, handyid.ErrExhausted), errors.Is(err, handyid.ErrInvalidCode)) // exhausted true false (string, bool, bool)
}
```

## Limitations and design tradeoffs

These are intentional, documented properties of format v1.

- **Seed mapping is namespace-based, not an authenticated binding.** Mixing seeds yields
  the wrong slot, not an error. Use component prefixes or route context; if cross-seed
  codes must be rejected, verify the optional short producer signature with a distinct key
  per seed/component (see the section above). This is the single most important operational
  rule.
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
- **Cross-seed codes are not rejected by default; default Basic has no checksum.** Seed
  mapping is a namespace, not an authenticated binding. The optional checksum detects
  accidental input mistakes only, is seed-independent, and does not validate the seed. A
  well-formed code from another seed, or with one allowed character changed, decodes to a
  different valid slot. Use component prefixes/route context and verify decoded slots
  against your entity store; if the trust model requires rejecting cross-seed codes, enable
  the optional short producer signature with a distinct producer key per seed/component
  (wrong-key or tampered tags fail with `id_signature_verification_failed`; sharing one key
  across seeds still verifies a wrong-seed code).
- **Plain seeds are not secret keys; white space is significant.** In Basic and Enhanced
  modes the seed only selects a namespace/permutation. Seeds are used verbatim, so
  leading/trailing whitespace changes every code; trim explicitly with `NormalizeSeed` or
  reject padded input with `ValidatePlainSeed`/`NewPlainChecked`. Use a high-entropy
  Structured Seed for Cryptographic mode.
- **Ed25519 trust anchor storage.** A Structured Seed signature proves possession of the
  matching private key only when verified with a trusted public key obtained
  out-of-band. If the public key is stored alongside the seed in the same database and an
  attacker can replace both, local verification cannot detect substitution. Store the
  trusted public key in configuration/code or a separate store when substitution matters.
  Diagnostic inspection is not verification: `InspectSeed` reports `Valid=true` and
  `HasEd25519Signature=true` for a structurally consistent signed seed even when the
  Ed25519 signature is tampered; use `ParseVerifiedStructuredSeed` or
  `VerifySignature(...).RequireValid()` for provenance. See
  [SECURITY.md](../SECURITY.md).
- **Case is significant.** `Normalize` trims surrounding Unicode whitespace only; it
  never folds case. Use `Validator.ValidateInput` or `Normalize` before `DecodeSlot` when
  accepting pasted text, and validate raw input length before normalization if you need
  to bound caller-supplied whitespace.
- **Input work is bounded.** Code length is checked against the configured bounds
  (default 4..12; Enhanced total length 4..16) before arithmetic. Custom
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
    Signature *SignatureOptions     // short producer signature (ID tag): Enabled, Length (default 4, 1..32), Placement (after_checksum|before_checksum)
    Cryptographic bool              // keyed FF1/AES-256 + Cycle Walking; requires a high-entropy Structured Seed
}

func BasicOptions() Options        // zero Options
func EnhancedOptions() Options     // Options{Enhanced: true}
func CryptographicOptions() Options // Options{Cryptographic: true}
```

`EnhancedOptions()` returns the Enhanced **profile marker** `Options{Enhanced: true}` and
leaves the pointer subfields `Checksum`, `Readability`, `CandidateCorrection`, and `Signature` nil and sets `Cryptographic` to false; option resolution
expands the marker to the fixed Enhanced settings. Do not mutate the returned value's
subfields in place. For custom feature settings, construct explicit `Options` fields (or
copy and set explicit subfields) instead.

`NewWithOptions`, `EncodeWithOptions`, `DecodeWithOptions`, `NewValidatorWithOptions`, `CapacityForOptions`, `CapacityForOptionsBig`, `CapacityForOptions128`, `ValidateCode`, `ValidateChecksum`, `SuggestCorrections`, `FormatV1`, and `Generator.Format()` include extended metadata (`ChecksumEnabled`, `ChecksumVersion`, `ChecksumWidth`, `ReadabilityEnabled`, `MaxConsecutiveSame`, `MaxTotalOccurrencesPerCharacter`, `ForbiddenPatternsCount`, `CheckChecksumBoundary`, `Enhanced`, `Cryptographic`, `CryptographicSuite`, `CryptographicAlgorithm`, `CryptographicRounds`, `CryptographicDomainBits`, `TotalSlotsText`). `Generator` adds `TotalSlots()`, `TotalSlotsBig()`, `EncodeSlotBig(*big.Int)`, `DecodeSlotBig(string)` (feature capacities may exceed int64). Short producer signature methods on `Generator`: `SignSlot(slot int64, key []byte) (string, error)`, `SignSlotBig(*big.Int, []byte) (string, error)`, `VerifySignedID(code string, key []byte) (*VerifiedSignedID, error)`, `DecodeSignedSlot(code string, key []byte) (int64, error)`, and `DecodeSignedSlotBig(code string, []byte) (*big.Int, error)`; layout comes from `Options.Signature` (`Enabled`, `Length` default 4 in 1..32, `Placement` `after_checksum`/`before_checksum`). `VerifiedSignedID` contains `Code`, `Unid`, `Checksum`, `Core`, `Tag`, `Slot`. Checksum and signature depend only on `unid`; supported layouts are `unid`, `unid+checksum`, `unid+sign`, `unid+checksum+sign`, `unid+sign+checksum`. Signature layout is stored in Structured Seed `features.signature` (`enabled`, `length`, `placement`) and omitted when disabled for backward compatibility. When signature is enabled, unsigned `EncodeSlot`/`DecodeSlot` return `ErrIDSignatureKeyRequired`; key requires at least 16 bytes; see `docs/FEATURES.md` for DP rank/unrank tag selection, exact-error semantics, offline entropy thresholds, and online rate-limit notes.

## Short ID examples (seed `"42"`, slot `1`)

These outputs are short, real generated IDs. The CLI prints the same codes as JSON
(`handyid encode -seed 42 -slot 1` → `{"code":"y4PR","ok":true}`).

Basic, checksum, and Enhanced:

```go
// Basic (default)
basic := handyid.New("42")
code, _ := basic.EncodeSlot(1)
fmt.Println(code) // "y4PR" (string)

// Checksum with default bounds 4-12: unid 43R + checksum a
gChecksum, _ := handyid.NewWithOptions("42", handyid.Options{
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gChecksum.EncodeSlot(1)
fmt.Println(code) // "43Ra" (string)

// Checksum aligned: min 5 / max 13 total includes the checksum (4-char unid + 1 checksum)
gAligned, _ := handyid.NewWithOptions("42", handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum: &handyid.ChecksumOptions{Enabled: true},
})
code, _ = gAligned.EncodeSlot(1)
fmt.Println(code) // "y4PRf" (string)
slot, _ := gAligned.DecodeSlot(code)
fmt.Println(slot) // 1 (int64)

// Enhanced (default bounds 4-16): 3 data chars + checksum
gEnhanced, _ := handyid.NewWithOptions("42", handyid.Options{Enhanced: true})
code, _ = gEnhanced.EncodeSlot(1)
fmt.Println(code) // "r4JF" (string)
```

Short producer signature layouts with the shared demo key (bytes `0x00..0x0f`,
base64url `AAECAwQFBgcICQoLDA0ODw`; the CLI takes the base64url form with
`-producer-key`):

```go
const keyHex = "000102030405060708090a0b0c0d0e0f"
key, _ := hex.DecodeString(keyHex)

// Signature only: unid y4PR + tag T3TD (default bounds 4-12)
gSig, _ := handyid.NewWithOptions("42", handyid.Options{
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
})
signedCode, _ := gSig.SignSlot(1, key)
fmt.Println(signedCode) // "y4PRT3TD" (string)
verified, _ := gSig.VerifySignedID(signedCode, key)
fmt.Println(verified.Unid)     // "y4PR" (string)
fmt.Println(verified.Checksum) // "" (string)
fmt.Println(verified.Tag)      // "T3TD" (string)
fmt.Println(verified.Slot)     // 1 (*big.Int)

// Checksum + signature, after_checksum (default placement): y4PR + f + T3TD
gAfter, _ := handyid.NewWithOptions("42", handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "after_checksum"},
})
signedCode, _ = gAfter.SignSlot(1, key)
fmt.Println(signedCode) // "y4PRfT3TD" (string)
verified, _ = gAfter.VerifySignedID(signedCode, key)
fmt.Println(verified.Unid, verified.Checksum, verified.Tag) // y4PR f T3TD (string, string, string)

// Signature + checksum, before_checksum: y4PR + T3TD + f
gBefore, _ := handyid.NewWithOptions("42", handyid.Options{
	MinLength: 5, MaxLength: 13,
	Checksum:  &handyid.ChecksumOptions{Enabled: true},
	Signature: &handyid.SignatureOptions{Enabled: true, Length: 4, Placement: "before_checksum"},
})
signedCode, _ = gBefore.SignSlot(1, key)
fmt.Println(signedCode) // "y4PRT3TDf" (string)
verified, _ = gBefore.VerifySignedID(signedCode, key)
fmt.Println(verified.Unid, verified.Checksum, verified.Tag) // y4PR f T3TD (string, string, string)
slot, _ := gBefore.DecodeSignedSlot(signedCode, key)
fmt.Println(slot) // 1 (int64)
```

### Structured Seeds embed feature settings

A Structured Seed records the full configuration, so a Structured Seed string routes through its embedded features; `Options{}` is enough in Go:

```go
master := "000102030405060708090a0b0c0d0e0f"
readableOpts := handyid.Options{
	Readability: &handyid.ReadabilityOptions{Enabled: true, MaxConsecutiveSame: 1},
}
structured, _ := handyid.StructureSeed(master, readableOpts)
seedString := structured.String()
gStructured, _ := handyid.NewWithOptions(seedString, handyid.Options{})
code, _ := gStructured.EncodeSlot(1)
fmt.Println(code) // "hRtf" (string)
slot, _ := gStructured.DecodeSlot(code)
fmt.Println(slot) // 1 (int64)
```

On the CLI, generate the seed with `MASTER=000102030405060708090a0b0c0d0e0f` and
`handyid seed generate -seed "$MASTER" -readability -max-consecutive-same 1`, capture
its `structured_seed`, then decode with `-structured-seed` and **no** repeated
feature/alphabet/length flags: `handyid decode -structured-seed "$STRUCTURED" -code hRtf`
returns `{"code":"hRtf","ok":true,"slot":1,"slot_text":"1"}`, while decoding `TTTT` returns
`readability_violation`. Combining `-structured-seed` with `-seed` or explicit
feature/alphabet/length flags fails with `usage`. A legacy seed such as `-seed 42` still
requires matching feature flags on decode (`-checksum ...`, `-readability ...`).

## Capacity (> int64)

```go
type Int128 struct { High, Low int64 }
value = High*2^64 + uint64(Low) // non-negative; temporary limit 0..2^127-1
func CapacityForOptions128(options Options) (Int128, error)
```

`Int128` helpers: `Big() *big.Int`, `String() string`, `FitsInt64()` (`High == 0 && Low >= 0`: single int64 suffices), `Int64()` (valid when `FitsInt64`). `Low` is signed but represents the unsigned two's-complement low 64 bits: `value = High * 2^64 + uint64(Low)`; `High == 0` with a negative `Low` still exceeds int64. Reconstruct with `new(big.Int).SetInt64(high)`, `Lsh(..., 64)`, and `Add(..., new(big.Int).SetUint64(uint64(low)))`, or use `Int128.Big()`. Larger capacities use two int64 halves; values above 2^127-1 return `ErrCapacityOverflow` (`capacity_overflow`). Values (default alphabet): V1 4..12 = `4311578947360000` (High `0`, Low `4311578947360000`); checksum 4..12 = `215578947368000` (High `0`, Low `215578947368000`); checksum 4..16 = `34492631578947368000` (High `1`, Low `-2400856568471735232`); Enhanced 4..16 = `16024522975128986079` (High `0`, Low `-2422221098580565537`).

## Validation / corrections

```go
func ValidateCode(code string, options Options) (FormatValidation, error)
func ValidateCodeNormalized(code string, options Options) (FormatValidation, error)
func ValidCodeNormalized(code string, options Options) bool
func ValidateEnhancedCode(code string) (FormatValidation, error)
func ValidEnhancedCode(code string) bool
func ValidateEnhancedCodeNormalized(code string) (FormatValidation, error)
func ValidEnhancedCodeNormalized(code string) bool
func ValidateChecksum(code string, options Options) (ChecksumValidation, error)
func ParseFeatureSettingsJSON(settingsJSON string) (Options, error) // supports enhanced/cryptographic/checksum/readability JSON; empty = no features
func SuggestCorrections(input string, options CorrectionOptions) (CorrectionResult, error)
```

`ValidateEnhancedCode` equals `ValidateCode(code, EnhancedOptions())`;
`ValidEnhancedCode` returns whether it succeeds. Neither trims: pasted input uses
`ValidateEnhancedCodeNormalized` / `ValidEnhancedCodeNormalized`.
`ValidateCodeNormalized` / `ValidCodeNormalized` apply `Normalize` (trim surrounding
whitespace, case preserved; `strings.TrimSpace` semantics) before `ValidateCode`. These
seedless helpers validate format/feature rules only; they do not prove seed correctness
or domain existence. Validation order is length → character → checksum → readability.
Validation/decode failures return `*CodeError` where applicable (see the CodeError
section above), preserving legacy error text and `errors.Is` matches.
`ValidateChecksum` also returns `*CodeError` for length, character, and checksum-symbol
failures; configuration errors such as a disabled checksum remain plain sentinels like
`ErrChecksumNotEnabled`.

`FormatValidation` fields: `Valid, Code, Data, Checksum, ChecksumOK, ReadabilityOK, Length, DataLength, ChecksumVersion`. `ChecksumValidation` fields: `Valid, Code, Data, Checksum, ChecksumOK, Length, DataLength, ChecksumVersion` (checksum-only; does not apply readability rules). `CorrectionOptions` embeds `Options` plus `ExpectedLength int`, `IncludeNonAdjacent bool`. Result fields: `Input`, `Status` (`VALID`, `NO_CANDIDATE`, `UNIQUE_CANDIDATE`, `MULTIPLE_CANDIDATES`, `INVALID_LENGTH`, `INVALID_CHARACTER`), `Candidates` (`Code`, `Operation` = substitution/adjacent_swap/non_adjacent_swap/insertion/deletion, positions, character), `Count`, `Unique`, `ChecksumValidated`.

The JavaScript lite validator (`handyid/validate`; see [FEATURES.md](FEATURES.md)) mirrors
these helpers: exported constants `MIN_LENGTH`, `MAX_LENGTH`, `ENHANCED_MIN_LENGTH`,
`ENHANCED_MAX_LENGTH`, `BASIC_MIN_LENGTH`, `BASIC_MAX_LENGTH` alongside `ALPHABET` and
`CHECKSUM_VERSION`; `validateCodeNormalized`, `validCodeNormalized`,
`validateEnhancedCodeNormalized`, and `validEnhancedCodeNormalized` trim with
`normalizeCode` before validating. The `valid*` functions return `false` for non-string
inputs (they do not throw); the `validate*` functions throw `TypeError` for non-string
inputs. `ValidationError` exposes `characterRune`, `minLength`, `maxLength`, and
`checksumVersion` (in addition to `character`), and the same fields on its frozen
`.details` object.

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

`StructuredSeed` is immutable; methods: `String/Serialize`, `Verify`, `Generator`, `InspectJSON`, `MasterSeed`, `RandomPart`, `SeedValue`, `Options`, `Configuration`, `Hash`, `Version`, `SpecialIdentifier`, `LegacySeedMaterialPresent`, `HasSignature`, `SignatureAlgorithm`, `SignatureVersion`, `SignatureKeyID`, `SignatureBytes`, plus signing/verification methods below. `Configuration()` returns a copy with `legacy_seed_material` masked (`LegacySeedMaterialPresent()` reports its presence without exposing the material). Layout: `<master_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<signature_block>]`. New seeds derive the encoding seed via HKDF-SHA-256; migrated legacy seeds preserve original legacy material so legacy outputs reproduce exactly. With `Options.Cryptographic` enabled the structured configuration contains `features.cryptographic = {"enabled":true,"suite":"ff1-cyclewalk-v1"}` (omitted entirely when disabled); the generator's PRP key is derived from the 16-byte Master Seed and the canonical configuration digest, not from `SeedValue()`. Migrated legacy seeds cannot enable cryptographic mode (`ErrCryptographicSeedRequired`). Passing a Structured Seed string with `HIDSEED` identifier to `NewWithOptions/New/NewChecked/ValidateSeed` routes through structured parsing; explicit non-zero Options must canonically match embedded config or return an error matching `ErrStructuredSeedOptionsConflict` via `errors.Is` (`ValidateOptions`/`GeneratorForOptions` return `*OptionsConflictError`, see below).

`ParseStructuredSeed` on input without the Structured Seed shape (wrong field count or a
missing special identifier) returns an error matching both `ErrNotStructuredSeed` and
`ErrInvalidStructuredSeed` via `errors.Is`; for example
`ParseStructuredSeed("42")` → `handyid: input is not a structured seed: expected 4 or 5
dot-delimited fields, got 1`. Malformed structured inputs that carry the reserved
identifier report their specific error sentinel as before.

**Treat the serialized Structured Seed as an opaque, versioned format.** Persist and
transport the string returned by `String()`, and inspect/parse it through
`ParseStructuredSeed`, `ParseSeed`, or `ParseVerifiedStructuredSeed` plus methods such as
`HasSignature()`, `SignatureKeyID()`, `Configuration()`, `Options()`, `Hash()`,
`Version()`, and `SpecialIdentifier()`. Do not parse or assert on literal `HIDSEED1` or
`ed25519:v1:` string fragments; future format revisions use `HIDSEEDn` and are rejected
with `ErrUnsupportedSeedVersion` (`unsupported_seed_version`) until supported.
`IsStructuredSeed` is only a shape predicate, not validation.

Method roles for a parsed/validated seed:

- **`Options()`** reconstructs the canonical `Options` from the embedded configuration
  (for an Enhanced seed: default alphabet, `MinLength=4`, `MaxLength=16`, `Enhanced=true`,
  checksum and readability enabled, etc.). Use it when an API requires an `Options`
  value for the same format, such as `NewWithOptions`, `CapacityForOptions`, or
  `ValidateCode`.
- **`Configuration()`** returns a diagnostic, redacted copy of `StructuredSeedConfig`
  (legacy seed material masked/empty); use it for inspection/display, not as an
  encoding path.
- **`Generator()`** builds a `Generator` directly from the parsed seed's stored
  configuration and random material (verifying the seed's serialization/SHA-256
  consistency first).
- **`GeneratorForOptions(options)`** validates that `options` canonically equal the
  embedded configuration (mismatch returns `*OptionsConflictError` wrapping
  `ErrStructuredSeedOptionsConflict`) and then calls `Generator()`. `Generator()` re-runs
  `Verify()` on the stored payload; after `ParseVerifiedStructuredSeed` or
  `VerifySignature`, call `Generator()` directly to avoid repeated verification. This
  helper does not verify the optional Ed25519 signature; use
  `ParseVerifiedStructuredSeed` or `VerifySignature` for provenance.
- **`NewWithOptions(structuredString, Options{})`** auto-accepts the embedded
  configuration because zero options mean "use embedded config".
  **`NewWithOptions(parsed.String(), EnhancedOptions())`** supplies non-zero options and
  therefore asserts a canonical configuration match (mismatch returns an error matching
  `ErrStructuredSeedOptionsConflict` via `errors.Is`). Note that `BasicOptions()` is also the zero
  `Options` value, so `NewWithOptions(parsed.String(), BasicOptions())` auto-accepts an
  Enhanced seed, while `parsed.MatchesOptions(BasicOptions())` and
  `parsed.ValidateOptions(BasicOptions())` report a mismatch. Prefer
  `parsed.MatchesOptions(options)` / `parsed.GeneratorForOptions(options)` +
  `parsed.Generator()` over re-parsing serialized strings.

### Structured seed helpers and option matching

```go
func ParseVerifiedStructuredSeed(value string, publicKey ed25519.PublicKey, expectedKeyID ...string) (*StructuredSeed, error)
func GenerateSignedStructuredSeed(options Options) (*StructuredSeed, ed25519.PrivateKey, ed25519.PublicKey, string, error)
func GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error)
func GenerateSignedStructuredSeedWithKey(options Options, privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error)
func (s *StructuredSeed) SignEd25519WithKeyPair(privateKey ed25519.PrivateKey) (*StructuredSeed, string, error)
func (s *StructuredSeed) MatchesOptions(options Options) bool
func (s *StructuredSeed) ValidateOptions(options Options) error
func (s *StructuredSeed) DiffOptions(options Options) []string
func (s *StructuredSeed) GeneratorForOptions(options Options) (*Generator, error)
func (f StructuredSeedFeatures) CryptographicEnabled() bool
func (f StructuredSeedFeatures) ProducerSignatureEnabled() bool
func (c StructuredSeedConfig) CryptographicEnabled() bool
func (c StructuredSeedConfig) ProducerSignatureEnabled() bool
```

- **`ParseVerifiedStructuredSeed`** is the strict verification entry point: `err == nil`
  means the seed parsed, its Ed25519 signature is valid under `publicKey`, and, when one
  or more `expectedKeyID` values are provided, the signature's bound Key ID equals at
  least one of them (any-of match, supporting key rotation). Passing no `expectedKeyID`
  disables the Key ID check; passing the explicit value `""` matches only an empty bound
  Key ID. A mismatch error includes the signed Key ID and all expected values, for example
  `handyid: structured seed signature key ID mismatch: got "ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw" want one of ["a", "b"]`,
  and wraps `ErrSignatureKeyIDMismatch`. Unsigned seeds return an error
  wrapping `ErrSignatureNotPresent`; a missing/nil public key for a signed seed returns
  an error wrapping `ErrTrustedPublicKeyRequired`; a malformed public key returns an
  error wrapping `ErrInvalidPublicKey`; wrong keys or invalid signatures return an error
  wrapping `ErrSignatureVerificationFailed` including the verification state and reason;
  a plain/non-structured seed parse error wraps both `ErrNotStructuredSeed` and
  `ErrInvalidStructuredSeed` (and surfaces `ErrNotStructuredSeed`'s message). A Key ID is
  signed metadata only, not a cryptographic binding to the public key; trust comes from
  Ed25519 verification under the trusted public key. **Migration:** diagnostic messages
  include hints/differences, and the Key ID mismatch text uses uppercase `key ID`; match
  outcomes with `errors.Is`/`errors.As` (`ErrNotStructuredSeed`, `ErrInvalidStructuredSeed`,
  `ErrSignatureKeyIDMismatch`, `ErrStructuredSeedOptionsConflict`) rather than comparing
  message text.
- **`SignatureVerification.OK()`** is true only when `State == valid && Verified`.
  **`RequireValid()`** returns nil for OK results, wraps `ErrSignatureNotPresent` for
  unsigned seeds, and wraps `ErrSignatureVerificationFailed` for signed-but-unverified,
  invalid, malformed, or unsupported results (message includes state/reason).
- **`ParseAndVerifyStructuredSeed`** still returns `err == nil` for an unsigned seed
  with `State == unsigned`. Check `verification.OK()` / `verification.RequireValid()` or
  use strict `ParseVerifiedStructuredSeed`; never treat `err == nil` alone as proof of a
  signature.
- **`SignEd25519WithKeyPair`** returns a signed copy plus the automatically derived Key
  ID from `Ed25519KeyFingerprint(publicKey)` (`ed25519:<base64url(sha256(pub))>`). The
  lower-level `SignEd25519(privateKey, keyID)` still accepts an empty `keyID` for backward
  compatibility, but a non-empty Key ID (or the helper) is recommended.
  `GenerateSignedStructuredSeed` creates a seed, a fresh Ed25519 key pair, and signs with
  the fingerprint Key ID; the returned private key is caller-owned secret material, so
  clear it after use. `GenerateSignedStructuredSeedString` is the one-shot variant that
  returns the serialized seed, encoded public key, and Key ID while clearing its
  temporary private key before returning. `GenerateSignedStructuredSeedWithKey` signs a
  new seed with an existing private key and an explicit Key ID; it rejects an empty
  `keyID` with an error wrapping `ErrEmptySignatureKeyID`.
- **`MatchesOptions` / `ValidateOptions` / `DiffOptions` / `GeneratorForOptions`**
  compare `options` canonically against the seed's embedded configuration (migrated
  legacy semantics handled). `MatchesOptions` returns a boolean; `ValidateOptions` on a
  mismatch returns a `*OptionsConflictError` with `SeedProfile`, `OptionsProfile`, and
  deterministic field-level `Differences` and wraps `ErrStructuredSeedOptionsConflict`
  via `Unwrap`/`errors.Is`; `DiffOptions` returns the same deterministic difference
  strings (empty when matching) without an error. `GeneratorForOptions` validates then
  returns `Generator()` without reparsing the serialized seed. Note that `BasicOptions()`
  is the zero `Options` value and therefore matches only Basic-profile seeds;
  `NewWithOptions(structuredString, Options{})`/`BasicOptions()` auto-accepts the
  embedded config, whereas `MatchesOptions`/`ValidateOptions`/`GeneratorForOptions` treat
  `BasicOptions()` as an explicit mismatch for feature-enabled seeds. Example mismatch
  message: `handyid: explicit options conflict with structured seed configuration: seed
  profile "enhanced", options profile "enhanced", differences: min_length: seed 4, options
  6`.
- **Accessors** are nil-safe. `CryptographicEnabled()` / `ProducerSignatureEnabled()`
  report stored feature flags (e.g. `StructuredSeedConfig.Features.ProducerSignatureEnabled()`
  and `Configuration().ProducerSignatureEnabled()`). Distinguish the Ed25519 seed
  provenance signature (`HasSignature()`, `SignatureKeyID()`, `VerifySignature`) from the
  short producer ID tag feature (`Features.Signature`, `ProducerSignatureEnabled()`).
- **Trust model:** Ed25519 verification proves possession of the private key only
  relative to the trusted public key you supply. If the public key is stored alongside
  the seed in the same database and an attacker can replace both, local verification
  cannot detect substitution; the signature protects accidental corruption and works
  when the trusted public key is provisioned out-of-band (configuration/code/separate
  store). Use a separate trust anchor where substitution matters. See
  [SECURITY.md](../SECURITY.md).

### Verification methods compared

| Method | What it checks | Unsigned seed | Signed seed failure behavior |
| --- | --- | --- | --- |
| `(*StructuredSeed).Verify()` | Serialization, canonical config, and internal SHA-256 digest consistency (and signature-block format); **does not** check Ed25519 signature validity or trust | nil when serialization/hash are internally consistent | nil even with a wrong signer; returns hash/format/parse-type errors for corrupted serialization. Not proof of provenance |
| `(*StructuredSeed).VerifySignature(publicKey)` | Ed25519 signature under the supplied trusted public key | `State == unsigned`, `Signed == false`, `Verified == false`, `err == nil` (also with a nil key); use `OK()`/`RequireValid()` | Nil key on signed seed → `signed_not_verified` + `ErrTrustedPublicKeyRequired`; wrong key → `invalid` + `ErrSignatureVerificationFailed`; valid → `valid` + `Verified == true` + `err == nil` |
| `ParseAndVerifyStructuredSeed(value, publicKey)` | Parse + `VerifySignature` | Returns parsed seed, `State == unsigned`, `err == nil` — **caveat:** check `verification.OK()`/`RequireValid()`, not `err == nil` alone | Same verification errors as `VerifySignature`; returns parsed seed + `SignatureVerification` + error |
| `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)` | Strict parse + Ed25519 verification (+ optional any-of Key ID match over `expectedKeyID`) | Error wrapping `ErrSignatureNotPresent` | Nil key on signed seed → `ErrTrustedPublicKeyRequired`; malformed public key → `ErrInvalidPublicKey`; wrong key or invalid signature → `ErrSignatureVerificationFailed` (message includes state/reason); Key ID mismatch → `ErrSignatureKeyIDMismatch` (message lists got and all expected values); `err == nil` means parsed, verified, and (when supplied) at least one Key ID matched |

`expectedKeyID` is **signed metadata only** and is not cryptographically bound to the
public-key fingerprint. For example, a seed signed with
`SignEd25519(privateKey, "my-metadata-key-id")` passes
`ParseVerifiedStructuredSeed(..., publicKey, "my-metadata-key-id")` even though that Key
ID is not `Ed25519KeyFingerprint(publicKey)`. Trust comes from Ed25519 verification
under the trusted public key, not from the Key ID string; use the fingerprint only as a
lookup aid. `expectedKeyID` is variadic: pass multiple values for key rotation (any-of
match), pass none to skip the Key ID check, or pass `""` explicitly to require an empty
bound Key ID.

Recommended flow with a signed Structured Seed:

```go
master := "000102030405060708090a0b0c0d0e0f"
keySeed := make([]byte, ed25519.SeedSize)
for i := range keySeed {
    keySeed[i] = byte(i)
}
privateKey := ed25519.NewKeyFromSeed(keySeed)
publicKey := privateKey.Public().(ed25519.PublicKey)

seed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions())
signed, keyID, _ := seed.SignEd25519WithKeyPair(privateKey)
fmt.Println(keyID) // ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw (string)

parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(signed.String(), publicKey)
if err != nil {
    panic(err)
}
if err := verification.RequireValid(); err != nil { // rejects unsigned/invalid/unsupported
    panic(err)
}
fmt.Println(verification.OK(), verification.KeyID) // true ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw (bool, string)
fmt.Println(parsed.MatchesOptions(handyid.EnhancedOptions())) // true (bool)

gen, err := parsed.GeneratorForOptions(handyid.EnhancedOptions())
if err != nil {
    panic(err)
}
code, _ := gen.EncodeSlot(1)
slot, _ := gen.DecodeSlot(code)
fmt.Println(code, slot) // JR7f 1 (string, int64)

validator := gen.Validator()
validatedSlot, _ := validator.Validate(code)
fmt.Println(validatedSlot) // 1 (int64)

strict, err := handyid.ParseVerifiedStructuredSeed(signed.String(), publicKey, keyID)
fmt.Println(strict != nil, err) // true <nil> (bool, error)
```

Strict verification failures are explicit (continuing from the example above):

```go
_, err := handyid.ParseVerifiedStructuredSeed(seed.String(), publicKey)
fmt.Println(err) // handyid: structured seed is not signed: state=unsigned (error)

_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), publicKey, "other-key")
fmt.Println(err) // handyid: structured seed signature key ID mismatch: got "ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw" want one of ["other-key"] (error)
fmt.Println(errors.Is(err, handyid.ErrSignatureKeyIDMismatch)) // true (bool)

// Key rotation: any listed expected Key ID matches.
rotated, err := handyid.ParseVerifiedStructuredSeed(signed.String(), publicKey, "old-key", keyID)
fmt.Println(rotated != nil, err) // true <nil> (bool, error)

// No expectedKeyID skips the Key ID check; an explicit "" matches only an empty Key ID.
_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), publicKey)
fmt.Println(err) // <nil> (error)
_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), publicKey, "")
fmt.Println(errors.Is(err, handyid.ErrSignatureKeyIDMismatch)) // true (bool)

_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), nil)
fmt.Println(errors.Is(err, handyid.ErrTrustedPublicKeyRequired)) // true (bool)

_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), ed25519.PublicKey{1, 2})
fmt.Println(err, errors.Is(err, handyid.ErrInvalidPublicKey)) // handyid: invalid ed25519 public key: got 2 bytes, want 32: state=invalid: handyid: invalid ed25519 public key: got 2 bytes, want 32 true (error, bool)

wrongPublicKey := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
_, err = handyid.ParseVerifiedStructuredSeed(signed.String(), wrongPublicKey)
fmt.Println(err) // handyid: structured seed signature verification failed: state=invalid: signature does not match trusted public key and signed content (error)
```

Option matching example (continuing with the same `master` seed):

```go
enhancedSeed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions())
fmt.Println(enhancedSeed.MatchesOptions(handyid.EnhancedOptions()), enhancedSeed.MatchesOptions(handyid.BasicOptions())) // true false (bool, bool)

err := enhancedSeed.ValidateOptions(handyid.BasicOptions())
fmt.Println(err) // handyid: explicit options conflict with structured seed configuration: seed profile "enhanced", options profile "basic", differences: max_length: seed 16, options 12; profile: seed "enhanced", options "basic"; enhanced: seed true, options false; checksum.enabled: seed true, options false; readability.enabled: seed true, options false (error)
fmt.Println(errors.Is(err, handyid.ErrStructuredSeedOptionsConflict)) // true (bool)

var conflict *handyid.OptionsConflictError
if errors.As(err, &conflict) {
    fmt.Println(conflict.SeedProfile, conflict.OptionsProfile) // enhanced basic (string, string)
    fmt.Println(len(conflict.Differences)) // 5 (int)
}
fmt.Println(enhancedSeed.DiffOptions(handyid.Options{Enhanced: true, MinLength: 6})) // [min_length: seed 4, options 6] ([]string)

err = enhancedSeed.ValidateOptions(handyid.Options{Enhanced: true, MinLength: 6})
fmt.Println(err) // handyid: explicit options conflict with structured seed configuration: seed profile "enhanced", options profile "enhanced", differences: min_length: seed 4, options 6 (error)

_, err = enhancedSeed.GeneratorForOptions(handyid.BasicOptions())
fmt.Println(err) // handyid: explicit options conflict with structured seed configuration: seed profile "enhanced", options profile "basic", differences: max_length: seed 16, options 12; profile: seed "enhanced", options "basic"; enhanced: seed true, options false; checksum.enabled: seed true, options false; readability.enabled: seed true, options false (error)
```

Accessor distinction:

```go
producer, _ := handyid.StructureSeed(master, handyid.Options{
    Signature: &handyid.SignatureOptions{Enabled: true},
})
producerConfig := producer.Configuration()
fmt.Println(producerConfig.ProducerSignatureEnabled(), producerConfig.CryptographicEnabled(), producer.HasSignature()) // true false false (bool, bool, bool)
fmt.Println(producerConfig.Features.ProducerSignatureEnabled(), producerConfig.Features.CryptographicEnabled()) // true false (bool, bool)
```

### Sign-once, verify-later cookbook

Sign once, discard/clear the private key, store the public key out-of-band, and verify
later with `ParseVerifiedStructuredSeed` (or `ParseAndVerifyStructuredSeed` +
`RequireValid`). Signing and verification can run in different processes or services.

```go
// --- Signing side (run once in a trusted signing environment) ---
master := "000102030405060708090a0b0c0d0e0f"
keySeed := make([]byte, ed25519.SeedSize)
for i := range keySeed {
    keySeed[i] = byte(i)
}
privateKey := ed25519.NewKeyFromSeed(keySeed)

seed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions())
signedSeed, keyID, _ := seed.SignEd25519WithKeyPair(privateKey)
publicKey := privateKey.Public().(ed25519.PublicKey)
publicKeyText, _ := handyid.EncodeEd25519PublicKey(publicKey)
fmt.Println(publicKeyText) // A6EHv_POEL4dcN0Y50vAmWfk1jCbpQ1fHdyGZBJVMbg (string)
fmt.Println(keyID) // ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw (string)

// Discard or overwrite the private key after signing when no re-signing/rotation is needed.
// Go cannot guarantee all compiler/runtime copies are zeroized; prefer a dedicated signing environment.
for i := range privateKey {
    privateKey[i] = 0
}
privateKey = nil

// Persist signedSeed.String() with your data. Store publicKeyText/keyID out-of-band
// (configuration, code, or a separate trust store), not in the same attacker-writable
// database row/store as the seed.

// --- Verification side (later, in another process/service) ---
trustedPublicKey, _ := handyid.ParseEd25519PublicKey(publicKeyText)
parsed, err := handyid.ParseVerifiedStructuredSeed(signedSeed.String(), trustedPublicKey, keyID)
if err != nil {
    panic(err)
}
gen, _ := parsed.Generator()
code, _ := gen.EncodeSlot(1)
fmt.Println(code) // JR7f (string)

// Equivalent strict flow using ParseAndVerifyStructuredSeed + RequireValid:
// parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(signedSeed.String(), trustedPublicKey)
// if err == nil && verification.RequireValid() == nil && verification.KeyID == keyID { ... }
```

Alternative using a fresh key pair generated in one call (`GenerateSignedStructuredSeed`):

```go
signedSeed, privateKey, publicKey, keyID, err := handyid.GenerateSignedStructuredSeed(handyid.EnhancedOptions())
if err != nil {
    panic(err)
}
publicKeyText, _ := handyid.EncodeEd25519PublicKey(publicKey)
// Clear caller-owned private key material once it is no longer needed.
// `clear(privateKey)` is available in Go 1.21+; a loop works on older versions.
defer func() {
    for i := range privateKey {
        privateKey[i] = 0
    }
}()
// Persist signedSeed.String(); store publicKeyText/keyID out-of-band.
// Later: trustedPublicKey, _ := handyid.ParseEd25519PublicKey(publicKeyText)
// parsed, err := handyid.ParseVerifiedStructuredSeed(signedSeed.String(), trustedPublicKey, keyID)
```

When the private key does not need to leave the call, use the one-shot helper:

```go
structuredSeed, publicKeyText, keyID, err := handyid.GenerateSignedStructuredSeedString(handyid.EnhancedOptions())
if err != nil {
    panic(err)
}
// The temporary private key is cleared before the helper returns.
// Persist structuredSeed; store publicKeyText/keyID out-of-band.
// Later: trustedPublicKey, _ := handyid.ParseEd25519PublicKey(publicKeyText)
// parsed, err := handyid.ParseVerifiedStructuredSeed(structuredSeed, trustedPublicKey, keyID)
```

If the public key is stored alongside the seed in the same database and an attacker can
replace both, local verification cannot detect substitution; keep the public key in
out-of-band configuration/code or a separate store where that threat matters.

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
master := "000102030405060708090a0b0c0d0e0f"
seed, _ := handyid.StructureSeed(master, handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1)       // "PTPHtneHR3j3" (string)
slot, _ := g.DecodeSlot(code)    // 1 (int64)

// A shorter fixed-length Cryptographic ID:
shortOpts := handyid.Options{Cryptographic: true, MinLength: 5, MaxLength: 5}
shortSeed, _ := handyid.StructureSeed(master, shortOpts)
shortGen, _ := shortSeed.Generator()
shortCode, _ := shortGen.EncodeSlot(1)
fmt.Println(shortCode) // "aatTt" (string)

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
func (s *StructuredSeed) SignEd25519WithKeyPair(privateKey ed25519.PrivateKey) (*StructuredSeed, string, error)
func (s *StructuredSeed) RemoveSignature() (*StructuredSeed, error)
func (s *StructuredSeed) VerifySignature(publicKey ed25519.PublicKey) (SignatureVerification, error)
func ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error)
func ParseVerifiedStructuredSeed(value string, publicKey ed25519.PublicKey, expectedKeyID ...string) (*StructuredSeed, error)
func GenerateSignedStructuredSeed(options Options) (*StructuredSeed, ed25519.PrivateKey, ed25519.PublicKey, string, error)
func GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error)
func GenerateSignedStructuredSeedWithKey(options Options, privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error)
```

`SignatureVerification` fields: `State` (`SignatureVerificationState`), `Signed, Verified bool`, `Algorithm, Version, KeyID, Reason string`; methods `OK() bool` (only `State == valid && Verified`) and `RequireValid() error` (unsigned wraps `ErrSignatureNotPresent`; signed but not valid wraps `ErrSignatureVerificationFailed`). Signature block (optional fifth field): `ed25519:v1:<key_id_b64url>:<signature_b64url>`; 64-byte RFC 8032 Ed25519 signature over domain-separated length-prefixed metadata + 4-field core. Verification states: `unsigned`, `signed_not_verified`, `valid`, `invalid` (plus parser errors `unsupported_signature_algorithm`, `unsupported_signature_version`, `malformed_signature_block`). Errors: `ErrSignatureVerificationFailed`, `ErrSignatureNotPresent`, `ErrSignatureKeyIDMismatch`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPrivateKey`, `ErrInvalidPublicKey`, `ErrUnsupportedSignatureAlgorithm`, `ErrUnsupportedSignatureVersion`, `ErrMalformedSignatureBlock`. `ParseAndVerifyStructuredSeed` returns a nil error for an unsigned seed (state `unsigned`); use `OK()`/`RequireValid()` or the strict `ParseVerifiedStructuredSeed`. `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)` performs strict verification: multiple `expectedKeyID` values are any-of matched (key rotation), no values skip the Key ID check, and an explicit `""` matches only an empty bound Key ID. `SignEd25519WithKeyPair` derives the Key ID with `Ed25519KeyFingerprint`; `SignEd25519` keeps accepting an explicit (or empty, for compatibility) Key ID. `GenerateSignedStructuredSeedWithKey` rejects an empty `keyID` with an error wrapping `ErrEmptySignatureKeyID`. `GenerateSignedStructuredSeedString` signs with a fresh key pair for callers that do not need to retain the private key and clears its temporary private key before returning; callers of `GenerateSignedStructuredSeed` should zero the returned private key slice after use. See [FEATURES.md](FEATURES.md) for canonical signing input and trust model, and [SECURITY.md](../SECURITY.md) for trust-anchor storage.

Key ID / fingerprint example (private key derived from seed bytes `0x00..0x1f` for a deterministic example):

```go
keySeed := make([]byte, ed25519.SeedSize)
for i := range keySeed {
    keySeed[i] = byte(i)
}
privateKey := ed25519.NewKeyFromSeed(keySeed)
publicKey := privateKey.Public().(ed25519.PublicKey)

pubText, _ := handyid.EncodeEd25519PublicKey(publicKey)
fmt.Println(pubText) // A6EHv_POEL4dcN0Y50vAmWfk1jCbpQ1fHdyGZBJVMbg (string)
fingerprint, _ := handyid.Ed25519KeyFingerprint(publicKey)
fmt.Println(fingerprint) // ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw (string)

master := "000102030405060708090a0b0c0d0e0f"
seed, _ := handyid.StructureSeed(master, handyid.EnhancedOptions())
signed, keyID, err := seed.SignEd25519WithKeyPair(privateKey)
fmt.Println(keyID, keyID == fingerprint, err) // ed25519:Vkdap1RjR0wChd9dvyvKtz2mUTWIOem3dIGy6rEHcIw true <nil> (string, bool, error)
```

Verification of unsigned and invalid signatures:

```go
unsignedVerification, err := seed.VerifySignature(publicKey)
fmt.Println(unsignedVerification.State, unsignedVerification.OK(), err) // unsigned false <nil> (SignatureVerificationState, bool, error)
fmt.Println(unsignedVerification.RequireValid()) // handyid: structured seed is not signed: state=unsigned (error)
fmt.Println(errors.Is(unsignedVerification.RequireValid(), handyid.ErrSignatureNotPresent)) // true (bool)

parsedUnsigned, unsignedState, err := handyid.ParseAndVerifyStructuredSeed(seed.String(), publicKey)
fmt.Println(parsedUnsigned != nil, unsignedState.State, unsignedState.OK(), err) // true unsigned false <nil> (bool, SignatureVerificationState, bool, error)

wrongPublicKey := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize)).Public().(ed25519.PublicKey)
wrongVerification, _ := signed.VerifySignature(wrongPublicKey)
fmt.Println(wrongVerification.State, wrongVerification.OK(), wrongVerification.RequireValid()) // invalid false handyid: structured seed signature verification failed: state=invalid: signature does not match trusted public key and signed content (SignatureVerificationState, bool, error)
fmt.Println(errors.Is(wrongVerification.RequireValid(), handyid.ErrSignatureVerificationFailed)) // true (bool)
```

`GenerateSignedStructuredSeed(options)` creates a new seed, a fresh Ed25519 key pair,
and signs with the fingerprint Key ID, returning `(seed, privateKey, publicKey, keyID,
err)` (`privateKey` is 64 bytes, `publicKey` 32 bytes; the private key is caller-owned
secret material—clear it after use). `GenerateSignedStructuredSeedString(options)`
returns `(structured, encodedPublicKey, keyID, err)` and clears the temporary private
key before returning. `GenerateSignedStructuredSeedWithKey(options, privateKey, keyID)`
uses an existing key and explicit non-empty Key ID (an empty `keyID` returns an error
wrapping `ErrEmptySignatureKeyID`).

## Stability and conformance vectors

Format v1 is frozen: the default alphabet, Basic mapping, checksum v1 symbol table,
Enhanced profile semantics, and existing golden vectors do not change. Every optional
capability is opt-in and preserves existing outputs, capacity, and canonical Structured
Seed bytes when disabled. Conformance data:

- `testdata/format_v1_vectors.json` — frozen Basic v1 golden vectors shared across
  Go, bindings, and CLI.
- `testdata/format_v1_feature_vectors.json` — frozen Enhanced fixed-seed vectors
  (seeds `42`, `handyid-example-a`, `ai18n`; segment boundaries such as `6840`/`6841`
  and `137161`/`137162`; last Enhanced 4–16 slot `16024522975128986079`), Enhanced
  per-width capacities, and Basic/checksum/Enhanced validation cases with error kinds.
  Within this repository, only the Go tests (`tests/feature_vectors_test.go`) consume
  this file directly and the JS lite validator is tested against the same
  default-alphabet/checksum/Enhanced cases with a verbatim copy of the frozen checksum
  v1 table; other bindings may consume the published JSON or test equivalent cases.
- `testdata/cryptographic_v1_vectors.json` — frozen Cryptographic-mode fixed-seed
  vectors.

Go tests in `tests/vectors_test.go`, `tests/feature_vectors_test.go`, and
`tests/cryptographic_test.go` enforce these files. The JS lite validator's checksum
table is copied verbatim from checksum v1 and must stay in sync with the core and tests
if a future checksum version is defined.

## Error values

`ErrCapacityOverflow`, `ErrChecksumNotEnabled`, `ErrChecksumMismatch`, `ErrInvalidCharacter`, `ErrUnsupportedChecksumBase`, `ErrUnsupportedChecksumVersion`, `ErrUnknownFormatVersion`, `ErrProfileRequired`, `ErrUnknownKeyID`, `ErrInvalidProfile`, `ErrReadabilityViolation`, `ErrInvalidReadability`, `ErrReadabilityCapacity`, `ErrStructuredSeedOptionsConflict`, `ErrInvalidEnhancedProfile`, `ErrInvalidMasterSeed`, `ErrCryptographicSeedRequired`, `ErrCryptographicDomain`, `ErrUnsupportedCryptographicSuite`, `ErrInvalidStructuredSeed`, `ErrUnsupportedSeedVersion`, `ErrUnsupportedEncodingAlgorithm`, `ErrStructuredSeedHashMismatch`, `ErrUnsupportedSeedConfigField`, `ErrPlainSeedRequired`, `ErrSeedWhitespace`, `ErrSequentialSlotOrderUnavailable`, `ErrInvalidIDSignatureKey`, `ErrInvalidIDSignatureLength`, `ErrInvalidIDSignaturePlacement`, `ErrIDSignatureExhausted`, `ErrIDSignatureVerificationFailed`, `ErrSignatureNotEnabled`, `ErrIDSignatureKeyRequired`, `ErrNotStructuredSeed`, plus Ed25519 errors above (`ErrSignatureNotPresent`, `ErrSignatureKeyIDMismatch`, `ErrEmptySignatureKeyID`, `ErrSignatureVerificationFailed`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPrivateKey`, `ErrInvalidPublicKey`, `ErrUnsupportedSignatureAlgorithm`, `ErrUnsupportedSignatureVersion`, `ErrMalformedSignatureBlock`).
