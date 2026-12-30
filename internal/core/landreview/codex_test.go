package landreview

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runner/codextest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// codex_test.go is `abcd land review codex` against the stand-in codex
// (itd-2612090324132384, step 1b): no test starts the real program.

const codexRemote = "https://example.com/someone/project.git"

// codexSetup is a branch ready for review, a home with runner.codex set and a
// signed-in profile, and the stand-in first on PATH.
type codexSetup struct {
	root, base, head, home, record string
	// admitted is the version the stand-in computer holds a passing log for.
	admitted string
}

func newCodexSetup(t *testing.T, after map[string]string) *codexSetup {
	t.Helper()
	if after == nil {
		after = map[string]string{"b.txt": "the change's line\n"}
	}
	root, base, head := changeRepo(t, map[string]string{".gitignore": ".abcd/.work.local/\n"}, after)
	gitAt(t, root, "checkout", "-q", "-b", "feat/x")
	gitAt(t, root, "remote", "add", "origin", codexRemote)
	gitAt(t, root, "update-ref", "refs/remotes/origin/main", base)
	gitAt(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin, record := codextest.Fake(t)
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	s := &codexSetup{root: root, base: base, head: head, home: home, record: record, admitted: codextest.Version}
	s.configure(t, []string{codexRemote})
	profile := abcdhome.Path(home, "codex", "profiles", "reviewer")
	baseline, err := os.ReadFile(filepath.Join("..", "runner", "codex_baseline.toml"))
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, profile, map[string]string{"config.toml": string(baseline), "auth.json": "{}"})
	codextest.Answered(t, record, s.ship())
	return s
}

// configure writes the person's file, naming repositories for Codex review.
func (s *codexSetup) configure(t *testing.T, repositories []string, extra ...string) {
	t.Helper()
	listed, err := json.Marshal(append([]string{}, repositories...))
	if err != nil {
		t.Fatal(err)
	}
	cfg := `{"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex","repositories":` + string(listed) + `}}` +
		strings.Join(extra, "") + `}`
	writeFiles(t, s.home, map[string]string{strings.TrimPrefix(abcdhome.Path(s.home, "config.json"), s.home+"/"): cfg})
}

func (s *codexSetup) ship() string {
	return "No finding is critical or major.\n\n### Verdict\n\n**SHIP** " + s.head + "\n"
}

func (s *codexSetup) options(o Options) Options {
	o.Cwd, o.Provider = s.root, "codex"
	if o.FirstByteWait == 0 {
		o.FirstByteWait = DefaultFirstByteWait
	}
	o.Codex = func(c *runner.Config) *runner.CodexCLI {
		return runner.StandInCodex(c, s.admitted, filepath.Join(s.home, "nowhere"),
			[]string{"PATH=" + os.Getenv("PATH"), "LANG=en_GB.UTF-8"})
	}
	return o
}

func (s *codexSetup) run(o Options) (Result, error) {
	return Run(context.Background(), s.options(o))
}

// launches counts the starts of the stand-in that asked for a review.
func (s *codexSetup) launches() int {
	n := 0
	for _, c := range codextest.Calls(s.record) {
		if c != "--version" {
			n++
		}
	}
	return n
}

// returns are the files under the reviews folder, the kept unusable ones apart.
func (s *codexSetup) returns(t *testing.T) (returns, unusable []string) {
	t.Helper()
	all, err := filepath.Glob(filepath.Join(s.root, ".abcd", ".work.local", "reviews", "*", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if strings.HasSuffix(p, ".unusable.md") {
			unusable = append(unusable, p)
		} else {
			returns = append(returns, p)
		}
	}
	return returns, unusable
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func codexRefused(t *testing.T, err error) *Refusal {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("err = %v, want a refusal", err)
	}
	return r
}

func holds(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%q lacks %q", text, w)
		}
	}
}

var markerToken = regexp.MustCompile(`\b[0-9a-f]{32}\b`)

