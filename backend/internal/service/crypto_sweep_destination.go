package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/ethereum/go-ethereum/common"
	solanago "github.com/gagliardetto/solana-go"
)

// Legacy policies pinned the signer itself. Only an existing approval (or a
// pre-policy recovery) can use that fallback; never infer an external target.
func (w *CryptoWalletAdminStatus) sweepDestination(chain string) string {
	if n := w.sweepTargets[chain]; n.ApprovedTarget != "" {
		return n.ApprovedTarget
	}
	if chain == cryptoChainSolana {
		return w.HotSolanaAddress
	}
	return w.HotEVMAddress
}

func normalizeSweepDestination(chain, raw string, wallet *CryptoWalletAdminStatus) (string, error) {
	target := strings.TrimSpace(raw)
	if chain == cryptoChainSolana {
		if !validBase58PublicKey(target) {
			return "", errors.New("invalid Solana wallet owner address")
		}
		key, err := solanago.PublicKeyFromBase58(target)
		if err != nil || key.IsZero() || key == solanago.TokenProgramID || key == solanago.SPLAssociatedTokenAccountProgramID || !key.IsOnCurve() || key.String() != target {
			return "", errors.New("expected a Solana wallet owner address, not a token account or program")
		}
	} else {
		if !isCryptoEVMSweepChain(chain) || !cryptoHex(target, 20) || common.HexToAddress(target) == (common.Address{}) {
			return "", errors.New("expected a nonzero 0x wallet address")
		}
		hex := target[2:]
		if hex != strings.ToLower(hex) && hex != strings.ToUpper(hex) && hex != common.HexToAddress(target).Hex()[2:] {
			return "", errors.New("invalid EVM address checksum")
		}
		target = strings.ToLower(target)
		if strings.EqualFold(target, wallet.OperatorEVMAddress) || target == "0x000000000000000000000000000000000000dead" {
			return "", errors.New("invalid treasury address")
		}
	}
	for _, asset := range cryptoDefaultAssets(chain) {
		if !asset.Native && cryptoSweepAddressEqual(chain, target, asset.Contract) {
			return "", errors.New("a token contract or mint cannot receive sweeps")
		}
	}
	return target, nil
}

func (w *CryptoWalletAdminStatus) approvesSweep(n CryptoSweepAdminNetwork) bool {
	if w == nil || !w.Configured || !n.Enabled {
		return false
	}
	saved, ok := w.sweepTargets[n.Chain]
	if !ok || !saved.Enabled || !saved.ApprovedAt.Equal(n.ApprovedAt) ||
		!cryptoSweepAddressEqual(n.Chain, saved.ApprovedTarget, n.ApprovedTarget) {
		return false
	}
	_, err := normalizeSweepDestination(n.Chain, n.ApprovedTarget, w)
	return err == nil
}

// Use the same lock as signing and receipt recovery. Destination changes
// never rewrite a queued job or redirect an already signed transaction.
func lockSweepSetting(ctx context.Context, tx *dbent.Tx, name string) error {
	rows, err := tx.QueryContext(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended($1,0))", "aivoza.crypto_sweep."+name)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var locked bool
	if !rows.Next() || rows.Scan(&locked) != nil || !locked {
		return errors.New("sweep worker busy; retry after the current operation")
	}
	return rows.Err()
}

func checkSweepDestinationChange(ctx context.Context, tx *dbent.Tx, chain, target string) error {
	if isCryptoEVMSweepChain(chain) {
		policy, err := loadForwarderPolicy()
		if err != nil {
			return err
		}
		for _, pin := range policy.pins {
			if common.HexToAddress(target) == pin.Hub {
				return fmt.Errorf("%s: destination cannot be a forwarder hub", chain)
			}
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM crypto_deposit_addresses WHERE
 CASE WHEN $1='solana' THEN chain='solana' AND address=$2
 ELSE chain<>'solana' AND (lower(address)=$2 OR lower(forwarder_hub)=$2) END
 ),EXISTS(SELECT 1 FROM crypto_sweep_jobs WHERE chain=$1 AND
 (status IN ('queued','gas_pending','sweep_pending') OR
 (status='review' AND (gas_tx_hash<>'' OR sweep_tx_hash<>''))))`, chain, target)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var owned, pending bool
	if !rows.Next() {
		return errors.New("cannot check sweep destination")
	}
	if err = rows.Scan(&owned, &pending); err != nil {
		return err
	}
	if owned {
		return fmt.Errorf("%s: destination cannot be a deposit address or forwarder", chain)
	}
	if pending {
		return fmt.Errorf("%s: resolve outstanding sweeps before changing destination", chain)
	}
	return rows.Err()
}
