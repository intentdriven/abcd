package loop

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestWhatSitsUnderEachFolderAnOpenCodeRunIsGiven pins what a role run through
// opencode can reach outside its worktree (dcn-2612160133564383). Its grant is
// for the folders its brief and receipt sit in, and a search or a listing
// aimed at a folder reads everything below it, so the folder each role is
// handed is what it may read whole. The implementer's is the lane's, which
// comes to hold every validator's brief and return; a validator's and a fixing
// implementer's is their own and holds no other agent's file.
func TestWhatSitsUnderEachFolderAnOpenCodeRunIsGiven(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	// folder is the one folder a's brief and receipt sit in, under the lane's.
	folder := func(a *Await) string {
		brief, receipt := filepath.Dir(absIn(repo.Root(), a.Brief)), filepath.Dir(absIn(repo.Root(), a.Receipt))
		if brief != receipt {
			t.Fatalf("the %s's brief sits in %s and its receipt in %s", a.Role, brief, receipt)
		}
		return brief
	}
	under := func(dir string) []string {
		var out []string
		if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}
	pin := func(a *Await, want ...string) {
		t.Helper()
		if got := under(folder(a)); !slices.Equal(got, want) {
			t.Errorf("the %s's folder holds\n%s\nwant\n%s", a.Role, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	next := func(role string) *Await {
		t.Helper()
		res, err := advance(repo.Root(), id, stages, Options{})
		if err != nil || res.Awaiting == nil || res.Awaiting.Role != role {
			t.Fatalf("the run awaits %s: %+v %v", role, res, err)
		}
		return res.Awaiting
	}

	back := func(a *Await, body string) {
		t.Helper()
		path := absIn(repo.Root(), a.Receipt)
		if a.Role == RoleAuditor {
			body = auditorVerdict(t, filepath.Join(filepath.Dir(path), AuditRequestFileName), body)
		} else {
			body = statingHead(t, repo.Root(), id, body)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Receipt(repo.Root(), id, path, stages, Options{}); err != nil {
			t.Fatalf("the %s's return: %v", a.Role, err)
		}
	}

	l := implementedOnce(t, repo, id, "one.txt")
	implementer := &Await{Role: RoleImplementer, Brief: l.Brief, Receipt: l.Receipts[0].Receipt}
	pin(implementer, "brief.md", "dod.log", "receipt.json", "report.md")
	if lane := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, l.ID); folder(implementer) != lane {
		t.Fatalf("the implementer's folder is %s, not the lane's %s", folder(implementer), lane)
	}
	for _, v := range []struct{ role, back string }{
		{RoleRuthless, reviewerReturn("FIX FIRST")}, {RoleRuthless, reviewerReturn("SHIP")},
		{RoleSecurity, reviewerReturn("APPROVE")}, {RoleSecurity, reviewerReturn("APPROVE")},
	} {
		a := next(v.role)
		pin(a, "brief.md")
		back(a, v.back)
	}
	auditor := next(RoleAuditor)
	pin(auditor, "brief.md", "request.md")
	back(auditor, "MET")
	pin(next(RoleImplementer), "brief.md")

	const round = "validate/round-1/"
	want := []string{"brief.md", "dod.log", "receipt.json", "report.md", round + "fix/brief.md",
		round + RoleAuditor + "/brief.md", round + RoleAuditor + "/request.md", round + RoleAuditor + "/verdict.json"}
	for _, reviewer := range []string{RoleRuthless, RoleRuthless + ".1", RoleSecurity, RoleSecurity + ".1"} {
		want = append(want, round+reviewer+"/brief.md", round+reviewer+"/return.md")
	}
	pin(implementer, want...)
}
