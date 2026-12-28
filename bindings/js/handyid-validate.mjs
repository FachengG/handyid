// handyid-validate.mjs — dependency-free, synchronous validator for format v1
// codes that does not load WebAssembly. It mirrors the seedless ValidateCode
// behavior of the main JavaScript binding for the default alphabet
// ("3457DFHJPRTaefhjnrty", base 20) and the following option subset:
//
//   - Basic format v1: length 4..12, alphabet membership only.
//   - Checksum v1: default total length 4..12 (data length = total - 1),
//     checksumVersion 0 or 1, Damm-style check symbol verification.
//   - Readability consecutive-repeat rule: enabled only when readability is
//     truthy (or via the Enhanced profile); maxConsecutiveSame defaults to 2
//     when enabled (0 also selects 2; 1 forbids adjacent identical
//     characters). Readability sub-options (maxConsecutiveSame,
//     maxTotalOccurrencesPerCharacter, forbiddenPatterns,
//     checkChecksumBoundary) are ignored while readability is disabled.
//   - Enhanced profile: checksum v1 enabled, total length default 4..16,
//     maxConsecutiveSame fixed at 1 across the whole final ID (data + checksum).
//   - Custom minLength/maxLength bounds within the core limits.
//   - normalizeCode(input): trims surrounding Unicode White_Space code points
//     (Go strings.TrimSpace semantics; U+FEFF is not trimmed), preserving case.
//
// Unsupported feature requests are rejected explicitly with
// error.code === "unsupported_lite_option": custom alphabets, cryptographic
// mode, producer signatures, and (when readability is enabled)
// maxTotalOccurrencesPerCharacter > 0, non-empty forbiddenPatterns, and
// checkChecksumBoundary. Use the WebAssembly binding (handyid) for those
// features.
//
// validateCode(code, options) returns a frozen
// { valid: true, code, data, checksum, checksumOk, readabilityOk, length,
//   dataLength, checksumVersion } object on success and throws a
// ValidationError (with .code and .valid === false) on invalid input.
// validateCode never trims implicitly; use validateCodeNormalized (or
// validateEnhancedCodeNormalized) to trim surrounding Unicode white space
// with normalizeCode before validating.
//
// validCode(code, options) (and validEnhancedCode/valid*Normalized) returns
// true/false for code validation failures and returns false for any non-string
// code value. Configuration and unsupported-option errors are still thrown.
// The validate* variants remain strict: a non-string code throws TypeError.
// The validate*Normalized variants trim with normalizeCode and then validate.
//
// ValidationError details mirror the Go CodeError fields: in addition to the
// offending raw byte character (`character`, kept for backwards compatibility),
// character errors expose `characterRune`, the decoded Unicode character at
// the offending byte position (falling back to the raw byte character when the
// bytes do not form valid UTF-8). Code validation errors also report the
// effective `minLength`/`maxLength` bounds, and checksum errors report
// `checksumVersion`.

/** Default format v1 base-20 alphabet. */
export const ALPHABET = "3457DFHJPRTaefhjnrty";

/** Frozen checksum algorithm version supported by this lite validator. */
export const CHECKSUM_VERSION = 1;

/** Minimum total code length for Basic format v1 codes. */
export const MIN_LENGTH = 4;

/** Maximum total code length for Basic format v1 codes. */
export const MAX_LENGTH = 12;

/** Minimum total code length for Enhanced profile codes. */
export const ENHANCED_MIN_LENGTH = 4;

/** Maximum total code length for Enhanced profile codes. */
export const ENHANCED_MAX_LENGTH = 16;

/** Alias of MIN_LENGTH for Basic format v1 codes. */
export const BASIC_MIN_LENGTH = MIN_LENGTH;

/** Alias of MAX_LENGTH for Basic format v1 codes. */
export const BASIC_MAX_LENGTH = MAX_LENGTH;

const BASE = ALPHABET.length;
const MIN_ALLOWED_LENGTH = 1;
const MAX_ALLOWED_LENGTH = 32;
const ENHANCED_MIN_ALLOWED_LENGTH = 2;
const ENHANCED_MAX_ALLOWED_LENGTH = 16;

