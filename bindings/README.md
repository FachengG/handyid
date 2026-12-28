English | [简体中文](README.zh-CN.md)

# handyID cross-language bindings and artifacts

`handyid` is a human-friendly deterministic identifier system — identifiers designed
for humans, not just machines. The canonical implementation is the zero-dependency Go
package at the repository root. Everything in this directory consumes artifacts produced
from the same Go source, so every language shares one frozen format v1 behavior verified
against [`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json).
Additional Enhanced/feature conformance data is published in
[`testdata/format_v1_feature_vectors.json`](../testdata/format_v1_feature_vectors.json)
(used by the Go feature-vector tests; the JS lite validator mirrors the same frozen
checksum/Enhanced validation rules without WASM).

Language guides: [C](c/README.md), [C++](cpp/README.md), [Python](python/README.md),
[JavaScript/TypeScript](js/README.md), [Java](java/README.md), [C#](csharp/README.md),
[CLI](cli/README.md), [WASI](wasi/README.md). Chinese versions:
[简体中文总览](README.zh-CN.md). Go API guide: [GO-API.md](../docs/GO-API.md);
feature configuration, Structured Seed format, signatures, capacity, and security notes:
[FEATURES.md](../docs/FEATURES.md).

**Design philosophy.** IoT provisioning, farm records, takeaway counters, and outdoor
delivery, inspection, and repair work often still depend on people writing identifiers by
hand. `handyid` exists to reduce the probability of human transcription error in those
moments: codes are short, use a look-alike-free case-sensitive alphabet, scatter
sequential slots (in the default feature set this is visually helpful but not a security
guarantee; enable Cryptographic mode for keyed FF1/AES-256 unpredictability), and map back
to slots deterministically without a database. Invalid-code errors list the allowed
alphabet as a manual-entry check so a misread glyph or wrong case is easier to spot.

All examples use the documented seed `"42"`; `lastSlot = 4311578947360000` is the last
slot for the default Basic 4–12 format:

<table align="center">
  <thead>
    <tr>
      <th align="center">Operation</th>
      <th align="center">Result</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 1)</code></td>
      <td align="center"><code>y4PR</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 2)</code></td>
      <td align="center"><code>Hae3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 3)</code></td>
      <td align="center"><code>hr4t</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42)</code></td>
      <td align="center"><code>JaD3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, lastSlot)</code></td>
      <td align="center"><code>TtaTfDy5eejP</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;)</code></td>
      <td align="center"><code>n7RehD3arPTFt54fyHjJ</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;y4PR&quot;)</code></td>
      <td align="center"><code>1</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>3137</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>46213DCBA87590EF</code></td>
    </tr>
    <tr>
      <td align="center"><code>normalize(&quot; 57DF\n&quot;)</code></td>
      <td align="center"><code>57DF</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;579d&quot;)</code></td>
      <td align="center"><code>invalid_code</code> error listing allowed characters <code>3457DFHJPRTaefhjnrty</code></td>
    </tr>
  </tbody>
</table>

Format v1 defaults (all configurable except the algorithm): `BaseAlphabet =
"3457DFHJPRTaefhjnrty"` (20 characters: digits `3`, `4`, `5`, `7` plus visually
distinct mixed-case letters), `MinLength = 4`, `MaxLength = 12` (defaults; change the
alphabet in every binding, and change length bounds with Go `Options` or CLI
`-min-length`/`-max-length`), `FormatVersion = 1`,
`TotalSlots = 4311578947360000` (`sum(20^4..20^12)`, also exported as the compile-time
constant `BasicTotalSlots`). The default `TotalSlots` is computed once at package
initialization from `BaseAlphabet` and the length bounds by iterating over the length
range (no per-width constant list), tests enforce `BasicTotalSlots == TotalSlots`, and
custom-alphabet capacity is computed from the alphabet by the same loop. For valid-format examples use `57DF` (the
alphabet contains digits `3`, `4`, `5`, `7`; `9` is excluded). Invalid examples are
`57dF` or `579d`.

Custom alphabets replace only the character set; capacity becomes
`sum(base^MinLength..base^MaxLength)` and must fit in `int64` (base 37 maximum; base 38
returns `invalid_alphabet`). An empty or `NULL` alphabet selects `BaseAlphabet`. The seed
and a custom alphabet are a deployed format and must be persisted together. See the root
[README](../README.md) and [DESIGN](../DESIGN.md) for the human-transcription-error
motivation, cross-seed behavior and mitigation, and the three validation layers.

**Invalid-code errors are a human transcription check.** The default alphabet excludes
look-alike glyphs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`,
`V/v`, and the `K/k` pair) and is case-sensitive. Go and the WASM/JS binding report the
reason, offending character/position, allowed alphabet, length range, and `case-sensitive`
note. C-ABI wrappers that receive only a status code include the allowed alphabet in
their `invalid_code` message (or expose it for a hint). For manual entry, this is usability
behavior, not a security control.

## Short ID layouts

The same seed and options produce the same ID in every language. Every row below uses seed
`"42"` and slot `1` with the default alphabet. The canonical demo producer key is base64url
`AAECAwQFBgcICQoLDA0ODw` (hex `000102030405060708090a0b0c0d0e0f`); always pass the
base64url form to the CLI `-producer-key` flag (the CLI tries base64url before hex). Short
producer-signature layouts are provided by the Go API (`SignSlot` / `VerifySignedID`) and
the CLI; the JS wrapper and the C, Python, Java, C#, and C++ bindings expose checksum and
Enhanced, but not the short producer-signature tag.

