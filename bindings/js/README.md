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
- Exact 64-bit slot handling (`BigInt`/decimal strings) and validation errors that list
  the allowed alphabet and length range.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** use `validate(seed, input, { trim: true })`; catch `HandyIDError` and
  show `error.message` (which lists allowed characters) so the user can correct a typo.
- **Keep seeds per component:** devices, orders, plots, and inspections use separate
  stable seeds; a wrong-seed code decodes to another slot without error.
- **Cross-language consistency:** the same seed and format work in Go, Python, Java, C#,
  C/C++, CLI, and WASI, verified by shared golden vectors.

```js
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

// Create: slot 1 with seed "42" -> "y4PR" (print on the label).
const code = handyid.encode("42", 1);

// Manual entry later: trim, validate, and show allowed characters on errors.
try {
  const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // slot 1n
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.message); // lists allowed alphabet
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
- slots cross the JS boundary as decimal strings and are returned as `BigInt`, so 64-bit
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

const code = handyid.encode("42", 1); // "y4PR"
const slot = handyid.decode("42", code); // 1n (BigInt)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true }

console.log(handyid.valid("42", "Hae3")); // true
console.log(handyid.alphabet("42")); // "n7RehD3arPTFt54fyHjJ"
console.log(handyid.normalize(" 57DF\n")); // "57DF"
console.log(handyid.totalSlots()); // 4311578947360000n
```

### TypeScript

```ts
import { loadHandyID, HandyIDError, type HandyID } from "handyid";

const handyid: HandyID = await loadHandyID();
const code: string = handyid.encode("42", 42); // "JaD3"
const slot: bigint = handyid.decode("42", code); // 42n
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

## Features

The core format is deterministic format v1 identifiers; the optional features below are disabled by default:

Enhanced mode: `handyid.encodeWithFeatures(seed, slot, undefined, { enhanced: true })`.

Cryptographic mode: `handyid.structureSeed(masterHex, undefined, { cryptographic: true })`, then `handyid.seedEncode(structuredSeed, slot)` / `seedDecode`; legacy seeds fail with `cryptographic_seed_required`. Slots are permuted across the full legal-ID rank domain, so outputs are predominantly at the configured maximum length (default 4–12: about 95% are 12 characters).

### Feature examples

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "use-a-high-entropy-seed";
const code = handyid.encodeWithFeatures(seed, 1n, undefined, { enhanced: true }); // "JD4H"
if (handyid.decodeWithFeatures(seed, code, undefined, { enhanced: true }) !== 1n) {
  throw new Error("round-trip failed");
}
if (handyid.suggestCorrections(code, undefined, { enhanced: true }).status !== "VALID") {
  throw new Error("expected valid code");
}
const cryptoSeed = handyid.structureSeed(
  "000102030405060708090a0b0c0d0e0f", undefined, { cryptographic: true },
);
const cryptoCode = handyid.seedEncode(cryptoSeed, 1n); // "PTPHtneHR3j3"
if (handyid.seedDecode(cryptoSeed, cryptoCode) !== 1n) {
  throw new Error("cryptographic round-trip failed");
}
const keys = handyid.seedKeygen();
const structured = handyid.structureSeed("0123456789abcdef", undefined, { enhanced: true });
const signed = handyid.seedSign(structured, keys.private_key, "device-key");
if (handyid.seedVerify(signed, keys.public_key).state !== "valid") {
  throw new Error("signature verification failed");
}
if (handyid.seedDecode(signed, handyid.seedEncode(signed, 42n)) !== 42n) {
  throw new Error("structured seed recovery failed");
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/js/README.md

The following optional features are disabled by default:

- `encodeWithFeatures(seed, slot, alphabet, options)`, `decodeWithFeatures(seed, code, alphabet, options)`, `alphabetWithFeatures(...)`, `capacityForOptions(alphabet, options)` (returns `BigInt`; >int64 capacity uses two-int64 assembly)
- `validateCode`, `validCode`, `validateChecksum`, `suggestCorrections(input, alphabet, options)` (explicit, returns all candidates)
- `options`: `{ enhanced, cryptographic, checksum, checksumVersion, readability, maxConsecutiveSame, maxOccurrences, forbiddenPatterns, checkChecksumBoundary, expectedLength, includeNonAdjacent }`
- Profiles: `profileActiveKeyID(path)`, `profileEncode(path, keyID, slot)`, `profileDecode(path, keyID, formatVersion, code)`
- Structured Seeds: `structureSeed(master, alphabet, options)`, `generateSeed(alphabet, options)`, `migrateLegacySeed(legacy, alphabet, options)`, `inspectSeed(value)`, `seedEncode`, `seedDecode`, `seedValidate`
- Optional Ed25519: `seedKeygen()`, `seedSign(seed, privateKey, keyID)`, `seedVerify(seed, publicKey)` returning explicit states, `seedRemoveSignature(seed)`

Full details: [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).

## API

`loadHandyID(options?)` loads and initializes the module, then returns a frozen,
synchronous API.

### `handyid.encode(seed, slot, alphabet?, options?)`

Encode a 1-based slot to a code.

- `slot`: `bigint`, safe integer `number`, or decimal string. Number slots above
  `Number.MAX_SAFE_INTEGER` throw `RangeError`; use `bigint` or a decimal string for
  exact 64-bit slots.
- `alphabet?: string`: optional custom alphabet (omit / `""` / `undefined` for default).
- `options?: { minLength?: number; maxLength?: number }`: optional custom length bounds
  (omit or `0` for defaults 4 and 12).

### `handyid.decode(seed, code, alphabet?, options?)`

Reverse a code to its 1-based slot as a `bigint`. Does not trim whitespace.

### `handyid.validate(seed, input, options?)`

Validate and reverse input. Returns `{ code, slot: bigint, valid: true }`.

Options: `{ trim?: boolean; alphabet?: string; minLength?: number; maxLength?: number }`.
With `trim: true`, surrounding whitespace is removed first (case is preserved).

### `handyid.valid(seed, input, options?)`

Boolean form of `validate`. Returns `false` for `invalid_code`; other configuration
errors still throw.

### `handyid.alphabet(seed, alphabet?, options?)`

Returns the seed-shuffled alphabet for the configured alphabet and length bounds.

### `handyid.totalSlots(alphabet?, options?)`

Computes the number of addressable 1-based slots for a configuration without creating
a generator.

### `handyid.normalize(input)`

Trims surrounding Unicode whitespace only; case is preserved; does not validate.

### Constants

`handyid.constants` exposes the default format metadata:

```js
{
  formatVersion: 1,
  minLength: 4,
  maxLength: 12,
  totalSlots: 4311578947360000n,
  baseAlphabet: "3457DFHJPRTaefhjnrty"
}
```

## Default format and constants

```js
const handyid = await loadHandyID();

