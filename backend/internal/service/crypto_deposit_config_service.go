package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/setting"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

const cryptoDepositConfigSettingKey = "AIVOZA_CRYPTO_DEPOSIT_CONFIG_V1"
const cryptoSweepConfigSettingKey = "AIVOZA_CRYPTO_SWEEP_CONFIG_V1"

const (
	defaultCryptoRateMaxAgeSeconds       uint64 = 3600
	defaultCryptoMaxHeadAgeSeconds       uint64 = 180
	defaultCryptoCanonicalRecheckSeconds uint64 = 600
)

type CryptoDepositAdminConfig struct {
	Enabled              bool                        `json:"enabled"`
	EncryptionConfigured bool                        `json:"encryption_configured"`
	Networks             []CryptoDepositAdminNetwork `json:"networks"`
}

// CryptoSweepAdminConfig is intentionally separate from deposit configuration:
// every update requires a fresh TOTP and each chain's zero limits disable sends.
type CryptoSweepAdminConfig struct {
	GlobalMinUSD string                    `json:"global_min_usd"`
	Enabled      bool                      `json:"enabled"`
	Networks     []CryptoSweepAdminNetwork `json:"networks"`
}

type CryptoSweepAdminNetwork struct {
	deferNew            bool
	cutoff              time.Time
	Chain               string    `json:"chain"`
	Enabled             bool      `json:"enabled"`
	Destination         string    `json:"destination,omitempty"`
	ConfirmDestination  string    `json:"confirm_destination,omitempty"`
	ApprovedTarget      string    `json:"approved_target,omitempty"`
	ApprovedAt          time.Time `json:"approved_at,omitempty"`
	ApprovedBy          int64     `json:"approved_by,omitempty"`
	SweepMinPerAddress  string    `json:"sweep_min_per_address,omitempty"`
	MaxGasFeeWei        string    `json:"max_gas_fee_wei"`
	GasTopUpWei         string    `json:"gas_top_up_wei"`
	DailyGasTopUpCount  uint64    `json:"daily_gas_top_up_count"`
	DailyGasTopUpWei    string    `json:"daily_gas_top_up_wei"`
	MaxFeeLamports      string    `json:"max_fee_lamports"`
	MaxAccountRent      string    `json:"max_account_rent_lamports"`
	RetainLamports      string    `json:"retain_lamports"`
	DailyFeeLamports    string    `json:"daily_fee_lamports"`
	DailyAccountRent    string    `json:"daily_account_rent_lamports"`
	DailySweepCount     uint64    `json:"daily_sweep_count"`
	DailySweepAmountCNY string    `json:"daily_sweep_amount_cny"`
}

type CryptoDepositAdminNetwork struct {
	SharedEnabled           bool                      `json:"shared_enabled,omitempty"`
	SharedAddress           string                    `json:"shared_address,omitempty"`
	ConfirmShared           string                    `json:"confirm_shared,omitempty"`
	CreditMinAmount         string                    `json:"credit_min_amount,omitempty"`
	CreditMaxAmount         string                    `json:"credit_max_amount,omitempty"`
	RPCBackups              []string                  `json:"rpc_backups,omitempty"`
	RPCBackupCount          int                       `json:"rpc_backup_count"`
	ClearRPCBackups         bool                      `json:"clear_rpc_backups,omitempty"`
	DualRPC                 bool                      `json:"rpc_dual"`
	RateMode                string                    `json:"rate_mode,omitempty"`
	Chain                   string                    `json:"chain"`
	Enabled                 bool                      `json:"enabled"`
	RPCURL                  string                    `json:"rpc_url,omitempty"`
	RPCURLConfigured        bool                      `json:"rpc_url_configured"`
	ClearRPCURL             bool                      `json:"clear_rpc_url,omitempty"`
	ChainID                 int64                     `json:"chain_id,omitempty"`
	Confirmations           uint64                    `json:"confirmations"`
	Addresses               []string                  `json:"addresses"`
	Assets                  []CryptoDepositAdminAsset `json:"assets"`
	RateSource              string                    `json:"rate_source"`
	RateUpdatedAt           string                    `json:"rate_updated_at"`
	RateMaxAgeSeconds       uint64                    `json:"rate_max_age_seconds"`
	MaxHeadAgeSeconds       uint64                    `json:"max_head_age_seconds"`
	CanonicalRecheckSeconds uint64                    `json:"canonical_recheck_seconds"`
	ProvisionalCredit       bool                      `json:"provisional_credit"`
}

