English | [简体中文](README.zh-CN.md)

# handyID for Java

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

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten field IDs are error-prone.** IoT labels, farm records, takeaway tickets,
  clothing labels, delivery slips, and maintenance logs are copied by hand;
  look-alike glyphs (`0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`) and case pairs (`K/k`)
  are easily misread.
- **Errors stay unseen.** A mistyped character can still look like a valid code; the
  mismatch appears only later when a device, order, or record cannot be matched.
- **Offline and embedded Java.** Handheld and industrial Java applications cannot always
  reach a database to resolve or validate an ID.
- **Cross-platform drift.** Reimplementing ID logic in Java and in backend services can
  produce incompatible encodings.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- A standard-library-only binding using `java.lang.foreign` (JDK 22+) over the
  Go-compiled native core — no JNA/JNI and no Go toolchain at runtime.
- Clear exceptions that include the configured alphabet and length range for manual
  entry.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** call `validate` with `trim = true`; catch `HandyIDException` and
  display its message (which includes the allowed alphabet) to the operator.
- **Stable component seeds:** use distinct seeds for devices, orders, plots, and
  inspections. Seed mapping is namespace-based, not an authenticated binding: a code from
  another seed decodes to another slot. To reject cross-seed codes, use the optional short
  producer signature via the Go API or CLI with a distinct key per seed/component (this
  Java wrapper has no producer-signature API; see
  [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, C#, C++, C, CLI, and WASI, verified by shared golden vectors.

```java
// Create: slot 1 with seed "42" -> "y4PR" (String), print on the label.
String code = HandyID.encode("42", 1);

// Manual entry later: trim, validate, and show allowed characters on errors.
try {
    HandyID.ValidationResult checked = HandyID.validate("42", "  y4PR\n", true);
} catch (HandyID.HandyIDException error) {
    System.err.println(error.getMessage()); // includes allowed alphabet
}
```

## Requirements

- **JDK 22+** (FFM finalized in JDK 22; no JNA/JNI dependency)
- Run with `--enable-native-access=ALL-UNNAMED` to avoid native-access warnings
- Platform C shared library (`libhandyid.so` / `libhandyid.dylib` / `handyid.dll`) from
  the matching `handyid-c-*` release zip, discovered via `-Dhandyid.library=/path`,
  `HANDYID_LIBRARY`, or `dist/c/<os>-<arch>/`
- Each release supports JDK 22+ (required for the standard FFM API); older JDKs can
  adapt the binding or use the CLI/C versions

## Release zip layout

```text
handyid-java-<version>/
  handyid.jar
  README.md
  README.zh-CN.md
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
        String code = HandyID.encode("42", 1);      // "y4PR" (String)
        long slot = HandyID.decode("42", code);     // 1 (long)
        String alphabet = HandyID.alphabet("42");   // "n7RehD3arPTFt54fyHjJ" (String)

        HandyID.ValidationResult checked =
            HandyID.validate("42", "  y4PR\n", true); // ("y4PR", 1) (HandyID.ValidationResult)
        System.out.println(code + " " + slot + " " + checked.code() + " " + checked.slot()); // "y4PR 1 y4PR 1" (String)

        System.out.println(HandyID.valid("42", "Hae3"));   // true (boolean)
        System.out.println(HandyID.normalize(" 57DF\n")); // "57DF" (String)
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

### Optional features (off by default)

Enhanced mode: `HandyID.encodeWithFeatures(seed, slot, null, 0, 0, HandyID.ENHANCED_SETTINGS)`.

Cryptographic mode: `HandyID.structureSeed(master, null, 0, 0, HandyID.CRYPTOGRAPHIC_SETTINGS)`, then `HandyID.seedEncode(structuredSeed, slot)` / `seedDecode`; requires a high-entropy Structured Seed. Example: with `String master = "000102030405060708090a0b0c0d0e0f";` and `String structured = HandyID.structureSeed(master, null, 0, 0, HandyID.CRYPTOGRAPHIC_SETTINGS);`, `HandyID.seedEncode(structured, 1)` returns `"PTPHtneHR3j3"` (String). With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```java
// Basic short ID (all optional features off): 4 characters.
String basic = HandyID.encode("42", 1);                                   // "y4PR" (String)

// Checksum only: default bounds 4–12 mean 3 data chars + 1 checksum char.
String checksum = HandyID.encodeWithFeatures("42", 1, null, 0, 0,
        HandyID.CHECKSUM_SETTINGS);                                       // "43Ra" (String)

// Checksum aligned with the basic 4-character data part.
String aligned = HandyID.encodeWithFeatures("42", 1, null, 5, 13,
        HandyID.CHECKSUM_SETTINGS);                                       // "y4PRf" (String)

// Enhanced: checksum + no adjacent identical characters.
String enhanced = HandyID.encodeWithFeatures("42", 1, null, 0, 0,
        HandyID.ENHANCED_SETTINGS);                                       // "r4JF" (String)

String seed = "use-a-high-entropy-seed";
String code = HandyID.encodeWithFeatures(seed, 1, null, 0, 0, HandyID.ENHANCED_SETTINGS); // "JD4H" (String)
long slot = HandyID.decodeWithFeatures(seed, code, null, 0, 0, HandyID.ENHANCED_SETTINGS); // 1 (long)
if (slot != 1 || !HandyID.validCodeWithFeatures(code, null, 0, 0, HandyID.ENHANCED_SETTINGS)) {
    throw new IllegalStateException("round-trip failed");
}
if (!HandyID.suggestCorrectionsJSON(code, null, 0, 0, HandyID.ENHANCED_SETTINGS, 0, false)
        .contains("\"VALID\"")) {
    throw new IllegalStateException("expected valid code");
}
String material = "0123456789abcdef";
String structured = HandyID.structureSeed(material, null, 0, 0,
        HandyID.ENHANCED_SETTINGS);
HandyID.Ed25519KeyPair keys = HandyID.keygen();
String signed = HandyID.seedSign(structured, keys.privateKey(), "device-key");
if (!HandyID.seedVerifyJSON(signed, keys.publicKey()).contains("\"valid\"")) {
    throw new IllegalStateException("signature verification failed");
}
if (HandyID.seedDecode(signed, HandyID.seedEncode(signed, 42)) != 42) {
    throw new IllegalStateException("structured seed recovery failed");
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/java/README.md

The following optional features are disabled by default: `capacityForOptions`, `capacityForOptions128`, `alphabetWithFeatures`, `encodeWithFeatures`, `decodeWithFeatures`, `validateCodeWithFeatures`, `validCodeWithFeatures`, `validateChecksum`, `suggestCorrectionsJSON`, profile helpers, Structured Seed helpers (`structureSeed`, `generateSeed`, `migrateLegacySeed`, `inspectSeedJSON`, `seedEncode`, `seedDecode`, `seedValidate`) and optional Ed25519 helpers (`keygen`, `seedSign`, `seedVerifyJSON`, `seedRemoveSignature`). Settings JSON constants: `CHECKSUM_SETTINGS`, `ENHANCED_SETTINGS`, `CRYPTOGRAPHIC_SETTINGS`, `READABILITY_DEFAULT_SETTINGS`. Full config: [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).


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
HandyID.alphabet("42");                    // "n7RehD3arPTFt54fyHjJ" (String)
HandyID.encode("42", 1);                   // "y4PR" (String)
HandyID.encode("42", 42);                  // "JaD3" (String)
HandyID.encode("42", 160000);              // "fDjP" (String)
HandyID.encode("42", 160001);              // "y4hPR" (String)
HandyID.encode("42", 4311578947360000L);   // "TtaTfDy5eejP" (String)

// Hexadecimal alphabet
String hexAlphabet = "0123456789ABCDEF";
HandyID.alphabet("42", hexAlphabet);                    // "46213DCBA87590EF" (String)
HandyID.encode("42", 1, hexAlphabet);                   // "6E3C" (String)
HandyID.encode("42", 42, hexAlphabet);                  // "3137" (String)
HandyID.decode("42", "3137", hexAlphabet);              // 42 (long)
HandyID.encode("42", 300239975153664L, hexAlphabet);    // "C52F865344E6" (String)
HandyID.totalSlots(hexAlphabet);                        // 300239975153664 (long)

// Binary alphabet
String binaryAlphabet = "01";
HandyID.encode("42", 42, binaryAlphabet);            // "11111" (String)
HandyID.encode("42", 8176, binaryAlphabet);          // "010001100001" (String)
HandyID.totalSlots(binaryAlphabet);                  // 8176 (long)

// Length bounds with default alphabet
HandyID.encode("42", 1, null, 2, 4);       // "4R" (String)
HandyID.encode("42", 42, null, 2, 4);      // "54" (String)
HandyID.encode("42", 400, null, 2, 4);     // "DP" (String)
HandyID.encode("42", 401, null, 2, 4);     // "43R" (String)
HandyID.encode("42", 168400, null, 2, 4);  // "fDjP" (String)
HandyID.totalSlots(null, 2, 4);            // 168400 (long)
HandyID.validate("42", "  4R ", true, null, 2, 4); // ValidationResult[code=4R, slot=1] (HandyID.ValidationResult)

// Custom alphabet + custom lengths
HandyID.encode("42", 42, hexAlphabet, 2, 4); // "DC" (String)
HandyID.encode("42", 257, hexAlphabet, 2, 4); // "EBC" (String)
HandyID.encode("42", 69888, hexAlphabet, 2, 4); // "86E6" (String)
HandyID.totalSlots(hexAlphabet, 2, 4);       // 69888 (long)

// Errors
try {
    HandyID.encode("42", 1, "aab");        // throws HandyIDException; errorCode() == "invalid_alphabet" (String)
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // "invalid_alphabet" (String)
}
try {
    HandyID.encode("42", 1, null, 5, 3);   // throws HandyIDException; errorCode() == "invalid_length" (String)
} catch (HandyID.HandyIDException e) {
    System.out.println(e.errorCode());     // "invalid_length" (String)
}
```

Seed mapping is namespace-based, not an authenticated binding: a well-formed code from
another seed decodes to a different slot under the current seed, and format/checksum
validation does not establish seed provenance. Route codes by component context and persist
seed + alphabet + length bounds with stored IDs. If you must reject codes from another
component/seed, use the optional short producer signature with a distinct producer key per
seed/component (wrong-key or tampered tags fail with `id_signature_verification_failed`);
the checksum is seed-independent, and sharing one key across seeds still verifies a
wrong-seed code and decodes it to another slot. This Java wrapper does not expose the
producer-signature API—use the Go API (`Options.Signature`, `SignSlot`/`VerifySignedID`)
or CLI (`-producer-key`). A 4-character tag is a lightweight online check; offline
verification needs at least 128 bits of tag entropy (30 characters at base 20) or
Ed25519-signed Structured Seeds with a trusted public key for seed provenance. See
[root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

## Complete API examples (every exposed Java symbol)

```java
import handyid.HandyID;

public class Examples {
    public static void main(String[] args) {
        // Constants
        String hexAlphabet = "0123456789ABCDEF";
        System.out.println(HandyID.FORMAT_VERSION); // 1 (int)
        System.out.println(HandyID.MIN_LENGTH);     // 4 (int)
        System.out.println(HandyID.MAX_LENGTH);     // 12 (int)
        System.out.println(HandyID.TOTAL_SLOTS);    // 4311578947360000 (long)
        System.out.println(HandyID.BASE_ALPHABET);  // "3457DFHJPRTaefhjnrty" (String)

        // Helpers
        System.out.println(HandyID.normalize(" 57DF\n"));     // "57DF" (String)
        System.out.println(HandyID.validateSeed("42"));      // true (boolean)
        System.out.println(HandyID.validateSeed("   "));     // false (boolean)
        System.out.println(HandyID.validCode("y4PR"));       // true (boolean)
        System.out.println(HandyID.validCode("579d"));       // false (boolean)

        // Alphabet overloads
        System.out.println(HandyID.alphabet("42"));                       // "n7RehD3arPTFt54fyHjJ" (String)
        System.out.println(HandyID.alphabet("42", hexAlphabet));          // "46213DCBA87590EF" (String)
        System.out.println(HandyID.alphabet("42", null, 2, 4));           // "n7RehD3arPTFt54fyHjJ" (String)

        // Encode / decode recover overloads
        System.out.println(HandyID.encode("42", 1));                      // "y4PR" (String)
        System.out.println(HandyID.encode("42", 42));                     // "JaD3" (String)
        System.out.println(HandyID.encode("42", 42, hexAlphabet));        // "3137" (String)
        System.out.println(HandyID.encode("42", 1, null, 2, 4));          // "4R" (String)
        System.out.println(HandyID.encode("42", 42, hexAlphabet, 2, 4));  // "DC" (String)
        System.out.println(HandyID.decode("42", "y4PR"));                 // 1 (long)
        System.out.println(HandyID.decode("42", "3137", hexAlphabet));    // 42 (long)
        System.out.println(HandyID.decode("42", "4R", null, 2, 4));       // 1 (long)
        System.out.println(HandyID.decode("42", "DC", hexAlphabet, 2, 4)); // 42 (long)

        // Validate / valid overloads
        HandyID.ValidationResult result = HandyID.validate("42", "  y4PR\n", true);
        System.out.println(result.code() + " " + result.slot()); // "y4PR 1" (String)
        System.out.println(HandyID.validate("42", "y4PR").slot()); // 1 (long)
        System.out.println(HandyID.validate("42", " 4R ", true, null, 2, 4).slot()); // 1 (long)
        System.out.println(HandyID.valid("42", "Hae3"));                    // true (boolean)
        System.out.println(HandyID.valid("42", "Hae3", false));             // true (boolean)
        System.out.println(HandyID.valid("42", "DC", false, hexAlphabet, 2, 4)); // true (boolean)
        System.out.println(HandyID.valid("42", "579d"));                    // false (boolean)

        // totalSlots overloads
        System.out.println(HandyID.totalSlots());                            // 4311578947360000 (long)
        System.out.println(HandyID.totalSlots(hexAlphabet));                 // 300239975153664 (long)
        System.out.println(HandyID.totalSlots(null, 2, 4));                  // 168400 (long)
        System.out.println(HandyID.totalSlots(hexAlphabet, 2, 4));           // 69888 (long)

        // Every error code via HandyIDException.errorCode()
        Runnable[] errors = {
            () -> HandyID.encode("   ", 1),                    // throws HandyIDException; errorCode() == "invalid_seed" (String)
            () -> HandyID.encode("42", 1, "aab"),              // throws HandyIDException; errorCode() == "invalid_alphabet" (String)
            () -> HandyID.encode("42", 1, null, 5, 3),         // throws HandyIDException; errorCode() == "invalid_length" (String)
            () -> HandyID.encode("42", 0, null, 2, 4),         // throws HandyIDException; errorCode() == "exhausted" (String)
            () -> HandyID.decode("42", "579d"),                // throws HandyIDException; errorCode() == "invalid_code" (String)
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
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
