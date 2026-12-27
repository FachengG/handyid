// Cross-check the JavaScript WebAssembly binding against the frozen vectors.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

import { HandyIDError, loadHandyID } from "./handyid.mjs";

const root = new URL("../../", import.meta.url);
const vectors = JSON.parse(await readFile(new URL("testdata/format_v1_vectors.json", root), "utf8"));
const wasmBytes = await readFile(new URL("dist/wasm/handyid-js.wasm", root));
const handyid = await loadHandyID({ wasmBytes });

assert.equal(handyid.constants.formatVersion, 1);
assert.equal(handyid.constants.minLength, 4);
assert.equal(handyid.constants.maxLength, 12);
assert.equal(handyid.constants.baseAlphabet, "3457DFHJPRTaefhjnrty");
assert.equal(handyid.constants.totalSlots, 4311578947360000n);
assert.equal(handyid.constants.totalSlots, BigInt(vectors.total_slots));

for (const vector of vectors.vectors) {
  const { seed } = vector;
  assert.equal(handyid.alphabet(seed), vector.alphabet, vector.name);
  for (const entry of vector.slots) {
    const slot = BigInt(entry.slot);
    assert.equal(handyid.encode(seed, slot), entry.code, `${vector.name} ${slot}`);
    assert.equal(handyid.encode(seed, entry.slot), entry.code, "string slot must work");
    if (slot <= BigInt(Number.MAX_SAFE_INTEGER)) {
      assert.equal(handyid.encode(seed, Number(slot)), entry.code, "safe number slot must work");
    }
    assert.equal(handyid.decode(seed, entry.code), slot);
    assert.equal(handyid.valid(seed, entry.code), true);
    assert.deepEqual(handyid.validate(seed, entry.code), {
      code: entry.code,
      slot,
      valid: true,
    });
    assert.deepEqual(handyid.validate(seed, ` \t${entry.code}\n`, { trim: true }), {
      code: entry.code,
      slot,
      valid: true,
    });
    assert.equal(handyid.valid(seed, ` ${entry.code} `), false);
    assert.equal(handyid.valid(seed, ` ${entry.code} `, { trim: true }), true);
  }
}

// Slots above Number.MAX_SAFE_INTEGER must be rejected as numbers but work as
// BigInt/string, proving no precision loss.
assert.throws(() => handyid.encode("handyid-format-v1-vector-seed", Number.MAX_SAFE_INTEGER + 1), RangeError);
assert.equal(
  handyid.encode("handyid-format-v1-vector-seed", 4311578947360000n),
  "fnDTfahh3TRy",
);
assert.equal(
  handyid.decode("handyid-format-v1-vector-seed", "fnDTfahh3TRy"),
  4311578947360000n,
);

// Error mapping.
assert.throws(
  () => handyid.alphabet("   "),
  (error) => error instanceof HandyIDError && error.code === "invalid_seed",
);
assert.throws(
  () => handyid.encode("error-test-seed", 0n),
  (error) => error instanceof HandyIDError && error.code === "exhausted",
);
assert.throws(
  () => handyid.encode("error-test-seed", 4311578947360001n),
  (error) => error instanceof HandyIDError && error.code === "exhausted",
);
for (const bad of ["", "abc", "abcde!", "579d", " 579D", "579D ", "0000", "7".repeat(13)]) {
  assert.throws(
    () => handyid.decode("error-test-seed", bad),
    (error) => error instanceof HandyIDError && error.code === "invalid_code",
    `expected invalid_code for ${JSON.stringify(bad)}`,
  );
  assert.equal(handyid.valid("error-test-seed", bad), false);
}
assert.throws(
  () => handyid.decode("error-test-seed", "579d"),
  (error) =>
    error instanceof HandyIDError &&
    error.code === "invalid_code" &&
    error.message.includes("3457DFHJPRTaefhjnrty"),
);

assert.equal(handyid.normalize(" 579D\n"), "579D");
assert.equal(handyid.normalize("\t579d  "), "579d");

