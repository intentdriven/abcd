package lint_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The receipt carry (iss-2612022218233502): a review done at one commit still
// counts at a later one when nothing the gate reads differs between them, so a
// fix or a re-roll that leaves a gate's reads alone does not send that gate's
// review round again.

const (
	docsGate  = "docs-currency-reviewer"
	crossGate = "iss35-brief-surface-crosscheck"
)

// carryCutOutputs names the paths a fixture's cut writes, as the front door
// names them.
func carryCutOutputs(string) ([]string, error) {
	return []string{"CHANGELOG.md", "RELEASE.md", ".abcd/development/releases/", ".claude-plugin/marketplace.json"}, nil
}

// carryFixture is a release branch whose tip, the reviewed commit, carries a
// user page, code, a brief chapter and the cut's outputs, with a PROMOTE for
// each gate naming it in the working tree. It returns the reviewed commit.
func carryFixture(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	r, _ := releaseFixture(t)
	r.Write("docs/guide.md", "a guide\n")
	r.Write("internal/a/a.go", "package a\n")
	r.Write(".abcd/development/brief/04-surfaces/01-a.md", "a chapter\n")
	r.Write("RELEASE.md", "# 1.0.0\n")
	r.Write(".claude-plugin/marketplace.json", "{}\n")
	r.Commit("reviewed")
	reviewed := r.Git("rev-parse", "HEAD")
	writeReceipts(r, reviewed)
	return r, reviewed
}

// writeReceipts writes a PROMOTE for both gates naming commit.
func writeReceipts(r *gittest.Repo, commit string) {
	dir := ".abcd/work/reviews/" + commit + "/"
	r.Write(dir+docsGate+".json", promote(docsGate, commit))
	r.Write(dir+crossGate+".json", promote(crossGate, commit))
}

// advance commits a change to each path, leaving the receipts uncommitted as a
// re-roll leaves them, and returns the new HEAD.
func advance(t *testing.T, r *gittest.Repo, paths ...string) string {
	t.Helper()
	for _, p := range paths {
		r.Write(p, "changed: "+p+"\n")
	}
	for _, p := range paths {
		r.Git("add", "--", p)
	}
	r.Git("commit", "-m", "after the review")
	return r.Git("rev-parse", "HEAD")
}

func gateCarry(t *testing.T, c lint.ReceiptCarry, gate string) lint.GateCarry {
	t.Helper()
	for _, g := range c.Gates {
		if g.Gate == gate {
			return g
		}
	}
	t.Fatalf("no outcome for gate %s in %+v", gate, c)
	return lint.GateCarry{}
}

func exists(t *testing.T, r *gittest.Repo, rel string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(r.Root(), filepath.FromSlash(rel)))
	return err == nil
}

// readCarried is the receipt at rel, decoded.
func readCarried(t *testing.T, r *gittest.Repo, rel string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.Root(), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("carried receipt %s does not parse: %v\n%s", rel, err, data)
	}
	return m
}

func subjectOf(m map[string]any) string {
	s, _ := m["subject"].(map[string]any)
	d, _ := s["digest"].(map[string]any)
	c, _ := d["gitCommit"].(string)
	return c
}

func TestCarryReceiptsCarriesOnlyTheGateWhoseReadsAreUnchanged(t *testing.T) {
	r, reviewed := carryFixture(t)
	head := advance(t, r, "docs/guide.md")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if c.From != reviewed || c.To != head {
		t.Errorf("carry from %s to %s, want %s to %s", c.From, c.To, reviewed, head)
	}
	cross := gateCarry(t, c, crossGate)
	if !cross.Carried {
		t.Fatalf("the cross-check reads no user page, so a docs fix must carry its receipt, got %+v", cross)
	}
	dst := ".abcd/work/reviews/" + head + "/" + crossGate + ".json"
	m := readCarried(t, r, dst)
	if subjectOf(m) != head || m["carriedFrom"] != reviewed {
		t.Errorf("carried receipt must name %s and carry from %s, got subject %q carriedFrom %v", head, reviewed, subjectOf(m), m["carriedFrom"])
	}
	if exists(t, r, ".abcd/work/reviews/"+reviewed+"/"+crossGate+".json") {
		t.Errorf("a carried receipt is moved, not copied: the receipt for %s is still there", reviewed)
	}

	docs := gateCarry(t, c, docsGate)
	if docs.Carried || !reflect.DeepEqual(docs.Changed, []string{"docs/guide.md"}) {
		t.Errorf("the docs review reads the page that changed: want it left, naming docs/guide.md, got %+v", docs)
	}
	if !exists(t, r, ".abcd/work/reviews/"+reviewed+"/"+docsGate+".json") || exists(t, r, ".abcd/work/reviews/"+head+"/"+docsGate+".json") {
		t.Errorf("a receipt left uncarried stays where it was and nothing is written for %s", head)
	}
	if c.Complete() {
		t.Errorf("a carry that left a gate is not complete")
	}
}

