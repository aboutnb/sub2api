package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type SharedCryptoOrder struct {
	ID        int64     `json:"id"`
	Chain     string    `json:"chain"`
	Address   string    `json:"address"`
	Asset     string    `json:"asset"`
	Amount    string    `json:"amount"`
	Rate      string    `json:"rate"`
	ExpiresAt time.Time `json:"expires_at"`
	Status    string    `json:"status"`
}

func (c *CryptoDepositConfigService) validateSharedAddress(ctx context.Context, chain, raw string) (string, error) {
	if !isCryptoEVMSweepChain(chain) || c.entClient == nil {
		return "", errors.New("shared orders require an EVM network and database")
	}
	wallet, err := c.WalletStatus(ctx)
	if err != nil || wallet == nil || !wallet.Configured {
		return "", errors.New("shared wallet verification unavailable")
	}
	target, err := normalizeSweepDestination(chain, raw, wallet)
	if err != nil || strings.EqualFold(target, wallet.HotEVMAddress) || strings.EqualFold(target, wallet.sweepDestination(chain)) {
		return "", errors.New("shared address conflicts with wallet")
	}
	pins, err := loadForwarderPolicy()
	if err != nil {
		return "", err
	}
	for _, pin := range pins.pins {
		if strings.EqualFold(pin.Hub.Hex(), target) || strings.EqualFold(pin.Treasuries[chain].Hex(), target) {
			return "", errors.New("shared address conflicts with hub")
		}
	}
	rows, err := c.entClient.QueryContext(ctx, `SELECT 1 FROM crypto_deposit_addresses WHERE chain<>'solana' AND lower(address)=$1 LIMIT 1`, target)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		return "", errors.New("cannot share dedicated addresses")
	}
	return target, rows.Err()
}