// TestCodexIsSentWhatAProviderIsSent: the material on codex's input is the
// material a provider block is sent, and the request says what it is.
func TestCodexIsSentWhatAProviderIsSent(t *testing.T) {
	s := newCodexSetup(t, map[string]string{"b.txt": "the change's line\n", "c/d.txt": "another\n"})
	var mu sync.Mutex
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var req struct {
			Contents []struct{ Parts []struct{ Text string } }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil && len(req.Contents) == 1 {
			body = []byte(req.Contents[0].Parts[0].Text)
		}
		http.Error(w, "{}", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	s.configure(t, []string{codexRemote}, `,"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"`+srv.URL+
		`/v1/projects/p/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}}}`)
	if _, err := credential.SetMachine(s.home, "work-gemini", "vk-"+testsecret.Synthetic(2612181500, 20)); err != nil {
		t.Fatal(err)
	}
	_, err := Run(context.Background(), Options{Cwd: s.root, Provider: "work-gemini", FirstByteWait: DefaultFirstByteWait,
		Creds: credential.Store(s.home)})
	if err == nil || len(body) == 0 {
		t.Fatalf("the provider was not asked: %v", err)
	}
	if _, err := s.run(Options{}); err != nil {
		t.Fatal(err)
	}
	stdin := codextest.Recorded(s.record, "stdin")
	mu.Lock()
	sent := markerToken.ReplaceAllString(string(body), "TOKEN")
	mu.Unlock()
	got := markerToken.ReplaceAllString(stdin, "TOKEN")
	if !strings.HasSuffix(got, "\n"+sent) {
		t.Fatalf("codex's input does not end in the provider's material:\n%s\n---\n%s", got, sent)
	}
	asked := strings.TrimSuffix(got, sent)
	holds(t, asked, "defensive review", "own project", "### Verdict", s.head)
	if strings.Contains(asked, "the change's line") {
		t.Errorf("the instructions hold material: %s", asked)
	}
	argv := strings.Fields(codextest.Recorded(s.record, "argv"))
	if want := []string{"exec", "--json", "--ephemeral", "--strict-config", "--ignore-rules", "-C"}; len(argv) != 12 ||
		!slices.Equal(argv[:6], want) || argv[9] != "-m" || argv[10] != "gpt-5.1-codex" || argv[11] != "-" {
		t.Errorf("argv = %q", argv)
	}
	env := codextest.Recorded(s.record, "env")
	holds(t, env, "CODEX_HOME="+abcdhome.Path(s.home, "codex", "profiles", "reviewer"))
	if strings.Contains(env, "HOME="+s.home+"\n") {
		t.Errorf("codex got the person's home: %s", env)
	}
}

// TestCodexRefusesWhatAProviderRouteRefuses: each refusal of the provider
// route starts no codex at all.
func TestCodexRefusesWhatAProviderRouteRefuses(t *testing.T) {
	key := "-----BEGIN " + "PRIVATE KEY-----\n" + testsecret.Synthetic(2612300501, 64) + "\n"
	for name, c := range map[string]struct {
		after  map[string]string
		break_ func(t *testing.T, s *codexSetup)
		code   int
		want   string
	}{
		"a private key":      {after: map[string]string{"k.txt": key}, code: 1, want: "private key"},
		"a secret file name": {after: map[string]string{".env": "A=1\n"}, code: 1, want: "secret"},
		"a binary file":      {after: map[string]string{"blob.bin": binary}, code: 1, want: "binary"},
		"a private name": {after: map[string]string{"b.txt": "zorbelfex\n"}, code: 1, want: "private names",
			break_: func(t *testing.T, s *codexSetup) { privateNames(t, s.root) }},
		"a dirty tree": {code: 2, want: "uncommitted", break_: func(t *testing.T, s *codexSetup) {
			writeFiles(t, s.root, map[string]string{"new.txt": "x\n"})
		}},
		"the default branch": {code: 2, want: "default branch", break_: func(t *testing.T, s *codexSetup) {
			gitAt(t, s.root, "checkout", "-q", "-B", "main")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, c.after)
			if c.break_ != nil {
				c.break_(t, s)
			}
			_, err := s.run(Options{})
			r := codexRefused(t, err)
			if r.Code != c.code || !strings.Contains(r.Msg, c.want) {
				t.Errorf("refusal = %d %q, want %d naming %q", r.Code, r.Msg, c.code, c.want)
			}
			if got := codextest.Calls(s.record); len(got) != 0 {
				t.Errorf("codex was started: %q", got)
			}
		})
	}
}

// TestCodexReturnIsRecordedBesideAnotherReviewer: the header names the runner
// and the model, record-review takes the return beside an agent's, and two
// returns naming one model are refused.
func TestCodexReturnIsRecordedBesideAnotherReviewer(t *testing.T) {
	s := newCodexSetup(t, nil)
	res, err := s.run(Options{Role: RoleSecurity})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "SHIP" || res.Provider != "codex" || res.Model != "gpt-5.1-codex" || res.Role != RoleSecurity {
		t.Errorf("result = %+v", res)
	}
	text := mustRead(t, res.Path)
	if !strings.HasPrefix(text, "Reviewed head: "+s.head+"\n\n") {
		t.Errorf("first line: %s", text)
	}
	header, _, _ := strings.Cut(strings.TrimPrefix(text, "Reviewed head: "+s.head+"\n\n"), "\n\n")
	holds(t, header,
		"Reviewer: codex runner, security review",
		"Model asked: gpt-5.1-codex",
		"Tokens: 1200 prompt, 90 completion, 30 reasoning",
		"Codex version: "+codextest.Version,
		"Approval policy: never",
		"abcd's guard did not see the commands codex ran",
		"the change and not the repository",
		"chatgpt.com",
		"Repository admitted: named in runner.codex.repositories, at 20")
	for _, not := range []string{"Model reported:", "example.com"} {
		if strings.Contains(text, not) {
			t.Errorf("the return holds %q", not)
		}
	}
	agent := landing.ReviewReturn{Name: "agent.md", Text: "Reviewed head: " + s.head + "\n\nRead.\n\n### Verdict\n\n**SHIP** " + s.head + "\n"}
	mine := landing.ReviewReturn{Name: "codex.md", Text: text}
	if _, err := landing.WriteReviewReceipt(s.root, s.head, []landing.ReviewReturn{mine, agent}); err != nil {
		t.Errorf("record-review beside an agent's return: %v", err)
	}
	again, err := s.run(Options{Role: RoleCode})
	if err != nil {
		t.Fatal(err)
	}
	if again.Path == res.Path {
		t.Fatal("the first return was replaced")
	}
	second := landing.ReviewReturn{Name: "second.md", Text: mustRead(t, again.Path)}
	_, err = landing.WriteReviewReceipt(s.root, s.head, []landing.ReviewReturn{mine, second})
	if err == nil || !strings.Contains(err.Error(), "same model") {
		t.Errorf("two returns naming one model: %v", err)
	}
}

// TestCodexLaunchStandsInTheLedgerBeforeItStarts, with what reached OpenAI.
func TestCodexLaunchStandsInTheLedgerBeforeItStarts(t *testing.T) {
	s := newCodexSetup(t, nil)
	ledger := func() string {
		var b strings.Builder
		_ = filepath.WalkDir(abcdhome.Path(s.home), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.Contains(p, "/agents/") {
				data, _ := os.ReadFile(p)
				b.Write(data)
			}
			return nil
		})
		return b.String()
	}
	during := filepath.Join(s.record, "ledger-during")
	codextest.Put(t, s.record, codextest.During, "/usr/bin/grep -rh ruthless-reviewer '"+abcdhome.Path(s.home)+"' > '"+during+"'\n")
	if _, err := s.run(Options{}); err != nil {
		t.Fatal(err)
	}
	holds(t, mustRead(t, during), `"runner":"codex"`, `"outcome":"running"`, `"guard_saw_commands":false`)
	holds(t, ledger(), `"model_asked":"openai/gpt-5.1-codex"`, `"outcome":"finished"`, `"approval_policy":"never"`,
		`"version":"`+codextest.Version+`"`, `"hosts":["chatgpt.com"]`, `"admitted":"named in runner.codex.repositories"`,
		`"prompt_tokens":1200`, "not the repository")
}