func TestCarryReceiptsCarriesNeitherGateOverACodeChange(t *testing.T) {
	r, reviewed := carryFixture(t)
	advance(t, r, "internal/a/a.go")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	for _, gate := range []string{docsGate, crossGate} {
		g := gateCarry(t, c, gate)
		if g.Carried || !reflect.DeepEqual(g.Changed, []string{"internal/a/a.go"}) {
			t.Errorf("every gate reads the code: %s must be left naming internal/a/a.go, got %+v", gate, g)
		}
	}
}

func TestCarryReceiptsCarriesTheDocsReviewOverABriefFix(t *testing.T) {
	r, reviewed := carryFixture(t)
	head := advance(t, r, ".abcd/development/brief/04-surfaces/01-a.md")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if g := gateCarry(t, c, docsGate); !g.Carried {
		t.Errorf("the docs review reads no brief chapter, so it must carry, got %+v", g)
	}
	if g := gateCarry(t, c, crossGate); g.Carried || !reflect.DeepEqual(g.Changed, []string{".abcd/development/brief/04-surfaces/01-a.md"}) {
		t.Errorf("the cross-check reads the brief chapter that changed, got %+v", g)
	}
	if !exists(t, r, ".abcd/work/reviews/"+head+"/"+docsGate+".json") {
		t.Errorf("the carried docs receipt must be written for %s", head)
	}
}

func TestCarryReceiptsCarriesTheCrossCheckOverTheRoll(t *testing.T) {
	r, reviewed := carryFixture(t)
	advance(t, r, "CHANGELOG.md", "RELEASE.md", ".claude-plugin/marketplace.json", ".abcd/development/releases/0.9.0.md")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if g := gateCarry(t, c, crossGate); !g.Carried {
		t.Errorf("the cross-check reads none of the cut's own outputs, so a re-roll must carry it, got %+v", g)
	}
	want := []string{".abcd/development/releases/0.9.0.md", ".claude-plugin/marketplace.json", "CHANGELOG.md", "RELEASE.md"}
	if g := gateCarry(t, c, docsGate); g.Carried || !reflect.DeepEqual(g.Changed, want) {
		t.Errorf("the docs review reads the changelog and the release page: want it left naming %v, got %+v", want, g)
	}
}

