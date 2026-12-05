package qqbot

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Hold the source row stable through enqueue/send. The client supplies the
// displayed snapshot, never arbitrary replacement text for a site announcement.
func validateSiteAnnouncement(ctx context.Context, tx *sql.Tx, req AnnouncementRequest) error {
	if req.SourceID == 0 {
		return nil
	}
	if req.SourceID < 0 {
		return fmt.Errorf("%w: invalid source", ErrAnnouncementInvalid)
	}
	var title, content, status string
	var targeting []byte
	var starts, ends sql.NullTime
	err := tx.QueryRowContext(ctx, `SELECT title,content,status,targeting,starts_at,ends_at FROM announcements WHERE id=$1 FOR SHARE`, req.SourceID).Scan(&title, &content, &status, &targeting, &starts, &ends)
	if err == sql.ErrNoRows {
		return fmt.Errorf("%w: 站内公告已删除", ErrAnnouncementConflict)
	}
	if err != nil {
		return err
	}
	var target struct {
		AnyOf []json.RawMessage `json:"any_of"`
	}
	decoder := json.NewDecoder(bytes.NewReader(targeting))
	decoder.DisallowUnknownFields()
	if bytes.Equal(bytes.TrimSpace(targeting), []byte("null")) || decoder.Decode(&target) != nil || len(target.AnyOf) != 0 {
		return fmt.Errorf("%w: 定向站内公告不能发送到群聊", ErrAnnouncementInvalid)
	}
	now := time.Now()
	if status != "active" || (starts.Valid && starts.Time.After(now)) || (ends.Valid && !ends.Time.After(now)) {
		return fmt.Errorf("%w: 仅可发送当前已生效且未过期的站内公告", ErrAnnouncementInvalid)
	}
	expected := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(title+"\n\n"+content, "\r\n", "\n"), "\r", "\n"))
	if req.Text != expected {
		return fmt.Errorf("%w: 站内公告内容已变更，请刷新公告后重新打开发送窗口", ErrAnnouncementConflict)
	}
	return nil
}
