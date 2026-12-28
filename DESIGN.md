# handyID design

## Purpose and positioning

`handyid` is a **human-friendly deterministic identifier system — identifiers designed
for humans, not just machines**. It maps a 1-based integer slot to a short code and maps
that code back to the same slot without a database, given a caller-supplied seed and
alphabet.

It is not a random ID generator in the UUID sense. Its purpose is to produce identifiers
that are pleasant and safe for people to read, write, dictate, copy, remember, and
re-enter. The library owns only the deterministic algorithm; callers own seeds, prefixes,
domain allocation policy, and entity records.

**Design philosophy.** Many real workflows still depend on handwritten identifiers:
IoT devices and sensors are labeled and provisioned in the field; farms tag animals,
plots, equipment, and feed batches; takeaway counters hand out order tickets; outdoor
teams record delivery, inspection, repair, and maintenance references on paper or in
rugged conditions. Even when the ID is stored digitally later, a person reads it from a
screen or label, writes it on paper, says it out loud, copies it, or types it back.
`handyid` is designed around reducing the probability of human error in those moments:

- **Short** — start at 4 characters and grow only when a length segment fills.
- **Unambiguous** — exclude look-alike glyphs and easily confused case pairs.
- **Random-looking as a side effect** — scatter sequential slots to avoid visual
  count-up fatigue, not for security or obfuscation.
- **Deterministic and reversible** — the same seed and slot always give the same code,
  and the code maps back to the slot without a database.
- **Collision-free** — a bijection per length segment removes duplicate risk and retry
  loops.

In theory, this combination can significantly reduce the probability of human
transcription errors. The alphabet and human factors matter at least as much as the
permutation for that outcome.

## Why human transcription error is the primary motivation

Many real systems still pass identifiers through people: IoT provisioning labels, farm
animal and equipment tags, takeaway order tickets, outdoor delivery and inspection
slips, clothing labels, equipment and repair logs, invoices, and handwritten notes. Even
when the ID is ultimately stored in a computer, a person reads it from a screen, writes
it on paper, says it out loud, copies it from a label, or types it back into a form.

The metric that matters most is **Human Transcription Error Rate**: how often a person
misreads, misspells, mishears, transposes, or mis-copies an identifier. `handyid` starts
from that metric:

- A long UUID is machine-friendly but hard to handwrite and easy to lose a character in.
- A sequential number (`1001`, `1002`, `1003`) is short and easy to write, but a column of
  near-identical codes invites skipped digits, transpositions, and visual fatigue.
- A generic random alphanumeric string mixes look-alike glyphs (`0/O`, `1/l/I`, `S/5`,
  `B/8`) and has no deterministic, reversible structure.
- `handyid` combines a look-alike-free 20-character alphabet, a 4-character starting
  length, and a deterministic permutation that looks scattered without being
  unpredictable or requiring a collision retry.

In theory, this combination can significantly reduce the probability of human
transcription errors. The alphabet and human factors matter at least as much as the
permutation for that outcome.

## Design goals

1. **Reduce human transcription error.** This is the primary goal. Every other property
   supports it or keeps it practical.
2. **Short by default.** Codes begin at 4 characters and grow only when the 4-character
   segment fills, then 5, 6, and so on up to 12.
3. **Unambiguous characters.** The default alphabet removes common look-alike glyphs and
   the easily confused case pair `K/k`.
4. **Random-looking only as a side effect.** The permutation scatters sequential slots so
   they do not look like a count-up. This is for visual legibility and freshness, **not**
   security, secrecy, or obfuscation as a product requirement.
5. **Deterministic.** The same seed, alphabet, and slot always yield the same code. There
   is no clock, process entropy, map iteration, or runtime randomness.
6. **Reversible without a database.** Decoding recovers the slot exactly from the code
   and the format parameters.
7. **Collision-free within the format.** A mathematical bijection guarantees no duplicate
   codes and no gaps inside each fixed-width segment. No hashing, collision checks, or
   retry loops are needed.
8. **Stable persisted data.** Format v1 is frozen; changing the algorithm, alphabet, or a
   seed requires a new format version and migration.
9. **Seed-agnostic library boundary.** The library declares no production seeds. Callers
   choose and persist their own seeds and custom alphabets.
10. **Practical and safe.** Zero third-party dependencies, bounded work per call,
    immutable concurrency-safe objects, fail-closed constructors, and cross-language
    parity verified by one golden-vector contract.

## Why a Feistel permutation instead of a hash

A truncated hash would be the obvious way to make a slot "look random", but it does not
fit the goals:

<table align="center">
  <thead>
    <tr>
      <th align="center">Approach</th>
      <th align="center">Reversible?</th>
      <th align="center">Collision-free?</th>
      <th align="center">Deterministic?</th>
      <th align="center">Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Sequential base-N digits</td>
      <td align="center">Yes</td>
      <td align="center">Yes</td>
      <td align="center">Yes</td>
      <td align="center">Looks like a count-up; visual fatigue; leaks ordering visually.</td>
    </tr>
    <tr>
      <td align="center">Hash / truncated SHA-256</td>
      <td align="center">No</td>
      <td align="center">No (probabilistic)</td>
      <td align="center">Yes</td>
      <td align="center">Cannot recover the slot; needs a database; collisions need retry or salt, which breaks stability.</td>
    </tr>
    <tr>
      <td align="center">Feistel PRP over base-N digits</td>
      <td align="center">Yes, exact inverse</td>
      <td align="center">Yes, bijection</td>
      <td align="center">Yes</td>
      <td align="center">Looks scattered; true permutation of each width segment; inverse is a few arithmetic rounds.</td>
    </tr>
  </tbody>
</table>

`handyid` uses a **four-round Feistel network** over the base-N digits of a fixed-width
segment. A Feistel round `(a, b) -> (b, a + f(b) mod m)` is invertible for *any* function
`f`, so the whole network is a permutation regardless of `f`'s quality. `f` is a
deterministic quadratic polynomial with SHA-256-derived coefficients, which gives a
good scattered mapping for sequential inputs. Four rounds are enough to make the
slot-to-code mapping look random while keeping decoding cheap and exact. This is not a
cryptographic construction and does not claim cryptographic security.

Because the Feistel network permutes `[0, base^width)` and each width has its own
segment, encoding is a bijection and the format is **gapless and collision-free**: every
slot has exactly one code, every valid code maps to exactly one slot, and no collision
retry or database look-up is necessary.

### Practical unpredictability with a high-entropy seed

The default permutation is deterministic and derived entirely from the seed.
When the seed has high entropy (for example, 128 bits or more of random data) and is kept
secret, an observer who sees a series of issued codes cannot practically predict the
next code or reconstruct the slot-to-code mapping: each candidate seed defines a
different permutation, so predicting the next combination reduces to guessing the seed
itself. This is useful in ordinary business systems such as order numbers, queue
tickets, or delivery references. Someone who knows their own code and a handful of
neighboring codes still cannot forge a plausible "next" or "future" code to jump the
queue, impersonate another order, or guess an unissued ID, and a forged guess
overwhelmingly decodes to an unrelated slot.

Without `cryptographic=true` this is a **practical barrier, not cryptographic
security**. The default permutation is not a cryptographic PRP, the algorithm and format
are public, and anyone who learns the seed can generate and decode every code. Treat the
seed as a secret in the limited sense above: never ship it to clients, log it, or publish
it. Do not rely on this property against an attacker who can obtain the seed, and do not
use codes generated without `cryptographic=true` as authentication tokens. If keyed cryptographic unpredictability or
token-style identifiers are required, enable the optional **Cryptographic mode** (single
format V1 extension): it replaces the default permutation with NIST SP 800-38G FF1
(AES-256, 10 rounds) plus Cycle Walking over the exact legal-ID rank domain, using an
HKDF-SHA-256-derived key from a high-entropy Structured Seed; see the Cryptographic
mode extension and security notes below for domain-size, key-management, and review
limits.

## Why this alphabet

The default alphabet is:

```text
3457DFHJPRTaefhjnrty
```

It has 20 characters: digits `3`, `4`, `5`, `7` and visually distinct uppercase and
lowercase
letters. It is case-sensitive. It deliberately excludes well-known look-alike glyphs and
pairs, including:

<table align="center">
  <thead>
    <tr>
      <th align="center">Excluded</th>
      <th align="center">Reason</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>0</code>, <code>O</code>, <code>o</code></td>
      <td align="center">Zero/letter-O confusion in print and handwriting</td>
    </tr>
    <tr>
      <td align="center"><code>1</code>, <code>I</code>, <code>i</code>, <code>L</code>, <code>l</code></td>
      <td align="center">One/I/L/l confusion; vertical strokes are hard to distinguish by hand</td>
    </tr>
    <tr>
      <td align="center"><code>2</code>, <code>Z</code>, <code>z</code></td>
      <td align="center">Two/Z confusion</td>
    </tr>
    <tr>
      <td align="center"><code>6</code>, <code>G</code>, <code>b</code></td>
      <td align="center">Six/G/b confusion in print and handwriting</td>
    </tr>
    <tr>
      <td align="center"><code>8</code>, <code>B</code></td>
      <td align="center">Eight/B confusion</td>
    </tr>
    <tr>
      <td align="center"><code>9</code>, <code>g</code></td>
      <td align="center">Nine/g confusion (so <code>9</code> is not in the alphabet)</td>
    </tr>
    <tr>
      <td align="center"><code>S</code>, <code>s</code></td>
      <td align="center">Five/S confusion and similar curved shapes</td>
    </tr>
    <tr>
      <td align="center"><code>U</code>, <code>u</code>, <code>V</code>, <code>v</code></td>
      <td align="center">U/V confusion in handwriting</td>
    </tr>
    <tr>
      <td align="center"><code>K</code>, <code>k</code></td>
      <td align="center">Easily confused uppercase/lowercase case pair</td>
    </tr>
  </tbody>
</table>

The alphabet is deliberately case-sensitive because mixed case is what allows a compact
20-character set after removing look-alikes. This has a human tradeoff: some uppercase
and lowercase glyphs can still be confused when handwritten. The `K/k` pair was removed
for that reason. The v1 alphabet is **frozen**; do not modify it in place. If real-usage
testing shows that case sensitivity causes transcription errors, a future optional feature version
could test a case-insensitive or uppercase-only alphabet with a documented migration,
while keeping v1 decoding available for historical codes.

The alphabet is also an input to custom-alphabet support: any caller-configured alphabet
replaces only the character set, while the shuffle, coefficient derivation, Feistel
structure, length bounds, and segment arithmetic remain identical.

### Human-factors and case sensitivity

The default alphabet is case-sensitive and excludes look-alike glyphs (`0/O/o`,
`1/I/i/L/l`, `2/Z/z`, `6/G/b`, `8/B`, `9/g`, `S/s`, `U/u`, `V/v`, and the `K/k` pair).
`Normalize` trims surrounding Unicode whitespace only and never folds case. For manual
entry, invalid-code errors include the allowed alphabet so users can spot a misread
character; this is usability behavior, not a security control.

## Format v1 specification

