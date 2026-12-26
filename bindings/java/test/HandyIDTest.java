package handyid;

import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;

/** Parity test for the Java binding against testdata/format_v1_vectors.json. */
public final class HandyIDTest {
    private static int checkedSlots = 0;

    public static void main(String[] args) throws Exception {
        Path vectorsPath = Path.of("testdata", "format_v1_vectors.json");
        check(Files.isRegularFile(vectorsPath), "run from repository root; missing " + vectorsPath);

        check(HandyID.FORMAT_VERSION == 1, "FORMAT_VERSION");
        check(HandyID.MIN_LENGTH == 4, "MIN_LENGTH");
        check(HandyID.MAX_LENGTH == 12, "MAX_LENGTH");
        check(HandyID.TOTAL_SLOTS == 4311578947360000L, "TOTAL_SLOTS");
        check(HandyID.BASE_ALPHABET.equals("3457DFHJPRTaefhjnrty"), "BASE_ALPHABET");

        boolean inVectors = false;
        String seed = null;
        Long pendingSlot = null;
        for (String line : Files.readAllLines(vectorsPath)) {
            if (line.contains("\"vectors\"")) {
                inVectors = true;
                continue;
            }
            if (!inVectors) {
                continue;
            }
            String seedValue = extractString(line, "\"seed\":");
            if (seedValue != null) {
                seed = seedValue;
                pendingSlot = null;
                continue;
            }
            String alphabetValue = extractString(line, "\"alphabet\":");
            if (alphabetValue != null && seed != null) {
                check(HandyID.alphabet(seed).equals(alphabetValue), "alphabet for " + seed);
                continue;
            }
            String slotValue = extractString(line, "\"slot\":");
            if (slotValue != null) {
                pendingSlot = Long.parseLong(slotValue);
                continue;
            }
            String codeValue = extractString(line, "\"code\":");
            if (codeValue != null && pendingSlot != null && seed != null) {
                long slot = pendingSlot;
                pendingSlot = null;
                check(HandyID.encode(seed, slot).equals(codeValue), "encode " + seed + " " + slot);
                check(HandyID.decode(seed, codeValue) == slot, "decode " + seed + " " + codeValue);
                HandyID.ValidationResult exact = HandyID.validate(seed, codeValue);
                check(exact.code().equals(codeValue) && exact.slot() == slot, "validate exact");
                HandyID.ValidationResult trimmed =
                        HandyID.validate(seed, " \t" + codeValue + "\n", true);
                check(trimmed.code().equals(codeValue) && trimmed.slot() == slot, "validate trim");
                check(HandyID.valid(seed, codeValue), "valid exact");
                check(!HandyID.valid(seed, " " + codeValue + " ", false), "untrimmed valid");
                check(HandyID.valid(seed, " " + codeValue + " ", true), "trimmed valid");
                checkedSlots++;
            }
        }
        check(checkedSlots > 0, "no golden vectors were checked");

        // Error mapping.
        expectError(() -> HandyID.encode("   ", 1), "invalid_seed");
        expectError(() -> HandyID.encode("error-test-seed", 0), "exhausted");
        expectError(() -> HandyID.encode("error-test-seed", HandyID.TOTAL_SLOTS + 1), "exhausted");
        expectError(() -> HandyID.decode("error-test-seed", "57dF"), "invalid_code");
        expectError(() -> HandyID.decode("error-test-seed", " 57DF"), "invalid_code");
        expectError(() -> HandyID.decode("error-test-seed", ""), "invalid_code");
        expectError(() -> HandyID.validate("error-test-seed", "57dF", false), "invalid_code");
        try {
            HandyID.decode("error-test-seed", "57dF");
            throw new AssertionError("expected invalid_code");
        } catch (HandyID.HandyIDException error) {
            check(error.getMessage().contains(HandyID.BASE_ALPHABET), "error hint must contain alphabet");
        }
        String customErrorAlphabet = "0123456789ABCDEF";
        try {
            HandyID.decode("42", "57dF", customErrorAlphabet);
            throw new AssertionError("expected invalid_code");
        } catch (HandyID.HandyIDException error) {
            check(error.getMessage().contains(customErrorAlphabet), "custom error hint must contain alphabet");
        }

        check(HandyID.normalize(" \t57DF\n").equals("57DF"), "normalize");
        check(HandyID.normalize("\t57df  ").equals("57df"), "normalize preserves case");
        check(HandyID.validateSeed("error-test-seed"), "validateSeed valid");
        check(!HandyID.validateSeed("   "), "validateSeed blank");
        check(HandyID.validCode("57DF"), "validCode valid");
        check(!HandyID.validCode("57df"), "validCode invalid");

        // Custom alphabets keep recoverability and compute their own capacity.
        String customAlphabet = "0123456789ABCDEF";
        String customShuffled = HandyID.alphabet("42", customAlphabet);
        check(!customShuffled.equals(customAlphabet), "custom alphabet should be shuffled");
        String customCode = HandyID.encode("42", 42, customAlphabet);
        check(HandyID.decode("42", customCode, customAlphabet) == 42, "custom decode");
        check(HandyID.valid("42", customCode, false, customAlphabet), "custom valid");
        HandyID.ValidationResult customResult =
                HandyID.validate("42", " " + customCode + " ", true, customAlphabet);
        check(customResult.code().equals(customCode) && customResult.slot() == 42, "custom validate");
        expectError(() -> HandyID.encode("42", 1, "aab"), "invalid_alphabet");
        expectError(() -> HandyID.encode("42", 1, "AB CD"), "invalid_alphabet");
        expectError(() -> HandyID.encode("42", 1, "ABé"), "invalid_alphabet");
        String binaryCode = HandyID.encode("42", 42, "01");
        check(HandyID.decode("42", binaryCode, "01") == 42, "binary decode");
        check(!HandyID.valid("42", binaryCode), "default rejects binary code");

        // Configurable length bounds.
        String shortCode = HandyID.encode("42", 1, "", 2, 4);
        check(shortCode.length() == 2, "bounded encode length");
        check(shortCode.equals("4R"), "bounded encode reference");
        check(HandyID.decode("42", shortCode, "", 2, 4) == 1, "bounded decode");
        expectError(() -> HandyID.decode("42", shortCode), "invalid_code");
        check(!HandyID.valid("42", shortCode), "default rejects short code");
        check(HandyID.valid("42", shortCode, false, "", 2, 4), "bounded valid");
        HandyID.ValidationResult bounded =
                HandyID.validate("42", " \t" + shortCode + "\n", true, "", 2, 4);
        check(bounded.code().equals(shortCode) && bounded.slot() == 1, "bounded validate");
        check(HandyID.alphabet("42", "", 2, 4).equals(HandyID.alphabet("42")), "bounded alphabet");

        long offset = 0;
        long capacity = 20L * 20L;
        for (int width = 2; width <= 4; width++) {
            for (long slot : new long[] {offset + 1, offset + capacity}) {
                String code = HandyID.encode("42", slot, "", 2, 4);
                check(code.length() == width, "default bounded length at slot " + slot);
                check(HandyID.decode("42", code, "", 2, 4) == slot, "default bounded round-trip " + slot);
            }
            offset += capacity;
            capacity *= 20L;
        }
        check(offset == 168400L, "default bounded total offset");

        check(HandyID.totalSlots() == HandyID.TOTAL_SLOTS, "totalSlots default");
        check(HandyID.totalSlots(HandyID.BASE_ALPHABET) == HandyID.TOTAL_SLOTS, "totalSlots base");
        check(HandyID.totalSlots("01") == 8176L, "totalSlots binary");
        check(HandyID.totalSlots("", 2, 4) == 168400L, "totalSlots bounded default");
        check(HandyID.totalSlots(customAlphabet, 2, 4) == 69888L, "totalSlots bounded hex");
        check(HandyID.totalSlots("", 0, 4) == 160000L, "totalSlots zero min default");

        String hexBounded = HandyID.encode("42", 42, customAlphabet, 2, 4);
        check(hexBounded.length() >= 2 && hexBounded.length() <= 4, "hex bounded length");
        check(HandyID.decode("42", hexBounded, customAlphabet, 2, 4) == 42, "hex bounded decode");
        check(HandyID.valid("42", hexBounded, false, customAlphabet, 2, 4), "hex bounded valid");
        HandyID.ValidationResult hexBoundedResult =
                HandyID.validate("42", " " + hexBounded + " ", true, customAlphabet, 2, 4);
        check(hexBoundedResult.code().equals(hexBounded) && hexBoundedResult.slot() == 42,
                "hex bounded validate");
        for (long slot : new long[] {1, 256, 257, 4352, 4353, 69888}) {
            String code = HandyID.encode("42", slot, customAlphabet, 2, 4);
            check(HandyID.decode("42", code, customAlphabet, 2, 4) == slot,
                    "hex bounded round-trip " + slot);
        }
        expectError(() -> HandyID.encode("42", 69889, customAlphabet, 2, 4), "exhausted");

        // Invalid length bounds map to invalid_length.
        expectError(() -> HandyID.encode("42", 1, "", 5, 3), "invalid_length");
        expectError(() -> HandyID.encode("42", 1, "", -1, 4), "invalid_length");
        expectError(() -> HandyID.encode("42", 1, "", 0, 15), "invalid_length");
        expectError(() -> HandyID.decode("42", "4R", "", 4, 33), "invalid_length");
        expectError(() -> HandyID.validate("42", "4R", false, "", 5, 3), "invalid_length");
        expectError(() -> HandyID.valid("42", "4R", false, "", 5, 3), "invalid_length");
        expectError(() -> HandyID.alphabet("42", "", 5, 3), "invalid_length");
        expectError(() -> HandyID.totalSlots("", 5, 3), "invalid_length");
        expectError(() -> HandyID.totalSlots("", 0, 15), "invalid_length");
        expectError(() -> HandyID.encode("42", 1, "aab", 2, 4), "invalid_alphabet");

        // Long custom alphabets are supported when short bounds fit the capacity.
        StringBuilder longAlphabetBuilder = new StringBuilder();
        for (int c = 33; c <= 126; c++) {
            longAlphabetBuilder.append((char) c);
        }
        String longAlphabet = longAlphabetBuilder.toString();
        check(HandyID.totalSlots(longAlphabet, 2, 2) == 8836L, "long alphabet capacity");
        check(HandyID.alphabet("42", longAlphabet, 2, 2).length() == 94, "long alphabet output length");
        String longAlphabetCode = HandyID.encode("42", 1, longAlphabet, 2, 2);
        check(longAlphabetCode.length() == 2, "long alphabet code length");
        check(HandyID.decode("42", longAlphabetCode, longAlphabet, 2, 2) == 1,
                "long alphabet round-trip");

        // Invalid-code hints include the configured alphabet and length range.
        try {
            HandyID.decode("42", "y4PRX", "", 2, 4);
            throw new AssertionError("expected invalid_code");
        } catch (HandyID.HandyIDException error) {
            check(error.errorCode().equals("invalid_code"), "bounded error code");
            check(error.getMessage().contains("2..4"), "bounded error hint must contain 2..4");
            check(error.getMessage().contains(HandyID.BASE_ALPHABET),
                    "bounded error hint must contain alphabet");
        }
        try {
            HandyID.decode("42", "zzzzz", customAlphabet, 2, 4);
            throw new AssertionError("expected invalid_code");
        } catch (HandyID.HandyIDException error) {
            check(error.errorCode().equals("invalid_code"), "hex bounded error code");
            check(error.getMessage().contains("2..4"), "hex bounded error hint must contain 2..4");
            check(error.getMessage().contains(customAlphabet),
                    "hex bounded error hint must contain alphabet");
        }

        // Concurrent calls use independent confined arenas.
        ExecutorService pool = Executors.newFixedThreadPool(8);
        try {
            List<Callable<Void>> tasks = new ArrayList<>();
            for (int worker = 0; worker < 8; worker++) {
                tasks.add(() -> {
                    for (long slot = 1; slot <= 200; slot++) {
                        String code = HandyID.encode("concurrent-java-seed", slot);
                        if (HandyID.decode("concurrent-java-seed", code) != slot) {
                            throw new AssertionError("concurrent round-trip mismatch");
                        }
                    }
                    return null;
                });
            }
            List<Future<Void>> futures = pool.invokeAll(tasks);
            for (Future<Void> future : futures) {
                future.get();
            }
        } finally {
            pool.shutdownNow();
        }

        // Optional features and Structured Seed smoke tests.
        check(HandyID.capacityForOptions(null, 0, 0, "") == 4311578947360000L, "default capacity");
        check(HandyID.capacityForOptions(null, 0, 0, HandyID.CHECKSUM_SETTINGS) == 215578947368000L,
                "checksum capacity");
        String checksumCode = HandyID.encodeWithFeatures("42", 42, null, 0, 0,
                HandyID.CHECKSUM_SETTINGS);
        check(checksumCode.length() == 4, "checksum code length");
        check(HandyID.decodeWithFeatures("42", checksumCode, null, 0, 0,
                HandyID.CHECKSUM_SETTINGS) == 42, "checksum decode");
        check(HandyID.validCodeWithFeatures(checksumCode, null, 0, 0,
                HandyID.CHECKSUM_SETTINGS), "checksum valid");
        String enhancedCode = HandyID.encodeWithFeatures("enhanced-legacy", 42, null, 0, 0,
                "{\"enhanced\":true}");
        for (int i = 0; i + 1 < enhancedCode.length(); i++) {
            check(enhancedCode.charAt(i) != enhancedCode.charAt(i + 1), "enhanced adjacent");
        }
        check(HandyID.decodeWithFeatures("enhanced-legacy", enhancedCode, null, 0, 0,
                "{\"enhanced\":true}") == 42, "enhanced decode");
        check(HandyID.validateChecksum(checksumCode, null, 0, 0,
                HandyID.CHECKSUM_SETTINGS), "validate checksum");
        String cryptoSeed = HandyID.structureSeed("000102030405060708090a0b0c0d0e0f",
                null, 0, 0, HandyID.CRYPTOGRAPHIC_SETTINGS);
        check(HandyID.seedEncode(cryptoSeed, 42).equals("5aar3JeTT4TD"), "crypto golden vector");
        check(HandyID.seedDecode(cryptoSeed, "5aar3JeTT4TD") == 42, "crypto decode");
        check(HandyID.inspectSeedJSON(cryptoSeed).contains("ff1-cyclewalk-v1"), "crypto inspect");
        expectError(() -> HandyID.encodeWithFeatures("legacy-seed", 1, null, 0, 0,
                HandyID.CRYPTOGRAPHIC_SETTINGS), "cryptographic_seed_required");
        String structured = HandyID.structureSeed("0123456789abcdef", null, 0, 0,
                "{\"enhanced\":true}");
        check(structured.split("\\.").length == 4, "structured seed fields");
        String seededCode = HandyID.seedEncode(structured, 42);
        check(HandyID.seedDecode(structured, seededCode) == 42, "structured decode");
        check(HandyID.seedValidate(structured, seededCode), "structured validate");
        check(HandyID.inspectSeedJSON(structured).contains("\"enhanced\""),
                "structured inspect");

        long[] cap128 = HandyID.capacityForOptions128(null, 0, 0, HandyID.ENHANCED_SETTINGS);
        java.math.BigInteger capBig = java.math.BigInteger.valueOf(cap128[0]).shiftLeft(64)
                .add(new java.math.BigInteger(Long.toUnsignedString(cap128[1])));
        check(capBig.toString().equals("16024522975128986079"), "enhanced two-int64 capacity");
        HandyID.Ed25519KeyPair keys = HandyID.keygen();
        String signedSeed = HandyID.seedSign(structured, keys.privateKey(), "java-key");
        check(signedSeed.split("\\.").length == 5, "signed seed fields");
        check(HandyID.seedVerifyJSON(signedSeed, keys.publicKey()).contains("valid"), "signature valid");
        check(HandyID.seedVerifyJSON(signedSeed).contains("signed_not_verified"), "signature unverified");
        check(HandyID.seedRemoveSignature(signedSeed).equals(structured), "remove signature");
        check(HandyID.seedEncode(signedSeed, 42).equals(seededCode), "signing preserves IDs");

        System.out.println("java bindings: ok (" + checkedSlots + " golden slots)");
    }

    private static void expectError(Runnable action, String expectedCode) {
        try {
            action.run();
        } catch (HandyID.HandyIDException error) {
            if (!expectedCode.equals(error.errorCode())) {
                throw new AssertionError(
                        "expected error " + expectedCode + " but got " + error.errorCode(), error);
            }
            return;
        }
        throw new AssertionError("expected HandyIDException " + expectedCode);
    }

    private static String extractString(String line, String key) {
        int keyIndex = line.indexOf(key);
        if (keyIndex < 0) {
            return null;
        }
        int firstQuote = line.indexOf('"', keyIndex + key.length());
        if (firstQuote < 0) {
            return null;
        }
        int secondQuote = line.indexOf('"', firstQuote + 1);
        if (secondQuote < 0) {
            return null;
        }
        return line.substring(firstQuote + 1, secondQuote);
    }

    private static void check(boolean condition, String message) {
        if (!condition) {
            throw new AssertionError(message);
        }
    }
}
