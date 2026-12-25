package handyid;

import java.lang.foreign.Arena;
import java.lang.foreign.FunctionDescriptor;
import java.lang.foreign.Linker;
import java.lang.foreign.MemorySegment;
import java.lang.foreign.SymbolLookup;
import java.lang.foreign.ValueLayout;
import java.lang.invoke.MethodHandle;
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

    private static final int STATUS_OK = 0;
    private static final int CODE_BUFFER_SIZE = 64; // MaxLength(32) + NUL with room to spare.
    private static final int ALPHABET_BUFFER_SIZE = 128; // Up to 94 printable ASCII + NUL.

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
}
