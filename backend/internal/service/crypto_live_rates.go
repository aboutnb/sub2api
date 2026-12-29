package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/sync/singleflight"
)

const (
	cryptoOKXBook      = "https://www.okx.com/v3/c2c/tradingOrders/books?quoteCurrency=cny&baseCurrency=usdt&side=buy&paymentMethod=all&userType=all&showTrade=false&receivingAds=false&showFollow=false&showAlreadyTraded=false&isAbleFilter=false"
	cryptoBinanceBook  = "https://p2p.binance.com/bapi/c2c/v2/friendly/c2c/adv/search"
	cryptoNativeTicker = "https://api.binance.com/api/v3/ticker/price?symbol="
	cryptoQuoteTTL     = time.Minute
)

type cryptoPrice struct {
	rate   decimal.Decimal
	source string
	at     time.Time
}

type cryptoPrices struct {
	transport http.RoundTripper
	group     singleflight.Group
	mu        sync.Mutex
	cache     map[string]cryptoPrice
	retryAt   map[string]time.Time
}

var errCryptoPrice = errors.New("live crypto quote unavailable")

func (p *cryptoPrices) marketJSON(ctx context.Context, endpoint string, at *time.Time, dest any) error {
	method := http.MethodGet
	var body io.Reader
	if endpoint == cryptoBinanceBook {
		method = http.MethodPost
		body = strings.NewReader(`{"asset":"USDT","fiat":"CNY","tradeType":"SELL","page":1,"rows":20,"payTypes":[],"countries":[],"publisherType":null,"proMerchantAds":false,"shieldMerchantAds":false}`)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return errCryptoPrice
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-cache")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Transport: p.transport, Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return errCryptoPrice
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errCryptoPrice
	}
	issued, err := http.ParseTime(resp.Header.Get("Date"))
	now := time.Now().UTC()
	if err != nil || now.Sub(issued) >= cryptoQuoteTTL || issued.Sub(now) > 30*time.Second {
		return errCryptoPrice
	}
	if issued.After(now) {
		issued = now
	}
	if age := resp.Header.Get("Age"); age != "" {
		secs, e := strconv.ParseUint(age, 10, 32)
		if e != nil || secs >= uint64(cryptoQuoteTTL/time.Second) {
			return errCryptoPrice
		}
		if cached := now.Add(-time.Duration(secs) * time.Second); cached.Before(issued) {
			issued = cached
		}
	}
	*at = issued.UTC()
	data, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil || len(data) > 1<<20 || json.Unmarshal(data, dest) != nil {
		return errCryptoPrice
	}
	return nil
}

func cryptoMarketNumber(s string) (decimal.Decimal, bool) {
	if s == "" || len(s) > 32 || strings.Trim(s, "0123456789.") != "" {
		return decimal.Zero, false
	}
	price, e := decimal.NewFromString(s)
	return price, e == nil && price.IsPositive() && price.Exponent() >= -18 && price.LessThan(decimal.NewFromInt(10000000))
}

func (p *cryptoPrices) book(ctx context.Context, okx bool, at *time.Time) []decimal.Decimal {
	var quotes []decimal.Decimal
	add := func(s string) {
		price, ok := cryptoMarketNumber(s)
		if ok && price.GreaterThanOrEqual(decimal.NewFromInt(3)) && price.LessThanOrEqual(decimal.NewFromInt(15)) {
			quotes = append(quotes, price)
		}
	}
	if okx {
		var res struct {
			Code json.RawMessage
			Data struct {
				Buy []struct {
					Price      string
					IsTradable *bool
				}
			}
		}
		if p.marketJSON(ctx, cryptoOKXBook, at, &res) != nil || strings.Trim(string(res.Code), "\"") != "0" {
			return nil
		}
		for _, ad := range res.Data.Buy {
			if ad.IsTradable == nil || *ad.IsTradable {
				add(ad.Price)
			}
		}
	} else {
		var res struct {
			Code    json.RawMessage
			Success bool
			Data    []struct {
				Adv struct {
					Price      string
					IsTradable *bool
				}
			}
		}
		if p.marketJSON(ctx, cryptoBinanceBook, at, &res) != nil || !res.Success {
			return nil
		}
		code := strings.Trim(string(res.Code), "\"")
		if code != "000000" && code != "0" {
			return nil
		}
		for _, row := range res.Data {
			if row.Adv.IsTradable == nil || *row.Adv.IsTradable {
				add(row.Adv.Price)
			}
		}
	}
	sort.Slice(quotes, func(i, j int) bool { return quotes[i].GreaterThan(quotes[j]) })
	if len(quotes) < 3 {
		return nil
	}
	return quotes[1 : min(5, len(quotes))-1]
}

func cryptoMean(samples []decimal.Decimal) decimal.Decimal {
	sum := decimal.Zero
	for _, v := range samples {
		sum = sum.Add(v)
	}
	return sum.DivRound(decimal.NewFromInt(int64(len(samples))), 8)
}