Seed mapping is namespace-based, not an authenticated binding: a well-formed code minted
under another seed decodes deterministically to a different slot rather than failing, and
format/checksum validation does not establish seed provenance. To reject codes from another
component/seed, verify the optional short producer signature with a distinct producer key
per seed/component (wrong-key or tampered tags fail with
`id_signature_verification_failed`); wrappers without that API can delegate minting and
verification to the Go library or CLI. Checksum is seed-independent, and sharing one key
across seeds still verifies a wrong-seed code and decodes it to another slot, so isolate or
derive keys per component. For structured seed provenance use Ed25519-signed Structured
Seeds with a trusted public key. A 4-character tag (~17.3 bits at base 20) is a lightweight
online check; offline verification needs at least 128 bits of tag entropy (30 characters at
base 20) or Ed25519. See the root [README](../README.md#wrong-seed-codes-and-how-to-reject-them).

<table align="center">
  <thead>
    <tr>
      <th align="center">Layout</th>
      <th align="center">Options (seed <code>&quot;42&quot;</code>, slot <code>1</code>)</th>
      <th align="center">Output</th>
      <th align="center">Length</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Basic</td>
      <td align="center">defaults (4–12)</td>
      <td align="center"><code>y4PR</code></td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">Checksum (default bounds)</td>
      <td align="center"><code>checksum</code> (total length 4–12)</td>
      <td align="center"><code>43Ra</code> (<code>43R</code> + checksum <code>a</code>)</td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">Checksum aligned</td>
      <td align="center"><code>checksum</code>, min 5 / max 13</td>
      <td align="center"><code>y4PRf</code> (<code>y4PR</code> + checksum <code>f</code>)</td>
      <td align="center">5</td>
    </tr>
    <tr>
      <td align="center">Enhanced</td>
      <td align="center"><code>enhanced: true</code> (checksum + no adjacent identical characters, 4–16 total)</td>
      <td align="center"><code>r4JF</code> (3 data + checksum <code>F</code>)</td>
      <td align="center">4</td>
    </tr>
    <tr>
      <td align="center">Producer signature</td>
      <td align="center">producer key, default tag length 4</td>
      <td align="center"><code>y4PRT3TD</code> (<code>y4PR</code> + tag <code>T3TD</code>)</td>
      <td align="center">8</td>
    </tr>
    <tr>
      <td align="center">Checksum + signature</td>
      <td align="center"><code>checksum</code>, min 5 / max 13, <code>after_checksum</code> (default)</td>
      <td align="center"><code>y4PRfT3TD</code> (<code>y4PR</code> + <code>f</code> + <code>T3TD</code>)</td>
      <td align="center">9</td>
    </tr>
    <tr>
      <td align="center">Signature + checksum</td>
      <td align="center"><code>checksum</code>, min 5 / max 13, <code>before_checksum</code></td>
      <td align="center"><code>y4PRT3TDf</code> (<code>y4PR</code> + <code>T3TD</code> + <code>f</code>)</td>
      <td align="center">9</td>
    </tr>
    <tr>
      <td align="center">Enhanced + signature</td>
      <td align="center"><code>enhanced: true</code> + producer key</td>
      <td align="center"><code>r4JFHnh3</code> (<code>r4JF</code> + tag <code>Hnh3</code>)</td>
      <td align="center">8</td>
    </tr>
  </tbody>
</table>

**Why does default-bounds checksum give `43Ra` instead of `y4PRf`?** `min_length` and
`max_length` count the **total** ID length, including the checksum character. With the
default 4–12 bounds, slot 1 uses a 3-character data part (`43R`) plus checksum `a` =
`43Ra`. Setting min 5 / max 13 makes room for a 4-character data part, so the same slot 1
is `y4PR` + checksum `f` = `y4PRf`. Checksum and Enhanced also reduce per-length capacity
(a checksum reserves one character of total length, and disallowing adjacent identical
characters shrinks every length segment), so each length fills faster; use the
feature-aware capacity APIs (for example JS `capacityForOptions` or C
`handyid_capacity_for_options`) instead of the basic `totalSlots()` / `handyid_total_slots()`.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Field transcription errors.** IoT labels, farm equipment, takeaway tickets, clothing
  labels, and outdoor delivery/inspection slips are still written, dictated, and retyped
  by people. Long random IDs and look-alike glyphs (`0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`,
  `9/g`, and case pairs such as `K/k`) cause mistakes before software ever sees the value.
- **No database at the point of entry.** Handheld terminals, embedded devices, and
  offline delivery or farm tools often cannot look up what a code refers to.
- **Inconsistent cross-language behavior.** When each layer reimplements an ID scheme,
  encodings generated by one language fail validation in another.
- **No safe way to customize.** Teams need their own alphabet or length bounds without
  breaking existing stored IDs or recompiling per language.

### Requirements

- A short (4-character default), unambiguous, case-sensitive alphabet that is safe for
  handwriting, printing, and speech.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database and no
  runtime randomness.
- One frozen format shared by Go, Python, JavaScript/TypeScript, Java, C#, C, C++, CLI,
  and WASI, verified against the same golden vectors.
- Configurable seed, alphabet, and length bounds that are persisted with stored IDs.
- Validation errors that expose the allowed alphabet and length range for manual-entry
  checks.

### Recommended practice

- **Pick a stable seed per component** (devices, orders, plots, inspections) and persist
  it with the alphabet and length bounds; never change them for stored IDs.
- **Encode on creation, validate on entry:** print or transmit the short code, and when a
  person types or scans it, trim whitespace and call the validate/decode helpers;
  on failure, show the allowed alphabet returned by the error.
- **Choose the artifact that fits the deployment:** native C library/C++ wrapper for
  embedded or desktop apps, Python wheel for data tools, WASM for browsers/Node, Java/C#
  wrappers for enterprise services, and static CLI binaries for scripts or field devices.
- **Keep all languages on the same seed and configuration** so a code printed by the
  backend can be verified by a handheld CLI, a browser WASM page, or a Python script.

A cross-language practice flow:

```bash
# 1. Backend generates the label code for order slot 42 and prints it.
handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

# 2. A worker copies the code from the label; trim surrounding whitespace and validate.
handyid validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}

# 3. A typo is rejected with the allowed alphabet so the worker can correct it.
handyid validate -seed 42 -code JaD3x
# stdout includes the allowed characters 3457DFHJPRTaefhjnrty and length range 4..12
```

## Optional features

Optional features: checksum, readability, candidate corrections, local profiles, Structured Seeds, two-int64 capacity (128-bit limit), optional Ed25519 Structured Seed signatures, and the optional Cryptographic mode (FF1/AES-256 + Cycle Walking over the exact legal-ID rank domain, requiring a high-entropy Structured Seed). These features are disabled by default; behavior is unchanged unless explicitly enabled. With Cryptographic mode and a sufficient domain, IDs are cryptographically unpredictable and can be used as opaque token-style identifiers when the application implements authorization, expiry/revocation, and key rotation; see [Optional Features](../docs/FEATURES.md) for configuration, Structured Seed format, signature states, capacity, and security notes.

## Go API additions (v1.0.9)

The root `handyid` package adds plain-seed helpers, seed classification, seedless and
normalized validation, structured `CodeError` values, width/capacity helpers, and
stricter Structured Seed verification/signing helpers; the JS lite validator adds the
matching normalized helpers/constants, and CLI `seed inspect` reports the enriched seed
metadata. Full reference and runnable examples:
[GO-API.md](../docs/GO-API.md).

### Seed helpers and classification

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>IsStructuredSeed(value string) bool</code></td>
      <td align="center">Shape predicate only: the second dot-delimited field starts with <code>HIDSEED</code>; <code>HIDSEED1ABC</code> is plain (no dot-structured shape).</td>
    </tr>
    <tr>
      <td align="center"><code>ParseSeed(value string) (ParseResult, error)</code></td>
      <td align="center">Classify and parse a valid seed: returns <code>Kind</code> legacy (plain) or structured with a nil error. Blank or malformed input returns an error (for example <code>handyid: seed is required</code>; a non-structured field count reports <code>handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got 3</code> and matches both <code>ErrNotStructuredSeed</code> and <code>ErrInvalidStructuredSeed</code>); <code>SeedKindInvalid</code> is reported by <code>InspectSeed</code>, not returned by <code>ParseSeed</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateSeed(seed string) error</code></td>
      <td align="center">Validity check including Structured Seed parsing; plain seeds are used verbatim and only need a non-whitespace character.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidatePlainSeed(seed string) error</code></td>
      <td align="center">Plain-only strict check: structured-shaped input wraps <code>ErrPlainSeedRequired</code> with a hint (<code>handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed</code>); blank returns <code>ErrInvalidSeed</code>; leading/trailing whitespace wraps <code>ErrSeedWhitespace</code> with a hint (<code>handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended</code>); interior spaces and <code>HIDSEED1ABC</code> are allowed; the seed is used verbatim. <code>errors.Is</code> keeps matching the original sentinels; <code>NewPlainChecked</code> propagates these hints unchanged.</td>
    </tr>
    <tr>
      <td align="center"><code>ParseStructuredSeed(value string) (*StructuredSeed, error)</code></td>
      <td align="center">Parses Structured Seeds only. Non-structured input returns <code>handyid: input is not a structured seed: expected 4 or 5 dot-delimited fields, got N</code> (for example <code>got 1</code> for <code>"42"</code>) and matches both <code>ErrNotStructuredSeed</code> and <code>ErrInvalidStructuredSeed</code> via <code>errors.Is</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>InspectSeed</code> error behavior</td>
      <td align="center">Blank input reports <code>Kind == SeedKindInvalid</code> and <code>Valid == false</code> with an error; a malformed Structured Seed reports structured metadata with <code>Valid == false</code> and the parse error.</td>
    </tr>
    <tr>
      <td align="center"><code>NewPlainChecked(seed string) (*Generator, error)</code></td>
      <td align="center">Validates with <code>ValidatePlainSeed</code> and builds the Basic default generator; rejects structured-shaped seeds.</td>
    </tr>
    <tr>
      <td align="center"><code>NormalizeSeed(seed string) string</code></td>
      <td align="center"><code>TrimSpace</code> only: no validation and no case folding.</td>
    </tr>
    <tr>
      <td align="center"><code>GeneratePlainSeed() (string, error)</code></td>
      <td align="center">16 <code>crypto/rand</code> bytes → 32 lowercase hex characters; non-deterministic; not a secret (Basic namespace/permutation randomization only; Cryptographic mode still requires a Structured Seed).</td>
    </tr>
    <tr>
      <td align="center"><code>InspectSeed(value string) (SeedInfo, error)</code></td>
      <td align="center">Diagnostic metadata: <code>Kind</code>, <code>Valid</code>, <code>PlainReady</code>, <code>Profile</code>, <code>Alphabet</code>, <code>MinLength</code>, <code>MaxLength</code>, <code>Structured</code>, <code>HasEd25519Signature</code>, <code>SignatureKeyID</code>, <code>Cryptographic</code>, <code>ProducerSignature</code>, <code>NeedsTrim</code>, <code>Checksum</code>, <code>Readability</code>, <code>Enhanced</code>, <code>TotalSlots</code>, <code>TotalSlotsText</code>, and <code>TotalSlotsOverflowsInt64</code>. <code>Valid</code> means a classifiable valid legacy/structured entry: a padded plain seed is still <code>Valid</code> with <code>NeedsTrim</code> set, so use <code>PlainReady</code> (true exactly when <code>Kind == SeedKindLegacy</code>, <code>Valid</code>, and <code>!NeedsTrim</code>) for strict <code>NewPlainChecked</code> readiness. <code>TotalSlots</code> is <code>0</code> when capacity overflows <code>int64</code>; use <code>TotalSlotsText</code>/<code>TotalSlotsOverflowsInt64</code>. <code>HasEd25519Signature</code> only reports that a structurally valid signature block is present: <code>InspectSeed</code> does not verify Ed25519 signatures, so a tampered signature block can still report <code>Valid == true</code> and <code>HasEd25519Signature == true</code>; use <code>ParseVerifiedStructuredSeed</code> or <code>VerifySignature(...).RequireValid()</code> for provenance.</td>
    </tr>
  </tbody>
</table>

Constants and errors: compile-time constants `BasicMinLength` (4), `BasicMaxLength` (12),
`BasicTotalSlots` (`int64` = 4311578947360000), `EnhancedMinLength` (4),
`EnhancedMaxLength` (16), `SeedKindInvalid` ("invalid"); sentinels `ErrPlainSeedRequired`,
`ErrSeedWhitespace`, `ErrEmptySignatureKeyID`, and `ErrNotStructuredSeed`.

```go
g, err := handyid.NewPlainChecked("42")
// err == nil; slot 1 → "y4PR" (string), decoding "y4PR" → 1 (int64)
code, _ := g.EncodeSlot(1) // "y4PR" (string)
plain, _ := handyid.GeneratePlainSeed() // 32 lowercase hex chars (string); random each call, not a secret
err = handyid.ValidatePlainSeed("abc.HIDSEED1.x")
// handyid: plain (non-structured) seed required: input has a Structured Seed shape; validate it with InspectSeed or ParseStructuredSeed
// errors.Is(err, handyid.ErrPlainSeedRequired) == true (bool)
err = handyid.ValidatePlainSeed(" 42 ")
// handyid: seed must not have leading or trailing whitespace: use NormalizeSeed(seed) if trimming is intended
// errors.Is(err, handyid.ErrSeedWhitespace) == true (bool)
err = handyid.ValidatePlainSeed("HIDSEED1ABC") // nil: plain seed, no dot-structured shape

info, err := handyid.InspectSeed(" 42 ")
// err == nil; info.Kind == handyid.SeedKindLegacy ("legacy") (SeedKind)
// info.Valid == true (bool); info.PlainReady == false (bool); info.NeedsTrim == true (bool)
// info.Profile == "basic", info.Alphabet == "3457DFHJPRTaefhjnrty" (string)
// info.MinLength == 4, info.MaxLength == 12 (int)
// info.TotalSlots == 4311578947360000 (int64); info.TotalSlotsText == "4311578947360000" (string)
// info.TotalSlotsOverflowsInt64 == false (bool); info.Checksum/Readability/Enhanced == false (bool)

ready, err := handyid.InspectSeed("42")
// err == nil; ready.Valid == true (bool); ready.PlainReady == true (bool); ready.NeedsTrim == false (bool)
```

Plain seeds are accepted verbatim, so `" 42 "` and `"42"` produce different codes. For
migration, `NewWithOptions` still accepts a padded plain seed verbatim, while
`NewPlainChecked` (via `ValidatePlainSeed`) rejects it with an error matching
`ErrSeedWhitespace` and the trimming hint above; call `NormalizeSeed` first when trimming
is intended. Use `errors.Is` against the sentinels rather than matching error text.
`BasicOptions()` is the zero `Options` and matches only Basic-profile seeds (unlike
`NewWithOptions`'s zero-options auto path). The CLI `handyid seed inspect` command exposes
the same enriched fields as JSON: `needs_trim`, `plain_ready`, `profile`, `min_length`,
`max_length`, `checksum`, `readability`, `enhanced`, `total_slots`,
`total_slots_text`, and `total_slots_overflows_int64`, plus the existing Structured Seed
metadata; `valid`/`signature_present` do not verify an Ed25519 signature (use `seed
verify -public-key` or `ParseVerifiedStructuredSeed`). See the
[CLI guide](cli/README.md) for verified outputs.

### Seedless validation and `CodeError`

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>ValidateEnhancedCode(code string) (FormatValidation, error)</code></td>
      <td align="center"><code>ValidateCode(code, EnhancedOptions())</code>; validates format/features without a seed. Does not trim whitespace; pass raw input to <code>ValidateEnhancedCodeNormalized</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidEnhancedCode(code string) bool</code></td>
      <td align="center">Boolean form of <code>ValidateEnhancedCode</code>; does not trim whitespace.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateEnhancedCodeNormalized(code string) (FormatValidation, error)</code> / <code>ValidEnhancedCodeNormalized(code string) bool</code></td>
      <td align="center">Trim surrounding whitespace via <code>Normalize</code> (case preserved), then validate for the fixed Enhanced profile.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateCodeNormalized(code string, options Options) (FormatValidation, error)</code> / <code>ValidCodeNormalized(code string, options Options) bool</code></td>
      <td align="center">Trim surrounding whitespace via <code>Normalize</code> (case preserved), then call <code>ValidateCode</code>. Use these for raw user input; <code>ValidateCode</code>/<code>ValidCode</code> do not trim.</td>
    </tr>
    <tr>
      <td align="center"><code>ValidateCode</code> / <code>ValidCode</code> (package)</td>
      <td align="center">Seedless format/feature validation. <code>handyid.ValidCode</code> checks only the Basic default format (4–12, default alphabet); use <code>ValidateCode</code> with options or <code>ValidEnhancedCode</code> for feature formats.</td>
    </tr>
  </tbody>
</table>

Validation checks run in a fixed order and stop at the first failure: length, character,
checksum (when enabled), readability (when enabled). Basic format v1 is length then
character. `CodeError` preserves the legacy `Error()` text and `errors.Is` sentinel
behavior while exposing structured fields: `Kind` (`CodeErrorKindLength` = "length",
`CodeErrorKindCharacter` = "character", `CodeErrorKindChecksum` = "checksum",
`CodeErrorKindReadability` = "readability", `CodeErrorKindExhausted` = "exhausted"),
`Position` (1-based byte position for character and readability errors, 0 otherwise),
`Character` (offending byte for character and readability errors, 0 otherwise),
`CharacterRune` (decoded UTF-8 rune at `Position` when valid; ASCII equals `Character`,
and for example `"éabc"` reports `Position` 1, `Character` `0xC3`, `CharacterRune` `'é'`;
0 when unavailable/invalid), `AllowedAlphabet`, `MinLength`, `MaxLength`, and
`ChecksumVersion`. `Unwrap()` and `Is()` preserve `ErrInvalidCode` plus the specific kind
sentinel (`ErrInvalidLength`, `ErrInvalidCharacter`, `ErrChecksumMismatch`,
`ErrReadabilityViolation`, or `ErrExhausted`). Encode paths (`EncodeSlot`,
`EncodeSlotBig`, `SignSlot` out-of-range, `Encode`/`EncodeWithOptions` exhausted) also
return `*CodeError` with `Kind == CodeErrorKindExhausted` and the unchanged text
`handyid: identifier slot space exhausted`; those encode-path errors match `ErrExhausted`
but deliberately do not match `ErrInvalidCode`. Decode-path exhausted errors retain both
matches.

```go
validation, err := handyid.ValidateEnhancedCode("r4JF")
// err == nil; validation.Valid == true (bool), validation.Data == "r4J" (string),
// validation.Checksum == "F" (string), validation.ChecksumVersion == 1 (int)
ok := handyid.ValidEnhancedCode("3337") // false (bool)
_, err = handyid.ValidateEnhancedCode("3337")
// handyid: readability constraint violated: character '3' repeats more than 1 times consecutively

var codeErr *handyid.CodeError
if errors.As(err, &codeErr) {
    // codeErr.Kind == handyid.CodeErrorKindReadability ("readability") (string)
    // codeErr.Position == 2 (int); codeErr.Character == '3' (byte); codeErr.CharacterRune == '3' (rune)
    // codeErr.MinLength == 4, codeErr.MaxLength == 16 (int)
}
_, err = handyid.ValidateCode("éabc", handyid.BasicOptions())
if errors.As(err, &codeErr) {
    // handyid: invalid character: character 'Ã' at position 1 is not in the allowed alphabet 3457DFHJPRTaefhjnrty (error)
    // codeErr.Kind == handyid.CodeErrorKindCharacter ("character") (string)
    // codeErr.Position == 1 (int); codeErr.Character == 0xC3 (byte); codeErr.CharacterRune == 'é' (rune)
}
_, err = handyid.New("42").DecodeSlot("579d")
if errors.As(err, &codeErr) {
    // codeErr.Kind == handyid.CodeErrorKindCharacter ("character") (string)
    // codeErr.Position == 3 (int); codeErr.Character == '9' (byte); codeErr.CharacterRune == '9' (rune)
    // codeErr.AllowedAlphabet == "3457DFHJPRTaefhjnrty" (string)
    // codeErr.MinLength == 4, codeErr.MaxLength == 12 (int)
}
// errors.Is(err, handyid.ErrInvalidCode) == true; errors.Is(err, handyid.ErrInvalidCharacter) == true
_, err = handyid.New("42").EncodeSlot(0)
// err.Error() == "handyid: identifier slot space exhausted" (string)
// errors.As(err, &codeErr) == true (bool); codeErr.Kind == handyid.CodeErrorKindExhausted ("exhausted") (string)
// errors.Is(err, handyid.ErrExhausted) == true (bool); errors.Is(err, handyid.ErrInvalidCode) == false (bool)
```

### Width, `Format`, and capacity helpers

`Format.TotalSlots` (and `Generator.TotalSlots`) stays `0` when capacity exceeds `int64`
for backward compatibility; use `TotalSlotsOverflowsInt64()`, `TotalSlotsBig()`, and the
exact decimal `TotalSlotsText` (Enhanced 4–16: `"16024522975128986079"`). Basic formats
always fit exactly in `TotalSlots`, and `BasicTotalSlots` is an `int64` compile-time
constant (`4311578947360000`). `Generator` adds `TotalSlotsOverflowsInt64()`,
`MaxInt64Slot()` (the smaller of capacity and `math.MaxInt64`; Enhanced returns
`9223372036854775807`), and `SlotFitsInt64(slot *big.Int) bool` (positive, within
capacity, and representable as `int64`).

`WidthSegment` has `Width int`, `Capacity *big.Int`, `FirstSlot *big.Int`, and
`LastSlot *big.Int` (1-based inclusive cumulative boundaries), plus nil-safe `int64`
accessors `CapacityInt64() (int64, bool)`, `FirstSlotInt64() (int64, bool)`, and
`LastSlotInt64() (int64, bool)` that return `(0, false)` for a nil receiver,
nil/overflowing value, or Cryptographic-mode `nil` slot boundaries. `WidthSegments(options)`
and `CapacityAtWidth(options, width)` are package functions; `Generator` exposes
`WidthSegments()`, `CapacityAtWidth(width)`, `FirstSlotForWidth(width)`,
`SlotWidth(slot)`, `SlotWidthBig(slot *big.Int) (int, error)` (for slots above
`math.MaxInt64`; `SlotWidth` delegates to it), and
`WidthRange(width) (firstSlot, lastSlot int64, ok bool)` (inclusive 1-based cumulative
range; `ok` is false for a nil generator, out-of-range width, Cryptographic mode, or
`int64` overflow). `CapacityAtWidthInt64(options, width) (int64, error)` is the
`int64`-checked package helper and returns an error wrapping `ErrCapacityOverflow` when
the width capacity exceeds `int64`. `Width` is the configured **total** ID length: it
includes the checksum when enabled and excludes the producer signature tag (which adds
fixed characters after the core). Cryptographic mode reports exact `Capacity` but `nil`
`FirstSlot`/`LastSlot`, and `FirstSlotForWidth`/`SlotWidth`/`SlotWidthBig` return
`ErrSequentialSlotOrderUnavailable`. A width outside the configured bounds returns an
error wrapping `ErrInvalidLength`. `WidthSegments()` recomputes fresh `big.Int` values on
each call; cache the returned segments on hot paths.

`EnhancedOptions()` returns a profile marker that sets `Enhanced = true` and leaves
`Checksum` and `Readability` `nil`; do not mutate its subfields in place. Construct an
explicit `Options` value when you need custom feature settings.

<table align="center">
  <thead>
    <tr>
      <th align="center">Configuration / width</th>
      <th align="center">Capacity</th>
      <th align="center">Slot range</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Enhanced width 4</td>
      <td align="center"><code>6840</code></td>
      <td align="center"><code>1..6840</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced width 5</td>
      <td align="center"><code>130321</code></td>
      <td align="center"><code>6841..137161</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced width 6</td>
      <td align="center"><code>2476440</code></td>
      <td align="center"><code>137162..2613601</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–12 sum</td>
      <td align="center"><code>122961936936618</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–16 sum</td>
      <td align="center"><code>16024522975128986079</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Basic width 4 / width 5</td>
      <td align="center"><code>160000</code> / <code>3200000</code></td>
      <td align="center">—</td>
    </tr>
    <tr>
      <td align="center">Checksum width 4</td>
      <td align="center"><code>8000</code></td>
      <td align="center">—</td>
    </tr>
  </tbody>
</table>

```go
g, err := handyid.NewWithOptions("42", handyid.EnhancedOptions())
// err == nil
first, _ := g.FirstSlotForWidth(5) // 6841 (*big.Int)
width, _ := g.SlotWidth(6840)      // 4 (int)
width, _ = g.SlotWidth(6841)       // 5 (int)
lo, hi, ok := g.WidthRange(5)      // 6841 (int64), 137161 (int64), true (bool)
width, _ = g.SlotWidthBig(big.NewInt(6840)) // 4 (int)
cap5, _ := handyid.CapacityAtWidthInt64(handyid.EnhancedOptions(), 5) // 130321 (int64)
segments := g.WidthSegments()
segCap, segCapOK := segments[0].CapacityInt64()     // 6840 (int64), true (bool)
segFirst, segFirstOK := segments[0].FirstSlotInt64() // 1 (int64), true (bool)
segLast, segLastOK := segments[0].LastSlotInt64()   // 6840 (int64), true (bool)
format := g.Format()
// format.TotalSlots == 0 (int64, backward-compatible placeholder)
// format.TotalSlotsText == "16024522975128986079" (string)
// format.TotalSlotsOverflowsInt64() == true (bool)
total, _ := format.TotalSlotsBig() // 16024522975128986079 (*big.Int)
```

### Structured Seed verification and signing helpers

<table align="center">
  <thead>
    <tr>
      <th align="center">API</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>SignatureVerification.OK() bool</code></td>
      <td align="center">True only when <code>State == "valid"</code> <strong>and</strong> <code>Verified == true</code> (the seed is verified under the supplied trusted public key).</td>
    </tr>
    <tr>
      <td align="center"><code>SignatureVerification.RequireValid() error</code></td>
      <td align="center">Unsigned → wraps <code>ErrSignatureNotPresent</code>; signed but unverified/invalid → wraps <code>ErrSignatureVerificationFailed</code>; state/reason is in the message.</td>
    </tr>
    <tr>
      <td align="center"><code>ParseVerifiedStructuredSeed(value string, publicKey ed25519.PublicKey, expectedKeyID ...string) (*StructuredSeed, error)</code></td>
      <td align="center">Strict parse + verify: requires a valid signature; unsigned returns <code>ErrSignatureNotPresent</code>; multiple <code>expectedKeyID</code> arguments are matched any-of (supporting key rotation); omitting them disables the Key ID check, while passing an explicit <code>""</code> matches only an empty signed Key ID. Mismatch wraps <code>ErrSignatureKeyIDMismatch</code> with <code>handyid: structured seed signature key ID mismatch: got "&lt;got&gt;" want one of ["a", "b"]</code>. A nil public key returns <code>ErrTrustedPublicKeyRequired</code>; a malformed public key returns <code>ErrInvalidPublicKey</code>; wrong keys/invalid signatures preserve <code>ErrSignatureVerificationFailed</code> and include state/reason via <code>RequireValid</code>. A non-structured input wraps both <code>ErrNotStructuredSeed</code> and <code>ErrInvalidStructuredSeed</code>. <code>err == nil</code> means verified (and any expected key ID matched).</td>
    </tr>
    <tr>
      <td align="center"><code>ParseAndVerifyStructuredSeed(value string, publicKey ed25519.PublicKey) (*StructuredSeed, SignatureVerification, error)</code></td>
      <td align="center">Returns err == nil for unsigned seeds with <code>State == "unsigned"</code>. Prefer checking <code>verification.OK()</code>/<code>RequireValid()</code> or use the strict helper.</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).SignEd25519WithKeyPair(privateKey ed25519.PrivateKey) (*StructuredSeed, string, error)</code></td>
      <td align="center">Signs and auto-derives the key ID from <code>Ed25519KeyFingerprint(publicKey)</code> (format <code>ed25519:&lt;base64url(sha256(pub))&gt;</code>). Existing <code>SignEd25519(privateKey, keyID)</code> is unchanged and still accepts an empty key ID for compatibility; a non-empty key ID or this helper is recommended.</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeed(options Options) (*StructuredSeed, ed25519.PrivateKey, ed25519.PublicKey, string, error)</code></td>
      <td align="center">Generates a Structured Seed, key pair, auto-key-ID signature, and returns the private/public keys and key ID. The returned private key is caller-owned secret material: zero it (<code>clear(private)</code> or an explicit byte loop) once it is no longer needed. The key ID is the public-key fingerprint and is usable as <code>expectedKeyID</code> with <code>ParseVerifiedStructuredSeed</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeedString(options Options) (structured, encodedPublicKey, keyID string, err error)</code></td>
      <td align="center">One-shot issue helper for store-public/discard-private flows: generates the seed and key pair, signs with the fingerprint key ID, encodes the public key, and zeroes the temporary private key before returning.</td>
    </tr>
    <tr>
      <td align="center"><code>GenerateSignedStructuredSeedWithKey(options Options, privateKey ed25519.PrivateKey, keyID string) (*StructuredSeed, error)</code></td>
      <td align="center">Signs a new Structured Seed with an existing private key and non-empty key ID; an empty key ID returns an error wrapping <code>ErrEmptySignatureKeyID</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).MatchesOptions(options Options) bool</code> / <code>ValidateOptions(options Options) error</code> / <code>(*StructuredSeed).DiffOptions(options Options) []string</code></td>
      <td align="center">Canonical configuration comparison (including migrated legacy semantics). A <code>ValidateOptions</code> mismatch returns <code>*OptionsConflictError</code> with <code>SeedProfile</code>, <code>OptionsProfile</code>, and field-level <code>Differences</code> (<code>DiffOptions</code> returns the same difference strings) and wraps <code>ErrStructuredSeedOptionsConflict</code>. <code>BasicOptions()</code> matches only Basic-profile seeds.</td>
    </tr>
    <tr>
      <td align="center"><code>(*StructuredSeed).GeneratorForOptions(options Options) (*Generator, error)</code></td>
      <td align="center">Validates options against the seed configuration, then calls <code>Generator()</code> (which re-runs <code>Verify()</code> on the stored payload) without reparsing the serialized string. Prefer <code>parsed.Generator()</code> or this over <code>NewWithOptions(parsed.String(), Options{})</code>; callers that already parsed with <code>ParseVerifiedStructuredSeed</code> or verified digest/signature can call <code>Generator()</code> directly. This helper does not verify the optional Ed25519 signature; use <code>ParseVerifiedStructuredSeed</code> or <code>VerifySignature</code> for provenance.</td>
    </tr>
    <tr>
      <td align="center"><code>StructuredSeedFeatures.CryptographicEnabled() bool</code> / <code>ProducerSignatureEnabled() bool</code> (and on <code>StructuredSeedConfig</code>)</td>
      <td align="center">Nil-safe accessors. Ed25519 seed provenance signature (<code>HasSignature</code>, <code>SignatureKeyID</code>, <code>VerifySignature</code>) is distinct from the producer ID tag (<code>Features.Signature</code> / <code>ProducerSignatureEnabled</code>).</td>
    </tr>
  </tbody>
