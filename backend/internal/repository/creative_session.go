package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *apiKeyRepository) RefreshCreativeSession(ctx context.Context, userID int64, credential string, groups []service.Group) (*service.APIKey, error) {
	routes := &smartRouteRepository{client: r.client}
	var key *service.APIKey
	err := routes.WithinTransaction(ctx, func(ctx context.Context) error {
		client := clientFromContext(ctx, r.client)
		// The partial unique index serializes concurrent entries from both apps.
		// Do not reactivate a disabled key or reset any quota/security settings.
		_, err := client.ExecContext(ctx, `INSERT INTO api_keys (user_id, group_id, key, name, purpose, status)
			VALUES ($1, NULL, $2, $3, 'image_studio', 'active')
			ON CONFLICT (user_id) WHERE purpose = 'image_studio' AND group_id IS NULL AND deleted_at IS NULL
			DO UPDATE SET key = EXCLUDED.key, name = EXCLUDED.name, updated_at = NOW()`, userID, credential, service.ImageStudioPromptRouteName)
		if err != nil {
			return err
		}
		entity, err := client.APIKey.Query().Where(apikey.UserIDEQ(userID), apikey.GroupIDIsNil(), apikey.PurposeEQ(service.ImageStudioKeyPurpose), apikey.DeletedAtIsNil()).WithUser().Only(ctx)
		if err != nil {
			return err
		}
		key = apiKeyEntityToService(entity)
		weights, _ := service.SmartRoutePresetWeights(service.SmartRouteStrategyAuto)
		config := &service.SmartRouteConfig{APIKeyID: key.ID, Mode: service.SmartRouteModeSmart,
			Platform: service.PlatformOpenAI, PreferPlatform: service.PlatformOpenAI, CrossPlatform: true,
			SubscriptionType: service.SubscriptionTypeStandard, Strategy: service.SmartRouteStrategyAuto, Weights: weights}
		existing, err := routes.getManyDB(ctx, []int64{key.ID})
		if err != nil {
			return err
		}
		if saved := existing[key.ID]; saved != nil {
			config = saved
			config.CandidateGroupIDs = nil
		}
		for _, group := range groups {
			config.CandidateGroupIDs = append(config.CandidateGroupIDs, group.ID)
		}
		return routes.Replace(ctx, config)
	})
	return key, err
}
