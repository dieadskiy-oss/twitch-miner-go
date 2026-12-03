package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Guliveer/twitch-miner-go/internal/constants"
	"gopkg.in/yaml.v3"
)

func TestApplyDefaultsSetsMaxWatchStreams(t *testing.T) {
	cfg := &AccountConfig{}

	applyDefaults(cfg)

	if cfg.MaxWatchStreams == nil || *cfg.MaxWatchStreams != constants.MaxWatchStreams {
		t.Fatalf("expected default max_watch_streams to be %d, got %v", constants.MaxWatchStreams, cfg.MaxWatchStreams)
	}
}

func TestValidateRejectsInvalidMaxWatchStreams(t *testing.T) {
	neg := -1
	cfg := &AccountConfig{
		Username:        "tester",
		MaxWatchStreams: &neg,
		Streamers: []StreamerConfig{
			{Username: "example"},
		},
	}

	if err := Validate(cfg); err == nil {
		t.Fatal("expected validation error for max_watch_streams < 0")
	}
}

func TestValidateAllowsZeroMaxWatchStreams(t *testing.T) {
	zero := 0
	cfg := &AccountConfig{
		Username:        "tester",
		MaxWatchStreams: &zero,
		Streamers: []StreamerConfig{
			{Username: "example"},
		},
	}

	if err := Validate(cfg); err != nil {
		t.Fatalf("expected no error for max_watch_streams = 0, got %v", err)
	}
}

func TestValidateBadgeWatcherRequiresBadgesPriority(t *testing.T) {
	cfg := &AccountConfig{
		Username:     "tester",
		Priority:     []string{"DROPS", "ORDER"},
		BadgeWatcher: BadgeWatcherConfig{Enabled: true, StreamerLimit: 1},
	}
	if err := Validate(cfg); err == nil || !strings.Contains(err.Error(), "BADGES") {
		t.Fatalf("expected missing BADGES priority error, got %v", err)
	}
	cfg.Priority = []string{"BADGES", "DROPS", "ORDER"}
	if err := Validate(cfg); err != nil {
		t.Fatalf("expected badge watcher config to be valid, got %v", err)
	}
}

func TestLoadAllAccountConfigsReportsEmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := LoadAllAccountConfigs(dir)
	if !errors.Is(err, ErrNoUsableAccounts) {
		t.Fatalf("expected ErrNoUsableAccounts, got %v", err)
	}
}

func TestLoadAllAccountConfigsReportsOwnerAccountsSkipped(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ownerAccounts[0]+".yaml")
	if err := os.WriteFile(path, []byte("enabled: true\n"), 0o600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	_, err := LoadAllAccountConfigs(dir)
	if !errors.Is(err, ErrNoUsableAccounts) {
		t.Fatalf("expected ErrNoUsableAccounts, got %v", err)
	}
	// The operator must be able to tell this apart from an empty directory.
	if !strings.Contains(err.Error(), "RUN_OWNER_ACCOUNTS") {
		t.Fatalf("expected the error to name the opt-in variable, got %q", err)
	}

	t.Setenv("RUN_OWNER_ACCOUNTS", "true")
	cfgs, err := LoadAllAccountConfigs(dir)
	if err != nil {
		t.Fatalf("expected owner accounts to load with the opt-in set, got %v", err)
	}
	if len(cfgs) != 1 {
		t.Fatalf("expected 1 config, got %d", len(cfgs))
	}
}

func TestLoadAccountConfigRejectsInlineSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alice.yaml")
	content := `streamers:
  - username: channel
notifications:
  telegram:
    enabled: true
    token: "must-not-appear-in-error"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := LoadAccountConfig(path)
	if err == nil {
		t.Fatal("expected inline notification credentials to be rejected")
	}
	if strings.Contains(err.Error(), "must-not-appear-in-error") {
		t.Fatal("error must not include the secret value")
	}
	if !strings.Contains(err.Error(), "notifications.telegram.token") {
		t.Fatalf("expected actionable secret field path, got %q", err)
	}
}

func TestAccountConfigFromJSONRejectsInlineSecrets(t *testing.T) {
	_, err := AccountConfigFromJSON("alice", `{
		"streamers": [{"username": "channel"}],
		"notifications": {
			"telegram": {
				"enabled": true,
				"token": "must-not-appear-in-error"
			}
		}
	}`)
	if err == nil {
		t.Fatal("expected inline notification credentials to be rejected")
	}
	if strings.Contains(err.Error(), "must-not-appear-in-error") {
		t.Fatal("error must not include the secret value")
	}
	if !strings.Contains(err.Error(), "notifications.telegram.token") {
		t.Fatalf("expected actionable secret field path, got %q", err)
	}
}

func TestAccountConfigToJSONNeverSerializesSecrets(t *testing.T) {
	cfg := &AccountConfig{
		Username: "alice",
		Notifications: NotificationsConfig{
			Telegram: &TelegramConfig{Token: "private-token", ChatID: "private-chat"},
			Discord:  &DiscordConfig{WebhookURL: "https://example.invalid/private"},
		},
		Auth: AuthConfig{AuthToken: "private-auth", Password: "private-password"},
	}

	encoded, err := AccountConfigToJSON(cfg)
	if err != nil {
		t.Fatalf("serialize config: %v", err)
	}
	for _, secret := range []string{
		"private-token",
		"private-chat",
		"example.invalid/private",
		"private-auth",
		"private-password",
	} {
		if strings.Contains(encoded, secret) {
			t.Fatalf("serialized JSON exposed secret %q: %s", secret, encoded)
		}
	}
}

func TestAccountMarshallingNeverExposesAuthenticatedProxy(t *testing.T) {
	cfg := &AccountConfig{Username: "alice", Proxy: "http://private-user:private-pass@localhost:9000"}
	for _, marshal := range []func(any) ([]byte, error){json.Marshal, yaml.Marshal} {
		data, err := marshal(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "private-pass") || strings.Contains(string(data), "private-user") {
			t.Fatal("authenticated proxy exposed by serialization")
		}
	}
}
