package spotify

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleSuccess_Returns200(t *testing.T) {
	gin.SetMode(gin.TestMode) // avoids noisy output

	router := gin.New()
	router.GET("/authzsuccess", HandleAuthzSuccess)

	req := httptest.NewRequest(http.MethodGet, "/authzsuccess", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}
