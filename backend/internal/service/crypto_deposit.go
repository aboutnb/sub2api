package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type CryptoDepositAssetInfo struct {
	Symbol   string `json:"symbol"`
	Contract string `json:"contract,omitempty"`
	Decimals int    `json:"decimals"`
	Native   bool   `json:"native"`
	RateCNY  string `json:"rate_cny"`
	Minimum  string `json:"minimum"`
	Maximum  string `json:"maximum,omitempty"`
}

type CryptoDepositNetworkInfo struct {
	SharedEnabled    bool                      `json:"shared_enabled,omitempty"`
	SharedHistory    bool                      `json:"shared_history,omitempty"`
	Chain            string                    `json:"chain"`
	ChainID          int64                     `json:"chain_id"`
	Address          string                    `json:"address,omitempty"`
	UpgradeAvailable bool                      `json:"upgrade_available,omitempty"`
	HasLegacyAddress bool                      `json:"has_legacy_address,omitempty"`
	ForwarderVersion int                       `json:"forwarder_version,omitempty"`
	Confirmations    uint64                    `json:"confirmations"`
	Rate             string                    `json:"rate"`
	Available        bool                      `json:"available"`
	RateSource       string                    `json:"rate_source,omitempty"`
	RateUpdatedAt    string                    `json:"rate_updated_at,omitempty"`
	Assets           []CryptoDepositAssetInfo  `json:"assets"`
	History          []CryptoDepositHistoryRow `json:"history"`
}

type CryptoDepositHistoryRow struct {
	Chain         string    `json:"chain"`
	TxHash        string    `json:"tx_hash"`
	LogIndex      int64     `json:"log_index"`
	Asset         string    `json:"asset"`
	Amount        string    `json:"amount"`
	Status        string    `json:"status"`
	Provisional   bool      `json:"provisional,omitempty"`
	Confirmations int64     `json:"confirmations"`
	CreatedAt     time.Time `json:"created_at"`
}

type CryptoDepositInfo struct {
	Enabled  bool                       `json:"enabled"`
	Networks []CryptoDepositNetworkInfo `json:"networks"`
}

type CryptoDepositVerifyRequest struct {
	Chain  string `json:"chain"`
	TxHash string `json:"tx_hash"`
}
type CryptoDepositVerifyResult struct {
	Status                string `json:"status"`
	Chain                 string `json:"chain"`
	TxHash                string `json:"tx_hash"`
	Asset                 string `json:"asset,omitempty"`
	Amount                string `json:"amount,omitempty"`
	Provisional           bool   `json:"provisional,omitempty"`
	Confirmations         uint64 `json:"confirmations,omitempty"`
	RequiredConfirmations uint64 `json:"required_confirmations,omitempty"`
}

func CryptoDepositEnabled() bool {
	chains, err := loadCryptoChains()
	return err == nil && len(chains) > 0
}

