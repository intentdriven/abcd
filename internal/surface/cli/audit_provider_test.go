package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// No provider is sent the audit of one intent (iss-2612231616037984,
// dcn-2612231620102695): its request carries the auditor's instructions and the intent's criteria, not
// the delivered code or its commit range, and a provider call has no tools, so
// the model cannot judge the delivery. A provider with no key is refused as one
// with a key is, and the way out is --route intent-auditor=host-decides.

// auditRefusalSays is what every refusal and warning of that audit names: the
// provider, the reason and the way out.
var auditRefusalSays = []string{"routed to provider openrouter", "does not carry the delivered code",
	"--route intent-auditor=host-decides"}

func wantSays(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("%q does not say %q", got, want)
		}
	}
}

// answeringAuditor is a stand-in that answers any audit request with a
// complete, schema-valid verdict: its criterion met or not, citing a file
// that does not exist.
func answeringAuditor(t *testing.T, met *bool) *chatFake {
	t.Helper()
	return newChatFake(t, "local-model", func(body string) string {
		hash := func(name string) string {
			m := regexp.MustCompile(name + `: (sha256:[0-9a-f]{64})`).FindStringSubmatch(body)
			if m == nil {
				return ""
			}
			return m[1]
		}
		v := conditionedVerdict(regexp.MustCompile(`rcp-[0-9a-f]{12}`).FindString(body))
		v = strings.Replace(v, "sha256:"+strings.Repeat("a", 64), hash("rubric_hash"), 1)
		v = strings.Replace(v, "sha256:"+strings.Repeat("b", 64), hash("prompt_hash"), 1)
		v = strings.ReplaceAll(v, "internal/core/intent/audit.go:230", "no/such/file.go:42")
		if !*met {
			v = notMet(v)
		}
		return v
	})
}

// notMet turns conditionedVerdict's one met criterion into an unmet one.
func notMet(v string) string {
	v = strings.Replace(v, `"verdict": "MET"`, `"verdict": "NOT_MET"`, 1)
	v = strings.Replace(v, `"MET": 1`, `"MET": 0`, 1)
	return strings.Replace(v, `"NOT_MET": 0`, `"NOT_MET": 1`, 1)
}

