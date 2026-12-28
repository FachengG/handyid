# Contributing to handyID

Thanks for your interest in `handyid`. Contributions are welcome, especially bug
reports, additional cross-language parity checks, tests, and documentation
clarifications. Please open an issue or pull request on GitHub and follow the
guidelines below.

`handyid` is a human-friendly deterministic identifier system designed to reduce human
transcription error in workflows that still rely on handwritten IDs — including IoT field
labels, farm records, takeaway order tickets, and outdoor delivery, inspection, and
repair work. Keep that purpose in mind when changing behavior, messages, or examples:
short, unambiguous codes; a manual-entry check that lists the allowed alphabet; honest
documentation of limitations.

## Development environment

The repository is a single Go module with zero third-party Go dependencies.

### Required

- **Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI)** (the version pinned in `go.mod`; use a recent Go 1.21+ toolchain to build the WASI/dist artifacts). With `GOTOOLCHAIN=auto` (the default),
  older toolchains download the pinned release automatically.
- A POSIX shell (for `scripts/build-dist.sh` and `scripts/test-bindings.sh`).

### Optional (for precompiled artifacts and bindings)

<table align="center">
  <thead>
    <tr>
      <th align="center">Tool</th>
      <th align="center">Needed for</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">C compiler (<code>clang</code>, <code>gcc</code>, or MinGW-w64 GCC on Windows)</td>
      <td align="center">C shared library and C/C++ tests</td>
    </tr>
    <tr>
      <td align="center">C++17 compiler (<code>c++</code>/<code>clang++</code>)</td>
      <td align="center">Header-only C++ wrapper tests</td>
    </tr>
    <tr>
      <td align="center">Python 3.8+</td>
      <td align="center">Python <code>ctypes</code> binding tests</td>
    </tr>
    <tr>
      <td align="center">Node.js 18+</td>
      <td align="center">JS/WASM binding and WASI CLI tests</td>
    </tr>
    <tr>
      <td align="center">Node.js 22.18+</td>
      <td align="center">Running <code>bindings/js/example.ts</code> directly (native TypeScript execution)</td>
    </tr>
    <tr>
      <td align="center">JDK 22+ (<code>javac</code>/<code>java</code>)</td>
      <td align="center">Java FFM binding, tests, and <code>dist/java/handyid.jar</code></td>
    </tr>
    <tr>
      <td align="center">.NET 8 SDK (<code>dotnet</code>)</td>
      <td align="center">C# P/Invoke tests (library targets .NET 6+)</td>
    </tr>
  </tbody>
</table>

`scripts/test-bindings.sh` runs the binding tests for available runtimes; every test that
runs must pass.

## Common commands

```bash
make test             # go test ./...
make race             # go test -race -cover ./...
make fuzz             # short fuzz pass; FUZZTIME=30s make fuzz for longer
make bench            # benchmarks
make dist             # build all precompiled artifacts into dist/
make test-bindings    # run all available binding parity tests against dist/
make test-artifacts   # build/install npm + Python + Java artifacts and smoke test them outside the repo
make clean            # remove dist/
```

The underlying commands are:

```bash
go vet ./...
go test ./...
go test -race -cover ./...
go test -run '^$' -fuzz=FuzzEncodeDecodeRoundTrip -fuzztime=10s ./tests
go test -run '^$' -fuzz=FuzzDecodeSlot -fuzztime=10s ./tests
go test -run '^$' -fuzz=FuzzStructuredSeedParse -fuzztime=10s ./tests
go test -run '^$' -fuzz=FuzzFeatureSettingsJSON -fuzztime=10s ./tests
go test -run '^$' -fuzz=FuzzSignedIDVerify -fuzztime=10s ./tests
go test -run '^$' -bench=. -benchmem ./tests
./scripts/build-dist.sh
./scripts/test-bindings.sh
```

Before opening a pull request, run at least:

```bash
gofmt -l .            # should print nothing
go vet ./...
go test -race -cover ./...
```

If you changed the C ABI, CLI, WASM bridge, bindings, or build script, also run
`./scripts/build-dist.sh` and `./scripts/test-bindings.sh` with the available runtimes.

