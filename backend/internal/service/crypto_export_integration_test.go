//go:build integration

package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
)

func AssignCryptoAddressForTest(svc *PaymentService, userID int64, chainName string, next int64) (string, error) {
	return svc.assignCryptoAddress(context.Background(), userID, cryptoChainConfig{Chain: chainName}, next, nil)
}

func SetCryptoTransportForTest(svc *PaymentService, rt http.RoundTripper) {
	svc.cryptoConfigService.prices.transport = rt
}

func ReplayConfiguredCryptoForTest(svc *PaymentService) error {
	chains, err := svc.loadCryptoChains(context.Background())
	if err != nil {
		return err
	}
	for _, chain := range chains {
		if err = svc.replayCryptoChain(context.Background(), chain); err != nil {
			return err
		}
	}
	return nil
}

func ScanConfiguredCryptoForTest(svc *PaymentService) error {
	ctx := context.Background()
	chains, err := svc.loadCryptoChains(ctx)
	if err != nil || len(chains) == 0 {
		return err
	}
	errs := []error{svc.retryCryptoFulfillment(ctx)}
	for _, chain := range chains {
		errs = append(errs, svc.scanCryptoNetwork(ctx, chain))
	}
	return errors.Join(errs...)
}

func ScanCryptoForTest(svc *PaymentService, chainName, rpcURL string, chainIDOverride ...int64) error {
	assets := cryptoDefaultAssets(chainName)
	rates := make(map[string]decimal.Decimal, len(assets))
	for _, asset := range assets {
		rates[asset.Symbol] = decimal.NewFromInt(7)
	}
	chain := cryptoChainConfig{
		Chain: chainName, RPC: rpcURL, ChainID: cryptoChainID(chainName), Confirmations: 1,
		Assets: assets, RatesCNY: rates, RateSource: "isolated integration fixture",
		RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAge: time.Hour,
		MaxHeadAge: time.Minute, RecheckEvery: time.Hour,
	}
	if len(chainIDOverride) > 0 && chainIDOverride[0] > 0 {
		chain.ChainID = chainIDOverride[0]
	}
	if chainName == cryptoChainSolana {
		return svc.scanCryptoSolanaChain(context.Background(), chain)
	}
	return svc.scanCryptoEVMChain(context.Background(), chain)
}

func RunCryptoSweepForTest(svc *PaymentService, chainName, rpcURL string, config CryptoSweepAdminNetwork, chainIDOverride ...int64) error {
	assets := cryptoDefaultAssets(chainName)
	chain := cryptoChainConfig{
		Chain: chainName, RPC: rpcURL, ChainID: cryptoChainID(chainName), Confirmations: 1,
		Assets: assets, MaxHeadAge: time.Minute, RecheckEvery: time.Hour,
	}
	if len(chainIDOverride) > 0 && chainIDOverride[0] > 0 {
		chain.ChainID = chainIDOverride[0]
	}
	return svc.runCryptoSweepChainWithConfig(context.Background(), chain, config)
}

func RunCryptoSolanaSweepForTest(svc *PaymentService, rpcURL string, config CryptoSweepAdminNetwork) error {
	assets := cryptoDefaultAssets(cryptoChainSolana)
	chain := cryptoChainConfig{
		Chain: cryptoChainSolana, RPC: rpcURL, Assets: assets,
		MaxHeadAge: time.Minute, RecheckEvery: time.Hour,
	}
	return svc.runCryptoSolanaSweepChainWithConfig(context.Background(), chain, config)
}

func RetryCryptoFulfillmentForTest(svc *PaymentService) error {
	return svc.retryCryptoFulfillment(context.Background())
}

func RecheckCryptoForTest(svc *PaymentService, chainName string) error {
	chains, err := loadCryptoChains()
	if err != nil {
		return err
	}
	for _, chain := range chains {
		if chain.Chain == chainName {
			return svc.recheckCryptoDeposits(context.Background(), chain)
		}
	}
	return fmt.Errorf("crypto network %s is not configured", chainName)
}

func RecordCryptoDepositForTest(svc *PaymentService, userID int64, chainName, txHash string, logIndex int64, block int64, blockHash, to, symbol, amount, rate string) error {
	return recordCryptoDepositForTest(svc, userID, chainName, txHash, logIndex, block, blockHash, to, symbol, amount, rate, false)
}

func RecordCryptoDepositProvisionalForTest(svc *PaymentService, userID int64, chainName, txHash string, logIndex int64, block int64, blockHash, to, symbol, amount, rate string) error {
	return recordCryptoDepositForTest(svc, userID, chainName, txHash, logIndex, block, blockHash, to, symbol, amount, rate, true)
}

func recordCryptoDepositForTest(svc *PaymentService, userID int64, chainName, txHash string, logIndex int64, block int64, blockHash, to, symbol, amount, rate string, provisional bool) error {
	assets := cryptoDefaultAssets(chainName)
	var asset cryptoAsset
	for _, candidate := range assets {
		if candidate.Symbol == symbol {
			asset = candidate
			break
		}
	}
	if asset.Symbol == "" {
		return fmt.Errorf("unknown fixture asset %s", symbol)
	}
	tokenAmount, err := decimal.NewFromString(amount)
	if err != nil {
		return err
	}
	raw, ok := new(big.Int).SetString(tokenAmount.Shift(int32(asset.Decimals)).StringFixed(0), 10)
	if !ok || raw.Sign() <= 0 || !decimal.NewFromBigInt(raw, -int32(asset.Decimals)).Equal(tokenAmount) {
		return fmt.Errorf("invalid fixture amount")
	}
	unitRate, err := decimal.NewFromString(rate)
	if err != nil {
		return err
	}
	chain := cryptoChainConfig{
		Chain: chainName, ChainID: cryptoChainID(chainName), Confirmations: 1, Assets: assets,
		RatesCNY: map[string]decimal.Decimal{symbol: unitRate}, RateSource: "isolated integration fixture",
		RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAge: time.Hour, ProvisionalCredit: provisional,
	}
	transfer := cryptoTransfer{
		Chain: chainName, TxHash: txHash, LogIndex: logIndex, BlockNumber: block, BlockHash: blockHash,
		To: to, Asset: asset, RawAmount: raw, TokenAmount: tokenAmount.String(), Native: asset.Native,
	}
	return svc.recordCryptoDepositMode(context.Background(), userID, chain, transfer, provisional)
}

func RecoverSweepForTest(svc *PaymentService, chain, endpoint string, id int64) error {
	return svc.recoverSweepReceipt(context.Background(), cryptoChainConfig{Chain: chain, ChainID: cryptoChainID(chain), RPC: endpoint, Confirmations: 1, MaxHeadAge: time.Minute, Assets: cryptoDefaultAssets(chain)}, id)
}

func ReplaySolanaForTest(svc *PaymentService, endpoint string) error {
	cfg := cryptoChainConfig{Chain: cryptoChainSolana, RPC: endpoint, MaxHeadAge: time.Minute, RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAge: time.Hour, Assets: cryptoDefaultAssets(cryptoChainSolana), RatesCNY: map[string]decimal.Decimal{}}
	for _, a := range cfg.Assets {
		cfg.RatesCNY[a.Symbol] = decimal.NewFromInt(7)
	}
	return svc.replayCryptoChain(context.Background(), cfg)
}