// Custom alphabets keep recoverability and computed capacity.
const customAlphabet = "0123456789ABCDEF";
const customShuffled = handyid.alphabet("42", customAlphabet);
assert.notEqual(customShuffled, customAlphabet);
assert.equal([...customShuffled].sort().join(""), [...customAlphabet].sort().join(""));
const customCode = handyid.encode("42", 42, customAlphabet);
assert.equal([...customCode].every((ch) => customAlphabet.includes(ch)), true);
assert.equal(handyid.decode("42", customCode, customAlphabet), 42n);
assert.equal(handyid.valid("42", customCode, { alphabet: customAlphabet }), true);
assert.deepEqual(handyid.validate("42", ` ${customCode} `, { trim: true, alphabet: customAlphabet }), {
  code: customCode,
  slot: 42n,
  valid: true,
});
assert.equal(handyid.valid("42", "0101", { alphabet: "01" }), true);
assert.equal(handyid.decode("42", handyid.encode("42", 42, "01"), "01"), 42n);
assert.equal(handyid.valid("42", handyid.encode("42", 42, "01")), false);

for (const badAlphabet of ["a", "aab", "AB CD", "ABé", Array.from({ length: 38 }, (_, i) => String.fromCharCode(0x21 + i)).join("")]) {
  assert.throws(
    () => handyid.encode("42", 1, badAlphabet),
    (error) => error instanceof HandyIDError && error.code === "invalid_alphabet",
    `expected invalid_alphabet for ${JSON.stringify(badAlphabet)}`,
  );
}

// Custom length bounds.
const shortCode = handyid.encode("42", 1, undefined, { minLength: 2, maxLength: 4 });
assert.equal(shortCode.length, 2);
assert.equal(handyid.decode("42", shortCode, undefined, { minLength: 2, maxLength: 4 }), 1n);
assert.equal(handyid.valid("42", shortCode, { minLength: 2, maxLength: 4 }), true);
assert.deepEqual(handyid.validate("42", ` ${shortCode} `, { trim: true, minLength: 2, maxLength: 4 }), {
  code: shortCode,
  slot: 1n,
  valid: true,
});
assert.equal(handyid.totalSlots(undefined, { minLength: 2, maxLength: 4 }), 168400n);
assert.equal(handyid.totalSlots(customAlphabet, { minLength: 2, maxLength: 4 }), 69888n);
assert.equal(handyid.valid("42", shortCode), false);
assert.throws(
  () => handyid.decode("42", shortCode),
  (error) =>
    error instanceof HandyIDError &&
    error.code === "invalid_code" &&
    error.message.includes("4..12"),
);
assert.throws(
  () => handyid.encode("42", 1, undefined, { minLength: 5, maxLength: 3 }),
  (error) => error instanceof HandyIDError && error.code === "invalid_length",
);
assert.throws(
  () => handyid.encode("42", 1, undefined, { minLength: 4, maxLength: 15 }),
  (error) => error instanceof HandyIDError && error.code === "invalid_length",
);
const hexShort = handyid.encode("42", 42, customAlphabet, { minLength: 2, maxLength: 4 });
assert.equal(handyid.decode("42", hexShort, customAlphabet, { minLength: 2, maxLength: 4 }), 42n);
assert.throws(
  () => handyid.decode("42", "GG", customAlphabet, { minLength: 2, maxLength: 4 }),
  (error) =>
    error instanceof HandyIDError &&
    error.code === "invalid_code" &&
    error.message.includes("2..4") &&
    error.message.includes(customAlphabet),
);

// Optional features (all disabled by default).
assert.equal(handyid.capacityForOptions(), 4311578947360000n);
assert.equal(handyid.capacityForOptions(undefined, { checksum: true }), 215578947368000n);
assert.equal(handyid.capacityForOptions(undefined, { enhanced: true }), 16024522975128986079n);
const checksumCode = handyid.encodeWithFeatures("42", 42n, undefined, { checksum: true });
assert.equal(checksumCode.length, 4);
assert.equal(handyid.decodeWithFeatures("42", checksumCode, undefined, { checksum: true }), 42n);
assert.equal(handyid.validateChecksum(checksumCode, undefined, { checksum: true }).checksumOk, true);
const mutatedChecksum = (checksumCode[0] !== "3" ? "3" : "4") + checksumCode.slice(1);
assert.equal(handyid.validCode(mutatedChecksum, undefined, { checksum: true }), false);
assert.throws(
  () => handyid.decodeWithFeatures("42", mutatedChecksum, undefined, { checksum: true }),
  (error) => error instanceof HandyIDError && error.code === "checksum_mismatch",
);
const enhancedCode = handyid.encodeWithFeatures("enhanced-legacy", 42n, undefined, { enhanced: true });
for (let i = 0; i + 1 < enhancedCode.length; i++) {
  assert.notEqual(enhancedCode[i], enhancedCode[i + 1]);
}
assert.equal(handyid.decodeWithFeatures("enhanced-legacy", enhancedCode, undefined, { enhanced: true }), 42n);
const suggestions = handyid.suggestCorrections(mutatedChecksum, undefined, { checksum: true });
assert.equal(suggestions.input, mutatedChecksum);
assert.equal(suggestions.checksum_validated, true);