Everything in this section describes the **defaults** unless marked otherwise: the default alphabet, 4..12 length bounds, 20-symbol capacity, and base-20 encoding are what you get with `New(seed)`; custom alphabets and (Go/CLI) custom length bounds are first-class supported configurations that recompute capacity and keep the same deterministic, reversible, collision-free properties. The algorithm (shuffle, Feistel rounds, inverse) and `FormatVersion` are fixed; seed and customization options must be persisted with stored IDs.

Source of truth: public facade [`handyid.go`](handyid.go) and implementation [`internal/handyid/`](internal/handyid/). The following default constants are frozen:

<table align="center">
  <thead>
    <tr>
      <th align="center">Constant</th>
      <th align="center">Value</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>FormatVersion</code></td>
      <td align="center"><code>1</code></td>
    </tr>
    <tr>
      <td align="center"><code>BaseAlphabet</code></td>
      <td align="center"><code>3457DFHJPRTaefhjnrty</code> (20 characters)</td>
    </tr>
    <tr>
      <td align="center"><code>MinLength</code> (default)</td>
      <td align="center"><code>4</code></td>
    </tr>
    <tr>
      <td align="center"><code>MaxLength</code> (default)</td>
      <td align="center"><code>12</code></td>
    </tr>
    <tr>
      <td align="center">Custom length range</td>
      <td align="center"><code>1 &lt;= MinLength &lt;= MaxLength &lt;= 32</code></td>
    </tr>
    <tr>
      <td align="center">Default base <code>N</code></td>
      <td align="center"><code>20</code></td>
    </tr>
    <tr>
      <td align="center">Segment capacities</td>
      <td align="center"><code>base^width</code> for <code>width = MinLength..MaxLength</code>; for the default alphabet <code>20^4..20^12</code></td>
    </tr>
    <tr>
      <td align="center"><code>TotalSlots</code></td>
      <td align="center"><code>4,311,578,947,360,000</code> = <code>sum(20^w for w = 4..12)</code></td>
    </tr>
    <tr>
      <td align="center"><code>feistelRounds</code></td>
      <td align="center"><code>4</code></td>
    </tr>
    <tr>
      <td align="center"><code>coefficientModulus</code></td>
      <td align="center"><code>1000003</code></td>
    </tr>
  </tbody>
</table>

`TotalSlots` is not a separately maintained magic number or a hand-written list of
per-width totals: capacity is computed by iterating over the effective length bounds
(`base^width` for `width = minLength..maxLength`) and summing them, with overflow checks.
The default bounds are `4..12`, giving `sum(20^4..20^12) = 4,311,578,947,360,000` for the
default alphabet. The exported `BasicTotalSlots` is a compile-time `int64` constant with
that value for the default Basic profile; tests enforce that it equals `TotalSlots` so
the constant cannot drift from the shared length-range computation. The Go API accepts
custom bounds through `Options{MinLength, MaxLength}`
(zero fields select 4 and 12). Bounds must satisfy `1 <= MinLength <= MaxLength <= 32`
and keep both slot capacity and Feistel round arithmetic inside `int64`:
`halfMod = base^ceil(MaxLength/2)` must satisfy `halfMod <= MaxInt64 / base` and
`halfMod * halfMod <= MaxInt64` (checked as `halfMod <= MaxInt64 / halfMod`). Invalid
bounds or round-arithmetic overflow return `ErrInvalidLength`; slot-capacity overflow
returns `ErrInvalidAlphabet`. For example, `MaxLength: 100` is rejected with
`ErrInvalidLength`, and with the default base-20 alphabet the largest accepted
`MaxLength` is 14 (`20^7` squared fits); a small alphabet such as `"01"` accepts
`MaxLength` up to 32. Because the same range computation drives capacity, segment
offsets, and metadata, no separate constant per width needs to be edited for a custom
range. The C header deliberately does **not** define a `HANDYID_TOTAL_SLOTS` macro for
the same reason; callers query `handyid_total_slots()` or
`handyid_total_slots_for_alphabet()` instead. Custom-alphabet and custom-length capacity
is always computed dynamically by `validateAlphabet` (exposed as `CapacityForAlphabet`
for default bounds and `CapacityForOptions` for full options in Go, and as
`handyid_total_slots_for_alphabet` in C), never supplied by the caller. The compiled C
ABI (`*_with_options`), CLI, and every language binding expose both custom alphabets and
custom length bounds alongside the Go reference API.

All arithmetic is signed `int64`. Seeds and codes are byte strings; seeds are used
verbatim as bytes (UTF-8 for non-ASCII seeds), and codes use the configured ASCII
alphabet. Seeds are only rejected when empty or whitespace-only (`strings.TrimSpace`);
they are never trimmed or case-folded automatically. Codes are case-sensitive.

A `Generator` is immutable after construction and safe for concurrent use. Its `Format()`
is descriptive metadata: for custom options, `Alphabet`, `MinLength`, `MaxLength`, and
`TotalSlots` reflect the configured alphabet and length bounds, while `Version`,
`Rounds`, and `CoefficientModulus` remain those of format v1 (`MinLength` and
`MaxLength` report the effective configured values, default 4 and 12).

### 1. Seed state derivation

Let `base = len(configuredAlphabet)`, `A = configuredAlphabet` (the raw, unshuffled
alphabet), and `seed` be the caller-provided string.

#### Shuffled alphabet

Starting from `chars = []byte(A)` and `counter = 0`:

```text
for i = len(chars) - 1 down to 1:
    digest = SHA-256(seed + ":shuffle:" + decimal(counter))
    counter = counter + 1
    next   = big_endian_uint64(digest[0:8])
    j      = next mod (i + 1)
    swap(chars[i], chars[j])
```

Only indices `i >= 1` are processed; `i == 0` needs no swap. The shuffle depends only on
the seed bytes and the configured alphabet, never on runtime randomness. A seed always
produces the same permutation of the configured characters. The shuffled alphabet is what
codes are rendered over; the raw configured alphabet is what `ConfiguredAlphabet()` and
`Format().Alphabet` return.

For the default alphabet and seed `42`, the shuffled alphabet is
`n7RehD3arPTFt54fyHjJ`.

#### Round coefficients

For `round = 0, 1, 2, 3`:

```text
digest = SHA-256(seed + ":" + decimal(round))
k2     = big_endian_uint32(digest[0:4])   mod 1000003 + 1
k1     = big_endian_uint32(digest[4:8])   mod 1000003 + 1
k0     = big_endian_uint32(digest[8:12])  mod 1000003
salt   = big_endian_uint32(digest[12:16]) mod 1000003 + 1
```

So `k2`, `k1`, and `salt` are in `[1, 1000003]`; `k0` is in `[0, 1000002]`. Coefficients
depend only on the seed, not on the alphabet. The `+1` offsets avoid degenerate zero
coefficients for the quadratic and salt terms.

No clock, process entropy, map iteration, or runtime randomness is involved. Output
depends only on `FormatVersion`, the seed bytes, the configured alphabet, and the slot.

### 2. Slot segments

Slots are 1-based and fill fixed-width segments in order. For the default base 20:

<table align="center">
  <thead>
    <tr>
      <th align="center">Width</th>
      <th align="center">Slot range (inclusive)</th>
      <th align="center">Capacity <code>20^width</code></th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">4</td>
      <td align="center"><code>1 .. 160,000</code></td>
      <td align="center"><code>160,000</code></td>
    </tr>
    <tr>
      <td align="center">5</td>
      <td align="center"><code>160,001 .. 3,360,000</code></td>
      <td align="center"><code>3,200,000</code></td>
    </tr>
    <tr>
      <td align="center">6</td>
      <td align="center"><code>3,360,001 .. 67,360,000</code></td>
      <td align="center"><code>64,000,000</code></td>
    </tr>
    <tr>
      <td align="center">7</td>
      <td align="center"><code>67,360,001 .. 1,347,360,000</code></td>
      <td align="center"><code>1,280,000,000</code></td>
    </tr>
    <tr>
      <td align="center">8</td>
      <td align="center"><code>1,347,360,001 .. 26,947,360,000</code></td>
      <td align="center"><code>25,600,000,000</code></td>
    </tr>
    <tr>
      <td align="center">9</td>
      <td align="center"><code>26,947,360,001 .. 538,947,360,000</code></td>
      <td align="center"><code>512,000,000,000</code></td>
    </tr>
    <tr>
      <td align="center">10</td>
      <td align="center"><code>538,947,360,001 .. 10,778,947,360,000</code></td>
      <td align="center"><code>10,240,000,000,000</code></td>
    </tr>
    <tr>
      <td align="center">11</td>
      <td align="center"><code>10,778,947,360,001 .. 215,578,947,360,000</code></td>
      <td align="center"><code>204,800,000,000,000</code></td>
    </tr>
    <tr>
      <td align="center">12</td>
      <td align="center"><code>215,578,947,360,001 .. 4,311,578,947,360,000</code></td>
      <td align="center"><code>4,096,000,000,000,000</code></td>
    </tr>
  </tbody>
</table>

The total is `sum(20^4..20^12) = 4,311,578,947,360,000`. For a slot `s`, subtract the
cumulative capacity of all shorter segments to get a zero-based local index `idx` in
`[0, base^width)`. Segment size is always `base^width`.

Custom alphabets use the same rule with their own `base`: segment capacity is
`base^width` and `TotalSlots = sum(base^MinLength..base^MaxLength)`.

### 3. Round function and Feistel permutation

For width `w`:

```text
leftMod  = base^floor(w / 2)
rightMod = base^ceil(w / 2)
```

`leftMod * rightMod = base^w`. The halves are as balanced as integer digit counts allow;
for odd widths the right half has one more base-`N` digit than the left half.

#### Round function

```text
roundValue(x, modulus, round):
    x      = x mod modulus            // non-negative remainder
    square = (x * x) mod modulus
    c      = coeffs[round]
    return (square * c.k2 mod modulus
            + x * c.k1 mod modulus
            + c.k0
            + round * c.salt) mod modulus
```

`mod` is a non-negative remainder in `[0, modulus)`. In Go, negative `%` results would
break the inverse, so the implementation uses a helper that adds `modulus` when the
remainder is negative.

#### Forward permutation

```text
permuteSlot(index, width):
    leftMod, rightMod = moduli(width)
    a = index / rightMod
    b = index mod rightMod
    aMod = leftMod
    bMod = rightMod

    for round = 0..3:
        f = roundValue(b, aMod, round) mod aMod
        (a, b) = (b, (a + f) mod aMod)
        (aMod, bMod) = (bMod, aMod)

    return a * rightMod + b
```

Because each round swaps the two halves and their moduli, `a` always stays in
`[0, aMod)` and the final `a < leftMod`, `b < rightMod`; therefore the result is in
`[0, leftMod * rightMod) = [0, base^width)`.

#### Inverse permutation

```text
permuteSlotInverse(value, width):
    leftMod, rightMod = moduli(width)
    a = value / rightMod
    b = value mod rightMod

    for round = 3 down to 0:
        aMod = leftMod if round is even else rightMod
        f = roundValue(a, aMod, round) mod aMod
        previousA = (b - f) mod aMod
        (a, b) = (previousA, a)

    return a * rightMod + b
```

