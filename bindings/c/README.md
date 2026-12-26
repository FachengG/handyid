English | [简体中文](README.zh-CN.md)

# handyID for C

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes.**

`handyid` is a deterministic, reversible identifier generator for handwritten workflows
(IoT labels, farm records, takeaway tickets, clothing labels, outdoor delivery and
inspection slips, maintenance logs). Codes start at four characters by default, avoid
look-alike glyphs, and map back to their slot without a database.

The C shared library embeds the **Go-compiled native core**: the default Feistel permutation (or cryptographic mode's FF1/AES-256 + Cycle Walking), SHA-256 alphabet shuffle, validation and inverse run as compiled machine code. There is
no Go toolchain or runtime dependency for consumers — just a small self-contained shared
library and a plain C header.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Misread field labels.** IoT device tags, farm equipment, takeaway tickets, clothing
  labels, and delivery or inspection slips are written, read aloud, and retyped by
  people; `0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`, and `K/k` are easy to confuse in
  poor light, with gloves on, or in wet weather.
- **Silent errors.** A mistyped character can still look like a valid code; the mistake is
  discovered only when the device, order, or inspection record cannot be matched.
- **No database in the field.** Embedded controllers, handheld terminals, and offline
  devices need to decode/validate without network access.
- **Unclear feedback.** Without the allowed alphabet and length range, a worker cannot
  tell whether a code was misread or is simply invalid.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes printed cleanly on
  labels and tickets.
- Deterministic, collision-free, reversible encoding/decoding with no runtime
  dependencies and no dynamic memory allocation by the library.
- A small shared library + header that embeds the Go-compiled core, works from plain C
  (and C++/Rust/other FFI callers), and returns status codes plus the configured
  alphabet for manual-entry hints.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode a slot with the component's seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Handheld/terminal entry:** call `handyid_validate` with `trim` enabled; on
  `HANDYID_ERR_INVALID_CODE`, display the configured alphabet and the allowed length range
  so the operator can spot the misread character.
- **Offline use:** ship `libhandyid` with the firmware/application; all calls are
  stateless and thread-safe.
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C#, C++, CLI, and WASI, verified by shared golden vectors.

```c
/* Create: slot 1 with seed "42" -> "y4PR" (print on the label). */
char code[32];
handyid_encode("42", 1, code, sizeof(code));

/* Manual entry later: trim, validate, and explain errors to the operator. */
char normalized[32];
long long slot = 0;
if (handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized)) == HANDYID_OK) {
    printf("%s -> slot %lld\n", normalized, slot);
} else {
    char alphabet[64];
    handyid_base_alphabet(alphabet, sizeof(alphabet));
    fprintf(stderr, "Invalid code. Allowed characters: %s (length 4..12)\n", alphabet);
}
```

## Supported platforms and toolchains

- C11 compiler (header is C++17 friendly)
- Shared library zips: Linux amd64/arm64, macOS arm64/x86_64, Windows amd64
- Header: `handyid.h` (const-correct prototypes, `extern "C"` guards)
- Each release supports the platforms/compilers listed above; older targets can build
  from source: https://github.com/FachengG/handyid

## Using the library

The release zip contains:

```text
handyid-c-<version>-<platform>/
  include/handyid.h
  lib/libhandyid.so        # or libhandyid.dylib / handyid.dll
  README.md
  README.zh-CN.md
```

Link with `-L.../lib -lhandyid` (macOS: `-Wl,-rpath,.../lib`). All functions are
stateless, thread-safe, and use caller-provided buffers; the library never returns memory
that must be freed.

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char code[64];
    char normalized[64];
    long long slot = 0;

    if (handyid_encode("42", 1, code, sizeof(code)) == HANDYID_OK) {
        printf("slot 1 -> %s\n", code); /* slot 1 -> y4PR */
    }
    if (handyid_decode("42", "y4PR", &slot) == HANDYID_OK) {
        printf("y4PR -> slot %lld\n", slot); /* y4PR -> slot 1 */
    }
    if (handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized)) == HANDYID_OK) {
        printf("validated %s -> slot %lld\n", normalized, slot); /* validated y4PR -> slot 1 */
    }
    return 0;
}
```

## Features

- **Human-error-first defaults** — alphabet `3457DFHJPRTaefhjnrty` (20 chars) excludes
  `0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`;
  case-sensitive; manual-entry errors can show the allowed alphabet.
- **Deterministic & collision-free** — bijection per width segment; no runtime randomness,
  no salt, no collision retries; exact inverse to the 1-based slot.
- **Customizable** — custom printable-ASCII alphabet and custom length bounds
  (`1..32`, int64-safe) through `*_with_options`.
- **Stateless & cross-language compatible** — verified against the frozen golden vectors
  (`testdata/format_v1_vectors.json`) shared with Go, Python, JS/TS, Java, C#, C++, CLI
  and WASI.

### Optional features (off by default)

Enhanced mode: `handyid_encode_with_features(seed, NULL, 0, 0, "{\"enhanced\":true}", slot, out, out_len)`.

### Feature examples

```c
char code[64];
if (handyid_encode_with_features("use-a-high-entropy-seed", NULL, 0, 0,
                                 "{\"enhanced\":true}", 1, code, sizeof(code)) != HANDYID_OK) {
    return 1;
}
long long slot = 0;
if (handyid_decode_with_features("use-a-high-entropy-seed", NULL, 0, 0,
                                 "{\"enhanced\":true}", code, &slot) != HANDYID_OK || slot != 1) {
    return 1;
}
char structured[1024], pub[128], priv[128], signed_seed[2048], verify_json[2048];
if (handyid_seed_structure("0123456789abcdef", NULL, 0, 0, "{\"enhanced\":true}",
                           structured, sizeof(structured)) != HANDYID_OK ||
    handyid_seed_keygen(pub, sizeof(pub), priv, sizeof(priv)) != HANDYID_OK ||
    handyid_seed_sign(structured, priv, "device-key", signed_seed, sizeof(signed_seed)) != HANDYID_OK ||
    handyid_seed_verify_json(signed_seed, pub, verify_json, sizeof(verify_json)) != HANDYID_OK) {
    return 1;
}
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/c/README.md

