package loop

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// What a provider elsewhere may be sent: the person's list of providers, and
// the list of parts and size cap their own file holds for a project
// (spc-2612281014127771 step 6, dcn-2610020000000022, dcn-2610020000000023,
// dcn-2612280908220836). The reading of the file and the assembly are tested
// where they stand; a run is built here only for what the loop adds.

// personsFile is the person's configuration as a test of step 6 writes it. A
// zero member is the usual one.
type personsFile struct {
	// project is the block's project segment, "my-proj" when "".
	project string
	// key is the credential the block names, "work-gemini" when "".
	key string
	// unlisted leaves the provider out of the providers files may reach.
	unlisted bool
	// bundles is oracle.bundles, none when "".
	bundles string
	// blocks are further members of oracle.api, each with its leading comma.
	blocks string
}

func (c *connectedRun) allows(f personsFile) {
	c.t.Helper()
	or := func(v, d string) string {
		if v == "" {
			return d
		}
		return v
	}
	more := ""
	if !f.unlisted {
		more = `,"bundled_context_providers":["work-gemini"]`
	}
	if f.bundles != "" {
		more += `,"bundles":` + f.bundles
	}
	machineConfig(c.t, `{"review":{"reviewers":["top"]},"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"`+
		c.in.srv.URL+`/v1/projects/`+or(f.project, "my-proj")+`/locations/global","key":"`+or(f.key, "work-gemini")+
		`","models":["gemini-2.5-flash"]}`+f.blocks+`}`+more+`},"spending":{"work-gemini":`+connectedSpending+`}}`)
}

// project is the run's repository as oracle.bundles keys it.
func (c *connectedRun) project() string {
	c.t.Helper()
	id, err := gitutil.RootCommit(c.repo.Root())
	if err != nil || id == "" {
		c.t.Fatalf("root commit: %q, %v", id, err)
	}
	return id
}

// listFor is oracle.bundles holding entries for this project's code review.
func (c *connectedRun) listFor(entries ...string) string {
	c.t.Helper()
	return `{"projects":{` + c.entry(c.project(), entries...) + `}}`
}

// entry is one project's member of oracle.bundles.projects.
func (c *connectedRun) entry(project string, entries ...string) string {
	c.t.Helper()
	list, err := json.Marshal(append([]string{}, entries...))
	if err != nil {
		c.t.Fatal(err)
	}
	return `"` + project + `":{"kinds":{"code_review":` + string(list) + `}}`
}

