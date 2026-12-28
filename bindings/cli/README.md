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
  matched. Enable the optional short producer signature with a distinct producer key per
  component when cross-component/wrong-seed codes must be rejected.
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
  stable seeds. Seed mapping is namespace-based, not an authenticated binding: a code from
  another seed decodes to another slot. To reject cross-seed codes, enable the optional
  short producer signature with a distinct key per seed/component (`-producer-key`; see
  [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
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
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N] [...]
handyid suggest-corrections -code CODE [...]
handyid seed generate|generate-plain|migrate|inspect|keygen|sign|verify|remove-signature [...]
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
# {"build_version":"v1.0.9","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

Custom alphabet and length bounds work the same way as the Go API:

```bash
ALPHABET=0123456789ABCDEF

handyid alphabet -seed 42 -alphabet "$ALPHABET"
# {"alphabet":"46213DCBA87590EF","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet "$ALPHABET"
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

handyid encode -seed 42 -slot 401 -min-length 2 -max-length 4
# {"code":"43R","ok":true}

handyid encode -seed 42 -slot 42 -alphabet "$ALPHABET" -min-length 2 -max-length 4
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
# stderr: {"ok":false,"error":"invalid_length","message":"handyid: invalid length bounds: lengths must satisfy 1 <= min <= max <= 32 (got 5..3)"}
# exit: 1
```

Exit codes: `0` success (including valid `validate`); `1` library/validation failure;
`2` usage error (unknown command, bad flag, extra argument).

Error codes include core and feature values: `invalid_seed`, `invalid_alphabet`,
`invalid_length`, `exhausted`, `invalid_code`, `invalid_character`, `checksum_mismatch`,
`checksum_not_enabled`, `unsupported_checksum_base`, `unsupported_checksum_version`,
`readability_violation`, `invalid_readability`, `readability_capacity`,
`invalid_structured_seed`, `structured_seed_options_conflict`,
`cryptographic_seed_required`, `signature_not_enabled`, `id_signature_key_required`,
`id_signature_verification_failed`, `invalid_id_signature_key`,
`invalid_id_signature_length`, `invalid_id_signature_placement`, `capacity_overflow`,
`usage`, and `error` (generic fallback). Structured Seed, profile, and Ed25519 helper
commands also report codes such as `invalid_master_seed`, `trusted_public_key_required`,
`signature_verification_failed`, `invalid_private_key`, `invalid_public_key`,
`profile_required`, `unknown_key_id`, and `invalid_profile`; the complete mapping is in
the CLI error classification and [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).

## Features

- Go-compiled deterministic, reversible, collision-free ID core
- Human-error-first default alphabet `3457DFHJPRTaefhjnrty` (20 chars, case-sensitive)
- Custom printable-ASCII alphabet and length bounds (`1..32`, int64-safe)
- JSON output usable from any language; no runtime dependency
- Supports `-trim` around user-entered codes; case is never folded

Seed mapping is namespace-based, not an authenticated binding: a well-formed code from
another seed decodes to a different slot under the current seed, and format/checksum
validation does not establish seed provenance. Route codes by component context and persist
seed + alphabet + length bounds with stored IDs. If you must reject codes from another
component/seed, enable the optional short producer signature with a distinct producer key
per seed/component (`-producer-key`; wrong-key or tampered tags fail with
`id_signature_verification_failed`). Note that checksum is seed-independent, and sharing one
producer key across seeds still verifies a wrong-seed code and decodes it to another slot,
so isolate or derive keys per component. For structured seed provenance use Ed25519-signed
Structured Seeds with a trusted public key. A 4-character tag (~17.3 bits at base 20) is a
lightweight online check; offline verification needs at least 128 bits of tag entropy
(30 characters at base 20) or Ed25519. See [Wrong-seed codes and how to reject them](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

### Optional features (off by default)

Enhanced mode: `handyid encode -seed SEED -slot 1 -enhanced`.
Cryptographic mode requires a high-entropy Structured Seed: `handyid seed generate -cryptographic`, then `handyid encode -structured-seed <seed> -slot 1`; it uses FF1/AES-256 + Cycle Walking over the exact legal-ID rank domain and leaves capacity unchanged. With the fixed master seed `000102030405060708090a0b0c0d0e0f` (`handyid seed generate -seed "$MASTER" -cryptographic`), slot 1 encodes to `PTPHtneHR3j3`; running `handyid seed generate -cryptographic` without `-seed` uses fresh random CSPRNG material, so it produces a different Structured Seed and a different (random) code. With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

```bash
MASTER=000102030405060708090a0b0c0d0e0f
CRYPTO_STRUCTURED=$(handyid seed generate -seed "$MASTER" -cryptographic | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')
handyid encode -structured-seed "$CRYPTO_STRUCTURED" -slot 1
# {"code":"PTPHtneHR3j3","ok":true}
```

### Feature examples

All examples below use seed `42`, slot `1`, and the shared demo producer key
`AAECAwQFBgcICQoLDA0ODw` (bytes `0x00..0x0f`, base64url). Always pass the base64url
form with `-producer-key`: the CLI tries base64url before base64/hex, so a hex-looking
string such as `000102030405060708090a0b0c0d0e0f` can be decoded as base64url first.

```bash
KEY=AAECAwQFBgcICQoLDA0ODw

# Basic (default format): slot 1 -> "y4PR"
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

# Checksum with aligned bounds (min 5, max 13 total; 4 data + 1 checksum): -> "y4PRf"
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

# Checksum with default bounds (4..12 total; 3 data + 1 checksum): -> "43Ra"
handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

# Enhanced (checksum + no adjacent identical characters, total length 4..16): -> "r4JF"
handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

# Short producer signature tag (4 chars, default bounds): -> "y4PRT3TD"
handyid encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}

# Checksum + producer signature (placement after_checksum, the default): -> "y4PRfT3TD"
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}

# Same layout with the signature placed before the checksum: -> "y4PRT3TDf"
handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

# Decode verification: signature-only, after_checksum, and before_checksum all recover slot 1
handyid decode -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRT3TDf -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true,"slot":1,"slot_text":"1"}

# Suggestions (explicit, never modifies input)
handyid suggest-corrections -code y4PF -enhanced
# {"input":"y4PF","status":"MULTIPLE_CANDIDATES","candidates":[{"code":"j4PF","operation":"substitution","position":1,"character":"j"},{"code":"y7PF","operation":"substitution","position":2,"character":"7"},{"code":"y4HF","operation":"substitution","position":3,"character":"H"},{"code":"y4PR","operation":"substitution","position":4,"character":"R"}],"count":4,"unique":false,"checksum_validated":true}
```

### Validating producer-signed IDs

`validate` also verifies producer-signed IDs: pass `-producer-key` (base64url recommended).
A valid signed response includes `valid: true`, `code`, `slot`, `slot_text`,
`format_version`, `checksum_ok`, `readability_ok`, `checksum`, `length`, `data_length`,
`checksum_version`, `signature_ok: true`, and `tag` (plus `structured_seed: true` when the
configuration comes from a Structured Seed). `length` and `data_length` are the core ID
lengths and exclude the producer-signature tag.

```bash
KEY=AAECAwQFBgcICQoLDA0ODw

handyid validate -seed 42 -code y4PRT3TD -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"y4PRT3TD","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

handyid validate -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"checksum":"f","checksum_ok":true,"checksum_version":1,"code":"y4PRfT3TD","data_length":4,"format_version":1,"length":5,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","tag":"T3TD","valid":true}

# Wrong key (or tampered/unsigned-expected input) returns valid:false JSON on stdout, exit 1.
handyid validate -seed 42 -code y4PRT3TD -producer-key AQECAwQFBgcICQoLDA0ODw
# stdout: {"code":"y4PRT3TD","error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed","valid":false}
# exit: 1
```

On flag-configured commands, `-producer-key` is what enables signature verification and
supplies the key; without it the signature feature is off and the code is decoded as an
ordinary (non-signed) ID. With a Structured Seed whose embedded configuration enables the
producer signature, the layout is already active: omitting `-producer-key` fails with
`id_signature_key_required` on stderr (exit 1), and malformed/unsigned/mismatched signed
inputs return `valid:false` JSON on stdout (exit 1) with `id_signature_verification_failed`
(or a code error such as `invalid_length`, `invalid_character`, `checksum_mismatch`, or
`readability_violation` for a bad payload).

```bash
KEY=AAECAwQFBgcICQoLDA0ODw
MASTER=000102030405060708090a0b0c0d0e0f
SIGNED_STRUCTURED=$(handyid seed generate -seed "$MASTER" -producer-key "$KEY" | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

handyid encode -structured-seed "$SIGNED_STRUCTURED" -slot 1 -producer-key "$KEY"
# {"code":"4fy4nff3","ok":true}

handyid validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3 -producer-key "$KEY"
# {"checksum":"","checksum_ok":false,"checksum_version":0,"code":"4fy4nff3","data_length":4,"format_version":1,"length":4,"readability_ok":true,"signature_ok":true,"slot":1,"slot_text":"1","structured_seed":true,"tag":"nff3","valid":true}

handyid validate -structured-seed "$SIGNED_STRUCTURED" -code 4fy4nff3
# stderr: {"ok":false,"error":"id_signature_key_required","message":"handyid: signature key required; use SignSlot/VerifySignedID"}
# exit: 1
```

`-producer-key` cannot be combined with `-profile-file` on `encode`, `decode`, or
`validate`: the CLI reports usage error `-producer-key is not supported with -profile-file`
(exit 2). `suggest-corrections` does not reject this combination and does not verify producer signatures.

**Seedless validation:** when feature flags such as `-checksum` or `-enhanced` are
supplied without `-seed`/profile, `validate` performs seedless format/feature checks and
omits `slot`/`slot_text`; Basic validation with no feature flags still requires `-seed`.
Seedless APIs are also available in Go (`handyid.ValidateCode` /
`handyid.ValidateEnhancedCode`, plus the `*Normalized` helpers that trim first) and the
JS lite validator (`handyid/validate`). Validation runs a fixed order and stops at the
first failure: length, character, checksum (when enabled), readability (when enabled).

```bash
handyid validate -code 43Ra -checksum
# {"checksum":"a","checksum_ok":true,"checksum_version":1,"code":"43Ra","data_length":3,"format_version":1,"length":4,"readability_ok":true,"valid":true}
```

### Seed commands

`handyid seed inspect -seed VALUE [-public-key KEY]` parses a legacy or Structured Seed
and prints one JSON object with classification and derived feature/capacity metadata:

```bash
handyid seed inspect -seed 42
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":true,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}
```

Whitespace is reported, not applied, so a padded plain seed stays `valid` but is not
`plain_ready`:

```bash
handyid seed inspect -seed ' 42 '
# {"alphabet":"3457DFHJPRTaefhjnrty","checksum":false,"cryptographic":false,"encoding":"v1","enhanced":false,"kind":"legacy","legacy":true,"max_length":12,"min_length":4,"needs_trim":true,"ok":true,"plain_ready":false,"producer_signature":false,"profile":"basic","readability":false,"total_slots":4311578947360000,"total_slots_overflows_int64":false,"total_slots_text":"4311578947360000","valid":true}
```

For a Structured Seed, `inspect` preserves the Structured Seed metadata (`kind:
"structured"`, `structured: true`, version/identifier, `profile`, `algorithm`,
`hash`/`hash_valid`, `configuration`, `signature_present`, and `signature_status`) and
adds the same derived fields:

```bash
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(handyid seed generate -seed "$MASTER" -enhanced | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')
handyid seed inspect -seed "$STRUCTURED"
# {"algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","checksum":true,"configuration":{"format_version":1,"profile":"enhanced","algorithm":"handyid-v1","alphabet":"3457DFHJPRTaefhjnrty","min_length":4,"max_length":16,"features":{"checksum":{"enabled":true,"version":1},"readability":{"enabled":true,"max_consecutive_same":1,"max_total_occurrences_per_character":0,"forbidden_patterns":[],"check_checksum_boundary":true},"candidate_correction":{"enabled":false}}},"cryptographic":false,"encoding":"v1","enhanced":true,"hash":"b0a49ceccf15f74040a74c5d4067f93a226b96cfa8bfe9d57c78a1f2aa84a515","hash_valid":true,"identifier":"HIDSEED1","kind":"structured","legacy":false,"max_length":16,"min_length":4,"needs_trim":false,"ok":true,"plain_ready":false,"producer_signature":false,"profile":"enhanced","readability":true,"signature_present":false,"signature_status":"unsigned","structured":true,"total_slots":0,"total_slots_overflows_int64":true,"total_slots_text":"16024522975128986079","valid":true,"version":1}
```

The new fields mean:

- `valid` — classifiable valid legacy/structured entry; a padded plain seed is still
  `valid`, with `needs_trim: true`.
- `needs_trim` — the raw string has leading/trailing whitespace (or is blank).
- `plain_ready` — true exactly when `kind` is `legacy`, `valid` is true, and
  `needs_trim` is false (ready for strict plain-seed use without trimming).
- `profile` (`basic`, `enhanced`, or `custom`), `alphabet`, and `min_length`/`max_length`
  (total ID length bounds, including the checksum when enabled).
- `checksum`, `readability`, `enhanced` — effective optional features; Enhanced implies
  both checksum and readability.
- `total_slots` is `0` when capacity exceeds `int64`; `total_slots_text` is the exact
  decimal capacity (`4311578947360000` for the plain Basic profile,
  `16024522975128986079` for Enhanced 4–16), and `total_slots_overflows_int64` reports
  whether `total_slots` overflowed.

Signed seeds also include `signature_algorithm`, `signature_version`, and
`signature_key_id`; passing `-public-key` verifies the signature and adds
`signature_verified` (and updates `signature_status`).

**Signature caveat:** `valid: true` with `signature_present: true` does not mean the
Ed25519 signature was verified. Without `-public-key`, a tampered signature block can
still report `valid: true`, `signature_present: true`, and
`signature_status: "signed_not_verified"`; with `-public-key`, a tampered signature
reports `signature_verified: false` and `signature_status: "invalid"` (the seed content
itself stays `valid: true`). Use `seed verify -public-key`, `ParseVerifiedStructuredSeed`,
or `VerifySignature(...).RequireValid()` to establish provenance.

Malformed or whitespace-only seeds fail with exit code 1 and a JSON error on stderr
(error value `invalid_structured_seed` or `invalid_seed`; a missing/empty `-seed` is a
usage error with exit 2 and message `-seed is required`).

`handyid seed generate-plain` takes no flags and generates a fresh plain seed: 32 lowercase
hex characters from 16 random bytes. Representative output (the value is random on every
call):

```bash
handyid seed generate-plain
# {"ok":true,"plain_seed":"26284b9168ab16a46acb0fc8c9118a90"}
```

The plain seed is for Basic namespace/permutation randomization, **not** a secret key.
It cannot enable Cryptographic mode (which requires a Structured Seed). Basic and Enhanced
mappings are deterministic for a fixed seed and options, so persist the seed with stored
IDs. `handyid seed generate -seed MASTER` with the same master material and flags yields
the same Structured Seed each time; `seed generate` without `-seed` and `seed generate-plain`
use fresh CSPRNG material each call. `seed generate-plain` rejects any flags (for example
`-seed x` fails with usage error `flag provided but not defined: -seed`, exit 2).

### Structured Seed: features live inside the seed

When using `-structured-seed` (or a structured-shaped `-seed`), the alphabet, length bounds,
feature settings, and producer-signature layout are embedded in the Structured Seed itself.
The CLI rejects **all** explicit feature/alphabet/length flags combined with a Structured
Seed as a usage error (exit 2): `-seed`, `-alphabet`, `-min-length`, `-max-length`,
`-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`,
`-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern`,
`-check-checksum-boundary`, `-candidate-correction`, `-profile-file`, `-key-id`,
`-producer-signature-length`, and `-producer-signature-placement`. The exact error message
is `-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags`
(and `a structured -seed cannot be combined with explicit feature/alphabet/length flags` for
a structured-shaped `-seed`). `-producer-key` and the signature verification policy flags
(`-signature-public-key`, `-allow-unverified-signature`) remain allowed.

Preflight on `encode`, `decode`, and `validate` checks this structured-seed conflict before
flag dependency checks, so `-checksum-version`, `-producer-signature-length`, or
`-producer-signature-placement` alone with a Structured Seed reports the same conflict
message. `suggest-corrections` has no `-seed` flag and uses the shorter message
`-structured-seed cannot be combined with explicit feature/alphabet/length flags`; there,
`-checksum-version` without `-checksum` reports `-checksum-version requires -checksum`
first.

```bash
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED=$(handyid seed generate -seed "$MASTER" -readability -max-consecutive-same 1 | sed -n 's/.*"structured_seed":"\([^"]*\)".*/\1/p')

# Encode/decode need only the Structured Seed; readability max_consecutive_same=1 is embedded.
handyid encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"hRtf","ok":true}

handyid decode -structured-seed "$STRUCTURED" -code hRtf
# {"code":"hRtf","ok":true,"slot":1,"slot_text":"1"}

# The embedded readability rule is enforced automatically (exit 1, JSON on stderr).
handyid decode -structured-seed "$STRUCTURED" -code TTTT
# stderr: {"ok":false,"error":"readability_violation","message":"handyid: readability constraint violated: character 'T' repeats more than 1 times consecutively"}

# Adding explicit feature flags is rejected (exit 2, JSON on stderr).
handyid encode -structured-seed "$STRUCTURED" -slot 1 -readability
# stderr: {"ok":false,"error":"usage","message":"-structured-seed cannot be combined with -seed or explicit feature/alphabet/length flags"}
```

Optional Ed25519 signature for a Structured Seed:

```bash
handyid seed keygen
handyid seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
handyid seed verify -seed "$SIGNED" -public-key "$PUBLIC"
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md

Optional flags (disabled by default): `-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern`, `-check-checksum-boundary`, `-candidate-correction`, `-structured-seed`, `-profile-file`, `-key-id`, `-signature-public-key`, `-allow-unverified-signature`, `-producer-key`, `-producer-signature-length`, `-producer-signature-placement`.

New commands: `suggest-corrections`, `seed generate|generate-plain|migrate|inspect|keygen|sign|verify|remove-signature`. `-min-length`/`-max-length` are total ID lengths including checksum when checksum is enabled. See [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md) for JSON configs, Structured Seed layout, signature states, and capacity limits.


## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
