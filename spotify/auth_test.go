package spotify

import (
	"os"
	"strings"
	"testing"

	spotifyauth "github.com/zmb3/spotify/v2/auth"
)

func TestLoadConfigFromEnv(t *testing.T) {
	os.Setenv("SPOTIFY_CLIENT_ID", "test-client-id")
	os.Setenv("SPOTIFY_SECRET", "test-client-secret")
	os.Setenv("SPOTIFY_REDIRECT_URI", "http://localhost:8080/callback")

	cfg := LoadConfigFromEnv()
	if cfg.ClientID != "test-client-id" {
		t.Errorf("Expected ClientID to be 'test-client-id', got '%s'", cfg.ClientID)
	}
	if cfg.ClientSecret != "test-client-secret" {
		t.Errorf("Expected ClientSecret to be 'test-client-secret', got '%s'", cfg.ClientSecret)
	}
	if cfg.RedirectURI != "http://localhost:8080/callback" {
		t.Errorf("Expected RedirectURI to be 'http://localhost:8080/callback', got '%s'", cfg.RedirectURI)
	}
}

func TestGenerateAuthURL(t *testing.T) {
	cfg := SpotifyConfig{
		ClientID:     "fake-client-id",
		ClientSecret: "fake-client-secret",
		RedirectURI:  "http://localhost:8080/callback",
	}
	authenticator := NewAuthenticator(cfg)
	authURL := GenerateAuthURL(authenticator, "fake-state")
	if !strings.Contains(authURL, spotifyauth.AuthURL) {
		t.Errorf("Expected URL to contain spotify authorize endpoint, got '%s'", authURL)
	}
	if !strings.Contains(authURL, "fake-state") {
		t.Errorf("Expected authURL to contain 'fake-state', got '%s'", authURL)
	}
}
