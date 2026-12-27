package security

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequiredScopes(t *testing.T) {
	required := []string{"read", "write", "share"}
	for name, validate := range map[string]func([]string) error{
		"basic":   (&BasicScheme{RequiredScopes: required}).Validate,
		"api key": (&APIKeyScheme{RequiredScopes: required}).Validate,
		"jwt":     (&JWTScheme{RequiredScopes: required}).Validate,
		"oauth2":  (&OAuth2Scheme{RequiredScopes: required}).Validate,
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, validate([]string{"other", "share", "write", "read"}))
			require.EqualError(t, validate([]string{"write", "write"}), "missing scopes: read, share")
		})
	}
}
