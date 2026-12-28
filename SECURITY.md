# Security policy

## Reporting a vulnerability

Please report security issues privately through GitHub's private vulnerability
reporting:

<https://github.com/FachengG/handyid/security/advisories/new>

Do **not** open a public issue, pull request, or discussion for a suspected
vulnerability. Include:

- the affected version or commit and the format version;
- the affected component (Go library, C ABI, CLI, WASM, Python/JS/Java/C#/C++ binding);
- steps to reproduce or a proof of concept;
- the impact you expect and any suggested mitigation.

You will receive an acknowledgement as soon as the report is reviewed. Valid reports
are triaged, fixed, and coordinated for disclosure; credit is given when appropriate and
requested.

## Supported versions

<table align="center">
  <thead>
    <tr>
      <th align="center">Version</th>
      <th align="center">Supported</th>
      <th align="center">Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>1.0.x</code></td>
      <td align="center">Yes</td>
      <td align="center">Format v1 is frozen; the current public release line.</td>
    </tr>
    <tr>
      <td align="center"><code>&lt; 1.0.0</code></td>
      <td align="center">No</td>
      <td align="center">No earlier public releases.</td>
    </tr>
  </tbody>
</table>

Format v1 (`FormatVersion == 1`) is a frozen persisted-data format. Security fixes that
would change generated codes, the alphabet, the length bounds, the seed derivation, or
the golden vectors cannot be applied in place; such a change would require a new format
version and a migration path while keeping v1 decoding available. Security issues in
bindings, input handling, buffer handling, or documentation can be fixed within 1.0.x
without changing the format.

## Security model

`handyid` is a deterministic identifier system. Its security properties depend on
whether `cryptographic=true` is enabled: without it, the construction is not
cryptographic; with it, the optional Cryptographic mode adds a keyed FF1/AES-256
permutation under a high-entropy Structured Seed, with the limits described below.

### When `cryptographic=true` is not enabled: not cryptographic secrets

- Without `cryptographic=true`, anyone who knows the seed and configured alphabet can
  enumerate every code and decode every code. Possession of a code must not be treated
  as authorization; enforce authorization separately.
- Do not use codes generated without `cryptographic=true` as authentication tokens,
  password-reset tokens, authorization capabilities, session identifiers, API keys, or
  any token that must resist an active attacker.
- The default encoding uses SHA-256 only to derive deterministic shuffle and round
  parameters. The seed is a namespace parameter for that construction, not a secret
  key; without `cryptographic=true` the construction is not a MAC, signature, encryption
  scheme, or password hash, and does not claim cryptographic unpredictability.

### Optional Cryptographic mode and token-style identifiers

The opt-in Cryptographic mode (`Cryptographic: true` / `{"cryptographic":true}` /
`-cryptographic`) replaces the default permutation on the exact legal-ID rank domain
with NIST SP 800-38G FF1 (AES-256, 10 rounds, binary radix, length `n = ceil(log2 N)`)
plus Cycle Walking. Its dedicated 32-byte PRP key is derived with HKDF-SHA-256 from a
Structured Seed's 128-bit CSPRNG Master Seed and the canonical configuration digest;
plain legacy seeds and migrated legacy seeds are rejected with
`cryptographic_seed_required`. Minimum enclosing domain is `2^n >= 1,000,000` (NIST SP
800-38G Rev.1 2pd draft); smaller domains return `cryptographic_domain` with no
fallback to the previous permutation.

When Cryptographic mode is enabled with a high-entropy Structured Seed and a
sufficiently large ID domain, IDs are keyed pseudorandom identifiers: without the Master
Seed an attacker cannot practically predict or forge unobserved IDs within the security
bounds allowed by the domain size and observation/query volume. In that configuration
handyID can be used for token-style opaque identifiers (for example access references,
invitation codes, or one-time references) when the application also implements its own
authorization, expiry/revocation, replay handling, transport protection, and key
rotation. Token suitability is a property of the chosen configuration, not of every
handyID ID.

Limits: FF1 is a standardized primitive, but Cycle Walking plus rank/unrank plus the
HandyID layers is not an NIST-certified whole construction; the code should be
security-reviewed before relying on it in high-assurance adversarial settings. The mode
does not enlarge the ID domain: the default 4-character segment still has only 160,000
values and the default 4–12 domain has about 52 bits, so short IDs remain weak or
enumerable for token use — choose longer lengths, a larger custom alphabet, or both for
higher-value tokens. It does not hide mappings already observed by an attacker, does not
prevent chosen-slot queries against an application endpoint, is deterministic (the same
seed and slot always produce the same ID, with no per-token randomness, expiry, or
revocation built in), and fails completely if the Master Seed or derived PRP key leaks.
Predictability limits are bounded by the domain size and observation/query volume
(birthday-type bounds), not just key length. IDs remain identifiers: enforce
authorization separately, and do not treat a PRP as a replacement for password hashing,
MACs, digital signatures, or secure credential storage.

### Wrong-seed and cross-seed behavior

Seeds are namespaces, not authenticated bindings. For the same alphabet, every seed
shuffles the same characters, so a syntactically valid code minted under another seed
passes format validation and decodes deterministically to a **different slot** rather than
failing; format and checksum validation alone do not establish seed provenance. Callers
that handle multiple seeds must route codes by a stable component prefix or request
context before decoding.

If the application's trust model must reject codes minted for another component/seed,
enable the optional short producer signature (ID tag) and verify with a **distinct
producer key per seed/component** (or derive per-component keys from your secret/seed
material): wrong-key or tampered tags fail with `id_signature_verification_failed`. The
checksum is seed-independent, and sharing one producer key across seeds still verifies a
wrong-seed code and decodes it to another slot, so isolate keys per seed/component. The
default 4-character tag (~17.3 bits at base 20) is a lightweight online check with strict
attempt limits; safe offline verification needs at least 128 bits of tag entropy (30
characters at base 20) or Ed25519-signed Structured Seeds verified with a trusted public
key for seed provenance. The producer signature authenticates the unid under its key and
is not a substitute for authorization. See [README](README.md#wrong-seed-codes-and-how-to-reject-them)
and [Optional Features](docs/FEATURES.md#short-producer-signature-id-tag-opt-in-online-verification).

### Default encoding has no checksum; optional features exist

In the default Basic configuration (all optional features disabled, including
`cryptographic=true`), the encoding contains no checksum or check digit. Replacing a character with another allowed character produces
another valid code and a different slot; malformed lengths, invalid characters, and wrong
case are rejected, but allowed-character transcription errors and cross-seed codes are
not rejected by default decoding. Callers should confirm decoded slots against domain
records and must not rely on decode errors for tamper detection. The optional short
producer signature (see above) provides a per-component code-provenance check.

Optional features are opt-in and disabled by default: a radix-20 Damm-style checksum
(optionally enabled alone or as part of `Enhanced`) detects accidental single-character
substitutions and adjacent transpositions; Readability Optimization restricts output
space with reversible constrained encoding; Structured Seeds add a 128-bit Master Seed,
HKDF-SHA-256 derivation, canonical configuration and SHA-256 integrity; optional Ed25519
signatures provide public-key provenance verification; the optional short producer
signature with a per-component producer key rejects wrong-key or tampered tags. Checksum is
seed-independent and does not validate the seed, and none of these features is encryption
or authentication of real-world identity.

### Human-factors and case sensitivity

IoT field labels, farm records, takeaway order tickets, and outdoor delivery, inspection,
and repair work still often rely on handwritten identifiers. Human transcription error is
the primary design concern, but the mitigations are usability features, not security
controls. The default alphabet is case-sensitive and excludes look-alike glyphs and
pairs (`0/O/o`, `1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, and
`K/k`). `Normalize` trims surrounding Unicode whitespace only and never folds case. For
manual entry, invalid-code errors include the allowed alphabet so users can spot a
misread character; this is usability behavior, not a security control.

### Input handling

- Code length is checked (`4..12`) before arithmetic, so decoding work is bounded.
- Custom alphabet validation accepts only printable ASCII (`0x21..0x7E`), rejects
  duplicates and alphabets with fewer than two unique characters, and rejects any
  alphabet whose 4..12 slot capacity does not fit in `int64` (base 37 maximum; base 38
  is rejected). Capacity is always computed from the alphabet (`CapacityForAlphabet` /
  `handyid_total_slots_for_alphabet`), never supplied by the caller, and includes
  explicit overflow guards. The default `TotalSlots` is computed once at package
  initialization from `BaseAlphabet` and the length bounds; `BasicTotalSlots` is a
  compile-time `int64` constant equal to `4311578947360000` whose equality with
  `TotalSlots` is enforced by tests. The C header deliberately has no
  `HANDYID_TOTAL_SLOTS` macro that could drift.
- `DecodeSlot` uses defensive overflow checks and returns `ErrInvalidCode` rather than
  wrapping or panicking. Invalid-code failures in decoding and code validation expose a
  `*CodeError` with non-secret metadata: the failing stage (`Kind`), 1-based byte
  `Position`, offending
  `Character` byte, decoded `CharacterRune` (the UTF-8 rune at `Position`, or `0` when
  unavailable or invalid), configured alphabet, length bounds, and checksum version.
  Validation stops at the first failure in the order length, character, checksum, then
  readability; readability violations also fill `Position`/`Character`/`CharacterRune`.
  Encode-path exhausted errors (`EncodeSlot`, `EncodeSlotBig`, `Encode`,
  `EncodeWithAlphabet`, `EncodeWithOptions`, `SignSlot`, and `SignSlotBig`) return a `*CodeError` with
  `Kind` exhausted wrapping `ErrExhausted`; `errors.Is` matches `ErrExhausted` but not
  `ErrInvalidCode`, while decode-path exhausted errors match both. Legacy error text
  and sentinel matches are preserved; errors never include seeds, master material,
  signing keys, or private keys.
- `Normalize` is linear in caller-supplied input; applications accepting untrusted large
  inputs should bound raw input size before normalization.
- **Seeds are used verbatim and are not sanitized beyond validation.** Plain and
  structured seeds are distinct: plain seeds must contain a non-whitespace character and
  are not trimmed or case-folded (`NormalizeSeed` only exposes `TrimSpace` as a separate
  helper; `ValidatePlainSeed`/`NewPlainChecked` reject leading/trailing whitespace and
  structured-shaped values with errors wrapping `ErrSeedWhitespace` or
  `ErrPlainSeedRequired` and actionable hints; test them with `errors.Is`, and
  `NewPlainChecked` propagates them unchanged). Structured-shaped seeds (second
  dot-separated field starting with `HIDSEED`) are parsed as Structured Seeds, not plain
  seeds (`HIDSEED1ABC` without the dot structure is an ordinary plain seed).
  `GeneratePlainSeed` / `generate_plain_seed` / `generatePlainSeed` /
  `seed generate-plain` produce 32 lowercase hex characters from 16 OS-random bytes to
  randomize a Basic namespace/permutation; the value is not a secret key and cannot
  enable Cryptographic mode, which requires a high-entropy Structured Seed. Do not log
  seeds or treat plain seeds as credentials.
  `ValidateSeed` / `handyid_validate_seed` / `validate_seed` / `validateSeed` is only a
  usability/parse check: it accepts a non-blank plain seed used verbatim or a valid
  Structured Seed and rejects blank input or malformed structured-shaped values; it does
  not trim/fold case, check seed strength, or verify Ed25519 signatures. `InspectSeed`
  returns `SeedInfo` diagnostic metadata without seed material: `PlainReady` is true
  exactly when the seed is a valid legacy seed without surrounding whitespace (the
  recommended predicate before `NewPlainChecked`), while a surrounding-whitespace plain
  seed reports `Valid=true`, `NeedsTrim=true`, and `PlainReady=false`. `SeedInfo.Valid`
  and `HasEd25519Signature` report structure and signature-block presence only;
  `InspectSeed` does **not** verify Ed25519 signatures, so a tampered signed seed can
  still report `Valid=true` and `HasEd25519Signature=true`. Use
  `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` with a trusted
  public key for provenance; neither `ValidateSeed` nor `InspectSeed` is a security
  boundary.
- The C ABI is stateless, uses caller-provided buffers with explicit length checks, and
  retains no Go pointers across calls. Bindings reject embedded NUL where their string
  types require it.
- `Generator` and `Validator` are immutable after construction and safe for concurrent
  use.

### Dependencies and artifacts

- The Go module uses only the Go standard library (Go 1.18+ in `go.mod`); there are no
  third-party dependencies to audit.
- Artifacts are built from the repository source by `scripts/build-dist.sh` and
  published by GitHub Actions; `dist/` is a gitignored build output, not checked-in
  binaries. Each build writes `dist/SHA256SUMS`; verify checksums and build from source
  when you need an independently produced binary.
- The CI workflow builds and uploads artifacts for Linux (amd64, plus a dedicated
  linux/arm64 shared-library cross-build) and macOS (arm64, with an amd64/Intel slice
  where the toolchain supports the cross-build), and cross-compiles CLI binaries for
  darwin, linux, and windows on amd64 and arm64. Windows shared libraries are built by
  running the script on Windows; they are not produced by default CI.

### Least-privilege language bindings

The JavaScript/TypeScript, Python, and C# wrappers intentionally avoid capabilities
that are unnecessary for deterministic ID computation. This keeps each binding's
attack surface small, reduces vulnerability exposure, and avoids false-positive
capability alerts from package security scanners (for example Socket.dev):

- **JavaScript/TypeScript (WASM):** `handyid.mjs` performs no network access (no
  `fetch`, XHR, or socket APIs). Browsers pass `wasmBytes` loaded by the application's
  own asset pipeline; Node.js reads the bundled WASM with `node:fs/promises`. The
  library itself cannot download code or exfiltrate data.
- **JavaScript/TypeScript lite validator (`handyid/validate`):** pure synchronous ESM
  with no WASM or dependencies. It duplicates a frozen subset of the format-v1 contract
  (the default 20-character alphabet, the checksum v1 table and rules, readability
  consecutive-repeat semantics aligned with the main binding, and Enhanced defaults/bounds)
  to validate codes without loading the full core. Exports `ALPHABET`, `CHECKSUM_VERSION`,
  and length constants `MIN_LENGTH`/`MAX_LENGTH` (4/12),
  `BASIC_MIN_LENGTH`/`BASIC_MAX_LENGTH` (aliases), and
  `ENHANCED_MIN_LENGTH`/`ENHANCED_MAX_LENGTH` (4/16). Readability mirrors the main
  binding: readability is enabled only by `readability: true` (or `enhanced: true`);
  `maxConsecutiveSame` defaults to 2, 0 selects 2, 1 forbids adjacent repeats, and
  readability-only sub-options are ignored when readability is disabled; Enhanced fixes
  checksum v1 plus no adjacent identical characters across the whole final ID at default
  total 4..16. `validateCode`/`validateEnhancedCode` never trim and throw `TypeError` for
  non-string codes; the `validate*Normalized` and `valid*Normalized` variants trim
  surrounding whitespace with `normalizeCode` first (case preserved). All boolean
  `valid*` functions return `false` for non-string code values and for code-validation
  failures; configuration/unsupported-option errors still throw. `ValidationError` (and
  its frozen `.details`) reports `position` as a 1-based byte position, `character` as the
  offending raw byte, `characterRune` as the decoded Unicode character at that byte
  (falling back to the raw byte character when the bytes are not valid UTF-8),
  `minLength`/`maxLength`, and `checksumVersion` for checksum failures. `normalizeCode`
  uses Go `strings.TrimSpace` semantics (trims U+0085, not U+FEFF), which differs from
  JavaScript `String.prototype.trim()` (trims U+FEFF, not U+0085). It supports only the
  default alphabet without custom alphabets, Cryptographic mode, producer signatures,
  Ed25519/structured-seed parsing, occurrence limits, forbidden patterns, or
  checksum-boundary checks; unsupported options throw `ValidationError` with code
  `unsupported_lite_option` (readability-only limits/patterns are checked only when
  readability is enabled). Its tests compare results with the main WASM binding. The
  duplicated table/alphabet must stay in sync with the core and tests/golden vectors; any
  checksum version or format change requires updating the lite copy (or rejecting that
  version), and it must not be used as a substitute for full verification in
  security-sensitive paths. It holds no secrets.
- **Python:** `handyid.py` does not import `platform`, spawn shells, or execute code
  dynamically. OS and architecture detection use `sys.platform`, `os.uname()`, and
  environment fallbacks only, and the native library is loaded through
  `ctypes.CDLL`. This avoids shell-access capability and reduces the wrapper's
  vulnerability surface.
- **C#:** `HandyID.cs` avoids `System.Reflection` and custom `DllImport` resolvers,
  so the binding performs no dynamic code execution or runtime assembly metadata
  access. P/Invoke relies on the standard .NET native-library search paths, keeping
  the attack surface minimal.

### Short producer signature tag (opt-in)

`Options.Signature` enables a short HMAC-SHA-256 hash-ring tag (default 4
characters over the configured alphabet) that can be laid out as
`unid + sign`, `unid + checksum + sign` (default `after_checksum`), or
`unid + sign + checksum` (`before_checksum`). Both checksum and signature are
computed from the `unid` part only and are independent of each other and of
placement. The layout is stored in Structured Seed `features.signature`
(`enabled`, `length`, `placement`) so decoding can recover it; the field is
omitted when disabled, preserving old canonical bytes/digests and parsing old
seeds unchanged. Signing keys are never stored in Options or Structured Seeds.

Tag selection uses exact DP rank/unrank over the valid suffix strings for the
configured layout/prefix (including a fixed trailing checksum for
`before_checksum`), skipping invalid positions algorithmically rather than by
brute force. Verification recomputes the same deterministic bucket -> rank ->
unrank mapping from the shared key and `unid`; no database or stored offset is
needed. If the configured rules leave zero valid suffixes, `ErrIDSignatureExhausted`
is returned.

This is an **online, rate-limited authenticator**, not a full signature: the tag
space is bounded by `base^length` (for base 20 and length 4, at most 160,000
values, about 17.3 bits; 3 characters is about 13.0 bits), cannot be verified
with only a public key, and is not resistant to offline brute force. Use a distinct
producer key per seed/component: the tag authenticates `unid` under the producer key, not
the seed, so a key shared across seeds still verifies a wrong-seed code and decodes it to
another slot. The default 4-character tag is only a lightweight **source/provenance
check** for online verification; defending against attacks is a separate
rate-limiting/banning and key-management topic.

Tag entropy is at most `min(256, log2(C)) <= min(256, length * log2(base))`
bits (`C` is the count of readability-valid suffixes; constraints can reduce it
slightly). For **safe offline verification with adequate brute-force
complexity**, require at least 128 bits: `length >= ceil(128 / log2(base))`.
With the default base-20 alphabet this is 30 characters (`20^30 ≈ 2^129.7`; 29
characters is ~125.3 bits, below 128); base 32 requires 26; base 64 requires 22.
Deployments must use a high-entropy shared key (at least 16 bytes, 32
recommended), reject/ban clients after a small number of failed verification
attempts (for example 10), and use full Ed25519 or another full signature scheme
when offline public-key verification is required.

### Ed25519 provenance and trust-anchor storage

- **What a signature proves:** an Ed25519 signature on a Structured Seed proves
  integrity and provenance *relative to the trusted public key used to verify it*. It
  detects accidental corruption, truncation, and modifications, and it rejects seeds
  signed by any other key when the verifier holds the expected public key out-of-band.
  A valid signature does not encrypt the seed, does not hide its Master Seed, and does
  not prove real-world identity.
- **Trust anchor must be obtained independently.** Provision the expected Ed25519 public
  key through an independent channel — compiled into the application, a separate
  configuration/trust store, OS keystore, or pinned key directory — and ideally pin the
  expected Key ID (`ParseVerifiedStructuredSeed(..., expectedKeyID)`) as well as the key.
  A Key ID or public key embedded alongside the seed is untrusted data and is not
  authentication.
- **Same-store replacement threat model:** if the public key (trust anchor) is stored in
  the same mutable database, file, or record as the Structured Seed and an attacker can
  replace both, local verification cannot detect substitution: the attacker generates
  their own keypair and seed, self-signs, and stores both, and verification succeeds
  against the attacker-supplied key. Signatures protect against corruption and
  unauthorized modification only when the verifier's public key is anchored outside the
  attacker-controlled store. When substitution matters, store the trust anchor
  separately or provision it out-of-band and treat seeds copied from a shared store as
  untrusted input until verified.
- **Strict verification helpers:** `ParseAndVerifyStructuredSeed` historically returns
  `err == nil` for unsigned seeds with an explicit `unsigned` state; callers should
  check `verification.OK()` / `verification.RequireValid()` or use the strict
  `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)`, which requires a
  valid signature (`ErrSignatureNotPresent` for unsigned seeds) and rejects Key ID
  mismatches (`ErrSignatureKeyIDMismatch`). One or more expected Key IDs match any of
  them (supporting key rotation); no expected Key ID skips Key ID comparison, while an
  explicit `""` matches only an empty bound Key ID. A missing trusted key returns
  `ErrTrustedPublicKeyRequired`, a malformed key `ErrInvalidPublicKey`, and wrong-key or
  invalid signatures wrap `ErrSignatureVerificationFailed` with verification state and
  reason detail. Non-structured input to `ParseStructuredSeed` matches both
  `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`.
- **Signed-seed issuance helpers:** `GenerateSignedStructuredSeedWithKey` rejects an
  empty Key ID with `ErrEmptySignatureKeyID`, while `SignEd25519` still accepts one for
  backward compatibility (a non-empty Key ID is recommended).
  `GenerateSignedStructuredSeedString` generates, signs, and encodes a seed with a fresh
  key pair and clears its temporary private key before returning;
  `GenerateSignedStructuredSeed` returns caller-owned private key bytes that the caller
  must clear after use. Neither helper changes ID format or capacity. `InspectSeed` and
  `ValidateSeed` never verify Ed25519 signatures (see "Input handling").
- **Seed encoding distinct from producer tags:** the Ed25519 seed signature
  (`StructuredSeed.HasSignature`/`VerifySignature`) is separate from the optional short
  producer signature ID tag (`Options.Signature`), which is a symmetric online/rate-
  limited source check, not a public-key signature.

### Accepted tradeoffs

- The Fisher–Yates shuffle uses `next mod (i+1)` on a 64-bit SHA-256 output, which has a
  slight statistical bias. It is accepted because it does not affect determinism,
  uniqueness, the bijection property, or reversibility. See `DESIGN.md`.
- The seed and a custom alphabet are part of the deployed format; callers must protect
  them according to their own threat model and persist them with stored identifiers.

## Out of scope

- Misuse of codes generated without `cryptographic=true` as secrets or authorization credentials; exposing the Master Seed or derived PRP key.
- Application-level issues such as storing seeds in files or logs where an attacker can
  read them, missing domain lookup after decoding, or mixing seeds without prefixes.
- Denial of service caused by callers feeding unbounded input to `Normalize` without
  bounding it first.
- Compromised build environments or tampered artifacts whose digests do not match
  `dist/SHA256SUMS` or a trusted build.
- Vulnerabilities in third-party runtimes (Go toolchain, Node.js, Python, JDK, .NET, C/C++
  compilers) themselves; report those to their maintainers.

## Disclosure

Please allow time for a fix and coordinated disclosure before publishing details. Once a
fix is available, the advisory and release notes will describe the impact and any
workarounds.

## Optional features, Structured Seeds and Ed25519

- **Single public format V1.** Optional features are disabled by default; legacy seeds, APIs, and IDs are unchanged when disabled.
- **Checksum feature (including Enhanced)** detects accidental single-character substitutions and adjacent transpositions. It is not authentication, encryption, seed validation, or proof of record existence; two-character errors are not guaranteed to be detected.
- **Readability Optimization** uses reversible constrained rank/unrank encoding and never post-edits characters. Exact capacity is exposed; rules may reduce capacity.
- **Candidate corrections** are explicit only, never modify input, and never choose among ambiguous candidates.
- **Structured Seed Master Seed** is exactly 128 bits of CSPRNG material (or caller-supplied 128-bit material). It is sensitive: structured seed strings are not encrypted and anyone holding one can read/use the Master Seed and configuration. Never log seeds, master material, private keys, or `legacy_seed_material`; `InspectJSON` redacts sensitive fields.
- **HKDF-SHA-256** domain-separated derivation converts the 16-byte Master Seed into a 32-byte encoding seed for new Structured Seeds. Explicit legacy migration preserves original legacy seed bytes separately for exact V1 compatibility.
- **SHA-256 integrity digest** covers the canonical core (`master.HIDSEED1.config`). It detects accidental corruption only; unkeyed SHA-256 is not authentication and can be recomputed by an attacker.
- **Optional Ed25519 signature** (disabled by default, independent of Enhanced) provides public-key provenance verification for Structured Seeds. Private keys are never stored in seeds/logs/errors; public keys must be obtained through an independently trusted channel. A matching Key ID or an embedded/unverified key is not trust. Verification states are explicit and invalid/unsupported signatures are never silently downgraded. Valid signatures do not encrypt the seed or prove real-world identity.
- **No HMAC Authentication Tag, no extra authenticating ID characters, no ID length increase for anti-forgery.** Signing does not alter IDs, length, or capacity.
- **Capacity overflow** is limited to two int64 halves (positive signed 128-bit range `0..2^127-1`); larger configurations fail explicitly with `capacity_overflow` rather than truncating.
- **Local-only**: profiles, seed generation, HKDF, hashing, and Ed25519 signing/verification run locally with standard library primitives; no server, KMS, Vault, cloud service, or database is required.
