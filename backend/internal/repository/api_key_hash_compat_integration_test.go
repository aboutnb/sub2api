//go:build integration

package repository

import (
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (s *APIKeyRepoSuite) TestHashCompatibilityPreservesExistingCredentials() {
	u := s.mustCreateUser("hash-compat@test.com")
	raw := "sk-existing-custom-key-0123456789"
	key := &service.APIKey{UserID: u.ID, Key: raw, Name: "existing", Status: service.StatusActive, Quota: 100, QuotaUsed: 42, IPWhitelist: []string{"::1"}}
	s.Require().NoError(s.repo.Create(s.ctx, key))
	legacy, err := s.repo.GetByID(s.ctx, key.ID)
	s.Require().NoError(err)
	s.Require().Equal(raw, legacy.Key, "compatibility deployment must not rewrite credentials")
	existing, err := s.repo.GetByKeyForAuth(s.ctx, raw)
	s.Require().NoError(err)
	s.Require().Equal(key.ID, existing.ID)
	_, err = s.repo.sql.ExecContext(s.ctx, "UPDATE api_key_storage_policy SET hash_writes=TRUE WHERE id")
	s.Require().NoError(err)
	_, err = s.repo.sql.ExecContext(s.ctx, "UPDATE api_keys SET key=key WHERE id=$1", key.ID)
	s.Require().NoError(err)
	stored, err := s.repo.GetByID(s.ctx, key.ID)
	s.Require().NoError(err)
	s.Require().Equal(service.APIKeyStorageValue(raw), stored.Key)
	s.Require().Equal(float64(42), stored.QuotaUsed)
	s.Require().Equal([]string{"::1"}, stored.IPWhitelist)
	authenticated, err := s.repo.GetByKeyForAuth(s.ctx, raw)
	s.Require().NoError(err)
	s.Require().Equal(key.ID, authenticated.ID)
	_, err = s.repo.GetByKeyForAuth(s.ctx, stored.Key)
	s.Require().ErrorIs(err, service.ErrAPIKeyNotFound)
	exists, err := s.repo.ExistsByKey(s.ctx, raw)
	s.Require().NoError(err)
	s.Require().True(exists)
	newRaw := "sk-newly-created-0123456789"
	fresh := &service.APIKey{UserID: u.ID, Key: newRaw, Name: "new", Status: service.StatusActive}
	s.Require().NoError(s.repo.Create(s.ctx, fresh))
	s.Require().Equal(newRaw, fresh.Key, "creation response retains the one-time secret")
	saved, err := s.repo.GetByID(s.ctx, fresh.ID)
	s.Require().NoError(err)
	s.Require().Equal(service.APIKeyStorageValue(newRaw), saved.Key)
	_, err = s.repo.sql.ExecContext(s.ctx, "DELETE FROM auth_cache_invalidation_outbox WHERE cache_key=$1", service.HashAPIKey(raw))
	s.Require().NoError(err)
	previous := stored.Key
	stored.Key = "sk-replacement-0123456789"
	s.Require().NoError(s.repo.Update(s.ctx, stored, service.APIKeyUpdateFields{Credential: true, PreviousKey: previous}))
	_, err = s.repo.GetByKeyForAuth(s.ctx, raw)
	s.Require().ErrorIs(err, service.ErrAPIKeyNotFound)
	_, err = s.repo.GetByKeyForAuth(s.ctx, stored.Key)
	s.Require().NoError(err)
	s.Require().Error(s.repo.Update(s.ctx, stored, service.APIKeyUpdateFields{Credential: true, PreviousKey: previous}), "stale rotation must fail")
	var count int
	err = scanSingleRow(s.ctx, s.repo.sql, "SELECT count(*) FROM auth_cache_invalidation_outbox WHERE cache_key=$1", []any{service.HashAPIKey(raw)}, &count)
	s.Require().NoError(err)
	s.Require().Positive(count, "old digest must be invalidated across instances")
}
