"""Python bindings for handyid via the precompiled C shared library.

Examples
--------
    from handyid import HandyID, decode, encode

    code = encode("42", 1)                    # "y4PR"
    assert decode("42", code) == 1

    validator = HandyID("42")
    result = validator.validate("  jk9P\\n", trim=True)
    assert (result.code, result.slot) == ("y4PR", 1)
    assert validator.valid("Hae3") is True

The library is loaded from ``HANDYID_LIBRARY`` when set, otherwise from
``dist/c/<os>-<arch>/libhandyid.{dylib,so}`` (``handyid.dll`` on Windows)
relative to this repository. Build the shared library first with
``./scripts/build-dist.sh`` or ``make dist``.

All calls are stateless on the C side: each call re-derives the seed state in
Go (about a microsecond). The Python objects are immutable and thread-safe.
"""

from __future__ import annotations

import base64
import ctypes
import hashlib
import json
import os
import secrets
import sys
from pathlib import Path
from typing import Any, Final, NamedTuple

__all__ = [
    "FORMAT_VERSION",
    "MIN_LENGTH",
    "MAX_LENGTH",
    "TOTAL_SLOTS",
    "BASE_ALPHABET",
    "CHECKSUM_DEFAULT_VERSION",
    "CHECKSUM_WIDTH",
    "HandyID",
    "ValidationResult",
    "HandyIDError",
    "LibraryError",
    "InvalidSeedError",
    "ExhaustedError",
    "InvalidCodeError",
    "InvalidAlphabetError",
    "InvalidLengthError",
    "ChecksumMismatchError",
    "ChecksumNotEnabledError",
    "InvalidCharacterError",
    "UnsupportedChecksumBaseError",
    "UnsupportedChecksumVersionError",
    "ReadabilityViolationError",
    "InvalidReadabilityError",
    "ReadabilityCapacityError",
    "UnknownFormatVersionError",
    "ProfileRequiredError",
    "UnknownKeyIDError",
    "InvalidProfileError",
    "InvalidStructuredSeedError",
    "UnsupportedSeedVersionError",
    "UnsupportedEncodingAlgorithmError",
    "StructuredSeedHashMismatchError",
    "UnsupportedSeedConfigFieldError",
    "StructuredSeedOptionsConflictError",
    "FeatureGenerator",
    "FeatureValidation",
    "total_slots",
    "encode",
    "decode",
    "validate",
    "valid",
    "normalize",
    "validate_seed",
    "generate_plain_seed",
    "capacity_for_options",
    "encode_with_features",
    "decode_with_features",
    "validate_code",
    "valid_code",
    "validate_checksum",
    "suggest_corrections",
    "profile_active_key_id",
    "profile_encode",
    "profile_decode",
    "structure_seed",
    "generate_seed",
    "migrate_legacy_seed",
    "inspect_seed",
    "seed_encode",
    "seed_decode",
    "seed_validate",
    "seed_keygen",
    "seed_sign",
    "seed_verify",
    "seed_remove_signature",
    "ed25519_key_fingerprint",
    "SignatureVerificationFailedError",
    "TrustedPublicKeyRequiredError",
    "InvalidPrivateKeyError",
    "InvalidPublicKeyError",
    "UnsupportedSignatureAlgorithmError",
    "UnsupportedSignatureVersionError",
    "MalformedSignatureBlockError",
    "CapacityOverflowError",
    "CryptographicSeedRequiredError",
    "CryptographicDomainError",
    "UnsupportedCryptographicSuiteError",
]

# Status codes owned by cmd/cshared/main.go.
_STATUS_OK: Final = 0
_STATUS_INVALID_SEED: Final = -1
_STATUS_EXHAUSTED: Final = -2
_STATUS_INVALID_CODE: Final = -3
_STATUS_BUFFER_TOO_SMALL: Final = -4
_STATUS_INVALID_ALPHABET: Final = -6
_STATUS_INVALID_LENGTH: Final = -7
_STATUS_CHECKSUM_MISMATCH: Final = -8
_STATUS_INVALID_CHARACTER: Final = -9
_STATUS_UNSUPPORTED_CHECKSUM_BASE: Final = -11
_STATUS_UNSUPPORTED_CHECKSUM_VERSION: Final = -12
_STATUS_UNKNOWN_FORMAT_VERSION: Final = -13
_STATUS_PROFILE_REQUIRED: Final = -14
_STATUS_UNKNOWN_KEY_ID: Final = -15
_STATUS_INVALID_PROFILE: Final = -16
_STATUS_READABILITY_VIOLATION: Final = -17
_STATUS_INVALID_READABILITY: Final = -18
_STATUS_READABILITY_CAPACITY: Final = -19
_STATUS_CHECKSUM_NOT_ENABLED: Final = -20
_STATUS_INVALID_STRUCTURED_SEED: Final = -21
_STATUS_UNSUPPORTED_SEED_VERSION: Final = -22
_STATUS_UNSUPPORTED_ENCODING_ALGORITHM: Final = -23
_STATUS_STRUCTURED_SEED_HASH_MISMATCH: Final = -24
_STATUS_UNSUPPORTED_SEED_CONFIG_FIELD: Final = -25
_STATUS_STRUCTURED_SEED_OPTIONS_CONFLICT: Final = -26
_STATUS_SIGNATURE_VERIFICATION_FAILED: Final = -29
_STATUS_TRUSTED_PUBLIC_KEY_REQUIRED: Final = -30
_STATUS_INVALID_PRIVATE_KEY: Final = -31
_STATUS_INVALID_PUBLIC_KEY: Final = -32
_STATUS_UNSUPPORTED_SIGNATURE_ALGORITHM: Final = -33
_STATUS_UNSUPPORTED_SIGNATURE_VERSION: Final = -34
_STATUS_MALFORMED_SIGNATURE_BLOCK: Final = -35
_STATUS_CAPACITY_OVERFLOW: Final = -36
_STATUS_CRYPTOGRAPHIC_SEED_REQUIRED: Final = -37
_STATUS_CRYPTOGRAPHIC_DOMAIN: Final = -38
_STATUS_UNSUPPORTED_CRYPTOGRAPHIC_SUITE: Final = -39

_INT64_MIN: Final = -(1 << 63)
_INT64_MAX: Final = (1 << 63) - 1
_INT32_MIN: Final = -(1 << 31)
_INT32_MAX: Final = (1 << 31) - 1
_CODE_BUFFER_SIZE: Final = 64  # default MaxLength(12) + NUL; custom max is 32 + NUL
_ALPHABET_BUFFER_SIZE: Final = 128  # up to 94 printable ASCII chars + NUL
_CORRECTION_JSON_BUFFER_SIZE: Final = 1 << 20


class HandyIDError(Exception):
    """Base error for handyid failures."""

    code: str = "error"


class LibraryError(HandyIDError):
    """Raised when the compiled shared library cannot be located or loaded."""

    code: str = "library_not_found"


class InvalidSeedError(HandyIDError):
    """Seed is empty or whitespace-only."""

    code: str = "invalid_seed"


class ExhaustedError(HandyIDError):
    """Slot is outside [1, TOTAL_SLOTS] or outside signed 64-bit range."""

    code: str = "exhausted"


class InvalidCodeError(HandyIDError):
    """Code does not match the configured 4..12 character alphabet format."""

    code: str = "invalid_code"


