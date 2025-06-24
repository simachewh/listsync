package spotifyclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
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

func TestMain(m *testing.M) {
	_ = godotenv.Load("../.env") // ← for integration tests
	os.Exit(m.Run())
}

func TestCallbackHandler_SetsAuthCodeFromQueryParam(t *testing.T) {
	Store.AuthCode = ""
	Store.Token = nil
	auth := &fakeCodeExchanger{token: &oauth2.Token{AccessToken: testAccessToken}, err: nil}

	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != SuccessRedirectUrl {
		t.Errorf("Expected location header %s, got %s", SuccessRedirectUrl, locationHeader)
	}

	if Store.AuthCode != testAuthCode {
		t.Errorf("Expected store.AuthCode to be set")
	}
}

func TestCallbackHandler_ExchangeCodeForToken(t *testing.T) {
	// Arrange
	auth := &fakeCodeExchanger{
		token: &oauth2.Token{AccessToken: testAccessToken}, err: nil,
	}

	Store.AuthCode = ""
	Store.Token = nil
	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if Store.AuthCode != testAuthCode {
		t.Errorf("Expected store.AuthCode to be set")
	}

	if Store.Token == nil {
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
	Store.AuthCode = ""
	Store.Token = nil
	w, _ := setupCallbackTestWith(testAuthCode, auth)

	if w.Code != http.StatusFound {
		t.Errorf("Expected HTTP status code %d, got %d", http.StatusFound, w.Code)
	}

	if Store.Token != nil {
		t.Errorf("Expected store.Token to be unset, got %+v", string(Store.Token.AccessToken))
	}

	locationHeader := w.Header().Get("Location")
	if locationHeader != FailureRedirectUrl {
		t.Errorf("Expected location header %s, got %s", FailureRedirectUrl, locationHeader)
	}
}

func TestCallbackHandler_MissingCodeReturnsBadRequest(t *testing.T) {
	Store.AuthCode = ""
	auth := &fakeCodeExchanger{token: &oauth2.Token{AccessToken: testAccessToken}, err: nil}

	w, _ := setupCallbackTestWith("", auth)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status code %d, want %d", w.Code, http.StatusBadRequest)
	}

	if Store.AuthCode != "" {
		t.Errorf("got store.AuthCode %v, want empty string", Store.AuthCode)
	}
}

func setupCallbackTestWith(code string, auth *fakeCodeExchanger) (*httptest.ResponseRecorder, *gin.Engine) {
	gin.SetMode(gin.TestMode)

	service := &AuthService{
		Store:         Store,
		CodeExchanger: auth,
	}

	router := gin.New()
	router.GET("/callback", service.HandleCallback())
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/callback?code=%s", code), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w, router
}
