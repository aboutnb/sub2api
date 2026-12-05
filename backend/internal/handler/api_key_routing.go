package handler

import (
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func setAPIKeyRouting(key *dto.APIKey, routing *service.SmartRouteConfig) {
	if key == nil {
		return
	}
	key.Routing = routing
	key.GroupIDs = nil
	if routing != nil {
		key.GroupIDs = append([]int64(nil), routing.CandidateGroupIDs...)
	} else if key.GroupID != nil {
		key.GroupIDs = []int64{*key.GroupID}
	}
}

// group_ids is a shorthand for the routing configuration used by the key
// editor and image studio. It must never create a second set of bindings.
func normalizeAPIKeyRouting(groupID *int64, groupIDs []int64, routing *service.SmartRouteInput) (*service.SmartRouteInput, error) {
	if routing != nil && (groupID != nil || groupIDs != nil) {
		return nil, errors.New("routing and top-level group_id/group_ids are mutually exclusive")
	}
	if groupIDs == nil {
		return routing, nil
	}
	if len(groupIDs) == 0 {
		return nil, errors.New("group_ids must contain at least one group")
	}
	if groupID != nil && *groupID != groupIDs[0] {
		return nil, errors.New("group_id must match the first group_ids entry")
	}
	input := service.SmartRouteInput{Mode: service.SmartRouteModeSmart, CandidateGroupIDs: append([]int64(nil), groupIDs...)}
	if len(groupIDs) == 1 {
		input = service.SmartRouteInput{Mode: service.SmartRouteModeSingle, GroupID: &groupIDs[0]}
	}
	normalized, err := service.NormalizeSmartRouteInput(input)
	if err != nil {
		return nil, err
	}
	return &normalized, nil
}
