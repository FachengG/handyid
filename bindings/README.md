English | [简体中文](README.zh-CN.md)

# handyID cross-language bindings and artifacts

`handyid` is a human-friendly deterministic identifier system — identifiers designed
for humans, not just machines. The canonical implementation is the zero-dependency Go
package at the repository root. Everything in this directory consumes artifacts produced
from the same Go source, so every language shares one frozen format v1 behavior verified
against [`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json).

Language guides: [C](c/README.md), [C++](cpp/README.md), [Python](python/README.md),
[JavaScript/TypeScript](js/README.md), [Java](java/README.md), [C#](csharp/README.md),
[CLI](cli/README.md), [WASI](wasi/README.md). Chinese versions:
[简体中文总览](README.zh-CN.md).

**Design philosophy.** IoT provisioning, farm records, takeaway counters, and outdoor
delivery, inspection, and repair work often still depend on people writing identifiers by
hand. `handyid` exists to reduce the probability of human transcription error in those
moments: codes are short, use a look-alike-free case-sensitive alphabet, scatter
sequential slots (in the default feature set this is visually helpful but not a security
guarantee; enable Cryptographic mode for keyed FF1/AES-256 unpredictability), and map back
to slots deterministically without a database. Invalid-code errors list the allowed
alphabet as a manual-entry check so a misread glyph or wrong case is easier to spot.

All examples use the documented seed `"42"`:

<table align="center">
  <thead>
    <tr>
      <th align="center">Operation</th>
      <th align="center">Result</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 1)</code></td>
      <td align="center"><code>y4PR</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 2)</code></td>
      <td align="center"><code>Hae3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 3)</code></td>
      <td align="center"><code>hr4t</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42)</code></td>
      <td align="center"><code>JaD3</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 4311578947360000)</code></td>
      <td align="center"><code>TtaTfDy5eejP</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;)</code></td>
      <td align="center"><code>n7RehD3arPTFt54fyHjJ</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;y4PR&quot;)</code></td>
      <td align="center"><code>1</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(&quot;42&quot;, 42, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>3137</code></td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(&quot;42&quot;, &quot;0123456789ABCDEF&quot;)</code></td>
      <td align="center"><code>46213DCBA87590EF</code></td>
    </tr>
    <tr>
      <td align="center"><code>normalize(&quot; 57DF\n&quot;)</code></td>
      <td align="center"><code>57DF</code></td>
    </tr>
    <tr>
      <td align="center"><code>decode(&quot;42&quot;, &quot;579d&quot;)</code></td>
      <td align="center"><code>invalid_code</code> error listing allowed characters <code>3457DFHJPRTaefhjnrty</code></td>
    </tr>
  </tbody>
</table>

Format v1 defaults (all configurable except the algorithm): `BaseAlphabet =
"3457DFHJPRTaefhjnrty"` (20 characters: digits `3`, `4`, `5`, `7` plus visually
distinct mixed-case letters), `MinLength = 4`, `MaxLength = 12` (defaults; change the
alphabet in every binding, and change length bounds with Go `Options` or CLI
`-min-length`/`-max-length`), `FormatVersion = 1`,
`TotalSlots = 4311578947360000` (`sum(20^4..20^12)`). The default `TotalSlots` is
derived from `BaseAlphabet` and the length bounds by iterating over the length range
(no hand-maintained total or per-width constant list), and custom-alphabet capacity is
computed from the alphabet by the same loop. For valid-format examples use `57DF` (the
alphabet contains digits `3`, `4`, `5`, `7`; `9` is excluded). Invalid examples are
`57dF` or `579d`.

Custom alphabets replace only the character set; capacity becomes
`sum(base^MinLength..base^MaxLength)` and must fit in `int64` (base 37 maximum; base 38
returns `invalid_alphabet`). An empty or `NULL` alphabet selects `BaseAlphabet`. The seed
and a custom alphabet are a deployed format and must be persisted together. See the root
[README](../README.md) and [DESIGN](../DESIGN.md) for the human-transcription-error
motivation, the wrong-seed warning, and the three validation layers.

**Invalid-code errors are a human transcription check.** The default alphabet excludes
look-alike glyphs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`,
`V/v`, and the `K/k` pair) and is case-sensitive. Go and the WASM/JS binding report the
reason, offending character/position, allowed alphabet, length range, and `case-sensitive`
note. C-ABI wrappers that receive only a status code include the allowed alphabet in
their `invalid_code` message (or expose it for a hint). For manual entry, this is usability
behavior, not a security control.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Field transcription errors.** IoT labels, farm equipment, takeaway tickets, clothing
  labels, and outdoor delivery/inspection slips are still written, dictated, and retyped
  by people. Long random IDs and look-alike glyphs (`0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`,
  `9/g`, and case pairs such as `K/k`) cause mistakes before software ever sees the value.
- **No database at the point of entry.** Handheld terminals, embedded devices, and
  offline delivery or farm tools often cannot look up what a code refers to.
- **Inconsistent cross-language behavior.** When each layer reimplements an ID scheme,
  encodings generated by one language fail validation in another.
- **No safe way to customize.** Teams need their own alphabet or length bounds without
  breaking existing stored IDs or recompiling per language.

### Requirements

- A short (4-character default), unambiguous, case-sensitive alphabet that is safe for
  handwriting, printing, and speech.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database and no
  runtime randomness.
- One frozen format shared by Go, Python, JavaScript/TypeScript, Java, C#, C, C++, CLI,
  and WASI, verified against the same golden vectors.
- Configurable seed, alphabet, and length bounds that are persisted with stored IDs.
- Validation errors that expose the allowed alphabet and length range for manual-entry
  checks.

### Recommended practice

- **Pick a stable seed per component** (devices, orders, plots, inspections) and persist
  it with the alphabet and length bounds; never change them for stored IDs.
- **Encode on creation, validate on entry:** print or transmit the short code, and when a
  person types or scans it, trim whitespace and call the validate/decode helpers;
  on failure, show the allowed alphabet returned by the error.
- **Choose the artifact that fits the deployment:** native C library/C++ wrapper for
  embedded or desktop apps, Python wheel for data tools, WASM for browsers/Node, Java/C#
  wrappers for enterprise services, and static CLI binaries for scripts or field devices.
- **Keep all languages on the same seed and configuration** so a code printed by the
  backend can be verified by a handheld CLI, a browser WASM page, or a Python script.

A cross-language practice flow:

```bash
# 1. Backend generates the label code for order slot 42 and prints it.
handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

# 2. A worker copies the code from the label; trim surrounding whitespace and validate.
handyid validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}

# 3. A typo is rejected with the allowed alphabet so the worker can correct it.
handyid validate -seed 42 -code JaD3x
# stdout includes the allowed characters 3457DFHJPRTaefhjnrty and length range 4..12
```

