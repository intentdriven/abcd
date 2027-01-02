package landreview

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
)

// What a role review stores, says and charges at its end (converse.go).

// An answer that is no return as the model gave it is filed as none, also where
// taking the project out of it leaves text that has a return's form.
func TestAnAnswerMalformedAsGivenIsNoReturn(t *testing.T) {
	section := "### Files read\n- What was read in file b.txt: the added line reads as meant\n\n"
	for project, answer := range map[string]func(p *providerSetup) string{
		// Two verdict sections.
		"verdict": func(p *providerSetup) string {
			return section + "### Verdict\n\n**FIX FIRST** " + p.head + "\n\n### Verdict\n\n**SHIP** " + p.head + "\n"
		},
		// A second line stating what was read.
		"reviewed": func(p *providerSetup) string {
			return "Reviewed delta: " + p.base + ".." + p.head + "\n\n" + section + "### Verdict\n\n**SHIP** " + p.head + "\n"
		},
	} {
		t.Run(project, func(t *testing.T) {
			p := newProviderSetup(t)
			p.project(t, project)
			p.turns(saying(answer(p)))
			res, err := Run(context.Background(), p.options(t, RoleCode))
			var r *Refusal
			if !errors.As(err, &r) || res.Verdict != "" || res.Path != "" || len(r.Own) != 1 {
				t.Fatalf("verdict %q at %q, %v", res.Verdict, res.Path, err)
			}
			// What is kept has the form, so no way from it to a return is offered.
			if strings.Contains(r.Msg, "to use it") || !strings.Contains(r.Msg, ".unusable.md") {
				t.Errorf("%s", r.Msg)
			}
			kept, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(landing.TierRelDir), "reviews", "*", "*.md"))
			if len(kept) != 1 || !strings.HasSuffix(kept[0], ".unusable.md") {
				t.Errorf("filed: %q", kept)
			}
		})
	}
}

// firstText is the bytes of text the instructions and the first turn hold.
func (r sentRequest) firstText(t *testing.T) int {
	t.Helper()
	n := len(r.instructions())
	for _, part := range r.Contents[0].Parts {
		var text string
		if err := json.Unmarshal(part["text"], &text); err != nil {
			t.Fatal(err)
		}
		n += len(text)
	}
	return n
}

// A first request that is also the last is held to the size cap with the line
// that asks for the answer.
func TestAFirstRequestThatIsAlsoTheLastStaysUnderTheCap(t *testing.T) {
	p := newProviderSetup(t)
	p.turns(p.passes("SHIP"))
	p.review(t, p.options(t, RoleCode))
	size := p.sent(t, 0).firstText(t)
	config := abcdhome.Path(p.home, "config.json")
	plain, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	// under runs the review under a size cap of limit, and reports the bytes of
	// text it sent.
	under := func(limit int) (sent int, refused error) {
		t.Helper()
		if err := os.WriteFile(config, plain, 0o600); err != nil {
			t.Fatal(err)
		}
		p.bundles(t, `{"cap_bytes":`+strconv.Itoa(limit)+`}`)
		p.turns(p.passes("SHIP"))
		o := p.options(t, RoleCode)
		o.Out = filepath.Join(t.TempDir(), "return.md")
		before := len(p.s.requests())
		_, refused = Run(context.Background(), o)
		for i := before; i < len(p.s.requests()); i++ {
			if sent = p.sent(t, i).firstText(t); sent > limit {
				t.Errorf("a request holds %d bytes of text under a cap of %d", sent, limit)
			}
		}
		if refused != nil && (refusalCode(refused) != 2 || sent != 0) {
			t.Errorf("cap %d: %v after %d bytes", limit, refused, sent)
		}
		return sent, refused
	}
	_, refused := under(size)
	if refused == nil {
		t.Fatalf("a cap of the material's own %d bytes leaves the closing line no room, and was taken", size)
	}
	// The refusal's own figure is a cap the run goes through under.
	_, after, _ := strings.Cut(refused.Error(), "holds ")
	figure, _, _ := strings.Cut(after, " ")
	needs, err := strconv.Atoi(figure)
	if err != nil {
		t.Fatalf("no figure in %v", refused)
	}
	if sent, err := under(needs); err != nil || sent != needs {
		t.Errorf("under the refusal's figure, %d: %d bytes sent, %v", needs, sent, err)
	}
}

// onAnswer runs do before the stand-in gives each answer.
func (p *providerSetup) onAnswer(do func()) {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	serve := p.s.serve
	p.s.serve = func(w http.ResponseWriter, r *http.Request) {
		do()
		serve(w, r)
	}
}