func (s *PaymentService) CreateSharedOrder(ctx context.Context, uid int64, network, symbol, input string) (*SharedCryptoOrder, error) {
	if uid <= 0 || len(input) > 12 || strings.Trim(input, "0123456789.") != "" || (symbol != "USDT" && symbol != "USDC") {
		return nil, errors.New("invalid order")
	}
	base, err := decimal.NewFromString(input)
	if err != nil || base.Exponent() < -2 || base.LessThan(decimal.NewFromInt(10)) || base.GreaterThan(decimal.NewFromInt(5000)) {
		return nil, errors.New("invalid amount")
	}
	chains, err := s.loadCryptoChains(ctx)
	if err != nil {
		return nil, err
	}
	var chain cryptoChainConfig
	for _, v := range chains {
		if v.Chain == network {
			chain = v
			break
		}
	}
	if chain.SharedAddress == "" || !cryptoRateFresh(chain) {
		return nil, errors.New("shared deposits unavailable")
	}
	target, err := s.cryptoConfigService.validateSharedAddress(ctx, network, chain.SharedAddress)
	if err != nil {
		return nil, err
	}
	var token cryptoAsset
	for _, v := range chain.Assets {
		if v.Symbol == symbol && !v.Native {
			token = v
		}
	}
	rate := chain.RatesCNY[symbol]
	if token.Decimals < 2 || token.Contract == "" || !rate.IsPositive() {
		return nil, errors.New("asset unavailable")
	}
	cfg, err := s.configService.GetPaymentConfig(ctx)
	if err != nil || cfg == nil || !cfg.Enabled || cfg.BalanceDisabled {
		return nil, errors.New("balance recharge disabled")
	}
	head, err := newCryptoRPCClient(chain).chainHead(ctx, "latest")
	if err != nil {
		return nil, err
	}
	start, err := rand.Int(rand.Reader, big.NewInt(100))
	if err != nil {
		return nil, err
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('shared-user:'||$1::bigint::text,0))`, uid); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, "shared-slot:"+network+":"+target+":"+token.Contract); err != nil {
		return nil, err
	}
	user, err := tx.User.Get(ctx, uid)
	if err != nil || user.Status != "active" || user.DeletedAt != nil {
		return nil, errors.New("inactive user")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE crypto_shared_orders SET state='expired',closed_at=expires_at WHERE user_id=$1 AND state='pending' AND expires_at<=now()`, uid); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT 1 FROM crypto_shared_orders WHERE user_id=$1 AND (state='pending' OR closed_at>now()-interval '60 seconds') LIMIT 1`, uid)
	if err != nil {
		return nil, err
	}
	busy := rows.Next()
	err = rows.Err()
	_ = rows.Close()
	if err != nil || busy {
		return nil, errors.New("order pending or cooldown")
	}
	rows, err = tx.QueryContext(ctx, `SELECT raw_amount::text FROM crypto_shared_orders WHERE chain=$1 AND address=$2 AND contract=$3 AND cooldown_until>now()`, network, target, token.Contract)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for rows.Next() {
		var r string
		if err = rows.Scan(&r); err != nil {
			_ = rows.Close()
			return nil, err
		}
		used[r] = true
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return nil, err
	}
	for i := range 100 {
		amount := base.Add(decimal.New((start.Int64()+int64(i))%100+1, -2))
		raw := amount.Shift(int32(token.Decimals)).BigInt().String()
		if used[raw] || (chain.CreditMax.IsPositive() && (amount.GreaterThan(chain.CreditMax) || amount.LessThan(chain.CreditMin))) {
			continue
		}
		if _, why := cryptoQuote(cfg, amount.Mul(rate).RoundFloor(2)); why != "" {
			continue
		}
		rows, err = tx.QueryContext(ctx, `INSERT INTO crypto_shared_orders(user_id,chain,address,asset,contract,raw_amount,payable,rate,start_block,next_block,expires_at,cooldown_until)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9,now()+interval '15 minutes',now()+interval '30 minutes') RETURNING id,expires_at`, uid, network, target, symbol, token.Contract, raw, amount.String(), rate.String(), head+1)
		if err != nil {
			return nil, err
		}
		out := &SharedCryptoOrder{Chain: network, Address: target, Asset: symbol, Amount: amount.StringFixed(2), Rate: rate.String(), Status: "pending"}
		if !rows.Next() {
			_ = rows.Close()
			return nil, errors.New("order not created")
		}
		err = rows.Scan(&out.ID, &out.ExpiresAt)
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
		return out, tx.Commit()
	}
	return nil, errors.New("no unique payable amount available within limits")
}

func (s *PaymentService) CancelSharedOrder(ctx context.Context, uid, id int64) error {
	r, err := s.entClient.ExecContext(ctx, `UPDATE crypto_shared_orders SET state='cancelled',closed_at=now() WHERE user_id=$1 AND id=$2 AND state='pending' AND expires_at>now()`, uid, id)
	if err != nil {
		return err
	}
	if n, e := r.RowsAffected(); e != nil || n != 1 {
		return errors.New("order not cancellable")
	}
	return nil
}

func (s *PaymentService) SharedOrders(ctx context.Context, uid int64) ([]SharedCryptoOrder, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT s.id,s.chain,s.address,s.asset,s.payable::text,s.rate::text,s.expires_at,
 CASE WHEN d.status='credited' AND p.status='COMPLETED' THEN 'paid' WHEN d.status='credited' THEN 'confirming'
 WHEN s.state='matched' THEN 'review' WHEN s.state='pending' AND s.expires_at<=now() THEN 'expired' ELSE s.state END
 FROM crypto_shared_orders s LEFT JOIN crypto_deposits d ON d.shared_order_id=s.id LEFT JOIN payment_orders p ON p.id=d.order_id WHERE s.user_id=$1 ORDER BY s.id DESC LIMIT 20`, uid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []SharedCryptoOrder{}
	for rows.Next() {
		var o SharedCryptoOrder
		if err = rows.Scan(&o.ID, &o.Chain, &o.Address, &o.Asset, &o.Amount, &o.Rate, &o.ExpiresAt, &o.Status); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// Drain issued orders even after new issuance stops. Only verified finalized
// Transfer logs may bind the unique slot, under the same lock as the ledger.
func (s *PaymentService) scanShared(ctx context.Context, chain cryptoChainConfig, safe int64) error {
	// Orders keep their issued contract after the admin changes the asset list.
	// Only scan canonical stablecoins for this chain, never an arbitrary DB contract.
	verified := make(map[string]cryptoAsset)
	for _, asset := range cryptoDefaultAssets(chain.Chain) {
		if !asset.Native && (asset.Symbol == "USDT" || asset.Symbol == "USDC") {
			verified[asset.Contract] = asset
		}
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT address,asset,contract,min(next_block) FROM crypto_shared_orders
 WHERE chain=$1 AND state IN ('pending','expired') AND NOT scan_done AND next_block<=$2 GROUP BY address,asset,contract`, chain.Chain, safe)
	if err != nil {
		return err
	}
	type target struct {
		address string
		asset   cryptoAsset
		from    int64
	}
	var targets []target
	for rows.Next() {
		var addr, symbol, contract string
		var from int64
		if err = rows.Scan(&addr, &symbol, &contract, &from); err != nil {
			_ = rows.Close()
			return err
		}
		if asset, ok := verified[contract]; ok && asset.Symbol == symbol {
			targets = append(targets, target{addr, asset, from})
		}
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, target := range targets {
		addr, from := target.address, target.from
		tokens := chain
		tokens.Assets = []cryptoAsset{target.asset}
		end := min(from+499, safe)
		events, e := scanCryptoEVMRange(ctx, tokens, from, end, []string{addr})
		if e != nil {
			return e
		}
		for _, t := range events {
			if t.Native || !strings.EqualFold(t.To, addr) || t.BlockNumber < from || t.BlockNumber > end || t.BlockTime <= 0 {
				return errors.New("invalid shared log")
			}
			t.To = addr
			match, e := s.entClient.QueryContext(ctx, `SELECT id,user_id FROM crypto_shared_orders WHERE chain=$1 AND address=$2 AND contract=$3 AND raw_amount=$4 AND start_block<=$5 AND state IN ('pending','expired') AND date_trunc('second',created_at)<=to_timestamp($6) AND expires_at>to_timestamp($6) AND asset=$7 ORDER BY id LIMIT 2`, chain.Chain, addr, t.Asset.Contract, t.RawAmount.String(), t.BlockNumber, t.BlockTime, t.Asset.Symbol)
			if e != nil {
				return e
			}
			var id, uid int64
			if match.Next() {
				e = match.Scan(&id, &uid)
				if match.Next() {
					e = errors.New("ambiguous shared transfer")
				}
			}
			if e == nil {
				e = match.Err()
			}
			_ = match.Close()
			if e != nil {
				return e
			}
			if id > 0 {
				if e = s.recordCryptoBound(ctx, uid, tokens, t, false, id); e != nil {
					return e
				}
			}
		}
		var tail struct {
			Number    string
			Timestamp string
			Hash      string
		}
		tag := fmt.Sprintf("0x%x", end)
		if e = newCryptoRPCClient(tokens).call(ctx, "eth_getBlockByNumber", []any{tag, false}, &tail); e != nil {
			return e
		}
		stamp, e := cryptoQuantity(tail.Timestamp)
		if e != nil || stamp <= 0 || tail.Number != tag || !cryptoHex(tail.Hash, 32) || stamp > time.Now().Unix()+30 {
			return errors.New("invalid shared checkpoint")
		}
		if _, e = s.entClient.ExecContext(ctx, `UPDATE crypto_shared_orders SET next_block=$3,scan_done=to_timestamp($4)>=cooldown_until
 WHERE chain=$1 AND address=$2 AND next_block>=$7 AND next_block<$3 AND state IN ('pending','expired') AND NOT scan_done
 AND contract=$5 AND asset=$6`, chain.Chain, addr, end+1, stamp, target.asset.Contract, target.asset.Symbol, from); e != nil {
			return e
		}
	}
	return nil
}