## Optional features

Optional features: checksum, readability, candidate corrections, local profiles, Structured Seeds, two-int64 capacity (128-bit limit), optional Ed25519 Structured Seed signatures, and the optional Cryptographic mode (FF1/AES-256 + Cycle Walking over the exact legal-ID rank domain, requiring a high-entropy Structured Seed). These features are disabled by default; behavior is unchanged unless explicitly enabled. With Cryptographic mode and a sufficient domain, IDs are cryptographically unpredictable and can be used as opaque token-style identifiers when the application implements authorization, expiry/revocation, and key rotation; see [Optional Features](../docs/FEATURES.md) for configuration, Structured Seed format, signature states, capacity, and security notes.

## Artifact matrix

Run `./scripts/build-dist.sh` (or `make dist`) to generate `dist/`. `dist/` is
gitignored and locally built artifacts are **not** committed; GitHub Actions builds and
uploads platform artifacts. The current CI and release workflows run:

- **CI `lint` job** on `ubuntu-24.04`: golangci-lint;
- **CI `test` job** on `ubuntu-24.04`: Go vet and race tests, distribution build (CLI
  binaries for all targets, JS/WASM and WASI modules, host C shared library, Java jar when
  JDK 22+ is available), cross-built Linux arm64 C shared library via
  `gcc-aarch64-linux-gnu`, cross-language binding tests, and a short fuzz pass;
- **CI `go-compat` job** on `ubuntu-22.04`: `go vet` and `go test` on Go 1.18 through
  1.27.x and the latest stable release;
- **Release `verify` job** on `ubuntu-24.04`: golangci-lint, Go vet/race tests, short fuzz
  pass, distribution build and Linux arm64 C shared library, cross-language binding tests,
  npm package, and Linux Python wheels;
- **Release `macos` job** on `macos-latest`: C shared library (including an Intel
  `darwin-amd64` slice when `clang -arch x86_64` is available), CLI binaries, WASM, and
  macOS Python wheels;
- **Release `windows-shared` job**: Windows C shared library (`handyid.dll`) built with
  MSYS2 MinGW-w64 and the Windows Python wheel.

Native CLI binaries are cross-compiled for darwin, linux, and windows on both amd64
(Intel) and arm64 (Apple Silicon and ARM servers). The release `package` job assembles
the per-language zips; the release job creates the GitHub Release and publishes the Go
module.

<table align="center">
  <thead>
    <tr>
      <th align="center">Artifact</th>
      <th align="center">Path / source</th>
      <th align="center">Languages / runtimes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go library source</td>
      <td align="center">module root</td>
      <td align="center">Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI)</td>
    </tr>
    <tr>
      <td align="center">C ABI shared library</td>
      <td align="center">CI artifact <code>dist/c/&lt;os&gt;-&lt;arch&gt;/libhandyid.{dylib,so}</code> / <code>handyid.dll</code>; header <code>bindings/c/handyid.h</code> (published as <code>dist/c/handyid.h</code>)</td>
      <td align="center">C, C++, Rust, Ruby FFI, LuaJIT, Python <code>ctypes</code>, other FFI consumers</td>
    </tr>
    <tr>
      <td align="center">C++ header-only wrapper</td>
      <td align="center"><code>bindings/cpp/handyid.hpp</code></td>
      <td align="center">C++17</td>
    </tr>
    <tr>
      <td align="center">Python binding / wheel</td>
      <td align="center"><code>bindings/python/handyid.py</code> + <code>bindings/python/test_handyid.py</code>; release wheels bundle the native library via <code>scripts/build-python-wheel.sh</code></td>
      <td align="center">Python 3.8+ (standard library <code>ctypes</code> only)</td>
    </tr>
    <tr>
      <td align="center">JavaScript/TypeScript WASM bridge</td>
      <td align="center"><code>dist/wasm/handyid-js.wasm</code> + <code>dist/wasm/wasm_exec.js</code> + <code>bindings/js/handyid.mjs</code> + <code>bindings/js/handyid.d.ts</code></td>
      <td align="center">Node.js 18+ ESM and browsers</td>
    </tr>
    <tr>
      <td align="center">TypeScript / npm package</td>
      <td align="center"><code>bindings/js/package.json</code> + <code>handyid.mjs</code> + <code>handyid.d.ts</code> + <code>README.md</code> + <code>README.zh-CN.md</code>; <code>scripts/package-js.sh</code> stages the release tarball with bundled <code>handyid-js.wasm</code> + <code>wasm_exec.js</code></td>
      <td align="center">Node.js 18+ and TypeScript consumers</td>
    </tr>
    <tr>
      <td align="center">WASI WebAssembly CLI</td>
      <td align="center"><code>dist/wasm/handyid-wasi.wasm</code></td>
      <td align="center">WASI preview 1 runtimes (wasmtime, wazero, WasmEdge, Node <code>node:wasi</code>)</td>
    </tr>
    <tr>
      <td align="center">Native CLI binaries</td>
      <td align="center"><code>dist/cli/handyid-darwin-{arm64,amd64}</code>, <code>handyid-linux-{amd64,arm64}</code>, <code>handyid-windows-{amd64,arm64}.exe</code></td>
      <td align="center">Any language via subprocess + JSON; supports <code>-alphabet</code>, <code>-min-length</code>, <code>-max-length</code></td>
    </tr>
    <tr>
      <td align="center">Java binding</td>
      <td align="center"><code>bindings/java/src/handyid/HandyID.java</code> + CI-built <code>dist/java/handyid.jar</code></td>
      <td align="center">JDK 22+ (<code>java.lang.foreign</code>)</td>
    </tr>
    <tr>
      <td align="center">C# binding</td>
      <td align="center"><code>bindings/csharp/src/HandyID.cs</code> (+ <code>HandyId.csproj</code>)</td>
      <td align="center">.NET 6+ (P/Invoke; tests via .NET 8 SDK)</td>
    </tr>
  </tbody>
</table>

Each build writes `dist/SHA256SUMS` and `dist/BUILD-INFO.txt`.

## Version support policy

Each `handyid` release supports the major language/runtime versions listed in the
artifact matrix: Go 1.18–1.27+ (every minor tested), Python 3.8+, Node.js 18+, .NET 6+,
C++17, and JDK 22+ for the Java binding. Older runtime versions are not tested or
guaranteed; if you need them, build from source or adapt the binding yourself. Binary
compatibility across older operating systems is also not guaranteed; each platform zip is
built on the corresponding current GitHub Actions runner.

