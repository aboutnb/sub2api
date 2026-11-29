//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestProfitOperationsIncomeCostAndModelScope(t *testing.T) {
	ctx := context.Background()
	user := mustCreateUser(t, integrationEntClient, &service.User{Email: fmt.Sprintf("profit-%d@test.invalid", time.Now().UnixNano())})
	key := mustCreateApiKey(t, integrationEntClient, &service.APIKey{UserID: user.ID, Key: fmt.Sprintf("profit-fixture-%d", user.ID), Name: "fixture"})
	multiplier := 99.0
	account := mustCreateAccount(t, integrationEntClient, &service.Account{
		Name: "profit-fixture", Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		RateMultiplier: &multiplier, Extra: map[string]any{"cost_multiplier": 0.25},
		Credentials: map[string]any{"base_url": "https://supplier.example/v1", "api_key": "synthetic-not-for-display"},
	})
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM usage_logs WHERE account_id=$1`, account.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id=$1`, account.ID)
		_, _ = integrationDB.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, user.ID)
	})
	now := time.Now().UTC().Truncate(time.Second)
	for i, row := range []struct{ standard, income float64 }{{10, 4}, {2, 0}} {
		_, err := integrationDB.ExecContext(ctx, `INSERT INTO usage_logs(user_id,api_key_id,account_id,request_id,model,requested_model,upstream_model,total_cost,actual_cost,account_stats_cost,account_rate_multiplier,created_at)
 VALUES($1,$2,$3,$4,'recorded-model','public-model','upstream-model',$5,$6,100,99,$7)`,
			user.ID, key.ID, account.ID, fmt.Sprintf("profit-%d-%d", account.ID, i), row.standard, row.income, now.Add(-time.Hour))
		require.NoError(t, err)
	}
	repo := &channelRepository{db: integrationDB}
	query := service.UpstreamOperationsFilter{From: now.Add(-24 * time.Hour), Until: now, AccountID: account.ID, Dimension: "model", ModelScope: "public", Sort: "requests", Direction: "desc", Page: 1, PageSize: 20}
	for _, scope := range []struct{ scope, model string }{{"public", "public-model"}, {"recorded", "recorded-model"}, {"upstream", "upstream-model"}} {
		query.ModelScope, query.Model = scope.scope, scope.model
		out, err := repo.ReadProfitOperations(ctx, query)
		require.NoError(t, err)
		var report struct {
			Summary struct {
				Requests int      `json:"requests"`
				Income   float64  `json:"request_income"`
				Cost     *float64 `json:"estimated_cost"`
				Profit   *float64 `json:"estimated_profit"`
			}
			Rows []struct {
				Key string `json:"key"`
			}
		}
		require.NoError(t, json.Unmarshal(out.Usage, &report))
		require.Equal(t, 2, report.Summary.Requests)
		require.Equal(t, 4.0, report.Summary.Income)
		require.NotNil(t, report.Summary.Cost)
		require.InDelta(t, 3, *report.Summary.Cost, 1e-9)
		require.NotNil(t, report.Summary.Profit)
		require.InDelta(t, 1, *report.Summary.Profit, 1e-9)
		require.Len(t, report.Rows, 1)
		require.Equal(t, scope.model, report.Rows[0].Key)
		require.NotContains(t, string(out.Usage), "synthetic-not-for-display")
	}
}