</table>

Recommended flow:

```go
parsed, verification, err := handyid.ParseAndVerifyStructuredSeed(seedText, trustedPublicKey)
// err == nil for an unsigned seed too; verification.State == "unsigned".
if err == nil && verification.RequireValid() == nil {
    g, err := parsed.GeneratorForOptions(handyid.EnhancedOptions())
    if err == nil {
        validator := g.Validator() // *handyid.Validator for this Structured Seed
        _ = validator
    }
}
```

Or strict verification: `parsed, err := handyid.ParseVerifiedStructuredSeed(seedText,
trustedPublicKey, expectedKeyID)`; pass multiple key IDs (`expectedKeyID, previousKeyID`)
to accept any of them during key rotation. To issue a signed seed without handling the
private key, use:

```go
structured, encodedPublicKey, keyID, err := handyid.GenerateSignedStructuredSeedString(handyid.EnhancedOptions())
// err == nil; store structured + encodedPublicKey + keyID (temporary private key cleared internally)
// Later, load trustedPublicKey from your out-of-band trust anchor (for example via
// handyid.ParseEd25519PublicKey(encodedPublicKey) for the stored public key).
trustedPublicKey, err := handyid.ParseEd25519PublicKey(encodedPublicKey)
parsed, err := handyid.ParseVerifiedStructuredSeed(structured, trustedPublicKey, keyID)
// err == nil means the signature verified under trustedPublicKey and the bound key ID matched
```

Option checking example:

```go
masterSeed := "000102030405060708090a0b0c0d0e0f"
parsed, _ := handyid.StructureSeed(masterSeed, handyid.EnhancedOptions())
matchesEnhanced := parsed.MatchesOptions(handyid.EnhancedOptions()) // true (bool)
matchesBasic := parsed.MatchesOptions(handyid.BasicOptions())       // false (bool)
enhancedMin6 := handyid.EnhancedOptions()
enhancedMin6.MinLength = 6
diff := parsed.DiffOptions(enhancedMin6) // []string{"min_length: seed 4, options 6"} ([]string)
err := parsed.ValidateOptions(enhancedMin6)
var conflict *handyid.OptionsConflictError
// errors.As(err, &conflict) == true (bool); conflict.SeedProfile == "enhanced" (string)
// conflict.OptionsProfile == "enhanced" (string); conflict.Differences == diff ([]string)
// err.Error() == `handyid: explicit options conflict with structured seed configuration: seed profile "enhanced", options profile "enhanced", differences: min_length: seed 4, options 6` (string)
// errors.Is(err, handyid.ErrStructuredSeedOptionsConflict) == true (bool)
```

**Trust anchor note (threat model).** If the public key is stored alongside the seed in
the same database and an attacker can replace both, local verification cannot detect the
substitution. The signature protects against accidental corruption and works when the
trusted public key is provisioned out-of-band (configuration, code, or a separate store);
use a separate trust anchor where substitution matters. See [SECURITY.md](../SECURITY.md).

## Artifact matrix

Run `./scripts/build-dist.sh` (or `make dist`) to generate `dist/`. `dist/` is
gitignored and locally built artifacts are **not** committed; GitHub Actions builds and
uploads platform artifacts. The current CI and release workflows run:

- **CI `lint` job** on `ubuntu-24.04`: golangci-lint;
- **CI `test` job** on `ubuntu-24.04`: Go vet and race tests, distribution build (CLI
  binaries for all targets, JS/WASM and WASI modules, host C shared library, Java jar when
  JDK 22+ is available), cross-built Linux arm64 C shared library via
  `gcc-aarch64-linux-gnu`, cross-language binding tests, and a short fuzz pass;
- **CI `go-compat` job** on `ubuntu-22.04`: `go vet` and `go test` on Go 1.18 through
  1.27.x and the latest stable release;
- **Release `verify` job** on `ubuntu-24.04`: golangci-lint, Go vet/race tests, short fuzz
  pass, distribution build and Linux arm64 C shared library, cross-language binding tests,
  npm package, and Linux Python wheels;
- **Release `macos` job** on `macos-latest`: C shared library (including an Intel
  `darwin-amd64` slice when `clang -arch x86_64` is available), CLI binaries, WASM, and
  macOS Python wheels;
- **Release `windows-shared` job**: Windows C shared library (`handyid.dll`) built with
  MSYS2 MinGW-w64 and the Windows Python wheel.

Native CLI binaries are cross-compiled for darwin, linux, and windows on both amd64
(Intel) and arm64 (Apple Silicon and ARM servers). The release `package` job assembles
the per-language zips; the release job creates the GitHub Release and publishes the Go
module.

