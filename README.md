English | [简体中文](README.zh-CN.md)

<h1 align="center">handyID</h1>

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

## Why we need handyID

> Many identifiers are designed for machines, but still pass through people: **IoT devices
> labeled in the field** are a major use case, along with farm plots and equipment,
> takeaway and food-delivery order tickets, clothing labels, and outdoor delivery,
> maintenance, and inspection logs copied by hand. Someone
> eventually reads, writes, dictates, or re-enters the ID. **handyID minimizes human
> transcription error in those moments.**

`handyID` is a deterministic, reversible identifier system — **identifiers designed for
humans, not just machines**. A code starts at four characters (by default), uses a
look-alike-free alphabet chosen for clear handwriting and speech, and maps back to its
original slot without a database. Both the alphabet and the length bounds are defaults
that you can customize.

<table align="center">
  <thead>
    <tr>
      <th align="center">Sequential counters</th>
      <th align="center">Random mixed-case <em>could</em> be</th>
      <th align="center">handyID (seed 42)</th>
    </tr>
  </thead>
  <tbody>
    <tr><td align="center">1001</td><td align="center"><code>9gg9</code></td><td align="center"><code>HnJT</code></td></tr>
    <tr><td align="center">1002</td><td align="center"><code>1l9g</code></td><td align="center"><code>j5T4</code></td></tr>
    <tr><td align="center">1003</td><td align="center"><code>0O6b</code></td><td align="center"><code>aRar</code></td></tr>
    <tr><td align="center">1004</td><td align="center"><code>KkCc</code></td><td align="center"><code>4eey</code></td></tr>
  </tbody>
</table>

Random strings may contain look-alike glyphs and case pairs (`9gg9`, `1l9g`, `0O6b`,
`KkCc`); the default handyID alphabet is chosen so those **never appear**.

## Installation

Each binding implements the same identifier behavior; select the runtime required by the application.

