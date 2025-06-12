package spotifyclient_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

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
