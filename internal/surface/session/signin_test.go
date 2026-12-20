package session

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/intentdriven/abcd/internal/core/session"
)

// deviceCode is the device code the fake GitHub hands out: it must never
// reach a browser.
const deviceCode = "3584d83530557fdd1f46af8289938c8ef79f9dc5"

// clock is a settable time for the relay's device sign-in.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

// deviceFixture is a relay set up for a local session: it serves its own
// page and holds the GitHub App's client id and no secret, so it offers the
// device flow.
func deviceFixture(t *testing.T, mod func(*Config)) (*fixture, *clock) {
	t.Helper()
	clk := &clock{now: time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC)}
	f := newFixture(t, func(c *Config) {
		c.ClientSecret = ""
		c.ServePage = true
		c.Now = clk.Now
		if mod != nil {
			mod(c)
		}
	})
	return f, clk
}

func decode(t *testing.T, body string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("not JSON: %v: %s", err, body)
	}
	return m
}

// TestVerifyTakesOnlyAGitHubAppUserToken: nobody pastes a token. The relay
// takes only a GitHub App user access token, whose prefix GitHub documents as
// ghu_, and refuses any other before GitHub is asked (adr-2610161400542916).
func TestVerifyTakesOnlyAGitHubAppUserToken(t *testing.T) {
	gh := &fakeGitHub{}
	ghSrv := httptest.NewServer(gh.handler())
	t.Cleanup(ghSrv.Close)
	srv := newFixture(t, nil)
	v := GitHub{API: ghSrv.URL, Client: ghSrv.Client()}
	for _, token := range []string{"ghp_personal", "github_pat_11AAAA", "gho_oauthapp", "ghs_installation", "ada", "ghu_ada\r\nX: y", "ghu_a da", "ghu_ada\x00", "ghu_adé"} {
		if _, _, err := v.Verify(context.Background(), token, "acme/brief"); !errors.Is(err, core.ErrVerifyRefusedLocally) {
			t.Errorf("%q: err = %v, want a refusal before GitHub is asked", token, err)
		}
	}
	gh.mu.Lock()
	asked := len(gh.users)
	gh.mu.Unlock()
	if asked != 0 {
		t.Fatalf("GitHub was asked about %d tokens that are not a GitHub App's", asked)
	}
	login, push, err := v.Verify(context.Background(), "ghu_ada", "acme/brief")
	if err != nil || login != "ada" || !push {
		t.Fatalf("a GitHub App user token: %q %v %v", login, push, err)
	}

	// Over the wire, too: a pasted personal access token is refused.
	c := srv.dial(t, origin)
	c.sendJSON(map[string]string{"type": "verify", "token": "ghp_personal", "repo": "acme/brief"})
	if e, _ := c.until("error"); e["code"] != "verify-failed" {
		t.Fatalf("verify with a personal access token: %v, want verify-failed", e)
	}
}

// trailing is a GitHub whose answers on one path carry tail after them, so a
// test can follow an answer with whitespace or with content.
type trailing struct {
	h    http.Handler
	path string
	mu   sync.Mutex
	tail string
}

func (tr *trailing) set(tail string) {
	tr.mu.Lock()
	tr.tail = tail
	tr.mu.Unlock()
}

func (tr *trailing) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tr.h.ServeHTTP(w, r)
	if r.URL.Path != tr.path {
		return
	}
	tr.mu.Lock()
	tail := tr.tail
	tr.mu.Unlock()
	_, _ = io.WriteString(w, tail)
}

