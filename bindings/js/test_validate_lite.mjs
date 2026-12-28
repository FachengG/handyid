// Tests for the pure-JS synchronous validator (handyid/validate):
// default-alphabet Basic, checksum v1, readability consecutive-repeat rule,
// Enhanced profile, option errors, result shape, and parity with the
// WebAssembly binding. Also covers the main binding's generatePlainSeed().
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";

import {
  ALPHABET,
  BASIC_MAX_LENGTH,
  BASIC_MIN_LENGTH,
  CHECKSUM_VERSION,
  ENHANCED_MAX_LENGTH,
  ENHANCED_MIN_LENGTH,
  MAX_LENGTH,
  MIN_LENGTH,
  ValidationError,
  normalizeCode,
  validCode,
  validCodeNormalized,
  validEnhancedCode,
  validEnhancedCodeNormalized,
  validateCode,
  validateCodeNormalized,
  validateEnhancedCode,
  validateEnhancedCodeNormalized,
} from "./handyid-validate.mjs";
import { HandyIDError, loadHandyID } from "./handyid.mjs";

function expectValidationError(fn, code, messagePart) {
  assert.throws(fn, (error) => {
    assert.ok(error instanceof ValidationError, "expected ValidationError");
    assert.equal(error.code, code);
    assert.equal(error.valid, false);
    if (messagePart !== undefined) {
      assert.equal(error.message.includes(messagePart), true, error.message);
    }
    return true;
  });
}

// --- Frozen constants ---

assert.equal(ALPHABET, "3457DFHJPRTaefhjnrty");
assert.equal(ALPHABET.length, 20);
assert.equal(CHECKSUM_VERSION, 1);
assert.equal(MIN_LENGTH, 4);
assert.equal(MAX_LENGTH, 12);
assert.equal(ENHANCED_MIN_LENGTH, 4);
assert.equal(ENHANCED_MAX_LENGTH, 16);
assert.equal(BASIC_MIN_LENGTH, MIN_LENGTH);
assert.equal(BASIC_MAX_LENGTH, MAX_LENGTH);

// --- Shared feature vectors (validation_cases + Enhanced vectors) ---

const vectors = JSON.parse(
  readFileSync(new URL("../../testdata/format_v1_feature_vectors.json", import.meta.url), "utf8"),
);
assert.equal(vectors.alphabet, ALPHABET);
assert.equal(vectors.checksum_version, CHECKSUM_VERSION);

const vectorKindErrors = {
  length: "invalid_length",
  character: "invalid_character",
  checksum: "checksum_mismatch",
  readability: "readability_violation",
};
const vectorOptionKeys = ["enhanced", "checksum", "checksumVersion", "readability", "minLength", "maxLength"];
for (const testCase of vectors.validation_cases) {
  const options = {};
  for (const key of vectorOptionKeys) {
    if (testCase.options?.[key] !== undefined) {
      options[key] = testCase.options[key];
    }
  }
  if (testCase.valid) {
    assert.equal(validateCode(testCase.code, options).valid, true, testCase.name);
    assert.equal(validCode(testCase.code, options), true, testCase.name);
  } else {
    assert.equal(validCode(testCase.code, options), false, testCase.name);
    const expectedCode = vectorKindErrors[testCase.kind];
    assert.ok(expectedCode, `unknown vector kind ${testCase.kind} for ${testCase.name}`);
    assert.throws(
      () => validateCode(testCase.code, options),
      (error) => error instanceof ValidationError && error.code === expectedCode,
      testCase.name,
    );
  }
}
for (const group of vectors.enhanced_vectors ?? []) {
  for (const entry of group.slots) {
    assert.equal(
      validEnhancedCode(entry.code),
      true,
      `enhanced vector ${group.name} slot ${entry.slot}`,
    );
  }
}

// --- normalizeCode (Go strings.TrimSpace White_Space semantics) ---

assert.equal(normalizeCode(" 579D\n"), "579D");
assert.equal(normalizeCode("\t579d  "), "579d");
assert.equal(normalizeCode("\u00a0y4PR\u2003"), "y4PR");
assert.equal(normalizeCode("  not a code  "), "not a code");
assert.equal(normalizeCode(" \t\n "), "");
assert.equal(normalizeCode("y4PR"), "y4PR");
assert.equal(normalizeCode("\uFEFFy4PR\uFEFF"), "\uFEFFy4PR\uFEFF");
assert.equal(normalizeCode("\uFEFFy4PR"), "\uFEFFy4PR");
assert.equal(normalizeCode("y4PR\uFEFF"), "y4PR\uFEFF");
assert.equal(normalizeCode("\u0085y4PR\u0085"), "y4PR");
for (const space of [
  "\u0009",
  "\u000a",
  "\u000b",
  "\u000c",
  "\u000d",
  "\u0020",
  "\u0085",
  "\u00a0",
  "\u1680",
  "\u2000",
  "\u2005",
  "\u200a",
  "\u2028",
  "\u2029",
  "\u202f",
  "\u205f",
  "\u3000",
]) {
  assert.equal(normalizeCode(`${space}y4PR${space}`), "y4PR", JSON.stringify(space));
}
assert.equal(normalizeCode("\u200by4PR\u200b"), "\u200by4PR\u200b");
assert.equal(normalizeCode("\u180ey4PR\u180e"), "\u180ey4PR\u180e");
assert.throws(() => normalizeCode(123), TypeError);

