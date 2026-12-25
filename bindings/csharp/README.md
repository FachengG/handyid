# handyid for C# / .NET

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

## Requirements

- **.NET 6+** (`HandyId.csproj` targets `net6.0`; tests run with the .NET 8 SDK)
- Platform C shared library from the matching `handyid-c-*` release zip. It is discovered
  from `HANDYID_LIBRARY`, or `dist/c/<os>-<arch>/` relative to the working directory or
  application base directory
- Each release supports major runtimes from the four years before its release date; for
  older .NET versions, build/adapt from source: https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-csharp-<version>/
  src/HandyID.cs
  src/HandyId.csproj
  tests/HandyId.Tests.csproj
  tests/Program.cs
  README.md
```

Add `HandyID.cs` to your project, or reference `HandyId.csproj`. Also provide the
platform native library (for example set `HANDYID_LIBRARY=/path/to/libhandyid.so`).

## Quick start

```csharp
using HandyId;

string code = Generator.Encode("42", 1);          // "y4PR"
long slot = Generator.Decode("42", code);         // 1
string shuffled = Generator.Alphabet("42");       // n7RehD3arPTFt54fyHjJ
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true); // ("y4PR", 1)
bool ok = Generator.Valid("42", "Hae3");          // true
string normalized = Generator.Normalize(" 57DF\n"); // "57DF"
Console.WriteLine($"{code} {slot} {checked.Code} {checked.Slot} {ok} {normalized}");
Console.WriteLine(Generator.TotalSlots);          // 4311578947360000
```

## Features

- **Human-error-first defaults** — alphabet `3457DFHJPRTaefhjnrty` (20 chars) excludes
  look-alike glyphs and confusing case pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`,
  `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`); manual-entry errors include the configured
  alphabet and length range.
- **Deterministic, reversible, collision-free** — exact Feistel inverse; no runtime
  randomness, salt or collision retry.
- **Customizable** — optional custom printable-ASCII alphabet and custom length bounds
  (`1..32`, int64-safe) on every operation.
- **Cross-language golden vectors** — verified against the same frozen vectors as Go,
  Python, JS/TS, Java, C/C++, CLI and WASI.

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
Generator.Alphabet("42");          // n7RehD3arPTFt54fyHjJ
Generator.Encode("42", 1);         // y4PR
Generator.Encode("42", 42);        // JaD3
Generator.Encode("42", 160000);    // fDjP
Generator.Encode("42", 160001);    // y4hPR
Generator.Encode("42", 4311578947360000L); // TtaTfDy5eejP

// Hexadecimal alphabet
Generator.Alphabet("42", "0123456789ABCDEF");                 // 46213DCBA87590EF
Generator.Encode("42", 1, "0123456789ABCDEF");                // 6E3C
Generator.Encode("42", 42, "0123456789ABCDEF");               // 3137
Generator.Decode("42", "3137", "0123456789ABCDEF");           // 42
Generator.Encode("42", 300239975153664L, "0123456789ABCDEF"); // C52F865344E6
Generator.TotalSlotsForAlphabet("0123456789ABCDEF");          // 300239975153664

// Binary alphabet
Generator.Encode("42", 42, "01");   // 11111
Generator.Encode("42", 8176, "01"); // 010001100001
Generator.TotalSlotsForAlphabet("01"); // 8176

// Custom length bounds (default alphabet, 2..4)
Generator.Encode("42", 1, null, 2, 4);      // 4R
Generator.Encode("42", 42, null, 2, 4);     // 54
Generator.Encode("42", 400, null, 2, 4);    // DP
Generator.Encode("42", 401, null, 2, 4);    // 43R
Generator.Encode("42", 168400, null, 2, 4); // fDjP
Generator.TotalSlotsForOptions(null, 2, 4); // 168400
Generator.Validate("42", "  4R ", trim: true, minLength: 2, maxLength: 4);
// ValidationResult { Code = "4R", Slot = 1 }

// Custom alphabet + custom lengths
Generator.Encode("42", 42, "0123456789ABCDEF", 2, 4);    // DC
Generator.Encode("42", 257, "0123456789ABCDEF", 2, 4);   // EBC
Generator.Encode("42", 69888, "0123456789ABCDEF", 2, 4); // 86E6
Generator.TotalSlotsForOptions("0123456789ABCDEF", 2, 4); // 69888

