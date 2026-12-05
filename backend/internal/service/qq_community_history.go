package service

import (
	"context"
	"time"
)

type QQCommunityHistoryEntry struct {
	Kind   string    `json:"kind"`
	Member string    `json:"member"`
	Amount string    `json:"amount"`
	At     time.Time `json:"at"`
}

func (s *QQCommunityIngress) GroupHistory(ctx context.Context, appID, groupID string) ([]QQCommunityHistoryEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT kind,member_id,amount,at FROM (
		(SELECT kind,member_id,amount::text,created_at AS at,id FROM qq_community_rewards
		 WHERE app_id=$1 AND group_id=$2 ORDER BY created_at DESC,id DESC LIMIT 50)
		UNION ALL
		(SELECT event_type,member_id,''::text,received_at,id FROM qq_community_event_receipts
		 WHERE app_id=$1 AND group_id=$2 ORDER BY received_at DESC,id DESC LIMIT 50)
	) h ORDER BY at DESC,id DESC,kind LIMIT 50`, appID, groupID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	entries := make([]QQCommunityHistoryEntry, 0)
	for rows.Next() {
		var entry QQCommunityHistoryEntry
		if err := rows.Scan(&entry.Kind, &entry.Member, &entry.Amount, &entry.At); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}
