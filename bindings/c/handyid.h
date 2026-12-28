/*
 * handyid C ABI (single format v1 with optional features).
 *
 * All input strings are NUL-terminated UTF-8 (codes are ASCII). Output buffers
 * are caller-provided; the library never returns memory that must be freed and
 * retains no Go pointers across calls. Every function is stateless and safe to
 * call concurrently from multiple threads.
 *
 * Optional features are disabled by default. They are enabled through a JSON
 * settings document passed to the *_with_features functions:
 *
 *   {
 *     "enhanced":    false,
 *     "checksum":    {"enabled": true, "version": 1},
 *     "readability": {
 *       "enabled": true,
 *       "max_consecutive_same": 2,
 *       "max_total_occurrences_per_character": 0,
 *       "forbidden_patterns": ["RRR"],
 *       "check_checksum_boundary": false
 *     }
 *   }
 *
 * An empty or NULL settings document disables all features and reproduces the
 * original format v1 behavior and Golden Vectors. When checksum is enabled,
 * min_length/max_length are TOTAL code lengths including the checksum
 * character. Unknown JSON fields are ignored for forward compatibility.
 *
 * Status codes:
 *   HANDYID_OK                               0  success
 *   HANDYID_ERR_INVALID_SEED                -1  seed is NULL, empty, or whitespace-only
 *   HANDYID_ERR_EXHAUSTED                   -2  slot outside capacity
 *   HANDYID_ERR_INVALID_CODE                -3  code/input length or alphabet is invalid
 *   HANDYID_ERR_BUFFER_TOO_SMALL            -4  output buffer is NULL or too short
 *   HANDYID_ERR_INTERNAL                    -5  unexpected internal error
 *   HANDYID_ERR_INVALID_ALPHABET            -6  custom alphabet is invalid
 *   HANDYID_ERR_INVALID_LENGTH              -7  length bounds are invalid
 *   HANDYID_ERR_CHECKSUM_MISMATCH           -8  checksum mismatch
 *   HANDYID_ERR_INVALID_CHARACTER           -9  character outside the alphabet
 *   HANDYID_ERR_UNSUPPORTED_CHECKSUM_BASE  -11  checksum supports alphabet size 20
 *   HANDYID_ERR_UNSUPPORTED_CHECKSUM_VERSION -12 unknown checksum version
 *   HANDYID_ERR_UNKNOWN_FORMAT_VERSION     -13  profile format_version is not 1
 *   HANDYID_ERR_PROFILE_REQUIRED           -14  key ID is required
 *   HANDYID_ERR_UNKNOWN_KEY_ID             -15  key ID not found
 *   HANDYID_ERR_INVALID_PROFILE            -16  malformed/inconsistent profile
 *   HANDYID_ERR_READABILITY_VIOLATION      -17  readability rule violated
 *   HANDYID_ERR_INVALID_READABILITY        -18  invalid readability settings
 *   HANDYID_ERR_READABILITY_CAPACITY       -19  readability leaves zero capacity
 *   HANDYID_ERR_CHECKSUM_NOT_ENABLED       -20  checksum requested but disabled
 *   HANDYID_ERR_INVALID_STRUCTURED_SEED    -21  malformed Structured Seed
 *   HANDYID_ERR_UNSUPPORTED_SEED_VERSION   -22  unsupported Structured Seed version
 *   HANDYID_ERR_UNSUPPORTED_ENCODING_ALGORITHM -23 unknown encoding algorithm
 *   HANDYID_ERR_STRUCTURED_SEED_HASH_MISMATCH -24 SHA-256 integrity mismatch
 *   HANDYID_ERR_UNSUPPORTED_SEED_CONFIG_FIELD -25 unknown seed config field
 *   HANDYID_ERR_STRUCTURED_SEED_OPTIONS_CONFLICT -26 explicit options conflict with seed
 *   HANDYID_ERR_INVALID_ENHANCED_PROFILE   -27  contradictory Enhanced settings
 *   HANDYID_ERR_INVALID_MASTER_SEED        -28  Master Seed is not 128 bits
 *   HANDYID_ERR_SIGNATURE_VERIFICATION_FAILED -29 Ed25519 signature invalid
 *   HANDYID_ERR_TRUSTED_PUBLIC_KEY_REQUIRED -30 trusted public key needed
 *   HANDYID_ERR_INVALID_PRIVATE_KEY        -31 invalid Ed25519 private key
 *   HANDYID_ERR_INVALID_PUBLIC_KEY         -32 invalid Ed25519 public key
 *   HANDYID_ERR_UNSUPPORTED_SIGNATURE_ALGORITHM -33 unknown signature algorithm
 *   HANDYID_ERR_UNSUPPORTED_SIGNATURE_VERSION -34 unknown signature version
 *   HANDYID_ERR_MALFORMED_SIGNATURE_BLOCK  -35 malformed signature block
 *   HANDYID_ERR_CAPACITY_OVERFLOW          -36 capacity exceeds 2^127-1
 *   HANDYID_ERR_CRYPTOGRAPHIC_SEED_REQUIRED -37 Cryptographic mode needs a high-entropy Structured Seed
 *   HANDYID_ERR_CRYPTOGRAPHIC_DOMAIN       -38 binary FF1 domain 2^n < 1,000,000
 *   HANDYID_ERR_UNSUPPORTED_CRYPTOGRAPHIC_SUITE -39 unknown cryptographic suite
 */
