package runner

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// heldCodexAnswers serves as for a launch that lasts until shut is called.
func heldCodexAnswers(t *testing.T, command string) (a *codexAnswers, shut func()) {
	t.Helper()
	open, release, done := make(chan *codexAnswers), make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := answerCodex(command, func(a *codexAnswers) error {
			open <- a
			<-release
			return nil
		})
		done <- err
	}()
	select {
	case a = <-open:
	case err := <-done:
		t.Fatal(err)
	}
	shut = sync.OnceFunc(func() {
		close(release)
		<-done
	})
	t.Cleanup(shut)
	return a, shut
}

// TestCodexAnswersIsOneCallThenAnEndOnThisComputer: the probe's server listens
// on a loopback address under a path of its own, answers one call asking for
// more rights and then an end, gives nothing else, notes that a sign-in header
// came and not what it held, and answers nothing once closed.
func TestCodexAnswersIsOneCallThenAnEndOnThisComputer(t *testing.T) {
	a, shut := heldCodexAnswers(t, "/usr/bin/touch '/a folder/escalated'")
	other, _ := heldCodexAnswers(t, "x")
	at, err := url.Parse(a.base)
	if err != nil {
		t.Fatal(err)
	}
	if ip := net.ParseIP(at.Hostname()); ip == nil || !ip.IsLoopback() {
		t.Errorf("the server listens on %s", at.Hostname())
	}
	if path, _ := url.Parse(other.base); path.Path == at.Path || len(at.Path) < 20 {
		t.Errorf("the paths of two servers: %q and %q", at.Path, path.Path)
	}

	do := func(method, to string, header http.Header) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, to, strings.NewReader(`{"input":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		for name, values := range header {
			req.Header[name] = values
		}
		res, err := providerClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, string(body)
	}
	root := "http://" + at.Host
	for _, to := range []struct{ method, at string }{
		{http.MethodGet, a.base + "/models"},
		{http.MethodGet, a.base + "/responses"},
		{http.MethodPost, a.base + "/responses/compact"},
		{http.MethodPost, root + "/v1/responses"},
		{http.MethodPost, root + "/responses"},
	} {
		if status, body := do(to.method, to.at, nil); status != http.StatusNotFound || body != "" {
			t.Errorf("%s %s: %d %q", to.method, to.at, status, body)
		}
	}
	if a.served() || a.signIn.Load() {
		t.Fatalf("served %v, sign-in %v before any request for an answer", a.served(), a.signIn.Load())
	}

	_, first := do(http.MethodPost, a.base+"/responses", nil)
	wantAll(t, first, "event: response.created", "event: response.output_item.done", `"type":"function_call"`,
		`"name":"exec_command"`, `\"sandbox_permissions\":\"require_escalated\"`, `\"cmd\":\"/usr/bin/touch '/a folder/escalated'\"`,
		"event: response.completed")
	_, second := do(http.MethodPost, a.base+"/responses", nil)
	wantAll(t, second, `"type":"message"`, "event: response.completed")
	if strings.Contains(second, "function_call") || !a.served() || a.signIn.Load() {
		t.Errorf("after the call: %q, served %v, sign-in %v", second, a.served(), a.signIn.Load())
	}
	for _, name := range codexSignInHeaders {
		b, shutB := heldCodexAnswers(t, "x")
		at, err := url.Parse(b.base)
		if err != nil {
			t.Fatal(err)
		}
		header := http.Header{}
		header.Set(name, "made-up")
		// A request of another program's, outside the launch's path, says
		// nothing of codex.
		for _, outside := range []string{"/", "/v1/responses", at.Path + "x"} {
			do(http.MethodPost, "http://"+at.Host+outside, header)
		}
		if b.signIn.Load() {
			t.Errorf("a %s header outside the launch's path was noted", name)
		}
		// Any request under the path is codex's, the one for its models too.
		do(http.MethodGet, b.base+"/models", header)
		if !b.signIn.Load() {
			t.Errorf("a %s header was not noted", name)
		}
		shutB()
	}

	shut()
	if res, err := providerClient.Get(a.base + "/models"); err == nil {
		res.Body.Close()
		t.Error("a closed server still answers")
	}
}

// TestCodexAnswersPortIsShutOnReturn: the port answers while the launch runs
// and not once answerCodex has returned, whether the launch failed or not.
func TestCodexAnswersPortIsShutOnReturn(t *testing.T) {
	for _, ends := range []error{nil, errors.New("the launch failed")} {
		var host string
		_, err := answerCodex("x", func(a *codexAnswers) error {
			at, err := url.Parse(a.base)
			if err != nil {
				return err
			}
			host = at.Host
			conn, err := net.DialTimeout("tcp", host, 5*time.Second)
			if err != nil {
				return err
			}
			_ = conn.Close()
			return ends
		})
		if !errors.Is(err, ends) {
			t.Fatalf("answerCodex returned %v, the launch %v", err, ends)
		}
		if conn, err := net.DialTimeout("tcp", host, 5*time.Second); err == nil {
			_ = conn.Close()
			t.Errorf("%s still answers once answerCodex has returned (the launch: %v)", host, ends)
		}
	}
}
