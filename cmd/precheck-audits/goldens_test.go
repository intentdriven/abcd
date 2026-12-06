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

	got, note, err := precheckSelection(repo.Root(), []string{"./internal/a"})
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
