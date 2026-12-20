// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 12:07:30
// Original filename: password/password_options_test.go

package password

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestGetPasswordProfile(t *testing.T) {
	tests := []struct {
		profile PasswordProfile
		want    PasswordComplexityOptions
	}{
		{PasswordNone, PasswordComplexityOptions{}},
		{PasswordBasic, PasswordComplexityOptions{MinimumLength: 8}},
		{PasswordStandard, PasswordComplexityOptions{MinimumLength: 12, MinimumLowerCase: 1, MinimumUpperCase: 1, MinimumDigits: 1, MinimumSpecialChars: 1}},
		{PasswordStrong, PasswordComplexityOptions{MinimumLength: 16, MinimumLowerCase: 2, MinimumUpperCase: 2, MinimumDigits: 2, MinimumSpecialChars: 2}},
		{PasswordVeryStrong, PasswordComplexityOptions{MinimumLength: 20, MinimumLowerCase: 2, MinimumUpperCase: 2, MinimumDigits: 2, MinimumSpecialChars: 2}},
	}
	for _, tt := range tests {
		got, err := GetPasswordProfile(tt.profile)
		if err != nil {
			t.Fatalf("GetPasswordProfile(%v): %v", tt.profile, err)
		}
		if got != tt.want {
			t.Errorf("GetPasswordProfile(%v) = %+v, want %+v", tt.profile, got, tt.want)
		}
	}

	if _, err := GetPasswordProfile(PasswordProfile(99)); err == nil {
		t.Fatal("expected invalid profile error")
	}

	first, _ := GetPasswordProfile(PasswordStrong)
	first.MinimumLength = 1
	second, _ := GetPasswordProfile(PasswordStrong)
	if second.MinimumLength != 16 {
		t.Fatal("profile lookup returned shared mutable state")
	}
}

