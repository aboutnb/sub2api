package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/cryptowallet"
	"github.com/Wei-Shaw/sub2api/internal/payment"
)

const cryptoWalletVaultSettingKey = "crypto.signer.vault"

type CryptoWalletAdminStatus struct {
	sweepTargets       map[string]CryptoSweepAdminNetwork
	Configured         bool   `json:"configured"`
	DepositConfigured  bool   `json:"deposit_configured"`
	HotConfigured      bool   `json:"hot_configured"`
	HotEVMAddress      string `json:"hot_evm_address"`
	OperatorEVMAddress string `json:"operator_evm_address"`
	HotSolanaAddress   string `json:"hot_solana_address"`
	// GasConfigured is kept as a response alias for older admin clients.
	GasConfigured    bool                          `json:"gas_configured"`
	SweepReady       bool                          `json:"sweep_ready"`
	Derivation       string                        `json:"derivation"`
	EVMAddressPolicy *CryptoEVMAddressPolicyStatus `json:"evm_address_policy,omitempty"`
}

// CryptoEVMAddressPolicyStatus describes local settings for new EVM addresses,
// not the result of an on-chain verification or a user's current address.
type CryptoEVMAddressPolicyStatus struct {
	Mode               string `json:"mode"`
	HubVersion         int    `json:"hub_version,omitempty"`
	HubAddress         string `json:"hub_address,omitempty"`
	AutoRotate         bool   `json:"auto_rotate"`
	HistoricalHubCount int    `json:"historical_hub_count"`
}

func cryptoEVMAddressPolicyStatus() *CryptoEVMAddressPolicyStatus {
	policy, err := loadForwarderPolicy()
	if err != nil {
		return &CryptoEVMAddressPolicyStatus{Mode: "invalid"}
	}
	if len(policy.pins) == 0 {
		return &CryptoEVMAddressPolicyStatus{Mode: "hd"}
	}
	current := policy.pins[0]
	return &CryptoEVMAddressPolicyStatus{
		Mode:               "forwarder",
		HubVersion:         current.Version,
		HubAddress:         current.Hub.Hex(),
		AutoRotate:         policy.rotate,
		HistoricalHubCount: len(policy.pins) - 1,
	}
}

type cryptoWalletVault struct {
	Version         int    `json:"version"`
	DepositMnemonic string `json:"deposit_mnemonic"`
	HotMnemonic     string `json:"hot_mnemonic"`
	GasMnemonic     string `json:"gas_mnemonic,omitempty"`
}

func (s *CryptoDepositConfigService) WalletStatus(ctx context.Context) (*CryptoWalletAdminStatus, error) {
	status := &CryptoWalletAdminStatus{Derivation: "deposit: BIP39 EVM m/44'/60'/0'/0/index, Solana m/44'/501'/index'/0'; gas: index 0, EVM operator: independent"}
	if s == nil || s.repo == nil || len(s.key) != payment.AES256KeySize {
		return status, nil
	}
	vault, err := s.loadWalletVault(ctx)
	if errors.Is(err, ErrSettingNotFound) {
		return status, nil
	}
	if err != nil {
		return nil, err
	}
	status.DepositConfigured = true
	status.HotConfigured = true
	status.GasConfigured = true
	status.Configured = true
	deriver, err := cryptowallet.NewDeriver(vault.HotMnemonic)
	if err != nil {
		return nil, errors.New("invalid hot wallet in vault")
	}
	defer deriver.Close()
	evmAddress, err := deriver.EVMAddress(0)
	if err != nil {
		return nil, errors.New("derive hot EVM wallet address")
	}
	status.HotEVMAddress = strings.ToLower(evmAddress.Hex())
	if key, operator, e := forwarderOperatorKey(); e == nil {
		cryptowallet.ClearEVMKey(key)
		legacy, legacyErr := deriver.EVMAddress(1)
		if legacyErr == nil && operator != evmAddress && operator != legacy {
			status.OperatorEVMAddress = strings.ToLower(operator.Hex())
		}
	}
	solanaPrivateKey, solanaAddress, err := deriver.SolanaKey(0)
	clear(solanaPrivateKey)
	if err != nil {
		return nil, errors.New("derive hot Solana wallet address")
	}
	status.HotSolanaAddress = solanaAddress.String()
	sweepConfig, err := s.GetSweepAdminConfig(ctx)
	if err != nil {
		return nil, err
	}
	status.sweepTargets = make(map[string]CryptoSweepAdminNetwork)
	for _, network := range sweepConfig.Networks {
		if network.ApprovedTarget != "" {
			network.Enabled = network.Enabled && sweepConfig.Enabled
			status.sweepTargets[network.Chain] = network
		}
		if sweepConfig.Enabled && network.Enabled && status.approvesSweep(network) && validateCryptoSweepLimits(network) == nil {
			status.SweepReady = true
		}
	}
	return status, nil
}