// --- Basic (format v1, no features) ---

assert.deepEqual(validateCode("y4PR"), {
  valid: true,
  code: "y4PR",
  data: "",
  checksum: "",
  checksumOk: false,
  readabilityOk: true,
  length: 4,
  dataLength: 0,
  checksumVersion: 0,
});
assert.equal(Object.isFrozen(validateCode("y4PR")), true);
assert.equal(validCode("y4PR"), true);
assert.deepEqual(validateCode("y4PRf"), {
  valid: true,
  code: "y4PRf",
  data: "",
  checksum: "",
  checksumOk: false,
  readabilityOk: true,
  length: 5,
  dataLength: 0,
  checksumVersion: 0,
});
assert.equal(validCode("fnDTfahh3TRy"), true);
assert.equal(validCode("y4PRy4PRy4PR"), true, "12 characters is the Basic maximum");

// Length failures.
for (const short of ["", "y4P", "y4", "abc"]) {
  expectValidationError(() => validateCode(short), "invalid_length");
  assert.throws(
    () => validateCode(short),
    (error) =>
      error.message ===
      `handyid: invalid length bounds: length ${short.length} is outside the allowed range 4..12`,
  );
  assert.equal(validCode(short), false);
}
for (const long of ["y4PRy4PRy4PRy", "y4PR".repeat(4)]) {
  expectValidationError(() => validateCode(long), "invalid_length", "4..12");
  assert.equal(validCode(long), false);
}

// Alphabet and case failures.
for (const [bad, position] of [
  ["Y4PR", 1],
  ["y4pr", 3],
  ["x4PR", 1],
  [" y4PR", 1],
  ["y4P ", 4],
  ["y4P!", 4],
]) {
  assert.throws(
    () => validateCode(bad),
    (error) => {
      assert.ok(error instanceof ValidationError);
      assert.equal(error.code, "invalid_character");
      assert.equal(error.valid, false);
      assert.equal(error.position, position);
      assert.equal(error.allowedAlphabet, ALPHABET);
      assert.equal(error.character, bad[position - 1]);
      assert.equal(
        error.message,
        `handyid: invalid character: character '${bad[position - 1]}' at position ${position} is not in the allowed alphabet ${ALPHABET}`,
      );
      assert.equal(error.result.valid, false);
      assert.equal(error.result.code, bad);
      return true;
    },
  );
  assert.equal(validCode(bad), false);
}
assert.throws(
  () => validateCode("Y4PR"),
  (error) => error.message.includes("is not in the allowed alphabet " + ALPHABET),
);

// 0x7f is escaped like Go's %q (not emitted raw).
assert.throws(
  () => validateCode("y4P\x7f"),
  (error) =>
    error instanceof ValidationError &&
    error.code === "invalid_character" &&
    error.position === 4 &&
    error.message ===
      `handyid: invalid character: character '\\x7f' at position 4 is not in the allowed alphabet ${ALPHABET}`,
);
assert.throws(
  () => validateCode("y4P\x00"),
  (error) =>
    error.code === "invalid_character" &&
    error.message.includes("character '\\x00' at position 4"),
);

// The validator never trims implicitly.
assert.equal(normalizeCode("  y4PR \n"), "y4PR");
assert.equal(validCode("  y4PR \n"), false);

// Normalized entry points trim with normalizeCode before validating.
assert.deepEqual(validateCodeNormalized("  y4PR \n"), validateCode("y4PR"));
assert.deepEqual(validateCodeNormalized("\ty4PR\u00a0"), validateCode("y4PR"));
assert.equal(validateCodeNormalized("  y4PR\n", { minLength: 4, maxLength: 4 }).valid, true);
assert.equal(validCodeNormalized("  y4PR \n"), true);
assert.equal(validCodeNormalized("  Y4PR \n"), false);
assert.equal(validCodeNormalized("\uFEFFy4PR"), false, "U+FEFF is not trimmed");
assert.equal(validCodeNormalized(""), false);
assert.equal(validCodeNormalized("  \t\n "), false);
assert.equal(validCodeNormalized("  y4PR ", { minLength: 5, maxLength: 12 }), false);
assert.throws(
  () => validCodeNormalized("  y4PR ", { unexpectedOption: true }),
  (error) => error.code === "unsupported_lite_option",
);

// UTF-8 length/position and non-ASCII characters match the WASM binding.
expectValidationError(() => validateCode("é"), "invalid_length", "length 2");
expectValidationError(() => validateCode("y4Pé"), "invalid_character", "position 4");
expectValidationError(() => validateCode("y4P😀"), "invalid_character", "position 4");

