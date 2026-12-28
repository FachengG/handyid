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
- **C#** (.NET 6+): use the C# package from the [latest release](https://github.com/FachengG/handyid/releases/latest) or `bindings/csharp/src/HandyID.cs`; provide the platform C shared library.
- **C / C++**: download the C and C++ packages from the [latest release](https://github.com/FachengG/handyid/releases/latest).
- **CLI**: download the CLI package for your platform from the [latest release](https://github.com/FachengG/handyid/releases/latest), or run `go install github.com/FachengG/handyid/cmd/handyid@latest`.
- **WASI**: download the WASI package from the [latest release](https://github.com/FachengG/handyid/releases/latest) and run it with a WASI preview 1 runtime such as `wasmtime`.

## Quick start: Python, Go, JavaScript and CLI

Basic mode uses the default 4–12 character IDs. Enhanced mode is enabled with `enhanced=true` and adds one checksum character plus the rule forbidding identical adjacent characters across the entire ID (default total length 4–16; total length includes the checksum). Cryptographic mode is enabled with `cryptographic=true`, requires a high-entropy Structured Seed, and uses a keyed FF1/AES-256 + Cycle Walking permutation for cryptographically secure unpredictability within domain-size and key-management limits; it is suitable as an opaque token-style identifier.

### Seeds

In Basic and Enhanced modes the seed is a **namespace/permutation parameter, not a secret**: choose a stable, memorable string such as `my-app` or `42`. High entropy and secrecy are required only for Cryptographic mode, which requires a Structured Seed. Plain seeds are used verbatim (no trimming or case folding), so normalize user input with `NormalizeSeed` (trim only) if needed and persist the seed with stored IDs.

In Go, `New` panics on an invalid seed; prefer `NewChecked` or `NewWithOptions` when the seed may be invalid, and `NewPlainChecked` when only a plain Basic seed is allowed (Structured Seed shapes are rejected with `ErrPlainSeedRequired`; leading/trailing whitespace with `ErrSeedWhitespace`; both errors carry migration hints, so test with `errors.Is`). `ValidatePlainSeed` rejects non-plain seeds, and `InspectSeed` reports diagnostic metadata: kind, `Valid`, `NeedsTrim`, `PlainReady`, profile, alphabet, length bounds, signature flags, effective feature flags (`Checksum`, `Readability`, `Enhanced`), and exact capacity (`TotalSlots`, `TotalSlotsText`, `TotalSlotsOverflowsInt64`). `Valid` means a classifiable valid legacy or structured entry; a plain seed with surrounding whitespace still has `Valid=true` and `NeedsTrim=true` but `PlainReady=false`, so use `PlainReady` (or `Valid && !NeedsTrim && !Structured`) to check whether `NewPlainChecked` will accept the seed without trimming. `InspectSeed` does not cryptographically verify Ed25519 signatures: `Valid=true` with `HasEd25519Signature=true` only means the structure and hash are consistent and a signature block is present; use `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` to verify provenance. `GeneratePlainSeed()` (Python `generate_plain_seed()`, JavaScript `handyid.generatePlainSeed()`, CLI `handyid seed generate-plain`) returns a random 32-character lowercase hex plain seed for Basic namespace randomization; it is not a secret key.

### Wrong-seed codes and how to reject them

Seed mapping is namespace-based, not an authenticated binding: a syntactically valid code minted under another seed is well-formed and decodes deterministically under the current seed to a **different slot**; format and checksum validation alone do not establish seed provenance, so enable the optional short producer signature described below when codes from another seed/component must be rejected.

If your trust model requires rejecting codes minted for another component/seed, enable the optional **short producer signature (ID tag)** (Go `Options.Signature`, CLI `-producer-key`; off by default). It appends a configurable tag (default 4 characters) computed from the unid data part and the producer key; layouts such as `y4PRT3TD`, `y4PRfT3TD`, and `y4PRT3TDf` are shown in [ID layouts and short-ID examples](#id-layouts-and-short-id-examples), with both checksum and signature derived from the unid data part. Configure the same signature layout on decode and supply the key: a tag that does not match the key, or a code whose signed part was tampered with, fails verification with `id_signature_verification_failed`. Use a **distinct producer key per seed/component** (or derive a per-component key from your secret/seed material) so codes from another seed/component fail verification.

Go (sign with a per-component producer key and verify):

```go
// golang
import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/FachengG/handyid"
)

keyA, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
keyB, _ := hex.DecodeString("101112131415161718191a1b1c1d1e1f")
sigOpts := handyid.Options{Signature: &handyid.SignatureOptions{Enabled: true, Length: 4}}

gA, _ := handyid.NewWithOptions("42", sigOpts)
gB, _ := handyid.NewWithOptions("43", sigOpts)
codeA, _ := gA.SignSlot(1, keyA) // "y4PRT3TD" (string)
codeB, _ := gB.SignSlot(1, keyB) // "JhfD7DDn" (string)

_, err := gA.VerifySignedID(codeB, keyA) // wrong-seed/component tag
fmt.Println(errors.Is(err, handyid.ErrIDSignatureVerificationFailed)) // true (bool)
slot, _ := gA.DecodeSignedSlot(codeA, keyA)
fmt.Println(slot) // 1 (int64)
```

CLI, verified with the fixed demo keys `KEYA=AAECAwQFBgcICQoLDA0ODw` (seed `42`) and `KEYB=EBESExQVFhcYGRobHB0eHw` (seed `43`):

```sh
KEYA=AAECAwQFBgcICQoLDA0ODw
KEYB=EBESExQVFhcYGRobHB0eHw

handyid encode -seed 42 -slot 1 -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 43 -slot 1 -producer-key "$KEYB"
# {"code":"JhfD7DDn","ok":true}

# Seed 42 with KEYA rejects a tag minted for seed 43 with KEYB:
handyid decode -seed 42 -code JhfD7DDn -producer-key "$KEYA"
# stderr: {"ok":false,"error":"id_signature_verification_failed","message":"handyid: short ID signature verification failed"}
# exit: 1

# Caveat: sharing one key across seeds still verifies a wrong-seed code and decodes to another slot:
handyid decode -seed 43 -code y4PRT3TD -producer-key "$KEYA"
# {"code":"y4PRT3TD","ok":true,"slot":48746,"slot_text":"48746"}
```

Python and JavaScript/TypeScript wrappers do not expose the short producer-signature API; they can reject wrong-seed or wrong-component codes by checking that the decoded slot is in the component's expected/allocated domain, and can delegate producer-key verification to the Go API or CLI shown above:

Python:

```python
# python3
from handyid import HandyID

expected_slots = {1}  # or a lookup in your component's entity store
code = HandyID("42").encode(1)  # "y4PR" (str)
slot = HandyID("43").decode(code)  # 48746 (int) — a different seed maps to another slot
if slot not in expected_slots:
    raise ValueError("code does not belong to this seed/component")
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const expectedSlots = new Set([1n]); // or a lookup in your component's entity store
const code = handyid.encode("42", 1); // "y4PR" (string)
const slot = handyid.decode("43", code); // 48746n (bigint) — a different seed maps to another slot
if (!expectedSlots.has(slot)) {
  throw new Error("code does not belong to this seed/component");
}
```

Caveats: sharing one producer key across seeds authenticates the unid, not the seed, so a wrong-seed code still verifies and decodes to another slot; isolate keys per seed/component. The checksum is seed-independent and does not detect a wrong seed. The default 4-character tag has at most ~17.3 bits of entropy at base 20 and is only a lightweight online provenance check with strict attempt limits/banning; safe offline verification needs at least 128 bits of tag entropy (30 characters at base 20; see [Optional Features](docs/FEATURES.md)) or an Ed25519-signed Structured Seed verified with a trusted public key for seed provenance. The producer signature authenticates the unid under its key and does not replace authorization, transport security, or key rotation.

### Basic (default)

Format-only validation of Basic default 4–12 codes needs no seed: `handyid.ValidCode(code)` checks only that Basic default format (default alphabet, no optional features); use `handyid.ValidateCode(code, options)` for other options.

Go:

```go
// golang
seed := "my-app"
g, err := handyid.NewPlainChecked(seed)
if err != nil {
    panic(err)
}
code, err := g.EncodeSlot(1) // "P3HF" (string)
if err != nil {
    panic(err)
}
slot, err := g.DecodeSlot(code) // 1 (int64)
if err != nil {
    panic(err)
}
```

Python:

```python
# python3
from handyid import HandyID

seed = "my-app"
h = HandyID(seed)
code = h.encode(1)  # "P3HF" (str)
slot = h.decode(code)  # 1 (int)
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "my-app";
const code = handyid.encode(seed, 1); // "P3HF" (string)
const slot = handyid.decode(seed, code); // 1n (bigint)
```

CLI:

```sh
handyid encode -seed my-app -slot 1
# {"code":"P3HF","ok":true}
handyid decode -seed my-app -code P3HF
# {"code":"P3HF","ok":true,"slot":1,"slot_text":"1"}
```

### Enhanced (`enhanced=true`)

Format-only validation needs no seed: `handyid.ValidateEnhancedCode(code)` is equivalent to `handyid.ValidateCode(code, handyid.EnhancedOptions())`, and `handyid.ValidEnhancedCode(code)` is its boolean form; neither trims surrounding whitespace—use `ValidateEnhancedCodeNormalized`/`ValidEnhancedCodeNormalized` for raw input. The package-level `handyid.ValidCode` checks only Basic default 4–12 format. See [Seedless validation and capacity helpers](#seedless-validation-and-capacity-helpers).

Go:

```go
// golang
seed := "my-app"
g, err := handyid.NewWithOptions(seed, handyid.EnhancedOptions())
if err != nil {
    panic(err)
}
code, err := g.EncodeSlot(1) // "Rrf5" (string)
if err != nil {
    panic(err)
}
slot, err := g.DecodeSlot(code) // 1 (int64)
if err != nil {
    panic(err)
}
```

Python:

```python
# python3
from handyid import FeatureGenerator

seed = "my-app"
g = FeatureGenerator(seed, enhanced=True)
code = g.encode(1)  # "Rrf5" (str)
slot = g.decode(code)  # 1 (int)
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "my-app";
const code = handyid.encodeWithFeatures(
  seed, 1, undefined, { enhanced: true },
); // "Rrf5" (string)
const slot = handyid.decodeWithFeatures(
  seed, code, undefined, { enhanced: true },
); // 1n (bigint)
```

CLI:

```sh
handyid encode -seed my-app -slot 1 -enhanced
# {"code":"Rrf5","ok":true}
handyid decode -seed my-app -code Rrf5 -enhanced
# {"code":"Rrf5","ok":true,"slot":1,"slot_text":"1"}
```

### Cryptographic mode (`cryptographic=true`)

Cryptographic mode requires a high-entropy Structured Seed (production code should generate one with `GenerateStructuredSeed` or `StructureSeed`; the fixed example Master Seed below keeps the outputs reproducible). Capacity and the existing external layout stay unchanged, and it composes with Enhanced/checksum/readability/signatures. Because slots are permuted across the entire legal-ID rank domain, Cryptographic mode does not fill shorter IDs first: output lengths can be any allowed length and are predominantly at the configured maximum (for the default 4–12 range, about 95% of ranks are in the 12-character segment). With Structured Seeds, the signed flow is: on issuance, use the one-shot `GenerateSignedStructuredSeedString(options)` to obtain the serialized seed, encoded public key, and fingerprint Key ID while the temporary private key is cleared before return; when using `GenerateSignedStructuredSeed(options)` (or `GenerateSignedStructuredSeedWithKey`/`SignEd25519WithKeyPair`), get the portable public key from `EncodeEd25519PublicKey`, discard and zero the returned private key (`clear(private)` or an explicit byte loop), and store the public key out-of-band (configuration/code/separate store, not only beside the seed). `GenerateSignedStructuredSeedWithKey` rejects an empty Key ID with `ErrEmptySignatureKeyID`. On load, call `ParseVerifiedStructuredSeed(storedSeed, publicKey, expectedKeyID...)` (multiple expected Key IDs use any-of matching for key rotation; an explicit `""` matches only an empty signed Key ID) or `ParseAndVerifyStructuredSeed` and require `verification.OK()`/`RequireValid()` plus a Key ID check; confirm options with `MatchesOptions`/`ValidateOptions` (the latter returns `*OptionsConflictError` with field-level differences) or use `GeneratorForOptions`, then use `Generator()`/`Validator()`. Prefer these parse APIs and accessors over asserting on serialized fragments such as `.HIDSEED1.`; see the [Go API Reference](docs/GO-API.md) for the full cookbook and trust model.

Go:

```go
// golang
master := "000102030405060708090a0b0c0d0e0f"
seed, _ := handyid.StructureSeed(master, handyid.Options{Cryptographic: true})
g, _ := seed.Generator()
code, _ := g.EncodeSlot(1) // "PTPHtneHR3j3" (string)
slot, _ := g.DecodeSlot(code) // 1 (int64)
```

Python:

```python
# python3
from handyid import structure_seed, FeatureGenerator

master = "000102030405060708090a0b0c0d0e0f"
structured = structure_seed(master, cryptographic=True)
g = FeatureGenerator(structured, cryptographic=True)
code = g.encode(1)  # "PTPHtneHR3j3" (str)
slot = g.decode(code)  # 1 (int)
```

JavaScript / TypeScript:

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const master = "000102030405060708090a0b0c0d0e0f";
const structured = handyid.structureSeed(
  master, undefined, { cryptographic: true },
);
const code = handyid.seedEncode(structured, 1n); // "PTPHtneHR3j3" (string)
const slot = handyid.seedDecode(structured, code); // 1n (bigint)
```

CLI:

```sh
MASTER=000102030405060708090a0b0c0d0e0f
STRUCTURED="$(handyid seed generate -seed "$MASTER" -cryptographic | jq -r .structured_seed)"
handyid encode -structured-seed "$STRUCTURED" -slot 1
# {"code":"PTPHtneHR3j3","ok":true}
handyid decode -structured-seed "$STRUCTURED" -code PTPHtneHR3j3
# {"code":"PTPHtneHR3j3","ok":true,"slot":1,"slot_text":"1"}
```

### ID layouts and short-ID examples

With seed `"42"` and slot `1`, the same ID can carry an optional checksum and an optional 4-character producer signature tag in several layouts. The optional checksum and signature are computed from the unid data part at the configured length (for example `y4PR` in the 4-data-character layouts, or `43R` in the default-bounds checksum layout). The signature examples use a fixed demo key `KEY=AAECAwQFBgcICQoLDA0ODw` (bytes `0x00..0x0f`, base64url); never use this key in production.

| Layout | Options | Output | Composition |
|---|---|---|---|
| Basic | default 4–12 | `y4PR` | 4-character unid |
| Checksum | `-checksum` (default 4–12 total) | `43Ra` | `43R` + checksum `a` |
| Checksum aligned | `-checksum -min-length 5 -max-length 13` | `y4PRf` | `y4PR` + checksum `f` |
| Signature | `-producer-key "$KEY"` | `y4PRT3TD` | `y4PR` + tag `T3TD` |
| Checksum + signature (`after_checksum`, default bounds) | `-checksum -producer-key "$KEY"` | `43RaTRhr` | `43R` + `a` + `TRhr` |
| Signature + checksum (`before_checksum`, default bounds) | same as above + `-producer-signature-placement before_checksum` | `43RTRhra` | `43R` + `TRhr` + `a` |
| Checksum + signature (`after_checksum`, aligned) | `-checksum -min-length 5 -max-length 13 -producer-key "$KEY"` | `y4PRfT3TD` | `y4PR` + `f` + `T3TD` |
| Signature + checksum (`before_checksum`, aligned) | same as above + `-producer-signature-placement before_checksum` | `y4PRT3TDf` | `y4PR` + `T3TD` + `f` |
| Enhanced | `-enhanced` (default 4–16 total) | `r4JF` | 3 data + checksum |
| Enhanced + signature | `-enhanced -producer-key "$KEY"` | `r4JFHnh3` | `r4JF` + tag `Hnh3` |

Go:

```go
// golang
package main

import (
	"fmt"

	"github.com/FachengG/handyid"
)

func main() {
	seed := "42"

	g := handyid.New(seed)
	code, _ := g.EncodeSlot(1)
	fmt.Println(code) // "y4PR" (string)

	checksumOpts := handyid.Options{Checksum: &handyid.ChecksumOptions{Enabled: true}}
	checksumGen, _ := handyid.NewWithOptions(seed, checksumOpts)
	code, _ = checksumGen.EncodeSlot(1)
	fmt.Println(code) // "43Ra" (string)

	alignedOpts := handyid.Options{
		MinLength: 5, MaxLength: 13,
		Checksum: &handyid.ChecksumOptions{Enabled: true},
	}
	alignedGen, _ := handyid.NewWithOptions(seed, alignedOpts)
	code, _ = alignedGen.EncodeSlot(1)
	fmt.Println(code) // "y4PRf" (string)

	enhancedGen, _ := handyid.NewWithOptions(seed, handyid.EnhancedOptions())
	code, _ = enhancedGen.EncodeSlot(1)
	fmt.Println(code) // "r4JF" (string)

	key := []byte{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	}

	signedOpts := handyid.Options{
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	signedGen, _ := handyid.NewWithOptions(seed, signedOpts)
	code, _ = signedGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRT3TD" (string)
	if _, err := signedGen.VerifySignedID(code, key); err != nil {
		panic(err)
	}

	checksumSignedOpts := handyid.Options{
		Checksum:  &handyid.ChecksumOptions{Enabled: true},
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	checksumSignedGen, _ := handyid.NewWithOptions(seed, checksumSignedOpts)
	code, _ = checksumSignedGen.SignSlot(1, key)
	fmt.Println(code) // "43RaTRhr" (string)

	beforeChecksumDefaultOpts := checksumSignedOpts
	beforeChecksumDefaultOpts.Signature = &handyid.SignatureOptions{
		Enabled: true, Length: 4,
		Placement: handyid.SignaturePlacementBeforeChecksum,
	}
	beforeChecksumDefaultGen, _ := handyid.NewWithOptions(seed, beforeChecksumDefaultOpts)
	code, _ = beforeChecksumDefaultGen.SignSlot(1, key)
	fmt.Println(code) // "43RTRhra" (string)

	signedAlignedOpts := handyid.Options{
		MinLength: 5, MaxLength: 13,
		Checksum:  &handyid.ChecksumOptions{Enabled: true},
		Signature: &handyid.SignatureOptions{Enabled: true, Length: 4},
	}
	signedAlignedGen, _ := handyid.NewWithOptions(seed, signedAlignedOpts)
	code, _ = signedAlignedGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRfT3TD" (string)

	beforeChecksumOpts := signedAlignedOpts
	beforeChecksumOpts.Signature = &handyid.SignatureOptions{
		Enabled: true, Length: 4,
		Placement: handyid.SignaturePlacementBeforeChecksum,
	}
	beforeChecksumGen, _ := handyid.NewWithOptions(seed, beforeChecksumOpts)
	code, _ = beforeChecksumGen.SignSlot(1, key)
	fmt.Println(code) // "y4PRT3TDf" (string)

	enhancedSignedOpts := handyid.EnhancedOptions()
	enhancedSignedOpts.Signature = &handyid.SignatureOptions{Enabled: true, Length: 4}
	enhancedSignedGen, _ := handyid.NewWithOptions(seed, enhancedSignedOpts)
	code, _ = enhancedSignedGen.SignSlot(1, key)
	fmt.Println(code) // "r4JFHnh3" (string)
}
```

CLI:

```sh
KEY=AAECAwQFBgcICQoLDA0ODw

handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid encode -seed 42 -slot 1 -checksum
# {"code":"43Ra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13
# {"code":"y4PRf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced
# {"code":"r4JF","ok":true}

handyid encode -seed 42 -slot 1 -producer-key "$KEY"
# {"code":"y4PRT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true}

handyid encode -seed 42 -slot 1 -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true}

handyid encode -seed 42 -slot 1 -checksum -min-length 5 -max-length 13 -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"y4PRT3TDf","ok":true}

handyid encode -seed 42 -slot 1 -enhanced -producer-key "$KEY"
# {"code":"r4JFHnh3","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code 43RaTRhr -checksum -producer-key "$KEY"
# {"code":"43RaTRhr","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code 43RTRhra -checksum -producer-key "$KEY" -producer-signature-placement before_checksum
# {"code":"43RTRhra","ok":true,"slot":1,"slot_text":"1"}

handyid decode -seed 42 -code y4PRfT3TD -checksum -min-length 5 -max-length 13 -producer-key "$KEY"
# {"code":"y4PRfT3TD","ok":true,"slot":1,"slot_text":"1"}
```

Python and JavaScript checksum / Enhanced examples using the same seed `"42"` and slot `1`:

```python
# python3
from handyid import FeatureGenerator

seed = "42"
checksum_options = {"enabled": True, "version": 1}

g = FeatureGenerator(seed, min_length=5, max_length=13, checksum=checksum_options)
code = g.encode(1)  # "y4PRf" (str)
slot = g.decode(code)  # 1 (int)

enhanced = FeatureGenerator(seed, enhanced=True)
code = enhanced.encode(1)  # "r4JF" (str)
slot = enhanced.decode(code)  # 1 (int)
```

```js
// typescript
import { loadHandyID } from "handyid";

const handyid = await loadHandyID();
const seed = "42";
const checksumOptions = { checksum: true, minLength: 5, maxLength: 13 };

const code = handyid.encodeWithFeatures(seed, 1, undefined, checksumOptions); // "y4PRf" (string)
const slot = handyid.decodeWithFeatures(seed, code, undefined, checksumOptions); // 1n (bigint)

const enhancedCode = handyid.encodeWithFeatures(seed, 1, undefined, { enhanced: true }); // "r4JF" (string)
const enhancedSlot = handyid.decodeWithFeatures(seed, enhancedCode, undefined, { enhanced: true }); // 1n (bigint)
```

### Seedless validation and capacity helpers

Format validation does not need a seed or generator: `handyid.ValidateEnhancedCode(code)` / `handyid.ValidEnhancedCode(code)` check the fixed Enhanced profile, `handyid.ValidateCode(code, options)` checks arbitrary options, and `handyid.ValidCode` checks only Basic default 4–12 codes. Validation checks run in the order length → character → checksum (when enabled) → readability (when enabled) and stop at the first failure. `ValidateCode` and `ValidateEnhancedCode` do not trim surrounding whitespace; the normalized variants `ValidateCodeNormalized`, `ValidCodeNormalized`, `ValidateEnhancedCodeNormalized`, and `ValidEnhancedCodeNormalized` trim it first with `Normalize`/Go `strings.TrimSpace` semantics while preserving case. In JavaScript, `handyid/validate` provides the same synchronous seedless Basic/checksum/Enhanced validation for the default alphabet without WebAssembly, plus `*Normalized` helpers and the constants `MIN_LENGTH`, `MAX_LENGTH`, `BASIC_MIN_LENGTH`, `BASIC_MAX_LENGTH`, `ENHANCED_MIN_LENGTH`, and `ENHANCED_MAX_LENGTH`; see the [JavaScript guide](bindings/js/README.md#synchronous-validation-with-handyidvalidate).

`Width` is the configured total ID length: it includes the checksum when enabled and excludes any producer signature tag. Use `WidthSegments(options)`, `CapacityAtWidth(options, width)`, `Generator.WidthSegments()`, `Generator.FirstSlotForWidth(width)`, `Generator.SlotWidth(slot)`, and `Generator.CapacityAtWidth(width)` for exact per-width metadata. `WidthSegments` recomputes fresh values on every call; cache its result on hot paths. Additional int64-friendly helpers: `CapacityAtWidthInt64(options, width)`, `WidthSegment.CapacityInt64()`, `WidthSegment.FirstSlotInt64()`, `WidthSegment.LastSlotInt64()`, `Generator.WidthRange(width)`, and `Generator.SlotWidthBig(slot)`. `Format.TotalSlots` and `Generator.TotalSlots()` return 0 when the exact capacity exceeds `int64`; use `Format.TotalSlotsText`, `Format.TotalSlotsBig()`, `Format.TotalSlotsOverflowsInt64()`, `Generator.TotalSlotsBig()`, `Generator.TotalSlotsOverflowsInt64()`, `Generator.MaxInt64Slot()`, and `Generator.SlotFitsInt64(slot)` instead. Decode/validation errors expose `*handyid.CodeError` via `errors.As` with `Kind`, `Position` (1-based byte position), `Character` (first offending byte), `CharacterRune` (decoded Unicode rune at that position, `0` if unavailable), `AllowedAlphabet`, `MinLength`, `MaxLength`, and `ChecksumVersion`; readability errors also populate `Position`, `Character`, and `CharacterRune`. Out-of-range encode errors are `*handyid.CodeError` with `Kind` exhausted, keep the legacy error text, match `ErrExhausted` via `errors.Is`, and (unlike decode/validation errors) do not match `ErrInvalidCode`; decode/validation errors keep legacy error text and sentinel matches including `ErrInvalidCode`.

```go
// golang
handyid.ValidEnhancedCode("3337") // false (bool)
if _, err := handyid.ValidateEnhancedCode("r4JF"); err != nil { // err == nil (error) for a valid code
    panic(err)
}
handyid.ValidEnhancedCodeNormalized(" r4JF ") // true (bool; surrounding whitespace trimmed)
handyid.ValidCodeNormalized(" y4PR ", handyid.BasicOptions()) // true (bool)

// EnhancedOptions() is a profile marker: pointer feature subfields may be nil and Cryptographic is false;
// do not mutate it in place. Build an explicit Options value for custom features.
opts := handyid.EnhancedOptions()
segments, _ := handyid.WidthSegments(opts)
// segments[0]: Width 4, Capacity 6840, FirstSlot 1, LastSlot 6840 (WidthSegment)
// segments[1]: Width 5, Capacity 130321, FirstSlot 6841, LastSlot 137161 (WidthSegment)
capacity4, _ := segments[0].CapacityInt64() // 6840 (int64)
first4, _ := segments[0].FirstSlotInt64()   // 1 (int64)
last4, _ := segments[0].LastSlotInt64()     // 6840 (int64)

g, _ := handyid.NewWithOptions("42", opts)
format := g.Format()
// format.TotalSlots: 0 (int64; capacity exceeds int64)
// g.TotalSlots(): 0 (int64; capacity exceeds int64)
// format.TotalSlotsText: "16024522975128986079" (string)
// format.TotalSlotsOverflowsInt64(): true (bool)
total, _ := format.TotalSlotsBig() // 16024522975128986079 (*big.Int)
first5, _ := g.FirstSlotForWidth(5) // 6841 (*big.Int)
first5Int, last5Int, ok := g.WidthRange(5) // 6841, 137161 (int64, int64), true (bool)
slotWidth, _ := g.SlotWidth(6841) // 5 (int)
capacity12, _ := handyid.CapacityAtWidthInt64(opts, 12) // 116490256415280 (int64)
```

Basic and Enhanced are sequential shortest-first formats; Cryptographic mode keeps exact per-width capacity, but `FirstSlot`/`LastSlot` are nil and `FirstSlotForWidth`/`SlotWidth` return `ErrSequentialSlotOrderUnavailable`. Profile constants are exported as `BasicMinLength`, `BasicMaxLength`, `BasicTotalSlots` (a compile-time `const` equal to `4311578947360000`), `EnhancedMinLength`, and `EnhancedMaxLength`.

### Stability and conformance vectors

- **Format v1 is frozen**: the default alphabet, Basic 4–12 encoding/decoding algebra, and existing golden vectors in `testdata/format_v1_vectors.json` do not change.
- **Basic and Enhanced fixed profiles are stable**: Basic default (4–12, no optional features) and the Enhanced fixed profile (checksum v1 + no adjacent identical characters across the whole final ID, total 4–16) keep their outputs and capacities across minor releases. `testdata/format_v1_feature_vectors.json` publishes fixed-seed Enhanced vectors, per-width capacities (width 4: 6840, width 5: 130321, width 12: 116490256415280; 4–16 total: 16024522975128986079), and Basic/checksum/Enhanced validation accept/reject cases. Only the Go tests and the JS `handyid/validate` lite-validator tests read this file directly; other language bindings cover equivalent cases in their own test suites.
- Custom alphabets, length bounds, and optional feature combinations remain deterministic for a fixed seed and options; changing them changes codes, so persist the seed, alphabet, lengths, and options with stored IDs.

Language-specific feature examples and complete API references are available in the guides under [`bindings/`](bindings/README.md).

## Core properties

- **Human-first alphabet** — by default 20 characters (`3457DFHJPRTaefhjnrty`) chosen to avoid look-alike glyphs and confusing case pairs, and case-sensitive by design.
- **Short and collision-free** — starts at 4 characters and only grows when a length range fills up. Within each length segment the mapping is one-to-one, with no database and no retry.
- **Deterministic and reversible** — seed + slot always produces the same ID, and decoding recovers the original slot locally.
- **Lightweight scrambling by default** — IDs are not sequential counters or random strings: the seed is a namespace/permutation parameter, so a stable, memorable, non-secret seed such as `42` already scrambles the sequence visually. In Basic and Enhanced modes the seed is not a secret key: anyone who knows it can generate and decode every ID. Enable Cryptographic mode when you need keyed cryptographic unpredictability that depends on a secret.
- **Cryptographically secure unpredictability in Cryptographic mode** — with `cryptographic=true`, slots are mapped through a keyed NIST SP 800-38G FF1 (AES-256, 10 rounds) + Cycle Walking permutation over the exact legal-ID rank domain (so output lengths are spread across the configured range and predominantly use the maximum length, not shortest-first); an attacker without the high-entropy Master Seed has a hard time predicting or forging unobserved IDs within the security bounds allowed by the domain size and observation volume. With a high-entropy Structured Seed, a sufficiently large domain (longer IDs/larger alphabet), and your own authorization, revocation, and key-rotation controls, it can be used as an opaque unguessable token-style identifier. It leaves output and capacity unchanged when the mode is disabled.
- **Optional protection for human mistakes and provenance** — checksum, readability rules, candidate corrections, local profiles, portable Structured Seeds, and optional Ed25519 signatures are available when you need them, and **disabled by default** when you do not.

## Features

- **Minimal (Basic, default)**: every character encodes data; no checksum, readability filtering, or profile is required.
- **Enhanced (`enhanced=true`)**: fixed profile with one checksum character, no identical adjacent characters across the entire final ID (including the checksum boundary), and default total length 4–16. Total length includes the checksum character; capacity is recalculated accordingly.
- **Custom optional features (all off by default)**:
  - **Checksum** (`{"checksum":{"enabled":true,"version":1}}`) detects accidental single-character substitutions and adjacent transpositions. It is seed-independent and is not encryption, seed-provenance verification, or authentication.
  - **Readability Optimization** limits consecutive identical characters, per-character occurrences, and forbidden patterns across the complete generated ID (including the checksum character when present), using reversible constrained rank/unrank encoding with exact capacity calculation and no database/retry needed for recovery.
  - **Candidate corrections** are explicitly requested, return all valid candidates, never modify input, and never choose among ambiguous candidates.
  - **Local Seed Profiles** provide explicit `key-id` selection for historical seeds without a server or cloud key service.
  - **Structured Seeds** contain a 128-bit Master Seed, HKDF-SHA-256-derived encoding seed, canonical configuration, and a SHA-256 integrity digest.
  - **Optional Ed25519 signatures** (independent of Enhanced, off by default) verify Structured Seed provenance with an independently trusted public key without changing IDs, ID length, or capacity.
  - **Optional short producer signature (ID tag)** places a configurable-length tag (default 4 characters) in configurable layouts: `unid+sign`, `unid+checksum+sign`, or `unid+sign+checksum`; both checksum and signature are computed from the unid data part at the configured length (for example `y4PR` or `43R`), and the layout is stored in Structured Seed `features.signature` with backward-compatible omission when disabled. Tag selection uses exact DP rank/unrank over readability-valid suffix positions (whole final ID, including all boundary/checksum/tag rules) rather than brute force; zero valid suffixes returns `id_signature_exhausted`. Use a distinct producer key per seed/component: a key shared across seeds still verifies a wrong-seed code and decodes it to another slot. The default 4-character tag (at most ~17.3 bits at base 20) is only a lightweight source/provenance check for online verification; safe offline verification requires at least 128 bits of tag entropy (`length >= ceil(128 / log2(base))`, i.e. 30 characters for base 20) or Ed25519-signed Structured Seeds for seed provenance; defending against attacks is a separate topic (strict key management, rate limiting/banning, etc.). Go API and CLI: `SignSlot` / `VerifySignedID` / `-producer-key`; see [Wrong-seed codes and how to reject them](#wrong-seed-codes-and-how-to-reject-them).
  - **Optional Cryptographic mode** (`cryptographic=true`): a keyed permutation using NIST SP 800-38G FF1 (AES-256, 10 rounds) plus Cycle Walking over the exact legal-ID rank domain; requires a high-entropy Structured Seed, composes independently with checksum/readability/Enhanced/signatures, and leaves output and capacity unchanged when the mode is disabled.

Detailed configuration, formats, CLI and binding operations are documented in [Optional Features, Configuration & Operations](docs/FEATURES.md).

## Security model

Seeds are namespaces, not secrets. In Basic and Enhanced modes the construction is not cryptographic: anyone who knows the seed and alphabet can generate or enumerate every code, and decoding never proves identity, so choose a stable seed, route codes by component context, and do not use Basic/Enhanced codes as authentication tokens. Seed mapping is namespace-based, not an authenticated binding: a well-formed code minted under another seed decodes to a different slot rather than failing. If codes from another component/seed must be rejected, enable the optional short producer signature with a distinct producer key per seed/component (or use Ed25519-signed Structured Seeds with a trusted public key for seed provenance); see [Wrong-seed codes and how to reject them](#wrong-seed-codes-and-how-to-reject-them). Enabling Cryptographic mode (`cryptographic=true`, requiring a high-entropy Structured Seed) replaces the permutation with keyed FF1/AES-256 plus Cycle Walking, making IDs hard to predict or forge without the Master Seed within the security bounds allowed by domain size and observation volume, and it can be used as an opaque token-style identifier. It still does not enlarge the ID domain, does not protect mappings already observed, short IDs (such as the 160,000-value default 4-character segment) remain enumerable, chosen-slot queries leak their mappings, and leaking the Master Seed exposes every ID. For token use, choose a high-entropy Structured Seed and a sufficiently large domain, and implement server-side authorization, expiry/revocation, transport security, and key rotation yourself; IDs do not replace access control or password hashing. A public or memorable seed provides no secrecy in Basic/Enhanced modes; use Cryptographic mode for sensitive token-style identifiers. The optional checksum only detects accidental input errors; SHA-256 detects accidental corruption of a Structured Seed; Ed25519 (when enabled) proves possession of a signing key when verified with a trusted public key. Obtain that public key from a separate trust anchor: if an attacker can replace a seed and a public key stored together, local verification cannot detect the substitution. None of these encrypt the seed or automatically prove real-world identity.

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
