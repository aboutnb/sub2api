package service

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	cryptoReplayInterval  = 20 * time.Second
	cryptoReplayWindow    = 2000
	cryptoReplaySpan      = 500
	cryptoReplayAddresses = 200
	cryptoReplayLimit     = 64
)

// Revisit indexed transfers independently from the forward cursor.
func (s *PaymentOrderExpiryService) runCryptoReplay() {
	defer s.wg.Done()
	ticker := time.NewTicker(cryptoReplayInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
		}
		if s.paymentSvc.cryptoConfigService == nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		chains, err := s.paymentSvc.cryptoConfigService.LoadChains(ctx)
		if err != nil {
			slog.Warn("crypto replay configuration unavailable", "error", err)
		}
		var wg sync.WaitGroup
		for _, chain := range chains {
			wg.Add(1)
			go func(chain cryptoChainConfig) {
				defer wg.Done()
				release, ok := tryAcquireSingletonLeaderLock(ctx, s.lockCache, s.db, "payment:crypto:recent-replay:"+chain.Chain, s.instanceID, time.Minute)
				if !ok {
					return
				}
				defer release()
				s.paymentSvc.cryptoConfigService.prices.apply(ctx, &chain)
				if err := s.paymentSvc.replayCryptoChain(ctx, chain); err != nil {
					slog.Warn("crypto recent replay paused", "chain", chain.Chain, "error", err)
				}
			}(chain)
		}
		wg.Wait()
		cancel()
	}
}

type cryptoReplayState struct {
	Next    int64  `json:"-"`
	Through int64  `json:"through"`
	Page    string `json:"page,omitempty"`
	Block   int64  `json:"block,omitempty"`
	Index   int64  `json:"index,omitempty"`
	Hash    string `json:"hash,omitempty"`
}

func (s *PaymentService) saveCryptoReplay(ctx context.Context, chain string, state cryptoReplayState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = s.entClient.ExecContext(ctx, `INSERT INTO crypto_scan_cursors(chain,next_block,replay_state) VALUES($1,$2,$3::jsonb)
 ON CONFLICT(chain) DO UPDATE SET next_block=EXCLUDED.next_block,replay_state=EXCLUDED.replay_state,updated_at=NOW()`, "recent-replay:"+chain, state.Next, string(raw))
	return err
}

func (s *PaymentService) replayCryptoChain(ctx context.Context, chain cryptoChainConfig) error {
	if chain.Chain == cryptoChainSolana {
		return s.replaySolana(ctx, chain)
	}
	if !slices.ContainsFunc(chain.Assets, func(a cryptoAsset) bool { return !a.Native }) {
		return nil
	}
	if !cryptoRateFresh(chain) {
		return errCryptoPrice
	}
	rows, err := s.entClient.QueryContext(ctx, `SELECT f.next_block-1,COALESCE(r.next_block,0),COALESCE(r.replay_state,'{}'::jsonb),
 COALESCE(r.updated_at > NOW()-interval '20 seconds',false)
 FROM crypto_scan_cursors f LEFT JOIN crypto_scan_cursors r ON r.chain='recent-replay:'||f.chain WHERE f.chain=$1`, chain.Chain)
	if err != nil {
		return err
	}
	if !rows.Next() {
		err = rows.Err()
		_ = rows.Close()
		return err
	}
	var through int64
	var state cryptoReplayState
	var raw []byte
	var recent bool
	err = rows.Scan(&through, &state.Next, &raw, &recent)
	_ = rows.Close()
	if err != nil {
		return err
	}
	if json.Unmarshal(raw, &state) != nil || state.Next > 0 && (state.Through <= 0 || state.Next > state.Through+1 || state.Index < 0 || state.Block != 0 && (!cryptoHex(state.Hash, 32) || state.Block < state.Next || state.Block > state.Through)) {
		return errors.New("invalid crypto replay checkpoint")
	}
	if through < 1 || state.Next > state.Through && recent {
		return nil
	}
	rpc := newCryptoRPCClient(chain)
	_, safe, err := rpc.depositHeads(ctx)
	if err != nil {
		return err
	}
	through = min(through, safe)
	if through < 1 || through < state.Through {
		return nil
	}
	if state.Next == 0 || state.Next > state.Through {
		// Do not silently abandon an intervening range after a long outage.
		start := through - min(through, int64(cryptoReplayWindow)) + 1
		if state.Next > 0 {
			start = min(start, state.Next)
		}
		state = cryptoReplayState{Next: start, Through: min(through, start+cryptoReplayWindow-1)}
		if err = s.saveCryptoReplay(ctx, chain.Chain, state); err != nil {
			return err
		}
	}
	remaining := cryptoReplayLimit
	for batch := 0; batch < 4 && state.Next <= state.Through && remaining > 0; batch++ {
		end := min(state.Through, state.Next+cryptoReplaySpan-1)
		if err = s.replayCryptoPage(ctx, rpc, &state, end, &remaining); err != nil {
			return err
		}
	}
	return nil
}

