package cli

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/board"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/statusblock"
)

// statusRecord lays, in the managed checkout at root, a record with one READY
// planned intent, two the readiness gate refuses, and one draft.
func statusRecord(t *testing.T, root string) {
	t.Helper()
	w := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	body := func(id, title, spec string) string {
		return "---\nid: " + id + "\nslug: s\nspec_id: " + spec + "\nkind: standalone\n---\n# " + title + "\n\n" +
			"## Mechanism\n\nWe expect it to work because it is small; shown wrong if it is not.\n\n" +
			"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n"
	}
	w(".abcd/development/intents/planned/itd-2609010000000001-ready.md", body("itd-2609010000000001", "The ready one", "spc-2609010000000011"))
	w(".abcd/development/specs/open/spc-2609010000000011-ready.md",
		"---\nid: spc-2609010000000011\nslug: s\nintent: itd-2609010000000001\n---\n# s\n\n## Summary\n\nA written design record.\n")
	w(".abcd/development/intents/planned/itd-7-unlinked.md", body("itd-7", "The unlinked one", "null"))
	w(".abcd/development/intents/planned/itd-8-unlinked.md", body("itd-8", "The other unlinked one", "null"))
	w(".abcd/development/intents/drafts/itd-9-idea.md", body("itd-9", "An idea", "null"))
}

// writeRunState writes one run's state file with a lane in progress on intentID.
func writeRunState(t *testing.T, root, intentID string) {
	t.Helper()
	const runID = "run-2609290000000001"
	now := time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)
	st := loop.State{
		SchemaVersion: loop.SchemaVersion, RunID: runID, Key: intentID, Intent: intentID, Spec: "spc-2609010000000011",
		Driver: loop.DriverHost, CreatedAt: now, UpdatedAt: now,
		Lanes:   []loop.Lane{{ID: "lane-1", Key: intentID, SpecStep: 1, StepTitle: "the whole spec", Stage: loop.StageImplement}},
		Pending: []loop.PendingStep{}, Record: []loop.Entry{},
	}
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, filepath.FromSlash(loop.RunRelDir), runID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, loop.StateFileName), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestBoardCarriesTheStatusBlock is criteria 1 and 4 at the bare board, as
// rulings BV1 and BV2 of 2026-09-29 amend criterion 1: in a managed checkout
// the text carries Now and Next with each row's id and title — the lane row
// with its lane state, the head marked next up — and Later as a count alone,
// and an intent in a lane is listed under Now only, as is the head (ruling of
// 2026-10-03, iss-2610031207397996); --json carries the three
// lists in full, Later's refused intent with its failing checks and the draft.
func TestBoardCarriesTheStatusBlock(t *testing.T) {
	root := managedCheckout(t)
	statusRecord(t, root)
	writeRunState(t, root, "itd-7")

	text := string(runCLI(t, "--view", "facilitator", "--format", "text"))
	for _, want := range []string{
		"  status:     Now 2 · Next 0 · Later 2",
		"    Now:\n      itd-7  The unlinked one  [lane-1: implement (run-2609290000000001)]\n      itd-2609010000000001  spc-2609010000000011  The ready one  [next up]\n",
		"    Next:\n      (none)\n    Later: 2 intents\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the board lacks\n%s\nin\n%s", want, text)
		}
	}
	// Later's rows are not on the text board, and the intent in a lane is on
	// it once, under Now.
	for _, absent := range []string{"itd-8", "The other unlinked one", "itd-9", "An idea", "fails:", "[draft]"} {
		if strings.Contains(text, absent) {
			t.Errorf("the text board lists a Later row (%q):\n%s", absent, text)
		}
	}
	if n := strings.Count(text, "itd-7 "); n != 1 {
		t.Errorf("itd-7 is on the text board %d times, want once, under Now:\n%s", n, text)
	}
	if strings.Contains(strings.ToLower(text), "roadmap") {
		t.Errorf("the board says roadmap:\n%s", text)
	}
	// The lists are read in the pick order, the one order there is, so the
	// heading carries the counts and no note about the order.
	if n := strings.Count(text, "itd-2609010000000001 "); n != 1 {
		t.Errorf("the head is on the text board %d times, want once, under Now:\n%s", n, text)
	}
	if !strings.Contains(text, "  status:     Now 2 · Next 0 · Later 2\n") || strings.Contains(text, "READY intents read") {
		t.Errorf("the heading is not the three counts alone:\n%s", text)
	}

	var got struct {
		Status *struct {
			Now []struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				NextUp bool   `json:"next_up"`
				Lane   *struct {
					Run, Lane, Stage string
				} `json:"lane"`
			} `json:"now"`
			Next []struct {
				ID string `json:"id"`
			} `json:"next"`
			Later []struct {
				ID      string   `json:"id"`
				Title   string   `json:"title"`
				Bucket  string   `json:"bucket"`
				Failing []string `json:"failing_checks"`
			} `json:"later"`
			Order string `json:"order"`
		} `json:"status"`
	}
	if err := json.Unmarshal(runCLI(t, "--json"), &got); err != nil {
		t.Fatal(err)
	}
	s := got.Status
	if s == nil || len(s.Now) != 2 || len(s.Next) != 0 || len(s.Later) != 2 {
		t.Fatalf("--json status = %+v, want two Now rows, no Next (the head is under Now alone), two Later", s)
	}
	if s.Now[0].Lane == nil || s.Now[0].Lane.Stage != "implement" || s.Now[0].Lane.Run != "run-2609290000000001" || !s.Now[1].NextUp {
		t.Errorf("--json Now = %+v, want the lane state then the head", s.Now)
	}
	if s.Later[0].ID != "itd-8" || s.Later[0].Title != "The other unlinked one" || len(s.Later[0].Failing) == 0 {
		t.Errorf("--json Later[0] = %+v, want itd-8 with its title and failing checks", s.Later[0])
	}
	if s.Later[1].ID != "itd-9" || s.Later[1].Title != "An idea" || s.Later[1].Bucket != "drafts" {
		t.Errorf("--json Later[1] = %+v, want the draft itd-9 with its title", s.Later[1])
	}
	if s.Order != "pick" {
		t.Errorf("--json status.order = %q, want %q", s.Order, "pick")
	}
}