func (p *cryptoPrices) fetch(ctx context.Context, symbol string) (cryptoPrice, error) {
	q := cryptoPrice{at: time.Now().UTC()}
	if symbol != "USDT" {
		switch symbol {
		case "ETH", "BNB", "SOL", "POL":
		default:
			return cryptoPrice{}, errCryptoPrice
		}
		var ticker struct{ Symbol, Price string }
		pair := symbol + "USDT"
		if p.marketJSON(ctx, cryptoNativeTicker+pair, &q.at, &ticker) != nil || ticker.Symbol != pair {
			return cryptoPrice{}, errCryptoPrice
		}
		price, ok := cryptoMarketNumber(ticker.Price)
		if !ok {
			return cryptoPrice{}, errCryptoPrice
		}
		q.source = "Binance " + pair
		q.rate = price
		return q, nil
	}
	var okxTime, binanceTime time.Time
	ch := make(chan []decimal.Decimal, 1)
	go func() { ch <- p.book(ctx, true, &okxTime) }()
	binance := p.book(ctx, false, &binanceTime)
	okx := <-ch
	switch {
	case len(okx) == 0 && len(binance) == 0:
		return cryptoPrice{}, errCryptoPrice
	case len(okx) == 0:
		q.source = "Binance C2C"
	case len(binance) == 0:
		q.source = "OKX C2C"
	default:
		a, b := cryptoMean(okx), cryptoMean(binance)
		if a.Sub(b).Abs().Mul(decimal.NewFromInt(100)).GreaterThan(decimal.Min(a, b).Mul(decimal.NewFromInt(3))) {
			return cryptoPrice{}, errCryptoPrice
		}
		q.source = "OKX + Binance C2C"
	}
	if len(okx) > 0 {
		q.at = okxTime
	}
	if len(binance) > 0 && (len(okx) == 0 || binanceTime.Before(q.at)) {
		q.at = binanceTime
	}
	q.rate = cryptoMean(append(okx, binance...))
	return q, nil
}

func (p *cryptoPrices) quote(ctx context.Context, symbol string, ttl time.Duration) (cryptoPrice, error) {
	ttl = min(ttl, cryptoQuoteTTL)
	result := p.group.DoChan(symbol, func() (any, error) {
		p.mu.Lock()
		last, backoff := p.cache[symbol], p.retryAt[symbol]
		p.mu.Unlock()
		if age := time.Since(last.at); age >= 0 && age < ttl {
			return last, nil
		}
		if time.Now().Before(backoff) {
			return cryptoPrice{}, errCryptoPrice
		}
		// A closed checkout tab must not cancel a shared worker refresh.
		bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		q, err := p.fetch(bounded, symbol)
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.cache == nil {
			p.cache = map[string]cryptoPrice{}
			p.retryAt = map[string]time.Time{}
		}
		if err != nil {
			delete(p.cache, symbol)
			p.retryAt[symbol] = time.Now().Add(5 * time.Second)
			return cryptoPrice{}, err
		}
		delete(p.retryAt, symbol)
		p.cache[symbol] = q
		return q, nil
	})
	select {
	case <-ctx.Done():
		return cryptoPrice{}, ctx.Err()
	case r := <-result:
		if r.Err != nil {
			return cryptoPrice{}, r.Err
		}
		q, ok := r.Val.(cryptoPrice)
		if !ok {
			return cryptoPrice{}, errCryptoPrice
		}
		if age := time.Since(q.at); age < 0 || age >= ttl {
			return cryptoPrice{}, errCryptoPrice
		}
		return q, nil
	}
}

// Build a complete per-network snapshot. A failed feed must never fall back
// to a saved manual price or leave the previous timestamp looking fresh.
func (p *cryptoPrices) apply(ctx context.Context, chain *cryptoChainConfig) {
	if chain.RateMode != "c2c" {
		return
	}
	chain.RatesCNY = nil
	chain.RateUpdatedAt = ""
	chain.RateCNY = decimal.Zero
	chain.RateSource = "C2C"
	chain.RateMaxAge = min(chain.RateMaxAge, cryptoQuoteTTL)
	base, e := p.quote(ctx, "USDT", chain.RateMaxAge)
	if e != nil {
		return
	}
	rates := make(map[string]decimal.Decimal, len(chain.Assets))
	source, at := base.source, base.at
	for _, asset := range chain.Assets {
		rate := base.rate
		if asset.Native {
			native, e := p.quote(ctx, asset.Symbol, chain.RateMaxAge)
			if e != nil {
				return
			}
			rate = rate.Mul(native.rate).Round(8)
			if !rate.IsPositive() {
				return
			}
			source += " / " + native.source
			if native.at.Before(at) {
				at = native.at
			}
		} else if asset.Symbol != "USDT" && asset.Symbol != "USDC" {
			return
		}
		rates[asset.Symbol] = rate
	}
	chain.RatesCNY, chain.RateSource, chain.RateCNY = rates, source, base.rate
	chain.RateUpdatedAt = at.Format(time.RFC3339Nano)
}
