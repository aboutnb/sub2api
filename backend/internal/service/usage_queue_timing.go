package service

// QueueTiming keeps explicitly sampled server and forwarding observations apart
// from protocol-specific legacy duration/first_token fields. It is never client E2E.
type QueueTiming struct {
	Status              string `json:"status"`
	Source              string `json:"source"`
	Scope               string `json:"scope"`
	ServerFirstTokenMs  *int64 `json:"server_first_token_ms"`
	ServerDurationMs    int64  `json:"server_duration_ms"`
	ForwardFirstTokenMs *int64 `json:"forward_first_token_ms"`
	ForwardDurationMs   int64  `json:"forward_duration_ms"`
	QueueClamped        bool   `json:"queue_clamped"`
}