// unrelatedRoot makes a commit with no parent, dated far ahead so that
// rev-list names it before the project's own first commit.
func unrelatedRoot(t *testing.T, repo *gittest.Repo) string {
	t.Helper()
	cmd := exec.Command("git", "-C", repo.Root(), "-c", "user.email=fixture@example.invalid", "-c", "user.name=Fixture",
		"commit-tree", repo.Git("hash-object", "-t", "tree", "/dev/null"), "-m", "an unrelated history")
	cmd.Env = append(repo.Env(), "GIT_COMMITTER_DATE=2090-01-01T00:00:00Z", "GIT_AUTHOR_DATE=2090-01-01T00:00:00Z")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("commit-tree: %v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// wantListApplied fails unless one request went, under project's list of the
// diff and the changed files.
func (c *connectedRun) wantListApplied(res StepResult, project string) {
	c.t.Helper()
	if in := c.material(); strings.Contains(in, "CONTEXT: the lane") || !strings.Contains(in, "LEFT OUT BY ABCD") {
		c.t.Errorf("the project's list was not applied:\n%s", in)
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		c.t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
	wantSays(c.t, "the record", c.record(), "under the list oracle.bundles.projects."+project+".kinds.code_review")
}

// The project is told from the default branch's commit the lane stands on: a
// later-dated history merged into it does not lose the project's list.
func TestTheProjectsListHoldsBesideAnotherFirstCommit(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	first := (&connectedRun{t: t, repo: repo}).project()
	repo.Git("merge", "-q", "-s", "ours", "--allow-unrelated-histories", "--no-edit", unrelatedRoot(t, repo))
	c := newConnectedRunOn(t, repo, `["top"]`, "code", "")
	c.allows(personsFile{bundles: `{"projects":{` + c.entry(first, "diff", "changed_files") + `}}`})
	c.wantListApplied(c.step(), first)
}

// Nor is it told from what the checkout has out. A whole step refuses earlier on
// such a checkout, so the read is asked by itself.
func TestTheProjectIsNotToldFromTheCheckoutsHead(t *testing.T) {
	for name, out := range map[string]func(repo *gittest.Repo){
		"a branch with its own first commit": func(repo *gittest.Repo) {
			repo.Git("checkout", "-q", "--orphan", "pages")
			repo.Git("commit", "-q", "-m", "pages")
		},
		"a branch with no commit": func(repo *gittest.Repo) {
			repo.Git("checkout", "-q", "--orphan", "empty")
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			first := c.project()
			c.allows(personsFile{bundles: `{"projects":{` + c.entry(first, "diff") + `}}`})
			lane := currentLane(t, c.repo, c.id)
			out(c.repo)
			api, err := oracle.LoadAPI(c.route.Roots)
			if err != nil {
				t.Fatal(err)
			}
			provider, ok := api.Provider("work-gemini")
			if !ok {
				t.Fatal("premise: the block is configured")
			}
			p := &placeCall{root: c.repo.Root(), cr: c.route}
			w, err := p.preparedFor(api, provider, RoleRuthless, diffBase(lane))
			if err != nil || w.bundle == nil || !strings.Contains(w.bundle.ListKey, first) {
				t.Fatalf("the project's list: %+v, %v", w.bundle, err)
			}
		})
	}
}

// A first commit the change under review brings in moves nothing: a list named
// under it alone is no list of this project's, and every part goes.
func TestAChangeCannotMoveWhichProjectsListHolds(t *testing.T) {
	for name, ownNamed := range map[string]bool{"both named": true, "only the one brought in named": false} {
		t.Run(name, func(t *testing.T) {
			var brought string
			c := newChangedRunOver(t, nil, nil, map[string]string{"b.txt": "plain\n"}, func(repo *gittest.Repo, l Lane) {
				brought = unrelatedRoot(t, repo)
				repo.Git("-C", l.Worktree, "merge", "-q", "-s", "ours", "--allow-unrelated-histories", "--no-edit", brought)
			})
			first := c.project()
			theirs := c.entry(brought, "diff", "changed_files", "lane", "brief")
			if ownNamed {
				c.allows(personsFile{bundles: `{"projects":{` + c.entry(first, "diff", "changed_files") + `,` + theirs + `}}`})
				c.wantListApplied(c.step(), first)
				return
			}
			c.allows(personsFile{bundles: `{"projects":{` + theirs + `}}`})
			res := c.step()
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
				t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
			}
			wantSays(t, "the record", c.record(), "under abcd's own list, every part")
		})
	}
}

// Another project's history merged into this one brings its first commit along.
// The entry under this project's own first commit, the end of the first-parent
// line, holds; without one the review waits for it and never takes the other's.
func TestAMergedProjectsEntryNeverStandsForThisOne(t *testing.T) {
	for name, tc := range map[string]struct{ own, theirs bool }{
		"both named":                   {own: true, theirs: true},
		"only this project named":      {own: true},
		"only the merged one is named": {theirs: true},
	} {
		t.Run(name, func(t *testing.T) {
			repo := briefRepo(t, agentsMarked)
			first := (&connectedRun{t: t, repo: repo}).project()
			other := unrelatedRoot(t, repo)
			repo.Git("merge", "-q", "-s", "ours", "--allow-unrelated-histories", "--no-edit", other)
			c := newConnectedRunOn(t, repo, `["top"]`, "code", "")
			mine := c.entry(first, "diff", "changed_files")
			theirs := c.entry(other, "diff", "changed_files", "lane", "brief")
			if tc.own {
				bundles := mine
				if tc.theirs {
					bundles += "," + theirs
				}
				c.allows(personsFile{bundles: `{"projects":{` + bundles + `}}`})
				c.wantListApplied(c.step(), first)
				return
			}
			c.allows(personsFile{bundles: `{"projects":{` + theirs + `}}`})
			res := c.step()
			c.wantNothingSent(res, ConnectedWaiting, "this project has no entry of its own", "projects."+first)
			c.allows(personsFile{bundles: `{"projects":{` + theirs + `,` + mine + `}}`})
			c.wantListApplied(c.step(), first)
		})
	}
}

// The record keeps a long list whole, and the cap after it.
func TestTheRecordKeepsALongListAndItsCap(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	entries := []string{"diff", "changed_files", "brief"}
	for i := range 40 {
		entries = append(entries, fmt.Sprintf("path:some/rather/long/folder/name-%02d", i))
	}
	c.allows(personsFile{bundles: `{"cap_bytes":500000,"projects":{` + c.entry(c.project(), entries...) + `}}`})
	res := c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
	wantSays(t, "the record", c.record(), "name-39), and a cap of 500000 bytes (oracle.bundles.cap_bytes)")
}

// A list that cannot be read never gives the place to the host over a brief or
// a report it might have kept out; what keeps the change itself at home still
// does.
func TestAListThatCannotBeReadGivesNothingToTheHostByAText(t *testing.T) {
	// A commit message is part of the change, which is screened all the same.
	t.Run("a private key in a commit message", func(t *testing.T) {
		message := "lane: the change\n\n-----BEGIN " + "OPENSSH PRIVATE KEY-----"
		c := newChangedRunOver(t, nil, nil, map[string]string{"b.txt": "plain\n"}, func(repo *gittest.Repo, l Lane) {
			repo.Git("-C", l.Worktree, "commit", "--amend", "-q", "-m", message)
		})
		c.allows(personsFile{bundles: c.listFor("diff", "changed_files", "bryef")})
		c.wantNothingSent(c.step(), ConnectedHost, "private key")
	})
	for name, tc := range map[string]struct {
		change map[string]string
		status string
	}{
		"a private name in a text the list leaves out": {map[string]string{"b.txt": "plain\n"}, ConnectedWaiting},
		"a private name in the change":                 {map[string]string{"b.txt": "for zorbelfex\n"}, ConnectedHost},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, tc.change)
			privateNamesList(t, c, "client zorbelfex\n")
			writeUnder(t, c.repo.Root(), map[string]string{currentLane(t, c.repo, c.id).Brief: "Build it for zorbelfex.\n"})
			c.allows(personsFile{bundles: c.listFor("diff", "changed_files", "bryef")})
			res := c.step()
			says := "bryef"
			if tc.status == ConnectedHost {
				says = "private names list entry client"
			}
			c.wantNothingSent(res, tc.status, says)
			if tc.status == ConnectedHost {
				return
			}
			c.allows(personsFile{bundles: c.listFor("diff", "changed_files")})
			res = c.step()
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("not sent once readable: %+v (%s)", v.Connected, res.Next)
			}
		})
	}
}