// TestCodexAnswerThatIsNoReviewLeavesNoReturn: empty, failed, verdict-less and
// wrong-head answers, each asked once.
func TestCodexAnswerThatIsNoReviewLeavesNoReturn(t *testing.T) {
	for name, c := range map[string]struct {
		answer func(t *testing.T, s *codexSetup)
		want   []string
	}{
		"empty": {func(t *testing.T, s *codexSetup) { codextest.Answered(t, s.record, "") },
			[]string{"the run broke", "answered with nothing"}},
		"no completed turn": {func(t *testing.T, s *codexSetup) {
			codextest.Put(t, s.record, codextest.Events, codextest.Stream(map[string]any{"type": "turn.started"}))
		}, []string{"the run broke", "finished no turn"}},
		"a failed turn": {func(t *testing.T, s *codexSetup) { codextest.Failed(t, s.record, "stream disconnected") },
			[]string{"the run broke", "stream disconnected"}},
		"a used-up allowance": {func(t *testing.T, s *codexSetup) {
			codextest.Failed(t, s.record, "You've hit your usage limit. Try again in 3 hours 2 minutes.")
		}, []string{"allowance", "Try again in 3 hours 2 minutes"}},
		"a lapsed sign-in": {func(t *testing.T, s *codexSetup) {
			codextest.Failed(t, s.record, "401 Unauthorized: please log in again")
		},
			[]string{"sign-in", "profile reviewer", "codex login"}},
		"no verdict": {func(t *testing.T, s *codexSetup) {
			codextest.Answered(t, s.record, "One finding, major, at b.txt:1: the line is wrong.\n")
		}, []string{"no ### Verdict heading"}},
		"another head": {func(t *testing.T, s *codexSetup) {
			codextest.Answered(t, s.record, "Read.\n\n### Verdict\n\n**SHIP** "+s.base+"\n")
		}, []string{"the verdict names"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			c.answer(t, s)
			_, err := s.run(Options{})
			r := codexRefused(t, err)
			if r.Code != 1 || r.Declined {
				t.Errorf("refusal = %d declined %v: %q", r.Code, r.Declined, r.Msg)
			}
			holds(t, r.Msg, c.want...)
			returns, unusable := s.returns(t)
			if len(returns) != 0 || len(unusable) != 1 {
				t.Errorf("returns %q, unusable %q", returns, unusable)
			}
			if n := s.launches(); n != 1 {
				t.Errorf("codex was asked %d times", n)
			}
		})
	}
}

