package authz

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"listsync/spotifyclient"
)

const (
	testAuthCode    = "auth-1234"
	testAccessToken = "fake-token"
)

type fakeCodeExchanger struct {
	token *oauth2.Token
	err   error
}

func (f fakeCodeExchanger) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return f.token, f.err
}

func TestCallbackHandler_SetsAuthCodeFromQueryParam(t *testing.T) {
	spotifyclient.Store.AuthCode = ""
	spotifyclient.Store.Token = nil
	auth := &fakeCodeExchanger{token: &oauth2.Token{AccessToken: testAccessToken}, err: nil}

	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != SuccessRedirectUrl {
		t.Errorf("Expected location header %s, got %s", SuccessRedirectUrl, locationHeader)
	}

	if spotifyclient.Store.AuthCode != testAuthCode {
		t.Errorf("Expected store.AuthCode to be set")
	}
}

func TestCallbackHandler_ExchangeCodeForToken(t *testing.T) {
	// Arrange
	auth := &fakeCodeExchanger{
		token: &oauth2.Token{AccessToken: testAccessToken}, err: nil,
	}

	spotifyclient.Store.AuthCode = ""
	spotifyclient.Store.Token = nil
	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if spotifyclient.Store.AuthCode != testAuthCode {
		t.Errorf("Expected store.AuthCode to be set")
	}

	if spotifyclient.Store.Token == nil {
		t.Errorf("Expected store.Token to be set")
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != SuccessRedirectUrl {
		t.Errorf("Expected location header %s, got %s", SuccessRedirectUrl, locationHeader)
	}

}

func TestCallbackHandler_ExchangeFailsRedirectsToAuthzFailed(t *testing.T) {
	auth := &fakeCodeExchanger{
		token: nil,
		err:   errors.New("mock token exchange error"),
	}
	spotifyclient.Store.AuthCode = ""
	spotifyclient.Store.Token = nil
	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if spotifyclient.Store.Token != nil {
		t.Errorf("Expected store.Token to be unset, got %+v", string(spotifyclient.Store.Token.AccessToken))
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != FailureRedirectUrl {
		t.Errorf("Expected location header %s, got %s", FailureRedirectUrl, locationHeader)
	}
}

func TestCallbackHandler_MissingCodeReturnsBadRequest(t *testing.T) {
	spotifyclient.Store.AuthCode = ""
	auth := &fakeCodeExchanger{token: &oauth2.Token{AccessToken: testAccessToken}, err: nil}

	w, _ := setupCallbackTestWith("", auth)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status code %d, want %d", w.Code, http.StatusBadRequest)
	}

	if spotifyclient.Store.AuthCode != "" {
		t.Errorf("got store.AuthCode %v, want empty string", spotifyclient.Store.AuthCode)
	}
}

func setupCallbackTestWith(code string, auth *fakeCodeExchanger) (*httptest.ResponseRecorder, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallbackWith(auth))
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/callback?code=%s", code), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w, router
}
