package spotify

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallbackHandler_RedirectsWitCode(t *testing.T) {
	// arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallback)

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
}

func TestCallbackHandler_MissingCodeReturnsBadRequest(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", HandleCallback)

	req := httptest.NewRequest(http.MethodGet, "/callback?code=", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got status code %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCallbackHandler_ExchangeCodeForToken(t *testing.T) {
	// Arrange
	router := gin.New()
	router.GET("/callback", HandleCallback)

}
