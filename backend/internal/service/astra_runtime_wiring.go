package service

import (
	"context"
	"log/slog"
	"time"
)

func (s *AccountTestService) attachAstraRuntime() {
	if runtime, ok := s.httpUpstream.(AstraGatewayRuntimeProvider); ok {
		runtime.SetAstraGatewayPreparer(s.prepareAstraGatewaySource)
	}
	if recorder, ok := s.httpUpstream.(AstraGatewayHistoryRecorder); ok {
		recorder.SetAstraGatewayHistoryRecorder(func(record AstraGatewayHistoryRecord, passed bool) {
			if s.settingService == nil {
				return
			}
			repo, ok := s.settingService.settingRepo.(AstraGatewayHistoryRepository)
			if !ok {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := repo.RecordAstraGateway(ctx, record, passed); err != nil {
				slog.Warn("record Astra gateway history failed", "error", err)
			}
		})
	}
}
