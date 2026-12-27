# Changelog

All notable changes to `handyid` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [1.0.8] - 2026-12-27

### Added
- Optional **short producer signature (ID tag)**: `Options.Signature`
  (`enabled`, `length` default 4 in 1..32, `placement` `after_checksum` or
  `before_checksum`) and Go API
  `Generator.SignSlot`/`SignSlotBig`/`VerifySignedID`/`DecodeSignedSlot(Big)`
  plus CLI `-producer-key` / `-producer-signature-length` /
  `-producer-signature-placement`. Supported layouts are `unid`, `unid+checksum`,
  `unid+sign`, `unid+checksum+sign`, and `unid+sign+checksum`; checksum and
  signature are computed from the unid part only. The layout is stored in
  Structured Seed `features.signature` (omitted when disabled so existing
  canonical bytes/digests and old seeds remain backward compatible). Tag
  selection maps the shared-key HMAC-SHA-256 hash-ring bucket through exact DP
  rank/unrank over readability-valid suffix strings for the complete final ID
  and its boundaries (no brute-force scan); zero valid suffixes returns
  `id_signature_exhausted`. Wrong key/tag/core or tampering returns
  `id_signature_verification_failed`. Default 4 chars (~17.3 bits at base 20) is
  only a lightweight online source check; safe offline verification needs at
  least 128 bits (~30 chars at base 20). This is an online, rate-limited
  authenticator, not a full public-key signature; see `SECURITY.md`.

### Security
- Enforced least-privilege binding loaders to reduce the vulnerability surface and
  avoid Socket.dev capability alerts: the JS/WASM loader performs no network access
  (no `fetch`), the Python loader avoids `platform`/shell-style probing, and the C#
  loader avoids reflection/dynamic native-library resolution. See `SECURITY.md`.

### Changed
- Strengthened the in-tree FF1 implementation (adapted inside private from
  the same-author `github.com/FachengG/fpe` v1.0.0 design) while keeping zero
  external module dependencies: per-call strict validation (key/radix, input
  length, tweak length, symbol range, and SP 800-38G Rev.1 draft domain floor
  `radix^n >= 1,000,000`), exact integer `b`/`d`/domain arithmetic, per-call
  scratch buffers with forward-AES-only PRF, and regression tests for
  validation, input/tweak isolation, leading zeros, and concurrency. Existing
  cryptographic outputs and golden vectors are unchanged.
- JavaScript/TypeScript loader no longer fetches WASM: removed the `fetch` call to resolve
  Socket "Network access" alerts. Browsers now load `handyid-js.wasm` with their own asset
  pipeline and pass `wasmBytes` to `loadHandyID()` (`wasmExecURL` remains optional);
  Node.js default file discovery and all identifier behavior are unchanged.
- Python binding no longer imports `platform`; platform/architecture detection uses
  `sys.platform`, `os.uname()`, and environment fallbacks, resolving Socket "Shell access"
  alerts. `HANDYID_LIBRARY` and `dist/c/<os>-<arch>/` lookup are preserved.
- C# binding no longer uses `System.Reflection` or `NativeLibrary.SetDllImportResolver`;
  the shared library now resolves through standard .NET P/Invoke search paths (copy it
  next to the app or set the OS loader path). This resolves Socket "Uses eval" alerts;
  `scripts/test-bindings.sh` copies the library beside the test assembly.

- Whole-ID readability guarantee: every readability rule
  (`max_consecutive_same`, `max_total_occurrences_per_character`,
  `forbidden_patterns`) now applies to the complete final generated ID,
  including the trailing checksum character when checksum is enabled; the
  `check_checksum_boundary` flag is no longer able to exclude the checksum.
  Colliding candidates (adjacent duplicate at the data/checksum boundary, a
  forbidden pattern completed by the checksum, or an occurrence limit exceeded
  by the checksum) are skipped in deterministic rank/unrank generation while
  keeping an exact reversible bijection (`decode(encode(slot)) == slot`) with
  no database or retry loop. Cryptographic mode permutes ranks over the same
  valid-ID set; Ed25519 signatures attach only to Structured Seeds and never
  change IDs. Added collision-focused tests that prove actual violations are
  skipped and rejected with explicit errors (`readability_capacity` /
  `exhausted`).

### Unchanged
- No identifier format, output, or golden-vector changes for existing Basic,
  Enhanced, and default configurations.

## [1.0.7] - 2026-12-27

