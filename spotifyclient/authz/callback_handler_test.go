package spotify

import (
	"github.com/gin-gonic/gin"
	"listsync/spotifyclient"
	"net/http"
	"net/http/httptest"
	"testing"
)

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

func TestCallbackHandler_ExchangeCodeForToken(t *testing.T) {
	// Arrange
	router := gin.New()
	router.GET("/callback", HandleCallback)

}
