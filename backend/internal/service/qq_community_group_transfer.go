package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strconv"
)

// Group commands use the site's numeric user ID so members need not post email addresses.
func queueQQGroupTransfer(ctx context.Context, tx *sql.Tx, app, group, member, target, amount string) error {
	accountID, err := strconv.ParseInt(target, 10, 64)
	if err != nil || accountID <= 0 || !validateQQCommunityTransferAmount(amount) {
		return nil
	}
	var nonce [32]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO qq_community_transfer_requests
		(token_hash,app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount,expires_at)
		SELECT $1,b.app_id,b.member_id,u.id,v.id,u.email,v.email,$6,0,$6,NOW()+interval '10 minutes'
		FROM qq_community_bindings b JOIN qq_community_bindings r USING(app_id,group_id)
		JOIN users u ON u.id=b.user_id JOIN users v ON v.id=r.user_id
		WHERE b.app_id=$2 AND b.group_id=$3 AND b.member_id=$4 AND r.user_id=$5 AND u.id<>v.id
		AND u.deleted_at IS NULL AND v.deleted_at IS NULL AND u.status='active' AND v.status='active'
		ON CONFLICT(app_id,from_member_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,
		from_user_id=EXCLUDED.from_user_id,from_email=EXCLUDED.from_email,to_user_id=EXCLUDED.to_user_id,to_email=EXCLUDED.to_email,
		amount=EXCLUDED.amount,net_amount=EXCLUDED.amount,fee=0,expires_at=EXCLUDED.expires_at,created_at=NOW()`,
		qqCommunityHash(hex.EncodeToString(nonce[:])), app, group, member, accountID, amount)
	return err
}

func (s *QQCommunityIngress) ReviewPendingTransfer(ctx context.Context, userID int64) (*QQCommunityTransferRequest, error) {
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	request := QQCommunityTransferRequest{Token: hex.EncodeToString(nonce[:])}
	err := s.db.QueryRowContext(ctx, `UPDATE qq_community_transfer_requests SET token_hash=$2
		WHERE token_hash=(SELECT token_hash FROM qq_community_transfer_requests WHERE from_user_id=$1
		AND expires_at>NOW() ORDER BY created_at DESC LIMIT 1 FOR UPDATE)
		RETURNING to_email,amount::text,fee::text,net_amount::text,expires_at`, userID, qqCommunityHash(request.Token)).
		Scan(&request.ToEmail, &request.Amount, &request.Fee, &request.NetAmount, &request.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &request, nil
}