### Added (all optional features; disabled by default)
- Optional **Cryptographic mode** (`cryptographic=true` / `{"cryptographic":true}` /
  `-cryptographic`): preserves the existing external layout, alphabet, length segments,
  checksum, readability, Structured Seed and signature behavior while replacing the
  existing deterministic permutation with NIST SP 800-38G FF1 (AES-256, 10 rounds,
  binary radix) plus Cycle Walking over the exact legal-ID rank domain.
- Exact `Rank_C` / `Unrank_C` over the full legal ID set including checksum and
  readability boundary constraints; capacity is unchanged and the mode composes
  independently with checksum, readability, Enhanced, candidate correction and Ed25519.
- Dedicated PRP key derivation: HKDF-SHA-256 from the Structured Seed 128-bit Master
  Seed with salt `handyid-cryptographic-prp-v1`, info `handyid-v1-ff1-cyclewalk-v1` plus
  canonical configuration digest; fixed FF1 tweak; legacy and migrated legacy seeds are
  rejected with `cryptographic_seed_required`.
- Explicit minimum-domain policy `2^n >= 1,000,000` (NIST SP 800-38G Rev.1 2pd draft)
  with `cryptographic_domain` error and no silent fallback to V1; Structured Seed
  `features.cryptographic={"enabled":true,"suite":"ff1-cyclewalk-v1"}`, omitted when
  disabled so legacy canonical bytes and digests remain unchanged; unknown suites return
  `unsupported_cryptographic_suite`.
- Go API (`Options.Cryptographic`, `CryptographicOptions`, `Format` metadata), CLI flag,
  C ABI error codes, and Python/JS/C/C++/Java/C# bindings support and parity tests.
- Golden vectors in `testdata/cryptographic_v1_vectors.json`; FF1 NIST vector tests,
  binary FF1 length tests, exhaustive small-domain Cycle Walking and rank/unrank tests,
  domain/seed policy tests, Structured Seed/Profile/signature composition tests and CLI
  tests.

### Unchanged
- Default Basic/Enhanced outputs, capacities, golden vectors, legacy seed
  handling and Structured Seed serialization for configurations without cryptographic
  mode remain byte-for-byte compatible.

## [1.0.6] - 2026-12-26

### Changed

- Aligned user-facing documentation and package metadata with the full 1.0.5 feature set: root and language READMEs now present motivation, installation, Python/Go/JavaScript quick start, coherent Features sections after Quick start, language-specific feature examples, and absolute links to complete API documentation.
- Rewrote per-language README structure and wording for published packages (npm, PyPI, release zips), including packaging metadata and documentation links.
- Restored README badges, header layout, and comparison table; moved Contact before License.
- No runtime behavior or identifier format changes.

## [1.0.5] - 2026-12-26

### Added (all optional features; disabled by default)
- Optional **Checksum** feature (Damm-style radix-20 check character over a fixed
  20×20 totally anti-symmetric quasigroup, length-bound initial state). Total ID
  length includes the checksum character; capacity is reduced accordingly.
- Optional **Readability Optimization**: max consecutive identical characters,
  per-character occurrence limits, forbidden patterns, optional checksum-boundary
  check, with deterministic reversible rank/unrank constrained encoding.
- Explicit **SuggestCorrections** (substitutions, adjacent swaps, optional
  non-adjacent swaps, expected-length insertion/deletion); never auto-applies.
- Local **Seed Profiles** (`LoadSeedProfiles`, explicit `key-id`, historical
  seed compatibility, schema versioning, no seed logging).
- **Enhanced** fixed profile (V1 format + checksum + no adjacent identical
  characters across the entire ID + 4–16 default total lengths) and **Basic**
  legacy-preserving profile.
- **Structured Seeds**: 128-bit CSPRNG Master Seed, HKDF-SHA-256 derived
  encoding seed, canonical configuration, full SHA-256 integrity digest,
  explicit legacy migration (`HIDSEED1` identifier, `<master_hex32>.<HIDSEED1>.
  <config_b64url>.<sha256_hex>`).
- Optional **Ed25519** Structured Seed signature block (disabled by default;
  independent of Enhanced; canonical length-prefixed signing input with domain
  separator; explicit verification states; never changes IDs, lengths, or
  capacity).
- CLI: feature flags, `seed generate|migrate|inspect|keygen|sign|verify|
  remove-signature`, `suggest-corrections`, structured-seed encode/decode/validate.
