//go:build unit

package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWSRecoveryRejectsAuthorizationChangeBeforeSend(t *testing.T) {
	for _, change := range []string{"key", "user", "group"} {
		t.Run(change, func(t *testing.T) {
			c, _ := newOpenAIImageGenerationControlTestContext(true, "test")
			group := int64(7)
			key := &APIKey{ID: 11, UserID: 22, GroupID: &group, Group: &Group{ID: group}}
			c.Set("api_key", key)
			SetOpenAIWSRecoveryPrincipal(c, key.UserID, key.ID)
			svc := newOpenAIImageGenerationControlTestService(nil)
			body := []byte(`{"model":"gpt-5.1","input":"current task"}`)
			ctx := svc.WithOpenAIWSAgentRecovery(context.Background(), c, body, "scope-session", "gpt-5.1")
			recovery := newOpenAIWSAgentRecovery(svc, ctx, c)
			switch change {
			case "key":
				key.ID++
			case "user":
				key.UserID++
			case "group":
				group++
				key.Group = &Group{ID: group}
			}
			err := recovery.beginSocket(newOpenAIImageGenerationControlTestAccount(), body, body, "wss://example.invalid/v1/responses", http.Header{"Authorization": {"Bearer fixture"}}, "ctx_pool")
			require.Error(t, err)
			var conflict *OpenAIAgentRecoveryError
			require.ErrorAs(t, err, &conflict)
			require.Equal(t, "owner_conflict", conflict.Reason)
			require.Nil(t, recovery.finish)
		})
	}
}
