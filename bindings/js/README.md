English | [简体中文](README.zh-CN.md)

# handyID

**Short, unambiguous, human-friendly IDs for JavaScript and TypeScript — powered by a
Go-compiled WebAssembly core.**

```bash
npm install handyid
```

`handyid` generates deterministic, reversible short identifiers that people can read,
write, copy, dictate, and re-enter with fewer mistakes. It is built for real-world
handwritten flows — device labels, farm records, takeaway tickets, clothing labels,
delivery and inspection slips, maintenance logs — where long UUIDs and look-alike
characters cause human errors.

The core is written in Go and compiled to WebAssembly, so this package gives you the
same fast, collision-free implementation as the Go library, with **no Go toolchain
required**, **no runtime dependencies**, and **TypeScript types included**.

- **Fast Go-compiled core** — default features use a deterministic 4-round Feistel permutation over a look-alike-free alphabet; `cryptographic: true` switches to FF1/AES-256 + Cycle Walking. No hashing, salt, collision retry, or runtime randomness.
- **Exact reversal** — `decode` recovers the original 1-based slot without a database.
- **Human-error-safe defaults** — default alphabet `3457DFHJPRTaefhjnrty` excludes
  confusing glyphs and case pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`,
  `S/s`, `U/u`, `V/v`, `K/k`).
- **Customizable** — pass your own alphabet and length bounds (`1..32`, int64-safe).
- **Cross-language compatible** — verified against the same frozen golden vectors as
  Go, Python, Java, C#, C/C++, CLI, and WASI.
- **Optional Cryptographic mode** — with `cryptographic: true` and a high-entropy
  Structured Seed, IDs use a keyed NIST SP 800-38G FF1 (AES-256) + Cycle Walking
  permutation and can serve as opaque token-style identifiers when the domain is large
  enough and the application implements authorization, expiry/revocation, and key
  rotation.
- **Safe for manual entry** — invalid codes throw an error naming the allowed alphabet
  and length range so users can spot a misread character.
- **Synchronous lite validator** — `handyid/validate` validates default-alphabet Basic,
  checksum, and Enhanced codes in pure JavaScript with no WebAssembly or dependencies;
  it includes normalized helpers for surrounding whitespace and boolean `valid*`
  functions that return `false` for non-string values; ideal for browser form checks.
- **Plain seed helper** — `generatePlainSeed()` returns 32 lowercase hex characters from
  16 random bytes for Basic namespace randomization (not a secret).

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten and spoken IDs fail.** Device labels, farm records, takeaway tickets,
  clothing labels, delivery slips, and inspection logs are copied by people;
  `0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`, and case pairs (`K/k`) are easily confused.
- **Errors stay silent.** A mistyped character may still look like a valid code; the
  mismatch surfaces only later when a device, order, or record cannot be matched.
- **Browser and edge workloads are offline.** A tablet or kiosk in the field may have no
  database connection to resolve an ID.
- **Front-end/back-end drift.** Reimplementing ID logic in JavaScript while the backend
  uses Go (or another language) produces codes that do not validate across components.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes that are safe to print,
  dictate, and type.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- The same Go-compiled behavior in browsers and Node.js: a WASM core with no runtime
  dependencies and no Go toolchain required by consumers.
- Exact 64-bit slot handling (`bigint`/decimal strings) and validation errors that list
  the allowed alphabet and length range.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** use `validate(seed, input, { trim: true })`; catch `HandyIDError` and
  show `error.message` (which lists allowed characters) so the user can correct a typo.
- **Keep seeds per component:** in Basic and Enhanced modes the seed is a namespace/permutation parameter, not a secret — choose a stable, memorable string per component; high entropy and secrecy matter only for Cryptographic mode. Seed mapping is namespace-based, not an authenticated binding: a code from another seed decodes to another slot. To reject such codes, use the optional short producer signature via the Go API or CLI with a distinct key per seed/component (the JS wrapper has no producer-signature API; see [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
- **Cross-language consistency:** the same seed and format work in Go, Python, Java, C#,
  C/C++, CLI, and WASI, verified by shared golden vectors.

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

// Create: slot 1 with seed "42" -> "y4PR" (print on the label).
const code = handyid.encode("42", 1); // "y4PR" (string)

// Manual entry later: trim, validate, and show allowed characters on errors.
try {
  const checked = handyid.validate("42", "  y4PR\n", { trim: true });
  // { code: "y4PR", slot: 1n, valid: true } (object)
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.message); // string (lists allowed alphabet)
}
```

## Why is it fast? (Go-compiled WebAssembly)

The identifier arithmetic is **not** implemented in JavaScript. The core is written in
Go and compiled to WebAssembly (`handyid-js.wasm`), bundled in this package:

- the default Feistel permutation (or cryptographic FF1/AES-256 permutation), SHA-256-derived alphabet shuffle, validation and inverse run
  as compiled WebAssembly code — far faster than pure-JS string/loop implementations and
  free of JS engine JIT warm-up surprises;
- the same Go implementation and golden vectors are shared with the Go, Python, Java,
  C#, C/C++, CLI and WASI versions, so behavior and performance stay consistent;
- slots cross the JS boundary as decimal strings and are returned as a `bigint`, so 64-bit
  slots stay exact while the hot path remains a single WASM call;
- no Go toolchain or npm dependency is required at runtime — the compiled WASM and
  `wasm_exec.js` runtime are included in the package.

## Requirements

- Node.js **18+** (ESM) or a modern browser with WebAssembly
- TypeScript 4.7+ (NodeNext module resolution) if you use TypeScript

Each release supports Node.js 18+ and modern WebAssembly-capable browsers; for older
runtimes, build or adapt from source: https://github.com/FachengG/handyid.

## Quick start

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

const code = handyid.encode("42", 1); // "y4PR" (string)
const slot = handyid.decode("42", code); // 1n (bigint)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true } (object)

console.log(handyid.valid("42", "Hae3")); // true (boolean)
console.log(handyid.alphabet("42")); // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.normalize(" 57DF\n")); // "57DF" (string)
console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(String(handyid.totalSlots())); // "4311578947360000" (string)
```

### TypeScript

```ts
import { loadHandyID, HandyIDError, type HandyID } from "handyid";

