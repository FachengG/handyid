# handyid CLI

**Short, unambiguous, human-friendly IDs that people can read, write, copy, and re-enter
with fewer mistakes — from any language via a JSON CLI.**

The `handyid` command-line tool is a statically linked binary compiled from the same
Go core. No runtime and no shared library are required: download the zip for your
platform, run the binary, and parse one JSON object per call.

> **Built for human-in-the-loop work:** IoT devices labeled in the field, takeaway and
> food-delivery order tickets, farm plots and equipment, clothing labels, and outdoor
> delivery, maintenance, or inspection logs often rely on handwritten or copied IDs.
> `handyid` minimizes human transcription error in these moments.

## Supported platforms

- Native binaries: macOS (darwin), Linux, Windows; amd64 (Intel) and arm64 (Apple
  Silicon / ARM)
- Each release supports major OS versions from the four years before its release date;
  older platforms can build from source: https://github.com/FachengG/handyid

## Release zip layout

```text
handyid-cli-<version>-<os>-<arch>/
  handyid-<os>-<arch>[.exe]
  README.txt
  README.md
```

## Commands

```text
handyid encode    -seed SEED -slot N [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid decode    -seed SEED -code CODE [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid validate  -seed SEED -code CODE [-trim] [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid alphabet  -seed SEED [-alphabet ALPHABET] [-min-length N] [-max-length N]
handyid normalize -code CODE
handyid version
```

Every subcommand prints one JSON object to stdout. `decode` and `validate` include both
`slot` (number) and `slot_text` (decimal string) so JavaScript callers can avoid
precision loss above 2^53.

## Examples

```bash
handyid encode -seed 42 -slot 1
# {"code":"y4PR","ok":true}

handyid encode -seed 42 -slot 42
# {"code":"JaD3","ok":true}

handyid decode -seed 42 -code y4PR
# {"code":"y4PR","ok":true,"slot":1,"slot_text":"1"}

handyid validate -seed 42 -code ' y4PR' -trim
# {"code":"y4PR","slot":1,"slot_text":"1","valid":true}

handyid alphabet -seed 42
# {"alphabet":"n7RehD3arPTFt54fyHjJ","ok":true,"seed":"42"}

handyid normalize -code ' 57DF '
# {"code":"57DF","ok":true}

handyid version
# {"build_version":"v1.0.2","format_version":1,"go_version":"go1.27.x","name":"handyid"}
```

Custom alphabet and length bounds work the same way as the Go API:

```bash
handyid alphabet -seed 42 -alphabet 0123456789ABCDEF
# {"alphabet":"46213DCBA87590EF","ok":true,"seed":"42"}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF
# {"code":"3137","ok":true}

handyid encode -seed 42 -slot 1 -min-length 2 -max-length 4
# {"code":"4R","ok":true}

handyid encode -seed 42 -slot 401 -min-length 2 -max-length 4
# {"code":"43R","ok":true}

handyid encode -seed 42 -slot 42 -alphabet 0123456789ABCDEF -min-length 2 -max-length 4
# {"code":"DC","ok":true}

handyid validate -seed 42 -code '  4R ' -trim -min-length 2 -max-length 4
# {"code":"4R","slot":1,"slot_text":"1","valid":true}
```

Invalid input examples:

```bash
handyid validate -seed 42 -code 579d
# stdout: {"code":"579d","error":"invalid_code","message":"handyid: invalid identifier code: character '9' at position 3 is not in the alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)","valid":false}
# exit: 1

handyid encode -seed 42 -slot 1 -min-length 5 -max-length 3
# stderr: {"error":"invalid_length","message":"handyid: invalid length bounds: lengths must satisfy 1 <= min <= max <= 32 (got 5..3)","ok":false}
# exit: 1
```

Exit codes: `0` success (including valid `validate`); `1` library/validation failure;
`2` usage error (unknown command, bad flag, extra argument).

Error codes: `invalid_seed`, `invalid_alphabet`, `invalid_length`, `exhausted`,
`invalid_code`, `usage`, `error`.

## Features

- Go-compiled deterministic, reversible, collision-free ID core
- Human-error-first default alphabet `3457DFHJPRTaefhjnrty` (20 chars, case-sensitive)
- Custom printable-ASCII alphabet and length bounds (`1..32`, int64-safe)
- JSON output usable from any language; no runtime dependency
- Supports `-trim` around user-entered codes; case is never folded

A wrong seed is not detected: a well-formed code from another seed decodes to a different
slot. Route codes by component context and persist seed + alphabet + length bounds with
stored IDs.

## Links

- Repository and full docs: https://github.com/FachengG/handyid
- Format specification: https://github.com/FachengG/handyid/blob/main/DESIGN.md

## License

MIT License. Copyright (c) 2026 Facheng Guo.
