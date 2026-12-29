package service

import (
	"context"
	"encoding/json"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestCryptoWalletAdminEVMAddressPolicy(t *testing.T) {
	v1 := forwarderPin{Version: 1, Hub: common.Address{19: 1}, Init: common.Hash{31: 2}, Runtime: common.Hash{31: 3}}
	v2 := forwarderPin{Version: 2, Hub: common.Address{19: 4}, Init: common.Hash{31: 5}, Runtime: common.Hash{31: 6}, Implementation: common.Hash{31: 7}}
	pins := func(entries ...forwarderPin) string {
		raw, err := json.Marshal(entries)
		require.NoError(t, err)
		return string(raw)
	}
	for _, tc := range []struct{ name, config, rotate, want string }{
		{"hd", "", "", `{"mode":"hd","auto_rotate":false,"historical_hub_count":0}`},
		{"bad rotation", "", "true", `{"mode":"invalid","auto_rotate":false,"historical_hub_count":0}`},
		{"malformed", "not-json", "", `{"mode":"invalid","auto_rotate":false,"historical_hub_count":0}`},
		{"hub v1", pins(v1), "false", `{"mode":"forwarder","hub_version":1,"hub_address":"` + v1.Hub.Hex() + `","auto_rotate":false,"historical_hub_count":0}`},
		{"hub v2", pins(v2, v1), "true", `{"mode":"forwarder","hub_version":2,"hub_address":"` + v2.Hub.Hex() + `","auto_rotate":true,"historical_hub_count":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", tc.config)
			t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", tc.rotate)
			ctx := context.Background()
			cfg := &CryptoDepositConfigService{}
			internal, err := cfg.WalletStatus(ctx)
			require.NoError(t, err)
			require.Nil(t, internal.EVMAddressPolicy)
			for _, svc := range []*PaymentService{{}, {cryptoConfigService: cfg}} {
				status, err := svc.GetCryptoWalletAdminStatus(ctx)
				require.NoError(t, err)
				raw, err := json.Marshal(status)
				require.NoError(t, err)
				var fields map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(raw, &fields))
				require.JSONEq(t, tc.want, string(fields["evm_address_policy"]))
			}
		})
	}
}

func TestCryptoRetiredTreasuryAndIndependentSigner(t *testing.T) {
	t.Setenv("CRYPTO_FORWARDER_OPERATOR_KEY", "")
	_, _, err := forwarderOperatorKey()
	require.Error(t, err)
	t.Setenv("CRYPTO_FORWARDER_OPERATOR_KEY", "invalid")
	_, _, err = forwarderOperatorKey()
	require.Error(t, err)
	a := common.Address{19: 8}
	b := common.Address{19: 9}
	pin := forwarderPin{Treasuries: map[string]common.Address{"bsc": a}}
	require.Empty(t, pin.destination("bsc", b.Hex()))
	pin.retired = true
	require.Equal(t, strings.ToLower(a.Hex()), pin.destination("bsc", b.Hex()))
	require.Empty(t, pin.destination("ethereum", b.Hex()))
	for _, raw := range []string{"-1", "1e5", "NaN", "1.000000001"} {
		_, e := globalSweepMinimum(raw)
		require.Error(t, e)
	}
	threshold, e := globalSweepMinimum("")
	require.NoError(t, e)
	require.Equal(t, "1000", threshold.String())
}

func TestCryptoForwarderProfitability(t *testing.T) {
	price := decimal.NewFromInt(1000)
	minimum, err := forwarderMinimum("")
	require.NoError(t, err)
	require.Equal(t, "3", minimum.String())
	for _, v := range []string{"0.999", "1e9", "-5", "3.000000001", "NaN"} {
		_, err := forwarderMinimum(v)
		require.Error(t, err)
	}
	stable := cryptoAsset{Symbol: "USDT", Decimals: 6}
	native := cryptoAsset{Native: true, Symbol: "ETH", Decimals: 18}
	amount, fee := big.NewInt(3_000_000), big.NewInt(750_000_000_000_000)
	require.True(t, forwarderWorthSweeping(stable, amount, fee, price, minimum))
	require.False(t, forwarderWorthSweeping(stable, amount, new(big.Int).Add(fee, big.NewInt(1)), price, minimum))
	require.False(t, forwarderWorthSweeping(stable, big.NewInt(2_999_999), big.NewInt(1), price, minimum))
	require.True(t, forwarderWorthSweeping(native, big.NewInt(3_000_000_000_000_000), fee, price, minimum))
	require.False(t, forwarderWorthSweeping(native, big.NewInt(3_000_000_000_000_000), fee, decimal.Zero, minimum))
	require.False(t, forwarderWorthSweeping(stable, big.NewInt(999_999), big.NewInt(1), decimal.Zero, decimal.Zero))
}

func TestCryptoForwarderPinBoundaries(t *testing.T) {
	t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", "")
	t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "")
	policy, err := loadForwarderPolicy()
	require.NoError(t, err)
	pin, err := policy.target(false, "", "")
	require.NoError(t, err)
	require.Nil(t, pin)
	_, err = policy.target(true, common.Address{19: 1}.Hex(), common.Hash{31: 1}.Hex())
	require.Error(t, err)
	t.Setenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE", "true")
	for _, raw := range []string{"", "[]", "null", "[{}]", "invalid"} {
		t.Setenv("AIVOZA_CRYPTO_EVM_FORWARDERS", raw)
		_, err = loadForwarderPolicy()
		require.Error(t, err)
	}
}

func TestCryptoForwarderRequiresExactReceipt(t *testing.T) {
	pin := forwarderPin{Hub: common.Address{19: 3}, Init: common.Hash{31: 4}}
	job := cryptoSweepJob{DerivationIndex: 123, DestinationAddress: common.Address{19: 5}.Hex(), SweepTxHash: common.Hash{31: 42}.Hex()}
	job.Asset.Contract = common.Address{19: 77}.Hex()
	amount := big.NewInt(3500000)
	receipt := &cryptoSweepReceipt{BlockHash: common.Hash{31: 56}.Hex()}
	event := cryptoLog{Address: pin.Hub.Hex(), BlockHash: receipt.BlockHash, TransactionHash: job.SweepTxHash,
		Topics: []string{crypto.Keccak256Hash([]byte("DepositSweptERC20(bytes32,address,address,address,uint256)")).Hex(), forwarderSalt(123).Hex(),
			abiAddress(pin.address(123)).Hex(), common.HexToHash(job.Asset.Contract).Hex()},
		Data: common.HexToHash(job.DestinationAddress).Hex() + common.BigToHash(amount).Hex()[2:]}
	require.False(t, matchesForwarderEvent(job, pin, receipt, amount))
	receipt.Logs = []cryptoLog{event}
	require.True(t, matchesForwarderEvent(job, pin, receipt, amount))
	require.False(t, matchesForwarderEvent(job, pin, receipt, big.NewInt(1)))
	for _, mutate := range []func(*cryptoLog){
		func(l *cryptoLog) { l.Removed = true },
		func(l *cryptoLog) { l.Address = job.DestinationAddress },
		func(l *cryptoLog) { l.TransactionHash = receipt.BlockHash },
		func(l *cryptoLog) { l.BlockHash = job.SweepTxHash },
		func(l *cryptoLog) { l.Data = "0x" + strings.Repeat("0", 64) + l.Data[66:] },
		func(l *cryptoLog) { l.Topics[1] = forwarderSalt(124).Hex() },
		func(l *cryptoLog) { l.Topics[2] = common.HexToHash(job.DestinationAddress).Hex() },
		func(l *cryptoLog) { l.Topics[3] = common.Hash{}.Hex() },
	} {
		bad := event
		bad.Topics = append([]string(nil), event.Topics...)
		mutate(&bad)
		receipt.Logs = []cryptoLog{bad}
		require.False(t, matchesForwarderEvent(job, pin, receipt, amount))
	}
}