const handyid: HandyID = await loadHandyID();
const code: string = handyid.encode("42", 42); // "JaD3" (string)
const slot: bigint = handyid.decode("42", code); // 42n (bigint)
```

### Browser

The library makes no network requests. Load `handyid-js.wasm` with your application's
asset loader (or your own request) and pass the resulting bytes as `wasmBytes`.
`wasm_exec.js` is imported from the package by default; `wasmExecURL` can override its
location, and `wasmURL` is only used for Node.js file loading:

```js
const wasmResponse = await fetch("/wasm/handyid-js.wasm");
const wasmBytes = new Uint8Array(await wasmResponse.arrayBuffer());
const handyid = await loadHandyID({
  wasmBytes,
  // optional: wasmExecURL: "/wasm/wasm_exec.js",
});
```

Only one initialized WASM instance is cached per ES module instance. Passing bytes
explicitly keeps the wrapper free of network primitives (`fetch`, XHR, WebSocket); this
least-privilege choice reduces the vulnerability surface and avoids network-access
capability flags from package security scanners.

For synchronous seedless validation of default-alphabet Basic, checksum, and Enhanced
codes in the browser, import the pure-JavaScript `handyid/validate` subpath instead of
loading WebAssembly — see [Synchronous validation with `handyid/validate`](#synchronous-validation-with-handyidvalidate).

## Features

The core format is deterministic format v1 identifiers; the optional features below are disabled by default:

Basic mode: the seed is a namespace/permutation parameter, not a secret — choose a stable, memorable string (for example `"42"` or `"my-app"`). High entropy and secrecy matter only for Cryptographic mode. Use `handyid.inspectSeed("42")` for seed metadata; the JavaScript and Python bindings expose no plain-only strict validator equivalent to Go's `ValidatePlainSeed`/`NewPlainChecked`.

Checksum mode: `handyid.encodeWithFeatures(seed, slot, undefined, { checksum: true })` appends a checksum character; one character of the configured total length is reserved for the checksum (for example total 5–13 leaves 4–12 data characters).

Enhanced mode: `handyid.encodeWithFeatures(seed, slot, undefined, { enhanced: true })` enables checksum plus the readability rule that forbids adjacent identical characters.

Cryptographic mode: `handyid.structureSeed(masterHex, undefined, { cryptographic: true })`, then `handyid.seedEncode(structuredSeed, slot)` / `seedDecode`; passing a legacy seed to `seedEncode`/`seedDecode` throws `invalid_structured_seed`, whereas `encodeWithFeatures`/`decodeWithFeatures` with `{ cryptographic: true }` and a legacy seed throws `cryptographic_seed_required`. Slots are permuted across the full legal-ID rank domain, so outputs are predominantly at the configured maximum length (default 4–12: about 95% are 12 characters).

Plain seed helper: `handyid.generatePlainSeed()` synchronously returns 32 lowercase hexadecimal characters from 16 random bytes for Basic namespace randomization; it is not a secret key.

Seedless validation: `handyid/validate` validates default-alphabet Basic, checksum, and Enhanced codes synchronously without WebAssembly, including normalized variants that trim surrounding whitespace; see [Synchronous validation with `handyid/validate`](#synchronous-validation-with-handyidvalidate).

### Short ID feature examples

All examples below are real outputs for slot `1`. Long literals are assigned to variables on their own line first.

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();

// Basic short ID: "y4PR"
const basic = handyid.encode("42", 1); // "y4PR" (string)
const basicSlot = handyid.decode("42", basic); // 1n (bigint)

// Checksum only, default bounds 4..12 total: "43R" + checksum "a"
const checksumCode = handyid.encodeWithFeatures("42", 1, undefined, { checksum: true }); // "43Ra" (string)
const checksumSlot = handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true }); // 1n (bigint)

// Checksum only, minLength 5 / maxLength 13 so the data part matches the basic 4-char ID: "y4PR" + checksum "f"
const alignedBounds = { checksum: true, minLength: 5, maxLength: 13 };
const alignedCode = handyid.encodeWithFeatures("42", 1, undefined, alignedBounds); // "y4PRf" (string)
const alignedSlot = handyid.decodeWithFeatures("42", alignedCode, undefined, alignedBounds); // 1n (bigint)

// Enhanced (checksum + no adjacent identical characters), seed "42", slot 1: "r4JF" (4 chars: 3 data + checksum)
const enhancedCode = handyid.encodeWithFeatures("42", 1, undefined, { enhanced: true }); // "r4JF" (string)
const enhancedSlot = handyid.decodeWithFeatures("42", enhancedCode, undefined, { enhanced: true }); // 1n (bigint)

// Enhanced with another stable seed, slot 1: "Rrf5"
const seed = "my-app";
const otherSeedEnhanced = handyid.encodeWithFeatures(seed, 1, undefined, { enhanced: true }); // "Rrf5" (string)
if (handyid.decodeWithFeatures(seed, otherSeedEnhanced, undefined, { enhanced: true }) !== 1n) {
  throw new Error("round-trip failed");
}
if (handyid.suggestCorrections(otherSeedEnhanced, undefined, { enhanced: true }).status !== "VALID") {
  throw new Error("expected valid code");
}

// Cryptographic mode: Structured Seed from a master value
const master = "000102030405060708090a0b0c0d0e0f";
const cryptoSeed = handyid.structureSeed(master, undefined, { cryptographic: true });
const cryptoCode = handyid.seedEncode(cryptoSeed, 1n); // "PTPHtneHR3j3" (string)
if (handyid.seedDecode(cryptoSeed, cryptoCode) !== 1n) {
  throw new Error("cryptographic round-trip failed");
}

// Structured seed with Ed25519 signature
const keys = handyid.seedKeygen();
const structuredInput = "0123456789abcdef";
const structured = handyid.structureSeed(structuredInput, undefined, { enhanced: true });
const signed = handyid.seedSign(structured, keys.private_key, "device-key");
if (handyid.seedVerify(signed, keys.public_key).state !== "valid") {
  throw new Error("signature verification failed");
}
if (handyid.seedDecode(signed, handyid.seedEncode(signed, 42n)) !== 42n) {
  throw new Error("structured seed recovery failed");
}
```

### Short ID layouts across languages