console.log(handyid.constants);
// {
//   formatVersion: 1,
//   minLength: 4,
//   maxLength: 12,
//   totalSlots: 4311578947360000n,
//   baseAlphabet: "3457DFHJPRTaefhjnrty"
// }

console.log(handyid.alphabet("42"));      // "n7RehD3arPTFt54fyHjJ" (shuffled default)
console.log(handyid.encode("42", 1));     // "y4PR"
console.log(handyid.encode("42", 42));    // "JaD3"
console.log(handyid.encode("42", 160000)); // "fDjP"     (last 4-character slot)
console.log(handyid.encode("42", 160001)); // "y4hPR"    (first 5-character slot)
console.log(handyid.encode("42", 4311578947360000n)); // "TtaTfDy5eejP" (last slot)
```

## Custom alphabets and length bounds

The alphabet and 4–12 length bounds are defaults, not hard limits. Capacity is always
computed from the configured alphabet and length bounds.

### Custom alphabets

```js
// Hexadecimal alphabet
const hex = "0123456789ABCDEF";
console.log(handyid.alphabet("42", hex));       // "46213DCBA87590EF"
console.log(handyid.encode("42", 1, hex));      // "6E3C"
console.log(handyid.encode("42", 42, hex));     // "3137"
console.log(handyid.decode("42", "3137", hex)); // 42n
console.log(handyid.encode("42", 300239975153664n, hex)); // "C52F865344E6" (last slot)
console.log(handyid.totalSlots(hex));           // 300239975153664n

