using System.Text.Json;
using HandyId;

int checkedSlots = 0;

void Check(bool condition, string message)
{
    if (!condition)
    {
        throw new Exception(message);
    }
}

void ExpectError(Action action, string expectedCode)
{
    try
    {
        action();
    }
    catch (HandyIdException error)
    {
        Check(error.ErrorCode == expectedCode, $"expected {expectedCode}, got {error.ErrorCode}");
        return;
    }
    throw new Exception($"expected HandyIdException {expectedCode}");
}

void ExpectInvalidCodeMessage(Action action, string expectedAlphabet)
{
    try
    {
        action();
    }
    catch (HandyIdException error)
    {
        Check(error.ErrorCode == "invalid_code", $"expected invalid_code, got {error.ErrorCode}");
        Check(error.Message.Contains("allowed characters"), "message mentions allowed characters");
        Check(error.Message.Contains(expectedAlphabet), $"message lists {expectedAlphabet}");
        return;
    }
    throw new Exception("expected HandyIdException invalid_code");
}

string? FindVectors()
{
    foreach (string start in new[] { Directory.GetCurrentDirectory(), AppContext.BaseDirectory })
    {
        string? current = start;
        for (int depth = 0; depth < 10 && !string.IsNullOrEmpty(current); depth++)
        {
            string candidate = Path.Combine(current, "testdata", "format_v1_vectors.json");
            if (File.Exists(candidate))
            {
                return candidate;
            }
            current = Path.GetDirectoryName(current);
        }
    }
    return null;
}

string? vectorsPath = FindVectors();
Check(vectorsPath != null, "could not find testdata/format_v1_vectors.json; run from the repository root");
using JsonDocument document = JsonDocument.Parse(File.ReadAllText(vectorsPath!));
JsonElement root = document.RootElement;

Check(Generator.FormatVersion == 1, "FormatVersion");
Check(Generator.MinLength == 4, "MinLength");
Check(Generator.MaxLength == 12, "MaxLength");
Check(Generator.BaseAlphabet == "3457DFHJPRTaefhjnrty", "BaseAlphabet");

long computedTotal = 0;
long computedCapacity = 1;
for (int width = 1; width <= Generator.MaxLength; width++)
{
    computedCapacity *= Generator.BaseAlphabet.Length;
    if (width >= Generator.MinLength)
    {
        computedTotal += computedCapacity;
    }
}
Check(Generator.TotalSlots == computedTotal, "TotalSlots computed from alphabet");
Check(Generator.TotalSlots == 4311578947360000L, "TotalSlots default");
Check(Generator.TotalSlotsForAlphabet() == Generator.TotalSlots, "TotalSlotsForAlphabet default");
Check(Generator.TotalSlotsForAlphabet("") == Generator.TotalSlots, "TotalSlotsForAlphabet empty");
Check(Generator.TotalSlotsForAlphabet(Generator.BaseAlphabet) == Generator.TotalSlots, "TotalSlotsForAlphabet base");
Check(Generator.TotalSlotsForAlphabet("01") == 8176L, "TotalSlotsForAlphabet binary");
Check(Generator.TotalSlotsForAlphabet("0123456789ABCDEF") == 300239975153664L, "TotalSlotsForAlphabet hex");
ExpectError(() => Generator.TotalSlotsForAlphabet("a"), "invalid_alphabet");
ExpectError(() => Generator.TotalSlotsForAlphabet("aab"), "invalid_alphabet");
Check(root.GetProperty("format_version").GetInt32() == Generator.FormatVersion, "vector format version");
Check(long.Parse(root.GetProperty("total_slots").GetString()!) == Generator.TotalSlots, "vector total slots");

