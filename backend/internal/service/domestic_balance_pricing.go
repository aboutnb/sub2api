package service

import (
	"regexp"
	"strings"
)

// Domestic list prices are CNY numbers denominated 1:1 in platform balance,
// not USD prices converted with an exchange rate. Reviewed 2026-12-04:
// https://docs.bigmodel.cn/cn/guide/start/pricing
// https://platform.kimi.com/docs/pricing/chat
// https://platform.minimaxi.com/docs/guides/pricing-paygo
// https://www.siliconflow.cn/pricing (Qwen embedding/reranking SKUs).
// Only verified SKUs are listed; never infer a price from a provider prefix.
type domesticBalanceCard struct {
	input, output, cacheRead, cacheWrite, cacheWrite1h float64 // per million tokens
	imageInput                                         float64
	threshold                                          int
	inputAbove, outputAbove, cacheReadAbove            float64
	priority                                           float64
}

var domesticBalanceCards = map[string]domesticBalanceCard{
	"glm-5":                    {input: 4, output: 18, cacheRead: 1, threshold: 32000, inputAbove: 6, outputAbove: 22, cacheReadAbove: 1.5},
	"glm-5-turbo":              {input: 5, output: 22, cacheRead: 1.2, threshold: 32000, inputAbove: 7, outputAbove: 26, cacheReadAbove: 1.8},
	"glm-5.1":                  {input: 6, output: 24, cacheRead: 1.3, threshold: 32000, inputAbove: 8, outputAbove: 28, cacheReadAbove: 2},
	"glm-5.2":                  {input: 8, output: 28, cacheRead: 2},
	"glm-5.3":                  {input: 8, output: 28, cacheRead: 2},
	"glm-5.3-flash":            {input: .8, output: 2.8, cacheRead: .23},
	"glm-5.3-flashx":           {input: 2, output: 7, cacheRead: .57},
	"glm-5.4":                  {input: 8, output: 28, cacheRead: 2},
	"glm-4.7-flashx":           {input: .5, output: 3, cacheRead: .1},
	"kimi-k2":                  {input: 4, output: 16, cacheRead: 1},
	"kimi-k2-thinking":         {input: 4, output: 16, cacheRead: 1},
	"kimi-k2.6":                {input: 6.5, output: 27, cacheRead: 1.1},
	"kimi-for-coding":          {input: 6.5, output: 27, cacheRead: 1.1}, // Existing K2.6 proxy-billing alias.
	"kimi-k2.7-code":           {input: 6.5, output: 27, cacheRead: 1.3},
	"kimi-k2.7-code-highspeed": {input: 13, output: 54, cacheRead: 2.6},
	"kimi-k3":                  {input: 20, output: 100, cacheRead: 2, cacheWrite: 20, cacheWrite1h: 40},
	"kimi-k3.1-pro":            {input: 13, output: 68, cacheRead: 1.3, cacheWrite: 13, cacheWrite1h: 26},
	"kimi-k3.1-pro-highspeed":  {input: 26, output: 136, cacheRead: 1.3, cacheWrite: 26, cacheWrite1h: 52},
	"minimax-m3":               {input: 2.1, output: 8.4, cacheRead: .42, threshold: 512000, inputAbove: 4.2, outputAbove: 16.8, cacheReadAbove: .84, priority: 1.5},
	"minimax-m3.1-flash":       {input: 1, output: 4, cacheRead: .1},
	"minimax-m4":               {input: 5, output: 20, cacheRead: .3},
	"qwen3-embedding-8b":       {input: .28},
	"qwen3-embedding-4b":       {input: .14},
	"qwen3-embedding-0.6b":     {input: .07},
	"qwen3-reranker-8b":        {input: .28},
	"qwen3-reranker-4b":        {input: .14},
	"qwen3-reranker-0.6b":      {input: .07},
	"doubao-embedding-vision":  {input: .7, imageInput: 1.8},
}

var domesticModelDateSuffix = regexp.MustCompile(`-\d{4}(?:\d{2})?(?:\d{2})?$`)

func domesticBalancePricing(model string) (domesticBalanceCard, bool) {
	name := strings.ToLower(strings.TrimSpace(model))
	name = lastSegment(name)
	switch name {
	case "k3", "k3-256k":
		name = "kimi-k3"
	case "kimi-for-coding-highspeed":
		name = "kimi-k2.7-code-highspeed"
	case "glm-5.3-flashx-legal":
		name = "glm-5.3-flashx"
	default:
		if id := kimiK31APIModelID(name); id != "" {
			name = id
		}
	}
	if p, ok := domesticBalanceCards[name]; ok {
		return p, true
	}
	p, ok := domesticBalanceCards[domesticModelDateSuffix.ReplaceAllString(name, "")]
	return p, ok
}