## Format, seed, and golden-vector policy

These rules protect persisted identifiers and cross-language compatibility.

### Format v1 is frozen

- Do **not** change `FormatVersion`, `BaseAlphabet`, `MinLength`, `MaxLength`,
  `TotalSlots`, the shuffle or coefficient derivation, the Feistel structure, the
  coefficient modulus, or the segment arithmetic in place.
- Do **not** change the default alphabet (`3457DFHJPRTaefhjnrty`), including adding
  back `K/k` or other excluded glyphs, without a new format version and an explicit
  migration plan.
- Algorithm or format changes require incrementing `FormatVersion` and keeping v1
  decoding available for historical values. v1 tests and golden vectors must keep
  passing.

### Golden vectors

- `testdata/format_v1_vectors.json` is the frozen cross-language contract. It uses
  decimal strings for slots and `total_slots` so JavaScript never loses precision above
  `2^53`. The default `TotalSlots` is derived from `BaseAlphabet` and the length bounds
  by one length-range computation, and custom capacity is computed from the alphabet;
  never hardcode a separate total, add per-width constants, or add a C
  `HANDYID_TOTAL_SLOTS` macro.
- `testdata/format_v1_feature_vectors.json` freezes the Enhanced feature contract:
  fixed-seed Enhanced slot/code vectors (including segment boundaries such as
  `6840`/`6841`, `137161`/`137162`, and the last Enhanced 4..16 slot), Enhanced
  per-width capacities, and Basic/checksum/Enhanced validation cases with error kinds.
  It is the feature-vector companion to the Basic vectors.
- **Never regenerate v1 vectors without a new `FormatVersion`.** Do not edit existing v1
  slot/code pairs, alphabets, constants, capacities, validation cases, or seeds to make
  a test pass. Fix the implementation instead. Feature-vector regen must be an
  intentional, reviewed change limited to adding coverage or accompanying a new format
  version; existing frozen expectations must not be rewritten in place.
- Add new vectors only when extending coverage, and keep seeds neutral
  (`handyid-example-a/b/c`, `handyid-format-v1-vector-seed`, `42`,
  `handyid-example-a`, `ai18n`) or clearly synthetic.
- If a new format version is introduced, add new vectors under a versioned name; do not
  remove or rewrite the v1 files.
- `testdata/format_v1_feature_vectors.json` is consumed by the Go tests
  (`tests/feature_vectors_test.go`). The JS lite validator (`bindings/js/handyid-validate.mjs`)
  duplicates the frozen checksum v1 table and validation semantics and its tests compare
  against the main WASM binding; other bindings may optionally consume the published file
  but are not required to load it. Do not claim that every binding consumes the file.
  Keep the lite table/semantics in sync if the checksum version or format changes.

### Seeds and custom alphabets

- The library is seed-agnostic. Do **not** add production, private, customer, or
  project-specific seeds to the library, docs, examples, tests, or vectors.
- Use `"42"` for all documentation examples. Tests may use synthetic seeds such as
  `"package-test-seed-a"`, `"error-test-seed"`, or the neutral golden-vector seeds.
- Custom alphabets used with persisted data must be defined by the caller. Document that
  the seed and the configured alphabet are a deployed format and must be persisted
  together.
- Custom alphabet rules: at least two unique printable ASCII characters (`0x21..0x7E`),
  no spaces, capacity `sum(base^4..base^12)` must fit in `int64` (base 37 maximum; base
  38 is rejected with `ErrInvalidAlphabet`). Capacity is always computed from the
  alphabet (`CapacityForAlphabet`, `handyid_total_slots_for_alphabet`), never supplied
  by the caller. Invalid alphabet input must fail closed.
- A configured alphabet is the raw, unshuffled alphabet; the library shuffles it per
  seed. Do not pass a previously shuffled alphabet.

### Behavior and tests

- Keep the mapping deterministic: no runtime randomness, clock, or map-order dependence.
- Invalid-code errors must remain actionable: include the reason, the offending
  character and 1-based position when applicable, the full configured alphabet, the
  length range, and case sensitivity. This error is a human transcription check.
