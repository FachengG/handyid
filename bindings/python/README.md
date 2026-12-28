English | [简体中文](README.zh-CN.md)

# handyID for Python

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes.**

`handyid` generates deterministic, reversible short identifiers designed for people who
still write IDs by hand — IoT device labels, farm records, takeaway order tickets,
clothing labels, outdoor delivery and inspection slips, or maintenance logs. A code
starts at four characters (by default), avoids look-alike glyphs, and maps back to its
original slot without a database.

This Python package wraps the **Go-compiled native `handyid` core** with a standard
library `ctypes` binding:

- **Go-compiled performance** — encoding and decoding run in compiled Go (~microseconds
  per call); no pure-Python arithmetic loop, no Python reimplementation drift.
- **No Go toolchain needed** — release wheels bundle the platform native library
  (Linux/macOS/Windows); `pip install handyid` and go.
- **Zero runtime dependencies** — Python standard library only (`ctypes`).
- **Cross-language format compatibility** — verified against the same frozen golden
  vectors as the Go, JS/TS, Java, C#, C/C++, CLI and WASI implementations.
- **Optional Cryptographic mode** — with `cryptographic=True` and a high-entropy
  Structured Seed, IDs use a keyed NIST SP 800-38G FF1 (AES-256) + Cycle Walking
  permutation and can serve as opaque token-style identifiers when the domain is large
  enough and the application implements authorization, expiry/revocation, and key
  rotation.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten field IDs are error-prone.** IoT labels, farm records, takeaway tickets,
  clothing labels, delivery slips, and maintenance logs are copied by hand;
  `0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`, and case pairs (`K/k`) are easily confused.
- **Errors stay silent.** A mistyped character may still look like a valid code; the
  mismatch is discovered only later when a device, order, or record cannot be matched.
- **Offline data tools.** Field laptops, handheld terminals, and local scripts cannot
  always query a database to resolve or validate an ID.
- **Drift between services.** Reimplementing ID logic in Python while the backend uses Go
  (or another language) produces encodings that do not validate across components.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- Fast Go-compiled encoding/decoding through a standard-library-only `ctypes` wrapper,
  with no Go toolchain needed at runtime and no third-party dependencies.
- Clear `InvalidCodeError` messages that list the allowed alphabet and length range for
  manual entry.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.
- A least-privilege loader: no `platform` import, no shell/subprocess calls, and no
  dynamic code execution; OS/architecture detection uses `sys.platform`, `os.uname()`,
  and environment fallbacks. This reduces the vulnerability surface and avoids
  shell-access capability flags from package security scanners.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** call `validate(value, trim=True)`; catch `InvalidCodeError` and show
  the message (including the allowed alphabet) so the operator can correct a typo.
- **Keep seeds per component:** devices, orders, plots, and inspections use separate
  stable seeds. Seed mapping is namespace-based, not an authenticated binding: a code from
  another seed decodes to another slot. To reject cross-seed codes, use the optional short
  producer signature via the Go API or CLI with a distinct key per seed/component (this
  Python wrapper has no producer-signature API; see
  [root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them)).
- **Cross-language consistency:** the same seed and format work in Go, JS/TS, Java, C#,
  C/C++, CLI, and WASI, verified by shared golden vectors.

```python
from handyid import HandyID, InvalidCodeError

h = HandyID("42")                      # component seed, kept stable
code = h.encode(1)                     # "y4PR" (str) — print on the label

# Manual entry later: trim, validate, and show allowed characters on errors.
try:
    result = h.validate("  y4PR\n", trim=True)  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
except InvalidCodeError as error:
    print(error)                       # lists allowed alphabet and length range
```

## Why is it fast? (Go-compiled core)

The identifier arithmetic is **not** implemented in Python. The core is written in Go
and compiled into a native shared library (`libhandyid.so` / `libhandyid.dylib` /
`handyid.dll`) which ships inside each wheel. Python calls it through `ctypes`:

