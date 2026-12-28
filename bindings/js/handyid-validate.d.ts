/**
 * Pure-JavaScript synchronous validator for format v1 codes using the default
 * alphabet ("3457DFHJPRTaefhjnrty", base 20). No WebAssembly and no
 * dependencies.
 *
 * Supported subset:
 * - Basic: length 4..12 and default-alphabet membership.
 * - Checksum v1 (`checksum: true` or `enhanced: true`): default total length
 *   4..12 (or 4..16 for Enhanced), Damm-style check symbol verification.
 * - Readability consecutive-repeat rule: enabled only by the Enhanced profile
 *   or a truthy `readability` option (`maxConsecutiveSame` default 2; `0`
 *   selects the default 2; `1` rejects adjacent identical characters).
 *   Readability sub-options (`maxConsecutiveSame`,
 *   `maxTotalOccurrencesPerCharacter`, `forbiddenPatterns`,
 *   `checkChecksumBoundary`) are ignored while readability is disabled.
 * - Enhanced (`enhanced: true`): checksum v1, total length 4..16,
 *   `maxConsecutiveSame` fixed at 1 across the whole final ID.
 *
 * Unsupported requests throw a `ValidationError` with
 * `code === "unsupported_lite_option"`: custom alphabets, cryptographic mode,
 * producer signatures, and (when readability is enabled)
 * `maxTotalOccurrencesPerCharacter > 0`, non-empty `forbiddenPatterns`, and
 * `checkChecksumBoundary`. Use the main WebAssembly binding for those
 * features.
 *
 * `validate*` functions never trim implicitly and throw `TypeError` for a
 * non-string code. The `*Normalized` variants trim surrounding Unicode
 * white-space code points with `normalizeCode` before validating. The
 * boolean `valid*` variants accept any value and return `false` for
 * non-string codes; configuration and unsupported-option errors are still
 * thrown.
 *
 * `ValidationError` details mirror the Go `CodeError` fields:
 * `character` is the offending raw byte character (kept for backwards
 * compatibility), `characterRune` is the decoded Unicode character at the
 * offending byte position (falling back to the raw byte character when the
 * sequence is not valid UTF-8), `position` is the 1-based byte position,
 * `minLength`/`maxLength` are the effective total length bounds, and
 * `checksumVersion` is the effective checksum version for checksum failures.
 */

/** Default format v1 base-20 alphabet. */
export const ALPHABET: "3457DFHJPRTaefhjnrty";

/** Checksum algorithm version supported by this validator. */
export const CHECKSUM_VERSION: 1;

/** Minimum total code length for Basic format v1 codes (4). */
export const MIN_LENGTH: 4;

/** Maximum total code length for Basic format v1 codes (12). */
export const MAX_LENGTH: 12;

/** Minimum total code length for Enhanced profile codes (4). */
export const ENHANCED_MIN_LENGTH: 4;

/** Maximum total code length for Enhanced profile codes (16). */
export const ENHANCED_MAX_LENGTH: 16;

/** Alias of MIN_LENGTH for Basic format v1 codes (4). */
export const BASIC_MIN_LENGTH: 4;

/** Alias of MAX_LENGTH for Basic format v1 codes (12). */
export const BASIC_MAX_LENGTH: 12;

export type LiteValidationErrorCode =
  | "invalid_length"
  | "invalid_character"
  | "checksum_mismatch"
  | "readability_violation"
  | "invalid_readability"
  | "invalid_enhanced_profile"
  | "unsupported_checksum_version"
  | "unsupported_lite_option";

export interface LiteValidateOptions {
  /** Fixed Enhanced profile (checksum v1 + no adjacent repeats, 4..16). */
  enhanced?: boolean;
  /** Enable checksum v1 verification. */
  checksum?: boolean;
  /** Checksum version; 0 or 1 (default 1). */
  checksumVersion?: number;
  /** Enable the readability consecutive-repeat rule. */
  readability?: boolean;
  /**
   * Maximum consecutive identical characters across the whole final ID.
   * Ignored while readability is disabled. Defaults to 2 when readability is
   * enabled; 0 also selects 2.
   */
  maxConsecutiveSame?: number;
  /**
   * Ignored while readability is disabled. When readability is enabled, only
   * 0 (unlimited, the default) is supported; positive values throw
   * `unsupported_lite_option` and negative values throw `invalid_readability`.
   */
  maxTotalOccurrencesPerCharacter?: number;
  /**
   * Ignored while readability is disabled. When readability is enabled, only
   * an empty array is supported; non-empty arrays throw
   * `unsupported_lite_option`.
   */
  forbiddenPatterns?: readonly string[];
  /** Minimum total code length (default 4; Enhanced 4, valid 2..16). */
  minLength?: number;
  /** Maximum total code length (default 12; Enhanced 16, valid up to 16). */
  maxLength?: number;
}

