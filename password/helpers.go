// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 20:43:49
// Original filename: password/helpers.go

package password

import (
	"encoding/json"
	"fmt"
	"strings"
)

func reportPasswordError(opts GetPasswordOptions, err error, report passwordErrorReporter) {
	if opts.ErrorMessage != "" {
		report(opts.ErrorMessage)
		return
	}
	report(err.Error())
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
