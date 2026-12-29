//go:build integration

package repository

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// Exercise the registered routes and real persistence. Only the authenticated
// identity and audit middleware are supplied by the fixture.
func TestLotteryManagementHTTP(t *testing.T) {
	ctx := t.Context()
	c := testEntClient(t)
	user := mustCreateUser(t, c, &service.User{})
	group := mustCreateGroup(t, c, &service.Group{Name: fmt.Sprintf("lottery-%d", user.ID), SubscriptionType: service.SubscriptionTypeSubscription})
	plan := c.SubscriptionPlan.Create().SetGroupID(group.ID).SetName("Week").SetPrice(7).SetValidityDays(7).SetValidityUnit("day").SetForSale(true).SaveX(ctx)
	subs := NewUserSubscriptionRepository(c)
	subscriptions := service.NewSubscriptionService(NewGroupRepository(c, integrationDB), subs, nil, c, nil)
	t.Cleanup(subscriptions.Stop)
	lottery := service.NewLotteryService(c, NewUserRepository(c, integrationDB), subscriptions, nil, nil, nil)
	prev := service.DefaultIdempotencyCoordinator()
	service.SetDefaultIdempotencyCoordinator(service.NewIdempotencyCoordinator(NewIdempotencyRepository(c, integrationDB), service.DefaultIdempotencyConfig()))
	t.Cleanup(func() { service.SetDefaultIdempotencyCoordinator(prev) })

	var poolID int64
	t.Cleanup(func() {
		for _, table := range []string{"lottery_ledger", "lottery_draws", "lottery_contributions", "lottery_accounts", "lottery_prizes"} {
			_, err := integrationDB.Exec("DELETE FROM "+table+" WHERE pool_id=$1", poolID)
			require.NoError(t, err)
		}
		_, _ = integrationDB.Exec("DELETE FROM lottery_pools WHERE id=$1", poolID)
		_, _ = integrationDB.Exec("DELETE FROM settings WHERE key=$1", service.SettingKeyLotteryEnabled)
		_, _ = integrationDB.Exec("DELETE FROM user_subscriptions WHERE user_id=$1", user.ID)
		_, _ = integrationDB.Exec("DELETE FROM subscription_plans WHERE id=$1", plan.ID)
		_, _ = integrationDB.Exec("DELETE FROM groups WHERE id=$1", group.ID)
		_, _ = integrationDB.Exec("DELETE FROM users WHERE id=$1", user.ID)
	})
	router := gin.New()
	h := &handler.Handlers{Admin: &handler.AdminHandlers{}, APIKey: &handler.APIKeyHandler{}, Lottery: handler.NewLotteryHandler(lottery)}
	next := func(c *gin.Context) { c.Next() }
	auth := func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: user.ID})
		c.Next()
	}
	v1 := router.Group("/api/v1")
	routes.RegisterAdminRoutes(v1, h, auth, next, next, nil, nil)
	routes.RegisterUserRoutes(v1, h, auth, next, nil, nil)
	call := func(method, path, body, key string, status int) gjson.Result {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			k := fmt.Sprintf("lottery-http-%d-%s", user.ID, key)
			req.Header.Set("Idempotency-Key", k)
			t.Cleanup(func() {
				_, _ = integrationDB.Exec("DELETE FROM idempotency_records WHERE idempotency_key_hash=$1", service.HashIdempotencyKey(k))
			})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		require.Equal(t, status, w.Code, "%s %s: %s", method, path, w.Body.String())
		if status == 200 {
			require.True(t, gjson.GetBytes(w.Body.Bytes(), "data").Exists(), w.Body.String())
		}
		return gjson.GetBytes(w.Body.Bytes(), "data")
	}

	const admin = "/admin/lottery"
	call("PUT", admin+"/activities/settings", `{"enabled":true}`, "", 404)
	call("PUT", admin+"/settings", `{}`, "", 400)
	call("PUT", admin+"/settings", `{"enabled":true}`, "enable", 200)
	require.True(t, call("GET", admin+"/settings", "", "", 200).Get("enabled").Bool())
	const draft = `{"name":"HTTP","mode":"cumulative","threshold":10}`
	const active = `{"name":"HTTP","mode":"cumulative","threshold":10,"grant_enabled":true,"draw_enabled":true}`
	call("POST", admin+"/pools", active, "early", 400)
	poolID = call("POST", admin+"/pools", draft, "pool", 200).Get("id").Int()
	require.Positive(t, poolID)
	require.Equal(t, poolID, call("POST", admin+"/pools", draft, "pool", 200).Get("id").Int())
	pool := fmt.Sprintf("%s/pools/%d", admin, poolID)
	prizes := pool + "/prizes"
	draw := fmt.Sprintf("/lottery/pools/%d/draw", poolID)
	call("PUT", pool, active, "empty", 400)
	call("POST", prizes, `{"name":"bad","kind":"text","text":"test","weight":0}`, "invalid", 400)
	text := call("POST", prizes, `{"name":"code","kind":"text","text":"claim","weight":3,"enabled":true,"stock":1}`, "text", 200)
	require.EqualValues(t, -1, text.Get("stock").Int())
	textPath := fmt.Sprintf("%s/%d", prizes, text.Get("id").Int())
	planBody := fmt.Sprintf(`{"name":"week","kind":"subscription","plan_id":%d,"weight":1,"enabled":true}`, plan.ID)
	week := call("POST", prizes, planBody, "week", 200)
	require.Equal(t, 0.25, week.Get("probability").Float())
	weekPath := fmt.Sprintf("%s/%d", prizes, week.Get("id").Int())
	call("PUT", pool, active, "activate", 200)
	visible := call("GET", "/lottery/pools", "", "", 200)
	require.Equal(t, 0.75, visible.Get("0.prizes.0.probability").Float())
	require.False(t, visible.Get("0.prizes.0.text").Exists())
	call("POST", draw, "", "", 400)
	call("POST", draw, "", "no-credit", 409)

	tx, err := c.Tx(ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, lottery.RecordRechargeTx(dbent.NewTxContext(ctx, tx), user.ID, "admin", fmt.Sprint(user.ID), 35))
	require.NoError(t, tx.Commit())
	available := call("GET", "/lottery/pools", "", "", 200)
	require.EqualValues(t, 3, available.Get("0.available").Int())
	require.EqualValues(t, 5, available.Get("0.progress").Int())
	require.True(t, call("GET", admin+"/pools", "", "", 200).Get("0.rule_locked").Bool())
	call("PUT", pool, strings.Replace(active, "10", "20", 1), "change-rule", 409)
	call("DELETE", pool, "", "reserved", 409)
	call("PUT", textPath, `{"name":"new","kind":"text","text":"other","weight":3}`, "stale", 409)
	call("DELETE", textPath, "", "remove-text", 200)
	call("DELETE", weekPath, "", "last-prize", 409)
	first := call("POST", draw, "", "first", 200)
	require.Equal(t, "subscription", first.Get("prize.kind").String())
	require.Equal(t, first.Get("id").Int(), call("POST", draw, "", "first", 200).Get("id").Int())
	sub, err := subs.GetByUserIDAndGroupID(ctx, user.ID, group.ID)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().AddDate(0, 0, 7), sub.ExpiresAt, time.Minute)
	call("POST", draw, "", "extend", 200)
	extended, err := subs.GetByUserIDAndGroupID(ctx, user.ID, group.ID)
	require.NoError(t, err)
	require.WithinDuration(t, sub.ExpiresAt.AddDate(0, 0, 7), extended.ExpiresAt, time.Second)

	change := fmt.Sprintf(`{"updated_at":%q,"name":"code","kind":"text","weight":1,"text":"claim","enabled":true}`, week.Get("updated_at").String())
	call("PUT", weekPath, change, "change-kind", 200)
	call("PUT", admin+"/settings", `{"enabled":false}`, "disable", 200)
	call("POST", draw, "", "paused", 403)
	call("PUT", admin+"/settings", `{"enabled":true}`, "resume", 200)
	require.Equal(t, "claim", call("POST", draw, "", "third", 200).Get("prize.text").String())
	call("POST", draw, "", "fourth", 409)
	call("DELETE", pool, "", "done", 200)
	require.Empty(t, call("GET", admin+"/pools", "", "", 200).Array())
	filter := fmt.Sprintf("?pool_id=%d&user_id=%d", poolID, user.ID)
	require.EqualValues(t, 4, call("GET", admin+"/ledger"+filter, "", "", 200).Get("total").Int())
	require.EqualValues(t, 3, call("GET", admin+"/records"+filter, "", "", 200).Get("total").Int())
	history := call("GET", "/lottery/records"+filter, "", "", 200)
	require.Equal(t, "claim", history.Get("items.0.prize.text").String())
	require.Equal(t, "Week", history.Get("items.2.prize.plan_name").String())
}