func (card domesticBalanceCard) apply(p *ModelPricing) *ModelPricing {
	out := *p
	set := func(field string, target *float64, price float64) {
		if !p.priceOverrides.fields[field] {
			*target = price / 1e6
		}
	}
	set("input_cost_per_token", &out.InputPricePerToken, card.input)
	set("output_cost_per_token", &out.OutputPricePerToken, card.output)
	set("cache_read_input_token_cost", &out.CacheReadPricePerToken, card.cacheRead)
	set("cache_creation_input_token_cost", &out.CacheCreationPricePerToken, card.cacheWrite)
	set("cache_creation_input_token_cost", &out.CacheCreation5mPrice, card.cacheWrite)
	set("cache_creation_input_token_cost_above_1hr", &out.CacheCreation1hPrice, card.cacheWrite1h)
	set("input_cost_per_image_token", &out.ImageInputPricePerToken, card.imageInput)
	set("cache_read_input_image_token_cost", &out.ImageCacheReadPricePerToken, 0)
	set("output_cost_per_image_token", &out.ImageOutputPricePerToken, 0)
	out.SupportsCacheBreakdown = out.CacheCreation1hPrice > out.CacheCreation5mPrice
	// Explicit operator context rules, including a zero threshold, take precedence.
	if !p.priceOverrides.fields["long_context_input_token_threshold"] &&
		!p.priceOverrides.fields["long_context_input_cost_multiplier"] &&
		!p.priceOverrides.fields["long_context_output_cost_multiplier"] {
		out.LongContextInputThreshold = card.threshold
		out.LongContextThresholdInclusive = card.threshold > 0 && card.threshold != 512000
		out.LongContextInputMultiplier, out.LongContextOutputMultiplier = 0, 0
		out.LongContextCacheReadMultiplier = nil
		if card.threshold > 0 {
			out.LongContextInputMultiplier = card.inputAbove / card.input
			out.LongContextOutputMultiplier = card.outputAbove / card.output
			cacheMultiplier := card.cacheReadAbove / card.cacheRead
			out.LongContextCacheReadMultiplier = &cacheMultiplier
		}
	}
	// Do not retain a USD service-tier card alongside CNY standard rates.
	set("input_cost_per_token_priority", &out.InputPricePerTokenPriority, card.input*card.priority)
	set("output_cost_per_token_priority", &out.OutputPricePerTokenPriority, card.output*card.priority)
	set("cache_read_input_token_cost_priority", &out.CacheReadPricePerTokenPriority, card.cacheRead*card.priority)
	set("cache_creation_input_token_cost_priority", &out.CacheCreationPricePerTokenPriority, card.cacheWrite*card.priority)
	return &out
}

func applyDomesticBalancePricing(model string, pricing *ModelPricing) *ModelPricing {
	if card, ok := domesticBalancePricing(model); ok {
		return card.apply(pricing)
	}
	return pricing
}

// The available-channel/export fallback reads the raw catalog instead of the
// billing resolver. Keep those displayed token prices in the same denomination.
func domesticBalanceDisplayCatalog(model string, raw *LiteLLMModelPricing) *LiteLLMModelPricing {
	if raw != nil && raw.aliasTarget != "" {
		model = raw.aliasTarget
	}
	card, ok := domesticBalancePricing(model)
	if !ok || raw == nil || raw.TokenPricingAbsent {
		return raw
	}
	p := card.apply(&ModelPricing{
		priceOverrides:     raw.priceOverrides,
		InputPricePerToken: raw.InputCostPerToken, OutputPricePerToken: raw.OutputCostPerToken,
		CacheReadPricePerToken:     raw.CacheReadInputTokenCost,
		CacheCreationPricePerToken: raw.CacheCreationInputTokenCost,
		CacheCreation1hPrice:       raw.CacheCreationInputTokenCostAbove1hr,
		ImageInputPricePerToken:    raw.InputCostPerImageToken,
		ImageOutputPricePerToken:   raw.OutputCostPerImageToken,
	})
	out := *raw
	out.InputCostPerToken, out.OutputCostPerToken = p.InputPricePerToken, p.OutputPricePerToken
	out.CacheReadInputTokenCost = p.CacheReadPricePerToken
	out.CacheCreationInputTokenCost = p.CacheCreationPricePerToken
	out.CacheCreationInputTokenCostAbove1hr = p.CacheCreation1hPrice
	out.InputCostPerImageToken, out.OutputCostPerImageToken = p.ImageInputPricePerToken, p.ImageOutputPricePerToken
	return &out
}
