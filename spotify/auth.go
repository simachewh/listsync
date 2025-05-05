package spotify

import (
	spotifyAuth "github.com/zmb3/spotify/v2/auth"
	"os"
)

type SpotifyConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

func LoadConfigFromEnv() SpotifyConfig {
	return SpotifyConfig{
		ClientID:     os.Getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret: os.Getenv("SPOTIFY_SECRET"),
		RedirectURI:  os.Getenv("SPOTIFY_REDIRECT_URI"),
	}
}

func NewAuthenticator(cfg SpotifyConfig) *spotifyAuth.Authenticator {
	return spotifyAuth.New(
		spotifyAuth.WithClientID(cfg.ClientID),
		spotifyAuth.WithClientSecret(cfg.ClientSecret),
		spotifyAuth.WithRedirectURL(cfg.RedirectURI),
		spotifyAuth.WithScopes(
			spotifyAuth.ScopePlaylistReadPrivate,
			spotifyAuth.ScopePlaylistReadCollaborative),
	)
}

func GenerateAuthURL(authenticator *spotifyAuth.Authenticator, state string) string {
	return authenticator.AuthURL(state)
}
