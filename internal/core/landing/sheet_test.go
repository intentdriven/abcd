package landing

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The hand-run lane records its rounds through `abcd land`
// (itd-2612181318193433, spc-2612181856357566 step 4).

// handFile is one file of a sheet as a test reads it back.
type handFile struct {
	Kind   string `json:"kind"`
	Writer string `json:"writer"`
	Round  string `json:"round"`
	Head   string `json:"head"`
	Cause  string `json:"cause"`
	Full   bool   `json:"full"`
	Name   string `json:"name"`

	Reviewers []struct {
		ID          string `json:"id"`
		Role        string `json:"role"`
		Model       string `json:"model"`
		ModelStatus string `json:"model_status"`
		Verdict     string `json:"verdict"`
		Digest      string `json:"digest"`
	} `json:"reviewers"`
	Findings []struct {
		Reviewer          string `json:"reviewer"`
		Location          string `json:"location"`
		Severity          string `json:"severity"`
		Security          bool   `json:"security"`
		Disposition       string `json:"disposition"`
		DispositionStatus string `json:"disposition_status"`
	} `json:"findings"`
	Entries []struct {
		Location    string `json:"location"`
		Disposition string `json:"disposition"`
		Status      string `json:"status"`
	} `json:"entries"`
	Builder *struct {
		Model  string `json:"model"`
		Status string `json:"status"`
	} `json:"builder"`
}

// withSheetHome points the review sheets at a home of the test's own.
func withSheetHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	was := SheetHome
	SheetHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { SheetHome = was })
	return home
}

// sheetFilesOf reads every sheet of the repository at dir, each as its files
// in write order, with the raw bytes of the whole store besides.
func sheetFilesOf(t *testing.T, home, dir string) (sheets [][]handFile, raw string) {
	t.Helper()
	root, err := gitutil.RootCommit(dir)
	if err != nil {
		t.Fatal(err)
	}
	store := abcdhome.Path(home, reviewsheet.StoreLeaf, root)
	dirs, err := os.ReadDir(store)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ""
	}
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, d := range dirs {
		files, err := os.ReadDir(filepath.Join(store, d.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var sheet []handFile
		for _, f := range files {
			b, err := os.ReadFile(filepath.Join(store, d.Name(), f.Name()))
			if err != nil {
				t.Fatal(err)
			}
			all.Write(b)
			if f.Name() == "open.json" {
				continue
			}
			var hf handFile
			if err := json.Unmarshal(b, &hf); err != nil {
				t.Fatalf("%s: %v", f.Name(), err)
			}
			sheet = append(sheet, hf)
		}
		sheets = append(sheets, sheet)
	}
	return sheets, all.String()
}

func ofHandKind(sheet []handFile, kind string) []handFile {
	var out []handFile
	for _, f := range sheet {
		if f.Kind == kind {
			out = append(out, f)
		}
	}
	return out
}

func hasReceipt(repo *gittest.Repo, sha string) bool {
	_, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(ReviewReceiptsRelDir), sha))
	return err == nil
}

// findingReturn is a return that cites two findings and states a verdict
// naming head.
func findingReturn(head, verdict string) string {
	return "Reviewed head: " + head[:9] + "\n\n# return\n\n## Findings\n\n" +
		"- **a.txt:1** [major] the first thing, SECRET-WORDS-OF-THE-RETURN\n" +
		"- **a.txt:2** (minor) the second thing\n\n### Verdict\n\nHead: " + head + "\n" + verdict + "\n"
}

// handLane is a repository whose origin's default branch stands at its first
// commit and a branch, feat, with one commit above it: the shape of a hand-run
// lane, whose head the default branch does not reach, so its sheet stays open.
func handLane(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	repo, base := reviewRepo(t)
	repo.Git("update-ref", "refs/remotes/origin/main", base)
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	repo.Git("checkout", "-q", "-b", "feat")
	repo.Write("a.txt", "a changed\n")
	repo.Commit("the lane's change")
	return repo, repo.Git("rev-parse", "HEAD")
}

func pair(head string) []ReviewReturn {
	return []ReviewReturn{
		{Name: "ruthless.md", Text: findingReturn(head, "SHIP")},
		{Name: "security.md", Text: reviewReturn(head, "APPROVE")},
	}
}

