English | [简体中文](README.zh-CN.md)

# handyID for WASI (`wasip1/wasm`)

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes — in a portable WebAssembly module.**

This artifact is the `handyid` CLI compiled with Go for **WASI preview 1**
(`GOOS=wasip1 GOARCH=wasm`). It runs in any WASI preview 1 runtime (wasmtime, wazero,
WasmEdge, Node `node:wasi`) with no native platform binary.

The core arithmetic (SHA-256-derived alphabet shuffle and default four-round Feistel permutation, or FF1/AES-256 + Cycle Walking with `cryptographic=true`) is compiled to WebAssembly, giving deterministic, collision-free, reversible IDs with no
runtime randomness. No WASI runtime is bundled: provide your own preferred runtime.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Why handyID

Identifiers frequently pass through human hands: labels, delivery tickets, equipment plates, and inspection logs are copied, dictated, and retyped. A single misread or transposed character can direct staff to the wrong device, order, or record.

### Why we need it

- **Handwritten field IDs are error-prone.** IoT labels, farm records, takeaway tickets,
  clothing labels, delivery slips, and inspection logs are copied by people;
  `0/O`, `1/I/l`, `2/Z`, `6/G`, `8/B`, `9/g`, and case pairs (`K/k`) are easily confused.
- **Errors stay silent.** A mistyped character can still look like a valid code; the
  mismatch surfaces only later when a device, order, or record cannot be matched.
- **Portability and offline use.** Field terminals, plugin sandboxes, and edge devices
  cannot always run a native binary or reach a database to resolve an ID.
- **Cross-platform drift.** Reimplementing ID logic per host produces incompatible
  encodings.

### Requirements

- Short (4-character default), unambiguous, case-sensitive codes.
- Deterministic, collision-free, reversible code ↔ slot mapping with no database.
- One portable WebAssembly module that runs in any WASI preview 1 runtime with the same
  JSON CLI behavior as the native binaries.
- Validation errors that report the allowed alphabet and length range for manual entry.
- Custom alphabets and length bounds (`1..32`, int64-safe) persisted with stored IDs.

### Recommended practice

- **Provisioning/labeling:** encode the slot with the component seed, print the code, and
  store the slot + seed + alphabet + length bounds.
- **Manual entry:** run `validate -trim`; on failure, display the error message with the
  allowed alphabet and length range so the operator can fix a typo.
- **Host integration:** invoke the module from shell scripts or WASI hosts and parse the
  single JSON object per call; use `slot_text` for slots above `2^53`.
- **Keep seeds per component:** devices, orders, plots, and inspections use separate
  stable seeds; a wrong-seed code decodes to another slot without error.
- **Cross-language consistency:** the same seed and format work in Go, Python,
  JavaScript/TypeScript, Java, C#, C/C++, and CLI, verified by shared golden vectors.

```bash
# Create: slot 42 with seed 42 -> {"code":"JaD3","ok":true}
wasmtime handyid-wasi.wasm encode -seed 42 -slot 42

# Manual entry later: trim surrounding whitespace and validate.
wasmtime handyid-wasi.wasm validate -seed 42 -code ' JaD3 ' -trim
# {"code":"JaD3","slot":42,"slot_text":"42","valid":true}
```

## Requirements

- A WASI preview 1 runtime such as `wasmtime`, `wasmer`, `wazero`, `WasmEdge`, or Node.js
  with `node:wasi`
- Each release supports current WASI preview 1 runtimes; older runtimes can build the
  module from source: https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-wasi-<version>/
  handyid-wasi.wasm
  README.txt
  README.md
  README.zh-CN.md
```

## Usage

The WASI module is the same CLI as the native binaries, with JSON output. Pass the module
to your WASI runtime:

```bash
wasmtime handyid-wasi.wasm encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

wasmtime handyid-wasi.wasm decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

wasmtime handyid-wasi.wasm validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

wasmtime handyid-wasi.wasm alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

wasmtime handyid-wasi.wasm normalize -code ' 57DF '
# {"code":"57DF","ok":true}
```

### Commands

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
```

### Custom alphabet and length examples