<table align="center">
  <thead>
    <tr>
      <th align="center">Artifact</th>
      <th align="center">Path / source</th>
      <th align="center">Languages / runtimes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go library source</td>
      <td align="center">module root</td>
      <td align="center">Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI)</td>
    </tr>
    <tr>
      <td align="center">C ABI shared library</td>
      <td align="center">CI artifact <code>dist/c/&lt;os&gt;-&lt;arch&gt;/libhandyid.{dylib,so}</code> / <code>handyid.dll</code>; header <code>bindings/c/handyid.h</code> (published as <code>dist/c/handyid.h</code>)</td>
      <td align="center">C, C++, Rust, Ruby FFI, LuaJIT, Python <code>ctypes</code>, other FFI consumers</td>
    </tr>
    <tr>
      <td align="center">C++ header-only wrapper</td>
      <td align="center"><code>bindings/cpp/handyid.hpp</code></td>
      <td align="center">C++17</td>
    </tr>
    <tr>
      <td align="center">Python binding / wheel</td>
      <td align="center"><code>bindings/python/handyid.py</code> + <code>bindings/python/test_handyid.py</code>; release wheels bundle the native library via <code>scripts/build-python-wheel.sh</code></td>
      <td align="center">Python 3.8+ (standard library <code>ctypes</code> only)</td>
    </tr>
    <tr>
      <td align="center">JavaScript/TypeScript WASM bridge</td>
      <td align="center"><code>dist/wasm/handyid-js.wasm</code> + <code>dist/wasm/wasm_exec.js</code> + <code>bindings/js/handyid.mjs</code> + <code>bindings/js/handyid.d.ts</code></td>
      <td align="center">Node.js 18+ ESM and browsers</td>
    </tr>
    <tr>
      <td align="center">TypeScript / npm package</td>
      <td align="center"><code>bindings/js/package.json</code> + <code>handyid.mjs</code> + <code>handyid.d.ts</code> + <code>handyid-validate.mjs</code> + <code>handyid-validate.d.ts</code> + <code>README.md</code> + <code>README.zh-CN.md</code>; <code>scripts/package-js.sh</code> stages the release tarball with bundled <code>handyid-js.wasm</code> + <code>wasm_exec.js</code></td>
      <td align="center">Node.js 18+ and TypeScript consumers</td>
    </tr>
    <tr>
      <td align="center">WASI WebAssembly CLI</td>
      <td align="center"><code>dist/wasm/handyid-wasi.wasm</code></td>
      <td align="center">WASI preview 1 runtimes (wasmtime, wazero, WasmEdge, Node <code>node:wasi</code>)</td>
    </tr>
    <tr>
      <td align="center">Native CLI binaries</td>
      <td align="center"><code>dist/cli/handyid-darwin-{arm64,amd64}</code>, <code>handyid-linux-{amd64,arm64}</code>, <code>handyid-windows-{amd64,arm64}.exe</code></td>
      <td align="center">Any language via subprocess + JSON; supports <code>-alphabet</code>, <code>-min-length</code>, <code>-max-length</code></td>
    </tr>
    <tr>
      <td align="center">Java binding</td>
      <td align="center"><code>bindings/java/src/handyid/HandyID.java</code> + CI-built <code>dist/java/handyid.jar</code></td>
      <td align="center">JDK 22+ (<code>java.lang.foreign</code>)</td>
    </tr>
    <tr>
      <td align="center">C# binding</td>
      <td align="center"><code>bindings/csharp/src/HandyID.cs</code> (+ <code>HandyId.csproj</code>)</td>
      <td align="center">.NET 6+ (P/Invoke; tests via .NET 8 SDK)</td>
    </tr>
  </tbody>
</table>

Each build writes `dist/SHA256SUMS` and `dist/BUILD-INFO.txt`.

## Version support policy

Each `handyid` release supports the major language/runtime versions listed in the
artifact matrix: Go 1.18–1.27+ (every minor tested), Python 3.8+, Node.js 18+, .NET 6+,
C++17, and JDK 22+ for the Java binding. Older runtime versions are not tested or
guaranteed; if you need them, build from source or adapt the binding yourself. Binary
compatibility across older operating systems is also not guaranteed; each platform zip is
built on the corresponding current GitHub Actions runner.

## Building from source

> Local builds are for development and testing only. `dist/` is gitignored and is not
> shipped; consumers should take artifacts from GitHub Actions (or build from source in
> their own environment).

Requirements:

- Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI) to build and test the library; Go 1.21+ is required for the full `scripts/build-dist.sh` (WASI `wasip1/wasm`). Using the latest stable Go is recommended;
- a C compiler for the host platform (`clang` on macOS, `gcc` on Linux, MinGW-w64 GCC on
  Windows) for the C shared library;
- optional tools: `clang` (macOS x86_64/Intel slice from Apple Silicon), `javac`/`jar`
  (JDK 22+ for `dist/java/handyid.jar`), Node.js, Python 3, a C++17 compiler, and the
  .NET 8 SDK for binding tests.

```bash
./scripts/build-dist.sh
# or:
make dist
```

Environment overrides:

<table align="center">
  <thead>
    <tr>
      <th align="center">Variable</th>
      <th align="center">Default</th>
      <th align="center">Meaning</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>GO</code></td>
      <td align="center"><code>go</code></td>
      <td align="center">Go toolchain command</td>
    </tr>
    <tr>
      <td align="center"><code>VERSION</code></td>
      <td align="center"><code>git describe --tags --always --dirty</code> or <code>dev</code></td>
      <td align="center">CLI/JAR build version string</td>
    </tr>
    <tr>
      <td align="center"><code>CLI_TARGETS</code></td>
      <td align="center"><code>darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64</code></td>
      <td align="center">Space-separated <code>GOOS/GOARCH</code> targets</td>
    </tr>
  </tbody>
</table>

The script:

1. Cross-compiles static CLI binaries (`CGO_ENABLED=0`) for all `CLI_TARGETS`;
2. builds `dist/wasm/handyid-js.wasm` (`GOOS=js GOARCH=wasm`) and copies Go's
   `wasm_exec.js` from `$GOROOT/lib/wasm/`;
3. builds `dist/wasm/handyid-wasi.wasm` (`GOOS=wasip1 GOARCH=wasm`);
4. builds the host C shared library (`CGO_ENABLED=1 -buildmode=c-shared`), sets an
   `@rpath` install name on macOS, and copies `bindings/c/handyid.h` to `dist/c/handyid.h`;
5. on Apple Silicon, attempts an additional `darwin-amd64` (Intel) dylib;
6. builds `dist/java/handyid.jar` when `javac`/`jar` support `--release 22` (skips
   otherwise);
7. writes `dist/BUILD-INFO.txt` and `dist/SHA256SUMS`.

For a Linux `.so` on a non-Linux host, use a Linux container/VM or CI:

```bash
docker run --rm -v "$PWD":/src -w /src golang:latest \
  sh -c 'CGO_ENABLED=1 go build -buildmode=c-shared -o dist/c/linux-amd64/libhandyid.so ./cmd/cshared'
```

On Windows, run the script from an MSYS2 MinGW64 shell so `gcc` is on `PATH`; the script
emits `dist/c/windows-<arch>/handyid.dll` and `dist/c/handyid.h`.

## C ABI

Include `dist/c/handyid.h` (the canonical maintained header is
[`bindings/c/handyid.h`](c/handyid.h)). All input strings are NUL-terminated UTF-8/ASCII;
seeds must not contain embedded NUL bytes. Callers provide all output buffers; the library
never allocates memory for the caller and retains no Go pointers across calls. Every
function is stateless and safe to call concurrently.

Custom alphabet arguments are optional: `NULL` or `""` selects the default alphabet. A
custom alphabet must have at least two unique printable ASCII characters (`0x21..0x7E`,
no spaces) and a capacity that fits in `int64`; invalid alphabets return
`HANDYID_ERR_INVALID_ALPHABET` (`-6`). The configured alphabet is the raw set; the library
shuffles it per seed.

The header deliberately **does not define a `HANDYID_TOTAL_SLOTS` macro**. The default
total is computed from the alphabet and length bounds, and a literal macro could drift
from the implementation. Query `handyid_total_slots()` for the default alphabet or
`handyid_total_slots_for_alphabet()` for a custom alphabet. The same principle applies in
Go (`TotalSlots` computed from `BaseAlphabet` and the length bounds, with the
compile-time `BasicTotalSlots` constant test-checked against it, plus
`CapacityForAlphabet`), Python (`TOTAL_SLOTS` read from the native core at import),
C++ (`kTotalSlots` derived at compile time, plus `totalSlots`),
and C# (`TotalSlots` computed, plus `TotalSlotsForAlphabet`).

**Two-int64 capacity.** `handyid_capacity_for_options(alphabet, min_length, max_length,
settings_json, &total_out)` takes an optional alphabet (`NULL`/`""` selects the default),
`min_length`/`max_length` (total ID lengths; `0` selects defaults), and a settings JSON
string, then writes one `long long` capacity and returns
`HANDYID_ERR_CAPACITY_OVERFLOW` if the value does not fit in `int64`. For larger values,
`handyid_capacity_for_options_128(alphabet, min_length, max_length, settings_json,
&high_out, &low_out)` takes the same inputs and writes two signed `int64` outputs,
`high_out` and `low_out`. The pair represents a non-negative 128-bit capacity using the
two's-complement bit pattern of the low limb:

```text
value = High * 2^64 + uint64(Low)
```

`Low` is a signed `int64`, so it is **negative** whenever bit 63 of the low 64-bit limb
is set, even when `High == 0`. Convert it to its unsigned 64-bit bit pattern (for example
`(uint64_t)low_out`) before adding; do not treat a negative `Low` as an error. Values
above `2^127 - 1` return `HANDYID_ERR_CAPACITY_OVERFLOW`. When the capacity fits in
`int64`, `High == 0` and `Low >= 0`. Concrete values:

<table align="center">
  <thead>
    <tr>
      <th align="center">Configuration</th>
      <th align="center"><code>high_out</code> (int64)</th>
      <th align="center"><code>low_out</code> (int64)</th>
      <th align="center">Exact capacity (decimal)</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Basic 4–12</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>4311578947360000</code></td>
      <td align="center"><code>4311578947360000</code></td>
    </tr>
    <tr>
      <td align="center">Checksum 4–12</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>215578947368000</code></td>
      <td align="center"><code>215578947368000</code></td>
    </tr>
    <tr>
      <td align="center">Checksum 4–16</td>
      <td align="center"><code>1</code></td>
      <td align="center"><code>-2400856568471735232</code></td>
      <td align="center"><code>34492631578947368000</code></td>
    </tr>
    <tr>
      <td align="center">Enhanced 4–16</td>
      <td align="center"><code>0</code></td>
      <td align="center"><code>-2422221098580565537</code></td>
      <td align="center"><code>16024522975128986079</code></td>
    </tr>
  </tbody>
</table>

For example, Enhanced 4–16 writes `High = 0`, `Low = -2422221098580565537`; interpreting
`Low` as `uint64_t` gives `16024522975128986079`, so the capacity is
`0 * 2^64 + 16024522975128986079 = 16024522975128986079`. Checksum 4–16 writes
`High = 1`, `Low = -2400856568471735232`; `1 * 2^64 + uint64_t(-2400856568471735232) =
34492631578947368000`. The C++/Java/C# wrappers expose the same split as
`capacityForOptions128` / `CapacityForOptions128`; in Go, `CapacityForOptions128` returns
`Int128{High, Low}` with `Big()`, `FitsInt64()`, and `Int64()` helpers. See
[Optional Features](../docs/FEATURES.md) for the full capacity table and
[GO-API.md](../docs/GO-API.md) for the Go representation.

### Status codes

