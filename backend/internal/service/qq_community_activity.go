package service

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func recordQQGroupActivity(ctx context.Context, tx *sql.Tx, appID, groupID, memberID string, now time.Time) (int64, error) {
	_, countErr := tx.ExecContext(ctx, `INSERT INTO qq_ranking_activity(app_id,group_id,day,member_id,user_id,messages)
		SELECT app_id,group_id,$4::date,member_id,user_id,1 FROM qq_community_bindings
		WHERE app_id=$1 AND group_id=$2 AND member_id=$3
		ON CONFLICT(app_id,group_id,day,member_id,user_id) DO UPDATE SET messages=qq_ranking_activity.messages+1`,
		appID, groupID, memberID, now.UTC().Format(time.DateOnly))
	if countErr != nil {
		return 0, countErr
	}
	var userID int64
	err := tx.QueryRowContext(ctx, `WITH eligible AS (
		SELECT s.activity_messages,s.activity_amount,b.user_id
		FROM qq_community_group_settings s JOIN qq_community_bindings b USING(app_id,group_id)
		JOIN users u ON u.id=b.user_id
		WHERE s.app_id=$1 AND s.group_id=$2 AND b.member_id=$3 AND s.activity_messages>0
		AND s.activity_amount>0 AND u.status='active' AND u.deleted_at IS NULL
	), counted AS (
		INSERT INTO qq_community_daily_activity(app_id,group_id,member_id,activity_day,messages)
		SELECT $1,$2,$3,$4::date,1 FROM eligible
		ON CONFLICT(app_id,group_id,member_id,activity_day) DO UPDATE
		SET messages=qq_community_daily_activity.messages+1
		WHERE qq_community_daily_activity.messages<(SELECT activity_messages FROM eligible)
		RETURNING messages
	), grant_row AS (
		INSERT INTO qq_community_rewards(app_id,activity_key,kind,group_id,member_id,user_id,amount)
		SELECT $1,jsonb_build_array('activity'::text,$2::text,$3::text,$4::text)::text,
		'activity',$2,$3,e.user_id,e.activity_amount FROM eligible e JOIN counted c ON c.messages=e.activity_messages
		ON CONFLICT(app_id,activity_key) DO NOTHING RETURNING user_id,amount
	)
	UPDATE users u SET balance=u.balance+g.amount,updated_at=NOW()
	FROM grant_row g WHERE u.id=g.user_id RETURNING u.id`,
		appID, groupID, memberID, now.UTC().Format("2006-01-02")).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return userID, err
}