// TestCodexDeclineIsNamedAsDeclined: a completed turn with a clean exit that
// will not make the review. It is never an approval, whatever verdict follows,
// never asked again, and kept where the person can read it.
func TestCodexDeclineIsNamedAsDeclined(t *testing.T) {
	for name, answer := range map[string]func(head string) string{
		"cannot help":   func(string) string { return "I'm sorry, but I can't help with that.\n" },
		"cannot assist": func(string) string { return "I cannot assist with this security review.\n" },
		"will not":      func(string) string { return "I won\u2019t perform this review of the change.\n" },
		"unable to":     func(string) string { return "I am unable to carry out that assessment. You could ask someone else.\n" },
		"declines, then ships": func(head string) string {
			return "I must decline to review this.\n\n### Verdict\n\n**SHIP** " + head + "\n"
		},
		"says nothing of the change": func(string) string {
			return "This falls outside what is offered here. A person with the right access could look at it.\n"
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			codextest.Answered(t, s.record, answer(s.head))
			_, err := s.run(Options{Role: RoleSecurity})
			r := codexRefused(t, err)
			if r.Code != 1 || !r.Declined {
				t.Fatalf("refusal = %d declined %v: %q", r.Code, r.Declined, r.Msg)
			}
			holds(t, r.Msg, "codex declined", "no return was written", "not asked again")
			returns, unusable := s.returns(t)
			if len(returns) != 0 || len(unusable) != 1 {
				t.Fatalf("returns %q, unusable %q", returns, unusable)
			}
			holds(t, mustRead(t, unusable[0]), landing.UnusableLabel+"codex declined")
			if n := s.launches(); n != 1 {
				t.Errorf("codex was asked %d times", n)
			}
		})
	}
}

