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

import ctypes
import os
import platform
from pathlib import Path
from typing import Final, NamedTuple

__all__ = [
    "FORMAT_VERSION",
    "MIN_LENGTH",
    "MAX_LENGTH",
    "TOTAL_SLOTS",
    "BASE_ALPHABET",
    "HandyID",
    "ValidationResult",
    "HandyIDError",
    "LibraryError",
    "InvalidSeedError",
    "ExhaustedError",
    "InvalidCodeError",
    "InvalidAlphabetError",
    "InvalidLengthError",
    "total_slots",
    "encode",
    "decode",
    "validate",
    "valid",
    "normalize",
    "validate_seed",
]

# Status codes owned by cmd/cshared/main.go.
_STATUS_OK: Final = 0
_STATUS_INVALID_SEED: Final = -1
_STATUS_EXHAUSTED: Final = -2
_STATUS_INVALID_CODE: Final = -3
_STATUS_BUFFER_TOO_SMALL: Final = -4
_STATUS_INVALID_ALPHABET: Final = -6
_STATUS_INVALID_LENGTH: Final = -7

_INT64_MIN: Final = -(1 << 63)
_INT64_MAX: Final = (1 << 63) - 1
_INT32_MIN: Final = -(1 << 31)
_INT32_MAX: Final = (1 << 31) - 1
_CODE_BUFFER_SIZE: Final = 64  # default MaxLength(12) + NUL; custom max is 32 + NUL
_ALPHABET_BUFFER_SIZE: Final = 128  # up to 94 printable ASCII chars + NUL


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
}


def _machine_arch() -> str:
    machine = platform.machine().lower()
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
    system = platform.system()
    if system == "Darwin":
        names = ("libhandyid.dylib",)
        platform_dir = f"darwin-{arch}"
    elif system == "Linux":
        names = ("libhandyid.so",)
        platform_dir = f"linux-{arch}"
    elif system in ("Windows", "CYGWIN_NT", "MSYS_NT"):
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

FORMAT_VERSION: Final = int(_lib.handyid_format_version())
MIN_LENGTH: Final = int(_lib.handyid_min_length())
MAX_LENGTH: Final = int(_lib.handyid_max_length())
TOTAL_SLOTS: Final = int(_lib.handyid_total_slots())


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
    """Return True when seed contains at least one non-whitespace character."""
    seed_bytes = _encode_c_string(seed, "seed")
    return _lib.handyid_validate_seed(seed_bytes) == 1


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