#ifndef HANDYID_H
#define HANDYID_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

#define HANDYID_OK 0
#define HANDYID_ERR_INVALID_SEED -1
#define HANDYID_ERR_EXHAUSTED -2
#define HANDYID_ERR_INVALID_CODE -3
#define HANDYID_ERR_BUFFER_TOO_SMALL -4
#define HANDYID_ERR_INTERNAL -5
#define HANDYID_ERR_INVALID_ALPHABET -6
#define HANDYID_ERR_INVALID_LENGTH -7
#define HANDYID_ERR_CHECKSUM_MISMATCH -8
#define HANDYID_ERR_INVALID_CHARACTER -9
#define HANDYID_ERR_UNSUPPORTED_CHECKSUM_BASE -11
#define HANDYID_ERR_UNSUPPORTED_CHECKSUM_VERSION -12
#define HANDYID_ERR_UNKNOWN_FORMAT_VERSION -13
#define HANDYID_ERR_PROFILE_REQUIRED -14
#define HANDYID_ERR_UNKNOWN_KEY_ID -15
#define HANDYID_ERR_INVALID_PROFILE -16
#define HANDYID_ERR_READABILITY_VIOLATION -17
#define HANDYID_ERR_INVALID_READABILITY -18
#define HANDYID_ERR_READABILITY_CAPACITY -19
#define HANDYID_ERR_CHECKSUM_NOT_ENABLED -20
#define HANDYID_ERR_INVALID_STRUCTURED_SEED -21
#define HANDYID_ERR_UNSUPPORTED_SEED_VERSION -22
#define HANDYID_ERR_UNSUPPORTED_ENCODING_ALGORITHM -23
#define HANDYID_ERR_STRUCTURED_SEED_HASH_MISMATCH -24
#define HANDYID_ERR_UNSUPPORTED_SEED_CONFIG_FIELD -25
#define HANDYID_ERR_STRUCTURED_SEED_OPTIONS_CONFLICT -26
#define HANDYID_ERR_INVALID_ENHANCED_PROFILE -27
#define HANDYID_ERR_INVALID_MASTER_SEED -28
#define HANDYID_ERR_SIGNATURE_VERIFICATION_FAILED -29
#define HANDYID_ERR_TRUSTED_PUBLIC_KEY_REQUIRED -30
#define HANDYID_ERR_INVALID_PRIVATE_KEY -31
#define HANDYID_ERR_INVALID_PUBLIC_KEY -32
#define HANDYID_ERR_UNSUPPORTED_SIGNATURE_ALGORITHM -33
#define HANDYID_ERR_UNSUPPORTED_SIGNATURE_VERSION -34
#define HANDYID_ERR_MALFORMED_SIGNATURE_BLOCK -35
#define HANDYID_ERR_CAPACITY_OVERFLOW -36
#define HANDYID_ERR_CRYPTOGRAPHIC_SEED_REQUIRED -37
#define HANDYID_ERR_CRYPTOGRAPHIC_DOMAIN -38
#define HANDYID_ERR_UNSUPPORTED_CRYPTOGRAPHIC_SUITE -39