type CryptoDepositAdminAsset struct {
	Symbol   string `json:"symbol"`
	Contract string `json:"contract"`
	Decimals int    `json:"decimals"`
	Native   bool   `json:"native"`
	RateCNY  string `json:"rate_cny"`
}

type CryptoDepositConfigService struct {
	prices    cryptoPrices
	repo      SettingRepository
	key       []byte
	entClient *dbent.Client
}

func NewCryptoDepositConfigService(repo SettingRepository, key []byte, clients ...*dbent.Client) *CryptoDepositConfigService {
	service := &CryptoDepositConfigService{repo: repo, key: append([]byte(nil), key...)}
	if len(clients) > 0 {
		service.entClient = clients[0]
	}
	return service
}

func (s *CryptoDepositConfigService) GetAdminConfig(ctx context.Context) (*CryptoDepositAdminConfig, error) {
	cfg, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	result := cloneCryptoDepositAdminConfig(cfg)
	result.EncryptionConfigured = s != nil && len(s.key) == payment.AES256KeySize
	if result.Networks == nil {
		result.Networks = []CryptoDepositAdminNetwork{}
	}
	for index := range result.Networks {
		result.Networks[index].Addresses = []string{}
		if result.Networks[index].Assets == nil {
			result.Networks[index].Assets = []CryptoDepositAdminAsset{}
		}
		result.Networks[index].RPCURLConfigured = strings.TrimSpace(result.Networks[index].RPCURL) != ""
		result.Networks[index].RPCURL = ""
		result.Networks[index].RPCBackupCount = len(result.Networks[index].RPCBackups)
		result.Networks[index].RPCBackups = nil
		result.Networks[index].ClearRPCBackups = false
		result.Networks[index].ClearRPCURL = false
	}
	return result, nil
}

func (s *CryptoDepositConfigService) LoadChains(ctx context.Context) ([]cryptoChainConfig, error) {
	cfg, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	chains, err := cryptoAdminConfigChains(cfg)
	for i := range chains {
		chains[i].pool.db = s.entClient
		if s.prices.transport != nil {
			chains[i].pool.client.Transport = s.prices.transport
		}
	}
	return chains, err
}

func defaultCryptoSweepAdminConfig() *CryptoSweepAdminConfig {
	config := &CryptoSweepAdminConfig{GlobalMinUSD: "1000", Networks: make([]CryptoSweepAdminNetwork, 0, 5)}
	for _, chain := range []string{cryptoChainBSC, cryptoChainEthereum, cryptoChainPolygon, cryptoChainPlasma, cryptoChainSolana} {
		network := CryptoSweepAdminNetwork{Chain: chain, SweepMinPerAddress: "3"}
		switch chain {
		case cryptoChainBSC:
			network.GasTopUpWei = "2000000000000000"
		case cryptoChainEthereum:
			network.GasTopUpWei = "8000000000000000"
		case cryptoChainPolygon:
			network.GasTopUpWei = "500000000000000000"
		case cryptoChainPlasma:
			network.GasTopUpWei = "5000000000000000"
		case cryptoChainSolana:
			network.SweepMinPerAddress = "1"
		}
		config.Networks = append(config.Networks, network)
	}
	return config
}

func (s *CryptoDepositConfigService) GetSweepAdminConfig(ctx context.Context) (*CryptoSweepAdminConfig, error) {
	if s == nil || s.repo == nil {
		return defaultCryptoSweepAdminConfig(), nil
	}
	return s.readSweepConfig(ctx, nil)
}

