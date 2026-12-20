// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 20:43:58
// Original filename: password/internal.go

package password

import (
	"errors"
	"fmt"
)

func getConfirmedPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions, read passwordInputFunc,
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

		if validationErr := ValidatePassword(password, complexity); validationErr != nil {
			reportPasswordError(opts, validationErr, report)
			if retriesLeft == 0 {
				return "", validationErr
			}
			retriesLeft--
			continue
		}

		confirmation, readErr := read("Confirm (retype the same input): ", debugmode)
		if readErr != nil {
			return "", fmt.Errorf("read password confirmation: %w", readErr)
		}
		if password == confirmation {
			return password, nil
		}

		mismatchErr := errors.New("password confirmation does not match")
		reportPasswordError(opts, mismatchErr, report)
		if retriesLeft == 0 {
			return "", mismatchErr
		}
		retriesLeft--
	}
}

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
			// An input failure (closed stdin, terminal error...) is not a policy
			// violation: retrying cannot help, so it is returned immediately.
			return "", fmt.Errorf("read password: %w", readErr)
		}

		validationErr := ValidatePassword(password, complexity)
		if validationErr == nil {
			return password, nil
		}

		reportPasswordError(opts, validationErr, report)
		if retriesLeft == 0 {
			return "", validationErr
		}
		retriesLeft--
	}
}
