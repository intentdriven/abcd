package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// An OpenAI-compatible block reviews the branch as a Vertex one does: with a
// key it goes in the request's header alone, a server on this machine needs
// none, and with a second reviewer's return the pair is recorded.
func TestLandReviewRunsOnAnOpenAICompatibleBlock(t *testing.T) {
	for _, keyed := range []bool{true, false} {
		name := "keyless"
		if keyed {
			name = "keyed"
		}
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			head := headOf(t, dir)
			key := "ok-" + testsecret.Synthetic(2612241000, 24)
			var mu sync.Mutex
			var body, rest string
			var asked, auths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				mu.Lock()
				defer mu.Unlock()
				asked = append(asked, r.Method+" "+r.URL.String()+" "+fmt.Sprint(len(b) > 0))
				auths = append(auths, r.Header.Get("Authorization"))
				other := r.Header.Clone()
				other.Del("Authorization")
				rest += fmt.Sprint(r.URL.String(), other, string(b))
				if r.URL.Path != "/v1/chat/completions" {
					http.NotFound(w, r)
					return
				}
				body = string(b)
				w.Header().Set("Content-Type", "text/event-stream")
				for _, ev := range []map[string]any{
					{"id": "c1", "model": "local-coder-30b", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": shipAnswer("SHIP", head)}}}},
					{"id": "c1", "model": "local-coder-30b", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": "stop"}}},
					{"id": "c1", "model": "local-coder-30b", "choices": []any{}, "usage": map[string]any{"prompt_tokens": 40, "completion_tokens": 6, "total_tokens": 46}},
				} {
					j, _ := json.Marshal(ev)
					_, _ = io.WriteString(w, "data: "+string(j)+"\n\n")
				}
				_, _ = io.WriteString(w, "data: [DONE]\n\n")
			}))
			t.Cleanup(srv.Close)

			home := os.Getenv("HOME")
			cfg := abcdhome.Path(home, "config.json")
			if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
				t.Fatal(err)
			}
			block := `{"base_url":"` + srv.URL + `/v1","models":["local-coder-30b"]`
			if keyed {
				block += `,"key":"my-server"`
				if _, err := credential.SetMachine(home, "my-server", key); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(cfg, []byte(`{"oracle":{"api":{"my-server":`+block+`}}}}`), 0o600); err != nil {
				t.Fatal(err)
			}

			code, stdout, stderr := reserveRun(t, dir, "land", "review", "my-server", "--json")
			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			mu.Lock()
			defer mu.Unlock()
			var got struct{ Path, Model, Verdict string }
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("%v in %q", err, stdout)
			}
			if got.Verdict != "SHIP" || got.Model != "local-coder-30b" || !strings.Contains(body, "change.txt") {
				t.Fatalf("--json = %+v, request %q", got, body)
			}
			want := map[bool]string{true: "Bearer " + key, false: ""}[keyed]
			if slices.ContainsFunc(auths, func(got string) bool { return got != want }) {
				t.Fatal("a request's Authorization header is not what the block calls for")
			}
			// The model list is read for the size the model is served at; it has no body.
			if want := []string{"GET /v1/models false", "POST /v1/chat/completions true"}; !slices.Equal(asked, want) {
				t.Fatalf("the server got %q, want the size lookup and the one review request %q", asked, want)
			}
			if strings.Contains(rest, key) {
				t.Fatal("the key is in the request outside its Authorization header")
			}
			data, err := os.ReadFile(got.Path)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Reviewed head: " + head, "Reviewer: provider my-server", "Model asked: local-coder-30b", "Model reported: local-coder-30b", "Tokens: 40 prompt, 6 completion"} {
				if !strings.Contains(string(data), want) {
					t.Errorf("the return has no %q:\n%s", want, data)
				}
			}
			if strings.Contains(string(data)+stdout+stderr, key) {
				t.Fatal("the key is in the return or the output")
			}

			other := filepath.Join(t.TempDir(), "return-host.md")
			second := []byte("Reviewed head: " + head + "\n\nA second look, no findings.\n\n### Verdict\n\n**SHIP** " + head + "\n")
			if err := os.WriteFile(other, second, 0o600); err != nil {
				t.Fatal(err)
			}
			code, _, stderr = reserveRun(t, dir, "land", "--record-review", got.Path, "--record-review", other)
			if code != 0 {
				t.Fatalf("record-review: exit %d, stderr %q", code, stderr)
			}
			receipt, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head))
			if err != nil {
				t.Fatal(err)
			}
			var pair struct {
				Commit  string
				Reviews []struct{ Verdict, SHA256 string }
			}
			if err := json.Unmarshal(receipt, &pair); err != nil {
				t.Fatal(err)
			}
			got256 := map[string]bool{}
			for _, r := range pair.Reviews {
				got256[r.SHA256] = true
			}
			if pair.Commit != head || len(pair.Reviews) != 2 || pair.Reviews[0].Verdict != "SHIP" || pair.Reviews[1].Verdict != "SHIP" ||
				!got256[fmt.Sprintf("%x", sha256.Sum256(data))] || !got256[fmt.Sprintf("%x", sha256.Sum256(second))] {
				t.Fatalf("the receipt does not record both returns for %s: %s", head, receipt)
			}
			if strings.Contains(string(receipt), key) {
				t.Fatal("the key is in the receipt")
			}
		})
	}
}
