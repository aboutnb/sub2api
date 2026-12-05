package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOAuthInitialSelectionRestrictsModelAdmission(t *testing.T) {
	for _, passthrough := range []bool{false, true} {
		for _, tc := range []struct {
			name     string
			selected any
			model    string
			want     bool
		}{
			{"legacy absent", nil, "gpt-6.1-sol", true},
			{"empty selection", []string{}, "gpt-6.1-sol", false},
			{"selected model", []string{"gpt-6.1-sol"}, "gpt-6.1-sol", true},
			{"other model", []string{"gpt-6.1-sol"}, "gpt-6-astra", false},
			{"persisted selection", []any{"gpt-6.1-sol"}, "gpt-6.1-sol", true},
			{"malformed selection", "gpt-6.1-sol", "gpt-6.1-sol", false},
		} {
			t.Run(tc.name+map[bool]string{false: "/native", true: "/passthrough"}[passthrough], func(t *testing.T) {
				account := &Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth,
					Credentials: map[string]any{OAuthInitialModelSelectionKey: tc.selected},
					Extra:       map[string]any{"openai_passthrough": passthrough}}
				require.Equal(t, tc.want, account.IsModelSupported(tc.model))
				require.Equal(t, tc.want, supportsOpenAIRequestModel(account, tc.model, true))
				require.Equal(t, tc.want, (&GatewayService{}).isModelSupportedByAccount(account, tc.model))
				require.Equal(t, tc.want, (&GatewayService{}).isModelSupportedByAccountWithContext(context.Background(), account, tc.model))
				require.Equal(t, tc.want, (&GeminiMessagesCompatService{}).isModelSupportedByAccount(account, tc.model))
			})
		}
	}
}

func TestOAuthInitialEmptySelectionRemainsDeniedAfterInitialization(t *testing.T) {
	input := &CreateAccountInput{Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	applyOAuthInitialModels(input, nil, []string{})
	account := &Account{Platform: input.Platform, Type: input.Type, Credentials: input.Credentials}
	require.False(t, account.IsModelSupported("gpt-6.1-sol"))
	account.Type = AccountTypeAPIKey
	require.True(t, account.IsModelSupported("gpt-6.1-sol"), "OAuth-only selection must not change API-key admission")
}