The parity rule for `aMod` matches the forward round order because the halves swap each
round: rounds `0`, `1`, `2`, `3` use `leftMod`, `rightMod`, `leftMod`, `rightMod`
respectively, so reversing starts at round `3` with `rightMod`.

#### Why it is a bijection

A forward round maps `(a, b)` to `(a', b') = (b, (a + f(b)) mod aMod)`. Given `(a', b')`,
the previous values are recovered uniquely as `b = a'` and `a = (b' - f(a')) mod aMod`.
Thus every round is a bijection over its domain, and a composition of four rounds is a
permutation of `[0, base^width)`. This holds for any function `f` and for every
configured width (default 4..12), including odd widths where the two moduli differ.

### 4. Encoding and decoding

#### Encoding

```text
EncodeSlot(slot):
    if slot < 1 or slot > total:
        return ErrExhausted

    remaining = slot - 1
    capacity  = base^minLength
    for width = minLength..maxLength:
        if remaining < capacity:
            index = permuteSlot(remaining, width)
            out = array of width bytes
            for i = width - 1 down to 0:
                out[i] = shuffledAlphabet[index mod base]
                index  = index / base
            return string(out)
        remaining = remaining - capacity
        if width < maxLength:
            capacity = capacity * base
    return ErrExhausted    // defensive; unreachable for slot <= total
```

`minLength` and `maxLength` in the pseudocode are the generator's effective bounds
(defaults 4 and 12). Digits are rendered most significant first. `shuffledAlphabet` is
the seed-shuffled alphabet from section 1.

#### Decoding

```text
DecodeSlot(code):
    if len(code) < minLength or len(code) > maxLength:
        return ErrInvalidCode("length ... allowed range minLength..maxLength")

    encoded = 0
    for i = 0..len(code)-1:
        pos = index of code[i] in shuffledAlphabet
        if pos not found:
            return ErrInvalidCode("character %q at position i+1 ...")
        if encoded > (MaxInt64 - pos) / base:
            return ErrInvalidCode("code overflows the slot space")
        encoded = encoded * base + pos

    capacity = base^len(code)           // with overflow guard
    if encoded >= capacity:
        return ErrInvalidCode("code overflows the slot space")

    index = permuteSlotInverse(encoded, len(code))
    offset = sum(base^w for w = minLength .. len(code)-1)
    if offset > MaxInt64 - index:
        return ErrInvalidCode("code overflows the slot space")
    return offset + index + 1
```

Invalid-code errors wrap `ErrInvalidCode` and include:

- the reason (wrong length, or character `%q` at 1-based position `i+1` not in the
  alphabet, or overflow);
- the full configured alphabet as `allowed characters: <raw alphabet>`;
- the configured allowed length range `minLength..maxLength` (default `4..12`) and the
  note `case-sensitive`.

This is intentional human-factors behavior: when a person types or writes a code by
hand, the error tells them which characters were valid, helping them spot a misread
look-alike (`0` vs `O`, `1` vs `l`, `B` vs `8`, `9` vs `g`) or wrong capitalization.
The allowed set is the same character set as the shuffled alphabet; reporting the
configured raw alphabet keeps the message stable and readable. C-ABI wrappers that only
receive a status code reconstruct the allowed-alphabet hint from the configured alphabet,
so every binding can present the same manual-entry check.

### 5. Edge-case semantics

- **Wrong seed:** succeeds syntactically and returns a different slot, because every
  seed's shuffled alphabet is a permutation of the same configured characters. Seed
  mapping is namespace-based, not an authenticated binding. Route codes by component prefix
  or context first; to reject cross-seed codes, enable the optional short producer
  signature with a distinct producer key per seed/component (wrong-key or tampered tags
  fail with `id_signature_verification_failed`). The tag authenticates `unid` under the
  key, not the seed: sharing one key across seeds still verifies and decodes a wrong-seed
  code. The checksum is seed-independent. See "Wrong-seed behavior" below.
- **Tampering:** in the default Basic configuration (optional features disabled),
  replacing any character with another allowed character always yields a different slot
  (permutation property), not an error. The optional checksum feature (disabled by
  default, or enabled by Enhanced) adds one check character and rejects mistyped codes.
- **Whitespace:** `EncodeSlot` and `DecodeSlot` do not trim. `Normalize` trims surrounding
  Unicode whitespace only and preserves case. `Validator.ValidateInput` applies
  `Normalize` before validation and returns the normalized candidate even on failure.
- **Capacity boundary:** `EncodeSlot(total)` is the last valid code (length
  `maxLength`); `total + 1`, `0`, and negative values return `ErrExhausted`.
- **Empty input:** length check rejects `""` with `ErrInvalidCode`.
- **Invalid UTF-8 / NUL bytes:** codes must be ASCII from the configured alphabet; NUL
  and non-ASCII bytes are rejected as invalid characters. Seeds are opaque bytes and may
  be non-ASCII; seeds with embedded NUL are not usable through C-string bindings.

## Custom alphabets

### Rules

`Options.Alphabet` / `NewWithAlphabet` / `NewValidatorWithAlphabet` / the `*WithAlphabet`
one-shot helpers accept a custom raw alphabet:

- Empty string `""` selects `BaseAlphabet`.
- The alphabet must contain **at least 2 unique** characters.
- Every byte must be printable ASCII from `0x21` to `0x7E` inclusive: no spaces, tabs,
  newlines, control characters, or non-ASCII bytes. This keeps codes copyable across
  terminals, databases, and bindings, and avoids whitespace loss in handwriting.