// TestVerifyTellsARefusalFromAnAnswerNeverGiven: GitHub refusing the token (a
// 401, or a 403 that is no rate limit) or a token that is not an app's user
// token is a refusal; a server error, a 429, a 403 carrying retry-after or
// x-ratelimit-remaining: 0, or a failed connection is an answer not given,
// which the relay does not count against the address asking.
func TestVerifyTellsARefusalFromAnAnswerNeverGiven(t *testing.T) {
	status, header := 0, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if header != "" {
			k, v, _ := strings.Cut(header, "=")
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	v := GitHub{API: srv.URL, Client: srv.Client()}
	for _, tc := range []struct {
		token       string
		status      int
		header      string
		unavailable bool
	}{
		{"ghu_x", http.StatusUnauthorized, "", false},
		{"gho_x", http.StatusOK, "", false},
		{"ghu_x", http.StatusForbidden, "", false},
		{"ghu_x", http.StatusForbidden, "Retry-After=30", true},
		{"ghu_x", http.StatusForbidden, "X-RateLimit-Remaining=0", true},
		{"ghu_x", http.StatusForbidden, "X-RateLimit-Remaining=12", false},
		{"ghu_x", http.StatusTooManyRequests, "", true},
		{"ghu_x", http.StatusInternalServerError, "", true},
		{"ghu_x", http.StatusBadGateway, "", true},
	} {
		status, header = tc.status, tc.header
		_, _, err := v.Verify(context.Background(), tc.token, "acme/brief")
		if !errors.Is(err, errVerify) || errors.Is(err, core.ErrVerifyUnavailable) != tc.unavailable {
			t.Errorf("%s answered %d: err = %v, want unavailable=%v", tc.token, tc.status, err, tc.unavailable)
		}
	}
	srv.Close()
	if _, _, err := v.Verify(context.Background(), "ghu_x", "acme/brief"); !errors.Is(err, core.ErrVerifyUnavailable) {
		t.Errorf("a failed connection: err = %v, want unavailable", err)
	}
}

// TestVerifyRefusesAnAnswerWithContentAfterIt: GitHub's answer about a token
// followed by a stray '}' is an answer the relay could not read, so the token
// is not accepted; followed by whitespace it is read.
func TestVerifyRefusesAnAnswerWithContentAfterIt(t *testing.T) {
	for _, path := range []string{"/user", "/repos/acme/brief"} {
		tr := &trailing{h: (&fakeGitHub{}).handler(), path: path}
		ghSrv := httptest.NewServer(tr)
		t.Cleanup(ghSrv.Close)
		v := GitHub{API: ghSrv.URL, Client: ghSrv.Client()}
		tr.set("\n\t ")
		if login, push, err := v.Verify(context.Background(), "ghu_ada", "acme/brief"); err != nil || login != "ada" || !push {
			t.Fatalf("%s followed by whitespace: %q %v %v, want it read", path, login, push, err)
		}
		tr.set("}")
		if login, push, err := v.Verify(context.Background(), "ghu_ada", "acme/brief"); !errors.Is(err, errVerify) || push {
			t.Errorf("%s followed by a stray '}': %q %v %v, want errVerify", path, login, push, err)
		}
	}
}

// TestADevicePollWithContentAfterItsBodyIsRefused: a poll whose body is one
// object followed by a stray '}' or ']', or by a second object, is refused as a
// bad request before GitHub is asked; the same poll followed by a newline asks.
func TestADevicePollWithContentAfterItsBodyIsRefused(t *testing.T) {
	f, clk := deviceFixture(t, nil)
	f.github.deviceAnswers = []map[string]any{{"error": "authorization_pending"}}
	resp, body := post(t, f.http.URL+"/auth/device", origin, `{}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("start: %d %s", resp.StatusCode, body)
	}
	handle, _ := decode(t, body)["handle"].(string)
	polls := func() int {
		f.github.mu.Lock()
		defer f.github.mu.Unlock()
		return len(f.github.devicePolls)
	}
	clk.add(5 * time.Second)
	poll := `{"handle":"` + handle + `"}`
	for _, tail := range []string{`}`, `]`, "\n" + poll} {
		if resp, body := post(t, f.http.URL+"/auth/device/token", origin, poll+tail); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "bad-request") {
			t.Errorf("a poll followed by %q: %d %s, want 400 bad-request", tail, resp.StatusCode, body)
		}
	}
	if n := polls(); n != 0 {
		t.Fatalf("GitHub was asked %d times for polls the relay should refuse", n)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, poll+"\n"); resp.StatusCode != http.StatusOK || decode(t, body)["error"] != "authorization_pending" || polls() != 1 {
		t.Fatalf("a poll followed by a newline: %d %s (%d asked), want it asked once", resp.StatusCode, body, polls())
	}
}

// TestADevicePollWhoseAnswerHasContentAfterItKeepsTheSignIn: GitHub's answer to
// a poll followed by a stray '}' is an answer the relay could not read: no
// token is handed over, the poll answers exchange-failed, and the sign-in
// stays, so the next poll, its answer followed by whitespace, takes the token.
func TestADevicePollWhoseAnswerHasContentAfterItKeepsTheSignIn(t *testing.T) {
	gh := &fakeGitHub{deviceAnswers: []map[string]any{{"access_token": "ghu_ada", "token_type": "bearer", "scope": ""}}}
	tr := &trailing{h: gh.handler(), path: "/login/oauth/access_token", tail: "}"}
	ghSrv := httptest.NewServer(tr)
	t.Cleanup(ghSrv.Close)
	f, clk := deviceFixture(t, func(c *Config) {
		c.GitHubWeb, c.GitHubAPI, c.HTTPClient = ghSrv.URL, ghSrv.URL, ghSrv.Client()
	})
	resp, body := post(t, f.http.URL+"/auth/device", origin, `{}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("start: %d %s", resp.StatusCode, body)
	}
	poll := `{"handle":"` + decode(t, body)["handle"].(string) + `"}`
	clk.add(5 * time.Second)
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, poll); resp.StatusCode != http.StatusBadGateway || strings.Contains(body, "ghu_") {
		t.Fatalf("an answer followed by a stray '}': %d %s, want 502 and no token", resp.StatusCode, body)
	}
	tr.set("\n\t ")
	clk.add(5 * time.Second)
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, poll); resp.StatusCode != http.StatusOK || decode(t, body)["access_token"] != "ghu_ada" {
		t.Fatalf("the next poll, its answer followed by whitespace: %d %s, want the token", resp.StatusCode, body)
	}
}

