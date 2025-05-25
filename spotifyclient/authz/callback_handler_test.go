package spotify

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"listsync/spotifyclient"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeCodeExchanger struct {
	token *oauth2.Token
	err   error
}

func (f fakeCodeExchanger) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return f.token, f.err
}

func TestCallbackHandler_RedirectsWitCode(t *testing.T) {
	// arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallback)
	spotifyclient.Store.AuthCode = ""

	req := httptest.NewRequest(http.MethodGet, "/callback?code=auth1234", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != "/authzsuccess" {
		t.Errorf("Expected location header %s, got %s", "/authzsuccess", locationHeader)
	}

	if spotifyclient.Store.AuthCode != "auth1234" {
		t.Errorf("Expected store.AuthCode to be set")
	}
}

func TestCallbackHandler_ExchangeCodeForToken(t *testing.T) {
	// Arrange
	auth := &fakeCodeExchanger{
		token: &oauth2.Token{AccessToken: "mock-access-token"}, err: nil,
	}
	spotifyclient.Store.AuthCode = ""
	spotifyclient.Store.Token = nil

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallbackWith(auth))

	req := httptest.NewRequest(http.MethodGet, "/callback?code=auth1234", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if spotifyclient.Store.AuthCode != "auth1234" {
		t.Errorf("Expected store.AuthCode to be set")
	}

	if spotifyclient.Store.Token == nil {
		t.Errorf("Expected store.Token to be set")
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != "/authzsuccess" {
		t.Errorf("Expected location header %s, got %s", "/authzsuccess", locationHeader)
	}

}

func TestCallbackHandler_ExchangeFailsRedirectsToAuthzFailed(t *testing.T) {
	auth := &fakeCodeExchanger{
		token: nil,
		err:   errors.New("mock token exchange error"),
	}
	spotifyclient.Store.AuthCode = ""
	spotifyclient.Store.Token = nil

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallbackWith(auth))

	req := httptest.NewRequest(http.MethodGet, "/callback?code=auth1234", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if spotifyclient.Store.Token != nil {
		t.Errorf("Expected store.Token to be unset, got %+v", string(spotifyclient.Store.Token.AccessToken))
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != "/authzfailed" {
		t.Errorf("Expected location header %s, got %s", "/authzfailed", locationHeader)
	}
}

func TestCallbackHandler_MissingCodeReturnsBadRequest(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallback)
	spotifyclient.Store.AuthCode = ""

	req := httptest.NewRequest(http.MethodGet, "/callback?code=", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status code %d, want %d", w.Code, http.StatusBadRequest)
	}

	if spotifyclient.Store.AuthCode != "" {
		t.Errorf("got store.AuthCode %v, want empty string", spotifyclient.Store.AuthCode)
	}
}