The C ABI exposes the following optional features (disabled by default): `handyid_capacity_for_options`, `handyid_capacity_for_options_128` (`high`/`low` int64 halves when > int64), `handyid_shuffled_alphabet_with_features`, `handyid_encode_with_features`, `handyid_decode_with_features`, `handyid_validate_code_with_features`, `handyid_validate_checksum`, `handyid_suggest_corrections_json`, profile functions, Structured Seed functions (`handyid_seed_structure/generate/migrate/inspect_json/encode/decode/validate`), and optional Ed25519 functions (`handyid_seed_keygen/sign/verify_json/remove_signature`).

Feature settings are passed as JSON, e.g. `{"enhanced":true}`, `{"cryptographic":true}` (requires a Structured Seed with a 128-bit Master Seed; with master `"000102030405060708090a0b0c0d0e0f"`, slot 1 encodes to `"PTPHtneHR3j3"`) or `{"checksum":{"enabled":true,"version":1}}`; empty/NULL disables all features and matches original V1. See [handyid.h](handyid.h) and [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md). With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.


## API summary

<table align="center">
  <thead>
    <tr>
      <th align="center">Function</th>
      <th align="center">Purpose</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>int handyid_encode(seed, slot, out, out_len)</code></td>
      <td align="center">Encode slot with default alphabet/lengths into <code>out</code> (needs &gt;= 13 bytes; 64 recommended).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_alphabet(seed, alphabet, slot, out, out_len)</code></td>
      <td align="center">Same with optional custom alphabet (<code>NULL</code>/<code>&quot;&quot;</code> = default).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_options(seed, alphabet, min_length, max_length, slot, out, out_len)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds (<code>0</code> selects defaults 4/12; buffer needs <code>max_length + 1</code>, up to 33).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode(seed, code, slot_out)</code></td>
      <td align="center">Exact reverse lookup (no trimming).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_alphabet(seed, alphabet, code, slot_out)</code></td>
      <td align="center">Reverse lookup with optional custom alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_options(seed, alphabet, min_length, max_length, code, slot_out)</code></td>
      <td align="center">Reverse lookup with optional custom alphabet and lengths.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate(seed, input, trim, slot_out, normalized_out, normalized_len)</code></td>
      <td align="center">Validate and reverse; non-zero <code>trim</code> trims surrounding whitespace first.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_alphabet(...)</code> / <code>handyid_validate_with_options(...)</code></td>
      <td align="center">Same with optional custom alphabet / lengths.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_normalize(input, out, out_len)</code></td>
      <td align="center">Trim surrounding whitespace only; case preserved.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_valid_code(code)</code></td>
      <td align="center">Format-level 1/0 check against the default alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_seed(seed)</code></td>
      <td align="center">1 if seed has a non-whitespace character, else 0.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_alphabet(seed, out, out_len)</code> / <code>handyid_shuffled_alphabet(seed, alphabet, out, out_len)</code> / <code>handyid_shuffled_alphabet_with_options(...)</code></td>
      <td align="center">Shuffled alphabet; buffer &gt;= <code>len(alphabet)+1</code> (up to 95 bytes; 128 recommended).</td>
    </tr>
    <tr>
      <td align="center"><code>long long handyid_total_slots(void)</code></td>
      <td align="center">Default capacity <code>4311578947360000</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_alphabet(alphabet, total_out)</code> / <code>handyid_total_slots_for_options(alphabet, min_length, max_length, total_out)</code></td>
      <td align="center">Compute capacity for a configuration.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_format_version(void)</code>, <code>handyid_min_length()</code>, <code>handyid_max_length()</code></td>
      <td align="center">Returns <code>1</code>, <code>4</code>, <code>12</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_base_alphabet(out, out_len)</code></td>
      <td align="center">Writes <code>3457DFHJPRTaefhjnrty</code>.</td>
    </tr>
  </tbody>
