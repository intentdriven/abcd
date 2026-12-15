package session

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestOwnOriginOverridesSpoofedHostInOAuthFlow(t *testing.T) {
	srv, err := New(Config{
		Repos:        []string{"org/repo"},
		Origins:      []string{"https://pages.example.org"},
		OwnOrigin:    "https://relay.example.org",
		ClientID:     "Iv1.test",
		ClientSecret: "secret",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	pageURL := "https://pages.example.org/org/repo/brief/"
	state := "nonce123." + base64.RawURLEncoding.EncodeToString([]byte(pageURL))

	// /auth/callback with a spoofed Host header must still advertise OwnOrigin.
	cbReq := httptest.NewRequest(http.MethodGet, CallbackPath+"?state="+url.QueryEscape(state)+"&code=abc1234567", nil)
	cbReq.Host = "evil.example.net"
	cbRec := httptest.NewRecorder()
	srv.ServeHTTP(cbRec, cbReq)
	if cbRec.Code != http.StatusSeeOther {
		t.Fatalf("/auth/callback status = %d; want 303 (body: %s)", cbRec.Code, cbRec.Body.String())
	}
	loc, err := url.Parse(cbRec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse Location: %v", err)
	}
	if got := loc.Query().Get("relay"); got != "https://relay.example.org" {
		t.Fatalf("redirect relay param = %q; want https://relay.example.org", got)
	}

	// /auth/token with a spoofed Host header and matching spoofed redirect_uri must be refused.
	body, _ := json.Marshal(map[string]string{
		"code":          "abc1234567",
		"code_verifier": "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG",
		"redirect_uri":  "https://evil.example.net" + CallbackPath,
	})
	tokReq := httptest.NewRequest(http.MethodPost, "/auth/token", bytes.NewReader(body))
	tokReq.Host = "evil.example.net"
	tokReq.Header.Set("Origin", "https://pages.example.org")
	tokReq.Header.Set("Content-Type", "application/json")
	tokRec := httptest.NewRecorder()
	srv.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusBadRequest {
		t.Fatalf("/auth/token status = %d; want 400 (body: %s)", tokRec.Code, tokRec.Body.String())
	}
}