// InitializeWallet stores two independent, validated BIP39 wallets once. The
// mnemonics are encrypted before persistence and are never returned by APIs.
func (s *CryptoDepositConfigService) InitializeWallet(ctx context.Context, depositMnemonic, hotMnemonic string) error {
	if s == nil || s.repo == nil || len(s.key) != payment.AES256KeySize {
		return errors.New("fixed TOTP_ENCRYPTION_KEY is required for the wallet vault")
	}
	depositMnemonic = normalizeMnemonic(depositMnemonic)
	hotMnemonic = normalizeMnemonic(hotMnemonic)
	depositDeriver, err := cryptowallet.NewDeriver(depositMnemonic)
	if err != nil {
		return fmt.Errorf("invalid deposit mnemonic: %w", err)
	}
	depositDeriver.Close()
	hotDeriver, err := cryptowallet.NewDeriver(hotMnemonic)
	if err != nil {
		return fmt.Errorf("invalid hot mnemonic: %w", err)
	}
	hotDeriver.Close()
	if depositMnemonic == hotMnemonic {
		return errors.New("deposit and hot wallets must use different mnemonics")
	}
	plain, err := json.Marshal(cryptoWalletVault{Version: 1, DepositMnemonic: depositMnemonic, HotMnemonic: hotMnemonic})
	if err != nil {
		return fmt.Errorf("encode wallet vault: %w", err)
	}
	ciphertext, err := payment.SealSecret(string(plain), s.key)
	clear(plain)
	if err != nil {
		return fmt.Errorf("encrypt wallet vault: %w", err)
	}
	if s.entClient == nil {
		return errors.New("atomic wallet initialization requires the database client")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at)
VALUES($1,$2,$3) ON CONFLICT (key) DO NOTHING`, cryptoWalletVaultSettingKey, ciphertext, time.Now().UTC())
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted != 1 {
		return errors.New("wallet vault is already initialized; replacement is disabled")
	}
	return tx.Commit()
}

func normalizeMnemonic(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func (s *CryptoDepositConfigService) loadWalletVault(ctx context.Context) (*cryptoWalletVault, error) {
	if s == nil || s.repo == nil {
		return nil, ErrSettingNotFound
	}
	ciphertext, err := s.repo.GetValue(ctx, cryptoWalletVaultSettingKey)
	if err != nil {
		return nil, err
	}
	if len(s.key) != payment.AES256KeySize {
		return nil, errors.New("crypto wallet vault cannot be decrypted without the configured TOTP_ENCRYPTION_KEY")
	}
	plain, err := payment.OpenSecret(ciphertext, s.key)
	if err != nil {
		return nil, fmt.Errorf("decrypt crypto wallet vault: %w", err)
	}
	var vault cryptoWalletVault
	if err := json.Unmarshal([]byte(plain), &vault); err != nil || vault.Version != 1 {
		return nil, errors.New("invalid crypto wallet vault")
	}
	if strings.TrimSpace(vault.HotMnemonic) == "" {
		vault.HotMnemonic = vault.GasMnemonic
	}
	depositDeriver, err := cryptowallet.NewDeriver(vault.DepositMnemonic)
	if err != nil {
		return nil, errors.New("invalid deposit wallet in vault")
	}
	depositDeriver.Close()
	hotDeriver, err := cryptowallet.NewDeriver(vault.HotMnemonic)
	if err != nil {
		return nil, errors.New("invalid hot wallet in vault")
	}
	hotDeriver.Close()
	return &vault, nil
}

func (s *CryptoDepositConfigService) deriveDepositAddress(ctx context.Context, chain string, index uint32) (string, error) {
	vault, err := s.loadWalletVault(ctx)
	if err != nil {
		return "", err
	}
	deriver, err := cryptowallet.NewDeriver(vault.DepositMnemonic)
	if err != nil {
		return "", err
	}
	defer deriver.Close()
	if chain == cryptoChainSolana {
		privateKey, address, deriveErr := deriver.SolanaKey(index)
		clear(privateKey)
		if deriveErr != nil {
			return "", deriveErr
		}
		return address.String(), nil
	}
	address, err := deriver.EVMAddress(index)
	if err != nil {
		return "", err
	}
	return strings.ToLower(address.Hex()), nil
}
