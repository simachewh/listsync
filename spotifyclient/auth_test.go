package spotifyclient

import (
	"os"
	"strings"
	"testing"

	spotifyauth "github.com/zmb3/spotify/v2/auth"

	"listsync/spotifyclient/config"
)

func TestLoadConfigFromEnv(t *testing.T) {
	os.Setenv("SPOTIFY_CLIENT_ID", "test-client-id")
	os.Setenv("SPOTIFY_CLIENT_SECRET", "test-client-secret")
	os.Setenv("SPOTIFY_REDIRECT_URI", "http://localhost:8080/callback")

	appConfig := config.Load()
	if appConfig.ClientId != "test-client-id" {
		t.Errorf("Expected ClientID to be 'test-client-id', got '%s'", appConfig.ClientId)
	}
	if appConfig.ClientSecret != "test-client-secret" {
		t.Errorf("Expected ClientSecret to be 'test-client-secret', got '%s'", appConfig.ClientSecret)
	}
	if appConfig.RedirectUri != "http://localhost:8080/callback" {
		t.Errorf("Expected RedirectURI to be 'http://localhost:8080/callback', got '%s'", appConfig.RedirectUri)
	}
}

func TestGenerateAuthURL(t *testing.T) {
	authURL := GenerateAuthURLWith("fake-state")
	if !strings.Contains(authURL, spotifyauth.AuthURL) {
		t.Errorf("Expected URL to contain spotify authorize endpoint, got '%s'", authURL)
	}
	if !strings.Contains(authURL, "fake-state") {
		t.Errorf("Expected authURL to contain 'fake-state', got '%s'", authURL)
	}
}
