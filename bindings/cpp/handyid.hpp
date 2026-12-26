#ifndef HANDYID_HPP_
#define HANDYID_HPP_

// Header-only C++17 wrapper around the handyid C shared library.
//
// Link against libhandyid (see dist/c/<os>-<arch>/) and include handyid.h:
//   c++ -std=c++17 -Ibindings/cpp -Idist/c example.cpp
//       -Ldist/c/darwin-arm64 -lhandyid -Wl,-rpath,dist/c/darwin-arm64
//
// All functions accept an optional custom alphabet and optional code length
// bounds. Passing an empty alphabet selects the shared default alphabet
// (kBaseAlphabet). Custom alphabets must contain at least two unique printable
// ASCII characters without spaces. Length bounds of 0 select the defaults
// (kMinLength=4, kMaxLength=12); valid bounds are 1..32.

#include <cstddef>
#include <cstdint>
#include <cstring>
#include <stdexcept>
#include <string>
#include <string_view>
#include <utility>

#include "../c/handyid.h"

namespace handyid {

inline constexpr int kFormatVersion = 1;
inline constexpr int kMinLength = 4;
inline constexpr int kMaxLength = 12;
inline constexpr int kChecksumDefaultVersion = 1;
inline constexpr int kChecksumWidth = 1;
inline constexpr std::string_view kBaseAlphabet = "3457DFHJPRTaefhjnrty";

namespace detail {

// Number of 1-based slots addressable by an alphabet of the given size across
// every code width in [minLength, maxLength]: sum(base^width).
constexpr long long totalSlotsForBase(int base, int minLength, int maxLength) {
    long long total = 0;
    long long capacity = 1;
    for (int width = 1; width <= maxLength; ++width) {
        capacity *= base;
        if (width >= minLength) {
            total += capacity;
        }
    }
    return total;
}

}  // namespace detail

// Derived from the alphabet size and length bounds so it never drifts from the
// format definition.
inline constexpr long long kTotalSlots =
    detail::totalSlotsForBase(static_cast<int>(kBaseAlphabet.size()), kMinLength, kMaxLength);

/** Exception thrown for handyid failures. code() is machine-readable. */
class Error : public std::runtime_error {
public:
    Error(int status, std::string code, const std::string& message)
        : std::runtime_error(message), status_(status), code_(std::move(code)) {}

