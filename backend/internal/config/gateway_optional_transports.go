package config

type GatewayPrismBrowserConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	BaseURL string `mapstructure:"base_url"`
	APIKey  string `mapstructure:"api_key"`
}

type GatewayOpenAIWSSmartProtocolConfig struct {
	Enabled              bool   `mapstructure:"enabled"`
	Mode                 string `mapstructure:"mode"`
	LargeOutputThreshold int    `mapstructure:"large_output_threshold"`
	LongContextBytes     int    `mapstructure:"long_context_bytes"`
}
