// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 12:07:30
// Original filename: password/password_options.go

package password

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// PasswordProfile identifies one of the built-in password complexity policies.
// The zero value (PasswordNone) means that no predefined policy is selected.
type PasswordProfile uint8

const (
	PasswordNone PasswordProfile = iota
	PasswordBasic
	PasswordStandard
	PasswordStrong
	PasswordVeryStrong
)

// String returns the stable textual name of a password profile.
func (p PasswordProfile) String() string {
	switch p {
	case PasswordNone:
		return "none"
	case PasswordBasic:
		return "basic"
	case PasswordStandard:
		return "standard"
	case PasswordStrong:
		return "strong"
	case PasswordVeryStrong:
		return "very_strong"
	default:
		return "unknown"
	}
}

// MarshalJSON encodes a profile by name, rather than by its underlying integer.
func (p PasswordProfile) MarshalJSON() ([]byte, error) {
	if p.String() == "unknown" {
		return nil, fmt.Errorf("invalid password profile: %d", p)
	}
	return json.Marshal(p.String())
}

// UnmarshalJSON decodes a profile name. Names are case-insensitive.
func (p *PasswordProfile) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("decode password profile: %w", err)
	}

	switch strings.ToLower(name) {
	case "none":
		*p = PasswordNone
	case "basic":
		*p = PasswordBasic
	case "standard":
		*p = PasswordStandard
	case "strong":
		*p = PasswordStrong
	case "very_strong":
		*p = PasswordVeryStrong
	default:
		return fmt.Errorf("unknown password profile %q", name)
	}
	return nil
}

// PasswordComplexityOptions describes optional password length and character
// composition requirements. A zero value disables that particular constraint.
// An entirely zero-valued policy disables complexity enforcement.
type PasswordComplexityOptions struct {
	MinimumLength       uint `json:"minimum_length,omitempty"`
	MaximumLength       uint `json:"maximum_length,omitempty"`
	MinimumLowerCase    uint `json:"minimum_lowercase,omitempty"`
	MinimumUpperCase    uint `json:"minimum_uppercase,omitempty"`
	MinimumDigits       uint `json:"minimum_digits,omitempty"`
	MinimumSpecialChars uint `json:"minimum_specialchars,omitempty"`
	MaximumLowerCase    uint `json:"maximum_lowercase,omitempty"`
	MaximumUpperCase    uint `json:"maximum_uppercase,omitempty"`
	MaximumDigits       uint `json:"maximum_digits,omitempty"`
	MaximumSpecialChars uint `json:"maximum_specialchars,omitempty"`
}

// GetPasswordOptions controls password acquisition, validation and retries.
// Retries is the number of additional attempts after the initial attempt.
type GetPasswordOptions struct {
	Retries            uint                      `json:"retries,omitempty"`
	ErrorMessage       string                    `json:"error_message,omitempty"`
	Profile            PasswordProfile           `json:"profile,omitempty"`
	PasswordComplexity PasswordComplexityOptions `json:"password_complexity,omitempty"`
}

// GetPasswordProfile returns a fresh value containing the selected built-in
// policy. Callers may freely modify the returned value without affecting later
// calls. The profile values are defaults, not externally mandated standards.
func GetPasswordProfile(profile PasswordProfile) (PasswordComplexityOptions, error) {
	switch profile {
	case PasswordNone:
		return PasswordComplexityOptions{}, nil
	case PasswordBasic:
		return PasswordComplexityOptions{MinimumLength: 8}, nil
	case PasswordStandard:
		return PasswordComplexityOptions{
			MinimumLength:       12,
			MinimumLowerCase:    1,
			MinimumUpperCase:    1,
			MinimumDigits:       1,
			MinimumSpecialChars: 1,
		}, nil
	case PasswordStrong:
		return PasswordComplexityOptions{
			MinimumLength:       16,
			MinimumLowerCase:    2,
			MinimumUpperCase:    2,
			MinimumDigits:       2,
			MinimumSpecialChars: 2,
		}, nil
	case PasswordVeryStrong:
		return PasswordComplexityOptions{
			MinimumLength:       20,
			MinimumLowerCase:    2,
			MinimumUpperCase:    2,
			MinimumDigits:       2,
			MinimumSpecialChars: 2,
		}, nil
	default:
		return PasswordComplexityOptions{}, fmt.Errorf("invalid password profile: %d", profile)
	}
}

