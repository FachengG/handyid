English | [简体中文](README.zh-CN.md)

# handyID for C# / .NET

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes.**

`handyid` generates deterministic, reversible identifiers for handwritten workflows — IoT
device labels, farm records, takeaway tickets, clothing labels, outdoor delivery and
inspection slips, maintenance logs. Codes start at four characters by default, avoid
look-alike glyphs, and reverse back to their slot without a database.

The C# binding is a lightweight P/Invoke wrapper over the **Go-compiled native core**
(`libhandyid.so` / `libhandyid.dylib` / `handyid.dll`): fast compiled arithmetic,
collision-free bijection, deterministic output, and no Go toolchain needed at runtime.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten field IDs are error-prone.** IoT labels, farm records, takeaway tickets,
  clothing labels, delivery slips, and maintenance logs are still copied by hand;
  look-alike glyphs (`0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`) and case pairs (`K/k`)
  cause mistakes.
- **Errors stay unseen.** A mistyped character may still look like a valid code; the
  mismatch is discovered only later when a device, order, or record cannot be found.
- **Offline .NET tools.** Desktop, industrial, and handheld .NET applications cannot
  always reach a database to resolve or validate an ID.
- **Cross-platform drift.** ID logic implemented separately in .NET and in backend
  services can diverge, producing codes that do not validate elsewhere.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- A lightweight P/Invoke wrapper over the Go-compiled native core, with no third-party
  dependencies and no Go toolchain at runtime.
- Clear exceptions that list the allowed alphabet and length range for manual entry.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.
- A least-privilege P/Invoke binding: no `System.Reflection`, no custom dynamic
  `DllImport` resolver, and no shell access; the native library uses standard .NET
  search paths. This reduces the vulnerability surface and avoids dynamic-code-execution
  capability flags from package security scanners.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** call `Validate` with `trim: true`; catch `HandyIdException` and show
  its message (including the allowed alphabet) to the operator.
- **Stable component seeds:** use distinct seeds for devices, orders, plots, and
  inspections. Seed mapping is namespace-based, not an authenticated binding: a code from
  another seed decodes to another slot. To reject cross-seed codes, use the optional short
  producer signature via the Go API or CLI with a distinct key per seed/component (this C#
  wrapper has no producer-signature API; see
  [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C++, C, CLI, and WASI, verified by shared golden vectors.

```csharp
// Create: slot 1 with seed "42" -> "y4PR" (string), print on the label.
string code = Generator.Encode("42", 1);

// Manual entry later: trim, validate, and show allowed characters on errors.
try
{
    ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true);
}
catch (HandyIdException error)
{
    Console.Error.WriteLine(error.Message); // includes the allowed alphabet
}
```

## Requirements

- **.NET 6+** (`HandyId.csproj` targets `net6.0`; tests run with the .NET 8 SDK)
- Platform C shared library from the matching `handyid-c-*` release zip. Place it next
  to your application or on the OS loader path (`DYLD_LIBRARY_PATH` on macOS,
  `LD_LIBRARY_PATH` on Linux, `PATH` on Windows); development builds can copy it from
  `dist/c/<os>-<arch>/`
- Each release supports .NET 6+; for older .NET versions, build or adapt from source:
  https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-csharp-<version>/
  src/HandyID.cs
  src/HandyId.csproj
  tests/HandyId.Tests.csproj
  tests/Program.cs
  README.md
  README.zh-CN.md
```

Add `HandyID.cs` to your project, or reference `HandyId.csproj`. Also copy the platform
native library (`libhandyid.so`, `libhandyid.dylib`, or `handyid.dll`) next to your built
application or expose its directory through the OS loader path.

## Quick start

```csharp
using HandyId;

string code = Generator.Encode("42", 1);          // "y4PR" (string)
long slot = Generator.Decode("42", code);         // 1 (long)
string shuffled = Generator.Alphabet("42");       // "n7RehD3arPTFt54fyHjJ" (string)
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true); // ("y4PR", 1) (ValidationResult)
bool ok = Generator.Valid("42", "Hae3");          // true (bool)
string normalized = Generator.Normalize(" 57DF\n"); // "57DF" (string)
Console.WriteLine($"{code} {slot} {checked.Code} {checked.Slot} {ok} {normalized}"); // "y4PR 1 y4PR 1 True 57DF" (string)
Console.WriteLine(Generator.TotalSlots);          // 4311578947360000 (long)
```

## Features

- **Human-error-first defaults** — alphabet `3457DFHJPRTaefhjnrty` (20 chars) excludes
  look-alike glyphs and confusing case pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`,
  `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`); manual-entry errors include the configured
  alphabet and length range.
