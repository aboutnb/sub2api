// Package priceaudit compares published token prices without changing billing.
package priceaudit

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
)

const MaxModels = 2000

type Prices struct {
	Input        *float64
	Output       *float64
	CacheRead    *float64
	CacheWrite   *float64
	CacheWrite1h *float64
}

// Lookup returns the site's global default, before channel/group/user multipliers.
type Lookup func(string) (Prices, bool)

type Difference struct {
	Field    string  `json:"field"`
	Default  float64 `json:"default"`
	Upstream float64 `json:"upstream"`
}

type ModelResult struct {
	Model       string       `json:"model"`
	Group       string       `json:"group"`
	Status      string       `json:"status"`
	Reason      string       `json:"reason,omitempty"`
	Differences []Difference `json:"differences"`
}

type Report struct {
	Status          string        `json:"status"`
	Currency        string        `json:"currency"`
	DefaultCurrency string        `json:"default_currency"`
	PriceUnit       string        `json:"price_unit"`
	Matched         int           `json:"matched"`
	Mismatched      int           `json:"mismatched"`
	Unknown         int           `json:"unknown"`
	Disabled        int           `json:"disabled"`
	Models          []ModelResult `json:"models"`
}

type document struct {
	Version string `json:"schema_version"`
	Success bool   `json:"success"`
	Data    struct {
		Currency string `json:"currency"`
		Unit     string `json:"price_unit"`
		Models   []struct {
			Name         string   `json:"model_name"`
			Group        string   `json:"group_name"`
			Unit         string   `json:"price_unit"`
			Enabled      *bool    `json:"enabled"`
			Input        *float64 `json:"input_price"`
			Output       *float64 `json:"output_price"`
			CacheRead    *float64 `json:"cache_input_price"`
			CacheWrite   *float64 `json:"cache_create_price"`
			CacheWrite1h *float64 `json:"cache_create_price_1h"`
		} `json:"models"`
	} `json:"data"`
}

// Compare normalizes token units only. Currency conversion requires an explicit
// exchange rate and is deliberately not inferred from a dollar sign or site name.
func Compare(raw []byte, defaultCurrency string, lookup Lookup) (*Report, error) {
	var d document
	if err := json.Unmarshal(raw, &d); err != nil || !d.Success || (d.Version != "1.0" && d.Version != "1.1") || len(d.Data.Models) > MaxModels || lookup == nil {
		return nil, errors.New("unsupported pricing document")
	}
	r := &Report{Status: "unknown", Currency: strings.ToUpper(strings.TrimSpace(d.Data.Currency)), DefaultCurrency: strings.ToUpper(strings.TrimSpace(defaultCurrency)), PriceUnit: "per_1m_tokens", Models: []ModelResult{}}
	seen := make(map[[2]string]bool)
	for _, m := range d.Data.Models {
		name, group := strings.TrimSpace(m.Name), strings.TrimSpace(m.Group)
		identity := [2]string{name, group}
		if name == "" || len(name) > 256 || len(group) > 256 || seen[identity] {
			return nil, errors.New("invalid or duplicate pricing model")
		}
		seen[identity] = true
		if m.Enabled != nil && !*m.Enabled {
			r.Disabled++
			continue
		}
		row := ModelResult{Model: name, Group: group, Status: "unknown", Differences: []Difference{}}
		unit := m.Unit
		if unit == "" {
			unit = d.Data.Unit
		}
		scale := unitScale(unit)
		base, found := lookup(name)
		switch {
		case m.Enabled == nil:
			row.Reason = "missing_enabled"
		case r.Currency == "" || r.Currency != r.DefaultCurrency:
			row.Reason = "currency_mismatch"
		case scale == 0:
			row.Reason = "unsupported_unit"
		case !found:
			row.Reason = "default_unavailable"
		default:
			fields := []struct {
				name            string
				upstream, local *float64
				required        bool
			}{
				{"input", m.Input, base.Input, true}, {"output", m.Output, base.Output, true},
				{"cache_read", m.CacheRead, base.CacheRead, false}, {"cache_write", m.CacheWrite, base.CacheWrite, false},
				{"cache_write_1h", m.CacheWrite1h, base.CacheWrite1h, false},
			}
			for _, f := range fields {
				if f.upstream == nil && f.local == nil && !f.required {
					continue
				}
				if f.upstream == nil || f.local == nil {
					row.Reason = "missing_price"
					continue
				}
				u, b := *f.upstream*scale, *f.local*1e6
				if !finitePrice(u) || !finitePrice(b) {
					row.Reason = "invalid_price"
					continue
				}
				// Relative tolerance only: an absolute floor would hide tiny nonzero fees.
				if math.Abs(u-b) > math.Max(math.Abs(u), math.Abs(b))*1e-9 {
					row.Differences = append(row.Differences, Difference{Field: f.name, Default: b, Upstream: u})
				}
			}
			if len(row.Differences) > 0 {
				row.Status = "mismatch"
			} else if row.Reason == "" {
				row.Status = "match"
			}
		}
		switch row.Status {
		case "match":
			r.Matched++
		case "mismatch":
			r.Mismatched++
		default:
			r.Unknown++
		}
		r.Models = append(r.Models, row)
	}
	if r.Mismatched > 0 {
		r.Status = "mismatch"
	} else if r.Unknown == 0 && r.Matched > 0 {
		r.Status = "match"
	}
	return r, nil
}

func unitScale(unit string) float64 {
	switch unit {
	case "per_token":
		return 1e6
	case "per_1k_tokens":
		return 1e3
	case "per_1m_tokens":
		return 1
	default:
		return 0
	}
}
func finitePrice(v float64) bool { return v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0) }
