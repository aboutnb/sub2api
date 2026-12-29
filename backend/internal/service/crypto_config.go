package service

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

func cryptoHex(value string, bytes int) bool {
	if len(value) != bytes*2+2 || !strings.HasPrefix(strings.ToLower(value), "0x") {
		return false
	}
	_, err := hex.DecodeString(value[2:])
	return err == nil
}

func validBase58PublicKey(value string) bool {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	if len(value) < 32 || len(value) > 44 {
		return false
	}
	n := new(big.Int)
	base := big.NewInt(58)
	for _, r := range value {
		index := strings.IndexRune(alphabet, r)
		if index < 0 {
			return false
		}
		n.Mul(n, base)
		n.Add(n, big.NewInt(int64(index)))
	}
	decoded := (n.BitLen() + 7) / 8
	leading := 0
	for leading < len(value) && value[leading] == '1' {
		leading++
	}
	return decoded+leading == 32 && n.Sign() > 0
}

// cryptoDepositMethod is intentionally different from the legacy checkout and
// BSC provider keys. It never enters the GM/EasyPay provider registry.
const cryptoDepositMethod = "crypto_chain_deposit"

const (
	cryptoPlasmaMainnetChainID int64 = 9745

	cryptoChainBSC      = "bsc"
	cryptoChainEthereum = "ethereum"
	cryptoChainPolygon  = "polygon"
	cryptoChainPlasma   = "plasma"
	cryptoChainSolana   = "solana"
)

type cryptoAsset struct {
	Symbol   string `json:"symbol"`
	Contract string `json:"contract"`
	Decimals int    `json:"decimals"`
	Native   bool   `json:"native"`
}

type cryptoChainConfig struct {
	SharedAddress string          `json:"-"`
	CreditMin     decimal.Decimal `json:"-"`
	CreditMax     decimal.Decimal `json:"-"`
	Chain         string          `json:"chain"`
	RPC           string          `json:"-"`
	Backups       []string        `json:"-"`
	DualRPC       bool            `json:"-"`
	RateMode      string          `json:"-"`
	pool          *cryptoRPCPool
	ChainID       int64                      `json:"chain_id"`
	Confirmations uint64                     `json:"confirmations"`
	Assets        []cryptoAsset              `json:"assets"`
	Enabled       bool                       `json:"enabled"`
	RateCNY       decimal.Decimal            `json:"-"`
	RatesCNY      map[string]decimal.Decimal `json:"-"`
	RateSource    string                     `json:"rate_source"`
	RateUpdatedAt string                     `json:"rate_updated_at"`
	RateMaxAge    time.Duration              `json:"-"`
	MaxHeadAge    time.Duration              `json:"-"`
	RecheckEvery  time.Duration              `json:"-"`
	// ProvisionalCredit is an explicit opt-in for EVM observations before the
	// configured finality depth. It remains false unless the operator enables
	// the per-chain environment variable.
	ProvisionalCredit bool `json:"provisional_credit"`
}

func cryptoChainEnvName(chain string) string {
	return strings.ToUpper(strings.NewReplacer("-", "_", " ", "_").Replace(chain))
}

func cryptoChainID(chain string) int64 {
	switch chain {
	case cryptoChainBSC:
		return 56
	case cryptoChainEthereum:
		return 1
	case cryptoChainPolygon:
		return 137
	case cryptoChainPlasma:
		return cryptoPlasmaMainnetChainID
	default:
		return 0
	}
}