- **Go**: `go get github.com/FachengG/handyid@v1.0.6` (or `@latest`), then import `github.com/FachengG/handyid`.
- **Python** (3.8+): `pip install handyid`; platform wheels include the native shared library.
- **JavaScript / TypeScript** (Node 18+): `npm install handyid`; includes the WebAssembly core and TypeScript declarations.
- **Java** (JDK 22+): download `handyid-java-1.0.6.zip` from [Releases](https://github.com/FachengG/handyid/releases) or build `dist/java/handyid.jar`; provide the platform C shared library.
- **C#** (.NET 8+): use `handyid-csharp-1.0.6.zip` or `bindings/csharp/src/HandyID.cs`; provide the platform C shared library.
- **C / C++**: download `handyid-c-1.0.6-<platform>.zip` or `handyid-cpp-1.0.6.zip` from [Releases](https://github.com/FachengG/handyid/releases).
- **CLI**: download `handyid-cli-1.0.6-<platform>.zip` from [Releases](https://github.com/FachengG/handyid/releases), or run `go install github.com/FachengG/handyid/cmd/handyid@v1.0.6`.
- **WASI**: download `handyid-wasi-1.0.6.zip` and run it with a WASI preview 1 runtime such as `wasmtime`.

## Quick start: Python, Go and JavaScript

Basic mode uses the default 4–12 character IDs. Enhanced mode is enabled with `enhanced=true` and adds one checksum character plus the rule forbidding identical adjacent characters across the entire ID (default total length 4–16; total length includes the checksum).

### Basic (default)

Go:

```go
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1)
slot, _ := g.DecodeSlot(code)
```

Python:

```python
from handyid import HandyID

h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)
slot = h.decode(code)
```

JavaScript / TypeScript:

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encode("use-a-high-entropy-seed", 1);
const slot = handyid.decode("use-a-high-entropy-seed", code);
```

### Enhanced (`enhanced=true`)

Go:

```go
g, _ := handyid.NewWithOptions("use-a-high-entropy-seed", handyid.EnhancedOptions())
code, _ := g.EncodeSlot(1)
slot, _ := g.DecodeSlot(code)
```

Python:

```python
from handyid import FeatureGenerator

g = FeatureGenerator("use-a-high-entropy-seed", enhanced=True)
code = g.encode(1)
slot = g.decode(code)
```

JavaScript / TypeScript:

```js
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encodeWithFeatures(
  "use-a-high-entropy-seed", 1, undefined, { enhanced: true },
);
const slot = handyid.decodeWithFeatures(
  "use-a-high-entropy-seed", code, undefined, { enhanced: true },
);
```

Language-specific feature examples and complete API references are available in the guides under [`bindings/`](bindings/README.md).

## Core properties

- **Human-first alphabet** — by default 20 characters (`3457DFHJPRTaefhjnrty`) chosen to avoid look-alike glyphs and confusing case pairs, and case-sensitive by design.
- **Short and collision-free** — starts at 4 characters and only grows when a length range fills up. Within each length segment the mapping is one-to-one, with no database and no retry.
- **Deterministic and reversible** — seed + slot always produces the same ID, and decoding recovers the original slot locally.
- **Hard to predict without the seed** — IDs are not sequential counters and not random guesses. A high-entropy secret seed drives a keyed-style deterministic permutation, so **someone who does not know the seed cannot predict the next ID** or enumerate the sequence. Keep your seed secret and use a high-entropy seed (for example a 128-bit random value) when unpredictability matters; if secrecy is not required, a familiar, easy-to-remember seed is also acceptable.
- **Optional protection for human mistakes and provenance** — checksum, readability rules, candidate corrections, local profiles, portable Structured Seeds, and optional Ed25519 signatures are available when you need them, and **disabled by default** when you do not.

## Features

- **Minimal (Basic, default)**: every character encodes data; no checksum, readability filtering, or profile is required.
- **Enhanced (`enhanced=true`)**: fixed profile with one checksum character, no identical adjacent characters across the entire final ID (including the checksum boundary), and default total length 4–16. Total length includes the checksum character; capacity is recalculated accordingly.
- **Custom optional features (all off by default)**:
  - **Checksum** (`{"checksum":{"enabled":true,"version":1}}`) detects accidental single-character substitutions and adjacent transpositions. It is not encryption, seed verification, or authentication.
  - **Readability Optimization** limits consecutive identical characters, per-character occurrences, and forbidden patterns using reversible constrained rank/unrank encoding with exact capacity calculation.
  - **Candidate corrections** are explicitly requested, return all valid candidates, never modify input, and never choose among ambiguous candidates.
  - **Local Seed Profiles** provide explicit `key-id` selection for historical seeds without a server or cloud key service.
  - **Structured Seeds** contain a 128-bit Master Seed, HKDF-SHA-256-derived encoding seed, canonical configuration, and a SHA-256 integrity digest.
  - **Optional Ed25519 signatures** (independent of Enhanced, off by default) verify Structured Seed provenance with an independently trusted public key without changing IDs, ID length, or capacity.

Detailed configuration, formats, CLI and binding operations are documented in [Optional Features, Configuration & Operations](docs/FEATURES.md).

## Security model

Treat the seed as a secret. With a high-entropy seed, an attacker who does not have it cannot predict the next ID. Do not use short, human-guessable or reused public seeds for sensitive identifiers. The optional checksum only detects accidental input errors; SHA-256 detects accidental corruption of a Structured Seed; Ed25519 (when enabled) proves possession of a signing key when verified with a trusted public key. None of these encrypt the seed or automatically prove real-world identity. `handyid` IDs are identifiers, not encryption or access-control credentials.

## Documentation

- [Optional Features, Configuration & Operations](docs/FEATURES.md) · [可选功能与操作（中文）](docs/FEATURES.zh-CN.md)
- [Go API Reference](docs/GO-API.md)
- [Bindings overview](bindings/README.md) · per-language guides: [CLI](bindings/cli/README.md) · [Python](bindings/python/README.md) · [JavaScript/TypeScript](bindings/js/README.md) · [C](bindings/c/README.md) · [C++](bindings/cpp/README.md) · [Java](bindings/java/README.md) · [C#](bindings/csharp/README.md) · [WASI](bindings/wasi/README.md)
- [Design](DESIGN.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md)

## Contact

Created and maintained by **Facheng Guo**.

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- Issues and feature requests: [GitHub Issues](https://github.com/FachengG/handyid/issues)

## License

MIT — see [LICENSE](LICENSE).