// Copied verbatim from internal/handyid/checksum.go (checksumTable20): a fixed
// totally anti-symmetric quasigroup of order 20. Frozen here and never
// generated at runtime.
const CHECKSUM_TABLE = Object.freeze(
  [
    [0, 1, 2, 3, 4, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 5, 6, 7, 8, 9],
    [2, 0, 3, 4, 1, 12, 10, 13, 14, 11, 17, 15, 18, 19, 16, 7, 5, 8, 9, 6],
    [1, 4, 0, 2, 3, 11, 14, 10, 12, 13, 16, 19, 15, 17, 18, 6, 9, 5, 7, 8],
    [4, 3, 1, 0, 2, 14, 13, 11, 10, 12, 19, 18, 16, 15, 17, 9, 8, 6, 5, 7],
    [3, 2, 4, 1, 0, 13, 12, 14, 11, 10, 18, 17, 19, 16, 15, 8, 7, 9, 6, 5],
    [10, 11, 12, 13, 14, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 18, 19],
    [12, 10, 13, 14, 11, 2, 0, 3, 4, 1, 7, 5, 8, 9, 6, 17, 15, 18, 19, 16],
    [11, 14, 10, 12, 13, 1, 4, 0, 2, 3, 6, 9, 5, 7, 8, 16, 19, 15, 17, 18],
    [14, 13, 11, 10, 12, 4, 3, 1, 0, 2, 9, 8, 6, 5, 7, 19, 18, 16, 15, 17],
    [13, 12, 14, 11, 10, 3, 2, 4, 1, 0, 8, 7, 9, 6, 5, 18, 17, 19, 16, 15],
    [15, 16, 17, 18, 19, 5, 6, 7, 8, 9, 0, 1, 2, 3, 4, 10, 11, 12, 13, 14],
    [17, 15, 18, 19, 16, 7, 5, 8, 9, 6, 2, 0, 3, 4, 1, 12, 10, 13, 14, 11],
    [16, 19, 15, 17, 18, 6, 9, 5, 7, 8, 1, 4, 0, 2, 3, 11, 14, 10, 12, 13],
    [19, 18, 16, 15, 17, 9, 8, 6, 5, 7, 4, 3, 1, 0, 2, 14, 13, 11, 10, 12],
    [18, 17, 19, 16, 15, 8, 7, 9, 6, 5, 3, 2, 4, 1, 0, 13, 12, 14, 11, 10],
    [5, 6, 7, 8, 9, 15, 16, 17, 18, 19, 10, 11, 12, 13, 14, 0, 1, 2, 3, 4],
    [7, 5, 8, 9, 6, 17, 15, 18, 19, 16, 12, 10, 13, 14, 11, 2, 0, 3, 4, 1],
    [6, 9, 5, 7, 8, 16, 19, 15, 17, 18, 11, 14, 10, 12, 13, 1, 4, 0, 2, 3],
    [9, 8, 6, 5, 7, 19, 18, 16, 15, 17, 14, 13, 11, 10, 12, 4, 3, 1, 0, 2],
    [8, 7, 9, 6, 5, 18, 17, 19, 16, 15, 13, 12, 14, 11, 10, 3, 2, 4, 1, 0],
  ].map((row) => Object.freeze(row)),
);

const ALPHABET_INDEX = new Int16Array(256).fill(-1);
for (let i = 0; i < ALPHABET.length; i++) {
  ALPHABET_INDEX[ALPHABET.charCodeAt(i)] = i;
}

const utf8Encoder = new TextEncoder();
const utf8Decoder = new TextDecoder("utf-8", { fatal: true });

// Decode the Unicode character whose UTF-8 sequence starts at bytes[index].
// Returns the raw byte character when the bytes are not a valid UTF-8
// sequence at that position.
function decodeRuneAt(bytes, index) {
  const byte = bytes[index];
  let width;
  if (byte < 0x80) {
    width = 1;
  } else if (byte >= 0xc2 && byte <= 0xdf) {
    width = 2;
  } else if (byte >= 0xe0 && byte <= 0xef) {
    width = 3;
  } else if (byte >= 0xf0 && byte <= 0xf4) {
    width = 4;
  } else {
    return String.fromCharCode(byte);
  }
  if (index + width > bytes.length) {
    return String.fromCharCode(byte);
  }
  try {
    return utf8Decoder.decode(bytes.subarray(index, index + width));
  } catch {
    return String.fromCharCode(byte);
  }
}

