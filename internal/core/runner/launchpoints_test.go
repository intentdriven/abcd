package runner

// launchpoints_test.go is the census of the places outside this package that can
// start an agent, a login status or a wall proof (spc-2610161751056096, step 8).
// It is taken by the launch points, so a new caller fails here until it says how
// the fence is put to it.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// launchNames are what this package exports that starts something, or builds
// what starts it: the ones named through the package, and the methods of a
// configuration, matched on any receiver.
var (
	launchNames   = []string{"Dispatcher", "NewCodexReviewer", "CheckLogin", "ProveWall", "ProveCandidate", "ReproveHarness", "ProveSession", "ProbeCodex"}
	launchMethods = []string{"ProbeLimit", "CellReady"}
)

// launchCallers is each file that names a launch point, the points it names, and
// how the fence is put there.
var launchCallers = map[string]string{
	// Judged by the loop's front doors, which refuse or say it unfenced before
	// a build, a step or a drain.
	"internal/core/implement/loop/codex_place.go":  "NewCodexReviewer",
	"internal/core/implement/loop/drain_judge.go":  "Dispatcher",
	"internal/core/implement/loop/runner_pause.go": "Dispatcher",
	// Judged by the two interview commands.
	"internal/core/interview/written.go": "Dispatcher",
	// `abcd land review codex`, which says it unfenced; the review itself
	// refuses a configuration told to fence.
	"internal/core/landreview/codex.go": "NewCodexReviewer",
	// The matrix and the experiment: the cell's readiness refuses before a
	// claim, and the two commands say it unfenced.
	"internal/core/matrix/launch.go": "CellReady Dispatcher",
	"internal/core/matrix/offers.go": "CellReady",
	// The drive's front door.
	"internal/surface/cli/drain_drive.go": "CheckLogin ProbeLimit ProveWall ReproveHarness",
	// The live proof of a release before a drive updates itself: it goes through
	// ProveWall, on the drive profile, so it carries the word of the drive.
	"internal/surface/cli/drain_drive_update.go": "ProveCandidate",
	// The session the person starts and works in, which this step leaves out.
	"internal/surface/cli/start.go": "CheckLogin ProveSession",
	// The maintainer's probe of the Codex sandbox, which is no verb of abcd; the
	// probe itself refuses a configuration told to fence, as the review does.
	"cmd/codex-probe/main.go": "ProbeCodex",
}

func TestEveryLaunchPointsCallerSaysHowTheFenceIsPutToIt(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	found := map[string]string{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel == "internal/core/runner" || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			var names []string
			ast.Inspect(f, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, _ := sel.X.(*ast.Ident)
				if (pkg != nil && pkg.Name == "runner" && slices.Contains(launchNames, sel.Sel.Name)) ||
					slices.Contains(launchMethods, sel.Sel.Name) {
					names = append(names, sel.Sel.Name)
				}
				return true
			})
			if len(names) > 0 {
				slices.Sort(names)
				found[rel] = strings.Join(slices.Compact(names), " ")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(found)) {
		if launchCallers[file] != found[file] {
			t.Errorf("%s names %q and the list has %q: put the fence to what it starts, then list it in launchCallers",
				file, found[file], launchCallers[file])
		}
	}
	for _, file := range slices.Sorted(maps.Keys(launchCallers)) {
		if found[file] == "" {
			t.Errorf("%s no longer names a launch point: take it off launchCallers", file)
		}
	}
}
