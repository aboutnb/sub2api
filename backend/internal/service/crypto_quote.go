package service

import (
	"math"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

type cryptoDepositQuote struct {
	Credited float64
	Bonus    float64
}

func cryptoFeeFactor(cfg *PaymentConfig) decimal.Decimal {
	factor := decimal.NewFromInt(1)
	if cfg == nil || cfg.RechargeFeeRate <= 0 || math.IsNaN(cfg.RechargeFeeRate) || math.IsInf(cfg.RechargeFeeRate, 0) {
		return factor
	}
	return factor.Add(decimal.NewFromFloat(cfg.RechargeFeeRate).Div(decimal.NewFromInt(100)))
}

func cryptoQuote(cfg *PaymentConfig, gross decimal.Decimal) (cryptoDepositQuote, string) {
	if cfg == nil || !cfg.Enabled || cfg.BalanceDisabled {
		return cryptoDepositQuote{}, "disabled"
	}
	if !gross.IsPositive() || cfg.MinAmount < 0 || cfg.USDTMinAmount < 0 || cfg.MaxAmount < 0 {
		return cryptoDepositQuote{}, "amount"
	}
	factor := cryptoFeeFactor(cfg)
	base := gross.DivRound(factor, 12).RoundFloor(2)
	minimum := decimal.Max(decimal.NewFromFloat(cfg.MinAmount), decimal.NewFromFloat(cfg.USDTMinAmount))
	if !base.IsPositive() || base.LessThan(minimum) {
		return cryptoDepositQuote{}, "amount"
	}
	if cfg.MaxAmount > 0 && base.GreaterThan(decimal.NewFromFloat(cfg.MaxAmount)) {
		return cryptoDepositQuote{}, "amount"
	}
	baseAmount := base.InexactFloat64()
	bonusQuote := quoteRechargeBonus(cfg, baseAmount, payment.DefaultPaymentCurrency)
	credited := bonusQuote.Credited
	if cfg.RechargeFeeCredited {
		payAmountText := payment.CalculatePayAmountForCurrency(baseAmount, cfg.RechargeFeeRate, payment.DefaultPaymentCurrency)
		payAmount, err := strconv.ParseFloat(payAmountText, 64)
		if err != nil || math.IsNaN(payAmount) || math.IsInf(payAmount, 0) {
			return cryptoDepositQuote{}, "amount"
		}
		credited = addCreditedRechargeFee(credited, payAmount, baseAmount, normalizeBalanceRechargeMultiplier(cfg.BalanceRechargeMultiplier))
	}
	return cryptoDepositQuote{Credited: credited, Bonus: bonusQuote.Bonus}, ""
}

func cloneProviderSnapshot(snapshot map[string]any) map[string]any {
	clone := make(map[string]any, len(snapshot)+1)
	for key, value := range snapshot {
		clone[key] = value
	}
	return clone
}
