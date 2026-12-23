package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A drive's hand-back records stay outside the checkout (spc-2611251808377435
// step 3): the drive's front door keeps them as notes in the account's own
// abcd folder, and a later `abcd drain` typed in the checkout takes them in.

// recordsWorld is a drive world whose ledger of two eligible issues is on a
// bare origin, the checkout clean and level with it; it returns the two
// issues, in the drain's order.
func recordsWorld(t *testing.T) (*driveWorld, []string) {
	t.Helper()
	w := newDriveWorld(t)
	w.passWalls(t)
	// The make file holds the target a drive's lanes land through.
	for rel, body := range map[string]string{".gitignore": ".abcd/.work.local/\n", "docs/page.md": "# page\n", "Makefile": "preflight:\n\t@true\n"} {
		path := filepath.Join(w.repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ids := []string{
		captureWithRemedy(t, "the page names the flag in two ways", "--category", "documentation", "--found-at", "docs/page.md", "--remedy", "name the flag one way"),
		captureWithRemedy(t, "the page misses the flag's default", "--category", "documentation", "--found-at", "docs/page.md", "--remedy", "say the flag's default"),
	}
	// A GitHub no-reply address names the person's account, so the drain's
	// reservations ask no forge.
	recordsGit(t, w.repo, "config", "user.email", "4242+pat-example@users.noreply.github.com")
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	for _, args := range [][]string{{"add", "-A"}, {"commit", "-q", "-m", "the ledger"}, {"remote", "add", "origin", bare},
		{"push", "-q", "origin", "main"}, {"fetch", "-q", "origin"}, {"remote", "set-head", "origin", "main"}} {
		recordsGit(t, w.repo, args...)
	}
	return w, ids
}

// recordsGit runs git in dir and returns its output, trimmed.
func recordsGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = gittest.Env(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// recordsStatus is everything git says of the checkout's working tree.
func recordsStatus(t *testing.T, repo string) string {
	t.Helper()
	return recordsGit(t, repo, "status", "--porcelain", "--untracked-files=all", "--ignored=no")
}

// recordsStore is the store of the world's notes.
func recordsStore(t *testing.T, w *driveWorld) string {
	t.Helper()
	return abcdhome.Path(w.home, "handbacks", recordsGit(t, w.repo, "rev-list", "--max-parents=0", "HEAD"))
}

// driveHandingBack stands in for the drive's loop: it makes the drain's moves
// with the drain options the front door built, answering each judgement yes,
// the first as a user moment and every later one as a trust rule, until the
// drain asks nothing more. The judge is the host's, so no agent starts.
func driveHandingBack(t *testing.T, w *driveWorld) *[]loop.DrainResult {
	t.Helper()
	var moves []loop.DrainResult
	driveTerminal = func(_ context.Context, root string, o loop.TerminalOptions) (loop.TerminalResult, error) {
		w.terminalCalls++
		w.terminal = o
		d := o.Drain
		for range 6 {
			res, err := loop.Drain(root, loop.Options{}, d)
			if err != nil {
				return loop.TerminalResult{}, err
			}
			moves = append(moves, res)
			d.Judgement = ""
			if res.Judging == nil {
				break
			}
			kind, reason := "user-visible", "the page gains words a person reads"
			if len(moves) > 1 {
				kind, reason = "trust-rule", "may the page name a token?"
			}
			answer, _ := json.Marshal(map[string]any{"schema_version": loop.DrainJudgementSchemaVersion, "issue": res.Judging.Issue,
				"remedy_sha256": res.Judging.RemedySHA256, "answer": "yes", "kind": kind, "reason": reason})
			path := filepath.Join(root, filepath.FromSlash(res.Judging.Answer))
			if err := os.WriteFile(path, answer, 0o644); err != nil {
				return loop.TerminalResult{}, err
			}
			d.Judgement = path
		}
		return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
	}
	return &moves
}

// TestAWholeDriveLeavesTheCheckoutsStatusAsItFoundIt: a drive whose two
// judgements each hand an issue back, one a user moment and one a trust rule,
// leaves git's status of the checkout as it found it, writes no draft and no
// marker, and keeps a note of each outside the checkout.
func TestAWholeDriveLeavesTheCheckoutsStatusAsItFoundIt(t *testing.T) {
	w, ids := recordsWorld(t)
	moves := driveHandingBack(t, w)
	before := recordsStatus(t, w.repo)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("the drive exits %d:\n%s%s", code, out.String(), errb.String())
	}
	if !w.terminal.Drain.RecordsOutside {
		t.Fatal("the drive's front door keeps its records outside the checkout")
	}
	routed := map[string]loop.DrainRoute{}
	for _, m := range *moves {
		for _, r := range m.Routed {
			routed[r.Issue] = r
		}
	}
	for _, id := range ids {
		if r, ok := routed[id]; !ok || r.Route != loop.RouteHome || r.Draft != "" {
			t.Fatalf("the drive routes %s home: %+v (%d moves)", id, routed, len(*moves))
		}
		if _, err := os.Lstat(filepath.Join(recordsStore(t, w), id+".json")); err != nil {
			t.Fatalf("the drive keeps a note of %s: %v", id, err)
		}
	}
	if after := recordsStatus(t, w.repo); after != before {
		t.Fatalf("the drive changed the checkout's status:\nbefore %q\nafter %q", before, after)
	}
	if _, err := os.Stat(filepath.Join(w.repo, ".abcd", "development", "intents", "drafts")); !os.IsNotExist(err) {
		t.Fatalf("the drive wrote an intent draft: %v", err)
	}
}

// TestALaterTypedDrainTakesInTheDrivesNotes: after the drive, a person's own
// `abcd drain` in that checkout takes both notes in: the user moment's what to
// look at is written as its issue's handed_back:, with no draft minted
// (dcn-2612161143490004, dcn-2612161203110730), the trust rule's question is written as
// the issue's marker, both are named in the summary, and the notes are
// removed; an entry of the store that is no note is named on stderr.
func TestALaterTypedDrainTakesInTheDrivesNotes(t *testing.T) {
	w, ids := recordsWorld(t)
	moves := driveHandingBack(t, w)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("the drive exits %d:\n%s%s", code, out.String(), errb.String())
	}
	// The drain's order among the two is the copy's own, so which was the
	// user moment is read from the drive's routes.
	user, trust := "", ""
	for _, m := range *moves {
		for _, r := range m.Routed {
			switch r.Kind {
			case "user-visible":
				user = r.Issue
			case "trust-rule":
				trust = r.Issue
			}
		}
	}
	if user == "" || trust == "" {
		t.Fatalf("the drive handed back a user moment and a trust rule: %+v", *moves)
	}
	store := recordsStore(t, w)
	if err := os.WriteFile(filepath.Join(store, "stray.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := Run([]string{"drain", "--full"}, &out, &errb); code != 0 {
		t.Fatalf("the typed drain exits %d:\n%s%s", code, out.String(), errb.String())
	}
	text := out.String()
	if !strings.Contains(text, "taken in from the notes a drive kept outside this checkout:") {
		t.Fatalf("the summary names what it took in:\n%s", text)
	}
	for _, id := range ids {
		if !strings.Contains(text, id) {
			t.Errorf("the summary does not name %s:\n%s", id, text)
		}
		if _, err := os.Lstat(filepath.Join(store, id+".json")); !os.IsNotExist(err) {
			t.Errorf("the note of %s is not removed: %v", id, err)
		}
	}
	drafts, _ := filepath.Glob(filepath.Join(w.repo, ".abcd", "development", "intents", "drafts", "*.md"))
	if len(drafts) != 0 {
		t.Fatalf("the user moment mints no draft: %v", drafts)
	}
	records := map[string]string{}
	for _, id := range ids {
		m, _ := filepath.Glob(filepath.Join(w.repo, ".abcd", "work", "issues", "open", id+"-*.md"))
		if len(m) != 1 {
			t.Fatalf("%s is not open in the checkout: %v", id, m)
		}
		data, err := os.ReadFile(m[0])
		if err != nil {
			t.Fatal(err)
		}
		records[id] = string(data)
	}
	if strings.Contains(records[user], "related_intents") || !strings.Contains(records[user], "handed_back: ") || strings.Contains(records[user], "decision_needed: ") {
		t.Errorf("the user moment's issue names no draft and carries its handed_back: line:\n%s", records[user])
	}
	if !strings.Contains(records[trust], "decision_needed: ") || !strings.Contains(records[trust], "may the page name a token?") {
		t.Errorf("the trust rule's issue carries its question as its marker:\n%s", records[trust])
	}
	if !strings.Contains(errb.String(), "left where it is") {
		t.Errorf("the stray entry is not named on stderr:\n%s", errb.String())
	}
	if strings.Contains(errb.String(), w.home) {
		t.Errorf("stderr names the home directory:\n%s", errb.String())
	}
}

// TestARefusedTypedDrainSaysWhatItsTakeInWrote: a typed `abcd drain` that
// takes a drive's note in and is then refused at the judgement answer given
// never reads "nothing written": its line names the record the take-in wrote,
// and its --json refusal carries it as wrote.
func TestARefusedTypedDrainSaysWhatItsTakeInWrote(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		t.Run(fmt.Sprintf("json=%v", asJSON), func(t *testing.T) {
			w, _ := recordsWorld(t)
			var noted string
			driveTerminal = func(_ context.Context, root string, o loop.TerminalOptions) (loop.TerminalResult, error) {
				w.terminalCalls++
				first, err := loop.Drain(root, loop.Options{}, o.Drain)
				if err != nil || first.Judging == nil {
					return loop.TerminalResult{}, fmt.Errorf("the drive's first move asks no judgement: %v", err)
				}
				answer, _ := json.Marshal(map[string]any{"schema_version": loop.DrainJudgementSchemaVersion, "issue": first.Judging.Issue,
					"remedy_sha256": first.Judging.RemedySHA256, "answer": "yes", "kind": "user-visible", "reason": "the page gains words a person reads"})
				path := filepath.Join(root, filepath.FromSlash(first.Judging.Answer))
				if err := os.WriteFile(path, answer, 0o644); err != nil {
					return loop.TerminalResult{}, err
				}
				d := o.Drain
				d.Judgement = path
				if _, err := loop.Drain(root, loop.Options{}, d); err != nil {
					return loop.TerminalResult{}, err
				}
				noted = first.Judging.Issue
				return loop.TerminalResult{Ended: loop.DrainStoppedEmpty}, nil
			}
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 || noted == "" {
				t.Fatalf("the drive exits %d:\n%s%s", code, out.String(), errb.String())
			}
			args := []string{"drain", "--judgement", "no/such/answer.json"}
			if asJSON {
				args = append(args, "--json")
			}
			out.Reset()
			errb.Reset()
			code := Run(args, &out, &errb)
			text := out.String() + errb.String()
			if code != 2 {
				t.Fatalf("%v exits %d, want 2:\n%s", args, code, text)
			}
			if strings.Contains(text, "nothing written") || !strings.Contains(text, "took in the hand-back note of "+noted) {
				t.Fatalf("the refusal says what its take-in wrote:\n%s", text)
			}
			if asJSON {
				var doc struct {
					Refusal struct {
						Wrote string `json:"wrote"`
					} `json:"refusal"`
				}
				dec := json.NewDecoder(strings.NewReader(out.String()))
				if err := dec.Decode(&doc); err != nil || !strings.Contains(doc.Refusal.Wrote, noted) {
					t.Fatalf("the --json refusal carries what it wrote: %v %+v\n%s", err, doc, out.String())
				}
			}
		})
	}
}
