package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

type creativeSessionRepository interface {
	RefreshCreativeSession(context.Context, int64, string, []Group) (*APIKey, error)
}

// RefreshCreativeSession rotates the server-only credential without replacing
// its ID (tasks and usage retain their owner), and refreshes authorized groups.
func (s *APIKeyService) RefreshCreativeSession(ctx context.Context, userID int64) (*APIKey, []Group, error) {
	groups, err := s.GetAvailableGroups(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	repo, ok := s.apiKeyRepo.(creativeSessionRepository)
	if !ok {
		return nil, nil, ErrAPIKeyNotFound
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, nil, err
	}
	key, err := repo.RefreshCreativeSession(ctx, userID, imageStudioKeyPrefix+hex.EncodeToString(random[:]), groups)
	if err != nil {
		return nil, nil, err
	}
	s.InvalidateAuthCacheByKey(ctx, key.Key)
	return key, groups, nil
}

// LegacyImageStudioKey is read-only and exists solely for pre-migration tasks.
func (s *APIKeyService) LegacyImageStudioKey(ctx context.Context, userID, groupID int64) (*APIKey, error) {
	return s.imageStudioKey(ctx, userID, groupID, "AI 绘图", false)
}

type creativeRequestKey struct{}
type creativeRequestIdentity struct {
	id, userID, groupID int64
	credential          string
}

// WithCreativeRequest is set only by authenticated, in-process bridges. The
// identity survives rotation between admission and a queued gateway request;
// authentication still reloads the current key, user, limits and group.
func WithCreativeRequest(ctx context.Context, key *APIKey) context.Context {
	identity := creativeRequestIdentity{id: key.ID, userID: key.UserID, credential: key.Key}
	if key.GroupID != nil {
		identity.groupID = *key.GroupID
	}
	return context.WithValue(WithImageStudioCredential(ctx, key.Key), creativeRequestKey{}, identity)
}

func (s *APIKeyService) creativeRequestKey(ctx context.Context, credential string) (*APIKey, bool, error) {
	identity, ok := ctx.Value(creativeRequestKey{}).(creativeRequestIdentity)
	if !ok {
		return nil, false, nil
	}
	if identity.id <= 0 || identity.credential != credential || !IsImageStudioCredential(credential) || ctx.Value(imageStudioCredentialContextKey{}) != credential {
		return nil, true, ErrAPIKeyNotFound
	}
	stored, err := s.apiKeyRepo.GetByID(ctx, identity.id)
	if err != nil {
		return nil, true, err
	}
	if stored == nil || stored.UserID != identity.userID || stored.Purpose != ImageStudioKeyPurpose || (stored.GroupID != nil && *stored.GroupID != identity.groupID) {
		return nil, true, ErrAPIKeyNotFound
	}
	key := *stored
	key.Key = credential
	// GetByID's key projection does not hydrate user group grants. Load them
	// freshly so exclusive/restricted memberships are neither lost nor stale.
	key.User, err = s.userRepo.GetByID(ctx, identity.userID)
	if err != nil {
		return nil, true, err
	}
	if identity.groupID > 0 {
		group, err := s.groupRepo.GetByID(ctx, identity.groupID)
		if err != nil {
			return nil, true, err
		}
		projected, err := s.apiKeyWithGroup(ctx, &key, group)
		if err != nil {
			return nil, true, err
		}
		key = *projected
	}
	s.compileAPIKeyIPRules(&key)
	return &key, true, nil
}

func creativeRequestPinsGroup(ctx context.Context, key *APIKey) bool {
	identity, ok := ctx.Value(creativeRequestKey{}).(creativeRequestIdentity)
	return ok && key != nil && key.Purpose == ImageStudioKeyPurpose && identity.id == key.ID && identity.userID == key.UserID && key.GroupID != nil && identity.groupID == *key.GroupID && identity.groupID > 0
}
