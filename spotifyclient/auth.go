package spotifyclient

import (
	zmb3auth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"

	"listsync/spotifyclient/config"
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

func NewAuthenticator() *zmb3auth.Authenticator {
	appConfig := config.Load()
	return zmb3auth.New(
		zmb3auth.WithClientID(appConfig.ClientId),
		zmb3auth.WithClientSecret(appConfig.ClientSecret),
		zmb3auth.WithRedirectURL(appConfig.RedirectUri),
		zmb3auth.WithScopes(
			zmb3auth.ScopePlaylistReadPrivate,
			zmb3auth.ScopePlaylistReadCollaborative),
	)
}

func GenerateAuthURLWith(state string) string {
	authenticator := NewAuthenticator()
	return authenticator.AuthURL(state)
}