class InvalidAlphabetError(HandyIDError):
    """Custom alphabet has invalid characters, duplicates, or overflows capacity."""

    code: str = "invalid_alphabet"


class InvalidLengthError(HandyIDError):
    """Custom length bounds are invalid or overflow int64 capacity/round arithmetic."""

    code: str = "invalid_length"


class ChecksumMismatchError(HandyIDError):
    """Checksum feature: checksum character does not match the data."""

    code: str = "checksum_mismatch"


class InvalidCharacterError(HandyIDError):
    """Code contains a character outside the configured alphabet."""

    code: str = "invalid_character"


class UnsupportedChecksumBaseError(HandyIDError):
    """Alphabet size has no verified checksum quasigroup (checksum supports 20)."""

    code: str = "unsupported_checksum_base"


class UnsupportedChecksumVersionError(HandyIDError):
    """Unknown checksum algorithm version."""

    code: str = "unsupported_checksum_version"


class UnknownFormatVersionError(HandyIDError):
    """Profile format version is not the supported format version 1."""

    code: str = "unknown_format_version"


class ProfileRequiredError(HandyIDError):
    """An explicit profile key ID is required."""

    code: str = "profile_required"


class UnknownKeyIDError(HandyIDError):
    """Profile key ID is not present in the profile file."""

    code: str = "unknown_key_id"


class InvalidProfileError(HandyIDError):
    """Profile file is malformed or inconsistent."""

    code: str = "invalid_profile"


class ChecksumNotEnabledError(HandyIDError):
    """ValidateChecksum called while the checksum feature is disabled."""

    code: str = "checksum_not_enabled"


class ReadabilityViolationError(HandyIDError):
    """Code violates the configured Readability Optimization rules."""

    code: str = "readability_violation"


class InvalidReadabilityError(HandyIDError):
    """Readability options are invalid."""

    code: str = "invalid_readability"


class ReadabilityCapacityError(HandyIDError):
    """Readability rules leave zero valid strings for a length segment."""

    code: str = "readability_capacity"


class InvalidStructuredSeedError(HandyIDError):
    """Malformed Structured Seed."""

    code: str = "invalid_structured_seed"


class UnsupportedSeedVersionError(HandyIDError):
    """Unsupported Structured Seed structure/config version."""

    code: str = "unsupported_seed_version"


class UnsupportedEncodingAlgorithmError(HandyIDError):
    """Unsupported encoding algorithm identifier in Structured Seed."""

    code: str = "unsupported_encoding_algorithm"


class StructuredSeedHashMismatchError(HandyIDError):
    """Structured Seed SHA-256 integrity check failed."""

    code: str = "structured_seed_hash_mismatch"


class UnsupportedSeedConfigFieldError(HandyIDError):
    """Structured Seed configuration contains an unknown field."""

    code: str = "unsupported_seed_config_field"


class StructuredSeedOptionsConflictError(HandyIDError):
    """Explicit options conflict with Structured Seed configuration."""

    code: str = "structured_seed_options_conflict"


class SignatureVerificationFailedError(HandyIDError):
    """Ed25519 signature verification failed."""

    code: str = "signature_verification_failed"


class TrustedPublicKeyRequiredError(HandyIDError):
    """A trusted Ed25519 public key is required to verify a signed seed."""

    code: str = "trusted_public_key_required"


class InvalidPrivateKeyError(HandyIDError):
    """Malformed Ed25519 private key."""

    code: str = "invalid_private_key"


class InvalidPublicKeyError(HandyIDError):
    """Malformed Ed25519 public key."""

    code: str = "invalid_public_key"


class UnsupportedSignatureAlgorithmError(HandyIDError):
    """Unsupported Structured Seed signature algorithm."""

    code: str = "unsupported_signature_algorithm"


class UnsupportedSignatureVersionError(HandyIDError):
    """Unsupported Structured Seed signature version."""

    code: str = "unsupported_signature_version"


class MalformedSignatureBlockError(HandyIDError):
    """Malformed Structured Seed signature block."""

    code: str = "malformed_signature_block"


class CapacityOverflowError(HandyIDError):
    """Capacity exceeds the temporary two-int64 (128-bit) limit."""

    code: str = "capacity_overflow"


class CryptographicSeedRequiredError(HandyIDError):
    """Cryptographic mode requires a high-entropy Structured Seed."""

    code: str = "cryptographic_seed_required"


class CryptographicDomainError(HandyIDError):
    """Cryptographic mode binary FF1 domain is too small."""

    code: str = "cryptographic_domain"


class UnsupportedCryptographicSuiteError(HandyIDError):
    """Unsupported cryptographic suite identifier."""

    code: str = "unsupported_cryptographic_suite"


