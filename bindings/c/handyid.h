/*
 * handyid C ABI (format v1).
 *
 * All input strings are NUL-terminated UTF-8 (codes are ASCII). Output buffers
 * are caller-provided; the library never returns memory that must be freed and
 * retains no Go pointers across calls. Every function is stateless and safe to
 * call concurrently from multiple threads.
 *
 * Status codes returned by encode/decode/validate/normalize/alphabet:
 *   HANDYID_OK                     0  success
 *   HANDYID_ERR_INVALID_SEED      -1  seed is NULL, empty, or whitespace-only
 *   HANDYID_ERR_EXHAUSTED         -2  slot outside the computed capacity (1..TotalSlots)
 *   HANDYID_ERR_INVALID_CODE      -3  code/input length or alphabet is invalid
 *                                   (return the configured alphabet to the user as a hint)
 *   HANDYID_ERR_BUFFER_TOO_SMALL  -4  output buffer is NULL or too short
 *   HANDYID_ERR_INTERNAL          -5  unexpected internal error
 *   HANDYID_ERR_INVALID_ALPHABET  -6  custom alphabet is invalid
 *   HANDYID_ERR_INVALID_LENGTH    -7  custom length bounds are invalid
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

#define HANDYID_FORMAT_VERSION 1
#define HANDYID_MIN_LENGTH 4
#define HANDYID_MAX_LENGTH 12

/* Frozen format metadata. Total slots is computed by the library from the
 * alphabet and the 4..12 length bounds; do not hardcode it. */
int handyid_format_version(void);
int handyid_min_length(void);
int handyid_max_length(void);
long long handyid_total_slots(void);

/* Compute the slot capacity for an optional custom alphabet (NULL or "" means
 * the default alphabet). Returns HANDYID_OK or HANDYID_ERR_INVALID_ALPHABET. */
int handyid_total_slots_for_alphabet(const char* alphabet, long long* total_out);
int handyid_total_slots_for_options(const char* alphabet, int min_length,
                                    int max_length, long long* total_out);

/* Returns 1 when seed has a non-whitespace character, else 0. */
int handyid_validate_seed(const char* seed);

/*
 * Shared alphabet and seed-shuffled alphabet; out needs >= len(alphabet)+1
 * bytes (21 for the default alphabet; up to 95 bytes for a 94-character custom
 * alphabet). handyid_shuffled_alphabet takes an optional custom alphabet;
 * alphabet NULL or "" selects the default alphabet.
 */
int handyid_base_alphabet(char* out, size_t out_len);
int handyid_alphabet(const char* seed, char* out, size_t out_len);
int handyid_shuffled_alphabet(const char* seed, const char* alphabet,
                              char* out, size_t out_len);
int handyid_shuffled_alphabet_with_options(const char* seed, const char* alphabet,
                                           int min_length, int max_length,
                                           char* out, size_t out_len);

/*
 * Encode a 1-based slot (out needs >= 13 bytes: HANDYID_MAX_LENGTH + 1).
 * The _with_alphabet variants take an optional custom alphabet; alphabet NULL
 * or "" selects the default alphabet. The _with_options variants also take
 * min_length and max_length (0 selects the default 4 and 12; bounds 1..32).
 * Output buffers must hold max_length + 1 bytes (33 bytes is the maximum; 64
 * bytes is recommended). Custom alphabets must contain at least two unique
 * printable ASCII characters without spaces; capacity is computed from the
 * alphabet and length bounds, and invalid configuration returns
 * HANDYID_ERR_INVALID_ALPHABET or HANDYID_ERR_INVALID_LENGTH.
 */
int handyid_encode(const char* seed, long long slot, char* out, size_t out_len);
int handyid_encode_with_alphabet(const char* seed, const char* alphabet,
                                 long long slot, char* out, size_t out_len);
int handyid_encode_with_options(const char* seed, const char* alphabet,
                                int min_length, int max_length,
                                long long slot, char* out, size_t out_len);

/* Exact reverse lookup (no trimming). slot_out may be NULL to validate only. */
int handyid_decode(const char* seed, const char* code, long long* slot_out);
int handyid_decode_with_alphabet(const char* seed, const char* alphabet,
                                 const char* code, long long* slot_out);
int handyid_decode_with_options(const char* seed, const char* alphabet,
                                int min_length, int max_length,
                                const char* code, long long* slot_out);

/*
 * Validate and reverse an input code. When trim is non-zero, surrounding
 * whitespace is removed first (case is preserved). normalized_out receives the
 * candidate code (trimmed when trim != 0) when non-NULL and large enough, even
 * if validation fails; pass NULL, 0 to skip. slot_out is written on success.
 */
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

#ifdef __cplusplus
}
#endif

#endif /* HANDYID_H */