- Preserve exact inverse behavior for every width 4..12, including odd and even widths,
  segment boundaries, and custom alphabets. `TotalSlots` must stay derived from
  `BaseAlphabet` and the length bounds by a length-range loop (which also supports future
  bounds such as `min=6`, `max=18` without rewriting per-width constants) rather than a
  hand-maintained literal. `BasicTotalSlots` must stay a compile-time `int64` constant
  equal to `4311578947360000` and equal to `TotalSlots` (tests enforce equality); do not
  turn it into a variable. `BasicMinLength`/`BasicMaxLength` and
  `EnhancedMinLength`/`EnhancedMaxLength` remain compile-time constants.
- Keep `DecodeSlot` and capacity validation overflow-safe for all admitted bases; test
  base 37 acceptance and base 38 rejection.
- Preserve error compatibility when adding structured errors: `CodeError` must keep
  legacy error text and `errors.Is` sentinel matches (`ErrInvalidCode`,
  `ErrInvalidLength`, `ErrInvalidCharacter`, `ErrChecksumMismatch`,
  `ErrReadabilityViolation`, `ErrExhausted`) working while exposing additional context
  through `errors.As`. Validation runs in the order length, character, checksum (when
  enabled), then readability (when enabled), stopping at the first failure; Basic format
  v1 checks length then character. `Position` is a 1-based byte position, `Character` is
  the offending byte, and `CharacterRune` is the decoded UTF-8 rune at that position
  (`0` when not applicable or invalid UTF-8); readability violations also fill
  `Position`/`Character`/`CharacterRune`. Encode-path exhausted errors (`EncodeSlot`,
  `EncodeSlotBig`, `Encode`, `EncodeWithAlphabet`, `EncodeWithOptions`, `SignSlot`, `SignSlotBig`) must return a
  `*CodeError` with Kind `exhausted` wrapping `ErrExhausted`, matching `ErrExhausted`
  and not `ErrInvalidCode`; decode-path exhausted errors keep matching both. Test every
  field and sentinel contract.
- Keep validation helper trimming explicit: `ValidateCode`, `ValidateEnhancedCode`,
  `ValidCode`, and `ValidEnhancedCode` do not trim surrounding whitespace;
  `ValidateCodeNormalized`, `ValidateEnhancedCodeNormalized`, `ValidCodeNormalized`, and
  `ValidEnhancedCodeNormalized` trim via `Normalize` first (case preserved). `ValidateCode`
  and `ValidateEnhancedCode` follow the same length -> character -> checksum ->
  readability order and return `*CodeError` with `CharacterRune` and readability
  positions. `EnhancedOptions()` returns a profile marker (`Enhanced=true`, nil
  checksum/readability subfields) that option resolution expands; do not mutate it in
  place.
- Keep width/capacity helpers consistent: width segments are configured total ID lengths
  (including checksum, excluding the producer signature tag), segment `FirstSlot`/`LastSlot`
  are nil in Cryptographic mode (sequential slot order is unavailable), and capacity
  overflow is handled explicitly without truncation. `WidthSegment.CapacityInt64`,
  `FirstSlotInt64`, and `LastSlotInt64` are nil-safe (returning `(0, false)` for nil or
  out-of-int64 values); `Generator.WidthRange` returns `ok=false` for a nil receiver,
  out-of-range width, Cryptographic mode, or int64 overflow; `CapacityAtWidthInt64`
  returns an error wrapping `ErrCapacityOverflow` above int64 and `ErrInvalidLength` for
  out-of-range widths; `Generator.SlotWidthBig` handles slots above `math.MaxInt64`.
  Document that `WidthSegments` recomputes fresh `big.Int` values on each call (cache on
  hot paths), that `Format.TotalSlots`/`Generator.TotalSlots` return `0` when capacity
  exceeds int64 (use `TotalSlotsText`/`TotalSlotsBig`/`TotalSlotsOverflowsInt64`/
  `MaxInt64Slot`/`SlotFitsInt64`), and that `EnhancedOptions()` is a profile marker with
  nil subfields that must not be mutated in place.