// Where the provider's block is not found, or the provider configuration cannot
// be read, the person's list is not read either: a text it keeps out does not
// give the place to the host, and the review goes once that is corrected.
func TestAProviderThatCannotBeReadGivesNothingToTheHostByAText(t *testing.T) {
	for name, tc := range map[string]struct {
		cause func(c *connectedRun, f personsFile) (fix func())
		says  string
	}{
		"a provider name that is not configured": {func(c *connectedRun, f personsFile) func() {
			c.allows(f)
			c.o.Connected.Provider = "work-gemni"
			return func() { c.o.Connected.Provider = "work-gemini" }
		}, "provider work-gemni is not configured"},
		"another block that does not read": {func(c *connectedRun, f personsFile) func() {
			broken := f
			broken.blocks = `,"broken":{"api":"no-such-kind"}`
			c.allows(broken)
			return func() { c.allows(f) }
		}, "no-such-kind"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, map[string]string{"b.txt": "plain\n"})
			privateNamesList(t, c, "client zorbelfex\n")
			writeUnder(t, c.repo.Root(), map[string]string{currentLane(t, c.repo, c.id).Brief: "Build it for zorbelfex.\n"})
			fix := tc.cause(c, personsFile{bundles: c.listFor("diff", "changed_files")})
			c.wantNothingSent(c.step(), ConnectedWaiting, tc.says)
			fix()
			res := c.step()
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("not sent once corrected: %+v (%s)", v.Connected, res.Next)
			}
		})
	}
}

