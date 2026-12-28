export type HandyIDErrorCode =
  | "invalid_seed"
  | "invalid_alphabet"
  | "invalid_length"
  | "exhausted"
  | "invalid_code"
  | "invalid_slot"
  | "checksum_mismatch"
  | "checksum_not_enabled"
  | "invalid_character"
  | "unsupported_checksum_base"
  | "unsupported_checksum_version"
  | "readability_violation"
  | "invalid_readability"
  | "readability_capacity"
  | "unknown_format_version"
  | "profile_required"
  | "unknown_key_id"
  | "invalid_profile"
  | "invalid_structured_seed"
  | "unsupported_seed_version"
  | "unsupported_encoding_algorithm"
  | "structured_seed_hash_mismatch"
  | "unsupported_seed_config_field"
  | "structured_seed_options_conflict"
  | "invalid_enhanced_profile"
  | "invalid_master_seed"
  | "signature_verification_failed"
  | "trusted_public_key_required"
  | "invalid_private_key"
  | "invalid_public_key"
  | "unsupported_signature_algorithm"
  | "unsupported_signature_version"
  | "malformed_signature_block"
  | "cryptographic_seed_required"
  | "cryptographic_domain"
  | "unsupported_cryptographic_suite"
  | "capacity_overflow"
  | "internal"
  | "runtime_error";

export class HandyIDError extends Error {
  readonly code: HandyIDErrorCode;
  constructor(code: HandyIDErrorCode | string, message: string);
}

export interface HandyIDConstants {
  readonly formatVersion: number;
  readonly minLength: number;
  readonly maxLength: number;
  readonly totalSlots: bigint;
  readonly baseAlphabet: string;
  readonly checksumDefaultVersion: number;
  readonly checksumWidth: number;
}

export interface ValidateResult {
  readonly code: string;
  readonly slot: bigint;
  readonly valid: true;
}

export interface LengthOptions {
  minLength?: number;
  maxLength?: number;
}

export interface ValidateOptions extends LengthOptions {
  trim?: boolean;
  alphabet?: string;
}

export interface FeatureOptions extends LengthOptions {
  /** Use the fixed Enhanced profile (checksum + no adjacent repeats, 4..16). */
  enhanced?: boolean;
  /** Enable the optional Cryptographic mode (FF1/AES-256 cycle walking; requires a Structured Seed). */
  cryptographic?: boolean;
  /** Enable the optional checksum feature (default false). */
  checksum?: boolean;
  checksumVersion?: number;
  /** Enable optional Readability Optimization (default false). */
  readability?: boolean;
  maxConsecutiveSame?: number;
  maxOccurrences?: number;
  forbiddenPatterns?: readonly string[];
  checkChecksumBoundary?: boolean;
  alphabet?: string;
}

export interface CorrectionOptions extends FeatureOptions {
  expectedLength?: number;
  includeNonAdjacent?: boolean;
}

