package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrChannelOperationsConflict   = infraerrors.Conflict("CHANNEL_OPERATIONS_CONFLICT", "配置已改变，请刷新后重新确认")
	ErrChannelOperationsValidation = infraerrors.BadRequest("CHANNEL_OPERATIONS_VALIDATION", "渠道运维参数无效，或账号不属于该渠道")
)

type ChannelOperationUpstream struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Members int64  `json:"members"`
}

type ChannelOperationAccount struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Platform    string   `json:"platform"`
	Status      string   `json:"status"`
	Schedulable bool     `json:"schedulable"`
	Concurrency int      `json:"concurrency"`
	UpstreamID  int64    `json:"upstream_id"`
	Eligible    bool     `json:"eligible"`
	Requests    int64    `json:"requests_24h"`
	TTFTSamples int64    `json:"ttft_samples_24h"`
	TtftP50     *float64 `json:"ttft_p50_ms"`
	TtftP90     *float64 `json:"ttft_p90_ms"`
	TtftP95     *float64 `json:"ttft_p95_ms"`
}

type ChannelOperationsCatalog struct {
	Models    []ChannelModelMetrics      `json:"models"`
	Metrics   ChannelOperationsMetrics   `json:"metrics"`
	Revision  int64                      `json:"revision"`
	Upstreams []ChannelOperationUpstream `json:"upstreams"`
	Accounts  []ChannelOperationAccount  `json:"accounts"`
	Total     int64                      `json:"total"`
}

// ChannelOperationsSection keeps unavailable evidence distinct from an empty result.
type ChannelOperationsSection struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	// Only stable generic errors are exposed; database errors can contain secrets.
	Error     string    `json:"error,omitempty"`
	QueriedAt time.Time `json:"queried_at"`
}

type ChannelModelMetrics struct {
	Public   string   `json:"public"`
	Recorded string   `json:"recorded"`
	Upstream string   `json:"upstream"`
	Requests int64    `json:"requests"`
	Samples  int64    `json:"samples"`
	P50      *float64 `json:"p50"`
	P90      *float64 `json:"p90"`
	P95      *float64 `json:"p95"`
}

type ChannelOperationsMetrics struct {
	Requests      int64    `json:"requests"`
	StreamSamples int64    `json:"stream_samples"`
	P50           *float64 `json:"p50_ms"`
	P90           *float64 `json:"p90_ms"`
	P95           *float64 `json:"p95_ms"`
	Probes        int64    `json:"probes"`
	Passed        int64    `json:"passed"`
	ErrorRecords  int64    `json:"error_records"`
}

type ChannelOperationsMutation struct {
	Action             string `json:"action"`
	Revision           *int64 `json:"revision"`
	UpstreamID         int64  `json:"upstream_id"`
	AccountID          int64  `json:"account_id"`
	ExpectedUpstreamID int64  `json:"expected_upstream_id"`
	Name               string `json:"name"`
	Confirm            bool   `json:"confirm"`
}

type ChannelOperationsRepository interface {
	ChannelOperationsCatalog(context.Context, int64, string, int, int) (*ChannelOperationsCatalog, error)
	MutateChannelOperations(context.Context, int64, ChannelOperationsMutation) (int64, error)
}

func ValidateChannelOperationsMutation(m *ChannelOperationsMutation) error {
	if m.Revision == nil || *m.Revision < 0 || m.UpstreamID < 0 || m.AccountID < 0 || m.ExpectedUpstreamID < 0 {
		return ErrChannelOperationsValidation
	}
	m.Name = strings.TrimSpace(m.Name)
	switch m.Action {
	case "create_upstream", "update_upstream":
		if m.Name == "" || utf8.RuneCountInString(m.Name) > 100 || strings.IndexFunc(m.Name, unicode.IsControl) >= 0 || (m.Action == "update_upstream" && m.UpstreamID == 0) {
			return ErrChannelOperationsValidation
		}
	case "delete_upstream":
		if m.UpstreamID == 0 || !m.Confirm {
			return ErrChannelOperationsValidation
		}
	case "assign":
		if m.AccountID == 0 || m.UpstreamID == 0 || (m.ExpectedUpstreamID != 0 && !m.Confirm) {
			return ErrChannelOperationsValidation
		}
	case "detach":
		if m.AccountID == 0 || m.ExpectedUpstreamID == 0 || !m.Confirm {
			return ErrChannelOperationsValidation
		}
	default:
		return ErrChannelOperationsValidation
	}
	return nil
}

func (s *ChannelService) OperationsCatalog(ctx context.Context, channelID int64, search string, page, pageSize int) (*ChannelOperationsCatalog, error) {
	if channelID <= 0 || len(search) > 200 || page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, ErrChannelOperationsValidation
	}
	repo, ok := s.repo.(ChannelOperationsRepository)
	if !ok {
		return nil, infraerrors.ServiceUnavailable("CHANNEL_OPERATIONS_UNAVAILABLE", "渠道运维数据源不可用")
	}
	return repo.ChannelOperationsCatalog(ctx, channelID, search, page, pageSize)
}

func (s *ChannelService) MutateOperations(ctx context.Context, channelID int64, mutation ChannelOperationsMutation) (int64, error) {
	if channelID <= 0 {
		return 0, ErrChannelOperationsValidation
	}
	if err := ValidateChannelOperationsMutation(&mutation); err != nil {
		return 0, err
	}
	repo, ok := s.repo.(ChannelOperationsRepository)
	if !ok {
		return 0, infraerrors.ServiceUnavailable("CHANNEL_OPERATIONS_UNAVAILABLE", "渠道运维数据源不可用")
	}
	return repo.MutateChannelOperations(ctx, channelID, mutation)
}
