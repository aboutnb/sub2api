package service

import "context"

type UserGroupDeniedModelsReader interface {
	GetDeniedModelsByUserAndGroup(context.Context, int64, int64) ([]string, error)
}

func (s *APIKeyService) loadUserGroupDeniedModels(ctx context.Context, apiKey *APIKey) error {
	if apiKey == nil || apiKey.User == nil || apiKey.GroupID == nil || *apiKey.GroupID <= 0 || s.userGroupRateRepo == nil {
		return nil
	}
	reader, ok := s.userGroupRateRepo.(UserGroupDeniedModelsReader)
	if !ok {
		return nil
	}
	denied, err := reader.GetDeniedModelsByUserAndGroup(ctx, apiKey.UserID, *apiKey.GroupID)
	if err != nil {
		return err
	}
	apiKey.User.UserGroupDeniedModels = denied
	return nil
}
