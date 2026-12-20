// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original timestamp: 2026/12/19 20:43:49
// Original filename: password/helpers.go
//
// Role: exported conveniences that the acquisition and validation path does
// not depend on: presentation (String, ExplainPasswordComplexity) and JSON
// (de)serialization of a PasswordProfile. The vital unexported machinery
// lives in internal.go, the vital public API in password_options.go.

package password

import (
	"encoding/json"
	"fmt"
	"strings"
)

// String returns the stable textual name of a password profile.
func (p PasswordProfile) String() string {
	if name, ok := profileNames[p]; ok {
		return name
	}
	return unknownProfileName
}

// MarshalJSON encodes a profile by name, rather than by its underlying integer.
func (p PasswordProfile) MarshalJSON() ([]byte, error) {
	name, ok := profileNames[p]
	if !ok {
		return nil, fmt.Errorf("invalid password profile: %d", p)
	}
	return json.Marshal(name)
}

// UnmarshalJSON decodes a profile name. Names are case-insensitive.
func (p *PasswordProfile) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return fmt.Errorf("decode password profile: %w", err)
	}

	lowered := strings.ToLower(name)
	for profile, profileName := range profileNames {
		if lowered == profileName {
			*p = profile
			return nil
		}
	}
	return fmt.Errorf("unknown password profile %q", name)
}

// ExplainPasswordComplexity describes, in plain English, what a password must
// look like to satisfy complexityOpts. It is meant for the tool that chose the
// policy to tell its users what is expected of them, typically before calling
// GetPasswordWithOptions():
//
//	policy, _ := password.GetPasswordProfile(password.PasswordStandard)
//	fmt.Println("Your password:")
//	for _, rule := range password.ExplainPasswordComplexity(policy) {
//		fmt.Println(" -", rule)
//	}
//
// The result holds one self-contained sentence per constraint, without a
// trailing period, in a fixed order: length, lowercase letters, uppercase
// letters, digits, special characters. A constraint that is disabled (zero)
// is not mentioned, so a policy that enforces nothing returns an empty,
// non-nil slice; callers can use len() to decide whether to show a heading.
//
// The policy itself is not validated: a contradictory policy (a minimum above
// its maximum) is described faithfully, as two separate rules. Use
// ValidatePassword() or GetPasswordWithOptions() if the policy must be checked.
func ExplainPasswordComplexity(complexityOpts PasswordComplexityOptions) []string {
	rules := []struct {
		lead, singular, plural, suffix string
		min, max                       uint
	}{
		{"Must be", "character", "characters", " long",
			complexityOpts.MinimumLength, complexityOpts.MaximumLength},
		{"Must contain", "lowercase letter", "lowercase letters", "",
			complexityOpts.MinimumLowerCase, complexityOpts.MaximumLowerCase},
		{"Must contain", "uppercase letter", "uppercase letters", "",
			complexityOpts.MinimumUpperCase, complexityOpts.MaximumUpperCase},
		{"Must contain", "digit", "digits", "",
			complexityOpts.MinimumDigits, complexityOpts.MaximumDigits},
		{"Must contain", "special character (punctuation or symbol)", "special characters (punctuation or symbols)", "",
			complexityOpts.MinimumSpecialChars, complexityOpts.MaximumSpecialChars},
	}

	explanations := make([]string, 0, len(rules))
	for _, rule := range rules {
		for _, q := range describeBounds(rule.min, rule.max) {
			noun := rule.plural
			if q.count == 1 {
				noun = rule.singular
			}
			explanations = append(explanations, fmt.Sprintf("%s %s %s%s", rule.lead, q.text, noun, rule.suffix))
		}
	}
	return explanations
}

// quantity is a bound as it reads in a sentence ("at least 12"), along with
// the number that decides between the singular and the plural of the noun.
type quantity struct {
	text  string
	count uint
}

// describeBounds turns a minimum and a maximum (0 meaning "no limit") into
// the quantities of a sentence. Zero, one or two quantities are returned.
func describeBounds(minimum, maximum uint) []quantity {
	switch {
	case minimum == 0 && maximum == 0:
		return nil
	case maximum == 0:
		return []quantity{{fmt.Sprintf("at least %d", minimum), minimum}}
	case minimum == 0:
		return []quantity{{fmt.Sprintf("at most %d", maximum), maximum}}
	case minimum == maximum:
		return []quantity{{fmt.Sprintf("exactly %d", maximum), maximum}}
	case minimum < maximum:
		return []quantity{{fmt.Sprintf("between %d and %d", minimum, maximum), maximum}}
	default: // contradictory policy: say both, rather than hide the contradiction
		return []quantity{
			{fmt.Sprintf("at least %d", minimum), minimum},
			{fmt.Sprintf("at most %d", maximum), maximum},
		}
	}
}
