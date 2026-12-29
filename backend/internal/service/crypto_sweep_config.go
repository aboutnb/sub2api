package service

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

func isCryptoEVMSweepChain(chain string) bool {
	switch chain {
	case cryptoChainBSC, cryptoChainEthereum, cryptoChainPolygon, cryptoChainPlasma:
		return true
	default:
		return false
	}
}

func forwarderMinimum(raw string) (decimal.Decimal, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return decimal.NewFromInt(3), nil
	}
	if len(raw) > 30 || strings.Trim(raw, "0123456789.") != "" {
		return decimal.Zero, errors.New("invalid forwarder sweep minimum")
	}
	amount, err := decimal.NewFromString(raw)
	if err != nil || amount.Exponent() < -8 || amount.LessThan(decimal.NewFromInt(1)) {
		return decimal.Zero, errors.New("forwarder sweep minimum must be at least 1 USD with at most 8 decimals")
	}
	return amount, nil
}

func validateCryptoSweepLimits(config CryptoSweepAdminNetwork) error {
	if config.Chain == cryptoChainSolana {
		return validateCryptoSolanaSweepLimits(config)
	}
	if _, err := forwarderMinimum(config.SweepMinPerAddress); err != nil {
		return err
	}
	if config.DailyGasTopUpCount > uint64(^uint64(0)>>1) || config.DailySweepCount > uint64(^uint64(0)>>1) {
		return errors.New("daily operation count exceeds the supported integer range")
	}
	gasTopUp, topUpOK := parseCryptoSweepPositiveInteger(config.GasTopUpWei)
	dailyGasTopUp, dailyTopUpOK := parseCryptoSweepPositiveInteger(config.DailyGasTopUpWei)
	if topUpOK && dailyTopUpOK && gasTopUp.Cmp(dailyGasTopUp) > 0 {
		return errors.New("daily gas top-up total must cover one top-up")
	}
	for _, limit := range []struct {
		name  string
		value string
	}{
		{name: "max gas fee", value: config.MaxGasFeeWei},
		{name: "gas top-up", value: config.GasTopUpWei},
		{name: "daily gas top-up", value: config.DailyGasTopUpWei},
	} {
		if _, ok := parseCryptoSweepPositiveInteger(limit.value); !ok {
			return fmt.Errorf("%s wei must be a positive integer", limit.name)
		}
	}
	if config.DailyGasTopUpCount == 0 || config.DailySweepCount == 0 {
		return errors.New("daily operation counts must be greater than zero")
	}
	return validateCryptoSweepAmountLimit(config.DailySweepAmountCNY)
}

func validateCryptoSolanaSweepLimits(config CryptoSweepAdminNetwork) error {
	if config.SweepMinPerAddress != "" {
		if _, err := forwarderMinimum(config.SweepMinPerAddress); err != nil {
			return err
		}
	}
	if config.Chain != cryptoChainSolana {
		return errors.New("network Solana: sweep limits require the Solana network")
	}
	if config.DailySweepCount == 0 || config.DailySweepCount > uint64(^uint64(0)>>1) {
		return errors.New("daily sweep count must be within the supported positive integer range")
	}
	for _, limit := range []struct {
		name  string
		value string
	}{
		{name: "maximum transaction fee", value: config.MaxFeeLamports},
		{name: "maximum token-account rent", value: config.MaxAccountRent},
		{name: "retained SOL balance", value: config.RetainLamports},
		{name: "daily fee limit", value: config.DailyFeeLamports},
		{name: "daily account-rent limit", value: config.DailyAccountRent},
	} {
		if value := strings.TrimSpace(limit.value); value != "0" {
			parsed, ok := parseCryptoSweepPositiveInteger(value)
			if !ok {
				return fmt.Errorf("%s lamports must be zero or a positive integer", limit.name)
			}
			if !parsed.IsUint64() {
				return fmt.Errorf("%s lamports exceeds the Solana integer range", limit.name)
			}
		}
	}
	if config.MaxFeeLamports == "0" || config.DailyFeeLamports == "0" || config.DailyAccountRent == "0" {
		return errors.New("network Solana: daily fee and account-rent limits and transaction fee cap must be greater than zero")
	}
	return validateCryptoSweepAmountLimit(config.DailySweepAmountCNY)
}

func validateCryptoSweepAmountLimit(raw string) error {
	dailySweep, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil || !dailySweep.IsPositive() || dailySweep.Exponent() < -8 {
		return errors.New("daily sweep CNY limit must be a positive amount with at most 8 decimals")
	}
	integerDigits := len(new(big.Int).Abs(dailySweep.Coefficient()).String()) + int(dailySweep.Exponent())
	if integerDigits > 22 {
		return errors.New("daily sweep CNY limit exceeds the supported database precision")
	}
	return nil
}

func parseCryptoSweepPositiveInteger(raw string) (*big.Int, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || len(value) > 78 {
		return nil, false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return nil, false
		}
	}
	parsed, ok := new(big.Int).SetString(value, 10)
	return parsed, ok && parsed.Sign() > 0
}
