package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAllAccountConfigsSingleFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := "accounts:\n  - username: Alice\n    streamers:\n      - username: channel\n  - username: bob\n    followers:\n      enabled: true\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgs, err := LoadAllAccountConfigs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfgs) != 2 || cfgs[0].Username != "alice" || cfgs[1].Username != "bob" {
		t.Fatalf("unexpected accounts: %+v", cfgs)
	}
	if cfgs[0].MaxWatchStreams == nil {
		t.Fatal("defaults not applied")
	}
}

func TestSingleFileRejectsInvalidAccountSet(t *testing.T) {
	for _, body := range []string{
		"accounts:\n  - username: alice\n    followers: {enabled: true}\n  - username: ALICE\n    followers: {enabled: true}\n",
		"accounts:\n  - username: ../escape\n    followers: {enabled: true}\n",
		"accounts:\n  - followers: {enabled: true}\n",
		"accounts:\n  - username: alice\n    max_watch_streams: -1\n",
	} {
		t.Run(body, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadAllAccountConfigs(path); err == nil {
				t.Fatal("expected invalid document to fail")
			}
		})
	}
}

func TestSingleFileEnvironmentOnlyCredentials(t *testing.T) {
	t.Setenv("TELEGRAM_TOKEN_ALICE", "env-only-token")
	t.Setenv("TELEGRAM_CHAT_ID_ALICE", "123")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("accounts:\n  - username: alice\n    followers: {enabled: true}\n    notifications:\n      telegram: {enabled: true}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgs, err := LoadAllAccountConfigs(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfgs[0].Notifications.Telegram.Token != "env-only-token" {
		t.Fatal("per-account environment not applied")
	}
	blob, err := AccountConfigToJSON(cfgs[0])
	if err != nil || strings.Contains(blob, "env-only-token") {
		t.Fatal("environment credential serialized", err)
	}
}