// TestConfigNamesTheFlow: a relay with the app's secret offers the web flow,
// a local session (its own page, the client id alone) the device flow, and
// one with neither nothing. A relay that serves no page offers no device
// flow: without the secret it offers no sign-in at all.
func TestConfigNamesTheFlow(t *testing.T) {
	get := func(f *fixture) map[string]any {
		resp, err := http.Get(f.http.URL + "/config")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return decode(t, string(data))
	}
	if m := get(newFixture(t, nil)); m["flow"] != "web" || m["sign_in"] != true {
		t.Errorf("with a secret: %v, want the web flow", m)
	}
	f, _ := deviceFixture(t, nil)
	if m := get(f); m["flow"] != "device" || m["sign_in"] != true || m["app_type"] != "github-app" {
		t.Errorf("with a client id alone: %v, want the device flow", m)
	}
	if m := get(newFixture(t, func(c *Config) { c.ClientID, c.ClientSecret = "", "" })); m["sign_in"] != false {
		t.Errorf("with neither: %v, want no sign-in", m)
	}
	cloud := newFixture(t, func(c *Config) { c.ClientSecret = "" })
	if m := get(cloud); m["sign_in"] != false || m["flow"] == "device" {
		t.Errorf("a relay serving no page, with no secret: %v, want sign-in off and no device flow", m)
	}
	if resp, body := post(t, cloud.http.URL+"/auth/device", origin, `{}`); resp.StatusCode != http.StatusServiceUnavailable || len(cloud.github.deviceStarts) != 0 {
		t.Errorf("a relay serving no page started a device sign-in: %d %s", resp.StatusCode, body)
	}
}

