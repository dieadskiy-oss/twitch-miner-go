package config

import (
	"encoding/json"
	"net/url"
)

// Proxy credentials are runtime-only even when a config is sent directly by
// an API instead of through AccountConfigToJSON.
func (cfg AccountConfig) withoutProxyCredentials() AccountConfig {
	if proxy, err := url.Parse(cfg.Proxy); err != nil || proxy.User != nil {
		cfg.Proxy = ""
	}
	return cfg
}

func (cfg AccountConfig) MarshalJSON() ([]byte, error) {
	type plain AccountConfig
	return json.Marshal(plain(cfg.withoutProxyCredentials()))
}

func (cfg AccountConfig) MarshalYAML() (any, error) {
	type plain AccountConfig
	return plain(cfg.withoutProxyCredentials()), nil
}
