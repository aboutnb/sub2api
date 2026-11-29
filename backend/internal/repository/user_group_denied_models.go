package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Read optional imported policy data while retaining compatibility with the
// existing main schema, where no denied_models column means no override.
func (r *userGroupRateRepository) GetDeniedModelsByUserAndGroup(ctx context.Context, userID, groupID int64) ([]string, error) {
	var raw []byte
	err := scanSingleRow(ctx, r.sql, `SELECT to_jsonb(ugr)->'denied_models' FROM user_group_rate_multipliers ugr WHERE user_id=$1 AND group_id=$2`, []any{userID, groupID}, &raw)
	if errors.Is(err, sql.ErrNoRows) || err == nil && len(raw) == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var models []string
	if err := json.Unmarshal(raw, &models); err != nil {
		return nil, err
	}
	return models, nil
}

var _ service.UserGroupDeniedModelsReader = (*userGroupRateRepository)(nil)