The JS wrapper supports the basic, checksum, and Enhanced layouts directly. The 4-character
producer signature tag layouts (`y4PRT3TD`, `y4PRfT3TD`, `y4PRT3TDf`) are provided by the
Go API and CLI (using the shared demo key `KEY=AAECAwQFBgcICQoLDA0ODw`, base64url),
not by the JS wrapper; the JS wrapper has no producer-signature-tag API. The same seed and
options produce the same IDs in every language.

| Layout | Seed | Code | Produced by |
| --- | --- | --- | --- |
| Basic | `"42"` | `y4PR` | JS `encode` |
| Checksum, default bounds 4–12 total | `"42"` | `43Ra` | JS `encodeWithFeatures(..., { checksum: true })` |
| Checksum aligned, min 5 / max 13 | `"42"` | `y4PRf` | JS `encodeWithFeatures(..., { checksum: true, minLength: 5, maxLength: 13 })` |
| Enhanced | `"42"` | `r4JF` | JS `encodeWithFeatures(..., { enhanced: true })` |
| Enhanced, another stable seed | `"my-app"` | `Rrf5` | JS `encodeWithFeatures(..., { enhanced: true })` |
| Producer signature only (4-char tag) | `"42"` | `y4PRT3TD` | Go API / CLI (`-producer-key "$KEY"`) |
| Checksum + producer signature (`after_checksum`), min 5 / max 13 | `"42"` | `y4PRfT3TD` | Go API / CLI |
| Producer signature + checksum (`before_checksum`), min 5 / max 13 | `"42"` | `y4PRT3TDf` | Go API / CLI |

Seedless format validation for default-alphabet Basic, checksum, and Enhanced codes is available synchronously from `handyid/validate`: `validCode("y4PR")`, `validCode("43Ra", { checksum: true })`, `validCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 })`, and `validEnhancedCode("r4JF")` return `true`, while `validEnhancedCode("3337")` returns `false`. Use `validCodeNormalized`/`validEnhancedCodeNormalized` when input may carry surrounding whitespace; boolean `valid*` functions accept any value and return `false` for non-strings. The main WASM binding exposes the same checks through `handyid.validateCode`/`handyid.validCode`.

### Capacity and `totalSlots()` with feature options

`handyid.totalSlots(alphabet?, options?)` only accepts an alphabet and length bounds
(`LengthOptions`). It returns the plain V1 capacity as a `bigint` and ignores feature
settings such as `checksum`, `readability`, or `enhanced`. For feature-aware capacity, use
`handyid.capacityForOptions(alphabet?, options?)` (also a `bigint`). When capacity
exceeds int64, the core returns it as two signed int64 halves (High/Low);
`capacityForOptions` reconstructs them into a single JS `bigint`, so callers still
receive one `bigint` value.

Enabling adjacent-identical-character checking (Enhanced mode or readability with
`readability: true, maxConsecutiveSame: 1`) shrinks the number of valid IDs at **every** length, so each
length segment fills up ("consumes") much faster and IDs move to longer lengths sooner;
the total capacity for the same length range is much smaller. For the default base-20
alphabet, a data string with no adjacent identical characters has about 19 choices per
extra character instead of 20, and with a checksum the checksum character must also
differ from its neighbor. With the checksum feature enabled, one character of the
configured **total** length is reserved for the checksum (a total length of 4 has only 3
data characters). Enhanced's total `16024522975128986079` is larger than plain 4–12
only because Enhanced defaults to `maxLength` 16 instead of 12; restricted to 4–12,
Enhanced capacity is `122961936936618`.

| Configuration (default alphabet, base 20) | Valid slots (`bigint`) |
| --- | --- |
| Plain V1, length 4–12 (`totalSlots()`) | `4311578947360000` |
| Checksum feature, length 4–12 total | `215578947368000` |
| Readability only (`readability: true, maxConsecutiveSame: 1`, no checksum), 4–12 | `2459238798954780` |
| Enhanced (`enhanced: true`, 4–16 total) | `16024522975128986079` |
| Enhanced restricted to 4–12 total | `122961936936618` |

Per-length comparison (same configuration restricted to a single length):

| Length | Plain V1 | Enhanced |
| --- | ---: | ---: |
| 4 | `160000` | `6840` |
| 5 | `3200000` | `130321` |
| 12 | `4096000000000000` | `116490256415280` |