// TestDeviceSignInKeepsTheDeviceCodeOnTheRelay walks a device sign-in: the
// relay asks GitHub for a device code and keeps it, the page gets a handle
// and the user code, and the relay polls GitHub no faster than its interval,
// slowing on slow_down, until the person confirms.
func TestDeviceSignInKeepsTheDeviceCodeOnTheRelay(t *testing.T) {
	f, clk := deviceFixture(t, nil)
	f.github.deviceAnswers = []map[string]any{
		{"error": "authorization_pending"},
		{"error": "slow_down", "interval": 10},
		{"access_token": "ghu_ada", "token_type": "bearer", "scope": ""},
	}
	resp, body := post(t, f.http.URL+"/auth/device", origin, `{}`)
	if resp.StatusCode != http.StatusOK || strings.Contains(body, deviceCode) {
		t.Fatalf("start: %d %s, want a handle and never the device code", resp.StatusCode, body)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != origin {
		t.Fatalf("CORS origin = %q", resp.Header.Get("Access-Control-Allow-Origin"))
	}
	m := decode(t, body)
	handle, _ := m["handle"].(string)
	if len(handle) != 22 || m["user_code"] != "WDJB-MJHT" || m["verification_uri"] != f.srv.cfg.GitHubWeb+"/login/device" {
		t.Fatalf("start = %v", m)
	}
	f.github.mu.Lock()
	start := f.github.deviceStarts[0]
	f.github.mu.Unlock()
	if start.Get("client_id") != "Iv1.testclientid" || start.Has("client_secret") {
		t.Fatalf("GitHub received %v, want the client id and no secret", start)
	}

	poll := func() map[string]any {
		t.Helper()
		_, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handle+`"}`)
		return decode(t, body)
	}
	polls := func() int {
		f.github.mu.Lock()
		defer f.github.mu.Unlock()
		return len(f.github.devicePolls)
	}
	// Too soon: the relay answers pending without asking GitHub.
	if got := poll(); got["error"] != "authorization_pending" || polls() != 0 {
		t.Fatalf("an early poll: %v, %d asked; want pending and GitHub not asked", got, polls())
	}
	clk.add(5 * time.Second)
	if got := poll(); got["error"] != "authorization_pending" || polls() != 1 {
		t.Fatalf("first poll: %v (%d asked)", got, polls())
	}
	f.github.mu.Lock()
	sent := f.github.devicePolls[0]
	f.github.mu.Unlock()
	if sent.Get("device_code") != deviceCode || sent.Get("client_id") != "Iv1.testclientid" || sent.Has("client_secret") {
		t.Fatalf("the poll sent %v", sent)
	}
	clk.add(5 * time.Second)
	if got := poll(); got["error"] != "slow_down" || polls() != 2 {
		t.Fatalf("second poll: %v (%d asked)", got, polls())
	}
	// Slowed to GitHub's new interval of ten seconds.
	clk.add(5 * time.Second)
	if got := poll(); got["error"] != "authorization_pending" || polls() != 2 {
		t.Fatalf("a poll inside the slowed interval: %v (%d asked)", got, polls())
	}
	clk.add(5 * time.Second)
	if got := poll(); got["access_token"] != "ghu_ada" || polls() != 3 {
		t.Fatalf("the confirmed poll: %v (%d asked)", got, polls())
	}
	// Done: the handle is gone.
	clk.add(10 * time.Second)
	if got := poll(); got["error"] != "expired_token" || polls() != 3 {
		t.Fatalf("a poll after the token: %v (%d asked)", got, polls())
	}
}

// TestDeviceSignInRefusals: the device routes check the page's origin, are
// offered only by a relay without a secret, count against the per-address
// exchange limit, refuse an unknown handle, and drop a sign-in GitHub ends.
func TestDeviceSignInRefusals(t *testing.T) {
	f, clk := deviceFixture(t, nil)
	if resp, body := post(t, f.http.URL+"/auth/device", "https://evil.example", `{}`); resp.StatusCode != http.StatusForbidden || strings.Contains(body, "handle") {
		t.Errorf("a foreign origin: %d %s", resp.StatusCode, body)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/token", "https://evil.example", `{"handle":"AAAAAAAAAAAAAAAAAAAAAA"}`); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a foreign origin's poll: %d %s", resp.StatusCode, body)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"AAAAAAAAAAAAAAAAAAAAAA"}`); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "expired_token") {
		t.Errorf("an unknown handle: %d %s", resp.StatusCode, body)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"../x"}`); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("a malformed handle: %d %s", resp.StatusCode, body)
	}
	web := newFixture(t, nil)
	if resp, body := post(t, web.http.URL+"/auth/device", origin, `{}`); resp.StatusCode != http.StatusServiceUnavailable || len(web.github.deviceStarts) != 0 {
		t.Errorf("a relay with a secret: %d %s, want the device flow not offered", resp.StatusCode, body)
	}

	// GitHub ending the sign-in drops it.
	f.github.deviceAnswers = []map[string]any{{"error": "access_denied"}}
	_, body := post(t, f.http.URL+"/auth/device", origin, `{}`)
	handle, _ := decode(t, body)["handle"].(string)
	clk.add(5 * time.Second)
	if resp, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handle+`"}`); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "access_denied") {
		t.Errorf("a denied sign-in: %d %s", resp.StatusCode, body)
	}
	if _, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handle+`"}`); !strings.Contains(body, "expired_token") {
		t.Errorf("the denied sign-in was kept: %s", body)
	}

	// A device code that expires is dropped without asking GitHub.
	f.github.deviceAnswers = []map[string]any{{"error": "authorization_pending"}}
	_, body = post(t, f.http.URL+"/auth/device", origin, `{}`)
	handle, _ = decode(t, body)["handle"].(string)
	clk.add(16 * time.Minute)
	f.github.mu.Lock()
	before := len(f.github.devicePolls)
	f.github.mu.Unlock()
	if _, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handle+`"}`); !strings.Contains(body, "expired_token") {
		t.Errorf("an expired device code: %s", body)
	}
	f.github.mu.Lock()
	after := len(f.github.devicePolls)
	f.github.mu.Unlock()
	if after != before {
		t.Error("GitHub was asked about an expired device code")
	}

	// Starting a device sign-in counts against the exchange limit, ten in
	// ten minutes per address: the starts above are past the window now.
	// Each is ended (denied) before the next, so the cap on sign-ins one
	// address holds at once is not what refuses.
	f.github.deviceAnswers = []map[string]any{{"error": "access_denied"}}
	for i := 0; i < 10; i++ {
		resp, body := post(t, f.http.URL+"/auth/device", origin, `{}`)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d %s", i+1, resp.StatusCode, body)
		}
		handle, _ := decode(t, body)["handle"].(string)
		clk.add(5 * time.Second)
		if _, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handle+`"}`); !strings.Contains(body, "access_denied") {
			t.Fatalf("ending start %d: %s", i+1, body)
		}
	}
	if resp, body := post(t, f.http.URL+"/auth/device", origin, `{}`); resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Errorf("the eleventh start: %d %s, want 429", resp.StatusCode, body)
	}
}

