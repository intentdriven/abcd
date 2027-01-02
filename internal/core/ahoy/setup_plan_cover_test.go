package ahoy

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The test below lists the repository and the sandboxed home before and after a
// run, and looks in the plan that run showed for what announces each
// difference. A write nobody taught the table about fails it too.

// folderMark is what treeState records for a folder.
const folderMark = "folder"

// treeState is every file, link and folder under root, by its path from root,
// as a mark that changes when its content, kind or mode does. git's own files
// are left out, except the clone's config and the hooks in it.
func treeState(t *testing.T, root string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == root {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, ".git/") && rel != ".git/config" && rel != ".git/hooks" && !strings.HasPrefix(rel, ".git/hooks/") {
			return nil
		}
		if d.IsDir() {
			if rel != ".git" {
				state[rel] = folderMark
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			dest, err := os.Readlink(p)
			state[rel] = "link " + dest
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		state[rel] = info.Mode().String() + string(sum[:])
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return state
}

// changedPaths is every path that differs between before and after, named
// under prefix. A folder holding another changed path is left to that path; an
// empty new or gone folder is a change of its own.
func changedPaths(prefix string, before, after map[string]string) []string {
	var changed []string
	for p, mark := range after {
		if before[p] != mark {
			changed = append(changed, p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			changed = append(changed, p)
		}
	}
	var out []string
	for _, p := range changed {
		folder := before[p] == folderMark || after[p] == folderMark
		if folder && slices.ContainsFunc(changed, func(q string) bool { return strings.HasPrefix(q, p+"/") }) {
			continue
		}
		out = append(out, prefix+p)
	}
	return out
}

func hasItem(words string) func(SetupPlan) bool {
	return func(p SetupPlan) bool { return strings.Contains(planItems(p), words) }
}

func hasDefault(key string) func(SetupPlan) bool {
	return func(p SetupPlan) bool { _, ok := planValueOf(p, key); return ok }
}

func hasAsk(prefix string) func(SetupPlan) bool {
	return func(p SetupPlan) bool {
		return slices.ContainsFunc(p.AsksYou, func(a string) bool { return strings.HasPrefix(a, prefix) })
	}
}

func anyLine(lines ...func(SetupPlan) bool) func(SetupPlan) bool {
	return func(p SetupPlan) bool {
		return slices.ContainsFunc(lines, func(f func(SetupPlan) bool) bool { return f(p) })
	}
}

// planLineFor is the line of the plan that stands for a write to each path.
// The one path with none by choice is the note for AI assistants, AGENTS.md:
// whether the plan names it is a product choice still open.
var planLineFor = []struct {
	path string
	line func(SetupPlan) bool
}{
	{`^repo:AGENTS\.md$`, func(SetupPlan) bool { return true }},
	{`^repo:\.gitignore$`, hasItem(".gitignore")},
	{`^repo:\.gitattributes$`, hasItem("not pinned to LF")},
	{`^repo:\.githooks/pre-commit$`, hasItem("pre-commit hook")},
	{`^repo:\.githooks/pre-merge-commit$`, hasItem("pre-merge-commit hook")},
	{`^repo:\.abcd/config\.json$`, hasItem(".abcd/config.json")},
	{`^repo:\.abcd/rules\.json$`, hasItem(".abcd/rules.json")},
	{`^repo:\.abcd/docs-lint\.json$`, hasItem("public banned-names family")},
	{`^repo:\.abcd/\.work\.local/private-names\.txt$`, hasItem("private banlist stub")},
	{`^repo:\.abcd/development/README\.md$`, hasItem(".abcd/development/")},
	{`^repo:\.abcd/work/decisions/README\.md$`, hasItem(".abcd/work/")},
	{`^repo:\.abcd/config/artefact\.json$`, hasDefault(artefactKindKey)},
	{`^repo:\.abcd/config/oracle-routing\.json$`, hasDefault(OracleRoutingRepoGapID)},
	{`^repo:\.abcd/development/decisions/adrs/`, hasDefault(DrainRuleOfferGapID)},
	{`^repo:README\.md$`, anyLine(hasDefault(ReadmePromptKey), hasItem(planReadmeRewrite))},
	{`^repo:\.git/config$`, anyLine(hasAsk("the commit checks"), hasAsk("the commit identity"))},
	{`^home:\.abcd\.noindex/history/(index\.json|\.index\.lock)$`, anyLine(hasItem("history/ not bootstrapped"), hasItem("history index"))},
	{`^home:\.abcd\.noindex/history/[0-9a-f]+/meta\.json$`, hasItem("history meta.json")},
	{`^home:\.abcd\.noindex/transcripts/`, anyLine(hasItem("history meta.json"), hasItem("history index"))},
	{`^home:\.abcd\.noindex/path-entry$`, hasItem("PATH")},
	{`^bin:abcd$`, hasItem("PATH")},
	{`^home:\.abcd\.noindex/oracle-routing\.json$`, hasDefault(OracleRoutingMachineGapID)},
	{`^home:\.abcd\.noindex/identity`, hasAsk("the commit identity")},
	{`^home:(\.claude/|\.abcd\.noindex/statusline)`, anyLine(hasAsk("the status line"), hasDefault(elementPromptPrefix+"*"))},
	{`^home:\.(zshrc|zprofile|bashrc|bash_profile|profile)`, hasAsk("the shell settings")},
}

// wantEveryChangeListed fails for each changed path the plan has no line for.
func wantEveryChangeListed(t *testing.T, plan SetupPlan, changed []string) {
	t.Helper()
	slices.Sort(changed)
	for _, path := range changed {
		known := false
		for _, row := range planLineFor {
			if !regexp.MustCompile(row.path).MatchString(path) {
				continue
			}
			known = true
			if !row.line(plan) {
				t.Errorf("the run wrote %s and the plan has no line for it", path)
			}
			break
		}
		if !known {
			t.Errorf("the run wrote %s, which no row of planLineFor names", path)
		}
	}
	if t.Failed() {
		t.Logf("the plan shown:\n%s\ndefaults %+v\nasks %q", planItems(plan), plan.Defaults, plan.AsksYou)
	}
}

// TestEveryFileAFirstSetupWritesHasALineInItsPlan runs setup once on a new git
// repository for each visibility, with and without committed records, through
// both ways of answering (a prompter standing for a terminal, and an answers
// file), and says yes to the person-only questions named in own.
func TestEveryFileAFirstSetupWritesHasALineInItsPlan(t *testing.T) {
	own := []string{HooksArmGapID, StatusLineOfferGapID, ShellPathOfferGapID, SessionsPromptKey}
	for _, visibility := range []string{"private", "public"} {
		for _, tracked := range []bool{false, true} {
			for _, door := range []string{"terminal", "file"} {
				name := visibility + "/untracked/" + door
				if tracked {
					name = visibility + "/tracked/" + door
				}
				t.Run(name, func(t *testing.T) {
					home, _ := setupHermetic(t)
					bin := filepath.Dir(os.Getenv("ABCD_BIN_TARGET"))
					r := gittest.NewRepo(t)
					r.Git("remote", "add", "origin", "https://github.com/owner/repo.git")
					r.Write("go.mod", "module example.com/x\n")
					if tracked {
						r.Write(".abcd/development/notes.md", "# Notes\n")
						r.Write(".abcd/work/notes.md", "# Notes\n")
					}
					r.Commit("one")
					repo := r.Root()

					opts := planOpts()
					var p Prompter
					var plans *[]SetupPlan
					if door == "terminal" {
						pp := &planPrompter{choice: PlanProceed, confirm: func(string) bool { return true }}
						p, plans = pp, &pp.plans
						if visibility == "public" {
							opts.ValueOverrides = map[string]string{"visibility": "public"}
						}
					} else {
						sheet := map[string]string{PlanQuestionID: "proceed", "visibility": visibility}
						for _, id := range own {
							sheet[id] = "yes"
						}
						sp := &sheetPrompter{sheet: sheet}
						p, plans = sp, &sp.plans
					}

					before := [3]map[string]string{treeState(t, repo), treeState(t, home), treeState(t, bin)}
					res, err := Install(repo, opts, p)
					if err != nil {
						t.Fatal(err)
					}
					changed := changedPaths("repo:", before[0], treeState(t, repo))
					changed = append(changed, changedPaths("home:", before[1], treeState(t, home))...)
					changed = append(changed, changedPaths("bin:", before[2], treeState(t, bin))...)
					if len(*plans) != 1 || len(changed) == 0 {
						t.Fatalf("plans %d, changed %q, status %q, notes %q", len(*plans), changed, res.Status, res.Notes)
					}
					wantEveryChangeListed(t, (*plans)[0], changed)
				})
			}
		}
	}
}
