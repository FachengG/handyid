English | [简体中文](README.zh-CN.md)

# handyID for C++

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes.**

Header-only C++17 wrapper around the Go-compiled `handyid` C shared library. The core
arithmetic (deterministic alphabet shuffle + four-round Feistel permutation by default; optional FF1/AES-256 + Cycle Walking with `cryptographic=true`) runs as compiled Go machine code, giving fast, collision-free encoding and exact reverse lookup
for handwritten-ID workflows: IoT labels, farm records, takeaway tickets, clothing labels,
outdoor delivery and inspection slips, maintenance logs.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Misread handwritten IDs.** IoT device labels, farm equipment, takeaway tickets,
  clothing labels, and delivery/inspection slips carry IDs that are copied and retyped by
  people; `0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`, and case pairs like `K/k` are easy
  to confuse.
- **Silent interpretation errors.** A mistyped character can still produce a
  well-formed code that decodes to the wrong slot. Enable the optional short producer
  signature with a distinct producer key per component when cross-component/wrong-seed
  codes must be rejected.
- **Offline C++ applications.** Embedded, desktop, and handheld C++ tools cannot always
  query a database to interpret or validate an ID.
- **Duplicated logic across teams.** Reimplementing ID encoding in C++ and in backend
  services causes the two sides to disagree.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes printed cleanly.
- Deterministic, collision-free, reversible code ↔ slot mapping without a database.
- A header-only C++17 wrapper over the tested Go-compiled C core, with clear exceptions
  that include the allowed alphabet and length range for manual-entry hints.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs and
  shared with every other language binding.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  persist the slot + seed + alphabet + length bounds.
- **Manual entry:** normalize with trim enabled and call `validate`; catch `handyid::Error`
  and display `what()` (which lists allowed characters) so the operator can fix typos.
- **Keep seeds per component:** devices, orders, plots, and inspections should use
  separate stable seeds. Seed mapping is namespace-based, not an authenticated binding: a
  code from another seed decodes to another slot. To reject cross-seed codes, use the
  optional short producer signature via the Go API or CLI with a distinct key per
  seed/component (this C++ wrapper has no producer-signature API; see
  [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C#, C, CLI, and WASI, verified by shared golden vectors.

```cpp
// Create: slot 1 with seed "42" -> "y4PR" (std::string; print on the label).
handyid::Generator g("42");
std::string code = g.encode(1);

// Manual entry later: trim, validate, and show the allowed alphabet on errors.
try {
    auto checked = g.validate("  y4PR\n", true); // code "y4PR" (std::string), slot 1 (std::int64_t)
} catch (const handyid::Error& error) {
    std::cerr << error.what() << "\n";           // lists allowed characters
}
```

## Requirements

- C++17 compiler
- `handyid.h` and the platform C shared library (`libhandyid.so` / `libhandyid.dylib` /
  `handyid.dll`), both available in the C release zip
- Supported: Linux amd64/arm64, macOS arm64/x86_64, Windows amd64; each release supports
  these platforms/compilers (older targets can build from source)

## Release zip layout

```text
handyid-cpp-<version>/
  cpp/handyid.hpp
  c/handyid.h
  example.cpp
  README.md
  README.zh-CN.md
```

`handyid.hpp` includes `../c/handyid.h`, so keep the `cpp/` and `c/` directories together.
Also link against the platform C library (from the matching `handyid-c-*` zip).

```bash
c++ -std=c++17 -Ihandyid-cpp-<version>/cpp example.cpp \
  -Lpath/to/lib -lhandyid -Wl,-rpath,path/to/lib
```

## Quick start

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    using handyid::Generator;

    Generator g("42");
    std::cout << g.encode(1) << "\n";          // "y4PR" (std::string)
    std::cout << g.decode("y4PR") << "\n";     // 1 (std::int64_t)
    std::cout << g.alphabet() << "\n";         // "n7RehD3arPTFt54fyHjJ" (std::string)

    handyid::ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // "y4PR" (std::string), 1 (std::int64_t)
    std::cout << g.valid("Hae3") << "\n";      // 1 (bool)
}
```

## Features

- **Human-error-first defaults** — alphabet `3457DFHJPRTaefhjnrty` (20 chars) excludes
  look-alike glyphs and confusing case pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`,
  `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`); manual-entry errors include the allowed
  alphabet and length range.
- **Deterministic, reversible, collision-free** — exact inverse (default Feistel or cryptographic FF1); same seed + slot always yields the same code; no runtime randomness or retry loop.
- **Customizable** — custom printable-ASCII alphabet and length bounds (`1..32`,
  int64-safe) per `Generator`.