func (s *CryptoDepositConfigService) readSweepConfig(ctx context.Context, tx *dbent.Tx) (*CryptoSweepAdminConfig, error) {
	var ciphertext string
	var err error
	if tx != nil {
		var row *dbent.Setting
		row, err = tx.Setting.Query().Where(setting.KeyEQ(cryptoSweepConfigSettingKey)).Only(ctx)
		if err == nil {
			ciphertext = row.Value
		}
	} else {
		ciphertext, err = s.repo.GetValue(ctx, cryptoSweepConfigSettingKey)
	}
	if errors.Is(err, ErrSettingNotFound) || dbent.IsNotFound(err) {
		return defaultCryptoSweepAdminConfig(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load crypto sweep settings: %w", err)
	}
	if len(s.key) != payment.AES256KeySize {
		return nil, errors.New("crypto sweep settings cannot be decrypted without the configured TOTP_ENCRYPTION_KEY")
	}
	plain, err := payment.OpenSecret(ciphertext, s.key)
	if err != nil {
		return nil, fmt.Errorf("decrypt crypto sweep settings: %w", err)
	}
	var config CryptoSweepAdminConfig
	if err := json.Unmarshal([]byte(plain), &config); err != nil {
		return nil, fmt.Errorf("decode crypto sweep settings: %w", err)
	}
	if config.GlobalMinUSD == "" {
		config.GlobalMinUSD = "1000"
	}
	if config.Networks == nil {
		config.Networks = []CryptoSweepAdminNetwork{}
	}
	for i := range config.Networks {
		n := &config.Networks[i]
		n.Destination = n.ApprovedTarget
		n.ConfirmDestination = ""
	}
	return &config, nil
}

// Callers must verify a fresh TOTP. Only the new destination and its
// confirmation are editable; the previous pin is an optimistic concurrency check.
func (s *CryptoDepositConfigService) UpdateSweepAdminConfig(ctx context.Context, actorID int64, request CryptoSweepAdminConfig) (*CryptoSweepAdminConfig, error) {
	if s == nil || s.repo == nil || len(s.key) != payment.AES256KeySize {
		return nil, errors.New("crypto sweep settings require the encrypted admin configuration")
	}
	if actorID <= 0 || len(request.Networks) > 5 {
		return nil, errors.New("invalid crypto sweep administrator or network count")
	}
	chains, err := s.LoadChains(ctx)
	if err != nil {
		return nil, err
	}
	depositChains := make(map[string]cryptoChainConfig, len(chains))
	for _, chain := range chains {
		depositChains[chain.Chain] = chain
	}
	wallet, err := s.WalletStatus(ctx)
	if err != nil {
		return nil, err
	}
	if !wallet.Configured {
		return nil, errors.New("initialized hot wallet is required before approving sweeps")
	}
	var tx *dbent.Tx
	if s.entClient != nil {
		var err error
		tx, err = s.entClient.Tx(ctx)
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback() }()
		if err = lockSweepSetting(ctx, tx, "settings"); err != nil {
			return nil, err
		}
	}
	previous, err := s.readSweepConfig(ctx, tx)
	if err != nil {
		return nil, err
	}
	if request.GlobalMinUSD == "" {
		request.GlobalMinUSD = previous.GlobalMinUSD
	}
	if _, err = globalSweepMinimum(request.GlobalMinUSD); err != nil {
		return nil, err
	}
	saved := make(map[string]CryptoSweepAdminNetwork, len(previous.Networks))
	for _, n := range previous.Networks {
		saved[n.Chain] = n
	}
	if tx != nil {
		for _, n := range previous.Networks {
			if n.Enabled && previous.Enabled {
				if err = lockSweepSetting(ctx, tx, n.Chain); err != nil {
					return nil, err
				}
			}
		}
	}
	request.Networks = append([]CryptoSweepAdminNetwork(nil), request.Networks...)
	seen := make(map[string]struct{}, len(request.Networks))
	now := time.Now().UTC()
	for index := range request.Networks {
		network := &request.Networks[index]
		network.Chain = strings.ToLower(strings.TrimSpace(network.Chain))
		if !isCryptoEVMSweepChain(network.Chain) && network.Chain != cryptoChainSolana {
			return nil, fmt.Errorf("unsupported crypto sweep chain %q", network.Chain)
		}
		if _, exists := seen[network.Chain]; exists {
			return nil, fmt.Errorf("duplicate crypto sweep network %s", network.Chain)
		}
		seen[network.Chain] = struct{}{}
		old := saved[network.Chain]
		if !cryptoSweepAddressEqual(network.Chain, network.ApprovedTarget, old.ApprovedTarget) {
			return nil, fmt.Errorf("%s: sweep destination changed; reload before saving", network.Chain)
		}
		requestedAddress, confirm := strings.TrimSpace(network.Destination), strings.TrimSpace(network.ConfirmDestination)
		target := requestedAddress
		network.Destination, network.ConfirmDestination = "", ""
		network.ApprovedTarget, network.ApprovedAt, network.ApprovedBy = old.ApprovedTarget, old.ApprovedAt, old.ApprovedBy
		if !network.Enabled {
			continue
		}
		if !request.Enabled {
			return nil, errors.New("enabled sweep network requires the global sweep switch")
		}
		if _, enabled := depositChains[network.Chain]; !enabled {
			return nil, fmt.Errorf("%s deposit network must be enabled before sweeping", network.Chain)
		}
		if err := validateCryptoSweepLimits(*network); err != nil {
			return nil, fmt.Errorf("%s: %w", network.Chain, err)
		}
		if target == "" {
			target = old.ApprovedTarget
		}
		target, err = normalizeSweepDestination(network.Chain, target, wallet)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", network.Chain, err)
		}
		for _, dep := range chains {
			if dep.Chain == network.Chain && dep.SharedAddress != "" && strings.EqualFold(dep.SharedAddress, target) {
				return nil, errors.New("shared address cannot be a sweep destination")
			}
		}
		if !cryptoSweepAddressEqual(network.Chain, target, old.ApprovedTarget) {
			gas := wallet.HotEVMAddress
			if network.Chain == cryptoChainSolana {
				gas = wallet.HotSolanaAddress
			}
			if cryptoSweepAddressEqual(network.Chain, target, gas) {
				return nil, fmt.Errorf("%s: destination must differ from the gas wallet", network.Chain)
			}
			if requestedAddress != confirm {
				return nil, fmt.Errorf("%s: confirm the full new destination", network.Chain)
			}
			if tx != nil {
				if !old.Enabled || !previous.Enabled {
					if err = lockSweepSetting(ctx, tx, network.Chain); err != nil {
						return nil, err
					}
				}
				if _, err = tx.ExecContext(ctx, `INSERT INTO crypto_treasury_changes(actor_id,chain,previous_target,new_target) VALUES($1,$2,$3,$4)`, actorID, network.Chain, old.ApprovedTarget, target); err != nil {
					return nil, err
				}
				if err = checkSweepDestinationChange(ctx, tx, network.Chain, target); err != nil {
					return nil, err
				}
			}
		}
		network.ApprovedTarget = target
		network.ApprovedAt = now
		network.ApprovedBy = actorID
	}
	for _, old := range previous.Networks {
		if _, ok := seen[old.Chain]; !ok && old.ApprovedTarget != "" {
			old.Enabled = false
			old.Destination = ""
			request.Networks = append(request.Networks, old)
		}
	}
	if request.Enabled {
		active := false
		for _, network := range request.Networks {
			active = active || network.Enabled
		}
		if !active {
			return nil, errors.New("crypto sweep has no enabled network")
		}
	}
	plain, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode crypto sweep settings: %w", err)
	}
	ciphertext, err := payment.SealSecret(string(plain), s.key)
	clear(plain)
	if err != nil {
		return nil, fmt.Errorf("encrypt crypto sweep settings: %w", err)
	}
	if tx != nil {
		err = tx.Setting.Create().SetKey(cryptoSweepConfigSettingKey).SetValue(ciphertext).SetUpdatedAt(now).
			OnConflictColumns(setting.FieldKey).UpdateNewValues().Exec(ctx)
		if err == nil {
			err = tx.Commit()
		}
	} else {
		err = s.repo.Set(ctx, cryptoSweepConfigSettingKey, ciphertext)
	}
	if err != nil {
		return nil, fmt.Errorf("save crypto sweep settings: %w", err)
	}
	return s.GetSweepAdminConfig(ctx)
}

