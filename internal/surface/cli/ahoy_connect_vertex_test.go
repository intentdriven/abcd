package cli

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// `abcd ahoy connect --api vertex` (spc-2612081304326083 step 5): the front
// door of a vertex block's setup. The key arrives as it does for any block,
// on stdin and nowhere else; the address is derived from --project and
// --location. No test reaches Vertex: a fake answers on loopback, or over
// TLS with this process's transport pointed at it for a derived address.

// vertexConnectKey is built at run time, so no key-shaped literal is committed.
var vertexConnectKey = "vk-" + testsecret.Synthetic(2612101005, 20)

// vertexService answers every call with code and body, recording the Host
// it was addressed to, the path, and the key header.
type vertexService struct {
	calls atomic.Int32
	host  atomic.Value
	path  atomic.Value
	key   atomic.Value
	auth  atomic.Value
}

func (v *vertexService) handler(code int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v.calls.Add(1)
		v.host.Store(r.Host)
		v.path.Store(r.URL.EscapedPath())
		v.key.Store(r.Header.Get("x-goog-api-key"))
		v.auth.Store(r.Header.Get("Authorization"))
		_, _ = io.Copy(io.Discard, r.Body)
		if code != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = io.WriteString(w, body)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+body+"\r\n\r\n")
	}
}

// vertexOK is one complete Vertex event answering ok.
func vertexOK() string {
	b, _ := json.Marshal(map[string]any{
		"candidates":   []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": "ok"}}}, "finishReason": "STOP"}},
		"modelVersion": "gemini-2.5-flash-001", "responseId": "resp-1",
		"usageMetadata": map[string]any{"promptTokenCount": 9, "candidatesTokenCount": 1, "totalTokenCount": 10},
	})
	return string(b)
}

// loopbackVertex serves Vertex's wire on loopback; its base is a gateway
// address of the projectful shape.
func loopbackVertex(t *testing.T, code int, body string) (*vertexService, string) {
	t.Helper()
	v := &vertexService{}
	srv := httptest.NewServer(v.handler(code, body))
	t.Cleanup(srv.Close)
	return v, srv.URL + "/v1/projects/my-proj-1/locations/global"
}

// derivedVertex serves Vertex's wire over TLS and points this process's
// default transport at it whatever host a call names, so a call to a derived
// Google address is answered here. The certificate is example.com's.
func derivedVertex(t *testing.T) *vertexService {
	t.Helper()
	v := &vertexService{}
	srv := httptest.NewTLSServer(v.handler(http.StatusOK, vertexOK()))
	t.Cleanup(srv.Close)
	addr := srv.Listener.Addr().String()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "example.com", MinVersion: tls.VersionTLS12},
	}
	saved := http.DefaultTransport
	http.DefaultTransport = tr
	t.Cleanup(func() {
		http.DefaultTransport = saved
		tr.CloseIdleConnections()
	})
	return v
}

// TestAhoyConnectVertexDerivesTheAddressAndWrites is criterion 1 through the
// front door: --api vertex with --project and --location derives the
// regional address, the one verification call goes there with the piped key
// in x-goog-api-key alone, the block is written naming api vertex at that
// address, the output names the kind and never the key, and the board reads
// the block back with its kind.
func TestAhoyConnectVertexDerivesTheAddressAndWrites(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	v := derivedVertex(t)
	out, err := runCLIStdinErr(t, vertexConnectKey+"\n", "ahoy", "connect", "work-gemini", "--api", "vertex",
		"--project", "my-proj-1", "--location", "europe-west4", "--model", "gemini-2.5-flash", "--home", "abcd")
	if err != nil {
		t.Fatalf("ahoy connect --api vertex: %v\n%s", err, out)
	}
	if strings.Contains(string(out), vertexConnectKey) {
		t.Fatal("the key reached the output")
	}
	if v.calls.Load() != 1 || v.host.Load() != "europe-west4-aiplatform.googleapis.com" ||
		v.path.Load() != "/v1/projects/my-proj-1/locations/europe-west4/publishers/google/models/gemini-2.5-flash:streamGenerateContent" {
		t.Fatalf("verification: %d call(s) to %v%v", v.calls.Load(), v.host.Load(), v.path.Load())
	}
	if v.key.Load() != vertexConnectKey || v.auth.Load() != "" {
		t.Fatal("the key did not travel in x-goog-api-key alone")
	}
	for _, want := range []string{"work-gemini is ready", "gemini-2.5-flash answered in"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("ahoy connect does not say %q:\n%s", want, out)
		}
	}
	raw, _ := os.ReadFile(abcdhome.Path(os.Getenv("HOME"), "config.json"))
	if !strings.Contains(string(raw), `"api": "vertex"`) ||
		!strings.Contains(string(raw), `"base_url": "https://europe-west4-aiplatform.googleapis.com/v1/projects/my-proj-1/locations/europe-west4"`) ||
		strings.Contains(string(raw), vertexConnectKey) {
		t.Fatalf("the block written:\n%s", raw)
	}
	board, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil || !strings.Contains(string(board), "provider work-gemini (api vertex)") {
		t.Fatalf("the board does not name the block's kind: %v\n%s", err, board)
	}
	jboard, err := runCLIErr(t, "ahoy", "--providers", "--json")
	if err != nil || !strings.Contains(string(jboard), `"api": "vertex"`) {
		t.Fatalf("the board's JSON does not carry the kind: %v\n%s", err, jboard)
	}
}

