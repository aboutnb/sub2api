package qqbot

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

type PushEvent struct {
	GroupID    string     `json:"group_id"`
	Type       string     `json:"event_type"`
	OccurredAt *time.Time `json:"occurred_at"`
	ReceivedAt time.Time  `json:"received_at"`
}

func isPushEvent(kind string) bool {
	return kind == "GROUP_MSG_RECEIVE" || kind == "GROUP_MSG_REJECT" || kind == "SUBSCRIBE_MESSAGE_STATUS"
}

func (s *Service) prunePushEvents(ctx context.Context) error {
	// Keep the current observation, but not an unbounded audit log.
	_, err := s.db.ExecContext(ctx, `WITH ranked AS (
	 SELECT app_id,event_id,received_at,ROW_NUMBER() OVER (
	 PARTITION BY app_id,group_id,event_type='SUBSCRIBE_MESSAGE_STATUS'
	 ORDER BY COALESCE(occurred_at,received_at) DESC,(event_type='GROUP_MSG_REJECT') DESC,received_at DESC,event_id DESC
	 ) AS position FROM qq_bot_push_events
	) DELETE FROM qq_bot_push_events e USING ranked r
	WHERE e.app_id=r.app_id AND e.event_id=r.event_id AND r.position>1 AND r.received_at<NOW()-INTERVAL '90 days'`)
	return err
}

// Subscription observations never overwrite group push-permission observations.
func (s *Service) pushStates(ctx context.Context, app string) ([]PushEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id,event_type,occurred_at,received_at FROM (
	 SELECT DISTINCT ON (group_id, event_type='SUBSCRIBE_MESSAGE_STATUS') group_id,event_type,occurred_at,received_at
	 FROM qq_bot_push_events WHERE app_id=$1
	 ORDER BY group_id, event_type='SUBSCRIBE_MESSAGE_STATUS', COALESCE(occurred_at,received_at) DESC,
	 (event_type='GROUP_MSG_REJECT') DESC, received_at DESC,event_id DESC
	) latest ORDER BY group_id,event_type`, app)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []PushEvent{}
	for rows.Next() {
		var item PushEvent
		if err := rows.Scan(&item.GroupID, &item.Type, &item.OccurredAt, &item.ReceivedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Subscription callbacks are evidence only: their presence must never grant
// proactive-send permission. Missing/unrecognized timestamps stay unknown.
func (s *Service) recordPushEvent(ctx context.Context, c Config, p Payload) error {
	var event struct {
		GroupID   string          `json:"group_openid"`
		Timestamp json.RawMessage `json:"timestamp"`
	}
	if err := json.Unmarshal(p.Data, &event); err != nil {
		return err
	}
	if p.ID == "" || len(p.ID) > 1024 || len(event.GroupID) > 128 {
		return errors.New("invalid push event identity")
	}
	if p.Type != "SUBSCRIBE_MESSAGE_STATUS" && event.GroupID == "" {
		return errors.New("missing push event group")
	}
	var occurred *time.Time
	stamp := strings.Trim(string(event.Timestamp), `"`)
	if parsed, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
		occurred = &parsed
	} else if seconds, err := strconv.ParseInt(stamp, 10, 64); err == nil && seconds > 0 {
		parsed := time.Unix(seconds, 0)
		occurred = &parsed
	}
	if occurred != nil && occurred.After(time.Now().Add(5*time.Minute)) {
		occurred = nil
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO qq_bot_push_events(app_id,event_id,group_id,event_type,occurred_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT(app_id,event_id) DO NOTHING`, c.AppID, p.ID, event.GroupID, p.Type, occurred)
	return err
}

func (s *Service) pushEvents(ctx context.Context, app string) ([]PushEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT group_id,event_type,occurred_at,received_at FROM qq_bot_push_events WHERE app_id=$1 ORDER BY received_at DESC,event_id DESC LIMIT 50`, app)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []PushEvent{}
	for rows.Next() {
		var item PushEvent
		if err := rows.Scan(&item.GroupID, &item.Type, &item.OccurredAt, &item.ReceivedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
