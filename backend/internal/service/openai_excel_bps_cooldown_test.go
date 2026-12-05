package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExcelBPSModelCooldownPreservesAccountAndModelIsolation(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{
		ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth,
		Extra: map[string]any{
			"openai_excel_bps":        true,
			"openai_excel_bps_models": []string{"bps-model", "other-bps-model"},
		},
	}
	require.True(t, account.IsExcelBPSEnabledForModel("bps-model"))
	svc.coolDownExcelBPSModel(account, "bps-model")
	require.True(t, svc.isExcelBPSModelCoolingDown(account, "bps-model"))
	require.False(t, svc.isExcelBPSModelCoolingDown(account, "other-bps-model"))
	require.False(t, svc.isExcelBPSModelCoolingDown(account, "native-model"))
	otherAccount := *account
	otherAccount.ID = 2
	require.False(t, svc.isExcelBPSModelCoolingDown(&otherAccount, "bps-model"))

	key := excelBPSModelKey{accountID: account.ID, model: "bps-model"}
	svc.excelBPSModelCooldowns.mu.Lock()
	svc.excelBPSModelCooldowns.until[key] = time.Now().Add(-time.Second)
	svc.excelBPSModelCooldowns.mu.Unlock()
	require.False(t, svc.isExcelBPSModelCoolingDown(account, "bps-model"))
	svc.excelBPSModelCooldowns.mu.Lock()
	_, exists := svc.excelBPSModelCooldowns.until[key]
	svc.excelBPSModelCooldowns.mu.Unlock()
	require.False(t, exists)
}

func TestExcelBPSRateLimitFailoverPreservesClientContract(t *testing.T) {
	err := newExcelBPSRateLimitedFailoverError("120")
	require.Equal(t, http.StatusTooManyRequests, err.StatusCode)
	require.Equal(t, http.StatusTooManyRequests, err.ClientStatusCode)
	require.Equal(t, ExcelBPSRateLimitedReason, err.Reason)
	require.Equal(t, NextAccountRetry, err.NextAccountAction)
	require.Equal(t, "120", err.ResponseHeaders.Get("Retry-After"))
	for _, invalid := range []string{"", "-1", "not-a-date", "120\r\nX-Injected: true"} {
		t.Run(invalid, func(t *testing.T) {
			err := newExcelBPSRateLimitedFailoverError(invalid)
			require.Empty(t, err.ResponseHeaders)
			require.Equal(t, NextAccountRetry, err.NextAccountAction)
		})
	}
}