#define HANDYID_FORMAT_VERSION 1
#define HANDYID_MIN_LENGTH 4
#define HANDYID_MAX_LENGTH 12
#define HANDYID_CHECKSUM_DEFAULT_VERSION 1
#define HANDYID_CHECKSUM_WIDTH 1

/* Frozen format metadata. */
int handyid_format_version(void);
int handyid_min_length(void);
int handyid_max_length(void);
long long handyid_total_slots(void);

/* Compute slot capacity for an optional custom alphabet (NULL or "" means
 * the default alphabet). */
int handyid_total_slots_for_alphabet(const char* alphabet, long long* total_out);
int handyid_total_slots_for_options(const char* alphabet, int min_length,
                                    int max_length, long long* total_out);

/* Returns 1 for a valid seed (non-blank plain seed used verbatim, or a valid
 * Structured Seed); malformed Structured Seed shapes return 0. */
int handyid_validate_seed(const char* seed);

/* Shared alphabet and seed-shuffled alphabet; out needs >= len(alphabet)+1. */
int handyid_base_alphabet(char* out, size_t out_len);
int handyid_alphabet(const char* seed, char* out, size_t out_len);
int handyid_shuffled_alphabet(const char* seed, const char* alphabet,
                              char* out, size_t out_len);
int handyid_shuffled_alphabet_with_options(const char* seed, const char* alphabet,
                                           int min_length, int max_length,
                                           char* out, size_t out_len);

/* Original format v1 encode/decode/validate (no optional features). */
int handyid_encode(const char* seed, long long slot, char* out, size_t out_len);
int handyid_encode_with_alphabet(const char* seed, const char* alphabet,
                                 long long slot, char* out, size_t out_len);
int handyid_encode_with_options(const char* seed, const char* alphabet,
                                int min_length, int max_length,
                                long long slot, char* out, size_t out_len);
int handyid_decode(const char* seed, const char* code, long long* slot_out);
int handyid_decode_with_alphabet(const char* seed, const char* alphabet,
                                 const char* code, long long* slot_out);
int handyid_decode_with_options(const char* seed, const char* alphabet,
                                int min_length, int max_length,
                                const char* code, long long* slot_out);
int handyid_validate(const char* seed, const char* input, int trim,
                     long long* slot_out, char* normalized_out,
                     size_t normalized_len);
int handyid_validate_with_alphabet(const char* seed, const char* alphabet,
                                   const char* input, int trim,
                                   long long* slot_out, char* normalized_out,
                                   size_t normalized_len);
int handyid_validate_with_options(const char* seed, const char* alphabet,
                                  int min_length, int max_length,
                                  const char* input, int trim,
                                  long long* slot_out, char* normalized_out,
                                  size_t normalized_len);

/* Trim surrounding whitespace (case preserved); does not validate. */
int handyid_normalize(const char* input, char* out, size_t out_len);

/* Format-level code check: returns 1 when valid, 0 otherwise. */
int handyid_valid_code(const char* code);

/*
 * Optional feature ABI (single format v1).
 * settings_json format is documented at the top of this header. Passing NULL
 * or "" disables all features and matches original format v1 behavior.
 * min_length/max_length are TOTAL code lengths (including checksum when
 * enabled); 0 selects the defaults 4 and 12.
 */
int handyid_checksum_default_version(void);
int handyid_checksum_width(void);

int handyid_capacity_for_options(const char* alphabet, int min_length,
                                 int max_length, const char* settings_json,
                                 long long* total_out);

/* Two-int64 capacity for values that exceed int64. When the value fits in
 * int64, high_out is 0 and low_out is the non-negative value. Values above
 * 2^127-1 return HANDYID_ERR_CAPACITY_OVERFLOW (-36). */
