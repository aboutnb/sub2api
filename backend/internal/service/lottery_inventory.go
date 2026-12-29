package service

import (
	"context"

	"entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/lotterypool"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// Retired invitation and campaign pools may still have tickets and refunds.
// Never reopen them as ordinary lottery pools or bind new orders to them.
func ordinaryLotteryPool(s *sql.Selector) {
	s.Where(sql.And(
		sql.In(s.C(lotterypool.FieldMode), "single", "cumulative"),
		sql.NotIn(s.C(lotterypool.FieldID), sql.Select("pool_id").From(sql.Table("lottery_campaigns"))),
	))
}

// Cut outstanding orders off permanently, including when the same pool later resumes.
func stopBindings(ctx context.Context, c *dbent.Client, pid int64) error {
	_, err := c.ExecContext(ctx, `UPDATE lottery_payment_bindings SET cutoff=clock_timestamp()
 WHERE settled_at IS NULL AND cutoff>clock_timestamp() AND ($1::bigint=0 OR pool_id=$1)`, pid)
	return err
}

type LotteryInventory struct {
	Stock    int64 `json:"stock"`
	Reserved int64 `json:"reserved"`
	Free     int64 `json:"free"`
}

// Writers must hold the pool row until commit. A draw spends one reservation and
// one prize atomically; debt in one account cannot free another account's ticket.
func lotteryInventory(ctx context.Context, c *dbent.Client, id int64, prizes []LotteryPrizeView) (LotteryInventory, error) {
	var v LotteryInventory
	rows, err := c.QueryContext(ctx, `SELECT COALESCE(SUM(GREATEST(earned-used,0)),0)
 FROM lottery_accounts WHERE pool_id=$1`, id)
	if err != nil {
		return v, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return v, rows.Err()
	}
	if err = rows.Scan(&v.Reserved); err != nil {
		return v, err
	}
	for _, p := range prizes {
		if !p.Available {
			continue
		}
		if p.Stock < 0 {
			v.Stock = -1
			v.Free = -1
			return v, nil
		}
		v.Stock += p.Stock
	}
	if v.Stock > v.Reserved {
		v.Free = v.Stock - v.Reserved
	}
	return v, nil
}

func (s *LotteryService) checkReservations(ctx context.Context, c *dbent.Client, pid int64, removePool bool) ([]LotteryPrizeView, error) {
	prizes, err := s.prizeViews(ctx, c, pid, true)
	if err != nil {
		return nil, err
	}
	inv, err := lotteryInventory(ctx, c, pid, prizes)
	if err != nil {
		return nil, err
	}
	if inv.Reserved > 0 && (removePool || (inv.Stock >= 0 && inv.Stock < inv.Reserved)) {
		return nil, infraerrors.Conflict("LOTTERY_RESERVED", "unclaimed tickets require reserved prizes")
	}
	return prizes, nil
}
