// handyid.mjs — JavaScript/TypeScript bindings over the precompiled Go
// WebAssembly bridge (dist/wasm/handyid-js.wasm + wasm_exec.js).
//
// Works in Node.js (18+, ESM) and browsers. Slots are passed and returned as
// BigInt so 64-bit slots above Number.MAX_SAFE_INTEGER stay exact.
//
// All optional features (checksum, readability, Structured Seeds) are
// disabled by default. Passing no feature options keeps original format v1
// behavior and outputs unchanged.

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

function toWasmBytes(value) {
  if (value instanceof ArrayBuffer) {
    return new Uint8Array(value);
  }
  if (ArrayBuffer.isView(value)) {
    return new Uint8Array(value.buffer, value.byteOffset, value.byteLength);
  }
  throw new TypeError("wasmBytes must be an ArrayBuffer or an ArrayBuffer view");
}

async function readWasmBytes(url, wasmBytes) {
  if (wasmBytes != null) {
    return toWasmBytes(wasmBytes);
  }
  if (!isNode()) {
    throw new HandyIDError(
      "runtime_error",
      "browser usage requires options.wasmBytes: load the bundled handyid-js.wasm with your app and pass its bytes",
    );
  }
  const { readFile } = await import("node:fs/promises");
  const { fileURLToPath } = await import("node:url");
  return readFile(fileURLToPath(url));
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

function toLength(value, name) {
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
}

function lengthOptions(options) {
  if (options == null) {
    return [0, 0];
  }
  if (typeof options !== "object") {
    throw new TypeError("length options must be an object");
  }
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

function featureSettings(options) {
  if (options == null) {
    return "";
  }
  if (typeof options !== "object") {
    throw new TypeError("feature options must be an object");
  }
  const settings = {};
  if (options.enhanced) {
    settings.enhanced = true;
  }
  if (options.cryptographic) {
    settings.cryptographic = true;
  }
  if (options.checksum) {
    const checksum = { enabled: true };
    if (options.checksumVersion != null) {
      if (!Number.isInteger(options.checksumVersion)) {
        throw new TypeError("checksumVersion must be an integer");
      }
      checksum.version = options.checksumVersion;
    }
    settings.checksum = checksum;
  }
  if (options.readability) {
    const readability = { enabled: true };
    if (options.maxConsecutiveSame != null) {
      if (!Number.isInteger(options.maxConsecutiveSame)) {
        throw new TypeError("maxConsecutiveSame must be an integer");
      }
      readability.max_consecutive_same = options.maxConsecutiveSame;
    }
    if (options.maxOccurrences != null) {
      if (!Number.isInteger(options.maxOccurrences)) {
        throw new TypeError("maxOccurrences must be an integer");
      }
      readability.max_total_occurrences_per_character = options.maxOccurrences;
    }
    if (options.forbiddenPatterns != null) {
      if (!Array.isArray(options.forbiddenPatterns)) {
        throw new TypeError("forbiddenPatterns must be an array of strings");
      }
      readability.forbidden_patterns = options.forbiddenPatterns.map((p) => assertString(p, "forbidden pattern"));
    }
    if (options.checkChecksumBoundary) {
      readability.check_checksum_boundary = true;
    }
    settings.readability = readability;
  }
  if (Object.keys(settings).length === 0) {
    return "";
  }
  return JSON.stringify(settings);
}

/**
 * Load and initialize the handyid WASM module. The returned API is synchronous
 * and cached per module instance.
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
    const bytes = await readWasmBytes(wasmURL, options.wasmBytes);
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    void go.run(instance);
    for (let i = 0; i < 1000 && typeof globalThis.__handyid === "undefined"; i++) {
      await new Promise((resolve) => setTimeout(resolve, 0));
    }
    const raw = globalThis.__handyid;
    if (!raw) {
      throw new HandyIDError("runtime_error", "handyid wasm bridge did not register its API");
    }

    const rawEncode = raw.encode;
    const rawDecode = raw.decode;
    const rawValidate = raw.validate;
    const rawValid = raw.valid;
    const rawAlphabet = raw.alphabet;
    const rawNormalize = raw.normalize;
    const rawConstants = raw.constants;
    const rawTotalSlots = raw.totalSlots;
    const rawCapacityWithFeatures = raw.capacityWithFeatures;
    const rawCapacityWithFeatures128 = raw.capacityWithFeatures128;
    const rawShuffledAlphabetWithFeatures = raw.shuffledAlphabetWithFeatures;
    const rawEncodeWithFeatures = raw.encodeWithFeatures;
    const rawDecodeWithFeatures = raw.decodeWithFeatures;
    const rawValidateCodeWithFeatures = raw.validateCodeWithFeatures;
    const rawValidateChecksum = raw.validateChecksum;
    const rawSuggestCorrectionsJSON = raw.suggestCorrectionsJSON;
    const rawProfileActiveKeyID = raw.profileActiveKeyID;
    const rawProfileEncode = raw.profileEncode;
    const rawProfileDecode = raw.profileDecode;
    const rawStructureSeed = raw.seedStructure;
    const rawGenerateSeed = raw.seedGenerate;
    const rawMigrateLegacySeed = raw.seedMigrate;
    const rawSeedInspectJSON = raw.seedInspectJSON;
    const rawSeedEncode = raw.seedEncode;
    const rawSeedDecode = raw.seedDecode;
    const rawSeedValidate = raw.seedValidate;
    const rawSeedKeygen = raw.seedKeygen;
    const rawSeedSign = raw.seedSign;
    const rawSeedVerifyJSON = raw.seedVerifyJSON;
    const rawSeedRemoveSignature = raw.seedRemoveSignature;
    delete globalThis.__handyid;

    const constantReply = unwrap(rawConstants());
    const constants = Object.freeze({
      formatVersion: constantReply.format_version,
      minLength: constantReply.min_length,
      maxLength: constantReply.max_length,
      totalSlots: BigInt(constantReply.total_slots),
      baseAlphabet: constantReply.base_alphabet,
      checksumDefaultVersion: constantReply.checksum_default_version,
      checksumWidth: constantReply.checksum_width,
    });

    function featureArgs(alphabet, options) {
      const [minLength, maxLength] = lengthOptions(options);
      return [optionalAlphabet(alphabet), minLength, maxLength, featureSettings(options)];
    }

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

      /** Encode a 1-based slot (original format v1; no features). */
      encode(seed, slot, alphabet, options) {
        assertString(seed, "seed");
        const [minLength, maxLength] = lengthOptions(options);
        return unwrap(
          rawEncode(seed, toSlotText(slot), optionalAlphabet(alphabet), minLength, maxLength),
        ).code;
      },

      /** Reverse a code back to its 1-based slot as a BigInt (no features). */
      decode(seed, code, alphabet, options) {
        assertString(seed, "seed");
        assertString(code, "code");
        const [minLength, maxLength] = lengthOptions(options);
        return BigInt(unwrap(rawDecode(seed, code, optionalAlphabet(alphabet), minLength, maxLength)).slot);
      },

      /** Validate a code for seed (original format v1; no features). */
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

      // --- Optional features (all disabled by default) ---

      /** Capacity for a configuration with optional features. */
      capacityForOptions(alphabet, options) {
        const [a, min, max, settings] = featureArgs(alphabet, options);
        const reply = unwrap(rawCapacityWithFeatures128(a, min, max, settings));
        return (BigInt(reply.high) << 64n) + BigInt.asUintN(64, BigInt(reply.low));
      },

      /** Seed-shuffled alphabet for a configuration with optional features. */
      alphabetWithFeatures(seed, alphabet, options) {
        assertString(seed, "seed");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return unwrap(rawShuffledAlphabetWithFeatures(seed, a, min, max, settings)).alphabet;
      },

      /** Encode with optional features (checksum/readability). */
      encodeWithFeatures(seed, slot, alphabet, options) {
        assertString(seed, "seed");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return unwrap(
          rawEncodeWithFeatures(seed, toSlotText(slot), a, min, max, settings),
        ).code;
      },

      /** Decode with optional features to a BigInt slot. */
      decodeWithFeatures(seed, code, alphabet, options) {
        assertString(seed, "seed");
        assertString(code, "code");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return BigInt(unwrap(rawDecodeWithFeatures(seed, code, a, min, max, settings)).slot);
      },

      /** Validate code format plus enabled checksum/readability rules (no seed). */
      validateCode(code, alphabet, options) {
        assertString(code, "code");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        const reply = unwrap(rawValidateCodeWithFeatures(code, a, min, max, settings));
        return Object.freeze({
          valid: true,
          code: reply.code,
          data: reply.data,
          checksum: reply.checksum,
          checksumOk: reply.checksum_ok,
          readabilityOk: reply.readability_ok,
          length: reply.length,
          dataLength: reply.data_length,
          checksumVersion: reply.checksum_version,
        });
      },

      /** Boolean form of validateCode. */
      validCode(code, alphabet, options) {
        try {
          this.validateCode(code, alphabet, options);
          return true;
        } catch (error) {
          if (
            error instanceof HandyIDError &&
            (error.code === "checksum_mismatch" ||
              error.code === "invalid_length" ||
              error.code === "invalid_character" ||
              error.code === "readability_violation")
          ) {
            return false;
          }
          throw error;
        }
      },

      /** Validate only the checksum-enabled layout without a seed. */
      validateChecksum(code, alphabet, options) {
        assertString(code, "code");
        const merged = Object.assign({}, options, { checksum: true });
        const [a, min, max, settings] = featureArgs(alphabet, merged);
        const reply = unwrap(rawValidateChecksum(code, a, min, max, settings));
        return Object.freeze({
          valid: true,
          code: reply.code,
          data: reply.data,
          checksum: reply.checksum,
          checksumOk: reply.checksum_ok,
          length: reply.length,
          dataLength: reply.data_length,
          checksumVersion: reply.checksum_version,
        });
      },

      /** Suggest corrections; never modifies input or picks ambiguously. */
      suggestCorrections(input, alphabet, options) {
        assertString(input, "input");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        const expectedLength = options?.expectedLength ?? 0;
        if (!Number.isInteger(expectedLength)) {
          throw new TypeError("expectedLength must be an integer");
        }
        const reply = unwrap(
          rawSuggestCorrectionsJSON(
            input,
            a,
            min,
            max,
            settings,
            expectedLength,
            Boolean(options?.includeNonAdjacent),
          ),
        );
        const parsed = JSON.parse(reply.json);
        return Object.freeze({
          ...parsed,
          candidates: Object.freeze(parsed.candidates ?? []),
        });
      },

      // --- Local profile management ---

      profileActiveKeyID(path) {
        assertString(path, "path");
        return unwrap(rawProfileActiveKeyID(path)).key_id;
      },

      profileEncode(path, keyID, slot) {
        assertString(path, "path");
        assertString(keyID, "keyID");
        return unwrap(rawProfileEncode(path, keyID, toSlotText(slot))).code;
      },

      profileDecode(path, keyID, formatVersion, code) {
        assertString(path, "path");
        assertString(keyID, "keyID");
        assertString(code, "code");
        if (!Number.isInteger(formatVersion)) {
          throw new TypeError("formatVersion must be an integer");
        }
        return BigInt(unwrap(rawProfileDecode(path, keyID, formatVersion, code)).slot);
      },

      // --- Structured Seeds ---

      /** Wrap user-supplied random material into a Structured Seed string. */
      structureSeed(randomMaterial, alphabet, options) {
        assertString(randomMaterial, "randomMaterial");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return unwrap(rawStructureSeed(randomMaterial, a, min, max, settings)).seed;
      },

      generateSeed(alphabet, options) {
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return unwrap(rawGenerateSeed(a, min, max, settings)).seed;
      },

      /**
       * Generate a plain seed: 32 lowercase hex characters from 16 random
       * bytes (Basic namespace randomization, not a cryptographic key).
       */
      generatePlainSeed() {
        const crypto = globalThis.crypto;
        if (!crypto || typeof crypto.getRandomValues !== "function") {
          throw new HandyIDError(
            "runtime_error",
            "generatePlainSeed requires globalThis.crypto.getRandomValues",
          );
        }
        const bytes = new Uint8Array(16);
        crypto.getRandomValues(bytes);
        let seed = "";
        for (let i = 0; i < bytes.length; i++) {
          seed += bytes[i].toString(16).padStart(2, "0");
        }
        return seed;
      },

      migrateLegacySeed(legacySeed, alphabet, options) {
        assertString(legacySeed, "legacySeed");
        const [a, min, max, settings] = featureArgs(alphabet, options);
        return unwrap(rawMigrateLegacySeed(legacySeed, a, min, max, settings)).seed;
      },

      inspectSeed(value) {
        assertString(value, "value");
        return JSON.parse(unwrap(rawSeedInspectJSON(value)).json);
      },

      seedEncode(seed, slot) {
        assertString(seed, "seed");
        return unwrap(rawSeedEncode(seed, toSlotText(slot))).code;
      },

      seedDecode(seed, code) {
        assertString(seed, "seed");
        assertString(code, "code");
        return BigInt(unwrap(rawSeedDecode(seed, code)).slot);
      },

      seedValidate(seed, code) {
        assertString(seed, "seed");
        assertString(code, "code");
        try {
          unwrap(rawSeedValidate(seed, code));
          return true;
        } catch (error) {
          if (
            error instanceof HandyIDError &&
            (error.code === "checksum_mismatch" ||
              error.code === "invalid_length" ||
              error.code === "invalid_character" ||
              error.code === "readability_violation")
          ) {
            return false;
          }
          throw error;
        }
      },

      // --- Optional Ed25519 Structured Seed signatures ---

      seedKeygen() {
        return Object.freeze(unwrap(rawSeedKeygen()));
      },

      seedSign(seed, privateKey, keyID = "") {
        assertString(seed, "seed");
        assertString(privateKey, "privateKey");
        assertString(keyID, "keyID");
        return unwrap(rawSeedSign(seed, privateKey, keyID)).seed;
      },

      seedVerify(seed, publicKey = "") {
        assertString(seed, "seed");
        assertString(publicKey || "", "publicKey");
        const reply = rawSeedVerifyJSON(seed, publicKey || "");
        if (reply && typeof reply.json === "string" &&
            (reply.ok === true || reply.error === "signature_verification_failed" ||
             reply.error === "trusted_public_key_required")) {
          const parsed = JSON.parse(reply.json);
          return Object.freeze({
            ...parsed,
            ok: reply.ok === true,
            error: reply.ok === true ? undefined : reply.error,
          });
        }
        return unwrap(reply);
      },

      seedRemoveSignature(seed) {
        assertString(seed, "seed");
        const reply = unwrap(rawSeedRemoveSignature(seed));
        return Object.freeze({ seed: reply.seed, removed: reply.removed });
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
