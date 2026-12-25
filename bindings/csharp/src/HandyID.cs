using System;
using System.Collections.Generic;
using System.IO;
using System.Reflection;
using System.Runtime.InteropServices;
using System.Text;

namespace HandyId;

/// <summary>
/// Exception thrown for handyid failures. <see cref="ErrorCode"/> is one of
/// invalid_seed, exhausted, invalid_code, buffer_too_small, invalid_alphabet,
/// invalid_length, library_not_found, internal.
/// </summary>
public sealed class HandyIdException : Exception
{
    public string ErrorCode { get; }

    public HandyIdException(string errorCode, string message) : base(message)
    {
        ErrorCode = errorCode;
    }

    public HandyIdException(string errorCode, string message, Exception? innerException)
        : base(message, innerException)
    {
        ErrorCode = errorCode;
    }
}

/// <summary>Result of <see cref="Generator.Validate"/>: normalized code and 1-based slot.</summary>
public readonly record struct ValidationResult(string Code, long Slot);

/// <summary>
/// Cross-platform .NET P/Invoke bindings for handyid (format v1) over the
/// precompiled C shared library. Requires .NET 8+ (or .NET 6+ with a language
/// version supporting records). All methods are stateless and thread-safe.
///
/// The native library is located from the HANDYID_LIBRARY environment variable,
/// or from dist/c/&lt;os&gt;-&lt;arch&gt;/ (libhandyid.dylib, libhandyid.so,
/// handyid.dll) relative to the current directory or the application base
/// directory's parent chain.
///
/// Every operation accepts an optional custom alphabet and optional code length
/// bounds. A null or empty alphabet selects the shared default alphabet
/// (<see cref="BaseAlphabet"/>). Custom alphabets must contain at least two
/// unique printable ASCII characters without spaces. Length bounds of 0 select
/// the defaults (4 for minimum, 12 for maximum); valid bounds are 1..32.
/// </summary>
public static class Generator
{
    public const int FormatVersion = 1;
    public const int MinLength = 4;
    public const int MaxLength = 12;
    public const string BaseAlphabet = "3457DFHJPRTaefhjnrty";

    /// <summary>
    /// Number of addressable 1-based slots for the default alphabet, computed
    /// from the alphabet size and the 4..12 length bounds.
    /// </summary>
    public static readonly long TotalSlots = ComputeTotalSlots(BaseAlphabet.Length);

    private const string NativeLibraryName = "handyid";
    private const int CodeBufferSize = 64; // MaxLength(32) + NUL with room to spare.
    private const int AlphabetBufferSize = 128; // Up to 94 printable ASCII + NUL.
    private static readonly byte[] DefaultAlphabetCString = { 0 };

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_encode_with_options(
        [In] byte[] seed,
        [In] byte[] alphabet,
        int minLength,
        int maxLength,
        long slot,
        [Out] byte[] output,
        nuint outputLength);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_decode_with_options(
        [In] byte[] seed,
        [In] byte[] alphabet,
        int minLength,
        int maxLength,
        [In] byte[] code,
        out long slotOut);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_with_options(
        [In] byte[] seed,
        [In] byte[] alphabet,
        int minLength,
        int maxLength,
        [In] byte[] input,
        int trim,
        out long slotOut,
        [Out] byte[] normalizedOut,
        nuint normalizedLength);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_normalize(
        [In] byte[] input, [Out] byte[] output, nuint outputLength);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_shuffled_alphabet_with_options(
        [In] byte[] seed,
        [In] byte[] alphabet,
        int minLength,
        int maxLength,
        [Out] byte[] output,
        nuint outputLength);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_total_slots_for_alphabet(
        [In] byte[] alphabet, out long totalOut);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_total_slots_for_options(
        [In] byte[] alphabet, int minLength, int maxLength, out long totalOut);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_seed([In] byte[] seed);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_valid_code([In] byte[] code);

    static Generator()
    {
        NativeLibrary.SetDllImportResolver(typeof(Generator).Assembly, ResolveLibrary);
    }

