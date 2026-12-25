# handyid for JavaScript / TypeScript

ES module wrapper over the Go WebAssembly bridge
(`dist/wasm/handyid-js.wasm` + `dist/wasm/wasm_exec.js`).
No npm dependencies. TypeScript declarations ship in `handyid.d.ts`, and
[`package.json`](package.json) describes the ESM package layout (`handyid`, `1.0.0`,
Node 18+).

`handyid` is a human-friendly deterministic identifier system — identifiers designed
for humans, not just machines. It maps a 1-based slot to a short code and back.

**Design philosophy.** IoT field labels, farm records, takeaway order tickets, and
outdoor delivery, inspection, and repair work often still rely on handwritten
identifiers. People read, write, copy, dictate, or re-enter them, so the primary goal is
to reduce the probability of human transcription error: codes are short, avoid look-alike
glyphs, scatter sequential slots as a visual side effect (not security), and reverse
deterministically without a database. Manual entry errors such as `579d` are rejected
with the allowed alphabet in the message so people can spot a misread character.

## Quick start

```ts
import { loadHandyID, HandyIDError } from "handyid";

const handyid = await loadHandyID();

const code = handyid.encode("42", 1);                 // "y4PR"
const slot = handyid.decode("42", code);              // 1n (bigint)
const checked = handyid.validate("42", "  y4PR\n", { trim: true });
// { code: "y4PR", slot: 1n, valid: true }
console.log(checked.code, checked.slot);              // y4PR 1n

console.log(handyid.alphabet("42"));                  // n7RehD3arPTFt54fyHjJ
console.log(handyid.valid("42", "Hae3"));             // true
console.log(handyid.normalize(" 57DF\n"));            // "57DF"
console.log(handyid.encode("42", 4311578947360000n)); // "TtaTfDy5eejP"
```

## API

`loadHandyID(options?)` loads and initializes the module and returns a frozen,
synchronous API cached per ES module instance.

<table align="center">
  <thead>
    <tr>
      <th align="center">Member</th>
      <th align="center">Behavior</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td align="center"><code>constants</code></td>
      <td align="center"><code>{ formatVersion: 1, minLength: 4, maxLength: 12, totalSlots: 4311578947360000n, baseAlphabet: &quot;3457DFHJPRTaefhjnrty&quot; }</code></td>
    </tr>
    <tr>
      <td align="center"><code>encode(seed, slot, alphabet?, { minLength, maxLength }?)</code></td>
      <td align="center">1-based slot → code. <code>slot</code> accepts <code>bigint</code>, a safe integer <code>number</code>, or a decimal string.</td>
    </tr>
    <tr>
      <td align="center"><code>decode(seed, code, alphabet?, { minLength, maxLength }?)</code></td>
      <td align="center">Code → 1-based slot as <code>bigint</code>. No trimming.</td>
    </tr>
    <tr>
      <td align="center"><code>validate(seed, input, { trim = false, alphabet, minLength, maxLength }?)</code></td>
      <td align="center">Returns <code>{ code, slot: bigint, valid: true }</code>; with <code>trim: true</code> surrounding whitespace is removed first (case preserved). Throws on invalid input.</td>
    </tr>
    <tr>
      <td align="center"><code>valid(seed, input, { trim = false, alphabet, minLength, maxLength }?)</code></td>
      <td align="center">Boolean form of <code>validate</code>; returns <code>false</code> for <code>invalid_code</code>.</td>
    </tr>
    <tr>
      <td align="center"><code>alphabet(seed, alphabet?, { minLength, maxLength }?)</code></td>
      <td align="center">Seed-shuffled alphabet for the default or custom configured alphabet/lengths.</td>
    </tr>
    <tr>
      <td align="center"><code>totalSlots(alphabet?, { minLength, maxLength }?)</code></td>
      <td align="center">Computes slot capacity for the configuration without constructing a generator.</td>
    </tr>
    <tr>
      <td align="center"><code>normalize(input)</code></td>
      <td align="center">Trim surrounding whitespace only; case preserved; does not validate.</td>
    </tr>
  </tbody>
</table>

- Slots are `bigint` on return and accept `bigint | number | string` on input.
  Integer `number` inputs must be safe integers (`<= Number.MAX_SAFE_INTEGER`); larger
  values throw `RangeError` and must be passed as `BigInt` or decimal strings.
- Errors throw `HandyIDError` with `code` = `invalid_seed`, `invalid_alphabet`,
  `invalid_length`, `exhausted`, `invalid_code`, `invalid_slot`, `internal`, or
  `runtime_error`.
  For invalid codes, `error.message` carries the full Go error, including the offending
  character/position and the allowed alphabet:

  ```ts
  try {
    handyid.decode("42", "579d");
  } catch (error) {
    if (error instanceof HandyIDError && error.code === "invalid_code") {
      console.error(error.message);
      // handyid: invalid identifier code: character '9' at position 3 is not in the
      // alphabet; allowed characters: 3457DFHJPRTaefhjnrty (length 4..12, case-sensitive)
    }
  }
  ```