// A security review takes the security review's list.
func TestASecurityReviewTakesItsOwnList(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "security", "")
	c.allows(personsFile{bundles: `{"projects":{"` + c.project() + `":{"kinds":{` +
		`"code_review":["diff","changed_files","brief"],"security_review":["diff","changed_files","report"]}}}}`})
	c.in.verdict = "APPROVE"
	aw := c.wantHandOut(RoleRuthless, 0)
	returnAt(t, c.repo, c.id, DefaultStages(), aw, reviewerReturn("SHIP"))
	var res StepResult
	for range 3 {
		if res = c.step(); len(c.in.requests()) > 0 {
			break
		}
	}
	if len(c.in.requests()) == 0 {
		t.Fatalf("nothing sent: %s; %+v", res.Next, c.place(RoleSecurity, 0).Connected)
	}
	in := c.material()
	if strings.Contains(in, "Lane brief") || !strings.Contains(in, "built it") {
		t.Errorf("not the security review's list:\n%s", in)
	}
	if v := c.place(RoleSecurity, 0); v.Verdict != "APPROVE" {
		t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
	wantSays(t, "the record", c.record(), ".kinds.security_review")
}

// material is the input of the one request the stand-in was sent.
func (c *connectedRun) material() string {
	c.t.Helper()
	got := c.in.requests()
	if len(got) != 1 {
		c.t.Fatalf("requests = %d, want one", len(got))
	}
	var req struct {
		Contents []struct{ Parts []struct{ Text string } }
	}
	if err := json.Unmarshal([]byte(got[0]), &req); err != nil {
		c.t.Fatal(err)
	}
	return req.Contents[0].Parts[0].Text
}

// wantNothingSent fails unless the step left the place at status with nothing
// sent and nothing set aside.
func (c *connectedRun) wantNothingSent(res StepResult, status string, says ...string) {
	c.t.Helper()
	p := c.place(RoleRuthless, 0).Connected
	if n := len(c.in.requests()); n != 0 {
		c.t.Fatalf("requests = %d: %s", n, res.Next)
	}
	if p == nil || p.Status != status || p.SentAt != nil {
		c.t.Fatalf("connected = %+v, want %s: %s", p, status, res.Next)
	}
	wantSays(c.t, "the place's reason", p.Why, says...)
	if sum, open := charged(c.ledger()); sum != 0 || open != 0 {
		c.t.Fatalf("charged %d, %d open, with nothing sent", sum, open)
	}
}

// The project's cap beats the person's default, and neither raises the limit on
// a whole request.
func TestTheProjectsCapBeatsThePersonsDefault(t *testing.T) {
	for name, tc := range map[string]struct {
		// standing is the default cap, own the project's.
		standing, own string
		// whole is the limit on a whole request, where set.
		whole int
		sent  bool
		says  string
	}{
		"the project's smaller": {standing: "500000", own: "1000", says: "cap of 1000"},
		"the project's none":    {standing: "1000", own: "0", sent: true, says: "no size cap (oracle.bundles.projects."},
		"over the whole limit":  {standing: "50000000", own: "40000000", whole: 1000, says: "cap of 1000"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, map[string]string{"b.txt": manyLines(200, 0)})
			c.allows(personsFile{bundles: `{"cap_bytes":` + tc.standing + `,"projects":{"` + c.project() +
				`":{"cap_bytes":` + tc.own + `}}}`})
			if tc.whole != 0 {
				setLimit(t, tc.whole)
			}
			res := c.step()
			if !tc.sent {
				c.wantNothingSent(res, ConnectedHeld, tc.says)
				wantSays(t, "the record", c.record(), "under abcd's own list, every part")
				return
			}
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("not sent and filed: %+v (%s)", v.Connected, res.Next)
			}
			wantSays(t, "the record", c.record(), "under abcd's own list, every part", tc.says)
		})
	}
}