```js
const bounds5to13 = { minLength: 5, maxLength: 13 };

console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(handyid.totalSlots(undefined, bounds5to13)); // 86231578947200000n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true })); // 215578947368000n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true, minLength: 5, maxLength: 13 })); // 4311578947360000n (bigint)
console.log(handyid.capacityForOptions(undefined, { readability: true, maxConsecutiveSame: 1 })); // 2459238798954780n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true })); // 16024522975128986079n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 12 })); // 122961936936618n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 4 })); // 6840n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 5, maxLength: 5 })); // 130321n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 12, maxLength: 12 })); // 116490256415280n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 4, maxLength: 4 })); // 160000n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 5, maxLength: 5 })); // 3200000n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 12, maxLength: 12 })); // 4096000000000000n (bigint)
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/js/README.md

The following optional features are disabled by default:

- `encodeWithFeatures(seed, slot, alphabet, options)`, `decodeWithFeatures(seed, code, alphabet, options)`, `alphabetWithFeatures(...)`, `capacityForOptions(alphabet, options)` (returns `bigint`; >int64 capacity uses two-int64 assembly)
- `validateCode`, `validCode`, `validateChecksum`, `suggestCorrections(input, alphabet, options)` (explicit, returns all candidates)
- `options`: `{ enhanced, cryptographic, checksum, checksumVersion, readability, maxConsecutiveSame, maxOccurrences, forbiddenPatterns, checkChecksumBoundary, expectedLength, includeNonAdjacent }` (`expectedLength` and `includeNonAdjacent` apply to `suggestCorrections`)
- Profiles: `profileActiveKeyID(path)`, `profileEncode(path, keyID, slot)`, `profileDecode(path, keyID, formatVersion, code)`
- Structured Seeds: `structureSeed(master, alphabet, options)`, `generateSeed(alphabet, options)`, `migrateLegacySeed(legacy, alphabet, options)`, `inspectSeed(value)`, `seedEncode`, `seedDecode`, `seedValidate`
- Optional Ed25519: `seedKeygen()`, `seedSign(seed, privateKey, keyID)`, `seedVerify(seed, publicKey)` returning explicit states, `seedRemoveSignature(seed)`

Plain seed helper: `generatePlainSeed()` (synchronous, 32 lowercase hex characters from 16 random bytes; Basic namespace randomization, not a secret).

Full details: [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).

## API

`loadHandyID(options?)` loads and initializes the module, then returns a frozen,
synchronous API.

### `handyid.encode(seed, slot, alphabet?, options?)`

Encode a 1-based slot to a code, always returned as a `string`.

- `slot`: `bigint`, safe integer `number`, or decimal string. For example `1` (a
  `number`) and `"1"` (a decimal string) encode slot 1. Number slots above
  `Number.MAX_SAFE_INTEGER` (`9,007,199,254,740,991`) throw `RangeError`; use a
  `bigint` or a decimal string for exact 64-bit slots.
- `alphabet?: string`: optional custom alphabet (omit / `""` / `undefined` for default).
- `options?: { minLength?: number; maxLength?: number }`: optional custom length bounds
  (omit or `0` for defaults 4 and 12).

### `handyid.decode(seed, code, alphabet?, options?)`

Reverse a code to its 1-based slot as a `bigint` (for example `1`). Does not trim
whitespace. Use `String(slot)` to get a plain decimal string such as `"1"`.

### `handyid.validate(seed, input, options?)`

Validate and reverse input. Returns `{ code, slot: bigint, valid: true }`. The `slot`
field is a `bigint` (for example `1`) and `code` is a `string`.

Options: `{ trim?: boolean; alphabet?: string; minLength?: number; maxLength?: number }`.
With `trim: true`, surrounding whitespace is removed first (case is preserved).

### `handyid.valid(seed, input, options?)`

Boolean form of `validate`. Returns `false` for `invalid_code`; other configuration
errors still throw.

### `handyid.alphabet(seed, alphabet?, options?)`

Returns the seed-shuffled alphabet for the configured alphabet and length bounds.

### `handyid.totalSlots(alphabet?, options?)`

Computes the number of addressable 1-based slots for a configuration without creating
a generator. Returns a `bigint`. It only accepts an alphabet and length bounds
(`minLength`/`maxLength`); it does not know about feature settings. When checksum,
readability, or Enhanced mode is enabled, use `capacityForOptions` instead — see
[Capacity and `totalSlots()` with feature options](#capacity-and-totalslots-with-feature-options).

### `handyid.capacityForOptions(alphabet?, options?)`

Returns the number of valid 1-based slots (`bigint`) for a feature configuration
(`checksum`, `readability` with `maxConsecutiveSame`, `enhanced`, and length bounds). Capacities
above `Number.MAX_SAFE_INTEGER` stay exact, and values above int64 use a two-int64
assembly.

### `handyid.generatePlainSeed()`

Synchronously generates a plain seed: a 32-character lowercase hexadecimal `string` from 16 random bytes using `globalThis.crypto.getRandomValues`. Intended for Basic namespace randomization (use a stable, memorable seed when reproducibility matters); it is **not a secret key**. Throws `HandyIDError` with code `runtime_error` if `globalThis.crypto.getRandomValues` is unavailable.

```js
const plainSeed = handyid.generatePlainSeed();
console.log(plainSeed.length); // 32 (number)
console.log(/^[0-9a-f]{32}$/.test(plainSeed)); // true (boolean)
```

### `handyid.inspectSeed(value)`

Returns seed metadata for a plain (legacy) or Structured Seed:

```js
console.log(handyid.inspectSeed("42")); // { encoding: "v1", kind: "legacy", legacy: true } (object)
```

A blank value throws `HandyIDError` with code `invalid_seed`. The JavaScript and Python bindings expose no plain-only strict validator equivalent to Go's `ValidatePlainSeed`/`NewPlainChecked`; `inspectSeed` only reports metadata and does not enforce a profile. Validate seeds in application code or use the Go API when Structured Seed shapes must be rejected.

### `handyid.normalize(input)`

Returns a `string`: trims surrounding Unicode whitespace only; case is preserved; does not validate.

### Constants

`handyid.constants` exposes the default format metadata:

```js
{
  formatVersion: 1,            // number
  minLength: 4,                // number
  maxLength: 12,               // number
  totalSlots: 4311578947360000n, // bigint
  baseAlphabet: "3457DFHJPRTaefhjnrty", // string
  checksumDefaultVersion: 1,   // number
  checksumWidth: 1             // number
}
```

`totalSlots` is a `bigint`; `String(handyid.constants.totalSlots)` is `"4311578947360000"`.

## Default format and constants

```js
const handyid = await loadHandyID();

console.log(handyid.constants);
// {
//   formatVersion: 1,
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   baseAlphabet: "3457DFHJPRTaefhjnrty",
//   checksumDefaultVersion: 1,
//   checksumWidth: 1
// } (object)

console.log(handyid.alphabet("42"));      // "n7RehD3arPTFt54fyHjJ" (string; shuffled default)
console.log(handyid.encode("42", 1));     // "y4PR" (string)
console.log(handyid.encode("42", 42));    // "JaD3" (string)
console.log(handyid.encode("42", 160000)); // "fDjP" (string; last 4-character slot)
console.log(handyid.encode("42", 160001)); // "y4hPR" (string; first 5-character slot)
const lastSlot = 4311578947360000n;
console.log(handyid.encode("42", lastSlot)); // "TtaTfDy5eejP" (string; last slot)
console.log(String(handyid.constants.totalSlots)); // "4311578947360000" (string)
```

## Custom alphabets and length bounds

The alphabet and 4–12 length bounds are defaults, not hard limits. Capacity is always
computed from the configured alphabet and length bounds.

### Custom alphabets

```js
// Hexadecimal alphabet
const hex = "0123456789ABCDEF";
console.log(handyid.alphabet("42", hex));       // "46213DCBA87590EF" (string)
console.log(handyid.encode("42", 1, hex));      // "6E3C" (string)
console.log(handyid.encode("42", 42, hex));     // "3137" (string)
console.log(handyid.decode("42", "3137", hex)); // 42n (bigint)
const lastHexSlot = 300239975153664n;
console.log(handyid.encode("42", lastHexSlot, hex)); // "C52F865344E6" (string; last slot)
console.log(handyid.totalSlots(hex));           // 300239975153664n (bigint)