// Binary alphabet
console.log(handyid.encode("42", 42, "01"));    // "11111"
console.log(handyid.encode("42", 8176n, "01")); // "010001100001" (last slot)
console.log(handyid.decode("42", "11111", "01")); // 42n
console.log(handyid.totalSlots("01"));          // 8176n

// Uppercase alphabet without look-alike glyphs (24 characters)
const upper = "ABCDEFGHJKLMNPQRSTUVWXYZ";
console.log(handyid.alphabet("42", upper));     // "TPDLJERYSCZVUNKFQWMBAGXH"
console.log(handyid.encode("42", 42, upper));   // "NVQZ"
console.log(handyid.totalSlots(upper));         // 38108188628914176n

// Digits alphabet (base 10)
console.log(handyid.encode("42", 42, "0123456789")); // "2830"
console.log(handyid.totalSlots("0123456789"));       // 1111111110000n
```

### Custom length bounds

`minLength` and `maxLength` default to 4 and 12. Omit them or pass `0` for the default;
custom bounds must satisfy `1 <= minLength <= maxLength <= 32` and keep capacity and
round arithmetic inside int64.

```js
// Default alphabet with 2..4 character codes
const opts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, undefined, opts));   // "4R"
console.log(handyid.encode("42", 42, undefined, opts));  // "54"
console.log(handyid.encode("42", 400, undefined, opts)); // "DP"   (last 2-char)
console.log(handyid.encode("42", 401, undefined, opts)); // "43R"  (first 3-char)
console.log(handyid.encode("42", 168400, undefined, opts)); // "fDjP" (last slot)
console.log(handyid.totalSlots(undefined, opts));       // 168400n
console.log(handyid.validate("42", "  4R ", { ...opts, trim: true }));
// { code: "4R", slot: 1n, valid: true }

// Default bounds reject the short code and explain the allowed range
try {
  handyid.decode("42", "4R");
} catch (error) {
  console.log(error instanceof HandyIDError && error.code === "invalid_code"); // true
  console.log(error.message.includes("4..12")); // true
}

// Combine custom alphabet + custom length bounds
const hexOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, hex, hexOpts));    // "EC"
console.log(handyid.encode("42", 42, hex, hexOpts));   // "DC"
console.log(handyid.encode("42", 256, hex, hexOpts));  // "66"   (last 2-char)
console.log(handyid.encode("42", 257, hex, hexOpts));  // "EBC"  (first 3-char)
console.log(handyid.encode("42", 69888, hex, hexOpts)); // "86E6" (last slot)
console.log(handyid.totalSlots(hex, hexOpts));         // 69888n

// Binary alphabet with a short range
const binOpts = { minLength: 2, maxLength: 4 };
console.log(handyid.encode("42", 1, "01", binOpts));  // "00"
console.log(handyid.encode("42", 4, "01", binOpts));  // "11"
console.log(handyid.encode("42", 28, "01", binOpts)); // "0101" (last slot)
console.log(handyid.totalSlots("01", binOpts));       // 28n

// One-character minimum with a bounded maximum
const wideOpts = { minLength: 1, maxLength: 6 };
console.log(handyid.encode("42", 1, hex, wideOpts));      // "D"
console.log(handyid.encode("42", 42, hex, wideOpts));     // "DB"
console.log(handyid.totalSlots(hex, wideOpts));           // 17895696n

// Invalid configuration examples
try {
  handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 });
} catch (error) {
  console.log(error.code); // "invalid_length"
}
try {
  handyid.encode("42", 1, undefined, { minLength: 4, maxLength: 15 });
} catch (error) {
  console.log(error.code); // "invalid_length"
}
try {
  handyid.encode("42", 1, "aab");
} catch (error) {
  console.log(error.code); // "invalid_alphabet"
}
```

Rules:

- Alphabet: at least 2 unique printable ASCII characters (`0x21..0x7E`), no spaces.
  Pass the **raw** alphabet; the library shuffles it per seed.
- Lengths: `1 <= minLength <= maxLength <= 32`, and the capacity and Feistel round
  arithmetic must fit in `int64` (otherwise `invalid_length` / `invalid_alphabet`).
- The seed, alphabet, and length bounds are part of the deployed format — persist all
  three with stored IDs.

**Wrong seed warning:** a well-formed code from another seed is not detected; it decodes
to a different slot under the wrong seed. Route codes by component context and keep seeds
stable.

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
    // handyid: invalid identifier code: character '9' at position 3 is not in the
    // alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
  }
}
```