func TestAPassingPairWritesTheReceiptAndTheRoundInOneAct(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := handLane(t)
	d := SheetDecl{
		Reviewers: []SheetReviewer{{"ruthless", "claude-opus-5-5"}, {"security", "claude-opus-5-5"}},
		Cause:     "first",
	}
	receipt, out, err := RecordReviewDeclared(repo.Root(), sha, "feat", pair(sha), d)
	if err != nil {
		t.Fatal(err)
	}
	if !hasReceipt(repo, sha) || receipt == "" {
		t.Fatal("no receipt was written")
	}
	if out.Written == nil || out.Written.Round != "h1" || out.Written.Head != sha || out.Written.Cause != reviewsheet.CauseFirst || !out.Written.Opened || len(out.Written.Returns) != 2 {
		t.Fatalf("written = %+v", out.Written)
	}
	sheets, raw := sheetFilesOf(t, home, repo.Root())
	if len(sheets) != 1 {
		t.Fatalf("%d sheets", len(sheets))
	}
	rounds := ofHandKind(sheets[0], "round")
	if len(rounds) != 1 || rounds[0].Cause != "first" || !rounds[0].Full || rounds[0].Writer != "hand" || len(rounds[0].Reviewers) != 2 {
		t.Fatalf("rounds = %+v", rounds)
	}
	r0 := rounds[0].Reviewers[0]
	if r0.Role != "ruthless" || r0.Model != "claude-opus-5-5" || r0.ModelStatus != "declared" || r0.Verdict != "pass" || len(r0.Digest) != 64 {
		t.Fatalf("reviewer = %+v", r0)
	}
	if len(rounds[0].Findings) != 2 || rounds[0].Findings[0].Location != "a.txt:1" || rounds[0].Findings[0].Severity != "major" ||
		rounds[0].Findings[1].Severity != "minor" || rounds[0].Findings[0].Disposition != "" {
		t.Fatalf("findings = %+v", rounds[0].Findings)
	}
	if strings.Contains(raw, "SECRET-WORDS-OF-THE-RETURN") {
		t.Fatal("the sheet holds the text of a return")
	}
}

func TestAFailingPairIsRefusedAndWritesNothingAnywhere(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := reviewRepo(t)
	returns := []ReviewReturn{
		{Name: "a.md", Text: findingReturn(sha, "SHIP")},
		{Name: "b.md", Text: reviewReturn(sha, "FIX FIRST")},
	}
	if _, _, err := RecordReviewDeclared(repo.Root(), sha, "main", returns, SheetDecl{}); err == nil {
		t.Fatal("a failing return was recorded")
	}
	if hasReceipt(repo, sha) {
		t.Fatal("a refused pair left a receipt")
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatalf("a refused pair wrote a sheet: %+v", sheets)
	}
}

func TestRecordRoundWritesAFailingReturnToTheSheetAlone(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := reviewRepo(t)
	returns := []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "FIX FIRST")}}
	out, err := RecordRound(repo.Root(), "main", sha, returns, "", SheetDecl{Reviewers: []SheetReviewer{{"ruthless", "claude-opus-5-5"}}})
	if err != nil {
		t.Fatal(err)
	}
	if hasReceipt(repo, sha) {
		t.Fatal("--record-round wrote a receipt the merge gate could read")
	}
	if out.Written == nil || len(out.Written.Returns) != 1 || out.Written.Returns[0].Verdict != reviewsheet.VerdictFail {
		t.Fatalf("written = %+v", out.Written)
	}
	sheets, _ := sheetFilesOf(t, home, repo.Root())
	rounds := ofHandKind(sheets[0], "round")
	// no cause declared: the round is not a full round
	if len(rounds) != 1 || rounds[0].Full || rounds[0].Reviewers[0].Verdict != "fail" {
		t.Fatalf("rounds = %+v", rounds)
	}
	// and the merge gate reads none of it
	if got, err := reviewReceipt(repo.Root(), sha); err != nil || got != "" {
		t.Fatalf("the gate found %q, %v", got, err)
	}
}

