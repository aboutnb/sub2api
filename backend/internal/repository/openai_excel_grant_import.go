package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *openAIOAuthReauthRepository) ImportExcelCredentials(ctx context.Context, id int64, primary map[string]any, expected, replacement string, diagnosis service.ExcelBPSCredentialState) (bool, error) {
	raw, err := json.Marshal(primary)
	if err != nil {
		return false, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	var locked int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM accounts WHERE id=$1 AND deleted_at IS NULL
AND platform='openai' AND type='oauth' AND parent_account_id IS NULL AND credentials=$2::jsonb FOR UPDATE`, id, string(raw)).Scan(&locked)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var current string
	err = tx.QueryRowContext(ctx, "SELECT credentials_ciphertext FROM openai_excel_oauth_credentials WHERE account_id=$1 FOR UPDATE", id).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if current != expected {
		return false, nil
	}
	var active bool
	if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM openai_oauth_reauth_tasks WHERE account_id=$1 AND status IN ('queued','running','callback_processing'))", id).Scan(&active); err != nil {
		return false, err
	}
	if active {
		return false, nil
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO openai_excel_oauth_credentials(account_id,credentials_ciphertext)
VALUES($1,$2) ON CONFLICT(account_id) DO UPDATE SET credentials_ciphertext=EXCLUDED.credentials_ciphertext,updated_at=NOW()`, id, replacement); err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE accounts SET extra=COALESCE(extra,'{}'::jsonb)-'openai_excel_bps_authorization_pending' WHERE id=$1", id); err != nil {
		return false, err
	}
	if err = writeExcelGrantDiagnosis(ctx, tx, id, []service.ExcelBPSCredentialState{diagnosis}); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
