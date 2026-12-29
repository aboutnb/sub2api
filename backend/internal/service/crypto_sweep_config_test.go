package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	solanago "github.com/gagliardetto/solana-go"
	"github.com/stretchr/testify/require"
)

func TestCryptoSweepConfigDefaultsDisabledAndZeroCapped(t *testing.T) {
	repo := &cryptoDepositSettingsRepoStub{}
	service := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("k", payment.AES256KeySize)))
	config, err := service.GetSweepAdminConfig(context.Background())
	require.NoError(t, err)
	require.False(t, config.Enabled)
	require.Len(t, config.Networks, 5)
	for _, network := range config.Networks {
		require.False(t, network.Enabled)
		require.Empty(t, network.ApprovedTarget)
		require.Empty(t, network.MaxGasFeeWei)
		require.Equal(t, map[string]string{"bsc": "2000000000000000", "ethereum": "8000000000000000", "polygon": "500000000000000000", "plasma": "5000000000000000"}[network.Chain], network.GasTopUpWei)
		if network.Chain == "solana" {
			require.Equal(t, "1", network.SweepMinPerAddress)
		} else {
			require.Equal(t, "3", network.SweepMinPerAddress)
		}
		require.Zero(t, network.DailyGasTopUpCount)
		require.Empty(t, network.DailyGasTopUpWei)
		require.Zero(t, network.DailySweepCount)
		require.Empty(t, network.DailySweepAmountCNY)
	}
	withoutKey := NewCryptoDepositConfigService(repo, nil)
	defaultWithoutKey, err := withoutKey.GetSweepAdminConfig(context.Background())
	require.NoError(t, err, "an absent sweep setting is safe to report as disabled without a key")
	require.False(t, defaultWithoutKey.Enabled)
}

