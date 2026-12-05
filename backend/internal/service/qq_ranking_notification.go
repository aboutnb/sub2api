package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var errRankingNotification = errors.New("QQ ranking notification unavailable")

func postQQRanking(ctx context.Context, client *http.Client, addr string, body any, app, token string, output any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, addr, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "QQBot "+token)
		req.Header.Set("X-Union-Appid", app)
	}
	resp, err := client.Do(req)
	if err != nil {
		return errRankingNotification
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return errRankingNotification
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<18)).Decode(output)
}

func (s *QQCommunityIngress) NotifyRanking(ctx context.Context, app, group, day string) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var raw []byte
	var cipher string
	var sent sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT a.encrypted_app_secret,r.receipt,r.notified_at FROM qq_ranking_settlements r
		JOIN qq_community_apps a USING(app_id) WHERE r.app_id=$1 AND r.group_id=$2 AND r.day=$3 AND a.enabled AND $2=ANY(a.allowed_group_ids) FOR UPDATE OF r`, app, group, day).Scan(&cipher, &raw, &sent)
	if err != nil {
		return err
	}
	if sent.Valid {
		return nil
	}
	var receipt QQRankingReceipt
	if err = json.Unmarshal(raw, &receipt); err != nil {
		return err
	}
	secret, err := s.encryptor.Decrypt(cipher)
	if err != nil {
		return errRankingNotification
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var auth struct {
		Token string `json:"access_token"`
	}
	err = postQQRanking(ctx, client, "https://bots.qq.com/app/getAppAccessToken", map[string]string{"appId": app, "clientSecret": secret}, "", "", &auth)
	if err != nil || auth.Token == "" {
		return errRankingNotification
	}
	var message struct {
		ID string `json:"id"`
	}
	content := fmt.Sprintf("%s 群活跃榜已结算，共 %d 位成员获得奖励，合计 %s。", day, len(receipt.Members), receipt.Total)
	err = postQQRanking(ctx, client, "https://api.sgroup.qq.com/v2/groups/"+url.PathEscape(group)+"/messages", map[string]any{"msg_type": 0, "content": content}, app, auth.Token, &message)
	if err != nil || message.ID == "" {
		return errRankingNotification
	}
	if _, err = tx.ExecContext(ctx, `UPDATE qq_ranking_settlements SET notified_at=NOW() WHERE app_id=$1 AND group_id=$2 AND day=$3`, app, group, day); err != nil {
		return err
	}
	return tx.Commit()
}
