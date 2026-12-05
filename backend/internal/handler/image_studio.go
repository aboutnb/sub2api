package handler

import (
	"context"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (h *GatewayHandler) ImageStudioModels(ctx context.Context, group service.Group) ([]service.ImageStudioModel, error) {
	return h.gatewayService.ImageStudioModels(ctx, group)
}

func (h *AsyncImageHandler) ImageStudioAsyncEnabled() bool { return h.enabled() }

// ImageStudioTaskKey retains strict key ownership for legacy tasks. It never
// retries generation or accepts an ordinary user key as a bridge credential.
func (h *AsyncImageHandler) ImageStudioTaskKey(ctx context.Context, keys *service.APIKeyService, shared *service.APIKey, taskID string) (*service.APIKey, error) {
	if h == nil || h.tasks == nil || shared == nil || shared.GroupID == nil {
		return nil, service.ErrImageTaskUnavailable
	}
	groupID, err := h.tasks.RoutingGroup(ctx, service.ImageTaskOwner{UserID: shared.UserID, APIKeyID: shared.ID}, taskID)
	if err == nil {
		if groupID != *shared.GroupID {
			return nil, service.ErrImageTaskNotFound
		}
		return shared, nil
	}
	if !errors.Is(err, service.ErrImageTaskNotFound) {
		return nil, err
	}
	legacy, err := keys.LegacyImageStudioKey(ctx, shared.UserID, *shared.GroupID)
	if err != nil {
		return nil, service.ErrImageTaskNotFound
	}
	groupID, err = h.tasks.RoutingGroup(ctx, service.ImageTaskOwner{UserID: shared.UserID, APIKeyID: legacy.ID}, taskID)
	if err != nil {
		return nil, err
	}
	if groupID != *shared.GroupID {
		return nil, service.ErrImageTaskNotFound
	}
	return legacy, nil
}

func (h *OpenAIGatewayHandler) CreativeVideoTaskKey(ctx context.Context, keys *service.APIKeyService, shared *service.APIKey, taskID string) (*service.APIKey, error) {
	if h == nil || h.gatewayService == nil || shared == nil || shared.GroupID == nil {
		return nil, service.ErrImageTaskUnavailable
	}
	accountID, err := h.gatewayService.ResolveGrokMediaVideoRequestAccount(ctx, shared.GroupID, taskID, shared.UserID, shared.ID)
	if err != nil && !errors.Is(err, service.ErrStickySessionNotFound) {
		return nil, err
	}
	if accountID > 0 {
		return shared, nil
	}
	legacy, err := keys.LegacyImageStudioKey(ctx, shared.UserID, *shared.GroupID)
	if err != nil {
		return nil, service.ErrImageTaskNotFound
	}
	accountID, err = h.gatewayService.ResolveGrokMediaVideoRequestAccount(ctx, shared.GroupID, taskID, shared.UserID, legacy.ID)
	if errors.Is(err, service.ErrStickySessionNotFound) {
		return nil, service.ErrImageTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	if accountID <= 0 {
		return nil, service.ErrImageTaskNotFound
	}
	return legacy, nil
}

func (h *GatewayHandler) ImageStudioTextModels(ctx context.Context, group service.Group) []string {
	if h == nil || h.gatewayService == nil {
		return nil
	}
	groupID := group.ID
	platforms := h.gatewayService.GetSchedulablePlatforms(ctx, &groupID)
	if len(platforms) == 0 {
		return nil
	}
	if group.Platform == service.PlatformComposite {
		models := h.compositeAvailableModels(ctx, &groupID, "", false)
		if group.ModelAllowlistEnabled() {
			models = group.ModelAllowlist.FilterForListing(models)
		}
		return models
	}
	if _, ok := platforms[group.Platform]; !ok {
		return nil
	}
	models := h.gatewayService.GetAvailableModels(ctx, &groupID, group.Platform)
	if len(models) == 0 && !service.IsCNProvider(group.Platform) {
		models = defaultModelIDsForPlatform(group.Platform)
	}
	if group.ModelAllowlistEnabled() {
		models = group.ModelAllowlist.FilterForListing(models)
	}
	return models
}
