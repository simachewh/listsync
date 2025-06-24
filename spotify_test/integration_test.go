package spotifyclient_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"

	"listsync/spotifyclient"
	"listsync/spotifyclient/authz"
	"listsync/spotifyclient/config"
)

func TestCallbackHandler_ExchangesCodeForToken(t *testing.T) {
	t.Skip()
	_ = godotenv.Load("../.env")
	exchanger := authz.SpotifyTokenExchanger{}

	authUrl := spotifyclient.GenerateAuthURLWith("fake_state")
	fmt.Printf("Follow this url and authorize this app. Press ENTER after you have authorized the app... %s\n", authUrl)
	_, err := fmt.Scanln()
	if err != nil {
		fmt.Println("Failed to read input.")
	}

	gin.SetMode(gin.TestMode)

	service := spotifyclient.AuthService{
		Store:         spotifyclient.Store,
		CodeExchanger: exchanger,
	}

	router := gin.New()
	router.GET("/callback", service.HandleCallback())

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/callback?code=PASTE-YOUR-CODE-HERE"), nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusFound {
		t.Errorf("Expected status code %d, got %d", http.StatusFound, resp.Code)
	}
	if spotifyclient.Store.Token == nil {
		t.Errorf("Expected token to be stored")
	}
}

func TestFetchUserPlaylists(t *testing.T) {
	appConfig := config.Load()

	token, err := spotifyclient.LoadTokenFromFile(appConfig.TokenFilePath)
	if err != nil {
		t.Skipf("No token found: %v", err)
	}
	spotifyclient.Store.Token = token

	if spotifyclient.Store.Token == nil {
		t.Fatalf("Can't find Token. Expected token to be stored")
	}

	auth := spotifyauth.New(spotifyauth.WithRedirectURL(appConfig.RedirectUri), spotifyauth.WithScopes(spotifyauth.ScopeUserReadPrivate))
	httpClient := auth.Client(context.Background(), spotifyclient.Store.Token)
	client := spotify.New(httpClient)

	playlists, err := spotifyclient.FetchUserPlaylists(client)

	if err != nil {
		t.Fatalf("Failed to fetch playlists: %v", err)
	}
	if playlists == nil {
		t.Fatalf("No playlists found")
	}
	for _, playlist := range playlists {
		t.Logf("Found playlist: %s", playlist.Name)
	}
}
