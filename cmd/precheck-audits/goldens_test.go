package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestPrecheckRunsTheGoldenTestsOfAChangedPackage: precheck's selection holds,
// beside the audits, the tests that compare against committed testdata in
// every package the change since the default branch touches, a skipped
// package included, and none of an untouched package (iss-2612052312590004).
func TestPrecheckRunsTheGoldenTestsOfAChangedPackage(t *testing.T) {
	const head = "package x\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n)\nvar _, _ = os.ReadFile, filepath.Join\n"
	repo := gittest.NewRepo(t)
	repo.Write("internal/a/a.go", "package x\n")
	repo.Write("internal/a/a_test.go", head+`
func TestAGolden(t *testing.T) { _, _ = os.ReadFile(filepath.Join("testdata", "a.golden")) }
func TestASnapshot(t *testing.T) { _ = readGolden(t) }
func TestAPlain(t *testing.T) {}
func readGolden(t *testing.T) []byte { b, _ := os.ReadFile("testdata/snap.txt"); return b }
`)
	repo.Write("internal/b/b.go", "package x\n")
	repo.Write("internal/b/b_test.go", head+`func TestBGolden(t *testing.T) { _, _ = os.ReadFile("testdata/b.golden") }`+"\n")
	repo.Write("internal/c/c_test.go", head+`func TestCGolden(t *testing.T) { _, _ = os.ReadFile("testdata/c.golden") }`+"\n")
	repo.Write("cmd/x/x_test.go", head+"func TestX(t *testing.T) {}\n")
	repo.Commit("the base")
	repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	repo.Git("checkout", "-q", "-b", "lane")
	repo.Write("internal/a/a.go", "package x\n\n// changed\n")
	repo.Commit("change a")
	// An uncommitted change to a golden counts too.
	if err := os.MkdirAll(filepath.Join(repo.Root(), "internal", "c", "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Write("internal/c/testdata/c.golden", "new\n")

	got, note, err := precheckSelection(repo.Root(), []string{"./internal/a"}, nil)
	if err != nil || note != "" {
		t.Fatalf("selection: %v (note %q)", err, note)
	}
	if want := []string{"TestAGolden", "TestASnapshot", "TestCGolden"}; !slices.Equal(got.names, want) {
		t.Errorf("names = %v, want %v", got.names, want)
	}
	if want := []string{"./internal/a", "./internal/c"}; !slices.Equal(got.packages, want) {
		t.Errorf("packages = %v, want %v", got.packages, want)
	}
}

// TestPrecheckRunsAQuickChangedPackageWhole (iss-2612052215167256): every test
// of a package the change touches is chosen, unless the run was handed the
// package or -long names it, where only its golden tests are; an untouched
// package gives nothing. The refusal ledger's next-command test, in a package
// whose tests take under a second, lost a preflight on 6 December after a clean
// precheck.
func TestPrecheckRunsAQuickChangedPackageWhole(t *testing.T) {
	const head = "package x\nimport (\n\t\"os\"\n\t\"testing\"\n)\nvar _ = os.ReadFile\n"
	repo := gittest.NewRepo(t)
	for _, p := range []string{"quick", "long", "handed", "still"} {
		repo.Write("internal/"+p+"/"+p+".go", "package x\n")
	}
	repo.Write("internal/quick/quick_test.go", head+"func TestQuickLedger(t *testing.T) {}\nfunc TestQuickOther(t *testing.T) {}\n")
	repo.Write("internal/long/long_test.go", head+"func TestLongPlain(t *testing.T) {}\nfunc TestLongGolden(t *testing.T) { _, _ = os.ReadFile(\"testdata/l.golden\") }\n")
	repo.Write("internal/handed/handed_test.go", head+"func TestHandedPlain(t *testing.T) {}\n")
	repo.Write("internal/still/still_test.go", head+"func TestStillPlain(t *testing.T) {}\n")
	repo.Write("cmd/x/x_test.go", head+"func TestX(t *testing.T) {}\n")
	repo.Commit("the base")
	repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	repo.Git("checkout", "-q", "-b", "lane")
	for _, p := range []string{"quick", "long", "handed"} {
		repo.Write("internal/"+p+"/"+p+".go", "package x\n\n// changed\n")
	}
	repo.Commit("change three")

	got, note, err := precheckSelection(repo.Root(), []string{"./internal/handed"}, []string{"./internal/long"})
	if err != nil || note != "" {
		t.Fatalf("selection: %v (note %q)", err, note)
	}
	if want := []string{"TestLongGolden", "TestQuickLedger", "TestQuickOther"}; !slices.Equal(got.names, want) {
		t.Errorf("names = %v, want %v", got.names, want)
	}
	if want := []string{"./internal/long", "./internal/quick"}; !slices.Equal(got.packages, want) {
		t.Errorf("packages = %v, want %v", got.packages, want)
	}
}

// TestTheBundleOfOneGoldenIsChosen: the golden test whose failure lost a
// preflight on 5 December is one this detector chooses.
func TestTheBundleOfOneGoldenIsChosen(t *testing.T) {
	dirs, err := testFiles(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	names, err := goldenTests(dirs[filepath.Join("..", "..", "internal", "core", "implement", "loop")])
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(names, "TestABundleOfOneIsTodaysDrain") {
		t.Fatalf("the loop package's golden tests are %v; TestABundleOfOneIsTodaysDrain is not among them", names)
	}
}

// TestPrecheckPacksWholeRunsToTheNarrowBound (dcn-2612131919188280): a
// changed quick package whose every test is chosen is a whole run in all but
// name, so it packs with the packages run in full, up to three a run, rather
// than taking a narrow run, and its settle, of its own. A package run by the
// pattern keeps its own run, since the pattern would choose tests of the others.
func TestPrecheckPacksWholeRunsToTheNarrowBound(t *testing.T) {
	const head = "package x\nimport \"testing\"\n"
	repo := gittest.NewRepo(t)
	for _, p := range []string{"w1", "w2", "quick", "n"} {
		repo.Write("internal/"+p+"/"+p+".go", "package x\n")
	}
	repo.Write("internal/w1/w1_test.go", head+"func TestW1(t *testing.T) {}\n")
	repo.Write("internal/w2/w2_test.go", head+"func TestW2(t *testing.T) {}\n")
	repo.Write("internal/quick/quick_test.go", head+"func TestQuickA(t *testing.T) {}\nfunc TestQuickB(t *testing.T) {}\n")
	repo.Write("internal/n/n_test.go", head+"func TestNAudit(t *testing.T) {}\nfunc TestNOther(t *testing.T) {}\n")
	repo.Write("cmd/x/x_test.go", head+"func TestX(t *testing.T) {}\n")
	repo.Commit("the base")
	repo.Git("update-ref", "refs/remotes/origin/main", "HEAD")
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	repo.Git("checkout", "-q", "-b", "lane")
	repo.Write("internal/quick/quick.go", "package x\n\n// changed\n")
	repo.Commit("change quick")

	plan, note, err := precheckPlan(repo.Root(), []string{"./internal/w1", "./internal/w2"}, []string{"./internal/n"}, "Audit", nil)
	if err != nil || note != "" {
		t.Fatalf("plan: %v (note %q)", err, note)
	}
	want := []auditRun{
		{packages: []string{"./internal/w1", "./internal/w2", "./internal/quick"}},
		{run: "Audit", packages: []string{"./internal/n"}},
	}
	if len(plan) != len(want) {
		t.Fatalf("the plan is %d runs, want %d: %+v", len(plan), len(want), plan)
	}
	for i := range want {
		if plan[i].run != want[i].run || !slices.Equal(plan[i].packages, want[i].packages) {
			t.Errorf("run %d is -run %q over %v, want -run %q over %v", i, plan[i].run, plan[i].packages, want[i].run, want[i].packages)
		}
	}
}