_ERRORS: Final = {
    _STATUS_INVALID_SEED: (InvalidSeedError, InvalidSeedError.code, "seed is required"),
    _STATUS_EXHAUSTED: (ExhaustedError, ExhaustedError.code, "identifier slot space exhausted"),
    _STATUS_INVALID_CODE: (InvalidCodeError, InvalidCodeError.code, "invalid identifier code"),
    _STATUS_INVALID_ALPHABET: (
        InvalidAlphabetError,
        InvalidAlphabetError.code,
        "invalid alphabet",
    ),
    _STATUS_INVALID_LENGTH: (
        InvalidLengthError,
        InvalidLengthError.code,
        "invalid length bounds",
    ),
    _STATUS_CHECKSUM_MISMATCH: (
        ChecksumMismatchError,
        ChecksumMismatchError.code,
        "checksum mismatch",
    ),
    _STATUS_INVALID_CHARACTER: (
        InvalidCharacterError,
        InvalidCharacterError.code,
        "invalid character",
    ),
    _STATUS_UNSUPPORTED_CHECKSUM_BASE: (
        UnsupportedChecksumBaseError,
        UnsupportedChecksumBaseError.code,
        "unsupported checksum alphabet size",
    ),
    _STATUS_UNSUPPORTED_CHECKSUM_VERSION: (
        UnsupportedChecksumVersionError,
        UnsupportedChecksumVersionError.code,
        "unsupported checksum version",
    ),
    _STATUS_UNKNOWN_FORMAT_VERSION: (
        UnknownFormatVersionError,
        UnknownFormatVersionError.code,
        "unknown format version",
    ),
    _STATUS_PROFILE_REQUIRED: (
        ProfileRequiredError,
        ProfileRequiredError.code,
        "key ID is required",
    ),
    _STATUS_UNKNOWN_KEY_ID: (
        UnknownKeyIDError,
        UnknownKeyIDError.code,
        "unknown key ID",
    ),
    _STATUS_INVALID_PROFILE: (
        InvalidProfileError,
        InvalidProfileError.code,
        "invalid profile",
    ),
    _STATUS_READABILITY_VIOLATION: (
        ReadabilityViolationError,
        ReadabilityViolationError.code,
        "readability constraint violated",
    ),
    _STATUS_INVALID_READABILITY: (
        InvalidReadabilityError,
        InvalidReadabilityError.code,
        "invalid readability options",
    ),
    _STATUS_READABILITY_CAPACITY: (
        ReadabilityCapacityError,
        ReadabilityCapacityError.code,
        "readability rules leave zero capacity",
    ),
    _STATUS_CHECKSUM_NOT_ENABLED: (
        ChecksumNotEnabledError,
        ChecksumNotEnabledError.code,
        "checksum feature is not enabled",
    ),
    _STATUS_INVALID_STRUCTURED_SEED: (
        InvalidStructuredSeedError,
        InvalidStructuredSeedError.code,
        "invalid structured seed",
    ),
    _STATUS_UNSUPPORTED_SEED_VERSION: (
        UnsupportedSeedVersionError,
        UnsupportedSeedVersionError.code,
        "unsupported structured seed version",
    ),
    _STATUS_UNSUPPORTED_ENCODING_ALGORITHM: (
        UnsupportedEncodingAlgorithmError,
        UnsupportedEncodingAlgorithmError.code,
        "unsupported encoding algorithm",
    ),
    _STATUS_STRUCTURED_SEED_HASH_MISMATCH: (
        StructuredSeedHashMismatchError,
        StructuredSeedHashMismatchError.code,
        "structured seed integrity check failed",
    ),
    _STATUS_UNSUPPORTED_SEED_CONFIG_FIELD: (
        UnsupportedSeedConfigFieldError,
        UnsupportedSeedConfigFieldError.code,
        "unsupported structured seed configuration field",
    ),
    _STATUS_STRUCTURED_SEED_OPTIONS_CONFLICT: (
        StructuredSeedOptionsConflictError,
        StructuredSeedOptionsConflictError.code,
        "explicit options conflict with structured seed configuration",
    ),
    _STATUS_SIGNATURE_VERIFICATION_FAILED: (
        SignatureVerificationFailedError, "signature_verification_failed", "signature verification failed",
    ),
    _STATUS_TRUSTED_PUBLIC_KEY_REQUIRED: (
        TrustedPublicKeyRequiredError, "trusted_public_key_required", "trusted public key is required",
    ),
    _STATUS_INVALID_PRIVATE_KEY: (InvalidPrivateKeyError, "invalid_private_key", "invalid ed25519 private key"),
    _STATUS_INVALID_PUBLIC_KEY: (InvalidPublicKeyError, "invalid_public_key", "invalid ed25519 public key"),
    _STATUS_UNSUPPORTED_SIGNATURE_ALGORITHM: (
        UnsupportedSignatureAlgorithmError, "unsupported_signature_algorithm", "unsupported signature algorithm",
    ),
    _STATUS_UNSUPPORTED_SIGNATURE_VERSION: (
        UnsupportedSignatureVersionError, "unsupported_signature_version", "unsupported signature version",
    ),
    _STATUS_MALFORMED_SIGNATURE_BLOCK: (
        MalformedSignatureBlockError, "malformed_signature_block", "malformed signature block",
    ),
    _STATUS_CAPACITY_OVERFLOW: (
        CapacityOverflowError, "capacity_overflow", "capacity exceeds two int64 (128-bit) limit",
    ),
    _STATUS_CRYPTOGRAPHIC_SEED_REQUIRED: (
        CryptographicSeedRequiredError, "cryptographic_seed_required",
        "cryptographic mode requires a high-entropy structured seed",
    ),
    _STATUS_CRYPTOGRAPHIC_DOMAIN: (
        CryptographicDomainError, "cryptographic_domain",
        "cryptographic mode domain is too small",
    ),
    _STATUS_UNSUPPORTED_CRYPTOGRAPHIC_SUITE: (
        UnsupportedCryptographicSuiteError, "unsupported_cryptographic_suite",
        "unsupported cryptographic suite",
    ),
}


def _machine_arch() -> str:
    if hasattr(os, "uname"):
        machine = os.uname().machine.lower()
    else:
        machine = (
            os.environ.get("PROCESSOR_ARCHITEW6432")
            or os.environ.get("PROCESSOR_ARCHITECTURE")
            or ""
        ).lower()
    return {
        "x86_64": "amd64",
        "amd64": "amd64",
        "arm64": "arm64",
        "aarch64": "arm64",
    }.get(machine, machine)


def _library_candidates() -> list[Path]:
    module_dir = Path(__file__).resolve().parent
    root = module_dir.parents[1] if module_dir.name == "handyid" else module_dir.parents[1]
    arch = _machine_arch()
    dist = root / "dist" / "c"
    system = sys.platform
    if system == "darwin":
        names = ("libhandyid.dylib",)
        platform_dir = f"darwin-{arch}"
    elif system.startswith("linux"):
        names = ("libhandyid.so",)
        platform_dir = f"linux-{arch}"
    elif system.startswith(("win32", "cygwin", "msys")):
        names = ("handyid.dll", "libhandyid.dll")
        platform_dir = f"windows-{arch}"
    else:
        names = ("libhandyid.so",)
        platform_dir = f"{system.lower()}-{arch}"
    candidates = [module_dir / "native" / name for name in names]
    candidates.extend(dist / platform_dir / name for name in names)
    # Also accept another prebuilt directory in dist/c with the same OS family
    # (for example when running an x86_64 build under emulation).
    if dist.is_dir():
        for child in sorted(dist.iterdir()):
            if child.is_dir() and child not in (dist / platform_dir,):
                candidates.extend(child / name for name in names)
    return candidates


def _load_library() -> ctypes.CDLL:
    override = os.environ.get("HANDYID_LIBRARY")
    if override:
        path = Path(override)
        if not path.is_file():
            raise LibraryError(f"HANDYID_LIBRARY does not point to a file: {path}")
        return ctypes.CDLL(str(path))
    candidates = _library_candidates()
    for candidate in candidates:
        if candidate.is_file():
            return ctypes.CDLL(str(candidate))
    tried = "\n  ".join(str(candidate) for candidate in candidates)
    raise LibraryError(
        "could not find the handyid shared library; run ./scripts/build-dist.sh "
        "or set HANDYID_LIBRARY. Tried:\n  " + tried
    )


_lib = _load_library()

_lib.handyid_format_version.argtypes = []
_lib.handyid_format_version.restype = ctypes.c_int
_lib.handyid_min_length.argtypes = []
_lib.handyid_min_length.restype = ctypes.c_int
_lib.handyid_max_length.argtypes = []
_lib.handyid_max_length.restype = ctypes.c_int
_lib.handyid_total_slots.argtypes = []
_lib.handyid_total_slots.restype = ctypes.c_longlong
_lib.handyid_validate_seed.argtypes = [ctypes.c_char_p]
_lib.handyid_validate_seed.restype = ctypes.c_int
_lib.handyid_base_alphabet.argtypes = [ctypes.c_void_p, ctypes.c_size_t]
_lib.handyid_base_alphabet.restype = ctypes.c_int
_lib.handyid_alphabet.argtypes = [ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t]
_lib.handyid_alphabet.restype = ctypes.c_int
_lib.handyid_shuffled_alphabet.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_shuffled_alphabet.restype = ctypes.c_int
_lib.handyid_shuffled_alphabet_with_options.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.c_int,
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_shuffled_alphabet_with_options.restype = ctypes.c_int
_lib.handyid_encode_with_options.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.c_int,
    ctypes.c_longlong,
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_encode_with_options.restype = ctypes.c_int
_lib.handyid_decode_with_options.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.c_int,
    ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_decode_with_options.restype = ctypes.c_int
