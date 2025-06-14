package spotifyclient_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/zmb3/spotify/v2"
	spotifyauth "github.com/zmb3/spotify/v2/auth"
	"golang.org/x/oauth2"

	"listsync/spotifyclient"
	"listsync/spotifyclient/authz"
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
	router := gin.New()
	router.GET("/callback", authz.HandleCallbackWith(exchanger))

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
	cfg := spotifyclient.LoadConfigFromEnv()
	// todo : automate or take this to a fixture
	spotifyclient.Store.Token = &oauth2.Token{
		AccessToken:  "BQAvj2CVGp65bZKztqOmV7sytwekn2HuF1vWbTlFAapU3x_5C7h-ag2OLL30mgCsZ8pbXq3iPFsESNLAr82pAx5ELLbHD_qUgOfoQ-X1Hk_shFieDtHGHq9FmgDgBMSqi2cuiC2JIiIFei3yK-LNpHgkSuPE3ZSmdRLlRptZPV9W4ktKmPYlDTIpyt2OvpdUHyfgC1_jOtF9_C8bTKkSkkryQpo9QZf5RSRqKqdv",
		TokenType:    "Bearer",
		RefreshToken: "AQD7H21qLIDxvfE7PoplpvrJRCuOrXngMZrd7gcT3nVuiZRyXYxxEtZK2sCRBWK-4orugJghX0cJEerKwl-2V1vORZ0Yx2Pjba-aUvoTO0Vho3yuunZrtJYqxFrgrJLGKs4",
		Expiry:       time.Unix(1749910207, 0),
	}

	if spotifyclient.Store.Token == nil {
		t.Fatalf("Can't find Token. Expected token to be stored")
	}

	auth := spotifyauth.New(spotifyauth.WithRedirectURL(cfg.RedirectURI), spotifyauth.WithScopes(spotifyauth.ScopeUserReadPrivate))
	httpClient := auth.Client(context.Background(), spotifyclient.Store.Token)
	client := spotify.New(httpClient)

	playlists, err := spotifyclient.FetchUserPlaylists(client)

	if err != nil {
		t.Fatalf("Failed to fetch playlists: %v", err)
	}
	if playlists == nil {
		t.Fatalf("No playlists found")
	}
}
