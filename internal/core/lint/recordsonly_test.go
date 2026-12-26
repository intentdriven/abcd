package lint_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/gittest"
)

// recordsOnly runs scripts/records-only.sh in r and returns its line and
// whether it classified HEAD records-only (exit 0) or the full run (exit 1).
func recordsOnly(t *testing.T, r *gittest.Repo) (string, bool) {
	t.Helper()
	return recordsOnlyEnv(t, r)
}

// recordsOnlyEnv is recordsOnly with env added to r's environment, which
// carries no records-only base the test inherited (gittest.Env leaves it out),
// so a case sees only the base it passes itself.
func recordsOnlyEnv(t *testing.T, r *gittest.Repo, env ...string) (string, bool) {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("..", "..", "..", "scripts", "records-only.sh"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script)
	cmd.Dir, cmd.Env = r.Root(), slices.Concat(r.Env(), env)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return string(out), true
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return string(out), false
	}
	t.Fatalf("records-only.sh: %v\n%s", err, out)
	return "", false
}

// recordsRepo is a repository whose origin/main is its first commit, holding
// a code file, a test that names one record by its path, and that record.
func recordsRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write("internal/x/x.go", "package x\n")
	r.Write("internal/x/x_test.go", "package x\n\nconst fixture = \".abcd/work/fixture.md\"\n")
	r.Write(".abcd/work/fixture.md", "a record a test reads\n")
	r.Write(".abcd/work/issues/open/iss-1.md", "one\n")
	r.Commit("base")
	r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	return r
}

// TestRecordsOnlyClassifiesARecordTierChange (iss-2610251555094324): a change
// whose every path lies in .abcd/development/ or .abcd/work/, named by no
// test, is records-only, and the line says why.
func TestRecordsOnlyClassifiesARecordTierChange(t *testing.T) {
	r := recordsRepo(t)
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Write(".abcd/development/intents/drafts/itd-1.md", "an intent\n")
	r.Write(".abcd/work/issues/open/iss-1.md", "one, edited\n")
	r.Commit("records")
	base := r.Git("rev-parse", "origin/main")
	out, ok := recordsOnly(t, r)
	if want := "records-only: all 3 changed paths since the merge base with origin/main, " + base + ", are in the record tiers, and no test names one\n"; !ok || out != want {
		t.Fatalf("a records change = %v, %q; want records-only, %q", ok, out, want)
	}
	// A deleted record is a changed path in the tiers too.
	r.Remove(".abcd/work/issues/open/iss-2.md")
	r.Commit("drop one")
	if out, ok := recordsOnly(t, r); !ok {
		t.Fatalf("a records change with a delete = full run, %q; want records-only", out)
	}
}

