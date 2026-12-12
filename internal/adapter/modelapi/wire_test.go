package modelapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// wireKey is built at run time, so no key-shaped literal is committed
// (principle secret-shaped-fixtures-at-runtime); the tests look for its
// "sk-wire" prefix.
var wireKey = "sk-wire-" + testsecret.Synthetic(2612090531, 24)

func testWire(host string) Wire {
	return Wire{Prefix: "testapi", Host: host, Scrubber: NewScrubber(wireKey),
		Total: time.Minute, FirstByte: time.Minute, Idle: time.Minute, ErrorWait: time.Second}
}

// TestARedirectIsRefusedUnfollowed: a provider answering with a redirect is
// refused, the place it names never sees a request (so neither the key nor
// the brief reaches it), and the refusal says the address is pinned.
func TestARedirectIsRefusedUnfollowed(t *testing.T) {
	var stolen atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { stolen.Add(1) }))
	defer elsewhere.Close()
	for _, code := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, elsewhere.URL+"/steal", code)
		}))
		l := StartLimits(context.Background(), time.Minute, time.Minute)
		req, err := http.NewRequestWithContext(l.Context(), http.MethodPost, srv.URL, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("x-goog-api-key", wireKey)
		l.Send(time.Minute)
		resp, err := NewHTTPClient().Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		if !errors.Is(err, ErrRedirect) {
			t.Fatalf("HTTP %d: the call returned %v, want ErrRedirect", code, err)
		}
		got := testWire("provider.test").CallError(l, err)
		l.Stop()
		srv.Close()
		if !strings.HasPrefix(got.Error(), "testapi: ") || !strings.Contains(got.Error(), "redirect") || !strings.Contains(got.Error(), "pinned") {
			t.Errorf("HTTP %d: the refusal is %q, want the adapter's prefix and the pinned address named", code, got)
		}
		if errors.Is(got, ErrNoAnswer) {
			t.Errorf("HTTP %d: a redirect is reported as never connected; the request reached the provider", code)
		}
	}
	if n := stolen.Load(); n != 0 {
		t.Fatalf("the redirect target received %d request(s)", n)
	}
}

// TestACallThatNeverConnectedSaysHowFarTheChecksGot: a dial that fails is
// ErrNoAnswer, and ErrUnreachable only when no check before it connected;
// a check that carried the brief makes it ErrBriefCounted instead.
func TestACallThatNeverConnectedSaysHowFarTheChecksGot(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	for _, c := range []struct {
		reached                   Reach
		unreachable, briefCounted bool
	}{
		{ReachedNothing, true, false},
		{ReachedKey, false, false},
		{ReachedBrief, false, true},
	} {
		l := StartLimits(context.Background(), time.Minute, time.Minute)
		l.SetReached(c.reached)
		req, _ := http.NewRequestWithContext(l.Context(), http.MethodPost, "http://"+addr+"/v1", nil)
		l.Send(time.Minute)
		resp, err := NewHTTPClient().Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		got := testWire(addr).CallError(l, err)
		l.Stop()
		if !errors.Is(got, ErrNoAnswer) || errors.Is(got, ErrUnreachable) != c.unreachable || errors.Is(got, ErrBriefCounted) != c.briefCounted {
			t.Errorf("reached %d: %v is NoAnswer %v, Unreachable %v, BriefCounted %v; want true, %v, %v", c.reached, got,
				errors.Is(got, ErrNoAnswer), errors.Is(got, ErrUnreachable), errors.Is(got, ErrBriefCounted), c.unreachable, c.briefCounted)
		}
		if !strings.Contains(got.Error(), "could not reach") {
			t.Errorf("reached %d: %q does not say the provider could not be reached", c.reached, got)
		}
	}
}

// TestTheFirstByteLimitEndsASilentCall: a provider that takes the request
// and says nothing is abandoned at the first-byte limit, and the refusal
// names that limit, not the transport's cancellation.
func TestTheFirstByteLimitEndsASilentCall(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	w := testWire("provider.test")
	w.FirstByte = 100 * time.Millisecond
	l := StartLimits(context.Background(), time.Minute, time.Minute)
	defer l.Stop()
	req, _ := http.NewRequestWithContext(l.Context(), http.MethodPost, srv.URL, nil)
	l.Send(w.FirstByte)
	resp, err := NewHTTPClient().Do(req)
	if resp != nil {
		resp.Body.Close()
	}
	got := w.CallError(l, err)
	if !strings.Contains(got.Error(), "no answer within 100ms") {
		t.Fatalf("the refusal is %q, want the first-byte limit named", got)
	}
}

// TestAFailedStatusQuotesTheProviderScrubbed: a refusal quotes what the
// provider said with the key it echoed removed, and a body past the bound is
// not quoted at all, since the cut could end inside the key.
func TestAFailedStatusQuotesTheProviderScrubbed(t *testing.T) {
	for _, c := range []struct {
		name, body, want string
		quoted, scrubbed bool
	}{
		{"echoed key", `{"error":{"code":403,"message":"API key ` + escapeEveryRune(wireKey) + ` not valid"}}`, "answered HTTP 403: API key [credential] not valid", true, false},
		{"echoed key literally", `{"error":{"code":403,"message":"API key ` + wireKey + ` not valid"}}`, "answered HTTP 403: API key [credential] not valid", true, true},
		{"cut off", strings.Repeat(" ", MaxErrorBodyBytes) + wireKey, "its body was cut off, so it is not quoted", false, false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, c.body)
		}))
		l := StartLimits(context.Background(), time.Minute, time.Minute)
		req, _ := http.NewRequestWithContext(l.Context(), http.MethodPost, srv.URL, nil)
		l.Send(time.Minute)
		resp, err := NewHTTPClient().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, got := testWire("provider.test").FailedStatus(l, resp)
		resp.Body.Close()
		l.Stop()
		srv.Close()
		if !strings.Contains(got.Error(), c.want) {
			t.Errorf("%s: the refusal is %q, want %q", c.name, got, c.want)
		}
		if strings.Contains(got.Error(), "sk-wire") || strings.Contains(body, "sk-wire") {
			t.Errorf("%s: the key survived: %q / %q", c.name, got, body)
		}
		if (body != "") != c.quoted {
			t.Errorf("%s: the body handed back is %q, want it only when whole", c.name, body)
		}
		if c.scrubbed && !strings.Contains(body, "[credential]") {
			t.Errorf("%s: the body handed back is %q, want the echoed key replaced by [credential]", c.name, body)
		}
	}
}

// TestCappedRefusesPastItsAllowance: a reader past its allowance is refused
// with ErrStreamTooLarge rather than read on.
func TestCappedRefusesPastItsAllowance(t *testing.T) {
	_, err := io.ReadAll(Capped(strings.NewReader(strings.Repeat("x", 100)), 10))
	if !errors.Is(err, ErrStreamTooLarge) {
		t.Fatalf("reading past the allowance returned %v, want ErrStreamTooLarge", err)
	}
	if got, err := io.ReadAll(Capped(strings.NewReader("short"), 10)); err != nil || string(got) != "short" {
		t.Fatalf("a read within the allowance = %q, %v", got, err)
	}
}
