package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPaymentProviderSupportedTypesMigration(t *testing.T) {
	content, err := FS.ReadFile("431_payment_provider_supported_types_text.sql")
	require.NoError(t, err)
	sql := strings.ToLower(strings.Join(strings.Fields(string(content)), " "))
	require.Contains(t, sql, "alter table payment_provider_instances alter column supported_types type text;")
	require.NotContains(t, sql, "drop ")
	require.NotContains(t, sql, "update ")
}
