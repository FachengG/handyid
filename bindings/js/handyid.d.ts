export type HandyIDErrorCode =
  | "invalid_seed"
  | "invalid_alphabet"
  | "invalid_length"
  | "exhausted"
  | "invalid_code"
  | "invalid_slot"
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
}

export interface ValidateResult {
  readonly code: string;
  readonly slot: bigint;
  readonly valid: true;
}

export interface LengthOptions {
  /** Minimum code length; omit or 0 selects the default 4. */
  minLength?: number;
  /** Maximum code length; omit or 0 selects the default 12. */
  maxLength?: number;
}

export interface ValidateOptions extends LengthOptions {
  trim?: boolean;
  /** Optional custom alphabet; omit or pass "" for the default alphabet. */
  alphabet?: string;
}

export interface LoadOptions {
  wasmURL?: string | URL;
  wasmExecURL?: string | URL;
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
}

export function loadHandyID(options?: LoadOptions): Promise<HandyID>;

export default loadHandyID;