- Seed helpers must keep plain and structured seeds distinct: plain seeds are used
  verbatim (no trimming or case folding), are not secret keys, and never enable
  Cryptographic mode; structured-shaped values require Structured Seed parsing.
  `ValidatePlainSeed`/`NewPlainChecked` errors wrap `ErrSeedWhitespace`/
  `ErrPlainSeedRequired` with actionable hints (callers use `errors.Is`);
  `NewPlainChecked` propagates hints unchanged. `SeedInfo.PlainReady` is true exactly for
  a valid legacy seed without surrounding whitespace; a surrounding-whitespace plain seed
  reports `Valid=true, NeedsTrim=true, PlainReady=false`. Feature/capacity fields
  (`Checksum`, `Readability`, `Enhanced`, `TotalSlots`, `TotalSlotsText`,
  `TotalSlotsOverflowsInt64`) are zero for invalid/malformed inputs. `InspectSeed` is
  diagnostic only and never verifies Ed25519 signatures:
  `Valid=true` and `HasEd25519Signature=true` do not prove provenance (a tampered signed
  seed still reports both); document `ParseVerifiedStructuredSeed` and
  `VerifySignature(...).RequireValid()` as the provenance APIs.
- Structured Seed helpers must preserve sentinel compatibility: `OptionsConflictError`
  wraps `ErrStructuredSeedOptionsConflict`, exposes `SeedProfile`, `OptionsProfile`, and
  deterministic `Differences`, and `DiffOptions` matches `MatchesOptions`/
  `ValidateOptions`. `ParseVerifiedStructuredSeed` accepts one or more expected Key IDs
  as any-of (key rotation); no expected Key ID skips the Key ID check, and explicit `""`
  matches only an empty bound Key ID. Errors preserve sentinels
  (`ErrSignatureNotPresent`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPublicKey`,
  `ErrSignatureVerificationFailed`, `ErrSignatureKeyIDMismatch`); wrong-key and
  invalid-signature errors include verification state/reason detail.
  `GenerateSignedStructuredSeedWithKey` rejects an empty Key ID with
  `ErrEmptySignatureKeyID` while `SignEd25519` keeps its compatibility behavior;
  non-structured `ParseStructuredSeed` input matches both `ErrNotStructuredSeed` and
  `ErrInvalidStructuredSeed`. `GenerateSignedStructuredSeedString` clears its temporary
  private key; document that callers of `GenerateSignedStructuredSeed` must clear the
  returned private key.
- Document the known tradeoffs honestly in `DESIGN.md` when behavior is intentionally
  limited (seed mapping is namespace-based so cross-seed codes are not rejected by
  default; optional short producer signatures with per-component keys provide that check;
  checksum optional and not authentication; modulo bias; security properties that depend
  on `cryptographic=true`; cryptographic mode performance/domain limits and review
  status).
- Maintain immutable, concurrency-safe objects and bounded work per call.

## Documentation parity

When behavior, constants, examples, error messages, or APIs change, update all relevant
documentation in the same pull request:

- `README.md` and `README.zh-CN.md` (GitHub/Go package entry points)
- `DESIGN.md` and `SECURITY.md`
- `docs/FEATURES.md`, `docs/FEATURES.zh-CN.md`, and `docs/GO-API.md`
- `bindings/README.md` / `bindings/README.zh-CN.md` and language package READMEs (including npm `bindings/js/README*.md` and PyPI `bindings/python/README*.md`)
- `CHANGELOG.md` (for user-visible changes)

Rules for docs:

- **New APIs and features:** every user-visible API, flag, subcommand, error type, or
  feature-vector change must be implemented with tests and documented in the same pull
  request. Update the relevant API summaries, optional-feature lists, complete examples,
  CHANGELOG, and cross-language docs where the API exists; never document or invent an API
  for a binding that does not expose it. State the format-v1 stability promise (frozen
  defaults, vectors, and persisted formats; new format versions only with a migration path)
  wherever behavior/versions are described.
- **New conventions:** document capacity/width semantics (total configured length includes
  checksum, excludes producer signature tag; `TotalSlots` is `0` on int64 overflow), seed
  classification (plain vs structured, `SeedInfo.PlainReady`/`Valid`/`NeedsTrim`
  semantics, validation rules, plain seed is not a secret, `InspectSeed` does not verify
  Ed25519 signatures), structured error compatibility (`CodeError` validation order,
  `Character`/`CharacterRune`, encode-vs-decode exhausted sentinel matching, `errors.As`
  while preserving legacy messages/sentinels), normalized validation helpers and their
  trimming behavior, structured-seed option/signature helpers, and trust-anchor
  requirements for Ed25519 verification.
- **Seed validation/parse documentation:** describe `ValidateSeed` /
  `handyid_validate_seed` / `validate_seed` / `validateSeed` accurately: it returns true
  for a non-blank plain seed used verbatim or a valid Structured Seed, and false for blank
  input or malformed structured-shaped values. Never describe it as whitespace-only
  validation. Distinguish `IsStructuredSeed` (shape predicate), `ParseSeed`
  (classify/parse), `InspectSeed`/`SeedInfo` (diagnostic classification, `PlainReady`,
  `Checksum`/`Readability`/`Enhanced`, exact `TotalSlots*`, and no seed material),
  `ValidatePlainSeed`/`NewPlainChecked` (plain-only strict with hint-wrapped
  `ErrSeedWhitespace`/`ErrPlainSeedRequired`; exposed in Go only),
  `ParseVerifiedStructuredSeed` (strict Ed25519 verification; one-or-more expected Key
  IDs are any-of, no expected ID skips the check, explicit `""` matches only an empty
  bound ID), and note that bindings such as Python/JS do not expose a separate plain-only
  strict validator. Seed validation and inspection are usability/parse checks, not a
  security boundary: they do not trim/case-fold, check seed strength, or verify Ed25519
  signatures (`InspectSeed` reports `Valid=true`/`HasEd25519Signature=true` for a
  tampered signed seed because the block is present).
- **JS lite validator semantics:** document `handyid/validate` as a pure synchronous
  default-alphabet format-v1 subset: Basic, checksum v1, readability consecutive-repeat
  rule (`readability: true` with `maxConsecutiveSame`, default 2, 0 selects 2, 1 forbids
  adjacent repeats; readability-only sub-options are ignored while readability is
  disabled, matching the main binding), Enhanced (checksum v1 + no adjacent identical
  characters across the whole final ID, default total 4..16), and custom min/max bounds.
  Document its exported constants (`ALPHABET`, `CHECKSUM_VERSION`, `MIN_LENGTH`,
  `MAX_LENGTH`, `BASIC_MIN_LENGTH`, `BASIC_MAX_LENGTH`, `ENHANCED_MIN_LENGTH`,
  `ENHANCED_MAX_LENGTH`), strict `validate*` functions (no implicit trim; `TypeError` for
  non-string codes), `validate*Normalized`/`valid*Normalized` (trim via `normalizeCode`,
  case preserved), and that all boolean `valid*` functions return `false` for non-string
  codes and code-validation failures while configuration/unsupported-option errors still
  throw `ValidationError` (`unsupported_lite_option` for custom alphabets, cryptographic
  mode, producer signatures, and readability-enabled occurrence limits/forbidden
  patterns/boundary checks). Document `ValidationError` fields (frozen `.details` too):
  1-based byte `position`, raw-byte `character`, `characterRune` (decoded Unicode
  character at that position, falling back to the raw byte character for invalid UTF-8),
  `minLength`/`maxLength`, and `checksumVersion` for checksum failures. `normalizeCode`
  trims surrounding Unicode whitespace preserving case using Go `strings.TrimSpace`
  semantics (trims U+0085, not U+FEFF), which differs from JS `String.prototype.trim()`
  (trims U+FEFF, not U+0085); call out this migration difference. Keep its result shape
  and readability/Enhanced semantics aligned with the main binding, and never advertise
  it for unsupported features.
- **Code comments, docs, and migration notes:** update GoDoc and code comments in the same
  change as behavior so comments, README/DESIGN/API docs, binding docs, and examples stay
  aligned (including faithful zh-CN parity, not translated mismatches). When behavior
  changes, include migration notes with exact old/new behavior and replacement APIs, for
  example `NewChecked` (verbatim seed) to `NewPlainChecked` (rejects surrounding
  whitespace with `ErrSeedWhitespace`/`NormalizeSeed` hint), `ValidateEnhancedCode`/
  `ValidEnhancedCode` (no trim) to their normalized variants, `InspectSeed.PlainReady`
  instead of `Valid` for `NewPlainChecked`, JS `normalizeCode` trim semantics versus
  `trim()`, and encode exhausted errors (`errors.Is(err, ErrExhausted)` and not
  `ErrInvalidCode`). Use `errors.Is` in examples and migration notes rather than direct
  error comparison.
- All examples use seed `"42"` with the current verified outputs: alphabet
  `n7RehD3arPTFt54fyHjJ`, slot 1 `y4PR`, slot 2 `Hae3`, slot 3 `hr4t`, slot 42 `JaD3`,
  slot 160000 (last 4-char segment) `fDjP`, slot 160001 (first 5-char segment) `y4hPR`,
  last slot `TtaTfDy5eejP`. Feature outputs: checksum default bounds slot 1 `43Ra`;
  checksum aligned (`MinLength=5, MaxLength=13`) slot 1 `y4PRf`; Enhanced slot 1 `r4JF`;
  readability `max_consecutive_same=1` slot 1 `3FfH`. The synthetic seed
  `"use-a-high-entropy-seed"` may also be used when illustrating seed choice (basic
  `yttn`, Enhanced `JD4H`, checksum aligned `yttnr`). Under seed `43`, slot 1 is `JhfD`
  and `y4PR` decodes to `48746`; `57DF` under seed `42` decodes to `138194`.
- Use short, real generated IDs in examples. Cover the basic ID, checksum (`y4PRf`),
  Enhanced (`r4JF`), and short producer signature layouts with their decomposition:
  signature-only `y4PRT3TD` (`y4PR` + tag `T3TD`), checksum + signature
  `after_checksum` `y4PRfT3TD` (`y4PR` + `f` + `T3TD`), `before_checksum` `y4PRT3TDf`
  (`y4PR` + `T3TD` + `f`), default-checksum layouts `43RaTRhr` / `43RTRhra`, and
  Enhanced + signature `r4JFHnh3`. Signature examples use seed `"42"`, slot `1`, and
  the shared demo producer key bytes `0x00..0x0f` (base64url
  `AAECAwQFBgcICQoLDA0ODw`); CLI examples must pass the base64url form with
  `-producer-key` (the CLI tries base64url before hex).
- Every example output must be genuinely generated by the current implementation with
  the exact seed, options, alphabet/lengths, and producer key shown; never hand-write an
  ID or copy an output from different settings.
- In JavaScript/TypeScript docs, program-output comments/examples may show the actual
  BigInt `n` suffix (for example `// 4311578947360000n (bigint)`); readers know BigInt
  and no separate explanation is required. However, prose, explanations, tables, and
  headings must use plain decimal values without `n` (for example `4311578947360000`):
  `n` is JS BigInt literal/console display syntax, not part of an ID or a human-facing
  number. Keep output type annotations and long-literal extraction rules.
- When a code example annotates output types, annotate EVERY output in that block
  consistently (for example JS `// "y4PR" (string)`, `// 1 (bigint)`; Python
  `# "y4PR" (str)`, `# 1 (int)`; Go `// "y4PR" (string)`, `// 1 (int64)`; Java
  `// "y4PR" (String)`, `// 1 (long)`; C# `// "y4PR" (string)`, `// 1 (long)`; C++
  `// "y4PR" (std::string)`, `// 1 (std::int64_t)`). Do not mix annotated and
  unannotated outputs in the same block.
- Extract long literals (master seeds, long alphabets, producer keys) into a clearly
  named variable on its own line before calling the API (for example
  `master = "000102030405060708090a0b0c0d0e0f"` then `structure_seed(master, ...)`).
  Short seed `"42"` may stay inline.
- Document that a Structured Seed embeds its feature/alphabet/length configuration:
  CLI examples using `-structured-seed` (or a structured-shaped `-seed`) must not repeat
  `-seed`, `-alphabet`, `-min-length`, `-max-length`, `-checksum`,
  `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`,
  `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern`,
  `-check-checksum-boundary`, `-candidate-correction`, `-profile-file`, `-key-id`,
  `-producer-signature-length`, or `-producer-signature-placement` (the CLI rejects
  that combination with `usage`). `-producer-key` and trusted-public-key/signature
  verification flags remain allowed with structured seeds. Legacy `-seed 42` examples
  still show the matching feature flags on decode.
- Do not include production or project-specific seeds, private names, or stale
  format facts (for example an older alphabet or hand-written capacity totals).
- Keep the human-transcription-error motivation prominent: identifiers are designed for
  people to read, write, copy, dictate, and re-enter. Without `cryptographic=true`,
  "random-looking" is an incidental side effect and not a security claim; with
  `cryptographic=true`, keyed unpredictability is a real feature within the documented
  domain/query bounds and is not a substitute for authorization or credential storage.
- Document the three validation layers (format validity, seed-bound decoding, domain
  validity) and the cross-seed behavior and mitigation guidance (namespace-based seed
  mapping; optional short producer signature with a distinct producer key per
  seed/component, the shared-key and checksum caveats) wherever callers might mix seeds.
- Keep the README and DESIGN consistent with `handyid.go`; the code is the source of
  truth. Use valid format examples such as `57DF` (the current 20-character alphabet
  includes `3`, `4`, `5`, `7` and excludes `9`), and invalid examples such as `57dF` or
  `579d`.

## Code style

- Prefer small, focused changes and add tests for each behavior.
- Comments should explain the human-factors reason or the invariant being preserved, not
  restate the code mechanically.
- Keep the module dependency-free: Go standard library only.
- Use `errors.Is` with the exported sentinel errors (`ErrInvalidSeed`, `ErrInvalidCode`,
  `ErrExhausted`, `ErrInvalidAlphabet`, `ErrNotStructuredSeed`,
  `ErrEmptySignatureKeyID`, `ErrCapacityOverflow`). Hint-wrapped errors
  (`ValidatePlainSeed`/`NewPlainChecked`, signature verification) preserve their
  sentinels; never compare error values directly.
- Use `int64` explicitly for slot and capacity arithmetic and keep overflow guards
  intact.
- Preserve cross-language ABI compatibility: update `bindings/c/handyid.h` and all
  wrappers together when a C symbol changes, and keep README tables in sync.
- Do not commit build outputs. `dist/` is generated by `scripts/build-dist.sh`, is
  gitignored, and is not part of the repository. GitHub Actions builds and uploads the
  platform artifacts (Linux and macOS, Intel amd64 and Apple/ARM arm64 where applicable)
  using `scripts/build-dist.sh`; do not rely on locally built binaries in docs or code.

## Commits and attribution

- Keep commit messages clear and focused on the change and why it matters.
- **No AI attribution:** do not add tool, model, or AI-generated-by attribution lines to
  commits, pull requests, code comments, or documentation. Credit human contributors
  only.
- Do not add generated-by banners, emoji signatures, or process notes to public docs.
- If your change affects users, mention it in `CHANGELOG.md` under the appropriate
  section.

## Reporting security issues

Do not open public issues for vulnerabilities. Follow [SECURITY.md](SECURITY.md) and use
GitHub private vulnerability reporting.

## Optional feature/binding testing notes

- Regular CI runs Go (vet, race tests, short fuzz), build-dist, cross-language bindings for locally available/standard toolchains (Python, Node/JS/WASI/TypeScript, C, C++, Java, C# via `dotnet` setup), and packaged artifact smoke tests.
- C# (.NET 8+) tests require the .NET 8 SDK; both CI and the release workflow install `dotnet` and run the binding tests through `scripts/test-bindings.sh`.
- `scripts/test-artifacts.sh` builds the npm package and Python wheel, extracts them into a clean temp directory outside the repository, and runs golden-vector/smoke checks; it also smoke-tests `dist/java/handyid.jar` when JDK 22+ is available.

## License

By contributing, you agree that your contributions are licensed under the MIT License
(see [LICENSE](LICENSE)).
