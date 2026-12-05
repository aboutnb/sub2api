package service

// The process-local harvester consumes one buffered signal. Concurrent writes
// coalesce, including writes during an active round. Never close this channel:
// an admin write after harvester shutdown must remain safe and non-blocking.
func (s *SettingService) codexHarvestWakeups() <-chan struct{} {
	if s == nil {
		return nil
	}
	s.codexHarvestWakeOnce.Do(func() { s.codexHarvestWake = make(chan struct{}, 1) })
	return s.codexHarvestWake
}

func (s *SettingService) NotifyCodexHarvest() {
	if s == nil {
		return
	}
	s.codexHarvestWakeups()
	select {
	case s.codexHarvestWake <- struct{}{}:
	default:
	}
}
