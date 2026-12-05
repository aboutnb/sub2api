package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

type QQRankingInput struct {
	App     string `json:"app"`
	Group   string `json:"group"`
	Day     string `json:"day"`
	Limit   int    `json:"limit"`
	Amount  string `json:"amount"`
	Confirm string `json:"confirm"`
}
type QQRankedMember struct {
	User     int64  `json:"user"`
	Member   string `json:"member"`
	Messages int64  `json:"messages"`
}
type QQRankingReceipt struct {
	Day     string           `json:"day"`
	Amount  string           `json:"amount"`
	Total   string           `json:"total"`
	Digest  string           `json:"digest"`
	Members []QQRankedMember `json:"members"`
	Settled bool             `json:"settled"`
}

func (s *QQCommunityIngress) Ranking(ctx context.Context, in QQRankingInput, now time.Time) (QQRankingReceipt, error) {
	var receipt QQRankingReceipt
	amount, err := decimal.NewFromString(in.Amount)
	day, dayErr := time.Parse(time.DateOnly, in.Day)
	if dayErr != nil || !day.Before(now.UTC().Truncate(24*time.Hour)) || in.Limit < 1 || in.Limit > 100 || !qqCommunityAmountPattern.MatchString(in.Amount) || err != nil || !amount.IsPositive() || amount.GreaterThan(decimal.NewFromInt(1000)) {
		return receipt, errors.New("invalid ranking settings")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return receipt, err
	}
	defer func() { _ = tx.Rollback() }()
	var allowed bool
	if err = tx.QueryRowContext(ctx, `SELECT enabled AND $2=ANY(allowed_group_ids) FROM qq_community_apps WHERE app_id=$1 FOR UPDATE`, in.App, in.Group).Scan(&allowed); err != nil || !allowed {
		return receipt, errors.New("group unavailable")
	}
	var raw []byte
	err = tx.QueryRowContext(ctx, `SELECT receipt FROM qq_ranking_settlements WHERE app_id=$1 AND group_id=$2 AND day=$3`, in.App, in.Group, in.Day).Scan(&raw)
	if err == nil {
		err = json.Unmarshal(raw, &receipt)
		return receipt, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return receipt, err
	}
	receipt = QQRankingReceipt{Day: in.Day, Amount: amount.String(), Members: []QQRankedMember{}}
	rows, err := tx.QueryContext(ctx, `SELECT a.user_id,a.member_id,a.messages FROM qq_ranking_activity a
		JOIN qq_community_bindings b USING(app_id,group_id,member_id,user_id) JOIN users u ON u.id=a.user_id
		WHERE a.app_id=$1 AND a.group_id=$2 AND a.day=$3 AND u.deleted_at IS NULL AND u.status='active'
		ORDER BY a.messages DESC,a.user_id LIMIT $4`, in.App, in.Group, in.Day, in.Limit)
	if err != nil {
		return receipt, err
	}
	for rows.Next() {
		var winner QQRankedMember
		if err = rows.Scan(&winner.User, &winner.Member, &winner.Messages); err != nil {
			if closeErr := rows.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
			return receipt, err
		}
		receipt.Members = append(receipt.Members, winner)
	}
	err = rows.Err()
	if closeErr := rows.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		return receipt, err
	}
	receipt.Total = amount.Mul(decimal.NewFromInt(int64(len(receipt.Members)))).String()
	raw, err = json.Marshal([]any{in.App, in.Group, receipt})
	if err != nil {
		return receipt, err
	}
	hash := sha256.Sum256(raw)
	receipt.Digest = hex.EncodeToString(hash[:])
	if in.Confirm == "" {
		return receipt, nil
	}
	if in.Confirm != receipt.Digest || len(receipt.Members) == 0 {
		return receipt, errors.New("preview changed or empty")
	}
	users := make([]int64, 0, len(receipt.Members))
	for _, winner := range receipt.Members {
		_, err = tx.ExecContext(ctx, `INSERT INTO qq_community_rewards(app_id,group_id,member_id,user_id,kind,amount,activity_key)
			VALUES ($1,$2,$3,$4,'ranking',$5,jsonb_build_array('ranking'::text,$2::text,$6::text,$4::bigint)::text)`, in.App, in.Group, winner.Member, winner.User, receipt.Amount, in.Day)
		if err != nil {
			return receipt, err
		}
		var credited int64
		err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$2,updated_at=NOW() WHERE id=$1 AND status='active' AND deleted_at IS NULL RETURNING id`, winner.User, receipt.Amount).Scan(&credited)
		if err != nil {
			return receipt, err
		}
		users = append(users, credited)
	}
	receipt.Settled = true
	raw, err = json.Marshal(receipt)
	if err != nil {
		return receipt, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO qq_ranking_settlements(app_id,group_id,day,receipt) VALUES($1,$2,$3,$4)`, in.App, in.Group, in.Day, string(raw)); err != nil {
		return receipt, err
	}
	if err = tx.Commit(); err != nil {
		return receipt, err
	}
	s.refreshBalances(ctx, users...)
	return receipt, nil
}