// Detailed ValidationError fields mirror Go CodeError: character is the raw
// offending byte, characterRune is the decoded Unicode character, and
// minLength/maxLength (and checksumVersion for checksum errors) are exposed.
assert.throws(
  () => validateCode("éabc"),
  (error) => {
    assert.ok(error instanceof ValidationError);
    assert.equal(error.code, "invalid_character");
    assert.equal(error.position, 1);
    assert.equal(error.character, "Ã");
    assert.equal(error.characterRune, "é");
    assert.equal(error.minLength, MIN_LENGTH);
    assert.equal(error.maxLength, MAX_LENGTH);
    assert.equal(error.allowedAlphabet, ALPHABET);
    assert.equal(error.details.character, "Ã");
    assert.equal(error.details.characterRune, "é");
    assert.equal(error.details.minLength, 4);
    assert.equal(error.details.maxLength, 12);
    return true;
  },
);
assert.throws(
  () => validateCode("y4P😀"),
  (error) => {
    assert.equal(error.position, 4);
    assert.equal(error.character, "ð");
    assert.equal(error.characterRune, "😀");
    return true;
  },
);
assert.throws(
  () => validateCode("y4P"),
  (error) => {
    assert.equal(error.code, "invalid_length");
    assert.equal(error.minLength, MIN_LENGTH);
    assert.equal(error.maxLength, MAX_LENGTH);
    assert.equal(error.details.minLength, 4);
    assert.equal(error.details.maxLength, 12);
    return true;
  },
);
assert.throws(
  () => validateEnhancedCode("r4J"),
  (error) => {
    assert.equal(error.code, "invalid_length");
    assert.equal(error.minLength, ENHANCED_MIN_LENGTH);
    assert.equal(error.maxLength, ENHANCED_MAX_LENGTH);
    assert.equal(error.details.minLength, 4);
    assert.equal(error.details.maxLength, 16);
    return true;
  },
);
assert.throws(
  () => validateCode("y4PR", { checksum: true, minLength: 5, maxLength: 13 }),
  (error) => {
    assert.equal(error.code, "invalid_length");
    assert.equal(error.minLength, 5);
    assert.equal(error.maxLength, 13);
    return true;
  },
);
assert.throws(
  () => validateCode("43RD", { checksum: true }),
  (error) => {
    assert.equal(error.code, "checksum_mismatch");
    assert.equal(error.checksumVersion, CHECKSUM_VERSION);
    assert.equal(error.minLength, MIN_LENGTH);
    assert.equal(error.maxLength, MAX_LENGTH);
    assert.equal(error.details.checksumVersion, 1);
    return true;
  },
);

// Type errors and non-string tolerant boolean helpers.
assert.throws(() => validateCode(123), TypeError);
assert.throws(() => validateCode("y4PR", "bad"), TypeError);
assert.throws(() => validateCode("y4PR", []), TypeError);
assert.throws(() => validateCodeNormalized(null), TypeError);
assert.throws(() => validateEnhancedCode(undefined), TypeError);
assert.throws(() => validateEnhancedCodeNormalized(123), TypeError);
for (const nonString of [null, undefined, 123, 4.5, true, {}, [], Symbol("x"), () => {}]) {
  assert.equal(validCode(nonString), false);
  assert.equal(validCodeNormalized(nonString), false);
  assert.equal(validEnhancedCode(nonString), false);
  assert.equal(validEnhancedCodeNormalized(nonString), false);
}

// --- Checksum-only (version 1) ---

assert.deepEqual(validateCode("43Ra", { checksum: true }), {
  valid: true,
  code: "43Ra",
  data: "43R",
  checksum: "a",
  checksumOk: true,
  readabilityOk: true,
  length: 4,
  dataLength: 3,
  checksumVersion: 1,
});
assert.equal(validCode("43Ra", { checksum: true }), true);
assert.equal(validCode("43Ra", { checksum: true, checksumVersion: 0 }), true);
assert.equal(validCode("43Ra", { checksum: true, checksumVersion: 1 }), true);

assert.deepEqual(validateCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }), {
  valid: true,
  code: "y4PRf",
  data: "y4PR",
  checksum: "f",
  checksumOk: true,
  readabilityOk: true,
  length: 5,
  dataLength: 4,
  checksumVersion: 1,
});
assert.equal(validCode("y4PRf", { checksum: true }), true);
assert.equal(validCode("y4PRf", { checksum: true, minLength: 5, maxLength: 13 }), true);
assert.equal(validCode("43Ra", { checksum: true, minLength: 5, maxLength: 13 }), false);

// Checksum-only default total lengths are 4..12.
expectValidationError(
  () => validateCode("3Ra", { checksum: true }),
  "invalid_length",
  "4..12",
);
expectValidationError(
  () => validateCode("y4PRy4PRy4PRy", { checksum: true }),
  "invalid_length",
  "4..12",
);
assert.equal(validCode("y4PRy4PRy4PRy", { checksum: true }), false);
expectValidationError(
  () => validateCode("y4PR", { checksum: true, minLength: 5, maxLength: 13 }),
  "invalid_length",
);