func TestPasswordProfileJSON(t *testing.T) {
	data, err := json.Marshal(PasswordStrong)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"strong"` {
		t.Fatalf("Marshal = %s, want %q", data, `"strong"`)
	}

	var got PasswordProfile
	if err := json.Unmarshal([]byte(`"VERY_STRONG"`), &got); err != nil {
		t.Fatal(err)
	}
	if got != PasswordVeryStrong {
		t.Fatalf("Unmarshal = %v, want %v", got, PasswordVeryStrong)
	}
	if err := json.Unmarshal([]byte(`"invalid"`), &got); err == nil {
		t.Fatal("expected unknown profile error")
	}
}

func TestValidatePassword(t *testing.T) {
	policy := PasswordComplexityOptions{
		MinimumLength:       8,
		MaximumLength:       12,
		MinimumLowerCase:    2,
		MinimumUpperCase:    1,
		MinimumDigits:       2,
		MinimumSpecialChars: 1,
		MaximumSpecialChars: 2,
	}

	if err := ValidatePassword("Abcdef12!", policy); err != nil {
		t.Fatalf("expected valid password: %v", err)
	}

	invalid := []struct {
		password string
		contains string
	}{
		{"Abc12!", "length"},
		{"abcdef12!", "uppercase"},
		{"ABCDEF12!", "lowercase"},
		{"Abcdefg1!", "digits"},
		{"Abcdef12x", "special"},
		{"Abcdef123456!", "length"},
		{"Abcdef12!!!", "special"},
	}
	for _, tt := range invalid {
		err := ValidatePassword(tt.password, policy)
		if err == nil || !strings.Contains(err.Error(), tt.contains) {
			t.Errorf("ValidatePassword(%q) error = %v, want error containing %q", tt.password, err, tt.contains)
		}
	}
}

func TestValidatePasswordUnicode(t *testing.T) {
	policy := PasswordComplexityOptions{
		MinimumLength:       5,
		MinimumLowerCase:    1,
		MinimumUpperCase:    1,
		MinimumDigits:       1,
		MinimumSpecialChars: 1,
	}
	if err := ValidatePassword("Été2🙂", policy); err != nil {
		t.Fatalf("expected Unicode password to satisfy policy: %v", err)
	}
}

func TestValidatePasswordEmptyPolicy(t *testing.T) {
	if err := ValidatePassword("anything", PasswordComplexityOptions{}); err != nil {
		t.Fatalf("empty policy should disable enforcement: %v", err)
	}
}

func TestValidatePasswordRejectsContradictoryPolicy(t *testing.T) {
	tests := []PasswordComplexityOptions{
		{MinimumLength: 10, MaximumLength: 8},
		{MinimumLowerCase: 3, MaximumLowerCase: 2},
		{MinimumUpperCase: 3, MaximumUpperCase: 2},
		{MinimumDigits: 3, MaximumDigits: 2},
		{MinimumSpecialChars: 3, MaximumSpecialChars: 2},
	}
	for _, policy := range tests {
		if err := ValidatePassword("abc", policy); err == nil {
			t.Errorf("expected contradictory policy error for %+v", policy)
		}
	}
}

func TestResolvePasswordComplexityPrecedence(t *testing.T) {
	custom := PasswordComplexityOptions{MinimumLength: 25}
	got, err := resolvePasswordComplexity(GetPasswordOptions{
		Profile:            PasswordBasic,
		PasswordComplexity: custom,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != custom {
		t.Fatalf("custom policy = %+v, want %+v", got, custom)
	}

	got, err = resolvePasswordComplexity(GetPasswordOptions{Profile: PasswordBasic})
	if err != nil {
		t.Fatal(err)
	}
	if got.MinimumLength != 8 {
		t.Fatalf("profile policy = %+v, want minimum length 8", got)
	}
}

// scriptedReader returns a passwordInputFunc that replays inputs in order and
// counts how many reads were requested. Reading past the script fails the test
// instead of panicking, so a runaway retry loop is reported clearly.
func scriptedReader(t *testing.T, inputs ...string) (read passwordInputFunc, reads *int) {
	t.Helper()
	reads = new(int)
	read = func(string, bool) (string, error) {
		if *reads >= len(inputs) {
			t.Fatalf("unexpected read #%d; only %d inputs scripted", *reads+1, len(inputs))
		}
		value := inputs[*reads]
		*reads++
		return value, nil
	}
	return read, reads
}

// failingReader returns a passwordInputFunc that always fails with err.
func failingReader(err error) (read passwordInputFunc, reads *int) {
	reads = new(int)
	read = func(string, bool) (string, error) {
		*reads++
		return "", err
	}
	return read, reads
}

func TestGetPasswordWithOptionsRetries(t *testing.T) {
	read, reads := scriptedReader(t, "short", "LongEnough1!")
	var reports []string
	report := func(message string) { reports = append(reports, message) }

	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		Retries:            1,
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 8},
	}, read, report)
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" {
		t.Fatalf("password = %q, want second input", got)
	}
	if *reads != 2 || len(reports) != 1 {
		t.Fatalf("read count = %d, reports = %d; want 2 and 1", *reads, len(reports))
	}
}

func TestGetPasswordWithOptionsRetriesExhausted(t *testing.T) {
	read, reads := scriptedReader(t, "short", "short", "short")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		Retries:            2,
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 10},
	}, read, func(string) {})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if got != "" || *reads != 3 {
		t.Fatalf("got %q after %d reads; want empty result after 3 reads (1 + 2 retries)", got, *reads)
	}
}

func TestGetPasswordWithOptionsZeroRetries(t *testing.T) {
	read, reads := scriptedReader(t, "short")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 10},
	}, read, func(string) {})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if got != "" || *reads != 1 {
		t.Fatalf("got %q after %d reads; want empty result after one read", got, *reads)
	}
}

func TestGetPasswordWithOptionsErrorMessage(t *testing.T) {
	read, _ := scriptedReader(t, "short")
	var reports []string
	_, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		ErrorMessage:       "Try again",
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 10},
	}, read, func(message string) { reports = append(reports, message) })
	if err == nil {
		t.Fatal("expected validation error")
	}
	if len(reports) != 1 || reports[0] != "Try again" {
		t.Fatalf("reports = %#v, want custom error message", reports)
	}
}

func TestGetPasswordWithOptionsReadErrorIsNotRetried(t *testing.T) {
	sentinel := errors.New("stdin closed")
	read, reads := failingReader(sentinel)
	var reports []string

	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		Retries:            5,
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 8},
	}, read, func(message string) { reports = append(reports, message) })

	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want it to wrap %v", err, sentinel)
	}
	if got != "" {
		t.Fatalf("password = %q, want empty on read failure", got)
	}
	if *reads != 1 {
		t.Fatalf("read count = %d, want 1: a read failure must not consume retries", *reads)
	}
	if len(reports) != 0 {
		t.Fatalf("reports = %#v, want none: a read failure is not a policy violation", reports)
	}
}

func TestGetPasswordWithOptionsRejectsInvalidProfileBeforeReading(t *testing.T) {
	read, reads := scriptedReader(t)
	_, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Profile: PasswordProfile(99)}, read, func(string) {})
	if err == nil {
		t.Fatal("expected invalid profile error")
	}
	if *reads != 0 {
		t.Fatalf("read count = %d, want 0: configuration errors must surface before prompting", *reads)
	}
}

func TestGetPasswordWithOptionsDebugModeIsForwarded(t *testing.T) {
	var gotPrompt string
	var gotDebug bool
	read := func(prompt string, debugmode bool) (string, error) {
		gotPrompt, gotDebug = prompt, debugmode
		return "anything", nil
	}
	if _, err := getPasswordWithOptions("Secret: ", true, GetPasswordOptions{}, read, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if gotPrompt != "Secret: " || !gotDebug {
		t.Fatalf("reader got prompt=%q debugmode=%v; want %q and true", gotPrompt, gotDebug, "Secret: ")
	}
}

func TestGetConfirmedPasswordWithOptions(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "LongEnough1!")
	got, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 2 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
}

func TestGetConfirmedPasswordWithOptionsMismatchThenSuccess(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "Different1!", "LongEnough1!", "LongEnough1!")
	got, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 1}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 4 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
}

func TestGetConfirmedPasswordWithOptionsMismatchNoRetry(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "Different1!")
	got, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{}, read, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("error = %v, want confirmation mismatch", err)
	}
	if got != "" || *reads != 2 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
}

func TestGetConfirmedPasswordWithOptionsPolicyFailureSkipsConfirmation(t *testing.T) {
	// The confirmation prompt must only appear once the first entry satisfies
	// the policy: a weak first entry costs one read, not two.
	read, reads := scriptedReader(t, "short", "LongEnough1!", "LongEnough1!")
	got, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{
		Retries:            1,
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 8},
	}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 3 {
		t.Fatalf("got %q after %d reads; want success after 3 reads", got, *reads)
	}
}

func TestGetConfirmedPasswordWithOptionsReadErrors(t *testing.T) {
	sentinel := errors.New("terminal gone")

	t.Run("first read", func(t *testing.T) {
		read, reads := failingReader(sentinel)
		_, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 3}, read, func(string) {})
		if !errors.Is(err, sentinel) || *reads != 1 {
			t.Fatalf("error = %v after %d reads; want wrapped sentinel after 1", err, *reads)
		}
	})

	t.Run("confirmation read", func(t *testing.T) {
		calls := 0
		read := func(string, bool) (string, error) {
			calls++
			if calls == 2 {
				return "", sentinel
			}
			return "LongEnough1!", nil
		}
		got, err := getConfirmedPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 3}, read, func(string) {})
		if !errors.Is(err, sentinel) {
			t.Fatalf("error = %v, want it to wrap %v", err, sentinel)
		}
		if got != "" || calls != 2 {
			t.Fatalf("got %q after %d reads; want empty result after 2", got, calls)
		}
	})
}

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

func TestGetPasswordWithOptionsDebugModeEndToEnd(t *testing.T) {
	restore := stubStdin(t, "Sup3r$ecretPass\n")
	defer restore()

	got, err := GetPasswordWithOptions("Password: ", true, GetPasswordOptions{Profile: PasswordStandard})
	if err != nil {
		t.Fatal(err)
	}
	if got != "Sup3r$ecretPass" {
		t.Fatalf("GetPasswordWithOptions = %q", got)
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

func TestGetPasswordOptionsJSON(t *testing.T) {
	original := GetPasswordOptions{
		Retries:      2,
		ErrorMessage: "Try again",
		Profile:      PasswordStrong,
		PasswordComplexity: PasswordComplexityOptions{
			MinimumLength: 18,
			MinimumDigits: 2,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded GetPasswordOptions
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Fatalf("JSON round-trip = %+v, want %+v", decoded, original)
	}
}