const VALIDATION_ERROR_CODES = new Set([
  "invalid_length",
  "invalid_character",
  "checksum_mismatch",
  "readability_violation",
]);

const KNOWN_OPTIONS = new Set([
  "enhanced",
  "checksum",
  "checksumVersion",
  "readability",
  "maxConsecutiveSame",
  "maxTotalOccurrencesPerCharacter",
  "forbiddenPatterns",
  "minLength",
  "maxLength",
  "alphabet",
  "cryptographic",
  "checkChecksumBoundary",
]);

/**
 * Error thrown by validateCode for invalid codes, invalid configuration, or
 * unsupported lite-validator options. `.code` is machine-readable and
 * `.valid` is always false. For code-validation failures `.result` contains
 * the partial validation result.
 *
 * Structured details mirror the Go CodeError fields: `.character` is the raw
 * byte character (kept for backwards compatibility), `.characterRune` is the
 * decoded Unicode character at the offending byte position (falling back to
 * the raw byte character for invalid UTF-8), `.position` is the 1-based byte
 * position, `.minLength`/`.maxLength` are the effective total length bounds,
 * and `.checksumVersion` is the effective checksum version for checksum
 * failures. Every structured detail is also available on frozen `.details`.
 */
export class ValidationError extends Error {
  /**
   * @param {string} code
   * @param {string} message
   * @param {{
   *   input?: string,
   *   result?: Record<string, unknown>,
   *   position?: number,
   *   character?: string,
   *   characterRune?: string,
   *   allowedAlphabet?: string,
   *   maxConsecutiveSame?: number,
   *   minLength?: number,
   *   maxLength?: number,
   *   checksumVersion?: number,
   * }} [details]
   */
  constructor(code, message, details = {}) {
    super(message);
    this.name = "ValidationError";
    this.code = code;
    this.valid = false;
    const { input, result, ...extra } = details ?? {};
    if (result !== undefined) {
      this.result = Object.freeze({ valid: false, ...result });
    } else if (input !== undefined) {
      this.result = Object.freeze({ valid: false, code: input });
    }
    if (Object.keys(extra).length > 0) {
      this.details = Object.freeze({ ...extra });
      if (extra.position !== undefined) this.position = extra.position;
      if (extra.character !== undefined) this.character = extra.character;
      if (extra.characterRune !== undefined) this.characterRune = extra.characterRune;
      if (extra.allowedAlphabet !== undefined) this.allowedAlphabet = extra.allowedAlphabet;
      if (extra.maxConsecutiveSame !== undefined) {
        this.maxConsecutiveSame = extra.maxConsecutiveSame;
      }
      if (extra.minLength !== undefined) this.minLength = extra.minLength;
      if (extra.maxLength !== undefined) this.maxLength = extra.maxLength;
      if (extra.checksumVersion !== undefined) this.checksumVersion = extra.checksumVersion;
    }
  }
}

function unsupportedOption(message) {
  return new ValidationError("unsupported_lite_option", `handyid: ${message}`);
}