<table align="center">
  <thead>
    <tr>
      <th align="center">Macro</th>
      <th align="center">Value</th>
      <th align="center">Meaning</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>HANDYID_OK</code></td>
      <td align="center"><code>0</code></td>
      <td align="center">success</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_SEED</code></td>
      <td align="center"><code>-1</code></td>
      <td align="center">seed is <code>NULL</code>, empty, or whitespace-only</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_EXHAUSTED</code></td>
      <td align="center"><code>-2</code></td>
      <td align="center">slot is outside <code>[1, total]</code> for the configured alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_CODE</code></td>
      <td align="center"><code>-3</code></td>
      <td align="center">code/input has invalid length or characters; return the configured alphabet to the user as a hint</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_BUFFER_TOO_SMALL</code></td>
      <td align="center"><code>-4</code></td>
      <td align="center">output buffer is <code>NULL</code> or too short (<code>length + 1</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INTERNAL</code></td>
      <td align="center"><code>-5</code></td>
      <td align="center">unexpected internal error</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_ALPHABET</code></td>
      <td align="center"><code>-6</code></td>
      <td align="center">custom alphabet is invalid</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_LENGTH</code></td>
      <td align="center"><code>-7</code></td>
      <td align="center">custom length bounds are invalid or overflow int64 capacity/round arithmetic</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_CAPACITY_OVERFLOW</code></td>
      <td align="center"><code>-36</code></td>
      <td align="center">capacity exceeds <code>2^127 - 1</code> (two-int64 representation limit)</td>
    </tr>
  </tbody>
</table>

This table lists the core format v1 status codes plus capacity overflow. Optional-feature,
checksum, readability, Structured Seed, Ed25519 signature, producer-signature, and
cryptographic status values continue through the range declared in
[`bindings/c/handyid.h`](c/handyid.h) (for example
<code>HANDYID_ERR_CHECKSUM_MISMATCH</code> <code>-8</code>,
<code>HANDYID_ERR_INVALID_CHARACTER</code> <code>-9</code>,
<code>HANDYID_ERR_READABILITY_VIOLATION</code> <code>-17</code>, and
<code>HANDYID_ERR_CAPACITY_OVERFLOW</code> <code>-36</code>, through <code>-39</code>); see the
[C guide](c/README.md) and header for the complete list.

**Error hint note:** the C ABI reports `HANDYID_ERR_INVALID_CODE` as a status only; it
does not carry the detailed reason or character position. The header documents that
callers should surface the configured alphabet to the user as a hint. Use
`handyid_base_alphabet` (default, `3457DFHJPRTaefhjnrty`) or
`handyid_shuffled_alphabet` (custom) — or the caller's own configured alphabet — to show
the allowed characters. The Python, Java, C#, and C++ wrappers include the configured alphabet and
length range in their `invalid_code` messages; the Go API and the WebAssembly binding
include the full reason and offending character/position as well.

### Functions

<table align="center">
  <thead>
    <tr>
      <th align="center">Function</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>int handyid_encode(const char* seed, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Write the 4–12 character code plus NUL to <code>out</code> using the default alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_alphabet(const char* seed, const char* alphabet, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Same with an optional custom alphabet (<code>NULL</code>/<code>&quot;&quot;</code> = default).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Same with optional custom alphabet and custom length bounds (<code>0</code> selects defaults 4/12).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode(const char* seed, const char* code, long long* slot_out)</code></td>
      <td align="center">Exact reverse lookup to the 1-based slot (no trimming). <code>slot_out</code> may be <code>NULL</code> to validate only.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_alphabet(const char* seed, const char* alphabet, const char* code, long long* slot_out)</code></td>
      <td align="center">Same with an optional custom alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* code, long long* slot_out)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate(const char* seed, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Validate and reverse. When <code>trim</code> is non-zero, surrounding whitespace is removed first (case preserved). <code>normalized_out</code> receives the candidate code (when non-NULL and large enough), even if validation fails. <code>slot_out</code> is written only on success.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_alphabet(const char* seed, const char* alphabet, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Same with an optional custom alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_normalize(const char* input, char* out, size_t out_len)</code></td>
      <td align="center">Trim surrounding whitespace into <code>out</code>. Does not validate.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_valid_code(const char* code)</code></td>
      <td align="center">Format-level check against the default alphabet: returns <code>1</code> valid, <code>0</code> invalid.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_seed(const char* seed)</code></td>
      <td align="center">Returns <code>1</code> for a valid seed (non-blank plain seed used verbatim or valid Structured Seed); malformed structured shapes return <code>0</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_alphabet(const char* seed, char* out, size_t out_len)</code></td>
      <td align="center">Write the seed-shuffled default alphabet (<code>n7RehD3arPTFt54fyHjJ</code> for seed <code>42</code>).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet(const char* seed, const char* alphabet, char* out, size_t out_len)</code></td>
      <td align="center">Write the seed-shuffled alphabet for the default or a custom configured alphabet (<code>n7RehD3arPTFt54fyHjJ</code> for seed <code>42</code>, <code>46213DCBA87590EF</code> for seed <code>42</code> + <code>0123456789ABCDEF</code>).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet_with_options(const char* seed, const char* alphabet, int min_length, int max_length, char* out, size_t out_len)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds (validates both).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_base_alphabet(char* out, size_t out_len)</code></td>
      <td align="center">Write the shared default alphabet <code>3457DFHJPRTaefhjnrty</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>long long handyid_total_slots(void)</code></td>
      <td align="center">Returns <code>4311578947360000</code> (capacity for the default alphabet, computed from it and the length bounds).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_alphabet(const char* alphabet, long long* total_out)</code></td>
      <td align="center">Compute the slot capacity for an optional custom alphabet (<code>NULL</code>/<code>&quot;&quot;</code> = default); returns <code>HANDYID_OK</code> or <code>HANDYID_ERR_INVALID_ALPHABET</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_options(const char* alphabet, int min_length, int max_length, long long* total_out)</code></td>
      <td align="center">Compute slot capacity for optional custom alphabet and length bounds (<code>0</code> selects defaults).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_format_version(void)</code></td>
      <td align="center">Returns <code>1</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_min_length(void)</code> / <code>int handyid_max_length(void)</code></td>
      <td align="center">Returns <code>4</code> / <code>12</code>.</td>
    </tr>
  </tbody>
</table>

Recommended output buffer sizes: at least `max_length + 1` bytes for codes (13 bytes for
default 4..12 bounds, 33 bytes at the maximum allowed length 32; 64 bytes recommended),
and at least `len(alphabet) + 1` bytes for alphabets (21 for the default alphabet; up to
95 bytes for a 94-character custom alphabet — 128 bytes recommended). `handyid_normalize`
may output as many bytes as the input plus NUL.

### C example

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char code[32];
    char alphabet[64];
    char normalized[32];
    long long slot = 0;
    long long total = 0;

    handyid_encode("42", 1, code, sizeof(code));
    handyid_decode("42", code, &slot);
    handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    handyid_shuffled_alphabet("42", NULL, alphabet, sizeof(alphabet));
    handyid_total_slots_for_alphabet(NULL, &total);
    printf("%s -> %lld (%s), alphabet=%s, total=%lld\n",
           code, slot, normalized, alphabet, total);
    /* code "y4PR" (char[]), slot 1 (long long), normalized "y4PR" (char[]),
       alphabet "n7RehD3arPTFt54fyHjJ" (char[]), total 4311578947360000 (long long) */
    return 0;
}
```

Custom alphabet via C:

```c
char code[32];
long long hexTotal = 0;
const char* hexAlphabet = "0123456789ABCDEF";
handyid_encode_with_alphabet("42", hexAlphabet, 42, code, sizeof(code));
/* code == "3137" (char[]) */
handyid_total_slots_for_alphabet(hexAlphabet, &hexTotal);
/* hexTotal == 300239975153664 (long long) */
```

Optional features via C (the `_with_features` functions take a JSON settings string; `min_length`/`max_length` are total ID lengths, including the checksum):

```c
char featureCode[64];
long long featureSlot = 0;
const char* checksumSettings = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
const char* enhancedSettings = "{\"enhanced\":true}";
handyid_encode_with_features("42", NULL, 0, 0, checksumSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "43Ra" (char[]) */
handyid_encode_with_features("42", NULL, 5, 13, checksumSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "y4PRf" (char[]) */
handyid_encode_with_features("42", NULL, 0, 0, enhancedSettings, 1, featureCode, sizeof(featureCode));
/* featureCode == "r4JF" (char[]) */
handyid_decode_with_features("42", NULL, 5, 13, checksumSettings, "y4PRf", &featureSlot);
/* featureSlot == 1 (long long) */
```

The short producer-signature layouts are provided by the Go API and CLI, not by this C ABI.

Build/run [`bindings/c/example.c`](c/example.c) against a C shared library (for example
a CI artifact or a local `dist/` build; adjust the platform directory):

```bash
cc bindings/c/example.c -Ibindings/c -Ldist/c/darwin-arm64 -lhandyid \
   -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-example
/tmp/handyid-example
```

Other languages can bind the same functions directly with the platform FFI (for example
`libloading`/`bindgen` for Rust, `dlopen` for Ruby, or `ctypes` for Python). For example
in Rust: `extern "C" { fn handyid_encode_with_alphabet(seed: *const c_char, alphabet: *const c_char, slot: i64, out: *mut c_char, out_len: usize) -> c_int; }`.

## Python binding

[`bindings/python/handyid.py`](python/handyid.py) is a standard-library-only `ctypes`
wrapper. It locates the library via `HANDYID_LIBRARY` or
`dist/c/<os>-<arch>/libhandyid.{dylib,so}` (falling back to other prebuilt directories
under `dist/c/`).

```python
from handyid import (
    HandyID,
    FeatureGenerator,
    InvalidCodeError,
    InvalidAlphabetError,
    encode,
    decode,
)

code = encode("42", 1)                    # "y4PR" (str)
slot = decode("42", code)                 # 1 (int)

validator = HandyID("42")
result = validator.validate("  y4PR\n", trim=True)
print(result.code, result.slot)           # y4PR 1 (str, int)
print(validator.valid("Hae3"))            # True (bool)
print(validator.alphabet())               # n7RehD3arPTFt54fyHjJ (str)
print(validator.configured_alphabet)      # 3457DFHJPRTaefhjnrty (str)

try:
    validator.decode("579d")
except InvalidCodeError as error:
    print(error)  # invalid identifier code: allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive) (str)

# Optional features: checksum and Enhanced.
checksum_gen = FeatureGenerator("42", checksum=True)
aligned_gen = FeatureGenerator("42", min_length=5, max_length=13, checksum=True)
enhanced_gen = FeatureGenerator("42", enhanced=True)
print(checksum_gen.encode(1))             # 43Ra (str)
print(aligned_gen.encode(1))              # y4PRf (str)
print(enhanced_gen.encode(1))             # r4JF (str)
print(checksum_gen.decode("43Ra"))        # 1 (int)
print(aligned_gen.valid("y4PRf"))         # True (bool)
print(enhanced_gen.decode("r4JF"))        # 1 (int)

# Custom alphabet (capacity is computed from the alphabet).
hex_alphabet = "0123456789ABCDEF"
hex_validator = HandyID("42", alphabet=hex_alphabet)
hex_code = hex_validator.encode(42)       # "3137" (str)
print(hex_validator.alphabet())           # 46213DCBA87590EF (str)
print(hex_validator.decode(hex_code))     # 42 (int)
print(encode("42", 42, alphabet=hex_alphabet))  # "3137" (str)
print(hex_validator.configured_alphabet)  # 0123456789ABCDEF (str)

try:
    HandyID("42", alphabet="aab")
except InvalidAlphabetError:
    pass
```

`HandyID(seed, alphabet=None)` is immutable and thread-safe. `encode`, `decode`,
`validate`, and `valid` are one-shot helpers accepting `alphabet=`; the module-level
`valid(seed, value, trim=False, alphabet=None)` is also available. `validate` returns a
`ValidationResult(code, slot)` named tuple and raises `InvalidCodeError` whose message
lists the configured alphabet, the configured length range, and the case-sensitive rule. `InvalidCodeError`
is raised for wrong length or characters; `InvalidAlphabetError` for bad custom
alphabets; `InvalidSeedError`, `ExhaustedError`, and `LibraryError` cover the other
failures. Module constants `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`, `TOTAL_SLOTS`,
and `BASE_ALPHABET` reflect the loaded library (`TOTAL_SLOTS` is the default-alphabet
capacity `4311578947360000`).

Exports: `HandyID`, `ValidationResult`, `FeatureGenerator`, `encode`, `decode`,
`validate`, `valid`, `normalize`, `validate_seed`, `total_slots`,
`generate_plain_seed`, `capacity_for_options`, `encode_with_features`,
`decode_with_features`, constants `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`,
`TOTAL_SLOTS`, `BASE_ALPHABET`, `CHECKSUM_DEFAULT_VERSION`, `CHECKSUM_WIDTH`, and
errors `HandyIDError`, `LibraryError`, `InvalidSeedError`, `ExhaustedError`,
`InvalidCodeError`, `InvalidAlphabetError`, `InvalidLengthError`, `ChecksumMismatchError`,
`ChecksumNotEnabledError`, `InvalidCharacterError`, `UnsupportedChecksumBaseError`,
`UnsupportedChecksumVersionError`, `ReadabilityViolationError`, `InvalidReadabilityError`,
`ReadabilityCapacityError`, and the structured-seed/signature error classes.

`generate_plain_seed()` returns a random 32-character lowercase hex string (16 bytes from
`secrets.token_hex`) for Basic namespace/permutation randomization; a plain seed is not a
secret key, and Cryptographic mode still requires a Structured Seed. The Python binding
also exposes `validate_code`, `valid_code`, `validate_checksum`, `suggest_corrections`,
`structure_seed`, `generate_seed`, `migrate_legacy_seed`, `inspect_seed`,
`seed_encode`/`seed_decode`/`seed_validate`, `seed_keygen`/`seed_sign`/`seed_verify`/
`seed_remove_signature`, and Ed25519 key helpers.
`HandyID(seed, alphabet=None, min_length=None, max_length=None)` and the module
helpers accept custom `alphabet`, `min_length`, and `max_length` options;
`total_slots(alphabet=None, min_length=None, max_length=None)` computes capacity for
any configuration. `FeatureGenerator(seed, ..., checksum=False, enhanced=False)` and
`encode_with_features(...)` provide checksum/Enhanced encoding;
`capacity_for_options(...)` returns feature-aware capacity as a Python `int`.

Run the parity test against the golden vectors (after producing `dist/` or pointing
`HANDYID_LIBRARY` at a CI artifact):

```bash
python3 bindings/python/test_handyid.py
```

The C bridge is stateless, so each Python call re-derives the seed state in Go (about a
microsecond). `HandyID` objects are immutable and safe to share across threads.

## JavaScript / TypeScript (js/wasm)

[`bindings/js/handyid.mjs`](js/handyid.mjs) loads `dist/wasm/handyid-js.wasm` (plus
`wasm_exec.js`) and exposes an asynchronous loader returning a synchronous API. Slots
cross the boundary as decimal strings and are returned as `BigInt`, so 64-bit slots above
`Number.MAX_SAFE_INTEGER` remain exact. A passing integer `number` is accepted only up to
`Number.MAX_SAFE_INTEGER`; larger values must be `BigInt` or decimal strings.

```js
import { loadHandyID, HandyIDError } from "./bindings/js/handyid.mjs";

const handyid = await loadHandyID();
const code = handyid.encode("42", 1);                     // "y4PR" (string)
const slot = handyid.decode("42", code);                  // 1n (bigint)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true } (object)
console.log(handyid.alphabet("42"));                      // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.valid("42", "Hae3"));                 // true (boolean)
console.log(handyid.normalize(" 57DF\n"));                // "57DF" (string)
const plainSeed = handyid.generatePlainSeed();            // 32 lowercase hex chars (string), random, not a secret

// Optional features: checksum and Enhanced.
const checksumCode = handyid.encodeWithFeatures(
  "42",
  1,
  undefined,
  { checksum: true },
);                                                        // "43Ra" (string)
const alignedOptions = { checksum: true, minLength: 5, maxLength: 13 };
const alignedCode = handyid.encodeWithFeatures("42", 1, undefined, alignedOptions); // "y4PRf" (string)
const enhancedCode = handyid.encodeWithFeatures(
  "42",
  1,
  undefined,
  { enhanced: true },
);                                                        // "r4JF" (string)
console.log(handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true })); // 1n (bigint)
console.log(handyid.decodeWithFeatures("42", alignedCode, undefined, alignedOptions)); // 1n (bigint)
console.log(handyid.decodeWithFeatures("42", enhancedCode, undefined, { enhanced: true })); // 1n (bigint)
console.log(handyid.validCode("r4JF", undefined, { enhanced: true })); // true (boolean)

// Custom alphabet: optional alphabet argument or option.
const hexAlphabet = "0123456789ABCDEF";
const hexCode = handyid.encode("42", 42, hexAlphabet);    // "3137" (string)
console.log(handyid.decode("42", hexCode, hexAlphabet));  // 42n (bigint)
console.log(handyid.valid("42", hexCode, { alphabet: hexAlphabet })); // true (boolean)
console.log(handyid.alphabet("42", hexAlphabet));         // "46213DCBA87590EF" (string)

// Slots above Number.MAX_SAFE_INTEGER stay exact.
const lastSlot = 4311578947360000n;
console.log(handyid.encode("42", lastSlot));              // "TtaTfDy5eejP" (string)

try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.code, error.message);
  // error.code (string): "invalid_code"
  // error.message (string): handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
}
```

The JS wrapper supports basic, checksum, and Enhanced layouts. The 4-character producer
signature tag layouts (`y4PRT3TD`, `y4PRfT3TD`, `y4PRT3TDf`) are provided by the Go API
and CLI, not by the JS wrapper (it has no producer-signature-tag API). See the
[short ID layouts table](#short-id-layouts) above.

API:

- `loadHandyID(options?)` — loads the module; returns a frozen object cached per ES module
  instance. Node.js finds `dist/wasm/` (or bundled files) by default and supports
  `options.wasmURL`/`options.wasmExecURL` overrides; browsers must pass
  `options.wasmBytes` (an `ArrayBuffer` or view of `handyid-js.wasm`).
- `constants` — `{ formatVersion: 1, minLength: 4, maxLength: 12, totalSlots: 4311578947360000, baseAlphabet: "3457DFHJPRTaefhjnrty", checksumDefaultVersion: 1, checksumWidth: 1 }` (`totalSlots` is a `bigint`; the other values are `number`/`string`).
- `encode(seed, slot, alphabet?)`, `decode(seed, code, alphabet?)`,
  `alphabet(seed, alphabet?)`, `normalize(input)`.
- `validate(seed, input, { trim = false, alphabet } = {})` returns
  `{ code, slot: bigint, valid: true }`; `valid(seed, input, { trim = false, alphabet } = {})`
  returns a boolean (`false` for `invalid_code`).
- Feature helpers: `encodeWithFeatures(seed, slot, alphabet, options)`,
  `decodeWithFeatures(seed, code, alphabet, options)`,
  `alphabetWithFeatures(seed, alphabet, options)`, `validateCode(code, alphabet, options)` /
  `validCode(code, alphabet, options)`, and `capacityForOptions(alphabet, options)` (a
  `bigint`). Options include `checksum`, `readability`, `enhanced`,
  `cryptographic`, `minLength`, `maxLength`, `maxConsecutiveSame`, `maxOccurrences`,
  `forbiddenPatterns`, and `checkChecksumBoundary`.
- `generatePlainSeed()` — synchronous; returns 32 lowercase hex characters from 16
  random bytes via `globalThis.crypto.getRandomValues(16)`. It is a plain (Basic)
  namespace-randomization seed, **not** a secret key and not usable for Cryptographic
  mode (which requires a Structured Seed); a missing `crypto` implementation throws
  `HandyIDError` with code `runtime_error`.
- Structured Seed helpers `seedEncode(seed, slot)` / `seedDecode(seed, code)` accept only
  Structured Seeds; passing a legacy seed throws `HandyIDError` with code
  `invalid_structured_seed`. By contrast, `encodeWithFeatures(..., { cryptographic: true })`
  with a legacy seed throws `cryptographic_seed_required`.
- Errors throw `HandyIDError` with `code` equal to `invalid_seed`, `invalid_alphabet`,
  `exhausted`, `invalid_code`, `invalid_slot`, `internal`, or `runtime_error`;
  `error.message` contains the Go error text, including the detailed invalid-code message
  and allowed alphabet.

**Dependency-free lite validator (`handyid/validate`).** The package exports a separate
subpath that validates codes synchronously without loading WASM:

```js
import {
  validateCode,
  validCode,
  validateCodeNormalized,
  validCodeNormalized,
  validateEnhancedCode,
  validEnhancedCode,
  validateEnhancedCodeNormalized,
  validEnhancedCodeNormalized,
  normalizeCode,
  ValidationError,
  ALPHABET,
  CHECKSUM_VERSION,
  MIN_LENGTH,
  MAX_LENGTH,
  ENHANCED_MIN_LENGTH,
  ENHANCED_MAX_LENGTH,
  BASIC_MIN_LENGTH,
  BASIC_MAX_LENGTH,
} from "handyid/validate";

const okBasic = validCode("y4PR");                 // true (boolean)
const okEnhanced = validEnhancedCode("r4JF");      // true (boolean)
const badEnhanced = validEnhancedCode("3337");     // false (boolean)
const okTrimmed = validEnhancedCodeNormalized(" r4JF "); // true (boolean)
const badRaw = validEnhancedCode(" r4JF ");        // false (boolean); validEnhancedCode does not trim
const aligned = validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 });
// { valid: true, code: "y4PRf", data: "y4PR", checksum: "f", checksumOk: true,
//   readabilityOk: true, length: 5, dataLength: 4, checksumVersion: 1 } (object)
const normalized = normalizeCode(" y4PR ");        // "y4PR" (string)
// ALPHABET === "3457DFHJPRTaefhjnrty" (string); CHECKSUM_VERSION === 1 (number)
// MIN_LENGTH === BASIC_MIN_LENGTH === 4 (number); MAX_LENGTH === BASIC_MAX_LENGTH === 12 (number)
// ENHANCED_MIN_LENGTH === 4 (number); ENHANCED_MAX_LENGTH === 16 (number)
```

`handyid/validate` is pure synchronous ESM with no WASM or dependencies. It supports the
default base-20 alphabet only and covers Basic, checksum v1, the readability
consecutive-repeat rule (`maxConsecutiveSame`; default 2, 0 selects 2, 1 forbids adjacent
identical characters), Enhanced (checksum v1 + no adjacent identical characters, default
total length 4–16), and custom `minLength`/`maxLength`. Unsupported options throw
`ValidationError` with `code: "unsupported_lite_option"`: custom alphabets, cryptographic
mode, producer signatures, `maxTotalOccurrencesPerCharacter > 0`, non-empty
`forbiddenPatterns`, and `checkChecksumBoundary`. `validateCode` returns the same result
shape as the main binding and throws `ValidationError` on invalid codes (`code` values
include `invalid_length`, `invalid_character`, `checksum_mismatch`,
`readability_violation`); `validCode` returns `false` only for code-validation failures
(configuration and unsupported-option errors still throw).

The exported constants are `ALPHABET`, `CHECKSUM_VERSION` (1), `MIN_LENGTH` (4),
`MAX_LENGTH` (12), `BASIC_MIN_LENGTH` (4), `BASIC_MAX_LENGTH` (12),
`ENHANCED_MIN_LENGTH` (4), and `ENHANCED_MAX_LENGTH` (16). The normalized helpers
`validateCodeNormalized(code, options?)`, `validCodeNormalized(code, options?)`,
`validateEnhancedCodeNormalized(code)`, and `validEnhancedCodeNormalized(code)` trim
surrounding whitespace with `normalizeCode` (case preserved) before validating; the
non-normalized `validateCode`/`validCode` and `validateEnhancedCode`/`validEnhancedCode`
do not trim. `validCode`, `validEnhancedCode`, and the normalized `valid*` functions
return `false` for non-string inputs (`null`, `undefined`, numbers, objects, and so on)
instead of throwing; `validateCode`/`validateEnhancedCode` and `normalizeCode` still
throw `TypeError` for non-strings. `ValidationError` exposes `characterRune` (decoded
Unicode rune at the offending byte position, for example `"éabc"` reports position `1`,
character `"Ã"`, characterRune `"é"`, and `"3337"` reports position `2`, character `"3"`),
`minLength`, and `maxLength` on all code-validation errors and `checksumVersion` on
checksum errors; the existing raw-byte `character` field is preserved, and all fields
are also present on the frozen `.details` object. Note the trim semantics:
`normalizeCode` follows Go `strings.TrimSpace` (trims U+0085, not U+FEFF), whereas
JavaScript `String.prototype.trim()` trims U+FEFF and not U+0085.

Minimal ESM/browser example and a wrapper for any frontend value:

```js
import { ALPHABET, normalizeCode, validEnhancedCode } from "handyid/validate";