func TestCarryReceiptsCarriesBothOverTheWorkingTierAndThenPasses(t *testing.T) {
	r, reviewed := carryFixture(t)
	rel, body := openIssue("iss-2612020000000001")
	r.Write(rel, body)
	r.Write(".abcd/work/decisions/dcn-2612020000000002-a.md", "a decision\n")
	r.Git("add", "--", rel, ".abcd/work/decisions/")
	r.Git("commit", "-m", "a capture and a decision")
	head := r.Git("rev-parse", "HEAD")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Complete() {
		t.Fatalf("no gate reads the working tier: both must carry, got %+v", c)
	}
	if exists(t, r, ".abcd/work/reviews/"+reviewed) {
		t.Errorf("the emptied receipts directory of %s must go with its receipts", reviewed)
	}
	r.Commit("receipts")
	check, err := lint.CheckReleaseReceipts(r.Root(), carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if !check.Pass || check.Commit != head {
		t.Errorf("carried receipts must pass the release job's gate at %s, got %+v", head, check)
	}
}

func TestCarryReceiptsNeverOverwritesAReceipt(t *testing.T) {
	r, reviewed := carryFixture(t)
	head := advance(t, r, "docs/guide.md")
	dst := ".abcd/work/reviews/" + head + "/" + crossGate + ".json"
	own := strings.Replace(promote(crossGate, head), "claude-opus-4-8", "claude-opus-4-9", 1)
	r.Write(dst, own)

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if g := gateCarry(t, c, crossGate); g.Carried || !strings.Contains(g.Reason, "already") {
		t.Errorf("a receipt already naming %s must stand, got %+v", head, g)
	}
	data, _ := os.ReadFile(filepath.Join(r.Root(), filepath.FromSlash(dst)))
	if string(data) != own {
		t.Errorf("the receipt already there was rewritten:\n%s", data)
	}
	if !exists(t, r, ".abcd/work/reviews/"+reviewed+"/"+crossGate+".json") {
		t.Errorf("a receipt that was not carried must stay where it was")
	}
}

func TestCarryReceiptsLeavesAReceiptThatNamesAnotherCommit(t *testing.T) {
	r, reviewed := carryFixture(t)
	advance(t, r, "docs/guide.md")
	other := strings.Repeat("a", 40)
	r.Write(".abcd/work/reviews/"+reviewed+"/"+crossGate+".json", promote(crossGate, other))

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if g := gateCarry(t, c, crossGate); g.Carried || !strings.Contains(g.Reason, other) {
		t.Errorf("a receipt naming %s is not a review of %s and must not carry, got %+v", other, reviewed, g)
	}
}

func TestCarryReceiptsRefusesAFromThatIsNotAnEarlierCommit(t *testing.T) {
	r, reviewed := carryFixture(t)
	for _, from := range []string{"HEAD", reviewed[:12], strings.Repeat("b", 40)} {
		if _, err := lint.CarryReceipts(r.Root(), from, carryCutOutputs); err == nil {
			t.Errorf("carry from %q must refuse: it names no commit by its full sha", from)
		}
	}
	if _, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs); err == nil {
		t.Errorf("carry from HEAD itself must refuse: there is nothing to carry")
	}
}

// A carry moves a review forward along one line: a commit off HEAD's history
// is no earlier commit, whatever its receipts say, and nothing is moved.
func TestCarryReceiptsRefusesAFromOffHEADsHistory(t *testing.T) {
	r, _ := carryFixture(t)
	r.Git("switch", "-q", "-c", "side")
	side := advance(t, r, "docs/guide.md")
	writeReceipts(r, side)
	r.Git("switch", "-q", "release")
	advance(t, r, ".abcd/development/brief/04-surfaces/01-a.md")

	_, err := lint.CarryReceipts(r.Root(), side, carryCutOutputs)
	if err == nil || !strings.Contains(err.Error(), "not an ancestor of HEAD") {
		t.Fatalf("carry from %s, off HEAD's history, must refuse naming it no ancestor of HEAD, got %v", side, err)
	}
	for _, gate := range []string{docsGate, crossGate} {
		if !exists(t, r, ".abcd/work/reviews/"+side+"/"+gate+".json") {
			t.Errorf("a refused carry moves nothing: the %s receipt for %s is gone", gate, side)
		}
	}
}

// A submodule bumped between the two commits is a change every gate reads,
// even when .gitmodules tells git to ignore it, so neither receipt carries.
func TestCarryReceiptsLeavesBothGatesOverASubmoduleItsConfigIgnores(t *testing.T) {
	r, _ := releaseFixture(t)
	base := r.Git("rev-parse", "HEAD")
	r.Write("docs/guide.md", "a guide\n")
	r.Write(".gitmodules", "[submodule \"mod\"]\n\tpath = vendor/mod\n\turl = ./mod\n\tignore = all\n")
	r.Git("add", "--", "docs/guide.md", ".gitmodules")
	r.Git("update-index", "--add", "--cacheinfo", "160000,"+base+",vendor/mod")
	r.Git("commit", "-m", "reviewed")
	reviewed := r.Git("rev-parse", "HEAD")
	writeReceipts(r, reviewed)
	r.Git("update-index", "--cacheinfo", "160000,"+reviewed+",vendor/mod")
	r.Git("commit", "-m", "bump the submodule")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	for _, gate := range []string{docsGate, crossGate} {
		if g := gateCarry(t, c, gate); g.Carried || !reflect.DeepEqual(g.Changed, []string{"vendor/mod"}) {
			t.Errorf("the submodule bump is a change %s reads: want it left naming vendor/mod, got %+v", gate, g)
		}
	}
}