// CryptoDeposit only rotates a verified address on an explicit network claim.
// Read-only requests preserve history but hide superseded addresses.
func (s *PaymentService) CryptoDeposit(ctx context.Context, userID int64, claim bool, selected ...string) (*CryptoDepositInfo, error) {
	chains, err := s.loadCryptoChains(ctx)
	if err != nil {
		return nil, err
	}
	if len(chains) == 0 || s.cryptoConfigService == nil {
		return nil, errors.New("crypto deposits disabled")
	}
	walletStatus, err := s.cryptoConfigService.WalletStatus(ctx)
	if err != nil {
		return nil, err
	}
	if walletStatus == nil || !walletStatus.Configured {
		return nil, errors.New("crypto HD wallet is not initialized")
	}
	requested := ""
	if len(selected) > 0 {
		requested = strings.ToLower(strings.TrimSpace(selected[0]))
	}
	if claim && requested == "" {
		return nil, errors.New("claim requires an explicit network")
	}
	if requested != "" {
		found := false
		for _, chain := range chains {
			if chain.Chain == requested {
				found = true
				break
			}
		}
		if !found {
			return nil, errors.New("network is not enabled")
		}
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Status != "active" {
		return nil, errors.New("user account is disabled")
	}
	paymentCfg, err := s.configService.GetPaymentConfig(ctx)
	if err != nil {
		return nil, err
	}
	if paymentCfg == nil || !paymentCfg.Enabled || paymentCfg.BalanceDisabled {
		return nil, errors.New("balance deposits disabled")
	}
	out := &CryptoDepositInfo{Enabled: true, Networks: make([]CryptoDepositNetworkInfo, 0, len(chains))}
	for _, chain := range chains {
		if requested != "" && chain.Chain != requested {
			continue
		}
		item := CryptoDepositNetworkInfo{Chain: chain.Chain, ChainID: chain.ChainID, Confirmations: chain.Confirmations, Rate: chain.RateCNY.String(), RateSource: chain.RateSource, RateUpdatedAt: chain.RateUpdatedAt, History: []CryptoDepositHistoryRow{}}
		item.Available = cryptoChainHealthy(ctx, chain)
		item.Assets = make([]CryptoDepositAssetInfo, 0, len(chain.Assets))
		if chain.RateMode == "c2c" && !cryptoRateFresh(chain) {
			item.Rate = ""
			chain.Assets = nil
		}
		for _, asset := range chain.Assets {
			rate := chain.RatesCNY[asset.Symbol]
			minimum, maximum := cryptoDepositBounds(paymentCfg, rate, asset.Decimals)
			if !asset.Native && chain.CreditMax.IsPositive() {
				lo := decimal.Max(decimal.RequireFromString(minimum), chain.CreditMin)
				hi := chain.CreditMax
				if maximum != "" {
					hi = decimal.Min(hi, decimal.RequireFromString(maximum))
				}
				if hi.LessThan(lo) {
					continue
				}
				minimum, maximum = lo.String(), hi.String()
			}
			item.Assets = append(item.Assets, CryptoDepositAssetInfo{Symbol: asset.Symbol, Contract: asset.Contract, Decimals: asset.Decimals, Native: asset.Native, RateCNY: rate.String(), Minimum: minimum, Maximum: maximum})
			// Shared orders need a usable stablecoin, not a working dedicated Hub.
			if item.Available && chain.SharedAddress != "" && !asset.Native && (asset.Symbol == "USDT" || asset.Symbol == "USDC") && rate.IsPositive() {
				item.SharedEnabled = true
			}
		}
		if len(item.Assets) == 0 {
			item.Available = false
		}
		var found bool
		var hub, initHash string
		var index sql.NullInt64
		// A shared-order customer may never have claimed a dedicated address.
		rows, queryErr := s.entClient.QueryContext(ctx, `SELECT a.address IS NOT NULL, COALESCE(a.address,''),
 COALESCE(a.forwarder_hub,''), COALESCE(a.forwarder_init_hash,''), a.derivation_index,
 EXISTS (SELECT 1 FROM crypto_deposit_addresses WHERE user_id=$1 AND chain=$2 AND retired_at IS NOT NULL),
 EXISTS (SELECT 1 FROM crypto_shared_orders WHERE user_id=$1 AND chain=$2)
 FROM (SELECT 1) seed LEFT JOIN crypto_deposit_addresses a ON a.user_id=$1 AND a.chain=$2 AND a.retired_at IS NULL`, userID, chain.Chain)
		if queryErr != nil {
			return nil, queryErr
		}
		if rows.Next() {
			if err := rows.Scan(&found, &item.Address, &hub, &initHash, &index, &item.HasLegacyAddress, &item.SharedHistory); err != nil {
				_ = rows.Close()
				return nil, err
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
		var pin *forwarderPin
		if !item.Available {
			item.Address = ""
		} else if chain.Chain != cryptoChainSolana {
			policy, pinErr := loadForwarderPolicy()
			if pinErr != nil {
				// Shared address conflict checks also require readable Hub pins.
				item.SharedEnabled = false
			}
			if pinErr == nil {
				pin, pinErr = policy.target(found, hub, initHash)
				if previous := policy.lookup(hub, initHash); previous != nil && (!index.Valid || !strings.EqualFold(item.Address, previous.address(uint32(index.Int64)).Hex())) {
					pinErr = errors.New("stored forwarder address mismatch")
				}
			}
			if pinErr == nil && pin != nil {
				pinErr = pin.verify(ctx, newCryptoRPCClient(chain), walletStatus, chain.Assets)
			}
			if pinErr != nil {
				item.Available = false
				item.Address = ""
			} else if pin != nil {
				item.ForwarderVersion = pin.Version
				item.UpgradeAvailable = found && pin != policy.lookup(hub, initHash)
				if item.UpgradeAvailable {
					item.Address = ""
				}
			}
		}
		if claim && item.Available && (!found || item.UpgradeAvailable) {
			var next int64
			if chain.Chain == cryptoChainSolana {
				slot, headErr := solanaCryptoChain(chain).finalizedSlotFresh(ctx, chain.MaxHeadAge)
				if headErr != nil {
					return nil, headErr
				}
				next = int64(slot) + 1
			} else {
				head, headErr := newCryptoRPCClient(chain).chainHead(ctx, "latest")
				if headErr != nil {
					return nil, headErr
				}
				next = head + 1
			}
			item.Address, err = s.assignCryptoAddress(ctx, userID, chain, next, pin)
			if err != nil {
				return nil, err
			}
			item.HasLegacyAddress = item.HasLegacyAddress || item.UpgradeAvailable
			item.UpgradeAvailable = false
			found = item.Address != ""
		}
		if found || item.SharedHistory {
			rows, queryErr := s.entClient.QueryContext(ctx, cryptoDepositReadSQL+" ORDER BY d.created_at DESC,d.log_index LIMIT 50", userID, chain.Chain)
			if queryErr != nil {
				return nil, queryErr
			}
			for rows.Next() {
				var history CryptoDepositHistoryRow
				if scanErr := rows.Scan(&history.Chain, &history.TxHash, &history.LogIndex, &history.Asset, &history.Amount, &history.Status, &history.Provisional, &history.Confirmations, &history.CreatedAt); scanErr != nil {
					_ = rows.Close()
					return nil, scanErr
				}
				item.History = append(item.History, history)
			}
			if rowsErr := rows.Err(); rowsErr != nil {
				_ = rows.Close()
				return nil, rowsErr
			}
			_ = rows.Close()
		}
		out.Networks = append(out.Networks, item)
	}
	return out, nil
}

func cryptoRateFresh(chain cryptoChainConfig) bool {
	updatedAt, err := time.Parse(time.RFC3339, chain.RateUpdatedAt)
	return err == nil && chain.RateMaxAge > 0 && time.Since(updatedAt) <= chain.RateMaxAge
}

func cryptoChainHealthy(ctx context.Context, chain cryptoChainConfig) bool {
	if !cryptoRateFresh(chain) {
		return false
	}
	if chain.Chain == cryptoChainSolana {
		_, err := solanaCryptoChain(chain).finalizedSlotFresh(ctx, chain.MaxHeadAge)
		return err == nil
	}
	rpc := newCryptoRPCClient(chain)
	_, _, err := rpc.depositHeads(ctx)
	return err == nil
}

// VerifyCryptoDeposit checks the caller's configured address against actual
// receipt/transaction data. A hash alone never creates a ledger record.
func (s *PaymentService) VerifyCryptoDeposit(ctx context.Context, userID int64, req CryptoDepositVerifyRequest) (*CryptoDepositVerifyResult, error) {
	chainName := strings.ToLower(strings.TrimSpace(req.Chain))
	var chain cryptoChainConfig
	chains, err := s.loadCryptoChains(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, candidate := range chains {
		if candidate.Chain == chainName {
			chain = candidate
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("network is not enabled")
	}
	rows, err := s.entClient.QueryContext(ctx, "SELECT address,COALESCE(first_block,1) FROM crypto_deposit_addresses WHERE user_id=$1 AND chain=$2", userID, chainName)
	if err != nil {
		return nil, err
	}
	var owners []string
	starts := make(map[string]int64)
	owned := make(map[string]struct{})
	for rows.Next() {
		var address string
		var start int64
		if err = rows.Scan(&address, &start); err != nil {
			_ = rows.Close()
			return nil, err
		}
		owners = append(owners, address)
		starts[cryptoOwnerKey(chainName, address)] = start
		owned[strings.ToLower(address)] = struct{}{}
	}
	if err = rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	if len(owners) == 0 {
		return nil, fmt.Errorf("deposit address has not been claimed")
	}
	result := &CryptoDepositVerifyResult{Chain: chainName, TxHash: strings.TrimSpace(req.TxHash), Status: "not_found", RequiredConfirmations: chain.Confirmations}
	if chainName == cryptoChainSolana {
		owner := owners[0]
		if !validBase58Signature(result.TxHash) {
			return nil, errors.New("invalid Solana signature")
		}
		client := solanaCryptoChain(chain)
		slot, headErr := client.finalizedSlotFresh(ctx, chain.MaxHeadAge)
		if headErr != nil {
			return nil, headErr
		}
		atas, ataErr := client.watchedATAs(ctx, owner, chain.Assets)
		if ataErr != nil {
			return nil, ataErr
		}
		var tx struct {
			Slot        uint64
			Meta        *struct{ Err json.RawMessage }
			Transaction struct{ Signatures []string }
		}
		found, e := client.pool.call(ctx, "getTransaction", []any{result.TxHash, map[string]any{"commitment": "finalized", "encoding": "jsonParsed", "maxSupportedTransactionVersion": 1}}, &tx, true)
		if e != nil {
			return nil, e
		}
		if !found || tx.Meta == nil || tx.Slot == 0 || tx.Slot > slot || len(tx.Transaction.Signatures) == 0 || tx.Transaction.Signatures[0] != result.TxHash {
			if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
				return result, nil
			}
			return result, nil
		}
		target := cryptoSolanaSignature{Slot: tx.Slot, Signature: result.TxHash, Err: tx.Meta.Err}
		if string(target.Err) != "null" {
			return result, nil
		}
		var block struct {
			Blockhash string `json:"blockhash"`
		}
		if err = client.call(ctx, "getBlock", []any{target.Slot, map[string]any{"commitment": "finalized", "transactionDetails": "none", "rewards": false, "maxSupportedTransactionVersion": 1}}, &block); err != nil {
			return nil, err
		}
		if !validBase58PublicKey(block.Blockhash) {
			return nil, errors.New("invalid Solana finalized blockhash")
		}
		var verified []cryptoTransfer
		for ata, asset := range atas {
			transfer, verifyErr := client.transactionDeposit(ctx, target.Signature, target.Slot, owner, ata, asset, block.Blockhash)
			if verifyErr != nil {
				return nil, verifyErr
			}
			if transfer != nil {
				verified = append(verified, *transfer)
			}
		}
		for _, asset := range chain.Assets {
			if asset.Native {
				transfer, verifyErr := client.nativeTransactionDeposit(ctx, target.Signature, target.Slot, owner, block.Blockhash, asset)
				if verifyErr != nil {
					return nil, verifyErr
				}
				if transfer != nil {
					verified = append(verified, *transfer)
				}
			}
		}
		if len(verified) == 0 {
			if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
				return result, nil
			}
			return result, nil
		}
		return s.settleCryptoMatches(ctx, userID, chain, result, verified, int64(slot), starts)
	}
	result.TxHash = strings.ToLower(result.TxHash)
	if !cryptoHex(result.TxHash, 32) {
		return nil, errors.New("invalid EVM transaction hash")
	}
	rpc := newCryptoRPCClient(chain)
	var receipt struct {
		Status          string      `json:"status"`
		TransactionHash string      `json:"transactionHash"`
		BlockNumber     string      `json:"blockNumber"`
		Logs            []cryptoLog `json:"logs"`
	}
	if err = rpc.call(ctx, "eth_getTransactionReceipt", []any{result.TxHash}, &receipt); err != nil {
		if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
			return result, nil
		}
		return nil, err
	}
	block, err := cryptoQuantity(receipt.BlockNumber)
	if err != nil || receipt.Status != "0x1" || !strings.EqualFold(receipt.TransactionHash, result.TxHash) {
		if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
			return result, nil
		}
		return result, nil
	}
	head, safe, err := rpc.depositHeads(ctx)
	if err != nil {
		return nil, err
	}
	var matches []cryptoTransfer
	for _, log := range receipt.Logs {
		if zeroCryptoTransfer(log) || len(log.Topics) != 3 || !strings.EqualFold(log.TransactionHash, result.TxHash) {
			continue
		}
		if !strings.EqualFold(log.Topics[0], cryptoTransferTopic) {
			continue
		}
		if _, ok := cryptoAssetByContract(chain, log.Address); !ok {
			continue
		}
		to, topicErr := cryptoTopicAddress(log.Topics[2])
		if _, ok := owned[to]; !ok || topicErr != nil {
			continue
		}
		transfer, verifyErr := rpc.verifyTransfer(ctx, log, owned)
		if verifyErr != nil {
			if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
				return result, nil
			}
			return nil, verifyErr
		}
		if transfer.BlockNumber == block {
			matches = append(matches, transfer)
		}
	}
	nativeTransfers, nativeErr := rpc.scanNative(ctx, block, block, owners)
	if nativeErr != nil {
		return nil, nativeErr
	}
	for _, transfer := range nativeTransfers {
		if strings.EqualFold(transfer.TxHash, result.TxHash) {
			matches = append(matches, transfer)
		}
	}
	if len(matches) == 0 {
		if s.applyStoredCryptoDepositStatus(ctx, userID, chainName, result.TxHash, result) {
			return result, nil
		}
		return result, nil
	}
	if block > 0 && head > block {
		result.Confirmations = min(uint64(head-block), chain.Confirmations)
	}
	return s.settleCryptoMatches(ctx, userID, chain, result, matches, safe, starts)
}