// A part the list leaves out that is no changed file is not sent, and the model
// is told it was left out.
func TestAPartTheListLeavesOutIsNamedToTheModel(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.allows(personsFile{bundles: c.listFor("diff", "changed_files")})
	res := c.step()
	in := c.material()
	for _, absent := range []string{"CONTEXT: the lane", "Lane brief", "built it", "COMMIT MESSAGES", "lane: built.txt"} {
		if strings.Contains(in, absent) {
			t.Errorf("a part off the list was sent (%q):\n%s", absent, in)
		}
	}
	for _, want := range []string{"LEFT OUT BY ABCD", "the lane\n", "the lane's brief\n", "the implementer's report\n",
		"the commit messages\n", "+built.txt", "FILE built.txt"} {
		if !strings.Contains(in, want) {
			t.Errorf("the request lacks %q:\n%s", want, in)
		}
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
	wantSays(t, "the record", c.record(),
		"under the list oracle.bundles.projects."+c.project()+".kinds.code_review (diff, changed_files), and no size cap")
}

// A changed file the list leaves out sends nothing and holds the review, and
// the next step after the person's list takes it in sends it.
func TestAChangedFileTheListLeavesOutHoldsTheReview(t *testing.T) {
	c := newChangedRun(t, nil, map[string]string{"a/x.txt": "one\n", "b/y.txt": "two\n"})
	c.allows(personsFile{bundles: c.listFor("diff", "path:a/**")})
	res := c.step()
	c.wantNothingSent(res, ConnectedHeld, "leaves out", "b/y.txt")
	wantSays(t, "the record", c.record(), "is held", ".kinds.code_review")
	// The list takes the change in, and an ordinary step follows.
	c.allows(personsFile{bundles: c.listFor("diff", "path:a", "path:b/**")})
	res = c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
		t.Fatalf("not followed: %+v (%s)", v.Connected, res.Next)
	}
}

// A changed file goes where the diff is on the list and either every changed
// file is or a pattern names it; a provider on this computer takes everything.
func TestWhatAListLetsAProviderTake(t *testing.T) {
	for name, tc := range map[string]struct {
		list  []string
		taken bool
	}{
		"both parts":          {[]string{"diff", "changed_files"}, true},
		"the diff and a path": {[]string{"diff", "path:a/*.go"}, true},
		"no changed files":    {[]string{"brief", "diff"}, false},
		"no diff":             {[]string{"brief", "changed_files"}, false},
		"another path":        {[]string{"diff", "path:b"}, false},
		"an empty list":       {nil, false},
	} {
		w := prepared{bundle: &oracle.Bundle{Entries: tc.list}}
		if got := w.allowed().Changed("a/x.go"); got != tc.taken {
			t.Errorf("%s: a changed file taken = %v, want %v", name, got, tc.taken)
		}
	}
	t.Setenv("HOME", t.TempDir())
	machineConfig(t, `{"oracle":{"api":{"here":{"base_url":"http://127.0.0.1:1/v1","models":["gemini-2.5-flash"]}},`+
		`"bundles":{"cap_bytes":10}}}`)
	roots := (&Options{}).roots(t.TempDir())
	api, err := oracle.LoadAPI(roots)
	if err != nil {
		t.Fatal(err)
	}
	provider, _ := api.Provider("here")
	p := &placeCall{cr: ConnectedRoute{Roots: roots}}
	w, err := p.preparedFor(api, provider, RoleRuthless, "")
	if err != nil || w.bundle != nil || w.allowed() != nil || w.limit() != connectedMaterialLimit || w.applied() != "" {
		t.Fatalf("a provider on this computer is held to a list: %+v, %v", w, err)
	}
}