// What each gate reads is decided by HEAD's tree: an uncommitted workflow that
// drops a gate, or an uncommitted record-lint config, changes nothing the
// carry compares.
func TestCarryReceiptsReadsTheGatesAndTheConfigFromHEAD(t *testing.T) {
	r, reviewed := carryFixture(t)
	advance(t, r, "docs/guide.md")
	r.Write(lint.ReleaseWorkflowPath, strings.Replace(armedWorkflow, "--require-gate docs-currency-reviewer \\\n", "", 1))
	r.Write(".abcd/record-lint.json", "{ not the committed config\n")

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatalf("the carry reads HEAD's workflow and config, never the working tree's: %v", err)
	}
	var gates []string
	for _, g := range c.Gates {
		gates = append(gates, g.Gate)
	}
	if !reflect.DeepEqual(gates, []string{docsGate, crossGate}) {
		t.Fatalf("the gates are HEAD's workflow's, got %v", gates)
	}
	if g := gateCarry(t, c, docsGate); g.Carried {
		t.Errorf("the docs review reads the page that changed and must be left, got %+v", g)
	}
}

// The carry's check and its write are one act: a receipt that appears for
// HEAD between the decision and the write stands, and the carry leaves its
// own receipt where it was.
func TestCarryReceiptsNeverReplacesAReceiptWrittenDuringTheCarry(t *testing.T) {
	r, reviewed := carryFixture(t)
	head := advance(t, r, "docs/guide.md")
	dst := ".abcd/work/reviews/" + head + "/" + crossGate + ".json"
	own := strings.Replace(promote(crossGate, head), "claude-opus-4-8", "claude-opus-4-9", 1)
	defer lint.SetBeforeCarryWriteForTest(func(rel string) {
		if rel == dst {
			r.Write(dst, own)
		}
	})()

	c, err := lint.CarryReceipts(r.Root(), reviewed, carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if g := gateCarry(t, c, crossGate); g.Carried || !strings.Contains(g.Reason, "already") {
		t.Errorf("a receipt written for %s during the carry must stand, got %+v", head, g)
	}
	if data, _ := os.ReadFile(filepath.Join(r.Root(), filepath.FromSlash(dst))); string(data) != own {
		t.Errorf("the receipt written during the carry was replaced:\n%s", data)
	}
	if !exists(t, r, ".abcd/work/reviews/"+reviewed+"/"+crossGate+".json") {
		t.Errorf("a receipt that was not carried must stay where it was")
	}
}

// The local check holds the receipts to the commit being released: a fix
// committed over them without a carry is content no reviewer read, refused for
// each gate that reads it, naming the paths and the carry.
func TestCheckReleaseReceiptsRefusesAChangeCommittedOverTheReceipts(t *testing.T) {
	r, reviewed := carryFixture(t)
	r.Commit("receipts")
	r.Write(".abcd/work/decisions/dcn-2612020000000002-a.md", "a decision\n")
	r.Commit("a decision after the receipts")
	if check, err := lint.CheckReleaseReceipts(r.Root(), carryCutOutputs); err != nil || !check.Pass {
		t.Fatalf("a commit to the working tier only reads as reviewed, got %+v, %v", check, err)
	}

	advance(t, r, "docs/guide.md")
	check, err := lint.CheckReleaseReceipts(r.Root(), carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	if check.Pass {
		t.Fatalf("a docs fix committed over the receipts must refuse, got %+v", check)
	}
	named := map[string]string{}
	for _, p := range check.Problems {
		named[p.Gate] = p.Message
	}
	docs := named[docsGate]
	for _, want := range []string{"docs/guide.md", reviewed, "abcd launch receipts --carry " + reviewed} {
		if !strings.Contains(docs, want) {
			t.Errorf("the docs review's refusal must name %q, got %q", want, docs)
		}
	}
	if m, ok := named[crossGate]; ok {
		t.Errorf("the cross-check reads no user page, so a docs fix leaves its receipt standing, got %q", m)
	}

	advance(t, r, "internal/a/a.go")
	check, err = lint.CheckReleaseReceipts(r.Root(), carryCutOutputs)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range check.Problems {
		named[p.Gate] = p.Message
	}
	if !strings.Contains(named[crossGate], "internal/a/a.go") {
		t.Errorf("a code fix is read by the cross-check too, got %+v", check.Problems)
	}
}