func (s *CryptoDepositConfigService) Update(ctx context.Context, request CryptoDepositAdminConfig) (*CryptoDepositAdminConfig, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("crypto deposit settings repository is unavailable")
	}
	if len(s.key) != payment.AES256KeySize {
		return nil, errors.New("configure a fixed TOTP_ENCRYPTION_KEY before saving crypto RPC settings")
	}
	if len(request.Networks) > 5 {
		return nil, errors.New("at most five crypto networks can be configured")
	}
	previous, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	saved := map[string]CryptoDepositAdminNetwork{}
	for _, network := range previous.Networks {
		saved[network.Chain] = network
	}

	next := cloneCryptoDepositAdminConfig(&request)
	next.EncryptionConfigured = true
	seen := make(map[string]struct{}, len(next.Networks))
	for index := range next.Networks {
		network := &next.Networks[index]
		applyCryptoAdminNetworkDefaults(network)
		if _, _, err := network.stableBounds(); err != nil {
			return nil, err
		}
		network.Chain = strings.ToLower(strings.TrimSpace(network.Chain))
		if !isSupportedCryptoChain(network.Chain) {
			return nil, fmt.Errorf("unsupported crypto network %q", network.Chain)
		}
		if _, exists := seen[network.Chain]; exists {
			return nil, fmt.Errorf("duplicate crypto network %s", network.Chain)
		}
		seen[network.Chain] = struct{}{}
		network.SharedAddress = strings.TrimSpace(network.SharedAddress)
		if network.SharedEnabled {
			target, err := s.validateSharedAddress(ctx, network.Chain, network.SharedAddress)
			if err != nil {
				return nil, err
			}
			if (!saved[network.Chain].SharedEnabled || !strings.EqualFold(saved[network.Chain].SharedAddress, target)) && network.ConfirmShared != network.SharedAddress {
				return nil, errors.New("confirm shared address")
			}
			network.SharedAddress = target
		}
		network.ConfirmShared = ""
		if network.ClearRPCURL {
			network.RPCURL = ""
		} else if strings.TrimSpace(network.RPCURL) == "" {
			network.RPCURL = saved[network.Chain].RPCURL
		}
		network.RPCURL = strings.TrimSpace(network.RPCURL)
		network.RPCURLConfigured = network.RPCURL != ""
		if network.ClearRPCBackups || network.ClearRPCURL {
			network.RPCBackups = nil
			network.DualRPC = false
		} else if len(network.RPCBackups) == 0 {
			network.RPCBackups = saved[network.Chain].RPCBackups
		}
		if network.RateMode == "" {
			// Clients predating both controls omit them; do not weaken an
			// existing dual policy on an unrelated save.
			if !network.ClearRPCURL && !network.ClearRPCBackups && saved[network.Chain].DualRPC {
				network.DualRPC = true
			}
			network.RateMode = saved[network.Chain].RateMode
		}
		if network.RateMode == "" {
			network.RateMode = "manual"
		}
		if network.RateMode == "c2c" {
			network.RateSource = ""
			network.RateUpdatedAt = ""
			for i := range network.Assets {
				network.Assets[i].RateCNY = ""
			}
		}
		if network.RateMode != "" && network.RateMode != "c2c" && network.RateMode != "manual" {
			return nil, errors.New("unsupported rate mode")
		}
		if len(network.RPCBackups) > 0 || network.DualRPC {
			endpoints, err := cryptoEndpoints(network.RPCURL, network.RPCBackups, network.DualRPC)
			if err != nil {
				return nil, err
			}
			network.RPCBackups = endpoints[1:]
		}
		network.RPCBackupCount = len(network.RPCBackups)
		network.ClearRPCBackups = false
		network.ClearRPCURL = false
		if network.Enabled && network.RPCURL != "" {
			parsed, parseErr := url.Parse(network.RPCURL)
			if parseErr != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" {
				return nil, fmt.Errorf("%s requires a valid HTTPS RPC URL", network.Chain)
			}
		}
		if len(network.Assets) == 0 {
			for _, asset := range cryptoDefaultAssets(network.Chain) {
				network.Assets = append(network.Assets, CryptoDepositAdminAsset{Symbol: asset.Symbol, Contract: asset.Contract, Decimals: asset.Decimals, Native: asset.Native})
			}
		}
		// User addresses are HD-derived; do not persist newly supplied pools.
		network.Addresses = []string{}
	}

	if _, err := cryptoAdminConfigChains(next); err != nil {
		return nil, err
	}
	plain, err := json.Marshal(next)
	if err != nil {
		return nil, fmt.Errorf("encode crypto deposit settings: %w", err)
	}
	ciphertext, err := payment.SealSecret(string(plain), s.key)
	if err != nil {
		return nil, fmt.Errorf("encrypt crypto deposit settings: %w", err)
	}
	if err := s.repo.Set(ctx, cryptoDepositConfigSettingKey, ciphertext); err != nil {
		return nil, fmt.Errorf("save crypto deposit settings: %w", err)
	}
	return s.GetAdminConfig(ctx)
}

