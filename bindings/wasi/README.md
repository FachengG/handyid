# handyid for WASI (`wasip1/wasm`)

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes — in a portable WebAssembly module.**

This artifact is the `handyid` CLI compiled with Go for **WASI preview 1**
(`GOOS=wasip1 GOARCH=wasm`). It runs in any WASI preview 1 runtime (wasmtime, wazero,
WasmEdge, Node `node:wasi`) with no native platform binary.

The core arithmetic (SHA-256-derived alphabet shuffle and four-round Feistel permutation)
is compiled to WebAssembly, giving deterministic, collision-free, reversible IDs with no
runtime randomness. No WASI runtime is bundled: provide your own preferred runtime.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Requirements

- A WASI preview 1 runtime such as `wasmtime`, `wasmer`, `wazero`, `WasmEdge`, or Node.js
  with `node:wasi`
- Each release supports major runtimes from the four years before its release date; older
  runtimes can build the module from source: https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-wasi-<version>/
  handyid-wasi.wasm
  README.txt
  README.md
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
# {"build_version":"v1.0.2","format_version":1,"go_version":"go1.27.x","name":"handyid"}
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

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Native CLI guide: https://github.com/FachengG/handyid/blob/main/bindings/cli/README.md
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md

## License

MIT License. Copyright (c) 2026 Facheng Guo.