_lib.handyid_validate_with_options.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.c_int,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.POINTER(ctypes.c_longlong),
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_validate_with_options.restype = ctypes.c_int
_lib.handyid_total_slots_for_options.argtypes = [
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.c_int,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_total_slots_for_options.restype = ctypes.c_int
_lib.handyid_encode.argtypes = [
    ctypes.c_char_p,
    ctypes.c_longlong,
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_encode.restype = ctypes.c_int
_lib.handyid_encode_with_alphabet.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_longlong,
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_encode_with_alphabet.restype = ctypes.c_int
_lib.handyid_decode.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_decode.restype = ctypes.c_int
_lib.handyid_decode_with_alphabet.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_decode_with_alphabet.restype = ctypes.c_int
_lib.handyid_validate.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.POINTER(ctypes.c_longlong),
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_validate.restype = ctypes.c_int
_lib.handyid_validate_with_alphabet.argtypes = [
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_char_p,
    ctypes.c_int,
    ctypes.POINTER(ctypes.c_longlong),
    ctypes.c_void_p,
    ctypes.c_size_t,
]
_lib.handyid_validate_with_alphabet.restype = ctypes.c_int
_lib.handyid_normalize.argtypes = [ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t]
_lib.handyid_normalize.restype = ctypes.c_int
_lib.handyid_valid_code.argtypes = [ctypes.c_char_p]
_lib.handyid_valid_code.restype = ctypes.c_int

# Optional feature and Structured Seed ABI.
_lib.handyid_checksum_default_version.argtypes = []
_lib.handyid_checksum_default_version.restype = ctypes.c_int
_lib.handyid_checksum_width.argtypes = []
_lib.handyid_checksum_width.restype = ctypes.c_int
_lib.handyid_capacity_for_options.argtypes = [
    ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_capacity_for_options.restype = ctypes.c_int
_lib.handyid_capacity_for_options_128.argtypes = [
    ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong), ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_capacity_for_options_128.restype = ctypes.c_int
_lib.handyid_shuffled_alphabet_with_features.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_shuffled_alphabet_with_features.restype = ctypes.c_int
_lib.handyid_encode_with_features.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_longlong, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_encode_with_features.restype = ctypes.c_int
_lib.handyid_decode_with_features.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_char_p, ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_decode_with_features.restype = ctypes.c_int
_lib.handyid_validate_code_with_features.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
]
_lib.handyid_validate_code_with_features.restype = ctypes.c_int
_lib.handyid_validate_checksum.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
]
_lib.handyid_validate_checksum.restype = ctypes.c_int
_lib.handyid_suggest_corrections_json.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_suggest_corrections_json.restype = ctypes.c_int
_lib.handyid_profile_active_key_id.argtypes = [
    ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_profile_active_key_id.restype = ctypes.c_int
_lib.handyid_profile_encode.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_longlong,
    ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_profile_encode.restype = ctypes.c_int
_lib.handyid_profile_decode.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_char_p,
    ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_profile_decode.restype = ctypes.c_int
_lib.handyid_seed_structure.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_structure.restype = ctypes.c_int
_lib.handyid_seed_generate.argtypes = [
    ctypes.c_char_p, ctypes.c_int, ctypes.c_int, ctypes.c_char_p,
    ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_generate.restype = ctypes.c_int
_lib.handyid_seed_migrate.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int, ctypes.c_int,
    ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_migrate.restype = ctypes.c_int
_lib.handyid_seed_inspect_json.argtypes = [
    ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_inspect_json.restype = ctypes.c_int
_lib.handyid_seed_encode.argtypes = [
    ctypes.c_char_p, ctypes.c_longlong, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_encode.restype = ctypes.c_int
_lib.handyid_seed_decode.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.POINTER(ctypes.c_longlong),
]
_lib.handyid_seed_decode.restype = ctypes.c_int
_lib.handyid_seed_validate.argtypes = [ctypes.c_char_p, ctypes.c_char_p]
_lib.handyid_seed_validate.restype = ctypes.c_int
_lib.handyid_seed_keygen.argtypes = [ctypes.c_void_p, ctypes.c_size_t, ctypes.c_void_p, ctypes.c_size_t]
_lib.handyid_seed_keygen.restype = ctypes.c_int
_lib.handyid_seed_sign.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_sign.restype = ctypes.c_int
_lib.handyid_seed_verify_json.argtypes = [
    ctypes.c_char_p, ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t,
]
_lib.handyid_seed_verify_json.restype = ctypes.c_int
_lib.handyid_seed_remove_signature.argtypes = [ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t]
_lib.handyid_seed_remove_signature.restype = ctypes.c_int

FORMAT_VERSION: Final = int(_lib.handyid_format_version())
MIN_LENGTH: Final = int(_lib.handyid_min_length())
MAX_LENGTH: Final = int(_lib.handyid_max_length())
TOTAL_SLOTS: Final = int(_lib.handyid_total_slots())
CHECKSUM_DEFAULT_VERSION: Final = int(_lib.handyid_checksum_default_version())
CHECKSUM_WIDTH: Final = int(_lib.handyid_checksum_width())


def _read_buffer(buffer: ctypes.Array[ctypes.c_char]) -> str:
    return bytes(buffer.value).decode("utf-8")


def _encode_c_string(value: str, name: str) -> bytes:
    if not isinstance(value, str):
        raise TypeError(f"{name} must be a str, got {type(value).__name__}")
    if "\x00" in value:
        raise ValueError(f"{name} must not contain NUL characters")
    return value.encode("utf-8")


def _raise_for_status(
    status: int,
    allowed_alphabet: str | None = None,
    min_length: int = 4,
    max_length: int = 12,
) -> None:
    if status == _STATUS_OK:
        return
    if status == _STATUS_INVALID_CODE and allowed_alphabet is not None:
        raise InvalidCodeError(
            "invalid identifier code: allowed characters: "
            f"{allowed_alphabet} (length {min_length}..{max_length}, case-sensitive)"
        )
    if status in _ERRORS:
        error_type, _code, message = _ERRORS[status]
        raise error_type(message)
    if status == _STATUS_BUFFER_TOO_SMALL:
        raise HandyIDError("output buffer too small", "buffer_too_small")
    raise HandyIDError(f"handyid internal error (status {status})", "internal")


def _base_alphabet() -> str:
    buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
    status = _lib.handyid_base_alphabet(buffer, len(buffer))
    _raise_for_status(status)
    return _read_buffer(buffer)


BASE_ALPHABET: Final = _base_alphabet()


def validate_seed(seed: str) -> bool:
    """Return True for a valid seed: a non-blank plain seed (used verbatim) or
    a valid Structured Seed. Malformed Structured Seed shapes return False."""
    seed_bytes = _encode_c_string(seed, "seed")
    return _lib.handyid_validate_seed(seed_bytes) == 1


def generate_plain_seed() -> str:
    """Return a random 32-character lowercase hex plain (Basic) seed.

    The value is 16 bytes from the operating system CSPRNG formatted as hex.
    It is intended to randomize a Basic-mode namespace/permutation, not as a
    secret key or for Cryptographic mode (which requires a Structured Seed).
    """

    return secrets.token_hex(16)


def normalize(value: str) -> str:
    """Trim surrounding whitespace; case is preserved. Does not validate."""
    input_bytes = _encode_c_string(value, "value")
    buffer = ctypes.create_string_buffer(len(input_bytes) + 1)
    status = _lib.handyid_normalize(input_bytes, buffer, len(buffer))
    _raise_for_status(status)
    return _read_buffer(buffer)


class ValidationResult(NamedTuple):
    """Result of HandyID.validate: normalized code and reversed 1-based slot."""

    code: str
    slot: int


class HandyID:
    """Seed-bound handyid generator/validator.

    ``alphabet`` optionally replaces the default handwriting-friendly alphabet
    with a custom printable ASCII set (at least two unique characters, no
    spaces). ``min_length`` / ``max_length`` optionally replace the default
    4..12 length bounds (bounds 1..32, int64-safe). Capacity is computed from
    the configured alphabet and lengths; encode/decode/validate remain exact
    inverses.

    Immutable after construction; safe to share between threads.
    """

    __slots__ = (
        "_seed",
        "_seed_bytes",
        "_alphabet",
        "_alphabet_bytes",
        "_min_arg",
        "_max_arg",
        "_min_length",
        "_max_length",
        "_shuffled_alphabet",
    )

    def __init__(
        self,
        seed: str,
        alphabet: str | None = None,
        min_length: int | None = None,
        max_length: int | None = None,
    ) -> None:
        seed_bytes = _encode_c_string(seed, "seed")
        if _lib.handyid_validate_seed(seed_bytes) != 1:
            raise InvalidSeedError("seed is required")
        alphabet_bytes = (
            None if alphabet is None else _encode_c_string(alphabet, "alphabet")
        )
        min_arg = _length_arg(min_length, "min_length")
        max_arg = _length_arg(max_length, "max_length")
        buffer = ctypes.create_string_buffer(_ALPHABET_BUFFER_SIZE)
        status = _lib.handyid_shuffled_alphabet_with_options(
            seed_bytes, alphabet_bytes, min_arg, max_arg, buffer, len(buffer)
        )
        _raise_for_status(status)
        shuffled = _read_buffer(buffer)
        effective_min = 4 if min_arg == 0 else min_arg
        effective_max = 12 if max_arg == 0 else max_arg
        object.__setattr__(self, "_seed", seed)
        object.__setattr__(self, "_seed_bytes", seed_bytes)
        object.__setattr__(self, "_alphabet", alphabet)
        object.__setattr__(self, "_alphabet_bytes", alphabet_bytes)
        object.__setattr__(self, "_min_arg", min_arg)
        object.__setattr__(self, "_max_arg", max_arg)
        object.__setattr__(self, "_min_length", effective_min)
        object.__setattr__(self, "_max_length", effective_max)
        object.__setattr__(self, "_shuffled_alphabet", shuffled)

    @property
    def seed(self) -> str:
        """The caller-supplied seed used verbatim."""
        return self._seed

    @property
    def configured_alphabet(self) -> str:
        """The raw alphabet (default or custom) this instance was built with."""
        return BASE_ALPHABET if self._alphabet in (None, "") else self._alphabet

    @property
    def min_length(self) -> int:
        """Effective minimum code length (default 4)."""
        return self._min_length

    @property
    def max_length(self) -> int:
        """Effective maximum code length (default 12)."""
        return self._max_length

    def alphabet(self) -> str:
        """Return the seed-shuffled alphabet for this instance."""
        return self._shuffled_alphabet

    def encode(self, slot: int) -> str:
        """Return the stable code for a 1-based slot."""
        if isinstance(slot, bool) or not isinstance(slot, int):
            raise TypeError("slot must be an int")
        if slot < _INT64_MIN or slot > _INT64_MAX:
            raise ExhaustedError("identifier slot space exhausted")
        buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
        status = _lib.handyid_encode_with_options(
            self._seed_bytes,
            self._alphabet_bytes,
            self._min_arg,
            self._max_arg,
            slot,
            buffer,
            len(buffer),
        )
        _raise_for_status(status)
        return _read_buffer(buffer)

    def decode(self, code: str) -> int:
        """Reverse code back to its 1-based slot (no trimming)."""
        code_bytes = _encode_c_string(code, "code")
        slot_out = ctypes.c_longlong()
        status = _lib.handyid_decode_with_options(
            self._seed_bytes,
            self._alphabet_bytes,
            self._min_arg,
            self._max_arg,
            code_bytes,
            ctypes.byref(slot_out),
        )
        _raise_for_status(status, self.configured_alphabet, self._min_length, self._max_length)
        return int(slot_out.value)

    def validate(self, value: str, *, trim: bool = False) -> ValidationResult:
        """Validate value and reverse it to a slot.

        With trim=True surrounding whitespace is removed first (case is
        preserved). Raises InvalidCodeError for malformed codes.
        """
        input_bytes = _encode_c_string(value, "value")
        slot_out = ctypes.c_longlong()
        normalized = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
        status = _lib.handyid_validate_with_options(
            self._seed_bytes,
            self._alphabet_bytes,
            self._min_arg,
            self._max_arg,
            input_bytes,
            1 if trim else 0,
            ctypes.byref(slot_out),
            normalized,
            len(normalized),
        )
        _raise_for_status(status, self.configured_alphabet, self._min_length, self._max_length)
        return ValidationResult(_read_buffer(normalized), int(slot_out.value))

    def valid(self, value: str, *, trim: bool = False) -> bool:
        """Return True when value is a valid code for this seed and configuration."""
        try:
            self.validate(value, trim=trim)
        except InvalidCodeError:
            return False
        return True

    def __repr__(self) -> str:
        parts = [repr(self._seed)]
        if self._alphabet is not None:
            parts.append(f"alphabet={self._alphabet!r}")
        if self._min_length != 4 or self._max_length != 12:
            parts.append(f"min_length={self._min_length}, max_length={self._max_length}")
        return f"HandyID({', '.join(parts)})"

    def __setattr__(self, name: str, value: object) -> None:
        raise AttributeError("HandyID is immutable")


def _length_arg(value: int | None, name: str) -> int:
    if value is None:
        return 0
    if isinstance(value, bool) or not isinstance(value, int):
        raise TypeError(f"{name} must be an int or None")
    if value < _INT32_MIN or value > _INT32_MAX:
        raise InvalidLengthError("invalid length bounds")
    return value


def total_slots(
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
) -> int:
    """Compute slot capacity for an optional alphabet and length bounds."""
    alphabet_bytes = None if alphabet is None else _encode_c_string(alphabet, "alphabet")
    total = ctypes.c_longlong()
    status = _lib.handyid_total_slots_for_options(
        alphabet_bytes,
        _length_arg(min_length, "min_length"),
        _length_arg(max_length, "max_length"),
        ctypes.byref(total),
    )
    _raise_for_status(status)
    return int(total.value)


def encode(
    seed: str,
    slot: int,
    *,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
) -> str:
    """One-shot encode helper."""
    return HandyID(
        seed, alphabet=alphabet, min_length=min_length, max_length=max_length
    ).encode(slot)


def decode(
    seed: str,
    code: str,
    *,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
) -> int:
    """One-shot reverse lookup."""
    return HandyID(
        seed, alphabet=alphabet, min_length=min_length, max_length=max_length
    ).decode(code)


def validate(
    seed: str,
    value: str,
    *,
    trim: bool = False,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
) -> ValidationResult:
    """One-shot validation/reverse lookup."""
    return HandyID(
        seed, alphabet=alphabet, min_length=min_length, max_length=max_length
    ).validate(value, trim=trim)


def valid(
    seed: str,
    value: str,
    *,
    trim: bool = False,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
) -> bool:
    """One-shot boolean validation."""
    return HandyID(
        seed, alphabet=alphabet, min_length=min_length, max_length=max_length
    ).valid(value, trim=trim)




# --- Optional features and Structured Seeds (single format v1) ---------------

_FEATURE_BUFFER_SIZE: Final = 1024
_CONFIG_JSON_BUFFER_SIZE: Final = 4096


def _feature_error(status: int) -> None:
    _raise_for_status(status)


def _optional_c_string(value: str | None, name: str) -> bytes | None:
    return None if value is None else _encode_c_string(value, name)


def _feature_int_arg(value: int | None, name: str) -> int:
    if value is None:
        return 0
    if isinstance(value, bool) or not isinstance(value, int):
        raise TypeError(f"{name} must be an int or None")
    if value < _INT32_MIN or value > _INT32_MAX:
        raise InvalidLengthError("invalid length bounds")
    return value


def _settings_json(
    enhanced: bool,
    checksum: bool,
    checksum_version: int | None,
    readability: bool,
    max_consecutive_same: int | None,
    max_occurrences: int | None,
    forbidden_patterns: list[str] | tuple[str, ...] | None,
    check_checksum_boundary: bool,
    candidate_correction: bool,
    cryptographic: bool = False,
) -> bytes:
    settings: dict[str, Any] = {}
    if enhanced:
        settings["enhanced"] = True
    if cryptographic:
        settings["cryptographic"] = True
    if checksum:
        entry: dict[str, Any] = {"enabled": True}
        if checksum_version is not None:
            entry["version"] = checksum_version
        settings["checksum"] = entry
    if readability:
        entry = {"enabled": True}
        if max_consecutive_same is not None:
            entry["max_consecutive_same"] = max_consecutive_same
        if max_occurrences is not None:
            entry["max_total_occurrences_per_character"] = max_occurrences
        if forbidden_patterns is not None:
            entry["forbidden_patterns"] = list(forbidden_patterns)
        if check_checksum_boundary:
            entry["check_checksum_boundary"] = True
        settings["readability"] = entry
    if candidate_correction:
        # Non-encoding preference only; encoded via configuration JSON for
        # profiles/Structured Seeds when requested directly.
        pass
    if not settings:
        return b""
    return json.dumps(settings, separators=(",", ":")).encode("utf-8")


def _int64_arg(value: int, name: str) -> int:
    if isinstance(value, bool) or not isinstance(value, int):
        raise TypeError(f"{name} must be an int")
    if value < _INT64_MIN or value > _INT64_MAX:
        raise ExhaustedError("identifier slot space exhausted")
    return value


class FeatureValidation(NamedTuple):
    """Result of validation with optional features."""

    code: str
    data: str
    checksum: str
    checksum_ok: bool
    readability_ok: bool
    length: int
    data_length: int
    checksum_version: int


class FeatureGenerator:
    """Optional-feature generator bound to a seed (single format v1).

    All features are disabled by default. ``checksum=True`` adds one checksum
    character and reduces data capacity; min_length/max_length are TOTAL code
    lengths in that case. ``readability=True`` uses deterministic rank/unrank
    constrained encoding.
    """

    __slots__ = (
        "_seed",
        "_seed_bytes",
        "_settings",
        "_alphabet",
        "_min_length",
        "_max_length",
        "_checksum",
        "_readability",
    )

    def __init__(
        self,
        seed: str,
        alphabet: str | None = None,
        min_length: int | None = None,
        max_length: int | None = None,
        *,
        enhanced: bool = False,
        checksum: bool = False,
        checksum_version: int | None = None,
        readability: bool = False,
        max_consecutive_same: int | None = None,
        max_occurrences: int | None = None,
        forbidden_patterns: list[str] | tuple[str, ...] | None = None,
        check_checksum_boundary: bool = False,
        cryptographic: bool = False,
    ) -> None:
        seed_bytes = _encode_c_string(seed, "seed")
        if validate_seed(seed) is False:
            raise InvalidSeedError("seed is required")
        settings = _settings_json(
            enhanced,
            checksum,
            checksum_version,
            readability,
            max_consecutive_same,
            max_occurrences,
            forbidden_patterns,
            check_checksum_boundary,
            False,
            cryptographic,
        )
        # Validate configuration by deriving the feature alphabet (capacity may
        # exceed int64 for Enhanced's 16-character segment).
        probe = ctypes.create_string_buffer(_ALPHABET_BUFFER_SIZE)
        status = _lib.handyid_shuffled_alphabet_with_features(
            seed_bytes,
            _optional_c_string(alphabet, "alphabet"),
            _feature_int_arg(min_length, "min_length"),
            _feature_int_arg(max_length, "max_length"),
            settings,
            probe,
            len(probe),
        )
        _raise_for_status(status)
        object.__setattr__(self, "_seed", seed)
        object.__setattr__(self, "_seed_bytes", seed_bytes)
        object.__setattr__(self, "_settings", settings)
        object.__setattr__(self, "_alphabet", alphabet)
        object.__setattr__(self, "_min_length", min_length or 0)
        object.__setattr__(self, "_max_length", max_length or 0)
        object.__setattr__(self, "_checksum", checksum)
        object.__setattr__(self, "_readability", readability)

    @property
    def seed(self) -> str:
        return self._seed

    def alphabet(self) -> str:
        buffer = ctypes.create_string_buffer(_ALPHABET_BUFFER_SIZE)
        status = _lib.handyid_shuffled_alphabet_with_features(
            self._seed_bytes,
            _optional_c_string(self._alphabet, "alphabet"),
            _feature_int_arg(self._min_length, "min_length"),
            _feature_int_arg(self._max_length, "max_length"),
            self._settings,
            buffer,
            len(buffer),
        )
        _raise_for_status(status)
        return _read_buffer(buffer)

    def total_slots(self) -> int:
        high = ctypes.c_longlong()
        low = ctypes.c_longlong()
        status = _lib.handyid_capacity_for_options_128(
            _optional_c_string(self._alphabet, "alphabet"),
            _feature_int_arg(self._min_length, "min_length"),
            _feature_int_arg(self._max_length, "max_length"),
            self._settings,
            ctypes.byref(high),
            ctypes.byref(low),
        )
        _raise_for_status(status)
        return (high.value << 64) + (low.value & 0xFFFFFFFFFFFFFFFF)

    def encode(self, slot: int) -> str:
        slot = _int64_arg(slot, "slot")
        buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
        status = _lib.handyid_encode_with_features(
            self._seed_bytes,
            _optional_c_string(self._alphabet, "alphabet"),
            _feature_int_arg(self._min_length, "min_length"),
            _feature_int_arg(self._max_length, "max_length"),
            self._settings,
            slot,
            buffer,
            len(buffer),
        )
        _raise_for_status(status)
        return _read_buffer(buffer)

    def decode(self, code: str) -> int:
        code_bytes = _encode_c_string(code, "code")
        slot = ctypes.c_longlong()
        status = _lib.handyid_decode_with_features(
            self._seed_bytes,
            _optional_c_string(self._alphabet, "alphabet"),
            _feature_int_arg(self._min_length, "min_length"),
            _feature_int_arg(self._max_length, "max_length"),
            self._settings,
            code_bytes,
            ctypes.byref(slot),
        )
        _raise_for_status(status)
        return int(slot.value)

    def validate(self, code: str) -> FeatureValidation:
        code_bytes = _encode_c_string(code, "code")
        status = _lib.handyid_validate_code_with_features(
            code_bytes,
            _optional_c_string(self._alphabet, "alphabet"),
            _feature_int_arg(self._min_length, "min_length"),
            _feature_int_arg(self._max_length, "max_length"),
            self._settings,
        )
        _raise_for_status(status)
        data = code[:-1] if self._checksum else code
        return FeatureValidation(
            code=code,
            data=data,
            checksum=code[-1:] if self._checksum else "",
            checksum_ok=self._checksum,
            readability_ok=True,
            length=len(code),
            data_length=len(data),
            checksum_version=(CHECKSUM_DEFAULT_VERSION if self._checksum else 0),
        )

    def valid(self, code: str) -> bool:
        try:
            self.validate(code)
        except (
            ChecksumMismatchError,
            InvalidCharacterError,
            InvalidLengthError,
            ReadabilityViolationError,
        ):
            return False
        return True


def capacity_for_options(
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
    *,
    enhanced: bool = False,
    checksum: bool = False,
    checksum_version: int | None = None,
    readability: bool = False,
    max_consecutive_same: int | None = None,
    max_occurrences: int | None = None,
    forbidden_patterns: list[str] | tuple[str, ...] | None = None,
    check_checksum_boundary: bool = False,
    cryptographic: bool = False,
) -> int:
    settings = _settings_json(
        enhanced,
        checksum,
        checksum_version,
        readability,
        max_consecutive_same,
        max_occurrences,
        forbidden_patterns,
        check_checksum_boundary,
        False,
        cryptographic,
    )
    high = ctypes.c_longlong()
    low = ctypes.c_longlong()
    status = _lib.handyid_capacity_for_options_128(
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
        ctypes.byref(high),
        ctypes.byref(low),
    )
    _raise_for_status(status)
    return (high.value << 64) + (low.value & 0xFFFFFFFFFFFFFFFF)


def encode_with_features(seed: str, slot: int, **kwargs: Any) -> str:
    kwargs = dict(kwargs)
    alphabet = kwargs.pop("alphabet", None)
    min_length = kwargs.pop("min_length", None)
    max_length = kwargs.pop("max_length", None)
    return FeatureGenerator(
        seed, alphabet, min_length, max_length, **kwargs
    ).encode(slot)


def decode_with_features(seed: str, code: str, **kwargs: Any) -> int:
    kwargs = dict(kwargs)
    alphabet = kwargs.pop("alphabet", None)
    min_length = kwargs.pop("min_length", None)
    max_length = kwargs.pop("max_length", None)
    return FeatureGenerator(
        seed, alphabet, min_length, max_length, **kwargs
    ).decode(code)


def validate_code(code: str, **kwargs: Any) -> FeatureValidation:
    alphabet = kwargs.pop("alphabet", None)
    min_length = kwargs.pop("min_length", None)
    max_length = kwargs.pop("max_length", None)
    settings = _settings_json(
        kwargs.pop("enhanced", False),
        kwargs.pop("checksum", False),
        kwargs.pop("checksum_version", None),
        kwargs.pop("readability", False),
        kwargs.pop("max_consecutive_same", None),
        kwargs.pop("max_occurrences", None),
        kwargs.pop("forbidden_patterns", None),
        kwargs.pop("check_checksum_boundary", False),
        False,
        kwargs.pop("cryptographic", False),
    )
    if kwargs:
        raise TypeError(f"unexpected options: {', '.join(kwargs)}")
    status = _lib.handyid_validate_code_with_features(
        _encode_c_string(code, "code"),
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
    )
    _raise_for_status(status)
    return FeatureValidation(
        code=code,
        data=code[:-1] if b'"checksum"' in settings else code,
        checksum=code[-1:] if b'"checksum"' in settings else "",
        checksum_ok=b'"checksum"' in settings,
        readability_ok=True,
        length=len(code),
        data_length=len(code) - (1 if b'"checksum"' in settings else 0),
        checksum_version=(
            CHECKSUM_DEFAULT_VERSION if b'"checksum"' in settings else 0
        ),
    )


def valid_code(code: str, **kwargs: Any) -> bool:
    try:
        validate_code(code, **kwargs)
    except (
        ChecksumMismatchError,
        InvalidCharacterError,
        InvalidLengthError,
        ReadabilityViolationError,
    ):
        return False
    return True


def validate_checksum(code: str, **kwargs: Any) -> bool:
    """Return True when the checksum-enabled layout is valid; raises other errors."""
    kwargs.pop("checksum", True)
    alphabet = kwargs.pop("alphabet", None)
    min_length = kwargs.pop("min_length", None)
    max_length = kwargs.pop("max_length", None)
    settings = _settings_json(
        kwargs.pop("enhanced", False),
        True,
        kwargs.pop("checksum_version", None),
        kwargs.pop("readability", False),
        kwargs.pop("max_consecutive_same", None),
        kwargs.pop("max_occurrences", None),
        kwargs.pop("forbidden_patterns", None),
        kwargs.pop("check_checksum_boundary", False),
        False,
        kwargs.pop("cryptographic", False),
    )
    if kwargs:
        raise TypeError(f"unexpected options: {', '.join(kwargs)}")
    status = _lib.handyid_validate_checksum(
        _encode_c_string(code, "code"),
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
    )
    if status == _STATUS_OK:
        return True
    if status == _STATUS_CHECKSUM_MISMATCH:
        return False
    _raise_for_status(status)
    return False


def suggest_corrections(
    input: str,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
    *,
    enhanced: bool = False,
    checksum: bool = False,
    checksum_version: int | None = None,
    readability: bool = False,
    max_consecutive_same: int | None = None,
    max_occurrences: int | None = None,
    forbidden_patterns: list[str] | tuple[str, ...] | None = None,
    check_checksum_boundary: bool = False,
    expected_length: int | None = None,
    include_non_adjacent: bool = False,
) -> dict[str, Any]:
    settings = _settings_json(
        enhanced,
        checksum,
        checksum_version,
        readability,
        max_consecutive_same,
        max_occurrences,
        forbidden_patterns,
        check_checksum_boundary,
        False,
    )
    buffer = ctypes.create_string_buffer(_CORRECTION_JSON_BUFFER_SIZE)
    status = _lib.handyid_suggest_corrections_json(
        _encode_c_string(input, "input"),
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
        _feature_int_arg(expected_length, "expected_length"),
        1 if include_non_adjacent else 0,
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return json.loads(_read_buffer(buffer))


def profile_active_key_id(path: str) -> str:
    path_bytes = _encode_c_string(path, "path")
    buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
    status = _lib.handyid_profile_active_key_id(path_bytes, buffer, len(buffer))
    _raise_for_status(status)
    return _read_buffer(buffer)


def profile_encode(path: str, key_id: str, slot: int) -> str:
    path_bytes = _encode_c_string(path, "path")
    key_bytes = _encode_c_string(key_id, "key_id")
    slot = _int64_arg(slot, "slot")
    buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
    status = _lib.handyid_profile_encode(
        path_bytes, key_bytes, slot, buffer, len(buffer)
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def profile_decode(path: str, key_id: str, format_version: int, code: str) -> int:
    path_bytes = _encode_c_string(path, "path")
    key_bytes = _encode_c_string(key_id, "key_id")
    code_bytes = _encode_c_string(code, "code")
    slot = ctypes.c_longlong()
    status = _lib.handyid_profile_decode(
        path_bytes,
        key_bytes,
        _feature_int_arg(format_version, "format_version"),
        code_bytes,
        ctypes.byref(slot),
    )
    _raise_for_status(status)
    return int(slot.value)


# --- Structured Seeds --------------------------------------------------------

def structure_seed(
    random_material: str,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
    *,
    enhanced: bool = False,
    checksum: bool = False,
    checksum_version: int | None = None,
    readability: bool = False,
    max_consecutive_same: int | None = None,
    max_occurrences: int | None = None,
    forbidden_patterns: list[str] | tuple[str, ...] | None = None,
    check_checksum_boundary: bool = False,
    cryptographic: bool = False,
) -> str:
    """Wrap user-supplied random material into a Structured Seed string."""
    settings = _settings_json(
        enhanced,
        checksum,
        checksum_version,
        readability,
        max_consecutive_same,
        max_occurrences,
        forbidden_patterns,
        check_checksum_boundary,
        False,
        cryptographic,
    )
    buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE)
    status = _lib.handyid_seed_structure(
        _encode_c_string(random_material, "random_material"),
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def generate_seed(
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
    *,
    enhanced: bool = False,
    checksum: bool = False,
    checksum_version: int | None = None,
    readability: bool = False,
    max_consecutive_same: int | None = None,
    max_occurrences: int | None = None,
    forbidden_patterns: list[str] | tuple[str, ...] | None = None,
    check_checksum_boundary: bool = False,
    cryptographic: bool = False,
) -> str:
    """Generate a Structured Seed with CSPRNG random material."""
    settings = _settings_json(
        enhanced,
        checksum,
        checksum_version,
        readability,
        max_consecutive_same,
        max_occurrences,
        forbidden_patterns,
        check_checksum_boundary,
        False,
        cryptographic,
    )
    buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE)
    status = _lib.handyid_seed_generate(
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def migrate_legacy_seed(
    legacy_seed: str,
    alphabet: str | None = None,
    min_length: int | None = None,
    max_length: int | None = None,
    **kwargs: Any,
) -> str:
    settings = _settings_json(
        kwargs.pop("enhanced", False),
        kwargs.pop("checksum", False),
        kwargs.pop("checksum_version", None),
        kwargs.pop("readability", False),
        kwargs.pop("max_consecutive_same", None),
        kwargs.pop("max_occurrences", None),
        kwargs.pop("forbidden_patterns", None),
        kwargs.pop("check_checksum_boundary", False),
        False,
        kwargs.pop("cryptographic", False),
    )
    if kwargs:
        raise TypeError(f"unexpected options: {', '.join(kwargs)}")
    buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE)
    status = _lib.handyid_seed_migrate(
        _encode_c_string(legacy_seed, "legacy_seed"),
        _optional_c_string(alphabet, "alphabet"),
        _feature_int_arg(min_length, "min_length"),
        _feature_int_arg(max_length, "max_length"),
        settings,
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def inspect_seed(value: str) -> dict[str, Any]:
    """Inspect a legacy or Structured Seed; never returns random material."""
    buffer = ctypes.create_string_buffer(_CONFIG_JSON_BUFFER_SIZE)
    status = _lib.handyid_seed_inspect_json(
        _encode_c_string(value, "value"), buffer, len(buffer)
    )
    _raise_for_status(status)
    return json.loads(_read_buffer(buffer))


def seed_encode(structured_seed: str, slot: int) -> str:
    slot = _int64_arg(slot, "slot")
    buffer = ctypes.create_string_buffer(_CODE_BUFFER_SIZE)
    status = _lib.handyid_seed_encode(
        _encode_c_string(structured_seed, "structured_seed"),
        slot,
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def seed_decode(structured_seed: str, code: str) -> int:
    slot = ctypes.c_longlong()
    status = _lib.handyid_seed_decode(
        _encode_c_string(structured_seed, "structured_seed"),
        _encode_c_string(code, "code"),
        ctypes.byref(slot),
    )
    _raise_for_status(status)
    return int(slot.value)


def seed_validate(structured_seed: str, code: str) -> bool:
    status = _lib.handyid_seed_validate(
        _encode_c_string(structured_seed, "structured_seed"),
        _encode_c_string(code, "code"),
    )
    if status == _STATUS_OK:
        return True
    if status in (
        _STATUS_INVALID_LENGTH,
        _STATUS_INVALID_CHARACTER,
        _STATUS_CHECKSUM_MISMATCH,
        _STATUS_READABILITY_VIOLATION,
    ):
        return False
    _raise_for_status(status)
    return False


# --- Optional Ed25519 Structured Seed signatures ----------------------------

def ed25519_key_fingerprint(public_key: str) -> str:
    """Deterministic public-key fingerprint lookup aid (not proof of identity)."""
    decoded = base64.urlsafe_b64decode(public_key + "=" * (-len(public_key) % 4))
    if len(decoded) != 32:
        raise InvalidPublicKeyError("invalid ed25519 public key")
    digest = hashlib.sha256(decoded).digest()
    return "ed25519:" + base64.urlsafe_b64encode(digest).decode("ascii").rstrip("=")


def seed_keygen() -> dict[str, str]:
    """Generate an Ed25519 key pair. Keep the private key secret."""
    public_buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE)
    private_buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE)
    status = _lib.handyid_seed_keygen(
        public_buffer, len(public_buffer), private_buffer, len(private_buffer)
    )
    _raise_for_status(status)
    public_key = _read_buffer(public_buffer)
    return {
        "public_key": public_key,
        "private_key": _read_buffer(private_buffer),
        "key_fingerprint": ed25519_key_fingerprint(public_key),
    }


def seed_sign(structured_seed: str, private_key: str, key_id: str = "") -> str:
    """Sign a Structured Seed with an Ed25519 private key (base64url)."""
    buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE * 2)
    status = _lib.handyid_seed_sign(
        _encode_c_string(structured_seed, "structured_seed"),
        _encode_c_string(private_key, "private_key"),
        _encode_c_string(key_id, "key_id"),
        buffer,
        len(buffer),
    )
    _raise_for_status(status)
    return _read_buffer(buffer)


def seed_verify(structured_seed: str, public_key: str | None = None) -> dict[str, Any]:
    """Verify optional Ed25519 signature and return the explicit state object."""
    buffer = ctypes.create_string_buffer(_CONFIG_JSON_BUFFER_SIZE)
    status = _lib.handyid_seed_verify_json(
        _encode_c_string(structured_seed, "structured_seed"),
        _encode_c_string(public_key or "", "public_key"),
        buffer,
        len(buffer),
    )
    if status in (_STATUS_OK, _STATUS_SIGNATURE_VERIFICATION_FAILED, _STATUS_TRUSTED_PUBLIC_KEY_REQUIRED):
        return json.loads(_read_buffer(buffer))
    _raise_for_status(status)
    return {}


def seed_remove_signature(structured_seed: str) -> str:
    """Explicitly remove a Structured Seed signature block."""
    buffer = ctypes.create_string_buffer(_FEATURE_BUFFER_SIZE * 2)
    status = _lib.handyid_seed_remove_signature(
        _encode_c_string(structured_seed, "structured_seed"), buffer, len(buffer)
    )
    _raise_for_status(status)
    return _read_buffer(buffer)
