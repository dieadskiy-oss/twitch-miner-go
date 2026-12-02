package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const DefaultConfigFile = "config.yaml"

var accountNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]*$`)

// ResolveConfigPath honors an explicit path, then CONFIG_PATH, then the new
// document if present. Existing directory installations keep working.
func ResolveConfigPath(path string) string {
	if path != "" {
		return path
	}
	if path = os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}
	if _, err := os.Stat(DefaultConfigFile); err == nil || !os.IsNotExist(err) {
		return DefaultConfigFile
	}
	return DefaultConfigDir
}

// IsConfigFile also recognizes a not-yet-created YAML document for the editor.
func IsConfigFile(path string) bool {
	if info, err := os.Stat(path); err == nil {
		return !info.IsDir()
	}
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yaml" || ext == ".yml"
}

// ParseAccountDocument validates the whole set before a caller changes running
// miners or persists an editor operation. Empty accounts intentionally means idle.
func ParseAccountDocument(data []byte) ([]*AccountConfig, error) {
	if err := ValidateNoInlineSecretsYAML(data); err != nil {
		return nil, err
	}
	var document struct {
		Accounts []*AccountConfig `yaml:"accounts"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("invalid config document")
	}
	if document.Accounts == nil {
		return nil, fmt.Errorf("config document must contain an accounts list (use accounts: [] for idle mode)")
	}
	seen := make(map[string]bool)
	configs := make([]*AccountConfig, 0, len(document.Accounts))
	for i, cfg := range document.Accounts {
		if cfg == nil || !accountNamePattern.MatchString(cfg.Username) {
			return nil, fmt.Errorf("accounts[%d]: valid username is required", i)
		}
		cfg.Username = strings.ToLower(cfg.Username)
		if seen[cfg.Username] {
			return nil, fmt.Errorf("accounts[%d]: duplicate account username", i)
		}
		seen[cfg.Username] = true
		if isOwnerAccount(cfg.Username) && os.Getenv("RUN_OWNER_ACCOUNTS") != "true" {
			continue
		}
		applyDefaults(cfg)
		applyEnvOverrides(cfg)
		if err := Validate(cfg); err != nil {
			return nil, err
		}
		configs = append(configs, cfg)
	}
	return configs, nil
}
