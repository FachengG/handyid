# handyid for Java

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes.**

`handyid` generates deterministic, reversible identifiers for handwritten workflows — IoT
labels, farm records, takeaway tickets, clothing labels, outdoor delivery and inspection
slips, maintenance logs. Codes start at four characters by default, avoid look-alike
glyphs, and reverse back to their slot without a database.

The Java binding calls the **Go-compiled native core** through the standard
`java.lang.foreign` Foreign Function & Memory (FFM) API. Encode/decode/validate run as
compiled Go machine code (fast, collision-free, deterministic) with **no third-party
libraries** and no Go toolchain needed at runtime.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Requirements

- **JDK 22+** (FFM finalized in JDK 22; no JNA/JNI dependency)
- Run with `--enable-native-access=ALL-UNNAMED` to avoid native-access warnings
- Platform C shared library (`libhandyid.so` / `libhandyid.dylib` / `handyid.dll`) from
  the matching `handyid-c-*` release zip, discovered via `-Dhandyid.library=/path`,
  `HANDYID_LIBRARY`, or `dist/c/<os>-<arch>/`
- Each release supports major runtimes from the four years before its release date; JDK
  22+ is required for the standard FFM API (older JDKs can adapt the binding or use the
  CLI/C versions)

## Release zip layout

```text
handyid-java-<version>/
  handyid.jar
  README.md
```

```bash
javac --release 22 -cp handyid.jar MyApp.java
java --enable-native-access=ALL-UNNAMED -cp .:handyid.jar \
  -Dhandyid.library=/path/to/libhandyid.so MyApp
```

## Quick start

```java
import handyid.HandyID;

public class Main {
    public static void main(String[] args) {
        String code = HandyID.encode("42", 1);      // "y4PR"
        long slot = HandyID.decode("42", code);     // 1
        String alphabet = HandyID.alphabet("42");   // n7RehD3arPTFt54fyHjJ

        HandyID.ValidationResult checked =
            HandyID.validate("42", "  y4PR\n", true); // ("y4PR", 1)
        System.out.println(code + " " + slot + " " + checked.code() + " " + checked.slot());

        System.out.println(HandyID.valid("42", "Hae3"));   // true
        System.out.println(HandyID.normalize(" 57DF\n")); // "57DF"
    }
}
```

## Features

- **Human-error-first defaults** — alphabet `3457DFHJPRTaefhjnrty` (20 chars) excludes
  look-alike glyphs and confusing case pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`,
  `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`); manual-entry errors include the configured
  alphabet and length range.
- **Deterministic, reversible, collision-free** — mathematical bijection per width
  segment; no runtime randomness, salt, or collision retry.
- **Customizable** — custom printable-ASCII alphabet and custom length bounds (`1..32`,
  int64-safe) on every operation; capacity is always computed from the configuration.
- **Cross-language golden vectors** — verified against the same frozen vectors as Go,
  Python, JS/TS, C#, C/C++, CLI and WASI.

## API summary

Constants: `HandyID.FORMAT_VERSION` (1), `MIN_LENGTH` (4), `MAX_LENGTH` (12),
`TOTAL_SLOTS` (`4311578947360000L`), `BASE_ALPHABET` (`"3457DFHJPRTaefhjnrty"`).

Records/types: `ValidationResult(code, slot)`, `HandyIDException` with `errorCode()`
(`invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`, `invalid_code`,
`buffer_too_small`, `library_not_found`, `internal`).

Methods (all static, stateless, thread-safe):

<table align="center">
  <thead>
    <tr>
      <th align="center">Method</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>encode(seed, slot[, alphabet[, minLength, maxLength]])</code></td>
      <td align="center">Slot → code</td>
    </tr>
    <tr>
      <td align="center"><code>decode(seed, code[, alphabet[, minLength, maxLength]])</code></td>
      <td align="center">Code → slot (exact)</td>
    </tr>
    <tr>
      <td align="center"><code>validate(seed, input[, trim[, alphabet[, minLength, maxLength]]])</code></td>
      <td align="center">Validate and reverse</td>
    </tr>
    <tr>
      <td align="center"><code>valid(seed, input[, trim[, alphabet[, minLength, maxLength]]])</code></td>
      <td align="center">Boolean validation</td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(seed[, customAlphabet[, minLength, maxLength]])</code></td>
      <td align="center">Seed-shuffled alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>totalSlots([alphabet[, minLength, maxLength]])</code></td>
      <td align="center">Compute capacity</td>
    </tr>
    <tr>
      <td align="center"><code>normalize(input)</code>, <code>validateSeed(seed)</code>, <code>validCode(code)</code></td>
      <td align="center">Helpers</td>
    </tr>
  </tbody>
</table>

`0` for length bounds selects defaults 4/12; `null`/empty alphabet selects the default.
Invalid-code messages include the configured alphabet and length range.

## Custom alphabet and length examples

```java
import handyid.HandyID;

// Default alphabet (seed 42)
HandyID.alphabet("42");                    // n7RehD3arPTFt54fyHjJ
HandyID.encode("42", 1);                   // y4PR
HandyID.encode("42", 42);                  // JaD3
HandyID.encode("42", 160000);              // fDjP
HandyID.encode("42", 160001);              // y4hPR
HandyID.encode("42", 4311578947360000L);   // TtaTfDy5eejP

// Hexadecimal alphabet
HandyID.alphabet("42", "0123456789ABCDEF");                    // 46213DCBA87590EF
HandyID.encode("42", 1, "0123456789ABCDEF");                   // 6E3C
HandyID.encode("42", 42, "0123456789ABCDEF");                  // 3137
HandyID.decode("42", "3137", "0123456789ABCDEF");              // 42
HandyID.encode("42", 300239975153664L, "0123456789ABCDEF");    // C52F865344E6
HandyID.totalSlots("0123456789ABCDEF");                        // 300239975153664

