package configeditor

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestDocumentEditorCRUD(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	initial := []byte("accounts:\n  - username: alice\n    followers: {enabled: true}\n")
	if err := os.WriteFile(path, initial, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := NewServer(path)
	for _, tc := range []struct {
		method, path string
		body         any
		status       int
	}{
		{"GET", "/api/accounts", nil, http.StatusOK},
		{"GET", "/api/accounts/alice", nil, http.StatusOK},
		{"POST", "/api/accounts", map[string]any{"name": "bob", "config": map[string]any{"followers": map[string]any{"enabled": true}}}, http.StatusCreated},
		{"PUT", "/api/accounts/alice", map[string]any{"config": map[string]any{"streamers": []any{map[string]any{"username": "channel"}}}}, http.StatusOK},
		{"DELETE", "/api/accounts/bob", nil, http.StatusOK},
	} {
		rr := apiRequest(t, srv, tc.method, tc.path, tc.body)
		if rr.Code != tc.status {
			t.Fatalf("%s %s: got %d: %s", tc.method, tc.path, rr.Code, rr.Body.String())
		}
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(data, []byte("channel")) || bytes.Contains(data, []byte("bob")) {
		t.Fatalf("unexpected document: %s, %v", data, err)
	}
}

func TestEditorRejectsNewSecrets(t *testing.T) {
	for _, singleFile := range []bool{false, true} {
		root := t.TempDir()
		if singleFile {
			root = filepath.Join(root, "config.yaml")
			if err := os.WriteFile(root, []byte("accounts: []\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		rr := apiRequest(t, NewServer(root), "POST", "/api/accounts", map[string]any{
			"name": "alice",
			"config": map[string]any{
				"followers":     map[string]any{"enabled": true},
				"notifications": map[string]any{"telegram": map[string]any{"token": "private-test-value"}},
			},
		})
		if rr.Code != http.StatusUnprocessableEntity {
			t.Fatalf("singleFile=%v: got %d: %s", singleFile, rr.Code, rr.Body.String())
		}
		if bytes.Contains(rr.Body.Bytes(), []byte("private-test-value")) {
			t.Fatal("error exposed secret")
		}
	}
}

func TestDocumentEditorMetadataAndCreation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	srv := NewServer(path)
	body := map[string]any{
		"name": "alice",
		"config": map[string]any{
			"streamers": []any{map[string]any{"username": "channel"}},
			"followers": map[string]any{"enabled": true},
		},
	}
	rr := apiRequest(t, srv, "POST", "/api/accounts", body)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create missing document: %d: %s", rr.Code, rr.Body.String())
	}
	accounts := srv.listAccounts()
	if len(accounts) != 1 || accounts[0].StreamerCount != 1 || !accounts[0].HasFollowers {
		t.Fatalf("incorrect list metadata: %+v", accounts)
	}
}

func TestCreateCannotOverwriteLegacySecretBearingFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "alice.yaml")
	original := []byte("followers: {enabled: true}\nnotifications:\n  telegram: {token: protected-test-value}\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	response := apiRequest(t, NewServer(root), "POST", "/api/accounts", map[string]any{
		"name": "alice", "config": map[string]any{"followers": map[string]any{"enabled": true}},
	})
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if response.Code < 400 || !bytes.Equal(current, original) {
		t.Fatal("create must refuse an existing legacy file without rewriting it")
	}
}
