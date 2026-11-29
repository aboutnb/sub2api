package service

import (
	"context"
	"errors"
	"testing"

	iprules "github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/stretchr/testify/require"
)

type blockIPRepo struct {
	APIKeyRepository
	address string
	id      int64
	err     error
}

func (r *blockIPRepo) AppendBlockedIP(_ context.Context, id int64, address string) (string, error) {
	r.id = id
	r.address = address
	return "secret", r.err
}

type blockIPInvalidator struct {
	APIKeyAuthCacheInvalidator
	key string
}

func (i *blockIPInvalidator) InvalidateAuthCacheByKey(_ context.Context, key string) { i.key = key }

func TestAdminBlockAPIKeyIP(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{" 203.0.113.5 ", "203.0.113.5"}, {"2001:0DB8:0000::1", "2001:db8::1"}, {"::ffff:203.0.113.5", "203.0.113.5"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			repo := &blockIPRepo{}
			cache := &blockIPInvalidator{}
			svc := &adminServiceImpl{apiKeyRepo: repo, authCacheInvalidator: cache}
			address, err := svc.AdminBlockAPIKeyIP(context.Background(), 42, tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, address)
			require.Equal(t, int64(42), repo.id)
			require.Equal(t, tc.want, repo.address)
			require.Equal(t, "secret", cache.key)
			allowed, _ := iprules.CheckIPRestrictionWithCompiledRules(tc.want, nil, iprules.CompileIPRules([]string{address}))
			require.False(t, allowed)
		})
	}
	for _, invalid := range []string{"", "example.com", "1.2.3.4/24", "1.2.3.4:80", "fe80::1%en0", "1.2.3.4,5.6.7.8"} {
		repo := &blockIPRepo{}
		svc := &adminServiceImpl{apiKeyRepo: repo}
		_, err := svc.AdminBlockAPIKeyIP(context.Background(), 42, invalid)
		require.Error(t, err)
		require.Empty(t, repo.address)
	}
	repo := &blockIPRepo{err: errors.New("database unavailable")}
	cache := &blockIPInvalidator{}
	svc := &adminServiceImpl{apiKeyRepo: repo, authCacheInvalidator: cache}
	_, err := svc.AdminBlockAPIKeyIP(context.Background(), 42, "2001:db8::1")
	require.Error(t, err)
	require.Empty(t, cache.key)
}