// TestRecordsOnlyRunsEverythingElseInFull: the classifier is fail-closed. A
// code change mixed into a records change, a path outside the two tiers (the
// docs and the conventions file included, which CI's own classifier treats
// differently), a record a test names, a file moved out of code into a tier,
// an empty diff, and a checkout with no origin default branch each take the
// full run, and the line names why.
func TestRecordsOnlyRunsEverythingElseInFull(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(r *gittest.Repo)
		want string
	}{
		{"code mixed in", func(r *gittest.Repo) {
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
		}, "full run: internal/x/x.go is outside the record tiers"},
		{"docs", func(r *gittest.Repo) { r.Write("docs/guide.md", "a page\n") }, "full run: docs/guide.md is outside the record tiers"},
		{"conventions file", func(r *gittest.Repo) { r.Write("AGENTS.md", "rules\n") }, "full run: AGENTS.md is outside the record tiers"},
		{"another .abcd tier", func(r *gittest.Repo) { r.Write(".abcd/config.json", "{}\n") }, "full run: .abcd/config.json is outside the record tiers"},
		{"a record a test names", func(r *gittest.Repo) { r.Write(".abcd/work/fixture.md", "edited\n") },
			"full run: .abcd/work/fixture.md is named by a test (its file name fixture.md), so it is that test's fixture"},
		{"a record a test names by its file name", func(r *gittest.Repo) {
			r.Write("internal/x/y_test.go", "package x\n\nvar parts = []string{\".abcd\", \"work\", \"personas.json\"}\n")
			r.Commit("a test that builds the path")
			r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
			r.Write(".abcd/work/personas.json", "[]\n")
		}, "full run: .abcd/work/personas.json is named by a test (its file name personas.json), so it is that test's fixture"},
		{"a record a test finds by its id", func(r *gittest.Repo) {
			r.Write("internal/x/z_test.go", "package x\n\nconst glob = \"shipped/itd-7-*.md\"\n")
			r.Commit("a test that globs for a record by its id")
			r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
			r.Write(".abcd/development/intents/shipped/itd-7-a-real-intent.md", "an intent\n")
		}, "full run: .abcd/development/intents/shipped/itd-7-a-real-intent.md is named by a test (its record id itd-7), so it is that test's fixture"},
		{"a record a test finds by its bare number", func(r *gittest.Repo) {
			r.Write("internal/x/n_test.go", "package x\n\nconst id = \"adr-261015072933\"\n")
			r.Commit("a test that globs for an ADR by its number")
			r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
			r.Write(".abcd/development/decisions/adrs/261015072933-a-real-decision.md", "a decision\n")
		}, "full run: .abcd/development/decisions/adrs/261015072933-a-real-decision.md is named by a test (its record id 261015072933), so it is that test's fixture"},
		{"a local branch named like origin's", func(r *gittest.Repo) {
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
			r.Commit("unmerged code")
			r.Git("branch", "origin/main")
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
		}, "full run: internal/x/x.go is outside the record tiers"},
		{"moved out of code", func(r *gittest.Repo) { r.Git("mv", "internal/x/x.go", ".abcd/work/x.go") },
			"full run: internal/x/x.go is outside the record tiers"},
		{"empty", func(r *gittest.Repo) { r.Git("commit", "-q", "--allow-empty", "-m", "nothing") },
			"full run: the diff against the merge base with origin/main is empty"},
		{"no origin", func(r *gittest.Repo) {
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Git("update-ref", "-d", "refs/remotes/origin/main")
		}, "full run: there is no origin/main to diff against"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := recordsRepo(t)
			c.edit(r)
			if r.Git("status", "--porcelain") != "" {
				r.Commit(c.name)
			}
			out, ok := recordsOnly(t, r)
			if ok || !strings.HasPrefix(out, c.want) {
				t.Fatalf("records-only = %v, %q; want the full run, %q", ok, out, c.want)
			}
		})
	}
}

// TestRecordsOnlyDiffsAgainstOriginsDefaultBranch: the merge base is taken
// with origin/HEAD when it names the default branch, so a repository whose
// default branch is not main is judged against it.
func TestRecordsOnlyDiffsAgainstOriginsDefaultBranch(t *testing.T) {
	r := recordsRepo(t)
	r.Git("update-ref", "refs/remotes/origin/trunk", "HEAD")
	r.Git("update-ref", "-d", "refs/remotes/origin/main")
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Commit("records")
	if out, ok := recordsOnly(t, r); !ok || !strings.Contains(out, "merge base with origin/trunk") {
		t.Fatalf("against origin/trunk = %v, %q; want records-only against it", ok, out)
	}
}

// TestRecordsOnlyTakesTheBaseItIsGiven: a base passed in
// ABCD_RECORDS_ONLY_BASE, the tip a caller read from origin itself, decides
// the merge base in place of the local origin/main, wherever that ref points,
// and the line names the merge base's full commit id.
func TestRecordsOnlyTakesTheBaseItIsGiven(t *testing.T) {
	r := recordsRepo(t)
	r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
	r.Commit("code origin has merged")
	tip := r.Git("rev-parse", "HEAD")
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Commit("records")
	if out, ok := recordsOnly(t, r); ok || !strings.HasPrefix(out, "full run: internal/x/x.go is outside") {
		t.Fatalf("against the local origin/main = %v, %q; want the full run naming the code", ok, out)
	}
	out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+tip)
	if want := "records-only: all 1 changed paths since the merge base with the given base " + tip + ", " + tip + ", are in the record tiers, and no test names one\n"; !ok || out != want {
		t.Fatalf("against the given base = %v, %q; want records-only, %q", ok, out, want)
	}
	// The given base decides the other way too: a local origin/main moved
	// past the code does not make the change records-only.
	r.Git("update-ref", "refs/remotes/origin/main", tip)
	base := r.Git("rev-parse", "HEAD~2")
	if out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+base); ok || !strings.HasPrefix(out, "full run: internal/x/x.go is outside") {
		t.Fatalf("against a given base behind the code = %v, %q; want the full run naming the code", ok, out)
	}
}