- **Deterministic, reversible, collision-free** — exact inverse (default Feistel or cryptographic FF1); no runtime randomness, salt or collision retry.
- **Customizable** — optional custom printable-ASCII alphabet and custom length bounds
  (`1..32`, int64-safe) on every operation.
- **Cross-language golden vectors** — verified against the same frozen vectors as Go,
  Python, JS/TS, Java, C/C++, CLI and WASI.

### Optional features (off by default)

Enhanced mode: `Generator.EncodeWithFeatures(seed, slot, settingsJson: Generator.EnhancedSettings)`.

Cryptographic mode: `Generator.StructureSeed(master, settingsJson: Generator.CryptographicSettings)`, then `Generator.SeedEncode(structuredSeed, slot)` / `SeedDecode`; requires a high-entropy Structured Seed. Example: with `string master = "000102030405060708090a0b0c0d0e0f";` and `string structured = Generator.StructureSeed(master, settingsJson: Generator.CryptographicSettings);`, `Generator.SeedEncode(structured, 1)` returns `"PTPHtneHR3j3"` (string). With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```csharp
using HandyId;

// Basic short ID (all optional features off): 4 characters.
string basic = Generator.Encode("42", 1);                    // "y4PR" (string)

// Checksum only: default bounds 4–12 mean 3 data chars + 1 checksum char.
string checksum = Generator.EncodeWithFeatures("42", 1,
    settingsJson: Generator.ChecksumSettings);               // "43Ra" (string)

// Checksum aligned with the basic 4-character data part.
string aligned = Generator.EncodeWithFeatures("42", 1,
    minLength: 5, maxLength: 13, settingsJson: Generator.ChecksumSettings); // "y4PRf" (string)

// Enhanced: checksum + no adjacent identical characters.
string enhanced = Generator.EncodeWithFeatures("42", 1,
    settingsJson: Generator.EnhancedSettings);               // "r4JF" (string)

string seed = "use-a-high-entropy-seed";
string code = Generator.EncodeWithFeatures(seed, 1, settingsJson: Generator.EnhancedSettings); // "JD4H" (string)
if (Generator.DecodeWithFeatures(seed, code, settingsJson: Generator.EnhancedSettings) != 1
    || !Generator.ValidCodeWithFeatures(code, settingsJson: Generator.EnhancedSettings))
{
    throw new InvalidOperationException("round-trip failed");
}
string material = "0123456789abcdef";
string structured = Generator.StructureSeed(material,
    settingsJson: Generator.EnhancedSettings);
var keys = Generator.Keygen();
string signed = Generator.SeedSign(structured, keys.PrivateKey, "device-key");
if (!Generator.SeedVerifyJson(signed, keys.PublicKey).Contains("valid"))
{
    throw new InvalidOperationException("signature verification failed");
}
if (Generator.SeedDecode(signed, Generator.SeedEncode(signed, 42)) != 42
    || !Generator.SeedValidate(signed, Generator.SeedEncode(signed, 42)))
{
    throw new InvalidOperationException("structured seed recovery failed");
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md

The following optional features are disabled by default: `CapacityForOptions`, `CapacityForOptions128` (two-int64 `Int128` for values above int64), `AlphabetWithFeatures`, `EncodeWithFeatures`, `DecodeWithFeatures`, `ValidateCodeWithFeatures`, `ValidCodeWithFeatures`, `ValidateChecksum`, `SuggestCorrectionsJson`, profile helpers, Structured Seed helpers (`StructureSeed`, `GenerateSeed`, `MigrateLegacySeed`, `InspectSeedJson`, `SeedEncode`, `SeedDecode`, `SeedValidate`), and optional Ed25519 helpers (`Keygen`, `SeedSign`, `SeedVerifyJson`, `SeedRemoveSignature`). Requires .NET 6+ (the library targets `net6.0`; the test project uses the .NET 8 SDK). Settings constants: `ChecksumSettings`, `EnhancedSettings`, `CryptographicSettings`, `ReadabilityDefaultSettings`. Full config: [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).


## API summary

Namespace `HandyId`, static class `Generator`:

- Constants: `Generator.FormatVersion` (1), `MinLength` (4), `MaxLength` (12),
  `BaseAlphabet` (`"3457DFHJPRTaefhjnrty"`), `TotalSlots` (`4311578947360000L`).
- `HandyIdException` with `ErrorCode` (`invalid_seed`, `invalid_alphabet`,
  `invalid_length`, `exhausted`, `invalid_code`, `buffer_too_small`,
  `library_not_found`, `internal`).
- `ValidationResult(string Code, long Slot)`.

<table align="center">
  <thead>
    <tr>
      <th align="center">Method</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>Encode(seed, slot, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Slot → code</td>
    </tr>
    <tr>
      <td align="center"><code>Decode(seed, code, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Code → slot</td>
    </tr>
    <tr>
      <td align="center"><code>Validate(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Validate + reverse</td>
    </tr>
    <tr>
      <td align="center"><code>Valid(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Boolean validation</td>
    </tr>
    <tr>
      <td align="center"><code>Alphabet(seed, string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Seed-shuffled alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlotsForAlphabet(string? alphabet = null)</code></td>
      <td align="center">Capacity for an alphabet (default bounds)</td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)</code></td>
      <td align="center">Capacity for alphabet + lengths</td>
    </tr>
    <tr>
      <td align="center"><code>Normalize(input)</code>, <code>ValidateSeed(seed)</code>, <code>ValidCode(code)</code></td>
      <td align="center">Helpers</td>
    </tr>
  </tbody>
</table>

`null`/empty alphabet selects the default; `0` length bounds select defaults 4/12.

## Custom alphabet and length examples

```csharp
using HandyId;

