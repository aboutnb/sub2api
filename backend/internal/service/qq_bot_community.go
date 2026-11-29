package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/qqbot"
)

// Disabling the old ingress and importing its current ledger share the bot
// configuration transaction. No user balance is credited during this import.
func activateQQBotCommunity(ctx context.Context, tx *sql.Tx, cfg qqbot.Config) error {
	var enabled bool
	err := tx.QueryRowContext(ctx, `SELECT enabled FROM qq_community_apps WHERE app_id=$1 FOR UPDATE`, cfg.AppID).Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var imported bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM qq_bot_community_upgrades WHERE app_id=$1)`, cfg.AppID).Scan(&imported); err != nil {
		return err
	}
	if imported {
		return nil
	}
	var conflict bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM qq_community_bindings old JOIN qq_bot_bindings new
		ON old.app_id=new.app_id AND (old.member_id=new.member_id OR old.user_id=new.user_id)
		WHERE old.app_id=$1 AND (old.member_id<>new.member_id OR old.user_id<>new.user_id))`, cfg.AppID).Scan(&conflict)
	if err != nil {
		return err
	}
	if conflict {
		return errors.New("QQ 绑定存在冲突，请先核对新旧绑定后再启用机器人")
	}
	statements := []string{
		`INSERT INTO qq_bot_bindings(app_id,member_id,user_id,nickname,group_id,created_at)
		SELECT app_id,member_id,user_id,nickname,group_id,created_at FROM qq_community_bindings WHERE app_id=$1 ON CONFLICT DO NOTHING`,
		`INSERT INTO qq_bot_groups(app_id,group_id,last_seen_at)
		SELECT app_id,group_id,MAX(last_seen_at) FROM qq_community_members WHERE app_id=$1 GROUP BY app_id,group_id ON CONFLICT DO NOTHING`,
		`INSERT INTO qq_bot_members(app_id,group_id,member_id,joined_at,left_at,last_membership_at,first_seen_at)
		SELECT app_id,group_id,member_id,first_seen_at,CASE WHEN active THEN NULL ELSE last_membership_at END,last_membership_at,first_seen_at
		FROM qq_community_members WHERE app_id=$1 ON CONFLICT DO NOTHING`,
		`INSERT INTO qq_bot_rewards(reward_key,app_id,group_id,member_id,user_id,kind,amount,created_at)
		SELECT 'community:'||id,app_id,group_id,member_id,user_id,kind,amount,created_at
		FROM qq_community_rewards WHERE app_id=$1 ON CONFLICT DO NOTHING`,
		`INSERT INTO qq_bot_transfer_history(app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount,created_at,community_source_id)
		SELECT app_id,from_member_id,from_user_id,to_user_id,from_email,to_email,amount,fee,net_amount,created_at,id
		FROM qq_community_transfer_history WHERE app_id=$1 ON CONFLICT DO NOTHING`,
		`UPDATE qq_community_apps SET enabled=FALSE,updated_at=NOW() WHERE app_id=$1`,
		`INSERT INTO qq_bot_community_upgrades(app_id) VALUES($1)`,
	}
	for _, query := range statements {
		if _, err = tx.ExecContext(ctx, query, cfg.AppID); err != nil {
			return err
		}
	}
	return nil
}