    /// <summary>Encode a 1-based slot under seed; throws HandyIdException on failure.</summary>
    public static string Encode(
        string seed, long slot, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        byte[] output = new byte[CodeBufferSize];
        int status = handyid_encode_with_options(
            CString(seed, nameof(seed)),
            AlphabetBytes(alphabet),
            minLength,
            maxLength,
            slot,
            output,
            (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    /// <summary>Reverse a code back to its 1-based slot under seed.</summary>
    public static long Decode(
        string seed, string code, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        int status = handyid_decode_with_options(
            CString(seed, nameof(seed)),
            AlphabetBytes(alphabet),
            minLength,
            maxLength,
            CString(code, nameof(code)),
            out long slot);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return slot;
    }

    /// <summary>
    /// Validate input under seed and reverse it to a slot. When trim is true,
    /// surrounding whitespace is removed first (case is preserved).
    /// </summary>
    public static ValidationResult Validate(
        string seed,
        string input,
        bool trim = false,
        string? alphabet = null,
        int minLength = 0,
        int maxLength = 0)
    {
        byte[] normalized = new byte[CodeBufferSize];
        int status = handyid_validate_with_options(
            CString(seed, nameof(seed)),
            AlphabetBytes(alphabet),
            minLength,
            maxLength,
            CString(input, nameof(input)),
            trim ? 1 : 0,
            out long slot,
            normalized,
            (nuint)normalized.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return new ValidationResult(ReadCString(normalized), slot);
    }

    /// <summary>Return true when input is a valid code for seed; false for invalid_code.</summary>
    public static bool Valid(
        string seed,
        string input,
        bool trim = false,
        string? alphabet = null,
        int minLength = 0,
        int maxLength = 0)
    {
        try
        {
            Validate(seed, input, trim, alphabet, minLength, maxLength);
            return true;
        }
        catch (HandyIdException error) when (error.ErrorCode == "invalid_code")
        {
            return false;
        }
    }

    /// <summary>Return the seed-shuffled alphabet (default or custom alphabet length).</summary>
    public static string Alphabet(
        string seed, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        byte[] output = new byte[AlphabetBufferSize];
        int status = handyid_shuffled_alphabet_with_options(
            CString(seed, nameof(seed)),
            AlphabetBytes(alphabet),
            minLength,
            maxLength,
            output,
            (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    /// <summary>
    /// Number of addressable 1-based slots for an alphabet. A null or empty
    /// alphabet selects the default alphabet. Invalid alphabets throw
    /// HandyIdException with error code invalid_alphabet.
    /// </summary>
    public static long TotalSlotsForAlphabet(string? alphabet = null)
    {
        int status = handyid_total_slots_for_alphabet(AlphabetBytes(alphabet), out long total);
        CheckStatus(status, DisplayAlphabet(alphabet));
        return total;
    }

    /// <summary>
    /// Number of addressable 1-based slots for an optional alphabet and length
    /// bounds. Zero length bounds select the defaults.
    /// </summary>
    public static long TotalSlotsForOptions(
        string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        int status = handyid_total_slots_for_options(
            AlphabetBytes(alphabet), minLength, maxLength, out long total);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return total;
    }

    /// <summary>Trim surrounding whitespace only; case preserved; does not validate.</summary>
    public static string Normalize(string input)
    {
        ArgumentNullException.ThrowIfNull(input, nameof(input));
        if (input.IndexOf('\0') >= 0)
        {
            throw new ArgumentException("input must not contain NUL characters", nameof(input));
        }
        int byteCount = Encoding.UTF8.GetByteCount(input);
        byte[] output = new byte[byteCount + 1];
        int status = handyid_normalize(CString(input, nameof(input)), output, (nuint)output.Length);
        CheckStatus(status);
        return ReadCString(output);
    }

    /// <summary>Return true when seed contains at least one non-whitespace character.</summary>
    public static bool ValidateSeed(string seed)
    {
        return handyid_validate_seed(CString(seed, nameof(seed))) == 1;
    }

    /// <summary>Format-level code check (length and shared alphabet).</summary>
    public static bool ValidCode(string code)
    {
        return handyid_valid_code(CString(code, nameof(code))) == 1;
    }

    private static byte[] CString(string value, string name)
    {
        ArgumentNullException.ThrowIfNull(value, name);
        if (value.IndexOf('\0') >= 0)
        {
            throw new ArgumentException($"{name} must not contain NUL characters", name);
        }
        byte[] bytes = Encoding.UTF8.GetBytes(value);
        byte[] buffer = new byte[bytes.Length + 1];
        Buffer.BlockCopy(bytes, 0, buffer, 0, bytes.Length);
        return buffer;
    }

    private static byte[] AlphabetBytes(string? alphabet)
    {
        if (string.IsNullOrEmpty(alphabet))
        {
            return DefaultAlphabetCString;
        }
        return CString(alphabet, nameof(alphabet));
    }

    private static string DisplayAlphabet(string? alphabet)
    {
        return string.IsNullOrEmpty(alphabet) ? BaseAlphabet : alphabet;
    }

    private static long ComputeTotalSlots(int alphabetSize)
    {
        long total = 0;
        long capacity = 1;
        for (int width = 1; width <= MaxLength; width++)
        {
            capacity *= alphabetSize;
            if (width >= MinLength)
            {
                total += capacity;
            }
        }
        return total;
    }

    private static string ReadCString(byte[] buffer)
    {
        int length = Array.IndexOf(buffer, (byte)0);
        if (length < 0)
        {
            length = buffer.Length;
        }
        return Encoding.UTF8.GetString(buffer, 0, length);
    }

    private static int EffectiveMinLength(int minLength)
    {
        return minLength <= 0 ? MinLength : minLength;
    }

    private static int EffectiveMaxLength(int maxLength)
    {
        return maxLength <= 0 ? MaxLength : maxLength;
    }

    private static void CheckStatus(
        int status, string? allowedAlphabet = null, int minLength = 0, int maxLength = 0)
    {
        switch (status)
        {
            case 0:
                return;
            case -1:
                throw new HandyIdException("invalid_seed", "handyid: seed is required");
            case -2:
                throw new HandyIdException("exhausted", "handyid: identifier slot space exhausted");
            case -3:
            {
                string alphabet = string.IsNullOrEmpty(allowedAlphabet) ? BaseAlphabet : allowedAlphabet;
                throw new HandyIdException(
                    "invalid_code",
                    $"handyid: invalid identifier code; allowed characters: {alphabet} (length {EffectiveMinLength(minLength)}..{EffectiveMaxLength(maxLength)}, case-sensitive)");
            }
            case -4:
                throw new HandyIdException("buffer_too_small", "handyid: output buffer too small");
            case -6:
                throw new HandyIdException("invalid_alphabet", "handyid: invalid alphabet");
            case -7:
                throw new HandyIdException("invalid_length", "handyid: invalid length bounds");
            default:
                throw new HandyIdException("internal", $"handyid: internal error (status {status})");
        }
    }

    private static IntPtr ResolveLibrary(string libraryName, Assembly assembly, DllImportSearchPath? searchPath)
    {
        if (libraryName != NativeLibraryName)
        {
            return IntPtr.Zero;
        }
        string? overridePath = Environment.GetEnvironmentVariable("HANDYID_LIBRARY");
        if (!string.IsNullOrWhiteSpace(overridePath))
        {
            if (!File.Exists(overridePath))
            {
                throw new DllNotFoundException($"HANDYID_LIBRARY does not point to a file: {overridePath}");
            }
            return NativeLibrary.Load(overridePath);
        }

        string platformDirectory = PlatformDirectory();
        string fileName = LibraryFileName();
        foreach (string root in RootDirectories())
        {
            string candidate = Path.Combine(root, "dist", "c", platformDirectory, fileName);
            if (File.Exists(candidate))
            {
                return NativeLibrary.Load(candidate);
            }
        }
        // Fall back to the runtime's default library probing.
        return IntPtr.Zero;
    }

    private static string PlatformDirectory()
    {
        string os;
        if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
        {
            os = "darwin";
        }
        else if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
        {
            os = "windows";
        }
        else if (RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
        {
            os = "linux";
        }
        else
        {
            throw new HandyIdException("library_not_found", "unsupported OS for handyid native library");
        }
        string arch = RuntimeInformation.ProcessArchitecture switch
        {
            Architecture.X64 => "amd64",
            Architecture.Arm64 => "arm64",
            Architecture.X86 => "386",
            _ => RuntimeInformation.ProcessArchitecture.ToString().ToLowerInvariant(),
        };
        return $"{os}-{arch}";
    }

    private static string LibraryFileName()
    {
        if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
        {
            return "libhandyid.dylib";
        }
        if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
        {
            return "handyid.dll";
        }
        return "libhandyid.so";
    }

    private static IEnumerable<string> RootDirectories()
    {
        var roots = new List<string>();
        roots.Add(Directory.GetCurrentDirectory());
        string? current = AppContext.BaseDirectory;
        for (int depth = 0; depth < 8 && !string.IsNullOrEmpty(current); depth++)
        {
            roots.Add(current);
            current = Path.GetDirectoryName(current.TrimEnd(Path.DirectorySeparatorChar, Path.AltDirectorySeparatorChar));
        }
        return roots;
    }
}
