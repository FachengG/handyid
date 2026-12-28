# Changelog

All notable changes to `handyid` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [1.0.9] - 2026-12-28

### Added
- **Go seed classification and plain-seed helpers:** `ErrPlainSeedRequired`,
  `ErrSeedWhitespace`, `BasicMinLength`/`BasicMaxLength` (compile-time constants),
  `BasicTotalSlots` (compile-time `int64` constant equal to `4311578947360000`, with
  tests enforcing equality with `TotalSlots`), `EnhancedMinLength`/`EnhancedMaxLength`,
  `SeedKindInvalid`, `NormalizeSeed`, `ValidatePlainSeed` (errors wrap sentinels with
  `NormalizeSeed`/`InspectSeed`/`ParseStructuredSeed` hints), `NewPlainChecked`
  (propagates hints unchanged), `GeneratePlainSeed`, and `InspectSeed` with `SeedInfo`
  (`PlainReady`, `Checksum`, `Readability`, `Enhanced`, `TotalSlots`, `TotalSlotsText`,
  `TotalSlotsOverflowsInt64`; feature/capacity fields stay zero for invalid or
  malformed input). Existing constructs keep using seeds verbatim and auto-routing
  structured-shaped seeds; plain
  seeds are used verbatim, reject leading/trailing whitespace and structured shapes in
  the plain-only helpers, and are not secret keys. `SeedInfo.PlainReady` is true exactly
  for a valid legacy seed without surrounding whitespace; surrounding-whitespace plain
  seeds have `Valid=true`, `NeedsTrim=true`, and `PlainReady=false`. `InspectSeed` is
  structural/diagnostic only and does not verify Ed25519 signatures: a tampered signed
  seed still reports `Valid=true` and `HasEd25519Signature=true`; use
  `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` for provenance.
- **Go validation, width, and capacity helpers:** `ValidateEnhancedCode`,
  `ValidEnhancedCode`, `ValidateEnhancedCodeNormalized`, `ValidEnhancedCodeNormalized`,
  `ValidateCodeNormalized`, `ValidCodeNormalized`; validation order is length,
  character, checksum (when enabled), readability (when enabled), stopping at the first
  failure. Non-normalized validation helpers do not trim surrounding whitespace; the
  normalized variants trim via `Normalize` (case preserved). `Format.TotalSlotsOverflowsInt64`,
  `Format.TotalSlotsBig` (with `TotalSlotsText` holding exact decimal capacity when
  `TotalSlots` is `0` on overflow); `Generator.TotalSlotsOverflowsInt64`,
  `MaxInt64Slot`, `SlotFitsInt64`; `WidthSegment`,
  `WidthSegments`, `CapacityAtWidth`, `Generator.WidthSegments`/`CapacityAtWidth`/
  `FirstSlotForWidth`/`SlotWidth`, and `ErrSequentialSlotOrderUnavailable`. Width
  segments use configured total ID length (including checksum, excluding producer
  signature tag); Cryptographic mode reports exact capacities with
  `FirstSlot`/`LastSlot` nil and slot-order helpers returning
  `ErrSequentialSlotOrderUnavailable`. Added nil-safe int64 convenience helpers
  `WidthSegment.CapacityInt64`/`FirstSlotInt64`/`LastSlotInt64`,
  `Generator.WidthRange`, `CapacityAtWidthInt64` (returning `ErrCapacityOverflow` above
  int64 and `ErrInvalidLength` out of range), and `Generator.SlotWidthBig`.
  `WidthSegments` recomputes fresh `big.Int` values on each call (cache on hot paths);
  `EnhancedOptions()` is documented as a profile marker with nil subfields that must not
  be mutated in place; `Format.TotalSlots`/`Generator.TotalSlots` GoDoc now warns that
  they return `0` when capacity exceeds int64.