// Single substitutions and adjacent transpositions are rejected.
for (const mutated of ["43RD", "53Ra", "43R4"]) {
  expectValidationError(
    () => validateCode(mutated, { checksum: true }),
    "checksum_mismatch",
    "handyid: checksum mismatch",
  );
  assert.equal(validCode(mutated, { checksum: true }), false);
}
for (const swapped of ["34Ra", "43aR", "4aR3"]) {
  expectValidationError(() => validateCode(swapped, { checksum: true }), "checksum_mismatch");
  assert.equal(validCode(swapped, { checksum: true }), false);
}

// Invalid characters are reported before checksum verification.
assert.throws(
  () => validateCode("43Rab", { checksum: true }),
  (error) => error.code === "invalid_character" && error.position === 5,
);
expectValidationError(
  () => validateCode("43R!", { checksum: true }),
  "invalid_character",
  "position 4",
);

// Unsupported checksum versions are configuration errors.
expectValidationError(
  () => validateCode("43Ra", { checksum: true, checksumVersion: 2 }),
  "unsupported_checksum_version",
  "handyid: unsupported checksum version: 2",
);
assert.throws(
  () => validCode("43Ra", { checksum: true, checksumVersion: 2 }),
  (error) => error.code === "unsupported_checksum_version",
);
assert.throws(
  () => validateCode("43Ra", { checksum: true, checksumVersion: "1" }),
  TypeError,
);

// --- Enhanced profile ---

for (const green of ["r4JF", "JD4H", "y4PR", "43Ra", "tyTe", "FHfF", "fPeh", "7a7P", "hnyH"]) {
  assert.equal(validEnhancedCode(green), true, green);
  const result = validateEnhancedCode(green);
  assert.equal(result.valid, true);
  assert.equal(result.checksumVersion, 1);
  assert.equal(result.checksumOk, true);
  assert.equal(result.dataLength, green.length - 1);
  assert.equal(result.length, green.length);
  assert.deepEqual(result, validateCode(green, { enhanced: true }));
}
assert.deepEqual(validateEnhancedCode("r4JF"), {
  valid: true,
  code: "r4JF",
  data: "r4J",
  checksum: "F",
  checksumOk: true,
  readabilityOk: true,
  length: 4,
  dataLength: 3,
  checksumVersion: 1,
});
assert.deepEqual(validateEnhancedCode("JD4H"), {
  valid: true,
  code: "JD4H",
  data: "JD4",
  checksum: "H",
  checksumOk: true,
  readabilityOk: true,
  length: 4,
  dataLength: 3,
  checksumVersion: 1,
});

// Checksum-valid codes with adjacent identical characters fail readability.
assert.equal(validEnhancedCode("3337"), false, "adjacent characters in data");
assert.equal(validEnhancedCode("D344"), false, "adjacent characters across the checksum boundary");
assert.equal(validEnhancedCode("ehHH"), false, "adjacent characters across the checksum boundary");
expectValidationError(
  () => validateCode("3337", { enhanced: true }),
  "readability_violation",
  "character '3' repeats more than 1 times consecutively",
);
assert.throws(
  () => validateEnhancedCode("3337"),
  (error) => {
    assert.ok(error instanceof ValidationError);
    assert.equal(error.code, "readability_violation");
    assert.equal(error.position, 2);
    assert.equal(error.character, "3");
    assert.equal(error.characterRune, "3");
    assert.equal(error.minLength, ENHANCED_MIN_LENGTH);
    assert.equal(error.maxLength, ENHANCED_MAX_LENGTH);
    assert.equal(error.details.position, 2);
    assert.equal(error.details.character, "3");
    assert.equal(error.details.characterRune, "3");
    assert.equal(error.details.minLength, 4);
    assert.equal(error.details.maxLength, 16);
    assert.equal("checksumVersion" in error.details, false);
    return true;
  },
);
expectValidationError(
  () => validateCode("D344", { enhanced: true }),
  "readability_violation",
  "character '4' repeats more than 1 times consecutively",
);
assert.equal(validateCode("3337", { checksum: true }).checksumOk, true);
assert.equal(validateCode("D344", { checksum: true }).checksumOk, true);

// Wrong checksum and wrong length.
assert.equal(validEnhancedCode("TTTT"), false);
expectValidationError(
  () => validateCode("TTTT", { enhanced: true }),
  "checksum_mismatch",
);
expectValidationError(
  () => validateCode("r4JD", { enhanced: true }),
  "checksum_mismatch",
);
assert.equal(validCode("r4JF", { enhanced: true, minLength: 4, maxLength: 4 }), true);
expectValidationError(
  () => validateCode("y4PRf", { enhanced: true, minLength: 4, maxLength: 4 }),
  "invalid_length",
);
expectValidationError(() => validateEnhancedCode("r4J"), "invalid_length", "4..16");
expectValidationError(
  () => validateEnhancedCode("y4PRy4PRy4PRy4PRy"),
  "invalid_length",
  "4..16",
);