func issueCount(t *testing.T, root, state string) int {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(root, ".abcd", "work", "issues", state, "iss-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	return len(m)
}

func readString(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// hostVerdict writes a not-met or met verdict answering the request at
// requestRel, as the host's auditor would, and returns the file's path.
func hostVerdict(t *testing.T, root, requestRel, receiptID string, met bool) string {
	t.Helper()
	v := echoRequestPolicy(t, root, requestRel, conditionedVerdict(receiptID))
	if !met {
		v = notMet(v)
	}
	path := filepath.Join(t.TempDir(), "verdict.json")
	if err := os.WriteFile(path, []byte(v), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type emittedAudit struct {
	ReceiptID   string `json:"receipt_id"`
	RequestPath string `json:"request_path"`
}

// TestAProviderIsSentNoAuditOfOneIntent: an audit that failed leaves an
// open major issue. With the auditor then routed to a provider, keyed or not,
// `intent audit <itd-N>` exits 2 with no call and nothing written, so a
// complete "all met" answer from a model that never saw the delivery cannot
// close that issue. --route intent-auditor=host-decides runs the request and
// the ingest on the host.
func TestAProviderIsSentNoAuditOfOneIntent(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		t.Run(map[bool]string{false: "keyless", true: "keyed"}[keyed], func(t *testing.T) {
			srcRoot := repoRootFromTest(t)
			root := intentTestRepo(t)
			t.Setenv("ABCD_PLUGIN_ROOT", srcRoot)
			record := filepath.Join(root, ".abcd", "development", "intents", "shipped", "itd-10-alpha.md")
			writeRepoFile(t, root, ".abcd/development/intents/shipped/itd-10-alpha.md", conditionedIntent)

			var first emittedAudit
			if err := json.Unmarshal(runCLI(t, "intent", "audit", "itd-10", "--json"), &first); err != nil {
				t.Fatal(err)
			}
			runCLI(t, "intent", "audit", "ingest", "--verdict-json", hostVerdict(t, root, first.RequestPath, first.ReceiptID, false))
			if issueCount(t, root, "open") != 1 {
				t.Fatalf("the unmet criterion filed %d open issue(s), want 1", issueCount(t, root, "open"))
			}

			met := true
			p := answeringAuditor(t, &met)
			pointMachine(t, os.Getenv("HOME"), p.srv.URL, keyed, "", "intent-auditor")
			request := filepath.Join(root, first.RequestPath)
			recordBefore, requestBefore := readString(t, record), readString(t, request)

			_, _, err := runCLISplit(t, "intent", "audit", "itd-10", "--json")
			if exitCodeOf(err) != 2 {
				t.Errorf("err = %v, want exit 2", err)
			} else {
				wantSays(t, err.Error(), auditRefusalSays...)
			}
			if n := p.calls.Load(); n != 0 {
				t.Errorf("provider called %d times", n)
			}
			if readString(t, record) != recordBefore || readString(t, request) != requestBefore {
				t.Error("the refused audit wrote to the record or its request")
			}
			if issueCount(t, root, "open") != 1 || issueCount(t, root, "resolved") != 0 {
				t.Errorf("open %d, resolved %d; want the failed audit's issue still open",
					issueCount(t, root, "open"), issueCount(t, root, "resolved"))
			}

			// A verdict the host produced is refused while the route names the
			// provider, and the refusal no longer says abcd sends the step there.
			verdict := hostVerdict(t, root, first.RequestPath, first.ReceiptID, true)
			_, _, err = runCLISplit(t, "intent", "audit", "ingest", "--verdict-json", verdict)
			if exitCodeOf(err) != 2 {
				t.Errorf("err = %v, want exit 2", err)
			} else {
				wantSays(t, err.Error(), auditRefusalSays...)
				if strings.Contains(err.Error(), "abcd sends the step there") {
					t.Errorf("the ingest's refusal still says the step is sent: %v", err)
				}
			}

			// The way out: the request and the ingest on the host.
			stdout, stderr, err := runCLISplit(t, "intent", "audit", "itd-10", "--json", "--route", "intent-auditor=host-decides")
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			var rr oracle.RequestRouting
			member(t, []byte(stdout), "routing", &rr)
			var again emittedAudit
			if err := json.Unmarshal([]byte(stdout), &again); err != nil || rr.Connection != oracle.Harness {
				t.Fatalf("routing = %+v, %v; want the harness", rr, err)
			}
			_, stderr, err = runCLISplit(t, "intent", "audit", "ingest", "--route", "intent-auditor=host-decides",
				"--verdict-json", hostVerdict(t, root, again.RequestPath, again.ReceiptID, true))
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			if p.calls.Load() != 0 || issueCount(t, root, "resolved") != 1 {
				t.Errorf("calls %d, resolved %d; want the host's verdict ingested and no call", p.calls.Load(), issueCount(t, root, "resolved"))
			}
		})
	}
}

// TestAProviderIsSentNoOwedAudit is the same rule on the drain: `intent
// audit --owed` with the auditor on a provider exits 2 with no call and
// nothing written, every review stays owed, and the host route runs the step.
func TestAProviderIsSentNoOwedAudit(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		t.Run(map[bool]string{false: "keyless", true: "keyed"}[keyed], func(t *testing.T) {
			srcRoot := repoRootFromTest(t)
			repo := drainRepo(t)
			t.Setenv("ABCD_PLUGIN_ROOT", srcRoot)
			head := filepath.Join(repo, filepath.FromSlash(cliShipped), "itd-21-s.md")
			before := readString(t, head)
			p := newChatFake(t, "local-model", func(string) string { return "{}" })
			pointMachine(t, os.Getenv("HOME"), p.srv.URL, keyed, "", "intent-auditor")

			_, _, err := runCLISplit(t, "intent", "audit", "--owed")
			if exitCodeOf(err) != 2 {
				t.Errorf("err = %v, want exit 2", err)
			} else {
				wantSays(t, err.Error(), auditRefusalSays...)
			}
			if n := p.calls.Load(); n != 0 {
				t.Errorf("provider called %d times", n)
			}
			if readString(t, head) != before {
				t.Error("the refused drain wrote to the head's record")
			}
			if m, _ := filepath.Glob(filepath.Join(repo, ".abcd", ".work.local", "reviews", "*")); len(m) != 0 {
				t.Errorf("the refused drain wrote %v", m)
			}

			out, stderr, err := runCLISplit(t, "intent", "audit", "--owed", "--route", "intent-auditor=host-decides")
			if err != nil {
				t.Fatalf("%v\n%s", err, stderr)
			}
			if !strings.Contains(out, "next: itd-21") || !strings.Contains(out, "runs no reviewer") || p.calls.Load() != 0 {
				t.Errorf("calls %d, drain render:\n%s", p.calls.Load(), out)
			}
			// The routing given goes on both commands the drain prints:
			// without it they take the machine's route and are refused.
			wantSays(t, out, "`abcd intent audit ingest --verdict-json <file> --route intent-auditor=host-decides`",
				"`abcd intent audit --owed --route intent-auditor=host-decides`")
		})
	}
}

// TestSpecCloseSendsNoReviewAndTheCloseStands: the close ships the intent and
// makes its audit owed. With the auditor on a provider, keyed or not, nothing
// is sent: one warning names the reason and the command that runs the audit on
// the host (iss-2612231616037984).
func TestSpecCloseSendsNoReviewAndTheCloseStands(t *testing.T) {
	srcRoot := repoRootFromTest(t)
	for _, keyed := range []bool{false, true} {
		t.Run(map[bool]string{false: "keyless", true: "keyed"}[keyed], func(t *testing.T) {
			repo := specCloseWorld(t)
			t.Setenv("ABCD_PLUGIN_ROOT", srcRoot)
			met := true
			p := answeringAuditor(t, &met)
			pointMachine(t, os.Getenv("HOME"), p.srv.URL, keyed, "", "intent-auditor")
			_, stderr := closeRequest(t, repo)
			wantSays(t, stderr, append([]string{"WARNING", "the close stands, the review stays owed",
				"`abcd intent audit itd-10 --route intent-auditor=host-decides`"}, auditRefusalSays...)...)
			if n := p.calls.Load(); n != 0 {
				t.Errorf("provider called %d times", n)
			}
			record := readString(t, filepath.Join(repo, filepath.FromSlash(cliShipped), "itd-10-alpha.md"))
			if !strings.Contains(record, "<!-- abcd-review: OWED receipt=rcp-") {
				t.Errorf("the review is not left owed:\n%s", record)
			}
		})
	}
}

// TestConnectUseSaysTheRouteItRemoves: choosing a provider's uses removes its
// auditor route, which the consistency pass still uses, so the text output
// names what was removed, not the JSON alone.
func TestConnectUseSaysTheRouteItRemoves(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, "", nil)
	pointMachine(t, os.Getenv("HOME"), "http://127.0.0.1:9", false, "", "intent-auditor")
	stdout, stderr, err, _ := runConnect(t, "", "openrouter", "--use", "readings")
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr)
	}
	wantSays(t, stdout, "Routes to openrouter removed:", "oracle.roles.intent-auditor")
	if cfg := machineConfig(t); strings.Contains(cfg, "intent-auditor") {
		t.Errorf("the auditor route was kept:\n%s", cfg)
	}
}
