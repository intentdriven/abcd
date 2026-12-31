package loop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// What a build does with a connected review it does not send
// (spc-2612281014127771 step 2): a rule that keeps the change at home gives it
// to the host, a cause in the change holds it, and anything outside the change
// leaves it waiting, the first in that order deciding.

func writeUnder(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// newChangedRun is a run at validate whose lane commits change over a main
// branch that also holds before, with the connected review set up for the code
// reviewer.
func newChangedRun(t *testing.T, before, change map[string]string) *connectedRun {
	t.Helper()
	return newChangedRunOver(t, before, nil, change)
}

// newChangedRunOver is newChangedRun with the checkout holding over, not
// committed, before the run starts.
func newChangedRunOver(t *testing.T, before, over, change map[string]string, hooks ...func(*gittest.Repo, Lane)) *connectedRun {
	t.Helper()
	repo := briefRepo(t, agentsMarked)
	if len(before) > 0 {
		writeUnder(t, repo.Root(), before)
		repo.Commit("what stood before")
	}
	writeUnder(t, repo.Root(), over)
	in := newConnectedStandIn(t)
	connectedHomeConfig(t, `["top"]`, in.srv.URL)
	home := testHome(t)
	storeConnectedKey(t, home)
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	start, err := Start(repo.Root(), "itd-10", Options{noReserve: true})
	if err != nil {
		t.Fatal(err)
	}
	implementedFiles(t, repo, start.RunID, change, hooks...)
	return (&connectedRun{t: t, repo: repo, id: start.RunID, home: home, in: in,
		route: ConnectedRoute{Roots: layered.Roots{Repo: repo.Root(), Home: home},
			AgentPrompt: func(role string) (string, error) { return "name: " + role + "\nRead the diff and judge it.\n", nil }},
		o: Options{Connected: &oracle.Connected{Role: "code", Provider: "work-gemini",
			Model: "gemini-2.5-flash", Admitted: true}}}).settingInMemory()
}

// implementedFiles is implemented with a commit of files.
func implementedFiles(t *testing.T, repo *gittest.Repo, runID string, files map[string]string, hooks ...func(*gittest.Repo, Lane)) {
	t.Helper()
	stepTo(t, repo, runID, DefaultStages(), StageImplement)
	if _, err := advance(repo.Root(), runID, DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
	l := currentLane(t, repo, runID)
	writeUnder(t, l.Worktree, files)
	repo.Git("-C", l.Worktree, "add", "-A", "-f")
	repo.Git("-C", l.Worktree, "commit", "-q", "-m", "lane: the change")
	for _, hook := range hooks {
		hook(repo, l)
	}
	sha := strings.TrimSpace(repo.Git("-C", l.Worktree, "rev-parse", "HEAD"))
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), runID, l.ID)
	if _, err := Receipt(repo.Root(), runID, writeReceipt(t, dir, goodReceipt(t, runID, l, dir, sha)), DefaultStages(), Options{}); err != nil {
		t.Fatal(err)
	}
}

// setLimit sets the connected review's limit for one test.
func setLimit(t *testing.T, limit int) {
	t.Helper()
	old := connectedMaterialLimit
	connectedMaterialLimit = limit
	t.Cleanup(func() { connectedMaterialLimit = old })
}

// manyLines is n numbered lines, with line changed, where over 0, replaced.
func manyLines(n, changed int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		if i == changed {
			b.WriteString("the one changed line\n")
			continue
		}
		fmt.Fprintf(&b, "line %d of the file\n", i)
	}
	return b.String()
}

const notText = "\x00\x01\x02 not text"

func privateNamesList(t *testing.T, c *connectedRun, body string) {
	t.Helper()
	writeUnder(t, c.repo.Root(), map[string]string{".abcd/.work.local/private-names.txt": "# abcd-banlist: keyed\n" + body})
}

func connectedRepoConfig(t *testing.T, c *connectedRun, body string) {
	t.Helper()
	writeUnder(t, c.repo.Root(), map[string]string{".abcd/config.json": body})
}

// A change over a small limit but within it in parts is sent, the file in part
// and the diff whole, and the verdict is filed.
func TestAChangeOverTheLimitIsSentInParts(t *testing.T) {
	c := newChangedRun(t, map[string]string{"big.txt": manyLines(8000, 0)}, map[string]string{"big.txt": manyLines(8000, 4000)})
	setLimit(t, 90000)
	res := c.step()
	got := c.in.requests()
	if len(got) != 1 {
		t.Fatalf("requests = %d: %s", len(got), res.Next)
	}
	for _, want := range []string{"PART OF FILE big.txt", "+the one changed line", "-line 4000 of the file"} {
		if !strings.Contains(got[0], want) {
			t.Fatalf("the request lacks %q", want)
		}
	}
	if strings.Contains(got[0], `line 100 of the file\n`) {
		t.Fatal("a line far from the change was sent")
	}
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("filed: %+v %+v", v, v.Connected)
	}
}