func TestRecordRoundRefusesWhatItCannotReadAndWritesNothing(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := reviewRepo(t)
	other := strings.Repeat("a", 40)
	cases := map[string][]ReviewReturn{
		"no verdict":         {{Name: "a.md", Text: "Reviewed head: " + sha[:9] + "\n\nHead: " + sha + "\nSHIP\n"}},
		"a head not held":    {{Name: "a.md", Text: reviewReturn(other, "SHIP")}},
		"no full head named": {{Name: "a.md", Text: "### Verdict\n\nSHIP\n"}},
	}
	for name, returns := range cases {
		_, err := RecordRound(repo.Root(), "main", sha, returns, "", SheetDecl{})
		var use *SheetUsageError
		if !errors.As(err, &use) {
			t.Fatalf("%s: err = %v; want a refusal of the call", name, err)
		}
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatalf("a refused call wrote a sheet: %+v", sheets)
	}
	// a head that is a commit the branch does not hold
	repo.Git("checkout", "-q", "-b", "side")
	repo.Write("b.txt", "b\n")
	repo.Commit("on the side")
	side := repo.Git("rev-parse", "HEAD")
	_, err := RecordRound(repo.Root(), "main", sha, []ReviewReturn{{Name: "a.md", Text: reviewReturn(side, "SHIP")}}, "", SheetDecl{})
	var use *SheetUsageError
	if !errors.As(err, &use) {
		t.Fatalf("a head the branch does not hold: %v", err)
	}
}

func TestReturnsJudgingDifferentHeadsAreNotOneRound(t *testing.T) {
	home := withSheetHome(t)
	repo, first := reviewRepo(t)
	repo.Write("a.txt", "b\n")
	repo.Commit("a second commit")
	second := repo.Git("rev-parse", "HEAD")
	returns := []ReviewReturn{{Name: "a.md", Text: reviewReturn(first, "SHIP")}, {Name: "b.md", Text: reviewReturn(second, "SHIP")}}
	_, err := RecordRound(repo.Root(), "main", second, returns, "", SheetDecl{})
	var use *SheetUsageError
	if !errors.As(err, &use) || !strings.Contains(err.Error(), "one head") {
		t.Fatalf("err = %v; want a refusal naming one head", err)
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatal("a refused call wrote a sheet")
	}
}

func TestAStoreThatCannotBeWrittenStopsOnlyTheSheetAlone(t *testing.T) {
	// a file stands where the home should be a folder
	bad := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(bad, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	was := SheetHome
	SheetHome = func() (string, error) { return bad, nil }
	t.Cleanup(func() { SheetHome = was })
	repo, sha := reviewRepo(t)

	_, err := RecordRound(repo.Root(), "main", sha, []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "FIX FIRST")}}, "", SheetDecl{})
	var store *SheetStoreError
	if !errors.As(err, &store) {
		t.Fatalf("--record-round with an unwritable store: %v; want a store error", err)
	}
	// a passing pair still writes its receipt and says so in one line
	_, out, err := RecordReviewDeclared(repo.Root(), sha, "main", pair(sha), SheetDecl{})
	if err != nil || !hasReceipt(repo, sha) {
		t.Fatalf("a passing pair with an unwritable store: %v", err)
	}
	if len(out.Notes) != 1 || !strings.Contains(out.Notes[0], "the receipt stands") || strings.Contains(out.Notes[0], "\n") {
		t.Fatalf("notes = %q", out.Notes)
	}
}

func TestAHandRoundIsKnownByItsHeadAndItsCause(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := handLane(t)
	one := []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "SHIP")}}
	two := []ReviewReturn{{Name: "b.md", Text: reviewReturn(sha, "APPROVE")}}
	for _, c := range []struct {
		returns []ReviewReturn
		cause   string
	}{{one, "first"}, {one, "first"}, {two, "first"}, {two, "fix"}, {two, ""}} {
		if _, err := RecordRound(repo.Root(), "feat", sha, c.returns, "", SheetDecl{Cause: c.cause}); err != nil {
			t.Fatal(err)
		}
	}
	sheets, _ := sheetFilesOf(t, home, repo.Root())
	if len(sheets) != 1 {
		t.Fatalf("%d sheets, want one", len(sheets))
	}
	for _, r := range ofHandKind(sheets[0], "round") {
		if r.Round != "h1" {
			t.Fatalf("a re-recording opened round %s; one head is one round", r.Round)
		}
	}
	// the last declaration that named a cause stands, and none keeps it
	rounds := ofHandKind(sheets[0], "round")
	if last := rounds[len(rounds)-1]; last.Cause != "" {
		t.Fatalf("a recording declaring no cause wrote cause %q", last.Cause)
	}
}

