package configeditor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Guliveer/twitch-miner-go/internal/config"
	"gopkg.in/yaml.v3"
)

func (s *Server) readDocument() (map[string]any, error) {
	data, err := os.ReadFile(s.configDir)
	if os.IsNotExist(err) {
		return map[string]any{"accounts": []any{}}, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := config.ParseAccountDocument(data); err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid configuration document")
	}
	return doc, nil
}

func accountMetadata(name string, cfg map[string]any) accountMeta {
	meta := accountMeta{Name: name, Enabled: cfg["enabled"] != false}
	if streamers, ok := cfg["streamers"].([]any); ok {
		meta.StreamerCount = len(streamers)
	}
	if cw, ok := cfg["category_watcher"].(map[string]any); ok {
		meta.HasCategoryWatcher = cw["enabled"] == true
	}
	if tw, ok := cfg["team_watcher"].(map[string]any); ok {
		meta.HasTeamWatcher = tw["enabled"] == true
	}
	if followers, ok := cfg["followers"].(map[string]any); ok {
		meta.HasFollowers = followers["enabled"] == true
	}
	if notifications, ok := cfg["notifications"].(map[string]any); ok {
		for provider := range secretFields {
			if settings, ok := notifications[provider].(map[string]any); ok && settings["enabled"] == true {
				meta.HasNotifications = true
				break
			}
		}
	}
	return meta
}

func (s *Server) writeDocument(doc map[string]any) error {
	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("cannot encode configuration document")
	}
	if _, err := config.ParseAccountDocument(data); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(s.configDir), ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.configDir)
}

func (s *Server) deleteDocumentAccount(name string) error {
	doc, err := s.readDocument()
	if err != nil {
		return err
	}
	accounts := doc["accounts"].([]any)
	for i, raw := range accounts {
		if strings.EqualFold(fmt.Sprint(raw.(map[string]any)["username"]), name) {
			doc["accounts"] = append(accounts[:i], accounts[i+1:]...)
			return s.writeDocument(doc)
		}
	}
	return os.ErrNotExist
}