const isValidUNID = (value) =>
  validEnhancedCode(typeof value === "string" ? value : String(value ?? ""));
// Or trim first: validEnhancedCodeNormalized(String(value ?? ""))
```

Runtime notes:

- **Node.js:** the wrapper dynamically imports `wasm_exec.js` and reads the wasm file
  with `node:fs/promises`; no npm dependencies.
- **Browser:** the wrapper makes no network requests. Load `handyid-js.wasm` with your
  app's asset pipeline (or your own request) and pass its bytes:
  `await loadHandyID({ wasmBytes })`. Preload `wasm_exec.js` with a `<script>` tag, let
  the wrapper import it from the package, or pass `wasmExecURL`. Only one initialized
  instance is cached per ES module instance.
- **TypeScript:** `bindings/js/handyid.d.ts` provides declarations (bundled in the npm
  package layout).
- **Least privilege:** the JS wrapper performs no network requests, the Python loader
  avoids `platform`/shell-style probing, and the C# loader avoids reflection/dynamic
  native resolution, reducing the vulnerability surface and avoiding capability alerts
  in dependency scanners. See `SECURITY.md`.

Run the parity test:

```bash
node bindings/js/test_handyid.mjs
node bindings/js/test_validate_lite.mjs
```

See [`bindings/js/README.md`](js/README.md) for the shorter JavaScript-specific guide.

## TypeScript and npm package

[`bindings/js/package.json`](js/package.json) describes an ESM package named `handyid`
at version `1.0.9` with `handyid.d.ts` types and no npm dependencies:

```json
{
  "name": "handyid",
  "version": "1.0.9",
  "type": "module",
  "main": "./handyid.mjs",
  "types": "./handyid.d.ts",
  "exports": {
    ".": { "types": "./handyid.d.ts", "import": "./handyid.mjs", "default": "./handyid.mjs" },
    "./validate": {
      "types": "./handyid-validate.d.ts",
      "import": "./handyid-validate.mjs",
      "default": "./handyid-validate.mjs"
    }
  },
  "files": [
    "handyid.mjs",
    "handyid.d.ts",
    "handyid-validate.mjs",
    "handyid-validate.d.ts",
    "README.md",
    "README.zh-CN.md"
  ],
  "engines": { "node": ">=18" }
}
```

```ts
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code: string = handyid.encode("42", 1);            // "y4PR" (string)
const slot: bigint = handyid.decode("42", code);         // 1n (bigint)
const alphabet: string = handyid.alphabet("42");         // "n7RehD3arPTFt54fyHjJ" (string)
const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // { code: "y4PR", slot: 1n, valid: true } (object)
const ok: boolean = handyid.valid("42", "Hae3");         // true (boolean)
```

The repository `bindings/js/package.json` describes the source package metadata;
`scripts/package-js.sh` stages the release npm tarball with `handyid-js.wasm` and
`wasm_exec.js` bundled next to `handyid.mjs` (the wrapper resolves the bundled files
first and falls back to `../../dist/wasm/` inside this repository). In browsers, pass
the wasm bytes explicitly as `wasmBytes` (with optional `wasmExecURL`); Node.js can also
use `wasmURL`/`wasmExecURL` overrides. Type checking:

```bash
npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
node bindings/js/example.ts   # Node 22.18+ native TypeScript execution
```

[`bindings/js/example.ts`](js/example.ts) exercises seed `42`, helper functions, the last
slot (`TtaTfDy5eejP`), and invalid-code handling; `scripts/test-bindings.sh` runs both
the type check and the example when the toolchain is available.

## Java binding

[`bindings/java/src/handyid/HandyID.java`](java/src/handyid/HandyID.java) uses the
standard `java.lang.foreign` (Foreign Function & Memory) API over a C shared library.
**JDK 22+** is required; run with `--enable-native-access=ALL-UNNAMED` to avoid
native-access warnings. No third-party dependencies such as JNA are needed.

All methods are static, stateless, and thread-safe: each call uses its own confined
arena and allocates no native memory that survives the call. The native library is found
from `-Dhandyid.library=/path`, the `HANDYID_LIBRARY` environment variable,
`-Dhandyid.root`, or `dist/c/<os>-<arch>/libhandyid.{dylib,so}` (or `handyid.dll`)
relative to the working directory or the class location's parent directories. The
compiled classes are packaged as `dist/java/handyid.jar` by `scripts/build-dist.sh` (and
by CI) when `javac --release 22` is available; the jar still requires the C shared
library at runtime.

```java
import handyid.HandyID;

String code = HandyID.encode("42", 1);                       // "y4PR" (String)
long slot = HandyID.decode("42", code);                      // 1 (long)
HandyID.ValidationResult result =
        HandyID.validate("42", "  y4PR\n", true);            // code "y4PR" (String), slot 1 (long) (HandyID.ValidationResult)
System.out.println(HandyID.alphabet("42"));                  // n7RehD3arPTFt54fyHjJ (String)
System.out.println(HandyID.valid("42", "Hae3"));             // true (boolean)
System.out.println(HandyID.normalize(" 57DF\n"));            // 57DF (String)

// Optional features: checksum and Enhanced.
String checksumCode = HandyID.encodeWithFeatures(
        "42", 1, null, 0, 0, HandyID.CHECKSUM_SETTINGS);     // "43Ra" (String)
String alignedChecksumCode = HandyID.encodeWithFeatures(
        "42", 1, null, 5, 13, HandyID.CHECKSUM_SETTINGS);    // "y4PRf" (String)