func TestADeltaRecordingDeclaresTheDeltaCause(t *testing.T) {
	home := withSheetHome(t)
	repo, base := reviewRepo(t)
	repo.Write("a.txt", "b\n")
	repo.Commit("wording")
	head := repo.Git("rev-parse", "HEAD")
	ret := []ReviewReturn{{Name: "a.md", Text: deltaReturn(base, head, "ruthless", "SHIP")}}
	if _, err := RecordRound(repo.Root(), "main", head, ret, base, SheetDecl{}); err != nil {
		t.Fatal(err)
	}
	sheets, _ := sheetFilesOf(t, home, repo.Root())
	r := ofHandKind(sheets[0], "round")[0]
	if r.Cause != "delta" || r.Full {
		t.Fatalf("round = %+v; a delta review is not a full round", r)
	}
	if _, err := RecordRound(repo.Root(), "main", head, ret, base, SheetDecl{Cause: "first"}); err == nil {
		t.Fatal("--rests-on took a cause")
	}
	if _, err := RecordRound(repo.Root(), "main", head, ret, head, SheetDecl{}); err == nil {
		t.Fatal("a delta resting on itself was recorded")
	}
	if _, err := RecordRound(repo.Root(), "main", head, ret, "abc", SheetDecl{}); err == nil {
		t.Fatal("a delta resting on a short name was recorded")
	}
}

func TestDispositionsAreDeclaredPerFindingAtTheFirstRecordingOrLater(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := handLane(t)
	ret := []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "FIX FIRST")}}
	d := SheetDecl{Dispositions: []SheetDisposition{{"a.txt:1", "fixed"}}}
	if _, err := RecordRound(repo.Root(), "feat", sha, ret, "", d); err != nil {
		t.Fatal(err)
	}
	// later: the same return again with a disposition for the other finding
	later := SheetDecl{Dispositions: []SheetDisposition{{"a.txt:2", "filed"}}}
	if _, err := RecordRound(repo.Root(), "feat", sha, ret, "", later); err != nil {
		t.Fatal(err)
	}
	// and again with none: it keeps the earlier ones, so it writes no entry
	if _, err := RecordRound(repo.Root(), "feat", sha, ret, "", SheetDecl{}); err != nil {
		t.Fatal(err)
	}
	sheets, _ := sheetFilesOf(t, home, repo.Root())
	rounds := ofHandKind(sheets[0], "round")
	if len(rounds) != 3 {
		t.Fatalf("%d round files", len(rounds))
	}
	f := rounds[0].Findings
	if f[0].Disposition != "fixed" || f[0].DispositionStatus != "declared" || f[1].Disposition != "" {
		t.Fatalf("first recording findings = %+v; a finding with none declared holds none, and reads unknown", f)
	}
	if len(rounds[1].Entries) != 1 || rounds[1].Entries[0].Location != "a.txt:2" || rounds[1].Entries[0].Disposition != "filed" || rounds[1].Entries[0].Status != "declared" {
		t.Fatalf("second recording entries = %+v", rounds[1].Entries)
	}
	if len(rounds[2].Entries) != 0 {
		t.Fatalf("a recording with no disposition wrote %+v", rounds[2].Entries)
	}
}

func TestADeclarationMisusedRefusesTheCallAndWritesNothing(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := reviewRepo(t)
	ret := []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "FIX FIRST")}}
	cases := map[string]SheetDecl{
		"a role outside the set":            {Reviewers: []SheetReviewer{{"judge", "claude-opus-5-5"}}},
		"a model that is no name":           {Reviewers: []SheetReviewer{{"ruthless", "two words"}}},
		"more pairs than returns":           {Reviewers: []SheetReviewer{{"ruthless", "m1"}, {"security", "m2"}, {"other", "m3"}}},
		"a cause outside the set":           {Cause: "delta"},
		"a builder that is no name":         {Builder: "a b"},
		"a disposition outside the set":     {Dispositions: []SheetDisposition{{"a.txt:1", "struck"}}},
		"a disposition naming no finding":   {Dispositions: []SheetDisposition{{"a.txt:9", "fixed"}}},
		"one location given two values":     {Dispositions: []SheetDisposition{{"a.txt:1", "fixed"}, {"a.txt:1", "left"}}},
		"an unknown location given a value": {Dispositions: []SheetDisposition{{"unknown", "fixed"}}},
	}
	for name, d := range cases {
		_, err := RecordRound(repo.Root(), "main", sha, ret, "", d)
		var use *SheetUsageError
		if !errors.As(err, &use) {
			t.Errorf("%s: err = %v; want a refusal of the call", name, err)
		}
		// the same misuse beside a passing pair refuses before the receipt
		_, _, err = RecordReviewDeclared(repo.Root(), sha, "main", pair(sha), d)
		if !errors.As(err, &use) || hasReceipt(repo, sha) {
			t.Errorf("%s: a passing pair: err = %v, receipt %v", name, err, hasReceipt(repo, sha))
		}
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatalf("a refused call wrote a sheet: %+v", sheets)
	}
}

