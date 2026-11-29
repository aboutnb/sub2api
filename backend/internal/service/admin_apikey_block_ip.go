package service

import (
	"context"
	"net/netip"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// AdminBlockAPIKeyIP appends a single address without replacing existing ACLs.
func (s *adminServiceImpl) AdminBlockAPIKeyIP(ctx context.Context, keyID int64, raw string) (string, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil || addr.Zone() != "" || keyID <= 0 {
		return "", infraerrors.BadRequest("INVALID_IP_ADDRESS", "A single IPv4 or IPv6 address is required")
	}
	address := addr.Unmap().String()
	repo, ok := s.apiKeyRepo.(interface {
		AppendBlockedIP(context.Context, int64, string) (string, error)
	})
	if !ok {
		return "", infraerrors.InternalServer("IP_BLOCK_UNAVAILABLE", "IP blocking is unavailable")
	}
	key, err := repo.AppendBlockedIP(ctx, keyID, address)
	if err != nil {
		return "", err
	}
	if s.authCacheInvalidator != nil {
		s.authCacheInvalidator.InvalidateAuthCacheByKey(ctx, key)
	}
	return address, nil
}