// Structured Seed: 128-bit master seed, HKDF-derived encoding, full recovery.
const structuredSeed = handyid.structureSeed("0123456789abcdef", undefined, { enhanced: true });
const seedParts = structuredSeed.split(".");
assert.equal(seedParts.length, 4);
assert.equal(seedParts[1], "HIDSEED1");
assert.equal(seedParts[0].length, 32);
assert.equal(seedParts[3].length, 64);
const seededCode = handyid.seedEncode(structuredSeed, 42n);
assert.equal(handyid.seedDecode(structuredSeed, seededCode), 42n);
assert.equal(handyid.seedValidate(structuredSeed, seededCode), true);
const inspection = handyid.inspectSeed(structuredSeed);
assert.equal(inspection.kind, "structured");
assert.equal(inspection.hash_valid, true);
assert.equal(inspection.profile, "enhanced");
assert.equal(structuredSeed.includes("0123456789abcdef"), false);

const keys = handyid.seedKeygen();
const signedSeed = handyid.seedSign(structuredSeed, keys.private_key, "js-key");
assert.equal(signedSeed.split(".").length, 5);
const signature = handyid.seedVerify(signedSeed, keys.public_key);
assert.equal(signature.state, "valid");
assert.equal(signature.verified, true);
assert.equal(handyid.seedVerify(signedSeed).state, "signed_not_verified");
const otherKeys = handyid.seedKeygen();
assert.equal(handyid.seedVerify(signedSeed, otherKeys.public_key).state, "invalid");
assert.equal(handyid.seedRemoveSignature(signedSeed).seed, structuredSeed);
// Signing never changes generated IDs.
assert.equal(handyid.seedEncode(signedSeed, 42n), seededCode);

// Cryptographic mode (requires a high-entropy Structured Seed).
const cryptoVectors = JSON.parse(
  await readFile(new URL("testdata/cryptographic_v1_vectors.json", root), "utf8"),
);
for (const vector of cryptoVectors.vectors) {
  const options = { cryptographic: true };
  if (vector.enhanced) options.enhanced = true;
  if (vector.checksum) options.checksum = true;
  if (vector.readability) {
    options.readability = true;
    options.maxConsecutiveSame = vector.readability_max_consecutive_same;
  }
  const cryptoSeed = handyid.structureSeed(
    vector.master_seed_hex,
    vector.alphabet || undefined,
    {
      minLength: vector.min_length,
      maxLength: vector.max_length,
      ...options,
    },
  );
  assert.equal(handyid.inspectSeed(cryptoSeed).configuration.features.cryptographic.suite, "ff1-cyclewalk-v1");
  const generator = handyid.alphabetWithFeatures(cryptoSeed, vector.alphabet || undefined, {
    minLength: vector.min_length,
    maxLength: vector.max_length,
    ...options,
  });
  assert.equal(typeof generator, "string");
  for (const entry of vector.slots) {
    const slot = BigInt(entry.slot);
    if (slot > 9223372036854775807n) continue;
    assert.equal(handyid.seedEncode(cryptoSeed, slot), entry.code);
    assert.equal(handyid.seedDecode(cryptoSeed, entry.code), slot);
  }
}
assert.throws(
  () => handyid.encodeWithFeatures("legacy-seed", 1n, undefined, { cryptographic: true }),
  (error) => error instanceof HandyIDError && error.code === "cryptographic_seed_required",
);
assert.throws(
  () => handyid.capacityForOptions(undefined, { cryptographic: true, minLength: 4, maxLength: 4 }),
  (error) => error instanceof HandyIDError && error.code === "cryptographic_domain",
);

console.log("javascript wasm bindings: ok");