func cryptoDefaultAssets(chain string) []cryptoAsset {
	assets := map[string][]cryptoAsset{
		cryptoChainBSC: {
			{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18},
			{Symbol: "USDC", Contract: "0x8ac76a51cc950d9822d68b83fe1ad97b32cd580d", Decimals: 18},
			{Symbol: "BNB", Native: true, Decimals: 18},
		},
		cryptoChainEthereum: {
			{Symbol: "ETH", Native: true, Decimals: 18},
			{Symbol: "USDT", Contract: "0xdac17f958d2ee523a2206206994597c13d831ec7", Decimals: 6},
			{Symbol: "USDC", Contract: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48", Decimals: 6},
		},
		cryptoChainPolygon: {
			{Symbol: "USDT", Contract: "0xc2132d05d31c914a87c6611c10748aeb04b58e8f", Decimals: 6},
			{Symbol: "USDC", Contract: "0x3c499c542cef5e3811e1192ce70d8cc03d5c3359", Decimals: 6},
		},
		cryptoChainPlasma: {
			{Symbol: "USDT", Contract: "0xb8ce59fc3717ada4c02eadf9682a9e934f625ebb", Decimals: 6},
			{Symbol: "USDC", Contract: "0x2d661c89d812261039af9764eceaaee884f5f67f", Decimals: 6},
		},
		cryptoChainSolana: {
			{Symbol: "SOL", Native: true, Decimals: 9},
			{Symbol: "USDT", Contract: "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", Decimals: 6},
			{Symbol: "USDC", Contract: "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v", Decimals: 6},
		},
	}
	return append([]cryptoAsset(nil), assets[chain]...)
}

func cryptoRateEnvName(symbol string) string {
	return strings.NewReplacer(".", "_", "-", "_").Replace(strings.ToUpper(strings.TrimSpace(symbol)))
}

func cryptoDefaultConfirmations(chain string) uint64 {
	switch chain {
	case cryptoChainEthereum:
		return 64
	case cryptoChainPolygon, cryptoChainPlasma:
		return 5
	case cryptoChainSolana:
		return 1
	default:
		return 3
	}
}

func cryptoConfiguredChainsFrom(getenv func(string) string) []string {
	value := strings.TrimSpace(getenv("AIVOZA_CRYPTO_NETWORKS"))
	if value == "" {
		return nil
	}
	seen := map[string]struct{}{}
	var out []string
	for _, raw := range strings.Split(value, ",") {
		chain := strings.ToLower(strings.TrimSpace(raw))
		switch chain {
		case cryptoChainBSC, cryptoChainEthereum, cryptoChainPolygon, cryptoChainPlasma, cryptoChainSolana:
		default:
			continue
		}
		if _, ok := seen[chain]; ok {
			continue
		}
		seen[chain] = struct{}{}
		out = append(out, chain)
	}
	return out
}

func loadCryptoChains() ([]cryptoChainConfig, error) {
	return loadCryptoChainsFrom(os.Getenv)
}

func loadCryptoChainsFrom(getenv func(string) string) ([]cryptoChainConfig, error) {
	if strings.ToLower(strings.TrimSpace(getenv("AIVOZA_CRYPTO_DEPOSITS"))) != "true" {
		return nil, nil
	}
	chains := cryptoConfiguredChainsFrom(getenv)
	if len(chains) == 0 {
		return nil, errors.New("crypto deposits enabled without AIVOZA_CRYPTO_NETWORKS")
	}
	out := make([]cryptoChainConfig, 0, len(chains))
	for _, chain := range chains {
		name := cryptoChainEnvName(chain)
		prefix := "AIVOZA_CRYPTO_" + name + "_"
		rpcURL := strings.TrimSpace(getenv(prefix + "RPC_URL"))
		if rpcURL == "" {
			return nil, fmt.Errorf("%s RPC URL is not configured", chain)
		}
		u, err := url.Parse(rpcURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return nil, fmt.Errorf("invalid %s RPC URL", chain)
		}
		var backups []string
		if raw := strings.TrimSpace(getenv(prefix + "RPC_BACKUPS")); raw != "" {
			if json.Unmarshal([]byte(raw), &backups) != nil {
				return nil, fmt.Errorf("%s invalid backup RPC list", chain)
			}
		}
		dual := strings.TrimSpace(getenv(prefix + "RPC_DUAL"))
		if dual != "" && dual != "true" && dual != "false" {
			return nil, fmt.Errorf("%s invalid RPC dual policy", chain)
		}
		endpoints, err := cryptoEndpoints(rpcURL, backups, dual == "true")
		if err != nil {
			return nil, fmt.Errorf("%s: %w", chain, err)
		}
		chainID := cryptoChainID(chain)
		if raw := strings.TrimSpace(getenv(prefix + "CHAIN_ID")); raw != "" {
			chainID, err = strconv.ParseInt(raw, 10, 64)
			if err != nil || chainID <= 0 {
				return nil, fmt.Errorf("invalid %s chain id", chain)
			}
		}
		if chain != cryptoChainSolana && chainID != cryptoChainID(chain) {
			return nil, fmt.Errorf("%s chain id must be mainnet %d", chain, cryptoChainID(chain))
		}
		if chainID <= 0 && chain != cryptoChainSolana {
			return nil, fmt.Errorf("%s chain id is required", chain)
		}
		maxHeadSeconds, parseErr := strconv.ParseUint(strings.TrimSpace(getenv(prefix+"MAX_HEAD_AGE_SECONDS")), 10, 32)
		if parseErr != nil || maxHeadSeconds == 0 {
			return nil, fmt.Errorf("%s max head age is required", chain)
		}
		recheckSeconds, parseErr := strconv.ParseUint(strings.TrimSpace(getenv(prefix+"CANONICAL_RECHECK_SECONDS")), 10, 32)
		if parseErr != nil || recheckSeconds == 0 {
			return nil, fmt.Errorf("%s canonical recheck interval is required", chain)
		}
		confirmations := cryptoDefaultConfirmations(chain)
		if raw := strings.TrimSpace(getenv(prefix + "CONFIRMATIONS")); raw != "" {
			v, parseErr := strconv.ParseUint(raw, 10, 32)
			if parseErr != nil || v == 0 {
				return nil, fmt.Errorf("invalid %s confirmations", chain)
			}
			confirmations = v
		}
		assets, err := parseCryptoAssets(getenv(prefix+"ASSETS"), chain)
		if err != nil {
			return nil, err
		}
		if chain == cryptoChainBSC && strings.TrimSpace(getenv(prefix+"ASSETS")) == "" {
			assets = cryptoDefaultAssets(chain)
		}
		mode := strings.TrimSpace(getenv(prefix + "RATE_MODE"))
		if mode != "" && mode != "manual" && mode != "c2c" {
			return nil, fmt.Errorf("%s invalid rate mode", chain)
		}
		rateSource := strings.TrimSpace(getenv(prefix + "RATE_SOURCE"))
		if mode == "c2c" {
			rateSource = "C2C"
		}
		if rateSource == "" || len(rateSource) > 160 {
			return nil, fmt.Errorf("%s rate source is required", chain)
		}
		rateUpdatedAt := strings.TrimSpace(getenv(prefix + "RATE_UPDATED_AT"))
		if mode == "c2c" {
			rateUpdatedAt = time.Time{}.UTC().Format(time.RFC3339)
		}
		updatedAt, timeErr := time.Parse(time.RFC3339, rateUpdatedAt)
		if timeErr != nil || updatedAt.After(time.Now().Add(5*time.Minute)) {
			return nil, fmt.Errorf("%s rate timestamp must be a valid RFC3339 time", chain)
		}
		maxRateAgeSeconds, parseErr := strconv.ParseUint(strings.TrimSpace(getenv(prefix+"RATE_MAX_AGE_SECONDS")), 10, 32)
		if parseErr != nil || maxRateAgeSeconds == 0 {
			return nil, fmt.Errorf("%s max rate age is required", chain)
		}
		provisional := strings.EqualFold(strings.TrimSpace(getenv(prefix+"PROVISIONAL_CREDIT")), "true")
		if provisional && chain == cryptoChainSolana {
			return nil, errors.New("invalid config: Solana provisional credit is not supported; use finalized confirmation")
		}
		stableRate := strings.TrimSpace(getenv(prefix + "CNY_PER_USDT"))
		rates := make(map[string]decimal.Decimal, len(assets))
		for _, asset := range assets {
			if mode == "c2c" {
				continue
			}
			rawRate := strings.TrimSpace(getenv(prefix + cryptoRateEnvName(asset.Symbol) + "_CNY"))
			if rawRate == "" && !asset.Native {
				rawRate = stableRate
			}
			rate, parseErr := decimal.NewFromString(rawRate)
			if parseErr != nil || !rate.IsPositive() {
				return nil, fmt.Errorf("invalid %s %s CNY rate", chain, asset.Symbol)
			}
			rates[asset.Symbol] = rate
		}
		rate := rates["USDT"]
		if !rate.IsPositive() {
			for _, candidate := range rates {
				rate = candidate
				break
			}
		}
		out = append(out, cryptoChainConfig{Chain: chain, RPC: rpcURL, Backups: endpoints[1:], DualRPC: dual == "true", RateMode: mode, ChainID: chainID, Confirmations: confirmations, Assets: assets, Enabled: true, RateCNY: rate, RatesCNY: rates, RateSource: rateSource, RateUpdatedAt: updatedAt.UTC().Format(time.RFC3339), RateMaxAge: time.Duration(maxRateAgeSeconds) * time.Second, MaxHeadAge: time.Duration(maxHeadSeconds) * time.Second, RecheckEvery: time.Duration(recheckSeconds) * time.Second, ProvisionalCredit: provisional})
		cfg := &out[len(out)-1]
		cfg.pool = newCryptoPool(*cfg)
	}
	return out, nil
}

func parseCryptoAssets(raw, chain string) ([]cryptoAsset, error) {
	if strings.TrimSpace(raw) == "" {
		assets := cryptoDefaultAssets(chain)
		return assets, nil
	}
	var out []cryptoAsset
	seen := map[string]struct{}{}
	for _, item := range strings.Split(raw, ",") {
		parts := strings.Split(strings.TrimSpace(item), "=")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid %s asset declaration", chain)
		}
		symbol := strings.ToUpper(strings.TrimSpace(parts[0]))
		contractDecimals := strings.Split(strings.TrimSpace(parts[1]), ":")
		if len(contractDecimals) != 2 {
			return nil, fmt.Errorf("invalid %s %s asset", chain, symbol)
		}
		decimals, err := strconv.Atoi(contractDecimals[1])
		if err != nil || decimals < 0 || decimals > 30 {
			return nil, fmt.Errorf("invalid %s %s decimals", chain, symbol)
		}
		contract := strings.TrimSpace(contractDecimals[0])
		native := strings.EqualFold(contract, "native")
		validContract := cryptoHex(contract, 20)
		if chain == cryptoChainSolana && !native {
			validContract = validBase58PublicKey(contract)
		}
		if !native && !validContract {
			return nil, fmt.Errorf("invalid %s %s contract", chain, symbol)
		}
		if native {
			contract = ""
		}
		if _, ok := seen[symbol]; ok {
			return nil, fmt.Errorf("duplicate %s asset", symbol)
		}
		seen[symbol] = struct{}{}
		if chain != cryptoChainSolana {
			contract = strings.ToLower(contract)
		}
		asset := cryptoAsset{Symbol: symbol, Contract: contract, Decimals: decimals, Native: native}
		if !isVerifiedCryptoAsset(chain, asset) {
			return nil, fmt.Errorf("unsupported or unverified %s asset %s contract/decimals", chain, symbol)
		}
		out = append(out, asset)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s asset list is empty", chain)
	}
	return out, nil
}

func isVerifiedCryptoAsset(chain string, asset cryptoAsset) bool {
	for _, supported := range cryptoDefaultAssets(chain) {
		if !strings.EqualFold(asset.Symbol, supported.Symbol) || asset.Decimals != supported.Decimals || asset.Native != supported.Native {
			continue
		}
		if asset.Native {
			return true
		}
		if chain == cryptoChainSolana {
			if asset.Contract == supported.Contract {
				return true
			}
		} else if strings.EqualFold(asset.Contract, supported.Contract) {
			return true
		}
	}
	return false
}