// Errors
try {
    Generator.Encode("42", 1, "aab");       // invalid_alphabet
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);
}
try {
    Generator.Encode("42", 1, null, 5, 3);  // invalid_length
} catch (HandyIdException error) {
    Console.WriteLine(error.ErrorCode);
}
```

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

## Complete API examples (every exposed C# symbol)

```csharp
using HandyId;

// Constants
Console.WriteLine(Generator.FormatVersion); // 1
Console.WriteLine(Generator.MinLength);     // 4
Console.WriteLine(Generator.MaxLength);     // 12
Console.WriteLine(Generator.BaseAlphabet);  // 3457DFHJPRTaefhjnrty
Console.WriteLine(Generator.TotalSlots);    // 4311578947360000

// Helpers
Console.WriteLine(Generator.Normalize(" 57DF\n"));  // 57DF
Console.WriteLine(Generator.ValidateSeed("42"));    // True
Console.WriteLine(Generator.ValidateSeed("   "));   // False
Console.WriteLine(Generator.ValidCode("y4PR"));     // True
Console.WriteLine(Generator.ValidCode("579d"));     // False

// Alphabet overloads
Console.WriteLine(Generator.Alphabet("42"));                       // n7RehD3arPTFt54fyHjJ
Console.WriteLine(Generator.Alphabet("42", "0123456789ABCDEF"));   // 46213DCBA87590EF
Console.WriteLine(Generator.Alphabet("42", null, 2, 4));           // n7RehD3arPTFt54fyHjJ

// Encode / decode (recover the original slot)
Console.WriteLine(Generator.Encode("42", 1));                      // y4PR
Console.WriteLine(Generator.Encode("42", 42));                     // JaD3
Console.WriteLine(Generator.Encode("42", 42, "0123456789ABCDEF")); // 3137
Console.WriteLine(Generator.Encode("42", 1, null, 2, 4));          // 4R
Console.WriteLine(Generator.Encode("42", 42, "0123456789ABCDEF", 2, 4)); // DC
Console.WriteLine(Generator.Decode("42", "y4PR"));                 // 1
Console.WriteLine(Generator.Decode("42", "3137", "0123456789ABCDEF")); // 42
Console.WriteLine(Generator.Decode("42", "4R", null, 2, 4));       // 1
Console.WriteLine(Generator.Decode("42", "DC", "0123456789ABCDEF", 2, 4)); // 42

// Validate / valid
ValidationResult result = Generator.Validate("42", "  y4PR\n", trim: true);
Console.WriteLine($"{result.Code} {result.Slot}"); // y4PR 1
Console.WriteLine(Generator.Validate("42", "y4PR").Slot); // 1
Console.WriteLine(Generator.Validate("42", " 4R ", true, null, 2, 4).Slot); // 1
Console.WriteLine(Generator.Valid("42", "Hae3"));                    // True
Console.WriteLine(Generator.Valid("42", "Hae3", false));             // True
Console.WriteLine(Generator.Valid("42", "DC", false, "0123456789ABCDEF", 2, 4)); // True
Console.WriteLine(Generator.Valid("42", "579d"));                    // False

// Capacity helpers
Console.WriteLine(Generator.TotalSlotsForAlphabet("0123456789ABCDEF")); // 300239975153664
Console.WriteLine(Generator.TotalSlotsForOptions(null, 2, 4));          // 168400
Console.WriteLine(Generator.TotalSlotsForOptions("0123456789ABCDEF", 2, 4)); // 69888

// Every error code via HandyIdException.ErrorCode
Action[] errors = {
    () => Generator.Encode("   ", 1),             // invalid_seed
    () => Generator.Encode("42", 1, "aab"),       // invalid_alphabet
    () => Generator.Encode("42", 1, null, 5, 3),  // invalid_length
    () => Generator.Encode("42", 0, null, 2, 4),  // exhausted
    () => Generator.Decode("42", "579d"),         // invalid_code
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

## License

MIT License. Copyright (c) 2026 Facheng Guo.
