// handyid.mjs — JavaScript/TypeScript bindings over the precompiled Go
// WebAssembly bridge (dist/wasm/handyid-js.wasm + wasm_exec.js).
//
// Works in Node.js (18+, ESM) and browsers. Slots are passed and returned as
// BigInt so 64-bit slots above Number.MAX_SAFE_INTEGER stay exact.
//
// Example (Node):
//   import { loadHandyID } from "./bindings/js/handyid.mjs";
//   const handyid = await loadHandyID();
//   const code = handyid.encode("42", 1); // "y4PR"
//   const slot = handyid.decode("42", code); // 1n

const LOCAL_WASM_URL = new URL("./handyid-js.wasm", import.meta.url);
const LOCAL_WASM_EXEC_URL = new URL("./wasm_exec.js", import.meta.url);
const REPO_WASM_URL = new URL("../../dist/wasm/handyid-js.wasm", import.meta.url);
const REPO_WASM_EXEC_URL = new URL("../../dist/wasm/wasm_exec.js", import.meta.url);

let loaded = null;

/** Error thrown by handyid WASM calls. `code` is the machine-readable kind. */
export class HandyIDError extends Error {
  /**
   * @param {string} code
   * @param {string} message
   */
  constructor(code, message) {
    super(message);
    this.name = "HandyIDError";
    this.code = code;
  }
}

function isNode() {
  return typeof process !== "undefined" && process.versions != null && process.versions.node != null;
}

function asURL(value, fallback) {
  if (value == null) return fallback;
  if (value instanceof URL) return value;
  return new URL(String(value), import.meta.url);
}

async function readWasmBytes(url) {
  if (isNode()) {
    const { readFile } = await import("node:fs/promises");
    const { fileURLToPath } = await import("node:url");
    return readFile(fileURLToPath(url));
  }
  const response = await fetch(url);
  if (!response.ok) {
    throw new HandyIDError("runtime_error", `failed to fetch ${url}: HTTP ${response.status}`);
  }
  return new Uint8Array(await response.arrayBuffer());
}

async function defaultWasmURLs() {
  if (isNode()) {
    const { access } = await import("node:fs/promises");
    const { fileURLToPath } = await import("node:url");
    try {
      await access(fileURLToPath(LOCAL_WASM_URL));
      return [LOCAL_WASM_URL, LOCAL_WASM_EXEC_URL];
    } catch {
      // fall through to repository dist layout
    }
    try {
      await access(fileURLToPath(REPO_WASM_URL));
      return [REPO_WASM_URL, REPO_WASM_EXEC_URL];
    } catch {
      // fall through to local default
    }
  }
  return [LOCAL_WASM_URL, LOCAL_WASM_EXEC_URL];
}

async function ensureGoRuntime(wasmExecURL) {
  if (typeof globalThis.Go === "undefined") {
    await import(wasmExecURL.href);
  }
  if (typeof globalThis.Go === "undefined") {
    throw new HandyIDError("runtime_error", "wasm_exec.js did not define globalThis.Go");
  }
}

function unwrap(response) {
  if (!response || response.ok !== true) {
    const code = response?.error ?? "internal";
    const message = response?.message ?? "handyid wasm call failed";
    throw new HandyIDError(code, message);
  }
  return response;
}

function assertString(value, name) {
  if (typeof value !== "string") {
    throw new TypeError(`${name} must be a string`);
  }
  return value;
}

function optionalAlphabet(value) {
  if (value == null) {
    return "";
  }
  if (typeof value !== "string") {
    throw new TypeError("alphabet must be a string");
  }
  return value;
}

function lengthOptions(options) {
  if (options == null) {
    return [0, 0];
  }
  if (typeof options !== "object") {
    throw new TypeError("length options must be an object");
  }
  const toLength = (value, name) => {
    if (value == null) {
      return 0;
    }
    if (!Number.isInteger(value)) {
      throw new TypeError(`${name} must be an integer`);
    }
    if (!Number.isSafeInteger(value)) {
      throw new RangeError(`${name} is outside the supported range`);
    }
    return value;
  };
  return [toLength(options.minLength, "minLength"), toLength(options.maxLength, "maxLength")];
}

function toSlotText(slot) {
  if (typeof slot === "bigint") {
    return slot.toString();
  }
  if (typeof slot === "number") {
    if (!Number.isInteger(slot)) {
      throw new TypeError("slot must be an integer");
    }
    if (!Number.isSafeInteger(slot)) {
      throw new RangeError("slot exceeds Number.MAX_SAFE_INTEGER; pass a BigInt or decimal string");
    }
    return BigInt(slot).toString();
  }
  if (typeof slot === "string") {
    return slot;
  }
  throw new TypeError("slot must be a BigInt, a safe integer number, or a decimal string");
}