foreach (JsonElement vector in root.GetProperty("vectors").EnumerateArray())
{
    string seed = vector.GetProperty("seed").GetString()!;
    Check(Generator.Alphabet(seed) == vector.GetProperty("alphabet").GetString()!, $"alphabet for {seed}");
    foreach (JsonElement entry in vector.GetProperty("slots").EnumerateArray())
    {
        long slot = long.Parse(entry.GetProperty("slot").GetString()!);
        string code = entry.GetProperty("code").GetString()!;
        Check(Generator.Encode(seed, slot) == code, $"encode {seed} {slot}");
        Check(Generator.Decode(seed, code) == slot, $"decode {seed} {code}");
        ValidationResult exact = Generator.Validate(seed, code);
        Check(exact.Code == code && exact.Slot == slot, "validate exact");
        ValidationResult trimmed = Generator.Validate(seed, " \t" + code + "\n", trim: true);
        Check(trimmed.Code == code && trimmed.Slot == slot, "validate trim");
        Check(Generator.Valid(seed, code), "valid exact");
        Check(!Generator.Valid(seed, " " + code + " "), "untrimmed valid");
        Check(Generator.Valid(seed, " " + code + " ", trim: true), "trimmed valid");
        checkedSlots++;
    }
}
Check(checkedSlots > 0, "no golden vectors checked");

// Reference values for the documented example seed.
Check(Generator.Alphabet("42") == "n7RehD3arPTFt54fyHjJ", "example seed alphabet");
Check(Generator.Encode("42", 1) == "y4PR", "example seed slot 1");
Check(Generator.Encode("42", 2) == "Hae3", "example seed slot 2");
Check(Generator.Encode("42", 3) == "hr4t", "example seed slot 3");
Check(Generator.Encode("42", 42) == "JaD3", "example seed slot 42");
Check(Generator.Encode("42", Generator.TotalSlots) == "TtaTfDy5eejP", "example seed last slot");
Check(Generator.Encode("42", 1, "") == "y4PR", "empty alphabet selects default");
Check(Generator.Decode("42", "y4PR") == 1, "example seed decode");

ExpectError(() => Generator.Encode("   ", 1), "invalid_seed");
ExpectError(() => Generator.Encode("error-test-seed", 0), "exhausted");
ExpectError(() => Generator.Encode("error-test-seed", Generator.TotalSlots + 1), "exhausted");
ExpectError(() => Generator.Decode("error-test-seed", "57dF"), "invalid_code");
ExpectError(() => Generator.Decode("error-test-seed", " 57DF"), "invalid_code");
ExpectError(() => Generator.Decode("error-test-seed", ""), "invalid_code");
ExpectError(() => Generator.Validate("error-test-seed", "57dF"), "invalid_code");

// Invalid-code errors list the allowed characters so manual entry mistakes are
// easy to diagnose.
ExpectInvalidCodeMessage(() => Generator.Decode("error-test-seed", "57dF"), Generator.BaseAlphabet);

Check(Generator.Normalize(" \t57DF\n") == "57DF", "normalize");
Check(Generator.Normalize("\t57df  ") == "57df", "normalize preserves case");
Check(Generator.ValidateSeed("error-test-seed"), "validate seed valid");
Check(!Generator.ValidateSeed("   "), "validate seed blank");
Check(Generator.ValidCode("57DF"), "valid code");
Check(!Generator.ValidCode("57dF"), "invalid code");
Check(!Generator.ValidCode("579D"), "invalid code with excluded digit");

// Custom alphabet: hexadecimal round-trip, seed-shuffled permutation and
// alphabet-specific error hints.
const string HexAlphabet = "0123456789ABCDEF";
const string BinaryAlphabet = "01";

string hexCode = Generator.Encode("42", 42, HexAlphabet);
Check(hexCode.Length >= Generator.MinLength && hexCode.Length <= Generator.MaxLength, "hex code length");
Check(hexCode != Generator.Encode("42", 42), "custom alphabet changes code");
Check(Generator.Decode("42", hexCode, HexAlphabet) == 42, "hex decode");
ValidationResult hexValidated = Generator.Validate("42", " \t" + hexCode + "\n", trim: true, alphabet: HexAlphabet);
Check(hexValidated.Code == hexCode && hexValidated.Slot == 42, "hex validate");
Check(Generator.Valid("42", hexCode, alphabet: HexAlphabet), "hex valid");
Check(!Generator.Valid("42", hexCode), "default rejects hex code");

string shuffledHex = Generator.Alphabet("42", HexAlphabet);
Check(shuffledHex.Length == HexAlphabet.Length, "shuffled hex length");
char[] expectedHexChars = HexAlphabet.ToCharArray();
char[] shuffledHexChars = shuffledHex.ToCharArray();
Array.Sort(expectedHexChars);
Array.Sort(shuffledHexChars);
Check(new string(expectedHexChars) == new string(shuffledHexChars), "shuffled hex is a permutation");

