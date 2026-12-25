<h1 align="center">handyid</h1>

<p align="center">
  <strong>Short, unambiguous, human-friendly IDs that people can read, write, copy,<br/>
  dictate, and re-enter with fewer mistakes.</strong>
</p>

<p align="center">
  <a href="https://github.com/FachengG/handyid/actions/workflows/ci.yml"><img src="https://github.com/FachengG/handyid/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/FachengG/handyid/actions/workflows/release.yml"><img src="https://github.com/FachengG/handyid/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/FachengG/handyid"><img src="https://pkg.go.dev/badge/github.com/FachengG/handyid.svg" alt="Go Reference"></a>
  <a href="https://golangci-lint.run/"><img src="https://img.shields.io/badge/linted%20with-golangci--lint-2ba6cb" alt="Linted with golangci-lint"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"></a>
  <img src="https://img.shields.io/badge/Go-1.18%20to%201.27%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.18 to 1.27+">
</p>

> Many identifiers are designed for machines, but still pass through people: **IoT devices
> labeled in the field** are a major use case, along with farm plots and equipment,
> takeaway and food-delivery order tickets, clothing labels, and outdoor delivery,
> maintenance, and inspection logs copied by hand. Someone
> eventually reads, writes, dictates, or re-enters the ID. **handyid minimizes human
> transcription error in those moments.**

`handyid` is a deterministic, reversible identifier system — **identifiers designed for
humans, not just machines**. A code starts at four characters (by default), uses a
look-alike-free alphabet chosen for clear handwriting and speech, and maps back to its
original slot without a database. Both the alphabet and the length bounds are defaults
that you can customize.

<table align="center">
  <thead>
    <tr>
      <th align="center">Sequential counters</th>
      <th align="center">Random mixed-case <em>could</em> be</th>
      <th align="center">handyid (seed 42)</th>
    </tr>
  </thead>
  <tbody>
    <tr><td align="center">1001</td><td align="center"><code>9gg9</code></td><td align="center"><code>y4PR</code></td></tr>
    <tr><td align="center">1002</td><td align="center"><code>1l9g</code></td><td align="center"><code>Hae3</code></td></tr>
    <tr><td align="center">1003</td><td align="center"><code>0O6b</code></td><td align="center"><code>hr4t</code></td></tr>
    <tr><td align="center">1004</td><td align="center"><code>KkCc</code></td><td align="center"><code>h7jy</code></td></tr>
  </tbody>
</table>

Random strings may contain look-alike glyphs and case pairs (`9gg9`, `1l9g`, `0O6b`,
`KkCc`); the default handyid alphabet is chosen so those **never appear**.

## Why handyid

- **Short** — 4 characters by default, growing only when a length segment fills.
- **Unambiguous** — the default 20-character alphabet excludes look-alike glyphs and
  confusing case pairs.
- **Random-looking, only as a side effect** — avoids the visual fatigue of sequential
  counters; it is not security or obfuscation.
- **Deterministic & reversible** — same seed + slot always gives the same code; decoding
  recovers the slot without a database.
- **Collision-free** — a mathematical bijection within each width segment; no retries.

The primary goal is reducing **Human Transcription Error Rate**. If someone types or
writes a code by hand, invalid input is rejected with the full allowed alphabet so they
can spot a misread character; entity lookup provides the second check.

## Install and quick start

```bash
go get github.com/FachengG/handyid
```

```go
package main

import (
	"fmt"

	"github.com/FachengG/handyid"
)

func main() {
	g := handyid.New("42")
	code, _ := g.EncodeSlot(1)      // "y4PR"
	slot, _ := g.DecodeSlot("y4PR") // 1
	fmt.Println(code, slot)

	v, _ := handyid.NewValidator("42")
	fmt.Println(v.ValidateInput("  y4PR\n")) // y4PR 1 <nil>
}
```

Other languages use the precompiled libraries, WebAssembly, or CLIs — see
[bindings/README.md](bindings/README.md).

## Customize defaults

Only the algorithm and the required caller-supplied seed are fixed. The alphabet and
length bounds are defaults:

<table align="center">
  <thead>
    <tr>
      <th align="center">Part</th>
      <th align="center">Default</th>
      <th align="center">Change it with</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Seed</td>
      <td align="center">none (required)</td>
      <td align="center">caller chooses per component; keep stable once persisted</td>
    </tr>
    <tr>
      <td align="center">Alphabet</td>
      <td align="center"><code>3457DFHJPRTaefhjnrty</code> (20 chars)</td>
      <td align="center">custom alphabet in <strong>every</strong> binding and CLI <code>-alphabet</code></td>
    </tr>
    <tr>
      <td align="center">Length bounds</td>
      <td align="center"><code>4..12</code></td>
      <td align="center">Go <code>Options{MinLength, MaxLength}</code>, CLI <code>-min-length</code>/<code>-max-length</code>, and binding options/parameters (1..32, int64-safe)</td>
    </tr>
  </tbody>
</table>