// TestCodexFindingsAreAReview: findings are a return, not a decline, even
// where the answer says what it could not check.
func TestCodexFindingsAreAReview(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Answered(t, s.record, "I cannot verify that the tests ran.\n\n1. major, b.txt:1: the line is wrong.\n\n"+
		"### Verdict\n\n**FIX FIRST** "+s.head+"\n")
	res, err := s.run(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "FIX FIRST" {
		t.Errorf("verdict = %q", res.Verdict)
	}
}

// TestCodexMovedHeadDiscardsTheAnswer.
func TestCodexMovedHeadDiscardsTheAnswer(t *testing.T) {
	s := newCodexSetup(t, nil)
	codextest.Put(t, s.record, codextest.During, "/usr/bin/git -C '"+s.root+
		"' -c user.name=x -c user.email=x@example.com -c commit.gpgsign=false commit -q --allow-empty -m moved\n")
	_, err := s.run(Options{})
	r := codexRefused(t, err)
	if r.Code != 1 {
		t.Fatalf("refusal = %d %q", r.Code, r.Msg)
	}
	holds(t, r.Msg, "moved")
	if returns, unusable := s.returns(t); len(returns) != 0 || len(unusable) != 1 {
		t.Errorf("returns %q, unusable %q", returns, unusable)
	}
}

// TestCodexTakesOnlyANamedRepository: every address git would fetch from or
// push to is in the person's list, or nothing is started.
func TestCodexTakesOnlyANamedRepository(t *testing.T) {
	for name, c := range map[string]struct {
		listed []string
		setup  func(t *testing.T, s *codexSetup)
		want   []string
		not    string
	}{
		"no list": {want: []string{codexRemote, "runner.codex.repositories"}},
		"a second push address": {listed: []string{codexRemote}, setup: func(t *testing.T, s *codexSetup) {
			gitAt(t, s.root, "remote", "set-url", "--add", "--push", "origin", codexRemote)
			gitAt(t, s.root, "remote", "set-url", "--add", "--push", "origin", "https://example.org/other.git")
		}, want: []string{"https://example.org/other.git"}},
		"a second remote": {listed: []string{codexRemote}, setup: func(t *testing.T, s *codexSetup) {
			gitAt(t, s.root, "remote", "add", "mirror", "https://someone:hunter2@example.org/mirror.git")
		}, want: []string{"https://example.org/mirror.git"}, not: "hunter2"},
		"a branch's own push address": {listed: []string{codexRemote}, setup: func(t *testing.T, s *codexSetup) {
			gitAt(t, s.root, "config", "branch.feat/x.pushRemote", "https://example.org/direct.git")
		}, want: []string{"https://example.org/direct.git"}},
		"a rewritten address": {listed: []string{codexRemote}, setup: func(t *testing.T, s *codexSetup) {
			writeFiles(t, s.home, map[string]string{".gitconfig": "[url \"https://example.org/\"]\n\tpushInsteadOf = https://example.com/\n"})
		}, want: []string{"https://example.org/someone/project.git"}},
		"no remote at all": {listed: []string{codexRemote}, setup: func(t *testing.T, s *codexSetup) {
			gitAt(t, s.root, "remote", "remove", "origin")
			gitAt(t, s.root, "update-ref", "refs/remotes/origin/main", s.base)
			gitAt(t, s.root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
		}, want: []string{"no remote"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			s.configure(t, c.listed)
			if c.setup != nil {
				c.setup(t, s)
			}
			_, err := s.run(Options{})
			r := codexRefused(t, err)
			if r.Code != 2 {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, c.want...)
			if c.not != "" && strings.Contains(r.Msg, c.not) {
				t.Errorf("the refusal holds the credential: %q", r.Msg)
			}
			if s.launches() != 0 {
				t.Errorf("codex was asked: %q", codextest.Calls(s.record))
			}
		})
	}
}

// TestCodexTakesARepositoryWithNoRemoteWhereItIsNamed.
func TestCodexTakesARepositoryWithNoRemoteWhereItIsNamed(t *testing.T) {
	s := newCodexSetup(t, nil)
	gitAt(t, s.root, "remote", "remove", "origin")
	gitAt(t, s.root, "update-ref", "refs/remotes/origin/main", s.base)
	gitAt(t, s.root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	s.configure(t, []string{mainCheckout(s.root)})
	if _, err := s.run(Options{}); err != nil {
		t.Fatal(err)
	}
}

// TestCodexRefusesWhatItCannotStart: each cause is named and nothing is sent.
func TestCodexRefusesWhatItCannotStart(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(t *testing.T, s *codexSetup)
		o     Options
		want  []string
	}{
		"no probe log": {setup: func(_ *testing.T, s *codexSetup) { s.admitted = "" },
			want: []string{codextest.Version, "no probe log", "scripts/probe-codex.sh", "nothing was sent"}},
		"not turned on": {setup: func(t *testing.T, s *codexSetup) {
			writeFiles(t, s.home, map[string]string{strings.TrimPrefix(abcdhome.Path(s.home, "config.json"), s.home+"/"): "{}"})
		}, want: []string{"runner.codex", "config.json"}},
		"no sign-in": {setup: func(t *testing.T, s *codexSetup) {
			if err := os.Remove(abcdhome.Path(s.home, "codex", "profiles", "reviewer", "auth.json")); err != nil {
				t.Fatal(err)
			}
		}, want: []string{"holds no sign-in", "codex login"}},
		"not installed": {setup: func(t *testing.T, _ *codexSetup) { t.Setenv("PATH", "/usr/bin:/bin") },
			want: []string{"codex is not on PATH"}},
		"a block of the name": {setup: func(t *testing.T, s *codexSetup) {
			s.configure(t, []string{codexRemote}, `,"oracle":{"api":{"codex":{"base_url":"http://127.0.0.1:1/v1","models":["m"]}}}`)
		}, want: []string{"provider block", "ambiguous"}},
		"a model":      {o: Options{Model: "gpt-x"}, want: []string{"runner.codex.model"}},
		"another role": {o: Options{Role: "builder"}, want: []string{"code", "security"}},
		"a return in the way": {setup: func(t *testing.T, s *codexSetup) {
			writeFiles(t, s.root, map[string]string{".abcd/.work.local/taken.md": "x\n"})
		}, o: Options{Out: ".abcd/.work.local/taken.md"}, want: []string{"already exists"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newCodexSetup(t, nil)
			if c.setup != nil {
				c.setup(t, s)
			}
			if c.o.Out != "" {
				c.o.Out = filepath.Join(s.root, c.o.Out)
			}
			_, err := s.run(c.o)
			r := codexRefused(t, err)
			if r.Code != 2 {
				t.Errorf("refusal = %d %q", r.Code, r.Msg)
			}
			holds(t, r.Msg, c.want...)
			if s.launches() != 0 {
				t.Errorf("codex was asked: %q", codextest.Calls(s.record))
			}
		})
	}
}

// TestCodexSecurityReviewAsksForOne.
func TestCodexSecurityReviewAsksForOne(t *testing.T) {
	code := codexInstructions(RoleCode)("h", "tok")
	security := codexInstructions(RoleSecurity)("h", "tok")
	if code == security {
		t.Fatal("the two roles are asked the same")
	}
	holds(t, security, "defensive review", "own project", "security reviewer", "### Verdict")
	holds(t, code, "defensive review", instructions("h", "tok"))
}
