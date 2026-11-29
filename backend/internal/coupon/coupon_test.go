package coupon

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func validTemplate(kind string) Template {
	return Template{Name: "Recharge", Kind: kind, Currency: "USD", MinAmount: 20, Value: 5, MaxDiscount: 0, ValidDays: 30, Enabled: true}
}

func TestTemplateValidateRejectsInvalidRules(t *testing.T) {
	cases := []Template{
		{Name: " ", Kind: "fixed", Currency: "USD", MinAmount: 20, Value: 5, ValidDays: 3},
		{Name: "x", Kind: "fixed", Currency: "USD", MinAmount: 5, Value: 5, ValidDays: 3},
		{Name: "x", Kind: "percent", Currency: "USD", MinAmount: 0, Value: 100, ValidDays: 3},
		{Name: "x", Kind: "bonus", Currency: "USD", MinAmount: 0, Value: math.NaN(), ValidDays: 3},
	}
	for _, item := range cases {
		require.Error(t, item.Validate())
	}
}

func TestCalculateFixedPercentAndBonus(t *testing.T) {
	t.Run("fixed discount", func(t *testing.T) {
		discount, bonus, err := Calculate(validTemplate("fixed"), 50, 50, 50, "USD", 2)
		require.NoError(t, err)
		require.Equal(t, 5.0, discount)
		require.Zero(t, bonus)
	})
	t.Run("percent capped and currency precision", func(t *testing.T) {
		template := validTemplate("percent")
		template.Value = 25
		template.MaxDiscount = 3
		discount, _, err := Calculate(template, 50, 10, 10, "USD", 2)
		require.NoError(t, err)
		require.Equal(t, 2.5, discount)
	})
	t.Run("bonus", func(t *testing.T) {
		template := validTemplate("bonus")
		template.Value = 12.5
		_, bonus, err := Calculate(template, 50, 50, 40, "USD", 2)
		require.NoError(t, err)
		require.Equal(t, 5.0, bonus)
	})
}

func TestCalculateRejectsCurrencyMismatchAndZeroBenefit(t *testing.T) {
	_, _, err := Calculate(validTemplate("fixed"), 50, 50, 50, "EUR", 2)
	require.ErrorIs(t, err, ErrCurrencyMismatch)

	template := validTemplate("fixed")
	template.Value = 50
	template.MinAmount = 51
	_, _, err = Calculate(template, 60, 50, 50, "USD", 2)
	require.ErrorIs(t, err, ErrNoBenefit)
}