// TestBoardWithoutAStateFileKeepsOnlyTheHead is criterion 3 at the board, as
// ruling BV2 of 2026-09-29 amends it: with the state file gone, Now holds only
// the head, the intent that was in a lane returns to Later's count, and every
// other line of the board is what it was.
func TestBoardWithoutAStateFileKeepsOnlyTheHead(t *testing.T) {
	root := managedCheckout(t)
	statusRecord(t, root)
	writeRunState(t, root, "itd-7")
	with := string(runCLI(t, "--view", "facilitator", "--format", "text"))
	if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(loop.RunRelDir))); err != nil {
		t.Fatal(err)
	}
	without := string(runCLI(t, "--view", "facilitator", "--format", "text"))

	if !strings.Contains(without, "    Now:\n      itd-2609010000000001  spc-2609010000000011  The ready one  [next up]\n    Next:") {
		t.Errorf("without a state file Now is not the head alone:\n%s", without)
	}
	// Every line but the lane row and the Now and Later counts is unchanged.
	var kept []string
	for _, l := range strings.Split(with, "\n") {
		if strings.Contains(l, "(run-2609290000000001)") {
			continue
		}
		l = strings.Replace(l, "Now 2 · Next 0 · Later 2", "Now 1 · Next 0 · Later 3", 1)
		kept = append(kept, strings.Replace(l, "Later: 2 intents", "Later: 3 intents", 1))
	}
	if got := strings.Join(kept, "\n"); got != without {
		t.Errorf("removing the state file changed more than Now's lane rows:\nwith (lane row dropped)\n%s\nwithout\n%s", got, without)
	}
}

