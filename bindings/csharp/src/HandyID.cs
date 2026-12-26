using System;
using System.Collections.Generic;
using System.IO;
using System.Numerics;
using System.Reflection;
using System.Runtime.InteropServices;
using System.Text;

namespace HandyId;

public sealed class HandyIdException : Exception
{
    public string ErrorCode { get; }
    public HandyIdException(string errorCode, string message) : base(message) { ErrorCode = errorCode; }
    public HandyIdException(string errorCode, string message, Exception? innerException)
        : base(message, innerException) { ErrorCode = errorCode; }
}

public readonly record struct ValidationResult(string Code, long Slot);

/// <summary>Two-int64 assembled capacity: value = High * 2^64 + uint64(Low).</summary>
public readonly record struct Int128(long High, long Low)
{
    public bool FitsInt64 => High == 0 && Low >= 0;
    public BigInteger ToBigInteger()
    {
        BigInteger value = new BigInteger(High);
        value <<= 64;
        value += new BigInteger(unchecked((ulong)Low));
        return value;
    }
    public override string ToString() => ToBigInteger().ToString();
}

public readonly record struct Ed25519KeyPair(string PublicKey, string PrivateKey);

/// <summary>
/// .NET P/Invoke bindings for handyid (single public format v1; all optional
/// features disabled by default). Supports checksum, readability, corrections,
/// local seed profiles, Structured Seeds, and optional Ed25519 signatures.
/// </summary>
public static class Generator
{
    public const int FormatVersion = 1;
    public const int MinLength = 4;
    public const int MaxLength = 12;
    public const string BaseAlphabet = "3457DFHJPRTaefhjnrty";
    public const int ChecksumDefaultVersion = 1;
    public const int ChecksumWidth = 1;
    public const string ChecksumSettings = "{\"checksum\":{\"enabled\":true,\"version\":1}}";
    public const string EnhancedSettings = "{\"enhanced\":true}";
    public const string CryptographicSettings = "{\"cryptographic\":true}";
    public const string ReadabilityDefaultSettings = "{\"readability\":{\"enabled\":true}}";
    public static readonly long TotalSlots = ComputeTotalSlots(BaseAlphabet.Length);

