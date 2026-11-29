package service

import "errors"

// Internal encoded frames are written as JSON text, not base64 byte arrays.
type openAIWSPreparedJSON []byte
type openAIWSReadableProviderKey struct{}

var ErrOpenAIWSModelUnavailable = errors.New("upstream websocket model unavailable")

const OpenAIWSModelUnavailableReason GatewayFailureReason = "openai_ws_model_unavailable"