String enhancedCode = HandyID.encodeWithFeatures(
        "42", 1, null, 0, 0, HandyID.ENHANCED_SETTINGS);     // "r4JF" (String)
System.out.println(HandyID.decodeWithFeatures(
        "42", alignedChecksumCode, null, 5, 13, HandyID.CHECKSUM_SETTINGS)); // 1 (long)

// Custom alphabet overloads.
String hexAlphabet = "0123456789ABCDEF";
String hexCode = HandyID.encode("42", 42, hexAlphabet);      // "3137" (String)
long hexSlot = HandyID.decode("42", hexCode, hexAlphabet);   // 42 (long)
HandyID.ValidationResult hexChecked =
        HandyID.validate("42", " " + hexCode + " ", true, hexAlphabet);
// code "3137" (String), slot 42 (long) (HandyID.ValidationResult)
boolean hexValid = HandyID.valid("42", hexCode, false, hexAlphabet); // true (boolean)
System.out.println(HandyID.alphabet("42", hexAlphabet));     // 46213DCBA87590EF (String)

// Invalid code:
try {
    HandyID.decode("42", "579d");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_code" (String)
}
// Invalid custom alphabet:
try {
    HandyID.encode("42", 1, "aab");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_alphabet" (String)
}
```

API summary: constants `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`, `TOTAL_SLOTS`,
`BASE_ALPHABET`; `record ValidationResult(String code, long slot)`; exception
`HandyIDException` with `errorCode()` (`invalid_seed`, `exhausted`, `invalid_code`,
`invalid_alphabet`, `invalid_length`, `buffer_too_small`, `library_not_found`,
`internal`); methods accept optional custom alphabet and length bounds via overloads
`encode(seed, slot[, alphabet[, minLength, maxLength]])`,
`decode(seed, code[, alphabet[, minLength, maxLength]])`,
`validate(seed, input[, trim[, alphabet[, minLength, maxLength]]])`,
`valid(...)`, `alphabet(seed[, customAlphabet[, minLength, maxLength]])`,
`totalSlots(alphabet[, minLength, maxLength])`, plus `normalize(input)`,
`validateSeed(seed)`, `validCode(code)`. Optional-feature methods:
`encodeWithFeatures(seed, slot, alphabet, minLength, maxLength, settingsJson)`,
`decodeWithFeatures(seed, code, alphabet, minLength, maxLength, settingsJson)`,
`alphabetWithFeatures(...)`, `validateCodeWithFeatures` / `validCodeWithFeatures`,
`capacityForOptions(...)`, and `capacityForOptions128(...)`, with settings constants
`CHECKSUM_SETTINGS` and `ENHANCED_SETTINGS`. `trim` is `true` only when explicitly passed;
the default is exact validation. Invalid-code errors include the configured alphabet
and length range as a user-facing hint.

Run the parity test (via `scripts/test-bindings.sh`, or manually on JDK 22+ against a
C shared library):

```bash
./scripts/test-bindings.sh
# or manually:
mkdir -p /tmp/handyid-java
javac --release 22 -d /tmp/handyid-java \
  bindings/java/src/handyid/HandyID.java bindings/java/test/HandyIDTest.java
HANDYID_LIBRARY="$PWD/dist/c/darwin-arm64/libhandyid.dylib" \
  java --enable-native-access=ALL-UNNAMED -cp /tmp/handyid-java handyid.HandyIDTest
```

## C# binding

[`bindings/csharp/src/HandyID.cs`](csharp/src/HandyID.cs) provides P/Invoke bindings
over the C shared library for **.NET 6+** (`HandyId.csproj` targets `net6.0`; the test project runs on .NET 8). All
methods on the static `HandyId.Generator` class are stateless and thread-safe. P/Invoke
uses standard platform library discovery: place `libhandyid.{dylib,so}` / `handyid.dll`
next to the application or on the OS loader path (`DYLD_LIBRARY_PATH` on macOS,
`LD_LIBRARY_PATH` on Linux, `PATH` on Windows). Development builds can copy it from
`dist/c/<os>-<arch>/`.

```csharp
using HandyId;

string code = Generator.Encode("42", 1);              // "y4PR" (string)
long slot = Generator.Decode("42", code);             // 1 (long)
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true);
// code "y4PR" (string), slot 1 (long) (ValidationResult)
Console.WriteLine(Generator.Alphabet("42"));          // n7RehD3arPTFt54fyHjJ (string)
Console.WriteLine(Generator.Valid("42", "Hae3"));     // True (bool)
Console.WriteLine(Generator.Normalize(" 57DF\n"));    // 57DF (string)
Console.WriteLine(Generator.TotalSlots);              // 4311578947360000 (long)

// Optional features: checksum and Enhanced.
string checksumCode = Generator.EncodeWithFeatures(
    "42", 1, settingsJson: Generator.ChecksumSettings); // "43Ra" (string)
string alignedChecksumCode = Generator.EncodeWithFeatures(
    "42", 1, minLength: 5, maxLength: 13,
    settingsJson: Generator.ChecksumSettings); // "y4PRf" (string)
string enhancedCode = Generator.EncodeWithFeatures(
    "42", 1, settingsJson: Generator.EnhancedSettings); // "r4JF" (string)
Console.WriteLine(Generator.DecodeWithFeatures(
    "42", alignedChecksumCode, minLength: 5, maxLength: 13,
    settingsJson: Generator.ChecksumSettings)); // 1 (long)

// Custom alphabet (optional trailing parameter; null or "" selects the default).
string hexAlphabet = "0123456789ABCDEF";
string hexCode = Generator.Encode("42", 42, hexAlphabet);       // "3137" (string)
long hexSlot = Generator.Decode("42", hexCode, hexAlphabet);    // 42 (long)
Console.WriteLine(Generator.TotalSlotsForAlphabet(hexAlphabet)); // 300239975153664 (long)
Console.WriteLine(Generator.TotalSlotsForAlphabet("01"));        // 8176 (long)
ValidationResult hexChecked = Generator.Validate(
    "42", " " + hexCode + " ", trim: true, alphabet: hexAlphabet);
// code "3137" (string), slot 42 (long) (ValidationResult)
bool hexValid = Generator.Valid("42", hexCode, alphabet: hexAlphabet); // True (bool)
Console.WriteLine(Generator.Alphabet("42", hexAlphabet));       // 46213DCBA87590EF (string)

try
{
    Generator.Decode("42", "579d");
}
catch (HandyIdException error)
{
    // error.ErrorCode (string): "invalid_code"; message includes allowed characters (string).
}