    int status() const noexcept { return status_; }
    const std::string& code() const noexcept { return code_; }

private:
    int status_;
    std::string code_;
};

struct ValidationResult {
    std::string code;
    std::int64_t slot;
};

namespace detail {

inline std::string toCString(std::string_view value, const char* name) {
    if (value.find('\0') != std::string_view::npos) {
        throw std::invalid_argument(std::string(name) + " must not contain NUL characters");
    }
    return std::string(value);
}

inline std::string resolveAlphabet(std::string_view alphabet) {
    return alphabet.empty() ? std::string(kBaseAlphabet) : std::string(alphabet);
}

// Translate a C status code into an Error. When a code is rejected, the message
// lists the characters and length range the caller should have used so manual
// entry mistakes are easy to spot.
inline void checkStatus(int status,
                        std::string_view allowedAlphabet = {},
                        int minLength = 0,
                        int maxLength = 0) {
    if (status == HANDYID_OK) {
        return;
    }
    const int effectiveMin = minLength <= 0 ? kMinLength : minLength;
    const int effectiveMax = maxLength <= 0 ? kMaxLength : maxLength;
    switch (status) {
        case HANDYID_ERR_INVALID_SEED:
            throw Error(status, "invalid_seed", "handyid: seed is required");
        case HANDYID_ERR_EXHAUSTED:
            throw Error(status, "exhausted", "handyid: identifier slot space exhausted");
        case HANDYID_ERR_INVALID_CODE:
            throw Error(status,
                        "invalid_code",
                        "handyid: invalid identifier code; allowed characters: " +
                            resolveAlphabet(allowedAlphabet) + " (length " +
                            std::to_string(effectiveMin) + ".." +
                            std::to_string(effectiveMax) + ", case-sensitive)");
        case HANDYID_ERR_BUFFER_TOO_SMALL:
            throw Error(status, "buffer_too_small", "handyid: output buffer too small");
        case HANDYID_ERR_INVALID_ALPHABET:
            throw Error(status, "invalid_alphabet", "handyid: invalid alphabet");
        case HANDYID_ERR_INVALID_LENGTH:
            throw Error(status, "invalid_length", "handyid: invalid length bounds");
        case HANDYID_ERR_CHECKSUM_MISMATCH:
            throw Error(status, "checksum_mismatch", "handyid: checksum mismatch");
        case HANDYID_ERR_INVALID_CHARACTER:
            throw Error(status, "invalid_character", "handyid: invalid character");
        case HANDYID_ERR_UNSUPPORTED_CHECKSUM_BASE:
            throw Error(status, "unsupported_checksum_base", "handyid: unsupported checksum alphabet size");
        case HANDYID_ERR_UNSUPPORTED_CHECKSUM_VERSION:
            throw Error(status, "unsupported_checksum_version", "handyid: unsupported checksum version");
        case HANDYID_ERR_UNKNOWN_FORMAT_VERSION:
            throw Error(status, "unknown_format_version", "handyid: unknown format version");
        case HANDYID_ERR_PROFILE_REQUIRED:
            throw Error(status, "profile_required", "handyid: key ID is required");
        case HANDYID_ERR_UNKNOWN_KEY_ID:
            throw Error(status, "unknown_key_id", "handyid: unknown key ID");
        case HANDYID_ERR_INVALID_PROFILE:
            throw Error(status, "invalid_profile", "handyid: invalid profile");
        case HANDYID_ERR_READABILITY_VIOLATION:
            throw Error(status, "readability_violation", "handyid: readability constraint violated");
        case HANDYID_ERR_INVALID_READABILITY:
            throw Error(status, "invalid_readability", "handyid: invalid readability options");
        case HANDYID_ERR_READABILITY_CAPACITY:
            throw Error(status, "readability_capacity", "handyid: readability rules leave zero capacity");
        case HANDYID_ERR_CHECKSUM_NOT_ENABLED:
            throw Error(status, "checksum_not_enabled", "handyid: checksum feature is not enabled");
        case HANDYID_ERR_INVALID_STRUCTURED_SEED:
            throw Error(status, "invalid_structured_seed", "handyid: invalid structured seed");
        case HANDYID_ERR_UNSUPPORTED_SEED_VERSION:
            throw Error(status, "unsupported_seed_version", "handyid: unsupported structured seed version");
        case HANDYID_ERR_UNSUPPORTED_ENCODING_ALGORITHM:
            throw Error(status, "unsupported_encoding_algorithm", "handyid: unsupported encoding algorithm");
        case HANDYID_ERR_STRUCTURED_SEED_HASH_MISMATCH:
            throw Error(status, "structured_seed_hash_mismatch", "handyid: structured seed integrity check failed");
        case HANDYID_ERR_UNSUPPORTED_SEED_CONFIG_FIELD:
            throw Error(status, "unsupported_seed_config_field", "handyid: unsupported structured seed configuration field");
        case HANDYID_ERR_STRUCTURED_SEED_OPTIONS_CONFLICT:
            throw Error(status, "structured_seed_options_conflict", "handyid: explicit options conflict with structured seed configuration");
        case HANDYID_ERR_INVALID_ENHANCED_PROFILE:
            throw Error(status, "invalid_enhanced_profile", "handyid: invalid enhanced profile settings");
        case HANDYID_ERR_INVALID_MASTER_SEED:
            throw Error(status, "invalid_master_seed", "handyid: master seed must be exactly 128 bits");
        case HANDYID_ERR_SIGNATURE_VERIFICATION_FAILED:
            throw Error(status, "signature_verification_failed", "handyid: structured seed signature verification failed");
        case HANDYID_ERR_TRUSTED_PUBLIC_KEY_REQUIRED:
            throw Error(status, "trusted_public_key_required", "handyid: trusted ed25519 public key is required");
        case HANDYID_ERR_INVALID_PRIVATE_KEY:
            throw Error(status, "invalid_private_key", "handyid: invalid ed25519 private key");
        case HANDYID_ERR_INVALID_PUBLIC_KEY:
            throw Error(status, "invalid_public_key", "handyid: invalid ed25519 public key");
        case HANDYID_ERR_UNSUPPORTED_SIGNATURE_ALGORITHM:
            throw Error(status, "unsupported_signature_algorithm", "handyid: unsupported signature algorithm");
        case HANDYID_ERR_UNSUPPORTED_SIGNATURE_VERSION:
            throw Error(status, "unsupported_signature_version", "handyid: unsupported signature version");
        case HANDYID_ERR_MALFORMED_SIGNATURE_BLOCK:
            throw Error(status, "malformed_signature_block", "handyid: malformed signature block");
        case HANDYID_ERR_CAPACITY_OVERFLOW:
            throw Error(status, "capacity_overflow", "handyid: capacity exceeds two int64 (128-bit) limit");
        case HANDYID_ERR_CRYPTOGRAPHIC_SEED_REQUIRED:
            throw Error(status, "cryptographic_seed_required", "handyid: cryptographic mode requires a high-entropy structured seed");
        case HANDYID_ERR_CRYPTOGRAPHIC_DOMAIN:
            throw Error(status, "cryptographic_domain", "handyid: cryptographic mode domain is too small");
        case HANDYID_ERR_UNSUPPORTED_CRYPTOGRAPHIC_SUITE:
            throw Error(status, "unsupported_cryptographic_suite", "handyid: unsupported cryptographic suite");
        default:
            throw Error(status, "internal", "handyid: internal error");
    }
}

inline std::string readCodeBuffer(const char* buffer, std::size_t capacity) {
    std::size_t length = 0;
    while (length < capacity && buffer[length] != '\0') {
        ++length;
    }
    return std::string(buffer, length);
}

}  // namespace detail

/** Trim surrounding whitespace only; case preserved; does not validate. */
inline std::string normalize(std::string_view input) {
    std::string cInput = detail::toCString(input, "input");
    std::string output(cInput.size() + 1, '\0');
    detail::checkStatus(handyid_normalize(cInput.c_str(), output.data(), output.size()));
    output.resize(std::strlen(output.c_str()));
    return output;
}

/** Return true when seed contains at least one non-whitespace character. */
inline bool validateSeed(std::string_view seed) {
    std::string cSeed = detail::toCString(seed, "seed");
    return handyid_validate_seed(cSeed.c_str()) == 1;
}

/** Format-level code check (length and shared default alphabet). */
inline bool validCode(std::string_view code) {
    std::string cCode = detail::toCString(code, "code");
    return handyid_valid_code(cCode.c_str()) == 1;
}

/**
 * Number of addressable 1-based slots for an optional alphabet and length
 * bounds. An empty alphabet selects the default alphabet; zero length bounds
 * select the defaults. Invalid alphabets throw Error with code
 * "invalid_alphabet" and invalid bounds throw Error with code
 * "invalid_length".
 */
inline std::int64_t totalSlots(std::string_view alphabet = {},
                               int minLength = 0,
                               int maxLength = 0) {
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    long long total = 0;
    detail::checkStatus(
        handyid_total_slots_for_options(pointer, minLength, maxLength, &total),
        alphabet,
        minLength,
        maxLength);
    return static_cast<std::int64_t>(total);
}

/**
 * Seed-bound generator/validator. Immutable and safe to share between threads;
 * each call re-derives seed state inside the C bridge.
 *
 * An empty alphabet selects the default alphabet; zero length bounds select
 * the defaults. Custom alphabets and length bounds are validated on
 * construction; invalid alphabets throw Error with code "invalid_alphabet" and
 * invalid bounds throw Error with code "invalid_length".
 */
class Generator {
public:
    explicit Generator(std::string seed,
                       std::string_view alphabet = {},
                       int minLength = 0,
                       int maxLength = 0)
        : seed_(detail::toCString(seed, "seed")),
          alphabet_(detail::toCString(alphabet, "alphabet")),
          minLength_(minLength),
          maxLength_(maxLength) {
        if (handyid_validate_seed(seed_.c_str()) != 1) {
            throw Error(HANDYID_ERR_INVALID_SEED, "invalid_seed", "handyid: seed is required");
        }
        char buffer[128];
        detail::checkStatus(
            handyid_shuffled_alphabet_with_options(
                seed_.c_str(),
                alphabetPtr(),
                minLength_,
                maxLength_,
                buffer,
                sizeof(buffer)),
            displayAlphabet(),
            minLength_,
            maxLength_);
    }

