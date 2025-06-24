package spotifyclient

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	zmb3auth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"

	"listsync/spotifyclient/config"
)

var Store = &TokenStore{}

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type TokenStore struct {
	AuthCode string
	Token    *oauth2.Token
}

type CodeExchanger interface {
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
}

type AuthService struct {
	Store         *TokenStore
	CodeExchanger CodeExchanger
}

func NewAuthService(store *TokenStore, exchanger CodeExchanger) *AuthService {
	return &AuthService{
		Store:         store,
		CodeExchanger: exchanger,
	}
}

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

func StartAuthFlow() string {
	state, err := generateState()
	if err != nil {
		fmt.Println(fmt.Errorf("error generating state: %v", err))
	}
	return GenerateAuthURLWith(state)
}

func generateState() (string, error) {
	const size = 16
	b := make([]byte, size)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	state := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b)
	return state, nil
}