// A path: entry also sends a file the change leaves alone, under the same
// screening; one that cannot go is left out and named.
func TestAPathEntryAddsAFileTheChangeLeavesAlone(t *testing.T) {
	c := newChangedRun(t, map[string]string{
		"docs/rules.md":    "the standing rule\n",
		"docs/.env":        "standing=hidden-value\n",
		"docs/large.txt":   strings.Repeat("large filler line\n", 20000),
		"docs/store.bin":   notText,
		"other/notice.txt": "not on the list\n",
	}, map[string]string{"b.txt": "plain\n"})
	c.allows(personsFile{bundles: c.listFor("diff", "changed_files", "path:docs/**")})
	res := c.step()
	in := c.material()
	for _, want := range []string{"FILE NOT TOUCHED IN THIS RANGE: docs/rules.md", "the standing rule", "LEFT OUT BY ABCD",
		"docs/.env (", "docs/large.txt (", "docs/store.bin ("} {
		if !strings.Contains(in, want) {
			t.Errorf("the request lacks %q:\n%s", want, in)
		}
	}
	for _, absent := range []string{"hidden-value", "large filler line", "not on the list", "other/notice.txt"} {
		if strings.Contains(in, absent) {
			t.Errorf("the request holds %q", absent)
		}
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
}

// A file a path: entry adds is screened as a changed one is.
func TestAnAddedFileIsScreenedLikeTheRest(t *testing.T) {
	c := newChangedRun(t, map[string]string{"docs/names.md": "for zorbelfex\n"}, map[string]string{"b.txt": "plain\n"})
	privateNamesList(t, c, "client zorbelfex\n")
	c.allows(personsFile{bundles: c.listFor("diff", "changed_files", "path:docs")})
	res := c.step()
	c.wantNothingSent(res, ConnectedHost, "private names list entry client")
	if why := c.place(RoleRuthless, 0).Connected.Why; strings.Contains(why, "zorbelfex") {
		t.Fatalf("the reason repeats the name: %s", why)
	}
}

// A repository's list or cap changes nothing: every part goes.
func TestARepositorysListAndCapAreNotRead(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	connectedRepoConfig(t, c, `{"oracle":{"bundles":{"cap_bytes":10,"projects":{"`+c.project()+
		`":{"kinds":{"code_review":[]}}}}}}`)
	res := c.step()
	in := c.material()
	for _, want := range []string{"CONTEXT: the lane ===", "Lane brief", "built it", "COMMIT MESSAGES", "+built.txt"} {
		if !strings.Contains(in, want) {
			t.Errorf("the request lacks %q:\n%s", want, in)
		}
	}
	if strings.Contains(in, "LEFT OUT BY ABCD") {
		t.Errorf("something is said to be left out:\n%s", in)
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("not filed: %+v (%s)", v.Connected, res.Next)
	}
	wantSays(t, "the record", c.record(), "under abcd's own list, every part, and no size cap")
}

// A list abcd cannot read, and a project it cannot tell, leave the review
// waiting with nothing sent.
func TestAListThatCannotBeReadLeavesTheReviewWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		cause func(c *connectedRun) (bundles string, fix func())
		says  []string
	}{
		"a misspelt part": {func(c *connectedRun) (string, func()) {
			return c.listFor("diff", "chnaged_files"), func() {}
		}, []string{"oracle.bundles", "chnaged_files"}},
		"a shallow checkout": {func(c *connectedRun) (string, func()) {
			shallow := filepath.Join(c.repo.Root(), ".git", "shallow")
			writeUnder(c.t, c.repo.Root(), map[string]string{".git/shallow": c.project() + "\n"})
			return c.listFor("diff", "changed_files"), func() {
				if err := os.Remove(shallow); err != nil {
					c.t.Fatal(err)
				}
			}
		}, []string{"which project's entry", "shallow"}},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, map[string]string{"b.txt": "plain\n"})
			bundles, fix := tc.cause(c)
			c.allows(personsFile{bundles: bundles})
			res := c.step()
			c.wantNothingSent(res, ConnectedWaiting, tc.says...)
			fix()
			c.allows(personsFile{bundles: c.listFor("diff", "changed_files")})
			res = c.step()
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("not sent once readable: %+v (%s)", v.Connected, res.Next)
			}
		})
	}
}

// laterChanges are what a person can change while a step waits to send, past
// the setting itself. home says the change keeps the review with the host.
var laterChanges = map[string]struct {
	change func(c *connectedRun)
	home   bool
	says   string
}{
	"the provider's address": {func(c *connectedRun) { c.allows(personsFile{project: "other-proj"}) },
		false, "provider block work-gemini changed"},
	"the key's name": {func(c *connectedRun) { c.allows(personsFile{key: "other-key"}) },
		false, "provider block work-gemini changed"},
	"the provider's entry in the list": {func(c *connectedRun) { c.allows(personsFile{unlisted: true}) },
		false, "not listed"},
	"the provider block": {func(c *connectedRun) {
		machineConfig(c.t, `{"review":{"reviewers":["top"]}}`)
	}, false, "no longer configured"},
	"the list of parts": {func(c *connectedRun) { c.allows(personsFile{bundles: c.listFor("diff")}) },
		false, "list or cap for this review changed"},
	"the cap": {func(c *connectedRun) { c.allows(personsFile{bundles: `{"cap_bytes":900}`}) },
		false, "list or cap for this review changed"},
	"a list that no longer reads": {func(c *connectedRun) { c.allows(personsFile{bundles: `{"cap":1}`}) },
		false, "oracle.bundles"},
	"a rule that keeps reviews at home": {func(c *connectedRun) {
		connectedRepoConfig(c.t, c, `{"oracle":{"review":"host"}}`)
	}, true, "keeps this review with the host"},
}

