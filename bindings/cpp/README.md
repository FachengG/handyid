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
  well-formed code that decodes to the wrong slot.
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
  separate stable seeds; wrong-seed codes are not rejected but decode to another slot.
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C#, C, CLI, and WASI, verified by shared golden vectors.

```cpp
// Create: slot 1 with seed "42" -> "y4PR" (print on the label).
handyid::Generator g("42");
std::string code = g.encode(1);

// Manual entry later: trim, validate, and show the allowed alphabet on errors.
try {
    auto checked = g.validate("  y4PR\n", true); // code "y4PR", slot 1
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
    std::cout << g.encode(1) << "\n";          // y4PR
    std::cout << g.decode("y4PR") << "\n";     // 1
    std::cout << g.alphabet() << "\n";         // n7RehD3arPTFt54fyHjJ

    handyid::ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // y4PR 1
    std::cout << g.valid("Hae3") << "\n";      // 1 (true)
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

Cryptographic mode: `handyid::structureSeed(masterHex, "", 0, 0, "{\"cryptographic\":true}")`, then `handyid::seedEncode(structuredSeed, slot)` / `seedDecode`; requires a high-entropy Structured Seed. Example: `handyid::seedEncode(handyid::structureSeed("000102030405060708090a0b0c0d0e0f", "", 0, 0, "{\"cryptographic\":true}"), 1)` returns `"PTPHtneHR3j3"`. With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```cpp
handyid::FeatureGenerator g("use-a-high-entropy-seed", "", 0, 0, "{\"enhanced\":true}");
const std::string code = g.encode(1);
if (g.decode(code) != 1 || !g.valid(code)) {
    throw std::runtime_error("round-trip failed");
}
const std::string structured =
    handyid::structureSeed("0123456789abcdef", "", 0, 0, "{\"enhanced\":true}");