func (s *CryptoDepositConfigService) load(ctx context.Context) (*CryptoDepositAdminConfig, error) {
	if s == nil || s.repo == nil {
		return cryptoAdminConfigFromEnv(), nil
	}
	ciphertext, err := s.repo.GetValue(ctx, cryptoDepositConfigSettingKey)
	if errors.Is(err, ErrSettingNotFound) {
		return cryptoAdminConfigFromEnv(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load crypto deposit settings: %w", err)
	}
	if len(s.key) != payment.AES256KeySize {
		return nil, errors.New("crypto deposit settings cannot be decrypted without the configured TOTP_ENCRYPTION_KEY")
	}
	plain, err := payment.OpenSecret(ciphertext, s.key)
	if err != nil {
		return nil, fmt.Errorf("decrypt crypto deposit settings: %w", err)
	}
	var cfg CryptoDepositAdminConfig
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil {
		return nil, fmt.Errorf("decode crypto deposit settings: %w", err)
	}
	return &cfg, nil
}

func cryptoAdminConfigFromEnv() *CryptoDepositAdminConfig {
	chains, err := loadCryptoChains()
	if err != nil {
		return &CryptoDepositAdminConfig{Networks: defaultCryptoAdminNetworks()}
	}
	cfg := &CryptoDepositAdminConfig{Enabled: len(chains) > 0, Networks: make([]CryptoDepositAdminNetwork, 0, 5)}
	configured := make(map[string]bool, len(chains))
	for _, chain := range chains {
		configured[chain.Chain] = true
		cfg.Networks = append(cfg.Networks, cryptoAdminNetworkFromChain(chain))
	}
	for _, network := range defaultCryptoAdminNetworks() {
		if !configured[network.Chain] {
			network.Enabled = len(chains) == 0 && network.Chain == cryptoChainBSC
			cfg.Networks = append(cfg.Networks, network)
		}
	}
	return cfg
}

func cryptoAdminNetworkFromChain(chain cryptoChainConfig) CryptoDepositAdminNetwork {
	network := CryptoDepositAdminNetwork{
		Chain: chain.Chain, Enabled: true, RPCURL: chain.RPC, RPCBackups: chain.Backups, DualRPC: chain.DualRPC, RateMode: chain.RateMode, RPCURLConfigured: chain.RPC != "",
		ChainID: chain.ChainID, Confirmations: chain.Confirmations, Addresses: []string{},
		RateSource: chain.RateSource, RateUpdatedAt: chain.RateUpdatedAt,
		RateMaxAgeSeconds: uint64(chain.RateMaxAge / time.Second), MaxHeadAgeSeconds: uint64(chain.MaxHeadAge / time.Second),
		CanonicalRecheckSeconds: uint64(chain.RecheckEvery / time.Second), ProvisionalCredit: chain.ProvisionalCredit,
	}
	for _, asset := range chain.Assets {
		network.Assets = append(network.Assets, CryptoDepositAdminAsset{Symbol: asset.Symbol, Contract: asset.Contract, Decimals: asset.Decimals, Native: asset.Native, RateCNY: chain.RatesCNY[asset.Symbol].String()})
	}
	return network
}

func defaultCryptoAdminNetworks() []CryptoDepositAdminNetwork {
	chains := []string{cryptoChainBSC, cryptoChainEthereum, cryptoChainPolygon, cryptoChainPlasma, cryptoChainSolana}
	out := make([]CryptoDepositAdminNetwork, 0, len(chains))
	rateUpdatedAt := time.Now().UTC().Format(time.RFC3339)
	for _, chain := range chains {
		network := CryptoDepositAdminNetwork{
			Chain: chain, ChainID: cryptoChainID(chain), Confirmations: cryptoDefaultConfirmations(chain), Addresses: []string{},
			RateMode: "manual", RateSource: "manual", CreditMinAmount: "0.001", CreditMaxAmount: "10000",
			ProvisionalCredit: chain != cryptoChainSolana,
			RateUpdatedAt:     rateUpdatedAt,
			RateMaxAgeSeconds: defaultCryptoRateMaxAgeSeconds, MaxHeadAgeSeconds: defaultCryptoMaxHeadAgeSeconds,
			CanonicalRecheckSeconds: 60,
		}
		for _, asset := range cryptoDefaultAssets(chain) {
			if asset.Native {
				continue // Native assets require their own price; never assign the stablecoin rate.
			}
			network.Assets = append(network.Assets, CryptoDepositAdminAsset{Symbol: asset.Symbol, Contract: asset.Contract, Decimals: asset.Decimals, RateCNY: "6.7"})
		}
		out = append(out, network)
	}
	return out
}

// Empty bounds preserve the payment-only checks for previously stored networks.
func (n CryptoDepositAdminNetwork) stableBounds() (decimal.Decimal, decimal.Decimal, error) {
	if n.CreditMinAmount == "" && n.CreditMaxAmount == "" {
		return decimal.Zero, decimal.Zero, nil
	}
	parse := func(raw string) (decimal.Decimal, bool) {
		if len(raw) > 30 || strings.Trim(raw, "0123456789.") != "" {
			return decimal.Zero, false
		}
		v, err := decimal.NewFromString(raw)
		return v, err == nil && v.IsPositive() && v.Exponent() >= -6
	}
	lo, ok := parse(n.CreditMinAmount)
	hi, valid := parse(n.CreditMaxAmount)
	if !ok || !valid || lo.GreaterThan(hi) {
		return decimal.Zero, decimal.Zero, fmt.Errorf("%s: invalid stablecoin credit range (positive min <= max, up to six decimals)", n.Chain)
	}
	return lo, hi, nil
}

func applyCryptoAdminNetworkDefaults(network *CryptoDepositAdminNetwork) {
	if network == nil {
		return
	}
	if network.RateMaxAgeSeconds == 0 {
		network.RateMaxAgeSeconds = defaultCryptoRateMaxAgeSeconds
	}
	if network.MaxHeadAgeSeconds == 0 {
		network.MaxHeadAgeSeconds = defaultCryptoMaxHeadAgeSeconds
	}
	if network.CanonicalRecheckSeconds == 0 {
		network.CanonicalRecheckSeconds = defaultCryptoCanonicalRecheckSeconds
	}
}

func cloneCryptoDepositAdminConfig(input *CryptoDepositAdminConfig) *CryptoDepositAdminConfig {
	if input == nil {
		return &CryptoDepositAdminConfig{Networks: defaultCryptoAdminNetworks()}
	}
	clone := &CryptoDepositAdminConfig{Enabled: input.Enabled, Networks: make([]CryptoDepositAdminNetwork, len(input.Networks))}
	for index, network := range input.Networks {
		clone.Networks[index] = network
		clone.Networks[index].RPCBackups = append([]string(nil), network.RPCBackups...)
		clone.Networks[index].Addresses = append([]string{}, network.Addresses...)
		clone.Networks[index].Assets = append([]CryptoDepositAdminAsset{}, network.Assets...)
	}
	return clone
}

func isSupportedCryptoChain(chain string) bool {
	switch chain {
	case cryptoChainBSC, cryptoChainEthereum, cryptoChainPolygon, cryptoChainPlasma, cryptoChainSolana:
		return true
	default:
		return false
	}
}

func cryptoAdminConfigChains(cfg *CryptoDepositAdminConfig) ([]cryptoChainConfig, error) {
	if cfg == nil || !cfg.Enabled {
		return nil, nil
	}
	values := map[string]string{"AIVOZA_CRYPTO_DEPOSITS": "true"}
	var selected []string
	selectedNetworks := make(map[string]CryptoDepositAdminNetwork, len(cfg.Networks))
	for _, network := range cfg.Networks {
		if !network.Enabled {
			continue
		}
		chain := strings.ToLower(strings.TrimSpace(network.Chain))
		if !isSupportedCryptoChain(chain) {
			return nil, fmt.Errorf("unsupported crypto network %q", network.Chain)
		}
		selected = append(selected, chain)
		selectedNetworks[chain] = network
		prefix := "AIVOZA_CRYPTO_" + cryptoChainEnvName(chain) + "_"
		values[prefix+"RPC_URL"] = strings.TrimSpace(network.RPCURL)
		backups, _ := json.Marshal(network.RPCBackups)
		values[prefix+"RPC_BACKUPS"] = string(backups)
		values[prefix+"RPC_DUAL"] = strconv.FormatBool(network.DualRPC)
		values[prefix+"RATE_MODE"] = network.RateMode
		if network.ChainID > 0 {
			values[prefix+"CHAIN_ID"] = strconv.FormatInt(network.ChainID, 10)
		}
		values[prefix+"CONFIRMATIONS"] = strconv.FormatUint(network.Confirmations, 10)
		values[prefix+"RATE_SOURCE"] = strings.TrimSpace(network.RateSource)
		values[prefix+"RATE_UPDATED_AT"] = strings.TrimSpace(network.RateUpdatedAt)
		values[prefix+"RATE_MAX_AGE_SECONDS"] = strconv.FormatUint(network.RateMaxAgeSeconds, 10)
		values[prefix+"MAX_HEAD_AGE_SECONDS"] = strconv.FormatUint(network.MaxHeadAgeSeconds, 10)
		values[prefix+"CANONICAL_RECHECK_SECONDS"] = strconv.FormatUint(network.CanonicalRecheckSeconds, 10)
		values[prefix+"PROVISIONAL_CREDIT"] = strconv.FormatBool(network.ProvisionalCredit)
		assetDeclarations := make([]string, 0, len(network.Assets))
		for _, asset := range network.Assets {
			contract := strings.TrimSpace(asset.Contract)
			if asset.Native {
				contract = "native"
			}
			assetDeclarations = append(assetDeclarations, strings.ToUpper(strings.TrimSpace(asset.Symbol))+"="+contract+":"+strconv.Itoa(asset.Decimals))
			values[prefix+cryptoRateEnvName(asset.Symbol)+"_CNY"] = strings.TrimSpace(asset.RateCNY)
			if strings.EqualFold(strings.TrimSpace(asset.Symbol), "USDT") {
				values[prefix+"CNY_PER_USDT"] = strings.TrimSpace(asset.RateCNY)
			}
		}
		values[prefix+"ASSETS"] = strings.Join(assetDeclarations, ",")
	}
	values["AIVOZA_CRYPTO_NETWORKS"] = strings.Join(selected, ",")
	chains, err := loadCryptoChainsFrom(func(key string) string {
		if value, ok := values[key]; ok {
			return value
		}
		return ""
	})
	if err != nil {
		return nil, err
	}
	for i := range chains {
		network := selectedNetworks[chains[i].Chain]
		if network.SharedEnabled && isCryptoEVMSweepChain(chains[i].Chain) {
			chains[i].SharedAddress = network.SharedAddress
		}
		chains[i].CreditMin, chains[i].CreditMax, err = selectedNetworks[chains[i].Chain].stableBounds()
		if err != nil {
			return nil, err
		}
	}
	return chains, nil
}
