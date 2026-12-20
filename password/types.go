// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 17:24:11
// Original filename: password/types.go

package password

// passwordInputFunc is the internal seam used to test the acquisition workflow
// without opening a real terminal. Its signature must match GetPassword, which
// is what production calls use.
type passwordInputFunc func(prompt string, debugmode bool) (string, error)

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

type passwordErrorReporter func(message string)
