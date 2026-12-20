// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: crypto/generate_uuid_password_test.go

package crypto

import (
	"strings"
	"testing"
)

func TestGenerateUUIDorPasswordLength(t *testing.T) {
	for _, length := range []int{1, 8, 32, 256} {
		got, err := GenerateUUIDorPassword(length, false, false)
		if err != nil {
			t.Fatalf("length %d: %v", length, err)
		}
		if len(got) != length {
			t.Errorf("length %d: got %d characters (%q)", length, len(got), got)
		}
	}
}

func TestGenerateUUIDorPasswordNonPositiveLength(t *testing.T) {
	for _, length := range []int{0, -1, -100} {
		got, err := GenerateUUIDorPassword(length, false, false)
		if err != nil || got != "" {
			t.Errorf("length %d: got (%q, %v), want (\"\", nil)", length, got, err)
		}
	}
}

func TestGenerateUUIDorPasswordCharsets(t *testing.T) {
	tests := []struct {
		name              string
		hexOnly, allowSpe bool
		allowed           string
	}{
		{"alphanumeric (default)", false, false, alphaNumeric},
		{"hex only", true, false, hexChars},
		{"alphanumeric + special", false, true, alphaNumeric + specialChars},
		// Documented behaviour: both flags set cancel each other out.
		{"both flags set falls back to alphanumeric", true, true, alphaNumeric},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// A long sample makes an out-of-charset byte overwhelmingly likely to show up.
			got, err := GenerateUUIDorPassword(4096, tt.hexOnly, tt.allowSpe)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(got); i++ {
				if !strings.ContainsRune(tt.allowed, rune(got[i])) {
					t.Fatalf("character %q at index %d is outside the allowed charset", got[i], i)
				}
			}
		})
	}
}

func TestGenerateUUIDorPasswordHexOnlyIsLowercase(t *testing.T) {
	got, err := GenerateUUIDorPassword(4096, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.ToLower(got) {
		t.Fatal("hex output must be lowercase")
	}
}

func TestGenerateUUIDorPasswordSpecialCharsAppear(t *testing.T) {
	// 4096 draws from a 90-char set where 28 are special: the chance of seeing
	// none is (62/90)^4096, i.e. nil for all practical purposes.
	got, err := GenerateUUIDorPassword(4096, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.ContainsAny(got, specialChars) {
		t.Fatal("expected at least one special character")
	}
}

func TestGenerateUUIDorPasswordIsRandom(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		got, err := GenerateUUIDorPassword(32, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if _, dup := seen[got]; dup {
			t.Fatalf("duplicate 32-character value %q after %d draws", got, i)
		}
		seen[got] = struct{}{}
	}
}
