package service

import "testing"

func TestAPIKeyContextPolicyLegacyCompatibility(t *testing.T) {
	allow, deny := true, false
	for _, tc := range []struct {
		name string
		key  *APIKey
		want bool
	}{
		{"nil", nil, false},
		{"legacy", &APIKey{}, false},
		{"explicit allow", &APIKey{AllowLongContext: &allow}, false},
		{"explicit deny", &APIKey{AllowLongContext: &deny}, true},
		{"limit", &APIKey{ContextTokenLimit: 1000}, true},
		{"limit overrides allow", &APIKey{AllowLongContext: &allow, ContextTokenLimit: 1000}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.key.RequiresContextCheck(); got != tc.want {
				t.Fatalf("RequiresContextCheck() = %v, want %v", got, tc.want)
			}
		})
	}
}