    private const string NativeLibraryName = "handyid";
    private const int CodeBufferSize = 64;
    private const int AlphabetBufferSize = 128;
    private const int FeatureBufferSize = 2048;
    private const int ConfigJsonBufferSize = 4096;
    private const int CorrectionJsonBufferSize = 1 << 20;
    private static readonly byte[] DefaultAlphabetCString = { 0 };

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_encode_with_options([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, long slot, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_decode_with_options([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] code, out long slotOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_with_options([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] input, int trim, out long slotOut, [Out] byte[] normalizedOut, nuint normalizedLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_normalize([In] byte[] input, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_shuffled_alphabet_with_options([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_total_slots_for_alphabet([In] byte[] alphabet, out long totalOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_total_slots_for_options([In] byte[] alphabet, int minLength, int maxLength, out long totalOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_seed([In] byte[] seed);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_valid_code([In] byte[] code);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_capacity_for_options([In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, out long totalOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_capacity_for_options_128([In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, out long highOut, out long lowOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_shuffled_alphabet_with_features([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_encode_with_features([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, long slot, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_decode_with_features([In] byte[] seed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, [In] byte[] code, out long slotOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_code_with_features([In] byte[] code, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_validate_checksum([In] byte[] code, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_suggest_corrections_json([In] byte[] input, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, int expectedLength, int includeNonAdjacent, [Out] byte[] output, nuint outputLength);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_profile_active_key_id([In] byte[] path, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_profile_encode([In] byte[] path, [In] byte[] keyID, long slot, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_profile_decode([In] byte[] path, [In] byte[] keyID, int formatVersion, [In] byte[] code, out long slotOut);

    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_structure([In] byte[] randomMaterial, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_generate([In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_migrate([In] byte[] legacySeed, [In] byte[] alphabet, int minLength, int maxLength, [In] byte[] settings, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_inspect_json([In] byte[] value, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_encode([In] byte[] structuredSeed, long slot, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_decode([In] byte[] structuredSeed, [In] byte[] code, out long slotOut);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_validate([In] byte[] structuredSeed, [In] byte[] code);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_keygen([Out] byte[] publicOut, nuint publicLength, [Out] byte[] privateOut, nuint privateLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_sign([In] byte[] structuredSeed, [In] byte[] privateKey, [In] byte[] keyId, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_verify_json([In] byte[] structuredSeed, [In] byte[] publicKey, [Out] byte[] output, nuint outputLength);
    [DllImport(NativeLibraryName, CallingConvention = CallingConvention.Cdecl)]
    private static extern int handyid_seed_remove_signature([In] byte[] structuredSeed, [Out] byte[] output, nuint outputLength);

    static Generator()
    {
        NativeLibrary.SetDllImportResolver(typeof(Generator).Assembly, ResolveLibrary);
    }

    // --- Original format v1 API (unchanged) ---
    public static string Encode(string seed, long slot, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        byte[] output = new byte[CodeBufferSize];
        int status = handyid_encode_with_options(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, slot, output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static long Decode(string seed, string code, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        int status = handyid_decode_with_options(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, CString(code, nameof(code)), out long slot);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return slot;
    }

    public static ValidationResult Validate(string seed, string input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        byte[] normalized = new byte[CodeBufferSize];
        int status = handyid_validate_with_options(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, CString(input, nameof(input)), trim ? 1 : 0, out long slot, normalized, (nuint)normalized.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return new ValidationResult(ReadCString(normalized), slot);
    }

    public static bool Valid(string seed, string input, bool trim = false, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        try { Validate(seed, input, trim, alphabet, minLength, maxLength); return true; }
        catch (HandyIdException error) when (error.ErrorCode == "invalid_code") { return false; }
    }

    public static string Alphabet(string seed, string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        byte[] output = new byte[AlphabetBufferSize];
        int status = handyid_shuffled_alphabet_with_options(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static long TotalSlotsForAlphabet(string? alphabet = null)
    {
        int status = handyid_total_slots_for_alphabet(AlphabetBytes(alphabet), out long total);
        CheckStatus(status, DisplayAlphabet(alphabet));
        return total;
    }

    public static long TotalSlotsForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0)
    {
        int status = handyid_total_slots_for_options(AlphabetBytes(alphabet), minLength, maxLength, out long total);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return total;
    }

    public static string Normalize(string input)
    {
        ArgumentNullException.ThrowIfNull(input, nameof(input));
        if (input.IndexOf('\0') >= 0) throw new ArgumentException("input must not contain NUL characters", nameof(input));
        byte[] output = new byte[Encoding.UTF8.GetByteCount(input) + 1];
        int status = handyid_normalize(CString(input, nameof(input)), output, (nuint)output.Length);
        CheckStatus(status);
        return ReadCString(output);
    }

    public static bool ValidateSeed(string seed) => handyid_validate_seed(CString(seed, nameof(seed))) == 1;
    public static bool ValidCode(string code) => handyid_valid_code(CString(code, nameof(code))) == 1;

    // --- Optional features (disabled by default) ---
    public static string AlphabetWithFeatures(string seed, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        byte[] output = new byte[AlphabetBufferSize];
        int status = handyid_shuffled_alphabet_with_features(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static long CapacityForOptions(string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        int status = handyid_capacity_for_options(AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), out long total);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return total;
    }

    public static Int128 CapacityForOptions128(string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        int status = handyid_capacity_for_options_128(AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), out long high, out long low);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return new Int128(high, low);
    }

    public static string EncodeWithFeatures(string seed, long slot, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        byte[] output = new byte[CodeBufferSize];
        int status = handyid_encode_with_features(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), slot, output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static long DecodeWithFeatures(string seed, string code, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        int status = handyid_decode_with_features(CString(seed, nameof(seed)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), CString(code, nameof(code)), out long slot);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return slot;
    }

    public static void ValidateCodeWithFeatures(string code, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        int status = handyid_validate_code_with_features(CString(code, nameof(code)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)));
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
    }

    public static bool ValidCodeWithFeatures(string code, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        try { ValidateCodeWithFeatures(code, alphabet, minLength, maxLength, settingsJson); return true; }
        catch (HandyIdException error) when (error.ErrorCode == "checksum_mismatch" || error.ErrorCode == "invalid_character" || error.ErrorCode == "invalid_length" || error.ErrorCode == "readability_violation") { return false; }
    }

    public static bool ValidateChecksum(string code, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = ChecksumSettings)
    {
        int status = handyid_validate_checksum(CString(code, nameof(code)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)));
        if (status == 0) return true;
        if (status == -8) return false;
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return false;
    }

    public static string SuggestCorrectionsJson(string input, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "", int expectedLength = 0, bool includeNonAdjacent = false)
    {
        byte[] output = new byte[CorrectionJsonBufferSize];
        int status = handyid_suggest_corrections_json(CString(input, nameof(input)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), expectedLength, includeNonAdjacent ? 1 : 0, output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    // --- Local profiles ---
    public static string ProfileActiveKeyID(string path)
    {
        byte[] output = new byte[CodeBufferSize];
        CheckStatus(handyid_profile_active_key_id(CString(path, nameof(path)), output, (nuint)output.Length));
        return ReadCString(output);
    }

    public static string ProfileEncode(string path, string keyID, long slot)
    {
        byte[] output = new byte[CodeBufferSize];
        CheckStatus(handyid_profile_encode(CString(path, nameof(path)), CString(keyID, nameof(keyID)), slot, output, (nuint)output.Length));
        return ReadCString(output);
    }

    public static long ProfileDecode(string path, string keyID, int formatVersion, string code)
    {
        CheckStatus(handyid_profile_decode(CString(path, nameof(path)), CString(keyID, nameof(keyID)), formatVersion, CString(code, nameof(code)), out long slot));
        return slot;
    }

    // --- Structured Seeds ---
    public static string StructureSeed(string randomMaterial, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        byte[] output = new byte[FeatureBufferSize];
        int status = handyid_seed_structure(CString(randomMaterial, nameof(randomMaterial)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static string GenerateSeed(string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        byte[] output = new byte[FeatureBufferSize];
        int status = handyid_seed_generate(AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static string MigrateLegacySeed(string legacySeed, string? alphabet = null, int minLength = 0, int maxLength = 0, string settingsJson = "")
    {
        byte[] output = new byte[FeatureBufferSize];
        int status = handyid_seed_migrate(CString(legacySeed, nameof(legacySeed)), AlphabetBytes(alphabet), minLength, maxLength, CString(settingsJson, nameof(settingsJson)), output, (nuint)output.Length);
        CheckStatus(status, DisplayAlphabet(alphabet), minLength, maxLength);
        return ReadCString(output);
    }

    public static string InspectSeedJson(string value)
    {
        byte[] output = new byte[ConfigJsonBufferSize];
        CheckStatus(handyid_seed_inspect_json(CString(value, nameof(value)), output, (nuint)output.Length));
        return ReadCString(output);
    }

    public static string SeedEncode(string structuredSeed, long slot)
    {
        byte[] output = new byte[CodeBufferSize];
        CheckStatus(handyid_seed_encode(CString(structuredSeed, nameof(structuredSeed)), slot, output, (nuint)output.Length));
        return ReadCString(output);
    }

    public static long SeedDecode(string structuredSeed, string code)
    {
        CheckStatus(handyid_seed_decode(CString(structuredSeed, nameof(structuredSeed)), CString(code, nameof(code)), out long slot));
        return slot;
    }

    public static bool SeedValidate(string structuredSeed, string code)
    {
        int status = handyid_seed_validate(CString(structuredSeed, nameof(structuredSeed)), CString(code, nameof(code)));
        if (status == 0) return true;
        if (status == -7 || status == -8 || status == -9 || status == -17) return false;
        CheckStatus(status);
        return false;
    }

    // --- Optional Ed25519 Structured Seed signatures ---
    public static Ed25519KeyPair Keygen()
    {
        byte[] publicKey = new byte[AlphabetBufferSize];
        byte[] privateKey = new byte[AlphabetBufferSize];
        CheckStatus(handyid_seed_keygen(publicKey, (nuint)publicKey.Length, privateKey, (nuint)privateKey.Length));
        return new Ed25519KeyPair(ReadCString(publicKey), ReadCString(privateKey));
    }

    public static string SeedSign(string structuredSeed, string privateKey, string keyId = "")
    {
        byte[] output = new byte[FeatureBufferSize];
        CheckStatus(handyid_seed_sign(CString(structuredSeed, nameof(structuredSeed)), CString(privateKey, nameof(privateKey)), CString(keyId, nameof(keyId)), output, (nuint)output.Length));
        return ReadCString(output);
    }

    public static string SeedVerifyJson(string structuredSeed, string publicKey = "")
    {
        byte[] output = new byte[FeatureBufferSize];
        int status = handyid_seed_verify_json(CString(structuredSeed, nameof(structuredSeed)), CString(publicKey, nameof(publicKey)), output, (nuint)output.Length);
        if (status == 0 || status == -29 || status == -30) return ReadCString(output);
        CheckStatus(status);
        return ReadCString(output);
    }

    public static string SeedRemoveSignature(string structuredSeed)
    {
        byte[] output = new byte[FeatureBufferSize];
        CheckStatus(handyid_seed_remove_signature(CString(structuredSeed, nameof(structuredSeed)), output, (nuint)output.Length));
        return ReadCString(output);
    }

    // --- Helpers ---
    private static byte[] CString(string value, string name)
    {
        ArgumentNullException.ThrowIfNull(value, name);
        if (value.IndexOf('\0') >= 0) throw new ArgumentException($"{name} must not contain NUL characters", name);
        byte[] bytes = Encoding.UTF8.GetBytes(value);
        byte[] buffer = new byte[bytes.Length + 1];
        Buffer.BlockCopy(bytes, 0, buffer, 0, bytes.Length);
        return buffer;
    }

    private static byte[] AlphabetBytes(string? alphabet) => string.IsNullOrEmpty(alphabet) ? DefaultAlphabetCString : CString(alphabet, nameof(alphabet));
    private static string DisplayAlphabet(string? alphabet) => string.IsNullOrEmpty(alphabet) ? BaseAlphabet : alphabet;

    private static long ComputeTotalSlots(int alphabetSize)
    {
        long total = 0, capacity = 1;
        for (int width = 1; width <= MaxLength; width++)
        {
            capacity *= alphabetSize;
            if (width >= MinLength) total += capacity;
        }
        return total;
    }

    private static string ReadCString(byte[] buffer)
    {
        int length = Array.IndexOf(buffer, (byte)0);
        if (length < 0) length = buffer.Length;
        return Encoding.UTF8.GetString(buffer, 0, length);
    }

    private static int EffectiveMinLength(int minLength) => minLength <= 0 ? MinLength : minLength;
    private static int EffectiveMaxLength(int maxLength) => maxLength <= 0 ? MaxLength : maxLength;

    private static void CheckStatus(int status, string? allowedAlphabet = null, int minLength = 0, int maxLength = 0)
    {
        switch (status)
        {
            case 0: return;
            case -1: throw new HandyIdException("invalid_seed", "handyid: seed is required");
            case -2: throw new HandyIdException("exhausted", "handyid: identifier slot space exhausted");
            case -3:
                string alphabet = string.IsNullOrEmpty(allowedAlphabet) ? BaseAlphabet : allowedAlphabet;
                throw new HandyIdException("invalid_code", $"handyid: invalid identifier code; allowed characters: {alphabet} (length {EffectiveMinLength(minLength)}..{EffectiveMaxLength(maxLength)}, case-sensitive)");
            case -4: throw new HandyIdException("buffer_too_small", "handyid: output buffer too small");
            case -6: throw new HandyIdException("invalid_alphabet", "handyid: invalid alphabet");
            case -7: throw new HandyIdException("invalid_length", "handyid: invalid length bounds");
            case -8: throw new HandyIdException("checksum_mismatch", "handyid: checksum mismatch");
            case -9: throw new HandyIdException("invalid_character", "handyid: invalid character");
            case -11: throw new HandyIdException("unsupported_checksum_base", "handyid: unsupported checksum alphabet size");
            case -12: throw new HandyIdException("unsupported_checksum_version", "handyid: unsupported checksum version");
            case -13: throw new HandyIdException("unknown_format_version", "handyid: unknown format version");
            case -14: throw new HandyIdException("profile_required", "handyid: key ID is required");
            case -15: throw new HandyIdException("unknown_key_id", "handyid: unknown key ID");
            case -16: throw new HandyIdException("invalid_profile", "handyid: invalid profile");
            case -17: throw new HandyIdException("readability_violation", "handyid: readability constraint violated");
            case -18: throw new HandyIdException("invalid_readability", "handyid: invalid readability options");
            case -19: throw new HandyIdException("readability_capacity", "handyid: readability rules leave zero capacity");
            case -20: throw new HandyIdException("checksum_not_enabled", "handyid: checksum feature is not enabled");
            case -21: throw new HandyIdException("invalid_structured_seed", "handyid: invalid structured seed");
            case -22: throw new HandyIdException("unsupported_seed_version", "handyid: unsupported structured seed version");
            case -23: throw new HandyIdException("unsupported_encoding_algorithm", "handyid: unsupported encoding algorithm");
            case -24: throw new HandyIdException("structured_seed_hash_mismatch", "handyid: structured seed integrity check failed");
            case -25: throw new HandyIdException("unsupported_seed_config_field", "handyid: unsupported structured seed configuration field");
            case -26: throw new HandyIdException("structured_seed_options_conflict", "handyid: explicit options conflict with structured seed configuration");
            case -27: throw new HandyIdException("invalid_enhanced_profile", "handyid: invalid enhanced profile settings");
            case -28: throw new HandyIdException("invalid_master_seed", "handyid: master seed must be exactly 128 bits");
            case -29: throw new HandyIdException("signature_verification_failed", "handyid: structured seed signature verification failed");
            case -30: throw new HandyIdException("trusted_public_key_required", "handyid: trusted ed25519 public key is required");
            case -31: throw new HandyIdException("invalid_private_key", "handyid: invalid ed25519 private key");
            case -32: throw new HandyIdException("invalid_public_key", "handyid: invalid ed25519 public key");
            case -33: throw new HandyIdException("unsupported_signature_algorithm", "handyid: unsupported signature algorithm");
            case -34: throw new HandyIdException("unsupported_signature_version", "handyid: unsupported signature version");
            case -35: throw new HandyIdException("malformed_signature_block", "handyid: malformed signature block");
            case -36: throw new HandyIdException("capacity_overflow", "handyid: capacity exceeds two int64 (128-bit) limit");
            case -37: throw new HandyIdException("cryptographic_seed_required", "handyid: cryptographic mode requires a high-entropy structured seed");
            case -38: throw new HandyIdException("cryptographic_domain", "handyid: cryptographic mode domain is too small");
            case -39: throw new HandyIdException("unsupported_cryptographic_suite", "handyid: unsupported cryptographic suite");
            default: throw new HandyIdException("internal", $"handyid: internal error (status {status})");
        }
    }

    private static IntPtr ResolveLibrary(string libraryName, Assembly assembly, DllImportSearchPath? searchPath)
    {
        if (libraryName != NativeLibraryName) return IntPtr.Zero;
        string? overridePath = Environment.GetEnvironmentVariable("HANDYID_LIBRARY");
        if (!string.IsNullOrWhiteSpace(overridePath))
        {
            if (!File.Exists(overridePath)) throw new DllNotFoundException($"HANDYID_LIBRARY does not point to a file: {overridePath}");
            return NativeLibrary.Load(overridePath);
        }
        string platformDirectory = PlatformDirectory();
        string fileName = LibraryFileName();
        foreach (string root in RootDirectories())
        {
            string candidate = Path.Combine(root, "dist", "c", platformDirectory, fileName);
            if (File.Exists(candidate)) return NativeLibrary.Load(candidate);
        }
        return IntPtr.Zero;
    }

    private static string PlatformDirectory()
    {
        string os = RuntimeInformation.IsOSPlatform(OSPlatform.OSX) ? "darwin"
            : RuntimeInformation.IsOSPlatform(OSPlatform.Windows) ? "windows"
            : RuntimeInformation.IsOSPlatform(OSPlatform.Linux) ? "linux"
            : throw new HandyIdException("library_not_found", "unsupported OS for handyid native library");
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
        if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX)) return "libhandyid.dylib";
        if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows)) return "handyid.dll";
        return "libhandyid.so";
    }

    private static IEnumerable<string> RootDirectories()
    {
        var roots = new List<string> { Directory.GetCurrentDirectory() };
        string? current = AppContext.BaseDirectory;
        for (int depth = 0; depth < 8 && !string.IsNullOrEmpty(current); depth++)
        {
            roots.Add(current);
            current = Path.GetDirectoryName(current.TrimEnd(Path.DirectorySeparatorChar, Path.AltDirectorySeparatorChar));
        }
        return roots;
    }
}