- the default Feistel rounds (or cryptographic mode's FF1/AES-256 rounds), SHA-256-derived alphabet shuffle, validation and inverse all run as compiled machine code, avoiding Python interpreter loops and allocations;
- the Go benchmark suite measures the core encode/decode in tens of nanoseconds per
  operation; the `ctypes` boundary adds only a small constant overhead;
- the same Go implementation and golden vectors are shared with the Go, JS/TS, Java,
  C#, C/C++, CLI and WASI versions, so behavior and performance stay consistent.

You do not need a Go toolchain installed to use the Python package — only the prebuilt
native library bundled in the wheel.

## Supported versions

- **Python 3.8+** through current Python 3.x
- Prebuilt wheels for Linux amd64/arm64, macOS arm64/x86_64, Windows amd64
- The release supports Python 3.8+; for older Python versions build or adapt from
  source: https://github.com/FachengG/handyid

## Install

```bash
pip install handyid
```

## Quick start

```python
from handyid import HandyID, encode, decode, validate, valid, total_slots

code = encode("42", 1)                    # "y4PR" (str)
slot = decode("42", code)                 # 1 (int)

validator = HandyID("42")
normalized, slot = validator.validate("  y4PR\n", trim=True)
print(normalized, slot)                   # y4PR 1 (str, int)
print(validator.valid("Hae3"))            # True (bool)
print(validator.alphabet())               # "n7RehD3arPTFt54fyHjJ" (str)
print(total_slots())                      # 4311578947360000 (int)
```

## Features

- **Human-error-first design** — the default 20-character alphabet
  `3457DFHJPRTaefhjnrty` excludes look-alike glyphs and confusing case pairs
  (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, `K/k`).
- **Deterministic & reversible** — the same seed and slot always map to the same code,
  and decoding recovers the slot exactly (default deterministic 4-round Feistel permutation; `cryptographic=True` switches to FF1/AES-256 + Cycle Walking; no runtime randomness, salt or collision retry).
- **Collision-free within every width segment** — mathematical bijection; codes grow
  from 4 to 12 characters (default) as each segment fills.
- **Customizable defaults** — pass your own alphabet (`alphabet=`) and length bounds
  (`min_length=`, `max_length=`, 1..32, int64-safe). Capacity is always recomputed from
  the configuration.
- **Manual-entry check** — invalid input raises `InvalidCodeError` whose message
  includes the allowed alphabet and the length range, helping users spot a misread
  character.
- **Stateless, thread-safe API** — immutable `HandyID` objects; the C bridge holds no
  per-call state.

### Optional features (off by default)

Enhanced mode: `FeatureGenerator(seed, enhanced=True)` or `encode_with_features(seed, slot, enhanced=True)`.

Cryptographic mode: `FeatureGenerator(structured_seed, cryptographic=True)` / `structure_seed(master_hex, cryptographic=True)`; requires a high-entropy Structured Seed and raises `CryptographicSeedRequiredError` for legacy seeds. Slots are permuted across the full legal-ID rank domain, so outputs are predominantly at the configured maximum length (default 4–12: about 95% are 12 characters).

### Feature examples

```python
from handyid import (
    FeatureGenerator, seed_encode, seed_decode, seed_keygen, seed_sign,
    seed_verify, structure_seed, suggest_corrections, generate_plain_seed,
)

# Random 32-character lowercase hex plain seed for Basic namespace/permutation
# randomization. It is not a secret key; Cryptographic mode still requires a
# high-entropy Structured Seed.
plain_seed = generate_plain_seed()   # 32 lowercase hex chars (str), not a secret
plain_code = FeatureGenerator(plain_seed).encode(1)  # code under that Basic namespace (str)

# Basic short ID (all optional features off): 4 characters.
basic = FeatureGenerator("42").encode(1)                     # "y4PR" (str)

# Checksum only: default bounds 4–12 mean 3 data chars + 1 checksum char.
checksum = FeatureGenerator("42", checksum=True).encode(1)   # "43Ra" (str)

# Checksum aligned with the basic 4-character data part: 4 data chars + 1 checksum.
aligned = FeatureGenerator("42", checksum=True, min_length=5, max_length=13).encode(1)  # "y4PRf" (str)

# Enhanced: checksum + no adjacent identical characters.
enhanced = FeatureGenerator("42", enhanced=True).encode(1)   # "r4JF" (str)

# Optional features are off unless explicitly enabled.
seed = "use-a-high-entropy-seed"
g = FeatureGenerator(seed, enhanced=True)
code = g.encode(1)                    # "JD4H" (str) — checksum + no adjacent identical chars
assert g.decode(code) == 1
assert g.valid(code)
assert suggest_corrections(code, enhanced=True)["status"] == "VALID"

# Cryptographic mode (requires a high-entropy Structured Seed).
master = "000102030405060708090a0b0c0d0e0f"
crypto_seed = structure_seed(master, cryptographic=True)
crypto = FeatureGenerator(crypto_seed, cryptographic=True)
crypto_code = crypto.encode(1)        # "PTPHtneHR3j3" (str)
assert crypto.decode(crypto_code) == 1

seed_material = "0123456789abcdef"
seed = structure_seed(seed_material, enhanced=True)
keys = seed_keygen()
signed = seed_sign(seed, keys["private_key"], "device-key")
assert seed_decode(signed, seed_encode(signed, 42)) == 42
assert seed_verify(signed, keys["public_key"])["state"] == "valid"
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/python/README.md

The following optional features are disabled by default:

- `FeatureGenerator(seed, alphabet=None, min_length=None, max_length=None, *, enhanced=False, checksum=False, checksum_version=None, readability=False, max_consecutive_same=None, max_occurrences=None, forbidden_patterns=None, check_checksum_boundary=False, cryptographic=False)` with `.encode()/.decode()/.validate()/.valid()/.alphabet()/.total_slots()`
- `capacity_for_options(...)` (returns Python int; Enhanced capacity assembled from two int64 halves)
- `encode_with_features`, `decode_with_features`, `validate_code`, `valid_code`, `validate_checksum`
- `suggest_corrections(...)` returning the explicit deterministic result dictionary (`checksum_validated`, `status`, `candidates`, never modifies input)
- Profiles: `profile_active_key_id`, `profile_encode`, `profile_decode(path, key_id, format_version, code)`
- Structured Seeds: `structure_seed(random_material, ..., enhanced=True, cryptographic=True)`, `generate_seed`, `migrate_legacy_seed`, `inspect_seed`, `seed_encode`, `seed_decode`, `seed_validate`
- Optional Ed25519: `seed_keygen`, `seed_sign`, `seed_verify`, `seed_remove_signature`, `ed25519_key_fingerprint`; explicit verification states (`unsigned`, `signed_not_verified`, `valid`, `invalid`)
- Typed errors include `ChecksumMismatchError`, `ReadabilityViolationError`, `InvalidStructuredSeedError`, `StructuredSeedHashMismatchError`, `SignatureVerificationFailedError`, `TrustedPublicKeyRequiredError`, `CryptographicSeedRequiredError`, `CryptographicDomainError`, `UnsupportedCryptographicSuiteError`.

Standalone plain-seed helper: `generate_plain_seed()` returns 32 lowercase hex characters from 16 OS-random bytes; it randomizes a Basic namespace/permutation, is not a secret key, and cannot enable Cryptographic mode (which requires a high-entropy Structured Seed). The generated value is a valid plain seed used verbatim: plain seeds are not trimmed or case-folded, and must contain a non-whitespace character. Python (like the JS binding) does not expose a separate plain-only strict validator such as Go's `ValidatePlainSeed`/`NewPlainChecked`; `validate_seed` checks usability (non-blank plain seed or valid Structured Seed, false for malformed structured-shaped values), and `HandyID`/`FeatureGenerator` reject unusable seeds on construction.

Full configuration/format/operations: [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md).


## API summary

<table align="center">
  <thead>
    <tr>
      <th align="center">Member</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>HandyID(seed, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">Seed-bound generator/validator. Empty/<code>None</code> alphabet selects the default; <code>None</code>/0 lengths select defaults 4..12. Raises <code>InvalidSeedError</code>, <code>InvalidAlphabetError</code> or <code>InvalidLengthError</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>.encode(slot) -&gt; str</code></td>
      <td align="center">1-based slot → stable code. Raises <code>ExhaustedError</code> when out of range.</td>
    </tr>
    <tr>
      <td align="center"><code>.decode(code) -&gt; int</code></td>
      <td align="center">Exact code → 1-based slot (no trimming). Raises <code>InvalidCodeError</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>.validate(value, *, trim=False) -&gt; ValidationResult</code></td>
      <td align="center">Validate and reverse; with <code>trim=True</code> surrounding whitespace is removed first (case preserved). Returns <code>ValidationResult(code, slot)</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>.valid(value, *, trim=False) -&gt; bool</code></td>
      <td align="center">Boolean form of <code>validate</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>.alphabet() -&gt; str</code></td>
      <td align="center">Seed-shuffled alphabet for this configuration.</td>
    </tr>
    <tr>
      <td align="center"><code>.configured_alphabet</code>, <code>.min_length</code>, <code>.max_length</code></td>
      <td align="center">Effective configuration metadata.</td>
    </tr>
    <tr>
      <td align="center"><code>encode(seed, slot, *, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">One-shot encode.</td>
    </tr>
    <tr>
      <td align="center"><code>decode(seed, code, *, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">One-shot reverse lookup.</td>
    </tr>
    <tr>
      <td align="center"><code>validate(seed, value, *, trim=False, alphabet=None, min_length=None, max_length=None)</code></td>
      <td align="center">One-shot validation/reverse lookup.</td>
    </tr>
    <tr>
      <td align="center"><code>valid(seed, value, *, trim=False, ...)</code></td>
      <td align="center">One-shot boolean validation.</td>
    </tr>
    <tr>
      <td align="center"><code>total_slots(alphabet=None, min_length=None, max_length=None) -&gt; int</code></td>
      <td align="center">Compute slot capacity for a configuration without constructing an object.</td>
    </tr>
    <tr>
      <td align="center"><code>normalize(value) -&gt; str</code></td>
      <td align="center">Trim surrounding Unicode whitespace only; case preserved.</td>
    </tr>
    <tr>
      <td align="center"><code>validate_seed(seed) -&gt; bool</code></td>
      <td align="center">Seed usability check: <code>True</code> for a non-blank plain seed used verbatim or a valid Structured Seed; <code>False</code> for blank input or malformed structured-shaped values. It does not trim or fold case and does not verify Ed25519 signatures.</td>
    </tr>
    <tr>
      <td align="center"><code>generate_plain_seed() -&gt; str</code></td>
      <td align="center">Random 32-character lowercase hex plain (Basic) seed from 16 bytes of OS randomness; not a secret key (Cryptographic mode still requires a Structured Seed).</td>
    </tr>
  </tbody>
</table>

Exported constants: `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`, `TOTAL_SLOTS`,
`BASE_ALPHABET`.

Errors (all subclass `HandyIDError` with `.code`): `LibraryError`,
`InvalidSeedError`, `InvalidAlphabetError`, `InvalidLengthError`, `ExhaustedError`,
`InvalidCodeError`, plus optional-feature exceptions including
`CryptographicSeedRequiredError`, `CryptographicDomainError`,
`UnsupportedCryptographicSuiteError`, `ChecksumMismatchError`,
`ReadabilityViolationError`, `InvalidStructuredSeedError`,
`StructuredSeedHashMismatchError`, and `SignatureVerificationFailedError`.

## Default format and constants

```python
from handyid import (
    BASE_ALPHABET,
    FORMAT_VERSION,
    MIN_LENGTH,
    MAX_LENGTH,
    TOTAL_SLOTS,
    HandyID,
    total_slots,
)

print(BASE_ALPHABET)   # "3457DFHJPRTaefhjnrty" (str)
print(FORMAT_VERSION)  # 1 (int)
print(MIN_LENGTH)      # 4 (int)
print(MAX_LENGTH)      # 12 (int)
print(TOTAL_SLOTS)     # 4311578947360000 (int)
print(total_slots())   # 4311578947360000 (int)

g = HandyID("42")
print(g.alphabet())          # "n7RehD3arPTFt54fyHjJ" (str) — seed-shuffled default
print(g.encode(1))           # "y4PR" (str)
print(g.encode(42))          # "JaD3" (str)
print(g.encode(160000))      # "fDjP" (str)      (last 4-character slot)
print(g.encode(160001))      # "y4hPR" (str)     (first 5-character slot)
print(g.encode(TOTAL_SLOTS)) # "TtaTfDy5eejP" (str) (last 12-character slot)
```

## Custom alphabets and length bounds

The default alphabet and 4..12 length bounds are defaults, not hard limits. Capacity is
always computed from the configured alphabet and length bounds.

### Custom alphabets

```python
from handyid import HandyID, total_slots

# Hexadecimal alphabet
hex_alphabet = "0123456789ABCDEF"
hex_id = HandyID("42", alphabet=hex_alphabet)
print(hex_id.alphabet())       # "46213DCBA87590EF" (str)
print(hex_id.encode(1))        # "6E3C" (str)
print(hex_id.encode(42))       # "3137" (str)
print(hex_id.decode("3137"))   # 42 (int)
print(hex_id.encode(300239975153664))  # "C52F865344E6" (str) (last 12-char slot)
print(total_slots(hex_alphabet)) # 300239975153664 (int)

# Binary alphabet
binary_alphabet = "01"
binary = HandyID("42", alphabet=binary_alphabet)
print(binary.alphabet())        # "01" (str)
print(binary.encode(42))        # "11111" (str)
print(binary.encode(8176))      # "010001100001" (str) (last 12-char slot)
print(binary.decode("11111"))   # 42 (int)
print(total_slots(binary_alphabet))        # 8176 (int)

# Uppercase alphabet without look-alike glyphs (24 characters)
upper_alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ"
upper = HandyID("42", alphabet=upper_alphabet)
print(upper.alphabet())         # "TPDLJERYSCZVUNKFQWMBAGXH" (str)
print(upper.encode(42))         # "NVQZ" (str)
print(upper.decode("NVQZ"))     # 42 (int)
print(total_slots(upper_alphabet))  # 38108188628914176 (int)

# Digits alphabet (capacity is computed from base 10)
digits_alphabet = "0123456789"
digits = HandyID("42", alphabet=digits_alphabet)
print(digits.encode(42))        # "2830" (str)
print(total_slots(digits_alphabet)) # 1111111110000 (int)
```

### Custom length bounds

`min_length` and `max_length` default to 4 and 12. Zero or `None` selects the default;
custom bounds must satisfy `1 <= min_length <= max_length <= 32` and keep capacity and
round arithmetic inside int64.

```python
from handyid import (
    ExhaustedError,
    HandyID,
    InvalidAlphabetError,
    InvalidCodeError,
    InvalidLengthError,
    total_slots,
)

short = HandyID("42", min_length=2, max_length=4)
print(short.min_length, short.max_length)  # 2 4 (int, int)
print(short.encode(1))      # "4R" (str)
print(short.encode(42))     # "54" (str)
print(short.encode(400))    # "DP" (str)   (last 2-character slot)
print(short.encode(401))    # "43R" (str)  (first 3-character slot)
print(short.encode(168400)) # "fDjP" (str) (last 4-character slot)
print(total_slots(min_length=2, max_length=4))  # 168400 (int)
print(short.validate("  4R ", trim=True))        # ValidationResult(code='4R', slot=1) (ValidationResult)
try:
    short.encode(168401)
except ExhaustedError:
    print("exhausted")      # "exhausted" (str)

# Default bounds reject the short code and explain the allowed range
try:
    HandyID("42").decode("4R")
except InvalidCodeError as error:
    print("4..12" in str(error))  # True (bool)

# Combine custom alphabet and custom length bounds
hex_alphabet = "0123456789ABCDEF"
hex_short = HandyID("42", alphabet=hex_alphabet, min_length=2, max_length=4)
print(hex_short.encode(1))     # "EC" (str)
print(hex_short.encode(42))    # "DC" (str)
print(hex_short.encode(256))   # "66" (str)   (last 2-character slot)
print(hex_short.encode(257))   # "EBC" (str)  (first 3-character slot)
print(hex_short.encode(69888)) # "86E6" (str) (last 4-character slot)
print(total_slots(hex_alphabet, min_length=2, max_length=4))  # 69888 (int)

# Binary alphabet with a short range
binary_alphabet = "01"
binary_short = HandyID("42", alphabet=binary_alphabet, min_length=2, max_length=4)
print(binary_short.encode(1))   # "00" (str)
print(binary_short.encode(4))   # "11" (str)
print(binary_short.encode(28))  # "0101" (str) (last slot)
print(total_slots(binary_alphabet, 2, 4))  # 28 (int)

# Very short one-character minimum with a bounded maximum
hex_wide = HandyID("42", alphabet=hex_alphabet, min_length=1, max_length=6)
print(hex_wide.encode(1))       # "D" (str)
print(hex_wide.encode(42))      # "DB" (str)
print(hex_wide.encode(17895696)) # "F864E6" (str) (last 6-character slot)
print(total_slots(hex_alphabet, 1, 6))  # 17895696 (int)

# Invalid configuration examples
try:
    HandyID("42", min_length=5, max_length=3)
except InvalidLengthError:
    print("invalid bounds")     # "invalid bounds" (str)
try:
    HandyID("42", min_length=4, max_length=15)  # round arithmetic overflow
except InvalidLengthError:
    print("too long")           # "too long" (str)
try:
    HandyID("42", alphabet="aab")  # duplicate character
except InvalidAlphabetError:
    print("invalid alphabet")   # "invalid alphabet" (str)
```

The seed, alphabet and length bounds are part of the deployed format; persist them with
stored identifiers. Seed mapping is namespace-based, not an authenticated binding: a valid
code from another seed decodes to a different slot under the current seed rather than
raising, and format or checksum validation does not establish seed provenance. Route codes
by component context and keep seeds stable. If you must reject codes from another
component/seed, use the optional short producer signature with a distinct producer key per
seed/component (wrong-key or tampered tags fail with `id_signature_verification_failed`);
the checksum is seed-independent, and sharing one key across seeds still verifies a
wrong-seed code and decodes it to another slot. This Python wrapper does not expose the
producer-signature API—use the Go API (`Options.Signature`, `SignSlot`/`VerifySignedID`)
or CLI (`-producer-key`). A 4-character tag is a lightweight online check; offline
verification needs at least 128 bits of tag entropy (30 characters at base 20) or
Ed25519-signed Structured Seeds with a trusted public key for seed provenance. See
[root README](https://github.com/FachengG/handyid/blob/main/README.md#wrong-seed-codes-and-how-to-reject-them).

## Decoding and recovering the original slot

`decode` reverses any valid code back to its 1-based slot without a database. Use
`validate` (with `trim=True`) when accepting user-entered text so surrounding whitespace is
trimmed and errors explain the allowed alphabet and length range.

```python
from handyid import HandyID, decode, validate

code = HandyID("42").encode(42)       # "JaD3" (str)
print(decode("42", code))             # 42 (int) (original slot recovered)

h = HandyID("42")
print(h.decode("y4PR"))               # 1 (int)
normalized, slot = h.validate("  y4PR\n", trim=True)
print(normalized, slot)               # y4PR 1 (str, int)

# Custom alphabet / lengths recovery
hex_alphabet = "0123456789ABCDEF"
hex_id = HandyID("42", alphabet=hex_alphabet, min_length=2, max_length=4)
print(hex_id.decode("DC"))            # 42 (int)
print(hex_id.validate("  EBC ", trim=True)) # ValidationResult(code='EBC', slot=257) (ValidationResult)
```

## Complete API examples

Every public constant, function, class, method and error class is shown below.

```python
from handyid import (
    BASE_ALPHABET,        # "3457DFHJPRTaefhjnrty" (str)
    FORMAT_VERSION,       # 1 (int)
    MIN_LENGTH,           # 4 (int)
    MAX_LENGTH,           # 12 (int)
    TOTAL_SLOTS,          # 4311578947360000 (int)
    HandyID,
    ValidationResult,
    LibraryError,
    InvalidSeedError,
    InvalidAlphabetError,
    InvalidLengthError,
    ExhaustedError,
    InvalidCodeError,
    encode,
    decode,
    validate,
    valid,
    normalize,
    validate_seed,
    generate_plain_seed,
    total_slots,
)

hex_alphabet = "0123456789ABCDEF"

print(FORMAT_VERSION, MIN_LENGTH, MAX_LENGTH)   # 1 4 12 (int, int, int)
print(BASE_ALPHABET, TOTAL_SLOTS)               # 3457DFHJPRTaefhjnrty 4311578947360000 (str, int)
print(total_slots())                            # 4311578947360000 (int)
print(total_slots(hex_alphabet))                # 300239975153664 (int)
print(total_slots(min_length=2, max_length=4))  # 168400 (int)
print(total_slots(hex_alphabet, 2, 4))          # 69888 (int)

print(validate_seed("42"), validate_seed("   ")) # True False (bool, bool)
print(normalize(" 57DF\n"))                     # "57DF" (str)
plain_seed = generate_plain_seed()              # 32 lowercase hex chars (str), not a secret
print(len(plain_seed), plain_seed == plain_seed.lower()) # 32 True (int, bool)

h = HandyID("42")
print(h.seed)                 # "42" (str)
print(h.configured_alphabet)  # "3457DFHJPRTaefhjnrty" (str)
print(h.min_length, h.max_length)  # 4 12 (int, int)
print(h.alphabet())           # "n7RehD3arPTFt54fyHjJ" (str)
print(h.encode(1))            # "y4PR" (str)
print(h.decode("y4PR"))       # 1 (int)
print(h.validate(" y4PR ", trim=True))  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
print(h.valid("Hae3"))        # True (bool)
print(h.valid("no", trim=False)) # False (bool)

# One-shot functions
print(encode("42", 42))                     # "JaD3" (str)
print(decode("42", "JaD3"))                 # 42 (int)
print(validate("42", " y4PR ", trim=True))  # ValidationResult(code='y4PR', slot=1) (ValidationResult)
print(valid("42", "Hae3"))                  # True (bool)
print(encode("42", 1, alphabet=hex_alphabet, min_length=2, max_length=4))  # "EC" (str)
print(decode("42", "EC", alphabet=hex_alphabet, min_length=2, max_length=4)) # 1 (int)
print(validate("42", " 4R ", trim=True, min_length=2, max_length=4)) # ValidationResult(code='4R', slot=1) (ValidationResult)
print(valid("42", "4R", min_length=2, max_length=4)) # True (bool)

# Every error class (all subclasses of HandyIDError with .code)
for call, error_type in [
    (lambda: HandyID("   "), InvalidSeedError),
    (lambda: HandyID("42", alphabet="aab"), InvalidAlphabetError),
    (lambda: HandyID("42", min_length=5, max_length=3), InvalidLengthError),
    (lambda: HandyID("42").encode(0), ExhaustedError),
    (lambda: HandyID("42").decode("579d"), InvalidCodeError),
]:
    try:
        call()
    except error_type as exc:
        print(type(exc).__name__, exc.code)
# LibraryError is raised if the native shared library cannot be loaded.
```

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Format design and guarantees: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Cross-language bindings guide: https://github.com/FachengG/handyid/blob/main/bindings/README.md
- Issues: https://github.com/FachengG/handyid/issues
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