// Each rule that keeps a change from being sent gives the review to the host:
// nothing is sent, the record names the rule and repeats nothing it matched.
func TestEachRuleThatKeepsAChangeAtHomeGivesTheReviewToTheHost(t *testing.T) {
	opening := "-----BEGIN " + "OPENSSH PRIVATE KEY-----"
	routerKey := "sk-or-v1-" + testsecret.SyntheticHex(2612281400, 64)
	standing := "pw-" + testsecret.Synthetic(2612281401, 20)
	big := strings.Replace(manyLines(12000, 0), "line 10 of the file\n", routerKey+"\n", 1)
	for name, tc := range map[string]struct {
		before, change map[string]string
		setup          func(t *testing.T, c *connectedRun)
		says, never    string
	}{
		"a private name": {change: map[string]string{"b.txt": "for Zorbelfex\n"},
			setup: func(t *testing.T, c *connectedRun) { privateNamesList(t, c, "codename zorbelfex\n") },
			says:  "codename", never: "zorbelfex"},
		"a file named as a secret":       {change: map[string]string{".env": "A=b\n"}, says: "holds a secret"},
		"a secret file that is not text": {change: map[string]string{"store.p12": notText}, says: "holds a secret"},
		"a private key's opening line": {change: map[string]string{"b.txt": "it opens with\n" + opening + "\n"},
			says: "private key", never: "BEGIN OPENSSH"},
		"a secret that cannot be blanked": {change: map[string]string{"b.txt": standing + "\n"},
			setup: func(t *testing.T, _ *connectedRun) {
				t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return openingOnly{standing} }))
			}, says: "still stands", never: standing},
		"a secret in a part not sent": {before: map[string]string{"big.txt": big},
			change: map[string]string{"big.txt": strings.Replace(big, "line 6000 of the file\n", "changed\n", 1)},
			says:   "in a part that is not sent", never: routerKey},
		"changed scan settings": {change: map[string]string{".abcd/config/pii.json": "{}\n"}, says: "pii.json"},
		"a private key beside a binary file": {change: map[string]string{"blob.bin": notText, "b.txt": opening + "\n"},
			says: "private key", never: "BEGIN OPENSSH"},
		"reviews kept on the host by the repository": {change: map[string]string{"b.txt": "plain\n"},
			setup: func(t *testing.T, c *connectedRun) { connectedRepoConfig(t, c, `{"oracle":{"review":"host"}}`) },
			says:  "oracle.review"},
		"the role kept on the host by the repository": {change: map[string]string{"b.txt": "plain\n"},
			setup: func(t *testing.T, c *connectedRun) {
				connectedRepoConfig(t, c, `{"roles":{"ruthless-reviewer":{"runner":"host"}}}`)
			}, says: "roles.ruthless-reviewer.runner"},
		"reviews kept on the host by the default branch, not by the checkout": {
			before: map[string]string{".abcd/config.json": `{"oracle":{"review":"host"}}`},
			change: map[string]string{"b.txt": "plain\n"},
			setup:  func(t *testing.T, c *connectedRun) { connectedRepoConfig(t, c, `{}`) },
			says:   "at the default branch's commit"},
		"kept at home, and the model wrote the change": {change: map[string]string{"b.txt": "plain\n"},
			setup: func(t *testing.T, c *connectedRun) {
				connectedRepoConfig(t, c, `{"oracle":{"review":"host"}}`)
				c.o.Connected.Model = "grok-test-1"
			}, says: "oracle.review"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, tc.before, tc.change)
			if tc.before != nil {
				setLimit(t, 120000)
			}
			if tc.setup != nil {
				tc.setup(t, c)
			}
			res := c.step()
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != ConnectedHost || !strings.Contains(p.Why, tc.says) {
				t.Fatalf("connected = %+v (%s)", p, res.Next)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
			if !strings.Contains(c.record(), tc.says) {
				t.Fatalf("the record does not name the rule:\n%s", c.record())
			}
			if tc.never != "" {
				for where, got := range map[string]string{"the record": c.record(), "the step": res.Next, "the place": p.Why} {
					if strings.Contains(strings.ToLower(got), strings.ToLower(tc.never)) {
						t.Fatalf("%s repeats what was matched: %s", where, got)
					}
				}
			}
			c.wantHandOut(RoleRuthless, 0)
		})
	}
}