- Bindings: C ABI, Python, JavaScript/WASM, C++, Java, C# updated for feature,
  Structured Seed, Ed25519, and two-int64 capacity APIs.
- Capacity values exceeding int64 are assembled from two int64 halves
  (`Int128`, `CapacityForOptions128`, C `*_128` ABI, Python/JS/C++/Java/C#
  wrappers); temporary limit is `0..2^127-1`, larger configurations return
  `capacity_overflow`.
- Documentation: all docs updated for optional features, Structured Seeds,
  Ed25519, two-int64 capacity, and the one-switch `enhanced=true` entry point;
  detailed configuration and operations live in `docs/FEATURES*.md`.

### Unchanged
- Format v1 is the only public encoding format. Legacy APIs, tutorials, CLI
  behavior, alphabet/length defaults, golden vectors, and legacy seeds remain
  byte-for-byte compatible when optional features are not enabled.

## [1.0.4] - 2026-12-25

### Added

- A "Contact" section in the English and Chinese root READMEs linking to the
  maintainer's LinkedIn profile and the GitHub issue tracker.

### Changed

- Removed the LinkedIn contact line from `SECURITY.md`.
- Updated CLI/WASI version examples to `v1.0.4`.

## [1.0.3] - 2026-12-25

### Added

- Chinese (`README.zh-CN.md`) editions of the root README, `bindings/README.md`, and
  every language README (C, C++, C#, Java, JavaScript/TypeScript, Python, CLI, WASI).
  English remains the default and each pair links to the other at the top; language
  guides also link to all other language guides in both languages.
- A requirements and practice section in every README (English and Chinese),
  opening with the handwritten-ID questions and covering field transcription pain,
  requirements, and practical label/validate workflows per language.
- Release zip packages and the npm package now include both the English and Chinese
  README for each language.

### Changed

- CLI/WASI `version` examples in the docs show `v1.0.3`; corrected the Python README's
  `validate` example reference and the Python capacity description in
  `bindings/README.md`.
- Proofreading fixes across the docs: root comparison-table codes now match slots
  1001–1004 (`HnJT`, `j5T4`, `aRar`, `4eey`), version-support policy and CI/release
  matrix descriptions match the workflows, CLI synopses include `-min-length`/
  `-max-length` and list `invalid_length`, PyPI OIDC fallback is documented correctly
  for both languages, and README wording/link lists were polished.

## [1.0.2] - 2026-12-25

### Added

- Dedicated, tailored README for every language package: C, C++, Java, C#, CLI, WASI,
  Python, and JavaScript/TypeScript, each including purpose, IoT/takeaway/farm/maintenance
  human-error motivation, Go-compiled performance explanation, supported versions,
  features, API and verified custom alphabet/length examples.
- Release zips now bundle their language README (and new `handyid-cpp-*` /
  `handyid-csharp-*` source packages).
- Release workflow refreshes the Go module listing with
  `GOPROXY=https://proxy.golang.org go list -m github.com/FachengG/handyid@<tag>`.

## [1.0.1] - 2026-12-25

### Changed

- Language-specific package descriptions: PyPI wheels now carry a Python-specific
  README, and the npm package carries a JavaScript/TypeScript-specific README, each with
  tailored motivation, supported versions, features, API, and extensive verified
  examples for custom alphabets and length bounds.
- Documented the Go-compiled native core (shared library for Python, WebAssembly for
  JS/TS) and why it is fast without requiring a Go toolchain at runtime.
- All documentation tables now use centered HTML tables for cleaner GitHub rendering.

## [1.0.0] - 2026-12-25

Initial public release.

### Added

- **Format v1** — a frozen deterministic identifier format that maps 1-based integer
  slots to 4–12 character codes and recovers slots exactly without a database.
  - Default alphabet `3457DFHJPRTaefhjnrty` (20 characters: digits `3`, `4`, `5`, `7` and
    visually distinct mixed-case letters; look-alikes such as `0/O/o`, `1/I/i/L/l`,
    `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, and the `K/k` case pair are
    excluded).
  - Length segments `20^4..20^12` with `4,311,578,947,360,000` total slots; codes fill
    the 4-character segment before growing to 5, 6, and up to 12 characters. Capacities
    are computed by iterating over the alphabet and length bounds (no hand-maintained
    total or per-width constant list), so they cannot drift from the format definition.
  - Deterministic seed-driven Fisher–Yates alphabet shuffle from
    SHA-256(`seed + ":shuffle:" + counter`).
  - Four-round Feistel permutation over base-N digits with SHA-256-derived round
    coefficients and exact inverse; no runtime randomness, hashing collision retries, or
    database lookups.
  - Bijection per width segment: collision-free, gapless, deterministic, and reversible.
- **Human-error-focused design** — identifiers are designed for people to read, write,
  copy, dictate, remember, and re-enter in workflows that still rely on handwritten IDs:
  IoT field labels, farm records, takeaway tickets, and outdoor delivery, inspection, and
  repair work. The README and DESIGN document the human transcription error motivation,
  the look-alike-free alphabet, the three validation layers (format validity, seed-bound
  decoding, domain validity), and the manual-entry check that reports the allowed
  alphabet when input is invalid.
- **Custom alphabets** — `Options.Alphabet`, `NewWithAlphabet`, `NewWithOptions`,
  `NewValidatorWithAlphabet`, and one-shot `EncodeWithAlphabet`/`DecodeWithAlphabet`.
  Alphabets require at least two unique printable ASCII characters (`0x21..0x7E`, no
  spaces), compute their capacity from `sum(base^4..base^12)`, reject duplicates and
  invalid characters, and reject overflow (base 37 maximum; base 38 returns
  `ErrInvalidAlphabet`). Empty string selects the default alphabet. `Format()` reflects
  the configured alphabet and computed `TotalSlots`.
- **Computed per-alphabet capacity** — `CapacityForAlphabet` returns the 4..12 slot
  capacity for the default or a custom alphabet without constructing a generator;
  wrappers expose equivalent helpers (for example C's
  `handyid_total_slots_for_alphabet`, C++'s `totalSlots`, C#'s `TotalSlotsForAlphabet`).
  The C header intentionally omits a `HANDYID_TOTAL_SLOTS` macro to avoid drift and
  exposes `handyid_total_slots()` / `handyid_total_slots_for_alphabet()` instead.
- **Go API** — `Generator` (`EncodeSlot`, `DecodeSlot`, `Alphabet`,
  `ConfiguredAlphabet`, `Format`, `Seed`, `Validator`, `ValidCode`), `Validator`
  (`Validate`, `ValidateInput`, `Valid`), constructors `New` (panics on blank seed),
  `NewChecked`, `NewWithAlphabet`, `NewWithOptions`, `NewValidator*`, one-shot helpers
  `Encode`, `Decode`, `EncodeWithAlphabet`, `DecodeWithAlphabet`, `EncodeWithOptions`,
  `DecodeWithOptions`, `Normalize`, `ValidCode`, `ValidateSeed`, `FormatV1`,
  `CapacityForAlphabet`, `CapacityForOptions`, sentinel errors (`ErrInvalidCode`,
  `ErrExhausted`, `ErrInvalidSeed`, `ErrInvalidAlphabet`, `ErrInvalidLength`), frozen
  format constants (`BaseAlphabet`, `MinLength`, `MaxLength`, `FormatVersion`), and a
  package-initialization-computed `TotalSlots` (derived from `BaseAlphabet` and the
  default length bounds; no hand-maintained per-width constant list or literal total).
- **Configurable length bounds (all interfaces)** — `Options{MinLength, MaxLength}` selects
  custom bounds (zero values mean the defaults 4 and 12; allowed 1..32, checked for slot
  capacity and Feistel round-arithmetic overflow). `Format()` reports effective bounds
  and computed `TotalSlots`; `CapacityForOptions` computes capacity without constructing
  a generator. The CLI exposes `-min-length` / `-max-length` (and `-alphabet`) on
  `encode`, `decode`, `validate`, and `alphabet`. Compiled C ABI and language wrappers
  expose custom alphabets and custom length bounds (via `*_with_options`, CLI
  `-min-length`/`-max-length`, and binding options/parameters); invalid bounds return
  `ErrInvalidLength` / `invalid_length` / `HANDYID_ERR_INVALID_LENGTH` (`-7`).
- **Version support policy** — each release supports major language/runtime versions
  from the four years before its release date through the release date (this release,
  2026-12-25: Go 1.18–1.27+, Python 3.8+, Node.js 18+, .NET 6+, C++17, JDK 22+). Older
  versions are not guaranteed; build from source or adapt the binding if needed.
- **Go version coverage** — Go module language version is Go 1.18 (2022), and the code
  avoids post-1.18 language/library features so it builds on **every Go minor release
  from 1.18 through the latest (1.18, 1.19, 1.20, 1.21, 1.22, 1.23,
  1.24, 1.25, 1.26, 1.27, and current stable)**; CI runs that full compatibility
  matrix. 
- **Actionable validation errors** — invalid-code errors wrap `ErrInvalidCode` and
  include the reason, the offending character and 1-based position when applicable, the
  full allowed alphabet, the length range, and a case-sensitivity note.
- **Release pipeline and packaged language versions** — `.github/workflows/release.yml`
  runs Go tests, race tests, fuzz pass, and cross-language binding tests, then builds
  and publishes GitHub Release assets: CLI binaries (darwin/linux/windows × amd64/arm64),
  js/wasm and wasip1/wasm, C shared libraries (Linux amd64/arm64, macOS arm64/amd64,
  Windows amd64) plus `handyid.h`, `handyid.jar`, npm tarball with bundled WASM
  (`scripts/package-js.sh`), Python wheels with bundled native library
  (`scripts/build-python-wheel.sh`), `SHA256SUMS`, and `BUILD-INFO.txt`. Optional npm
  and PyPI publishing runs when `NPM_TOKEN` / `PYPI_API_TOKEN` secrets are configured.
  The Go module is published automatically by the release tag (and the proxy is warmed
  for pkg.go.dev) with no extra secret.
- **Cross-language bindings and artifacts**
  - C ABI shared libraries (`cmd/cshared`, `bindings/c/handyid.h`) with `*_with_alphabet`
    functions, `handyid_shuffled_alphabet`, `handyid_total_slots_for_alphabet`, and
    `HANDYID_ERR_INVALID_ALPHABET` (`-6`).
  - Header-only C++17 wrapper (`bindings/cpp/handyid.hpp`).
  - Python 3 standard-library `ctypes` binding (`bindings/python/handyid.py`) with
    custom alphabet support and detailed invalid-code messages.
  - JavaScript/TypeScript WebAssembly binding (`bindings/js/handyid.mjs`,
    `handyid.d.ts`, `package.json`) with BigInt/decimal-string slot handling and an
    optional custom alphabet.
  - Java FFM binding (`bindings/java/src/handyid/HandyID.java`, JDK 22+) with custom
    alphabet overloads and `dist/java/handyid.jar`.
  - C# P/Invoke binding (`bindings/csharp/src/HandyID.cs`, .NET 6+) with custom alphabet
    overloads.
  - Native CLI binaries for darwin, linux, and windows (amd64 and arm64), JSON output
    with lossless `slot_text`, and `-alphabet` support. Artifacts are built and uploaded
    by GitHub Actions (Linux and macOS, Intel amd64 and Apple/ARM arm64 where
    applicable); `dist/` is gitignored and not committed.
  - WASI WASM CLI (`dist/wasm/handyid-wasi.wasm`) and JS/WASM library
    (`dist/wasm/handyid-js.wasm` + `wasm_exec.js`).
- **Golden-vector contract** — `testdata/format_v1_vectors.json` with neutral seeds,
  decimal-string slots (lossless for JavaScript above `2^53`), per-seed alphabets, and
  first/last boundary vectors for every width segment. Shared by Go, Python, JavaScript,
  Java, C#, and C++ tests.
- **Tests and quality tooling** — unit, boundary, custom-alphabet, tamper, concurrency,
  golden-vector, example, and CLI tests; fuzz targets (`FuzzEncodeDecodeRoundTrip`,
  `FuzzDecodeSlot`); benchmarks; race-detector runs; `make test`, `make race`,
  `make fuzz`, `make bench`, `make dist`, `make test-bindings`; `scripts/build-dist.sh`
  and `scripts/test-bindings.sh`; CI workflow for Linux and macOS plus a `linux-arm64`
  shared-library cross-build.
- **Documentation and project files** — `README.md`, `DESIGN.md` (full format v1
  specification, pseudocode, overflow audit, custom alphabet rules, wrong-seed
  semantics, limitations, future work, and testing matrix), `bindings/README.md`,
  `bindings/js/README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, and the
  MIT `LICENSE`.

### Security

- Documented that codes are identifiers, not secrets or credentials; that SHA-256-derived
  parameters provide deterministic distribution, not cryptographic secrecy; that wrong
  seeds are not detected and decode to a different slot; that format v1 has no checksum;
  and that the shuffle's modulo bias is an accepted tradeoff that does not affect
  bijections, uniqueness, or reversibility.