// TestRecordsOnlyIgnoresAnInheritedBase (iss-2612092201442385,
// iss-2612100549034514): abcd drain --drive runs a lane's preflight with
// ABCD_RECORDS_ONLY_BASE set to origin's tip, a commit no fixture holds, so a
// case sees only the base it passes itself: one inherited from the test's own
// environment decides nothing.
func TestRecordsOnlyIgnoresAnInheritedBase(t *testing.T) {
	t.Setenv("ABCD_RECORDS_ONLY_BASE", "0123456789abcdef0123456789abcdef01234567")
	r := recordsRepo(t)
	base := r.Git("rev-parse", "origin/main")
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Commit("records")
	if out, ok := recordsOnly(t, r); !ok || !strings.Contains(out, "merge base with origin/main, "+base+",") {
		t.Fatalf("under an inherited base = %v, %q; want records-only against origin/main", ok, out)
	}
	if out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+base); !ok || !strings.Contains(out, "merge base with the given base "+base+", "+base+",") {
		t.Fatalf("given its own base under an inherited one = %v, %q; want records-only against the base it gave", ok, out)
	}
}

// TestRecordsOnlyTakesAGivenSHA256Base: in a SHA-256 repository the given
// base is a 64-digit id, and the first 40 digits of one name no commit.
func TestRecordsOnlyTakesAGivenSHA256Base(t *testing.T) {
	r := gittest.NewRepoFormat(t, "sha256")
	r.Write("internal/x/x.go", "package x\n")
	r.Commit("base")
	base := r.Git("rev-parse", "HEAD")
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Commit("records")
	if len(base) != 64 {
		t.Fatalf("a SHA-256 repository's commit id is %q", base)
	}
	if out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+base); !ok || !strings.Contains(out, "merge base with the given base "+base+", "+base+",") {
		t.Fatalf("given a 64-digit base = %v, %q; want records-only against it", ok, out)
	}
	if out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+base[:40]); ok || !strings.Contains(out, "is not a commit present here") {
		t.Fatalf("given 40 digits of a 64-digit base = %v, %q; want the full run", ok, out)
	}
}

// TestRecordsOnlyRunsAGivenBaseItCannotUseInFull: a given base that is not a
// full commit id (the word a caller passes when it could not read the tip, an
// abbreviation, upper case), or a full id that is not a commit present here
// (one absent, a tree, or an annotated tag, whose id peels to the commit it
// names), is the full run, saying the given base could not be used.
func TestRecordsOnlyRunsAGivenBaseItCannotUseInFull(t *testing.T) {
	r := recordsRepo(t)
	r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
	r.Commit("records")
	base := r.Git("rev-parse", "origin/main")
	// An annotated tag's own id names a tag object, which peels to base.
	r.Git("tag", "-a", "-m", "a tag on the base", "v1", base)
	tag := r.Git("rev-parse", "refs/tags/v1")
	if tag == base || r.Git("cat-file", "-t", tag) != "tag" {
		t.Fatalf("refs/tags/v1 is %s, not a tag object of its own", tag)
	}
	for _, c := range []struct{ name, value, want string }{
		{"unverified", "unverified", "it is not a full commit id"},
		{"abbreviated", base[:12], "it is not a full commit id"},
		{"upper case", strings.ToUpper(base), "it is not a full commit id"},
		{"a ref name", "HEAD", "it is not a full commit id"},
		{"absent", strings.Repeat("0", 39) + "1", "is not a commit present here"},
		{"a tree", r.Git("rev-parse", "HEAD^{tree}"), "is not a commit present here"},
		{"an annotated tag", tag, "is not a commit present here"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="+c.value)
			if ok || !strings.HasPrefix(out, "full run: the given base (ABCD_RECORDS_ONLY_BASE) could not be used: ") || !strings.Contains(out, c.want) {
				t.Fatalf("given %q = %v, %q; want the full run, saying %q", c.value, ok, out, c.want)
			}
		})
	}
	// Empty is unset: the local origin/main decides, as without it.
	if out, ok := recordsOnlyEnv(t, r, "ABCD_RECORDS_ONLY_BASE="); !ok || !strings.Contains(out, "merge base with origin/main, "+base+",") {
		t.Fatalf("given an empty base = %v, %q; want records-only against origin/main", ok, out)
	}
}