ExpectInvalidCodeMessage(() => Generator.Decode("42", "zzzz", HexAlphabet), HexAlphabet);

// Binary alphabet round-trips and is rejected by the default alphabet.
string binaryCode = Generator.Encode("42", 42, BinaryAlphabet);
Check(Generator.Decode("42", binaryCode, BinaryAlphabet) == 42, "binary decode");
Check(Generator.Valid("42", binaryCode, alphabet: BinaryAlphabet), "binary valid");
Check(!Generator.Valid("42", binaryCode), "default rejects binary code");
long binaryTotal = Generator.TotalSlotsForAlphabet(BinaryAlphabet);
Check(binaryTotal == 8176L, "binary capacity");
string binaryLast = Generator.Encode("42", binaryTotal, BinaryAlphabet);
Check(Generator.Decode("42", binaryLast, BinaryAlphabet) == binaryTotal, "binary last slot");
ExpectError(() => Generator.Encode("42", binaryTotal + 1, BinaryAlphabet), "exhausted");

// Configurable length bounds with the default alphabet.
string shortCode = Generator.Encode("42", 1, "", 2, 4);
Check(shortCode.Length == 2, "bounded encode length");
Check(shortCode == "4R", "bounded encode reference");
Check(Generator.Decode("42", shortCode, "", 2, 4) == 1, "bounded decode");
ExpectError(() => Generator.Decode("42", shortCode), "invalid_code");
Check(!Generator.Valid("42", shortCode), "default rejects short code");
Check(Generator.Valid("42", shortCode, alphabet: "", minLength: 2, maxLength: 4), "bounded valid");
ValidationResult boundedValidated = Generator.Validate(
    "42", " \t" + shortCode + "\n", trim: true, alphabet: "", minLength: 2, maxLength: 4);
Check(boundedValidated.Code == shortCode && boundedValidated.Slot == 1, "bounded validate");
Check(Generator.Alphabet("42", "", 2, 4) == Generator.Alphabet("42"), "bounded alphabet");

long boundedOffset = 0;
long boundedCapacity = 20L * 20L;
for (int width = 2; width <= 4; width++)
{
    foreach (long slot in new[] { boundedOffset + 1, boundedOffset + boundedCapacity })
    {
        string code = Generator.Encode("42", slot, "", 2, 4);
        Check(code.Length == width, $"bounded length at slot {slot}");
        Check(Generator.Decode("42", code, "", 2, 4) == slot, $"bounded round-trip {slot}");
    }
    boundedOffset += boundedCapacity;
    boundedCapacity *= 20L;
}
Check(boundedOffset == 168400L, "bounded offset");
ExpectError(() => Generator.Encode("42", 0, "", 2, 4), "exhausted");
ExpectError(() => Generator.Encode("42", 168401, "", 2, 4), "exhausted");

Check(Generator.TotalSlotsForOptions() == Generator.TotalSlots, "TotalSlotsForOptions default");
Check(Generator.TotalSlotsForOptions("") == Generator.TotalSlots, "TotalSlotsForOptions empty");
Check(Generator.TotalSlotsForOptions("", 2, 4) == 168400L, "TotalSlotsForOptions bounded default");
Check(Generator.TotalSlotsForOptions("", 0, 4) == 160000L, "TotalSlotsForOptions zero min default");
Check(Generator.TotalSlotsForOptions(HexAlphabet, 2, 4) == 69888L, "TotalSlotsForOptions bounded hex");

try
{
    Generator.Decode("42", "y4PRX", "", 2, 4);
    throw new Exception("expected invalid_code");
}
catch (HandyIdException error)
{
    Check(error.ErrorCode == "invalid_code", "bounded error code");
    Check(error.Message.Contains("2..4"), "bounded error hint mentions 2..4");
    Check(error.Message.Contains(Generator.BaseAlphabet), "bounded error hint lists alphabet");
}

