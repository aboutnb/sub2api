package service

// AIOpsRuntime preserves the persisted account guard used at final admission.
// Removing the disconnected control UI must not release existing pauses.
type AIOpsRuntime struct {
	Paused      bool
	Concurrency int
	LoadFactor  *int
	Revision    int64
}
