package spotifyclient

import (
	"fmt"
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
	clientId := os.Getenv("SPOTIFY_CLIENT_ID")
	fmt.Println(fmt.Sprintf("ClientID %s", clientId))
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	fmt.Println(fmt.Sprintf("ClientSecret %s", "REDUCTED"))
	redirectURI := os.Getenv("SPOTIFY_REDIRECT_URI")
	fmt.Println(fmt.Sprintf("RedirectURI %s", redirectURI))
	return Config{
		ClientID:     clientId,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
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

func GenerateAuthURLWith(state string) string {
	authenticator := NewAuthenticator()
	return authenticator.AuthURL(state)
}