// Normalized Enhanced entry points.
assert.deepEqual(validateEnhancedCodeNormalized(" \tr4JF\n"), validateEnhancedCode("r4JF"));
assert.equal(validEnhancedCodeNormalized("  r4JF\n"), true);
assert.equal(validEnhancedCodeNormalized(" \u00a0r4JF\u2003"), true);
assert.equal(validEnhancedCodeNormalized("  3337\n"), false);
assert.equal(validEnhancedCodeNormalized("\uFEFFr4JF"), false, "U+FEFF is not trimmed");
assert.equal(validEnhancedCodeNormalized("  r4JD  "), false);

// Enhanced option constraints.
expectValidationError(
  () => validateCode("r4JF", { enhanced: true, minLength: 1, maxLength: 16 }),
  "invalid_length",
  "enhanced total lengths must satisfy 2 <= min <= max <= 16 (got 1..16)",
);
expectValidationError(
  () => validateCode("r4JF", { enhanced: true, maxLength: 17 }),
  "invalid_length",
  "enhanced total lengths must satisfy 2 <= min <= max <= 16 (got 4..17)",
);
expectValidationError(
  () => validateCode("r4JF", { enhanced: true, readability: true, maxConsecutiveSame: 2 }),
  "invalid_enhanced_profile",
  "handyid: invalid enhanced profile settings: enhanced profile requires max_consecutive_same=1 (got 2)",
);
assert.equal(
  validCode("r4JF", { enhanced: true, readability: true, maxConsecutiveSame: 0 }),
  true,
);
assert.equal(
  validCode("r4JF", { enhanced: true, readability: true, maxConsecutiveSame: 1 }),
  true,
);
expectValidationError(
  () => validateCode("r4JF", { enhanced: true, checksum: true, checksumVersion: 2 }),
  "unsupported_checksum_version",
  "enhanced profile supports checksum version 2 only",
);
// Like the main JS binding, checksumVersion is ignored when checksum is not
// explicitly enabled.
assert.equal(validCode("r4JF", { enhanced: true, checksumVersion: 2 }), true);

// --- Readability consecutive-repeat rule ---

expectValidationError(
  () => validateCode("3444", { readability: true }),
  "readability_violation",
  "character '4' repeats more than 2 times consecutively",
);
assert.throws(
  () => validateCode("3444", { readability: true }),
  (error) => {
    assert.equal(error.result.readabilityOk, false);
    assert.equal(error.result.data, "3444");
    assert.equal(error.result.dataLength, 4);
    assert.equal(error.result.checksumVersion, 0);
    return true;
  },
);
assert.equal(validCode("3444", { readability: true }), false);
assert.equal(validCode("34444", { readability: true }), false);

// Default maxConsecutiveSame is 2 when readability is enabled; 0 selects 2.
assert.deepEqual(validateCode("y4PRR", { readability: true }), {
  valid: true,
  code: "y4PRR",
  data: "y4PRR",
  checksum: "",
  checksumOk: false,
  readabilityOk: true,
  length: 5,
  dataLength: 5,
  checksumVersion: 0,
});
assert.equal(validCode("y4PRR", { readability: true, maxConsecutiveSame: 0 }), true);
assert.equal(validCode("y4PRR", { readability: true, maxConsecutiveSame: 2 }), true);
assert.equal(validCode("y4PRR", { readability: true, maxConsecutiveSame: 1 }), false);

// Passing maxConsecutiveSame alone does not enable readability (matches the
// main binding's featureSettings).
assert.equal(validCode("y4PRR", { maxConsecutiveSame: 1 }), true);
assert.equal(validCode("y4PRRR", { maxConsecutiveSame: 0 }), true);
assert.equal(validCode("y4PRR", { maxConsecutiveSame: -1 }), true);
assert.deepEqual(validateCode("y4PRR", { maxConsecutiveSame: 1 }), {
  valid: true,
  code: "y4PRR",
  data: "",
  checksum: "",
  checksumOk: false,
  readabilityOk: true,
  length: 5,
  dataLength: 0,
  checksumVersion: 0,
});

// maxConsecutiveSame=1 forbids adjacent identical characters anywhere.
expectValidationError(
  () => validateCode("y4PRR", { readability: true, maxConsecutiveSame: 1 }),
  "readability_violation",
  "character 'R' repeats more than 1 times consecutively",
);

// Explicit readability: false disables the rule; all readability sub-options
// are ignored while readability is disabled (matching the main binding).
assert.equal(validCode("y4PRR", { readability: false, maxConsecutiveSame: 1 }), true);
assert.deepEqual(validateCode("y4PRR", { readability: false, maxConsecutiveSame: 1 }), {
  valid: true,
  code: "y4PRR",
  data: "",
  checksum: "",
  checksumOk: false,
  readabilityOk: true,
  length: 5,
  dataLength: 0,
  checksumVersion: 0,
});
for (const options of [
  { maxConsecutiveSame: 1 },
  { maxConsecutiveSame: -1 },
  { maxTotalOccurrencesPerCharacter: 2 },
  { maxTotalOccurrencesPerCharacter: -1 },
  { forbiddenPatterns: ["x"] },
  { forbiddenPatterns: "x" },
  { checkChecksumBoundary: true },
  { readability: false, maxTotalOccurrencesPerCharacter: 2 },
  { readability: false, forbiddenPatterns: ["x"] },
  { readability: false, maxConsecutiveSame: -1 },
  { readability: false, maxTotalOccurrencesPerCharacter: -1 },
  { readability: false, checkChecksumBoundary: true },
]) {
  assert.equal(validCode("y4PR", options), true, JSON.stringify(options));
  assert.equal(validateCode("y4PR", options).data, "", JSON.stringify(options));
}

