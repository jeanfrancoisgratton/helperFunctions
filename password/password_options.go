// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 12:07:30
// Original filename: password/password_options.go

package password

import (
	"fmt"
	"unicode"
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

// GetPasswordWithOptions acquires a password using GetPassword, then applies
// the requested policy. A failure to read the password is returned, wrapped (and
// never retried); a policy violation is reported and retried opts.Retries times.
func GetPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions) (string, error) {
	return getPasswordWithOptions(prompt, debugmode, opts, GetPassword, func(message string) {
		fmt.Println(message)
	})
}

// GetConfirmedPasswordWithOptions acquires, validates and confirms a password.
// Retries count additional complete attempts; a confirmation mismatch consumes
// one retry. A failure to read the input is returned immediately.
func GetConfirmedPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions) (string, error) {
	return getConfirmedPasswordWithOptions(prompt, debugmode, opts, GetPassword, func(message string) {
		fmt.Println(message)
	})
}