    const std::string& seed() const noexcept { return seed_; }

    /** Return the seed-shuffled alphabet (default or custom alphabet length). */
    std::string alphabet() const {
        char buffer[128];
        detail::checkStatus(
            handyid_shuffled_alphabet_with_options(
                seed_.c_str(),
                alphabetPtr(),
                minLength_,
                maxLength_,
                buffer,
                sizeof(buffer)),
            displayAlphabet(),
            minLength_,
            maxLength_);
        return detail::readCodeBuffer(buffer, sizeof(buffer));
    }

    std::string encode(std::int64_t slot) const {
        char buffer[64];
        detail::checkStatus(
            handyid_encode_with_options(
                seed_.c_str(),
                alphabetPtr(),
                minLength_,
                maxLength_,
                static_cast<long long>(slot),
                buffer,
                sizeof(buffer)),
            displayAlphabet(),
            minLength_,
            maxLength_);
        return detail::readCodeBuffer(buffer, sizeof(buffer));
    }

    std::int64_t decode(std::string_view code) const {
        std::string cCode = detail::toCString(code, "code");
        long long slot = 0;
        detail::checkStatus(
            handyid_decode_with_options(
                seed_.c_str(),
                alphabetPtr(),
                minLength_,
                maxLength_,
                cCode.c_str(),
                &slot),
            displayAlphabet(),
            minLength_,
            maxLength_);
        return static_cast<std::int64_t>(slot);
    }

