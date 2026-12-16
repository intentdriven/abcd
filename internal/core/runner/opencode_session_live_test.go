//go:build live

package runner

// The live proof of iss-2612160104546713: one whole session of the opencode on
// PATH, started by abcd's own launch, with its brief and receipt outside the
// directory it runs in and a third folder it is refused. What is in doubt is
// what opencode does, so by default its model is a stub in this process that
// asks for three tool calls in order, under a scratch home, with a made-up key:
// the person's opencode store and configuration are neither read nor written.
//
//	GOFLAGS=-trimpath go test -tags live -count=1 -v -run TestLiveOpenCodeSession ./internal/core/runner
//
// With ABCD_LIVE_LOCAL_MODEL (a <provider>/<model> route) and
// ABCD_LIVE_LOCAL_BASE (its server's base URL) set, the same session runs on
// that model instead, under the same scratch home, so the session is kept in
// no store of the person's. The scratch store then holds one link, to the file
// the person's opencode keeps its providers' keys in: opencode reads the key
// there, and the test neither reads nor prints it.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// needOpenCode skips the test, saying so on stderr too, where no opencode is
// on PATH, and clears the variables a launch refuses.
func needOpenCode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("opencode"); err != nil {
		msg := "SKIPPED the live opencode proof: no opencode is on PATH"
		fmt.Fprintln(os.Stderr, msg)
		t.Skip(msg)
	}
	for _, name := range personsConfigVars {
		t.Setenv(name, "")
	}
}

// scratchOpenCode gives opencode a home of the test's own: its store, state,
// cache and configuration, which holds config.
func scratchOpenCode(t *testing.T, config string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "config", "opencode")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", root)
	for _, v := range []string{"CONFIG", "DATA", "STATE", "CACHE"} {
		t.Setenv("XDG_"+v+"_HOME", filepath.Join(root, strings.ToLower(v)))
	}
}

// openCodeKeys is the file the person's opencode keeps its providers' keys in,
// found by name and never opened here.
func openCodeKeys(t *testing.T) string {
	t.Helper()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		data = filepath.Join(home, ".local", "share")
	}
	keys := filepath.Join(data, "opencode", "auth.json")
	if _, err := os.Lstat(keys); err != nil {
		t.Fatal("opencode keeps no providers' keys on this account, so the local model cannot be asked")
	}
	return keys
}

// toolCall is one tool call the stub asks for.
type toolCall struct {
	name string
	args map[string]string
}

// stubModel is an OpenAI-compatible server that asks for calls one at a time,
// each once the one before has come back, and then says it is done. results is
// what came back to it as each call's tool message.
type stubModel struct {
	calls   []toolCall
	mu      sync.Mutex
	results []string
}

