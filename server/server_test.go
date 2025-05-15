package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallbackRouteIsRegistered(t *testing.T) {
	r := SetupRoutes()

	req := httptest.NewRequest(http.MethodGet, "/callback?code=test1234", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code == http.StatusNotFound {
		t.Fatalf("Expected handler to be registered, got status %d", w.Result().StatusCode)
	}
}

func TestAuthzSuccessRouteIsRegistered(t *testing.T) {
	router := SetupRoutes()

	req := httptest.NewRequest(http.MethodGet, "/authzsuccess", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}