// TestDeviceSignInsAreBounded: at most maxDeviceLogins wait at once, from
// however many addresses.
func TestDeviceSignInsAreBounded(t *testing.T) {
	f, _ := deviceFixture(t, func(c *Config) { c.BehindProxy = true })
	start := func(addr string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device", strings.NewReader(`{}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-For", addr)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	for i := 0; i < maxDeviceLogins; i++ {
		if resp := start("198.51.100." + itoa(i%200+1)); resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d", i+1, resp.StatusCode)
		}
	}
	if resp := start("203.0.113.9"); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("one past the bound: %d, want 503", resp.StatusCode)
	}
}

// TestDeviceSignInsAreBoundedPerAddress: one address holds at most
// maxDeviceLoginsPerAddr sign-ins at once, fewer than the exchange limit lets
// it start, so a few addresses cannot take every place maxDeviceLogins
// allows. Another address is not held up, and a place is freed when a
// sign-in ends.
func TestDeviceSignInsAreBoundedPerAddress(t *testing.T) {
	if maxDeviceLoginsPerAddr >= 10 || maxDeviceLoginsPerAddr*4 > maxDeviceLogins {
		t.Fatalf("maxDeviceLoginsPerAddr = %d: want it under the exchange limit and well under maxDeviceLogins", maxDeviceLoginsPerAddr)
	}
	f, clk := deviceFixture(t, func(c *Config) { c.BehindProxy = true })
	start := func(addr string) (*http.Response, string) {
		req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device", strings.NewReader(`{}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-For", addr)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp, string(data)
	}
	var first string
	for i := 0; i < maxDeviceLoginsPerAddr; i++ {
		resp, body := start("198.51.100.7")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d %s", i+1, resp.StatusCode, body)
		}
		if i == 0 {
			first, _ = decode(t, body)["handle"].(string)
		}
	}
	f.github.mu.Lock()
	asked := len(f.github.deviceStarts)
	f.github.mu.Unlock()
	if resp, body := start("198.51.100.7"); resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("one past the address's bound: %d %s, want 429", resp.StatusCode, body)
	}
	f.github.mu.Lock()
	after := len(f.github.deviceStarts)
	f.github.mu.Unlock()
	if after != asked {
		t.Error("GitHub was asked for a device code past the address's bound")
	}
	if resp, body := start("203.0.113.9"); resp.StatusCode != http.StatusOK {
		t.Fatalf("another address: %d %s", resp.StatusCode, body)
	}
	// Ending one frees its place.
	f.github.deviceAnswers = []map[string]any{{"error": "access_denied"}}
	clk.add(5 * time.Second)
	req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device/token", strings.NewReader(`{"handle":"`+first+`"}`))
	req.Header.Set("Origin", origin)
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp, body := start("198.51.100.7"); resp.StatusCode != http.StatusOK {
		t.Fatalf("after one ended: %d %s", resp.StatusCode, body)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

// TestADeviceSignInThePageStopsIsEnded: the page ends a device sign-in the
// person stops, and the relay frees its place at once rather than holding it
// until GitHub's code expires.
func TestADeviceSignInThePageStopsIsEnded(t *testing.T) {
	f, _ := deviceFixture(t, func(c *Config) { c.BehindProxy = true })
	start := func() (*http.Response, string) {
		req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device", strings.NewReader(`{}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-For", "198.51.100.7")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp, string(data)
	}
	var handles []string
	for i := 0; i < maxDeviceLoginsPerAddr; i++ {
		resp, body := start()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d %s", i+1, resp.StatusCode, body)
		}
		h, _ := decode(t, body)["handle"].(string)
		handles = append(handles, h)
	}
	if resp, _ := start(); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("one past the address's bound: %d, want 429", resp.StatusCode)
	}
	// From another origin, the stop is refused and the place stays held.
	if resp, _ := post(t, f.http.URL+"/auth/device/cancel", "https://evil.example", `{"handle":"`+handles[0]+`"}`); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a stop from another origin: %d, want 403", resp.StatusCode)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/cancel", origin, `{"handle":"`+handles[0]+`"}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("stop: %d %s", resp.StatusCode, body)
	}
	resp, body := post(t, f.http.URL+"/auth/device/token", origin, `{"handle":"`+handles[0]+`"}`)
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "expired_token") {
		t.Errorf("a stopped sign-in still answers: %d %s", resp.StatusCode, body)
	}
	if resp, body := start(); resp.StatusCode != http.StatusOK {
		t.Fatalf("after a stop: %d %s, want the place freed", resp.StatusCode, body)
	}
	if resp, _ := post(t, f.http.URL+"/auth/device/cancel", origin, `{"handle":"bad"}`); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("a malformed handle: %d, want 400", resp.StatusCode)
	}
}

// TestADeviceStopWithContentAfterItsBodyIsRefused: a stop whose body is one
// object followed by a stray '}' or ']', or by a second object, is refused as
// a bad request before it ends anything, so the sign-in keeps its place.
func TestADeviceStopWithContentAfterItsBodyIsRefused(t *testing.T) {
	f, _ := deviceFixture(t, func(c *Config) { c.BehindProxy = true })
	start := func() (*http.Response, string) {
		req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device", strings.NewReader(`{}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-For", "198.51.100.7")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp, string(data)
	}
	var handles []string
	for i := 0; i < maxDeviceLoginsPerAddr; i++ {
		resp, body := start()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d %s", i+1, resp.StatusCode, body)
		}
		h, _ := decode(t, body)["handle"].(string)
		handles = append(handles, h)
	}
	stop := `{"handle":"` + handles[0] + `"}`
	for _, tail := range []string{`}`, `]`, "\n" + stop} {
		if resp, body := post(t, f.http.URL+"/auth/device/cancel", origin, stop+tail); resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "bad-request") {
			t.Errorf("a stop followed by %q: %d %s, want 400 bad-request", tail, resp.StatusCode, body)
		}
	}
	if resp, _ := start(); resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("after the refused stops: %d, want 429, the sign-in still holding its place", resp.StatusCode)
	}
	if resp, body := post(t, f.http.URL+"/auth/device/cancel", origin, stop+"\n"); resp.StatusCode != http.StatusOK {
		t.Fatalf("a stop followed by a newline: %d %s, want it ended", resp.StatusCode, body)
	}
}

// TestTheDeviceHoldSaysHowLongItLasts: an address refused for holding its
// share of device sign-ins is told to come back when its first one ends, not
// after the exchange window.
func TestTheDeviceHoldSaysHowLongItLasts(t *testing.T) {
	f, clk := deviceFixture(t, func(c *Config) { c.BehindProxy = true })
	start := func() *http.Response {
		req, _ := http.NewRequest(http.MethodPost, f.http.URL+"/auth/device", strings.NewReader(`{}`))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-For", "198.51.100.7")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	for i := 0; i < maxDeviceLoginsPerAddr; i++ {
		if resp := start(); resp.StatusCode != http.StatusOK {
			t.Fatalf("start %d: %d", i+1, resp.StatusCode)
		}
		clk.add(time.Minute)
	}
	resp := start()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("one past the bound: %d", resp.StatusCode)
	}
	// The first started maxDeviceLoginsPerAddr minutes ago and lives 900 s.
	want := strconv.Itoa(900 - 60*maxDeviceLoginsPerAddr)
	if got := resp.Header.Get("Retry-After"); got != want {
		t.Errorf("Retry-After = %q, want %s, when the first sign-in ends", got, want)
	}
}