// readOnly takes the write permission off dir until the test ends.
func readOnly(t *testing.T, dir string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root writes through a read-only folder")
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Error(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

// A paid review whose answer cannot be written keeps the call's record, with
// what the review came to.
func TestAnAnswerThatCannotBeKeptLeavesTheCallsRecord(t *testing.T) {
	for name, answer := range map[string]func(p *providerSetup) turn{
		"a return":  func(p *providerSetup) turn { return p.passes("SHIP") },
		"no return": func(*providerSetup) turn { return saying("No verdict here.") },
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			p.turns(answer(p))
			p.onAnswer(func() {
				dirs, _ := filepath.Glob(filepath.Join(p.root, filepath.FromSlash(landing.TierRelDir), "reviews", "*"))
				if len(dirs) != 1 {
					t.Errorf("returns folders %q", dirs)
					return
				}
				readOnly(t, dirs[0])
			})
			_, err := Run(context.Background(), p.options(t, RoleCode))
			if refusalCode(err) != 1 || !strings.Contains(err.Error(), "could not be kept") || !strings.Contains(err.Error(), "recorded at") {
				t.Fatalf("%v", err)
			}
			holds(t, p.record(t), "Rounds: 1\n", "Cost over all rounds: $", "could not be written", "may still be billed")
		})
	}
}

// A project with a file deeper than the review's folder can be removed again
// is refused before it is laid.
func TestAProjectTooDeepToRemoveSendsNothing(t *testing.T) {
	p := newProviderSetup(t)
	deep := strings.Repeat("d/", 600) + "f.txt"
	blob := gitAt(t, p.root, "hash-object", "-w", "b.txt")
	gitAt(t, p.root, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+deep)
	gitAt(t, p.root, "update-index", "--skip-worktree", deep)
	gitAt(t, p.root, "commit", "-q", "-m", "a deep file")
	_, err := Run(context.Background(), p.options(t, RoleCode))
	if refusalCode(err) != 2 || !strings.Contains(err.Error(), "folders deep") || len(p.s.requests()) != 0 {
		t.Fatalf("%d requests, %v", len(p.s.requests()), err)
	}
}

// A review's folder that cannot be removed is said, on a run that ends in a
// return and on one that does not.
func TestAReviewFolderThatCannotBeRemovedIsSaid(t *testing.T) {
	for name, answer := range map[string]func(p *providerSetup) turn{
		"a return":  func(p *providerSetup) turn { return p.passes("SHIP") },
		"no return": func(*providerSetup) turn { return saying("No verdict here.") },
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			scratch := t.TempDir()
			t.Setenv("TMPDIR", scratch)
			p.turns(answer(p))
			p.onAnswer(func() { readOnly(t, scratch) })
			res, err := Run(context.Background(), p.options(t, RoleCode))
			said, jerr := json.Marshal(res)
			if jerr != nil {
				t.Fatal(jerr)
			}
			where := reviewDirPrefix
			if err != nil {
				if !strings.Contains(err.Error(), "could not be removed") || !strings.Contains(err.Error(), where) {
					t.Errorf("%v", err)
				}
				return
			}
			if !strings.Contains(string(said), `"not_removed":["`) || !strings.Contains(string(said), where) {
				t.Errorf("%s", said)
			}
		})
	}
}

// The kept answer and the call's record can be found from a message that holds
// no project, also where a folder above the checkout has the project's name.
func TestAKeptFileIsFoundWhereTheCheckoutsFolderHasTheProjectsName(t *testing.T) {
	for name, c := range map[string]struct {
		turn turn
		text string
	}{
		"the kept answer":   {saying("No verdict here."), "No verdict here."},
		"the call's record": {turn{status: 400, prompt: 10, counted: true}, "Review call without a usable answer"},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProviderSetup(t)
			moved := filepath.Join(filepath.Dir(p.root), "acme-api")
			if err := os.Rename(p.root, moved); err != nil {
				t.Fatal(err)
			}
			p.root = moved
			p.project(t, "acme-api")
			p.turns(c.turn)
			_, err := Run(context.Background(), p.options(t, RoleCode))
			var r *Refusal
			if !errors.As(err, &r) || len(r.Own) != 1 {
				t.Fatalf("%v", err)
			}
			rel, ok := strings.CutPrefix(r.Own[0], "<main checkout>/")
			if !ok || !strings.Contains(r.Msg, r.Own[0]) || strings.Contains(r.Msg, "acme-api") {
				t.Fatalf("%s", r.Msg)
			}
			if text := mustRead(t, filepath.Join(p.root, filepath.FromSlash(rel))); !strings.Contains(text, c.text) {
				t.Errorf("%s holds:\n%s", rel, text)
			}
		})
	}
}