// TestAhoyConnectVertexRefusedWritesNothing is criterion 2 through the front
// door: a 403 or 404 echoing the key exits 2, writes neither the key nor the
// block, and says Vertex's message scrubbed with its hint.
func TestAhoyConnectVertexRefusedWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		code int
		hint string
	}{
		{http.StatusForbidden, "the key was refused"},
		{http.StatusNotFound, "no such model at this project and location"},
	} {
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			body, _ := json.Marshal(map[string]any{"error": map[string]any{"code": tc.code, "message": "key " + vertexConnectKey + " refused"}})
			v, base := loopbackVertex(t, tc.code, string(body))
			out, err := runCLIStdinErr(t, vertexConnectKey+"\n", "ahoy", "connect", "work-gemini", "--api", "vertex",
				"--base-url", base, "--model", "gemini-2.5-flash", "--home", "abcd")
			if err == nil {
				t.Fatalf("ahoy connect succeeded:\n%s", out)
			}
			msg := string(out) + err.Error()
			if strings.Contains(msg, vertexConnectKey) || !strings.Contains(msg, tc.hint) || !strings.Contains(msg, "nothing was written") {
				t.Fatalf("refusal:\n%s", msg)
			}
			if v.calls.Load() != 1 {
				t.Fatalf("%d calls, want the one verification", v.calls.Load())
			}
			for _, name := range []string{"credentials.json", "config.json"} {
				if _, err := os.Lstat(abcdhome.Path(os.Getenv("HOME"), name)); err == nil {
					t.Fatalf("a refused setup wrote %s", name)
				}
			}
		})
	}
}

// TestAhoyConnectVertexRefusalsComeBeforeTheKey is criterion 3 and the
// setup's refusals: at a terminal, where the key would be read on hidden
// input, each is refused with exit 2 before the key is asked for and before
// any call.
func TestAhoyConnectVertexRefusalsComeBeforeTheKey(t *testing.T) {
	// A vertex setup with no model is not refused at a terminal: the model
	// is typed there (TestAhoyConnectVertexOffATerminalOffersNoPicker keeps
	// the refusal off one).
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"base url and project", []string{"--api", "vertex", "--base-url", "BASE", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "abcd"}, "never both"},
		{"base url and location", []string{"--api", "vertex", "--base-url", "BASE", "--location", "global", "--model", "gemini-2.5-flash", "--home", "abcd"}, "never both"},
		{"home none", []string{"--api", "vertex", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "none"}, "never none"},
		{"stream usage", []string{"--api", "vertex", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "abcd", "--stream-usage=false"}, "stream_usage is refused"},
		{"guide", []string{"--api", "vertex", "--guide"}, "OpenAI-compatible provider alone"},
		{"guide with a project", []string{"--guide", "--project", "my-proj-1"}, "OpenAI-compatible provider alone"},
		{"malformed project", []string{"--api", "vertex", "--project", "My_Proj", "--model", "gemini-2.5-flash", "--home", "abcd"}, "project id"},
		{"malformed location", []string{"--api", "vertex", "--project", "my-proj-1", "--location", "europe west4", "--model", "gemini-2.5-flash", "--home", "abcd"}, "location"},
		{"project on openai", []string{"--base-url", "BASE", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "abcd"}, "derive a vertex block's address"},
		{"unknown kind", []string{"--api", "bedrock", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "abcd"}, "is not one of openai | vertex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			v, base := loopbackVertex(t, http.StatusOK, vertexOK())
			term := atTerminal(t, vertexConnectKey, nil)
			args := []string{"ahoy", "connect", "work-gemini"}
			for _, a := range tc.args {
				args = append(args, strings.ReplaceAll(a, "BASE", base))
			}
			out, err := runCLIErr(t, args...)
			if err == nil {
				t.Fatalf("ahoy connect succeeded:\n%s", out)
			}
			if code := exitCode(err); code != 2 {
				t.Fatalf("exit %d, want 2: %v", code, err)
			}
			if msg := string(out) + err.Error(); !strings.Contains(msg, tc.want) {
				t.Fatalf("refusal does not say %q:\n%s", tc.want, msg)
			}
			if term.reads != 0 || v.calls.Load() != 0 {
				t.Fatalf("the key was asked for %d time(s) and %d call(s) made before the refusal", term.reads, v.calls.Load())
			}
		})
	}
}