```bash
wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

wasmtime handyid-wasi.wasm encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true}

wasmtime handyid-wasi.wasm validate -seed 42 -code ' 4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}

# Decode / recover the original slot with custom alphabet and lengths
wasmtime handyid-wasi.wasm decode -seed 42 -code 3137 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code DC -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true,"slot":42,"slot_text":"42"}

wasmtime handyid-wasi.wasm decode -seed 42 -code 4R -min-length 2 -max-length 4
# {"code":"4R","ok":true,"slot":1,"slot_text":"1"}

wasmtime handyid-wasi.wasm version
# {"build_version":"v1.0.7","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

### Errors and exit codes

- `0`: success
- `1`: library/validation failure — `validate` prints `{"valid":false,"error":"invalid_code",...}`
  to stdout; other errors print `{"ok":false,"error":"...","message":"..."}` to stderr
- `2`: usage error (unknown command, bad flag, extra argument), JSON to stderr

Error codes: `invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`,
`invalid_code`, `usage`, `error`.

`decode` and `validate` emit both `slot` (JSON number) and `slot_text` (decimal string);
use `slot_text` when consuming from JavaScript for slots above 2^53.

## Features

- Go-compiled WASI preview 1 module; portable across runtimes and hosts
- Human-error-first default alphabet `3457DFHJPRTaefhjnrty` (20 chars, case-sensitive)
- Custom printable-ASCII alphabet and length bounds (`1..32`, int64-safe)
- Deterministic, reversible, collision-free core shared with all other language bindings
- JSON CLI output: `encode`, `decode`, `validate`, `alphabet`, `normalize`, `version`

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

### Optional features (off by default)

Enhanced mode: `handyid-wasi.wasm encode -seed SEED -slot 1 -enhanced`.
Cryptographic mode requires a high-entropy Structured Seed: `handyid seed generate -cryptographic`, then `handyid encode -structured-seed <seed> -slot 1`; it uses FF1/AES-256 + Cycle Walking over the exact legal-ID rank domain and leaves capacity unchanged; with that seed, slot 1 encodes to `PTPHtneHR3j3`. With a high-entropy Structured Seed and a sufficiently large domain, Cryptographic mode IDs can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, and key rotation.

### Feature examples

```bash
WASM=handyid-wasi.wasm

# Enhanced mode: checksum + no adjacent identical characters across the whole ID
wasmtime "$WASM" encode -seed "$SEED" -slot 1 -enhanced
wasmtime "$WASM" decode -seed "$SEED" -code "$CODE" -enhanced

# Suggestions (explicit, never modifies input)
wasmtime "$WASM" suggest-corrections -code "$CODE" -enhanced

# Structured Seed + optional Ed25519 signature
wasmtime "$WASM" seed generate -seed 0123456789abcdef -enhanced
wasmtime "$WASM" seed keygen
wasmtime "$WASM" seed sign -seed "$STRUCTURED" -private-key "$PRIVATE" -key-id device-key
wasmtime "$WASM" seed verify -seed "$SIGNED" -public-key "$PUBLIC"
```

Complete API documentation (GitHub): https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md

The WASI CLI is built from the same `cmd/handyid` source and adds the same feature flags and `seed` / `suggest-corrections` subcommands described in the CLI guide and [Optional Features](https://github.com/FachengG/handyid/blob/main/docs/FEATURES.md). Optional features are disabled by default; behavior is unchanged unless enabled.


## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Native CLI guide: https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md
- Language guides: [overview](https://github.com/FachengG/handyid/blob/main/bindings/README.md), [C](https://github.com/FachengG/handyid/blob/main/bindings/c/README.md), [C++](https://github.com/FachengG/handyid/blob/main/bindings/cpp/README.md), [Python](https://github.com/FachengG/handyid/blob/main/bindings/python/README.md), [JavaScript/TypeScript](https://github.com/FachengG/handyid/blob/main/bindings/js/README.md), [Java](https://github.com/FachengG/handyid/blob/main/bindings/java/README.md), [C#](https://github.com/FachengG/handyid/blob/main/bindings/csharp/README.md), [CLI](https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md), [WASI](https://github.com/FachengG/handyid/blob/main/bindings/wasi/README.md)

## License

MIT License. Copyright (c) 2026 Facheng Guo.