// A deposit row is reserved before fulfillment, so its status alone does not
// prove that the user balance changed. Keep all user-facing reads consistent.
const cryptoDepositReadSQL = `SELECT d.chain,d.tx_hash,d.log_index,d.asset_symbol,d.token_amount::text,
 CASE WHEN d.status <> 'credited' THEN d.status
      WHEN o.status='COMPLETED' THEN 'credited'
      WHEN o.status IN ('PAID','RECHARGING') THEN 'pending'
      ELSE 'review' END AS display_status,
 (d.provisional AND d.status='credited' AND COALESCE(o.status='COMPLETED',FALSE)),
 d.confirmations,d.created_at
 FROM crypto_deposits d LEFT JOIN payment_orders o ON o.id=d.order_id AND o.user_id=d.user_id AND o.provider_key='crypto_chain_deposit'
 WHERE d.user_id=$1 AND d.chain=$2`

func (s *PaymentService) readCryptoDeposit(ctx context.Context, userID int64, chain, hash string, event *cryptoTransfer) (*CryptoDepositHistoryRow, error) {
	query := cryptoDepositReadSQL + " AND d.tx_hash=$3"
	args := []any{userID, chain, hash}
	if event != nil {
		query += " AND d.log_index=$4 AND ((d.chain='solana' AND d.to_address=$5) OR (d.chain<>'solana' AND lower(d.to_address)=lower($5))) AND d.asset_symbol=$6 AND d.raw_amount=$7"
		args = append(args, event.LogIndex, event.To, event.Asset.Symbol, event.RawAmount.String())
	}
	rows, err := s.entClient.QueryContext(ctx, query+" ORDER BY d.created_at DESC,d.log_index LIMIT 1", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, rows.Err()
	}
	var row CryptoDepositHistoryRow
	if err := rows.Scan(&row.Chain, &row.TxHash, &row.LogIndex, &row.Asset, &row.Amount, &row.Status, &row.Provisional, &row.Confirmations, &row.CreatedAt); err != nil {
		return nil, err
	}
	return &row, nil
}