// Only the repository's own file keeps a review at home this way: the person's
// own host setting and the other role's route do not.
func TestAHostSettingThatIsNotTheRepositorysSends(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, c *connectedRun){
		"the other role on the host": func(t *testing.T, c *connectedRun) {
			connectedRepoConfig(t, c, `{"roles":{"security-reviewer":{"runner":"host"}}}`)
		},
		"the person's own file": func(t *testing.T, c *connectedRun) {
			machineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{"review":"host","api":{"work-gemini":{"api":"vertex","base_url":"`+
				c.in.srv.URL+`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}},`+
				`"bundled_context_providers":["work-gemini"]},"spending":{"work-gemini":`+connectedSpending+`}}`)
		},
		"the repository's rp route": func(t *testing.T, c *connectedRun) {
			connectedRepoConfig(t, c, `{"oracle":{"review":"rp"}}`)
		},
		"the repository's runner for the role": func(t *testing.T, c *connectedRun) {
			connectedRepoConfig(t, c, `{"roles":{"ruthless-reviewer":{"runner":"claude"}}}`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, map[string]string{"b.txt": "plain\n"})
			setup(t, c)
			res := c.step()
			if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" || len(c.in.requests()) != 1 {
				t.Fatalf("sent: %+v %+v (%s)", v, v.Connected, res.Next)
			}
		})
	}
}

// A cause in the change itself holds the review with nothing sent, ahead of
// anything outside the change, and no ordinary step sends it.
func TestACauseInTheChangeHoldsTheReview(t *testing.T) {
	for name, tc := range map[string]struct {
		change map[string]string
		setup  func(t *testing.T, c *connectedRun)
		says   string
	}{
		"a file that cannot travel as text": {change: map[string]string{"blob.bin": notText}, says: "not sent as text"},
		"too large even in parts": {change: map[string]string{"b.txt": manyLines(200, 0)},
			setup: func(t *testing.T, _ *connectedRun) { setLimit(t, 1000) }, says: "cap of 1000"},
		"ahead of a check that cannot run": {change: map[string]string{"blob.bin": notText},
			setup: func(t *testing.T, c *connectedRun) { privateNamesList(t, c, "broken (unclosed\n") }, says: "not sent as text"},
		"ahead of a key that is not stored": {change: map[string]string{"blob.bin": notText},
			setup: func(t *testing.T, c *connectedRun) {
				if err := os.Remove(abcdhome.Path(c.home, "credentials.json")); err != nil {
					t.Fatal(err)
				}
			}, says: "not sent as text"},
		"written by the model": {change: map[string]string{"b.txt": "plain\n"},
			setup: func(t *testing.T, c *connectedRun) {
				c.o.Connected.Model = "grok-test-1"
				privateNamesList(t, c, "broken (unclosed\n")
			}, says: "wrote the change"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newChangedRun(t, nil, tc.change)
			if tc.setup != nil {
				tc.setup(t, c)
			}
			res := c.step()
			p := c.place(RoleRuthless, 0).Connected
			if p == nil || p.Status != ConnectedHeld || !strings.Contains(p.Why, tc.says) || p.SentAt != nil {
				t.Fatalf("connected = %+v (%s)", p, res.Next)
			}
			if res.Connected == nil || res.Connected.Status != ConnectedHeld || !strings.Contains(res.Next, tc.says) {
				t.Fatalf("the step names the cause: %+v %q", res.Connected, res.Next)
			}
			if !strings.Contains(c.record(), "is held") || !strings.Contains(c.record(), tc.says) {
				t.Fatalf("record:\n%s", c.record())
			}
			// The next step hands the host the other role, never this place.
			c.wantHandOut(RoleSecurity, 0)
			if got := c.place(RoleRuthless, 0).Connected; got.Status != ConnectedHeld {
				t.Fatalf("still held: %+v", got)
			}
			if n := len(c.in.requests()); n != 0 {
				t.Fatalf("requests = %d", n)
			}
		})
	}
}

// A check that cannot run leaves the review waiting, and the next step sends it
// once the check can.
func TestACheckThatCannotRunLeavesTheReviewWaiting(t *testing.T) {
	c := newChangedRun(t, nil, map[string]string{"b.txt": "plain\n"})
	privateNamesList(t, c, "broken (unclosed\n")
	res := c.step()
	p := c.place(RoleRuthless, 0).Connected
	if p == nil || p.Status != ConnectedWaiting || !strings.Contains(p.Why, "private names list") || len(c.in.requests()) != 0 {
		t.Fatalf("connected = %+v (%s)", p, res.Next)
	}
	privateNamesList(t, c, "codename zorbelfex\n")
	c.step()
	if v := c.place(RoleRuthless, 0); v.Verdict != "SHIP" {
		t.Fatalf("sent once the check could run: %+v %+v", v, v.Connected)
	}
}

// openingOnly reports a value only in a text that opens with it, so a file's
// own scan knows it and the request's does not, and it stays unmasked.
type openingOnly struct{ value string }

func (openingOnly) Available() error                       { return nil }
func (a openingOnly) WithoutExemptions() scanner.Augmenter { return a }
func (a openingOnly) Scan(text, _ string) []scanner.Finding {
	if !strings.HasPrefix(text, a.value) {
		return nil
	}
	return []scanner.Finding{{Line: 1, Column: 1, Matched: a.value, Kind: "token:opening"}}
}
