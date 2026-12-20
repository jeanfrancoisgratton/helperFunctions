// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: crypto/encrypt_decrypt_test.go

package crypto

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncryptDecryptStringRoundTrip(t *testing.T) {
	for _, plaintext := range []string{"", "s3cr3t", "été 🙂 — unicode", strings.Repeat("x", 100_000)} {
		encrypted, err := EncryptString(plaintext, "correct horse")
		if err != nil {
			t.Fatalf("EncryptString: %v", err)
		}
		decrypted, err := DecryptString(encrypted, "correct horse")
		if err != nil {
			t.Fatalf("DecryptString: %v", err)
		}
		if decrypted != plaintext {
			t.Errorf("round trip mismatch for %d-byte input", len(plaintext))
		}
	}
}

func TestEncryptStringUsesFreshSalt(t *testing.T) {
	a, err := EncryptString("same input", "same passphrase")
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncryptString("same input", "same passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two encryptions of the same input produced identical output; salt/nonce are not random")
	}
}

func TestDecryptStringWrongPassphrase(t *testing.T) {
	encrypted, err := EncryptString("s3cr3t", "right")
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecryptString(encrypted, "wrong")
	if err == nil {
		t.Fatal("expected an error with the wrong passphrase")
	}
	if got != "" {
		t.Fatalf("plaintext %q leaked on failed decryption", got)
	}
}

func TestDecryptStringDetectsTampering(t *testing.T) {
	encrypted, err := EncryptString("s3cr3t", "pass")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0x01 // flip a bit in the GCM tag
	if _, err := DecryptString(base64.StdEncoding.EncodeToString(raw), "pass"); err == nil {
		t.Fatal("expected tampering to be detected")
	}
}

func TestDecryptStringMalformedInput(t *testing.T) {
	short := base64.StdEncoding.EncodeToString([]byte("tiny"))
	for name, input := range map[string]string{
		"not base64":        "!!! not base64 !!!",
		"shorter than salt": short,
		"salt only":         base64.StdEncoding.EncodeToString(make([]byte, saltSize)),
	} {
		if _, err := DecryptString(input, "pass"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestEncryptDecryptFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "secrets.json")
	enc := filepath.Join(dir, "secrets.json.enc")
	dec := filepath.Join(dir, "secrets.dec.json")
	content := `{"token":"abc123"}`

	if err := os.WriteFile(plain, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EncryptFile(plain, enc, "pass"); err != nil {
		t.Fatalf("EncryptFile: %v", err)
	}
	if blob, _ := os.ReadFile(enc); strings.Contains(string(blob), "abc123") {
		t.Fatal("plaintext found in encrypted file")
	}
	if err := DecryptFile(enc, dec, "pass"); err != nil {
		t.Fatalf("DecryptFile: %v", err)
	}
	got, err := os.ReadFile(dec)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Fatalf("decrypted file = %q, want %q", got, content)
	}

	for _, path := range []string{enc, dec} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("%s has mode %o, want 600", filepath.Base(path), perm)
		}
	}
}

func TestEncryptDecryptFileErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "does-not-exist")

	if err := EncryptFile(missing, filepath.Join(dir, "out"), "pass"); err == nil {
		t.Error("EncryptFile: expected an error for a missing input file")
	}
	if err := DecryptFile(missing, filepath.Join(dir, "out"), "pass"); err == nil {
		t.Error("DecryptFile: expected an error for a missing input file")
	}

	garbage := filepath.Join(dir, "garbage")
	if err := os.WriteFile(garbage, []byte("definitely not ciphertext"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := DecryptFile(garbage, out, "pass"); err == nil {
		t.Error("DecryptFile: expected an error for malformed input")
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("DecryptFile created an output file despite failing")
	}
}