## Building from source

> Local builds are for development and testing only. `dist/` is gitignored and is not
> shipped; consumers should take artifacts from GitHub Actions (or build from source in
> their own environment).

Requirements:

- Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI) to build and test the library; Go 1.21+ is required for the full `scripts/build-dist.sh` (WASI `wasip1/wasm`). Using the latest stable Go is recommended;
- a C compiler for the host platform (`clang` on macOS, `gcc` on Linux, MinGW-w64 GCC on
  Windows) for the C shared library;
- optional tools: `clang` (macOS x86_64/Intel slice from Apple Silicon), `javac`/`jar`
  (JDK 22+ for `dist/java/handyid.jar`), Node.js, Python 3, a C++17 compiler, and the
  .NET 8 SDK for binding tests.

```bash
./scripts/build-dist.sh
# or:
make dist
```

Environment overrides:

<table align="center">
  <thead>
    <tr>
      <th align="center">Variable</th>
      <th align="center">Default</th>
      <th align="center">Meaning</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>GO</code></td>
      <td align="center"><code>go</code></td>
      <td align="center">Go toolchain command</td>
    </tr>
    <tr>
      <td align="center"><code>VERSION</code></td>
      <td align="center"><code>git describe --tags --always --dirty</code> or <code>dev</code></td>
      <td align="center">CLI/JAR build version string</td>
    </tr>
    <tr>
      <td align="center"><code>CLI_TARGETS</code></td>
      <td align="center"><code>darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64</code></td>
      <td align="center">Space-separated <code>GOOS/GOARCH</code> targets</td>
    </tr>
  </tbody>
</table>

The script:

1. Cross-compiles static CLI binaries (`CGO_ENABLED=0`) for all `CLI_TARGETS`;
2. builds `dist/wasm/handyid-js.wasm` (`GOOS=js GOARCH=wasm`) and copies Go's
   `wasm_exec.js` from `$GOROOT/lib/wasm/`;
3. builds `dist/wasm/handyid-wasi.wasm` (`GOOS=wasip1 GOARCH=wasm`);
4. builds the host C shared library (`CGO_ENABLED=1 -buildmode=c-shared`), sets an
   `@rpath` install name on macOS, and copies `bindings/c/handyid.h` to `dist/c/handyid.h`;
5. on Apple Silicon, attempts an additional `darwin-amd64` (Intel) dylib;
6. builds `dist/java/handyid.jar` when `javac`/`jar` support `--release 22` (skips
   otherwise);
7. writes `dist/BUILD-INFO.txt` and `dist/SHA256SUMS`.

For a Linux `.so` on a non-Linux host, use a Linux container/VM or CI:

```bash
docker run --rm -v "$PWD":/src -w /src golang:latest \
  sh -c 'CGO_ENABLED=1 go build -buildmode=c-shared -o dist/c/linux-amd64/libhandyid.so ./cmd/cshared'
```

On Windows, run the script from an MSYS2 MinGW64 shell so `gcc` is on `PATH`; the script
emits `dist/c/windows-<arch>/handyid.dll` and `dist/c/handyid.h`.

## C ABI

Include `dist/c/handyid.h` (the canonical maintained header is
[`bindings/c/handyid.h`](c/handyid.h)). All input strings are NUL-terminated UTF-8/ASCII;
seeds must not contain embedded NUL bytes. Callers provide all output buffers; the library
never allocates memory for the caller and retains no Go pointers across calls. Every
function is stateless and safe to call concurrently.

Custom alphabet arguments are optional: `NULL` or `""` selects the default alphabet. A
custom alphabet must have at least two unique printable ASCII characters (`0x21..0x7E`,
no spaces) and a capacity that fits in `int64`; invalid alphabets return
`HANDYID_ERR_INVALID_ALPHABET` (`-6`). The configured alphabet is the raw set; the library
shuffles it per seed.

The header deliberately **does not define a `HANDYID_TOTAL_SLOTS` macro**. The default
total is computed from the alphabet and length bounds, and a literal macro could drift
from the implementation. Query `handyid_total_slots()` for the default alphabet or
`handyid_total_slots_for_alphabet()` for a custom alphabet. The same principle applies in
Go (`TotalSlots` derived from `BaseAlphabet` and length bounds, plus
`CapacityForAlphabet`), Python (`TOTAL_SLOTS` read from the native core at import), C++ (`kTotalSlots` derived at compile time, plus `totalSlots`),
and C# (`TotalSlots` computed, plus `TotalSlotsForAlphabet`).

### Status codes