export interface LiteValidationResult {
  readonly valid: true;
  readonly code: string;
  readonly data: string;
  readonly checksum: string;
  readonly checksumOk: boolean;
  readonly readabilityOk: boolean;
  readonly length: number;
  readonly dataLength: number;
  readonly checksumVersion: number;
}

export type LitePartialValidationResult = Readonly<
  { readonly valid: false } & Partial<Omit<LiteValidationResult, "valid">>
>;

/**
 * Thrown by validateCode for invalid codes, invalid option configuration, and
 * unsupported lite-validator options. `.valid` is always false; `.result`
 * carries the partial validation result when a code check failed.
 *
 * `character` is the offending raw byte character; `characterRune` is the
 * decoded Unicode character at the offending byte position (falling back to
 * the raw byte character when the bytes are not valid UTF-8). `minLength` and
 * `maxLength` report the effective length bounds for code-validation errors;
 * `checksumVersion` reports the effective checksum version for checksum
 * failures.
 */
export class ValidationError extends Error {
  readonly code: LiteValidationErrorCode | string;
  readonly valid: false;
  readonly result?: LitePartialValidationResult;
  readonly details?: Readonly<Record<string, unknown>>;
  readonly position?: number;
  readonly character?: string;
  readonly characterRune?: string;
  readonly allowedAlphabet?: string;
  readonly maxConsecutiveSame?: number;
  readonly minLength?: number;
  readonly maxLength?: number;
  readonly checksumVersion?: number;
  constructor(
    code: LiteValidationErrorCode | string,
    message: string,
    details?: {
      input?: string;
      result?: Record<string, unknown>;
      position?: number;
      character?: string;
      characterRune?: string;
      allowedAlphabet?: string;
      maxConsecutiveSame?: number;
      minLength?: number;
      maxLength?: number;
      checksumVersion?: number;
    },
  );
}

/**
 * Trim surrounding Unicode White_Space code points using Go strings.TrimSpace
 * semantics (U+FEFF is not trimmed); case is preserved and no validation
 * occurs. Throws TypeError for non-string input.
 */
export function normalizeCode(input: string): string;

/**
 * Validate a code synchronously without trimming and return a frozen result
 * object. Throws ValidationError on invalid codes or invalid/unsupported
 * options, and TypeError when code is not a string.
 */
export function validateCode(code: string, options?: LiteValidateOptions): LiteValidationResult;

/**
 * Boolean form of validateCode. Returns false for code-validation failures
 * (invalid_length, invalid_character, checksum_mismatch,
 * readability_violation) and for non-string code values; configuration and
 * unsupported-option errors still throw.
 */
export function validCode(code: unknown, options?: LiteValidateOptions): boolean;

/**
 * Trim surrounding Unicode white space with normalizeCode, then validate with
 * validateCode. Throws TypeError when code is not a string.
 */
export function validateCodeNormalized(code: string, options?: LiteValidateOptions): LiteValidationResult;

/**
 * Boolean form of validateCodeNormalized. Returns false for non-string code
 * values and code-validation failures; configuration and unsupported-option
 * errors still throw.
 */
export function validCodeNormalized(code: unknown, options?: LiteValidateOptions): boolean;

/**
 * Validate with the fixed Enhanced profile without trimming. Throws TypeError
 * when code is not a string.
 */
export function validateEnhancedCode(code: string): LiteValidationResult;

/**
 * Boolean form of validateEnhancedCode. Returns false for non-string code
 * values and code-validation failures.
 */
export function validEnhancedCode(code: unknown): boolean;

/**
 * Trim surrounding Unicode white space with normalizeCode, then validate with
 * the fixed Enhanced profile. Throws TypeError when code is not a string.
 */
export function validateEnhancedCodeNormalized(code: string): LiteValidationResult;

/**
 * Boolean form of validateEnhancedCodeNormalized. Returns false for
 * non-string code values and code-validation failures.
 */
export function validEnhancedCodeNormalized(code: unknown): boolean;