    ValidationResult validate(std::string_view input, bool trim = false) const {
        std::string cInput = detail::toCString(input, "input");
        char normalized[64];
        long long slot = 0;
        detail::checkStatus(
            handyid_validate_with_options(
                seed_.c_str(),
                alphabetPtr(),
                minLength_,
                maxLength_,
                cInput.c_str(),
                trim ? 1 : 0,
                &slot,
                normalized,
                sizeof(normalized)),
            displayAlphabet(),
            minLength_,
            maxLength_);
        return ValidationResult{
            detail::readCodeBuffer(normalized, sizeof(normalized)),
            static_cast<std::int64_t>(slot),
        };
    }

    bool valid(std::string_view input, bool trim = false) const {
        try {
            validate(input, trim);
            return true;
        } catch (const Error& error) {
            if (error.code() == "invalid_code") {
                return false;
            }
            throw;
        }
    }

private:
    const char* alphabetPtr() const noexcept {
        return alphabet_.empty() ? nullptr : alphabet_.c_str();
    }

    std::string_view displayAlphabet() const noexcept {
        return alphabet_.empty() ? kBaseAlphabet : std::string_view(alphabet_);
    }

    std::string seed_;
    std::string alphabet_;
    int minLength_;
    int maxLength_;
};

inline std::string encode(std::string_view seed,
                          std::int64_t slot,
                          std::string_view alphabet = {},
                          int minLength = 0,
                          int maxLength = 0) {
    return Generator(std::string(seed), alphabet, minLength, maxLength).encode(slot);
}

inline std::int64_t decode(std::string_view seed,
                           std::string_view code,
                           std::string_view alphabet = {},
                           int minLength = 0,
                           int maxLength = 0) {
    return Generator(std::string(seed), alphabet, minLength, maxLength).decode(code);
}

inline ValidationResult validate(std::string_view seed,
                                 std::string_view input,
                                 bool trim = false,
                                 std::string_view alphabet = {},
                                 int minLength = 0,
                                 int maxLength = 0) {
    return Generator(std::string(seed), alphabet, minLength, maxLength).validate(input, trim);
}

inline bool valid(std::string_view seed,
                  std::string_view input,
                  bool trim = false,
                  std::string_view alphabet = {},
                  int minLength = 0,
                  int maxLength = 0) {
    return Generator(std::string(seed), alphabet, minLength, maxLength).valid(input, trim);
}

inline std::string alphabet(std::string_view seed,
                            std::string_view customAlphabet = {},
                            int minLength = 0,
                            int maxLength = 0) {
    return Generator(std::string(seed), customAlphabet, minLength, maxLength).alphabet();
}



// --- Optional features and Structured Seeds (single format v1) ---

/**
 * Optional-feature generator. settingsJson is a JSON document such as
 * {"checksum":{"enabled":true,"version":1},"readability":{"enabled":true}}.
 * Empty settings disables all features and matches original v1 behavior.
 * minLength/maxLength are total code lengths (including checksum when enabled).
 */
class FeatureGenerator {
public:
    explicit FeatureGenerator(std::string seed,
                              std::string_view customAlphabet = {},
                              int minLength = 0,
                              int maxLength = 0,
                              std::string_view settingsJson = {})
        : seed_(detail::toCString(seed, "seed")),
          alphabet_(detail::toCString(customAlphabet, "alphabet")),
          minLength_(minLength),
          maxLength_(maxLength),
          settings_(detail::toCString(settingsJson, "settingsJson")) {
        if (handyid_validate_seed(seed_.c_str()) != 1) {
            throw Error(HANDYID_ERR_INVALID_SEED, "invalid_seed", "handyid: seed is required");
        }
        (void)alphabet();
    }

