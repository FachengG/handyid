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

- **Go**: `go get github.com/FachengG/handyid@latest`, then import `github.com/FachengG/handyid`.
- **Python** (3.8+): `pip install handyid`; platform wheels include the native shared library.
- **JavaScript / TypeScript** (Node 18+): `npm install handyid`; includes the WebAssembly core and TypeScript declarations.
- **Java** (JDK 22+): download the Java package from the [latest release](https://github.com/FachengG/handyid/releases/latest) or build `dist/java/handyid.jar`; provide the platform C shared library.
- **C#** (.NET 8+): use the C# package from the [latest release](https://github.com/FachengG/handyid/releases/latest) or `bindings/csharp/src/HandyID.cs`; provide the platform C shared library.
- **C / C++**: download the C and C++ packages from the [latest release](https://github.com/FachengG/handyid/releases/latest).
- **CLI**: download the CLI package for your platform from the [latest release](https://github.com/FachengG/handyid/releases/latest), or run `go install github.com/FachengG/handyid/cmd/handyid@latest`.
- **WASI**: download the WASI package from the [latest release](https://github.com/FachengG/handyid/releases/latest) and run it with a WASI preview 1 runtime such as `wasmtime`.

## Quick start: Python, Go and JavaScript

Basic mode uses the default 4–12 character IDs. Enhanced mode is enabled with `enhanced=true` and adds one checksum character plus the rule forbidding identical adjacent characters across the entire ID (default total length 4–16; total length includes the checksum). Cryptographic mode is enabled with `cryptographic=true`, requires a high-entropy Structured Seed, and uses a keyed FF1/AES-256 + Cycle Walking permutation for cryptographically secure unpredictability within domain-size and key-management limits; it is suitable as an opaque token-style identifier.

### Basic (default)

Go:

```go
// golang
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1) // "yttn"
slot, _ := g.DecodeSlot(code) // 1
```

Python:

```python
# python3
from handyid import HandyID

h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)  # "yttn"
slot = h.decode(code)  # 1
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encode("use-a-high-entropy-seed", 1); // "yttn"
const slot = handyid.decode("use-a-high-entropy-seed", code); // 1 (BigInt)
```

### Enhanced (`enhanced=true`)

Go:

```go
// golang
g, _ := handyid.NewWithOptions("use-a-high-entropy-seed", handyid.EnhancedOptions())
code, _ := g.EncodeSlot(1) // "JD4H"
slot, _ := g.DecodeSlot(code) // 1
```

Python:

```python
# python3
from handyid import FeatureGenerator

g = FeatureGenerator("use-a-high-entropy-seed", enhanced=True)
code = g.encode(1)  # "JD4H"
slot = g.decode(code)  # 1
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code = handyid.encodeWithFeatures(
  "use-a-high-entropy-seed", 1, undefined, { enhanced: true },
); // "JD4H"
const slot = handyid.decodeWithFeatures(
  "use-a-high-entropy-seed", code, undefined, { enhanced: true },
); // 1 (BigInt)
```

### Cryptographic mode (`cryptographic=true`)

Cryptographic mode requires a high-entropy Structured Seed (production code should generate one with `GenerateStructuredSeed` or `StructureSeed`; the fixed example Master Seed below keeps the outputs reproducible). Capacity and the existing external layout stay unchanged, and it composes with Enhanced/checksum/readability/signatures. Because slots are permuted across the entire legal-ID rank domain, Cryptographic mode does not fill shorter IDs first: output lengths can be any allowed length and are predominantly at the configured maximum (for the default 4–12 range, about 95% of ranks are in the 12-character segment).

Go:

```go
// golang
seed, _ := handyid.StructureSeed("000102030405060708090a0b0c0d0e0f", handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1) // "PTPHtneHR3j3"
slot, _ := g.DecodeSlot(code) // 1
```

Python:

```python
# python3
from handyid import structure_seed, FeatureGenerator

structured = structure_seed("000102030405060708090a0b0c0d0e0f", cryptographic=True)
g = FeatureGenerator(structured, cryptographic=True)
code = g.encode(1)  # "PTPHtneHR3j3"
slot = g.decode(code)  # 1
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const structured = handyid.structureSeed(
  "000102030405060708090a0b0c0d0e0f", undefined, { cryptographic: true },
);
const code = handyid.seedEncode(structured, 1n); // "PTPHtneHR3j3"
const slot = handyid.seedDecode(structured, code); // 1 (BigInt)
```

Language-specific feature examples and complete API references are available in the guides under [`bindings/`](bindings/README.md).

## Core properties

- **Human-first alphabet** — by default 20 characters (`3457DFHJPRTaefhjnrty`) chosen to avoid look-alike glyphs and confusing case pairs, and case-sensitive by design.
- **Short and collision-free** — starts at 4 characters and only grows when a length range fills up. Within each length segment the mapping is one-to-one, with no database and no retry.
- **Deterministic and reversible** — seed + slot always produces the same ID, and decoding recovers the original slot locally.
- **Practical unpredictability when `cryptographic=true` is not enabled** — IDs are not sequential counters or random strings. A high-entropy seed that stays secret makes the sequence look unordered to outsiders, so someone without the seed has a hard time predicting the next ID. In practical use this is a useful property: it raises the bar for opportunistic misuse such as guessing an order number to claim a delivery, jumping a queue, or forging a code. Without `cryptographic=true` the construction is not cryptographic: this depends on the seed's entropy and secrecy, and leaking the seed exposes every ID; enable Cryptographic mode when you need keyed cryptographic unpredictability.
- **Cryptographically secure unpredictability in Cryptographic mode** — with `cryptographic=true`, slots are mapped through a keyed NIST SP 800-38G FF1 (AES-256, 10 rounds) + Cycle Walking permutation over the exact legal-ID rank domain (so output lengths are spread across the configured range and predominantly use the maximum length, not shortest-first); an attacker without the high-entropy Master Seed has a hard time predicting or forging unobserved IDs within the security bounds allowed by the domain size and observation volume. With a high-entropy Structured Seed, a sufficiently large domain (longer IDs/larger alphabet), and your own authorization, revocation, and key-rotation controls, it can be used as an opaque unguessable token-style identifier. It leaves output and capacity unchanged when the mode is disabled.
- **Optional protection for human mistakes and provenance** — checksum, readability rules, candidate corrections, local profiles, portable Structured Seeds, and optional Ed25519 signatures are available when you need them, and **disabled by default** when you do not.

## Features

- **Minimal (Basic, default)**: every character encodes data; no checksum, readability filtering, or profile is required.
- **Enhanced (`enhanced=true`)**: fixed profile with one checksum character, no identical adjacent characters across the entire final ID (including the checksum boundary), and default total length 4–16. Total length includes the checksum character; capacity is recalculated accordingly.
- **Custom optional features (all off by default)**:
  - **Checksum** (`{"checksum":{"enabled":true,"version":1}}`) detects accidental single-character substitutions and adjacent transpositions. It is not encryption, seed verification, or authentication.
  - **Readability Optimization** limits consecutive identical characters, per-character occurrences, and forbidden patterns across the complete generated ID (including the checksum character when present), using reversible constrained rank/unrank encoding with exact capacity calculation and no database/retry needed for recovery.
  - **Candidate corrections** are explicitly requested, return all valid candidates, never modify input, and never choose among ambiguous candidates.
  - **Local Seed Profiles** provide explicit `key-id` selection for historical seeds without a server or cloud key service.
  - **Structured Seeds** contain a 128-bit Master Seed, HKDF-SHA-256-derived encoding seed, canonical configuration, and a SHA-256 integrity digest.
  - **Optional Ed25519 signatures** (independent of Enhanced, off by default) verify Structured Seed provenance with an independently trusted public key without changing IDs, ID length, or capacity.
  - **Optional short producer signature (ID tag)** places a configurable-length tag (default 4 characters) in configurable layouts: `unid+sign`, `unid+checksum+sign`, or `unid+sign+checksum`; both checksum and signature are computed from the unid part only, and the layout is stored in Structured Seed `features.signature` with backward-compatible omission when disabled. Tag selection uses exact DP rank/unrank over readability-valid suffix positions (whole final ID, including all boundary/checksum/tag rules) rather than brute force; zero valid suffixes returns `id_signature_exhausted`. The default 4-character tag (at most ~17.3 bits at base 20) is only a lightweight source/provenance check for online verification; safe offline verification requires at least 128 bits of tag entropy (`length >= ceil(128 / log2(base))`, i.e. 30 characters for base 20); defending against attacks is a separate topic (strict key management, rate limiting/banning, etc.). Go API and CLI: `SignSlot` / `VerifySignedID` / `-producer-key`.
  - **Optional Cryptographic mode** (`cryptographic=true`): a keyed permutation using NIST SP 800-38G FF1 (AES-256, 10 rounds) plus Cycle Walking over the exact legal-ID rank domain; requires a high-entropy Structured Seed, composes independently with checksum/readability/Enhanced/signatures, and leaves output and capacity unchanged when the mode is disabled.

Detailed configuration, formats, CLI and binding operations are documented in [Optional Features, Configuration & Operations](docs/FEATURES.md).

## Security model

Treat the seed as a secret. When `cryptographic=true` is not enabled, the construction is not cryptographic: with a high-entropy seed that stays secret, someone without it has a hard time predicting subsequent IDs, but this is a practical property that depends on the seed's entropy and secrecy, not an independently audited cryptographic security guarantee. The optional Cryptographic mode (FF1/AES-256 plus Cycle Walking, requiring a high-entropy Structured Seed) provides a keyed cryptographic-style permutation, making IDs hard to predict or forge without the Master Seed within the security bounds allowed by domain size and observation volume, and it can be used as an opaque token-style identifier. It still does not enlarge the ID domain, does not protect mappings already observed, short IDs (such as the 160,000-value default 4-character segment) remain enumerable, chosen-slot queries leak their mappings, and leaking the Master Seed exposes every ID. For token use, choose a high-entropy Structured Seed and a sufficiently large domain, and implement server-side authorization, expiry/revocation, transport security, and key rotation yourself; IDs do not replace access control or password hashing. Do not use short, guessable, or public seeds for sensitive identifiers. The optional checksum only detects accidental input errors; SHA-256 detects accidental corruption of a Structured Seed; Ed25519 (when enabled) proves possession of a signing key when verified with a trusted public key. None of these encrypt the seed or automatically prove real-world identity.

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
