package handyid;

import java.lang.foreign.Arena;
import java.lang.foreign.FunctionDescriptor;
import java.lang.foreign.Linker;
import java.lang.foreign.MemorySegment;
import java.lang.foreign.SymbolLookup;
import java.lang.foreign.ValueLayout;
import java.lang.invoke.MethodHandle;
import java.math.BigInteger;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Java bindings for handyid over the precompiled C shared library using the
 * standard {@code java.lang.foreign} (Foreign Function &amp; Memory) API.
 *
 * <p>Requires JDK 22+ (JDK 25+ recommended; run with
 * {@code --enable-native-access=ALL-UNNAMED} to avoid native-access warnings).
 * No third-party dependencies such as JNA are needed.
 *
 * <p>Every operation accepts an optional custom alphabet and optional code
 * length bounds. A null or empty alphabet selects the default alphabet; zero
 * length bounds select the defaults (4 for minimum, 12 for maximum), and valid
 * bounds are 1..32.
 *
 * <p>The native library is discovered from {@code -Dhandyid.library=/path},
 * the {@code HANDYID_LIBRARY} environment variable, or
 * {@code dist/c/<os>-<arch>/libhandyid.{dylib,so}} (or {@code handyid.dll})
 * relative to the working directory or the class location's parent directories.
 *
 * <p>All methods are static, stateless, and thread-safe: each call uses its own
 * confined {@link Arena} and allocates no native memory that survives the call.
 *
 * <pre>{@code
 * String code = HandyID.encode("42", 1);              // "y4PR"
 * long slot = HandyID.decode("42", code);           // 1
 * HandyID.ValidationResult result =
 *     HandyID.validate("42", "  y4PR\n", true); // ("y4PR", 1)
 * }</pre>
 */
public final class HandyID {
    /** Frozen format version. */
    public static final int FORMAT_VERSION = 1;
    /** Minimum code length. */
    public static final int MIN_LENGTH = 4;
    /** Maximum code length. */
    public static final int MAX_LENGTH = 12;
    /** Number of addressable 1-based slots for the default alphabet (sum of 20^4..20^12); computed from the alphabet and length bounds. */
    public static final long TOTAL_SLOTS = 4_311_578_947_360_000L;
    /** Shared 22-character handwriting-friendly alphabet. */
    public static final String BASE_ALPHABET = "3457DFHJPRTaefhjnrty";
    /** Default checksum algorithm version for the optional checksum feature. */
    public static final int CHECKSUM_DEFAULT_VERSION = 1;
    /** Number of checksum characters appended when checksum is enabled. */
    public static final int CHECKSUM_WIDTH = 1;
    /** JSON settings enabling only the checksum feature. */
    public static final String CHECKSUM_SETTINGS = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
    /** JSON settings enabling only Readability Optimization with defaults. */
    public static final String READABILITY_DEFAULT_SETTINGS = "{\"readability\":{\"enabled\":true}}";
    /** JSON settings selecting the fixed Enhanced profile. */
    public static final String ENHANCED_SETTINGS = "{\"enhanced\":true}";
    /** JSON settings enabling only the optional Cryptographic mode (requires a Structured Seed). */
    public static final String CRYPTOGRAPHIC_SETTINGS = "{\"cryptographic\":true}";

    private static final int STATUS_OK = 0;
    private static final int CODE_BUFFER_SIZE = 64; // MaxLength(32) + NUL with room to spare.
    private static final int ALPHABET_BUFFER_SIZE = 128; // Up to 94 printable ASCII + NUL.
    private static final int SLOT_BUFFER_SIZE = 128; // Decimal arbitrary-precision slot.
    private static final int CORRECTION_JSON_BUFFER_SIZE = 1 << 20;

    private static final Linker LINKER = Linker.nativeLinker();
    private static final Arena LIBRARY_ARENA = Arena.ofShared();
    private static final SymbolLookup LOOKUP = loadLibrary();

