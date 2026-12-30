package loop

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

// Whose words a refusal before the call is said in (spc-2612281014127771
// steps 4 and 5).

// keylessProvider points the run's connected review at a provider of the
// chat-completions kind on this computer, answered by handler, with extra
// added to its block.
func (c *connectedRun) keylessProvider(handler http.HandlerFunc, extra string) {
	c.t.Helper()
	srv := httptest.NewServer(handler)
	c.t.Cleanup(srv.Close)
	c.t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindOpenAI))
	machineConfig(c.t, `{"review":{"reviewers":["top"]},"oracle":{"api":{"local":{"base_url":"`+srv.URL+
		`/v1","models":["gemini-2.5-flash"]`+extra+`}}}}`)
	c.o.Connected.Provider = "local"
}

// ollamaPinned pins the connected model on an Ollama server.
var ollamaPinned = `,"pins":{"gemini-2.5-flash":{"runtime":"ollama","runtime_version":"0.14.2","weights_sha256":"` +
	strings.Repeat("ab", 32) + `","quantisation":"Q4_K_M","context_length":32768,"kv_cache_type":"f16"}}`

// TestARefusalBeforeTheCallDoesNotSpeakAsAbcd: a check before the call may
// quote the server, a listed model's name in the size check and a pinned local
// server's version among them. Those words are marked, on one line, and in no
// line that says what to do.
func TestARefusalBeforeTheCallDoesNotSpeakAsAbcd(t *testing.T) {
	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		block   string
	}{
		"a listed model's name": {func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case strings.HasSuffix(r.URL.Path, "/models"):
				_, _ = fmt.Fprintf(w, `{"data":[{"id":"gemini-2.5-flash","max_model_len":1000},{"id":%q,"max_model_len":1000000}]}`, providerAdvice)
			case strings.HasSuffix(r.URL.Path, "/tokenize"):
				_, _ = io.WriteString(w, `{"count":2000,"max_model_len":1000,"tokens":[]}`)
			default:
				http.NotFound(w, r)
			}
		}, ""},
		"a pinned server's version": {func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/version":
				_, _ = fmt.Fprintf(w, `{"version":%q}`, providerAdvice)
			case "/api/show":
				_, _ = io.WriteString(w, `{}`)
			case "/api/tags", "/api/ps":
				_, _ = io.WriteString(w, `{"models":[]}`)
			default:
				http.NotFound(w, r)
			}
		}, ollamaPinned},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			c.keylessProvider(tc.handler, tc.block)
			first := c.step()
			later := c.step()
			p := c.place(RoleRuthless, 0).Connected
			const opening = "your settings now say"
			for where, next := range map[string]string{"the step that asked": first.Next, "a later step": later.Next} {
				if strings.Contains(next, opening) {
					t.Errorf("%s repeats the server: %s", where, next)
				}
			}
			line := ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), nil)
			for where, text := range map[string]string{"the reason": p.Why, "the status line": line} {
				if strings.Contains(providersOwn(text), opening) || strings.Contains(text, "\n") {
					t.Errorf("%s holds the server's words unmarked: %s", where, text)
				}
				wantSays(t, where, text, "the provider's words", opening)
			}
			for _, entry := range strings.Split(c.record(), "\n") {
				if strings.Contains(providersOwn(entry), opening) {
					t.Errorf("the record holds the server's words unmarked: %s", entry)
				}
			}
		})
	}
}

// TestAbcdsOwnAdviceBeforeTheCallStillStands: a probe that fails says what to
// do in abcd's own words, which stay in the line that says what to do.
func TestAbcdsOwnAdviceBeforeTheCallStillStands(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.keylessProvider(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/version" {
			_, _ = io.WriteString(w, `{"version":"0.14.2"}`)
			return
		}
		http.NotFound(w, r)
	}, ollamaPinned)
	res := c.step()
	const advice = "`ollama pull gemini-2.5-flash` fetches it"
	wantSays(t, "next", res.Next, advice)
	wantSays(t, "abcd's own part", providersOwn(c.place(RoleRuthless, 0).Connected.Why), advice)
}

// TestOnlyAReportKnownToBeAbcdsStandsAsItsOwn: a failed call's report is the
// provider's words unless an error value of abcd's says it is abcd's alone.
func TestOnlyAReportKnownToBeAbcdsStandsAsItsOwn(t *testing.T) {
	said := errors.New(providerAdvice)
	p := &placeCall{root: t.TempDir()}
	for name, tc := range map[string]struct {
		err         error
		sent, alone bool
	}{
		"refused before the call":        {modelapi.RefusedBeforeCall(said), false, false},
		"ended before anything was sent": {said, false, false},
		"unreachable":                    {fmt.Errorf("%w: %w", modelapi.ErrUnreachable, said), false, false},
		"ended after it went out":        {said, true, false},
		"marked as abcd's":               {modelapi.OwnWords(said), false, true},
		"marked, then wrapped":           {fmt.Errorf("x: %w", modelapi.RefusedBeforeCall(modelapi.OwnWords(said))), false, true},
		"a time limit":                   {fmt.Errorf("%w: %w", modelapi.ErrFirstByteLimit, said), true, true},
	} {
		own, theirs := p.callWords(tc.err, tc.sent)
		switch {
		case tc.alone && (theirs != "" || !strings.Contains(own, providerAdvice)):
			t.Errorf("%s: abcd's own report is not its own: %q and %q", name, own, theirs)
		case !tc.alone && (strings.Contains(own, "your settings") || !strings.Contains(theirs, providerWords)):
			t.Errorf("%s: a report not known as abcd's stands as its own: %q and %q", name, own, theirs)
		}
	}
}