// TestRecordsOnlyKeepsControlBytesOffTheTerminal: the line can name a
// changed path, which a writer chose, so a control byte in it never reaches
// the terminal.
func TestRecordsOnlyKeepsControlBytesOffTheTerminal(t *testing.T) {
	for _, c := range []struct{ name, file, want string }{
		{"a C0 escape", "x\x1b[2Jy.go", "x[2Jy.go is outside"},
		{"a C1 control sequence introducer", "x\u009b2Jy.go", "x2Jy.go is outside"},
		{"a bidirectional override", "x\u202egp.go", "xgp.go is outside"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := recordsRepo(t)
			r.Write(c.file, "package x\n")
			r.Commit("hostile")
			out, ok := recordsOnly(t, r)
			for _, b := range []byte(strings.TrimSuffix(out, "\n")) {
				if b < 0x20 || b > 0x7e {
					t.Fatalf("a hostile path printed byte %#x: %q", b, out)
				}
			}
			if ok || !strings.Contains(out, c.want) {
				t.Fatalf("a hostile path = %v, %q; want the full run naming %q", ok, out, c.want)
			}
		})
	}
}

// TestRecordsOnlyLetsACitationInACommentPass: a test that cites a record's id
// in prose (itd-8, or itd-8)) does not make that record its fixture; only the
// id followed by a dash, the start of its file name, does.
func TestRecordsOnlyLetsACitationInACommentPass(t *testing.T) {
	r := recordsRepo(t)
	r.Write("internal/x/c_test.go", "package x\n\n// The rule itd-8 states (see itd-8).\n")
	r.Commit("a test that cites an intent")
	r.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	r.Write(".abcd/development/intents/drafts/itd-8-a-cited-intent.md", "an intent\n")
	r.Commit("the intent")
	if out, ok := recordsOnly(t, r); !ok {
		t.Fatalf("a record a test only cites = full run, %q; want records-only", out)
	}
}

// TestRecordsOnlyReadsANewlineInAPathAsOnePath: the changed paths are read
// NUL-delimited, so a path holding a newline is one path, judged whole: a code
// file whose name holds a newline is not split into names that could each look
// like a record. A record whose name holds one cannot be searched for whole
// (git grep splits a pattern at a newline), so it takes the full run too.
func TestRecordsOnlyReadsANewlineInAPathAsOnePath(t *testing.T) {
	r := recordsRepo(t)
	r.Write("x\n.abcd/work/d.md", "package x\n")
	r.Commit("a code file named with a newline")
	if out, ok := recordsOnly(t, r); ok || !strings.HasPrefix(out, "full run: x.abcd/work/d.md is outside") {
		t.Fatalf("a code file named with a newline = %v, %q; want the full run naming it whole", ok, out)
	}
	r = recordsRepo(t)
	r.Write(".abcd/work/a\nb.md", "a record\n")
	r.Commit("a record with a newline in its name")
	if out, ok := recordsOnly(t, r); ok || !strings.HasPrefix(out, "full run: .abcd/work/ab.md holds a newline in its name") {
		t.Fatalf("a record named with a newline = %v, %q; want the full run, saying why", ok, out)
	}
}