// Binary alphabet
const binary = "01";
const lastBinarySlot = 8176n;
console.log(handyid.encode("42", 42, binary));    // "11111" (string)
console.log(handyid.encode("42", lastBinarySlot, binary)); // "010001100001" (string; last slot)
console.log(handyid.decode("42", "11111", binary)); // 42n (bigint)
console.log(handyid.totalSlots(binary));          // 8176n (bigint)

// Uppercase alphabet without look-alike glyphs (24 characters)
const upper = "ABCDEFGHJKLMNPQRSTUVWXYZ";
console.log(handyid.alphabet("42", upper));     // "TPDLJERYSCZVUNKFQWMBAGXH" (string)
console.log(handyid.encode("42", 42, upper));   // "NVQZ" (string)
console.log(handyid.totalSlots(upper));         // 38108188628914176n (bigint)

// Digits alphabet (base 10)
const digits = "0123456789";
console.log(handyid.encode("42", 42, digits)); // "2830" (string)
console.log(handyid.totalSlots(digits));       // 1111111110000n (bigint)
```

### Custom length bounds

`minLength` and `maxLength` default to 4 and 12. Omit them or pass `0` for the default;
custom bounds must satisfy `1 <= minLength <= maxLength <= 32` and keep capacity and
round arithmetic inside int64.

```js
const hex = "0123456789ABCDEF";
const binary = "01";

// Default alphabet with 2..4 character codes
const opts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, undefined, opts));   // "4R" (string)
console.log(handyid.encode("42", 42, undefined, opts));  // "54" (string)
console.log(handyid.encode("42", 400, undefined, opts)); // "DP" (string; last 2-char)
console.log(handyid.encode("42", 401, undefined, opts)); // "43R" (string; first 3-char)
console.log(handyid.encode("42", 168400, undefined, opts)); // "fDjP" (string; last slot)
console.log(handyid.totalSlots(undefined, opts));       // 168400n (bigint)
console.log(handyid.validate("42", "  4R ", { ...opts, trim: true }));
// { code: "4R", slot: 1n, valid: true } (object)

// Default bounds reject the short code and explain the allowed range
try {
  handyid.decode("42", "4R");
} catch (error) {
  console.log(error instanceof HandyIDError && error.code === "invalid_code"); // true (boolean)
  console.log(error.message.includes("4..12")); // true (boolean)
}

// Combine custom alphabet + custom length bounds
const hexOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, hex, hexOpts));    // "EC" (string)
console.log(handyid.encode("42", 42, hex, hexOpts));   // "DC" (string)
console.log(handyid.encode("42", 256, hex, hexOpts));  // "66" (string; last 2-char)
console.log(handyid.encode("42", 257, hex, hexOpts));  // "EBC" (string; first 3-char)
console.log(handyid.encode("42", 69888, hex, hexOpts)); // "86E6" (string; last slot)
console.log(handyid.totalSlots(hex, hexOpts));         // 69888n (bigint)

// Binary alphabet with a short range
const binOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, binary, binOpts));  // "00" (string)
console.log(handyid.encode("42", 4, binary, binOpts));  // "11" (string)
console.log(handyid.encode("42", 28, binary, binOpts)); // "0101" (string; last slot)
console.log(handyid.totalSlots(binary, binOpts));       // 28n (bigint)

// One-character minimum with a bounded maximum
const wideOpts = { minLength: 1, maxLength: 6 };
console.log(handyid.encode("42", 1, hex, wideOpts));      // "D" (string)
console.log(handyid.encode("42", 42, hex, wideOpts));     // "DB" (string)
console.log(handyid.totalSlots(hex, wideOpts));           // 17895696n (bigint)

