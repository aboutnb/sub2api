package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type cryptoDepositSettingsRepoStub struct {
	values map[string]string
}

func (r *cryptoDepositSettingsRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	value, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: value}, nil
}

func (r *cryptoDepositSettingsRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	setting, err := r.Get(ctx, key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (r *cryptoDepositSettingsRepoStub) Set(_ context.Context, key, value string) error {
	if r.values == nil {
		r.values = make(map[string]string)
	}
	r.values[key] = value
	return nil
}

func (r *cryptoDepositSettingsRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	return nil, errors.New("not implemented")
}

func (r *cryptoDepositSettingsRepoStub) SetMultiple(context.Context, map[string]string) error {
	return errors.New("not implemented")
}

func (r *cryptoDepositSettingsRepoStub) GetAll(context.Context) (map[string]string, error) {
	return nil, errors.New("not implemented")
}

func (r *cryptoDepositSettingsRepoStub) Delete(context.Context, string) error {
	return errors.New("not implemented")
}

func TestCryptoDepositConfigServiceEncryptsRPCAndLoadsRuntimeConfig(t *testing.T) {
	repo := &cryptoDepositSettingsRepoStub{}
	service := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("k", 32)))
	network := CryptoDepositAdminNetwork{
		Chain: cryptoChainBSC, Enabled: true, RPCURL: "https://rpc.example/v1?token=private-rpc-token",
		ChainID: 56, Confirmations: 3, Addresses: []string{"0x1111111111111111111111111111111111111111"},
		Assets:     []CryptoDepositAdminAsset{{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18, RateCNY: "7.12"}},
		RateSource: "operator-confirmed test fixture", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339),
		RateMaxAgeSeconds: 3600, MaxHeadAgeSeconds: 60, CanonicalRecheckSeconds: 10,
	}
	updated, err := service.Update(context.Background(), CryptoDepositAdminConfig{Enabled: true, Networks: []CryptoDepositAdminNetwork{network}})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if raw := repo.values[cryptoDepositConfigSettingKey]; strings.Contains(raw, "private-rpc-token") || strings.Contains(raw, network.RPCURL) {
		t.Fatal("persisted setting contains plaintext RPC URL")
	}
	if updated.Networks[0].RPCURL != "" || !updated.Networks[0].RPCURLConfigured {
		t.Fatalf("admin config leaked RPC URL or lost configured marker: %+v", updated.Networks[0])
	}
	chains, err := service.LoadChains(context.Background())
	if err != nil {
		t.Fatalf("LoadChains() error = %v", err)
	}
	if len(chains) != 1 || chains[0].RPC != network.RPCURL || chains[0].Chain != cryptoChainBSC {
		t.Fatalf("runtime config = %+v", chains)
	}
}

func TestCryptoDepositConfigServiceDoesNotRequireManualAddressPoolAndRejectsMissingEncryptionKey(t *testing.T) {
	repo := &cryptoDepositSettingsRepoStub{}
	service := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("k", 32)))
	network := CryptoDepositAdminNetwork{
		Chain: cryptoChainBSC, Enabled: true, RPCURL: "https://rpc.example", ChainID: 56, Confirmations: 3,
		Addresses: []string{"not-an-address"}, Assets: []CryptoDepositAdminAsset{{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18, RateCNY: "7"}},
		RateSource: "test", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600,
		MaxHeadAgeSeconds: 60, CanonicalRecheckSeconds: 10,
	}
	if _, err := service.Update(context.Background(), CryptoDepositAdminConfig{Enabled: true, Networks: []CryptoDepositAdminNetwork{network}}); err != nil {
		t.Fatalf("Update() should no longer depend on a manual receive pool: %v", err)
	}
	if _, err := NewCryptoDepositConfigService(repo, nil).Update(context.Background(), CryptoDepositAdminConfig{}); err == nil {
		t.Fatal("Update() accepted a missing encryption key")
	}
}

