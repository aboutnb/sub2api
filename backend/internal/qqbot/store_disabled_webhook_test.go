package qqbot

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type disabledWebhookEncryptor struct{}

func (disabledWebhookEncryptor) Encrypt(value string) (string, error) { return value, nil }
func (disabledWebhookEncryptor) Decrypt(value string) (string, error) { return value, nil }

func TestEnqueueDisabledOnlyDiscoversGroupMessages(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	cfg := DefaultConfig()
	cfg.AppID = "configured-app"
	s := New(db, disabledWebhookEncryptor{}, true, nil)
	legacyChecked := false
	s.SetLegacyEventChecker(func(context.Context, string, string) (bool, error) {
		legacyChecked = true
		return false, nil
	})

	data, err := json.Marshal(Event{GroupID: "discovered-group"})
	require.NoError(t, err)
	mock.ExpectExec("INSERT INTO qq_bot_groups\\(app_id,group_id,last_event\\)").
		WithArgs("configured-app", "discovered-group", groupAtMessageCreate).
		WillReturnResult(sqlmock.NewResult(0, 1))
	require.NoError(t, s.Enqueue(context.Background(), cfg, Payload{Type: groupAtMessageCreate, Data: data}))
	require.False(t, legacyChecked, "disabled discovery must not enter normal event handling")

	require.NoError(t, mock.ExpectationsWereMet())
}
