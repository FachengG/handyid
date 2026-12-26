#include <algorithm>
#include <cstdint>
#include <cassert>
#include <fstream>
#include <functional>
#include <iostream>
#include <stdexcept>
#include <string>

#include "handyid.hpp"

namespace {

int checkedSlots = 0;

std::string extractString(const std::string& line, const std::string& key) {
    std::size_t keyPos = line.find(key);
    if (keyPos == std::string::npos) {
        return {};
    }
    std::size_t first = line.find('"', keyPos + key.size());
    if (first == std::string::npos) {
        return {};
    }
    std::size_t second = line.find('"', first + 1);
    if (second == std::string::npos) {
        return {};
    }
    return line.substr(first + 1, second - first - 1);
}

void expectError(const std::function<void()>& action, const std::string& expectedCode) {
    try {
        action();
    } catch (const handyid::Error& error) {
        assert(error.code() == expectedCode);
        return;
    }
    assert(false && "expected handyid::Error");
}

}  // namespace

int main() {
    static_assert(handyid::kFormatVersion == 1);
    static_assert(handyid::kMinLength == 4);
    static_assert(handyid::kMaxLength == 12);
    static_assert(handyid::kTotalSlots == 4311578947360000LL);
    static_assert(handyid::kBaseAlphabet == "3457DFHJPRTaefhjnrty");
    static_assert(handyid::kTotalSlots ==
                  handyid::detail::totalSlotsForBase(
                      static_cast<int>(handyid::kBaseAlphabet.size()),
                      handyid::kMinLength,
                      handyid::kMaxLength));

    assert(handyid::totalSlots() == handyid::kTotalSlots);
    assert(handyid::totalSlots() == 4311578947360000LL);
    assert(handyid::totalSlots("") == handyid::kTotalSlots);
    assert(handyid::totalSlots(handyid::kBaseAlphabet) == handyid::kTotalSlots);
    assert(handyid::totalSlots("01") == 8176LL);
    assert(handyid::totalSlots("0123456789ABCDEF") == 300239975153664LL);
    expectError([] { handyid::totalSlots("a"); }, "invalid_alphabet");
    expectError([] { handyid::totalSlots("aab"); }, "invalid_alphabet");

    std::ifstream input("testdata/format_v1_vectors.json");
    if (!input) {
        std::cerr << "run from repository root; missing testdata/format_v1_vectors.json\n";
        return 1;
    }

    bool inVectors = false;
    std::string seed;
    std::string pendingSlot;
    std::string line;
    while (std::getline(input, line)) {
        if (line.find("\"vectors\"") != std::string::npos) {
            inVectors = true;
            continue;
        }
        if (!inVectors) {
            continue;
        }
        const std::string seedValue = extractString(line, "\"seed\":");
        if (!seedValue.empty()) {
            seed = seedValue;
            pendingSlot.clear();
            continue;
        }
        const std::string alphabetValue = extractString(line, "\"alphabet\":");
        if (!alphabetValue.empty() && !seed.empty()) {
            assert(handyid::Generator(seed).alphabet() == alphabetValue);
            continue;
        }
        const std::string slotValue = extractString(line, "\"slot\":");
        if (!slotValue.empty()) {
            pendingSlot = slotValue;
            continue;
        }
        const std::string codeValue = extractString(line, "\"code\":");
        if (!codeValue.empty() && !pendingSlot.empty() && !seed.empty()) {
            const std::int64_t slot = std::stoll(pendingSlot);
            pendingSlot.clear();
            handyid::Generator generator(seed);
            assert(generator.encode(slot) == codeValue);
            assert(generator.decode(codeValue) == slot);
            const handyid::ValidationResult exact = generator.validate(codeValue);
            assert(exact.code == codeValue && exact.slot == slot);
            const handyid::ValidationResult trimmed =
                generator.validate(" \t" + codeValue + "\n", true);
            assert(trimmed.code == codeValue && trimmed.slot == slot);
            assert(generator.valid(codeValue));
            assert(!generator.valid(" " + codeValue + " ", false));
            assert(generator.valid(" " + codeValue + " ", true));
            ++checkedSlots;
        }
    }
    assert(checkedSlots > 0);

    // Reference values for the documented example seed.
    {
        handyid::Generator generator("42");
        assert(generator.alphabet() == "n7RehD3arPTFt54fyHjJ");
        assert(generator.encode(1) == "y4PR");
        assert(generator.encode(2) == "Hae3");
        assert(generator.encode(3) == "hr4t");
        assert(generator.encode(42) == "JaD3");
        assert(generator.encode(handyid::kTotalSlots) == "TtaTfDy5eejP");
        assert(handyid::Generator("42", "").encode(1) == "y4PR");
        assert(handyid::Generator("42").decode("y4PR") == 1);
    }

    expectError([] { handyid::Generator("   "); }, "invalid_seed");
    expectError([] { handyid::encode("error-test-seed", 0); }, "exhausted");
    expectError([] { handyid::encode("error-test-seed", handyid::kTotalSlots + 1); }, "exhausted");
    expectError([] { handyid::decode("error-test-seed", "57dF"); }, "invalid_code");
    expectError([] { handyid::decode("error-test-seed", " 57DF"); }, "invalid_code");
    expectError([] { handyid::decode("error-test-seed", ""); }, "invalid_code");
    expectError([] { handyid::validate("error-test-seed", "57dF"); }, "invalid_code");

    // Invalid-code errors list the allowed characters so manual entry mistakes
    // are easy to diagnose.
    try {
        (void)handyid::decode("error-test-seed", "57dF");
        assert(false && "expected invalid_code");
    } catch (const handyid::Error& error) {
        assert(error.code() == "invalid_code");
        const std::string message = error.what();
        assert(message.find("allowed characters") != std::string::npos);
        assert(message.find(std::string(handyid::kBaseAlphabet)) != std::string::npos);
    }

    assert(handyid::normalize(" \t57DF\n") == "57DF");
    assert(handyid::normalize("\t57df  ") == "57df");
    assert(handyid::validateSeed("error-test-seed"));
    assert(!handyid::validateSeed("   "));
    assert(handyid::validCode("57DF"));
    assert(!handyid::validCode("57dF"));
    assert(!handyid::validCode("579D"));

    // Custom alphabet: hexadecimal round-trip, seed-shuffled permutation and
    // alphabet-specific error hints.
    const std::string hexAlphabet = "0123456789ABCDEF";
    {
        handyid::Generator generator("42", hexAlphabet);
        const std::string code = generator.encode(42);
        assert(code.size() >= static_cast<std::size_t>(handyid::kMinLength));
        assert(code.size() <= static_cast<std::size_t>(handyid::kMaxLength));
        assert(code != handyid::Generator("42").encode(42));
        assert(generator.decode(code) == 42);
        assert(generator.valid(code));
        assert(!generator.valid("zzzz"));
        const handyid::ValidationResult validated =
            generator.validate(" \t" + code + "\n", true);
        assert(validated.code == code && validated.slot == 42);

        const std::string shuffled = generator.alphabet();
        std::string sortedShuffled = shuffled;
        std::string sortedHex = hexAlphabet;
        std::sort(sortedShuffled.begin(), sortedShuffled.end());
        std::sort(sortedHex.begin(), sortedHex.end());
        assert(shuffled.size() == hexAlphabet.size());
        assert(sortedShuffled == sortedHex);

        assert(handyid::encode("42", 42, hexAlphabet) == code);
        assert(handyid::decode("42", code, hexAlphabet) == 42);
        assert(handyid::validate("42", code, false, hexAlphabet).slot == 42);
        assert(handyid::valid("42", code, false, hexAlphabet));
        assert(handyid::alphabet("42", hexAlphabet) == shuffled);

        try {
            (void)generator.decode("zzzz");
            assert(false && "expected invalid_code");
        } catch (const handyid::Error& error) {
            assert(error.code() == "invalid_code");
            const std::string message = error.what();
            assert(message.find("allowed characters") != std::string::npos);
            assert(message.find(hexAlphabet) != std::string::npos);
        }
    }

    // Binary alphabet round-trips and is rejected by the default alphabet.
    const std::string binaryAlphabet = "01";
    {
        handyid::Generator generator("42", binaryAlphabet);
        const std::string code = generator.encode(42);
        assert(generator.decode(code) == 42);
        assert(generator.valid(code));
        assert(handyid::valid("42", code, false, binaryAlphabet));
        assert(!handyid::Generator("42").valid(code));
        const std::int64_t binaryTotal = handyid::totalSlots(binaryAlphabet);
        assert(binaryTotal == 8176LL);
        assert(generator.decode(generator.encode(binaryTotal)) == binaryTotal);
        expectError([&] { generator.encode(binaryTotal + 1); }, "exhausted");
    }

    // Configurable length bounds with the default alphabet.
    {
        handyid::Generator bounded("42", "", 2, 4);
        const std::string code = bounded.encode(1);
        assert(code.size() == 2);
        assert(code == "4R");
        assert(bounded.decode(code) == 1);
        assert(!handyid::Generator("42").valid(code));
        expectError([&] { handyid::Generator("42").decode(code); }, "invalid_code");
        assert(bounded.valid(code));
        assert(!bounded.valid("y4PRX"));
        const handyid::ValidationResult validated =
            bounded.validate(" \t" + code + "\n", true);
        assert(validated.code == code && validated.slot == 1);
        assert(bounded.alphabet() == handyid::Generator("42").alphabet());
        assert(handyid::encode("42", 1, "", 2, 4) == code);
        assert(handyid::decode("42", code, "", 2, 4) == 1);
        assert(handyid::validate("42", " " + code + " ", true, "", 2, 4).slot == 1);
        assert(handyid::valid("42", code, false, "", 2, 4));
        assert(handyid::alphabet("42", "", 2, 4) == bounded.alphabet());

        std::int64_t offset = 0;
        std::int64_t capacity = 20 * 20;
        for (int width = 2; width <= 4; ++width) {
            for (std::int64_t slot : {offset + 1, offset + capacity}) {
                const std::string encoded = bounded.encode(slot);
                assert(encoded.size() == static_cast<std::size_t>(width));
                assert(bounded.decode(encoded) == slot);
            }
            offset += capacity;
            capacity *= 20;
        }
        assert(offset == 168400);
        expectError([&] { bounded.encode(0); }, "exhausted");
        expectError([&] { bounded.encode(168401); }, "exhausted");
        try {
            (void)bounded.decode("y4PRX");
            assert(false && "expected invalid_code");
        } catch (const handyid::Error& error) {
            assert(error.code() == "invalid_code");
            const std::string message = error.what();
            assert(message.find("2..4") != std::string::npos);
            assert(message.find(std::string(handyid::kBaseAlphabet)) != std::string::npos);
        }
    }
    assert(handyid::totalSlots("", 2, 4) == 168400);
    assert(handyid::totalSlots("", 0, 4) == 160000);
    assert(handyid::encode("42", 1, "", 0, 4).size() == 4);

    // Configurable length bounds with a custom alphabet.
    {
        handyid::Generator bounded("42", hexAlphabet, 2, 4);
        assert(handyid::totalSlots(hexAlphabet, 2, 4) == 69888);
        const std::string code = bounded.encode(42);
        assert(code.size() >= 2 && code.size() <= 4);
        assert(bounded.decode(code) == 42);
        assert(bounded.valid(code));
        assert(handyid::valid("42", code, false, hexAlphabet, 2, 4));
        const handyid::ValidationResult validated =
            bounded.validate(" \t" + code + "\n", true);
        assert(validated.code == code && validated.slot == 42);
        for (std::int64_t slot : {1, 256, 257, 4352, 4353, 69888}) {
            const std::string encoded = bounded.encode(slot);
            assert(bounded.decode(encoded) == slot);
        }
        expectError([&] { bounded.encode(69889); }, "exhausted");
        try {
            (void)bounded.decode("zzzzz");
            assert(false && "expected invalid_code");
        } catch (const handyid::Error& error) {
            assert(error.code() == "invalid_code");
            const std::string message = error.what();
            assert(message.find("2..4") != std::string::npos);
            assert(message.find(hexAlphabet) != std::string::npos);
        }
    }

    // Invalid length bounds are rejected with invalid_length.
    expectError([] { handyid::Generator("42", "", 5, 3); }, "invalid_length");
    expectError([] { handyid::Generator("42", "", -1, 4); }, "invalid_length");
    expectError([] { handyid::Generator("42", "", 0, 15); }, "invalid_length");
    expectError([] { handyid::Generator("42", "", 4, 33); }, "invalid_length");
    expectError([] { handyid::encode("42", 1, "", 5, 3); }, "invalid_length");
    expectError([] { handyid::decode("42", "4R", "", 4, 33); }, "invalid_length");
    expectError([] { handyid::validate("42", "4R", false, "", 5, 3); }, "invalid_length");
    expectError([] { handyid::valid("42", "4R", false, "", 5, 3); }, "invalid_length");
    expectError([] { handyid::alphabet("42", "", 5, 3); }, "invalid_length");
    expectError([] { handyid::totalSlots("", 5, 3); }, "invalid_length");
    expectError([] { handyid::totalSlots("", 0, 15); }, "invalid_length");
    expectError([] { handyid::Generator("42", "aab", 2, 4); }, "invalid_alphabet");

    // Long custom alphabets are supported when short bounds fit the capacity.
    {
        std::string longAlphabet;
        for (int c = 33; c <= 126; ++c) {
            longAlphabet.push_back(static_cast<char>(c));
        }
        assert(handyid::totalSlots(longAlphabet, 2, 2) == 8836);
        handyid::Generator generator("42", longAlphabet, 2, 2);
        assert(generator.alphabet().size() == 94);
        const std::string code = generator.encode(1);
        assert(code.size() == 2);
        assert(generator.decode(code) == 1);
    }

    // Invalid alphabets are rejected with invalid_alphabet.
    expectError([] { handyid::Generator("42", "a"); }, "invalid_alphabet");
    expectError([] { handyid::Generator("42", "aab"); }, "invalid_alphabet");
    expectError([] { handyid::Generator("42", "AB CD"); }, "invalid_alphabet");
    expectError([] { handyid::Generator("42", "AB\xC3\xA9"); }, "invalid_alphabet");
    try {
        std::string thirtyEight(38, '!');
        for (std::size_t i = 0; i < thirtyEight.size(); ++i) {
            thirtyEight[i] = static_cast<char>('!' + i);
        }
        handyid::Generator generator("42", thirtyEight);
        assert(false && "expected invalid_alphabet");
    } catch (const handyid::Error& error) {
        assert(error.code() == "invalid_alphabet");
        assert(std::string(error.what()) == "handyid: invalid alphabet");
    }
    expectError([] { handyid::encode("42", 1, "aab"); }, "invalid_alphabet");
    expectError([] { handyid::decode("42", "0000", "aab"); }, "invalid_alphabet");
    expectError(
        [] { handyid::validate("42", "0000", false, "aab"); },
        "invalid_alphabet");

    // Optional feature and Structured Seed smoke tests.
    assert(handyid::capacityForOptions() == handyid::kTotalSlots);
    assert(handyid::capacityForOptions("", 0, 0, "{\"checksum\":{\"enabled\":true,\"version\":1}}") == 215578947368000LL);
    {
        const handyid::Int128 enhancedCapacity =
            handyid::capacityForOptions128("", 0, 0, "{\"enhanced\":true}");
        assert(enhancedCapacity.high == 0);
        assert(static_cast<std::uint64_t>(enhancedCapacity.low) == 16024522975128986079ULL);
    }
    const std::string checksumCode = handyid::encodeWithFeatures(
        "42", 42, "", 0, 0, "{\"checksum\":{\"enabled\":true,\"version\":1}}");
    assert(checksumCode.size() == 4);
    assert(handyid::decodeWithFeatures(
               "42", checksumCode, "", 0, 0, "{\"checksum\":{\"enabled\":true,\"version\":1}}") == 42);
    assert(handyid::validCodeWithFeatures(checksumCode, "", 0, 0,
                                          "{\"checksum\":{\"enabled\":true,\"version\":1}}"));
    const std::string enhancedCode =
        handyid::encodeWithFeatures("enhanced-legacy", 42, "", 0, 0, "{\"enhanced\":true}");
    for (std::size_t i = 0; i + 1 < enhancedCode.size(); ++i) {
        assert(enhancedCode[i] != enhancedCode[i + 1]);
    }
    assert(handyid::decodeWithFeatures("enhanced-legacy", enhancedCode, "", 0, 0,
                                       "{\"enhanced\":true}") == 42);
    const std::string cryptoSeed = handyid::structureSeed(
        "000102030405060708090a0b0c0d0e0f", "", 0, 0, "{\"cryptographic\":true}");
    assert(handyid::seedEncode(cryptoSeed, 42) == "5aar3JeTT4TD");
    assert(handyid::seedDecode(cryptoSeed, "5aar3JeTT4TD") == 42);
    assert(handyid::inspectSeedJson(cryptoSeed).find("ff1-cyclewalk-v1") != std::string::npos);
    try {
        (void)handyid::encodeWithFeatures("legacy-seed", 1, "", 0, 0, "{\"cryptographic\":true}");
        assert(false && "legacy seed must not enable cryptographic mode");
    } catch (const handyid::Error& error) {
        assert(error.code() == "cryptographic_seed_required");
    }
    const std::string structured = handyid::structureSeed("0123456789abcdef", "", 0, 0,
                                                          "{\"enhanced\":true}");
    const std::string seededCode = handyid::seedEncode(structured, 42);
    assert(handyid::seedDecode(structured, seededCode) == 42);
    assert(handyid::seedValidate(structured, seededCode));
    assert(handyid::inspectSeedJson(structured).find("\"enhanced\"") != std::string::npos);

    {
        const handyid::Ed25519KeyPair keys = handyid::ed25519Keygen();
        const std::string signedSeed = handyid::seedSign(structured, keys.privateKey, "cpp-key");
        assert(signedSeed.find("ed25519:v1:") != std::string::npos);
        const std::string verified = handyid::seedVerifyJson(signedSeed, keys.publicKey);
        assert(verified.find("\"valid\"") != std::string::npos);
        assert(handyid::seedRemoveSignature(signedSeed) == structured);
        assert(handyid::seedEncode(signedSeed, 42) == seededCode);
    }

    std::cout << "c++ bindings: ok (" << checkedSlots << " golden slots)\n";
    return 0;
}
