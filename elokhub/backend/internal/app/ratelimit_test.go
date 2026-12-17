package app

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A client must not be able to escape the login limiter by sending a
// different X-Forwarded-For header on every request when no trusted proxy
// is configured.
func TestLoginLimiterIgnoresSpoofedForwardedFor(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	got429 := false
	for i := 0; i < 8; i++ {
		req := httptest.NewRequest("POST", "/api/admin/login", bytes.NewBufferString(`{"passcode":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.%d", i+1))
		resp, err := fiberApp.Test(req, -1)
		if err != nil {
			t.Fatalf("login request %d failed: %v", i, err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			got429 = true
			break
		}
	}
	if !got429 {
		t.Fatal("expected login limiter to return 429 despite spoofed X-Forwarded-For headers")
	}
}
