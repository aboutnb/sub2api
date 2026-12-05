//go:build unit

package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type refreshMergeRepo struct {
	refreshAPIAccountRepo
	mergeCalls        int
	mergeErr          error
	readAfterMergeErr error
	beforeMerge       func()
}

func (r *refreshMergeRepo) GetByID(ctx context.Context, id int64) (*Account, error) {
	if r.mergeCalls > 0 && r.readAfterMergeErr != nil {
		return nil, r.readAfterMergeErr
	}
	a, err := r.refreshAPIAccountRepo.GetByID(ctx, id)
	if err != nil || a == nil {
		return a, err
	}
	return snapshotOAuthRefreshAccount(a), nil
}

func (r *refreshMergeRepo) MergeOAuthRefreshCredentialsIfTokensUnchanged(_ context.Context, attempted *Account, credentials map[string]any) (bool, error) {
	r.mergeCalls++
	if r.beforeMerge != nil {
		r.beforeMerge()
	}
	if r.mergeErr != nil {
		return false, r.mergeErr
	}
	for _, key := range []string{"access_token", "refresh_token", "id_token", "_token_version"} {
		if !reflect.DeepEqual(r.account.Credentials[key], attempted.Credentials[key]) {
			return false, nil
		}
	}
	for key, value := range credentials {
		if !reflect.DeepEqual(value, attempted.Credentials[key]) {
			r.account.Credentials[key] = value
		}
	}
	return true, nil
}

func TestOAuthRefreshMergePreservesConcurrentEdits(t *testing.T) {
	for _, platform := range []string{PlatformAnthropic, PlatformGemini, PlatformAntigravity} {
		for _, path := range []string{"api", "legacy"} {
			for _, scenario := range []string{"config_edit", "reauthorized", "write_error", "read_error"} {
				t.Run(platform+"/"+path+"/"+scenario, func(t *testing.T) {
					durable := &Account{ID: 41, Platform: platform, Type: AccountTypeOAuth, Status: StatusActive, Credentials: map[string]any{"access_token": "old", "refresh_token": "old-refresh", "model_mapping": map[string]any{"public": "old-model"}}}
					durable.Extra = map[string]any{"privacy_mode": AntigravityPrivacySet}
					repo := &refreshMergeRepo{refreshAPIAccountRepo: refreshAPIAccountRepo{account: durable}}
					newCredentials := shallowCopyMap(durable.Credentials)
					newCredentials["access_token"] = "new"
					newCredentials["refresh_token"] = "new-refresh"
					repo.beforeMerge = func() {
						durable.Credentials["model_mapping"] = map[string]any{"public": "admin-model"}
						durable.Status = StatusDisabled
						if scenario == "reauthorized" {
							durable.Credentials["access_token"] = "admin-token"
						}
					}
					if scenario == "write_error" {
						repo.mergeErr = errors.New("write failed")
					}
					if scenario == "read_error" {
						repo.readAfterMergeErr = errors.New("read failed")
					}
					var err error
					if path == "api" {
						api := NewOAuthRefreshAPI(repo, &refreshAPICacheStub{lockResult: true})
						var result *OAuthRefreshResult
						result, err = api.RefreshIfNeeded(context.Background(), snapshotOAuthRefreshAccount(durable), &refreshAPIExecutorStub{needsRefresh: true, credentials: newCredentials}, time.Hour)
						if scenario == "config_edit" || scenario == "reauthorized" {
							require.NoError(t, err)
							require.Equal(t, StatusDisabled, result.Account.Status)
							require.Equal(t, scenario == "config_edit", result.Refreshed)
							require.Equal(t, durable.Credentials, result.Account.Credentials)
						}
					} else {
						svc := NewTokenRefreshService(repo, nil, nil, nil, nil, nil, nil, &config.Config{TokenRefresh: config.TokenRefreshConfig{MaxRetries: 1}}, nil)
						refresher := &tokenRefresherStub{credentials: newCredentials}
						err = svc.refreshWithRetry(context.Background(), snapshotOAuthRefreshAccount(durable), refresher, nil, time.Hour)
						require.Equal(t, 1, refresher.calls, "a completed rotation must never be repeated after a local persistence failure")
						if scenario == "reauthorized" {
							require.ErrorIs(t, err, errRefreshSkipped)
						} else if scenario == "config_edit" {
							require.NoError(t, err)
						}
					}
					if scenario == "write_error" || scenario == "read_error" {
						require.Error(t, err)
					}
					require.Equal(t, 1, repo.mergeCalls)
					require.Zero(t, repo.updateCredentialsCalls, "never fall back to whole-credential replacement")
					require.Equal(t, map[string]any{"public": "admin-model"}, durable.Credentials["model_mapping"])
					switch scenario {
					case "reauthorized":
						require.Equal(t, "admin-token", durable.Credentials["access_token"])
					case "write_error":
						require.Equal(t, "old", durable.Credentials["access_token"])
					default:
						require.Equal(t, "new", durable.Credentials["access_token"])
					}
				})
			}
		}
	}
}
