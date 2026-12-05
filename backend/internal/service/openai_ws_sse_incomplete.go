package service

const (
	OpenAIWSSSEIncompleteCode    = "upstream_stream_incomplete"
	openAIWSSSEIncompleteMessage = "Upstream response stream ended before completion"
	openAIWSSSEMetadataMaxEvents = 8
	openAIWSSSEMetadataMaxBytes  = 64 << 10
)

// OpenAIWSSSEIncompleteError describes an already-submitted accelerated HTTP
// request. It is deliberately not a fallback/failover error: absent tokens do
// not establish that the provider did not execute the request or its tools.
type OpenAIWSSSEIncompleteError struct {
	Stage               string
	CloseCode           int
	EventCount          int
	TokenEventCount     int
	TerminalEventCount  int
	RequestWritten      bool
	DownstreamCommitted bool
	ResponseWritten     bool
	cause               error
}

func (*OpenAIWSSSEIncompleteError) Error() string {
	return OpenAIWSSSEIncompleteCode + ": " + openAIWSSSEIncompleteMessage
}

func (e *OpenAIWSSSEIncompleteError) Unwrap() error { return e.cause }
