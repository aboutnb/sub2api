package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type astraRuntimeSettingsRepo struct {
	SettingRepository
	value string
}

func (r *astraRuntimeSettingsRepo) GetValue(context.Context, string) (string, error) {
	return r.value, nil
}
func (r *astraRuntimeSettingsRepo) Set(_ context.Context, _ string, value string) error {
	r.value = value
	return nil
}

func TestAstraSettingsReachProductionRuntime(t *testing.T) {
	cfg := &config.Config{}
	initial := config.AstraRoutingSettings{Revision: "persisted", CookiePool: config.CodexGatewayPinConfig{
		Enabled: true, SourceAccountIDs: []int64{1}, TargetAccountIDs: []int64{2},
	}}
	raw, err := json.Marshal(initial)
	require.NoError(t, err)
	repo := &astraRuntimeSettingsRepo{value: string(raw)}
	settings := NewSettingService(repo, cfg)
	require.True(t, cfg.HasAstraRoutingLoader())
	require.Equal(t, initial, cfg.AstraRouting(context.Background()))
	saved, err := settings.SetAstraRouting(context.Background(), config.AstraRoutingSettings{})
	require.NoError(t, err)
	require.Equal(t, saved, cfg.AstraRouting(context.Background()), "saved settings must immediately replace the cached runtime view")
	require.False(t, cfg.AstraRouting(context.Background()).CookiePool.Enabled)
}