- Duplicate characters are rejected.
- Capacity is computed for the effective length bounds (default 4..12; configurable in
  Go through `Options`) and must fit in `int64`; validation rejects any intermediate
  multiplication or sum that would overflow. Bounds must also keep round arithmetic in
  `int64` (see [Custom length bounds](#custom-length-bounds-go)).
- Validation order is seed, then length bounds, then alphabet: `ErrInvalidSeed` takes
  precedence, followed by `ErrInvalidLength`, then `ErrInvalidAlphabet`
  (`validateAlphabet` also returns `ErrInvalidLength` for round-arithmetic overflow).
- The configured alphabet is the **raw** set; the generator shuffles it with the seed.
  Passing an already-shuffled alphabet would shuffle it again and is not the intended
  usage.

`CapacityForAlphabet(alphabet)` exposes the default-bounds computation without
constructing a generator: empty or `BaseAlphabet` returns `TotalSlots`; a valid custom
alphabet returns `sum(base^4..base^12)`; an invalid alphabet returns `0,
ErrInvalidAlphabet`. `CapacityForOptions(options)` applies `MinLength`/`MaxLength` as
well and may return `ErrInvalidLength`. The C ABI mirrors the default-bounds computation
with `handyid_total_slots_for_alphabet(alphabet, &total_out)`, and some wrappers expose
equivalent helpers.

### Custom length bounds (Go)

`Options` combines `Alphabet`, `MinLength`, and `MaxLength`. Zero `MinLength` or
`MaxLength` selects the defaults (4 and 12). Bounds must satisfy
`1 <= MinLength <= MaxLength <= 32` and keep both slot capacity and Feistel round
arithmetic inside `int64`; otherwise `NewWithOptions`, `NewValidatorWithOptions`,
`EncodeWithOptions`, `DecodeWithOptions`, and `CapacityForOptions` return
`ErrInvalidLength` (slot-capacity overflow returns `ErrInvalidAlphabet`). Values such as
`MaxLength: 100` are rejected by the range check rather than risking overflow.

<table align="center">
  <thead>
    <tr>
      <th align="center"><code>Options</code></th>
      <th align="center">Base</th>
      <th align="center"><code>TotalSlots</code></th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">zero value (defaults 4..12)</td>
      <td align="center">20</td>
      <td align="center"><code>4,311,578,947,360,000</code> (<code>20^4..20^12</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>MinLength: 2, MaxLength: 4</code></td>
      <td align="center">20</td>
      <td align="center"><code>168,400</code> (<code>20^2 + 20^3 + 20^4</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>Alphabet: &quot;0123456789ABCDEF&quot;, MinLength: 2, MaxLength: 4</code></td>
      <td align="center">16</td>
      <td align="center"><code>69,888</code> (<code>16^2 + 16^3 + 16^4</code>)</td>
    </tr>
    <tr>
      <td align="center"><code>Alphabet: &quot;01&quot;, MinLength: 6, MaxLength: 18</code></td>
      <td align="center">2</td>
      <td align="center"><code>524,224</code> (<code>2^6..2^18</code>)</td>
    </tr>
    <tr>
      <td align="center">default alphabet, <code>MaxLength: 14</code></td>
      <td align="center">20</td>
      <td align="center"><code>1,724,631,578,947,360,000</code></td>
    </tr>
    <tr>
      <td align="center">default alphabet, <code>MaxLength: 15</code> or <code>MaxLength: 100</code></td>
      <td align="center">20</td>
      <td align="center"><code>ErrInvalidLength</code></td>
    </tr>
  </tbody>
</table>

`Format()` reports the effective bounds. The Go library, CLI, C ABI (`*_with_options`),
and every language binding support custom alphabets and custom length bounds.

### Capacity computation

For base `N`:

```text
capacity(width) = N^width
TotalSlots      = sum(N^w for w = MinLength..MaxLength)
```

<table align="center">
  <thead>
    <tr>
      <th align="center">Base <code>N</code></th>
      <th align="center">Total slots <code>sum(N^4..N^12)</code> for default lengths</th>
      <th align="center">Fits <code>int64</code>?</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">2 (binary <code>&quot;01&quot;</code>)</td>
      <td align="center"><code>8,176</code></td>
      <td align="center">Yes</td>
    </tr>
    <tr>
      <td align="center">16 (hex <code>&quot;0123456789ABCDEF&quot;</code>)</td>
      <td align="center"><code>300,239,975,153,664</code></td>
      <td align="center">Yes</td>
    </tr>
    <tr>
      <td align="center">20 (default)</td>
      <td align="center"><code>4,311,578,947,360,000</code></td>
      <td align="center">Yes</td>
    </tr>
    <tr>
      <td align="center">37 (maximum)</td>
      <td align="center"><code>6,765,811,783,779,984,201</code></td>
      <td align="center">Yes</td>
    </tr>
    <tr>
      <td align="center">38</td>
      <td align="center"><code>9,310,757,851,967,776,816</code></td>
      <td align="center"><strong>No</strong> (<code>&gt; MaxInt64</code>)</td>
    </tr>
  </tbody>
</table>

For the default 4..12 length bounds, base 37 is the largest admissible alphabet; base
38 is rejected with `ErrInvalidAlphabet`, because `sum(38^4..38^12)` exceeds `MaxInt64`
(`9,223,372,036,854,775,807`). With custom bounds, the round-arithmetic and capacity
checks further restrict the largest admissible `MaxLength` per base. A rejected alphabet
or bounds range never silently wraps or truncates.

`Format()` for custom options reports the raw configured `Alphabet`, effective
`MinLength`/`MaxLength`, and computed `TotalSlots`; `Version`, `Rounds`, and
`CoefficientModulus` stay at format v1 values. Encoding and decoding remain exact
inverses over the configured capacity. `Generator.ValidCode` accepts only the configured
alphabet's characters and length range (for the default alphabet, every seed's shuffled
alphabet is a permutation of `BaseAlphabet`, so `ValidCode`, `Generator.ValidCode`, and
`Validator.Valid` accept the same strings for the same length range).

For feature formats whose capacity exceeds `int64`, `Format.TotalSlots` and
`Generator.TotalSlots` stay `0` for backward compatibility while `Format.TotalSlotsText`
holds the exact decimal value; `Format.TotalSlotsOverflowsInt64()` and
`Format.TotalSlotsBig()` provide overflow-safe access, and
`Generator.TotalSlotsOverflowsInt64()`, `MaxInt64Slot()`, and `SlotFitsInt64(*big.Int)`
guard slot ranges. `WidthSegments(options)` / `Generator.WidthSegments()`
(and `CapacityAtWidth`, `FirstSlotForWidth`, `SlotWidth`) expose each configured width
segment exactly. A segment `Width` is the configured **total ID length**, which includes
the checksum when enabled and excludes any producer signature tag (the tag adds fixed
characters after the core). In Cryptographic mode per-width capacities are exact, but
`FirstSlot`/`LastSlot` are `nil` and sequential slot-order helpers return
`ErrSequentialSlotOrderUnavailable`, because the rank permutation does not preserve
sequential slot-to-width ordering. Widths outside the configured bounds return an error
wrapping `ErrInvalidLength`.

Convenience helpers avoid `big.Int` plumbing on common paths:
`WidthSegment.CapacityInt64`, `FirstSlotInt64`, and `LastSlotInt64` are nil-safe and
return `(0, false)` for a nil receiver/field or a value outside int64;
`Generator.WidthRange(width)` returns inclusive 1-based int64 boundaries (`ok=false` for
a nil receiver, out-of-range width, Cryptographic mode, or int64 overflow);
`CapacityAtWidthInt64(options, width)` returns `ErrCapacityOverflow` above int64;
`Generator.SlotWidthBig` handles slots above `math.MaxInt64`. `WidthSegments` recomputes
fresh `big.Int` values on each call, so callers on hot paths should cache the result.

### Operational rule

**The seed, the configured alphabet, and custom length bounds are part of the deployed
format.** Persist all of them alongside stored identifiers. Changing any of them changes
codes and may change the slot capacity. The library cannot recover a code written under
one alphabet if the caller supplies another, and a decode with the wrong alphabet will
either fail format validation (if the character sets differ) or decode to a different
slot (if the sets match). When codes from another component/seed must be rejected, enable
the optional short producer signature and verify with a distinct producer key per
seed/component.

## Validation concepts

Three distinct checks should not be conflated:

1. **Format validity** — the string is within the configured `MinLength..MaxLength`
   (default `4..12`) and drawn from the configured alphabet. This is the manual-entry
   check that catches bad lengths, look-alikes, and wrong case. It is provided by `ValidCode` (default alphabet), `Generator.ValidCode`
   (configured alphabet), `Validator.Valid`, and the error path of `DecodeSlot` /
   `Validate`. The detailed error lists the alphabet and the offending character/position.
2. **Seed-bound decoding** — given the owning seed and alphabet, recover the 1-based
   slot. Seed mapping is namespace-based, not an authenticated binding: this can succeed
   for a well-formed code from a different seed and return a *different* slot. `Validate`
   performs exact decoding; `ValidateInput` trims surrounding whitespace first and returns
   the candidate code and slot (slot `0` on error). Optional producer-signature
   verification (`Options.Signature` plus a per-component key) is a separate provenance
   check performed by `SignSlot`/`VerifySignedID`; see "Wrong-seed behavior" below.
3. **Domain validity** — whether the decoded slot exists in the caller's entity store,
   allocation range, or business record. The library has no knowledge of domains. Callers
   must look up the slot after decoding and treat a missing record as a failed lookup.
   A mistyped character that happens to be in the alphabet, or a code from another seed
   or application, can be format-valid and decode to a slot that simply does not exist.

This layering is deliberate: format validation gives immediate human feedback; seed-bound
decoding recovers the intended slot; domain lookup catches everything the format cannot
know. For example, `57DF` is a format-valid string under seed `42` but decodes to slot
`138194`, not slot `1`; a domain lookup for slot `138194` would reveal the user mistyped
or looked up the wrong record, while `57dF` fails format validation immediately with
character `'d'` at position 3 and the allowed alphabet.

Invalid-code errors remain human-readable strings with the same wording and
`errors.Is` sentinel matches as before (`ErrInvalidCode`, `ErrInvalidLength`,
`ErrInvalidCharacter`, `ErrChecksumMismatch`, `ErrReadabilityViolation`, `ErrExhausted`,
etc.). Validation checks run in the order length, character, checksum (when enabled),
then readability (when enabled), stopping at the first failure; Basic format v1 checks
length then character. As an additive layer, `*CodeError` is exposed via `errors.As`
with `Kind` (`length`, `character`, `checksum`, `readability`, `exhausted`), a 1-based
byte `Position`, the offending `Character` byte, decoded `CharacterRune` (the UTF-8 rune
at `Position`, or `0` when not applicable/invalid UTF-8), `AllowedAlphabet`, length
bounds, and checksum version where applicable. Readability violations also fill
`Position`/`Character`/`CharacterRune`. Encode-path exhausted errors returned by
`EncodeSlot`, `EncodeSlotBig`, `Encode`, `EncodeWithAlphabet`, `EncodeWithOptions`,
`SignSlot`, and `SignSlotBig` use `Kind` exhausted and wrap `ErrExhausted`; they match `ErrExhausted` but not
`ErrInvalidCode`, while decode-path exhausted errors match both. Callers can keep using
`errors.Is`; new code may inspect `Kind` and context without parsing error strings.
Seedless format helpers (`ValidateCode`, `ValidateEnhancedCode`, `ValidEnhancedCode`,
`ValidateCodeNormalized`, `ValidateEnhancedCodeNormalized`,
`ValidEnhancedCodeNormalized`, `ValidCodeNormalized`) validate only format/feature rules
and are distinct from `handyid.ValidCode` (Basic default alphabet and bounds). The
non-normalized helpers do not trim surrounding whitespace; the normalized variants trim
via `Normalize` first and preserve case.

## Wrong-seed behavior

Seeds are logical namespaces for a code family. They are **not** error-detecting tags:

```go
gA := handyid.New("42")
code, _ := gA.EncodeSlot(1) // "y4PR" (string)

gB := handyid.New("43")
slot, err := gB.DecodeSlot(code)
// slot == 48746 (int64), err == nil (error)
```

`"y4PR"` is syntactically valid under seed `43`, so it decodes successfully — to slot
`48746` instead of `1`. (Under seed `43`, slot `1` is `"JhfD"`.)

Callers handling multiple identifier kinds must route codes to the owning seed before
decoding, using a stable component prefix (for example `order_` or `device_`) or request
context. Prefixes are caller policy and are not added or stripped by the library. This is
the most important operational rule of the system.

Seed mapping is namespace-based, not an authenticated binding, so format, length, and
checksum validation do not establish seed provenance. To reject codes minted for another
component/seed, enable the optional short producer signature (ID tag) with a distinct
producer key per seed/component:

```go
keyA, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
keyB, _ := hex.DecodeString("101112131415161718191a1b1c1d1e1f")
sigOpts := handyid.Options{Signature: &handyid.SignatureOptions{Enabled: true, Length: 4}}

g42Sig, _ := handyid.NewWithOptions("42", sigOpts)
g43Sig, _ := handyid.NewWithOptions("43", sigOpts)
code42, _ := g42Sig.SignSlot(1, keyA) // "y4PRT3TD" (string)
code43, _ := g43Sig.SignSlot(1, keyB) // "JhfD7DDn" (string)

_, verifyErr := g42Sig.VerifySignedID(code43, keyA)
// errors.Is(verifyErr, handyid.ErrIDSignatureVerificationFailed) == true

// Sharing one key across seeds still verifies a wrong-seed code and decodes another slot:
wrong, _ := g43Sig.DecodeSignedSlot(code42, keyA)
// wrong == 48746 (int64)
```

The signature authenticates `unid` under the producer key, not the seed, so keys must be
isolated (or derived) per seed/component; the checksum is seed-independent. A 4-character
tag (~17.3 bits at base 20) is a lightweight online check; offline verification needs at
least 128 bits of tag entropy (30 characters at base 20) or Ed25519-signed Structured
Seeds with a trusted public key for seed provenance. The producer signature does not
replace authorization.

## Modulo bias tradeoff

The deterministic Fisher–Yates shuffle computes each swap index as:

```text
j = big_endian_uint64(SHA-256(seed + ":shuffle:" + decimal(counter))[0:8]) mod (i + 1)
```

Because a 64-bit value is reduced modulo small integers `i + 1` with non-power-of-two
moduli, the distribution of `j` has a slight statistical bias toward smaller residues
(roughly on the order of `(i + 1) / 2^64`). This is **accepted**:

- it does not affect determinism, the bijection property, uniqueness, capacity, or exact
  reversibility;
- it does not reduce the collision-free guarantee, which comes from the permutation
  structure, not from uniform sampling;
- it is not a security boundary; see the security notes below.

A rejection-sampling shuffle would remove the bias at the cost of extra hashing and
variable counter consumption. Format v1 intentionally keeps the simple deterministic
counter so the specification is compact and easy to reimplement; any change would be a new
format version.

## Integer overflow audit

All arithmetic uses signed `int64`. Bounds and capacity are validated before use, and
overflow risks fail closed with an error rather than wrapping.

- **Length bounds.** `resolveLengths` maps zero `MinLength`/`MaxLength` to 4 and 12 and
  requires `1 <= MinLength <= MaxLength <= 32`; anything else returns `ErrInvalidLength`.
  Values such as `MaxLength: 100` are rejected immediately without arithmetic.
- **Round arithmetic.** `validateAlphabet` computes `halfDigits = ceil(MaxLength/2)` and
  `halfMod = base^halfDigits`, requiring `halfMod <= MaxInt64/base` and
  `halfMod <= MaxInt64/halfMod` (so `halfMod * halfMod <= MaxInt64`); otherwise it returns
  `ErrInvalidLength`. This bounds the round-function square and the maximum-width Feistel
  output. With the default base-20 alphabet, `MaxLength = 14` gives
  `halfMod = 20^7 = 1,280,000,000` and `halfMod^2 = 1,638,400,000,000,000,000 < MaxInt64`,
  while `MaxLength = 15` gives `halfMod = 20^8 = 25,600,000,000`, whose square overflows,
  so it returns `ErrInvalidLength`. Binary base 2 supports `MaxLength = 32`
  (`halfMod = 2^16 = 65,536`; square `4,294,967,296`). In general, accepted inputs satisfy
  `halfMod <= sqrt(MaxInt64) ≈ 3.04e9`.
- **Capacity and total.** The default capacity is computed from
  `alphabetSize = len(BaseAlphabet)` (20) over default bounds 4..12:
  `20^12 = 4,096,000,000,000,000`, and
  `sum(20^4..20^12) = 4,311,578,947,360,000 < MaxInt64`. For any alphabet and length
  combination, `validateAlphabet` checks capacity multiplication with
  `capacity > MaxInt64/base` and total addition with `total > MaxInt64-capacity`;
  overflow returns `ErrInvalidAlphabet`. With the default 4..12 bounds the maximum base is
  37: `37^12 = 6,582,952,005,840,035,281 < MaxInt64` and
  `sum(37^4..37^12) = 6,765,811,783,779,984,201 < MaxInt64`; base 38's total is
  `9,310,757,851,967,776,816 > MaxInt64` and is rejected. The round-arithmetic check also
  applies, so a larger `MaxLength` can only reduce the admissible base.
- **Round function square.** The modulus passed to `roundValue` is at most `halfMod`.
  With `x < modulus`, `x * x < halfMod^2 <= MaxInt64` by the length-bound check. For the
  default base 20 and default max length 12, `x <= 20^6 - 1 = 63,999,999` and
  `x * x <= 4,095,999,872,000,001 < MaxInt64`. For base 37 and max length 12,
  `x <= 37^6 - 1 = 2,565,726,408` and
  `x * x <= 6,582,952,000,708,582,464 < MaxInt64`. (`x` is reduced modulo the modulus
  before squaring.)
- **Coefficient products.** `coefficientModulus = 1,000,003`. After reduction,
  `x < modulus <= halfMod` and `square < modulus`, so `square * k2` and `x * k1` are below
  `halfMod * 1,000,003 <= 3.04e15`, far below `MaxInt64`; for base 37 and max length 12
  they are below `2,565,726,408 * 1,000,003 ≈ 2.57e15`, and for the default base 20 and
  default lengths below `6.5e13`. The returned sum is at most about
  `2 * halfMod + 1,000,002 + 3 * 1,000,003`, then reduced modulo the modulus, so it
  cannot overflow.
- **Feistel additions and output.** In `permuteSlot`, `a + f < 2 * aMod <= 2 * halfMod`
  (below `6.08e9`), which is safe. The final `a * rightMod + b < base^width`: for even
  widths this is `halfMod^2 <= MaxInt64`; for odd widths it is `halfMod^2 / base <=
  MaxInt64`. It fits for every admitted alphabet and length combination.
- **Encode segment arithmetic.** `capacity` starts at `base^minLength` and is multiplied
  at most to `base^maxLength` (only while `width < maxLength`), which the length-bound
  and capacity checks keep within `int64`. `remaining` stays non-negative because it is
  compared against `capacity` before subtraction and the slot is bounded by `total`.
- **Decode parsing.** The accumulation checks
  `encoded > (MaxInt64 - pos) / base` before `encoded * base + pos`. The width capacity
  is computed with a `capacity > MaxInt64 / base` guard. `offset` is a sum of shorter
  segments and stays below `total`; the final `offset > MaxInt64 - index` guard prevents
  overflow before returning `offset + index + 1`. These guards also keep the functions
  total on malformed input.
- **Coefficient derivation.** Values come from `uint32` digests reduced modulo
  `1,000,003` with `+1` on `k2`, `k1`, and `salt`; `round * salt <= 3,000,009`. All
  intermediate products are safe.

`TestCustomAlphabetSmallAndMaximumBase` verifies the base 37 boundary and rejection of
base 38; `TestCapacityForAlphabet`, `TestCapacityBoundaries`,
`TestCustomAlphabetRoundTripAndCapacity`, the custom-length tests, the decode fuzz
target, and the independent reference checks below exercise the guards and the inverse
across odd and even widths.

## Independent verification and testing matrix

### Independent reference implementation

In addition to the golden vectors, the format has been checked against an independent,
straightforward reference implementation of the specification: a separate
implementation of the seed shuffle, coefficient derivation, round function, Feistel
forward and inverse, and width-segment encoding/decoding. The reference cross-checks
the library across **odd and even widths** (4, 5, 6, 7, 8, 9, 10, 11, 12), segment
boundaries, and seeded samples, confirming that the optimized Go code and the written
specification agree on forward and inverse mappings. The reference is a verification aid,
not part of the public API; Go tests in [`internal/handyid/handyid_test.go`](internal/handyid/handyid_test.go) and the external suite in [`tests/`](tests/) also
exercise every width and boundary directly.

### Golden vectors contract

[`testdata/format_v1_vectors.json`](testdata/format_v1_vectors.json) freezes:

- format constants: `format_version`, raw `alphabet`, `min_length`, `max_length`,
  `total_slots`;
- per-seed shuffled alphabets and slot/code pairs for neutral seeds
  `handyid-example-a`, `handyid-example-b`, `handyid-example-c`, and
  `handyid-format-v1-vector-seed`;
- first and last slots of every width segment, plus slot 42, for the boundary vector
  seed.

Slots and `total_slots` are stored as **decimal strings** in the JSON so the contract is
lossless in JavaScript, where integers above `2^53` lose precision. The file contains no
production or private seeds.

Representative vectors:

<table align="center">
  <thead>
    <tr>
      <th align="center">Seed</th>
      <th align="center">Shuffled alphabet</th>
      <th align="center">Examples</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>handyid-example-a</code></td>
      <td align="center"><code>3jfen5HtRDrTyJF4P7ha</code></td>
      <td align="center">slot 1 = <code>yDaJ</code>, 2 = <code>jyaT</code>, 3 = <code>3Tet</code>, 42 = <code>4yjT</code></td>
    </tr>
    <tr>
      <td align="center"><code>handyid-example-b</code></td>
      <td align="center"><code>Jt3fy4HPrehjTaDF7R5n</code></td>
      <td align="center">slot 1 = <code>aTHD</code>, 2 = <code>DFra</code>, 42 = <code>rFya</code></td>
    </tr>
    <tr>
      <td align="center"><code>handyid-example-c</code></td>
      <td align="center"><code>FJD4RTnfta3Hh5jr7yPe</code></td>
      <td align="center">slot 1 = <code>fP73</code>, 2 = <code>DHft</code>, 42 = <code>FH4t</code></td>
    </tr>
    <tr>
      <td align="center"><code>handyid-format-v1-vector-seed</code></td>
      <td align="center"><code>D5jrt3PH7yfnTRaehF4J</code></td>
      <td align="center">slot 1 = <code>f54n</code>, 160,000 = <code>faRy</code>, 160,001 = <code>f5D4n</code>, 4,311,578,947,360,000 = <code>fnDTfahh3TRy</code></td>
    </tr>
  </tbody>
</table>

The boundary vector includes `160000`/`160001`, `3360000`/`3360001`,
`67360000`/`67360001`, `1347360000`/`1347360001`, `26947360000`/`26947360001`,
`538947360000`/`538947360001`, `10778947360000`/`10778947360001`,
`215578947360000`/`215578947360001`, `4311578947359999`, and `4311578947360000`.

The same file is loaded by the Go vector test, the Python binding test, the JavaScript
WASM test, the Java test, the C# test, and the C++ vector test. The C ABI itself is
exercised by the C example and by the C++ wrapper's vector test linked against the same
shared library. Any mismatch in any language fails against the frozen format v1
contract.

[`testdata/format_v1_feature_vectors.json`](testdata/format_v1_feature_vectors.json)
complements it with frozen Enhanced feature vectors: fixed-seed Enhanced slot/code
pairs (including segment boundaries such as 6840/6841 and 137161/137162 and the last
Enhanced 4..16 slot), Enhanced per-width capacities, and Basic/checksum/Enhanced
validation cases with error kinds. It is consumed by the Go tests
(`tests/feature_vectors_test.go`); the pure-JS lite validator (`handyid/validate`)
duplicates the frozen checksum v1 table, default alphabet, and validation semantics
(including readability/Enhanced rules) and its tests compare against the main WASM
binding. Other bindings may optionally read the published file but are not required to.
The lite copy must be updated together with the core if the checksum version or format
changes, and must not be advertised for unsupported features (custom alphabets,
cryptographic mode, signatures, occurrence limits, forbidden patterns, boundary checks).

**Vector regeneration policy:** never regenerate v1 vectors in place. Golden vectors may
be added only for a new `FormatVersion` (or as additive coverage with a reviewed reason);
v1 decoding stays available for historical values.

### Go tests

Commands are documented in [`CONTRIBUTING.md`](CONTRIBUTING.md) and the
[`Makefile`](Makefile). The test suite maps directly to the guarantees:

<table align="center">
  <thead>
    <tr>
      <th align="center">Guarantee</th>
      <th align="center">Tests</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Constants, alphabet, capacity frozen or derived consistently</td>
      <td align="center"><code>TestConstantsAndAlphabetContract</code>, <code>TestFormatMetadata</code>, <code>TestCapacityBoundaries</code>, <code>TestFormatV1GoldenVectors</code></td>
    </tr>
    <tr>
      <td align="center">Seed validation, verbatim seeds, panics vs errors</td>
      <td align="center"><code>TestSeedValidationAndPanics</code>, <code>TestAlphabetShuffleProperties</code></td>
    </tr>
    <tr>
      <td align="center">Bijection across widths and boundaries</td>
      <td align="center"><code>TestRoundTripEveryWidthAndBoundaries</code>, <code>TestSequentialSamplingUniqueAndReversible</code>, <code>FuzzEncodeDecodeRoundTrip</code></td>
    </tr>
    <tr>
      <td align="center">Exhaustion and bounds</td>
      <td align="center"><code>TestEncodeSlotOutOfRangeExhausted</code>, <code>TestCapacityBoundaries</code></td>
    </tr>
    <tr>
      <td align="center">Malformed input rejection and error details</td>
      <td align="center"><code>TestDecodeSlotRejectsInvalidCodes</code>, <code>TestValidCodeFunctions</code>, <code>FuzzDecodeSlot</code></td>
    </tr>
    <tr>
      <td align="center">Tamper semantics</td>
      <td align="center"><code>TestTamperingMapsToDifferentSlot</code></td>
    </tr>
    <tr>
      <td align="center">Determinism and concurrency</td>
      <td align="center"><code>TestDeterminismAcrossFreshInstances</code>, <code>TestConcurrentUse</code> (run under <code>-race</code>)</td>
    </tr>
    <tr>
      <td align="center">Validator, one-shot helpers, normalization</td>
      <td align="center"><code>TestValidator</code>, <code>TestOneShotHelpers</code>, <code>TestNormalize</code>, <code>Example*</code></td>
    </tr>
    <tr>
      <td align="center">Custom alphabets and computed capacity</td>
      <td align="center"><code>TestCapacityForAlphabet</code>, <code>TestCustomAlphabetRoundTripAndCapacity</code>, <code>TestCustomAlphabetSmallAndMaximumBase</code>, <code>TestInvalidCustomAlphabets</code>, <code>TestCustomAlphabetValidatorAndOneShotHelpers</code></td>
    </tr>
    <tr>
      <td align="center">CLI protocol, exit codes, precision</td>
      <td align="center"><code>cmd/handyid/main_test.go</code> (<code>TestCLIEncodeDecodeValidate</code>, <code>TestCLILargeSlotsStayPreciseInSlotText</code>, <code>TestCLIAlphabetNormalizeVersionHelp</code>, <code>TestCLICustomAlphabet</code>, <code>TestCLIErrors</code>)</td>
    </tr>
    <tr>
      <td align="center">Cross-language parity</td>
      <td align="center">Python, JavaScript/WASM, WASI, C, C++, Java, and C# tests under <code>bindings/</code></td>
    </tr>
  </tbody>
</table>

### Cross-language test matrix

<table align="center">
  <thead>
    <tr>
      <th align="center">Runtime</th>
      <th align="center">Test entry point</th>
      <th align="center">Requirement</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center">Go</td>
      <td align="center"><code>go test ./...</code>, <code>-race</code>, fuzz, benchmarks</td>
      <td align="center">Go 1.18 – 1.27+ (every minor from 1.18 through latest tested in CI)</td>
    </tr>
    <tr>
      <td align="center">Python</td>
      <td align="center"><code>bindings/python/test_handyid.py</code></td>
      <td align="center">Python 3.8+; C shared library</td>
    </tr>
    <tr>
      <td align="center">JavaScript / WASM</td>
      <td align="center"><code>bindings/js/test_handyid.mjs</code></td>
      <td align="center">Node 18+; <code>dist/wasm/handyid-js.wasm</code> + <code>wasm_exec.js</code></td>
    </tr>
    <tr>
      <td align="center">WASI CLI</td>
      <td align="center"><code>bindings/js/test_wasi.mjs</code></td>
      <td align="center">Node with <code>node:wasi</code>; <code>dist/wasm/handyid-wasi.wasm</code></td>
    </tr>
    <tr>
      <td align="center">TypeScript</td>
      <td align="center"><code>tsc -p bindings/js/tsconfig.json</code>; <code>bindings/js/example.ts</code></td>
      <td align="center"><code>typescript</code> via npx; Node 22.18+ for direct execution</td>
    </tr>
    <tr>
      <td align="center">C</td>
      <td align="center"><code>bindings/c/example.c</code></td>
      <td align="center">C compiler; C shared library</td>
    </tr>
    <tr>
      <td align="center">C++</td>
      <td align="center"><code>bindings/cpp/test_vectors.cpp</code>, <code>bindings/cpp/example.cpp</code></td>
      <td align="center">C++17 compiler; C shared library</td>
    </tr>
    <tr>
      <td align="center">Java</td>
      <td align="center"><code>bindings/java/test/HandyIDTest.java</code></td>
      <td align="center">JDK 22+ (<code>java.lang.foreign</code>); C shared library</td>
    </tr>
    <tr>
      <td align="center">C#</td>
      <td align="center"><code>bindings/csharp/tests/HandyId.Tests.csproj</code></td>
      <td align="center">.NET 6+ (tests via .NET 8 SDK); C shared library</td>
    </tr>
  </tbody>
</table>

`scripts/test-bindings.sh` runs the binding tests against the host C shared library; any
failure exits non-zero. The CI workflow runs Go vet/tests, a short fuzz pass,
the distribution build, Python/JavaScript/WASI/C checks, and a separate `linux-arm64`
shared-library cross-build.

## API layers and design strengths

The public API is intentionally small and fail-closed:

- **Seed-agnostic library boundary.** The library contains no production seeds and no
  business policy. Callers own seeds, prefixes, allocation, persistence, and domain
  validation. Changing a seed, alphabet, or length configuration is a caller-side
  deployment decision that must respect the frozen-format rules.
- **Three layers of API.**
  1. `Generator`: construction, seed state, `EncodeSlot`/`DecodeSlot`, `Alphabet`,
     `Format`, and `ValidCode`. Use one generator per seed/options configuration.
  2. `Validator`: a seed-bound facade for user input; `Validate` is exact,
     `ValidateInput` trims surrounding whitespace and returns the normalized candidate,
     and `Valid` is the boolean form. `Generator.Validator()` reuses derived state.
  3. One-shot helpers: `Encode`, `Decode`, `EncodeWithAlphabet`, `DecodeWithAlphabet`,
     `EncodeWithOptions`, and `DecodeWithOptions` for low-volume calls; they re-derive
     seed state on each call. `NewValidatorWithOptions` builds a validator with the full
     option set.
- **`New` vs `NewChecked`.** `New` panics with `ErrInvalidSeed` for a blank seed;
  `NewChecked`, `NewWithAlphabet`, `NewWithOptions`, and validator constructors return
  errors. This supports both simple call sites and configuration-driven code without
  silently accepting bad input.
- **Plain-seed helpers and classification.** Existing constructors keep using the seed
  value verbatim (no case folding) and auto-route structured-shaped seeds. Additive
  helpers make plain seeds explicit: `NormalizeSeed` only trims surrounding whitespace
  for display/input handling; `ValidatePlainSeed` rejects blank input (`ErrInvalidSeed`),
  leading/trailing whitespace (`ErrSeedWhitespace` with a `NormalizeSeed` hint), and
  structured-shaped values (`ErrPlainSeedRequired` with an `InspectSeed`/
  `ParseStructuredSeed` hint), wrapping each sentinel for `errors.Is`; `NewPlainChecked`
  validates then builds a Basic default generator and propagates those hints unchanged.
  `GeneratePlainSeed` returns 32 lowercase hex characters from 16 OS-random bytes to
  randomize a Basic namespace/permutation; it is not a secret key and does not enable
  Cryptographic mode (which requires a high-entropy Structured Seed). `InspectSeed`
  classifies/describes a seed (`SeedInfo`) without constructing a generator or returning
  seed material; `SeedInfo.PlainReady` is true exactly for a valid legacy seed without
  surrounding whitespace (`Valid && !NeedsTrim && !Structured`, the predicate for
  `NewPlainChecked`), while a surrounding-whitespace plain seed has `Valid=true`,
  `NeedsTrim=true`, and `PlainReady=false`. `Checksum`, `Readability`, `Enhanced`,
  `TotalSlots`, `TotalSlotsText`, and `TotalSlotsOverflowsInt64` describe the effective
  configuration and exact capacity (feature/capacity fields stay zero for invalid or
  malformed input; Enhanced/overflowing capacities have `TotalSlots=0` with exact
  `TotalSlotsText`).
  `IsStructuredSeed` remains a shape predicate, `ParseSeed` parses/classifies, and
  `ValidateSeed` returns nil for a non-blank plain seed used verbatim or a valid
  Structured Seed, and an error for blank input or malformed structured-shaped values.
  Validation and inspection are usability/parse checks, not authentication, and do not
  verify Ed25519 signatures: a tampered signed seed can still report `Valid=true` and
  `HasEd25519Signature=true` because the structure and signature block are present; use
  `ParseVerifiedStructuredSeed` or `VerifySignature(...).RequireValid()` for provenance.
  Seeds remain namespaces, not error-detecting tags.
- **Basic constants.** `BasicMinLength`/`BasicMaxLength` (4/12),
  `EnhancedMinLength`/`EnhancedMaxLength` (4/16), and `BasicTotalSlots` are compile-time
  constants; `BasicTotalSlots` is an `int64` equal to `4311578947360000` and must equal
  `TotalSlots` (enforced by tests).
- **`Normalize` is separate from decoding.** `Normalize` trims whitespace only and never
  folds case or validates. Decoding stays exact and predictable; callers choose whether
  pasted input should be trimmed, and `ValidateInput` composes the two steps while still
  returning the normalized candidate on failure.
- **Actionable, fail-closed errors.** Invalid codes wrap `ErrInvalidCode` and describe
  the reason, offending character/position, allowed alphabet, length bounds, and case
  sensitivity; validation runs length, character, checksum, readability (first failure
  wins). `*CodeError` adds structured `Kind`, 1-based byte `Position`, offending
  `Character` byte, decoded `CharacterRune` (0 when unavailable/invalid UTF-8),
  alphabet/length/checksum context, and readability positions while preserving legacy
  error text and `errors.Is` behavior. Encode-path exhausted errors
  (`EncodeSlot`/`EncodeSlotBig`/`Encode`/`EncodeWithOptions`/out-of-range `SignSlot`)
  return `*CodeError` Kind exhausted wrapping `ErrExhausted` and do not match
  `ErrInvalidCode`; decode-path exhausted errors match both. Invalid seeds, length
  bounds, alphabets, and slots return distinct sentinel errors (`ErrInvalidSeed`,
  `ErrInvalidLength`, `ErrInvalidAlphabet`, `ErrExhausted`). Callers can use
  `errors.Is` and `errors.As`. Seedless validation helpers
  (`ValidateCode`, `ValidateEnhancedCode`, `ValidEnhancedCode`, and their `Normalized`
  variants) never construct a generator; the `Normalized` variants trim via `Normalize`
  and preserve case, while the plain helpers do not trim.
- **`Options`, `Format`, and computed capacity.** `Options{Alphabet, MinLength,
  MaxLength}` is the single extension point. `Format()` reports effective parameters
  (configured alphabet, effective `MinLength`/`MaxLength`, and computed `TotalSlots`) so
  applications do not hardcode constants; `CapacityForAlphabet` computes default-bounds
  capacity, `CapacityForOptions` computes capacity for the full option set, and
  `FormatV1()` reports the default format. The default `TotalSlots` is derived from
  `BaseAlphabet` and the length bounds by one length-range computation rather than a
  hand-maintained literal or per-width list; `BasicTotalSlots` is the matching
  compile-time constant. `Format.TotalSlots` and `Generator.TotalSlots` return `0` when
  capacity exceeds int64; use `TotalSlotsText`, `TotalSlotsBig`,
  `TotalSlotsOverflowsInt64`, `MaxInt64Slot`, `SlotFitsInt64`, or the capacity helpers
  for exact ranges. `EnhancedOptions()` returns a profile marker (`Enhanced=true`, nil
  checksum/readability subfields) expanded during option resolution; do not mutate its
  subfields in place. The C header has no `HANDYID_TOTAL_SLOTS` macro for the same
  anti-drift reason and exposes query functions instead. `Format` is descriptive
  metadata, not a runtime tuning interface. Compiled bindings currently expose custom
  alphabets and custom length bounds.
- **Immutable and concurrency-safe.** Constructors derive all state up front; encoding,
  decoding, and validation read immutable fields. Race tests cover concurrent use.
- **Zero third-party dependencies.** Only the Go standard library is used. The module
  compiles to native binaries, WebAssembly, and shared libraries for C ABIs without
  external packages, and all bindings share the same golden-vector contract.
- **Lossless cross-language slots.** JSON vectors and the CLI/WASM protocols carry slot
  values as decimal strings where JavaScript could lose precision above `2^53`. The JS
  binding accepts `bigint`, safe integer numbers, and decimal strings and returns
  `bigint`.

## Security notes and non-goals

- **Without `cryptographic=true`: not a secret, credential, or capability.** When
  `cryptographic=true` is not enabled, codes are identifiers. Anyone who knows the seed
  and alphabet can enumerate all codes and decode every code. Do not use such codes for
  authentication tokens, password-reset tokens, authorization capabilities, or any token
  that must resist an active attacker; enforce authorization separately.
- **SHA-256-derived parameters are not secrecy.** Without `cryptographic=true` the
  derivation gives deterministic, well-distributed parameters. It is not a MAC,
  signature, encryption, or password hash; the seed is a namespace parameter, not a
  secret key. Keep the seed private if you do not want outsiders to generate or decode
  your codes, but do not rely on the default algorithm for confidentiality.
- **Cryptographic mode gives keyed unpredictability, with domain and key limits.**
  Enabled with a high-entropy Structured Seed, Cryptographic mode uses a dedicated
  HKDF-SHA-256-derived FF1/AES-256 key and Cycle Walking over the exact legal-ID rank
  domain. IDs are then keyed pseudorandom identifiers: without the Master Seed an
  attacker cannot practically predict or forge unobserved IDs within the security bounds
  allowed by domain size and observation/query volume, so IDs can be used as opaque
  token-style identifiers when the application also implements authorization,
  expiry/revocation, replay handling, transport protection, and key rotation. It is not
  an NIST-certified whole construction, does not enlarge the ID domain (the default
  4-character segment has only 160,000 values and default 4–12 is about 52 bits, so use
  longer lengths/larger alphabets for higher-value tokens), does not hide mappings
  already observed, does not prevent chosen-slot queries against an application
  endpoint, and fails completely if the Master Seed or derived key leaks.
- **High-entropy secret seed gives practical unpredictability, not cryptographic
  security.** With a confidential high-entropy seed, an outsider cannot practically
  predict the next issued combination or forge a plausible future code, which is enough
  to deter casual queue-jumping or order spoofing in systems like order numbers and
  queue tickets. Without `cryptographic=true` this is not a cryptographic guarantee: the construction is public and not crypto-grade, and leaking the seed
  defeats it completely. The optional Cryptographic mode instead uses FF1/AES-256 plus
  Cycle Walking over the exact legal-ID rank domain with a dedicated HKDF-derived key,
  requiring a high-entropy Structured Seed; it is still not an NIST-certified whole
  construction, it does not enlarge the ID domain or protect already-observed mappings,
  short IDs remain enumerable, and leaking the Master Seed exposes every mapping. Never
  expose the seed to clients or logs. See "Practical unpredictability with a high-entropy
  seed" above and the Cryptographic mode extension below.
- **Default Basic has no integrity check.** With all optional features disabled, format
  v1 has no checksum; changing a character to another allowed character maps to a
  different valid slot. The optional checksum detects accidental input errors but is not
  authentication and is seed-independent; undetected two-character errors, wrong-seed
  codes, and malicious forgery are not prevented. Use component context and domain lookup,
  and enable the optional short producer signature with a distinct producer key per
  seed/component to reject cross-seed codes (or Ed25519-signed Structured Seeds for seed
  provenance).
- **Cross-seed isolation is contextual.** Component prefixes (`order_`, `device_`, …) or
  route context must select the owning generator/validator. The library does not
  interpret prefixes.
- **Input bounds.** Code length is checked before arithmetic against the configured
  `MinLength..MaxLength` (default `4..12`), so decode work is bounded. Length bounds are
  validated (`1..32`, `min <= max`, and int64-safe round arithmetic); overflow attempts
  return `ErrInvalidLength` or `ErrInvalidAlphabet` rather than wrapping. Alphabet
  validation is linear in alphabet length with explicit overflow checks. `Normalize` is linear in caller-supplied input; callers accepting untrusted
  text should bound raw input size before normalization if needed.
- **Dependency and ABI surface.** Go standard library only. The C ABI is stateless, uses
  caller-provided buffers with explicit length checks, writes NUL-terminated strings, and
  retains no Go pointers across calls. `scripts/build-dist.sh` produces
  `dist/SHA256SUMS` for artifact verification.

## Compatibility and versioning rules

- Format v1 defaults (`BaseAlphabet`, `MinLength = 4`, `MaxLength = 12`, and
  `TotalSlots`) and every seed/alphabet/length configuration used with persisted data
  are frozen for that deployment.
- Never change the default `BaseAlphabet`, default `MinLength`/`MaxLength`, the capacity
  derivation, the shuffle or coefficient derivation, the Feistel structure, or the
  segment arithmetic without incrementing `FormatVersion`. Capacity is computed from the
  alphabet and the length bounds by one range loop, so custom bounds and future versions
  do not need a parallel list of hand-written width constants.
- Never change a caller seed or custom length bounds in place while persisted identifiers
  exist. Migrate to new values only with an explicit rewrite of stored values and a
  version/format marker.
- `Options` (alphabet and custom length bounds) plus the seed are a deployed format;
  persist all of them. Changing any of them changes codes and may change the capacity.
- A future format version must keep v1 decoding available for historical values and
  record enough metadata (format version, alphabet, length bounds, seed reference) to
  distinguish them.
- Golden v1 vectors are never regenerated in place; new vectors accompany a new
  `FormatVersion`.
- API additions are additive: existing constructors keep using seeds verbatim and
  auto-routing structured-shaped values; legacy error text and `errors.Is` sentinels are
  preserved (`CodeError` is exposed via `errors.As`); `Format.TotalSlots` stays `0` when
  the exact capacity overflows `int64`; new width/capacity, seed, and verification helpers
  do not change Basic/Enhanced output, capacities, or frozen vectors.
- Documentation parity is part of compatibility: README, DESIGN, binding READMEs, and
  CHANGELOG must agree on constants, alphabet, examples, and behavior.

## Future work

These are ideas not implemented in the current release:

- **Alphabet changes.** After real-usage testing, evaluate whether a case-folding
  or case-insensitive alphabet reduces transcription errors, and whether further glyph
  removals help. Any change requires a new format version and migration path.
- **Additional presentation helpers.** Fixed grouping, label fonts, or QR rendering can
  be layered on top of the raw code without changing the format.
- **Lengths beyond the current two-int64 capacity limit.** Legacy format v1 APIs retain
  their original int64 constraints (`MaxLength > 32` and overflow rejected with
  `ErrInvalidLength`/`ErrInvalidAlphabet`). Optional-feature configurations use big-int
  Feistel arithmetic with capacity capped at two int64 halves (`0..2^127-1`); values above
  that return `ErrCapacityOverflow`. Larger ranges would require a documented wider
  capacity representation.

## Test coverage map

The guarantees in this document are exercised by:

- frozen constants and alphabet contract (`TestConstantsAndAlphabetContract`,
  `TestFormatMetadata`);
- seed validation and verbatim seed semantics (`TestSeedValidationAndPanics`,
  `TestAlphabetShuffleProperties`);
- bijection, boundaries, and segment transitions for all default widths 4..12
  (`TestRoundTripEveryWidthAndBoundaries`, `TestCapacityBoundaries`);
- long sequential sampling and tail-of-space coverage
  (`TestSequentialSamplingUniqueAndReversible`);
- invalid lengths, characters, case, whitespace, NUL, and overflow paths
  (`TestDecodeSlotRejectsInvalidCodes`, `TestValidCodeFunctions`, fuzz targets);
- tamper semantics (`TestTamperingMapsToDifferentSlot`);
- determinism, concurrency, validators, normalization, one-shot helpers
  (`TestDeterminismAcrossFreshInstances`, `TestConcurrentUse`, `TestValidator`,
  `TestOneShotHelpers`, `TestNormalize`);
- custom alphabets, computed capacities, binary alphabet, base 37, base 38 rejection
  (`TestCapacityForAlphabet`, `TestCustomAlphabetRoundTripAndCapacity`,
  `TestCustomAlphabetSmallAndMaximumBase`, `TestInvalidCustomAlphabets`,
  `TestCustomAlphabetValidatorAndOneShotHelpers`);
- custom length bounds (`Options{MinLength, MaxLength}`), `CapacityForOptions`,
  `EncodeWithOptions`/`DecodeWithOptions`/`NewValidatorWithOptions`, defaults, and
  rejection of invalid or overflowing bounds (`ErrInvalidLength`);
- golden vectors (`TestFormatV1GoldenVectors` in `tests/vectors_test.go` and binding tests);
- CLI protocol, custom alphabet flags, exit codes, and large-slot precision
  (`cmd/handyid/main_test.go`);
- cryptographic mode: NIST FF1 vectors, binary FF1 lengths 20..127, exhaustive small-domain Cycle Walking/rank-unrank, domain/seed policy, Structured Seed schema, default output unchanged, golden vectors `testdata/cryptographic_v1_vectors.json`, CLI and cross-language parity (`scripts/test-bindings.sh`).

## Version support policy

Each release supports the major language/runtime versions from the four years before
its release date through the release date (for the 2026-12-25 release: Go 1.18–1.27+,
Python 3.8+, Node.js 18+, .NET 6+, C++17, JDK 22+ for the Java binding). Older versions
are not tested or guaranteed; users who need them should build from source or adapt the
binding themselves.

---

## Optional Feature Extensions (single format V1)

The optional feature extensions keep V1 as the only public encoding format and add opt-in layers around it; existing V1 code paths, defaults, error behavior and golden vectors are untouched when features are disabled.

- **Feature architecture**: `Options` gains `Checksum`, `Readability`, `CandidateCorrection`, and `Enhanced`; `featureOptionsEnabled` dispatches to the feature engine only when explicitly requested. Basic = zero Options. Enhanced expands to fixed checksum v1 + Readability (`max_consecutive_same=1`, `check_checksum_boundary=true`) with 4..16 total default lengths and rejects contradictory settings. Feature encoding uses big-int Feistel arithmetic; capacity is capped at two int64 halves (`0..2^127-1`) and exposed as `Int128` / `CapacityForOptions128`.
- **Checksum**: fixed order-20 TASQ table (order 4 × order 5 product), length-bound initial state, seed-independent raw-alphabet symbol indexing, checksum character appended to data; total length includes the checksum.
- **Readability**: finite-state DP / Aho-Corasick + constrained rank/unrank with affine permutation over valid ranks; compressed symmetric DP for occurrence limits without patterns/boundary; exact capacity from valid-string counts; checksum boundary optionally included.
- **Corrections**: explicit distance-1 candidate enumeration + deterministic sort/dedup, validated against length, alphabet, checksum and readability.
- **Structured Seeds**: `<master_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>[.<ed25519_block>]`; canonical JSON config; explicit legacy vs structured detection by the identifier field; 128-bit Master Seed; HKDF-SHA-256 (RFC 5869) domain-separated encoding seed; SHA-256 over canonical core; legacy migration stores legacy material separately for exact reproduction; configuration consistency and unknown-field/version rejection.
- **Ed25519 signature**: optional fifth block `ed25519:v1:<key_id_b64url>:<signature_b64url>` over domain separator `HandyID-StructuredSeed-Ed25519-v1` plus u32-length-prefixed algorithm/version/keyID/canonical 4-field core; explicit verification states; no changes to IDs/capacity; private keys never embedded.
- **Structured Seed verification and option matching**: `ParseAndVerifyStructuredSeed` keeps its historical return contract (unsigned seeds return `err == nil` with state `unsigned`), while `SignatureVerification.OK()`/`RequireValid()` and strict `ParseVerifiedStructuredSeed(value, publicKey, expectedKeyID...)` require a valid signature (`ErrSignatureNotPresent`, `ErrTrustedPublicKeyRequired`, `ErrInvalidPublicKey`, `ErrSignatureKeyIDMismatch`; wrong keys/invalid signatures wrap `ErrSignatureVerificationFailed` with verification state/reason detail). One or more expected Key IDs match any of them (key rotation); no expected Key ID skips Key ID comparison, while an explicit `""` matches only an empty bound Key ID. `SignEd25519WithKeyPair` auto-derives the Key ID from the public key; `GenerateSignedStructuredSeed` generates seed, keypair, and signature together (callers must clear the returned private key); `GenerateSignedStructuredSeedString` signs, encodes the public key and Key ID, and clears its temporary private key before returning; `GenerateSignedStructuredSeedWithKey` rejects empty Key IDs with `ErrEmptySignatureKeyID` (`SignEd25519` keeps accepting empty Key IDs for compatibility). Non-structured `ParseStructuredSeed` input matches both `ErrNotStructuredSeed` and `ErrInvalidStructuredSeed`. `StructuredSeed.MatchesOptions`/`ValidateOptions`/`GeneratorForOptions` compare canonical configuration, and mismatches return `*OptionsConflictError` (`SeedProfile`, `OptionsProfile`, deterministic `Differences`, unwrapping `ErrStructuredSeedOptionsConflict`); `DiffOptions(options)` returns the same differences (`BasicOptions()` matches only Basic-profile seeds). `Features.CryptographicEnabled()`/`ProducerSignatureEnabled()` expose config flags. `StructuredSeed.Options()` reconstructs the `Options` used for encoding/decoding, while `StructuredSeed.Configuration()` returns a deep copy of the canonical configuration for inspection (the `ForbiddenPatterns` slice and `Cryptographic`/`Signature` pointers are copied so caller mutation cannot affect the seed, and preserved `LegacySeedMaterial` is masked). Verification proves provenance/integrity only relative to a trusted public key obtained out-of-band; if the public key is stored in the same replaceable location as the seed, an attacker can substitute both — see `SECURITY.md`.
- **Seed inspection, validation errors, capacity, and JS lite additions (1.0.9 follow-up)**: `InspectSeed`/`SeedInfo` adds `PlainReady`, `Checksum`, `Readability`, `Enhanced`, `TotalSlots`, `TotalSlotsText`, and `TotalSlotsOverflowsInt64`. A surrounding-whitespace plain seed reports `Valid=true`, `NeedsTrim=true`, and `PlainReady=false` (only `PlainReady` is safe for `NewPlainChecked`); invalid/malformed inputs leave feature/capacity fields (`Checksum`, `Readability`, `Enhanced`, `TotalSlots`, `TotalSlotsText`, `TotalSlotsOverflowsInt64`) zero. `InspectSeed` does not verify Ed25519 signatures: a tampered signed seed can still report `Valid=true` and `HasEd25519Signature=true`; use `ParseVerifiedStructuredSeed` or `RequireValid()`. `ValidatePlainSeed`/`NewPlainChecked` errors wrap `ErrSeedWhitespace`/`ErrPlainSeedRequired` with migration hints (`errors.Is`). `*CodeError` adds `CharacterRune` (decoded UTF-8 rune at the 1-based byte `Position`; 0 when unavailable/invalid), readability violations fill `Position`/`Character`/`CharacterRune`, and encode-path exhausted errors return Kind `exhausted` wrapping `ErrExhausted` without matching `ErrInvalidCode` (decode-path exhausted errors match both); validation order is length, character, checksum, readability. Normalized validation helpers (`ValidateEnhancedCodeNormalized`, `ValidEnhancedCodeNormalized`, `ValidateCodeNormalized`, `ValidCodeNormalized`) trim via `Normalize` (case preserved), while `ValidateEnhancedCode`/`ValidEnhancedCode` and `ValidateCode` do not trim. Capacity helpers `WidthSegment.CapacityInt64`/`FirstSlotInt64`/`LastSlotInt64` (nil-safe), `Generator.WidthRange`, `Generator.SlotWidthBig`, and `CapacityAtWidthInt64` (`ErrCapacityOverflow` above int64) complement the exact `WidthSegments` APIs; `WidthSegments` recomputes on each call, and `EnhancedOptions()` is a marker whose nil subfields must not be mutated. The JS lite validator exports `MIN_LENGTH`, `MAX_LENGTH`, `BASIC_MIN_LENGTH`, `BASIC_MAX_LENGTH`, `ENHANCED_MIN_LENGTH`, `ENHANCED_MAX_LENGTH`, and normalized validators; boolean `valid*` functions return `false` for non-string values while `validate*`/`normalizeCode` throw `TypeError`; `ValidationError` adds `characterRune`, `minLength`/`maxLength`, and `checksumVersion` (mirrored in frozen `.details`); `normalizeCode` follows Go `strings.TrimSpace` semantics (trims U+0085, not U+FEFF, unlike JS `trim()`).
- **Short producer signature (ID tag)**: optional `Options.Signature` (`enabled`, `length` default 4 in 1..32, `placement` `after_checksum`/`before_checksum`) and `SignatureOptions`; supported final layouts are `unid`, `unid+checksum`, `unid+sign`, `unid+checksum+sign`, and `unid+sign+checksum`. Checksum and signature are each computed from the `unid` part only (independent of placement/order). Tag selection uses `HMAC-SHA-256(key, IDSignatureDomain || 0 || algorithm || 0 || version || length || u32be(len(unid)) || unid) mod base^length` mapped through `index = bucket mod C` and exact DP `Unrank_C` over readability-valid length-N tag suffixes for the configured layout/prefix/fixed trailing checksum (memory-compressed DP where applicable, no brute-force scan); zero valid suffixes returns `id_signature_exhausted`. Verification recomputes the same deterministic calculation with the shared key and unid and compares in constant time. `StructuredSeedFeatures.Signature *StructuredSeedSignatureConfig` stores `{enabled,length,placement}` only when enabled (omitted when disabled so old canonical JSON/digests parse unchanged); the signing key is never stored. `Generator.Format()` exposes `SignatureEnabled/SignatureAlgorithm/SignatureLength/SignaturePlacement`. Unsigned `EncodeSlot`/`DecodeSlot` return `ErrIDSignatureKeyRequired` when signature is enabled; callers use `SignSlot(Big)`/`VerifySignedID`/`DecodeSignedSlot(Big)`. Security boundary: short tags are online/rate-limited provenance checks (default 4 chars base 20 <= ~17.3 bits); safe offline complexity requires >=128 bits (`length >= ceil(128/log2(base))`, 30 chars at base 20). Concrete seeded example (seed `42`, slot `1`, demo key base64url `AAECAwQFBgcICQoLDA0ODw`): signature-only `y4PRT3TD` = `y4PR` + tag `T3TD`; checksum + signature after checksum `y4PRfT3TD` = `y4PR` + `f` + `T3TD`; before checksum `y4PRT3TDf` = `y4PR` + `T3TD` + `f`.
- **Cryptographic mode**: optional `Options.Cryptographic` / `{"cryptographic":true}` / `-cryptographic`; requires a high-entropy Structured Seed (128-bit CSPRNG Master Seed; plain legacy seeds and `MigrateLegacySeed` return `cryptographic_seed_required`). The exact legal-ID set (including checksum and readability boundary constraints) is ranked bijectively with `Rank_C`/`Unrank_C`; `slot-1` is permuted by NIST SP 800-38G FF1 (AES-256, 10 rounds, radix=2, length `n=ceil(log2 N)`) and restricted to `[0,N-1]` by Cycle Walking. Dedicated PRP key: HKDF-SHA-256(IKM=Master Seed, salt=`handyid-cryptographic-prp-v1`, info=`handyid-v1-ff1-cyclewalk-v1` || 0x00 || SHA-256(canonical Structured Seed config)); fixed tweak `handyid-v1-cryptographic-prp:ff1-cyclewalk-v1`. Minimum enclosing domain `2^n >= 1,000,000` (NIST SP 800-38G Rev.1 2pd draft), otherwise explicit `cryptographic_domain`; no silent V1 fallback. Capacity unchanged; composes independently with checksum/readability/Enhanced/candidate correction/Ed25519. Structured Seed stores optional `features.cryptographic={"enabled":true,"suite":"ff1-cyclewalk-v1"}` and omits it when disabled so legacy canonical bytes/digests stay identical; unknown suites return `unsupported_cryptographic_suite`. Default output and golden v1 vectors remain unchanged; new vectors live in `testdata/cryptographic_v1_vectors.json`.
- **Bindings/CLI**: feature flags and `seed` subcommands; two-int64 capacity across C ABI and bindings.

### Cryptographic mode tradeoffs

Cryptographic mode trades generation/decoding time and allocation volume for a keyed
FF1/AES-256 + Cycle Walking permutation; capacity, external ID layout, determinism, and
all other features are unchanged.

Measured on 2026-12-27 with `go test -run '^$' -bench 'Benchmark(EncodeSlot|DecodeSlot).*' -benchtime=1s -benchmem ./tests`
on Apple M3 Pro (darwin/arm64, Go 1.27.5):

| Operation | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| Default encode (`EncodeSlot`) | 87.04 | 8 | 1 |
| Default decode (`DecodeSlot`) | 94.64 | 0 | 0 |
| Enhanced encode | 2,220 | 486 | 27 |
| Cryptographic encode (default alphabet/lengths) | 31,789 | 10,888 | 304 |
| Cryptographic decode (default alphabet/lengths) | 24,860 | 12,037 | 327 |
| Enhanced + Cryptographic encode | 35,692 | 8,748 | 229 |

Why the cost differs:

- Each FF1 call performs 10 AES-256 Feistel rounds (AES-CBC-MAC PRF plus expanded round
  output) over a binary rank of `n = ceil(log2 N)` bits, using `math/big` rank/unrank
  arithmetic. Cycle Walking adds on average `2^n / N` calls (about 1.04 for the default
  4–12 domain with `n = 52`, and about 1.15 for Enhanced 4–16 with `n = 64`).
- Output lengths are also no longer shortest-first: Cycle Walking/rank permutes the full
  legal-ID domain, so IDs are predominantly at the configured maximum length (about
  95% at 12 characters for the default 4–12 range); callers that need short fixed-length
  IDs should configure fixed length bounds deliberately.
- The current implementation allocates per-round buffers and big integers; the table's
  `B/op` / `allocs/op` show this clearly. Buffer reuse or preallocation could improve
  throughput later without changing outputs or the format, but is optional because tens
  of microseconds per ID is still practical for order/token/device-ID issuance and
  decoding on servers and field tools.
- Structured Seed construction/HKDF key derivation happens once per generator
  construction, not per encode/decode call. Cryptographic mode adds no runtime
  randomness and remains deterministic for a fixed Master Seed, configuration, and
  slot.
- Because the domain is not enlarged, short IDs remain limited by domain size and
  observation/query volume (birthday-type bounds) regardless of the key length; use
  longer lengths or a larger alphabet for higher-value tokens. The feature is opt-in
  because callers that do not need keyed unpredictability should keep the much faster
  default permutation.
