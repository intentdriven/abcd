package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// connectedAtValidate is a lane at validate with the connected review set up
// under the test's home against a stand-in on this computer, which answers
// SHIP and counts its requests. key says whether a key is stored.
func connectedAtValidate(t *testing.T, key bool) *atomic.Int32 {
	t.Helper()
	pluginRoot := repoRootForTest(t)
	repo := buildRepo(t)
	repo.Write("AGENTS.md", "# AGENTS.md\n\n- Run make check.\n")
	repo.Commit("conventions")
	t.Setenv("ABCD_PLUGIN_ROOT", pluginRoot)
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	laneAtValidate(t, repo)

	sent := &atomic.Int32{}
	head := regexp.MustCompile("which is `([0-9a-f]{40})`")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent.Add(1)
		sha := ""
		if m := head.FindStringSubmatch(string(b)); m != nil {
			sha = m[1]
		}
		ev, _ := json.Marshal(map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": "- none\n\n### Verdict\n\n**SHIP** " + sha + "\n"}}}, "finishReason": "STOP"}},
			"modelVersion":  "gemini-2.5-flash-001",
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "totalTokenCount": 46},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(srv.Close)
	writeMachineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{`+
		`"connected_review":{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"},`+
		`"api":{"work-gemini":{"api":"vertex","base_url":"`+srv.URL+
		`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}}}}`)
	if key {
		if _, err := credential.SetMachine(os.Getenv("HOME"), "work-gemini", "vk-"+testsecret.Synthetic(2612280104, 20)); err != nil {
			t.Fatal(err)
		}
	}
	return sent
}

type connectedStepJSON struct {
	Awaiting *struct {
		Role string `json:"role"`
	} `json:"awaiting"`
	Connected *struct {
		Status  string `json:"status"`
		Why     string `json:"why"`
		Verdict string `json:"verdict"`
	} `json:"connected"`
}

func connectedStep(t *testing.T) (connectedStepJSON, string) {
	t.Helper()
	code, out, errOut := implementCLI(t, "implement", "step", "--json")
	if code != 0 {
		t.Fatalf("step exited %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	var res connectedStepJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	return res, errOut
}

// TestImplementStepSaysTheConnectedReviewIsNotYetInUse: with no provider kind
// admitted the setting is named as not yet in use, nothing is sent and the
// host's reviewer takes the place.
func TestImplementStepSaysTheConnectedReviewIsNotYetInUse(t *testing.T) {
	sent := connectedAtValidate(t, true)
	res, errOut := connectedStep(t)
	if !strings.Contains(errOut, "oracle.connected_review is not yet in use") {
		t.Errorf("stderr does not say the setting is not yet in use: %q", errOut)
	}
	if res.Awaiting == nil || res.Awaiting.Role != "ruthless-reviewer" || res.Connected != nil {
		t.Fatalf("the host takes the place: %+v", res)
	}
	if n := sent.Load(); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
}

// TestImplementStepSendsTheConnectedReview: with the kind admitted, `implement
// step` sends the review itself, files the verdict at the place and says so.
func TestImplementStepSendsTheConnectedReview(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	sent := connectedAtValidate(t, true)
	res, errOut := connectedStep(t)
	if res.Awaiting != nil || res.Connected == nil || res.Connected.Status != "filed" || res.Connected.Verdict != "SHIP" {
		t.Fatalf("the step filed the connected review: %+v (%+v)\n%s", res, res.Connected, errOut)
	}
	if n := sent.Load(); n != 1 {
		t.Fatalf("requests = %d, want one", n)
	}
	if status := mustImplement(t, "implement", "status"); !strings.Contains(status, "ruthless-reviewer SHIP") {
		t.Fatalf("the status names the verdict the loop recorded:\n%s", status)
	}
}

// TestImplementStepSaysWhyTheConnectedReviewWaits: the text summary says the
// review waits, and a later step with a key sends it.
func TestImplementStepSaysWhyTheConnectedReviewWaits(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	sent := connectedAtValidate(t, false)
	text := mustImplement(t, "implement", "step")
	if !strings.Contains(text, "Connected review waiting") || strings.Contains(text, "Nothing moved") {
		t.Errorf("the summary does not say the connected review waits:\n%s", text)
	}
	full := mustImplement(t, "implement", "step", "--full")
	if !strings.Contains(full, "connected: ruthless-reviewer by work-gemini (gemini-2.5-flash): waiting") {
		t.Errorf("the full form does not name the connected review:\n%s", full)
	}
	if n := sent.Load(); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
}
