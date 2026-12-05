//go:build integration

package qqbot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNotificationReceiptsAndNoReplay(t *testing.T) {
	for _, kind := range []string{"announcement", "price_notification"} {
		for _, scenario := range []string{"accepted", "empty", "invalid", "error_code", "blank_id", "oversized_id", "duplicate_id", "storage_failure"} {
			t.Run(kind+"/"+scenario, func(t *testing.T) {
				db := testDB(t)
				bot := savedBot(t, db)
				ctx := context.Background()
				c, err := bot.Config(ctx)
				require.NoError(t, err)
				c.PriceNotifications = PriceNotificationConfig{Enabled: true, Groups: []string{"group"}}
				c.NotificationQuietHours = QuietHours{}
				_, err = bot.SaveConfig(ctx, c)
				require.NoError(t, err)
				id := "receipt-test"
				if kind == "announcement" {
					out, err := bot.SendAnnouncement(ctx, testAnnouncementRequest())
					require.NoError(t, err)
					id = out.Jobs[0].ID
				} else {
					raw, err := json.Marshal(map[string]any{"text": "分组价格更新", "sandbox": c.Sandbox})
					require.NoError(t, err)
					_, err = db.Exec(`INSERT INTO qq_bot_jobs(id,app_id,event_key,event_type,group_id,payload,kind)
 VALUES($1,$2,$1,$3,'group',$4,'price_notification')`, id, c.AppID, priceNotificationEvent, string(raw))
					require.NoError(t, err)
				}
				if scenario == "storage_failure" {
					_, err = db.Exec(`ALTER TABLE qq_bot_message_references ADD CONSTRAINT reject_receipt CHECK (message_id<>'receipt-id')`)
					require.NoError(t, err)
				}
				if scenario == "duplicate_id" {
					_, err = db.Exec(`INSERT INTO qq_bot_message_references(app_id,group_id,message_id,source_job_id) VALUES($1,'group','receipt-id','original-job')`, c.AppID)
					require.NoError(t, err)
				}
				body := `{"id":"receipt-id"}`
				switch scenario {
				case "empty":
					body = `{}`
				case "invalid":
					body = `not-json`
				case "error_code":
					body = `{"id":"receipt-id","code":40034105}`
				case "blank_id":
					body = `{"id":" "}`
				case "oversized_id":
					body = `{"id":"` + strings.Repeat("x", 1025) + `"}`
				}
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/token" {
						_, _ = w.Write([]byte(`{"access_token":"test","expires_in":7200}`))
						return
					}
					calls++
					_, _ = w.Write([]byte(body))
				}))
				defer server.Close()
				bot.qqURL, bot.tokenURL = server.URL, server.URL+"/token"
				bot.runOne(ctx)
				bot.runOne(ctx)
				require.Equal(t, 1, calls, "uncertain delivery must not replay")
				var status, detail string
				require.NoError(t, db.QueryRow(`SELECT status,error FROM qq_bot_jobs WHERE id=$1`, id).Scan(&status, &detail))
				var count int
				require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM qq_bot_message_references WHERE source_job_id=$1`, id).Scan(&count))
				if scenario == "accepted" {
					require.Equal(t, "completed", status)
					require.Equal(t, 1, count)
					var messageID, content string
					var shareable bool
					require.NoError(t, db.QueryRow(`SELECT message_id,content,shareable FROM qq_bot_message_references WHERE source_job_id=$1`, id).Scan(&messageID, &content, &shareable))
					require.Equal(t, "receipt-id", messageID)
					require.Empty(t, content)
					require.False(t, shareable, "receipt must not enter conversational context")
				} else {
					require.Equal(t, "delivery_failed", status)
					require.Zero(t, count)
					require.Contains(t, detail, "不会自动重试")
					if scenario == "duplicate_id" {
						var source string
						require.NoError(t, db.QueryRow(`SELECT source_job_id FROM qq_bot_message_references WHERE app_id=$1 AND group_id='group' AND message_id='receipt-id'`, c.AppID).Scan(&source))
						require.Equal(t, "original-job", source)
					}
				}
			})
		}
	}
}