const handyid::Ed25519KeyPair keys = handyid::ed25519Keygen();
const std::string signed_seed = handyid::seedSign(structured, keys.privateKey, "device-key");
if (handyid::seedVerifyJson(signed_seed, keys.publicKey).find("\"valid\"") == std::string::npos ||
    handyid::seedDecode(signed_seed, handyid::seedEncode(signed_seed, 42)) != 42) {
    throw std::runtime_error("structured seed or signature failed");
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md

The C++ wrapper exposes the following optional features (disabled by default): `FeatureGenerator(seed, alphabet, minLength, maxLength, settingsJson)`, `capacityForOptions`, `capacityForOptions128`, `encodeWithFeatures`, `decodeWithFeatures`, `validCodeWithFeatures`, `validateChecksum`, `suggestCorrectionsJson`, profile helpers, Structured Seed helpers (`structureSeed`, `generateSeed`, `migrateLegacySeed`, `inspectSeedJson`, `seedEncode`, `seedDecode`, `seedValidate`) and optional Ed25519 helpers (`ed25519Keygen`, `seedSign`, `seedVerifyJson`, `seedRemoveSignature`). Settings JSON: `{"enhanced":true}`, `{"cryptographic":true}`, `{"checksum":{"enabled":true}}`, etc. See [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).


## API summary

- Constants: `kFormatVersion` (1), `kMinLength` (4), `kMaxLength` (12),
  `kBaseAlphabet` (`"3457DFHJPRTaefhjnrty"`), `kTotalSlots` (`4311578947360000`,
  compile-time derived).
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

// Default formats (seed 42)
Generator g("42");
// slot 1 -> "y4PR", slot 42 -> "JaD3", slot 160001 -> "y4hPR"
// last slot 4311578947360000 -> "TtaTfDy5eejP"

// Custom alphabet
Generator hex("42", "0123456789ABCDEF");
hex.alphabet();              // "46213DCBA87590EF"
hex.encode(1);               // "6E3C"
hex.encode(42);              // "3137"
hex.decode("3137");          // 42
hex.encode(300239975153664); // "C52F865344E6" (last slot)

// Binary alphabet
Generator binary("42", "01");
binary.encode(42);  // "11111"
binary.encode(8176); // "010001100001" (last slot)

// Custom length bounds (default alphabet, 2..4)
Generator shortGen("42", {}, 2, 4);
shortGen.encode(1);     // "4R"
shortGen.encode(42);    // "54"
shortGen.encode(400);   // "DP"   (last 2-char slot)
shortGen.encode(401);   // "43R"  (first 3-char slot)
shortGen.encode(168400); // "fDjP" (last slot)

// Custom alphabet + custom lengths
Generator hexShort("42", "0123456789ABCDEF", 2, 4);
hexShort.encode(42);   // "DC"
hexShort.encode(257);  // "EBC"
hexShort.encode(69888); // "86E6"

// Capacities and helper functions
totalSlots();                                      // 4311578947360000
totalSlots("0123456789ABCDEF");                    // 300239975153664
totalSlots("", 2, 4);                              // 168400
totalSlots("0123456789ABCDEF", 2, 4);              // 69888
totalSlots("01", 2, 4);                            // 28
encode("42", 42);                                  // "JaD3"
decode("42", "JaD3");                              // 42
validate("42", "  4R ", true, {}, 2, 4);           // { "4R", 1 }

// Errors
try {
    Generator bad("42", "aab");                    // invalid_alphabet
} catch (const Error& e) {
    e.code();                                      // "invalid_alphabet"
}
try {
    Generator bad("42", "", 5, 3);                 // invalid_length
} catch (const Error& e) {
    e.code();                                      // "invalid_length"
}
```

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

## Complete API examples (every exposed C++ symbol)

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    using namespace handyid;

    // Constants (defaults)
    std::cout << kFormatVersion << " " << kMinLength << " " << kMaxLength << " "
              << kBaseAlphabet << " " << kTotalSlots << "\n";
    // 1 4 12 3457DFHJPRTaefhjnrty 4311578947360000

    // Generator: seed(), alphabet(), encode/decode/validate/valid
    Generator g("42");
    std::cout << g.seed() << "\n";            // 42
    std::cout << g.alphabet() << "\n";        // n7RehD3arPTFt54fyHjJ
    std::cout << g.encode(1) << "\n";         // y4PR
    std::cout << g.encode(42) << "\n";        // JaD3
    std::cout << g.decode("y4PR") << "\n";    // 1
    ValidationResult checked = g.validate("  y4PR\n", true);
    std::cout << checked.code << " " << checked.slot << "\n"; // y4PR 1
    std::cout << g.valid("Hae3") << " " << g.valid("579d") << "\n"; // 1 0

    // Custom alphabet + custom lengths
    Generator custom("42", "0123456789ABCDEF", 2, 4);
    std::cout << custom.alphabet() << "\n";   // 46213DCBA87590EF
    std::cout << custom.encode(42) << "\n";   // DC
    std::cout << custom.decode("DC") << "\n"; // 42
    std::cout << custom.validate(" EBC ", true).slot << "\n"; // 257

    // Free one-shot helpers
    std::cout << encode("42", 42) << "\n";       // JaD3
    std::cout << encode("42", 1, "0123456789ABCDEF", 2, 4) << "\n"; // EC
    std::cout << decode("42", "JaD3") << "\n";   // 42
    std::cout << decode("42", "EC", "0123456789ABCDEF", 2, 4) << "\n"; // 1
    std::cout << validate("42", " 4R ", true, "", 2, 4).slot << "\n"; // 1
    std::cout << valid("42", "Hae3") << "\n";    // 1
    std::cout << alphabet("42") << "\n";         // n7RehD3arPTFt54fyHjJ
    std::cout << alphabet("42", "0123456789ABCDEF") << "\n"; // 46213DCBA87590EF
    std::cout << normalize(" 57DF\n") << "\n";  // 57DF
    std::cout << validateSeed("42") << " " << validateSeed("   ") << "\n"; // 1 0
    std::cout << validCode("y4PR") << " " << validCode("579d") << "\n";    // 1 0

    // Capacities
    std::cout << totalSlots() << "\n";                         // 4311578947360000
    std::cout << totalSlots("0123456789ABCDEF") << "\n";       // 300239975153664
    std::cout << totalSlots("", 2, 4) << "\n";                 // 168400
    std::cout << totalSlots("0123456789ABCDEF", 2, 4) << "\n"; // 69888

    // Error: status(), code(), what()
    try {
        Generator bad("42", "aab");
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -6 invalid_alphabet
    }
    try {
        Generator bad("42", "", 5, 3);
    } catch (const Error& e) {
        std::cout << e.status() << " " << e.code() << "\n"; // -7 invalid_length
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