int handyid_capacity_for_options_128(const char* alphabet, int min_length,
                                     int max_length, const char* settings_json,
                                     long long* high_out, long long* low_out);
int handyid_shuffled_alphabet_with_features(const char* seed, const char* alphabet,
                                            int min_length, int max_length,
                                            const char* settings_json,
                                            char* out, size_t out_len);
int handyid_encode_with_features(const char* seed, const char* alphabet,
                                 int min_length, int max_length,
                                 const char* settings_json, long long slot,
                                 char* out, size_t out_len);
int handyid_decode_with_features(const char* seed, const char* alphabet,
                                 int min_length, int max_length,
                                 const char* settings_json, const char* code,
                                 long long* slot_out);
int handyid_validate_code_with_features(const char* code, const char* alphabet,
                                        int min_length, int max_length,
                                        const char* settings_json);
int handyid_validate_checksum(const char* code, const char* alphabet,
                              int min_length, int max_length,
                              const char* settings_json);

/*
 * Suggest checksum/readability-valid corrections; writes a JSON
 * CorrectionResult (input, status, candidates[], count, unique,
 * checksum_validated). Never modifies input automatically.
 */
int handyid_suggest_corrections_json(const char* input, const char* alphabet,
                                     int min_length, int max_length,
                                     const char* settings_json,
                                     int expected_length,
                                     int include_non_adjacent,
                                     char* out, size_t out_len);

/*
 * Local JSON seed profile operations. Profiles are selected explicitly by
 * key_id; there is no automatic seed guessing and seeds are never logged.
 * format_version is currently always 1.
 */
int handyid_profile_active_key_id(const char* path, char* out, size_t out_len);
int handyid_profile_encode(const char* path, const char* key_id, long long slot,
                           char* out, size_t out_len);
int handyid_profile_decode(const char* path, const char* key_id, int format_version,
                           const char* code, long long* slot_out);

/*
 * Structured Seed operations (single public format v1).
 * Layout: <master_seed_hex32>.<HIDSEED1>.<config_b64url>.<sha256_hex>.
 * Seeds without the special identifier are treated as legacy seeds.
 * out buffers for seeds need up to ~1024 bytes; inspect JSON up to ~4096.
 */
int handyid_seed_structure(const char* random_material, const char* alphabet,
                           int min_length, int max_length, const char* settings_json,
                           char* out, size_t out_len);
int handyid_seed_generate(const char* alphabet, int min_length, int max_length,
                          const char* settings_json, char* out, size_t out_len);
int handyid_seed_migrate(const char* legacy_seed, const char* alphabet,
                         int min_length, int max_length, const char* settings_json,
                         char* out, size_t out_len);
int handyid_seed_inspect_json(const char* value, char* out, size_t out_len);
int handyid_seed_encode(const char* structured_seed, long long slot,
                        char* out, size_t out_len);
int handyid_seed_decode(const char* structured_seed, const char* code,
                        long long* slot_out);
int handyid_seed_validate(const char* structured_seed, const char* code);

/*
 * Optional Ed25519 Structured Seed signature (disabled by default; not part
 * of Enhanced; never changes IDs, ID length, or encoding capacity).
 * Public/private keys use canonical base64url (Ed25519 public 32 bytes,
 * private 64 bytes). Signature block is an optional fifth dot-delimited field
 * "ed25519:v1:<key_id_b64url>:<signature_b64url>".
 */
int handyid_seed_keygen(char* public_out, size_t public_len,
                        char* private_out, size_t private_len);
int handyid_seed_sign(const char* structured_seed, const char* private_key_b64url,
                      const char* key_id, char* out, size_t out_len);
int handyid_seed_verify_json(const char* structured_seed,
                             const char* public_key_b64url,
                             char* out, size_t out_len);
int handyid_seed_remove_signature(const char* structured_seed,
                                  char* out, size_t out_len);

#ifdef __cplusplus
}
#endif

#endif /* HANDYID_H */