// Invalid configuration examples
try {
  handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 });
} catch (error) {
  console.log(error.code); // "invalid_length" (string)
}
try {
  handyid.encode("42", 1, undefined, { minLength: 4, maxLength: 15 });
} catch (error) {
  console.log(error.code); // "invalid_length" (string)
}
try {
  handyid.encode("42", 1, "aab");
} catch (error) {
  console.log(error.code); // "invalid_alphabet" (string)
}
```

Rules:

- Alphabet: at least 2 unique printable ASCII characters (`0x21..0x7E`), no spaces.
  Pass the **raw** alphabet; the library shuffles it per seed.
- Lengths: `1 <= minLength <= maxLength <= 32`, and the capacity and Feistel round
  arithmetic must fit in `int64` (otherwise `invalid_length` / `invalid_alphabet`).
- The seed, alphabet, and length bounds are part of the deployed format — persist all
  three with stored IDs.

**Cross-seed behavior:** seed mapping is namespace-based, not an authenticated binding; a
well-formed code from another seed decodes to a different slot under the current seed, and
format or checksum validation does not establish seed provenance. Route codes by component
context and keep seeds stable. If you must reject codes from another component/seed, use
the optional short producer signature with a distinct producer key per seed/component
(wrong-key or tampered tags fail with `id_signature_verification_failed`); the checksum is
seed-independent, and sharing one key across seeds still verifies a wrong-seed code and
decodes it to another slot. The JS wrapper does not expose the producer-signature API—use
the Go API (`Options.Signature`, `SignSlot`/`VerifySignedID`) or CLI (`-producer-key`). A
4-character tag is a lightweight online check; offline verification needs at least 128 bits
of tag entropy (30 characters at base 20) or Ed25519-signed Structured Seeds with a trusted
public key for seed provenance. See [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

## Error handling

Errors throw `HandyIDError` with a `code` property:

```js
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError && error.code === "invalid_code") {
    console.error(error.message);
    // "handyid: invalid identifier code: character '9' at position 3 is not in the
    // alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)" (string)
  }
}
```

Error codes: `invalid_seed`, `invalid_structured_seed`, `invalid_alphabet`, `invalid_length`,
`exhausted`, `invalid_code`, `invalid_slot`, `cryptographic_seed_required`,
`cryptographic_domain`, `unsupported_cryptographic_suite`, `capacity_overflow`,
`internal`, `runtime_error`.

`unsupported_lite_option` is a `ValidationError` code from `handyid/validate` only, not a
`HandyIDError` code.

Passing a legacy seed to `seedEncode`/`seedDecode` throws `invalid_structured_seed`;
passing a legacy seed to `encodeWithFeatures`/`decodeWithFeatures` with
`{ cryptographic: true }` throws `cryptographic_seed_required`. The synchronous
`handyid/validate` subpath throws `ValidationError` (not `HandyIDError`) with its own
`code` values; see the next section.

## Synchronous validation with `handyid/validate`

`handyid/validate` is a pure-JavaScript ESM subpath (synchronous, no WebAssembly, no dependencies) for validating format v1 codes against the default alphabet `3457DFHJPRTaefhjnrty` (base 20). Import it independently of `loadHandyID()`:

```js
import {
  ALPHABET,
  BASIC_MAX_LENGTH,
  BASIC_MIN_LENGTH,
  CHECKSUM_VERSION,
  ENHANCED_MAX_LENGTH,
  ENHANCED_MIN_LENGTH,
  MAX_LENGTH,
  MIN_LENGTH,
  ValidationError,
  normalizeCode,
  validCode,
  validCodeNormalized,
  validEnhancedCode,
  validEnhancedCodeNormalized,
  validateCode,
  validateCodeNormalized,
  validateEnhancedCode,
  validateEnhancedCodeNormalized,
} from "handyid/validate";
```

Exports:

- `validateCode(code, options?)` — validates and returns the same result shape as the main binding's `handyid.validateCode`: `{ valid: true, code, data, checksum, checksumOk, readabilityOk, length, dataLength, checksumVersion }`. Throws `ValidationError` (with `.code`, `.valid === false`, and optional `.result`, `.position`, `.character`, `.characterRune`, `.allowedAlphabet`, `.maxConsecutiveSame`, `.minLength`, `.maxLength`, `.checksumVersion`) on failure; throws `TypeError` when `code` is not a string. Does not trim.
- `validCode(code, options?)` — boolean form; returns `false` for code-validation failures (`invalid_length`, `invalid_character`, `checksum_mismatch`, `readability_violation`) and for any non-string `code` value. Configuration and unsupported-option errors still throw.
- `validateCodeNormalized(code, options?)` / `validCodeNormalized(code, options?)` — trim surrounding whitespace with `normalizeCode` first, then behave like `validateCode`/`validCode`. `validateCodeNormalized` throws `TypeError` for non-string `code`; `validCodeNormalized` returns `false` for non-string `code`.
- `validateEnhancedCode(code)` / `validEnhancedCode(code)` — shorthand for the fixed Enhanced profile (`enhanced: true`: checksum v1, no adjacent identical characters across the whole final ID, default total length 4–16). They do not trim; `validEnhancedCode("3337")` is `false`, and non-string values return `false`.
- `validateEnhancedCodeNormalized(code)` / `validEnhancedCodeNormalized(code)` — trim with `normalizeCode` first, then apply the fixed Enhanced profile. `validate*` variants throw `TypeError` for non-string `code`; `valid*` variants return `false` for non-string `code`.
- `normalizeCode(input)` — trims surrounding Unicode whitespace using Go `strings.TrimSpace` semantics and preserves case; does not validate. Throws `TypeError` for non-string input. It trims U+0085 (NEL) but **not** U+FEFF (BOM), the opposite of JavaScript's `String.prototype.trim()` (which trims U+FEFF but not U+0085); call `normalizeCode` or the `*Normalized` functions instead of `input.trim()` when migrating existing validation code.
- Constants: `ALPHABET` — `"3457DFHJPRTaefhjnrty"`; `CHECKSUM_VERSION` — `1`; `MIN_LENGTH` — `4`; `MAX_LENGTH` — `12`; `BASIC_MIN_LENGTH` — `4` (alias of `MIN_LENGTH`); `BASIC_MAX_LENGTH` — `12` (alias of `MAX_LENGTH`); `ENHANCED_MIN_LENGTH` — `4`; `ENHANCED_MAX_LENGTH` — `16`.
- `ValidationError` — error class thrown by `validateCode`/`validateEnhancedCode` (and their `*Normalized` forms) for invalid codes, invalid configuration, and unsupported options. Fields mirror Go `CodeError`: `code`, `valid === false`, optional `result`, `position` (1-based byte position), `character` (first offending raw byte as a string, kept for backward compatibility), `characterRune` (decoded Unicode rune at the offending byte position, falling back to the raw byte character when the bytes are not valid UTF-8), `allowedAlphabet`, `maxConsecutiveSame`, `minLength`/`maxLength` (effective bounds on all code-validation errors), and `checksumVersion` (on checksum errors). All structured details are also exposed on a frozen `.details` object.

Validation checks run in the order length → character → checksum (when enabled) → readability (when enabled) and stop at the first failure. `validateCode`, `validateEnhancedCode`, and their `*Normalized` variants throw `TypeError` for non-string `code` values; `normalizeCode` also throws `TypeError`; boolean `validCode`, `validEnhancedCode`, and their `*Normalized` variants return `false` for non-string values.

Supported option subset:

- **Basic**: default total length 4–12 and default-alphabet membership.
- **Checksum v1** (`checksum: true` or `enhanced: true`): one character of the configured total length is reserved for the checksum; Damm-style check symbol verification. Default total length is 4–12 (4–16 for Enhanced).
- **Readability consecutive-repeat rule**: enabled only when `enhanced: true` or readability is truthy (`readability: true`). When readability is enabled, `maxConsecutiveSame` sets the limit (default 2; `0` also selects 2; `1` forbids any adjacent identical character). Setting `maxConsecutiveSame` alone does not enable readability; readability sub-options (`maxConsecutiveSame`, `maxTotalOccurrencesPerCharacter`, `forbiddenPatterns`, `checkChecksumBoundary`) are ignored while readability is disabled.
- **Enhanced** (`enhanced: true`): checksum v1 plus `maxConsecutiveSame` fixed at 1 across the whole final ID; default total length 4–16.
- Custom `minLength`/`maxLength` bounds within the supported limits.

Unsupported requests throw `ValidationError` with `error.code === "unsupported_lite_option"`: custom alphabets, `cryptographic: true`, and unknown option keys (including `maxOccurrences`; the lite option name is `maxTotalOccurrencesPerCharacter`). When readability is enabled (`enhanced: true` or `readability: true`), `maxTotalOccurrencesPerCharacter > 0`, non-empty `forbiddenPatterns`, and `checkChecksumBoundary` also throw `unsupported_lite_option`; while readability is disabled, those readability sub-options are ignored. Use the main WebAssembly binding (`loadHandyID()`) for custom alphabets, Cryptographic mode, occurrence limits, forbidden patterns, or checksum-boundary options. Producer signature tags are not part of the JavaScript wrapper; they are provided only by the Go API and CLI.

`validateCode`/`validateEnhancedCode` throw `ValidationError` with `code` one of `invalid_length`, `invalid_character`, `checksum_mismatch`, `readability_violation`, `invalid_readability`, `invalid_enhanced_profile`, `unsupported_checksum_version`, or `unsupported_lite_option`.

The JS lite-validator tests read the published `testdata/format_v1_feature_vectors.json` directly (as do the Go tests); other language bindings cover equivalent cases in their own test suites.

```js
const basicOk = validCode("y4PR"); // true (boolean)
const checksumOk = validCode("43Ra", { checksum: true }); // true (boolean)
const alignedOk = validCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }); // true (boolean)
const enhancedOk = validEnhancedCode("r4JF"); // true (boolean)
const badEnhanced = validEnhancedCode("3337"); // false (boolean)
const normalized = normalizeCode(" y4PR "); // "y4PR" (string)
const normalizedOk = validCodeNormalized(" y4PR "); // true (boolean)
const enhancedNormalizedOk = validEnhancedCodeNormalized(" r4JF "); // true (boolean)
const nonStringOk = validEnhancedCode(null); // false (boolean; any non-string value returns false)
const readabilityDisabled = validCode("y4PRR", { maxConsecutiveSame: 1 }); // true (boolean; alone does not enable readability)
const readabilityEnabled = validCode("y4PRR", { readability: true, maxConsecutiveSame: 1 }); // false (boolean)

