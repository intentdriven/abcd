package session

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// noFollow is a client that reads a redirect rather than following it.
var noFollow = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// signInState is the state the page sends: a random part, a dot, and the
// page's own address, base64url.
func signInState(page string) string {
	return "Zm9vYmFyYmF6cXV4cXV1eA." + base64.RawURLEncoding.EncodeToString([]byte(page))
}

func callback(t *testing.T, f *fixture, query url.Values) (*http.Response, string) {
	t.Helper()
	resp, err := noFollow.Get(f.http.URL + "/auth/callback?" + query.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, string(data)
}

// TestTheCallbackReturnsTheCodeNamingItsOwnRelay: GitHub returns the person
// to the relay's own callback, the address the team's app registers, and the
// relay sends them on to the session page the sign-in started from, naming
// itself. The page then posts the code to that relay alone.
func TestTheCallbackReturnsTheCodeNamingItsOwnRelay(t *testing.T) {
	f := newFixture(t, nil)
	for _, page := range []string{"https://abcdesign.app/acme/brief/brief/"} {
		state := signInState(page)
		resp, body := callback(t, f, url.Values{"code": {"good-code"}, "state": {state}})
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("%s: %d %s, want 303", page, resp.StatusCode, body)
		}
		loc, err := url.Parse(resp.Header.Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		q := loc.Query()
		if got := loc.Scheme + "://" + loc.Host + loc.Path; got != page {
			t.Errorf("sent on to %s, want %s", got, page)
		}
		if q.Get("code") != "good-code" || q.Get("state") != state || q.Get("relay") != f.http.URL {
			t.Errorf("sent on with %v, want the code, the state and relay %s", q, f.http.URL)
		}
	}
	// GitHub's refusal goes back the same way, naming the relay.
	resp, _ := callback(t, f, url.Values{"error": {"access_denied"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/")}})
	loc, _ := url.Parse(resp.Header.Get("Location"))
	if resp.StatusCode != http.StatusSeeOther || loc.Query().Get("error") != "access_denied" || loc.Query().Get("relay") != f.http.URL || loc.Query().Has("code") {
		t.Errorf("a refusal: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// TestTheCallbackSendsNothingToAPageItDoesNotServe: the callback sends a code
// only to a session page on an origin the relay admits, for a repository it
// serves; anything else is refused with nothing sent on.
func TestTheCallbackSendsNothingToAPageItDoesNotServe(t *testing.T) {
	f := newFixture(t, nil)
	for name, q := range map[string]url.Values{
		"another origin":     {"code": {"good-code"}, "state": {signInState("https://evil.example/acme/brief/brief/")}},
		"not a brief page":   {"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/")}},
		"another repository": {"code": {"good-code"}, "state": {signInState("https://abcdesign.app/other/repo/brief/")}},
		"a query":            {"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/?x=1")}},
		"a fragment":         {"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/#x")}},
		"user info":          {"code": {"good-code"}, "state": {signInState("https://a@abcdesign.app/acme/brief/brief/")}},
		"dot segments":       {"code": {"good-code"}, "state": {signInState("https://abcdesign.app/x/../acme/brief/brief/")}},
		"no page":            {"code": {"good-code"}, "state": {"Zm9vYmFyYmF6cXV4cXV1eA"}},
		"not base64":         {"code": {"good-code"}, "state": {"Zm9vYmFyYmF6cXV4cXV1eA.!!!"}},
		"no code":            {"state": {signInState("https://abcdesign.app/acme/brief/brief/")}},
		"a bad code":         {"code": {"a b"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/")}},
		"no state":           {"code": {"good-code"}},
	} {
		resp, body := callback(t, f, q)
		if resp.StatusCode != http.StatusBadRequest || resp.Header.Get("Location") != "" || strings.Contains(body, "good-code") {
			t.Errorf("%s: %d %q %s, want 400 with nothing sent on", name, resp.StatusCode, resp.Header.Get("Location"), body)
		}
	}
	// A relay without the secret offers no web sign-in, and so no callback.
	g := newFixture(t, func(c *Config) { c.ClientSecret = "" })
	if resp, _ := callback(t, g, url.Values{"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/")}}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("a relay without the secret: %d, want 404", resp.StatusCode)
	}
}

// TestTheCallbackForwardsOnlyToThePagesOwnBasePath: the callback forwards
// only to the page's own base path, the one its origin entry names, root
// when it names none. A static origin can carry other publishers' pages
// beside the session page, so a page under any other path on that origin is
// not the session page and is sent nothing.
func TestTheCallbackForwardsOnlyToThePagesOwnBasePath(t *testing.T) {
	sends := func(f *fixture, page string) bool {
		t.Helper()
		resp, body := callback(t, f, url.Values{"code": {"good-code"}, "state": {signInState(page)}})
		switch resp.StatusCode {
		case http.StatusSeeOther:
			loc, err := url.Parse(resp.Header.Get("Location"))
			if err != nil || loc.Scheme+"://"+loc.Host+loc.Path != page {
				t.Errorf("%s: sent on to %s", page, resp.Header.Get("Location"))
			}
			return true
		case http.StatusBadRequest:
			if resp.Header.Get("Location") != "" || strings.Contains(body, "good-code") {
				t.Errorf("%s: refused but sent on %q %s", page, resp.Header.Get("Location"), body)
			}
			return false
		}
		t.Fatalf("%s: %d %s", page, resp.StatusCode, body)
		return false
	}
	// The default origin's page is at the root.
	f := newFixture(t, nil)
	for page, want := range map[string]bool{
		"https://abcdesign.app/acme/brief/brief/":           true,
		"https://abcdesign.app/sites/acme/brief/brief/":     false,
		"https://abcdesign.app/a/b/acme/brief/brief/":       false,
		"https://abcdesign.app/acme/brief/brief/x/":         false,
		"https://abcdesign.app/acme/brief/acme/brief/brief": false,
	} {
		if got := sends(f, page); got != want {
			t.Errorf("default origins: %s sent=%v, want %v", page, got, want)
		}
	}
	// An origin entry naming a base path admits the page there and nowhere
	// else on that origin; an entry with none is the root.
	g := newFixture(t, func(c *Config) {
		c.Origins = []string{"https://pages.example/abcdesign/", "https://Other.Example"}
	})
	for page, want := range map[string]bool{
		"https://pages.example/abcdesign/acme/brief/brief/":       true,
		"https://pages.example/acme/brief/brief/":                 false,
		"https://pages.example/other/abcdesign/acme/brief/brief/": false,
		"https://pages.example/abcdesign/x/acme/brief/brief/":     false,
		"https://pages.example/AbcDesign/acme/brief/brief/":       false,
		"https://other.example/acme/brief/brief/":                 true,
		"https://other.example/abcdesign/acme/brief/brief/":       false,
		"https://abcdesign.app/acme/brief/brief/":                 false,
	} {
		if got := sends(g, page); got != want {
			t.Errorf("configured origins: %s sent=%v, want %v", page, got, want)
		}
	}
	// The browser's Origin carries no path, so the entry still admits its
	// origin wherever an origin alone is judged.
	for o, want := range map[string]bool{"https://pages.example": true, "https://other.example": true, "https://abcdesign.app": false} {
		if got := g.srv.originAllowed(o); got != want {
			t.Errorf("Origin %s admitted=%v, want %v", o, got, want)
		}
	}
}

// TestTheExchangeTakesOnlyItsOwnCallback: the relay exchanges only a code
// GitHub gave for its own callback address. A code for any other address,
// the session page's included, or one sent with none, is refused before
// GitHub is asked, so a code can be redeemed only through the relay GitHub
// returned the person to.
func TestTheExchangeTakesOnlyItsOwnCallback(t *testing.T) {
	f := newFixture(t, nil)
	own := f.http.URL + "/auth/callback"
	for _, redirect := range []string{"", "https://abcdesign.app/acme/brief/brief/", "https://other-relay.example/auth/callback", own + "?x=1", f.http.URL + "/auth/token"} {
		body := `{"code":"good-code","code_verifier":"` + verifier + `"`
		if redirect != "" {
			body += `,"redirect_uri":` + strconv.Quote(redirect)
		}
		resp, got := post(t, f.http.URL+"/auth/token", origin, body+"}")
		if resp.StatusCode != http.StatusBadRequest || strings.Contains(got, "ghu_") {
			t.Errorf("redirect_uri %q: %d %s, want a refusal", redirect, resp.StatusCode, got)
		}
	}
	f.github.mu.Lock()
	n := len(f.github.exchanges)
	f.github.mu.Unlock()
	if n != 0 {
		t.Fatalf("GitHub was asked %d times for codes the relay should refuse", n)
	}
	resp, got := post(t, f.http.URL+"/auth/token", origin, `{"code":"good-code","code_verifier":"`+verifier+`","redirect_uri":`+strconv.Quote(own)+`}`)
	if resp.StatusCode != http.StatusOK || !strings.Contains(got, "ghu_session_token") {
		t.Fatalf("its own callback: %d %s", resp.StatusCode, got)
	}
	f.github.mu.Lock()
	sent := f.github.exchanges[0].Get("redirect_uri")
	f.github.mu.Unlock()
	if sent != own {
		t.Errorf("GitHub was sent redirect_uri %q, want %q", sent, own)
	}
}

// TestAnExchangeWithContentAfterItsBodyIsRefused: an exchange whose body is
// one object followed by a stray '}' or ']', or by a second object, is refused
// as a bad request before GitHub is asked; the same body followed by a newline
// is exchanged.
func TestAnExchangeWithContentAfterItsBodyIsRefused(t *testing.T) {
	f := newFixture(t, nil)
	own := f.http.URL + "/auth/callback"
	body := `{"code":"good-code","code_verifier":"` + verifier + `","redirect_uri":` + strconv.Quote(own) + `}`
	for _, tail := range []string{`}`, `]`, "\n" + body} {
		if resp, got := post(t, f.http.URL+"/auth/token", origin, body+tail); resp.StatusCode != http.StatusBadRequest || !strings.Contains(got, "bad-request") {
			t.Errorf("an exchange followed by %q: %d %s, want 400 bad-request", tail, resp.StatusCode, got)
		}
	}
	f.github.mu.Lock()
	n := len(f.github.exchanges)
	f.github.mu.Unlock()
	if n != 0 {
		t.Fatalf("GitHub was asked %d times for exchanges the relay should refuse", n)
	}
	if resp, got := post(t, f.http.URL+"/auth/token", origin, body+"\n"); resp.StatusCode != http.StatusOK || !strings.Contains(got, "ghu_session_token") {
		t.Fatalf("an exchange followed by a newline: %d %s, want the token", resp.StatusCode, got)
	}
}

// TestAnExchangeWhoseAnswerHasContentAfterItPassesNothingOn: GitHub's answer
// to the exchange followed by a stray '}' is an answer the relay could not
// read, so it answers exchange-failed and passes no token on; the answer
// followed by whitespace is read.
func TestAnExchangeWhoseAnswerHasContentAfterItPassesNothingOn(t *testing.T) {
	tr := &trailing{h: (&fakeGitHub{}).handler(), path: "/login/oauth/access_token", tail: "}"}
	ghSrv := httptest.NewServer(tr)
	t.Cleanup(ghSrv.Close)
	f := newFixture(t, func(c *Config) {
		c.GitHubWeb, c.GitHubAPI, c.HTTPClient = ghSrv.URL, ghSrv.URL, ghSrv.Client()
	})
	body := `{"code":"good-code","code_verifier":"` + verifier + `","redirect_uri":` + strconv.Quote(f.http.URL+"/auth/callback") + `}`
	if resp, got := post(t, f.http.URL+"/auth/token", origin, body); resp.StatusCode != http.StatusBadGateway || !strings.Contains(got, "exchange-failed") || strings.Contains(got, "ghu_") {
		t.Fatalf("an answer followed by a stray '}': %d %s, want 502 exchange-failed and no token", resp.StatusCode, got)
	}
	tr.set("\n\t ")
	if resp, got := post(t, f.http.URL+"/auth/token", origin, body); resp.StatusCode != http.StatusOK || !strings.Contains(got, "ghu_session_token") {
		t.Fatalf("an answer followed by whitespace: %d %s, want the token", resp.StatusCode, got)
	}
}

// TestTheCallbackSendsNothingToALoopbackPageUnlessNamed: with no origins
// given, the callback sends a code to https://abcdesign.app alone. A page on
// a loopback address, on any port, the relay's own included, is sent
// nothing, and its exchange is refused, until an origin entry names it.
func TestTheCallbackSendsNothingToALoopbackPageUnlessNamed(t *testing.T) {
	f := newFixture(t, nil)
	pages := []string{
		"http://127.0.0.1:8000/acme/brief/brief/",
		"http://localhost:5173/acme/brief/brief/",
		"http://[::1]:3000/acme/brief/brief/",
		"http://localhost/acme/brief/brief/",
		f.http.URL + "/acme/brief/brief/",
	}
	for _, page := range pages {
		resp, body := callback(t, f, url.Values{"code": {"good-code"}, "state": {signInState(page)}})
		if resp.StatusCode != http.StatusBadRequest || resp.Header.Get("Location") != "" || strings.Contains(body, "good-code") {
			t.Errorf("%s: %d %q %s, want 400 with nothing sent on", page, resp.StatusCode, resp.Header.Get("Location"), body)
		}
	}
	if resp, _ := callback(t, f, url.Values{"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/")}}); resp.StatusCode != http.StatusSeeOther ||
		!strings.Contains(resp.Header.Get("Location"), "code=good-code") {
		t.Errorf("the default page: %d %s, want 303 carrying the code", resp.StatusCode, resp.Header.Get("Location"))
	}
	own := f.http.URL + CallbackPath
	body := `{"code":"good-code","code_verifier":"` + verifier + `","redirect_uri":` + strconv.Quote(own) + `}`
	for _, o := range []string{"http://127.0.0.1:8000", "http://localhost:5173", f.http.URL} {
		if resp, got := post(t, f.http.URL+"/auth/token", o, body); resp.StatusCode != http.StatusForbidden || strings.Contains(got, "ghu_") {
			t.Errorf("an exchange from %s: %d %s, want 403", o, resp.StatusCode, got)
		}
	}

	// A local page is admitted once an entry names its exact origin.
	g := newFixture(t, func(c *Config) { c.Origins = []string{"http://127.0.0.1:8000"} })
	if resp, _ := callback(t, g, url.Values{"code": {"good-code"}, "state": {signInState("http://127.0.0.1:8000/acme/brief/brief/")}}); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("a named loopback page: %d, want 303", resp.StatusCode)
	}
	if resp, _ := callback(t, g, url.Values{"code": {"good-code"}, "state": {signInState("http://127.0.0.1:8001/acme/brief/brief/")}}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("a loopback page on another port: %d, want 400", resp.StatusCode)
	}
}