/**
 * Load and initialize the handyid WASM module. The returned API is synchronous
 * and cached per module instance.
 *
 * In browsers you may either preload `dist/wasm/wasm_exec.js` with a <script>
 * tag or let this function import it; the wasm file is fetched from
 * `options.wasmURL` (defaults to `../../dist/wasm/handyid-js.wasm` relative to
 * this file).
 *
 * @param {{ wasmURL?: string | URL, wasmExecURL?: string | URL }} [options]
 */
export async function loadHandyID(options = {}) {
  if (loaded) {
    return loaded;
  }
  loaded = (async () => {
    const defaults = await defaultWasmURLs();
    const wasmURL = asURL(options.wasmURL, defaults[0]);
    const wasmExecURL = asURL(options.wasmExecURL, defaults[1]);
    await ensureGoRuntime(wasmExecURL);

    const go = new globalThis.Go();
    const bytes = await readWasmBytes(wasmURL);
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    // main() registers the API and blocks forever, so do not await go.run().
    void go.run(instance);
    for (let i = 0; i < 1000 && typeof globalThis.__handyid === "undefined"; i++) {
      await new Promise((resolve) => setTimeout(resolve, 0));
    }
    const raw = globalThis.__handyid;
    if (!raw) {
      throw new HandyIDError("runtime_error", "handyid wasm bridge did not register its API");
    }

    // Capture the Go function wrappers so the API keeps working even if the
    // temporary global is removed.
    const rawEncode = raw.encode;
    const rawDecode = raw.decode;
    const rawValidate = raw.validate;
    const rawValid = raw.valid;
    const rawAlphabet = raw.alphabet;
    const rawNormalize = raw.normalize;
    const rawConstants = raw.constants;
    const rawTotalSlots = raw.totalSlots;
    delete globalThis.__handyid;

    const constantReply = unwrap(rawConstants());
    const constants = Object.freeze({
      formatVersion: constantReply.format_version,
      minLength: constantReply.min_length,
      maxLength: constantReply.max_length,
      totalSlots: BigInt(constantReply.total_slots),
      baseAlphabet: constantReply.base_alphabet,
    });

    return Object.freeze({
      constants,

      /** Trim surrounding whitespace (case is preserved; no validation). */
      normalize(input) {
        assertString(input, "input");
        return unwrap(rawNormalize(input)).code;
      },

      /** Seed-shuffled alphabet for the default or a custom alphabet. */
      alphabet(seed, alphabet, options) {
        assertString(seed, "seed");
        const [minLength, maxLength] = lengthOptions(options);
        return unwrap(rawAlphabet(seed, optionalAlphabet(alphabet), minLength, maxLength)).alphabet;
      },

      /** Encode a 1-based slot (bigint, safe integer, or decimal string). */
      encode(seed, slot, alphabet, options) {
        assertString(seed, "seed");
        const [minLength, maxLength] = lengthOptions(options);
        return unwrap(
          rawEncode(seed, toSlotText(slot), optionalAlphabet(alphabet), minLength, maxLength),
        ).code;
      },

      /** Reverse a code back to its 1-based slot as a BigInt. */
      decode(seed, code, alphabet, options) {
        assertString(seed, "seed");
        assertString(code, "code");
        const [minLength, maxLength] = lengthOptions(options);
        return BigInt(unwrap(rawDecode(seed, code, optionalAlphabet(alphabet), minLength, maxLength)).slot);
      },

      /**
       * Validate a code for seed and return { code, slot: bigint, valid: true }.
       * With { trim: true } surrounding whitespace is removed first. Pass
       * { alphabet, minLength, maxLength } to customize the configuration.
       * Throws HandyIDError with code "invalid_seed", "invalid_alphabet",
       * "invalid_length", or "invalid_code".
       */
      validate(seed, input, { trim = false, alphabet, minLength, maxLength } = {}) {
        assertString(seed, "seed");
        assertString(input, "input");
        const [minLen, maxLen] = lengthOptions({ minLength, maxLength });
        const reply = unwrap(
          rawValidate(seed, input, Boolean(trim), optionalAlphabet(alphabet), minLen, maxLen),
        );
        return Object.freeze({
          code: reply.code,
          slot: BigInt(reply.slot),
          valid: true,
        });
      },

      /** Boolean form of validate; invalid codes return false. */
      valid(seed, input, { trim = false, alphabet, minLength, maxLength } = {}) {
        assertString(seed, "seed");
        assertString(input, "input");
        const [minLen, maxLen] = lengthOptions({ minLength, maxLength });
        const candidate = trim ? unwrap(rawNormalize(input)).code : input;
        return (
          unwrap(rawValid(seed, candidate, optionalAlphabet(alphabet), minLen, maxLen)).valid === true
        );
      },

      /** Compute slot capacity for an optional alphabet and length bounds. */
      totalSlots(alphabet, options) {
        const [minLength, maxLength] = lengthOptions(options);
        return BigInt(unwrap(rawTotalSlots(optionalAlphabet(alphabet), minLength, maxLength)).total);
      },
    });
  })();
  try {
    return await loaded;
  } catch (error) {
    loaded = null;
    throw error;
  }
}

export default loadHandyID;