/** Render one byte like Go's %q does for the core's error messages. */
function quoteByte(byte) {
  switch (byte) {
    case 0x27:
      return "'\\''";
    case 0x5c:
      return "'\\\\'";
    case 0x07:
      return "'\\a'";
    case 0x08:
      return "'\\b'";
    case 0x0a:
      return "'\\n'";
    case 0x0b:
      return "'\\v'";
    case 0x0c:
      return "'\\f'";
    case 0x0d:
      return "'\\r'";
    case 0x09:
      return "'\\t'";
    default:
      if (byte >= 0x20 && byte < 0x7f) {
        return `'${String.fromCharCode(byte)}'`;
      }
      if (byte >= 0x80) {
        // Matches the main binding's presentation of invalid UTF-8 bytes.
        return `'${String.fromCharCode(byte)}'`;
      }
      return `'\\x${byte.toString(16).padStart(2, "0")}'`;
  }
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

// Go unicode.IsSpace / strings.TrimSpace White_Space code points. Unlike
// JavaScript's String.prototype.trim(), U+FEFF is not whitespace here.
function isGoSpace(code) {
  return (
    code === 0x09 ||
    code === 0x0a ||
    code === 0x0b ||
    code === 0x0c ||
    code === 0x0d ||
    code === 0x20 ||
    code === 0x85 ||
    code === 0xa0 ||
    code === 0x1680 ||
    (code >= 0x2000 && code <= 0x200a) ||
    code === 0x2028 ||
    code === 0x2029 ||
    code === 0x202f ||
    code === 0x205f ||
    code === 0x3000
  );
}

/**
 * Normalize a code for comparison: trim surrounding Unicode White_Space code
 * points (Go strings.TrimSpace semantics; U+FEFF is preserved) and preserve
 * case. Does not validate the code.
 *
 * @param {string} input
 * @returns {string}
 */
export function normalizeCode(input) {
  if (typeof input !== "string") {
    throw new TypeError("input must be a string");
  }
  let start = 0;
  let end = input.length;
  while (start < end && isGoSpace(input.charCodeAt(start))) {
    start++;
  }
  while (end > start && isGoSpace(input.charCodeAt(end - 1))) {
    end--;
  }
  return input.slice(start, end);
}

function resolveConfig(rawOptions) {
  const options = rawOptions == null ? {} : rawOptions;
  if (typeof options !== "object" || Array.isArray(options)) {
    throw new TypeError("options must be an object");
  }

  for (const key of Object.keys(options)) {
    if (!KNOWN_OPTIONS.has(key)) {
      throw unsupportedOption(
        `option "${key}" is not supported by handyid/validate; use the WebAssembly binding for custom alphabets, cryptographic mode, signatures, occurrence limits, forbidden patterns, or checksum-boundary options`,
      );
    }
  }

  if (options.alphabet != null) {
    if (typeof options.alphabet !== "string") {
      throw new TypeError("alphabet must be a string");
    }
    if (options.alphabet !== "" && options.alphabet !== ALPHABET) {
      throw unsupportedOption(
        `custom alphabets are not supported by handyid/validate; only the default alphabet ${ALPHABET} is available`,
      );
    }
  }
  if (options.cryptographic) {
    throw unsupportedOption(
      "cryptographic mode is not supported by handyid/validate; use the WebAssembly binding",
    );
  }
  const enhanced = Boolean(options.enhanced);
  const explicitChecksum = Boolean(options.checksum);
  const checksumEnabled = enhanced || explicitChecksum;
  // Mirrors the main binding's featureSettings: readability is enabled only
  // by the Enhanced profile or a truthy readability option. Sub-options are
  // ignored while readability is disabled (Enhanced fixes readability on).
  const readabilityEnabled = enhanced || Boolean(options.readability);

  let minLength = toLength(options.minLength, "minLength");
  let maxLength = toLength(options.maxLength, "maxLength");

  let rawChecksumVersion = null;
  if (explicitChecksum && options.checksumVersion != null) {
    if (!Number.isInteger(options.checksumVersion)) {
      throw new TypeError("checksumVersion must be an integer");
    }
    rawChecksumVersion = options.checksumVersion;
  }

  let rawMaxConsecutive = null;
  if (readabilityEnabled) {
    if (options.checkChecksumBoundary) {
      throw unsupportedOption(
        "checkChecksumBoundary is not supported by handyid/validate; use the WebAssembly binding",
      );
    }
    if (options.maxConsecutiveSame != null) {
      if (!Number.isInteger(options.maxConsecutiveSame)) {
        throw new TypeError("maxConsecutiveSame must be an integer");
      }
      rawMaxConsecutive = options.maxConsecutiveSame;
    }
    if (options.maxTotalOccurrencesPerCharacter != null) {
      if (!Number.isInteger(options.maxTotalOccurrencesPerCharacter)) {
        throw new TypeError("maxTotalOccurrencesPerCharacter must be an integer");
      }
      const maxOccurrences = options.maxTotalOccurrencesPerCharacter;
      if (maxOccurrences > 0) {
        throw unsupportedOption(
          `maxTotalOccurrencesPerCharacter (${maxOccurrences}) is not supported by handyid/validate; use the WebAssembly binding`,
        );
      }
      if (maxOccurrences < 0) {
        throw new ValidationError(
          "invalid_readability",
          `handyid: invalid readability options: max_total_occurrences_per_character must be >= 0 (got ${maxOccurrences})`,
        );
      }
    }
    if (options.forbiddenPatterns != null) {
      if (!Array.isArray(options.forbiddenPatterns)) {
        throw new TypeError("forbiddenPatterns must be an array of strings");
      }
      if (options.forbiddenPatterns.length > 0) {
        throw unsupportedOption(
          "forbiddenPatterns is not supported by handyid/validate; use the WebAssembly binding",
        );
      }
    }
  }

  let resolvedMin = minLength;
  let resolvedMax = maxLength;
  let resolvedChecksumVersion = 0;
  let resolvedMaxConsecutive = 0;

  if (enhanced) {
    if (minLength === 0) {
      resolvedMin = ENHANCED_MIN_LENGTH;
    }
    if (maxLength === 0) {
      resolvedMax = ENHANCED_MAX_LENGTH;
    }
    if (
      resolvedMin < ENHANCED_MIN_ALLOWED_LENGTH ||
      resolvedMax > ENHANCED_MAX_ALLOWED_LENGTH ||
      resolvedMin > resolvedMax
    ) {
      throw new ValidationError(
        "invalid_length",
        `handyid: invalid length bounds: enhanced total lengths must satisfy ${ENHANCED_MIN_ALLOWED_LENGTH} <= min <= max <= ${ENHANCED_MAX_ALLOWED_LENGTH} (got ${resolvedMin}..${resolvedMax})`,
      );
    }
    if (explicitChecksum && rawChecksumVersion != null) {
      const version = rawChecksumVersion === 0 ? CHECKSUM_VERSION : rawChecksumVersion;
      if (version !== CHECKSUM_VERSION) {
        throw new ValidationError(
          "unsupported_checksum_version",
          `handyid: unsupported checksum version: enhanced profile supports checksum version ${version} only`,
        );
      }
    }
    if (rawMaxConsecutive != null) {
      if (rawMaxConsecutive !== 0 && rawMaxConsecutive !== 1) {
        throw new ValidationError(
          "invalid_enhanced_profile",
          `handyid: invalid enhanced profile settings: enhanced profile requires max_consecutive_same=1 (got ${rawMaxConsecutive})`,
        );
      }
      resolvedMaxConsecutive = 1;
    } else {
      resolvedMaxConsecutive = 1;
    }
    resolvedChecksumVersion = CHECKSUM_VERSION;
  } else {
    if (minLength === 0) {
      resolvedMin = MIN_LENGTH;
    }
    if (maxLength === 0) {
      resolvedMax = MAX_LENGTH;
    }
    if (
      resolvedMin < MIN_ALLOWED_LENGTH ||
      resolvedMax > MAX_ALLOWED_LENGTH ||
      resolvedMin > resolvedMax
    ) {
      throw new ValidationError(
        "invalid_length",
        `handyid: invalid length bounds: lengths must satisfy ${MIN_ALLOWED_LENGTH} <= min <= max <= ${MAX_ALLOWED_LENGTH} (got ${resolvedMin}..${resolvedMax})`,
      );
    }
  }

  if (checksumEnabled) {
    if (resolvedMin < 2) {
      throw new ValidationError(
        "invalid_length",
        `handyid: invalid length bounds: checksum-enabled IDs need min length >= 2 (one data + one checksum; got ${resolvedMin})`,
      );
    }
    if (!enhanced && explicitChecksum) {
      const version =
        rawChecksumVersion == null || rawChecksumVersion === 0
          ? CHECKSUM_VERSION
          : rawChecksumVersion;
      if (version !== CHECKSUM_VERSION) {
        throw new ValidationError(
          "unsupported_checksum_version",
          `handyid: unsupported checksum version: ${rawChecksumVersion}`,
        );
      }
    }
    resolvedChecksumVersion = CHECKSUM_VERSION;
  }

  if (readabilityEnabled && !enhanced) {
    if (rawMaxConsecutive == null || rawMaxConsecutive === 0) {
      resolvedMaxConsecutive = 2;
    } else if (rawMaxConsecutive < 1) {
      throw new ValidationError(
        "invalid_readability",
        `handyid: invalid readability options: max_consecutive_same must be >= 1 (got ${rawMaxConsecutive})`,
      );
    } else {
      resolvedMaxConsecutive = rawMaxConsecutive;
    }
  }

  return Object.freeze({
    enhanced,
    featureEnabled: checksumEnabled || readabilityEnabled,
    checksumEnabled,
    checksumVersion: checksumEnabled ? resolvedChecksumVersion : 0,
    readabilityEnabled,
    maxConsecutiveSame: readabilityEnabled ? resolvedMaxConsecutive : 0,
    minLength: resolvedMin,
    maxLength: resolvedMax,
  });
}

function verifyChecksum(bytes) {
  let state = bytes.length % BASE;
  for (let i = 0; i < bytes.length; i++) {
    const idx = ALPHABET_INDEX[bytes[i]];
    if (idx < 0) {
      return false;
    }
    state = CHECKSUM_TABLE[state][idx];
  }
  return state === 0;
}

function findReadabilityViolation(bytes, maxConsecutiveSame) {
  let last = -1;
  let runLength = 0;
  for (let i = 0; i < bytes.length; i++) {
    const byte = bytes[i];
    if (last === byte) {
      if (runLength >= maxConsecutiveSame) {
        return { byte, position: i + 1 };
      }
      runLength++;
    } else {
      runLength = 1;
    }
    last = byte;
  }
  return null;
}

function validateResolved(code, config) {
  const bytes = utf8Encoder.encode(code);
  const length = bytes.length;
  const partial = {
    code,
    data: "",
    checksum: "",
    checksumOk: false,
    readabilityOk: true,
    length,
    dataLength: 0,
    checksumVersion: 0,
  };

  if (length < config.minLength || length > config.maxLength) {
    throw new ValidationError(
      "invalid_length",
      `handyid: invalid length bounds: length ${length} is outside the allowed range ${config.minLength}..${config.maxLength}`,
      {
        input: code,
        result: partial,
        minLength: config.minLength,
        maxLength: config.maxLength,
      },
    );
  }

  for (let i = 0; i < length; i++) {
    if (ALPHABET_INDEX[bytes[i]] < 0) {
      const byte = bytes[i];
      throw new ValidationError(
        "invalid_character",
        `handyid: invalid character: character ${quoteByte(byte)} at position ${i + 1} is not in the allowed alphabet ${ALPHABET}`,
        {
          input: code,
          result: partial,
          position: i + 1,
          character: String.fromCharCode(byte),
          characterRune: decodeRuneAt(bytes, i),
          allowedAlphabet: ALPHABET,
          minLength: config.minLength,
          maxLength: config.maxLength,
        },
      );
    }
  }

  if (config.checksumEnabled) {
    partial.checksumVersion = config.checksumVersion;
    partial.data = code.slice(0, -1);
    partial.checksum = code.slice(-1);
    partial.dataLength = length - 1;
    partial.checksumOk = verifyChecksum(bytes);
    if (!partial.checksumOk) {
      throw new ValidationError("checksum_mismatch", "handyid: checksum mismatch", {
        input: code,
        result: partial,
        minLength: config.minLength,
        maxLength: config.maxLength,
        checksumVersion: config.checksumVersion,
      });
    }
  } else if (config.featureEnabled) {
    partial.data = code;
    partial.dataLength = length;
  }

  if (config.readabilityEnabled) {
    const violation = findReadabilityViolation(bytes, config.maxConsecutiveSame);
    if (violation !== null) {
      partial.readabilityOk = false;
      throw new ValidationError(
        "readability_violation",
        `handyid: readability constraint violated: character ${quoteByte(violation.byte)} repeats more than ${config.maxConsecutiveSame} times consecutively`,
        {
          input: code,
          result: partial,
          character: String.fromCharCode(violation.byte),
          characterRune: decodeRuneAt(bytes, violation.position - 1),
          position: violation.position,
          maxConsecutiveSame: config.maxConsecutiveSame,
          minLength: config.minLength,
          maxLength: config.maxLength,
        },
      );
    }
  }

  return Object.freeze({
    valid: true,
    code,
    data: partial.data,
    checksum: partial.checksum,
    checksumOk: partial.checksumOk,
    readabilityOk: partial.readabilityOk,
    length: partial.length,
    dataLength: partial.dataLength,
    checksumVersion: partial.checksumVersion,
  });
}

/**
 * Validate a code synchronously without a seed. Does not trim surrounding
 * white space; use validateCodeNormalized to trim with normalizeCode first.
 * Returns a frozen result object on success; throws ValidationError on invalid
 * codes, invalid configuration, or unsupported options, and TypeError when
 * code is not a string.
 *
 * @param {string} code
 * @param {object} [options]
 * @returns {Readonly<{
 *   valid: true,
 *   code: string,
 *   data: string,
 *   checksum: string,
 *   checksumOk: boolean,
 *   readabilityOk: boolean,
 *   length: number,
 *   dataLength: number,
 *   checksumVersion: number,
 * }>}
 */
export function validateCode(code, options = {}) {
  if (typeof code !== "string") {
    throw new TypeError("code must be a string");
  }
  const config = resolveConfig(options);
  return validateResolved(code, config);
}

/**
 * Boolean form of validateCode. Returns false for code-validation failures
 * (invalid_length, invalid_character, checksum_mismatch,
 * readability_violation) and for any non-string code value. Configuration and
 * unsupported-option errors are still thrown.
 *
 * @param {unknown} code
 * @param {object} [options]
 * @returns {boolean}
 */
export function validCode(code, options = {}) {
  if (typeof code !== "string") {
    return false;
  }
  const config = resolveConfig(options);
  try {
    validateResolved(code, config);
    return true;
  } catch (error) {
    if (error instanceof ValidationError && VALIDATION_ERROR_CODES.has(error.code)) {
      return false;
    }
    throw error;
  }
}

/**
 * Trim surrounding Unicode White_Space code points with normalizeCode, then
 * validate with validateCode. Throws TypeError when code is not a string.
 *
 * @param {string} code
 * @param {object} [options]
 * @returns {ReturnType<typeof validateCode>}
 */
export function validateCodeNormalized(code, options = {}) {
  if (typeof code !== "string") {
    throw new TypeError("code must be a string");
  }
  return validateCode(normalizeCode(code), options);
}

/**
 * Boolean form of validateCodeNormalized. Returns false for non-string code
 * values and code-validation failures; configuration and unsupported-option
 * errors are still thrown.
 *
 * @param {unknown} code
 * @param {object} [options]
 * @returns {boolean}
 */
export function validCodeNormalized(code, options = {}) {
  if (typeof code !== "string") {
    return false;
  }
  return validCode(normalizeCode(code), options);
}

/**
 * Validate using the fixed Enhanced profile: checksum v1 enabled, total
 * length 4..16, no adjacent identical characters across the whole final ID.
 * Does not trim surrounding white space; use
 * validateEnhancedCodeNormalized to trim first.
 *
 * @param {string} code
 * @returns {ReturnType<typeof validateCode>}
 */
export function validateEnhancedCode(code) {
  return validateCode(code, { enhanced: true });
}

/**
 * Boolean form of validateEnhancedCode. Returns false for non-string code
 * values and code-validation failures; configuration errors are still thrown.
 *
 * @param {unknown} code
 * @returns {boolean}
 */
export function validEnhancedCode(code) {
  return validCode(code, { enhanced: true });
}

/**
 * Trim surrounding Unicode White_Space code points with normalizeCode, then
 * validate with the fixed Enhanced profile. Throws TypeError when code is not
 * a string.
 *
 * @param {string} code
 * @returns {ReturnType<typeof validateCode>}
 */
export function validateEnhancedCodeNormalized(code) {
  if (typeof code !== "string") {
    throw new TypeError("code must be a string");
  }
  return validateEnhancedCode(normalizeCode(code));
}

/**
 * Boolean form of validateEnhancedCodeNormalized. Returns false for non-string
 * code values and code-validation failures.
 *
 * @param {unknown} code
 * @returns {boolean}
 */
export function validEnhancedCodeNormalized(code) {
  if (typeof code !== "string") {
    return false;
  }
  return validEnhancedCode(normalizeCode(code));
}