// Higher limits allow up to N consecutive identical characters.
assert.equal(validCode("3444", { readability: true, maxConsecutiveSame: 3 }), true);
assert.equal(validCode("34444", { readability: true, maxConsecutiveSame: 3 }), false);

// With checksum enabled, readability covers the whole final ID including the
// checksum boundary. Default limit 2 allows two repeats; limit 1 rejects them.
assert.equal(validCode("D344", { checksum: true, readability: true }), true);
assert.equal(validCode("D344", { checksum: true, readability: true, maxConsecutiveSame: 1 }), false);
expectValidationError(
  () => validateCode("D344", { checksum: true, readability: true, maxConsecutiveSame: 1 }),
  "readability_violation",
  "character '4' repeats more than 1 times consecutively",
);
assert.equal(validCode("3337", { checksum: true, readability: true, maxConsecutiveSame: 1 }), false);
assert.equal(validCode("ehHH", { checksum: true, readability: true, maxConsecutiveSame: 1 }), false);
assert.equal(validCode("y4PR", { checksum: true, readability: true, maxConsecutiveSame: 1 }), true);

// Invalid readability configuration.
expectValidationError(
  () => validateCode("y4PR", { readability: true, maxConsecutiveSame: -1 }),
  "invalid_readability",
  "max_consecutive_same must be >= 1 (got -1)",
);
assert.throws(
  () => validateCode("y4PR", { readability: true, maxConsecutiveSame: 1.5 }),
  TypeError,
);
assert.throws(
  () => validCode("y4PR", { readability: true, maxConsecutiveSame: -1 }),
  (error) => error.code === "invalid_readability",
);

// --- Configuration bounds and validCode throwing contract ---

const configCases = [
  [{ minLength: 10, maxLength: 5 }, "invalid_length", "lengths must satisfy 1 <= min <= max <= 32 (got 10..5)"],
  [{ minLength: 33 }, "invalid_length", "lengths must satisfy 1 <= min <= max <= 32 (got 33..12)"],
  [{ minLength: -1 }, "invalid_length", "lengths must satisfy 1 <= min <= max <= 32 (got -1..12)"],
  [{ minLength: 1, maxLength: 12 }, undefined, undefined],
  [{ minLength: 0, maxLength: 0 }, undefined, undefined],
  [{ checksum: true, minLength: 1, maxLength: 12 }, "invalid_length", "checksum-enabled IDs need min length >= 2"],
];
for (const [options, code, messagePart] of configCases) {
  if (code === undefined) {
    assert.equal(validCode("y4PR", options), true, JSON.stringify(options));
    assert.equal(validateCode("y4PR", options).valid, true);
  } else {
    expectValidationError(() => validateCode("y4PR", options), code, messagePart);
    assert.throws(
      () => validCode("y4PR", options),
      (error) => error instanceof ValidationError && error.code === code && error.message.includes(messagePart),
    );
  }
}
assert.equal(validCode("y4PR", { minLength: 1, maxLength: 12 }), true);
assert.throws(() => validateCode("y4PR", { minLength: "4" }), TypeError);
assert.throws(() => validateCode("y4PR", { maxLength: 1e20 }), RangeError);

// --- Unsupported options are rejected explicitly ---

const unsupportedCases = [
  [{ alphabet: "0123456789ABCDEF" }, "custom alphabets"],
  [{ alphabet: "3457DFHJPRTaefhjnrtz" }, "custom alphabets"],
  [{ cryptographic: true }, "cryptographic mode"],
  [{ signature: { enabled: true } }, 'option "signature"'],
  [{ producerSignature: true }, 'option "producerSignature"'],
  [{ readability: true, maxTotalOccurrencesPerCharacter: 2 }, "maxTotalOccurrencesPerCharacter"],
  [{ readability: true, maxTotalOccurrencesPerCharacter: 1 }, "maxTotalOccurrencesPerCharacter"],
  [{ readability: true, forbiddenPatterns: ["FFF"] }, "forbiddenPatterns"],
  [{ readability: true, forbiddenPatterns: [""] }, "forbiddenPatterns"],
  [{ readability: true, checkChecksumBoundary: true }, "checkChecksumBoundary"],
  [{ maxOccurrences: 2 }, 'option "maxOccurrences"'],
  [{ unexpectedOption: true }, 'option "unexpectedOption"'],
];
for (const [options, messagePart] of unsupportedCases) {
  assert.throws(
    () => validateCode("y4PR", options),
    (error) => {
      assert.ok(error instanceof ValidationError);
      assert.equal(error.code, "unsupported_lite_option");
      assert.equal(error.valid, false);
      assert.equal(error.message.includes(messagePart), true, error.message);
      return true;
    },
    JSON.stringify(options),
  );
  assert.throws(
    () => validCode("y4PR", options),
    (error) => error.code === "unsupported_lite_option",
    `validCode must throw for ${JSON.stringify(options)}`,
  );
}

