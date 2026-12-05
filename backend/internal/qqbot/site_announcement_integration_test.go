//go:build integration

package qqbot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestSiteAnnouncementQueueAndDeliveryValidation(t *testing.T) {
	db := testDB(t)
	raw, err := migrations.FS.ReadFile("045_add_announcements.sql")
	require.NoError(t, err)
	_, err = db.Exec(string(raw))
	require.NoError(t, err)
	bot := savedBot(t, db)
	ctx := context.Background()
	req := testAnnouncementRequest()
	req.Text = "Title\n\nBody"
	require.NoError(t, db.QueryRow(`INSERT INTO announcements(title,content,status) VALUES('Title','Body','active') RETURNING id`).Scan(&req.SourceID))
	for _, tc := range []struct{ name, change string }{
		{"draft", `UPDATE announcements SET status='draft'`},
		{"scheduled", `UPDATE announcements SET starts_at=NOW()+INTERVAL '1 hour'`},
		{"expired", `UPDATE announcements SET ends_at=NOW()-INTERVAL '1 hour'`},
		{"targeted", `UPDATE announcements SET targeting='{"any_of":[{"all_of":[]}]}'`},
		{"changed", `UPDATE announcements SET content='Edited'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.Exec(tc.change)
			require.NoError(t, err)
			_, err = bot.SendAnnouncement(ctx, req)
			require.Error(t, err)
			_, err = db.Exec(`UPDATE announcements SET status='active',content='Body',targeting='{}',starts_at=NULL,ends_at=NULL`)
			require.NoError(t, err)
		})
	}
	out, err := bot.SendAnnouncement(ctx, req)
	require.NoError(t, err)
	again, err := bot.SendAnnouncement(ctx, req)
	require.NoError(t, err)
	require.True(t, again.Duplicate)
	require.Len(t, out.Jobs, 1)
	sent := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_, _ = w.Write([]byte(`{"access_token":"test","expires_in":7200}`))
			return
		}
		sent++
		_, _ = w.Write([]byte(`{"id":"receipt"}`))
	}))
	defer server.Close()
	bot.qqURL, bot.tokenURL = server.URL, server.URL+"/token"
	_, err = db.Exec(`UPDATE announcements SET content='Withdrawn snapshot'`)
	require.NoError(t, err)
	bot.runOne(ctx)
	require.Zero(t, sent, "edited source must be blocked at actual delivery")
	var status string
	require.NoError(t, db.QueryRow(`SELECT status FROM qq_bot_jobs WHERE id=$1`, out.Jobs[0].ID).Scan(&status))
	require.Equal(t, "cancelled", status)
	// Respect the production queue's 3.1-second notification pacing.
	_, err = db.Exec(`UPDATE qq_bot_jobs SET started_at=NOW()-INTERVAL '4 seconds'`)
	require.NoError(t, err)
	req.RequestID = "b828fb80-0f11-48f8-aee8-65d319471902"
	req.Text = "Title\n\nWithdrawn snapshot"
	_, err = bot.SendAnnouncement(ctx, req)
	require.NoError(t, err)
	bot.runOne(ctx)
	require.Equal(t, 1, sent)
	_, err = db.Exec(`DELETE FROM announcements`)
	require.NoError(t, err)
	req.RequestID = "b828fb80-0f11-48f8-aee8-65d319471903"
	_, err = bot.SendAnnouncement(ctx, req)
	require.ErrorIs(t, err, ErrAnnouncementConflict)
}