<table align="center">
  <thead>
    <tr>
      <th align="center">Macro</th>
      <th align="center">Value</th>
      <th align="center">Meaning</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>HANDYID_OK</code></td>
      <td align="center"><code>0</code></td>
      <td align="center">success</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_SEED</code></td>
      <td align="center"><code>-1</code></td>
      <td align="center">seed is <code>NULL</code>, empty, or whitespace-only</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_EXHAUSTED</code></td>
      <td align="center"><code>-2</code></td>
      <td align="center">slot is outside <code>[1, total]</code> for the configured alphabet</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_CODE</code></td>
      <td align="center"><code>-3</code></td>
      <td align="center">code/input has invalid length or characters; return the configured alphabet to the user as a hint</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_BUFFER_TOO_SMALL</code></td>
      <td align="center"><code>-4</code></td>
      <td align="center">output buffer is <code>NULL</code> or too short (<code>length + 1</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INTERNAL</code></td>
      <td align="center"><code>-5</code></td>
      <td align="center">unexpected internal error</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_ALPHABET</code></td>
      <td align="center"><code>-6</code></td>
      <td align="center">custom alphabet is invalid</td>
    </tr>
    <tr>
      <td align="center"><code>HANDYID_ERR_INVALID_LENGTH</code></td>
      <td align="center"><code>-7</code></td>
      <td align="center">custom length bounds are invalid or overflow int64 capacity/round arithmetic</td>
    </tr>
  </tbody>
</table>

**Error hint note:** the C ABI reports `HANDYID_ERR_INVALID_CODE` as a status only; it
does not carry the detailed reason or character position. The header documents that
callers should surface the configured alphabet to the user as a hint. Use
`handyid_base_alphabet` (default, `3457DFHJPRTaefhjnrty`) or
`handyid_shuffled_alphabet` (custom) — or the caller's own configured alphabet — to show
the allowed characters. The Python, Java, C#, and C++ wrappers include the configured alphabet and
length range in their `invalid_code` messages; the Go API and the WebAssembly binding
include the full reason and offending character/position as well.

### Functions

<table align="center">
  <thead>
    <tr>
      <th align="center">Function</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>int handyid_encode(const char* seed, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Write the 4–12 character code plus NUL to <code>out</code> using the default alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_alphabet(const char* seed, const char* alphabet, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Same with an optional custom alphabet (<code>NULL</code>/<code>&quot;&quot;</code> = default).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_encode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, long long slot, char* out, size_t out_len)</code></td>
      <td align="center">Same with optional custom alphabet and custom length bounds (<code>0</code> selects defaults 4/12).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode(const char* seed, const char* code, long long* slot_out)</code></td>
      <td align="center">Exact reverse lookup to the 1-based slot (no trimming). <code>slot_out</code> may be <code>NULL</code> to validate only.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_alphabet(const char* seed, const char* alphabet, const char* code, long long* slot_out)</code></td>
      <td align="center">Same with an optional custom alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_decode_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* code, long long* slot_out)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate(const char* seed, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Validate and reverse. When <code>trim</code> is non-zero, surrounding whitespace is removed first (case preserved). <code>normalized_out</code> receives the candidate code (when non-NULL and large enough), even if validation fails. <code>slot_out</code> is written only on success.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_alphabet(const char* seed, const char* alphabet, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Same with an optional custom alphabet.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_with_options(const char* seed, const char* alphabet, int min_length, int max_length, const char* input, int trim, long long* slot_out, char* normalized_out, size_t normalized_len)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_normalize(const char* input, char* out, size_t out_len)</code></td>
      <td align="center">Trim surrounding whitespace into <code>out</code>. Does not validate.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_valid_code(const char* code)</code></td>
      <td align="center">Format-level check against the default alphabet: returns <code>1</code> valid, <code>0</code> invalid.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_validate_seed(const char* seed)</code></td>
      <td align="center">Returns <code>1</code> if seed has a non-whitespace character, else <code>0</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_alphabet(const char* seed, char* out, size_t out_len)</code></td>
      <td align="center">Write the seed-shuffled default alphabet (<code>n7RehD3arPTFt54fyHjJ</code> for seed <code>42</code>).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet(const char* seed, const char* alphabet, char* out, size_t out_len)</code></td>
      <td align="center">Write the seed-shuffled alphabet for the default or a custom configured alphabet (<code>n7RehD3arPTFt54fyHjJ</code> for seed <code>42</code>, <code>46213DCBA87590EF</code> for seed <code>42</code> + <code>0123456789ABCDEF</code>).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_shuffled_alphabet_with_options(const char* seed, const char* alphabet, int min_length, int max_length, char* out, size_t out_len)</code></td>
      <td align="center">Same with optional custom alphabet and length bounds (validates both).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_base_alphabet(char* out, size_t out_len)</code></td>
      <td align="center">Write the shared default alphabet <code>3457DFHJPRTaefhjnrty</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>long long handyid_total_slots(void)</code></td>
      <td align="center">Returns <code>4311578947360000</code> (capacity for the default alphabet, computed from it and the length bounds).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_alphabet(const char* alphabet, long long* total_out)</code></td>
      <td align="center">Compute the slot capacity for an optional custom alphabet (<code>NULL</code>/<code>&quot;&quot;</code> = default); returns <code>HANDYID_OK</code> or <code>HANDYID_ERR_INVALID_ALPHABET</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_total_slots_for_options(const char* alphabet, int min_length, int max_length, long long* total_out)</code></td>
      <td align="center">Compute slot capacity for optional custom alphabet and length bounds (<code>0</code> selects defaults).</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_format_version(void)</code></td>
      <td align="center">Returns <code>1</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>int handyid_min_length(void)</code> / <code>int handyid_max_length(void)</code></td>
      <td align="center">Returns <code>4</code> / <code>12</code>.</td>
    </tr>
  </tbody>
</table>

Recommended output buffer sizes: at least `max_length + 1` bytes for codes (13 bytes for
default 4..12 bounds, 33 bytes at the maximum allowed length 32; 64 bytes recommended),
and at least `len(alphabet) + 1` bytes for alphabets (21 for the default alphabet; up to
95 bytes for a 94-character custom alphabet — 128 bytes recommended). `handyid_normalize`
may output as many bytes as the input plus NUL.

### C example

```c
#include <stdio.h>
#include "handyid.h"

int main(void) {
    char code[32];
    char alphabet[64];
    char normalized[32];
    long long slot = 0;
    long long total = 0;

    handyid_encode("42", 1, code, sizeof(code));
    handyid_decode("42", code, &slot);
    handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    handyid_shuffled_alphabet("42", NULL, alphabet, sizeof(alphabet));
    handyid_total_slots_for_alphabet(NULL, &total);
    printf("%s -> %lld (%s), alphabet=%s, total=%lld\n",
           code, slot, normalized, alphabet, total);
    /* y4PR -> 1 (y4PR), alphabet=n7RehD3arPTFt54fyHjJ, total=4311578947360000 */
    return 0;
}
```

Custom alphabet via C:

```c
char code[32];
long long hexTotal = 0;
handyid_encode_with_alphabet("42", "0123456789ABCDEF", 42, code, sizeof(code));
/* code == "3137" */
handyid_total_slots_for_alphabet("0123456789ABCDEF", &hexTotal);
/* hexTotal == 300239975153664 */
```

Build/run [`bindings/c/example.c`](c/example.c) against a C shared library (for example
a CI artifact or a local `dist/` build; adjust the platform directory):

```bash
cc bindings/c/example.c -Ibindings/c -Ldist/c/darwin-arm64 -lhandyid \
   -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-example
/tmp/handyid-example
```

Other languages can bind the same functions directly with the platform FFI (for example
`libloading`/`bindgen` for Rust, `dlopen` for Ruby, or `ctypes` for Python). For example
in Rust: `extern "C" { fn handyid_encode_with_alphabet(seed: *const c_char, alphabet: *const c_char, slot: i64, out: *mut c_char, out_len: usize) -> c_int; }`.

## Python binding

[`bindings/python/handyid.py`](python/handyid.py) is a standard-library-only `ctypes`
wrapper. It locates the library via `HANDYID_LIBRARY` or
`dist/c/<os>-<arch>/libhandyid.{dylib,so}` (falling back to other prebuilt directories
under `dist/c/`).

```python
from handyid import HandyID, InvalidCodeError, InvalidAlphabetError, encode, decode

code = encode("42", 1)                    # "y4PR"
slot = decode("42", code)                 # 1

validator = HandyID("42")
result = validator.validate("  y4PR\n", trim=True)
print(result.code, result.slot)           # y4PR 1
print(validator.valid("Hae3"))            # True
print(validator.alphabet())               # n7RehD3arPTFt54fyHjJ
print(validator.configured_alphabet)      # 3457DFHJPRTaefhjnrty

try:
    validator.decode("579d")
except InvalidCodeError as error:
    print(error)  # invalid identifier code: allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)

# Custom alphabet (capacity is computed from the alphabet).
hex_validator = HandyID("42", alphabet="0123456789ABCDEF")
hex_code = hex_validator.encode(42)       # "3137"
print(hex_validator.alphabet())           # 46213DCBA87590EF
print(hex_validator.decode(hex_code))     # 42
print(encode("42", 42, alphabet="0123456789ABCDEF"))  # "3137"
print(hex_validator.configured_alphabet)  # 0123456789ABCDEF

try:
    HandyID("42", alphabet="aab")
except InvalidAlphabetError:
    pass
```

`HandyID(seed, alphabet=None)` is immutable and thread-safe. `encode`, `decode`,
`validate`, and `valid` are one-shot helpers accepting `alphabet=`; the module-level
`valid(seed, value, trim=False, alphabet=None)` is also available. `validate` returns a
`ValidationResult(code, slot)` named tuple and raises `InvalidCodeError` whose message
lists the configured alphabet, the configured length range, and the case-sensitive rule. `InvalidCodeError`
is raised for wrong length or characters; `InvalidAlphabetError` for bad custom
alphabets; `InvalidSeedError`, `ExhaustedError`, and `LibraryError` cover the other
failures. Module constants `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`, `TOTAL_SLOTS`,
and `BASE_ALPHABET` reflect the loaded library (`TOTAL_SLOTS` is the default-alphabet
capacity `4311578947360000`).

Exports: `HandyID`, `ValidationResult`, `encode`, `decode`, `validate`, `valid`,
`normalize`, `validate_seed`, `total_slots`, constants `FORMAT_VERSION`, `MIN_LENGTH`,
`MAX_LENGTH`, `TOTAL_SLOTS`, `BASE_ALPHABET`, and errors `HandyIDError`, `LibraryError`,
`InvalidSeedError`, `ExhaustedError`, `InvalidCodeError`, `InvalidAlphabetError`,
`InvalidLengthError`. `HandyID(seed, alphabet=None, min_length=None, max_length=None)`
and the module helpers accept custom `alphabet`, `min_length`, and `max_length`
options; `total_slots(alphabet=None, min_length=None, max_length=None)` computes
capacity for any configuration.

Run the parity test against the golden vectors (after producing `dist/` or pointing
`HANDYID_LIBRARY` at a CI artifact):

```bash
python3 bindings/python/test_handyid.py
```

The C bridge is stateless, so each Python call re-derives the seed state in Go (about a
microsecond). `HandyID` objects are immutable and safe to share across threads.

## JavaScript / TypeScript (js/wasm)

[`bindings/js/handyid.mjs`](js/handyid.mjs) loads `dist/wasm/handyid-js.wasm` (plus
`wasm_exec.js`) and exposes an asynchronous loader returning a synchronous API. Slots
cross the boundary as decimal strings and are returned as `BigInt`, so 64-bit slots above
`Number.MAX_SAFE_INTEGER` remain exact. A passing integer `number` is accepted only up to
`Number.MAX_SAFE_INTEGER`; larger values must be `BigInt` or decimal strings.

```js
import { loadHandyID, HandyIDError } from "./bindings/js/handyid.mjs";

const handyid = await loadHandyID();
const code = handyid.encode("42", 1);                     // "y4PR"
const slot = handyid.decode("42", code);                  // 1n (BigInt)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true }
console.log(handyid.alphabet("42"));                      // n7RehD3arPTFt54fyHjJ
console.log(handyid.valid("42", "Hae3"));                 // true
console.log(handyid.normalize(" 57DF\n"));                // "57DF"

// Custom alphabet: optional alphabet argument or option.
const hexCode = handyid.encode("42", 42, "0123456789ABCDEF"); // "3137"
console.log(handyid.decode("42", hexCode, "0123456789ABCDEF")); // 42n
console.log(handyid.valid("42", hexCode, { alphabet: "0123456789ABCDEF" })); // true
console.log(handyid.alphabet("42", "0123456789ABCDEF"));  // 46213DCBA87590EF

// Slots above Number.MAX_SAFE_INTEGER stay exact.
console.log(handyid.encode("42", 4311578947360000n));     // "TtaTfDy5eejP"

try {
  handyid.decode("42", "579d");
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.code, error.message);
  // invalid_code handyid: invalid identifier code: character '9' at position 3 is not in the alphabet;
  // allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
}
```

API:

- `loadHandyID(options?)` — loads the module; returns a frozen object cached per ES module
  instance. Node.js finds `dist/wasm/` (or bundled files) by default and supports
  `options.wasmURL`/`options.wasmExecURL` overrides; browsers must pass
  `options.wasmBytes` (an `ArrayBuffer` or view of `handyid-js.wasm`).
- `constants` — `{ formatVersion: 1, minLength: 4, maxLength: 12, totalSlots: 4311578947360000n, baseAlphabet: "3457DFHJPRTaefhjnrty" }`.
- `encode(seed, slot, alphabet?)`, `decode(seed, code, alphabet?)`,
  `alphabet(seed, alphabet?)`, `normalize(input)`.
- `validate(seed, input, { trim = false, alphabet } = {})` returns
  `{ code, slot: bigint, valid: true }`; `valid(seed, input, { trim = false, alphabet } = {})`
  returns a boolean (`false` for `invalid_code`).
- Errors throw `HandyIDError` with `code` equal to `invalid_seed`, `invalid_alphabet`,
  `exhausted`, `invalid_code`, `invalid_slot`, `internal`, or `runtime_error`;
  `error.message` contains the Go error text, including the detailed invalid-code message
  and allowed alphabet.

Runtime notes:

- **Node.js:** the wrapper dynamically imports `wasm_exec.js` and reads the wasm file
  with `node:fs/promises`; no npm dependencies.
- **Browser:** the wrapper makes no network requests. Load `handyid-js.wasm` with your
  app's asset pipeline (or your own request) and pass its bytes:
  `await loadHandyID({ wasmBytes })`. Preload `wasm_exec.js` with a `<script>` tag, let
  the wrapper import it from the package, or pass `wasmExecURL`. Only one initialized
  instance is cached per ES module instance.
- **TypeScript:** `bindings/js/handyid.d.ts` provides declarations (bundled in the npm
  package layout).
- **Least privilege:** the JS wrapper performs no network requests, the Python loader
  avoids `platform`/shell-style probing, and the C# loader avoids reflection/dynamic
  native resolution, reducing the vulnerability surface and avoiding capability alerts
  in dependency scanners. See `SECURITY.md`.

Run the parity test:

```bash
node bindings/js/test_handyid.mjs
```

See [`bindings/js/README.md`](js/README.md) for the shorter JavaScript-specific guide.

## TypeScript and npm package

[`bindings/js/package.json`](js/package.json) describes an ESM package named `handyid`
at version `1.0.0` with `handyid.d.ts` types and no npm dependencies:

```json
{
  "name": "handyid",
  "version": "1.0.0",
  "type": "module",
  "main": "./handyid.mjs",
  "types": "./handyid.d.ts",
  "exports": {
    ".": { "types": "./handyid.d.ts", "import": "./handyid.mjs", "default": "./handyid.mjs" }
  },
  "files": ["handyid.mjs", "handyid.d.ts", "README.md", "README.zh-CN.md"],
  "engines": { "node": ">=18" }
}
```

```ts
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code: string = handyid.encode("42", 1);            // "y4PR"
const slot: bigint = handyid.decode("42", code);         // 1n
const alphabet: string = handyid.alphabet("42");         // n7RehD3arPTFt54fyHjJ
const checked = handyid.validate("42", "  y4PR\n", { trim: true }); // code y4PR, slot 1n
const ok: boolean = handyid.valid("42", "Hae3");         // true
```

The repository `bindings/js/package.json` describes the source package metadata;
`scripts/package-js.sh` stages the release npm tarball with `handyid-js.wasm` and
`wasm_exec.js` bundled next to `handyid.mjs` (the wrapper resolves the bundled files
first and falls back to `../../dist/wasm/` inside this repository). In browsers, pass
the wasm bytes explicitly as `wasmBytes` (with optional `wasmExecURL`); Node.js can also
use `wasmURL`/`wasmExecURL` overrides. Type checking:

```bash
npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
node bindings/js/example.ts   # Node 22.18+ native TypeScript execution
```

[`bindings/js/example.ts`](js/example.ts) exercises seed `42`, helper functions, the last
slot (`TtaTfDy5eejP`), and invalid-code handling; `scripts/test-bindings.sh` runs both
the type check and the example when the toolchain is available.

## Java binding

[`bindings/java/src/handyid/HandyID.java`](java/src/handyid/HandyID.java) uses the
standard `java.lang.foreign` (Foreign Function & Memory) API over a C shared library.
**JDK 22+** is required; run with `--enable-native-access=ALL-UNNAMED` to avoid
native-access warnings. No third-party dependencies such as JNA are needed.

All methods are static, stateless, and thread-safe: each call uses its own confined
arena and allocates no native memory that survives the call. The native library is found
from `-Dhandyid.library=/path`, the `HANDYID_LIBRARY` environment variable,
`-Dhandyid.root`, or `dist/c/<os>-<arch>/libhandyid.{dylib,so}` (or `handyid.dll`)
relative to the working directory or the class location's parent directories. The
compiled classes are packaged as `dist/java/handyid.jar` by `scripts/build-dist.sh` (and
by CI) when `javac --release 22` is available; the jar still requires the C shared
library at runtime.

```java
import handyid.HandyID;

String code = HandyID.encode("42", 1);                       // "y4PR"
long slot = HandyID.decode("42", code);                      // 1
HandyID.ValidationResult result =
        HandyID.validate("42", "  y4PR\n", true);            // ("y4PR", 1)
System.out.println(HandyID.alphabet("42"));                  // n7RehD3arPTFt54fyHjJ
System.out.println(HandyID.valid("42", "Hae3"));             // true
System.out.println(HandyID.normalize(" 57DF\n"));            // 57DF

// Custom alphabet overloads.
String hexCode = HandyID.encode("42", 42, "0123456789ABCDEF"); // "3137"
long hexSlot = HandyID.decode("42", hexCode, "0123456789ABCDEF"); // 42
HandyID.ValidationResult hexChecked =
        HandyID.validate("42", " " + hexCode + " ", true, "0123456789ABCDEF");
boolean hexValid = HandyID.valid("42", hexCode, false, "0123456789ABCDEF"); // true
System.out.println(HandyID.alphabet("42", "0123456789ABCDEF")); // 46213DCBA87590EF

// Invalid code:
try {
    HandyID.decode("42", "579d");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_code"
}
// Invalid custom alphabet:
try {
    HandyID.encode("42", 1, "aab");
} catch (HandyID.HandyIDException error) {
    System.out.println(error.errorCode()); // "invalid_alphabet"
}
```

API summary: constants `FORMAT_VERSION`, `MIN_LENGTH`, `MAX_LENGTH`, `TOTAL_SLOTS`,
`BASE_ALPHABET`; `record ValidationResult(String code, long slot)`; exception
`HandyIDException` with `errorCode()` (`invalid_seed`, `exhausted`, `invalid_code`,
`invalid_alphabet`, `invalid_length`, `buffer_too_small`, `library_not_found`,
`internal`); methods accept optional custom alphabet and length bounds via overloads
`encode(seed, slot[, alphabet[, minLength, maxLength]])`,
`decode(seed, code[, alphabet[, minLength, maxLength]])`,
`validate(seed, input[, trim[, alphabet[, minLength, maxLength]]])`,
`valid(...)`, `alphabet(seed[, customAlphabet[, minLength, maxLength]])`,
`totalSlots(alphabet[, minLength, maxLength])`, plus `normalize(input)`,
`validateSeed(seed)`, `validCode(code)`. `trim` is `true` only when explicitly passed;
the default is exact validation. Invalid-code errors include the configured alphabet
and length range as a user-facing hint.

Run the parity test (via `scripts/test-bindings.sh`, or manually on JDK 22+ against a
C shared library):

```bash
./scripts/test-bindings.sh
# or manually:
mkdir -p /tmp/handyid-java
javac --release 22 -d /tmp/handyid-java \
  bindings/java/src/handyid/HandyID.java bindings/java/test/HandyIDTest.java
HANDYID_LIBRARY="$PWD/dist/c/darwin-arm64/libhandyid.dylib" \
  java --enable-native-access=ALL-UNNAMED -cp /tmp/handyid-java handyid.HandyIDTest
```

## C# binding

[`bindings/csharp/src/HandyID.cs`](csharp/src/HandyID.cs) provides P/Invoke bindings
over the C shared library for **.NET 6+** (`HandyId.csproj` targets `net6.0`; the test project runs on .NET 8). All
methods on the static `HandyId.Generator` class are stateless and thread-safe. P/Invoke
uses standard platform library discovery: place `libhandyid.{dylib,so}` / `handyid.dll`
next to the application or on the OS loader path (`DYLD_LIBRARY_PATH` on macOS,
`LD_LIBRARY_PATH` on Linux, `PATH` on Windows). Development builds can copy it from
`dist/c/<os>-<arch>/`.

```csharp
using HandyId;

string code = Generator.Encode("42", 1);              // "y4PR"
long slot = Generator.Decode("42", code);             // 1
ValidationResult checked = Generator.Validate("42", "  y4PR\n", trim: true); // ("y4PR", 1)
Console.WriteLine(Generator.Alphabet("42"));          // n7RehD3arPTFt54fyHjJ
Console.WriteLine(Generator.Valid("42", "Hae3"));     // True
Console.WriteLine(Generator.Normalize(" 57DF\n"));    // 57DF
Console.WriteLine(Generator.TotalSlots);              // 4311578947360000
Console.WriteLine(Generator.TotalSlotsForAlphabet("0123456789ABCDEF")); // 300239975153664
Console.WriteLine(Generator.TotalSlotsForAlphabet("01"));               // 8176

// Custom alphabet (optional trailing parameter; null or "" selects the default).
string hexCode = Generator.Encode("42", 42, "0123456789ABCDEF");       // "3137"
long hexSlot = Generator.Decode("42", hexCode, "0123456789ABCDEF");   // 42
ValidationResult hexChecked = Generator.Validate(
    "42", " " + hexCode + " ", trim: true, alphabet: "0123456789ABCDEF");
bool hexValid = Generator.Valid("42", hexCode, alphabet: "0123456789ABCDEF"); // True
Console.WriteLine(Generator.Alphabet("42", "0123456789ABCDEF"));      // 46213DCBA87590EF

try
{
    Generator.Decode("42", "579d");
}
catch (HandyIdException error)
{
    // error.ErrorCode == "invalid_code"; message includes allowed characters.
}

try
{
    Generator.Encode("42", 1, "aab");
}
catch (HandyIdException error)
{
    // error.ErrorCode == "invalid_alphabet".
}
```

API summary: constants `FormatVersion`, `MinLength`, `MaxLength`, `BaseAlphabet`;
`public static readonly long TotalSlots` computed from `BaseAlphabet` and the length
bounds; `ValidationResult(string Code, long Slot)`; `HandyIdException` with `ErrorCode`
(`invalid_seed`, `exhausted`, `invalid_code`, `invalid_alphabet`, `invalid_length`, `buffer_too_small`,
`library_not_found`, `internal`); methods
`Encode(seed, slot, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Decode(seed, code, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Validate(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Valid(seed, input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Alphabet(seed, string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`TotalSlotsForAlphabet(string? alphabet = null)`,
`TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)`,
`Normalize(input)`,
`ValidateSeed(seed)`, `ValidCode(code)`. `HandyIdException` for `invalid_code` includes
the allowed alphabet in its message, matching the human transcription-check behavior.

The C# binding is built from source (no precompiled .NET package is included in `dist/`);
the C shared library is still required at runtime. Run its parity test with the .NET 8 SDK
(the library itself targets .NET 6+):

```bash
dotnet build bindings/csharp/tests/HandyId.Tests.csproj -c Release -o /tmp/handyid-csharp
cp dist/c/darwin-arm64/libhandyid.dylib /tmp/handyid-csharp/
dotnet /tmp/handyid-csharp/HandyId.Tests.dll
```

The test verifies the golden vectors, seed `42` examples, `TotalSlotsForAlphabet`,
custom alphabet round-trips, invalid alphabets, and concurrent calls.

## C++ binding

[`bindings/cpp/handyid.hpp`](cpp/handyid.hpp) is a header-only C++17 wrapper around the C
ABI. It includes `../c/handyid.h` and links against the shared library. Every operation
accepts an optional custom alphabet (empty selects `kBaseAlphabet`) and optional
`minLength`/`maxLength` (0 selects the defaults 4/12).

```cpp
#include <iostream>
#include "handyid.hpp"

int main() {
    handyid::Generator generator("42");
    std::string code = generator.encode(1);              // "y4PR"
    std::int64_t slot = generator.decode(code);          // 1
    handyid::ValidationResult checked = generator.validate("  y4PR\n", true);
    // checked.code == "y4PR", checked.slot == 1
    std::cout << generator.alphabet() << "\n";           // n7RehD3arPTFt54fyHjJ
    std::cout << handyid::totalSlots() << "\n";          // 4311578947360000
    std::cout << handyid::totalSlots("01") << "\n";      // 8176

    // Custom alphabet constructor and free functions.
    handyid::Generator hex("42", "0123456789ABCDEF");
    std::string hexCode = hex.encode(42);                // "3137"
    std::cout << hex.decode(hexCode) << "\n";            // 42
    std::cout << hex.alphabet() << "\n";                 // 46213DCBA87590EF
    std::cout << handyid::encode("42", 42, "0123456789ABCDEF") << "\n"; // 3137
    std::cout << handyid::alphabet("42", "0123456789ABCDEF") << "\n";  // 46213DCBA87590EF

    try {
        (void)generator.decode("579d");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_code"; error.what() lists the allowed alphabet.
    }
    try {
        handyid::Generator bad("42", "aab");
    } catch (const handyid::Error& error) {
        // error.code() == "invalid_alphabet"; error.status() == HANDYID_ERR_INVALID_ALPHABET.
    }
    return 0;
}
```

API summary: constants `kFormatVersion`, `kMinLength`, `kMaxLength`, `kBaseAlphabet`, and
`kTotalSlots` derived at compile time from `kBaseAlphabet` and the length bounds; `Error`
(`status()`, `code()`, `what()`); `ValidationResult { code, slot }`;
`Generator(seed, alphabet = {}, minLength = 0, maxLength = 0)`, `seed()`, `alphabet()`,
`encode(slot)`, `decode(code)`, `validate(input, trim = false)`,
`valid(input, trim = false)`; free functions
`encode(seed, slot, alphabet = {}, minLength = 0, maxLength = 0)`,
`decode(seed, code, alphabet = {}, minLength = 0, maxLength = 0)`,
`validate(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`,
`valid(seed, input, trim = false, alphabet = {}, minLength = 0, maxLength = 0)`,
`alphabet(seed, customAlphabet = {}, minLength = 0, maxLength = 0)`,
`totalSlots(alphabet = {}, minLength = 0, maxLength = 0)`, `normalize(input)`,
`validateSeed(seed)`, `validCode(code)`. A custom alphabet is validated on `Generator`
construction and throws `Error` with code `invalid_alphabet` when invalid.
Invalid-code errors list the allowed characters.

Build and test (matching `scripts/test-bindings.sh`):

```bash
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/test_vectors.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-test
/tmp/handyid-cpp-test
c++ -std=c++17 -Wall -Wextra -Werror -Ibindings/cpp \
  bindings/cpp/example.cpp -Ldist/c/darwin-arm64 -lhandyid \
  -Wl,-rpath,"$PWD/dist/c/darwin-arm64" -o /tmp/handyid-cpp-example
/tmp/handyid-cpp-example
```

`test_vectors.cpp` loads the golden vectors and checks computed capacity and custom
alphabets; `example.cpp` demonstrates seed `42` and prints codes, slots, and the shuffled
alphabet.

## WASI WebAssembly CLI (`wasip1/wasm`)

`dist/wasm/handyid-wasi.wasm` is the same CLI as the native binaries compiled for WASI
preview 1. It takes the same arguments, including `-alphabet`, and emits the same JSON:

```bash
# With a WASI runtime such as wasmtime:
wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 1
# -> {"code":"y4PR","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm decode -seed 42 -code y4PR
# -> {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# -> {"code":"3137","ok":true}

wasmtime dist/wasm/handyid-wasi.wasm encode -seed 42 -slot 4311578947360000
# -> {"code":"TtaTfDy5eejP","ok":true}

# Node.js smoke test using node:wasi:
node bindings/js/test_wasi.mjs
```

The WASI module is about 4.8 MB (Go's standard WASI runtime); there are no external
imports beyond WASI preview 1.

## Native CLI binaries

Each binary accepts subcommands and prints one JSON object per call (`help` prints usage
text):

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
handyid help
```

Examples:

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 4311578947360000
# {"code":"TtaTfDy5eejP","ok":true}

handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit status: 1

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

Exit codes and errors:

- `0` — success (including `validate` with a valid code, and `version`/`help`).
- `1` — library/validation failure. `validate` with an `invalid_code` prints
  `{"valid":false,"error":"invalid_code","code":...,"message":...}` to stdout; other
  errors print `{"ok":false,"error":"...","message":"..."}` to stderr.
- `2` — usage error (unknown command, bad flag, extra positional argument), JSON on
  stderr.

Error values: `invalid_seed`, `exhausted`, `invalid_code`, `invalid_alphabet`,
`invalid_length`, `usage`, `error`. `decode` and `validate` emit both `slot` (JSON number) and `slot_text` (decimal
string). JavaScript callers should use `slot_text` for slots above `2^53`; JSON numbers
are convenient for Go, Python, shell, and `jq` users. `version` prints `name`,
`format_version`, `go_version`, and `build_version`.

## Verifying everything

```bash
go test -race -cover ./...
./scripts/build-dist.sh
./scripts/test-bindings.sh
```

`scripts/test-bindings.sh` runs the available tests against the host C shared library in
`dist/c/<os>-<arch>/` (produce `dist/` with `scripts/build-dist.sh`, or set up the host
artifact from CI):

- Python parity (`python3 bindings/python/test_handyid.py`);
- JavaScript/WASM parity (`node bindings/js/test_handyid.mjs`);
- WASI CLI smoke test (`node bindings/js/test_wasi.mjs`);
- TypeScript type check (`npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json`)
  and `node bindings/js/example.ts` (Node 22.18+ for direct TypeScript execution);
- C example (`bindings/c/example.c`);
- C++ vector test and example (`bindings/cpp/test_vectors.cpp`,
  `bindings/cpp/example.cpp`);
- Java test (`bindings/java/test/HandyIDTest.java`, JDK 22+);
- C# test (`bindings/csharp/tests/HandyId.Tests.csproj`, .NET 8 SDK).

Any failing test exits non-zero. Every
golden-vector parity test loads the same
[`testdata/format_v1_vectors.json`](../testdata/format_v1_vectors.json) (whose 64-bit
slots are decimal strings to avoid JavaScript precision loss), so a mismatch in any
language fails against the frozen format v1 contract.

## Notes on rebuilds and releases

- Artifacts are built from the Go source in this repository by `scripts/build-dist.sh`
  and published by GitHub Actions; the repository is the source of truth. `dist/` is
  gitignored and locally built binaries are not committed or shipped.
- `.github/workflows/ci.yml` runs Go vet/tests, a short fuzz pass, distribution builds,
  and the full cross-language binding suite (Python, JavaScript/WASI, TypeScript, C,
  C++, Java, C#) on Linux, plus a Go compatibility matrix covering every minor release from Go 1.18 through
  Go 1.27 and the latest stable release.
- `.github/workflows/release.yml` runs on `v*` tags (or manual dispatch; `dry_run: true`
  runs tests and builds without publishing). It runs the Go tests, race tests, fuzz
  pass, and cross-language binding tests, then publishes GitHub Release assets as
  **clearly named per-language/per-platform zips**:
  - `handyid-cli-<version>-<os>-<arch>.zip` (binary + English/Chinese README; darwin/linux/windows × amd64/arm64)
  - `handyid-c-<version>-<os>-<arch>.zip` (shared library + header + English/Chinese README; Linux
    amd64/arm64, macOS arm64/amd64, Windows amd64)
  - `handyid-cpp-<version>.zip` (C++ header wrapper + C header + example + English/Chinese README)
  - `handyid-csharp-<version>.zip` (C# source + tests + English/Chinese README)
  - `handyid-python-<version>-<wheel-platform>.zip` (contains the `.whl` + English/Chinese README)
  - `handyid-java-<version>.zip` (contains `handyid.jar` + English/Chinese README)
  - `handyid-js-wasm-<version>.zip` (npm-installable JS/TS/WASM package)
  - `handyid-wasi-<version>.zip` (contains WASI module + English/Chinese README)
  - `handyid-npm-<version>.zip` (contains the npm tarball)
  - plus `SHA256SUMS` and `BUILD-INFO.txt`.
  Automatic PyPI/npm publishing uses the raw `.whl` wheels and npm package/tarball
  (required native package formats), not the release zips; npm publishing runs when
  `NPM_TOKEN` is configured, and PyPI publishing uses `PYPI_API_TOKEN` when present or
  falls back to PyPI Trusted Publisher (OIDC).
- Local builds are permitted for development/testing but must clean up `dist/` and other
  generated artifacts before committing.
- For new platforms, add the target to `CLI_TARGETS` (pure Go) or build the C shared
  library on that platform with `CGO_ENABLED=1 go build -buildmode=c-shared -o ... ./cmd/cshared`.
- The Java jar is built only when `javac --release 22` is available; C# is built from
  source by the consumer's .NET SDK. Both still require the matching C shared library at
  runtime.

