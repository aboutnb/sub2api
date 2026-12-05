package admin

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/priceaudit"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const providerPricingMaxBytes = 2 * 1024 * 1024

type providerPricingCheck struct {
	*priceaudit.Report
	CheckedAt        time.Time `json:"checked_at"`
	Reason           string    `json:"reason,omitempty"`
	Source           string    `json:"source"`
	ProviderRevision int64     `json:"provider_revision"`
}

// CheckMatureProviderPricing reads public advertised prices. It never generates
// model traffic, sends saved credentials, changes rates, or treats spend as price.
func (h *ChannelHandler) CheckMatureProviderPricing(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		matureProviderError(c, service.ErrMatureProviderValidation)
		return
	}
	repo, err := h.channelService.MatureProviderRepository()
	if err != nil {
		matureProviderError(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	p, err := repo.GetMatureProvider(ctx, id)
	if err != nil {
		matureProviderError(c, err)
		return
	}
	if h.billingService == nil {
		response.Error(c, http.StatusServiceUnavailable, "Default pricing is unavailable")
		return
	}
	out := h.checkMatureProviderPricing(ctx, p)
	current, err := repo.GetMatureProvider(ctx, id)
	if err != nil {
		matureProviderError(c, err)
		return
	}
	if current.Revision != p.Revision || current.BaseURL != p.BaseURL {
		matureProviderError(c, service.ErrMatureProviderConflict)
		return
	}
	response.Success(c, out)
}

func (h *ChannelHandler) checkMatureProviderPricing(ctx context.Context, p *service.MatureProvider) providerPricingCheck {
	out := providerPricingCheck{Report: &priceaudit.Report{Status: "unknown", DefaultCurrency: service.ProviderPricingDefaultCurrency, PriceUnit: "per_1m_tokens", Models: []priceaudit.ModelResult{}}, CheckedAt: time.Now().UTC(), Source: "/api/provider/pricing", ProviderRevision: p.Revision}
	base, err := normalizeProviderURL(p.BaseURL)
	if err != nil {
		out.Reason = "unavailable"
		return out
	}
	client, err := h.matureProviderClient()
	if err != nil {
		out.Reason = "unavailable"
		return out
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+out.Source, nil)
	if err != nil {
		out.Reason = "unavailable"
		return out
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		out.Reason = "unavailable"
		return out
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		out.Reason = "unsupported"
		return out
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, providerPricingMaxBytes+1))
	if err != nil || len(raw) > providerPricingMaxBytes {
		out.Reason = "invalid_document"
		return out
	}
	report, err := priceaudit.Compare(raw, service.ProviderPricingDefaultCurrency, func(model string) (priceaudit.Prices, bool) {
		p, err := h.billingService.GetModelPricing(model)
		if err != nil || p == nil {
			return priceaudit.Prices{}, false
		}
		write := p.CacheCreationPricePerToken
		var write1h *float64
		if p.SupportsCacheBreakdown {
			if p.CacheCreation5mPrice > 0 {
				write = p.CacheCreation5mPrice
			}
			write1h = &p.CacheCreation1hPrice
		}
		return priceaudit.Prices{Input: &p.InputPricePerToken, Output: &p.OutputPricePerToken, CacheRead: &p.CacheReadPricePerToken, CacheWrite: &write, CacheWrite1h: write1h}, true
	})
	if err != nil {
		out.Reason = "invalid_document"
		return out
	}
	out.Report = report
	return out
}
