// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: password/password_options_test.go
//
// Role: tests for the public API of password_options.go.

package password

import (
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
