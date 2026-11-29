package service

import (
	"context"
	"errors"
	"strings"
	"time"
)

type openAIStickyBindingSnapshotContextKey struct{}

type openAIStickyBindingSnapshot struct {
	groupID   int64
	session   string
	accountID int64
	known     bool
}

func withOpenAIStickyBindingSnapshot(ctx context.Context, groupID *int64, sessionHash string, accountID int64, known bool) context.Context {
	if strings.TrimSpace(sessionHash) == "" {
		return ctx
	}
	return context.WithValue(ctx, openAIStickyBindingSnapshotContextKey{}, &openAIStickyBindingSnapshot{
		groupID: derefGroupID(groupID), session: strings.TrimSpace(sessionHash), accountID: accountID, known: known,
	})
}

func openAIStickyBindingSnapshotFromContext(ctx context.Context, groupID *int64, sessionHash string) *openAIStickyBindingSnapshot {
	snapshot, _ := ctx.Value(openAIStickyBindingSnapshotContextKey{}).(*openAIStickyBindingSnapshot)
	if snapshot == nil || snapshot.groupID != derefGroupID(groupID) || snapshot.session != strings.TrimSpace(sessionHash) {
		return nil
	}
	return snapshot
}

func observeOpenAIStickyBinding(ctx context.Context, groupID *int64, sessionHash string, accountID int64, err error) {
	if snapshot := openAIStickyBindingSnapshotFromContext(ctx, groupID, sessionHash); snapshot != nil {
		snapshot.accountID = accountID
		snapshot.known = err == nil || errors.Is(err, ErrStickySessionNotFound)
	}
}

type SessionAccountBindingSwap struct {
	SessionHash       string
	LegacySessionHash string
	ExpectedAccountID int64
	AccountID         int64
	TTL               time.Duration
	LegacyTTL         time.Duration
	ReadLegacy        bool
	WriteLegacy       bool
}

func (s *OpenAIGatewayService) setStickySessionAccountIDIfUnchanged(ctx context.Context, groupID *int64, sessionHash string, accountID int64, ttl time.Duration) error {
	snapshot := openAIStickyBindingSnapshotFromContext(ctx, groupID, sessionHash)
	if snapshot == nil {
		return s.setStickySessionAccountID(ctx, groupID, sessionHash, accountID, ttl)
	}
	if s == nil || s.cache == nil || accountID <= 0 || !snapshot.known {
		return nil
	}
	swap := SessionAccountBindingSwap{
		SessionHash: s.openAISessionCacheKey(sessionHash), LegacySessionHash: s.openAILegacySessionCacheKey(ctx, sessionHash),
		ExpectedAccountID: snapshot.accountID, AccountID: accountID, TTL: ttl, LegacyTTL: s.openAIStickyLegacyTTL(ttl),
		ReadLegacy: s.openAISessionHashReadOldFallbackEnabled(), WriteLegacy: s.openAISessionHashDualWriteOldEnabled(),
	}
	if cache, ok := s.cache.(interface {
		CompareAndSwapSessionAccountID(context.Context, int64, SessionAccountBindingSwap) (bool, error)
	}); ok {
		applied, err := cache.CompareAndSwapSessionAccountID(ctx, derefGroupID(groupID), swap)
		if err == nil && applied && swap.WriteLegacy && swap.LegacySessionHash != "" {
			openAIStickyLegacyDualWriteTotal.Add(1)
		}
		return err
	}
	current, err := s.getStickySessionAccountID(ctx, groupID, sessionHash)
	if err != nil && !errors.Is(err, ErrStickySessionNotFound) {
		return err
	}
	if current > 0 && current != snapshot.accountID && current != accountID {
		return nil
	}
	if err := s.setStickySessionAccountID(ctx, groupID, sessionHash, accountID, ttl); err != nil {
		return err
	}
	if swap.LegacySessionHash != "" && !swap.WriteLegacy {
		return s.cache.DeleteSessionAccountID(ctx, derefGroupID(groupID), swap.LegacySessionHash)
	}
	return nil
}