// TestBoardOmitsTheStatusBlockWhereUnmanaged: a checkout abcd does not manage
// gets no block and no status field.
func TestBoardOmitsTheStatusBlockWhereUnmanaged(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	gitInitAt(t, repo)
	statusRecord(t, repo)
	t.Chdir(repo)
	if text := string(runCLI(t, "--view", "facilitator", "--format", "text")); strings.Contains(text, "status:") {
		t.Errorf("an unmanaged checkout rendered the block:\n%s", text)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(runCLI(t, "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if raw, has := got["status"]; has {
		t.Errorf("--json carries status=%s in an unmanaged checkout", raw)
	}
}

// TestBoardRendersLaterAsACount is ruling BV1 of 2026-09-29: the text board
// gives Later as a count of intents, in the singular for one, and never its
// rows.
func TestBoardRendersLaterAsACount(t *testing.T) {
	for _, tc := range []struct {
		later []statusblock.Row
		want  string
	}{
		{nil, "    Later: 0 intents\n"},
		{[]statusblock.Row{{ID: "itd-9", Title: "An idea", Bucket: "drafts"}}, "    Later: 1 intent\n"},
		{[]statusblock.Row{{ID: "itd-8", Title: "Refused", Bucket: "planned", Failing: []string{"spec_link"}}, {ID: "itd-9", Title: "An idea", Bucket: "drafts"}}, "    Later: 2 intents\n"},
	} {
		got := facilitatorBlock(&statusblock.Block{Now: []statusblock.Row{}, Next: []statusblock.Row{}, Later: tc.later})
		if !strings.HasSuffix(got, tc.want) {
			t.Errorf("%d Later rows render\n%s\nwant it to end on\n%s", len(tc.later), got, tc.want)
		}
		for _, r := range tc.later {
			if strings.Contains(got, r.ID) || strings.Contains(got, r.Title) {
				t.Errorf("the text board lists the Later row %s:\n%s", r.ID, got)
			}
		}
	}
}

// TestBoardRowShowsItsTarget is itd-2609212103572513 criterion 4 at the text
// board: a Now or Next row whose intent names a release shows the target in
// its brackets, after what places it there; a row with none shows none.
// Later is a count on the text board (ruling BV1), so a Later row's target is
// in --json and on the site's Status page.
func TestBoardRowShowsItsTarget(t *testing.T) {
	got := facilitatorBlock(&statusblock.Block{
		Now: []statusblock.Row{
			{ID: "itd-7", Title: "In a lane", Bucket: "planned", Target: "v0.11.0",
				Lane: &statusblock.Lane{Run: "run-1", Lane: "lane-1", Stage: "implement"}},
			{ID: "itd-5", Title: "The head", Bucket: "planned", Target: "next", NextUp: true},
		},
		Next: []statusblock.Row{
			{ID: "itd-4", Title: "Ready", Bucket: "planned", Target: "next"},
			{ID: "itd-6", Title: "Untargeted", Bucket: "planned"},
		},
		Later: []statusblock.Row{},
	})
	for _, want := range []string{
		"      itd-7  In a lane  [lane-1: implement (run-1); target v0.11.0]\n",
		"      itd-5  The head  [next up; target next]\n",
		"      itd-4  Ready  [target next]\n",
		"      itd-6  Untargeted\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the board must carry %q:\n%s", want, got)
		}
	}
}

// facilitatorBlock draws a status block in the facilitator's text view, wide
// enough that no row wraps, as the bare board draws it.
func facilitatorBlock(b *statusblock.Block) string {
	return strings.Join(board.Render(board.Input{Status: b}, board.Frame{View: board.Facilitator, Width: 1000}), "\n") + "\n"
}

