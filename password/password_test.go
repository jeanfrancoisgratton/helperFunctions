// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: password/password_test.go
//
// Role: tests for the terminal input primitive of password.go.

package password

import (
	"os"
	"testing"
)

// GetPassword in debug mode bypasses the terminal and reads a cleartext line
// from stdin, which makes the public entry point testable end to end.
func TestGetPasswordDebugModeReadsCleartext(t *testing.T) {
	restore := stubStdin(t, "hunter2\n")
	defer restore()

	got, err := GetPassword("Password: ", true)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hunter2" {
		t.Fatalf("GetPassword = %q, want %q", got, "hunter2")
	}
}

// stubStdin replaces os.Stdin with a pipe preloaded with content and returns a
// function restoring the original. GetStringValFromPrompt builds a fresh
// bufio.Scanner on os.Stdin at each call, so swapping the variable is enough.
func stubStdin(t *testing.T, content string) (restore func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = r
	return func() {
		os.Stdin = original
		_ = r.Close()
	}
}