// TestRecordsOnlyRunsAnUncommittedEditInFull: the change is judged by its
// commits, so a tree that differs from HEAD (an edited code file, an untracked
// one, an edit an index flag hides) takes the full run, or the edit's tests
// would be skipped.
func TestRecordsOnlyRunsAnUncommittedEditInFull(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(r *gittest.Repo)
	}{
		{"an edited code file", func(r *gittest.Repo) { r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n") }},
		{"an untracked code file", func(r *gittest.Repo) { r.Write("internal/x/z.go", "package x\n") }},
		{"a hidden edit", func(r *gittest.Repo) {
			r.Git("update-index", "--skip-worktree", "internal/x/x.go")
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
		}},
		{"an assume-unchanged edit", func(r *gittest.Repo) {
			r.Git("update-index", "--assume-unchanged", "internal/x/x.go")
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := recordsRepo(t)
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Commit("records")
			c.edit(r)
			want := "full run: the working tree differs from HEAD"
			if out, ok := recordsOnly(t, r); ok || !strings.HasPrefix(out, want) {
				t.Fatalf("records-only = %v, %q; want the full run, %q", ok, out, want)
			}
		})
	}
}

// TestPreflightRecordsRuleRunsPrechecksTests: the Makefile carries two
// preflight rules, the full one first, so every reader of the first rule (the
// load gates, the race lane, the receipt) reads the full run. The full rule
// waits at the load gate as one whole run and runs its gates and stages as
// preflight-stages, inside the same branch (itd-2610262127138979). The second,
// taken for a records-only change, has no load gate: it runs preflight-records
// as a make directly beneath itself, which is how every account's gate reads
// from the process table that the run holds no whole-run place
// (iss-2612042056121798), and mints a receipt that says it is records-only.
// preflight-records runs every gate the full run runs (its prerequisites are
// preflight-stages's), checks the verdict again before anything else, and runs
// precheck's build, vet and test lines and nothing else.
func TestPreflightRecordsRuleRunsPrechecksTests(t *testing.T) {
	makefile := readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile")
	lines := strings.Split(makefile, "\n")
	var rules []int
	stages := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "preflight:") && !strings.HasPrefix(l, "preflight: export ") {
			rules = append(rules, i)
		}
		if strings.HasPrefix(l, "preflight-stages:") && stages < 0 {
			stages = i
		}
	}
	if len(rules) != 2 {
		t.Fatalf("the Makefile declares %d preflight rules, want 2 (the full run, then the records-only run)", len(rules))
	}
	if stages < rules[0] || stages > rules[1] {
		t.Fatalf("preflight-stages is declared at line %d, want it in the full rule's branch, between the two preflight rules (lines %d and %d)", stages+1, rules[0]+1, rules[1]+1)
	}
	gates := func(l, target string) []string { return strings.Fields(strings.TrimPrefix(l, target+":")) }
	recipeAt := func(at int) []string {
		var body []string
		for _, l := range lines[at+1:] {
			if !strings.HasPrefix(l, "\t") {
				break
			}
			body = append(body, strings.TrimPrefix(l, "\t"))
		}
		return body
	}
	// The sub-make's goal is declared outside the conditional: the make that
	// runs it reads this file afresh, without preflight among its goals.
	goal := machineload.PreflightRecordsGoal
	records := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, goal+":") && !strings.Contains(l, ": export ") })
	if endif := rules[1] + slices.Index(lines[rules[1]:], "endif"); records < endif {
		t.Fatalf("%s is declared at line %d, want it after the conditional's endif", goal, records+1)
	}
	if got := gates(lines[rules[1]], "preflight"); len(got) != 0 {
		t.Errorf("the records-only rule has prerequisites %q, which would run before its sub-make is there to say what it is", got)
	}
	full := slices.DeleteFunc(gates(lines[stages], "preflight-stages"), func(g string) bool { return g == writeProofTarget })
	if got, want := gates(lines[records], goal), full; !slices.Equal(got, want) {
		t.Errorf("the records-only run's gates differ from every gate the full run runs (preflight-stages's):\n%s\n%s", lines[records], lines[stages])
	}
	outer := []string{recordsMakeLine, `@scripts/preflight-receipt.sh mint "$(PREFLIGHT_BEGAN)" records-only`}
	if got := recipeAt(rules[1]); !slices.Equal(got, outer) {
		t.Errorf("the records-only rule runs %q; want its sub-make, then the records-only receipt: %q", got, outer)
	}
	body := recipeAt(records)
	if !slices.Contains(lines[stages:rules[1]], "else") || !slices.Contains(lines[rules[1]:], "endif") {
		t.Fatal("the two preflight rules are not the two branches of one conditional")
	}
	precheck, ok := makeRecipe(makefile, "precheck")
	if !ok {
		t.Fatal("Makefile declares no `precheck:` recipe")
	}
	// precheck's build and vet are its precheck-gates prerequisite's.
	if gates, ok := makeRecipe(makefile, "precheck-gates"); ok {
		precheck = gates + "\n" + precheck
	}
	var want []string
	for _, l := range strings.Split(precheck, "\n") {
		want = append(want, strings.TrimPrefix(l, "\t"))
	}
	if len(body) != len(want)+2 {
		t.Fatalf("the records-only recipe runs %q; want the verdict checked, the skip announced, then precheck's %q", body, want)
	}
	if body[0] != "@scripts/records-only.sh" || !strings.HasPrefix(body[1], `@echo "preflight: a records-only change, so the unit and race stages are skipped`) {
		t.Errorf("the records-only recipe does not check the verdict and say what it skips before it runs anything: %q", body[:2])
	}
	// A change of records alone skips the unit and race stages here and on its
	// pull request: the merge queue is the first to run them over it.
	if !strings.Contains(body[1], "the merge queue runs every Linux test before it lands") {
		t.Errorf("the records-only line does not say where the tests run: %q", body[1])
	}
	if got := body[2:]; !slices.Equal(got, want) {
		t.Errorf("the records-only recipe runs %q; want precheck's lines, %q", got, want)
	}
}