// TestBoardSaysWhoMergesAndWhere is spc-2610161609350616 at the bare board:
// in a managed checkout the text says what the merge gate does in the mode it
// reads and the layer that said so (compared with its spaces collapsed, since
// the row wraps at the window), and --json carries the resolved
// facilitator.mode with its layer and origin. The mode is read as the gate
// reads it, from the default branch's committed .abcd/config.json beside the
// machine layer, so an auto in the checkout's working tree that main does not
// carry changes nothing, and a repository with no default branch yet has no
// mode to read. The product view is read in markdown, the form a host pastes,
// which no window width breaks.
func TestBoardSaysWhoMergesAndWhere(t *testing.T) {
	root := managedCheckout(t)
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: human (left to each contributor: not set, the bundled default): merges once the technical facilitator approves the head") {
		t.Fatalf("with no commit the board does not ask the computer's file alone:\n%s", text)
	}
	commitConfig(t, root, "")
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: human (left to each contributor: not set, the bundled default): merges once the technical facilitator approves the head") {
		t.Fatalf("with no layer the board does not say the bundled human's approval merges:\n%s", text)
	}
	if text := flattenSpace(string(runCLI(t, "--view", "product", "--format", "markdown"))); !strings.Contains(text, "facilitator: human (left to each contributor: not set, the bundled default): merges once the technical facilitator approves") {
		t.Fatalf("the product view does not say the bundled human's approval merges:\n%s", text)
	}
	commitConfig(t, root, `{"facilitator":{"mode":"human"}}`+"\n")
	if err := os.WriteFile(filepath.Join(root, ".abcd", "config.json"), []byte(`{"facilitator":{"mode":"auto"}}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: human (the project prevents auto, set in .abcd/config.json at main): merges once the technical facilitator approves the head") {
		t.Fatalf("an uncommitted auto decided the board, not main's human, as the gate reads it:\n%s", text)
	}
	assertBoardFacilitator(t, "human", ".abcd/config.json at main")
	commitConfig(t, root, `{"facilitator":{"mode":"auto"}}`+"\n")
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes the head") {
		t.Fatalf("main's auto is not named with its file and outcome:\n%s", text)
	}
	if text := flattenSpace(string(runCLI(t, "--view", "product", "--format", "markdown"))); !strings.Contains(text, "facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes") {
		t.Fatalf("the product view does not say main's auto merges autonomously:\n%s", text)
	}
	assertBoardFacilitator(t, "auto", ".abcd/config.json at main")
	// The project's auto stands above the computer's human (dcn-2611252132144530).
	writeMachineConfig(t, `{"facilitator":{"mode":"human"}}`+"\n")
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: auto (the project enforces it, set in .abcd/config.json at main): merges autonomously, once a review pair passes the head") {
		t.Fatalf("the computer's human decided the board over main's auto:\n%s", text)
	}
	assertBoardFacilitator(t, "auto", ".abcd/config.json at main")
}

// assertBoardFacilitator checks the board's --json facilitator is mode from the
// repository layer's origin, with no error.
func assertBoardFacilitator(t *testing.T, mode, origin string) {
	t.Helper()
	var got struct {
		Facilitator *struct {
			Key, Mode, Layer, Origin, Error string
		} `json:"facilitator"`
	}
	if err := json.Unmarshal(runCLI(t, "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if f := got.Facilitator; f == nil || f.Key != "facilitator.mode" || f.Mode != mode || f.Layer != "repo" || f.Origin != origin || f.Error != "" {
		t.Fatalf("--json facilitator = %+v; want facilitator.mode %s from the repo layer's %s", got.Facilitator, mode, origin)
	}
}

// TestBoardSaysAnUnreadableModeIsUnreadable: a key the reader refuses is
// drawn as not read, masked, and carried in --json as the error alone: no
// mode, layer or origin key, so a consumer testing for a mode finds none. The
// hostile bytes are in the key, which the refusal names as written, so the
// mask is what keeps them off the terminal.
func TestBoardSaysAnUnreadableModeIsUnreadable(t *testing.T) {
	root := managedCheckout(t)
	commitConfig(t, root, "{\"facilitator\":{\"\\u001b[31mmode\":\"auto\"}}\n")
	text := string(runCLI(t, "--view", "facilitator", "--format", "text"))
	if !strings.Contains(text, "  facilitator: not read (") || strings.ContainsRune(text, '\x1b') {
		t.Fatalf("an unreadable mode is not drawn as not read and masked:\n%q", text)
	}
	var got struct {
		Facilitator map[string]any `json:"facilitator"`
	}
	// The status line's merging element, which reads the same committed key,
	// says its refusal on stderr, so stdout alone is the JSON document.
	stdout, _, err := runCLISplit(t, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v:\n%s", err, stdout)
	}
	keys := slices.Sorted(maps.Keys(got.Facilitator))
	if !slices.Equal(keys, []string{"error", "key"}) || got.Facilitator["error"] == "" {
		t.Fatalf("--json facilitator = %v; want only key and error", got.Facilitator)
	}
}

// TestBoardNamesARefusedHomeThatDecidedWhoMerges: a home inside the working
// tree is refused, so the bundled human stands and the board says the refused
// home decided it, in the text and as home_refused in --json.
func TestBoardNamesARefusedHomeThatDecidedWhoMerges(t *testing.T) {
	root := managedCheckout(t)
	commitConfig(t, root, "")
	home := filepath.Join(root, "planted-home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	if text := flattenSpace(string(runCLI(t, "--view", "facilitator", "--format", "text"))); !strings.Contains(text, "facilitator: human (left to each contributor: abcd could not read your own settings file safely): merges once the technical facilitator approves the head") {
		t.Fatalf("a refused home is not named as what decided who merges:\n%s", text)
	}
	var got struct {
		Facilitator *struct {
			Mode        string
			HomeRefused bool `json:"home_refused"`
		} `json:"facilitator"`
	}
	// The refusal's note goes to stderr, so stdout stays one JSON document.
	stdout, stderr, err := runCLISplit(t, "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "HOME lies inside the git working tree") {
		t.Errorf("the refused home's note is not on stderr:\n%s", stderr)
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v:\n%s", err, stdout)
	}
	if f := got.Facilitator; f == nil || f.Mode != "human" || !f.HomeRefused {
		t.Fatalf("--json facilitator = %+v; want human with home_refused", got.Facilitator)
	}
}

// TestBoardOmitsWhoMergesOutsideAManagedCheckout: in a checkout abcd does not
// manage there is no merges line and no facilitator field.
func TestBoardOmitsWhoMergesOutsideAManagedCheckout(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	gitInitAt(t, repo)
	t.Chdir(repo)
	if text := string(runCLI(t, "--view", "facilitator", "--format", "text")); strings.Contains(text, "facilitator:") {
		t.Fatalf("an unmanaged checkout drew a facilitator line:\n%s", text)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(runCLI(t, "--json"), &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["facilitator"]; ok {
		t.Fatalf("an unmanaged checkout carried a facilitator field: %s", got["facilitator"])
	}
}
