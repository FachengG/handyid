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
- **Never regenerate v1 vectors without a new `FormatVersion`.** Do not edit existing v1
  slot/code pairs, alphabets, constants, or seeds to make a test pass. Fix the
  implementation instead.
- Add new vectors only when extending coverage, and keep seeds neutral
  (`handyid-example-a/b/c`, `handyid-format-v1-vector-seed`) or clearly synthetic.
- If a new format version is introduced, add new vectors under a versioned name; do not
  remove or rewrite the v1 file.
- Update all binding tests when adding vectors so Go, Python, JavaScript, Java, C#, and
  C++ verify the same contract.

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
  hand-maintained literal.
- Keep `DecodeSlot` and capacity validation overflow-safe for all admitted bases; test
  base 37 acceptance and base 38 rejection.
- Document the known tradeoffs honestly in `DESIGN.md` when behavior is intentionally
  limited (wrong seed not detected, checksum optional and not authentication, modulo
  bias, security properties that depend on `cryptographic=true`, cryptographic mode
  performance/domain limits and review status).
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

- All examples use seed `"42"` with the current outputs: alphabet
  `n7RehD3arPTFt54fyHjJ`, slot 1 `y4PR`, slot 2 `Hae3`, slot 3 `hr4t`, slot 42 `JaD3`,
  last slot `TtaTfDy5eejP`.
- Do not include production or project-specific seeds, private names, or stale
  format facts (for example an older alphabet or hand-written capacity totals).
- Keep the human-transcription-error motivation prominent: identifiers are designed for
  people to read, write, copy, dictate, and re-enter. Without `cryptographic=true`,
  "random-looking" is an incidental side effect and not a security claim; with
  `cryptographic=true`, keyed unpredictability is a real feature within the documented
  domain/query bounds and is not a substitute for authorization or credential storage.
- Document the three validation layers (format validity, seed-bound decoding, domain
  validity) and the wrong-seed warning wherever callers might mix seeds.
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
  `ErrExhausted`, `ErrInvalidAlphabet`).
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