// Configurable length bounds with a custom alphabet.
string hexBounded = Generator.Encode("42", 42, HexAlphabet, 2, 4);
Check(hexBounded.Length >= 2 && hexBounded.Length <= 4, "hex bounded length");
Check(Generator.Decode("42", hexBounded, HexAlphabet, 2, 4) == 42, "hex bounded decode");
Check(Generator.Valid("42", hexBounded, alphabet: HexAlphabet, minLength: 2, maxLength: 4), "hex bounded valid");
ValidationResult hexBoundedValidated = Generator.Validate(
    "42", " " + hexBounded + " ", trim: true, alphabet: HexAlphabet, minLength: 2, maxLength: 4);
Check(hexBoundedValidated.Code == hexBounded && hexBoundedValidated.Slot == 42, "hex bounded validate");
foreach (long slot in new long[] { 1, 256, 257, 4352, 4353, 69888 })
{
    string code = Generator.Encode("42", slot, HexAlphabet, 2, 4);
    Check(Generator.Decode("42", code, HexAlphabet, 2, 4) == slot, $"hex bounded round-trip {slot}");
}
ExpectError(() => Generator.Encode("42", 69889, HexAlphabet, 2, 4), "exhausted");
try
{
    Generator.Decode("42", "zzzzz", HexAlphabet, 2, 4);
    throw new Exception("expected invalid_code");
}
catch (HandyIdException error)
{
    Check(error.ErrorCode == "invalid_code", "hex bounded error code");
    Check(error.Message.Contains("2..4"), "hex bounded error hint mentions 2..4");
    Check(error.Message.Contains(HexAlphabet), "hex bounded error hint lists alphabet");
}

// Invalid length bounds are rejected with invalid_length.
ExpectError(() => Generator.Encode("42", 1, "", 5, 3), "invalid_length");
ExpectError(() => Generator.Encode("42", 1, "", -1, 4), "invalid_length");
ExpectError(() => Generator.Encode("42", 1, "", 0, 15), "invalid_length");
ExpectError(() => Generator.Decode("42", "4R", "", 4, 33), "invalid_length");
ExpectError(() => Generator.Validate("42", "4R", false, "", 5, 3), "invalid_length");
ExpectError(() => Generator.Valid("42", "4R", false, "", 5, 3), "invalid_length");
ExpectError(() => Generator.Alphabet("42", "", 5, 3), "invalid_length");
ExpectError(() => Generator.TotalSlotsForOptions("", 5, 3), "invalid_length");
ExpectError(() => Generator.TotalSlotsForOptions("", 0, 15), "invalid_length");
ExpectError(() => Generator.Encode("42", 1, "a", 2, 4), "invalid_alphabet");

// Long custom alphabets are supported when short bounds fit the capacity.
char[] longAlphabetChars = new char[94];
for (int i = 0; i < longAlphabetChars.Length; i++)
{
    longAlphabetChars[i] = (char)(33 + i);
}
string longAlphabet = new string(longAlphabetChars);
Check(Generator.TotalSlotsForOptions(longAlphabet, 2, 2) == 8836L, "long alphabet capacity");
Check(Generator.Alphabet("42", longAlphabet, 2, 2).Length == 94, "long alphabet output length");
string longAlphabetCode = Generator.Encode("42", 1, longAlphabet, 2, 2);
Check(longAlphabetCode.Length == 2, "long alphabet code length");
Check(Generator.Decode("42", longAlphabetCode, longAlphabet, 2, 2) == 1, "long alphabet round-trip");

// Invalid alphabets are rejected with invalid_alphabet.
ExpectError(() => Generator.Encode("42", 1, "a"), "invalid_alphabet");
ExpectError(() => Generator.Encode("42", 1, "aab"), "invalid_alphabet");
ExpectError(() => Generator.Encode("42", 1, "AB CD"), "invalid_alphabet");
ExpectError(() => Generator.Encode("42", 1, "AB\u00e9"), "invalid_alphabet");
char[] thirtyEight = new char[38];
for (int i = 0; i < thirtyEight.Length; i++)
{
    thirtyEight[i] = (char)(33 + i);
}
ExpectError(() => Generator.Encode("42", 1, new string(thirtyEight)), "invalid_alphabet");
ExpectError(() => Generator.Decode("42", "0000", "a"), "invalid_alphabet");
ExpectError(() => Generator.Alphabet("42", "a"), "invalid_alphabet");
ExpectError(() => Generator.Valid("42", "0000", alphabet: "a"), "invalid_alphabet");

