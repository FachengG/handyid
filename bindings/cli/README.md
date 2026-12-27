English | [简体中文](README.zh-CN.md)

# handyID CLI

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes — from any language via a JSON CLI.**

The `handyid` command-line tool is a statically linked binary compiled from the same
Go core. No runtime and no shared library are required: download the zip for your
platform, run the binary, and parse one JSON object per call.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten IDs get misread.** IoT tags, takeaway tickets, farm equipment, clothing
  labels, and delivery or inspection slips carry IDs copied by people; `0/O`, `1/I/l`,
  `2/Z`, `6/G`, `8/B`, `9/g`, and case pairs (`K/k`) are easily confused.
- **Silent mismatches.** A mistyped character can produce a plausible-looking code that
  decodes to another slot, discovered only when a device, order, or record cannot be
  matched.
- **No database in the field.** Field scripts, kiosks, and offline terminals cannot
  always resolve an ID via network lookup.
- **Polyglot operations.** Shell scripts, legacy tools, and services in different
  languages need one consistent format without adding language bindings everywhere.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- A static single-binary CLI with JSON output, no runtime or shared-library dependency,
  usable from any language via subprocess.
- Validation that trims surrounding whitespace, preserves case, and reports the allowed
  alphabet and length range.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** run `validate -trim`; when `invalid_code` is returned, display the
  message (with allowed characters and length range) to the operator.
- **Scripting:** parse the single JSON object per call; use `slot_text` (decimal string)
  for slots above `2^53` instead of the JSON number.
- **Keep seeds per component:** devices, orders, plots, and inspections use separate
  stable seeds; a wrong-seed code decodes to another slot without error.
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C#, C/C++, and WASI, verified by shared golden vectors.

```bash
# Create: slot 42 with seed 42 -> {"code":"JaD3","ok":true}
handyid encode -seed 42 -slot 42

# Manual entry later: trim surrounding whitespace and validate.
handyid validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}

# Invalid input exits 1 and prints a message listing allowed characters.
handyid validate -seed 42 -code JaD3x
```

## Supported platforms

- Native static CLI binaries for a broad OS matrix with amd64/arm64 CPUs:
  - macOS / darwin: amd64 (Intel), arm64 (Apple Silicon)
  - Linux: amd64, arm64
  - Windows: amd64, arm64
  - FreeBSD: amd64, arm64
  - OpenBSD: amd64, arm64
  - NetBSD: amd64, arm64
  - Solaris amd64, illumos amd64, DragonFly BSD amd64
- Each release zip contains the platform binary plus documentation. The release
  packaging step verifies that every target listed in `BUILD-INFO.txt` is present
  before creating assets; older or exotic platforms can also build from source:
  https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-cli-<version>-<os>-<arch>/
  handyid-<os>-<arch>[.exe]
  README.txt
  README.md
  README.zh-CN.md
```

## Commands and discoverability

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid suggest-corrections -code CODE [...]
handyid seed generate|migrate|inspect|keygen|sign|verify|remove-signature [...]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help [COMMAND]             # or: handyid <command> -h / --help
```

Every subcommand prints one JSON object to stdout for success, and a JSON error object
on stderr for usage/library failures with exit code `2`/`1`. `decode` and `validate`
include both `slot` (number) and `slot_text` (decimal string) so JavaScript callers can
avoid precision loss above 2^53. `handyid help`, `handyid <command> -h`, and
`handyid seed <subcommand> -h` print human-readable flags and examples (to stdout, exit
0), so scripts and AI agents can inspect capabilities without guessing. There are no
interactive prompts.

Examples of discovery:

```bash
handyid --help
handyid help encode
handyid help seed sign
handyid seed sign -h
```

## Examples

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}

handyid version
# {"build_version":"v1.0.8","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

Custom alphabet and length bounds work the same way as the Go API:

```bash
handyid alphabet -seed 42 -alphabet 0123456789ABCDEF
# {"alphabet":"46213DCBA87590EF","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

handyid encode -seed 42 -slot 401 -min-length 2 -max-length 4
# {"code":"43R","ok":true}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true}

handyid validate -seed 42 -code '  4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}
```

Invalid input examples:

```bash
handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit: 1

handyid encode -seed 42 -slot 1 -min-length 5 -max-length 3
# stderr: {"error":"invalid_length","message":"handyid: invalid length bounds: lengths must satisfy 1 <= min <= max <= 32 (got 5..3)","ok":false}
# exit: 1
```

Exit codes: `0` success (including valid `validate`); `1` library/validation failure;
`2` usage error (unknown command, bad flag, extra argument).

Error codes: `invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`,
`invalid_code`, `usage`, `error`.

## Features

- Go-compiled deterministic, reversible, collision-free ID core
- Human-error-first default alphabet `3457DFHJPRTaefhjnrty` (20 chars, case-sensitive)
- Custom printable-ASCII alphabet and length bounds (`1..32`, int64-safe)
- JSON output usable from any language; no runtime dependency
- Supports `-trim` around user-entered codes; case is never folded

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

### Optional features (off by default)

Enhanced mode: `handyid encode -seed SEED -slot 1 -enhanced`.
Cryptographic mode requires a high-entropy Structured Seed: `handyid seed generate -cryptographic`, then `handyid encode -structured-seed <seed> -slot 1`; it uses FF1/AES-256 + Cycle Walking over the exact legal-ID rank domain and leaves capacity unchanged; with that seed, slot 1 encodes to `PTPHtneHR3j3`. With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```bash
# Enhanced mode: checksum + no adjacent identical characters across the whole ID
handyid encode -seed "$SEED" -slot 1 -enhanced
handyid decode -seed "$SEED" -code "$CODE" -enhanced

# Suggestions (explicit, never modifies input)
handyid suggest-corrections -code "$CODE" -enhanced

# Structured Seed + optional Ed25519 signature
handyid seed generate -seed 0123456789abcdef -enhanced
handyid seed keygen
handyid seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
handyid seed verify -seed "$SIGNED" -public-key "$PUBLIC"
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md

Optional flags (disabled by default): `-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern`, `-check-checksum-boundary`, `-structured-seed`, `-profile-file`, `-key-id`, `-signature-public-key`, `-allow-unverified-signature`, `-producer-key`, `-producer-signature-length`, `-producer-signature-placement`.

New commands: `suggest-corrections`, `seed generate|migrate|inspect|keygen|sign|verify|remove-signature`. `-min-length`/`-max-length` are total ID lengths including checksum when checksum is enabled. See [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md) for JSON configs, Structured Seed layout, signature states, and capacity limits.


## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
