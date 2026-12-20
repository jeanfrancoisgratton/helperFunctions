// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 17:24:11
// Original filename: password/types.go
//
// Role: every constant, variable and type of the package. Constants and
// variables come first, then the exported types, then the unexported ones.

package password

import "errors"

// Built-in password complexity profiles. PasswordNone is the zero value: no
// predefined policy is selected.
const (
	PasswordNone PasswordProfile = iota
	PasswordBasic
	PasswordStandard
	PasswordStrong
	PasswordVeryStrong
)

const (
	// confirmPrompt is displayed when the user is asked to retype a password.
	confirmPrompt = "Confirm (retype the same input): "

	// unknownProfileName is what PasswordProfile.String() returns for a value
	// that is not one of the built-in profiles.
	unknownProfileName = "unknown"
)

var (
	// errConfirmationMismatch is reported when the retyped password differs from the first entry.
	errConfirmationMismatch = errors.New("password confirmation does not match")

	// profileNames is the single source of truth for the textual name of each
	// profile; it feeds String(), MarshalJSON() and UnmarshalJSON().
	profileNames = map[PasswordProfile]string{
		PasswordNone:       "none",
		PasswordBasic:      "basic",
		PasswordStandard:   "standard",
		PasswordStrong:     "strong",
		PasswordVeryStrong: "very_strong",
	}
)

// PasswordProfile identifies one of the built-in password complexity policies.
// The zero value (PasswordNone) means that no predefined policy is selected.
type PasswordProfile uint8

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
//
// Retries is the number of additional attempts after the initial attempt.
// With Confirm set, the password must be typed a second time and both entries
// must match; a mismatch consumes one retry, exactly like a policy violation.
// ErrorMessage, when not empty, is displayed instead of the technical reason
// after a failed attempt.
type GetPasswordOptions struct {
	Retries            uint                      `json:"retries,omitempty"`
	Confirm            bool                      `json:"confirm,omitempty"`
	ErrorMessage       string                    `json:"error_message,omitempty"`
	Profile            PasswordProfile           `json:"profile,omitempty"`
	PasswordComplexity PasswordComplexityOptions `json:"password_complexity,omitempty"`
}

// passwordInputFunc is the internal seam used to test the acquisition workflow
// without opening a real terminal. Its signature must match GetPassword, which
// is what production calls use.
type passwordInputFunc func(prompt string, debugmode bool) (string, error)

// passwordErrorReporter receives the message displayed after a failed attempt.
type passwordErrorReporter func(message string)