- **Header-only C++17** — thin RAII/exception wrapper over the C ABI; no C++ runtime
  dependencies beyond the standard library.
- **Cross-language golden vectors** — same format contract as Go, Python, JS/TS, Java, C#,
  C, CLI and WASI.

### Optional features (off by default)

Enhanced mode: `handyid::encodeWithFeatures(seed, slot, {}, 0, 0, "{\"enhanced\":true}")`.

Cryptographic mode: `handyid::structureSeed(master, "", 0, 0, "{\"cryptographic\":true}")`, then `handyid::seedEncode(structuredSeed, slot)` / `seedDecode`; requires a high-entropy Structured Seed with a 128-bit master. With the example master in Feature examples below, slot 1 encodes to `"PTPHtneHR3j3"`. With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```cpp
const std::string checksumJson = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
const std::string enhancedJson = "{\"enhanced\":true}";
const std::string longSeed = "use-a-high-entropy-seed";
const std::string seedMaterial = "0123456789abcdef";
const std::string master = "000102030405060708090a0b0c0d0e0f";
const std::string cryptoJson = "{\"cryptographic\":true}";

// Basic: seed "42", slot 1 -> "y4PR" (std::string)
const std::string basic = handyid::Generator("42").encode(1);

// Checksum, default bounds 4..12 total: slot 1 -> "43Ra" (std::string)
handyid::FeatureGenerator checksum("42", "", 0, 0, checksumJson);
const std::string checksumCode = checksum.encode(1);

// Checksum aligned to a 4-char data part (min 5, max 13 total): slot 1 -> "y4PRf" (std::string)
handyid::FeatureGenerator aligned("42", "", 5, 13, checksumJson);
const std::string alignedCode = aligned.encode(1);
if (aligned.decode(alignedCode) != 1) { // decode -> 1 (std::int64_t)
    throw std::runtime_error("checksum round-trip failed");
}

// Enhanced (checksum + no adjacent identical characters, 4..16 total):
// seed "42", slot 1 -> "r4JF" (std::string)
handyid::FeatureGenerator enhanced("42", "", 0, 0, enhancedJson);
const std::string enhancedCode = enhanced.encode(1);
if (enhanced.decode(enhancedCode) != 1 || !enhanced.valid(enhancedCode)) {
    throw std::runtime_error("enhanced round-trip failed");
}

// Enhanced with a long seed: slot 1 -> "JD4H" (std::string)
handyid::FeatureGenerator highEntropy(longSeed, "", 0, 0, enhancedJson);
const std::string highEntropyCode = highEntropy.encode(1);

// Aligned checksum with the same long seed: slot 1 -> "yttnr" (std::string)
handyid::FeatureGenerator highEntropyChecksum(longSeed, "", 5, 13, checksumJson);
const std::string highEntropyChecksumCode = highEntropyChecksum.encode(1);

// Cryptographic mode (FF1/AES-256): slot 1 -> "PTPHtneHR3j3" (std::string)
const std::string structuredCrypto =
    handyid::structureSeed(master, "", 0, 0, cryptoJson);
const std::string cryptoCode = handyid::seedEncode(structuredCrypto, 1);

// Structured Seed + optional Ed25519 signature
const std::string structured =
    handyid::structureSeed(seedMaterial, "", 0, 0, enhancedJson);
const handyid::Ed25519KeyPair keys = handyid::ed25519Keygen();
const std::string signed_seed = handyid::seedSign(structured, keys.privateKey, "device-key");
if (handyid::seedVerifyJson(signed_seed, keys.publicKey).find("\"valid\"") == std::string::npos ||
    handyid::seedDecode(signed_seed, handyid::seedEncode(signed_seed, 42)) != 42) { // 42 (std::int64_t)
    throw std::runtime_error("structured seed or signature failed");
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md

The C++ wrapper exposes the following optional features (disabled by default): `FeatureGenerator(seed, alphabet, minLength, maxLength, settingsJson)`, `capacityForOptions`, `capacityForOptions128`, `encodeWithFeatures`, `decodeWithFeatures`, `validCodeWithFeatures`, `validateChecksum`, `suggestCorrectionsJson`, profile helpers, Structured Seed helpers (`structureSeed`, `generateSeed`, `migrateLegacySeed`, `inspectSeedJson`, `seedEncode`, `seedDecode`, `seedValidate`) and optional Ed25519 helpers (`ed25519Keygen`, `seedSign`, `seedVerifyJson`, `seedRemoveSignature`). Settings JSON: `{"enhanced":true}`, `{"cryptographic":true}`, `{"checksum":{"enabled":true}}`, etc. See [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).


## API summary

- Constants: `kFormatVersion` (1), `kMinLength` (4), `kMaxLength` (12),
  `kBaseAlphabet` (`"3457DFHJPRTaefhjnrty"`), `kTotalSlots` (`4311578947360000`,
  `long long`, compile-time derived).
- `handyid::Error` — exceptions with `status()`, `code()` (`invalid_seed`,
  `invalid_alphabet`, `invalid_length`, `exhausted`, `invalid_code`, …), `what()`.
- `handyid::ValidationResult { std::string code; std::int64_t slot; }`.
- `handyid::Generator(seed, alphabet = {}, minLength = 0, maxLength = 0)`; validates the
  configuration in the constructor; methods `seed()`, `alphabet()`, `encode(slot)`,
  `decode(code)`, `validate(input, trim = false)`, `valid(input, trim = false)`.
- Free helpers: `encode(seed, slot, alphabet = {}, minLength = 0, maxLength = 0)`,
  `decode(seed, code, alphabet = {}, minLength = 0, maxLength = 0)`,
  `validate(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`,
  `valid(...)`, `alphabet(seed, customAlphabet = {}, minLength = 0, maxLength = 0)`,
  `totalSlots(alphabet = {}, minLength = 0, maxLength = 0)`, `normalize(input)`,
  `validateSeed(seed)`, `validCode(code)`.

Empty alphabet selects `kBaseAlphabet`; `0` length bounds select defaults 4/12. Buffer
limits are handled internally; maximum alphabet output is 94 characters.

## Examples

```cpp
using namespace handyid;
const std::string hexAlphabet = "0123456789ABCDEF";

// Default formats (seed 42)
Generator g("42");
// slot 1 -> "y4PR" (std::string), slot 42 -> "JaD3" (std::string), slot 160001 -> "y4hPR" (std::string)
// last slot 4311578947360000 -> "TtaTfDy5eejP" (std::string)

// Custom alphabet
Generator hex("42", hexAlphabet);
hex.alphabet();              // "46213DCBA87590EF" (std::string)
hex.encode(1);               // "6E3C" (std::string)
hex.encode(42);              // "3137" (std::string)
hex.decode("3137");          // 42 (std::int64_t)
hex.encode(300239975153664); // "C52F865344E6" (std::string) (last slot)

// Binary alphabet
Generator binary("42", "01");
binary.encode(42);  // "11111" (std::string)
binary.encode(8176); // "010001100001" (std::string) (last slot)

// Custom length bounds (default alphabet, 2..4)
Generator shortGen("42", {}, 2, 4);
shortGen.encode(1);     // "4R" (std::string)
shortGen.encode(42);    // "54" (std::string)
shortGen.encode(400);   // "DP" (std::string)   (last 2-char slot)
shortGen.encode(401);   // "43R" (std::string)  (first 3-char slot)
shortGen.encode(168400); // "fDjP" (std::string) (last slot)

// Custom alphabet + custom lengths
Generator hexShort("42", hexAlphabet, 2, 4);
hexShort.encode(42);   // "DC" (std::string)
hexShort.encode(257);  // "EBC" (std::string)
hexShort.encode(69888); // "86E6" (std::string)

// Capacities and helper functions
totalSlots();                                      // 4311578947360000 (std::int64_t)
totalSlots(hexAlphabet);                           // 300239975153664 (std::int64_t)
totalSlots("", 2, 4);                              // 168400 (std::int64_t)
totalSlots(hexAlphabet, 2, 4);                     // 69888 (std::int64_t)
totalSlots("01", 2, 4);                            // 28 (std::int64_t)
encode("42", 42);                                  // "JaD3" (std::string)
decode("42", "JaD3");                              // 42 (std::int64_t)
validate("42", "  4R ", true, {}, 2, 4);           // { code: "4R" (std::string), slot: 1 (std::int64_t) } (ValidationResult)

// Errors
try {
    Generator bad("42", "aab");                    // throws Error
} catch (const Error& e) {
    e.code();                                      // "invalid_alphabet" (std::string)
}
try {
    Generator bad("42", "", 5, 3);                 // throws Error
} catch (const Error& e) {
    e.code();                                      // "invalid_length" (std::string)
}
```

Seed mapping is namespace-based, not an authenticated binding: a well-formed code from
another seed decodes to a different slot under the current seed, and format/checksum
validation does not establish seed provenance. Route codes by component context and persist
seed + alphabet + length bounds with stored IDs. If you must reject codes from another
component/seed, use the optional short producer signature with a distinct producer key per
seed/component (wrong-key or tampered tags fail with `id_signature_verification_failed`);
the checksum is seed-independent, and sharing one key across seeds still verifies a
wrong-seed code and decodes it to another slot. This C++ wrapper does not expose the
producer-signature API—use the Go API (`Options.Signature`, `SignSlot`/`VerifySignedID`)
or CLI (`-producer-key`). A 4-character tag is a lightweight online check; offline
verification needs at least 128 bits of tag entropy (30 characters at base 20) or
Ed25519-signed Structured Seeds with a trusted public key for seed provenance. See
[root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

## Complete API examples (every exposed C++ symbol)

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    using namespace handyid;
    const std::string hexAlphabet = "0123456789ABCDEF";

    // Constants (defaults)
    std::cout << kFormatVersion << " " << kMinLength << " " << kMaxLength << " "
              << kBaseAlphabet << " " << kTotalSlots << "\n";
    // 1 (int), 4 (int), 12 (int), "3457DFHJPRTaefhjnrty" (std::string_view), 4311578947360000 (long long)

    // Generator: seed(), alphabet(), encode/decode/validate/valid
    Generator g("42");
    std::cout << g.seed() << "\n";            // "42" (std::string)
    std::cout << g.alphabet() << "\n";        // "n7RehD3arPTFt54fyHjJ" (std::string)
    std::cout << g.encode(1) << "\n";         // "y4PR" (std::string)
    std::cout << g.encode(42) << "\n";        // "JaD3" (std::string)
    std::cout << g.decode("y4PR") << "\n";    // 1 (std::int64_t)
    ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // "y4PR" (std::string), 1 (std::int64_t)
    std::cout << g.valid("Hae3") << " " << g.valid("579d") << "\n"; // 1 (bool), 0 (bool)

    // Custom alphabet + custom lengths
    Generator custom("42", hexAlphabet, 2, 4);
    std::cout << custom.alphabet() << "\n";   // "46213DCBA87590EF" (std::string)
    std::cout << custom.encode(42) << "\n";   // "DC" (std::string)
    std::cout << custom.decode("DC") << "\n"; // 42 (std::int64_t)
    std::cout << custom.validate(" EBC ", true).slot << "\n"; // 257 (std::int64_t)

    // Free one-shot helpers
    std::cout << encode("42", 42) << "\n";       // "JaD3" (std::string)
    std::cout << encode("42", 1, hexAlphabet, 2, 4) << "\n"; // "EC" (std::string)
    std::cout << decode("42", "JaD3") << "\n";   // 42 (std::int64_t)
    std::cout << decode("42", "EC", hexAlphabet, 2, 4) << "\n"; // 1 (std::int64_t)
    std::cout << validate("42", " 4R ", true, "", 2, 4).slot << "\n"; // 1 (std::int64_t)
    std::cout << valid("42", "Hae3") << "\n";    // 1 (bool)
    std::cout << alphabet("42") << "\n";         // "n7RehD3arPTFt54fyHjJ" (std::string)
    std::cout << alphabet("42", hexAlphabet) << "\n"; // "46213DCBA87590EF" (std::string)
    std::cout << normalize(" 57DF\n") << "\n";  // "57DF" (std::string)
    std::cout << validateSeed("42") << " " << validateSeed("   ") << "\n"; // 1 (bool), 0 (bool)
    std::cout << validCode("y4PR") << " " << validCode("579d") << "\n";    // 1 (bool), 0 (bool)

    // Capacities
    std::cout << totalSlots() << "\n";                         // 4311578947360000 (std::int64_t)
    std::cout << totalSlots(hexAlphabet) << "\n";              // 300239975153664 (std::int64_t)
    std::cout << totalSlots("", 2, 4) << "\n";                 // 168400 (std::int64_t)
    std::cout << totalSlots(hexAlphabet, 2, 4) << "\n";        // 69888 (std::int64_t)

    // Error: status(), code(), what()
    try {
        Generator bad("42", "aab");
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -6 (int), "invalid_alphabet" (std::string)
    }
    try {
        Generator bad("42", "", 5, 3);
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -7 (int), "invalid_length" (std::string)
    }
    return 0;
}
```

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- C ABI reference: https://github.com/FachengG/handyid/blob/main/bindings/c/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