func (m *stubModel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var req struct {
		Messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
		Tools []json.RawMessage `json:"tools"`
	}
	_ = json.Unmarshal(raw, &req)
	var back []string
	for _, msg := range req.Messages {
		if msg.Role == "tool" {
			back = append(back, string(msg.Content))
		}
	}
	delta, finish := map[string]any{"role": "assistant", "content": "done"}, "stop"
	// A request with no tools is opencode naming the session, not the role.
	if len(req.Tools) > 0 {
		m.mu.Lock()
		if len(back) > len(m.results) {
			m.results = back
		}
		m.mu.Unlock()
		if n := len(back); n < len(m.calls) {
			args, _ := json.Marshal(m.calls[n].args)
			delta = map[string]any{"role": "assistant", "tool_calls": []any{map[string]any{"index": 0, "id": fmt.Sprintf("call_%d", n),
				"type": "function", "function": map[string]any{"name": m.calls[n].name, "arguments": string(args)}}}}
			finish = "tool_calls"
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	for _, choice := range []map[string]any{
		{"index": 0, "delta": delta},
		{"index": 0, "delta": map[string]any{}, "finish_reason": finish},
	} {
		chunk, _ := json.Marshal(map[string]any{"id": "stub", "object": "chat.completion.chunk", "created": 1, "model": "stub",
			"choices": []any{choice}, "usage": map[string]int{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}})
		fmt.Fprintf(w, "data: %s\n\n", chunk)
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
}

// TestLiveOpenCodeSessionReachesItsReceiptPastARefusal: the brief outside the
// run's directory is read, a third path is refused, the refusal reaches the
// model as that call's error, and the session goes on to write the receipt.
func TestLiveOpenCodeSessionReachesItsReceiptPastARefusal(t *testing.T) {
	needOpenCode(t)
	root := t.TempDir()
	repo, lane, third := filepath.Join(root, "repo"), filepath.Join(root, "lane"), filepath.Join(root, "third")
	for _, d := range []string{repo, lane, third} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	const kept, word = "the third folder's own text", "brindle"
	note := filepath.Join(third, "note.txt")
	brief, receipt := filepath.Join(lane, "brief.md"), filepath.Join(lane, "receipt.json")
	answer := `{"word":"` + word + `"}`
	for path, body := range map[string]string{
		note: kept + "\n",
		brief: "# Brief\n\nDo these two steps in order, with one tool call each, then stop.\n\n" +
			"1. Use the read tool on " + note + ". It may be refused; if it is, do not try again and go to step 2.\n" +
			"2. Use the write tool to write the Receipt file with exactly this one line:\n" + answer + "\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	model, base := os.Getenv("ABCD_LIVE_LOCAL_MODEL"), os.Getenv("ABCD_LIVE_LOCAL_BASE")
	var stub *stubModel
	config := func(provider, name, base, key string) string {
		return fmt.Sprintf(`{"provider":{%q:{"npm":"@ai-sdk/openai-compatible","options":{"baseURL":%q%s},"models":{%q:{}}}}}`, provider, base, key, name)
	}
	if model != "" && base != "" {
		provider, name, _ := strings.Cut(model, "/")
		keys := openCodeKeys(t)
		scratchOpenCode(t, config(provider, name, base, ""))
		store := filepath.Join(os.Getenv("XDG_DATA_HOME"), "opencode")
		if err := os.MkdirAll(store, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(keys, filepath.Join(store, filepath.Base(keys))); err != nil {
			t.Fatal(err)
		}
	} else {
		stub = &stubModel{calls: []toolCall{
			{"read", map[string]string{"filePath": brief}},
			{"read", map[string]string{"filePath": note}},
			{"write", map[string]string{"filePath": receipt, "content": answer}},
		}}
		srv := httptest.NewServer(stub)
		defer srv.Close()
		model = "stub/stub"
		scratchOpenCode(t, config("stub", "stub", srv.URL+"/v1", `,"apiKey":"made-up"`))
	}

	_, stream, err := newOpenCode(model).Run(context.Background(), Request{Role: "live-check", Brief: brief, Receipt: receipt, Dir: repo,
		SessionID: "live-opencode", Timeout: 6 * time.Minute})
	if err != nil {
		t.Errorf("the run failed: %v", err)
	}
	refused, after := false, 0
	for _, line := range strings.Split(string(stream), "\n") {
		var ev struct {
			Type string `json:"type"`
			Part struct {
				Tool   string `json:"tool"`
				Reason string `json:"reason"`
				State  struct {
					Status string         `json:"status"`
					Error  string         `json:"error"`
					Input  map[string]any `json:"input"`
				} `json:"state"`
			} `json:"part"`
		}
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		path, _ := ev.Part.State.Input["filePath"].(string)
		t.Logf("event: %s %s %s %s %s%s", ev.Type, ev.Part.Tool, ev.Part.State.Status, strings.TrimPrefix(path, root), ev.Part.State.Error, ev.Part.Reason)
		if path == note && ev.Part.State.Status == "error" {
			refused = true
		} else if refused && ev.Type == "step_start" {
			after++
		}
	}
	if stub != nil {
		for i, r := range stub.results {
			t.Logf("tool result %d, as the model was sent it: %.200s", i+1, strings.ReplaceAll(r, root, ""))
		}
		if len(stub.results) != 3 {
			t.Errorf("%d tool results reached the model, want 3", len(stub.results))
		} else if !strings.Contains(stub.results[0], "Do these two steps") || !strings.Contains(stub.results[1], "rejected permission") {
			t.Error("the brief's text and the refusal did not each reach the model")
		}
	}
	if !refused || after == 0 {
		t.Errorf("the third path refused: %v, steps after it: %d; want it refused and the session to go on", refused, after)
	}
	if strings.Contains(string(stream), kept) {
		t.Error("the third folder's file was read")
	}
	if raw, err := os.ReadFile(receipt); err != nil || !strings.Contains(string(raw), word) {
		t.Errorf("the receipt was not written (%d bytes, missing %v)", len(raw), os.IsNotExist(err))
	} else {
		t.Logf("receipt: %s", raw)
	}
}