// No-op / default values are accepted.
assert.equal(validCode("y4PR", { alphabet: "" }), true);
assert.equal(validCode("y4PR", { alphabet: ALPHABET }), true);
assert.equal(validCode("y4PR", { cryptographic: false }), true);
assert.equal(validCode("y4PR", { checkChecksumBoundary: false }), true);
assert.equal(validCode("y4PR", { maxTotalOccurrencesPerCharacter: 0 }), true);
assert.equal(validCode("y4PR", { forbiddenPatterns: [] }), true);
assert.equal(validCode("y4PR", null), true);
assert.throws(() => validateCode("y4PR", { alphabet: 42 }), TypeError);
assert.throws(() => validateCode("y4PR", { readability: true, forbiddenPatterns: "FFF" }), TypeError);
assert.throws(
  () => validateCode("y4PR", { readability: true, maxTotalOccurrencesPerCharacter: "2" }),
  TypeError,
);
expectValidationError(
  () => validateCode("y4PR", { readability: true, maxTotalOccurrencesPerCharacter: -1 }),
  "invalid_readability",
  "max_total_occurrences_per_character must be >= 0 (got -1)",
);
assert.equal(validCode("y4PR", { readability: true, maxTotalOccurrencesPerCharacter: 0 }), true);
assert.equal(validCode("y4PR", { readability: true, forbiddenPatterns: [] }), true);
assert.equal(validCode("y4PR", { readability: true, checkChecksumBoundary: false }), true);
assert.equal(validateCode("y4PR", { readability: true, maxTotalOccurrencesPerCharacter: 0 }).data, "y4PR");

// --- Parity with the main WebAssembly binding ---

