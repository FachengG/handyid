package handyid_test

import (
	"strings"
	"testing"

	. "github.com/FachengG/handyid"
)

const (
	alphabetSize     int64 = int64(len(BaseAlphabet))
	maxAllowedLength       = 32
)

func mustEncode(t *testing.T, generator *Generator, slot int64) string {
	t.Helper()
	code, err := generator.EncodeSlot(slot)
	if err != nil {
		t.Fatalf("EncodeSlot(%d): %v", slot, err)
	}
	return code
}

func printableAlphabet(n int) string {
	var builder strings.Builder
	for ch := byte(0x21); ch <= 0x7e && builder.Len() < n; ch++ {
		builder.WriteByte(ch)
	}
	return builder.String()
}