// Check every owned event, including later logs of a partially credited batch.
// Never report a successful credit merely because the insert returned nil.
func (s *PaymentService) settleCryptoMatches(ctx context.Context, userID int64, chain cryptoChainConfig, result *CryptoDepositVerifyResult, matches []cryptoTransfer, safe int64, starts map[string]int64) (*CryptoDepositVerifyResult, error) {
	priority := map[string]int{"not_found": 0, "already_credited": 1, "credited": 2, "provisional": 3, "ignored": 4, "pending": 5, "reverted": 6, "review": 7}
	for _, m := range matches {
		row, err := s.readCryptoDeposit(ctx, userID, chain.Chain, m.TxHash, &m)
		if err != nil {
			return nil, err
		}
		existing := row != nil
		if !existing {
			start, owned := starts[cryptoOwnerKey(chain.Chain, m.To)]
			if !owned || m.BlockNumber < start {
				continue
			}
			if chain.Chain != cryptoChainSolana && m.BlockNumber > safe {
				internal, checkErr := s.cryptoInternalTransfer(ctx, m)
				if checkErr != nil {
					return nil, checkErr
				}
				if internal {
					continue
				}
			}
			if m.BlockNumber > safe {
				row = &CryptoDepositHistoryRow{Status: "pending"}
			} else {
				if !cryptoRateFresh(chain) {
					return nil, errCryptoPrice
				}
				if err = s.recordCryptoDeposit(ctx, userID, chain, m); err != nil {
					return nil, err
				}
				row, err = s.readCryptoDeposit(ctx, userID, chain.Chain, m.TxHash, &m)
				if err != nil {
					return nil, err
				}
				if row == nil {
					continue
				}
			}
		}
		status := row.Status
		if status == "credited" {
			if row.Provisional {
				status = "provisional"
			} else if existing {
				status = "already_credited"
			}
		}
		if priority[status] > priority[result.Status] {
			result.Status, result.Provisional = status, row.Provisional
			result.Asset, result.Amount = m.Asset.Symbol, m.TokenAmount
		}
	}
	if result.Status == "not_found" {
		result.Confirmations = 0
	}
	return result, nil
}

