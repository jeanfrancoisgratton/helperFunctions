// helperFunctions
// Written by J.F. Gratton (jean-francois@famillegratton.net)
// Original filename: password/helpers_test.go
//
// Role: tests for the exported conveniences of helpers.go.

package password

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestPasswordProfileJSON(t *testing.T) {
	data, err := json.Marshal(PasswordStrong)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"strong"` {
		t.Fatalf("Marshal = %s, want %q", data, `"strong"`)
	}

	var got PasswordProfile
	if err := json.Unmarshal([]byte(`"VERY_STRONG"`), &got); err != nil {
		t.Fatal(err)
	}
	if got != PasswordVeryStrong {
		t.Fatalf("Unmarshal = %v, want %v", got, PasswordVeryStrong)
	}
	if err := json.Unmarshal([]byte(`"invalid"`), &got); err == nil {
		t.Fatal("expected unknown profile error")
	}
}

func TestGetPasswordOptionsJSON(t *testing.T) {
	original := GetPasswordOptions{
		Retries:      2,
		Confirm:      true,
		ErrorMessage: "Try again",
		Profile:      PasswordStrong,
		PasswordComplexity: PasswordComplexityOptions{
			MinimumLength: 18,
			MinimumDigits: 2,
		},
	}
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded GetPasswordOptions
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Fatalf("JSON round-trip = %+v, want %+v", decoded, original)
	}
}

func TestPasswordProfileString(t *testing.T) {
	want := map[PasswordProfile]string{
		PasswordNone:        "none",
		PasswordBasic:       "basic",
		PasswordStandard:    "standard",
		PasswordStrong:      "strong",
		PasswordVeryStrong:  "very_strong",
		PasswordProfile(99): "unknown",
	}
	for profile, name := range want {
		if got := profile.String(); got != name {
			t.Errorf("PasswordProfile(%d).String() = %q, want %q", profile, got, name)
		}
	}
}

func TestPasswordProfileMarshalJSONRejectsUnknown(t *testing.T) {
	if _, err := json.Marshal(PasswordProfile(99)); err == nil {
		t.Fatal("expected an error when marshalling an invalid profile")
	}
}

func TestPasswordProfileJSONRoundTripsEveryProfile(t *testing.T) {
	for profile := range profileNames {
		data, err := json.Marshal(profile)
		if err != nil {
			t.Fatalf("Marshal(%v): %v", profile, err)
		}
		var got PasswordProfile
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("Unmarshal(%s): %v", data, err)
		}
		if got != profile {
			t.Errorf("round trip of %v gave %v", profile, got)
		}
	}
}

func TestPasswordProfileUnmarshalJSONRejectsNonStrings(t *testing.T) {
	var p PasswordProfile
	if err := json.Unmarshal([]byte(`3`), &p); err == nil {
		t.Fatal("expected an error: profiles are encoded by name, not by number")
	}
}

func TestExplainPasswordComplexity(t *testing.T) {
	tests := []struct {
		name string
		opts PasswordComplexityOptions
		want []string
	}{
		{"no constraints", PasswordComplexityOptions{}, []string{}},
		{"minimum length only", PasswordComplexityOptions{MinimumLength: 8},
			[]string{"Must be at least 8 characters long"}},
		{"maximum length only", PasswordComplexityOptions{MaximumLength: 64},
			[]string{"Must be at most 64 characters long"}},
		{"length range", PasswordComplexityOptions{MinimumLength: 8, MaximumLength: 12},
			[]string{"Must be between 8 and 12 characters long"}},
		{"exact length", PasswordComplexityOptions{MinimumLength: 10, MaximumLength: 10},
			[]string{"Must be exactly 10 characters long"}},
		{"singular nouns", PasswordComplexityOptions{MinimumLength: 1, MinimumLowerCase: 1, MinimumUpperCase: 1, MinimumDigits: 1, MinimumSpecialChars: 1},
			[]string{
				"Must be at least 1 character long",
				"Must contain at least 1 lowercase letter",
				"Must contain at least 1 uppercase letter",
				"Must contain at least 1 digit",
				"Must contain at least 1 special character (punctuation or symbol)",
			}},
		{"plural nouns", PasswordComplexityOptions{MinimumLowerCase: 2, MinimumUpperCase: 3, MinimumDigits: 4, MinimumSpecialChars: 5},
			[]string{
				"Must contain at least 2 lowercase letters",
				"Must contain at least 3 uppercase letters",
				"Must contain at least 4 digits",
				"Must contain at least 5 special characters (punctuation or symbols)",
			}},
		{"maximums only", PasswordComplexityOptions{MaximumLowerCase: 10, MaximumUpperCase: 1, MaximumDigits: 6, MaximumSpecialChars: 2},
			[]string{
				"Must contain at most 10 lowercase letters",
				"Must contain at most 1 uppercase letter",
				"Must contain at most 6 digits",
				"Must contain at most 2 special characters (punctuation or symbols)",
			}},
		{"ranges and exact counts", PasswordComplexityOptions{MinimumDigits: 2, MaximumDigits: 4, MinimumSpecialChars: 1, MaximumSpecialChars: 1},
			[]string{
				"Must contain between 2 and 4 digits",
				"Must contain exactly 1 special character (punctuation or symbol)",
			}},
		{"unconstrained classes are not mentioned", PasswordComplexityOptions{MinimumLength: 12, MinimumDigits: 1},
			[]string{
				"Must be at least 12 characters long",
				"Must contain at least 1 digit",
			}},
		{"contradictory policy is described faithfully", PasswordComplexityOptions{MinimumLength: 10, MaximumLength: 8},
			[]string{
				"Must be at least 10 characters long",
				"Must be at most 8 characters long",
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExplainPasswordComplexity(tt.opts)
			if got == nil {
				t.Fatal("result must never be nil")
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExplainPasswordComplexity(%+v)\n got: %q\nwant: %q", tt.opts, got, tt.want)
			}
		})
	}
}

func TestExplainPasswordComplexityBuiltInProfiles(t *testing.T) {
	want := map[PasswordProfile][]string{
		PasswordNone:  {},
		PasswordBasic: {"Must be at least 8 characters long"},
		PasswordStandard: {
			"Must be at least 12 characters long",
			"Must contain at least 1 lowercase letter",
			"Must contain at least 1 uppercase letter",
			"Must contain at least 1 digit",
			"Must contain at least 1 special character (punctuation or symbol)",
		},
		PasswordStrong: {
			"Must be at least 16 characters long",
			"Must contain at least 2 lowercase letters",
			"Must contain at least 2 uppercase letters",
			"Must contain at least 2 digits",
			"Must contain at least 2 special characters (punctuation or symbols)",
		},
		PasswordVeryStrong: {
			"Must be at least 20 characters long",
			"Must contain at least 2 lowercase letters",
			"Must contain at least 2 uppercase letters",
			"Must contain at least 2 digits",
			"Must contain at least 2 special characters (punctuation or symbols)",
		},
	}
	for profile, lines := range want {
		policy, err := GetPasswordProfile(profile)
		if err != nil {
			t.Fatal(err)
		}
		if got := ExplainPasswordComplexity(policy); !reflect.DeepEqual(got, lines) {
			t.Errorf("profile %v:\n got: %q\nwant: %q", profile, got, lines)
		}
	}
}

// Every constraint that is set must be explained, and none that is not: the
// number of explanations has to follow the number of enabled constraints.
func TestExplainPasswordComplexityOneRulePerConstraint(t *testing.T) {
	full := PasswordComplexityOptions{
		MinimumLength: 5, MinimumLowerCase: 1, MinimumUpperCase: 1, MinimumDigits: 1, MinimumSpecialChars: 1,
	}
	if got := len(ExplainPasswordComplexity(full)); got != 5 {
		t.Fatalf("got %d rules, want 5", got)
	}
	for _, rule := range ExplainPasswordComplexity(full) {
		if strings.TrimSpace(rule) == "" || strings.HasSuffix(rule, ".") {
			t.Errorf("rule %q must be non-empty and without a trailing period", rule)
		}
	}
}
