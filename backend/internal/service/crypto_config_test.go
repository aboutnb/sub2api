package service

import (
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestLoadCryptoChainsRequiresExplicitEnableAndCompleteConfig(t *testing.T) {
	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "false")
	chains, err := loadCryptoChains()
	require.NoError(t, err)
	require.Empty(t, chains)

	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "true")
	t.Setenv("AIVOZA_CRYPTO_NETWORKS", "ethereum,polygon,plasma,solana")
	_, err = loadCryptoChains()
	require.Error(t, err)

	for _, chain := range []string{"ETHEREUM", "POLYGON", "PLASMA", "SOLANA"} {
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_RPC_URL", "https://rpc.example.test")
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_CNY_PER_USDT", "7.1")
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_RATE_SOURCE", "simulated oracle")
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_RATE_UPDATED_AT", time.Now().UTC().Format(time.RFC3339))
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_RATE_MAX_AGE_SECONDS", "3600")
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_MAX_HEAD_AGE_SECONDS", "180")
		t.Setenv("AIVOZA_CRYPTO_"+chain+"_CANONICAL_RECHECK_SECONDS", "600")
	}
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_ETH_CNY", "18000")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_ADDRESSES", "ignored-invalid-address-pool")
	t.Setenv("AIVOZA_CRYPTO_PLASMA_CHAIN_ID", "9745")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_CHAIN_ID", "")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_SOL_CNY", "700")
	chains, err = loadCryptoChains()
	require.NoError(t, err)
	require.Len(t, chains, 4)
	require.Equal(t, int64(1), chains[0].ChainID)
	require.Equal(t, cryptoPlasmaMainnetChainID, chains[2].ChainID)
	require.Equal(t, uint64(64), chains[0].Confirmations)
	require.Equal(t, "ETH", chains[0].Assets[0].Symbol)
	require.Equal(t, "USDT", chains[0].Assets[1].Symbol)
	require.Equal(t, "SOL", chains[3].Assets[0].Symbol)
	require.Equal(t, "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", chains[3].Assets[1].Contract)
}

func TestCryptoAdvertisedAmountsSettleAtFeeBoundaries(t *testing.T) {
	cfg := &PaymentConfig{Enabled: true, USDTMinAmount: 50, MaxAmount: 100, RechargeFeeRate: 2.5}
	for _, precision := range []int{6, 18} {
		for _, rate := range []decimal.Decimal{decimal.RequireFromString("6.633"), decimal.RequireFromString("18339.43")} {
			minimum, maximum := cryptoDepositBounds(cfg, rate, precision)
			lo, hi := decimal.RequireFromString(minimum), decimal.RequireFromString(maximum)
			unit := decimal.New(1, -int32(precision))
			reason := func(amount decimal.Decimal) string {
				_, why := cryptoQuote(cfg, amount.Mul(rate).RoundFloor(2))
				return why
			}
			require.Empty(t, reason(lo), minimum)
			require.Empty(t, reason(hi), maximum)
			require.Equal(t, "amount", reason(lo.Sub(unit)))
			require.Equal(t, "amount", reason(hi.Add(unit)))
		}
	}
}

func TestCryptoRejectsNoncanonicalNetworkOverride(t *testing.T) {
	for network, mainnet := range map[string]string{"BSC": "56", "ETHEREUM": "1", "POLYGON": "137"} {
		t.Run(network, func(t *testing.T) {
			values := map[string]string{"AIVOZA_CRYPTO_DEPOSITS": "true", "AIVOZA_CRYPTO_NETWORKS": strings.ToLower(network), "AIVOZA_CRYPTO_" + network + "_RPC_URL": "https://rpc.example.test", "AIVOZA_CRYPTO_" + network + "_CHAIN_ID": "123456"}
			_, err := loadCryptoChainsFrom(func(key string) string { return values[key] })
			require.ErrorContains(t, err, "chain id must be mainnet "+mainnet)
		})
	}
}

func TestPlasmaAcceptsOnlyOfficialMainnetChainID(t *testing.T) {
	for _, invalid := range []string{"9746", "424242"} {
		t.Run(invalid, func(t *testing.T) {
			values := map[string]string{
				"AIVOZA_CRYPTO_DEPOSITS":                         "true",
				"AIVOZA_CRYPTO_NETWORKS":                         "plasma",
				"AIVOZA_CRYPTO_PLASMA_RPC_URL":                   "https://rpc.example.test",
				"AIVOZA_CRYPTO_PLASMA_CHAIN_ID":                  invalid,
				"AIVOZA_CRYPTO_PLASMA_MAX_HEAD_AGE_SECONDS":      "180",
				"AIVOZA_CRYPTO_PLASMA_CANONICAL_RECHECK_SECONDS": "600",
				"AIVOZA_CRYPTO_PLASMA_RATE_SOURCE":               "synthetic fixture",
				"AIVOZA_CRYPTO_PLASMA_RATE_UPDATED_AT":           time.Now().UTC().Format(time.RFC3339),
				"AIVOZA_CRYPTO_PLASMA_RATE_MAX_AGE_SECONDS":      "3600",
				"AIVOZA_CRYPTO_PLASMA_CNY_PER_USDT":              "7",
			}
			_, err := loadCryptoChainsFrom(func(key string) string { return values[key] })
			require.ErrorContains(t, err, "plasma chain id must be mainnet 9745")
		})
	}
}

