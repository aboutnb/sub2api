//go:build unit

package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/stretchr/testify/require"
)

func TestPaymentRetiredProviderExcludedWithoutDeletingHistory(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	key := []byte(webhookProviderTestEncryptionKey)
	svc := NewPaymentConfigService(client, &paymentConfigSettingRepoStub{values: map[string]string{}}, key)
	config := encryptWebhookProviderConfig(t, map[string]string{
		"pid": "test", "pkey": "test-secret", "apiBase": "https://pay.example.com",
	})
	retired, err := client.PaymentProviderInstance.Create().
		SetProviderKey("bepusdt").SetName("retired").SetConfig(config).
		SetSupportedTypes("usdt.polygon").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	active, err := client.PaymentProviderInstance.Create().
		SetProviderKey(payment.TypeEasyPay).SetName("GM").SetConfig(config).
		SetSupportedTypes("usdt_trc20,alipay").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	createPendingProviderConfigOrder(t, ctx, client, retired)
	historical, err := client.PaymentOrder.Query().Only(ctx)
	require.NoError(t, err)
	historical, err = historical.Update().SetPaymentType("usdt.polygon").Save(ctx)
	require.NoError(t, err)

	methods, err := svc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	require.NotContains(t, methods.Methods, "usdt.polygon")
	require.Contains(t, methods.Methods, "usdt_trc20")
	require.Contains(t, methods.Methods, "alipay")
	limits, err := svc.GetMethodLimits(ctx, []string{"usdt.polygon", "usdt_trc20"})
	require.NoError(t, err)
	require.Len(t, limits, 1)
	require.Equal(t, "usdt_trc20", limits[0].PaymentType)
	instances, err := svc.ListProviderInstances(ctx)
	require.NoError(t, err)
	require.Len(t, instances, 1)
	require.Equal(t, active.ID, instances[0].ID)
	_, err = provider.CreateProvider("bepusdt", "retired", nil)
	require.Error(t, err)
	_, err = svc.CreateProviderInstance(ctx, CreateProviderInstanceRequest{
		ProviderKey: "bepusdt", Name: "retired", SupportedTypes: []string{"usdt.polygon"},
	})
	require.Error(t, err)
	lb := payment.NewDefaultLoadBalancer(client, key)
	_, err = lb.SelectInstance(ctx, "", "usdt.polygon", payment.StrategyRoundRobin, 10)
	require.Error(t, err)
	selected, err := lb.SelectInstance(ctx, "", "usdt_trc20", payment.StrategyRoundRobin, 10)
	require.NoError(t, err)
	require.Equal(t, strconv.FormatInt(active.ID, 10), selected.InstanceID)

	orders := &PaymentService{entClient: client}
	readback, err := orders.GetOrder(ctx, historical.ID, historical.UserID)
	require.NoError(t, err)
	require.Equal(t, historical.OutTradeNo, readback.OutTradeNo)
	require.Equal(t, historical.Status, readback.Status)
	preserved, err := client.PaymentProviderInstance.Get(ctx, retired.ID)
	require.NoError(t, err)
	require.Equal(t, config, preserved.Config)
}
