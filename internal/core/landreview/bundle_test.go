package landreview

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A role's review is held to the person's own oracle.bundles (bundle.go), as a
// build's connected review is.

// bundles writes v as oracle.bundles into the setup's configuration, and gives
// the project's own first commit.
func (p *providerSetup) bundles(t *testing.T, v string) string {
	t.Helper()
	first := gitAt(t, p.root, "rev-list", "--max-parents=0", "--first-parent", "HEAD")
	path := abcdhome.Path(p.home, "config.json")
	cfg, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	with := strings.Replace(string(cfg), `{"oracle":{`, `{"oracle":{"bundles":`+strings.ReplaceAll(v, "OWN", first)+`,`, 1)
	if err := os.WriteFile(path, []byte(with), 0o600); err != nil {
		t.Fatal(err)
	}
	return first
}

// listed is a project's entry whose code-review list holds entries.
func listed(entries string) string {
	return `{"projects":{"OWN":{"kinds":{"code_review":[` + entries + `]}}}}`
}

const wholeList = `"diff","commit_messages","path:**"`

func TestARoleReviewIsRefusedWhereTheListDoesNotAllowIt(t *testing.T) {
	other := strings.Repeat("a", 40)
	for name, c := range map[string]struct {
		bundles string
		says    []string
	}{
		"a project the list does not name": {`{"projects":{"` + other + `":{"cap_bytes":900000}}}`,
			[]string{"oracle.bundles", "not this one", "projects.", "OWN"}},
		"no diff":            {listed(`"commit_messages","path:**"`), []string{`add "diff"`}},
		"no commit messages": {listed(`"diff","path:**"`), []string{`add "commit_messages"`}},
		"no file the change leaves alone": {listed(`"diff","commit_messages","changed_files","path:a.txt","path:.gitignore"`),
			[]string{"docs/rules.txt", "reading tools", `"path:**"`}},
		"a changed file outside the paths": {listed(`"diff","commit_messages","path:docs/**","path:.gitignore"`),
			[]string{"b.txt", "changed_files"}},
		"an empty list": {listed(``), []string{`add "diff"`}},
		"over the cap":  {`{"cap_bytes":2000}`, []string{"cap of 2000", "oracle.bundles.cap_bytes"}},
		"over the project's cap": {`{"projects":{"OWN":{"cap_bytes":3000}}}`,
			[]string{"cap of 3000", ".cap_bytes"}},
		"a list that cannot be read": {`{"cap_bytes":"much"}`, []string{"oracle.bundles", "cap_bytes"}},
		"a part that is no part":     {listed(`"diff","everything"`), []string{"oracle.bundles", "no part"}},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			first := p.bundles(t, c.bundles)
			p.turns(p.passes("SHIP"))
			_, err := Run(context.Background(), p.options(t, RoleCode))
			if refusalCode(err) != 2 {
				t.Fatalf("%v", err)
			}
			for _, want := range c.says {
				if !strings.Contains(err.Error(), strings.ReplaceAll(want, "OWN", first)) {
					t.Errorf("the refusal lacks %q: %v", want, err)
				}
			}
			if n := len(p.s.requests()); n != 0 {
				t.Errorf("%d requests were sent", n)
			}
		})
	}
}

// With no list the review goes as it does without the setting, and a list that
// allows every file sends it too.
func TestARoleReviewTheListAllowsIsSent(t *testing.T) {
	for name, c := range map[string]struct{ bundles, says string }{
		"no list":                 {"", ""},
		"a cap and no project":    {`{"cap_bytes":900000}`, "cap of 900000 bytes (oracle.bundles.cap_bytes)"},
		"an entry with no list":   {`{"projects":{"OWN":{}}}`, ""},
		"a list of every file":    {listed(wholeList), "under the list oracle.bundles.projects."},
		"another role's list":     {`{"projects":{"OWN":{"kinds":{"security_review":[]}}}}`, ""},
		"changed files and paths": {listed(`"diff","commit_messages","changed_files","path:docs/**","path:.gitignore","path:a.txt"`), "under the list"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			if c.bundles != "" {
				p.bundles(t, c.bundles)
			}
			p.turns(p.passes("SHIP"))
			res, err := Run(context.Background(), p.options(t, RoleCode))
			if err != nil {
				t.Fatal(err)
			}
			text := mustRead(t, res.Path)
			if len(p.s.requests()) != 1 || res.Conversation.Cut != "" {
				t.Fatalf("%d requests, %+v", len(p.s.requests()), res.Conversation)
			}
			if has := strings.Contains(text, "\nList and cap: "); has != (c.says != "") || !strings.Contains(text, c.says) {
				t.Errorf("the return says the wrong thing of the list, want %q:\n%s", c.says, text)
			}
		})
	}
}