Capacity is always computed from the configured alphabet and length bounds. The seed,
alphabet, and length bounds together are the deployed format; persist them with stored
IDs. See [docs/GO-API.md](docs/GO-API.md#customization-alphabet-and-length-bounds) for
examples and rules.

## Language support

<table align="center">
  <thead>
    <tr>
      <th align="center">Language / runtime</th>
      <th align="center">Requirements</th>
      <th align="center">Distribution</th>
      <th align="center">Guide</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go</td>
      <td align="center">Go 1.18 through 1.27+ (every minor tested in CI)</td>
      <td align="center">Go module source</td>
      <td align="center"><a href="docs/GO-API.md">docs/GO-API.md</a></td>
    </tr>
    <tr>
      <td align="center">C / C++</td>
      <td align="center">C compiler; C++17 wrapper</td>
      <td align="center">C shared library + header; per-platform zips</td>
      <td align="center"><a href="bindings/README.md#c-abi">bindings/README.md</a></td>
    </tr>
    <tr>
      <td align="center">Python</td>
      <td align="center">Python 3.8+</td>
      <td align="center">stdlib <code>ctypes</code> binding; platform wheels</td>
      <td align="center"><a href="bindings/README.md">bindings/README.md</a></td>
    </tr>
    <tr>
      <td align="center">JavaScript / TypeScript</td>
      <td align="center">Node 18+ or browser</td>
      <td align="center">WASM + ESM wrapper + TypeScript types; npm package</td>
      <td align="center"><a href="bindings/js/README.md">bindings/js/README.md</a></td>
    </tr>
    <tr>
      <td align="center">Java</td>
      <td align="center">JDK 22+ (<code>java.lang.foreign</code>)</td>
      <td align="center"><code>handyid.jar</code> + C shared library</td>
      <td align="center"><a href="bindings/README.md">bindings/README.md</a></td>
    </tr>
    <tr>
      <td align="center">C#</td>
      <td align="center">.NET 6+</td>
      <td align="center">P/Invoke source + C shared library</td>
      <td align="center"><a href="bindings/README.md">bindings/README.md</a></td>
    </tr>
    <tr>
      <td align="center">CLI / WASI</td>
      <td align="center">native OS or WASI preview 1</td>
      <td align="center">per-platform binaries; WASI module</td>
      <td align="center"><a href="bindings/README.md">bindings/README.md</a></td>
    </tr>
  </tbody>
</table>

### Version support policy

Each handyid release supports the major language/runtime versions from the **four years
before that release date through the release date**. For this release (2026-12-25) that
means major versions available from late 2022 onward:

- **Go 1.18 through 1.27+** (every minor release tested in CI)
- **Python 3.8+** (wheels for current 3.x releases)
- **Node.js 18+**
- **.NET 6+**
- **C++17**
- **Java JDK 22+** (the binding uses the standard `java.lang.foreign` FFM API; older
  JDKs are not covered by the prebuilt binding)

Versions older than this four-year window are not tested or guaranteed. If you need an
older runtime version, build from source or adapt the binding yourself — the format and
golden vectors are documented in [DESIGN.md](DESIGN.md) and
[testdata/format_v1_vectors.json](testdata/format_v1_vectors.json).

## Releases

GitHub Actions runs the full test suite (Go, race, fuzz, and all language bindings)
before publishing a release. GitHub Release assets are grouped as clearly named zips —
one per language/platform, for example:

- `handyid-cli-<version>-<os>-<arch>.zip`
- `handyid-c-<version>-<os>-<arch>.zip`
- `handyid-cpp-<version>.zip`
- `handyid-csharp-<version>.zip`
- `handyid-python-<version>-<platform>.zip` (contains the wheel)
- `handyid-java-<version>.zip`
- `handyid-js-wasm-<version>.zip`
- `handyid-wasi-<version>.zip`
- `handyid-npm-<version>.zip` (contains the npm tarball)

**Go library release is automatic too:** the `vX.Y.Z` git tag created by the release
workflow is the Go module version (`go get github.com/FachengG/handyid@vX.Y.Z`), and the
workflow warms `proxy.golang.org` so pkg.go.dev indexes it — no secret is required for
Go.

Automatic **PyPI/npm publishing uses the raw package formats** — Python wheels (`.whl`)
for PyPI and the npm package/tarball for npm — because PyPI and npm require their native
formats; the zips are only for GitHub Release downloads. PyPI publishing uses
`PYPI_API_TOKEN` when present, or falls back to PyPI Trusted Publisher (OIDC) with
workflow filename `release.yml`; npm publishing uses `NPM_TOKEN` (and the workflow always
publishes to the official `https://registry.npmjs.org` registry, independent of any local
npm mirror).

## Documentation

<table align="center">
  <thead>
    <tr>
      <th align="center">Read this</th>
      <th align="center">For</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><a href="docs/GO-API.md">docs/GO-API.md</a></td>
      <td align="center">Go API reference, customization details, validation layers, wrong-seed warning, limitations, security notes</td>
    </tr>
    <tr>
      <td align="center"><a href="DESIGN.md">DESIGN.md</a></td>
      <td align="center">Format v1 algorithm, Feistel construction, proofs, overflow audit, human-factors design</td>
    </tr>
    <tr>
      <td align="center"><a href="bindings/README.md">bindings/README.md</a></td>
      <td align="center">C ABI, Python, JavaScript/TypeScript, Java, C#, C++, CLI, WASI APIs and examples</td>
    </tr>
    <tr>
      <td align="center"><a href="bindings/js/README.md">bindings/js/README.md</a></td>
      <td align="center">JavaScript/TypeScript WASM package details</td>
    </tr>
    <tr>
      <td align="center"><a href="SECURITY.md">SECURITY.md</a></td>
      <td align="center">Security model, reporting, and scope</td>
    </tr>
    <tr>
      <td align="center"><a href="CONTRIBUTING.md">CONTRIBUTING.md</a></td>
      <td align="center">Development, testing, and contribution rules</td>
    </tr>
    <tr>
      <td align="center"><a href="CHANGELOG.md">CHANGELOG.md</a></td>
      <td align="center">Release history</td>
    </tr>
    <tr>
      <td align="center"><a href="testdata/format_v1_vectors.json">testdata/format_v1_vectors.json</a></td>
      <td align="center">Cross-language frozen golden vectors</td>
    </tr>
  </tbody>
</table>

## License

MIT License. See [LICENSE](LICENSE). Copyright (c) 2026 Facheng Guo.