const aligned = validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 });
// { valid: true, code: "y4PRf", data: "y4PR", checksum: "f", checksumOk: true,
//   readabilityOk: true, length: 5, dataLength: 4, checksumVersion: 1 } (object)

const enhanced = validateEnhancedCode("r4JF");
// { valid: true, code: "r4JF", data: "r4J", checksum: "F", checksumOk: true,
//   readabilityOk: true, length: 4, dataLength: 3, checksumVersion: 1 } (object)

try {
  validateEnhancedCode("3337");
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "readability_violation" (string)
    console.log(error.message);
    // "handyid: readability constraint violated: character '3' repeats more than 1 times consecutively" (string)
    console.log(error.position); // 2 (number)
    console.log(error.character); // "3" (string)
    console.log(error.characterRune); // "3" (string)
    console.log(error.maxConsecutiveSame); // 1 (number)
    console.log(error.minLength); // 4 (number)
    console.log(error.maxLength); // 16 (number)
  }
}

try {
  validateCode("43R4", { checksum: true });
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "checksum_mismatch" (string)
    console.log(error.checksumVersion); // 1 (number)
    console.log(error.minLength, error.maxLength); // 4 12 (number, number)
  }
}

try {
  validateCode("éabc");
} catch (error) {
  if (error instanceof ValidationError) {
    console.log(error.code); // "invalid_character" (string)
    console.log(error.position); // 1 (number)
    console.log(error.character); // "Ã" (string; raw byte at the offending position)
    console.log(error.characterRune); // "é" (string; decoded Unicode rune)
    console.log(error.minLength, error.maxLength); // 4 12 (number, number)
  }
}

try {
  validateCode("y4PR", { cryptographic: true });
} catch (error) {
  console.log(error instanceof ValidationError && error.code === "unsupported_lite_option"); // true (boolean)
}

console.log(ALPHABET); // "3457DFHJPRTaefhjnrty" (string)
console.log(CHECKSUM_VERSION); // 1 (number)
console.log(MIN_LENGTH, MAX_LENGTH); // 4 12 (number, number)
console.log(BASIC_MIN_LENGTH, BASIC_MAX_LENGTH); // 4 12 (number, number)
console.log(ENHANCED_MIN_LENGTH, ENHANCED_MAX_LENGTH); // 4 16 (number, number)
```

Minimal ESM/browser example and an any-value helper for frontend input:

```js
import {
  ALPHABET,
  normalizeCode,
  validEnhancedCode,
  validEnhancedCodeNormalized,
} from "handyid/validate";

const cleaned = normalizeCode(" r4JF "); // "r4JF" (string; Go TrimSpace semantics)
console.log(ALPHABET); // "3457DFHJPRTaefhjnrty" (string)

// Boolean helpers accept any frontend value; non-strings return false.
const isValidUNID = (v) => validEnhancedCode(typeof v === "string" ? v : String(v ?? ""));

// Or trim surrounding whitespace first (Go strings.TrimSpace semantics):
const isValidUNIDNormalized = (v) => validEnhancedCodeNormalized(String(v ?? ""));