- **Go structured invalid-code errors:** `*CodeError` with `CodeErrorKindLength`,
  `CodeErrorKindCharacter`, `CodeErrorKindChecksum`, `CodeErrorKindReadability`, and
  `CodeErrorKindExhausted` plus 1-based byte position, offending `Character` byte,
  decoded `CharacterRune` (UTF-8 rune at that position, `0` when unavailable/invalid),
  configured alphabet, length bounds, and checksum version. Readability violations now
  populate `Position`/`Character`/`CharacterRune` as well. Encode-path exhausted errors
  from `EncodeSlot`, `EncodeSlotBig`, `Encode`, `EncodeWithAlphabet`, `EncodeWithOptions`,
  `SignSlot`, and `SignSlotBig` return a `*CodeError` with Kind exhausted wrapping `ErrExhausted`; they
  match `ErrExhausted` and do not match `ErrInvalidCode`, while decode-path exhausted
  errors match both. Decode/validation errors preserve legacy error text and
  `errors.Is` sentinel matches for compatibility.
- **Go Structured Seed / Ed25519 helpers:** `ErrSignatureNotPresent`,
  `ErrSignatureKeyIDMismatch`, `ErrEmptySignatureKeyID`, `ErrNotStructuredSeed`,
  `SignatureVerification.OK`/`RequireValid`, `OptionsConflictError` (`SeedProfile`,
  `OptionsProfile`, `Differences`, `Unwrap` to `ErrStructuredSeedOptionsConflict`),
  `ParseVerifiedStructuredSeed`, `(*StructuredSeed).SignEd25519WithKeyPair`,
  `GenerateSignedStructuredSeed`, `GenerateSignedStructuredSeedString` (clears its
  temporary private key before returning), `GenerateSignedStructuredSeedWithKey`,
  `(*StructuredSeed).MatchesOptions`/`ValidateOptions`/`DiffOptions`/`GeneratorForOptions`,
  and `CryptographicEnabled`/`ProducerSignatureEnabled` accessors.
  `ParseVerifiedStructuredSeed` accepts one or more expected Key IDs as any-of (key
  rotation); no expected Key ID skips the Key ID check, while explicit `""` matches only
  an empty bound Key ID. Its errors preserve sentinels
  (`ErrSignatureNotPresent`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPublicKey`,
  `ErrSignatureVerificationFailed`, `ErrSignatureKeyIDMismatch`); wrong-key and
  invalid-signature errors include verification state/reason detail.
  `GenerateSignedStructuredSeedWithKey` rejects empty
  Key IDs with `ErrEmptySignatureKeyID` (`SignEd25519` keeps accepting them for
  compatibility); non-structured `ParseStructuredSeed` input matches both
  `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`. These add strict verification,
  automatic Key ID derivation, canonical option matching with field-level differences,
  and treat verification results relative to an out-of-band trusted public key.
  Callers of `GenerateSignedStructuredSeed` must clear the returned private key.
- **CLI:** `handyid seed generate-plain` prints
  `{"ok":true,"plain_seed":"<32 lowercase hex characters>"}` from 16 random bytes; the
  value randomizes a Basic namespace/permutation and is not a secret key. Documented
  base64url-recommended `-producer-key` handling (base64url is attempted before hex).
- **CLI `seed inspect`:** now emits enriched JSON from `InspectSeed` while preserving
  existing fields: common fields are `ok`, `kind`, `profile`, `alphabet`, `min_length`,
  `max_length`, `valid`, `needs_trim`, `plain_ready`, `checksum`, `readability`,
  `enhanced`, `cryptographic`, `producer_signature`, `legacy`, `encoding`, `total_slots`,
  `total_slots_text`, and `total_slots_overflows_int64`; Structured Seeds also report
  `structured`, `identifier`, `algorithm`, `configuration`, `hash`, `hash_valid`,
  `signature_present`, `signature_status`, and `version` (invalid seeds still fail with
  exit 1). Plain seed `42` reports `plain_ready:true`, `total_slots:4311578947360000`,
  `total_slots_text:"4311578947360000"`; `" 42 "` reports `needs_trim:true`,
  `plain_ready:false`, `valid:true`; an Enhanced Structured Seed reports
  `checksum:true`, `readability:true`, `enhanced:true`, `total_slots:0`,
  `total_slots_text:"16024522975128986079"`, `total_slots_overflows_int64:true`,
  `plain_ready:false`.
- **JavaScript/TypeScript:** new pure synchronous lite validator subpath
  `handyid/validate` (`validateCode`, `validCode`, `validateCodeNormalized`,
  `validCodeNormalized`, `validateEnhancedCode`, `validEnhancedCode`,
  `validateEnhancedCodeNormalized`, `validEnhancedCodeNormalized`, `normalizeCode`,
  `ValidationError`, `ALPHABET`, `CHECKSUM_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`,
  `BASIC_MIN_LENGTH`, `BASIC_MAX_LENGTH`, `ENHANCED_MIN_LENGTH`,
  `ENHANCED_MAX_LENGTH`) supporting the default alphabet, checksum v1, readability
  consecutive-repeat rule (enabled only by `enhanced: true` or `readability: true`;
  `maxConsecutiveSame` defaults to 2, 0 selects 2, 1 forbids adjacent repeats, and
  readability-only sub-options are ignored while readability is disabled), Enhanced
  (checksum v1 plus no adjacent identical characters
  across the whole final ID, default total 4..16), and custom min/max bounds.
  `validateCode`/`validateEnhancedCode` and `normalizeCode` never trim implicitly and
  throw `TypeError` for non-string inputs; the `*Normalized` variants trim via
  `normalizeCode` first (case preserved). All boolean `valid*` variants accept any value
  and return `false` for non-string inputs and code-validation failures; configuration
  and unsupported-option errors still throw `ValidationError` (code
  `unsupported_lite_option` for custom alphabets, cryptographic mode, producer
  signatures, occurrence limits, forbidden patterns, or boundary checks).
  `ValidationError` (and its frozen `.details`) now reports 1-based byte `position`,
  raw-byte `character`, decoded `characterRune` (Unicode character at the offending
  byte, falling back to the raw byte character for invalid UTF-8),
  `minLength`/`maxLength`, and `checksumVersion` for checksum failures. `normalizeCode`
  trims surrounding whitespace preserving case with Go `strings.TrimSpace` semantics
  (trims U+0085, not U+FEFF), unlike JavaScript `String.prototype.trim()` (trims
  U+FEFF, not U+0085). Its tests compare results with the main WASM binding. Also
  added `generatePlainSeed()` (32 lowercase hex characters; throws `HandyIDError` code
  `runtime_error` when Web Crypto randomness is unavailable) and exported `./validate`
  package contents (`handyid-validate.mjs`/`.d.ts`) with binding tests.
- **Python:** `generate_plain_seed()` returning 32 lowercase hex characters from
  `secrets.token_hex(16)` for Basic namespace/permutation randomization (not a secret
  key; Cryptographic mode still requires a Structured Seed).
- **CLI `validate` producer signatures:** `handyid validate` with `-producer-key`
  verifies producer-signed IDs (signature-only and checksum+signature layouts, plain or
  Structured Seed) and reports `valid`, `slot`, `signature_ok`, and `tag`; wrong keys
  return `valid:false` with `id_signature_verification_failed`, and missing required
  keys report `id_signature_key_required`. Structured Seed layouts come from the seed
  without repeating signature flags.
- **Conformance vectors:** `testdata/format_v1_feature_vectors.json` freezes fixed-seed
  Enhanced vectors (including segment boundaries such as 6840/6841 and 137161/137162
  and the last Enhanced 4..16 slot), Enhanced per-width capacities, and
  Basic/checksum/Enhanced validation cases with error kinds. It is consumed by the Go
  tests (`tests/feature_vectors_test.go`); the JS lite validator mirrors the frozen
  checksum v1 table and validation semantics with parity tests against the main WASM
  binding, and other bindings may optionally consume the published file.

### Changed
- CLI Structured Seed guard now rejects all explicit feature/alphabet/length flags with
  `-structured-seed` or a structured-shaped `-seed` (including `-seed`, `-alphabet`,
  `-min-length`, `-max-length`, `-checksum`, `-checksum-version`, `-enhanced`,
  `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`,
  `-forbidden-pattern`, `-check-checksum-boundary`, `-candidate-correction`,
  `-profile-file`, `-key-id`, `-producer-signature-length`, and
  `-producer-signature-placement`) with the existing usage error text;
  `-producer-key` and trusted-public-key/signature verification flags remain allowed.
  CLI error classifications remain unchanged. `StructuredSeed.Configuration()` returns
  a deep copy of the canonical configuration (copying `ForbiddenPatterns`, and
  `Cryptographic`/`Signature` pointers) and feature-settings JSON parsing clones
  `Readability`/`Signature` options so caller mutation cannot alter seed/generator
  configuration. Documentation: clarified output types across examples; documented how
  adjacent-identical-character rules and checksums reduce capacity and make length
  segments fill sooner (`totalSlots` versus `capacityForOptions`), including two-int64
  capacity reconstruction (range, overflow, negative Low, and concrete values) in the
  C READMEs; documented that Structured Seed commands do not repeat feature flags;
  standardized short-ID examples for basic IDs, checksum, 4-character producer
  signatures, and combined layouts with verified generated outputs; moved long seed
  literals into variables before calls; added plain-seed documentation and corrected
  the full `FeatureGenerator` signature in the Python READMEs; corrected C# `.NET 6+`
  requirements, optional feature lists, and `ValidationResult` formatting; documented
  validate_seed/ValidateSeed plain-vs-structured semantics and that Python/JS expose no
  plain-only strict validator; documented the lite validator semantics/scope/duplication
  and Ed25519 trust-anchor storage threat model, plain-vs-structured seed caveats, and
  `CodeError` no-secret guarantees in `SECURITY.md`; documented `Options()`/
  `Configuration()` roles, new API semantics, feature vectors, and API-addition rules
  in `DESIGN.md`, `CONTRIBUTING.md`, and binding READMEs; fixed duplicated Chinese
  heading typos; and updated package/build version defaults to `1.0.9`.
- **Seed classification and validation semantics (migration):** `SeedInfo.Valid` means a
  classifiable valid legacy or Structured Seed and remains true for a surrounding-
  whitespace plain seed (`NeedsTrim=true`, `PlainReady=false`); use `PlainReady` (or
  `Valid && !NeedsTrim && !Structured`) before `NewPlainChecked`. `NewChecked` still
  accepts a whitespace-padded plain seed verbatim; `NewPlainChecked` rejects it with an
  error wrapping `ErrSeedWhitespace` and the hint to call `NormalizeSeed` when trimming
  is intended, and rejects structured-shaped input with an error wrapping
  `ErrPlainSeedRequired`; test these with `errors.Is`. Non-structured
  `ParseStructuredSeed` input matches both `ErrNotStructuredSeed` and
  `ErrInvalidStructuredSeed`. `InspectSeed` remains structural/diagnostic and does not
  verify Ed25519 signatures; use `ParseVerifiedStructuredSeed` or
  `VerifySignature(...).RequireValid()` for provenance. Invalid/malformed inputs leave
  feature/capacity `SeedInfo` fields (`Checksum`, `Readability`, `Enhanced`,
  `TotalSlots`, `TotalSlotsText`, `TotalSlotsOverflowsInt64`) at their zero values.
- **CodeError and validation helper semantics (migration):** readability violations now
  populate `Position`, `Character`, and `CharacterRune` instead of leaving them unset;
  `Character` remains the offending raw byte, `Position` is a 1-based byte position, and
  `CharacterRune` is the decoded UTF-8 rune (0 when unavailable/invalid). Encode-path
  exhausted errors expose a `*CodeError` with Kind exhausted while continuing to match
  `ErrExhausted` (and not `ErrInvalidCode`); decode-path exhausted errors still match
  both. `ValidateEnhancedCode`/`ValidEnhancedCode` keep not trimming; use
  `ValidateEnhancedCodeNormalized`/`ValidEnhancedCodeNormalized` (or
  `ValidateCodeNormalized`/`ValidCodeNormalized`) for raw user input (trim via
  `Normalize`, case preserved). `EnhancedOptions()` is a marker with nil subfields; do
  not mutate it in place. `Format.TotalSlots`/`Generator.TotalSlots` return `0` on
  overflow (use `TotalSlotsText`/`TotalSlotsBig`/`TotalSlotsOverflowsInt64`), and
  `WidthSegments` recomputes fresh values on each call.
- **Structured Seed option and signature helpers (migration):**
  `StructuredSeed.ValidateOptions` now returns a `*OptionsConflictError` with
  `SeedProfile`, `OptionsProfile`, and field-level `Differences` while still matching
  `ErrStructuredSeedOptionsConflict` via `errors.Is`; `DiffOptions` returns the same
  differences and `MatchesOptions` is unchanged. `ParseVerifiedStructuredSeed` accepts
  one or more `expectedKeyID` values as any-of (key rotation): an old single expected
  Key ID keeps working, no expected Key ID skips the Key ID check, and explicit `""`
  matches only an empty bound Key ID. Wrong-key/invalid-signature errors include
  state/reason detail while preserving sentinels. `GenerateSignedStructuredSeedWithKey`
  now rejects an empty
  Key ID with `ErrEmptySignatureKeyID`; pass a non-empty Key ID or use
  `SignEd25519WithKeyPair` (lower-level `SignEd25519` still accepts empty Key IDs for
  compatibility). `GenerateSignedStructuredSeedString` clears its temporary private key;
  callers of `GenerateSignedStructuredSeed` must clear the returned private key.
- **JavaScript/TypeScript lite validator (migration):** `validCode`,
  `validEnhancedCode`, and the normalized `valid*` variants now return `false` for
  non-string inputs instead of throwing `TypeError`; `validate*` and `normalizeCode`
  still throw `TypeError` for non-string inputs. `normalizeCode` follows Go
  `strings.TrimSpace` (trims U+0085, not U+FEFF), unlike JavaScript `trim()` (trims
  U+FEFF, not U+0085); normalize/validate raw input with the `*Normalized` variants when
  that distinction matters. `ValidationError` adds `characterRune`, `minLength`,
  `maxLength`, and `checksumVersion` alongside existing fields and frozen `.details`.

### Fixed
- CLI error classification unwraps `CodeError` to its legacy cause so error codes such
  as `checksum_mismatch`, `readability_violation`, and `invalid_character` remain
  unchanged.
- `CodeError` metadata is now consistently populated and documented: readability
  violations include the 1-based byte `Position`, offending `Character`, and decoded
  `CharacterRune`; multi-byte invalid characters expose the user-visible rune through
  `CharacterRune` while `Character` keeps the raw byte; validation order is documented
  and covered by tests.
- Encode-path exhaustion is consistent across `EncodeSlot`, `EncodeSlotBig`, `Encode`,
  `EncodeWithAlphabet`, `EncodeWithOptions`, `SignSlot`, and `SignSlotBig`: all return `*CodeError` with Kind
  exhausted wrapping `ErrExhausted`, preserve `errors.Is(err, ErrExhausted)`, and do not
  match `ErrInvalidCode`; decode-path exhausted errors keep matching both.
- `BasicTotalSlots` is now a compile-time `int64` constant whose equality with the
  derived `TotalSlots` is enforced by tests; `InspectSeed`/`SeedInfo` populate
  `PlainReady`, feature flags, and exact/overflow capacity fields consistently
  (feature/capacity fields zero for invalid/malformed input).
- `ValidatePlainSeed`/`NewPlainChecked` errors now include actionable migration hints
  (`NormalizeSeed`, `InspectSeed`/`ParseStructuredSeed`) without breaking `errors.Is`
  sentinel matching; `NewPlainChecked` propagates them unchanged.
- Structured Seed diagnostics are more precise: `OptionsConflictError` and `DiffOptions`
  report deterministic field-level differences, wrong-key/invalid-signature errors
  include state/reason detail while preserving sentinels, non-structured parse errors match
  both `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`, and empty Key IDs are
  rejected by `GenerateSignedStructuredSeedWithKey` / `ErrEmptySignatureKeyID`.
- Removed stale/ambiguous documentation details: `validate_seed` wording (now
  non-blank plain seed or valid Structured Seed, malformed structured shapes false),
  default-bounds checksum layout explanation, wrapper optional-feature lists (including
  `AlphabetWithFeatures`), and language-guide requirement/annotation inconsistencies.
  Aligned GoDoc/comments and docs (English and zh-CN) with the follow-up seed,
  validation, structured-error, capacity, JS lite, and CLI `seed inspect` behavior;
  examples and JSON fields were verified against the implementation.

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
  seeds are not detected and decode to a different slot (for cross-seed rejection,
  enable the optional short producer signature with a distinct key per component); that
  format v1 has no checksum;
  and that the shuffle's modulo bias is an accepted tradeoff that does not affect
  bijections, uniqueness, or reversibility.
