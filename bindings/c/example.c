/* Minimal C example using the handyid C shared library.
 *
 * Build (macOS example):
 *   cc bindings/c/example.c -Idist/c -Ldist/c/darwin-arm64 -lhandyid \
 *      -Wl,-rpath,dist/c/darwin-arm64 -o /tmp/handyid-example
 *   /tmp/handyid-example
 */
#include <stdio.h>
#include <string.h>

#include "handyid.h"

int main(void) {
    char code[32];
    char alphabet[32];
    char normalized[32];
    long long slot = 0;

    int status = handyid_encode("42", 1, code, sizeof(code));
    if (status != HANDYID_OK) {
        fprintf(stderr, "encode failed: %d\n", status);
        return 1;
    }
    printf("slot 1 -> %s\n", code);

    status = handyid_decode("42", code, &slot);
    if (status != HANDYID_OK || slot != 1) {
        fprintf(stderr, "decode failed: %d slot=%lld\n", status, slot);
        return 1;
    }
    printf("%s -> slot %lld\n", code, slot);

    status = handyid_validate("42", "  y4PR\n", 1, &slot, normalized, sizeof(normalized));
    if (status != HANDYID_OK || slot != 1 || strcmp(normalized, "y4PR") != 0) {
        fprintf(stderr, "validate failed: %d slot=%lld code=%s\n", status, slot, normalized);
        return 1;
    }
    printf("validated %s -> slot %lld\n", normalized, slot);

    status = handyid_alphabet("42", alphabet, sizeof(alphabet));
    if (status != HANDYID_OK) {
        fprintf(stderr, "alphabet failed: %d\n", status);
        return 1;
    }
    printf("alphabet: %s\n", alphabet);
    return 0;
}
