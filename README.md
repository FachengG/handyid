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

## Why handyID

- **Human-first alphabet** — by default 20 characters (`3457DFHJPRTaefhjnrty`) chosen to avoid look-alike glyphs and confusing case pairs, and case-sensitive by design.
- **Short and collision-free** — starts at 4 characters and only grows when a length range fills up. Within each length segment the mapping is one-to-one, with no database and no retry.
- **Deterministic and reversible** — seed + slot always produces the same ID, and decoding recovers the original slot locally.
- **Hard to predict without the seed** — IDs are not sequential counters and not random guesses. A high-entropy secret seed drives a keyed-style deterministic permutation, so **someone who does not know the seed cannot predict the next ID** or enumerate the sequence. Keep your seed secret and use a high-entropy seed (for example a 128-bit random value) when unpredictability matters; if you have no secrecy requirement, a familiar, easy-to-remember seed is totally fine.
- **Optional protection for human mistakes and provenance** — checksum, readability rules, candidate corrections, local profiles, portable Structured Seeds, and optional Ed25519 signatures are available when you need them, and **disabled by default** when you do not.

## Three ways to use it

### 1. Minimal mode — the classic, simplest way

Best for: quick scripts, embedded devices, or anyone who just wants short deterministic IDs with as few concepts as possible. This is the same minimal usage as the original tutorial.

```go
// Keep the seed secret if IDs must be unpredictable. If you do not need
// secrecy, any familiar, easy-to-remember seed is also totally fine.
g := handyid.New("use-a-high-entropy-seed")
code, _ := g.EncodeSlot(1)                  // short readable ID
slot, _ := g.DecodeSlot(code)               // 1
```

```python
from handyid import HandyID
h = HandyID("use-a-high-entropy-seed")
code = h.encode(1)
assert h.decode(code) == 1
```

```bash
handyid encode -seed "use-a-high-entropy-seed" -slot 1
handyid decode -seed "use-a-high-entropy-seed" -code "<code>"
```

Nothing else is enabled automatically: no checksum, no readability filtering, no profile required.

### 2. Enhanced mode — one switch, fewer manual-entry mistakes

Best for: labels, tickets, and field entry where people may mistype or swap characters. Set `enhanced=true` and you get a sensible fixed setup without learning individual options:

- **4–16** total characters by default;
- one **checksum** character at the end (radix-20 Damm-style) to catch accidental typing/swap errors;
- **no two identical adjacent characters** anywhere in the final ID, including the checksum boundary;
- total length includes the checksum character; capacity is recalculated accordingly.

```go
g, _ := handyid.NewWithOptions(seed, handyid.EnhancedOptions()) // or Options{Enhanced: true}
```

```python
from handyid import FeatureGenerator
g = FeatureGenerator(seed, enhanced=True)
```

```js
const code = handyid.encodeWithFeatures(seed, 1n, undefined, { enhanced: true });
```

```bash
handyid encode -seed "$SEED" -slot 1 -enhanced
```

JSON feature setting: `{"enhanced":true}`. Checksum helps with accidental input mistakes — it is not encryption, not seed verification, and not a signature.

### 3. Build your own mix — partial enhancements, all off by default

Best for: applications with specific needs. Every extra capability is an independent optional feature, **disabled unless explicitly enabled**:

- **Checksum only**: `{"checksum":{"enabled":true,"version":1}}` with total length including the checksum.
- **Readability rules**: limit consecutive identical characters, per-character occurrences, or forbidden patterns; deterministic reversible constrained encoding; exact capacity is available. `enhanced=true` is simply a preset of this plus checksum.
- **Candidate corrections**: ask explicitly for checksum/readability-valid suggestions; never changes input or auto-picks ambiguous answers.
- **Local profiles**: a local JSON file with explicit `key-id` selection for historical seeds — no server or cloud key service.
- **Structured Seeds**: a portable string containing a **128-bit Master Seed**, HKDF-SHA-256-derived encoding seed, full canonical configuration, and SHA-256 integrity digest. Export it, store it safely, and recover the exact encoding behavior later.
- **Optional Ed25519 signature** (independent of Enhanced, off by default): sign a Structured Seed and verify it with an independently trusted public key. Signing never changes IDs, ID length, or capacity, and private keys are never stored in the seed.

See [Optional Features, Configuration & Operations](docs/FEATURES.md) for formats, config schema, CLI/binding operations, capacities, and security boundaries.

## Security in one paragraph

Treat the seed as a secret. With a high-entropy seed, an attacker who does not have it cannot predict the next ID. Do not use short, human-guessable or reused public seeds for sensitive identifiers. The optional checksum only detects accidental input errors; SHA-256 detects accidental corruption of a Structured Seed; Ed25519 (when enabled) proves possession of a signing key when verified with a trusted public key. None of these encrypt the seed or automatically prove real-world identity. `handyid` IDs are identifiers, not encryption or access-control credentials.

## Documentation

- [Optional Features, Configuration & Operations](docs/FEATURES.md) · [可选功能与操作（中文）](docs/FEATURES.zh-CN.md)
- [Go API Reference](docs/GO-API.md)
- [Bindings overview](bindings/README.md) · per-language guides: [CLI](bindings/cli/README.md) · [Python](bindings/python/README.md) · [JavaScript/TypeScript](bindings/js/README.md) · [C](bindings/c/README.md) · [C++](bindings/cpp/README.md) · [Java](bindings/java/README.md) · [C#](bindings/csharp/README.md) · [WASI](bindings/wasi/README.md)
- [Design](DESIGN.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md)

## License

MIT — see [LICENSE](LICENSE).

## Contact

Created and maintained by **Facheng Guo**.

- LinkedIn: [linkedin.com/in/fachengguo](https://www.linkedin.com/in/fachengguo/)
- Issues and feature requests: [GitHub Issues](https://github.com/FachengG/handyid/issues)
