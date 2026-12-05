package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

type excelRuntimeAccounts struct {
	accounts AccountRepository
	proxies  ProxyRepository
}

func (r excelRuntimeAccounts) GetAccount(ctx context.Context, id int64) (*Account, error) {
	return r.accounts.GetByID(ctx, id)
}
func (r excelRuntimeAccounts) GetProxy(ctx context.Context, id int64) (*Proxy, error) {
	return r.proxies.GetByID(ctx, id)
}

// Keep the independent grant reader/refresh path separate from AdminService,
// whose runtime blocker depends on the gateway itself.
func ProvideExcelOAuthRuntime(repo OpenAIOAuthReauthRepository, accounts AccountRepository,
	proxies ProxyRepository, oauth *OpenAIOAuthService, cipher OpenAICredentialEncryptor,
	cfg *config.Config) *OpenAIOAuthReauthService {
	updater, _ := accounts.(OpenAIOAuthReauthCredentialUpdater)
	return NewOpenAIOAuthReauthService(repo, excelRuntimeAccounts{accounts: accounts, proxies: proxies},
		updater, oauth, cipher, cfg != nil && cfg.Totp.EncryptionKeyConfigured, nil, nil)
}