// Binary alphabet
HandyID.encode("42", 42, "01");            // 11111
HandyID.encode("42", 8176, "01");          // 010001100001
HandyID.totalSlots("01");                  // 8176

// Length bounds with default alphabet
HandyID.encode("42", 1, null, 2, 4);       // 4R
HandyID.encode("42", 42, null, 2, 4);      // 54
HandyID.encode("42", 400, null, 2, 4);     // DP
HandyID.encode("42", 401, null, 2, 4);     // 43R
HandyID.encode("42", 168400, null, 2, 4);  // fDjP
HandyID.totalSlots(null, 2, 4);            // 168400
HandyID.validate("42", "  4R ", true, null, 2, 4); // ValidationResult[code=4R, slot=1]

// Custom alphabet + custom lengths
HandyID.encode("42", 42, "0123456789ABCDEF", 2, 4); // DC
HandyID.encode("42", 257, "0123456789ABCDEF", 2, 4); // EBC
HandyID.encode("42", 69888, "0123456789ABCDEF", 2, 4); // 86E6
HandyID.totalSlots("0123456789ABCDEF", 2, 4);       // 69888

// Errors
try {
    HandyID.encode("42", 1, "aab");        // invalid_alphabet
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // invalid_alphabet
}
try {
    HandyID.encode("42", 1, null, 5, 3);   // invalid_length
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // invalid_length
}
```

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

## Complete API examples (every exposed Java symbol)

```java
import handyid.HandyID;

public class Examples {
    public static void main(String[] args) {
        // Constants
        System.out.println(HandyID.FORMAT_VERSION); // 1
        System.out.println(HandyID.MIN_LENGTH);     // 4
        System.out.println(HandyID.MAX_LENGTH);     // 12
        System.out.println(HandyID.TOTAL_SLOTS);    // 4311578947360000
        System.out.println(HandyID.BASE_ALPHABET);  // 3457DFHJPRTaefhjnrty

        // Helpers
        System.out.println(HandyID.normalize(" 57DF\n"));     // 57DF
        System.out.println(HandyID.validateSeed("42"));      // true
        System.out.println(HandyID.validateSeed("   "));     // false
        System.out.println(HandyID.validCode("y4PR"));       // true
        System.out.println(HandyID.validCode("579d"));       // false

        // Alphabet overloads
        System.out.println(HandyID.alphabet("42"));                       // n7RehD3arPTFt54fyHjJ
        System.out.println(HandyID.alphabet("42", "0123456789ABCDEF"));   // 46213DCBA87590EF
        System.out.println(HandyID.alphabet("42", null, 2, 4));           // n7RehD3arPTFt54fyHjJ

        // Encode / decode recover overloads
        System.out.println(HandyID.encode("42", 1));                      // y4PR
        System.out.println(HandyID.encode("42", 42));                     // JaD3
        System.out.println(HandyID.encode("42", 42, "0123456789ABCDEF")); // 3137
        System.out.println(HandyID.encode("42", 1, null, 2, 4));          // 4R
        System.out.println(HandyID.encode("42", 42, "0123456789ABCDEF", 2, 4)); // DC
        System.out.println(HandyID.decode("42", "y4PR"));                 // 1
        System.out.println(HandyID.decode("42", "3137", "0123456789ABCDEF")); // 42
        System.out.println(HandyID.decode("42", "4R", null, 2, 4));       // 1
        System.out.println(HandyID.decode("42", "DC", "0123456789ABCDEF", 2, 4)); // 42

        // Validate / valid overloads
        HandyID.ValidationResult result = HandyID.validate("42", "  y4PR\n", true);
        System.out.println(result.code() + " " + result.slot()); // y4PR 1
        System.out.println(HandyID.validate("42", "y4PR").slot()); // 1
        System.out.println(HandyID.validate("42", " 4R ", true, null, 2, 4).slot()); // 1
        System.out.println(HandyID.valid("42", "Hae3"));                    // true
        System.out.println(HandyID.valid("42", "Hae3", false));             // true
        System.out.println(HandyID.valid("42", "DC", false, "0123456789ABCDEF", 2, 4)); // true
        System.out.println(HandyID.valid("42", "579d"));                    // false

        // totalSlots overloads
        System.out.println(HandyID.totalSlots());                            // 4311578947360000
        System.out.println(HandyID.totalSlots("0123456789ABCDEF"));          // 300239975153664
        System.out.println(HandyID.totalSlots(null, 2, 4));                  // 168400
        System.out.println(HandyID.totalSlots("0123456789ABCDEF", 2, 4));    // 69888

        // Every error code via HandyIDException.errorCode()
        Runnable[] errors = {
            () -> HandyID.encode("   ", 1),                    // invalid_seed
            () -> HandyID.encode("42", 1, "aab"),              // invalid_alphabet
            () -> HandyID.encode("42", 1, null, 5, 3),         // invalid_length
            () -> HandyID.encode("42", 0, null, 2, 4),         // exhausted
            () -> HandyID.decode("42", "579d"),                // invalid_code
        };
        for (Runnable action : errors) {
            try {
                action.run();
            } catch (HandyID.HandyIDException error) {
                System.out.println(error.errorCode());
            }
        }
        // LibraryError is surfaced as errorCode() == "library_not_found" when the
        // native shared library cannot be loaded.
    }
}
```


## Links

- Repository and full docs: https://github.com/FachengG/handyid
- C ABI reference: https://github.com/FachengG/handyid/blob/main/bindings/c/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md

## License

MIT License. Copyright (c) 2026 Facheng Guo.