// Default alphabet (seed 42)
Generator.Alphabet("42");          // "n7RehD3arPTFt54fyHjJ" (string)
Generator.Encode("42", 1);         // "y4PR" (string)
Generator.Encode("42", 42);        // "JaD3" (string)
Generator.Encode("42", 160000);    // "fDjP" (string)
Generator.Encode("42", 160001);    // "y4hPR" (string)
Generator.Encode("42", 4311578947360000L); // "TtaTfDy5eejP" (string)

// Hexadecimal alphabet
string hexAlphabet = "0123456789ABCDEF";
Generator.Alphabet("42", hexAlphabet);                 // "46213DCBA87590EF" (string)
Generator.Encode("42", 1, hexAlphabet);                // "6E3C" (string)
Generator.Encode("42", 42, hexAlphabet);               // "3137" (string)
Generator.Decode("42", "3137", hexAlphabet);           // 42 (long)
Generator.Encode("42", 300239975153664L, hexAlphabet); // "C52F865344E6" (string)
Generator.TotalSlotsForAlphabet(hexAlphabet);          // 300239975153664 (long)

// Binary alphabet
string binaryAlphabet = "01";
Generator.Encode("42", 42, binaryAlphabet);   // "11111" (string)
Generator.Encode("42", 8176, binaryAlphabet); // "010001100001" (string)
Generator.TotalSlotsForAlphabet(binaryAlphabet); // 8176 (long)

// Custom length bounds (default alphabet, 2..4)
Generator.Encode("42", 1, null, 2, 4);      // "4R" (string)
Generator.Encode("42", 42, null, 2, 4);     // "54" (string)
Generator.Encode("42", 400, null, 2, 4);    // "DP" (string)
Generator.Encode("42", 401, null, 2, 4);    // "43R" (string)
Generator.Encode("42", 168400, null, 2, 4); // "fDjP" (string)
Generator.TotalSlotsForOptions(null, 2, 4); // 168400 (long)
Generator.Validate("42", "  4R ", trim: true, minLength: 2, maxLength: 4);
// ValidationResult { Code = 4R, Slot = 1 } (ValidationResult)

// Custom alphabet + custom lengths
Generator.Encode("42", 42, hexAlphabet, 2, 4);    // "DC" (string)
Generator.Encode("42", 257, hexAlphabet, 2, 4);   // "EBC" (string)
Generator.Encode("42", 69888, hexAlphabet, 2, 4); // "86E6" (string)
Generator.TotalSlotsForOptions(hexAlphabet, 2, 4); // 69888 (long)

// Errors
try {
    Generator.Encode("42", 1, "aab");       // throws HandyIdException; ErrorCode == "invalid_alphabet" (string)
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);     // "invalid_alphabet" (string)
}
try {
    Generator.Encode("42", 1, null, 5, 3);  // throws HandyIdException; ErrorCode == "invalid_length" (string)
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);     // "invalid_length" (string)
}
```

Seed mapping is namespace-based, not an authenticated binding: a well-formed code from
another seed decodes to a different slot under the current seed, and format/checksum
validation does not establish seed provenance. Route codes by component context and persist
seed + alphabet + length bounds with stored IDs. If you must reject codes from another
component/seed, use the optional short producer signature with a distinct producer key per
seed/component (wrong-key or tampered tags fail with `id_signature_verification_failed`);
the checksum is seed-independent, and sharing one key across seeds still verifies a
wrong-seed code and decodes it to another slot. This C# wrapper does not expose the
producer-signature API—use the Go API (`Options.Signature`, `SignSlot`/`VerifySignedID`)
or CLI (`-producer-key`). A 4-character tag is a lightweight online check; offline
verification needs at least 128 bits of tag entropy (30 characters at base 20) or
Ed25519-signed Structured Seeds with a trusted public key for seed provenance. See
[root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

## Complete API examples (every exposed C# symbol)

```csharp
using HandyId;