func TestNewSheetOpensANewSheetBeforeTheRoundIsWritten(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := handLane(t)
	ret := []ReviewReturn{{Name: "a.md", Text: findingReturn(sha, "FIX FIRST")}}
	for _, ns := range []bool{false, false, true} {
		if _, err := RecordRound(repo.Root(), "feat", sha, ret, "", SheetDecl{NewSheet: ns}); err != nil {
			t.Fatal(err)
		}
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 2 {
		t.Fatalf("%d sheets; --new-sheet opens a second and an ordinary recording opens none", len(sheets))
	}
}

// laneWithTrailers is a repository whose origin's default branch stands at
// its first commit, and a branch of two commits above it with the trailers
// given, oldest first.
func laneWithTrailers(t *testing.T, trailers ...string) (*gittest.Repo, string) {
	t.Helper()
	repo, base := reviewRepo(t)
	repo.Git("update-ref", "refs/remotes/origin/main", base)
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	repo.Git("checkout", "-q", "-b", "feat")
	for i, tr := range trailers {
		repo.Write("f"+string(rune('a'+i))+".txt", "x\n")
		msg := "commit " + string(rune('a'+i))
		if tr != "" {
			msg += "\n\nAssisted-by: " + tr
		}
		repo.Commit(msg)
	}
	return repo, repo.Git("rev-parse", "HEAD")
}

func TestTheBuilderIsReadFromTheLanesEarliestModelNamingTrailer(t *testing.T) {
	for _, c := range []struct {
		name     string
		trailers []string
		declared string
		want     string
		status   string
	}{
		{"the earliest naming one, a None and an abcd trailer passed over", []string{"None", "abcd:0.19.0", "Claude:claude-sonnet-5-5", "Claude:claude-opus-5-5"}, "declared-model", "claude-sonnet-5-5", "commit"},
		{"no trailer names one: the declaration", []string{"None", ""}, "declared-model", "declared-model", "declared"},
		{"a trailer over a declaration", []string{"OpenAI:gpt-5"}, "declared-model", "gpt-5", "commit"},
		{"none at all", []string{""}, "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := withSheetHome(t)
			repo, head := laneWithTrailers(t, c.trailers...)
			ret := []ReviewReturn{{Name: "a.md", Text: reviewReturn(head, "FIX FIRST")}}
			if _, err := RecordRound(repo.Root(), "feat", head, ret, "", SheetDecl{Builder: c.declared}); err != nil {
				t.Fatal(err)
			}
			sheets, _ := sheetFilesOf(t, home, repo.Root())
			var got *struct {
				Model  string `json:"model"`
				Status string `json:"status"`
			}
			for _, e := range ofHandKind(sheets[0], "event") {
				if e.Name == reviewsheet.EventBuilder {
					got = e.Builder
				}
			}
			switch {
			case c.want == "" && got != nil:
				t.Fatalf("builder %+v written where none is known", got)
			case c.want != "" && (got == nil || got.Model != c.want || got.Status != c.status):
				t.Fatalf("builder = %+v, want %s (%s)", got, c.want, c.status)
			}
		})
	}
}

func TestTheLoopsOwnReceiptWritesNoRound(t *testing.T) {
	home := withSheetHome(t)
	repo, sha := reviewRepo(t)
	if _, err := WriteReviewReceipt(repo.Root(), sha, pair(sha)); err != nil {
		t.Fatal(err)
	}
	if !hasReceipt(repo, sha) {
		t.Fatal("no receipt")
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatalf("the loop's receipt writer wrote a round: %+v", sheets)
	}
}

func TestSheetFlagsCauseTheSetIsClosed(t *testing.T) {
	for _, c := range SheetCauses {
		if _, ok := sheetCauseOf[c]; !ok {
			t.Fatalf("cause %q has no sheet cause", c)
		}
	}
	if slices.Contains(SheetCauses, "delta") {
		t.Fatal("a delta review is declared by --rests-on alone")
	}
}