</table>

Status codes: `HANDYID_OK` (0), `HANDYID_ERR_INVALID_SEED` (-1),
`HANDYID_ERR_EXHAUSTED` (-2), `HANDYID_ERR_INVALID_CODE` (-3),
`HANDYID_ERR_BUFFER_TOO_SMALL` (-4), `HANDYID_ERR_INTERNAL` (-5),
`HANDYID_ERR_INVALID_ALPHABET` (-6), `HANDYID_ERR_INVALID_LENGTH` (-7).

## Custom alphabet and length examples

```c
char out[64];
long long slot = 0, total = 0;

/* Default: seed 42, slot 42 -> "JaD3", shuffled alphabet n7RehD3arPTFt54fyHjJ */
handyid_encode("42", 42, out, sizeof(out));

/* Hexadecimal alphabet: slot 42 -> "3137"; last slot -> "C52F865344E6" */
handyid_encode_with_alphabet("42", "0123456789ABCDEF", 42, out, sizeof(out));
handyid_total_slots_for_alphabet("0123456789ABCDEF", &total); /* 300239975153664 */

/* Default alphabet with lengths 2..4: slot 1 -> "4R", slot 42 -> "54",
   slot 401 -> "43R", last slot -> "fDjP"; total = 168400 */
handyid_encode_with_options("42", NULL, 2, 4, 42, out, sizeof(out));
handyid_total_slots_for_options(NULL, 2, 4, &total);

/* Hex + lengths 2..4: slot 42 -> "DC", last slot -> "86E6"; total = 69888 */
handyid_encode_with_options("42", "0123456789ABCDEF", 2, 4, 42, out, sizeof(out));
handyid_total_slots_for_options("0123456789ABCDEF", 2, 4, &total);

/* Binary alphabet: slot 42 -> "11111"; with lengths 2..4 slot 1 -> "00", last -> "0101" */
handyid_encode_with_alphabet("42", "01", 42, out, sizeof(out));
handyid_encode_with_options("42", "01", 2, 4, 1, out, sizeof(out));

/* Errors: invalid alphabet "aab" -> -6; min 5 > max 3 -> -7 */
```

A wrong seed is not detected — a well-formed code from another seed decodes to a different
slot. Route codes by component context and keep seeds stable. Seed + alphabet + length
bounds are the deployed format; persist them with stored IDs.

