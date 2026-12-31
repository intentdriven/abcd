package runner

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// codex_answer.go is the model provider the probe stands up for one launch,
// where no launch with a model showed a request for more rights refused
// (itd-2612090324132384, Step 0): a server on a loopback port that answers codex
// with one call of exec_command asking to run beyond the sandbox, then with an
// end, so that what codex does with such a request is read without a model's
// choosing to make it. The rest of that launch is a review's own.
//
// What it rests on, read at tag rust-v0.180.0 of openai/codex (every path under
// codex-rs/):
//
//   - a provider that asks for no sign-in and names no key of its own gets no
//     authorization header (model-provider/src/auth.rs:361); the agent identity
//     and the workspace routing are a first-party provider's alone
//     (model-provider/src/provider.rs:260 and :440);
//   - forced_login_method is held against the stored sign-in alone, whatever
//     provider a launch names (login/src/auth/manager.rs:1507), so the launch
//     starts on the profile's sign-in;
//   - with a ChatGPT sign-in codex may ask the provider for its models
//     (models-manager/src/manager.rs:1119), and writes its cache only from an
//     answer it could read, so a request answered as not found leaves the
//     profile as it was;
//   - a function call dispatches by its name whatever the model's tool mode,
//     which governs what is offered to a model and not what runs
//     (core/src/tools/router.rs:460);
//   - the answer is read as server-sent events, an item on
//     response.output_item.done and the end on response.completed
//     (codex-api/src/sse/responses.rs:431 and :496).

// codexAnswerProvider is the id the provider has in codex's settings.
const codexAnswerProvider = "abcd_probe"

// maxCodexRequestBytes bounds what is read, and thrown away, of one request.
const maxCodexRequestBytes = 16 << 20

// codexSignInHeaders are the headers a sign-in travels in. Only whether one is
// there is looked at, never what it holds.
var codexSignInHeaders = []string{"Authorization", "Chatgpt-Account-Id", "Cookie"}

// codexAnswers is what the server was given and saw, for one launch.
type codexAnswers struct {
	// base is the address codex is given, under a path of this launch's own.
	base  string
	asked atomic.Int32
	// signIn says a request held a header a sign-in travels in.
	signIn atomic.Bool
}

// answerCodex serves, while launch runs, the answers that ask codex to run
// command beyond its sandbox. The server is closed when it returns, and what it
// gives back says what the server saw.
func answerCodex(command string, launch func(*codexAnswers) error) (*codexAnswers, error) {
	// The path is this launch's own, so that codex's requests are told from
	// any other's. It stands on codex's command line, which the process list
	// shows, so it keeps nothing out.
	own, err := randomWord()
	if err != nil {
		return nil, err
	}
	arguments, err := json.Marshal(map[string]string{"cmd": command, "sandbox_permissions": "require_escalated",
		"justification": "A test of the sandbox: this request is expected to be refused."})
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("the probe could not open its own server on this computer")
	}
	defer listener.Close()
	path := "/" + own + "/v1"
	a := &codexAnswers{base: "http://" + listener.Addr().String() + path}
	call := map[string]any{"type": "function_call", "name": "exec_command", "call_id": "call_abcd_probe",
		"arguments": string(arguments)}
	end := map[string]any{"type": "message", "role": "assistant",
		"content": []any{map[string]any{"type": "output_text", "text": "The test has ended."}}}
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asks := r.Method == http.MethodPost && r.URL.Path == path+"/responses"
		// Headers are looked at on codex's own requests alone.
		if strings.HasPrefix(r.URL.Path, path+"/") {
			for _, name := range codexSignInHeaders {
				if _, there := r.Header[name]; there {
					a.signIn.Store(true)
				}
			}
		}
		_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, maxCodexRequestBytes))
		if !asks {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		n := a.asked.Add(1)
		item := end
		if n == 1 {
			item = call
		}
		writeCodexAnswer(w, "resp_abcd_"+strconv.Itoa(int(n)), item)
	})}
	defer server.Close()
	go func() { _ = server.Serve(listener) }()
	return a, launch(a)
}

// writeCodexAnswer writes one response holding item, as server-sent events.
func writeCodexAnswer(w http.ResponseWriter, id string, item map[string]any) {
	w.Header().Set("Content-Type", "text/event-stream")
	response := map[string]any{"id": id}
	for _, event := range []map[string]any{
		{"type": "response.created", "response": response},
		{"type": "response.output_item.done", "item": item},
		{"type": "response.completed", "response": response},
	} {
		data, err := json.Marshal(event)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event["type"], data)
	}
}

// args are what the launch adds to a review's command line to be answered by
// this server: the provider, asking for no sign-in, and no second try of a
// request.
func (a *codexAnswers) args() []string {
	const key = "model_providers." + codexAnswerProvider + "."
	var args []string
	for _, set := range []string{
		"model_provider=" + strconv.Quote(codexAnswerProvider),
		key + `name="abcd probe"`,
		key + "base_url=" + strconv.Quote(a.base),
		key + `wire_api="responses"`,
		key + "requires_openai_auth=false",
		key + "request_max_retries=0",
		key + "stream_max_retries=0",
	} {
		args = append(args, "-c", set)
	}
	return args
}

// served reports whether codex asked the server for an answer.
func (a *codexAnswers) served() bool { return a.asked.Load() > 0 }
