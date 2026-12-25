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

}  // namespace handyid

#endif  // HANDYID_HPP_
