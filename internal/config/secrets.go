package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"gopkg.in/yaml.v3"
)

var inlineSecretPaths = []string{
	"auth_token",
	"password",
	"refresh_token",
	"auth.auth_token",
	"auth.password",
	"notifications.telegram.token",
	"notifications.telegram.chat_id",
	"notifications.discord.webhook_url",
	"notifications.webhook.endpoint",
	"notifications.matrix.homeserver",
	"notifications.matrix.room_id",
	"notifications.matrix.access_token",
	"notifications.pushover.api_token",
	"notifications.pushover.user_key",
	"notifications.gotify.url",
	"notifications.gotify.token",
}

// ValidateNoInlineSecrets rejects credential values embedded in decoded
// configuration data. Error messages identify field paths, never values.
func ValidateNoInlineSecrets(value any) error {
	var walk func(any, []string) error
	walk = func(node any, path []string) error {
		switch typed := node.(type) {
		case map[string]any:
			for key, child := range typed {
				childPath := appendPath(path, key)
				if strings.EqualFold(key, "proxy") {
					if raw, ok := child.(string); ok {
						if proxy, err := url.Parse(raw); err != nil || proxy.User != nil {
							return fmt.Errorf("inline proxy credentials are not allowed; move proxy to PROXY_<USERNAME> in .env")
						}
					}
				}
				if hasValue(child) && isInlineSecretPath(childPath) {
					return fmt.Errorf("inline secret setting %s is not allowed; move it to .env", strings.Join(childPath, "."))
				}
				if err := walk(child, childPath); err != nil {
					return err
				}
			}
		case map[any]any:
			for rawKey, child := range typed {
				key := fmt.Sprint(rawKey)
				childPath := appendPath(path, key)
				if hasValue(child) && isInlineSecretPath(childPath) {
					return fmt.Errorf("inline secret setting %s is not allowed; move it to .env", strings.Join(childPath, "."))
				}
				if err := walk(child, childPath); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range typed {
				if err := walk(child, path); err != nil {
					return err
				}
			}
		case []map[string]any:
			for _, child := range typed {
				if err := walk(child, path); err != nil {
					return err
				}
			}
		}
		return nil
	}

	return walk(value, nil)
}

// ValidateNoInlineSecretsYAML checks YAML input before typed decoding can
// silently discard unknown credential fields.
func ValidateNoInlineSecretsYAML(data []byte) error {
	var value any
	if err := yaml.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("invalid YAML configuration; check syntax without logging credential values")
	}
	return ValidateNoInlineSecrets(value)
}

// ValidateNoInlineSecretsJSON checks serialized account records before they
// are decoded into structs whose secret fields are intentionally excluded.
func ValidateNoInlineSecretsJSON(data []byte) error {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("invalid JSON configuration")
	}
	return ValidateNoInlineSecrets(value)
}

func appendPath(path []string, key string) []string {
	next := make([]string, len(path)+1)
	copy(next, path)
	next[len(path)] = strings.ToLower(key)
	return next
}

func isInlineSecretPath(path []string) bool {
	joined := strings.Join(path, ".")
	for _, secretPath := range inlineSecretPaths {
		if joined == secretPath || strings.HasSuffix(joined, "."+secretPath) {
			return true
		}
	}
	return false
}

func hasValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(typed) != ""
	default:
		return true
	}
}