// Concurrent calls are safe; the C bridge is stateless.
System.Threading.Tasks.Parallel.For(0, 8, worker =>
{
    for (long slot = 1; slot <= 200; slot++)
    {
        string code = Generator.Encode("concurrent-csharp-seed", slot);
        Check(Generator.Decode("concurrent-csharp-seed", code) == slot, "concurrent round-trip");
    }
});

// Optional features (disabled by default), 128-bit capacity assembly,
// Structured Seeds, and optional Ed25519 signatures.
Check(Generator.CapacityForOptions(null, 0, 0, Generator.ChecksumSettings) == 215578947368000L, "checksum capacity");
HandyId.Int128 enhancedCapacity = Generator.CapacityForOptions128(null, 0, 0, Generator.EnhancedSettings);
Check(enhancedCapacity.ToString() == "16024522975128986079", "enhanced 128-bit capacity");
Check(!enhancedCapacity.FitsInt64 && enhancedCapacity.ToBigInteger().ToString() == enhancedCapacity.ToString(), "two int64 assembly");
string checksumCode = Generator.EncodeWithFeatures("42", 42, null, 0, 0, Generator.ChecksumSettings);
Check(checksumCode.Length == 4 && Generator.DecodeWithFeatures("42", checksumCode, null, 0, 0, Generator.ChecksumSettings) == 42, "checksum roundtrip");
Check(Generator.ValidateChecksum(checksumCode, null, 0, 0, Generator.ChecksumSettings), "checksum validate");
string enhancedCode = Generator.EncodeWithFeatures("enhanced-legacy", 42, null, 0, 0, Generator.EnhancedSettings);
for (int i = 0; i + 1 < enhancedCode.Length; i++)
{
    Check(enhancedCode[i] != enhancedCode[i + 1], "enhanced adjacent characters");
}
Check(Generator.DecodeWithFeatures("enhanced-legacy", enhancedCode, null, 0, 0, Generator.EnhancedSettings) == 42, "enhanced decode");
string cryptoSeed = Generator.StructureSeed("000102030405060708090a0b0c0d0e0f", null, 0, 0, Generator.CryptographicSettings);
Check(Generator.SeedEncode(cryptoSeed, 42) == "5aar3JeTT4TD", "crypto golden vector");
Check(Generator.SeedDecode(cryptoSeed, "5aar3JeTT4TD") == 42, "crypto decode");
Check(Generator.InspectSeedJson(cryptoSeed).Contains("ff1-cyclewalk-v1"), "crypto inspect");
try
{
    Generator.EncodeWithFeatures("legacy-seed", 1, null, 0, 0, Generator.CryptographicSettings);
    throw new Exception("legacy seed must not enable cryptographic mode");
}
catch (HandyIdException error)
{
    Check(error.ErrorCode == "cryptographic_seed_required", "crypto legacy error");
}
string structured = Generator.StructureSeed("0123456789abcdef", null, 0, 0, Generator.EnhancedSettings);
Check(structured.Split('.').Length == 4, "structured fields");
string seededCode = Generator.SeedEncode(structured, 42);
Check(Generator.SeedDecode(structured, seededCode) == 42 && Generator.SeedValidate(structured, seededCode), "structured roundtrip");
Check(Generator.InspectSeedJson(structured).Contains("enhanced"), "structured inspect");
Ed25519KeyPair keys = Generator.Keygen();
string signedSeed = Generator.SeedSign(structured, keys.PrivateKey, "cs-key");
Check(signedSeed.Split('.').Length == 5, "signed fields");
Check(Generator.SeedVerifyJson(signedSeed, keys.PublicKey).Contains("valid"), "signature valid");
Check(Generator.SeedVerifyJson(signedSeed).Contains("signed_not_verified"), "signature unverified state");
Check(Generator.SeedRemoveSignature(signedSeed) == structured, "remove signature");
Check(Generator.SeedEncode(signedSeed, 42) == seededCode, "signing preserves IDs");

Console.WriteLine($"csharp bindings: ok ({checkedSlots} golden slots)");
