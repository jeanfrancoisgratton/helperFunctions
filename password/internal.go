// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 20:43:58
// Original filename: password/internal.go
//
// Role: the unexported machinery that the public API cannot work without:
// policy resolution and validation, and the acquisition loop itself.
// Rule of thumb: if it is unexported and GetPasswordWithOptions() or
// ValidatePassword() would break without it, it belongs here. Exported
// conveniences nothing depends on belong in helpers.go.

package password

import "fmt"

// isEmptyPasswordComplexity reports whether opts enforces nothing at all.
func isEmptyPasswordComplexity(opts PasswordComplexityOptions) bool {
	return opts == (PasswordComplexityOptions{})
}

// validatePasswordComplexityOptions rejects internally contradictory policies.
func validatePasswordComplexityOptions(opts PasswordComplexityOptions) error {
	if opts.MaximumLength > 0 && opts.MinimumLength > opts.MaximumLength {
		return fmt.Errorf("minimum password length (%d) exceeds maximum (%d)", opts.MinimumLength, opts.MaximumLength)
	}

	checks := []struct {
		name string
		min  uint
		max  uint
	}{
		{name: "lowercase characters", min: opts.MinimumLowerCase, max: opts.MaximumLowerCase},
		{name: "uppercase characters", min: opts.MinimumUpperCase, max: opts.MaximumUpperCase},
		{name: "digits", min: opts.MinimumDigits, max: opts.MaximumDigits},
		{name: "special characters", min: opts.MinimumSpecialChars, max: opts.MaximumSpecialChars},
	}
	for _, check := range checks {
		if check.max > 0 && check.min > check.max {
			return fmt.Errorf("minimum %s (%d) exceeds maximum (%d)", check.name, check.min, check.max)
		}
	}
	return nil
}

// resolvePasswordComplexity applies the agreed precedence: a non-empty custom
// policy wins; otherwise the selected profile is resolved. With neither set,
// complexity enforcement is disabled.
func resolvePasswordComplexity(opts GetPasswordOptions) (PasswordComplexityOptions, error) {
	if !isEmptyPasswordComplexity(opts.PasswordComplexity) {
		return opts.PasswordComplexity, nil
	}
	return GetPasswordProfile(opts.Profile)
}

// reportPasswordError sends the custom error message to report if there is
// one, and the technical reason otherwise.
func reportPasswordError(opts GetPasswordOptions, err error, report passwordErrorReporter) {
	if opts.ErrorMessage != "" {
		report(opts.ErrorMessage)
		return
	}
	report(err.Error())
}

// getPasswordWithOptions is the acquisition loop behind GetPasswordWithOptions.
// The read and report seams are injected so that the whole workflow can be
// tested without a terminal.
//
// A configuration problem (invalid profile, contradictory policy) is returned
// before the user is prompted. A failure to read the input is returned
// immediately and never retried: retrying cannot help, and it is not a policy
// violation. Everything else (policy violation, confirmation mismatch) is
// reported and consumes one retry; when none is left, the last error is returned.
func getPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions, read passwordInputFunc,
	report passwordErrorReporter) (string, error) {
	complexity, err := resolvePasswordComplexity(opts)
	if err != nil {
		return "", err
	}
	if err := validatePasswordComplexityOptions(complexity); err != nil {
		return "", err
	}

	retriesLeft := opts.Retries
	for {
		password, readErr := read(prompt, debugmode)
		if readErr != nil {
			return "", fmt.Errorf("read password: %w", readErr)
		}

		attemptErr := ValidatePassword(password, complexity)

		// The confirmation is only requested once the first entry satisfies the policy.
		if attemptErr == nil && opts.Confirm {
			confirmation, readErr := read(confirmPrompt, debugmode)
			if readErr != nil {
				return "", fmt.Errorf("read password confirmation: %w", readErr)
			}
			if confirmation != password {
				attemptErr = errConfirmationMismatch
			}
		}

		if attemptErr == nil {
			return password, nil
		}

		reportPasswordError(opts, attemptErr, report)
		if retriesLeft == 0 {
			return "", attemptErr
		}
		retriesLeft--
	}
}