// The cap holds every request of the conversation.
func TestNoRequestOfARoleReviewPassesTheCap(t *testing.T) {
	p := newProviderSetup(t)
	// A file far larger than the cap leaves room for, which the model reads.
	big := strings.Repeat("a line the review might read in full, over and over\n", 4000)
	writeFiles(t, p.root, map[string]string{"big.txt": big})
	gitAt(t, p.root, "add", "-A")
	gitAt(t, p.root, "commit", "-q", "-m", "the change adds a large file")
	p.head = gitAt(t, p.root, "rev-parse", "HEAD")
	p.turns(p.passes("SHIP"))
	res, err := Run(context.Background(), p.options(t, RoleCode))
	if err != nil {
		t.Fatal(err)
	}
	first := p.sent(t, 0)
	size := len(first.instructions()) + len(first.material(t))
	limit := size + 40_000
	before := len(p.s.requests())
	p.bundles(t, `{"cap_bytes":`+strconv.Itoa(limit)+`}`)
	read := callPart("read_file", `{"path":"big.txt"}`)
	// Two rounds of three reads ask for more than the cap leaves room for.
	p.turns(calls(read, read, read), calls(read, read, read), p.passes("SHIP"))
	o := p.options(t, RoleCode)
	o.Out = t.TempDir() + "/second.md"
	res, err = Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	requests := p.s.requests()[before:]
	overhead := len(requests[0]) - size
	for i, r := range requests {
		if len(r)-overhead > limit {
			t.Errorf("request %d holds %d bytes of a cap of %d", i+1, len(r)-overhead, limit)
		}
	}
	if !strings.Contains(res.Conversation.Cut, "size cap") || res.Verdict != "SHIP" {
		t.Errorf("%d requests, %+v", len(requests), res.Conversation)
	}
}

// At the very edge of the cap the last request, with its tool calls turned off
// and its note, is within the cap too. An oversize model turn, past what was
// set aside for it, does not cost the run that request so long as one can be
// made to fit; where even a refused tool result has no space, nothing more goes
// out.
func TestTheLastRequestOfARoleReviewStaysUnderTheCap(t *testing.T) {
	// A turn longer than the room first kept for one.
	long := `{"text":"` + strings.Repeat("t", 20_000) + `"}`
	read := calls(long, callPart("read_file", `{"path":"b.txt"}`))
	setup := func(t *testing.T) *providerSetup {
		p := newProviderSetup(t)
		p.turns(read, p.passes("SHIP"))
		return p
	}
	// With no cap, the second request offers the tools: what it adds to the
	// first is the turn and its answer.
	p := setup(t)
	p.review(t, p.options(t, RoleCode))
	requests := p.s.requests()
	first := p.sent(t, 0)
	content := len(first.instructions()) + len(first.material(t))
	grown := len(requests[1]) - len(requests[0])
	for _, over := range []int{10, 100, 170, 250, 400, 1000} {
		t.Run(strconv.Itoa(over), func(t *testing.T) {
			p := setup(t)
			limit := content + grown + over
			p.bundles(t, `{"cap_bytes":`+strconv.Itoa(limit)+`}`)
			res, err := Run(context.Background(), p.options(t, RoleCode))
			requests := p.s.requests()
			for i, r := range requests {
				if n := content + len(r) - len(requests[0]); n > limit {
					t.Errorf("request %d holds %d bytes of a cap of %d", i+1, n, limit)
				}
			}
			// With room for the answer the review is had, its tools off.
			if over >= 400 && (err != nil || len(requests) != 2 || res.Verdict != "SHIP" ||
				!strings.Contains(res.Conversation.Cut, "size cap") || p.sent(t, 1).ToolConfig == nil) {
				t.Errorf("%d requests, %+v, %v", len(requests), res.Conversation, err)
			}
		})
	}
	t.Run("a turn past the cap", func(t *testing.T) {
		p := setup(t)
		p.bundles(t, `{"cap_bytes":`+strconv.Itoa(content+grown-1000)+`}`)
		res, err := Run(context.Background(), p.options(t, RoleCode))
		if refusalCode(err) != 1 || !strings.Contains(err.Error(), "size cap") || res.Path != "" || len(p.s.requests()) != 1 {
			t.Fatalf("%d requests, %v", len(p.s.requests()), err)
		}
		holds(t, p.record(t), "Rounds: 1\n", "Cost over all rounds: $", "Cut: ")
	})
}

// A review with no role reads no list.
func TestAReviewWithNoRoleReadsNoList(t *testing.T) {
	p := newProviderSetup(t)
	p.bundles(t, `{"cap_bytes":1,"projects":{"OWN":{"kinds":{"code_review":[]}}}}`)
	p.turns(saying("Nothing.\n\n### Verdict\n\n**SHIP** " + p.head + "\n"))
	o := p.options(t, "")
	o.Price = nil
	if _, err := Run(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	if len(p.s.requests()) != 1 {
		t.Fatalf("%d requests", len(p.s.requests()))
	}
}