    const std::string& seed() const noexcept { return seed_; }

    std::string alphabet() const {
        char buffer[128];
        detail::checkStatus(
            handyid_shuffled_alphabet_with_features(seed_.c_str(), alphabetPtr(), minLength_,
                                                    maxLength_, settings_.c_str(), buffer,
                                                    sizeof(buffer)),
            displayAlphabet(), minLength_, maxLength_);
        return detail::readCodeBuffer(buffer, sizeof(buffer));
    }

    std::string encode(std::int64_t slot) const {
        char buffer[64];
        detail::checkStatus(
            handyid_encode_with_features(seed_.c_str(), alphabetPtr(), minLength_, maxLength_,
                                         settings_.c_str(), static_cast<long long>(slot),
                                         buffer, sizeof(buffer)),
            displayAlphabet(), minLength_, maxLength_);
        return detail::readCodeBuffer(buffer, sizeof(buffer));
    }

    std::int64_t decode(std::string_view code) const {
        std::string cCode = detail::toCString(code, "code");
        long long slot = 0;
        detail::checkStatus(
            handyid_decode_with_features(seed_.c_str(), alphabetPtr(), minLength_, maxLength_,
                                         settings_.c_str(), cCode.c_str(), &slot),
            displayAlphabet(), minLength_, maxLength_);
        return static_cast<std::int64_t>(slot);
    }

    void validate(std::string_view code) const {
        std::string cCode = detail::toCString(code, "code");
        detail::checkStatus(
            handyid_validate_code_with_features(cCode.c_str(), alphabetPtr(), minLength_,
                                                maxLength_, settings_.c_str()),
            displayAlphabet(), minLength_, maxLength_);
    }

    bool valid(std::string_view code) const {
        try {
            validate(code);
            return true;
        } catch (const Error& error) {
            if (error.code() == "checksum_mismatch" || error.code() == "invalid_character" ||
                error.code() == "invalid_length" || error.code() == "readability_violation") {
                return false;
            }
            throw;
        }
    }

    std::int64_t totalSlots() const {
        long long total = 0;
        detail::checkStatus(
            handyid_capacity_for_options(alphabetPtr(), minLength_, maxLength_,
                                         settings_.c_str(), &total),
            displayAlphabet(), minLength_, maxLength_);
        return static_cast<std::int64_t>(total);
    }

private:
    const char* alphabetPtr() const noexcept {
        return alphabet_.empty() ? nullptr : alphabet_.c_str();
    }
    std::string_view displayAlphabet() const noexcept {
        return alphabet_.empty() ? kBaseAlphabet : std::string_view(alphabet_);
    }

