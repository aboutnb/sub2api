package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"
	"regexp"
	"strings"
	"time"
)

var qqCommunityTransferAmountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})(\.[0-9]{1,8})?$`)

type QQCommunityTransferRequest struct {
	Token     string    `json:"token"`
	ToEmail   string    `json:"to_email"`
	Amount    string    `json:"amount"`
	Fee       string    `json:"fee"`
	NetAmount string    `json:"net_amount"`
	ExpiresAt time.Time `json:"expires_at"`
}

type QQCommunityTransferReceipt struct {
	ToEmail   string    `json:"to_email"`
	Amount    string    `json:"amount"`
	Fee       string    `json:"fee"`
	NetAmount string    `json:"net_amount"`
	CreatedAt time.Time `json:"created_at"`
}

func validateQQCommunityTransferAmount(amount string) bool {
	if !qqCommunityTransferAmountPattern.MatchString(amount) {
		return false
	}
	value, ok := new(big.Rat).SetString(amount)
	return ok && value.Sign() > 0
}

func (s *QQCommunityIngress) CreateTransferRequest(ctx context.Context, fromUserID int64, recipientEmail, amount string) (QQCommunityTransferRequest, error) {
	if s == nil || s.db == nil || fromUserID <= 0 || !validateQQCommunityTransferAmount(amount) {
		return QQCommunityTransferRequest{}, errors.New("invalid QQ community transfer")
	}
	recipientEmail = strings.ToLower(strings.TrimSpace(recipientEmail))
	if recipientEmail == "" || len(recipientEmail) > 320 || strings.ContainsAny(recipientEmail, "\r\n\x00") {
		return QQCommunityTransferRequest{}, errors.New("invalid QQ community recipient")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QQCommunityTransferRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var appID, memberID, senderEmail string
	if err = tx.QueryRowContext(ctx, `SELECT b.app_id,b.member_id,u.email FROM qq_community_bindings b
		JOIN users u ON u.id=b.user_id JOIN qq_community_apps a ON a.app_id=b.app_id
		WHERE b.user_id=$1 AND u.status='active' AND u.deleted_at IS NULL AND a.enabled
		AND b.group_id=ANY(a.allowed_group_ids) ORDER BY b.app_id LIMIT 1 FOR UPDATE OF u`, fromUserID).Scan(&appID, &memberID, &senderEmail); err != nil {
		return QQCommunityTransferRequest{}, errors.New("active QQ group binding required")
	}
	var toUserID int64
	var toAddress string
	if err = tx.QueryRowContext(ctx, `SELECT id,email FROM users WHERE lower(email)=lower($1) AND status='active' AND deleted_at IS NULL`, recipientEmail).Scan(&toUserID, &toAddress); err != nil {
		return QQCommunityTransferRequest{}, errors.New("active transfer recipient not found")
	}
	if toUserID == fromUserID {
		return QQCommunityTransferRequest{}, errors.New("cannot transfer to the same account")
	}
	var raw [32]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return QQCommunityTransferRequest{}, err
	}
	token := hex.EncodeToString(raw[:])
	expiresAt := time.Now().Add(10 * time.Minute)
	_, err = tx.ExecContext(ctx, `INSERT INTO qq_community_transfer_requests(token_hash,app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount,expires_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,0,$8,$9)
		ON CONFLICT(app_id,from_member_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,to_user_id=EXCLUDED.to_user_id,to_email=EXCLUDED.to_email,
		amount=EXCLUDED.amount,fee=0,net_amount=EXCLUDED.net_amount,expires_at=EXCLUDED.expires_at,created_at=NOW()`, qqCommunityHash(token), appID, memberID, fromUserID, toUserID, senderEmail, toAddress, amount, expiresAt)
	if err != nil {
		return QQCommunityTransferRequest{}, err
	}
	if err = tx.Commit(); err != nil {
		return QQCommunityTransferRequest{}, err
	}
	return QQCommunityTransferRequest{Token: token, ToEmail: toAddress, Amount: amount, Fee: "0", NetAmount: amount, ExpiresAt: expiresAt}, nil
}

func (s *QQCommunityIngress) ConfirmTransfer(ctx context.Context, fromUserID int64, token string) (QQCommunityTransferReceipt, error) {
	if s == nil || s.db == nil || fromUserID <= 0 || len(token) != 64 {
		return QQCommunityTransferReceipt{}, errors.New("invalid or expired QQ transfer confirmation")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return QQCommunityTransferReceipt{}, errors.New("invalid or expired QQ transfer confirmation")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var appID, memberID, fromEmail, toEmail, amount, fee, netAmount string
	var fromID, toID int64
	var expiresAt time.Time
	err = tx.QueryRowContext(ctx, `SELECT app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount::text,fee::text,net_amount::text,expires_at
		FROM qq_community_transfer_requests WHERE token_hash=$1 AND from_user_id=$2 FOR UPDATE`, qqCommunityHash(token), fromUserID).
		Scan(&appID, &memberID, &fromID, &toID, &fromEmail, &toEmail, &amount, &fee, &netAmount, &expiresAt)
	if err != nil || !expiresAt.After(time.Now()) {
		return QQCommunityTransferReceipt{}, errors.New("invalid or expired QQ transfer confirmation")
	}
	if toID == fromID || !validateQQCommunityTransferAmount(amount) {
		return QQCommunityTransferReceipt{}, errors.New("invalid QQ community transfer")
	}
	var bindingActive bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM qq_community_bindings b JOIN qq_community_apps a ON a.app_id=b.app_id
		WHERE b.app_id=$1 AND b.member_id=$2 AND b.user_id=$3 AND a.enabled AND b.group_id=ANY(a.allowed_group_ids))`, appID, memberID, fromID).Scan(&bindingActive); err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	if !bindingActive {
		return QQCommunityTransferReceipt{}, errors.New("active QQ group binding required")
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,balance::text FROM users WHERE id IN ($1,$2) AND status='active' AND deleted_at IS NULL ORDER BY id FOR UPDATE`, fromID, toID)
	if err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	balances := map[int64]string{}
	for rows.Next() {
		var id int64
		var balance string
		if err = rows.Scan(&id, &balance); err != nil {
			_ = rows.Close()
			return QQCommunityTransferReceipt{}, err
		}
		balances[id] = balance
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	if len(balances) != 2 {
		return QQCommunityTransferReceipt{}, errors.New("transfer account is unavailable")
	}
	current, ok := new(big.Rat).SetString(balances[fromID])
	if !ok {
		return QQCommunityTransferReceipt{}, errors.New("sender balance is invalid")
	}
	value, ok := new(big.Rat).SetString(amount)
	if !ok || current.Cmp(value) < 0 {
		return QQCommunityTransferReceipt{}, errors.New("insufficient balance")
	}
	if fromID < toID {
		_, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=NOW() WHERE id=$2`, amount, fromID)
		if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance+$1,updated_at=NOW() WHERE id=$2`, netAmount, toID)
		}
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance+$1,updated_at=NOW() WHERE id=$2`, netAmount, toID)
		if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=NOW() WHERE id=$2`, amount, fromID)
		}
	}
	if err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	var createdAt time.Time
	err = tx.QueryRowContext(ctx, `INSERT INTO qq_community_transfer_history(app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING created_at`, appID, memberID, fromID, toID, fromEmail, toEmail, amount, fee, netAmount).Scan(&createdAt)
	if err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM qq_community_transfer_requests WHERE token_hash=$1`, qqCommunityHash(token)); err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	if err = tx.Commit(); err != nil {
		return QQCommunityTransferReceipt{}, err
	}
	s.refreshBalances(ctx, fromID, toID)
	return QQCommunityTransferReceipt{ToEmail: toEmail, Amount: amount, Fee: fee, NetAmount: netAmount, CreatedAt: createdAt}, nil
}