    private static final MethodHandle ENCODE = downcall(
            "handyid_encode_with_options",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_LONG,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle DECODE = downcall(
            "handyid_decode_with_options",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS));
    private static final MethodHandle VALIDATE = downcall(
            "handyid_validate_with_options",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle NORMALIZE = downcall(
            "handyid_normalize",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle ALPHABET = downcall(
            "handyid_shuffled_alphabet_with_options",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle TOTAL_SLOTS_OPTIONS = downcall(
            "handyid_total_slots_for_options",
            FunctionDescriptor.of(
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT,
                    ValueLayout.ADDRESS));
    private static final MethodHandle VALIDATE_SEED = downcall(
            "handyid_validate_seed",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS));
    private static final MethodHandle VALID_CODE = downcall(
            "handyid_valid_code",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS));
    private static final MethodHandle FEAT_CAPACITY = downcall(
            "handyid_capacity_for_options",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS));
    private static final MethodHandle FEAT_ALPHABET = downcall(
            "handyid_shuffled_alphabet_with_features",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle FEAT_ENCODE = downcall(
            "handyid_encode_with_features",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG, ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle FEAT_DECODE = downcall(
            "handyid_decode_with_features",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.ADDRESS));
    private static final MethodHandle FEAT_VALIDATE_CODE = downcall(
            "handyid_validate_code_with_features",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS));
    private static final MethodHandle FEAT_VALIDATE_CHECKSUM = downcall(
            "handyid_validate_checksum",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS));
    private static final MethodHandle FEAT_SUGGEST = downcall(
            "handyid_suggest_corrections_json",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle PROFILE_ACTIVE = downcall(
            "handyid_profile_active_key_id",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle PROFILE_ENCODE = downcall(
            "handyid_profile_encode",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG, ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle PROFILE_DECODE = downcall(
            "handyid_profile_decode",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS));
    private static final MethodHandle SEED_STRUCTURE = downcall(
            "handyid_seed_structure",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_GENERATE = downcall(
            "handyid_seed_generate",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_MIGRATE = downcall(
            "handyid_seed_migrate",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_INT, ValueLayout.JAVA_INT, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_INSPECT = downcall(
            "handyid_seed_inspect_json",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_ENCODE = downcall(
            "handyid_seed_encode",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.JAVA_LONG,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_DECODE = downcall(
            "handyid_seed_decode",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS));
    private static final MethodHandle SEED_VALIDATE = downcall(
            "handyid_seed_validate",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS));

    private static final MethodHandle CAPACITY_128 = downcall(
            "handyid_capacity_for_options_128",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.JAVA_INT,
                    ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS));
    private static final MethodHandle SEED_KEYGEN = downcall(
            "handyid_seed_keygen",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.JAVA_LONG,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_SIGN = downcall(
            "handyid_seed_sign",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_VERIFY_JSON = downcall(
            "handyid_seed_verify_json",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.ADDRESS, ValueLayout.JAVA_LONG));
    private static final MethodHandle SEED_REMOVE_SIGNATURE = downcall(
            "handyid_seed_remove_signature",
            FunctionDescriptor.of(ValueLayout.JAVA_INT, ValueLayout.ADDRESS, ValueLayout.ADDRESS,
                    ValueLayout.JAVA_LONG));

    private HandyID() {}

    /** Validation result: normalized code and reversed 1-based slot. */
    public record ValidationResult(String code, long slot) {}

    /** Error thrown by handyid calls; {@link #errorCode()} is machine-readable. */
    public static final class HandyIDException extends RuntimeException {
        private final String errorCode;

        public HandyIDException(String errorCode, String message) {
            super(message);
            this.errorCode = errorCode;
        }

        public HandyIDException(String errorCode, String message, Throwable cause) {
            super(message, cause);
            this.errorCode = errorCode;
        }

        /**
         * One of invalid_seed, exhausted, invalid_code, buffer_too_small,
         * invalid_alphabet, invalid_length, library_not_found, internal.
         */
        public String errorCode() {
            return errorCode;
        }
    }

    private static Path loadLibraryPath() {
        return resolveLibraryPath();
    }

    private static SymbolLookup loadLibrary() {
        Path path = loadLibraryPath();
        try {
            return SymbolLookup.libraryLookup(path, LIBRARY_ARENA);
        } catch (Throwable error) {
            throw new HandyIDException(
                    "library_not_found",
                    "failed to load handyid library from " + path + ": " + error.getMessage(),
                    error);
        }
    }

    private static Path resolveLibraryPath() {
        String property = System.getProperty("handyid.library");
        if (property != null && !property.isBlank()) {
            return requireExisting(Path.of(property), "system property handyid.library");
        }
        String env = System.getenv("HANDYID_LIBRARY");
        if (env != null && !env.isBlank()) {
            return requireExisting(Path.of(env), "HANDYID_LIBRARY");
        }
        String os = System.getProperty("os.name", "").toLowerCase(Locale.ROOT);
        String arch = normalizeArch(System.getProperty("os.arch", ""));
        String platformDir;
        String fileName;
        if (os.contains("mac") || os.contains("darwin")) {
            platformDir = "darwin-" + arch;
            fileName = "libhandyid.dylib";
        } else if (os.contains("win")) {
            platformDir = "windows-" + arch;
            fileName = "handyid.dll";
        } else if (os.contains("linux")) {
            platformDir = "linux-" + arch;
            fileName = "libhandyid.so";
        } else {
            throw new HandyIDException("library_not_found", "unsupported OS for handyid native library: " + os);
        }

        List<Path> roots = new ArrayList<>();
        roots.add(Path.of("").toAbsolutePath());
        String rootProperty = System.getProperty("handyid.root");
        if (rootProperty != null && !rootProperty.isBlank()) {
            roots.add(Path.of(rootProperty).toAbsolutePath());
        }
        try {
            Path location = Path.of(
                    HandyID.class.getProtectionDomain().getCodeSource().getLocation().toURI());
            Path current = location;
            for (int depth = 0; depth < 8 && current != null; depth++) {
                roots.add(current);
                current = current.getParent();
            }
        } catch (Exception ignored) {
            // Best-effort class-location discovery; property/env/cwd still work.
        }

        for (Path root : roots) {
            Path candidate = root.resolve("dist").resolve("c").resolve(platformDir).resolve(fileName);
            if (Files.isRegularFile(candidate)) {
                return candidate;
            }
        }
        throw new HandyIDException(
                "library_not_found",
                "could not find dist/c/" + platformDir + "/" + fileName
                        + "; set HANDYID_LIBRARY or -Dhandyid.library=/path or run ./scripts/build-dist.sh");
    }

    private static Path requireExisting(Path path, String source) {
        if (!Files.isRegularFile(path)) {
            throw new HandyIDException(
                    "library_not_found", source + " does not point to a file: " + path);
        }
        return path;
    }

    private static String normalizeArch(String arch) {
        return switch (arch.toLowerCase(Locale.ROOT)) {
            case "aarch64", "arm64" -> "arm64";
            case "x86_64", "amd64" -> "amd64";
            default -> arch.toLowerCase(Locale.ROOT);
        };
    }

    private static MethodHandle downcall(String symbolName, FunctionDescriptor descriptor) {
        MemorySegment symbol = LOOKUP.find(symbolName)
                .orElseThrow(() -> new HandyIDException(
                        "library_not_found", "missing native symbol: " + symbolName));
        return LINKER.downcallHandle(symbol, descriptor);
    }

    private static MemorySegment cString(Arena arena, String value, String name) {
        if (value == null) {
            throw new NullPointerException(name + " must not be null");
        }
        if (value.indexOf('\0') >= 0) {
            throw new IllegalArgumentException(name + " must not contain NUL characters");
        }
        byte[] bytes = value.getBytes(StandardCharsets.UTF_8);
        MemorySegment segment = arena.allocate(bytes.length + 1L);
        if (bytes.length > 0) {
            segment.asSlice(0, bytes.length).copyFrom(MemorySegment.ofArray(bytes));
        }
        segment.set(ValueLayout.JAVA_BYTE, bytes.length, (byte) 0);
        return segment;
    }

    private static MemorySegment optionalCString(Arena arena, String value, String name) {
        if (value == null || value.isEmpty()) {
            return MemorySegment.NULL;
        }
        return cString(arena, value, name);
    }

    private static String readCString(MemorySegment segment, long capacity) {
        byte[] bytes = new byte[(int) capacity];
        int length = 0;
        while (length < bytes.length) {
            byte value = segment.get(ValueLayout.JAVA_BYTE, (long) length);
            if (value == 0) {
                break;
            }
            bytes[length++] = value;
        }
        return new String(bytes, 0, length, StandardCharsets.UTF_8);
    }

    private static void checkStatus(int status) {
        checkStatus(status, null, 0, 0);
    }

    private static int effectiveMinLength(int minLength) {
        return minLength <= 0 ? MIN_LENGTH : minLength;
    }

    private static int effectiveMaxLength(int maxLength) {
        return maxLength <= 0 ? MAX_LENGTH : maxLength;
    }

    private static void checkStatus(
            int status, String allowedAlphabet, int minLength, int maxLength) {
        if (status == STATUS_OK) {
            return;
        }
        switch (status) {
            case -1 -> throw new HandyIDException("invalid_seed", "handyid: seed is required");
            case -2 -> throw new HandyIDException(
                    "exhausted", "handyid: identifier slot space exhausted");
            case -3 -> {
                String alphabet = (allowedAlphabet == null || allowedAlphabet.isEmpty())
                        ? BASE_ALPHABET
                        : allowedAlphabet;
                throw new HandyIDException(
                        "invalid_code",
                        "invalid identifier code: allowed characters: " + alphabet
                                + " (length " + effectiveMinLength(minLength) + ".."
                                + effectiveMaxLength(maxLength) + ", case-sensitive)");
            }
            case -4 -> throw new HandyIDException(
                    "buffer_too_small", "handyid: output buffer too small");
            case -6 -> throw new HandyIDException(
                    "invalid_alphabet", "handyid: invalid alphabet");
            case -7 -> throw new HandyIDException(
                    "invalid_length", "handyid: invalid length bounds");
            case -8 -> throw new HandyIDException("checksum_mismatch", "handyid: checksum mismatch");
            case -9 -> throw new HandyIDException("invalid_character", "handyid: invalid character");
            case -11 -> throw new HandyIDException(
                    "unsupported_checksum_base", "handyid: unsupported checksum alphabet size");
            case -12 -> throw new HandyIDException(
                    "unsupported_checksum_version", "handyid: unsupported checksum version");
            case -13 -> throw new HandyIDException(
                    "unknown_format_version", "handyid: unknown format version");
            case -14 -> throw new HandyIDException("profile_required", "handyid: key ID is required");
            case -15 -> throw new HandyIDException("unknown_key_id", "handyid: unknown key ID");
            case -16 -> throw new HandyIDException("invalid_profile", "handyid: invalid profile");
            case -17 -> throw new HandyIDException("readability_violation", "handyid: readability constraint violated");
            case -18 -> throw new HandyIDException("invalid_readability", "handyid: invalid readability options");
            case -19 -> throw new HandyIDException("readability_capacity", "handyid: readability rules leave zero capacity");
            case -20 -> throw new HandyIDException("checksum_not_enabled", "handyid: checksum feature is not enabled");
            case -21 -> throw new HandyIDException("invalid_structured_seed", "handyid: invalid structured seed");
            case -22 -> throw new HandyIDException("unsupported_seed_version", "handyid: unsupported structured seed version");
            case -23 -> throw new HandyIDException("unsupported_encoding_algorithm", "handyid: unsupported encoding algorithm");
            case -24 -> throw new HandyIDException("structured_seed_hash_mismatch", "handyid: structured seed integrity check failed");
            case -25 -> throw new HandyIDException("unsupported_seed_config_field", "handyid: unsupported structured seed configuration field");
            case -26 -> throw new HandyIDException("structured_seed_options_conflict", "handyid: explicit options conflict with structured seed configuration");
            case -36 -> throw new HandyIDException("capacity_overflow", "handyid: capacity exceeds two int64 (128-bit) limit");
            case -37 -> throw new HandyIDException("cryptographic_seed_required", "handyid: cryptographic mode requires a high-entropy structured seed");
            case -38 -> throw new HandyIDException("cryptographic_domain", "handyid: cryptographic mode domain is too small");
            case -39 -> throw new HandyIDException("unsupported_cryptographic_suite", "handyid: unsupported cryptographic suite");
            default -> throw new HandyIDException(
                    "internal", "handyid: internal error (status " + status + ")");
        }
    }

    private static int encodeRaw(
            MemorySegment seed,
            MemorySegment alphabet,
            int minLength,
            int maxLength,
            long slot,
            MemorySegment out,
            long outLen) {
        try {
            return (int) ENCODE.invokeExact(
                    seed, alphabet, minLength, maxLength, slot, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_encode_with_options failed", error);
        }
    }

    private static int decodeRaw(
            MemorySegment seed,
            MemorySegment alphabet,
            int minLength,
            int maxLength,
            MemorySegment code,
            MemorySegment slotOut) {
        try {
            return (int) DECODE.invokeExact(
                    seed, alphabet, minLength, maxLength, code, slotOut);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_decode_with_options failed", error);
        }
    }

    private static int validateRaw(
            MemorySegment seed,
            MemorySegment alphabet,
            int minLength,
            int maxLength,
            MemorySegment input,
            int trim,
            MemorySegment slotOut,
            MemorySegment normalizedOut,
            long normalizedLen) {
        try {
            return (int) VALIDATE.invokeExact(
                    seed,
                    alphabet,
                    minLength,
                    maxLength,
                    input,
                    trim,
                    slotOut,
                    normalizedOut,
                    normalizedLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_validate_with_options failed", error);
        }
    }

    private static int normalizeRaw(MemorySegment input, MemorySegment out, long outLen) {
        try {
            return (int) NORMALIZE.invokeExact(input, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_normalize failed", error);
        }
    }

    private static int alphabetRaw(
            MemorySegment seed,
            MemorySegment alphabet,
            int minLength,
            int maxLength,
            MemorySegment out,
            long outLen) {
        try {
            return (int) ALPHABET.invokeExact(
                    seed, alphabet, minLength, maxLength, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException(
                    "internal", "handyid_shuffled_alphabet_with_options failed", error);
        }
    }

    private static int totalSlotsRaw(
            MemorySegment alphabet, int minLength, int maxLength, MemorySegment totalOut) {
        try {
            return (int) TOTAL_SLOTS_OPTIONS.invokeExact(alphabet, minLength, maxLength, totalOut);
        } catch (Throwable error) {
            throw new HandyIDException(
                    "internal", "handyid_total_slots_for_options failed", error);
        }
    }

    private static int validateSeedRaw(MemorySegment seed) {
        try {
            return (int) VALIDATE_SEED.invokeExact(seed);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_validate_seed failed", error);
        }
    }

    private static int validCodeRaw(MemorySegment code) {
        try {
            return (int) VALID_CODE.invokeExact(code);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_valid_code failed", error);
        }
    }

    /** Encode a 1-based slot under seed using the default alphabet and length bounds. */
    public static String encode(String seed, long slot) {
        return encode(seed, slot, null, 0, 0);
    }

    /**
     * Encode a 1-based slot under seed using an optional custom alphabet
     * (null or empty selects the default alphabet) and default length bounds.
     */
    public static String encode(String seed, long slot, String alphabet) {
        return encode(seed, slot, alphabet, 0, 0);
    }

    /**
     * Encode a 1-based slot under seed using an optional custom alphabet and
     * configurable code length bounds. A zero bound selects the default
     * (4 for minimum, 12 for maximum); valid bounds are 1..32.
     */
    public static String encode(
            String seed, long slot, String alphabet, int minLength, int maxLength) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CODE_BUFFER_SIZE);
            int status = encodeRaw(
                    cString(arena, seed, "seed"),
                    optionalCString(arena, alphabet, "alphabet"),
                    minLength,
                    maxLength,
                    slot,
                    out,
                    CODE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, CODE_BUFFER_SIZE);
        }
    }

    /** Reverse a code back to its 1-based slot using the default alphabet and length bounds. */
    public static long decode(String seed, String code) {
        return decode(seed, code, null, 0, 0);
    }

    /** Reverse a code back to its slot using an optional custom alphabet. */
    public static long decode(String seed, String code, String alphabet) {
        return decode(seed, code, alphabet, 0, 0);
    }

    /**
     * Reverse a code back to its slot using an optional custom alphabet and
     * configurable code length bounds.
     */
    public static long decode(
            String seed, String code, String alphabet, int minLength, int maxLength) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment slotOut = arena.allocate(ValueLayout.JAVA_LONG);
            int status = decodeRaw(
                    cString(arena, seed, "seed"),
                    optionalCString(arena, alphabet, "alphabet"),
                    minLength,
                    maxLength,
                    cString(arena, code, "code"),
                    slotOut);
            checkStatus(status, alphabet, minLength, maxLength);
            return slotOut.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    /**
     * Validate input under seed and reverse it to a slot. When trim is true,
     * surrounding whitespace is removed first (case is preserved).
     */
    public static ValidationResult validate(String seed, String input, boolean trim) {
        return validate(seed, input, trim, null, 0, 0);
    }

    /** Validate input under seed with an optional custom alphabet. */
    public static ValidationResult validate(
            String seed, String input, boolean trim, String alphabet) {
        return validate(seed, input, trim, alphabet, 0, 0);
    }

    /**
     * Validate input under seed with an optional custom alphabet and
     * configurable code length bounds.
     */
    public static ValidationResult validate(
            String seed,
            String input,
            boolean trim,
            String alphabet,
            int minLength,
            int maxLength) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment slotOut = arena.allocate(ValueLayout.JAVA_LONG);
            MemorySegment normalized = arena.allocate(CODE_BUFFER_SIZE);
            int status = validateRaw(
                    cString(arena, seed, "seed"),
                    optionalCString(arena, alphabet, "alphabet"),
                    minLength,
                    maxLength,
                    cString(arena, input, "input"),
                    trim ? 1 : 0,
                    slotOut,
                    normalized,
                    CODE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return new ValidationResult(
                    readCString(normalized, CODE_BUFFER_SIZE),
                    slotOut.get(ValueLayout.JAVA_LONG, 0));
        }
    }

    /** Exact validation (no trimming) with the default alphabet. */
    public static ValidationResult validate(String seed, String input) {
        return validate(seed, input, false, null, 0, 0);
    }

    /** Return true when input is a valid code for seed; false for invalid_code. */
    public static boolean valid(String seed, String input, boolean trim) {
        return valid(seed, input, trim, null, 0, 0);
    }

    /** Return true when input is a valid code for seed and optional alphabet. */
    public static boolean valid(String seed, String input, boolean trim, String alphabet) {
        return valid(seed, input, trim, alphabet, 0, 0);
    }

    /**
     * Return true when input is a valid code for seed with optional custom
     * alphabet and configurable code length bounds.
     */
    public static boolean valid(
            String seed,
            String input,
            boolean trim,
            String alphabet,
            int minLength,
            int maxLength) {
        try {
            validate(seed, input, trim, alphabet, minLength, maxLength);
            return true;
        } catch (HandyIDException error) {
            if ("invalid_code".equals(error.errorCode())) {
                return false;
            }
            throw error;
        }
    }

    /** Exact boolean validation with the default alphabet. */
    public static boolean valid(String seed, String input) {
        return valid(seed, input, false, null, 0, 0);
    }

    /** Return the seed-shuffled alphabet for the default alphabet. */
    public static String alphabet(String seed) {
        return alphabet(seed, null, 0, 0);
    }

    /** Return the seed-shuffled alphabet for an optional custom alphabet. */
    public static String alphabet(String seed, String customAlphabet) {
        return alphabet(seed, customAlphabet, 0, 0);
    }

    /** Return the seed-shuffled alphabet for an optional custom alphabet and length bounds. */
    public static String alphabet(
            String seed, String customAlphabet, int minLength, int maxLength) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(ALPHABET_BUFFER_SIZE);
            int status = alphabetRaw(
                    cString(arena, seed, "seed"),
                    optionalCString(arena, customAlphabet, "alphabet"),
                    minLength,
                    maxLength,
                    out,
                    ALPHABET_BUFFER_SIZE);
            checkStatus(status, customAlphabet, minLength, maxLength);
            return readCString(out, ALPHABET_BUFFER_SIZE);
        }
    }

    /** Number of addressable 1-based slots for the default alphabet and length bounds. */
    public static long totalSlots() {
        return totalSlots(null, 0, 0);
    }

    /** Number of addressable 1-based slots for an optional custom alphabet. */
    public static long totalSlots(String alphabet) {
        return totalSlots(alphabet, 0, 0);
    }

    /**
     * Number of addressable 1-based slots for an optional custom alphabet and
     * configurable code length bounds.
     */
    public static long totalSlots(String alphabet, int minLength, int maxLength) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment totalOut = arena.allocate(ValueLayout.JAVA_LONG);
            int status = totalSlotsRaw(
                    optionalCString(arena, alphabet, "alphabet"),
                    minLength,
                    maxLength,
                    totalOut);
            checkStatus(status, alphabet, minLength, maxLength);
            return totalOut.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    /** Trim surrounding whitespace only; case preserved; does not validate. */
    public static String normalize(String input) {
        if (input == null) {
            throw new NullPointerException("input must not be null");
        }
        if (input.indexOf('\0') >= 0) {
            throw new IllegalArgumentException("input must not contain NUL characters");
        }
        long capacity = (long) input.getBytes(StandardCharsets.UTF_8).length + 1L;
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(capacity);
            int status = normalizeRaw(cString(arena, input, "input"), out, capacity);
            checkStatus(status);
            return readCString(out, capacity);
        }
    }

    /** Return true when seed contains at least one non-whitespace character. */
    public static boolean validateSeed(String seed) {
        try (Arena arena = Arena.ofConfined()) {
            return validateSeedRaw(cString(arena, seed, "seed")) == 1;
        }
    }

    /** Format-level code check (length and shared alphabet). */
    public static boolean validCode(String code) {
        try (Arena arena = Arena.ofConfined()) {
            return validCodeRaw(cString(arena, code, "code")) == 1;
        }
    }


    // --- Optional features and Structured Seeds (single format v1) ---

    private static String emptyIfNull(String value) {
        return value == null ? "" : value;
    }

    private static int capacityRaw(MemorySegment alphabet, int minLength, int maxLength,
            MemorySegment settings, MemorySegment out) {
        try {
            return (int) FEAT_CAPACITY.invokeExact(alphabet, minLength, maxLength, settings, out);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_capacity_for_options failed", error);
        }
    }

    private static int alphabetFeatureRaw(MemorySegment seed, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings, MemorySegment out, long outLen) {
        try {
            return (int) FEAT_ALPHABET.invokeExact(
                    seed, alphabet, minLength, maxLength, settings, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_shuffled_alphabet_with_features failed", error);
        }
    }

    private static int encodeFeatureRaw(MemorySegment seed, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings, long slot,
            MemorySegment out, long outLen) {
        try {
            return (int) FEAT_ENCODE.invokeExact(
                    seed, alphabet, minLength, maxLength, settings, slot, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_encode_with_features failed", error);
        }
    }

    private static int decodeFeatureRaw(MemorySegment seed, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings, MemorySegment code,
            MemorySegment slotOut) {
        try {
            return (int) FEAT_DECODE.invokeExact(
                    seed, alphabet, minLength, maxLength, settings, code, slotOut);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_decode_with_features failed", error);
        }
    }

    private static int validateCodeRaw(MemorySegment code, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings) {
        try {
            return (int) FEAT_VALIDATE_CODE.invokeExact(code, alphabet, minLength, maxLength, settings);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_validate_code_with_features failed", error);
        }
    }

    private static int validateChecksumRaw(MemorySegment code, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings) {
        try {
            return (int) FEAT_VALIDATE_CHECKSUM.invokeExact(code, alphabet, minLength, maxLength, settings);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_validate_checksum failed", error);
        }
    }

    private static int suggestRaw(MemorySegment input, MemorySegment alphabet, int minLength,
            int maxLength, MemorySegment settings, int expectedLength, int includeNonAdjacent,
            MemorySegment out, long outLen) {
        try {
            return (int) FEAT_SUGGEST.invokeExact(input, alphabet, minLength, maxLength, settings,
                    expectedLength, includeNonAdjacent, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_suggest_corrections_json failed", error);
        }
    }

    private static int profileActiveRaw(MemorySegment path, MemorySegment out, long outLen) {
        try {
            return (int) PROFILE_ACTIVE.invokeExact(path, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_profile_active_key_id failed", error);
        }
    }

    private static int profileEncodeRaw(MemorySegment path, MemorySegment keyID, long slot,
            MemorySegment out, long outLen) {
        try {
            return (int) PROFILE_ENCODE.invokeExact(path, keyID, slot, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_profile_encode failed", error);
        }
    }

    private static int profileDecodeRaw(MemorySegment path, MemorySegment keyID, int formatVersion,
            MemorySegment code, MemorySegment slotOut) {
        try {
            return (int) PROFILE_DECODE.invokeExact(path, keyID, formatVersion, code, slotOut);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_profile_decode failed", error);
        }
    }

    private static int seedStructureRaw(MemorySegment random, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings, MemorySegment out, long outLen) {
        try {
            return (int) SEED_STRUCTURE.invokeExact(random, alphabet, minLength, maxLength,
                    settings, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_structure failed", error);
        }
    }

    private static int seedGenerateRaw(MemorySegment alphabet, int minLength, int maxLength,
            MemorySegment settings, MemorySegment out, long outLen) {
        try {
            return (int) SEED_GENERATE.invokeExact(alphabet, minLength, maxLength, settings, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_generate failed", error);
        }
    }

    private static int seedMigrateRaw(MemorySegment legacy, MemorySegment alphabet,
            int minLength, int maxLength, MemorySegment settings, MemorySegment out, long outLen) {
        try {
            return (int) SEED_MIGRATE.invokeExact(legacy, alphabet, minLength, maxLength,
                    settings, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_migrate failed", error);
        }
    }

    private static int seedInspectRaw(MemorySegment value, MemorySegment out, long outLen) {
        try {
            return (int) SEED_INSPECT.invokeExact(value, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_inspect_json failed", error);
        }
    }

    private static int seedEncodeRaw(MemorySegment seed, long slot, MemorySegment out, long outLen) {
        try {
            return (int) SEED_ENCODE.invokeExact(seed, slot, out, outLen);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_encode failed", error);
        }
    }

    private static int seedDecodeRaw(MemorySegment seed, MemorySegment code, MemorySegment slotOut) {
        try {
            return (int) SEED_DECODE.invokeExact(seed, code, slotOut);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_decode failed", error);
        }
    }

    private static int seedValidateRaw(MemorySegment seed, MemorySegment code) {
        try {
            return (int) SEED_VALIDATE.invokeExact(seed, code);
        } catch (Throwable error) {
            throw new HandyIDException("internal", "handyid_seed_validate failed", error);
        }
    }

    /** Capacity for a configuration with optional features; settingsJson may be "". */
    public static long capacityForOptions(
            String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(ValueLayout.JAVA_LONG);
            int status = capacityRaw(
                    optionalCString(arena, alphabet, "alphabet"), minLength, maxLength,
                    cString(arena, emptyIfNull(settingsJson), "settingsJson"), out);
            checkStatus(status, alphabet, minLength, maxLength);
            return out.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    /** Seed-shuffled alphabet for a configuration with optional features. */
    public static String alphabetWithFeatures(
            String seed, String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment settings = cString(arena, emptyIfNull(settingsJson), "settingsJson");
            MemorySegment out = arena.allocate(ALPHABET_BUFFER_SIZE);
            int status = alphabetFeatureRaw(
                    cString(arena, seed, "seed"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, settings, out, ALPHABET_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, ALPHABET_BUFFER_SIZE);
        }
    }

    /** Encode with optional features (checksum/readability) selected by JSON settings. */
    public static String encodeWithFeatures(
            String seed, long slot, String alphabet, int minLength, int maxLength,
            String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment settings = cString(arena, emptyIfNull(settingsJson), "settingsJson");
            MemorySegment out = arena.allocate(CODE_BUFFER_SIZE);
            int status = encodeFeatureRaw(
                    cString(arena, seed, "seed"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, settings, slot, out, CODE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, CODE_BUFFER_SIZE);
        }
    }

    /** Encode with default optional feature settings (all disabled). */
    public static String encodeWithFeatures(String seed, long slot) {
        return encodeWithFeatures(seed, slot, null, 0, 0, "");
    }

    /** Decode with optional features selected by JSON settings. */
    public static long decodeWithFeatures(
            String seed, String code, String alphabet, int minLength, int maxLength,
            String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment settings = cString(arena, emptyIfNull(settingsJson), "settingsJson");
            MemorySegment slotOut = arena.allocate(ValueLayout.JAVA_LONG);
            int status = decodeFeatureRaw(
                    cString(arena, seed, "seed"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, settings, cString(arena, code, "code"), slotOut);
            checkStatus(status, alphabet, minLength, maxLength);
            return slotOut.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    /** Validate code format plus enabled checksum/readability rules (no seed). */
    public static void validateCodeWithFeatures(
            String code, String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            int status = validateCodeRaw(
                    cString(arena, code, "code"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, cString(arena, emptyIfNull(settingsJson), "settingsJson"));
            checkStatus(status, alphabet, minLength, maxLength);
        }
    }

    /** Boolean form of validateCodeWithFeatures. */
    public static boolean validCodeWithFeatures(
            String code, String alphabet, int minLength, int maxLength, String settingsJson) {
        try {
            validateCodeWithFeatures(code, alphabet, minLength, maxLength, settingsJson);
            return true;
        } catch (HandyIDException error) {
            String kind = error.errorCode();
            if ("checksum_mismatch".equals(kind) || "invalid_character".equals(kind)
                    || "invalid_length".equals(kind) || "readability_violation".equals(kind)) {
                return false;
            }
            throw error;
        }
    }

    /** Validate only the checksum-enabled layout without a seed. */
    public static boolean validateChecksum(
            String code, String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            int status = validateChecksumRaw(
                    cString(arena, code, "code"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, cString(arena, emptyIfNull(settingsJson), "settingsJson"));
            if (status == STATUS_OK) {
                return true;
            }
            if (status == -8) {
                return false;
            }
            checkStatus(status, alphabet, minLength, maxLength);
            return false;
        }
    }

    /** JSON-encoded correction result; never modifies input automatically. */
    public static String suggestCorrectionsJSON(
            String input, String alphabet, int minLength, int maxLength, String settingsJson,
            int expectedLength, boolean includeNonAdjacent) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CORRECTION_JSON_BUFFER_SIZE);
            int status = suggestRaw(
                    cString(arena, input, "input"), optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, cString(arena, emptyIfNull(settingsJson), "settingsJson"),
                    expectedLength, includeNonAdjacent ? 1 : 0, out, CORRECTION_JSON_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, CORRECTION_JSON_BUFFER_SIZE);
        }
    }

    /** Active key_id from a local JSON profile file. */
    public static String profileActiveKeyID(String path) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CODE_BUFFER_SIZE);
            int status = profileActiveRaw(cString(arena, path, "path"), out, CODE_BUFFER_SIZE);
            checkStatus(status);
            return readCString(out, CODE_BUFFER_SIZE);
        }
    }

    /** Encode a slot with the explicit key_id profile from a local file. */
    public static String profileEncode(String path, String keyID, long slot) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CODE_BUFFER_SIZE);
            int status = profileEncodeRaw(
                    cString(arena, path, "path"), cString(arena, keyID, "keyID"),
                    slot, out, CODE_BUFFER_SIZE);
            checkStatus(status);
            return readCString(out, CODE_BUFFER_SIZE);
        }
    }

    /** Decode a code with explicit key_id and format version from a local file. */
    public static long profileDecode(String path, String keyID, int formatVersion, String code) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment slotOut = arena.allocate(ValueLayout.JAVA_LONG);
            int status = profileDecodeRaw(
                    cString(arena, path, "path"), cString(arena, keyID, "keyID"), formatVersion,
                    cString(arena, code, "code"), slotOut);
            checkStatus(status);
            return slotOut.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    private static final int FEATURE_BUFFER_SIZE = 1024;
    private static final int CONFIG_JSON_BUFFER_SIZE = 4096;

    /** Build a Structured Seed from user-supplied random material. */
    public static String structureSeed(
            String randomMaterial, String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status = seedStructureRaw(
                    cString(arena, randomMaterial, "randomMaterial"),
                    optionalCString(arena, alphabet, "alphabet"), minLength, maxLength,
                    cString(arena, emptyIfNull(settingsJson), "settingsJson"),
                    out, FEATURE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }

    /** Generate a Structured Seed with CSPRNG random material. */
    public static String generateSeed(
            String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status = seedGenerateRaw(optionalCString(arena, alphabet, "alphabet"),
                    minLength, maxLength, cString(arena, emptyIfNull(settingsJson), "settingsJson"),
                    out, FEATURE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }

    /** Migrate a legacy seed string to a Structured Seed. */
    public static String migrateLegacySeed(
            String legacySeed, String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status = seedMigrateRaw(
                    cString(arena, legacySeed, "legacySeed"),
                    optionalCString(arena, alphabet, "alphabet"), minLength, maxLength,
                    cString(arena, emptyIfNull(settingsJson), "settingsJson"),
                    out, FEATURE_BUFFER_SIZE);
            checkStatus(status, alphabet, minLength, maxLength);
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }

    /** Inspect a legacy or Structured Seed; never returns random material. */
    public static String inspectSeedJSON(String value) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CONFIG_JSON_BUFFER_SIZE);
            int status = seedInspectRaw(cString(arena, value, "value"), out, CONFIG_JSON_BUFFER_SIZE);
            checkStatus(status);
            return readCString(out, CONFIG_JSON_BUFFER_SIZE);
        }
    }

    /** Encode using the configuration and random material in a Structured Seed. */
    public static String seedEncode(String structuredSeed, long slot) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(CODE_BUFFER_SIZE);
            int status = seedEncodeRaw(cString(arena, structuredSeed, "structuredSeed"),
                    slot, out, CODE_BUFFER_SIZE);
            checkStatus(status);
            return readCString(out, CODE_BUFFER_SIZE);
        }
    }

    /** Decode using the configuration and random material in a Structured Seed. */
    public static long seedDecode(String structuredSeed, String code) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment slotOut = arena.allocate(ValueLayout.JAVA_LONG);
            int status = seedDecodeRaw(cString(arena, structuredSeed, "structuredSeed"),
                    cString(arena, code, "code"), slotOut);
            checkStatus(status);
            return slotOut.get(ValueLayout.JAVA_LONG, 0);
        }
    }

    /** Validate a code against a Structured Seed's stored configuration. */
    public static boolean seedValidate(String structuredSeed, String code) {
        try (Arena arena = Arena.ofConfined()) {
            int status = seedValidateRaw(cString(arena, structuredSeed, "structuredSeed"),
                    cString(arena, code, "code"));
            if (status == STATUS_OK) {
                return true;
            }
            if (status == -7 || status == -8 || status == -9 || status == -17) {
                return false;
            }
            checkStatus(status);
            return false;
        }
    }

    /** Ed25519 key pair as canonical base64url strings. */
    public record Ed25519KeyPair(String publicKey, String privateKey) {}

    /** Capacity as two int64 halves: value = high * 2^64 + unsigned(low). */
    public static long[] capacityForOptions128(
            String alphabet, int minLength, int maxLength, String settingsJson) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment high = arena.allocate(ValueLayout.JAVA_LONG);
            MemorySegment low = arena.allocate(ValueLayout.JAVA_LONG);
            int status;
            try {
                status = (int) CAPACITY_128.invokeExact(
                        optionalCString(arena, alphabet, "alphabet"), minLength, maxLength,
                        cString(arena, emptyIfNull(settingsJson), "settingsJson"), high, low);
            } catch (Throwable error) {
                throw new HandyIDException("internal", "handyid_capacity_for_options_128 failed", error);
            }
            checkStatus(status, alphabet, minLength, maxLength);
            return new long[] { high.get(ValueLayout.JAVA_LONG, 0), low.get(ValueLayout.JAVA_LONG, 0) };
        }
    }

    /** Generate an Ed25519 key pair using the OS CSPRNG. Keep the private key secret. */
    public static Ed25519KeyPair keygen() {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment publicKey = arena.allocate(256);
            MemorySegment privateKey = arena.allocate(256);
            int status;
            try {
                status = (int) SEED_KEYGEN.invokeExact(publicKey, 256L, privateKey, 256L);
            } catch (Throwable error) {
                throw new HandyIDException("internal", "handyid_seed_keygen failed", error);
            }
            checkStatus(status);
            return new Ed25519KeyPair(readCString(publicKey, 256), readCString(privateKey, 256));
        }
    }

    /** Sign a Structured Seed with an Ed25519 private key (base64url). */
    public static String seedSign(String structuredSeed, String privateKey, String keyId) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status;
            try {
                status = (int) SEED_SIGN.invokeExact(
                        cString(arena, structuredSeed, "structuredSeed"),
                        cString(arena, privateKey, "privateKey"),
                        cString(arena, emptyIfNull(keyId), "keyId"),
                        out, (long) FEATURE_BUFFER_SIZE);
            } catch (Throwable error) {
                throw new HandyIDException("internal", "handyid_seed_sign failed", error);
            }
            checkStatus(status);
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }

    /** Verify optional signature without a public key (returns unsigned/signed_not_verified). */
    public static String seedVerifyJSON(String structuredSeed) {
        return seedVerifyJSON(structuredSeed, "");
    }

    /** Verify optional signature and return the JSON verification state object. */
    public static String seedVerifyJSON(String structuredSeed, String publicKey) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status;
            try {
                status = (int) SEED_VERIFY_JSON.invokeExact(
                        cString(arena, structuredSeed, "structuredSeed"),
                        cString(arena, emptyIfNull(publicKey), "publicKey"),
                        out, (long) FEATURE_BUFFER_SIZE);
            } catch (Throwable error) {
                throw new HandyIDException("internal", "handyid_seed_verify_json failed", error);
            }
            if (status != STATUS_OK && status != -29 && status != -30) {
                checkStatus(status);
            }
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }

    /** Explicitly remove a Structured Seed signature block. */
    public static String seedRemoveSignature(String structuredSeed) {
        try (Arena arena = Arena.ofConfined()) {
            MemorySegment out = arena.allocate(FEATURE_BUFFER_SIZE);
            int status;
            try {
                status = (int) SEED_REMOVE_SIGNATURE.invokeExact(
                        cString(arena, structuredSeed, "structuredSeed"),
                        out, (long) FEATURE_BUFFER_SIZE);
            } catch (Throwable error) {
                throw new HandyIDException("internal", "handyid_seed_remove_signature failed", error);
            }
            checkStatus(status);
            return readCString(out, FEATURE_BUFFER_SIZE);
        }
    }
}