## Complete API examples (every exported C function)

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char buf[128];
    char code[64];
    char normalized[64];
    long long slot = 0;
    long long total = 0;

    /* Version / format constants */
    printf("%d %d %d %lld\n",
           handyid_format_version(), /* 1 */
           handyid_min_length(),     /* 4 */
           handyid_max_length(),     /* 12 */
           handyid_total_slots());   /* 4311578947360000 */

    /* Alphabets */
    handyid_base_alphabet(buf, sizeof(buf));          /* 3457DFHJPRTaefhjnrty */
    handyid_alphabet("42", buf, sizeof(buf));         /* n7RehD3arPTFt54fyHjJ */
    handyid_shuffled_alphabet("42", "0123456789ABCDEF", buf, sizeof(buf));
    /* 46213DCBA87590EF */
    handyid_shuffled_alphabet_with_options("42", NULL, 2, 4, buf, sizeof(buf));
    /* n7RehD3arPTFt54fyHjJ */

    /* Encode: default, custom alphabet, custom lengths, combined */
    handyid_encode("42", 1, code, sizeof(code));       /* y4PR */
    handyid_encode("42", 42, code, sizeof(code));      /* JaD3 */
    handyid_encode_with_alphabet("42", "0123456789ABCDEF", 42, code, sizeof(code));
    /* 3137 */
    handyid_encode_with_options("42", NULL, 2, 4, 401, code, sizeof(code));
    /* 43R */
    handyid_encode_with_options("42", "0123456789ABCDEF", 2, 4, 42, code, sizeof(code));
    /* DC */
    handyid_encode_with_options("42", "01", 2, 4, 1, code, sizeof(code));
    /* 00 */

    /* Decode / recover the original slot */
    handyid_decode("42", "y4PR", &slot);               /* slot = 1 */
    handyid_decode_with_alphabet("42", "0123456789ABCDEF", "3137", &slot);
    /* slot = 42 */
    handyid_decode_with_options("42", NULL, 2, 4, "43R", &slot);
    /* slot = 401 */
    handyid_decode_with_options("42", "0123456789ABCDEF", 2, 4, "DC", &slot);
    /* slot = 42 */

    /* Validate + trim + reverse (default, custom alphabet, custom lengths) */
    handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    /* normalized="y4PR", slot=1 */
    handyid_validate_with_alphabet("42", "0123456789ABCDEF", " 3137 ", 1, &slot,
                                   normalized, sizeof(normalized));
    /* normalized="3137", slot=42 */
    handyid_validate_with_options("42", NULL, 2, 4, "  4R ", 1, &slot,
                                  normalized, sizeof(normalized));
    /* normalized="4R", slot=1 */
    handyid_validate_with_options("42", "0123456789ABCDEF", 2, 4, " EBC ", 1, &slot,
                                  normalized, sizeof(normalized));
    /* normalized="EBC", slot=257 */

    /* Normalization, seed validation and format validation */
    handyid_normalize(" 57DF\n", buf, sizeof(buf));   /* 57DF */
    handyid_validate_seed("42");                       /* 1 (valid) */
    handyid_validate_seed("   ");                      /* 0 (invalid) */
    handyid_valid_code("y4PR");                        /* 1 */
    handyid_valid_code("579d");                        /* 0 */

    /* Capacities */
    handyid_total_slots_for_alphabet("0123456789ABCDEF", &total);
    /* 300239975153664 */
    handyid_total_slots_for_options(NULL, 2, 4, &total);
    /* 168400 */
    handyid_total_slots_for_options("0123456789ABCDEF", 2, 4, &total);
    /* 69888 */

    /* Error statuses: -1 invalid_seed, -2 exhausted, -3 invalid_code,
       -4 buffer_too_small, -6 invalid_alphabet, -7 invalid_length */
    printf("%d %d %d %d %d\n",
           handyid_encode("", 1, code, sizeof(code)),              /* -1 */
           handyid_encode("42", 0, code, sizeof(code)),            /* -2 */
           handyid_validate("42", "579d", 0, &slot, NULL, 0),      /* -3 */
           handyid_encode("42", 1, code, 2),                       /* -4 */
           handyid_encode_with_options("42", "0123456789ABCDEF", 5, 3, 1,
                                       code, sizeof(code)));       /* -7 */
    handyid_encode_with_alphabet("42", "aab", 1, code, sizeof(code)); /* -6 */
    return 0;
}
```

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- C++ wrapper: https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
