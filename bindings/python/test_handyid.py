#!/usr/bin/env python3
"""Cross-check the Python ctypes binding against the frozen format v1 vectors."""

from __future__ import annotations

import json
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))

import handyid  # noqa: E402
from handyid import (  # noqa: E402
    BASE_ALPHABET,
    FORMAT_VERSION,
    MAX_LENGTH,
    MIN_LENGTH,
    TOTAL_SLOTS,
    ExhaustedError,
    HandyID,
    InvalidAlphabetError,
    InvalidCodeError,
    InvalidLengthError,
    InvalidSeedError,
    total_slots,
    decode,
    encode,
    normalize,
    valid,
    validate,
    validate_seed,
    generate_plain_seed,
    FeatureGenerator,
    ChecksumMismatchError,
    capacity_for_options,
    encode_with_features,
    decode_with_features,
    validate_code,
    valid_code,
    validate_checksum,
    suggest_corrections,
    structure_seed,
    seed_encode,
    seed_decode,
    inspect_seed,
    seed_keygen,
    seed_sign,
    seed_verify,
    seed_remove_signature,
)


def main() -> None:
    assert FORMAT_VERSION == 1
    assert MIN_LENGTH == 4
    assert MAX_LENGTH == 12
    assert BASE_ALPHABET == "3457DFHJPRTaefhjnrty"
    assert TOTAL_SLOTS == 4311578947360000

    # generate_plain_seed returns fresh 32-char lowercase hex Basic seeds.
    plain_a = generate_plain_seed()
    plain_b = generate_plain_seed()
    assert len(plain_a) == 32 and plain_a == plain_a.lower()
    assert all(ch in "0123456789abcdef" for ch in plain_a)
    assert plain_a != plain_b
    assert validate_seed(plain_a) is True
    assert HandyID(plain_a).decode(HandyID(plain_a).encode(1)) == 1

    vectors = json.loads((ROOT / "testdata" / "format_v1_vectors.json").read_text())
    assert vectors["format_version"] == FORMAT_VERSION
    assert vectors["alphabet"] == BASE_ALPHABET
    assert int(vectors["total_slots"]) == TOTAL_SLOTS

    for vector in vectors["vectors"]:
        seed = vector["seed"]
        h = HandyID(seed)
        assert h.seed == seed
        assert h.alphabet() == vector["alphabet"], vector["name"]
        assert validate_seed(seed) is True
        for entry in vector["slots"]:
            slot = int(entry["slot"])
            code = entry["code"]
            assert h.encode(slot) == code, (vector["name"], slot)
            assert encode(seed, slot) == code
            assert h.decode(code) == slot
            assert decode(seed, code) == slot
            assert h.valid(code) is True
            assert valid(seed, code) is True
            assert h.validate(code) == (code, slot)
            assert validate(seed, code) == (code, slot)
            assert h.validate(f" \t{code}\n", trim=True) == (code, slot)
            assert h.validate(f"  {code}  ", trim=True) == (code, slot)
            assert h.valid(f" {code} ", trim=False) is False
            assert h.valid(f" {code} ", trim=True) is True

    # Seed validation and error mapping.
    for bad_seed in ("", " ", "\t\n", "\u00a0"):
        assert validate_seed(bad_seed) is False
        try:
            HandyID(bad_seed)
        except InvalidSeedError:
            pass
        else:
            raise AssertionError(f"expected InvalidSeedError for {bad_seed!r}")

    h = HandyID("error-test-seed")
    for bad_slot in (0, -1, TOTAL_SLOTS + 1, 1 << 63, -(1 << 63)):
        try:
            h.encode(bad_slot)
        except ExhaustedError:
            pass
        else:
            raise AssertionError(f"expected ExhaustedError for slot {bad_slot}")
    for bad_code in ("", "abc", "abcde!", "579d", " 579D", "579D ", "0000", "7" * 13):
        try:
            h.decode(bad_code)
        except InvalidCodeError:
            pass
        else:
            raise AssertionError(f"expected InvalidCodeError for {bad_code!r}")
        assert h.valid(bad_code) is False
        try:
            h.validate(bad_code)
        except InvalidCodeError:
            pass
        else:
            raise AssertionError(f"expected InvalidCodeError for validate({bad_code!r})")

    # Custom alphabets keep exact recoverability and compute their own capacity.
    custom_alphabet = "0123456789ABCDEF"
    custom = HandyID("42", alphabet=custom_alphabet)
    assert custom.configured_alphabet == custom_alphabet
    assert sorted(custom.alphabet()) == sorted(custom_alphabet)
    assert custom.alphabet() != custom_alphabet
    custom_code = custom.encode(42)
    assert set(custom_code) <= set(custom_alphabet)
    assert custom.decode(custom_code) == 42
    assert custom.valid(custom_code)
    assert custom.validate(" " + custom_code + " ", trim=True) == (custom_code, 42)
    assert encode("42", 42, alphabet=custom_alphabet) == custom_code
    assert decode("42", custom_code, alphabet=custom_alphabet) == 42
    assert valid("42", custom_code, alphabet=custom_alphabet)
    assert validate("42", custom_code, alphabet=custom_alphabet) == (custom_code, 42)
    assert HandyID("42").alphabet() != custom.alphabet()

    binary = HandyID("42", alphabet="01")
    binary_code = binary.encode(42)
    assert set(binary_code) <= {"0", "1"}
    assert binary.decode(binary_code) == 42
    assert HandyID("42").valid(binary_code) is False

    for bad_alphabet in (
        "a",
        "aab",
        "AB CD",
        "AB\tCD",
        "ABé",
        "".join(chr(code) for code in range(0x21, 0x21 + 38)),
    ):
        try:
            HandyID("42", alphabet=bad_alphabet)
        except InvalidAlphabetError:
            pass
        else:
            raise AssertionError(f"expected InvalidAlphabetError for {bad_alphabet!r}")

    # Custom length bounds keep recoverability and compute capacity.
    short = HandyID("42", min_length=2, max_length=4)
    assert short.min_length == 2 and short.max_length == 4
    assert total_slots(min_length=2, max_length=4) == 20**2 + 20**3 + 20**4 == 168400
    short_code = short.encode(1)
    assert len(short_code) == 2
    assert short.decode(short_code) == 1
    assert short.valid(short_code)
    assert short.validate(" " + short_code + " ", trim=True) == (short_code, 1)
    assert encode("42", 1, min_length=2, max_length=4) == short_code
    assert decode("42", short_code, min_length=2, max_length=4) == 1
    try:
        HandyID("42").decode(short_code)
    except InvalidCodeError as error:
        assert "4..12" in str(error)
    else:
        raise AssertionError("default bounds should reject 2-character code")
    hex_short = HandyID("42", alphabet="0123456789ABCDEF", min_length=2, max_length=4)
    assert total_slots("0123456789ABCDEF", 2, 4) == 16**2 + 16**3 + 16**4 == 69888
    hex_code = hex_short.encode(42)
    assert hex_short.decode(hex_code) == 42
    try:
        hex_short.decode("GG")
    except InvalidCodeError as error:
        assert "2..4" in str(error) and "0123456789ABCDEF" in str(error)
    else:
        raise AssertionError("expected InvalidCodeError with custom length hint")
    for bad_bounds in ((5, 3), (4, 15), (4, 33), (-1, 4)):
        try:
            HandyID("42", min_length=bad_bounds[0], max_length=bad_bounds[1])
        except InvalidLengthError:
            pass
        else:
            raise AssertionError(f"expected InvalidLengthError for {bad_bounds}")

    # normalize only trims surrounding whitespace and preserves case.
    assert normalize(" 57DF\n") == "57DF"
    assert normalize("\t57df  ") == "57df"
    assert normalize("   ") == ""
    try:
        normalize("bad\x00seed")
    except ValueError:
        pass
    else:
        raise AssertionError("NUL bytes must be rejected")

    # Thread safety: the Python wrapper and the C bridge are stateless.
    expected = {slot: h.encode(slot) for slot in range(1, 101)}

    def worker(_index: int) -> None:
        for slot, code in expected.items():
            assert h.encode(slot) == code
            assert h.decode(code) == slot
            assert h.valid(code) is True

    with ThreadPoolExecutor(max_workers=8) as pool:
        list(pool.map(worker, range(8)))

    # Optional features (all disabled by default).
    assert capacity_for_options() == TOTAL_SLOTS
    assert capacity_for_options(checksum=True) == 215578947368000
    assert capacity_for_options(enhanced=True) == 16024522975128986079
    checksum_gen = FeatureGenerator("42", checksum=True)
    checksum_code = checksum_gen.encode(42)
    assert len(checksum_code) == 4
    assert checksum_gen.decode(checksum_code) == 42
    assert validate_checksum(checksum_code, checksum=True) is True
    mutated = ("3" if checksum_code[0] != "3" else "4") + checksum_code[1:]
    assert valid_code(mutated, checksum=True) is False
    assert validate_checksum(mutated, checksum=True) is False
    try:
        checksum_gen.decode(mutated)
    except ChecksumMismatchError:
        pass
    else:
        raise AssertionError("expected ChecksumMismatchError")
    enhanced = FeatureGenerator("enhanced-legacy", enhanced=True)
    enhanced_code = enhanced.encode(42)
    assert all(enhanced_code[i] != enhanced_code[i + 1] for i in range(len(enhanced_code) - 1))
    assert enhanced.decode(enhanced_code) == 42
    suggestions = suggest_corrections(mutated, checksum=True)
    assert suggestions["input"] == mutated and suggestions["checksum_validated"] is True

    # Structured Seed: 128-bit master seed, HKDF-derived encoding, recovery.
    structured = structure_seed("0123456789abcdef", enhanced=True)
    parts = structured.split(".")
    assert len(parts) == 4 and parts[1] == "HIDSEED1" and len(parts[0]) == 32 and len(parts[3]) == 64
    assert seed_decode(structured, seed_encode(structured, 42)) == 42
    inspected = inspect_seed(structured)
    assert inspected["kind"] == "structured" and inspected["hash_valid"] is True
    assert inspected["profile"] == "enhanced"

    keys = seed_keygen()
    signed = seed_sign(structured, keys["private_key"], "py-key")
    assert len(signed.split(".")) == 5
    verification = seed_verify(signed, keys["public_key"])
    assert verification["state"] == "valid" and verification["verified"] is True
    assert seed_verify(signed)["state"] == "signed_not_verified"
    other = seed_keygen()
    assert seed_verify(signed, other["public_key"])["state"] == "invalid"
    assert seed_remove_signature(signed) == structured

    # Cryptographic mode (requires a high-entropy Structured Seed).
    crypto_vectors = json.loads(
        (ROOT / "testdata" / "cryptographic_v1_vectors.json").read_text(encoding="utf-8")
    )
    for vector in crypto_vectors["vectors"]:
        kwargs = {"cryptographic": True}
        if vector["enhanced"]:
            kwargs["enhanced"] = True
        if vector["checksum"]:
            kwargs["checksum"] = True
        if vector["readability"]:
            kwargs["readability"] = True
            kwargs["max_consecutive_same"] = vector["readability_max_consecutive_same"]
        seed = structure_seed(
            vector["master_seed_hex"],
            alphabet=vector["alphabet"] or None,
            min_length=vector["min_length"],
            max_length=vector["max_length"],
            **kwargs,
        )
        inspected_crypto = inspect_seed(seed)
        assert inspected_crypto["configuration"]["features"]["cryptographic"] == {
            "enabled": True,
            "suite": "ff1-cyclewalk-v1",
        }
        gen = FeatureGenerator(
            seed,
            alphabet=vector["alphabet"] or None,
            min_length=vector["min_length"],
            max_length=vector["max_length"],
            **kwargs,
        )
        for entry in vector["slots"]:
            slot = int(entry["slot"])
            if slot > (1 << 63) - 1:
                continue
            assert seed_encode(seed, slot) == entry["code"]
            assert seed_decode(seed, entry["code"]) == slot
            assert gen.encode(slot) == entry["code"]
            assert gen.decode(entry["code"]) == slot
    try:
        FeatureGenerator("legacy-seed", cryptographic=True)
    except handyid.CryptographicSeedRequiredError:
        pass
    else:
        raise AssertionError("expected CryptographicSeedRequiredError")
    try:
        FeatureGenerator("000102030405060708090a0b0c0d0e0f", cryptographic=True)
    except handyid.CryptographicSeedRequiredError:
        pass
    else:
        raise AssertionError("plain legacy seed must not enable cryptographic mode")
    try:
        capacity_for_options(min_length=4, max_length=4, cryptographic=True)
    except handyid.CryptographicDomainError:
        pass
    else:
        raise AssertionError("expected CryptographicDomainError")

    print("python bindings: ok")


if __name__ == "__main__":
    main()
