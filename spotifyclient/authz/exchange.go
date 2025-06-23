package authz

import (
	"context"

	"golang.org/x/oauth2"

	"listsync/spotifyclient"
)

type SpotifyTokenExchanger struct{}

func (e SpotifyTokenExchanger) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	if code == "" {
		code = spotifyclient.Store.AuthCode
	}
	auth := spotifyclient.NewAuthenticator()
	return auth.Exchange(ctx, code)
}

func NewSpotifyTokenExchanger() SpotifyTokenExchanger {
	return SpotifyTokenExchanger{}
}
