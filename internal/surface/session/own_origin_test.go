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
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"ghu_testtoken123456","token_type":"bearer"}`))
	}))
	defer gh.Close()

	srv, err := New(Config{
		Repos:        []string{"org/repo"},
		Origins:      []string{"https://pages.example.org"},
		OwnOrigin:    "https://relay.example.org",
		ClientID:     "Iv1.test",
		ClientSecret: "secret",
		GitHubWeb:    gh.URL,
		HTTPClient:   gh.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	pageURL := "https://pages.example.org/org/repo/brief/"
	state := "nonce123." + base64.RawURLEncoding.EncodeToString([]byte(pageURL))

	// 1. Canonical Host header works and advertises OwnOrigin.
	for _, host := range []string{"relay.example.org", "evil.example.net"} {
		cbReq := httptest.NewRequest(http.MethodGet, CallbackPath+"?state="+url.QueryEscape(state)+"&code=abc1234567", nil)
		cbReq.Host = host
		cbRec := httptest.NewRecorder()
		srv.ServeHTTP(cbRec, cbReq)
		if cbRec.Code != http.StatusSeeOther {
			t.Fatalf("/auth/callback host=%s status = %d; want 303 (body: %s)", host, cbRec.Code, cbRec.Body.String())
		}
		loc, err := url.Parse(cbRec.Header().Get("Location"))
		if err != nil {
			t.Fatalf("parse Location: %v", err)
		}
		if got := loc.Query().Get("relay"); got != "https://relay.example.org" {
			t.Fatalf("host=%s redirect relay param = %q; want https://relay.example.org", host, got)
		}
	}

	// 2. /auth/token refuses a redirect_uri matching a spoofed Host header.
	spoofBody, _ := json.Marshal(map[string]string{
		"code":          "abc1234567",
		"code_verifier": "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG",
		"redirect_uri":  "https://evil.example.net" + CallbackPath,
	})
	tokReq := httptest.NewRequest(http.MethodPost, "/auth/token", bytes.NewReader(spoofBody))
	tokReq.Host = "evil.example.net"
	tokReq.Header.Set("Origin", "https://pages.example.org")
	tokReq.Header.Set("Content-Type", "application/json")
	tokRec := httptest.NewRecorder()
	srv.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusBadRequest {
		t.Fatalf("/auth/token spoofed redirect_uri status = %d; want 400 (body: %s)", tokRec.Code, tokRec.Body.String())
	}

	// 3. /auth/token accepts the canonical OwnOrigin redirect_uri.
	okBody, _ := json.Marshal(map[string]string{
		"code":          "abc1234567",
		"code_verifier": "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG",
		"redirect_uri":  "https://relay.example.org" + CallbackPath,
	})
	okReq := httptest.NewRequest(http.MethodPost, "/auth/token", bytes.NewReader(okBody))
	okReq.Host = "relay.example.org"
	okReq.Header.Set("Origin", "https://pages.example.org")
	okReq.Header.Set("Content-Type", "application/json")
	okRec := httptest.NewRecorder()
	srv.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("/auth/token canonical redirect_uri status = %d; want 200 (body: %s)", okRec.Code, okRec.Body.String())
	}
}
