# Testing audit and quality improvements

Baseline audit of the existing test suite, binding checks, CI, and release
packaging. This document records evidence-backed coverage and the gaps addressed
or intentionally deferred.

| Area | Existing evidence | Covered | Gaps found / action |
| --- | --- | --- | --- |
| Core format v1 bijection | `tests/vectors_test.go`, `tests/property_test.go` `TestExhaustiveSmallConfigAllSlots`, `tests/reference_test.go` | Golden vectors, small-domain complete enumeration, independent reference implementation | No gap; kept unchanged |
| Optional features / combinations | `internal/handyid/features_test.go` (checksum full enumeration, readability small alphabets, compressed/general DP parity), `tests/features_test.go`, `tests/cryptographic_test.go`, `tests/enhanced_profile_test.go`, `tests/adjacent_rule_test.go` | Checksum, readability, Enhanced, cryptographic, structured seeds, corrections, profiles, collisions | No major gap; existing tests retained |
| Seed / signature negative tests | `tests/structured_seed_test.go`, `tests/signature_test.go`, `tests/boundaries_test.go`, `internal/handyid/producer_signature_test.go`, `internal/handyid/backward_compat_test.go` | Malformed seeds, digest tampering, signature tampering, backward compatibility of old canonical config | Added fuzz targets for parser/options/signed verification |
| Standard crypto vectors | `internal/handyid/crypto_test.go` (`TestFF1NISTVectors`), `internal/handyid/features_test.go` (`TestHKDFSHA256RFC5869Vector`), `tests/signature_test.go` (RFC 8032 Ed25519 vectors via stdlib) | FF1, HKDF, Ed25519 wrappers | No gap; no new crypto code |
| Cross-language bindings | `scripts/test-bindings.sh` running Python, JS/WASM, WASI, TypeScript, C, C++, Java, C#; each reads `testdata/format_v1_vectors.json` | Golden vectors, large slot text / JS BigInt, error mapping, concurrency where implemented | C# was skipped in PR CI (`ci.yml` lacked `dotnet`); added `actions/setup-dotnet` to `ci.yml` |
| CLI protocol | `cmd/handyid/*_test.go` | Encode/decode/validate, errors, structured seeds, cryptographic, signature layouts | Added structured-seed signature layout round-trip test and `TestCLICommandHelpDiscoverability` (top-level/command/seed help, examples, exit codes) |
| CLI discoverability | `cmd/handyid/main.go` usage/help | Commands, JSON output, exit codes | Added `handyid help [command]`, `<command> -h/--help`, seed subcommand help, examples; no interactive prompts |
| Release CLI platform matrix | `scripts/build-dist.sh`, `scripts/package_release.py` | Previously packaged 6 CLI targets (darwin/linux/windows amd64+arm64) | Expanded default CLI targets to 15 OS/CPU combinations (amd64/arm64 only) and made `package_release.py` fail if any `BUILD-INFO.txt` `cli_targets` binary is missing |
| Concurrency / race | `internal/handyid/handyid_test.go` `TestConcurrentUse`, `crypto_test.go` `TestCryptoConcurrentAndDeterministic`, `features_test.go` | Shared instance and concurrent configurations | Covered; CI runs `go test -race` |
| Fuzz | `tests/fuzz_test.go` `FuzzEncodeDecodeRoundTrip`, `FuzzDecodeSlot` | Basic encode/decode and malformed code | Added `FuzzStructuredSeedParse`, `FuzzFeatureSettingsJSON`, `FuzzSignedIDVerify`; scheduled deep fuzz workflow `fuzz.yml` |
| Release artifact install | Release workflow only built artifacts; `scripts/test-bindings.sh` tested source tree/dist | Source/direct artifact parity | Added `scripts/test-artifacts.sh`: packs and extracts npm tarball, extracts Python wheel, and smoke-tests Java jar from a clean temp directory outside the repo; runs in CI and release verify |
| C ABI / FFI memory safety | `bindings/c/example.c`, `bindings/cpp/test_vectors.cpp`; `scripts/test-bindings.sh` compiles links and runs them | Happy-path ABI and golden vectors | Null/out-buffer ASan coverage deferred; requires dedicated sanitizer job/toolchain |
| Benchmarks | `tests/benchmark_test.go`, `make bench` | Core, parallel, enhanced, cryptographic | Not a hard CI gate (intentionally avoided flaky absolute thresholds) |

## Test layers and commands

- **Fast/PR:** `make test`, `make race`, `./scripts/test-bindings.sh`.
- **Artifact acceptance:** `make test-artifacts` (requires built `dist/wasm` and native library).
- **Fuzz smoke:** `make fuzz` (short targets); scheduled deep fuzz runs in `.github/workflows/fuzz.yml`.
- **Benchmarks:** `make bench` (information only).
