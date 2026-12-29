package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

func TestCryptoWalletVaultDecryptsAndDerivesKedayaEVMAddress(t *testing.T) {
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	key := []byte(strings.Repeat("k", payment.AES256KeySize))
	repo := &cryptoDepositSettingsRepoStub{}
	plain, err := json.Marshal(cryptoWalletVault{Version: 1, DepositMnemonic: depositMnemonic, HotMnemonic: hotMnemonic})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := payment.SealSecret(string(plain), key)
	if err != nil {
		t.Fatal(err)
	}
	repo.values = map[string]string{cryptoWalletVaultSettingKey: ciphertext}
	service := NewCryptoDepositConfigService(repo, key)
	status, err := service.WalletStatus(context.Background())
	if err != nil {
		t.Fatalf("WalletStatus() error = %v", err)
	}
	if !status.Configured || !status.DepositConfigured || !status.HotConfigured || !status.GasConfigured {
		t.Fatalf("wallet status = %+v", status)
	}
	if status.HotEVMAddress == "" || status.HotSolanaAddress == "" {
		t.Fatalf("hot wallet addresses were not derived: %+v", status)
	}
	address, err := service.deriveDepositAddress(context.Background(), cryptoChainEthereum, 0)
	if err != nil {
		t.Fatalf("deriveDepositAddress() error = %v", err)
	}
	if address != "0x9858effd232b4033e47d90003d41ec34ecaeda94" {
		t.Fatalf("EVM address = %s, want Kedaya-compatible vector", address)
	}
	if strings.Contains(repo.values[cryptoWalletVaultSettingKey], depositMnemonic) || strings.Contains(repo.values[cryptoWalletVaultSettingKey], hotMnemonic) {
		t.Fatal("wallet vault persisted a plaintext mnemonic")
	}
}

func TestCryptoWalletInitializationRejectsInvalidOrDuplicateMnemonics(t *testing.T) {
	service := NewCryptoDepositConfigService(&cryptoDepositSettingsRepoStub{}, []byte(strings.Repeat("k", payment.AES256KeySize)))
	if err := service.InitializeWallet(context.Background(), "not a mnemonic", "not a mnemonic"); err == nil {
		t.Fatal("invalid mnemonics were accepted")
	}
	const mnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	if err := service.InitializeWallet(context.Background(), mnemonic, mnemonic); err == nil || !strings.Contains(err.Error(), "different mnemonics") {
		t.Fatalf("duplicate mnemonic result = %v", err)
	}
}

func TestCryptoWalletVaultRestoreRequiresTheOriginalEncryptionKey(t *testing.T) {
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	key := []byte(strings.Repeat("k", payment.AES256KeySize))
	plain, err := json.Marshal(cryptoWalletVault{Version: 1, DepositMnemonic: depositMnemonic, HotMnemonic: hotMnemonic})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := payment.SealSecret(string(plain), key)
	if err != nil {
		t.Fatal(err)
	}
	repo := &cryptoDepositSettingsRepoStub{values: map[string]string{cryptoWalletVaultSettingKey: ciphertext}}
	if _, err := NewCryptoDepositConfigService(repo, key).WalletStatus(context.Background()); err != nil {
		t.Fatalf("vault restore with original key failed: %v", err)
	}
	if _, err := NewCryptoDepositConfigService(repo, []byte(strings.Repeat("x", payment.AES256KeySize))).WalletStatus(context.Background()); err == nil {
		t.Fatal("vault restore accepted a different encryption key")
	}
}

func TestCryptoChannelEnablementDoesNotDependOnSweepReadiness(t *testing.T) {
	const depositMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const hotMnemonic = "legal winner thank year wave sausage worth useful legal winner thank yellow"
	key := []byte(strings.Repeat("k", payment.AES256KeySize))
	repo := &cryptoDepositSettingsRepoStub{}
	plain, err := json.Marshal(cryptoWalletVault{Version: 1, DepositMnemonic: depositMnemonic, HotMnemonic: hotMnemonic})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := payment.SealSecret(string(plain), key)
	if err != nil {
		t.Fatal(err)
	}
	repo.values = map[string]string{cryptoWalletVaultSettingKey: ciphertext}
	configService := NewCryptoDepositConfigService(repo, key)
	_, err = configService.Update(context.Background(), CryptoDepositAdminConfig{
		Enabled: true,
		Networks: []CryptoDepositAdminNetwork{{
			Chain: cryptoChainBSC, Enabled: true, RPCURL: "https://rpc.example", ChainID: 56, Confirmations: 3,
			Assets:     []CryptoDepositAdminAsset{{Symbol: "USDT", Contract: "0x55d398326f99059ff775485246999027b3197955", Decimals: 18, RateCNY: "7"}},
			RateSource: "test", RateUpdatedAt: time.Now().UTC().Format(time.RFC3339), RateMaxAgeSeconds: 3600,
			MaxHeadAgeSeconds: 180, CanonicalRecheckSeconds: 600,
		}},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	service := NewPaymentService(nil, nil, nil, nil, nil, nil, nil, nil, nil)
	service.SetCryptoDepositConfigService(configService)
	if !service.CryptoDepositEnabled(context.Background()) {
		t.Fatal("Kedaya-compatible channel should be enabled independently from sweep readiness")
	}
	status, err := configService.WalletStatus(context.Background())
	if err != nil || status.SweepReady {
		t.Fatalf("sweep readiness should remain separate and false: status=%+v error=%v", status, err)
	}
}
