// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: password/internal_test.go
//
// Role: tests for the unexported machinery of internal.go.

package password

import (
	"errors"
	"strings"
	"testing"
)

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

func TestGetPasswordWithOptionsRejectsContradictoryPolicyBeforeReading(t *testing.T) {
	read, reads := scriptedReader(t)
	_, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 10, MaximumLength: 8},
	}, read, func(string) {})
	if err == nil {
		t.Fatal("expected contradictory policy error")
	}
	if *reads != 0 {
		t.Fatalf("read count = %d, want 0: configuration errors must surface before prompting", *reads)
	}
}

func TestReportPasswordError(t *testing.T) {
	reason := errors.New("technical reason")

	var got []string
	report := func(message string) { got = append(got, message) }

	reportPasswordError(GetPasswordOptions{}, reason, report)
	reportPasswordError(GetPasswordOptions{ErrorMessage: "friendly message"}, reason, report)

	want := []string{"technical reason", "friendly message"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("reports = %#v, want %#v", got, want)
	}
}

// ---- confirmation (GetPasswordOptions.Confirm) ----

func TestGetPasswordWithOptionsConfirmMatch(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "LongEnough1!")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Confirm: true}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 2 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
}

func TestGetPasswordWithOptionsConfirmDisabledNeverAsksTwice(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 1 {
		t.Fatalf("got %q after %d reads; want a single read when Confirm is false", got, *reads)
	}
}

func TestGetPasswordWithOptionsConfirmPromptsForConfirmation(t *testing.T) {
	var prompts []string
	inputs := []string{"LongEnough1!", "LongEnough1!"}
	read := func(prompt string, _ bool) (string, error) {
		prompts = append(prompts, prompt)
		return inputs[len(prompts)-1], nil
	}
	if _, err := getPasswordWithOptions("New password: ", false, GetPasswordOptions{Confirm: true}, read, func(string) {}); err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 2 || prompts[0] != "New password: " || prompts[1] != confirmPrompt {
		t.Fatalf("prompts = %q, want the caller's prompt then %q", prompts, confirmPrompt)
	}
}

func TestGetPasswordWithOptionsConfirmMismatchThenSuccess(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "Different1!", "LongEnough1!", "LongEnough1!")
	var reports []string
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 1, Confirm: true}, read,
		func(message string) { reports = append(reports, message) })
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 4 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
	if len(reports) != 1 || !strings.Contains(reports[0], "does not match") {
		t.Fatalf("reports = %#v, want one mismatch report", reports)
	}
}

func TestGetPasswordWithOptionsConfirmMismatchNoRetry(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "Different1!")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Confirm: true}, read, func(string) {})
	if !errors.Is(err, errConfirmationMismatch) {
		t.Fatalf("error = %v, want confirmation mismatch", err)
	}
	if got != "" || *reads != 2 {
		t.Fatalf("got %q after %d reads", got, *reads)
	}
}

func TestGetPasswordWithOptionsConfirmMismatchRetriesExhausted(t *testing.T) {
	read, reads := scriptedReader(t, "LongEnough1!", "a", "LongEnough1!", "b")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 1, Confirm: true}, read, func(string) {})
	if !errors.Is(err, errConfirmationMismatch) {
		t.Fatalf("error = %v, want confirmation mismatch", err)
	}
	if got != "" || *reads != 4 {
		t.Fatalf("got %q after %d reads; want empty result after 4 reads (2 complete attempts)", got, *reads)
	}
}

func TestGetPasswordWithOptionsConfirmPolicyFailureSkipsConfirmation(t *testing.T) {
	// The confirmation prompt must only appear once the first entry satisfies
	// the policy: a weak first entry costs one read, not two.
	read, reads := scriptedReader(t, "short", "LongEnough1!", "LongEnough1!")
	got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{
		Retries:            1,
		Confirm:            true,
		PasswordComplexity: PasswordComplexityOptions{MinimumLength: 8},
	}, read, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if got != "LongEnough1!" || *reads != 3 {
		t.Fatalf("got %q after %d reads; want success after 3 reads", got, *reads)
	}
}

func TestGetPasswordWithOptionsConfirmReadErrors(t *testing.T) {
	sentinel := errors.New("terminal gone")

	t.Run("first read", func(t *testing.T) {
		read, reads := failingReader(sentinel)
		_, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 3, Confirm: true}, read, func(string) {})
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
		got, err := getPasswordWithOptions("Password: ", false, GetPasswordOptions{Retries: 3, Confirm: true}, read, func(string) {})
		if !errors.Is(err, sentinel) {
			t.Fatalf("error = %v, want it to wrap %v", err, sentinel)
		}
		if got != "" || calls != 2 {
			t.Fatalf("got %q after %d reads; want empty result after 2", got, calls)
		}
	})
}
