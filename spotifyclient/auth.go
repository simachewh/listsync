package spotifyclient

import (
	zmb3auth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"

	"os"
)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type TokenStore struct {
	AuthCode string
	Token    *oauth2.Token
}

var Store = &TokenStore{}

func LoadConfigFromEnv() Config {
	return Config{
		ClientID:     os.Getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret: os.Getenv("SPOTIFY_SECRET"),
		RedirectURI:  os.Getenv("SPOTIFY_REDIRECT_URI"),
	}
}

func NewAuthenticator() *zmb3auth.Authenticator {
	cfg := LoadConfigFromEnv()
	return zmb3auth.New(
		zmb3auth.WithClientID(cfg.ClientID),
		zmb3auth.WithClientSecret(cfg.ClientSecret),
		zmb3auth.WithRedirectURL(cfg.RedirectURI),
		zmb3auth.WithScopes(
			zmb3auth.ScopePlaylistReadPrivate,
			zmb3auth.ScopePlaylistReadCollaborative),
	)
}

func GenerateAuthURL(authenticator *zmb3auth.Authenticator, state string) string {
	return authenticator.AuthURL(state)
}