export interface FeatureValidationResult {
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

export interface ChecksumValidationResult {
  readonly valid: true;
  readonly code: string;
  readonly data: string;
  readonly checksum: string;
  readonly checksumOk: boolean;
  readonly length: number;
  readonly dataLength: number;
  readonly checksumVersion: number;
}

export interface CorrectionCandidate {
  readonly code: string;
  readonly operation: string;
  readonly position?: number;
  readonly target_position?: number;
  readonly character?: string;
}

export interface CorrectionResult {
  readonly input: string;
  readonly status:
    | "VALID"
    | "NO_CANDIDATE"
    | "UNIQUE_CANDIDATE"
    | "MULTIPLE_CANDIDATES"
    | "INVALID_LENGTH"
    | "INVALID_CHARACTER";
  readonly candidates: readonly CorrectionCandidate[];
  readonly count: number;
  readonly unique: boolean;
  readonly checksum_validated: boolean;
}

export interface SeedInspectResult {
  readonly kind: "legacy" | "structured";
  readonly legacy?: boolean;
  readonly structured?: boolean;
  readonly version?: number;
  readonly identifier?: string;
  readonly algorithm?: string;
  readonly hash?: string;
  readonly hash_valid?: boolean;
  readonly configuration?: unknown;
}

export interface Ed25519KeyPair {
  readonly public_key: string;
  readonly private_key: string;
  readonly key_fingerprint: string;
}

export interface SignatureVerificationResult {
  readonly state:
    | "unsigned"
    | "signed_not_verified"
    | "valid"
    | "invalid"
    | "unsupported_algorithm"
    | "unsupported_version"
    | "malformed";
  readonly signed: boolean;
  readonly verified: boolean;
  readonly algorithm?: string;
  readonly version?: string;
  readonly key_id?: string;
  readonly reason?: string;
  readonly ok?: boolean;
  readonly error?: string;
}

export interface LoadOptions {
  wasmURL?: string | URL;
  wasmExecURL?: string | URL;
  wasmBytes?: ArrayBuffer | ArrayBufferView;
}

export interface HandyID {
  readonly constants: HandyIDConstants;
  normalize(input: string): string;
  alphabet(seed: string, alphabet?: string, options?: LengthOptions): string;
  encode(
    seed: string,
    slot: bigint | number | string,
    alphabet?: string,
    options?: LengthOptions,
  ): string;
  decode(seed: string, code: string, alphabet?: string, options?: LengthOptions): bigint;
  validate(seed: string, input: string, options?: ValidateOptions): ValidateResult;
  valid(seed: string, input: string, options?: ValidateOptions): boolean;
  totalSlots(alphabet?: string, options?: LengthOptions): bigint;

  // Optional features (all disabled by default)
  capacityForOptions(alphabet?: string, options?: FeatureOptions): bigint;
  alphabetWithFeatures(seed: string, alphabet?: string, options?: FeatureOptions): string;
  encodeWithFeatures(
    seed: string,
    slot: bigint | number | string,
    alphabet?: string,
    options?: FeatureOptions,
  ): string;
  decodeWithFeatures(
    seed: string,
    code: string,
    alphabet?: string,
    options?: FeatureOptions,
  ): bigint;
  validateCode(code: string, alphabet?: string, options?: FeatureOptions): FeatureValidationResult;
  validCode(code: string, alphabet?: string, options?: FeatureOptions): boolean;
  validateChecksum(
    code: string,
    alphabet?: string,
    options?: FeatureOptions,
  ): ChecksumValidationResult;
  suggestCorrections(
    input: string,
    alphabet?: string,
    options?: CorrectionOptions,
  ): CorrectionResult;

  // Local profiles
  profileActiveKeyID(path: string): string;
  profileEncode(path: string, keyID: string, slot: bigint | number | string): string;
  profileDecode(path: string, keyID: string, formatVersion: number, code: string): bigint;

  // Structured Seeds
  structureSeed(randomMaterial: string, alphabet?: string, options?: FeatureOptions): string;
  generateSeed(alphabet?: string, options?: FeatureOptions): string;
  /** Generate a plain seed: 32 lowercase hex characters from 16 random bytes. */
  generatePlainSeed(): string;
  migrateLegacySeed(legacySeed: string, alphabet?: string, options?: FeatureOptions): string;
  inspectSeed(value: string): SeedInspectResult;
  seedEncode(seed: string, slot: bigint | number | string): string;
  seedDecode(seed: string, code: string): bigint;
  seedValidate(seed: string, code: string): boolean;
  seedKeygen(): Ed25519KeyPair;
  seedSign(seed: string, privateKey: string, keyID?: string): string;
  seedVerify(seed: string, publicKey?: string): SignatureVerificationResult;
  seedRemoveSignature(seed: string): { readonly seed: string; readonly removed: boolean };
}

export function loadHandyID(options?: LoadOptions): Promise<HandyID>;

export default loadHandyID;
