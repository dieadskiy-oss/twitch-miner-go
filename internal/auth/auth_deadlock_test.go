package auth

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/logger"
	"github.com/Guliveer/twitch-miner-go/internal/runtimecfg"
)

type authDeadlockTransport struct {
	base      string
	transport http.RoundTripper
}

func (r authDeadlockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	target, err := url.Parse(r.base + req.URL.Path)
	if err != nil {
		return nil, err
	}
	target.RawQuery = req.URL.RawQuery
	clone.URL = target
	return r.transport.RoundTrip(clone)
}

func newAuthDeadlockTestAuthenticator(t *testing.T, server *httptest.Server, cookiePath string) *Authenticator {
	t.Helper()
	return &Authenticator{
		username:   "alice",
		cookieFile: cookiePath,
		cookieJar:  NewCookieJar(),
		runtime:    &runtimecfg.Twitch{ClientIDTV: "test-client"},
		httpClient: &http.Client{Timeout: 2 * time.Second, Transport: authDeadlockTransport{base: server.URL, transport: server.Client().Transport}},
		log:        &logger.Logger{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))},
	}
}

func TestLoginWithValidCachedTokenDoesNotDeadlock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/validate" {
			t.Errorf("unexpected validation endpoint %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if got := r.Header.Get("Authorization"); got != "OAuth fixture-access-token" {
			t.Errorf("unexpected authorization header %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"login":"alice","user_id":"42","client_id":"test-client"}`))
	}))
	defer server.Close()

	cookiePath := filepath.Join(t.TempDir(), "alice.json")
	jar := NewCookieJar()
	jar.Set("auth-token", "fixture-access-token")
	if err := jar.Save(cookiePath); err != nil {
		t.Fatal(err)
	}
	a := newAuthDeadlockTestAuthenticator(t, server, cookiePath)
	a.cookieJar = jar

	done := make(chan error, 1)
	go func() {
		done <- a.Login(context.Background())
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Login returned an error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Login deadlocked while validating a valid cached token")
	}
	if a.UserID() != "42" {
		t.Fatalf("validated user ID was not stored: %q", a.UserID())
	}
}

func TestRefreshTokenDoesNotDeadlockWhileValidatingNewToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"refreshed-access-token","refresh_token":"refreshed-refresh-token"}`))
		case "/oauth2/validate":
			_, _ = w.Write([]byte(`{"login":"alice","user_id":"42","client_id":"test-client"}`))
		default:
			t.Errorf("unexpected authorization endpoint %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cookiePath := filepath.Join(t.TempDir(), "alice.json")
	jar := NewCookieJar()
	jar.Set("refresh-token", "fixture-refresh-token")
	if err := jar.Save(cookiePath); err != nil {
		t.Fatal(err)
	}
	a := newAuthDeadlockTestAuthenticator(t, server, cookiePath)
	a.cookieJar = jar

	done := make(chan error, 1)
	go func() {
		done <- a.RefreshToken(context.Background())
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RefreshToken returned an error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("RefreshToken deadlocked while validating the refreshed token")
	}
	if a.AuthToken() != "refreshed-access-token" || a.UserID() != "42" {
		t.Fatal("refreshed token identity was not stored")
	}
}