    std::string seed_;
    std::string alphabet_;
    int minLength_;
    int maxLength_;
    std::string settings_;
};

inline std::int64_t capacityForOptions(std::string_view alphabet = {},
                                       int minLength = 0,
                                       int maxLength = 0,
                                       std::string_view settingsJson = {}) {
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    long long total = 0;
    detail::checkStatus(
        handyid_capacity_for_options(pointer, minLength, maxLength, cSettings.c_str(), &total),
        alphabet, minLength, maxLength);
    return static_cast<std::int64_t>(total);
}

struct Int128 {
    std::int64_t high;
    std::int64_t low;
};

inline Int128 capacityForOptions128(std::string_view alphabet = {},
                                    int minLength = 0,
                                    int maxLength = 0,
                                    std::string_view settingsJson = {}) {
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    long long high = 0, low = 0;
    detail::checkStatus(
        handyid_capacity_for_options_128(pointer, minLength, maxLength, cSettings.c_str(), &high, &low),
        alphabet, minLength, maxLength);
    return Int128{static_cast<std::int64_t>(high), static_cast<std::int64_t>(low)};
}

inline std::string encodeWithFeatures(std::string_view seed, std::int64_t slot,
                                      std::string_view alphabet = {},
                                      int minLength = 0, int maxLength = 0,
                                      std::string_view settingsJson = {}) {
    return FeatureGenerator(std::string(seed), alphabet, minLength, maxLength, settingsJson)
        .encode(slot);
}

inline std::int64_t decodeWithFeatures(std::string_view seed, std::string_view code,
                                       std::string_view alphabet = {},
                                       int minLength = 0, int maxLength = 0,
                                       std::string_view settingsJson = {}) {
    return FeatureGenerator(std::string(seed), alphabet, minLength, maxLength, settingsJson)
        .decode(code);
}

inline bool validCodeWithFeatures(std::string_view code,
                                  std::string_view alphabet = {},
                                  int minLength = 0, int maxLength = 0,
                                  std::string_view settingsJson = {}) {
    std::string cCode = detail::toCString(code, "code");
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    int status = handyid_validate_code_with_features(cCode.c_str(), pointer, minLength, maxLength,
                                                     cSettings.c_str());
    if (status == HANDYID_OK) {
        return true;
    }
    if (status == HANDYID_ERR_INVALID_LENGTH || status == HANDYID_ERR_INVALID_CHARACTER ||
        status == HANDYID_ERR_CHECKSUM_MISMATCH || status == HANDYID_ERR_READABILITY_VIOLATION) {
        return false;
    }
    detail::checkStatus(status, alphabet, minLength, maxLength);
    return false;
}

inline bool validateChecksum(std::string_view code,
                             std::string_view alphabet = {},
                             int minLength = 0, int maxLength = 0,
                             std::string_view settingsJson = {}) {
    std::string cCode = detail::toCString(code, "code");
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    int status = handyid_validate_checksum(cCode.c_str(), pointer, minLength, maxLength,
                                           cSettings.c_str());
    if (status == HANDYID_OK) {
        return true;
    }
    if (status == HANDYID_ERR_CHECKSUM_MISMATCH || status == HANDYID_ERR_INVALID_LENGTH ||
        status == HANDYID_ERR_INVALID_CHARACTER) {
        return false;
    }
    detail::checkStatus(status, alphabet, minLength, maxLength);
    return false;
}

inline std::string suggestCorrectionsJson(std::string_view input,
                                          std::string_view alphabet = {},
                                          int minLength = 0, int maxLength = 0,
                                          std::string_view settingsJson = {},
                                          int expectedLength = 0,
                                          bool includeNonAdjacent = false) {
    std::string cInput = detail::toCString(input, "input");
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    const std::size_t capacity = 1u << 20;
    std::string output(capacity, '\0');
    detail::checkStatus(
        handyid_suggest_corrections_json(cInput.c_str(), pointer, minLength, maxLength,
                                         cSettings.c_str(), expectedLength,
                                         includeNonAdjacent ? 1 : 0, output.data(), output.size()),
        alphabet, minLength, maxLength);
    output.resize(std::strlen(output.c_str()));
    return output;
}

inline std::string profileActiveKeyID(std::string_view path) {
    std::string cPath = detail::toCString(path, "path");
    char buffer[64];
    detail::checkStatus(handyid_profile_active_key_id(cPath.c_str(), buffer, sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string profileEncode(std::string_view path, std::string_view keyID,
                                 std::int64_t slot) {
    std::string cPath = detail::toCString(path, "path");
    std::string cKey = detail::toCString(keyID, "keyID");
    char buffer[64];
    detail::checkStatus(handyid_profile_encode(cPath.c_str(), cKey.c_str(),
                                               static_cast<long long>(slot), buffer,
                                               sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::int64_t profileDecode(std::string_view path, std::string_view keyID,
                                  int formatVersion, std::string_view code) {
    std::string cPath = detail::toCString(path, "path");
    std::string cKey = detail::toCString(keyID, "keyID");
    std::string cCode = detail::toCString(code, "code");
    long long slot = 0;
    detail::checkStatus(
        handyid_profile_decode(cPath.c_str(), cKey.c_str(), formatVersion, cCode.c_str(), &slot));
    return static_cast<std::int64_t>(slot);
}

inline std::string structureSeed(std::string_view randomMaterial,
                                 std::string_view alphabet = {},
                                 int minLength = 0, int maxLength = 0,
                                 std::string_view settingsJson = {}) {
    std::string cRandom = detail::toCString(randomMaterial, "randomMaterial");
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    char buffer[1024];
    detail::checkStatus(
        handyid_seed_structure(cRandom.c_str(), pointer, minLength, maxLength,
                               cSettings.c_str(), buffer, sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string generateSeed(std::string_view alphabet = {},
                                int minLength = 0, int maxLength = 0,
                                std::string_view settingsJson = {}) {
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    char buffer[1024];
    detail::checkStatus(
        handyid_seed_generate(pointer, minLength, maxLength, cSettings.c_str(), buffer,
                              sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string migrateLegacySeed(std::string_view legacySeed,
                                     std::string_view alphabet = {},
                                     int minLength = 0, int maxLength = 0,
                                     std::string_view settingsJson = {}) {
    std::string cLegacy = detail::toCString(legacySeed, "legacySeed");
    std::string cAlphabet = detail::toCString(alphabet, "alphabet");
    std::string cSettings = detail::toCString(settingsJson, "settingsJson");
    const char* pointer = cAlphabet.empty() ? nullptr : cAlphabet.c_str();
    char buffer[1024];
    detail::checkStatus(
        handyid_seed_migrate(cLegacy.c_str(), pointer, minLength, maxLength,
                             cSettings.c_str(), buffer, sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string inspectSeedJson(std::string_view seed) {
    std::string cSeed = detail::toCString(seed, "seed");
    const std::size_t capacity = 4096;
    std::string output(capacity, '\0');
    detail::checkStatus(handyid_seed_inspect_json(cSeed.c_str(), output.data(), output.size()));
    output.resize(std::strlen(output.c_str()));
    return output;
}

inline std::string seedEncode(std::string_view structuredSeed, std::int64_t slot) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    char buffer[64];
    detail::checkStatus(handyid_seed_encode(cSeed.c_str(), static_cast<long long>(slot), buffer,
                                            sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::int64_t seedDecode(std::string_view structuredSeed, std::string_view code) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    std::string cCode = detail::toCString(code, "code");
    long long slot = 0;
    detail::checkStatus(handyid_seed_decode(cSeed.c_str(), cCode.c_str(), &slot));
    return static_cast<std::int64_t>(slot);
}

struct Ed25519KeyPair {
    std::string publicKey;
    std::string privateKey;
};

inline Ed25519KeyPair ed25519Keygen() {
    char pub[128];
    char priv[256];
    detail::checkStatus(handyid_seed_keygen(pub, sizeof(pub), priv, sizeof(priv)));
    return Ed25519KeyPair{detail::readCodeBuffer(pub, sizeof(pub)),
                          detail::readCodeBuffer(priv, sizeof(priv))};
}

inline std::string seedSign(std::string_view structuredSeed,
                            std::string_view privateKeyB64,
                            std::string_view keyId = {}) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    std::string cKey = detail::toCString(privateKeyB64, "privateKey");
    std::string cKeyId = detail::toCString(keyId, "keyId");
    char buffer[2048];
    detail::checkStatus(handyid_seed_sign(cSeed.c_str(), cKey.c_str(), cKeyId.c_str(),
                                          buffer, sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string seedVerifyJson(std::string_view structuredSeed,
                                  std::string_view publicKeyB64 = {}) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    std::string cKey = detail::toCString(publicKeyB64, "publicKey");
    char buffer[2048];
    int status = handyid_seed_verify_json(cSeed.c_str(), cKey.c_str(), buffer, sizeof(buffer));
    if (status != HANDYID_OK && status != HANDYID_ERR_SIGNATURE_VERIFICATION_FAILED &&
        status != HANDYID_ERR_TRUSTED_PUBLIC_KEY_REQUIRED) {
        detail::checkStatus(status);
    }
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline std::string seedRemoveSignature(std::string_view structuredSeed) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    char buffer[2048];
    detail::checkStatus(handyid_seed_remove_signature(cSeed.c_str(), buffer, sizeof(buffer)));
    return detail::readCodeBuffer(buffer, sizeof(buffer));
}

inline bool seedValidate(std::string_view structuredSeed, std::string_view code) {
    std::string cSeed = detail::toCString(structuredSeed, "structuredSeed");
    std::string cCode = detail::toCString(code, "code");
    int status = handyid_seed_validate(cSeed.c_str(), cCode.c_str());
    if (status == HANDYID_OK) {
        return true;
    }
    if (status == HANDYID_ERR_INVALID_LENGTH || status == HANDYID_ERR_INVALID_CHARACTER ||
        status == HANDYID_ERR_CHECKSUM_MISMATCH || status == HANDYID_ERR_READABILITY_VIOLATION) {
        return false;
    }
    detail::checkStatus(status);
    return false;
}

}  // namespace handyid

#endif  // HANDYID_HPP_