func cryptoOwnerKey(chain, address string) string {
	if chain == cryptoChainSolana {
		return address
	}
	return strings.ToLower(address)
}

func (s *PaymentService) applyStoredCryptoDepositStatus(ctx context.Context, userID int64, chain, txHash string, result *CryptoDepositVerifyResult) bool {
	row, err := s.readCryptoDeposit(ctx, userID, chain, txHash, nil)
	if err != nil || row == nil {
		return false
	}
	result.Status, result.Asset, result.Amount, result.Provisional = row.Status, row.Asset, row.Amount, row.Provisional
	if row.Status == "credited" {
		result.Status = "already_credited"
		if row.Provisional {
			result.Status = "provisional"
		}
	}
	return true
}

func validBase58Signature(value string) bool {
	if len(value) < 64 || len(value) > 90 {
		return false
	}
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, r := range value {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}

func (s *PaymentService) assignCryptoAddress(ctx context.Context, userID int64, chain cryptoChainConfig, next int64, pin *forwarderPin) (string, error) {
	if s.cryptoConfigService == nil {
		return "", errors.New("crypto HD wallet is unavailable")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	lockFamily := "evm"
	if chain.Chain == cryptoChainSolana {
		lockFamily = cryptoChainSolana
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('crypto-address:' || $1,0))", lockFamily); err != nil {
		return "", err
	}
	var address string
	var derivationIndex sql.NullInt64
	var hub, initHash string
	rows, err := tx.QueryContext(ctx, "SELECT address,derivation_index,forwarder_hub,forwarder_init_hash FROM crypto_deposit_addresses WHERE user_id=$1 AND chain=$2 AND retired_at IS NULL FOR UPDATE", userID, chain.Chain)
	if err != nil {
		return "", err
	}
	if rows.Next() {
		if err = rows.Scan(&address, &derivationIndex, &hub, &initHash); err != nil {
			_ = rows.Close()
			return "", err
		}
	}
	if err = rows.Err(); err != nil {
		_ = rows.Close()
		return "", err
	}
	_ = rows.Close()
	if pin != nil {
		if !isCryptoEVMSweepChain(chain.Chain) {
			return "", errors.New("unsupported forwarder chain")
		}
		policy, policyErr := loadForwarderPolicy()
		target, targetErr := policy.target(address != "", hub, initHash)
		if policyErr != nil || targetErr != nil || target == nil || !target.samePin(*pin) {
			return "", errors.New("EVM generation changed during claim")
		}
		if policy.lookup(hub, initHash) != target {
			address, err = assignForwarderAddress(ctx, tx, userID, chain.Chain, next, *pin)
			if err != nil {
				return "", err
			}
		} else if !derivationIndex.Valid || !strings.EqualFold(address, pin.address(uint32(derivationIndex.Int64)).Hex()) {
			return "", errors.New("EVM forwarder address mismatch")
		}
	} else if hub != "" {
		return "", errors.New("refusing to downgrade EVM address")
	}
	if address != "" {
		if err = tx.Commit(); err != nil {
			return "", err
		}
		return address, nil
	}

	if chain.Chain != cryptoChainSolana {
		rows, err = tx.QueryContext(ctx, `SELECT address,derivation_index,forwarder_hub FROM crypto_deposit_addresses
WHERE user_id=$1 AND chain<>'solana' AND retired_at IS NULL ORDER BY (forwarder_hub<>'') DESC,assigned_at LIMIT 1`, userID)
		if err != nil {
			return "", err
		}
		var familyAddress string
		var familyIndex sql.NullInt64
		if rows.Next() {
			err = rows.Scan(&familyAddress, &familyIndex, &hub)
		}
		if rowsErr := rows.Err(); rowsErr != nil && err == nil {
			err = rowsErr
		}
		_ = rows.Close()
		if err != nil {
			return "", err
		}
		if familyAddress != "" {
			if hub != "" {
				return "", errors.New("EVM family already uses a forwarder")
			}
			if familyIndex.Valid {
				if familyIndex.Int64 < 0 || familyIndex.Int64 >= 1<<31 {
					return "", errors.New("existing EVM HD derivation index is invalid")
				}
				derived, deriveErr := s.cryptoConfigService.deriveDepositAddress(ctx, chain.Chain, uint32(familyIndex.Int64))
				if deriveErr != nil || !strings.EqualFold(derived, familyAddress) {
					return "", errors.New("existing EVM HD address does not match the active wallet vault")
				}
			}
			rows, err = tx.QueryContext(ctx, `INSERT INTO crypto_deposit_addresses(user_id,chain,address,next_block,derivation_index)
VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING address`, userID, chain.Chain, strings.ToLower(familyAddress), next, nullableInt64(familyIndex))
			if err != nil {
				return "", err
			}
			if rows.Next() {
				err = rows.Scan(&address)
			}
			if rowsErr := rows.Err(); rowsErr != nil && err == nil {
				err = rowsErr
			}
			_ = rows.Close()
			if err != nil {
				return "", err
			}
			if address == "" {
				return "", errors.New("could not bind existing EVM family address")
			}
			if err = tx.Commit(); err != nil {
				return "", err
			}
			return address, nil
		}
	}

	var nextIndex int64
	var indexRows *sql.Rows
	if chain.Chain == cryptoChainSolana {
		indexRows, err = tx.QueryContext(ctx, "SELECT COALESCE(MAX(derivation_index),-1)+1 FROM crypto_deposit_addresses WHERE chain=$1", chain.Chain)
	} else {
		indexRows, err = tx.QueryContext(ctx, `SELECT COALESCE(MAX(derivation_index),-1)+1 FROM crypto_deposit_addresses
WHERE chain IN ('bsc','ethereum','polygon','plasma')`)
	}
	if err != nil {
		return "", err
	}
	if !indexRows.Next() {
		_ = indexRows.Close()
		return "", indexRows.Err()
	}
	if err = indexRows.Scan(&nextIndex); err != nil {
		_ = indexRows.Close()
		return "", err
	}
	if err = indexRows.Err(); err != nil {
		_ = indexRows.Close()
		return "", err
	}
	_ = indexRows.Close()
	for attempts := 0; attempts < 10000; attempts++ {
		if nextIndex < 0 || nextIndex >= 1<<31 {
			return "", errors.New("crypto HD derivation index exhausted")
		}
		candidate, deriveErr := s.cryptoConfigService.deriveDepositAddress(ctx, chain.Chain, uint32(nextIndex))
		if deriveErr != nil {
			return "", deriveErr
		}
		rows, err = tx.QueryContext(ctx, `INSERT INTO crypto_deposit_addresses(user_id,chain,address,next_block,derivation_index)
SELECT $1,$2,$3,$4,$5 WHERE NOT EXISTS(
 SELECT 1 FROM bsc_usdt_addresses WHERE lower(address)=lower($3)
) AND NOT EXISTS(
 SELECT 1 FROM crypto_deposit_addresses a
 WHERE lower(a.address)=lower($3) AND a.user_id<>$1
 AND (($2='solana' AND a.chain='solana') OR ($2<>'solana' AND a.chain IN ('bsc','ethereum','polygon','plasma')))
) ON CONFLICT DO NOTHING RETURNING address`, userID, chain.Chain, candidate, next, nextIndex)
		if err != nil {
			return "", err
		}
		if rows.Next() {
			err = rows.Scan(&address)
		}
		if rowsErr := rows.Err(); rowsErr != nil && err == nil {
			err = rowsErr
		}
		_ = rows.Close()
		if err != nil {
			return "", err
		}
		if address != "" {
			if err = tx.Commit(); err != nil {
				return "", err
			}
			return address, nil
		}
		nextIndex++
	}
	return "", errors.New("could not allocate a unique HD deposit address")
}

func nullableInt64(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

// Invert the same cent-flooring and fee deduction used by cryptoQuote.
// For the upper bound, the first rejected cent is exclusive.
func cryptoDepositBounds(cfg *PaymentConfig, rate decimal.Decimal, decimals int) (string, string) {
	if !rate.IsPositive() {
		return "0", ""
	}
	cent := decimal.New(1, -2)
	factor := cryptoFeeFactor(cfg)
	minimum := decimal.Max(cent, decimal.NewFromFloat(cfg.MinAmount), decimal.NewFromFloat(cfg.USDTMinAmount)).RoundCeil(2).Mul(factor).RoundCeil(2)
	lower := minimum.DivRound(rate, 32).RoundCeil(int32(decimals))
	if cfg.MaxAmount <= 0 {
		return lower.String(), ""
	}
	exclusive := decimal.NewFromFloat(cfg.MaxAmount).RoundFloor(2).Add(cent).Mul(factor).RoundCeil(2)
	upper := exclusive.DivRound(rate, 32).RoundCeil(int32(decimals)).Sub(decimal.New(1, -int32(decimals)))
	return lower.String(), upper.String()
}
