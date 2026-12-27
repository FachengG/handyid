# Optional Features, Configuration & Operations

handyID has **one public encoding format: V1**. All capabilities are optional features, disabled by default, and never silently activated.

## Quick start: enable Enhanced with one switch

Enhanced is intentionally easy to turn on — it is a single explicit switch over V1:

- Go: `handyid.NewWithOptions(seed, handyid.Options{Enhanced: true})` (or `handyid.EnhancedOptions()`)
- JSON feature settings: `{"enhanced":true}`
- CLI: `handyid encode -seed SEED -slot 1 -enhanced`
- Python: `FeatureGenerator(seed, enhanced=True)`; JS: `encodeWithFeatures(seed, 1, undefined, {enhanced: true})`; C/C++: settings `{"enhanced":true}`; Java/C#: `ENHANCED_SETTINGS` / `EnhancedSettings`

One `enhanced=true` automatically enables the checksum character and the whole-ID no-adjacent-identical-character rule (total length 4–16), without enabling Ed25519 or requiring any other flag. Default remains `enhanced=false` (Basic V1).

Seed choice: use a high-entropy secret Master Seed when outputs must be unpredictable; if secrecy is not required, a familiar, memorable legacy seed is fine. Ids remain deterministic regardless.

## Optional Cryptographic mode (`cryptographic=true`)

Cryptographic mode keeps the existing external layout, alphabet, length segments, checksum, readability, Structured Seed, and signature behavior; it replaces only the slot-to-legal-ID permutation:

- Encoding: `slot - 1` is the zero-based legal-ID rank; `Rank_C` / `Unrank_C` cover the exact legal ID set (including checksum and readability boundary constraints). NIST SP 800-38G FF1 (AES-256, 10 rounds, radix=2, length `n = ceil(log2(N))`) permutes `[0, 2^n-1]`; Cycle Walking restricts the result to `[0, N-1]`.
- Decoding: validate length/alphabet/checksum/readability -> `Rank_C` -> inverse FF1 Cycle Walking -> recover `slot = rank + 1`.
- Key: HKDF-SHA-256 derives a 32-byte AES-256 key from the Structured Seed's 128-bit Master Seed; salt=`handyid-cryptographic-prp-v1`, info=`handyid-v1-ff1-cyclewalk-v1` + `0x00` + SHA-256 of the canonical Structured Seed config; fixed tweak=`handyid-v1-cryptographic-prp:ff1-cyclewalk-v1`. It does not reuse the encoding seed or the Ed25519 signing key.
- Requirement: a high-entropy Structured Seed (`GenerateStructuredSeed` / `StructureSeed` with a 128-bit Master Seed). Plain legacy seeds and `MigrateLegacySeed` seeds return `cryptographic_seed_required`.
- Minimum domain: NIST SP 800-38G Rev.1 2pd (public draft) requires `2^n >= 1,000,000`; smaller domains return `cryptographic_domain` explicitly. Default Basic 4–12 has `N = 4,311,578,947,360,000`, `n = 52`; Enhanced 4–16 has `n = 64`; a 4-character-only 160,000 domain is rejected. There is no silent fallback to the previous permutation.
- Capacity is unchanged: Cryptographic mode changes only the permutation; `TotalSlots` / `CapacityForOptions*` stay the same. Output lengths are no longer shortest-first: slots are permuted across the entire legal-ID rank domain, so an ID can use any allowed length and is predominantly at the configured maximum (default 4–12: about 95% of ranks are in the 12-character segment). It composes independently with checksum, readability, Enhanced, candidate correction, and Ed25519. Structured Seed `features.cryptographic` is `{"enabled":true,"suite":"ff1-cyclewalk-v1"}` and is omitted entirely when disabled so legacy canonical bytes stay identical; unknown suites return `unsupported_cryptographic_suite`.
- APIs: Go `Options{Cryptographic:true}` / `handyid.CryptographicOptions()`, `Format.Cryptographic*`; JSON settings `{"cryptographic":true}`; CLI `-cryptographic`; Python `cryptographic=True`; JS `{ cryptographic: true }`; C/C++/Java/C# settings JSON / `CRYPTOGRAPHIC_SETTINGS` / `CryptographicSettings`. Profile JSON adds optional `"cryptographic": true` (the profile `seed` must be a Structured Seed string).
- Example: Go generates a Structured Seed with `handyid.GenerateStructuredSeed(handyid.Options{Cryptographic:true})` (or `StructureSeed`), then uses `NewWithOptions(structuredString, handyid.Options{})` or `structured.Generator()`; CLI `handyid seed generate -cryptographic`, then `handyid encode -structured-seed <seed> -slot 42`.
- Security boundary and token use: FF1 is a standard cryptographic primitive, but the Cycle Walking/Rank/Unrank composition and the whole HandyID construction are not NIST-certified. With a high-entropy Structured Seed and a sufficiently large domain, IDs are keyed pseudorandom identifiers and can be used as opaque token-style identifiers when the application also implements authorization, expiry/revocation, replay handling, transport protection, and key rotation. The PRP does not enlarge the ID domain (short IDs remain weak or enumerable), does not protect already-observed mappings, does not prevent chosen-slot queries, is deterministic (no per-token randomness), and seed/key leakage exposes every mapping; IDs still require separate authorization and are not a substitute for password hashing, MACs, signatures, or credential storage. All existing golden vectors stay unchanged.