func builderOf(sheet []handFile) *struct {
	Model  string `json:"model"`
	Status string `json:"status"`
} {
	for _, e := range ofHandKind(sheet, "event") {
		if e.Name == reviewsheet.EventBuilder {
			return e.Builder
		}
	}
	return nil
}

func TestNewSheetStillWritesTheLanesBuilderOntoTheSheetItOpens(t *testing.T) {
	home := withSheetHome(t)
	repo, head := laneWithTrailers(t, "Claude:claude-sonnet-5-5")
	ret := []ReviewReturn{{Name: "a.md", Text: reviewReturn(head, "FIX FIRST")}}
	out, err := RecordRound(repo.Root(), "feat", head, ret, "", SheetDecl{NewSheet: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Notes) != 0 {
		t.Fatalf("notes = %v; the builder write failed on the sheet it was meant for", out.Notes)
	}
	sheets, _ := sheetFilesOf(t, home, repo.Root())
	if b := builderOf(sheets[0]); b == nil || b.Model != "claude-sonnet-5-5" {
		t.Fatalf("builder = %+v; the new sheet holds none", b)
	}
}

func TestARecordedRoundMustBeTheKindTheFlagsDeclare(t *testing.T) {
	home := withSheetHome(t)
	repo, base := reviewRepo(t)
	repo.Write("a.txt", "b\n")
	repo.Commit("wording")
	head := repo.Git("rev-parse", "HEAD")
	delta := []ReviewReturn{{Name: "d.md", Text: deltaReturn(base, head, "ruthless", "SHIP")}}
	full := []ReviewReturn{{Name: "f.md", Text: reviewReturn(head, "SHIP")}}
	var use *SheetUsageError
	if _, err := RecordRound(repo.Root(), "main", head, delta, "", SheetDecl{Cause: "fix"}); !errors.As(err, &use) {
		t.Fatalf("a delta return recorded as a full round: %v", err)
	}
	if _, err := RecordRound(repo.Root(), "main", head, full, base, SheetDecl{}); !errors.As(err, &use) {
		t.Fatalf("a full return recorded as a delta: %v", err)
	}
	if sheets, _ := sheetFilesOf(t, home, repo.Root()); len(sheets) != 0 {
		t.Fatalf("a refused call wrote a sheet: %+v", sheets)
	}
	if _, err := RecordRound(repo.Root(), "main", head, delta, base, SheetDecl{}); err != nil {
		t.Fatalf("a delta return recorded as a delta: %v", err)
	}
	if _, err := RecordRound(repo.Root(), "main", head, full, "", SheetDecl{}); err != nil {
		t.Fatalf("a full return recorded as a full round: %v", err)
	}
}

func TestTheSixteenReturnCapBindsTheSheetWriteAlone(t *testing.T) {
	withSheetHome(t)
	repo, sha := reviewRepo(t)
	var many []ReviewReturn
	for i := 0; i < 17; i++ {
		many = append(many, ReviewReturn{Name: "r.md", Text: reviewReturn(sha, "SHIP") + strings.Repeat("x", i)})
	}
	var use *SheetUsageError
	if _, err := RecordRound(repo.Root(), "main", sha, many, "", SheetDecl{}); !errors.As(err, &use) {
		t.Fatalf("17 returns to --record-round: %v", err)
	}
	receipt, _, err := RecordReviewDeclared(repo.Root(), sha, "main", many, SheetDecl{})
	if err != nil || receipt == "" || !hasReceipt(repo, sha) {
		t.Fatalf("the receipt path refused 17 passing returns: %v", err)
	}
}

func TestOnlyTheVerdictLinesHeadIsLookedUpAndTheRefusalNamesIt(t *testing.T) {
	withSheetHome(t)
	repo, base := reviewRepo(t)
	repo.Write("a.txt", "b\n")
	repo.Commit("wording")
	head := repo.Git("rev-parse", "HEAD")
	gone := strings.Repeat("c", 40)
	text := "Reviewed delta: " + base + ".." + gone + "\n\nSee " + base + " and " + head + ".\n\n### Verdict\n\nHead: " + gone + "\nSHIP\n"
	_, err := RecordRound(repo.Root(), "main", head, []ReviewReturn{{Name: "d.md", Text: text}}, base, SheetDecl{})
	if err == nil || !strings.Contains(err.Error(), gone) || strings.Contains(err.Error(), "judges") {
		t.Fatalf("err = %v; want a refusal naming the verdict's head %s as one the branch does not hold", err, gone)
	}
}