// What a request was prepared under is asked again before it leaves: each
// change since is found, and nothing changed finds nothing.
func TestAChangeSinceTheRequestWasPreparedIsFound(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.allows(personsFile{})
	res, err := advance(c.repo.Root(), c.id, DefaultStages(), c.o)
	if err != nil {
		t.Fatal(err)
	}
	st := stateOnDisk(t, c.repo.Root(), c.id)
	places := openConnectedPlaces(st)
	if len(places) != 1 {
		t.Fatalf("premise: one marked place: %+v (%s)", places, res.Next)
	}
	li, vi, ok := places[0].find(&st)
	if !ok {
		t.Fatal("no open place")
	}
	lane := st.Lanes[li]
	r := lane.Validation[len(lane.Validation)-1]
	p := &placeCall{ctx: context.Background(), root: c.repo.Root(), runID: c.id, at: places[0], o: c.o, cr: c.route}
	api, err := oracle.LoadAPI(c.route.Roots)
	if err != nil {
		t.Fatal(err)
	}
	provider, ok := api.Provider("work-gemini")
	if !ok {
		t.Fatal("premise: the block is configured")
	}
	was, err := p.preparedFor(api, provider, RoleRuthless, diffBase(lane))
	if err != nil {
		t.Fatal(err)
	}
	repoFile := filepath.Join(c.repo.Root(), ".abcd", "config.json")
	for name, tc := range laterChanges {
		if home, changed := p.since(st, lane, r, vi, was); home != "" || changed != "" {
			t.Fatalf("before %s: %q, %q with nothing changed", name, home, changed)
		}
		tc.change(c)
		home, changed := p.since(st, lane, r, vi, was)
		got, other := changed, home
		if tc.home {
			got, other = home, changed
		}
		if other != "" || !strings.Contains(got, tc.says) {
			t.Errorf("%s: home %q, changed %q", name, home, changed)
		}
		c.allows(personsFile{})
		if tc.home {
			if err := os.Remove(repoFile); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// asLeaving has change made between the marking of the sum as released and the
// request, once.
func asLeaving(t *testing.T, change func()) {
	t.Helper()
	old := connectedAfterLeaving
	t.Cleanup(func() { connectedAfterLeaving = old })
	connectedAfterLeaving = func() {
		connectedAfterLeaving = old
		change()
	}
}

// What has changed or gone as the request is about to leave sends nothing, and
// the sum set aside is given back.
func TestWhatChangedAsTheRequestLeavesSendsNothing(t *testing.T) {
	for name, status := range map[string]string{
		"the provider's entry in the list":  ConnectedWaiting,
		"the cap":                           ConnectedWaiting,
		"a rule that keeps reviews at home": ConnectedHost,
	} {
		t.Run(name, func(t *testing.T) {
			tc := laterChanges[name]
			c := newConnectedRun(t, `["top"]`, "code", "")
			c.allows(personsFile{})
			asLeaving(t, func() { tc.change(c) })
			res := c.step()
			c.wantNothingSent(res, status, tc.says)
		})
	}
}

// A held review asked again stays held, as it stood, under the same.
func TestAnAskedAgainReviewSendsNothingUnderWhatChanged(t *testing.T) {
	for name, status := range map[string]string{
		"the provider's address":            ConnectedHeld,
		"a rule that keeps reviews at home": ConnectedHost,
	} {
		t.Run(name, func(t *testing.T) {
			tc := laterChanges[name]
			c := newConnectedRun(t, `["top"]`, "code", "")
			c.allows(personsFile{})
			noVerdict(c)
			c.held()
			before, _ := charged(c.ledger())
			asLeaving(t, func() { tc.change(c) })
			res := c.named()
			p := c.place(RoleRuthless, 0).Connected
			if n := len(c.in.requests()); n != 1 {
				t.Fatalf("requests = %d, want the one the held review made: %s", n, res.Next)
			}
			if p.Status != status || p.SentAt == nil {
				t.Fatalf("connected = %+v, want %s: %s", p, status, res.Next)
			}
			wantSays(t, "the reason", p.Why, tc.says)
			if after, open := charged(c.ledger()); after != before || open != 0 {
				t.Fatalf("charged %d then %d, %d open", before, after, open)
			}
		})
	}
}
