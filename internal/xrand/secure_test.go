package xrand

import (
	"strings"
	"testing"
)

func TestSecureCode(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		code := SecureCode(16)
		if len(code) != 16 {
			t.Fatalf("length %d, want 16", len(code))
		}
		for _, c := range code {
			if !strings.ContainsRune(letters, c) {
				t.Fatalf("%q has %q, which isn't one of the letters", code, c)
			}
		}
		if seen[code] {
			t.Fatalf("%q came twice", code)
		}
		seen[code] = true
	}
}