const wasmPath = new URL("../../dist/wasm/handyid-js.wasm", import.meta.url);
if (!existsSync(wasmPath)) {
  console.log("dist/wasm/handyid-js.wasm not found; skipping WASM parity and generatePlainSeed tests");
} else {
const handyid = await loadHandyID();

const parityCases = [];
const basicOptions = [undefined, { minLength: 1, maxLength: 12 }, { minLength: 5, maxLength: 13 }];
for (const code of [
  "y4PR",
  "y4PRf",
  "fnDTfahh3TRy",
  "",
  "y4P",
  "y4PRy4PRy4PRy",
  "Y4PR",
  "y4pr",
  " y4PR",
  "y4Pé",
  "y4P😀",
  "y4P\x7f",
  "y4P\x00",
  "y4P\x1f",
]) {
  for (const options of basicOptions) parityCases.push([code, options]);
}
for (const code of ["43Ra", "43RD", "53Ra", "34Ra", "43aR", "43R4", "D344", "3337", "ehHH", "y4PRf", "43Rab", "3Ra", "43R!"]) {
  parityCases.push([code, { checksum: true }]);
  parityCases.push([code, { checksum: true, minLength: 5, maxLength: 13 }]);
  parityCases.push([code, { checksum: true, checksumVersion: 0 }]);
}
for (const code of [
  "r4JF",
  "JD4H",
  "y4PR",
  "43Ra",
  "tyTe",
  "FHfF",
  "fPeh",
  "7a7P",
  "hnyH",
  "3337",
  "D344",
  "ehHH",
  "TTTT",
  "r4JD",
  "r4J",
  "y4PRf",
  "y4PRy4PRy4PRy4PRy",
]) {
  parityCases.push([code, { enhanced: true }]);
  parityCases.push([code, { enhanced: true, minLength: 4, maxLength: 4 }]);
  parityCases.push([code, { enhanced: true, minLength: 2, maxLength: 16 }]);
}
for (const code of ["3444", "34444", "y4PRR", "y4PR", "D344", "3337", "ehHH", "y4PRy4PRy4PR", "y4PRy4PRy4PRy"]) {
  parityCases.push([code, { readability: true }]);
  parityCases.push([code, { readability: true, maxConsecutiveSame: 0 }]);
  parityCases.push([code, { readability: true, maxConsecutiveSame: 1 }]);
  parityCases.push([code, { readability: true, maxConsecutiveSame: 3 }]);
  parityCases.push([code, { readability: true, maxConsecutiveSame: 2, minLength: 2, maxLength: 5 }]);
  parityCases.push([code, { checksum: true, readability: true }]);
  parityCases.push([code, { checksum: true, readability: true, maxConsecutiveSame: 1 }]);
  parityCases.push([code, { checksum: true, readability: true, maxConsecutiveSame: 0 }]);
}
// Readability sub-options alone and while readability is disabled are ignored
// by both the lite validator and the main binding.
for (const [code, options] of [
  ["y4PRR", { maxConsecutiveSame: 1 }],
  ["y4PRRR", { maxConsecutiveSame: 0 }],
  ["y4PR", { maxConsecutiveSame: -1 }],
  ["y4PR", { maxTotalOccurrencesPerCharacter: 2 }],
  ["y4PR", { maxTotalOccurrencesPerCharacter: -1 }],
  ["y4PR", { forbiddenPatterns: ["x"] }],
  ["y4PRR", { readability: false, maxConsecutiveSame: 1 }],
  ["y4PR", { readability: false, maxTotalOccurrencesPerCharacter: 2 }],
  ["y4PR", { readability: false, maxTotalOccurrencesPerCharacter: -1 }],
  ["y4PR", { readability: false, forbiddenPatterns: ["x"] }],
  ["y4PR", { readability: false, maxConsecutiveSame: -1 }],
  ["y4PR", { readability: false, checkChecksumBoundary: true }],
]) {
  parityCases.push([code, options]);
}
const parityConfigErrors = [
  { minLength: 10, maxLength: 5 },
  { minLength: 33 },
  { minLength: -1 },
  { enhanced: true, minLength: 1, maxLength: 16 },
  { enhanced: true, maxLength: 17 },
  { enhanced: true, minLength: 2, maxLength: 3 },
  { enhanced: true, readability: true, maxConsecutiveSame: 2 },
  { enhanced: true, checksum: true, checksumVersion: 2 },
  { enhanced: true, checksumVersion: 2 },
  { checksum: true, checksumVersion: 2 },
  { checksum: true, checksumVersion: -1 },
  { checksum: true, minLength: 1, maxLength: 12 },
  { checksum: true, minLength: 1, maxLength: 12, checksumVersion: 2 },
  { readability: true, maxConsecutiveSame: -1 },
];
for (const options of parityConfigErrors) {
  parityCases.push(["y4PR", options]);
}

function runBinding(code, options, isLite) {
  try {
    const result = isLite
      ? validateCode(code, options)
      : handyid.validateCode(code, undefined, options);
    return { ok: true, result };
  } catch (error) {
    return { ok: false, error };
  }
}

for (const [code, options] of parityCases) {
  const lite = runBinding(code, options, true);
  const wasm = runBinding(code, options, false);
  assert.equal(
    lite.ok,
    wasm.ok,
    `lite/wasm acceptance mismatch for ${JSON.stringify(code)} with ${JSON.stringify(options)}`,
  );
  if (lite.ok) {
    assert.deepEqual(lite.result, wasm.result, JSON.stringify(code) + " " + JSON.stringify(options));
  } else {
    assert.equal(
      lite.error.code,
      wasm.error.code,
      `error code mismatch for ${JSON.stringify(code)} with ${JSON.stringify(options)}: ${lite.error.message} vs ${wasm.error.message}`,
    );
    assert.equal(
      lite.error.message,
      wasm.error.message,
      `error message mismatch for ${JSON.stringify(code)} with ${JSON.stringify(options)}`,
    );
  }
}

// The lite validator agrees with WASM-generated Enhanced and checksum codes.
for (let slot = 1; slot <= 25; slot++) {
  const enhancedCode = handyid.encodeWithFeatures("lite-parity-seed", slot, undefined, { enhanced: true });
  assert.equal(validEnhancedCode(enhancedCode), true, enhancedCode);
  assert.deepEqual(validateEnhancedCode(enhancedCode), handyid.validateCode(enhancedCode, undefined, { enhanced: true }));

  const checksumCode = handyid.encodeWithFeatures("lite-parity-seed", slot, undefined, { checksum: true });
  assert.equal(validCode(checksumCode, { checksum: true }), true, checksumCode);
  assert.deepEqual(
    validateCode(checksumCode, { checksum: true }),
    handyid.validateCode(checksumCode, undefined, { checksum: true }),
  );
}

// --- generatePlainSeed on the main binding ---

const seed = handyid.generatePlainSeed();
assert.equal(typeof seed, "string");
assert.match(seed, /^[0-9a-f]{32}$/);
const seedAgain = handyid.generatePlainSeed();
assert.match(seedAgain, /^[0-9a-f]{32}$/);
assert.notEqual(seed, seedAgain);
// A plain seed is usable as a Basic seed.
assert.equal(handyid.decode(seed, handyid.encode(seed, 1n)), 1n);

// Missing Web Crypto produces runtime_error.
{
  const descriptor = Object.getOwnPropertyDescriptor(globalThis, "crypto");
  let stubbed = false;
  try {
    Object.defineProperty(globalThis, "crypto", {
      value: undefined,
      configurable: true,
      writable: true,
    });
    stubbed = true;
  } catch {
    stubbed = false;
  }
  if (stubbed) {
    try {
      assert.throws(
        () => handyid.generatePlainSeed(),
        (error) => error instanceof HandyIDError && error.code === "runtime_error",
      );
    } finally {
      if (descriptor) {
        Object.defineProperty(globalThis, "crypto", descriptor);
      } else {
        delete globalThis.crypto;
      }
    }
  }
  assert.match(handyid.generatePlainSeed(), /^[0-9a-f]{32}$/);
}
}

console.log("handyid/validate lite tests passed");