## Custom alphabets and length bounds

The default alphabet and 4–12 character length bounds are defaults, not hard limits.
Pass an optional alphabet as the third argument to `encode`, `decode`, and `alphabet`,
or in the options object for `validate`, `valid`, and `totalSlots`; `undefined`, `null`,
or `""` selects the default alphabet. Pass `{ minLength, maxLength }` as the final option
/ options fields to customize length bounds (0 or omitted selects 4/12; valid 1..32,
int64-safe). Custom alphabets must contain at least two unique printable ASCII characters
without spaces; capacity is always computed from the alphabet and length bounds, and
invalid configurations throw `HandyIDError` with code `invalid_alphabet` or
`invalid_length`. With the default 4..12 length bounds, base 37 is the maximum alphabet
size; shorter custom bounds can allow larger alphabets.

```ts
const hex = "0123456789ABCDEF";

const hexCode = handyid.encode("42", 42, hex);       // "3137"
const hexSlot = handyid.decode("42", hexCode, hex);  // 42n
console.log(handyid.alphabet("42", hex));            // 46213DCBA87590EF

console.log(handyid.valid("42", hexCode, { alphabet: hex })); // true
console.log(handyid.validate("42", ` ${hexCode} `, { trim: true, alphabet: hex }));
// { code: "3137", slot: 42n, valid: true }

// A code using the custom alphabet is not valid under the default alphabet.
console.log(handyid.valid("42", hexCode));           // false

// Invalid alphabet:
try {
  handyid.encode("42", 1, "aab");
} catch (error) {
  if (error instanceof HandyIDError) console.error(error.code); // "invalid_alphabet"
}
```

```ts
const shortCode = handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 });
console.log(shortCode.length); // 2
console.log(handyid.decode("42", shortCode, undefined, { minLength: 2, maxLength: 4 })); // 1n
console.log(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 })); // 168400n
```

A binary alphabet works too: `handyid.encode("42", 42, "01")` round-trips, and its
capacity is `sum(2^4..2^12) = 8176`. The seed, configured alphabet, and custom length
bounds are a deployed format; persist all three. The configured alphabet is the raw set —
the library shuffles it for you.

## Loading in Node.js and browsers

- **Node.js 18+:** the wrapper dynamically imports `wasm_exec.js` and reads the wasm file
  with `node:fs/promises`. The default paths resolve to `../../dist/wasm/` relative to
  this file inside the repository. Run `./scripts/build-dist.sh` (or `make dist`) to
  produce `dist/wasm/handyid-js.wasm` and `dist/wasm/wasm_exec.js` for local testing, or
  use the WASM artifacts published by GitHub Actions. `dist/` is gitignored and locally
  built files are not committed.
- **Browser:** serve `dist/wasm/handyid-js.wasm` and `dist/wasm/wasm_exec.js` from your
  origin, then call:

  ```ts
  const handyid = await loadHandyID({
    wasmURL: "/wasm/handyid-js.wasm",
    wasmExecURL: "/wasm/wasm_exec.js",
  });
  ```

  You may alternatively preload `wasm_exec.js` with a `<script>` tag. Only one initialized
  instance is cached per ES module instance.

## npm package and TypeScript

[`package.json`](package.json) describes the ESM package:

- name `handyid`, version `1.0.0`, `"type": "module"`;
- exports `handyid.mjs` and `handyid.d.ts` (types);
- `files`: `handyid.mjs`, `handyid.d.ts`, `README.md`;
- `engines`: `node >= 18`; no dependencies.

The release npm tarball built by `scripts/package-js.sh` bundles `handyid-js.wasm` and
`wasm_exec.js` next to `handyid.mjs`; the wrapper resolves those bundled files first and
falls back to `dist/wasm/` in this repository. If you serve the WASM files from a custom
location, pass `wasmURL`/`wasmExecURL` to `loadHandyID`.

```ts
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();
const code: string = handyid.encode("42", 1);        // "y4PR"
const slot: bigint = handyid.decode("42", code);     // 1n
const ok: boolean = handyid.valid("42", "Hae3");     // true

try {
  handyid.decode("42", "579d");
} catch (error) {
  if (!(error instanceof HandyIDError) || error.code !== "invalid_code") throw error;
}
```

## Checks

From the repository root (after producing `dist/` locally or pointing at CI artifacts):

```bash
node bindings/js/test_handyid.mjs
node bindings/js/test_wasi.mjs
npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
node bindings/js/example.ts   # Node 22.18+ native TypeScript type stripping
```

`test_handyid.mjs` checks the WASM binding against
[`testdata/format_v1_vectors.json`](../../testdata/format_v1_vectors.json), including
custom alphabets, error mapping, and large-slot precision. `test_wasi.mjs` smoke-tests
the WASI CLI artifact. `example.ts` is type-checked and exercises seed `42`, BigInt
slots, helpers, the last slot (`TtaTfDy5eejP`), and invalid-code handling.
`scripts/test-bindings.sh` runs all of these when Node.js and `npx` are available.
