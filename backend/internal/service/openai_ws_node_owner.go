package service

import (
	"context"
	"errors"
	"time"
)

// WSNodeOwnerRef contains internal IDs only. ResponseID is hashed by the cache;
// neither this record nor the node/boot token grants downstream authorization.
type WSNodeOwnerRef struct {
	GroupID, APIKeyID, AccountID int64
	ResponseID                   string
}

type OpenAIWSNodeOwnerCache interface {
	ClaimWSNodeOwner(context.Context, WSNodeOwnerRef, string, time.Duration) (bool, error)
	MatchesWSNodeOwner(context.Context, WSNodeOwnerRef, string) (bool, error)
}

var ErrOpenAIWSNodeOwner = errors.New("websocket continuation owner unavailable")

func (s *OpenAIGatewayService) wsNodeOwnerEnabled() bool {
	return s != nil && s.cfg != nil && s.cfg.Runtime.WSNodeOwner.Enabled
}

// ProtectsWSNodeContinuation also prevents the handler from stripping a first
// frame's previous_response_id before the native ingress can check ownership.
func (s *OpenAIGatewayService) ProtectsWSNodeContinuation(account *Account, raw []byte) bool {
	return s.wsNodeOwnerEnabled() && account != nil && s.isOpenAIWSStoreDisabledInRequestRaw(raw, account)
}