func TestCryptoDepositConfigServiceReturnsEmptyCollectionsInsteadOfNull(t *testing.T) {
	repo := &cryptoDepositSettingsRepoStub{}
	service := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("k", 32)))
	config, err := service.Update(context.Background(), CryptoDepositAdminConfig{
		Networks: []CryptoDepositAdminNetwork{{Chain: cryptoChainBSC}},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(config.Networks) != 1 {
		t.Fatalf("network count = %d, want 1", len(config.Networks))
	}
	if config.Networks[0].Addresses == nil || config.Networks[0].Assets == nil {
		t.Fatalf("empty collections must be JSON arrays, got addresses=%v assets=%v", config.Networks[0].Addresses, config.Networks[0].Assets)
	}
	if config.Networks[0].RateMaxAgeSeconds != defaultCryptoRateMaxAgeSeconds || config.Networks[0].MaxHeadAgeSeconds != defaultCryptoMaxHeadAgeSeconds || config.Networks[0].CanonicalRecheckSeconds != defaultCryptoCanonicalRecheckSeconds {
		t.Fatalf("freshness defaults = rate %d, head %d, recheck %d", config.Networks[0].RateMaxAgeSeconds, config.Networks[0].MaxHeadAgeSeconds, config.Networks[0].CanonicalRecheckSeconds)
	}
}

func TestCryptoAdminDefaultNetworksHaveFreshnessDefaultsAndRemainDisabled(t *testing.T) {
	networks := defaultCryptoAdminNetworks()
	if len(networks) != 5 {
		t.Fatalf("default network count = %d, want 5", len(networks))
	}
	for _, network := range networks {
		if network.Enabled {
			t.Errorf("%s unexpectedly enabled in default config", network.Chain)
		}
		if _, err := time.Parse(time.RFC3339, network.RateUpdatedAt); err != nil {
			t.Errorf("%s rate update default is not RFC3339: %q", network.Chain, network.RateUpdatedAt)
		}
		if network.RateMaxAgeSeconds != defaultCryptoRateMaxAgeSeconds || network.MaxHeadAgeSeconds != defaultCryptoMaxHeadAgeSeconds || network.CanonicalRecheckSeconds != 60 {
			t.Errorf("%s freshness defaults = rate %d, head %d, recheck %d", network.Chain, network.RateMaxAgeSeconds, network.MaxHeadAgeSeconds, network.CanonicalRecheckSeconds)
		}
	}
}

func TestCryptoAdminConfigChainsLeavesSolanaChainIdentityToGenesisValidation(t *testing.T) {
	network := CryptoDepositAdminNetwork{
		Chain: cryptoChainSolana, Enabled: true, RPCURL: "https://solana-rpc.example", Confirmations: 1,
		Addresses:  []string{"So11111111111111111111111111111111111111112"},
		Assets:     []CryptoDepositAdminAsset{{Symbol: "USDT", Contract: "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB", Decimals: 6, RateCNY: "7.1"}},
		RateSource: "fixture", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600,
		MaxHeadAgeSeconds: 60, CanonicalRecheckSeconds: 10,
	}
	chains, err := cryptoAdminConfigChains(&CryptoDepositAdminConfig{Enabled: true, Networks: []CryptoDepositAdminNetwork{network}})
	if err != nil {
		t.Fatalf("cryptoAdminConfigChains() error = %v", err)
	}
	if len(chains) != 1 || chains[0].Chain != cryptoChainSolana || chains[0].ChainID != 0 {
		t.Fatalf("Solana config = %+v", chains)
	}
}

func TestCryptoFreshTemplateRoundTripAndLegacy(t *testing.T) {
	t.Setenv("AIVOZA_CRYPTO_DEPOSITS", "false")
	ctx := context.Background()
	repo := &cryptoDepositSettingsRepoStub{}
	svc := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("k", 32)))
	cfg, err := svc.GetAdminConfig(ctx)
	if err != nil || cfg.Enabled || len(cfg.Networks) != 5 {
		t.Fatalf("new config: %v", err)
	}
	for _, n := range cfg.Networks {
		if n.Enabled != (n.Chain == cryptoChainBSC) || n.ProvisionalCredit == (n.Chain == cryptoChainSolana) || n.CreditMinAmount != "0.001" || n.CreditMaxAmount != "10000" {
			t.Fatalf("unexpected template for %s", n.Chain)
		}
		for _, a := range n.Assets {
			if a.Native || a.RateCNY != "6.7" {
				t.Fatalf("unsafe template price for %s", a.Symbol)
			}
		}
	}
	cfg.Enabled = true
	cfg.Networks[0].RPCURL = "https://fixture.example"
	saved, err := svc.Update(ctx, *cfg)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Networks[0].RPCURL != "" || !saved.Networks[0].RPCURLConfigured {
		t.Fatal("missing masked RPC")
	}
	chains, err := svc.LoadChains(ctx)
	if err != nil || len(chains) != 1 || chains[0].CreditMax.String() != "10000" || chains[0].RatesCNY["USDT"].String() != "6.7" {
		t.Fatalf("runtime: %v", err)
	}
	saved.Networks[0].CreditMinAmount = "10001"
	if _, err = svc.Update(ctx, *saved); err == nil {
		t.Fatal("inverted range was accepted")
	}
	saved.Networks[0].CreditMinAmount = ""
	saved.Networks[0].CreditMaxAmount = ""
	saved.Networks[0].ProvisionalCredit = false
	saved.Networks[0].CanonicalRecheckSeconds = 700
	if _, err = svc.Update(ctx, *saved); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetAdminConfig(ctx)
	if err != nil || got.Networks[0].CreditMaxAmount != "" || got.Networks[0].ProvisionalCredit || got.Networks[0].CanonicalRecheckSeconds != 700 {
		t.Fatal("legacy values overridden")
	}
}