// TestAhoyConnectVertexOffATerminalOffersNoPicker: a piped vertex setup with
// no --model is told to name one, never to run the command in a terminal to
// pick from the models the service lists, since the kind lists none.
func TestAhoyConnectVertexOffATerminalOffersNoPicker(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	v, _ := loopbackVertex(t, http.StatusOK, vertexOK())
	out, err := runCLIStdinErr(t, vertexConnectKey+"\n", "ahoy", "connect", "work-gemini", "--api", "vertex",
		"--project", "my-proj-1", "--home", "abcd")
	if err == nil {
		t.Fatalf("ahoy connect succeeded:\n%s", out)
	}
	if code := exitCode(err); code != 2 {
		t.Fatalf("exit %d, want 2: %v", code, err)
	}
	msg := string(out) + err.Error()
	if !strings.Contains(msg, "name a model with --model") || strings.Contains(msg, "pick one") {
		t.Fatalf("refusal off a terminal:\n%s", msg)
	}
	if v.calls.Load() != 0 {
		t.Fatalf("%d call(s) made before the refusal", v.calls.Load())
	}
}

// TestAhoyConnectRefusesADeniedModelBeforeTheKey: a model the machine's
// denylist refuses is refused at a terminal before the key is asked for, for
// every kind, naming the entry, with no call made and nothing written.
func TestAhoyConnectRefusesADeniedModelBeforeTheKey(t *testing.T) {
	const denying = `{"oracle":{"denylist":["anthropic/*","gemini-2.5-flash"]}}`
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"openai", []string{"--base-url", "https://api.example.com/v1", "--model", "anthropic/claude-opus-4", "--home", "abcd"}},
		{"vertex", []string{"--api", "vertex", "--project", "my-proj-1", "--model", "gemini-2.5-flash", "--home", "abcd"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			cfg := abcdhome.Path(os.Getenv("HOME"), "config.json")
			if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cfg, []byte(denying), 0o600); err != nil {
				t.Fatal(err)
			}
			v, base := loopbackVertex(t, http.StatusOK, vertexOK())
			term := atTerminal(t, vertexConnectKey, nil)
			args := []string{"ahoy", "connect", "work-gemini"}
			for _, a := range tc.args {
				args = append(args, strings.ReplaceAll(a, "BASE", base))
			}
			out, err := runCLIErr(t, args...)
			if err == nil {
				t.Fatalf("ahoy connect succeeded:\n%s", out)
			}
			if code := exitCode(err); code != 2 {
				t.Fatalf("exit %d, want 2: %v", code, err)
			}
			if msg := string(out) + err.Error(); !strings.Contains(msg, "oracle.denylist refuses") {
				t.Fatalf("refusal does not name the denylist:\n%s", msg)
			}
			if term.reads != 0 || v.calls.Load() != 0 {
				t.Fatalf("the key was asked for %d time(s) and %d call(s) made before the refusal", term.reads, v.calls.Load())
			}
			if raw, _ := os.ReadFile(cfg); string(raw) != denying {
				t.Fatalf("config.json changed: %s", raw)
			}
		})
	}
}

// TestAhoyConnectVertexMultiRegionNamesTheGatewayRoute: a multi-region
// location is refused before the key, naming the --base-url route that sets
// it up with the verification call, not a block written by hand.
func TestAhoyConnectVertexMultiRegionNamesTheGatewayRoute(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	v, _ := loopbackVertex(t, http.StatusOK, vertexOK())
	term := atTerminal(t, vertexConnectKey, nil)
	out, err := runCLIErr(t, "ahoy", "connect", "work-gemini", "--api", "vertex", "--project", "my-proj-1",
		"--location", "eu", "--model", "gemini-2.5-flash", "--home", "abcd")
	if err == nil {
		t.Fatalf("ahoy connect succeeded:\n%s", out)
	}
	msg := string(out) + err.Error()
	if !strings.Contains(msg, "--api vertex --base-url https://aiplatform.<us|eu>.rep.googleapis.com/v1/projects/<p>/locations/<loc>") ||
		strings.Contains(msg, "by hand") {
		t.Fatalf("multi-region refusal:\n%s", msg)
	}
	if term.reads != 0 || v.calls.Load() != 0 {
		t.Fatalf("the key was asked for %d time(s) and %d call(s) made before the refusal", term.reads, v.calls.Load())
	}
}