isValidUNID("r4JF"); // true (boolean)
isValidUNIDNormalized(" r4JF "); // true (boolean)
isValidUNID(null); // false (boolean)
```

**Which to use in the browser:**

- Use **`handyid/validate`** for synchronous seedless format checks of default-alphabet Basic, checksum, and Enhanced codes (form validation, render-time checks, `isValidUNID`-style helpers using `validEnhancedCode`/`validEnhancedCodeNormalized`, which safely return `false` for non-string values). It needs no WASM load or async initialization and shares the frozen alphabet and checksum v1 table with the WASM binding.
- Use **`loadHandyID()`** (async, WebAssembly) when you need encoding/decoding, custom alphabets or length/feature combinations outside the lite subset, Cryptographic mode, occurrence limits, forbidden patterns, checksum-boundary options, Structured Seeds, or Ed25519 signatures. Producer signature tags are only available through the Go API and CLI, not this JavaScript wrapper.

## Package contents

- `handyid.mjs` — ES module wrapper
- `handyid.d.ts` — TypeScript declarations
- `handyid-validate.mjs` — pure-JavaScript synchronous validator for the `handyid/validate` subpath (no WebAssembly)
- `handyid-validate.d.ts` — TypeScript declarations for `handyid/validate`
- `handyid-js.wasm` — Go-compiled WebAssembly core
- `wasm_exec.js` — Go WebAssembly runtime loader
- `package.json`, `README.md`, `README.zh-CN.md`

`package.json` exports `"."` (the WebAssembly wrapper) and `"./validate"` (the synchronous validator), and its `files` list includes `handyid.mjs`, `handyid.d.ts`, `handyid-validate.mjs`, `handyid-validate.d.ts`, and both READMEs.

## Decoding and recovering the original slot

`handyid.decode(seed, code, alphabet?, options?)` reverses any valid code back to its
1-based slot as a `bigint` without a database; the code itself is always a plain string
such as `"y4PR"`. Use `String(slot)` to get a plain decimal string such as `"1"` when
you need to print or store the slot. When accepting user input, `validate` with
`{ trim: true }` trims surrounding whitespace and throws a detailed `invalid_code` error
naming the allowed alphabet and length range.

```js
const code = handyid.encode("42", 42);        // "JaD3" (string)
const recovered = handyid.decode("42", code); // 42n (bigint)
console.log(String(recovered));               // "42" (string)

console.log(handyid.decode("42", "y4PR"));    // 1n (bigint)
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true } (object)

// Custom alphabet / lengths recovery
const hex = "0123456789ABCDEF";
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n (bigint)
console.log(handyid.validate("42", "  EBC ", { trim: true, alphabet: hex, minLength: 2, maxLength: 4 }));
// { code: "EBC", slot: 257n, valid: true } (object)
```

## Complete API examples

Every exposed member and error code is shown below.

```js
import { loadHandyID, HandyIDError } from "handyid";

// loadHandyID(options?) — Node finds bundled wasm/exec by default; browsers pass wasmBytes
const handyid = await loadHandyID();
// const handyid = await loadHandyID({
//   wasmBytes, // Uint8Array/ArrayBuffer of handyid-js.wasm (required in browsers)
//   wasmExecURL: "/wasm/wasm_exec.js",
// });
const hex = "0123456789ABCDEF";

// constants
console.log(handyid.constants.formatVersion); // 1 (number)
console.log(handyid.constants.minLength);     // 4 (number)
console.log(handyid.constants.maxLength);     // 12 (number)
console.log(handyid.constants.totalSlots);    // 4311578947360000n (bigint)
console.log(handyid.constants.baseAlphabet);  // "3457DFHJPRTaefhjnrty" (string)

// normalize
console.log(handyid.normalize(" 57DF\n"));   // "57DF" (string)

// generatePlainSeed — 32 lowercase hex characters for Basic namespace randomization (not a secret)
const plainSeed = handyid.generatePlainSeed();
console.log(plainSeed.length); // 32 (number)
console.log(/^[0-9a-f]{32}$/.test(plainSeed)); // true (boolean)

// alphabet (default, custom alphabet, custom lengths)
console.log(handyid.alphabet("42"));                     // "n7RehD3arPTFt54fyHjJ" (string)
console.log(handyid.alphabet("42", hex));                // "46213DCBA87590EF" (string)
console.log(handyid.alphabet("42", undefined, { minLength: 2, maxLength: 4 })); // "n7RehD3arPTFt54fyHjJ" (string)

// encode (default, custom alphabet, custom lengths, combined)
console.log(handyid.encode("42", 1));          // "y4PR" (string)
console.log(handyid.encode("42", 1n));         // "y4PR" (string; bigint slot input)
console.log(handyid.encode("42", "1"));        // "y4PR" (string; decimal-string slot input)
console.log(handyid.encode("42", 160001n)); // "y4hPR" (string)
console.log(handyid.encode("42", 42, hex)); // "3137" (string)
console.log(handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 })); // "4R" (string)
console.log(handyid.encode("42", 42, hex, { minLength: 2, maxLength: 4 })); // "DC" (string)

// decode — recover the original slot (always a bigint; use String() for plain decimal)
console.log(handyid.decode("42", "y4PR")); // 1n (bigint)
console.log(handyid.decode("42", "3137", hex)); // 42n (bigint)
console.log(handyid.decode("42", "4R", undefined, { minLength: 2, maxLength: 4 })); // 1n (bigint)
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n (bigint)
console.log(String(handyid.decode("42", "y4PR"))); // "1" (string)

// validate / valid
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true } (object)
console.log(handyid.validate("42", "3137", { alphabet: hex }));
// { code: "3137", slot: 42n, valid: true } (object)
console.log(handyid.valid("42", "Hae3")); // true (boolean)
console.log(handyid.valid("42", " no ", { trim: true })); // false (boolean)

// totalSlots (plain V1 capacity) and capacityForOptions (feature-aware capacity)
console.log(handyid.totalSlots()); // 4311578947360000n (bigint)
console.log(handyid.totalSlots(hex)); // 300239975153664n (bigint)
console.log(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 })); // 168400n (bigint)
console.log(handyid.totalSlots(hex, { minLength: 2, maxLength: 4 })); // 69888n (bigint)
console.log(handyid.capacityForOptions(undefined, { checksum: true })); // 215578947368000n (bigint)
console.log(handyid.capacityForOptions(undefined, { enhanced: true, minLength: 4, maxLength: 12 })); // 122961936936618n (bigint)

// Every error code
const errorCases = [
  () => handyid.encode("   ", 1),                      // invalid_seed
  () => handyid.encode("42", 1, "aab"),                // invalid_alphabet
  () => handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 }), // invalid_length
  () => handyid.encode("42", 0, undefined, { minLength: 2, maxLength: 4 }), // exhausted
  () => handyid.decode("42", "579d"),                  // invalid_code
  () => handyid.encode("42", "not-a-number"),           // invalid_slot
];
for (const run of errorCases) {
  try {
    run();
  } catch (error) {
    console.log(error instanceof HandyIDError, error.code);
    // e.g. true "invalid_seed" (boolean, string)
  }
}
```

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Format design and guarantees: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Cross-language bindings guide: https://github.com/FachengG/handyid/blob/main/bindings/README.md
- Issues: https://github.com/FachengG/handyid/issues
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