func TestLotteryRetiredInvitationPools(t *testing.T) {
	ctx := t.Context()
	f := newLotteryPaymentFixture(t, ctx, payment.NewRegistry())
	t.Cleanup(func() { _, _ = integrationDB.Exec("DELETE FROM lottery_draws WHERE user_id=$1", f.user.ID) })
	for _, mode := range []string{"invite_visit", "invite_signup", "invite_recharge"} {
		_, err := integrationDB.Exec("UPDATE lottery_pools SET mode=$1 WHERE id=$2", mode, f.poolID)
		require.NoError(t, err)
		admin, err := f.lottery.Pools(ctx, 0, true)
		require.NoError(t, err)
		require.Len(t, admin, 1)
		require.NotEqual(t, f.poolID, admin[0].ID)
		require.Error(t, f.lottery.DeletePool(ctx, f.poolID))
	}
	tx, err := f.client.Tx(ctx)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, f.lottery.RecordRechargeTx(dbent.NewTxContext(ctx, tx), f.user.ID, "admin", "retired", 50))
	require.NoError(t, tx.Commit())
	before, err := f.lottery.Pools(ctx, f.user.ID, false)
	require.NoError(t, err)
	require.Len(t, before, 1)
	require.NotEqual(t, f.poolID, before[0].ID)
	require.EqualValues(t, 1, before[0].Available)
	f.client.LotteryAccount.Create().SetPoolID(f.poolID).SetUserID(f.user.ID).SetEarned(1).SaveX(ctx)
	after, err := f.lottery.Pools(ctx, f.user.ID, false)
	require.NoError(t, err)
	require.Len(t, after, 2)
	require.Equal(t, f.poolID, after[1].ID)
	require.False(t, after[1].GrantEnabled)
	require.EqualValues(t, 1, after[1].Available)
	_, err = f.lottery.Draw(ctx, f.user.ID, f.poolID, "retired-ticket")
	require.NoError(t, err)
	require.Equal(t, 1.0, f.client.User.GetX(ctx, f.user.ID).Balance)
}