func isEmptyPasswordComplexity(opts PasswordComplexityOptions) bool {
	return opts == (PasswordComplexityOptions{})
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

// ValidatePassword checks password against opts. Length is counted in Unicode
// code points (runes). Lowercase, uppercase and decimal digits use Go's Unicode
// classifications. Special characters are Unicode punctuation or symbols;
// whitespace and letters/digits outside those classes are not special.
func ValidatePassword(password string, opts PasswordComplexityOptions) error {
	if err := validatePasswordComplexityOptions(opts); err != nil {
		return err
	}
	if isEmptyPasswordComplexity(opts) {
		return nil
	}

	var length, lower, upper, digits, special uint
	for _, r := range password {
		length++
		switch {
		case unicode.IsLower(r):
			lower++
		case unicode.IsUpper(r):
			upper++
		case unicode.IsDigit(r):
			digits++
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			special++
		}
	}

	checks := []struct {
		name    string
		count   uint
		minimum uint
		maximum uint
	}{
		{name: "length", count: length, minimum: opts.MinimumLength, maximum: opts.MaximumLength},
		{name: "lowercase characters", count: lower, minimum: opts.MinimumLowerCase, maximum: opts.MaximumLowerCase},
		{name: "uppercase characters", count: upper, minimum: opts.MinimumUpperCase, maximum: opts.MaximumUpperCase},
		{name: "digits", count: digits, minimum: opts.MinimumDigits, maximum: opts.MaximumDigits},
		{name: "special characters", count: special, minimum: opts.MinimumSpecialChars, maximum: opts.MaximumSpecialChars},
	}
	for _, check := range checks {
		if check.count < check.minimum {
			return fmt.Errorf("password requires at least %d %s (found %d)", check.minimum, check.name, check.count)
		}
		if check.maximum > 0 && check.count > check.maximum {
			return fmt.Errorf("password allows at most %d %s (found %d)", check.maximum, check.name, check.count)
		}
	}
	return nil
}

// passwordInputFunc is the internal seam used to test the acquisition workflow
// without opening a real terminal. Its signature must match GetPassword, which
// is what production calls use.
type passwordInputFunc func(prompt string, debugmode bool) (string, error)

type passwordErrorReporter func(message string)

func reportPasswordError(opts GetPasswordOptions, err error, report passwordErrorReporter) {
	if opts.ErrorMessage != "" {
		report(opts.ErrorMessage)
		return
	}
	report(err.Error())
}

func getPasswordWithOptions(
	prompt string,
	debugmode bool,
	opts GetPasswordOptions,
	read passwordInputFunc,
	report passwordErrorReporter,
) (string, error) {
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

// GetPasswordWithOptions acquires a password using GetPassword, then applies
// the requested policy. A failure to read the password is returned, wrapped (and
// never retried); a policy violation is reported and retried opts.Retries times.
func GetPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions) (string, error) {
	return getPasswordWithOptions(prompt, debugmode, opts, GetPassword, func(message string) {
		fmt.Println(message)
	})
}

func getConfirmedPasswordWithOptions(
	prompt string,
	debugmode bool,
	opts GetPasswordOptions,
	read passwordInputFunc,
	report passwordErrorReporter,
) (string, error) {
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

// GetConfirmedPasswordWithOptions acquires, validates and confirms a password.
// Retries count additional complete attempts; a confirmation mismatch consumes
// one retry. A failure to read the input is returned immediately.
func GetConfirmedPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions) (string, error) {
	return getConfirmedPasswordWithOptions(prompt, debugmode, opts, GetPassword, func(message string) {
		fmt.Println(message)
	})
}