func TestCryptoSweepConfigRequiresLimitsAndConfirmedDestination(t *testing.T) {
	ctx := context.Background()
	key := []byte(strings.Repeat("k", payment.AES256KeySize))
	repo := &cryptoDepositSettingsRepoStub{}
	service := NewCryptoDepositConfigService(repo, key)
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	plain, err := json.Marshal(cryptoWalletVault{Version: 1, DepositMnemonic: depositMnemonic, HotMnemonic: hotMnemonic})
	require.NoError(t, err)
	vaultCiphertext, err := payment.SealSecret(string(plain), key)
	require.NoError(t, err)
	repo.values = map[string]string{cryptoWalletVaultSettingKey: vaultCiphertext}
	depositNetwork := CryptoDepositAdminNetwork{
		Chain: cryptoChainBSC, Enabled: true, RPCURL: "https://rpc.example", ChainID: 56, Confirmations: 3,
		Assets:     []CryptoDepositAdminAsset{{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18, RateCNY: "7"}},
		RateSource: "isolated fixture", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600,
		MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600,
	}
	_, err = service.Update(ctx, CryptoDepositAdminConfig{Enabled: true, Networks: []CryptoDepositAdminNetwork{depositNetwork}})
	require.NoError(t, err)
	defaults := CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{{Chain: cryptoChainBSC, Enabled: true}}}
	_, err = service.UpdateSweepAdminConfig(ctx, 1, defaults)
	require.ErrorContains(t, err, "max gas fee")

	configured := CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{{
		Chain: cryptoChainBSC, Enabled: true, MaxGasFeeWei: "5000000000000000", GasTopUpWei: "10000000000000000",
		DailyGasTopUpCount: 2, DailyGasTopUpWei: "20000000000000000", DailySweepCount: 10, DailySweepAmountCNY: "1000.00",
	}}}
	_, err = service.UpdateSweepAdminConfig(ctx, 42, configured)
	require.Error(t, err)
	const target = "0x1111111111111111111111111111111111111111"
	t.Setenv("CRYPTO_FORWARDER_OPERATOR_KEY", strings.Repeat("2", 64))
	wallet, err := service.WalletStatus(ctx)
	require.NoError(t, err)
	unapproved := configured.Networks[0]
	unapproved.ApprovedTarget = wallet.HotEVMAddress
	require.False(t, wallet.approvesSweep(unapproved))
	_, err = service.UpdateSweepAdminConfig(ctx, 42, CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{unapproved}})
	require.ErrorContains(t, err, "reload")
	for _, invalid := range []string{wallet.HotEVMAddress, wallet.OperatorEVMAddress, depositNetwork.Assets[0].Contract, "0x" + strings.Repeat("0", 40), "0x123", "0x52908400098527886E0F7030069857D2E4169Ee7"} {
		n := configured.Networks[0]
		n.Destination, n.ConfirmDestination = invalid, invalid
		_, err = service.UpdateSweepAdminConfig(ctx, 42, CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{n}})
		require.Error(t, err, invalid)
	}
	for _, invalid := range []string{"Vote111111111111111111111111111111111111111", strings.Repeat("1", 32), strings.Repeat("2", 1000), solanago.TokenProgramID.String()} {
		_, err = normalizeSweepDestination("solana", invalid, wallet)
		require.Error(t, err, invalid)
	}
	configured.Networks[0].Destination = target
	_, err = service.UpdateSweepAdminConfig(ctx, 42, configured)
	require.ErrorContains(t, err, "confirm the full")
	configured.Networks[0].ConfirmDestination = target
	updated, err := service.UpdateSweepAdminConfig(ctx, 42, configured)
	require.NoError(t, err)
	require.True(t, updated.Enabled)
	require.Len(t, updated.Networks, 1)
	require.Equal(t, 42, int(updated.Networks[0].ApprovedBy))
	require.False(t, updated.Networks[0].ApprovedAt.IsZero())
	require.Equal(t, target, updated.Networks[0].ApprovedTarget)
	require.Empty(t, updated.Networks[0].ConfirmDestination)
	require.Equal(t, target, updated.Networks[0].Destination)
	_, err = service.UpdateSweepAdminConfig(ctx, 42, configured)
	require.ErrorContains(t, err, "reload")
	require.NotContains(t, repo.values[cryptoSweepConfigSettingKey], updated.Networks[0].ApprovedTarget, "sweep config must be encrypted at rest")

	loaded, err := service.GetSweepAdminConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, updated, loaded)
	disabled, err := service.UpdateSweepAdminConfig(ctx, 43, CryptoSweepAdminConfig{})
	require.NoError(t, err)
	require.Equal(t, target, disabled.Networks[0].ApprovedTarget)
	require.False(t, disabled.Networks[0].Enabled)
	statusDisabled, err := service.WalletStatus(ctx)
	require.NoError(t, err)
	require.False(t, statusDisabled.approvesSweep(loaded.Networks[0]))
	_, err = service.UpdateSweepAdminConfig(ctx, 43, *loaded)
	require.NoError(t, err)
	legacy := loaded.Networks[0]
	legacy.ApprovedTarget = wallet.HotEVMAddress
	legacy.Destination = ""
	legacyJSON, err := json.Marshal(CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{legacy}})
	require.NoError(t, err)
	repo.values[cryptoSweepConfigSettingKey], err = payment.SealSecret(string(legacyJSON), key)
	require.NoError(t, err)
	legacyCfg, err := service.GetSweepAdminConfig(ctx)
	require.NoError(t, err)
	require.Equal(t, wallet.HotEVMAddress, legacyCfg.Networks[0].Destination)
	_, err = service.UpdateSweepAdminConfig(ctx, 42, *legacyCfg)
	require.NoError(t, err)

	badSolana := CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{{Chain: cryptoChainSolana, Enabled: true}}}
	_, err = service.UpdateSweepAdminConfig(ctx, 42, badSolana)
	require.ErrorContains(t, err, "deposit network must be enabled")

	solanaDeposit := CryptoDepositAdminNetwork{
		Chain: cryptoChainSolana, Enabled: true, RPCURL: "https://solana-rpc.example", Confirmations: 1,
		Assets: []CryptoDepositAdminAsset{
			{Symbol: "USDT", Contract: "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", Decimals: 6, RateCNY: "7"},
			{Symbol: "USDC", Contract: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", Decimals: 6, RateCNY: "7"},
			{Symbol: "SOL", Native: true, Decimals: 9, RateCNY: "700"},
		}, RateSource: "isolated fixture", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	_, err = service.Update(ctx, CryptoDepositAdminConfig{Enabled: true, Networks: []CryptoDepositAdminNetwork{depositNetwork, solanaDeposit}})
	require.NoError(t, err)
	solanaSweep := CryptoSweepAdminConfig{Enabled: true, Networks: []CryptoSweepAdminNetwork{{
		Chain: cryptoChainSolana, Enabled: true, MaxFeeLamports: "5000", MaxAccountRent: "3000000", RetainLamports: "10000",
		DailyFeeLamports: "50000", DailyAccountRent: "6000000", DailySweepCount: 10, DailySweepAmountCNY: "1000",
	}}}
	solanaSweep.Networks[0].Destination = solanago.NewWallet().PublicKey().String()
	solanaSweep.Networks[0].ConfirmDestination = solanaSweep.Networks[0].Destination
	updatedSolana, err := service.UpdateSweepAdminConfig(ctx, 42, solanaSweep)
	require.NoError(t, err)
	require.Equal(t, "solana", updatedSolana.Networks[0].Chain)
	status, err := service.WalletStatus(ctx)
	require.NoError(t, err)
	require.NotEqual(t, status.HotSolanaAddress, updatedSolana.Networks[0].ApprovedTarget)
	require.Equal(t, solanaSweep.Networks[0].Destination, updatedSolana.Networks[0].ApprovedTarget)
	require.True(t, status.SweepReady)
	require.NoError(t, validateCryptoSolanaSweepLimits(updatedSolana.Networks[0]))
}

func TestCryptoSweepLimitParserRejectsZeroMalformedAndExcessPrecision(t *testing.T) {
	require.NoError(t, validateCryptoSweepLimits(CryptoSweepAdminNetwork{
		MaxGasFeeWei: "1", GasTopUpWei: "1", DailyGasTopUpCount: 1, DailyGasTopUpWei: "1", DailySweepCount: 1,
		DailySweepAmountCNY: "0.00000001",
	}))
	for _, test := range []CryptoSweepAdminNetwork{
		{MaxGasFeeWei: "0", GasTopUpWei: "1", DailyGasTopUpCount: 1, DailyGasTopUpWei: "1", DailySweepCount: 1, DailySweepAmountCNY: "1"},
		{MaxGasFeeWei: "1", GasTopUpWei: "1", DailyGasTopUpCount: 0, DailyGasTopUpWei: "1", DailySweepCount: 1, DailySweepAmountCNY: "1"},
		{MaxGasFeeWei: "1", GasTopUpWei: "1", DailyGasTopUpCount: 1, DailyGasTopUpWei: "1", DailySweepCount: 1, DailySweepAmountCNY: "1.000000001"},
		{MaxGasFeeWei: "1", GasTopUpWei: "1", DailyGasTopUpCount: 1, DailyGasTopUpWei: "1", DailySweepCount: 1, DailySweepAmountCNY: "10000000000000000000000"},
	} {
		require.Error(t, validateCryptoSweepLimits(test))
	}
}

func TestCryptoSolanaSweepLimitsFailClosed(t *testing.T) {
	valid := CryptoSweepAdminNetwork{
		Chain: cryptoChainSolana, Enabled: true, MaxFeeLamports: "5000", MaxAccountRent: "3000000",
		RetainLamports: "10000", DailyFeeLamports: "50000", DailyAccountRent: "6000000",
		DailySweepCount: 1, DailySweepAmountCNY: "1",
	}
	require.NoError(t, validateCryptoSolanaSweepLimits(valid))
	for _, mutate := range []func(*CryptoSweepAdminNetwork){
		func(config *CryptoSweepAdminNetwork) { config.MaxFeeLamports = "0" },
		func(config *CryptoSweepAdminNetwork) { config.DailyFeeLamports = "0" },
		func(config *CryptoSweepAdminNetwork) { config.DailyAccountRent = "0" },
		func(config *CryptoSweepAdminNetwork) { config.RetainLamports = "1.5" },
		func(config *CryptoSweepAdminNetwork) { config.DailySweepCount = 0 },
		func(config *CryptoSweepAdminNetwork) { config.DailySweepAmountCNY = "0" },
	} {
		candidate := valid
		mutate(&candidate)
		require.Error(t, validateCryptoSolanaSweepLimits(candidate))
	}
}
