package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// AppendBlockedIP serializes concurrent appends on the key row and preserves all other fields.
func (r *apiKeyRepository) AppendBlockedIP(ctx context.Context, id int64, address string) (string, error) {
	var key string
	rows, err := r.sql.QueryContext(ctx, `UPDATE api_keys
 SET ip_blacklist = CASE WHEN COALESCE(ip_blacklist, '[]'::jsonb) @> jsonb_build_array($2::text)
 THEN ip_blacklist ELSE COALESCE(ip_blacklist, '[]'::jsonb) || jsonb_build_array($2::text) END,
 updated_at = NOW()
 WHERE id = $1 AND deleted_at IS NULL AND COALESCE(purpose, '') <> $3
 RETURNING key`, id, address, service.ImageStudioKeyPurpose)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return "", err
		}
		return "", service.ErrAPIKeyNotFound
	}
	if err := rows.Scan(&key); err != nil {
		return "", err
	}
	return key, rows.Err()
}