Error codes: `invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`,
`invalid_code`, `invalid_slot`, `cryptographic_seed_required`, `cryptographic_domain`,
`unsupported_cryptographic_suite`, `capacity_overflow`, `internal`, `runtime_error`.

## Package contents

- `handyid.mjs` — ES module wrapper
- `handyid.d.ts` — TypeScript declarations
- `handyid-js.wasm` — Go-compiled WebAssembly core
- `wasm_exec.js` — Go WebAssembly runtime loader
- `package.json`, `README.md`, `README.zh-CN.md`

## Decoding and recovering the original slot

`handyid.decode(seed, code, alphabet?, options?)` reverses any valid code back to its
1-based slot as a `BigInt` without a database. When accepting user input, `validate` with
`{ trim: true }` trims surrounding whitespace and throws a detailed `invalid_code` error
naming the allowed alphabet and length range.

```js
const code = handyid.encode("42", 42);        // "JaD3"
const recovered = handyid.decode("42", code); // 42n

console.log(handyid.decode("42", "y4PR"));    // 1n
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true }

// Custom alphabet / lengths recovery
const hex = "0123456789ABCDEF";
console.log(handyid.decode("42", "DC", hex, { minLength: 2, maxLength: 4 })); // 42n
console.log(handyid.validate("42", "  EBC ", { trim: true, alphabet: hex, minLength: 2, maxLength: 4 }));
// { code: "EBC", slot: 257n, valid: true }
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

// constants
console.log(handyid.constants.formatVersion); // 1
console.log(handyid.constants.minLength);     // 4
console.log(handyid.constants.maxLength);     // 12
console.log(handyid.constants.totalSlots);    // 4311578947360000n
console.log(handyid.constants.baseAlphabet);  // "3457DFHJPRTaefhjnrty"

// normalize
console.log(handyid.normalize(" 57DF\n"));   // "57DF"

// alphabet (default, custom alphabet, custom lengths)
console.log(handyid.alphabet("42"));                     // "n7RehD3arPTFt54fyHjJ"
console.log(handyid.alphabet("42", "0123456789ABCDEF")); // "46213DCBA87590EF"
console.log(handyid.alphabet("42", undefined, { minLength: 2, maxLength: 4 })); // "n7RehD3arPTFt54fyHjJ"

// encode (default, custom alphabet, custom lengths, combined)
console.log(handyid.encode("42", 1));          // "y4PR"
console.log(handyid.encode("42", 160001n)); // "y4hPR" (bigint slot)
console.log(handyid.encode("42", 42, "0123456789ABCDEF")); // "3137"
console.log(handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 })); // "4R"
console.log(handyid.encode("42", 42, "0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // "DC"

// decode — recover the original slot
console.log(handyid.decode("42", "y4PR")); // 1n
console.log(handyid.decode("42", "3137", "0123456789ABCDEF")); // 42n
console.log(handyid.decode("42", "4R", undefined, { minLength: 2, maxLength: 4 })); // 1n
console.log(handyid.decode("42", "DC", "0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // 42n

// validate / valid
console.log(handyid.validate("42", "  y4PR\n", { trim: true }));
// { code: "y4PR", slot: 1n, valid: true }
console.log(handyid.validate("42", "3137", { alphabet: "0123456789ABCDEF" }));
// { code: "3137", slot: 42n, valid: true }
console.log(handyid.valid("42", "Hae3")); // true
console.log(handyid.valid("42", " no ", { trim: true })); // false

// totalSlots
console.log(handyid.totalSlots()); // 4311578947360000n
console.log(handyid.totalSlots("0123456789ABCDEF")); // 300239975153664n
console.log(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 })); // 168400n
console.log(handyid.totalSlots("0123456789ABCDEF", { minLength: 2, maxLength: 4 })); // 69888n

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