string hexAlphabet = "0123456789ABCDEF";

// Constants
Console.WriteLine(Generator.FormatVersion); // 1 (int)
Console.WriteLine(Generator.MinLength);     // 4 (int)
Console.WriteLine(Generator.MaxLength);     // 12 (int)
Console.WriteLine(Generator.BaseAlphabet);  // "3457DFHJPRTaefhjnrty" (string)
Console.WriteLine(Generator.TotalSlots);    // 4311578947360000 (long)

// Helpers
Console.WriteLine(Generator.Normalize(" 57DF\n"));  // "57DF" (string)
Console.WriteLine(Generator.ValidateSeed("42"));    // True (bool)
Console.WriteLine(Generator.ValidateSeed("   "));   // False (bool)
Console.WriteLine(Generator.ValidCode("y4PR"));     // True (bool)
Console.WriteLine(Generator.ValidCode("579d"));     // False (bool)

// Alphabet overloads
Console.WriteLine(Generator.Alphabet("42"));                       // "n7RehD3arPTFt54fyHjJ" (string)
Console.WriteLine(Generator.Alphabet("42", hexAlphabet));          // "46213DCBA87590EF" (string)
Console.WriteLine(Generator.Alphabet("42", null, 2, 4));           // "n7RehD3arPTFt54fyHjJ" (string)

// Encode / decode (recover the original slot)
Console.WriteLine(Generator.Encode("42", 1));                      // "y4PR" (string)
Console.WriteLine(Generator.Encode("42", 42));                     // "JaD3" (string)
Console.WriteLine(Generator.Encode("42", 42, hexAlphabet));        // "3137" (string)
Console.WriteLine(Generator.Encode("42", 1, null, 2, 4));          // "4R" (string)
Console.WriteLine(Generator.Encode("42", 42, hexAlphabet, 2, 4));  // "DC" (string)
Console.WriteLine(Generator.Decode("42", "y4PR"));                 // 1 (long)
Console.WriteLine(Generator.Decode("42", "3137", hexAlphabet));    // 42 (long)
Console.WriteLine(Generator.Decode("42", "4R", null, 2, 4));       // 1 (long)
Console.WriteLine(Generator.Decode("42", "DC", hexAlphabet, 2, 4)); // 42 (long)

// Validate / valid
ValidationResult result = Generator.Validate("42", "  y4PR\n", trim: true);
Console.WriteLine($"{result.Code} {result.Slot}"); // "y4PR 1" (string)
Console.WriteLine(Generator.Validate("42", "y4PR").Slot); // 1 (long)
Console.WriteLine(Generator.Validate("42", " 4R ", true, null, 2, 4).Slot); // 1 (long)
Console.WriteLine(Generator.Valid("42", "Hae3"));                    // True (bool)
Console.WriteLine(Generator.Valid("42", "Hae3", false));             // True (bool)
Console.WriteLine(Generator.Valid("42", "DC", false, hexAlphabet, 2, 4)); // True (bool)
Console.WriteLine(Generator.Valid("42", "579d"));                    // False (bool)

// Capacity helpers
Console.WriteLine(Generator.TotalSlotsForAlphabet(hexAlphabet)); // 300239975153664 (long)
Console.WriteLine(Generator.TotalSlotsForOptions(null, 2, 4));          // 168400 (long)
Console.WriteLine(Generator.TotalSlotsForOptions(hexAlphabet, 2, 4));   // 69888 (long)

// Every error code via HandyIdException.ErrorCode
Action[] errors = {
    () => Generator.Encode("   ", 1),             // throws HandyIdException; ErrorCode == "invalid_seed" (string)
    () => Generator.Encode("42", 1, "aab"),       // throws HandyIdException; ErrorCode == "invalid_alphabet" (string)
    () => Generator.Encode("42", 1, null, 5, 3),  // throws HandyIdException; ErrorCode == "invalid_length" (string)
    () => Generator.Encode("42", 0, null, 2, 4),  // throws HandyIdException; ErrorCode == "exhausted" (string)
    () => Generator.Decode("42", "579d"),         // throws HandyIdException; ErrorCode == "invalid_code" (string)
};
foreach (Action run in errors) {
    try {
        run();
    } catch (HandyIdException error) {
        Console.WriteLine(error.ErrorCode);
    }
}
```

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- C ABI reference: https://github.com/FachengG/handyid/blob/main/bindings/c/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
