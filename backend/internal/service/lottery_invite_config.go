package service

import (
	"encoding/json"
	"net/netip"
	"slices"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

type LotteryInviteConfig struct {
	RewardTo           string   `json:"reward_to"`
	Tickets            int64    `json:"tickets"`
	DailyLimit         int      `json:"daily_limit"`
	IPDailyLimit       int      `json:"ip_daily_limit"`
	BlockedIPs         []string `json:"blocked_ips,omitempty"`
	BlockedCountries   []string `json:"blocked_countries,omitempty"`
	DenyUnknownCountry bool     `json:"deny_unknown_country"`
}

func lotteryPublicPool(v *LotteryPoolView) {
	if v.InviteConfig != nil {
		v.InviteConfig.BlockedIPs = nil
		v.InviteConfig.BlockedCountries = nil
	}
}

func lotteryInviteMode(mode string) bool {
	return mode == "invite_visit" || mode == "invite_signup" || mode == "invite_recharge"
}

func lotteryPoolInviteConfig(p *dbent.LotteryPool) LotteryInviteConfig {
	config := LotteryInviteConfig{RewardTo: "inviter", Tickets: 1, DailyLimit: 10, IPDailyLimit: 1, DenyUnknownCountry: true}
	if p.InviteConfig != nil {
		b, _ := json.Marshal(p.InviteConfig)
		_ = json.Unmarshal(b, &config)
	}
	return config
}

func lotteryVisitAllowed(config LotteryInviteConfig, address, country string) bool {
	ip, err := netip.ParseAddr(address)
	if err != nil || ip.Zone() != "" {
		return false
	}
	ip = ip.Unmap()
	for _, raw := range config.BlockedIPs {
		if blocked, err := netip.ParseAddr(raw); err == nil && blocked.Unmap() == ip {
			return false
		}
		if prefix, err := netip.ParsePrefix(raw); err == nil && prefix.Contains(ip) {
			return false
		}
	}
	if country == "" && config.DenyUnknownCountry {
		return false
	}
	return !slices.Contains(config.BlockedCountries, country)
}