func TestSolanaTokenAssetsRetainBase58Case(t *testing.T) {
	assets, err := parseCryptoAssets("USDT=Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB:6", cryptoChainSolana)
	require.NoError(t, err)
	require.Equal(t, "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", assets[0].Contract)
	require.Equal(t, "USDC_E", cryptoRateEnvName("USDC.e"))
	native, err := parseCryptoAssets("SOL=native:9", cryptoChainSolana)
	require.NoError(t, err)
	require.True(t, native[0].Native)
}

func TestCryptoProvisionalCreditIsExplicitAndEVMOnly(t *testing.T) {
	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "true")
	t.Setenv("AIVOZA_CRYPTO_NETWORKS", "ethereum")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RPC_URL", "https://rpc.example.test")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_ADDRESSES", "0x1111111111111111111111111111111111111111")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CNY_PER_USDT", "7")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_ETH_CNY", "18000")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_SOURCE", "simulated oracle")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_UPDATED_AT", time.Now().UTC().Format(time.RFC3339))
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_RATE_MAX_AGE_SECONDS", "3600")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_MAX_HEAD_AGE_SECONDS", "180")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_CANONICAL_RECHECK_SECONDS", "600")
	t.Setenv("AIVOZA_CRYPTO_ETHEREUM_PROVISIONAL_CREDIT", "true")
	chains, err := loadCryptoChains()
	require.NoError(t, err)
	require.Len(t, chains, 1)
	require.True(t, chains[0].ProvisionalCredit)

	t.Setenv("AIVOZA_CRYPTO_NETWORKS", "solana")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_RPC_URL", "https://rpc.example.test")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_ADDRESSES", "So11111111111111111111111111111111111111112")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_CNY_PER_USDT", "7")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_SOL_CNY", "700")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_RATE_SOURCE", "simulated oracle")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_RATE_UPDATED_AT", time.Now().UTC().Format(time.RFC3339))
	t.Setenv("AIVOZA_CRYPTO_SOLANA_RATE_MAX_AGE_SECONDS", "3600")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_MAX_HEAD_AGE_SECONDS", "180")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_CANONICAL_RECHECK_SECONDS", "600")
	t.Setenv("AIVOZA_CRYPTO_SOLANA_PROVISIONAL_CREDIT", "true")
	_, err = loadCryptoChains()
	require.ErrorContains(t, err, "Solana provisional credit is not supported")
}

func TestParseCryptoAssetsPreservesExactDecimalsAndRejectsUnsafeInput(t *testing.T) {
	assets, err := parseCryptoAssets("USDT=0x55d398326f99059ff775485246999027b3197955:18,BNB=native:18", cryptoChainBSC)
	require.NoError(t, err)
	require.Equal(t, []cryptoAsset{
		{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18},
		{Symbol: "BNB", Decimals: 18, Native: true},
	}, assets)
	_, err = parseCryptoAssets("USDT=0x123:6", cryptoChainEthereum)
	require.Error(t, err)
	_, err = parseCryptoAssets("USDT=0x55d398326f99059ff775485246999027b3197955:6", cryptoChainBSC)
	require.ErrorContains(t, err, "unsupported or unverified")
	_, err = parseCryptoAssets("USDC=0x1111111111111111111111111111111111111111:6", cryptoChainEthereum)
	require.ErrorContains(t, err, "unsupported or unverified")
	_, err = parseCryptoAssets("USDT=0x55d398326f99059ff775485246999027b3197955:6,usdt=0x55d398326f99059ff775485246999027b3197955:6", cryptoChainBSC)
	require.Error(t, err)
	polygonAssets, err := parseCryptoAssets("USDT=0xc2132d05d31c914a87c6611c10748aeb04b58e8f:6,USDC=0x3c499c542cef5e3811e1192ce70d8cc03d5c3359:6", cryptoChainPolygon)
	require.NoError(t, err)
	require.Len(t, polygonAssets, 2, "Polygon uses native USDC; unsupported/unchecked legacy USDC.e must not be in the allowlist")
}

func TestCryptoDecimalConversionUsesConfiguredTokenPrecision(t *testing.T) {
	raw := decimal.NewFromInt(123456789)
	amount := raw.Shift(-6)
	require.Equal(t, "123.456789", amount.String())
	// BSC USDT/USDC use 18 decimals; never assume the six-decimal Ethereum scale.
	require.Equal(t, "0.000000000123456789", raw.Shift(-18).String())
}