// TestTheRelayNamesItselfByItsOwnOriginWhenGiven: a relay told its own address
// names that address as the callback it returns the person to and the one it
// exchanges codes for, whatever Host a request arrives with.
func TestTheRelayNamesItselfByItsOwnOriginWhenGiven(t *testing.T) {
	f := newFixture(t, func(c *Config) { c.OwnOrigin = "https://relay.example.org" })
	q := url.Values{"code": {"good-code"}, "state": {signInState("https://abcdesign.app/acme/brief/brief/")}}
	req, err := http.NewRequest(http.MethodGet, f.http.URL+"/auth/callback?"+q.Encode(), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "other.example.net"
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("callback: %d %q %v", resp.StatusCode, resp.Header.Get("Location"), err)
	}
	if got := loc.Query().Get("relay"); got != "https://relay.example.org" {
		t.Errorf("relay = %q, want the relay's own origin", got)
	}

	// The exchange takes the callback of the own origin, not of the Host sent.
	body := `{"code":"good-code","code_verifier":"` + verifier + `","redirect_uri":`
	for redirect, want := range map[string]int{
		"https://other.example.net/auth/callback": http.StatusBadRequest,
		"https://relay.example.org/auth/callback": http.StatusOK,
	} {
		xr, err := http.NewRequest(http.MethodPost, f.http.URL+"/auth/token", strings.NewReader(body+strconv.Quote(redirect)+"}"))
		if err != nil {
			t.Fatal(err)
		}
		xr.Host = "other.example.net"
		xr.Header.Set("Origin", origin)
		xr.Header.Set("Content-Type", "application/json")
		xresp, err := http.DefaultClient.Do(xr)
		if err != nil {
			t.Fatal(err)
		}
		xresp.Body.Close()
		if xresp.StatusCode != want {
			t.Errorf("redirect_uri %q: %d, want %d", redirect, xresp.StatusCode, want)
		}
	}
}