try
{
    Generator.Encode("42", 1, "aab");
}
catch (HandyIdException error)
{
    // error.ErrorCode (string): "invalid_alphabet".
}
```

API summary: constants `FormatVersion`, `MinLength`, `MaxLength`, `BaseAlphabet`;
`public static readonly long TotalSlots` computed from `BaseAlphabet` and the length
bounds; `ValidationResult(string Code, long Slot)`; `HandyIdException` with `ErrorCode`
(`invalid_seed`, `exhausted`, `invalid_code`, `invalid_alphabet`, `invalid_length`, `buffer_too_small`,
`library_not_found`, `internal`); methods
`Encode(seed, slot, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Decode(seed, code, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Validate(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Valid(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Alphabet(seed, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`TotalSlotsForAlphabet(string? alphabet = null)`,
`TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Normalize(input)`,
`ValidateSeed(seed)`, `ValidCode(code)`. Optional-feature methods:
`EncodeWithFeatures` / `DecodeWithFeatures` (with `settingsJson` and total-length
bounds), `AlphabetWithFeatures`, `ValidateCodeWithFeatures` / `ValidCodeWithFeatures`,
`ValidateChecksum`, `CapacityForOptions`, and `CapacityForOptions128`, with settings
constants `ChecksumSettings` and `EnhancedSettings`. `HandyIdException` for
`invalid_code` includes the allowed alphabet in its message, matching the human
transcription-check behavior.

The C# binding is built from source (no precompiled .NET package is included in `dist/`);
the C shared library is still required at runtime. Run its parity test with the .NET 8 SDK
(the library itself targets .NET 6+):

```bash
dotnet build bindings/csharp/tests/HandyId.Tests.csproj -c Release -o /tmp/handyid-csharp
cp dist/c/darwin-arm64/libhandyid.dylib /tmp/handyid-csharp/
dotnet /tmp/handyid-csharp/HandyId.Tests.dll
```

The test verifies the golden vectors, seed `42` examples, `TotalSlotsForAlphabet`,
custom alphabet round-trips, invalid alphabets, and concurrent calls.

## C++ binding

[`bindings/cpp/handyid.hpp`](cpp/handyid.hpp) is a header-only C++17 wrapper around the C
ABI. It includes `../c/handyid.h` and links against the shared library. Every operation
accepts an optional custom alphabet (empty selects `kBaseAlphabet`) and optional
`minLength`/`maxLength` (0 selects the defaults 4/12).

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    handyid::Generator generator("42");
    std::string code = generator.encode(1);              // "y4PR" (std::string)
    std::int64_t slot = generator.decode(code);          // 1 (std::int64_t)
    handyid::ValidationResult checked = generator.validate("  y4PR\n", true);
    // checked.code == "y4PR" (std::string), checked.slot == 1 (std::int64_t)
    std::cout << generator.alphabet() << "\n";           // n7RehD3arPTFt54fyHjJ (std::string)
    std::cout << handyid::totalSlots() << "\n";          // 4311578947360000 (std::int64_t)
    std::cout << handyid::totalSlots("01") << "\n";      // 8176 (std::int64_t)

    // Optional features: checksum and Enhanced.
    const std::string checksumSettings = R"({"checksum":{"enabled":true,"version":1}})";
    const std::string enhancedSettings = R"({"enhanced":true})";
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 0, 0, checksumSettings) << "\n"; // 43Ra (std::string)
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 5, 13, checksumSettings) << "\n"; // y4PRf (std::string)
    std::cout << handyid::encodeWithFeatures("42", 1, {}, 0, 0, enhancedSettings) << "\n"; // r4JF (std::string)
    handyid::FeatureGenerator aligned("42", {}, 5, 13, checksumSettings);
    std::cout << aligned.decode("y4PRf") << "\n";        // 1 (std::int64_t)

    // Custom alphabet constructor and free functions.
    const std::string hexAlphabet = "0123456789ABCDEF";
    handyid::Generator hex("42", hexAlphabet);
    std::string hexCode = hex.encode(42);                // "3137" (std::string)
    std::cout << hex.decode(hexCode) << "\n";            // 42 (std::int64_t)
    std::cout << hex.alphabet() << "\n";                 // 46213DCBA87590EF (std::string)
    std::cout << handyid::encode("42", 42, hexAlphabet) << "\n"; // 3137 (std::string)
    std::cout << handyid::alphabet("42", hexAlphabet) << "\n";  // 46213DCBA87590EF (std::string)

    try {
        (void)generator.decode("579d");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_code" (bool); error.what() lists the allowed alphabet (const char*).
    }
    try {
        handyid::Generator bad("42", "aab");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_alphabet" (bool); error.status() == HANDYID_ERR_INVALID_ALPHABET (bool).
    }
    return 0;
}
```

API summary: constants `kFormatVersion`, `kMinLength`, `kMaxLength`, `kBaseAlphabet`, and
`kTotalSlots` derived at compile time from `kBaseAlphabet` and the length bounds; `Error`
(`status()`, `code()`, `what()`); `ValidationResult { code, slot }`;
`Generator(seed, alphabet = {}, minLength = 0, maxLength = 0)`, `seed()`, `alphabet()`,
`encode(slot)`, `decode(code)`, `validate(input, trim = false)`,
`valid(input, trim = false)`; free functions
`encode(seed, slot, alphabet = {}, minLength = 0, maxLength = 0)`,
`decode(seed, code, alphabet = {}, minLength = 0, maxLength = 0)`,
`validate(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`,
`valid(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`,
`alphabet(seed, customAlphabet = {}, minLength = 0, maxLength = 0)`,
`totalSlots(alphabet = {}, minLength = 0, maxLength = 0)`, `normalize(input)`,
`validateSeed(seed)`, `validCode(code)`. Optional-feature APIs: `FeatureGenerator(seed,
customAlphabet, minLength, maxLength, settingsJson)` (with `.encode()`, `.decode()`,
`.validate()`, `.valid()`, `.alphabet()`, `.totalSlots()`), `encodeWithFeatures`,
`decodeWithFeatures`, `validCodeWithFeatures`, `validateChecksum`,
`capacityForOptions`, `capacityForOptions128`, and `suggestCorrectionsJson`.
A custom alphabet is validated on
`Generator` construction and throws `Error` with code `invalid_alphabet` when invalid.
Invalid-code errors list the allowed characters.

Build and test (matching `scripts/test-bindings.sh`):

```bash
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/test_vectors.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-test
/tmp/handyid-cpp-test
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/example.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-example
/tmp/handyid-cpp-example
```

`test_vectors.cpp` loads the golden vectors and checks computed capacity and custom
alphabets; `example.cpp` demonstrates seed `42` and prints codes, slots, and the shuffled
alphabet.

## WASI WebAssembly CLI (`wasip1/wasm`)

`dist/wasm/handyid-wasi.wasm` is the same CLI as the native binaries compiled for WASI
preview 1. It takes the same arguments, including `-alphabet`, and emits the same JSON:

```bash
# With a WASI runtime such as wasmtime:
producer_key=AAECAwQFBgcICQoLDA0ODw
hex_alphabet=0123456789ABCDEF

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1
# -> {"code":"y4PR","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum
# -> {"code":"43Ra","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# -> {"code":"y4PRf","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -enhanced
# -> {"code":"r4JF","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -producer-key "$producer_key"
# -> {"code":"y4PRT3TD","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# -> {"code":"y4PRfT3TD","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# -> {"code":"y4PRT3TDf","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1 -enhanced -producer-key "$producer_key"
# -> {"code":"r4JFHnh3","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PR
# -> {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code 43Ra -checksum
# -> {"code":"43Ra","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# -> {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code r4JF -enhanced
# -> {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRT3TD -producer-key "$producer_key"
# -> {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# -> {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# -> {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code r4JFHnh3 -enhanced -producer-key "$producer_key"
# -> {"code":"r4JFHnh3","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet "$hex_alphabet"
# -> {"code":"3137","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm seed generate-plain
# -> {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
# representative output: 32 lowercase hex chars from 16 random bytes; random each call

wasmtime dist/wasm/handyid-wasi.wasm seed inspect -seed 42
# -> {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}

last_slot=4311578947360000
wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot "$last_slot"
# -> {"code":"TtaTfDy5eejP","ok":true}

# Node.js smoke test using node:wasi:
node bindings/js/test_wasi.mjs
```

Pass the canonical demo producer key to `-producer-key` in base64url form
(`AAECAwQFBgcICQoLDA0ODw`; hex `000102030405060708090a0b0c0d0e0f`; the CLI tries base64url
before hex). `-min-length`/`-max-length` count total ID length including the checksum, and
`-producer-signature-placement` accepts `after_checksum` (default) or `before_checksum`.

**Producer-signed validation:** `validate` verifies producer-signed IDs too when given
`-producer-key`. A valid signed response includes `valid`, `code`, `slot`, `slot_text`,
`format_version`, `checksum_ok`, `readability_ok`, `checksum`, `length`, `data_length`,
`checksum_version`, `signature_ok`, and `tag` (plus `structured_seed: true` when configured
from a Structured Seed); wrong keys, tampered tags, or unsigned codes when a signature is
expected return `valid: false` JSON on stdout (exit 1) with
`id_signature_verification_failed` (or a code error), while a missing key for a
signature-enabled Structured Seed reports `id_signature_key_required` on stderr (exit 1).
See the [CLI guide](cli/README.md) for complete verified examples.

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(wasmtime dist/wasm/handyid-wasi.wasm seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

wasmtime dist/wasm/handyid-wasi.wasm validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# -> {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

wasmtime dist/wasm/handyid-wasi.wasm validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# -> {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# -> {"code":"4fy4nff3","ok":true}
wasmtime dist/wasm/handyid-wasi.wasm validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# -> {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}
```

**Structured Seeds:** with `-structured-seed` (or a structured-shaped `-seed`), the
alphabet, length bounds, feature settings, and any producer-signature layout are embedded
in the Structured Seed. The CLI rejects **all** explicit feature/alphabet/length flags
combined with a Structured Seed as a usage error (exit `2`):
`-seed`, `-alphabet`, `-min-length`, `-max-length`, `-checksum`, `-checksum-version`,
`-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`,
`-max-occurrences`, `-forbidden-pattern`, `-check-checksum-boundary`,
`-candidate-correction`, `-profile-file`, `-key-id`, `-producer-signature-length`, and
`-producer-signature-placement`. The exact error messages are
`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`
and, for a structured-shaped `-seed`, `a structured -seed cannot be combined with explicit
feature/alphabet/length flags`. `-producer-key` and the signature verification policy flags
(`-signature-public-key`, `-allow-unverified-signature`) remain allowed. Preflight on
`encode`, `decode`, and `validate` checks this conflict before flag dependency checks, so
`-checksum-version`, `-producer-signature-length`, or `-producer-signature-placement` alone
with a Structured Seed reports the same conflict message. `suggest-corrections` has no
`-seed` flag and uses the shorter message
`-structured-seed cannot be combined with explicit feature/alphabet/length flags` (without
`-seed or`); there, `-checksum-version` without `-checksum` reports
`-checksum-version requires -checksum` first. On `encode`/`decode`/`validate`,
`-producer-key` cannot be combined with `-profile-file` (usage error
`-producer-key is not supported with -profile-file`, exit 2); `suggest-corrections` does
not reject this combination and does not verify producer signatures. The WASI module has no external imports beyond WASI
preview 1.

## Native CLI binaries

Each binary accepts subcommands and prints one JSON object per call (`help` prints usage
text):

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid suggest-corrections -code CODE [...]
handyid seed generate -seed MASTER [feature flags]
handyid seed generate-plain
handyid seed migrate -seed LEGACY [feature flags]
handyid seed inspect -seed SEED_OR_STRUCTURED [-public-key KEY]
handyid seed keygen
handyid seed sign -seed STRUCTURED -private-key KEY [-key-id ID]
handyid seed verify -seed STRUCTURED [-public-key KEY]
handyid seed remove-signature -seed STRUCTURED
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help
```

Examples (the canonical demo producer key is base64url `AAECAwQFBgcICQoLDA0ODw`; always
pass that form to `-producer-key`, since the CLI tries base64url before hex):

```bash
producer_key=AAECAwQFBgcICQoLDA0ODw
hex_alphabet=0123456789ABCDEF

handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid seed generate-plain
# {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
# Representative output: 32 lowercase hex characters from 16 random bytes; the value is random each call.

handyid seed inspect -seed 42
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}

handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

handyid encode -seed 42 -slot 1 -producer-key "$producer_key"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# {"code":"y4PRfT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced -producer-key "$producer_key"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code 43Ra -checksum
# {"code":"43Ra","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRf -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code r4JF -enhanced
# {"code":"r4JF","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRT3TD -producer-key "$producer_key"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$producer_key"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$producer_key" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

handyid encode -seed 42 -slot 42 -alphabet "$hex_alphabet"
# {"code":"3137","ok":true}

last_slot=4311578947360000
handyid encode -seed 42 -slot "$last_slot"
# {"code":"TtaTfDy5eejP","ok":true}

handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit status: 1

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

**Producer-signed validation:** `validate` verifies producer-signed IDs as well as decoding
them: pass `-producer-key` (base64url recommended). A valid signed response includes
`valid`, `code`, `slot`, `slot_text`, `format_version`, `checksum_ok`, `readability_ok`,
`checksum`, `length`, `data_length`, `checksum_version`, `signature_ok`, and `tag` (plus
`structured_seed: true` when configured from a Structured Seed). Wrong keys, tampered
tags, or unsigned codes when a signature is expected return `valid: false` JSON on stdout
(exit 1) with `id_signature_verification_failed` (or a code error); a missing key for a
signature-enabled Structured Seed returns `id_signature_key_required` on stderr (exit 1).
See the [CLI guide](cli/README.md) for complete verified examples including structured
signed seeds.

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(handyid seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

handyid validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

handyid validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

handyid encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# {"code":"4fy4nff3","ok":true}
handyid validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}
```

**Structured Seeds:** with `-structured-seed` (or a structured-shaped `-seed`), the
alphabet, length bounds, feature settings, and any producer-signature layout are embedded
in the Structured Seed. The CLI rejects **all** explicit feature/alphabet/length flags
combined with a Structured Seed as a usage error (exit `2`):
`-seed`, `-alphabet`, `-min-length`, `-max-length`, `-checksum`, `-checksum-version`,
`-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`,
`-max-occurrences`, `-forbidden-pattern`, `-check-checksum-boundary`,
`-candidate-correction`, `-profile-file`, `-key-id`, `-producer-signature-length`, and
`-producer-signature-placement`. The exact error messages are
`-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`
and, for a structured-shaped `-seed`, `a structured -seed cannot be combined with explicit
feature/alphabet/length flags`. `-producer-key` and the signature verification policy flags
(`-signature-public-key`, `-allow-unverified-signature`) remain allowed. Preflight on
`encode`, `decode`, and `validate` checks this conflict before flag dependency checks, so
`-checksum-version`, `-producer-signature-length`, or `-producer-signature-placement` alone
with a Structured Seed reports the same conflict message. `suggest-corrections` has no
`-seed` flag and uses the shorter message
`-structured-seed cannot be combined with explicit feature/alphabet/length flags` (without
`-seed or`); there, `-checksum-version` without `-checksum` reports
`-checksum-version requires -checksum` first. On `encode`/`decode`/`validate`,
`-producer-key` cannot be combined with `-profile-file` (usage error
`-producer-key is not supported with -profile-file`, exit 2); `suggest-corrections` does
not reject this combination and does not verify producer signatures. The same rules apply to the WASI module.

Exit codes and errors:

- `0` — success (including `validate` with a valid code, and `version`/`help`).
- `1` — library/validation failure. `validate` with an `invalid_code` prints
  `{"code":"579d","error":"invalid_code","message":"handyid: ...","valid":false}` to
  stdout; other errors print `{"ok":false,"error":"...","message":"..."}` to stderr.
- `2` — usage error (unknown command, bad flag, extra positional argument), JSON on
  stderr.

Error values include `invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`,
`invalid_code`, `invalid_character`, `checksum_mismatch`, `checksum_not_enabled`,
`unsupported_checksum_base`, `unsupported_checksum_version`, `readability_violation`,
`invalid_readability`, `readability_capacity`, `invalid_structured_seed`,
`structured_seed_options_conflict`, `cryptographic_seed_required`, `signature_not_enabled`,
`id_signature_key_required`, `id_signature_verification_failed`,
`invalid_id_signature_key`, `invalid_id_signature_length`,
`invalid_id_signature_placement`, `capacity_overflow`, `usage`, and `error` (generic
fallback), plus Structured Seed/profile/Ed25519 helper codes such as `invalid_master_seed`,
`trusted_public_key_required`, `signature_verification_failed`, `invalid_private_key`,
`invalid_public_key`, `profile_required`, `unknown_key_id`, and `invalid_profile`. `decode` and `validate` emit both `slot` (JSON number) and `slot_text` (decimal
string). JavaScript callers should use `slot_text` for slots above `2^53`; JSON numbers
are convenient for Go, Python, shell, and `jq` users. `version` prints `name`,
`format_version`, `go_version`, and `build_version`.

## Verifying everything

```bash
go test -race -cover ./...
./scripts/build-dist.sh
./scripts/test-bindings.sh
```

`scripts/test-bindings.sh` runs the available tests against the host C shared library in
`dist/c/<os>-<arch>/` (produce `dist/` with `scripts/build-dist.sh`, or set up the host
artifact from CI):

- Python parity (`python3 bindings/python/test_handyid.py`);
- JavaScript/WASM parity (`node bindings/js/test_handyid.mjs`) and lite validator test
  (`node bindings/js/test_validate_lite.mjs`);
- WASI CLI smoke test (`node bindings/js/test_wasi.mjs`);
- TypeScript type check (`npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json`)
  and `node bindings/js/example.ts` (Node 22.18+ for direct TypeScript execution);
- C example (`bindings/c/example.c`);
- C++ vector test and example (`bindings/cpp/test_vectors.cpp`,
  `bindings/cpp/example.cpp`);
- Java test (`bindings/java/test/HandyIDTest.java`, JDK 22+);
- C# test (`bindings/csharp/tests/HandyId.Tests.csproj`, .NET 8 SDK).

Any failing test exits non-zero. Every
golden-vector parity test loads the same
[`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json) (whose 64-bit
slots are decimal strings to avoid JavaScript precision loss), so a mismatch in any
language fails against the frozen format v1 contract. Enhanced fixed-seed vectors
(seeds `42`, `handyid-example-a`, `ai18n`), Enhanced width capacities, and validation cases
(Basic/checksum/Enhanced valid and invalid plus error kinds) are recorded in
[`testdata/format_v1_feature_vectors.json`](../testdata/format_v1_feature_vectors.json);
they are consumed by the Go feature-vector tests, and the JS lite validator implements
matching validation rules with the same frozen checksum v1 table (not every binding loads
this feature-vector file).

## Notes on rebuilds and releases

- Artifacts are built from the Go source in this repository by `scripts/build-dist.sh`
  and published by GitHub Actions; the repository is the source of truth. `dist/` is
  gitignored and locally built binaries are not committed or shipped.
- `.github/workflows/ci.yml` runs Go vet/tests, a short fuzz pass, distribution builds,
  and the full cross-language binding suite (Python, JavaScript/WASI, TypeScript, C,
  C++, Java, C#) on Linux, plus a Go compatibility matrix covering every minor release from Go 1.18 through
  Go 1.27 and the latest stable release.
- `.github/workflows/release.yml` runs on `v*` tags (or manual dispatch; `dry_run: true`
  runs tests and builds without publishing). It runs the Go tests, race tests, fuzz
  pass, and cross-language binding tests, then publishes GitHub Release assets as
  **clearly named per-language/per-platform zips**:
  - `handyid-cli-<version>-<os>-<arch>.zip` (binary + English/Chinese README; darwin/linux/windows × amd64/arm64)
  - `handyid-c-<version>-<os>-<arch>.zip` (shared library + header + English/Chinese README; Linux
    amd64/arm64, macOS arm64/amd64, Windows amd64)
  - `handyid-cpp-<version>.zip` (C++ header wrapper + C header + example + English/Chinese README)
  - `handyid-csharp-<version>.zip` (C# source + tests + English/Chinese README)
  - `handyid-python-<version>-<wheel-platform>.zip` (contains the `.whl` + English/Chinese README)
  - `handyid-java-<version>.zip` (contains `handyid.jar` + English/Chinese README)
  - `handyid-js-wasm-<version>.zip` (npm-installable JS/TS/WASM package)
  - `handyid-wasi-<version>.zip` (contains WASI module + English/Chinese README)
  - `handyid-npm-<version>.zip` (contains the npm tarball)
  - plus `SHA256SUMS` and `BUILD-INFO.txt`.
  Automatic PyPI/npm publishing uses the raw `.whl` wheels and npm package/tarball
  (required native package formats), not the release zips; npm publishing runs when
  `NPM_TOKEN` is configured, and PyPI publishing uses `PYPI_API_TOKEN` when present or
  falls back to PyPI Trusted Publisher (OIDC).
- Local builds are permitted for development/testing but must clean up `dist/` and other
  generated artifacts before committing.
- For new platforms, add the target to `CLI_TARGETS` (pure Go) or build the C shared
  library on that platform with `CGO_ENABLED=1 go build -buildmode=c-shared -o ... ./cmd/cshared`.
- The Java jar is built only when `javac --release 22` is available; C# is built from
  source by the consumer's .NET SDK. Both still require the matching C shared library at
  runtime.

