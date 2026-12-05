package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type protocolSettingStore struct {
	SettingRepository
	values map[string]string
}

func (r *protocolSettingStore) GetMultiple(context.Context, []string) (map[string]string, error) {
	return r.values, nil
}
func (r *protocolSettingStore) GetValue(_ context.Context, key string) (string, error) {
	return r.values[key], nil
}
func (r *protocolSettingStore) SetMultiple(_ context.Context, values map[string]string) error {
	if r.values == nil {
		r.values = make(map[string]string)
	}
	for k, v := range values {
		r.values[k] = v
	}
	return nil
}

func TestGatewayProtocolSettingsRuntimeRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := NewSettingService(&protocolSettingStore{}, nil)
	current, err := s.GetGatewayProtocolSettings(ctx)
	require.NoError(t, err)
	require.True(t, current.ExcelBPSEnabled)
	require.False(t, current.PrismEnabled)
	current.PrismEnabled, current.Recover400, current.Recover409 = true, true, true
	require.Error(t, s.SaveGatewayProtocolSettings(ctx, *current))
	current.PrismAPIKey = "secret-bridge-fixture"
	require.NoError(t, s.SaveGatewayProtocolSettings(ctx, *current))
	current, err = s.GetGatewayProtocolSettings(ctx)
	require.NoError(t, err)
	require.True(t, current.PrismKeyConfigured)
	raw, err := json.Marshal(current)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "secret-bridge-fixture")
	require.NoError(t, s.SaveGatewayProtocolSettings(ctx, *current))
	runtime := s.GetPrismBrowserRuntime(ctx)
	require.True(t, runtime.Enabled)
	require.Equal(t, "secret-bridge-fixture", runtime.APIKey)
	require.True(t, s.IsOpenAI400OmitEncryptedHistoryEnabled(ctx))
	require.True(t, s.IsOpenAI409OmitEncryptedHistoryEnabled(ctx))
	current.PrismBaseURL = "http://example.com:8319/v1"
	require.Error(t, s.SaveGatewayProtocolSettings(ctx, *current))
	require.Equal(t, runtime, s.GetPrismBrowserRuntime(ctx))
	current.PrismBaseURL = "http://127.0.0.1:8319/v1"
	current.ExcelImageBaseURL = "http://127.0.0.1"
	require.Error(t, s.SaveGatewayProtocolSettings(ctx, *current))
}
