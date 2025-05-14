package spotify

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCallbackHandler_RedirectsWitCode(t *testing.T) {
	// arrange
	req := httptest.NewRequest(http.MethodGet, "/callback?code=auth1234", nil)
	w := httptest.NewRecorder()

	// Act
	CallbackHandler(w, req)

	// Assert
	resp := w.Result()
	if resp.StatusCode != http.StatusFound {
		t.Errorf("got status code %d, want %d", resp.StatusCode, http.StatusFound)
	}
	location := resp.Header.Get("Location")
	if location == "" {
		t.Errorf("Expected a Location header to be set")
	}
}

func TestCallbackHandler_MissingCodeReturnsBadRequest(t *testing.T) {
	// Arrange
	req := httptest.NewRequest(http.MethodGet, "/callback?code=", nil)
	w := httptest.NewRecorder()

	// Act
	CallbackHandler(w, req)

	// Assert
	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("got status code %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "missing authorization code") {
		t.Errorf("got body %q, want %q", string(body), "missing authorization code")
	}
}
