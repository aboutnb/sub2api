package config

type OpenAICodexTicketConfig struct {
	Enabled                      bool     `mapstructure:"enabled"`
	TargetLength                 int      `mapstructure:"target_length"`
	TTLSeconds                   int      `mapstructure:"ttl_seconds"`
	RefreshBeforeSeconds         int      `mapstructure:"refresh_before_seconds"`
	HarvestProxyURL              string   `mapstructure:"harvest_proxy_url"`
	HarvestProbeIntervalSeconds  int      `mapstructure:"harvest_probe_interval_seconds"`
	HarvestCooldownSeconds       int      `mapstructure:"harvest_cooldown_seconds"`
	MaxProbesPerRound            int      `mapstructure:"max_probes_per_round"`
	HarvestAttemptTimeoutSeconds int      `mapstructure:"harvest_attempt_timeout_seconds"`
	FailClosed                   bool     `mapstructure:"fail_closed"`
	Models                       []string `mapstructure:"models"`
}
