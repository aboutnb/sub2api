//go:build integration

package qqbot

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPushEventsIndependentIdempotentAndOrdered(t *testing.T) {
	db := testDB(t)
	bot := savedBot(t, db)
	ctx := context.Background()
	c, err := bot.Config(ctx)
	require.NoError(t, err)
	c.Enabled = false
	now := time.Now().Add(-time.Minute).Unix()
	enqueue := func(id, kind string, stamp any) {
		data, err := json.Marshal(map[string]any{"group_openid": "group", "timestamp": stamp})
		require.NoError(t, err)
		require.NoError(t, bot.Enqueue(ctx, c, Payload{ID: id, Type: kind, Data: data}))
	}
	enqueue("reject", "GROUP_MSG_REJECT", now)
	enqueue("reject", "GROUP_MSG_REJECT", now)
	enqueue("older-allow", "GROUP_MSG_RECEIVE", now-60)
	enqueue("subscription", "SUBSCRIBE_MESSAGE_STATUS", now+1)
	states, err := bot.pushStates(ctx, c.AppID)
	require.NoError(t, err)
	require.Len(t, states, 2)
	require.Equal(t, "GROUP_MSG_REJECT", states[0].Type)
	events, err := bot.pushEvents(ctx, c.AppID)
	require.NoError(t, err)
	require.Len(t, events, 3)
	enqueue("new-allow", "GROUP_MSG_RECEIVE", time.Unix(now+2, 0).Format(time.RFC3339))
	states, err = bot.pushStates(ctx, c.AppID)
	require.NoError(t, err)
	require.Equal(t, "GROUP_MSG_RECEIVE", states[0].Type)
	enqueue("same-second-reject", "GROUP_MSG_REJECT", now+2)
	states, err = bot.pushStates(ctx, c.AppID)
	require.NoError(t, err)
	require.Equal(t, "GROUP_MSG_REJECT", states[0].Type)
	enqueue("unknown", "GROUP_MSG_RECEIVE", "unrecognized")
	states, err = bot.pushStates(ctx, c.AppID)
	require.NoError(t, err)
	require.Nil(t, states[0].OccurredAt, "malformed timestamp cannot grant permission")
	other, err := bot.pushEvents(ctx, "other-app")
	require.NoError(t, err)
	require.Empty(t, other)
	_, err = db.Exec(`UPDATE qq_bot_push_events SET received_at=NOW()-INTERVAL '100 days' WHERE event_id IN ('older-allow','subscription')`)
	require.NoError(t, err)
	require.NoError(t, bot.prunePushEvents(ctx))
	var retained int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_push_events WHERE event_id='older-allow'`).Scan(&retained))
	require.Zero(t, retained)
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_push_events WHERE event_id='subscription'`).Scan(&retained))
	require.Equal(t, 1, retained, "retain the latest independent subscription observation")
	var jobs int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_jobs`).Scan(&jobs))
	require.Zero(t, jobs, "authorization events must not trigger chat, billing or replies")
	require.Error(t, bot.Enqueue(ctx, c, Payload{ID: "missing-group", Type: "GROUP_MSG_REJECT", Data: json.RawMessage(`{}`)}))
	require.Error(t, bot.Enqueue(ctx, c, Payload{Type: "SUBSCRIBE_MESSAGE_STATUS", Data: json.RawMessage(`{}`)}))
}