## Profiles

| Profile | How to select | Default total ID length | Checksum | Adjacent restriction |
|---|---|---|---|---|
| Basic | zero `Options{}` (default) | 4–12 | off | off |
| Enhanced | `Options{Enhanced: true}` / `-enhanced` / `{"enhanced":true}` | 4–16 | on (1 char) | no two identical adjacent characters across the entire final ID, including checksum boundary |
| Custom | explicit feature options | defaults 4–12 | per option | per option |

Enhanced is a fixed preset over V1: it is equivalent to enabling checksum v1 and Readability with `max_consecutive_same=1, check_checksum_boundary=true`. Contradictory Enhanced settings (checksum disabled, repeats allowed, min length < 2, max > 16) return `invalid_enhanced_profile` / `invalid_length`. Enhanced does not enable Ed25519.

Capacity values (default alphabet, 20 chars):

- Plain V1 4–12 total: `4,311,578,947,360,000`
- Checksum feature 4–12 total (data width 3–11): `215,578,947,368,000`
- Checksum 4–16 total: `34,492,631,578,947,368,000`
- Enhanced 4–16 (checksum + no adjacent equality): `16,024,522,975,128,986,079`

## Capacity representation (> int64)

When capacity fits int64, use one int64 (`High == 0`, `Low >= 0`). When it exceeds int64, capacity is assembled from **two int64 halves**:

`value = High * 2^64 + uint64(Low)` (signed `Low` carries the two's-complement low 64 bits).

The temporary limit is two int64 halves, non-negative range `0..2^127-1`; larger configurations return `capacity_overflow` (`ErrCapacityOverflow`). APIs:

- Go: `Int128{High, Low}`, `CapacityForOptions128`, `CapacityForOptionsBig`; `CapacityForOptions` returns `ErrCapacityOverflow` when the value does not fit int64.
- C: `handyid_capacity_for_options(... long long* total_out)` for int64 values; `handyid_capacity_for_options_128(... long long* high_out, long long* low_out)` for two-int64 values.
- Python: `capacity_for_options(...)` and `FeatureGenerator.total_slots()` return a Python `int` reconstructed from the two int64 halves.
- JS: `capacityForOptions(...)` returns a `BigInt` reconstructed from the two int64 halves.
- C++: `capacityForOptions128(...)` returns `handyid::Int128{high, low}` (`capacityForOptions` remains int64-only).
- Java: `capacityForOptions128(...)` returns `long[] {high, low}` (existing `capacityForOptions` remains int64-only).
- C#: `CapacityForOptions128(...)` returns `HandyId.Int128(High, Low)` with `FitsInt64`, `ToBigInteger()`, `ToString()` (existing `CapacityForOptions` remains int64-only).

## Checksum feature (also part of Enhanced)

- Alphabet size 20 only; other sizes return `unsupported_checksum_base`.
- Algorithm version 1: Damm-style symbol over a fixed 20×20 totally anti-symmetric quasigroup table (order 4 × order 5 product). Each row/column is a permutation of 0..19, diagonal is 0, and `Q[Q[c][x]][y] != Q[Q[c][y]][x]` for all `c`, `x != y`.
- Initial state is bound to total code length: `initial = totalLength % 20`.
- Data symbols are mapped through the configured **raw** alphabet order (not shuffled); checksum does not depend on seed. Seed mismatch is therefore not detected by checksum.
- Encode: append one checksum character; total data width = total length − 1. Decode verifies checksum before data inversion.
- Detects all single-character substitutions and all adjacent transpositions (including data/checksum boundary); two-character errors are not guaranteed (4-char exhaustive measured miss rate 5.2632%). Checksum does not validate seed, database existence, encryption, or malicious forgery.

Config JSON/C ABI settings: `{"checksum":{"enabled":true,"version":1}}`.

## Readability Optimization

Options: `ReadabilityOptions` / JSON `{"readability":{"enabled":true,"max_consecutive_same":2,"max_total_occurrences_per_character":0,"forbidden_patterns":["RRR"],"check_checksum_boundary":false}}`.

All readability checks apply to the **complete final generated ID** (the data characters plus the trailing checksum character when checksum is enabled), not only to the data segment. When checksum is disabled the final ID is the data segment.

- `max_consecutive_same`: maximum run of identical characters across the whole final ID; 0 selects default 2 (so `RRR` forbidden, `RR` allowed). Set `1` to forbid adjacent equal characters anywhere in the final ID, including the data/checksum boundary.
- `max_total_occurrences_per_character`: per-character limit across the whole final ID, including the checksum character (0 = unlimited).
- `forbidden_patterns`: substrings forbidden anywhere in the whole final ID, including patterns ending at or crossing into the checksum character; characters must belong to the alphabet; patterns are sorted/deduplicated in canonical config.
- `check_checksum_boundary`: retained for compatibility (explicit true without checksum is rejected). Whenever checksum and readability are enabled, all readability checks automatically cover the checksum character, so omitting or setting this field to false never weakens the whole-ID constraint. Enhanced sets `max_consecutive_same=1` and covers the whole final ID as well.
- Implementation: deterministic rank/unrank over the constrained **valid final-ID space** using finite-state DP/Aho-Corasick automaton + affine bijection over valid ranks. Candidates that violate any rule (adjacent duplicates at the data/checksum boundary, a forbidden pattern completed by the checksum, or an occurrence limit exceeded because of the checksum) are skipped during deterministic enumeration, but valid final IDs are assigned contiguous ranks and the mapping remains a bijection: `decode(encode(slot)) == slot` with no database lookup and no retry loop. No rejection sampling and no post-generation character edits. Capacity is the sum of exact per-width valid-string counts. Zero-capacity segment returns `readability_capacity`; a slot beyond capacity returns `exhausted`. A constraint with `max_occurrences` + no patterns + no checksum boundary uses a symmetric compressed DP; other combinations use general state DP. Cryptographic mode permutes ranks over the same valid-ID set; Ed25519 signatures are attached only to Structured Seeds and never change or append to IDs, so generated IDs with signing enabled still satisfy all readability rules.

## Candidate Corrections (explicit only)

`SuggestCorrections(input, CorrectionOptions)` / CLI `suggest-corrections`. Never runs inside Encode/Decode, never modifies input, never auto-picks.

Candidates generated: single-character substitution, adjacent swap, optional non-adjacent swap (heuristic, separate operation label), and one-character insertion/deletion only when `ExpectedLength` explicitly names a valid length differing by one. All candidates must satisfy length, alphabet, enabled checksum, and enabled readability rules. Deduplicated and deterministically sorted. Status: `VALID`, `UNIQUE_CANDIDATE`, `MULTIPLE_CANDIDATES`, `NO_CANDIDATE`, `INVALID_LENGTH`, `INVALID_CHARACTER`. `checksum_validated=false` when checksum feature is off. A single checksum does not guarantee unique correction.

## Local Seed Profiles

JSON file schema (`schema_version` optional, currently 1; unknown fields ignored for forward compatibility):

```json
{
  "schema_version": 1,
  "active_key_id": "K002",
  "profiles": [
    {"key_id":"K001","format_version":1,"seed":"old-seed","min_length":4,"max_length":12},
    {"key_id":"K002","format_version":1,"seed":"new-seed",
     "checksum":{"enabled":true,"version":1},
     "readability":{"enabled":true,"max_consecutive_same":1,"check_checksum_boundary":true}}
  ]
}
```

- `key_id` explicitly selects the profile; no seed guessing or automatic fallback, no server/KMS. Decoding always requires an explicit `key_id`; encoding/validation/corrections may use the configured `active_key_id` when `key-id` is omitted.
- `format_version` must be 1; unknown versions return `unknown_format_version`.
- Missing key ID → `profile_required`; unknown → `unknown_key_id`; malformed/duplicate/unknown active → `invalid_profile`.
- Seed bytes are never included in error messages or logs. Recommend storing the file with permissions `0600`.
- APIs: Go `LoadSeedProfiles`, `LoadSeedProfilesReader`, `ParseSeedProfiles`, `ProfileStore.GetSeedProfile/EncodeWithKeyID/DecodeWithKeyID/DecodeWithFormatVersion/OptionsForProfile`; CLI `-profile-file profiles.json -key-id K001`; bindings `profileActiveKeyID/profileEncode/profileDecode`.
- Historical decoding requires explicit key ID; checksum/readability success never proves seed correctness.

## Structured Seeds

Serialized layout (single line, dot-delimited, unambiguous fields):

`<master_seed_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<ed25519_signature_block>]`

1. **Random Part**: exactly 128-bit (16-byte) Master Seed; canonical 32 lowercase hex characters. `GenerateStructuredSeed` uses the OS CSPRNG to generate exactly 16 random bytes (128 bits); user-supplied master material must be 16 raw bytes or canonical 32 lowercase hex characters. Serialization/parsing round-trips all 16 bytes. Master Seed is never logged or included in error messages or Inspect output.
2. **Special Identifier**: `HIDSEED1` (structure + config serialization version 1; future revisions use `HIDSEEDn` and fail explicitly with `unsupported_seed_version`). Seeds without the identifier in the second dot field are legacy seeds and keep legacy handling.
3. **Configuration**: canonical single-line JSON encoded base64url (unpadded). Fields order: `format_version` (1), `profile` (`basic|enhanced|custom`), `algorithm` (`handyid-v1`), `alphabet`, `min_length`, `max_length`, `features` (`checksum`, `readability`, `candidate_correction`, optional `cryptographic` omitted when disabled), optional `legacy_seed_material` (base64url, only for migrated legacy seeds; redacted from views). Unknown JSON fields are rejected (`unsupported_seed_config_field`); non-canonical serialization rejected. Unknown encoding algorithm → `unsupported_encoding_algorithm`. Profiles must be consistent; Enhanced requires checksum+no-adjacent rules; Basic requires all optional features disabled; cryptographic mode requires `features.cryptographic={"enabled":true,"suite":"ff1-cyclewalk-v1"}` and a non-migrated 128-bit Master Seed.
4. **SHA-256 Integrity Hash**: full 64 lowercase hex characters over the exact ASCII payload `master_seed_hex32.HIDSEED1.config_b64url`. Detect accidental modification; unkeyed SHA-256 is not authentication and cannot prevent forged recomputation alone.
5. **Optional Ed25519 Signature Block**: omitted entirely when unsigned; no placeholder bytes.

Key derivation: New Structured Seeds derive the effective encoding seed string as hex of 32-byte HKDF-SHA-256 output (`IKM = 16-byte Master Seed`, salt `handyid-structured-seed-v1`, info `handyid-v1-encoding-seed`). Legacy migration preserves original legacy seed bytes separately in canonical config so previous outputs reproduce byte-for-byte.

Operations:
- Go: `StructureSeed`, `StructureSeedFromMasterSeed`, `GenerateStructuredSeed`, `MigrateLegacySeed`, `ParseStructuredSeed`, `ParseSeed`, `IsStructuredSeed`, `StructuredSeed.Generator/Verify/InspectJSON/Configuration/MasterSeed/SeedValue`.
- `ParseStructuredSeed` rejects malformed, truncated, extra fields, bad hex/base64, non-canonical config, hash mismatch, unsupported seed/algorithm versions, unknown config fields.
- `ParseSeed` distinguishes legacy vs structured by explicit second-field `HIDSEED` identifier; legacy strings return `SeedKindLegacy` unchanged.
- Passing a Structured Seed string to `NewWithOptions`/`NewChecked`/`ValidateSeed` auto-routes through structured parsing only when the identifier is present; explicit non-zero Options must canonically match embedded configuration or return `structured_seed_options_conflict`. Legacy strings without identifier behave exactly as before.
- CLI: `seed generate [-seed MASTER] [feature flags]`, `seed migrate -seed LEGACY`, `seed inspect -seed VALUE [-public-key KEY]`, plus `-structured-seed VALUE` / structured `-seed` with signature policy flags on encode/decode/validate; `suggest-corrections`.

## Optional Ed25519 Signature

Independent optional feature; disabled by default; not part of Enhanced; never stored in IDs and never changes IDs, ID length, or capacity. Uses stdlib `crypto/ed25519` (RFC 8032), 64-byte signature.

Block format (fifth dot field): `ed25519:v1:<key_id_b64url>:<signature_b64url>`.

Canonical signing input (all variable fields length-prefixed with u32 big-endian):
`"HandyID-StructuredSeed-Ed25519-v1" || u32len(alg)||alg || u32len(version)||version || u32len(keyID)||keyID || u32len(core)||core`, where `core` is the exact 4-field string `master.HIDSEED1.config.hash` (signature excluded, SHA-256 included). Metadata changes invalidate the signature; recomputing SHA-256 after modifying core still fails Ed25519.

Key handling:
- Private key never stored in Structured Seeds, exports, logs, or errors.
- Generate with OS CSPRNG (`GenerateEd25519KeyPair` / `seed keygen`); export/import canonical base64url public (32 bytes) and private (64 bytes) keys explicitly.
- Key ID is optional signed metadata/lookup aid only; `Ed25519KeyFingerprint` returns `ed25519:<base64url(SHA-256(publicKey))>` as a deterministic lookup aid. A Key ID is never proof of identity or trust.
- Verifier must obtain the trusted public key out-of-band; embedded key IDs/untrusted keys are never trusted automatically.

Verification states (`VerifySignature` / `seed verify` / `SeedVerifyJson`): `unsigned` (no signature, not an error), `signed_not_verified` (signed, no trusted public key supplied; error `trusted_public_key_required`), `valid`, `invalid` (wrong key or modified content; error `signature_verification_failed`), plus parser errors `unsupported_signature_algorithm`, `unsupported_signature_version`, `malformed_signature_block`. Never silently downgrade invalid/unsupported signed seed to unsigned. CLI encode/decode with signed seed requires `-signature-public-key` unless explicit `-allow-unverified-signature`; invalid signatures always fail. `seed remove-signature` is explicit and warns provenance proof is removed. Signing/re-signing/removing signature/key rotation does not change IDs.

Security boundaries: Ed25519 does not encrypt the seed; anyone with seed material can use it; valid signature proves possession of the matching private key, not real-world identity; SHA-256 and checksum are not authentication. HKDF-SHA-256 uses HMAC-SHA-256 internally for key derivation, but there is no separate HMAC Authentication Tag and no extra authenticating ID characters or ID length increase.

## Short Producer Signature (ID tag; opt-in, online verification)

The short producer signature is an optional, **disabled-by-default** feature (`Options.Signature` / JSON `{"signature":{"enabled":true,"length":4,"placement":"after_checksum"}}`) that adds a fixed-length **tag** to the generated ID. When it is nil or `enabled=false`, existing Basic/Enhanced outputs, capacity, `Generator.Format` zeros, Structured Seed canonical configuration bytes/digests, and legacy seeds are unchanged. It is a keyed HMAC-SHA-256 hash-ring bucket, not a full asymmetric signature, and is intended for server-side/online verification with strict rate limiting (for example reject/ban a client after 10 failed attempts).

### Layout and configuration

With `unid` = encoded data part, the supported final layouts are:

| Configuration | Final generated ID |
| --- | --- |
| neither | `unid` |
| checksum only | `unid + checksum` |
| signature only | `unid + sign` |
| both, `placement = "after_checksum"` (default) | `unid + checksum + sign` |
| both, `placement = "before_checksum"` | `unid + sign + checksum` |

- **Checksum and signature each depend only on `unid`**: the checksum is the existing Damm check symbol computed from unid, and the signature HMAC input contains `unid` only (never checksum or placement). Their values are therefore independent of each other and of placement.
- `SignatureOptions`: `Enabled bool`, `Length int` (`0` = default `4`; valid `1..32`), `Placement string` (`""` = `after_checksum`; `after_checksum` or `before_checksum`; `before_checksum` requires checksum enabled).
- **Structured Seed persistence / forward compatibility**: the chosen layout is stored as `features.signature = {"enabled":true,"length":N,"placement":"..."}` so decoding can recover the layout. The field is omitted entirely when the signature feature is disabled; existing Structured Seeds without it parse unchanged and keep byte-identical canonical configuration/digests. Old versions reject the new field rather than misinterpreting it. The signing key is never stored in Options or Structured Seeds.
- `Generator.Format()` reports `SignatureEnabled`, `SignatureAlgorithm`, `SignatureLength`, and `SignaturePlacement`.
- `Options.MinLength`/`MaxLength` still bound the unsigned core length (`unid`, plus checksum when enabled); the signature tag adds `SignatureLength` characters to the final total length.

### Whole-ID readability and algorithmic tag selection (no brute force)

All readability rules (`max_consecutive_same`, `max_total_occurrences_per_character`, `forbidden_patterns`) apply to the complete final generated string in the configured order, including:

- `unid` start/internal/end;
- the `unid` ↔ `checksum` boundary (`after_checksum`);
- the `checksum` ↔ `sign` boundary (`after_checksum`);
- the `unid` ↔ `sign` boundary and `sign` ↔ `checksum` boundary (`before_checksum`);
- all positions inside the signature tag through its final character.

Tag selection is an exact DP rank/unrank calculation, not a brute-force scan:

1. Derive the hash-ring bucket `start = HMAC-SHA-256(key, domain || algorithm || version || length || unid) mod base^length`.
2. Compute `C`, the exact number of readability-valid length-`Length` tag strings for the configured layout, prefix state, and (for `before_checksum`) fixed trailing checksum. `C` counts valid continuations of the already-consumed prefix while enforcing boundary adjacency, consecutive runs, occurrence limits, forbidden patterns crossing into the tag/checksum, and tag/checksum internal rules. `C` is computed by memoized finite-state DP (with a symmetric compressed DP where applicable).
3. Map the bucket into the valid suffix space with `index = start mod C`, then `tag = Unrank_C(index)` using the configured alphabet order. Invalid tag positions (for example adjacent duplicates or boundary collisions) are skipped globally by ranking—equivalent to jumping to the next valid position without linear probing.
4. If `C == 0` (the rules leave no valid tag suffix of the configured length), return `ErrIDSignatureExhausted` (`id_signature_exhausted`) instead of emitting an invalid ID.

Verification splits the fixed-length suffix according to the stored layout, validates the core/checksum and complete final-ID readability, repeats the same deterministic bucket → rank/unrank calculation from the key and `unid` alone, and compares the tag in constant time. It needs no database, no stored offset/nonce, and is stable across processes.

### API and CLI

- Go API: `Generator.SignSlot(slot, key)`, `Generator.SignSlotBig(slotBig, key)`, `Generator.VerifySignedID(code, key)`, `Generator.DecodeSignedSlot(code, key)`, `Generator.DecodeSignedSlotBig(code, key)`. The signature length and placement come from `Options.Signature`. When this feature is enabled, unsigned `EncodeSlot`/`DecodeSlot` return `ErrIDSignatureKeyRequired`; use the signed methods.
- `VerifiedSignedID` carries `Code`, `Unid`, `Checksum`, `Core` (`unid+checksum`), `Tag`, and `Slot`.
- Key: shared producer key of at least 16 bytes (32 random bytes recommended), separate from seeds and Ed25519 keys; key management and attempt limits/bans are the application's responsibility.
- CLI: `handyid encode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement after_checksum|before_checksum]` produces a signed ID; `handyid decode ... -producer-key KEY [-producer-signature-length N] [-producer-signature-placement ...]` verifies and recovers the slot. `KEY` accepts base64url, base64, or hex. `-producer-signature-length/-placement` require `-producer-key`; profile files are not combined with `-producer-key`.

### Security strength and offline verification (important)

Tag entropy is at most `min(256, log2(C)) <= min(256, length * log2(base))` bits (`base` = alphabet size); readability constraints can reduce `C` below `base^length`.

- The default **4 characters** over default base 20 has at most `20^4 = 160,000` buckets, about **17.3 bits** (3 chars: 8,000, about 13.0 bits). It is intended only as a lightweight **source/provenance check** for online verification with strict attempt limits/banning. It is **not** adequate for offline verification and is not attack prevention by itself.
- For **safe offline verification with adequate brute-force complexity**, require at least **128 bits** of tag entropy: `length >= ceil(128 / log2(base))`. With default base 20 this is **30 characters** (`20^30 ≈ 2^129.7`; 29 characters is ~125.3 bits, below 128); base 32 needs 26 characters (`2^130`); base 64 needs 22 characters (`2^132`). Readability constraints may reduce `C` and therefore effective bits slightly; choose a longer length if exact 128-bit margin is required. The HMAC-SHA-256 tag has at most 256 bits of entropy; max length is 32, so alphabets of size >= 16 can reach 128 bits within the supported range.
- Defending against online attacks (repeated guesses, credential stuffing, replay, rate limiting, banning after N failures) is a **separate topic** from tag length; use a strong shared key, TLS, expiry/replay controls, and strict rate limits/bans regardless of length.

## CLI Summary

- Existing commands unchanged: `encode`, `decode`, `validate`, `alphabet`, `normalize`, `version`.
- Optional feature flags: `-checksum`, `-checksum-version`, `-enhanced`, `-cryptographic`, `-readability`, `-max-consecutive-same`, `-max-occurrences`, `-forbidden-pattern` (repeatable/comma), `-check-checksum-boundary`, `-structured-seed`, `-profile-file`, `-key-id`, `-signature-public-key`, `-allow-unverified-signature`.
- `suggest-corrections -code CODE [...] [-expected-length N] [-include-non-adjacent]`.
- `seed generate|migrate|inspect|keygen|sign|verify|remove-signature`.
- Length flags for checksum-enabled configurations are **total ID lengths including the checksum character**.

## Language bindings

Optional-feature wrappers are available in Go, C ABI, C++, Python, JavaScript/WASM, Java, C#, CLI/WASI. See the language READMEs under `bindings/` for exact signatures and runnable examples.