func (s *PaymentService) replayCryptoPage(ctx context.Context, rpc *cryptoRPCClient, state *cryptoReplayState, end int64, remaining *int) error {
	chain := rpc.chain
	// Include retired addresses. A pre-442 row without a known assignment
	// height cannot authorize credit for historical transfers.
	rows, err := s.entClient.QueryContext(ctx, `SELECT address,user_id,COALESCE(first_block,replay_from),next_block FROM crypto_deposit_addresses
 WHERE chain=$1 AND COALESCE(first_block,replay_from)<=$2 AND next_block>$3 AND address>$4 ORDER BY address LIMIT $5`, chain.Chain, end, state.Next, state.Page, cryptoReplayAddresses+1)
	if err != nil {
		return err
	}
	type owner struct{ user, first, next int64 }
	owners := map[string]owner{}
	recipients := []string{}
	more := false
	for rows.Next() {
		if len(recipients) == cryptoReplayAddresses {
			more = true
			break
		}
		var addr string
		var o owner
		if err = rows.Scan(&addr, &o.user, &o.first, &o.next); err != nil {
			_ = rows.Close()
			return err
		}
		recipients = append(recipients, addr)
		owners[strings.ToLower(addr)] = o
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	logs, err := rpc.scanLogs(ctx, state.Next, end, recipients)
	if err != nil {
		return err
	}
	type event struct {
		log           cryptoLog
		height, index int64
	}
	events := make([]event, 0, len(logs))
	for _, l := range logs {
		if zeroCryptoTransfer(l) {
			continue
		}
		h, e := cryptoQuantity(l.BlockNumber)
		i, ie := cryptoQuantity(l.LogIndex)
		if e != nil || ie != nil || h < state.Next || h > end || !cryptoHex(l.BlockHash, 32) {
			return errors.New("invalid replay log position")
		}
		events = append(events, event{l, h, i})
	}
	slices.SortFunc(events, func(a, b event) int {
		if a.height != b.height {
			return cmp.Compare(a.height, b.height)
		}
		return cmp.Compare(a.index, b.index)
	})
	set := make(map[string]struct{}, len(owners))
	for addr := range owners {
		set[addr] = struct{}{}
	}
	for _, ev := range events {
		if state.Block != 0 && (ev.height < state.Block || ev.height == state.Block && ev.index <= state.Index && strings.EqualFold(ev.log.BlockHash, state.Hash)) {
			continue
		}
		transfer, e := rpc.verifyTransfer(ctx, ev.log, set)
		if e != nil {
			return fmt.Errorf("verify replay: %w", e)
		}
		o := owners[transfer.To]
		if transfer.BlockNumber < o.first || transfer.BlockNumber >= o.next {
			continue
		}
		if err = s.recordCryptoDeposit(ctx, o.user, chain, transfer); err != nil {
			return err
		}
		state.Block, state.Index, state.Hash = ev.height, ev.index, transfer.BlockHash
		if err = s.saveCryptoReplay(ctx, chain.Chain, *state); err != nil {
			return err
		}
		(*remaining)--
		if *remaining == 0 {
			return nil
		}
	}
	state.Block, state.Index, state.Hash = 0, 0, ""
	if more {
		state.Page = recipients[len(recipients)-1]
	} else {
		state.Page = ""
		state.Next = end + 1
	}
	return s.saveCryptoReplay(ctx, chain.Chain, *state)
}