// recordsMakeLine is the records-only rule's sub-make, written with $(MAKE)
// itself and nothing a shell reads, so make starts it directly and `make -n`
// shows its lines.
const recordsMakeLine = "$(MAKE) --no-print-directory " + machineload.PreflightRecordsGoal

// TestTheRecordsMakeRunsDirectlyBeneathItsPreflight: the load gate frees a
// records-only preflight's place only where the make of its records goal is a
// child of the preflight's own make, with no shell between, so the recipe line
// is run by the real make and the child asked who its parent is. The goals here
// are named otherwise, so this test is no preflight to the machine's gates.
func TestTheRecordsMakeRunsDirectlyBeneathItsPreflight(t *testing.T) {
	bin, err := exec.LookPath("make")
	if err != nil {
		t.Skip("make unavailable")
	}
	dir := t.TempDir()
	line := strings.Replace(recordsMakeLine, machineload.PreflightRecordsGoal, "inner", 1)
	text := "outer:\n\t" + line + "\ninner:\n\t@ps -o ppid= -p $$PPID\n"
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-s", "outer")
	cmd.Dir = dir
	cmd.Env = slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return k == "MAKEFLAGS" || k == "MFLAGS" || k == "MAKELEVEL"
	})
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("make: %v\n%s", err, out.String())
	}
	if got, want := strings.TrimSpace(out.String()), strconv.Itoa(cmd.Process.Pid); got != want {
		t.Errorf("the sub-make's parent is pid %s, want the outer make %s", got, want)
	}
}

// TestRecordsOnlyReadsTheCommitsAsStored: the verdict is about HEAD's own
// commits, so a refs/replace/* ref standing a records-only commit in for a
// code change, with the worktree holding the stand-in's tree, a graft file
// that moves the merge base past a code change, and a commit-graph file altered
// to claim a records-only tree for a commit that also changes code, with the
// worktree holding that tree, each still take the full run.
func TestRecordsOnlyReadsTheCommitsAsStored(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(r *gittest.Repo)
	}{
		{"a replaced HEAD", func(r *gittest.Repo) {
			base := r.Git("rev-parse", "HEAD")
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Commit("records")
			standIn := r.Git("rev-parse", "HEAD")
			r.Git("reset", "-q", "--hard", base)
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
			r.Commit("code")
			r.Git("replace", r.Git("rev-parse", "HEAD"), standIn)
			r.Git("read-tree", "--reset", "-u", standIn)
		}},
		{"a graft", func(r *gittest.Repo) {
			base := r.Git("rev-parse", "HEAD")
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
			r.Commit("code")
			code := r.Git("rev-parse", "HEAD")
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Commit("records")
			moved := r.Git("commit-tree", base+"^{tree}", "-p", base, "-m", "origin moves on")
			r.Git("update-ref", "refs/remotes/origin/main", moved)
			writeGrafts(t, r, moved+" "+base+" "+code+"\n")
		}},
		{"an altered commit-graph", func(r *gittest.Repo) {
			r.Write(".abcd/work/issues/open/iss-2.md", "two\n")
			r.Git("add", "-A")
			records := r.Git("write-tree")
			r.Write("internal/x/x.go", "package x\n\nvar Y = 1\n")
			r.Commit("code and records")
			head := r.Git("rev-parse", "HEAD")
			r.Git("commit-graph", "write", "--reachable")
			gittest.ForgeCommitGraphTree(t, r.Git("rev-parse", "--absolute-git-dir"), head, records)
			if got := r.Git("-c", "core.commitGraph=true", "log", "-1", "--format=%T"); got != records {
				t.Fatalf("the altered commit-graph does not take: HEAD reads as tree %s", got)
			}
			r.Git("read-tree", "--reset", "-u", records)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := recordsRepo(t)
			c.setup(r)
			if out, ok := recordsOnly(t, r); ok {
				t.Fatalf("records-only = %v, %q; want the full run", ok, out)
			}
		})
	}
}

// writeGrafts writes body to r's .git/info/grafts.
func writeGrafts(t *testing.T, r *gittest.Repo, body string) {
	t.Helper()
	dir := filepath.Join(r.Root(), ".git", "info")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grafts"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
