package sweep

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// proofRepo is sweepRepo with an origin that holds main, fetched, so origin's
// default branch is tracked as a checkout's is. The prover reads origin's
// address as the forge's (hostedOrigin).
func proofRepo(t *testing.T) (*gittest.Repo, string) {
	t.Helper()
	repo, _ := sweepRepo(t)
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
	hostedOrigin(t, origin)
	return repo, origin
}

// publish pushes main to origin and fetches it back.
func publish(repo *gittest.Repo) {
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
}

// branchWith cuts branch from main and commits rel on it, leaving main
// checked out.
func branchWith(repo *gittest.Repo, branch, rel string) {
	repo.Git("switch", "-q", "-c", branch)
	repo.Write(rel, rel+"\n")
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "change "+rel)
	repo.Git("switch", "-q", "main")
}

// forgeSaying is a forge client that answers every listing with out, and
// `gh repo view` as origin's repository (viewing).
func forgeSaying(out string) func(string, ...string) (string, error) {
	return viewing(func(string, ...string) (string, error) { return out, nil })
}

// idleProbe is the liveness probe's options for a world nothing holds.
func idleProbe() ProbeOptions {
	return ProbeOptions{Reservations: claim.Snapshot{FetchedAt: time.Unix(1, 0)}, Processes: cwds(), Now: stale()}
}

func prove(t *testing.T, o DeleteProofOptions, target guard.DeleteTarget) guard.DeleteProof {
	t.Helper()
	return NewDeleteProver(o).ProveDelete(target)
}

func proofRefused(t *testing.T, p guard.DeleteProof, want string) {
	t.Helper()
	if p.Safe {
		t.Fatalf("proven safe, want refused for %q", want)
	}
	if !strings.Contains(p.Failed, want) {
		t.Errorf("failed %q, want it to say %q", p.Failed, want)
	}
}

// refusedNotShown checks that p is the refusal that found no proof, and that it
// names into as the default branch the target was compared with.
func refusedNotShown(t *testing.T, p guard.DeleteProof, into string) {
	t.Helper()
	proofRefused(t, p, "found no proof that")
	proofRefused(t, p, " is merged into "+into+" (")
}

// TestDeleteProofJudgesALocalBranchOffline pins the local branch's proof: a
// branch merged into origin's default branch as last fetched, by a
// fast-forward or a squash, is safe; one holding work it lacks, the default
// branch, one checked out in a worktree and abcd's coordination branches are
// refused. No forge is asked.
func TestDeleteProofJudgesALocalBranchOffline(t *testing.T) {
	repo, _ := proofRepo(t)
	local := func(b string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: b}
	}
	o := DeleteProofOptions{Forge: func(string, ...string) (string, error) {
		t.Fatal("a local branch's proof asked the forge")
		return "", nil
	}}

	branchWith(repo, "ff", "ff.txt")
	repo.Git("merge", "-q", "--ff-only", "ff")
	branchWith(repo, "squashed", "s1.txt")
	repo.Git("merge", "-q", "--squash", "squashed")
	repo.Git("commit", "-q", "-m", "squash")
	publish(repo)
	branchWith(repo, "open-work", "w.txt")
	repo.Git("branch", "abcd-reserved/iss-1")
	repo.Git("branch", "checked-out")
	repo.Git("worktree", "add", "-q", filepath.Join(t.TempDir(), "co"), "checked-out")

	for _, b := range []string{"ff", "squashed", "no-such-branch"} {
		if p := prove(t, o, local(b)); !p.Safe {
			t.Errorf("%s: refused (%s), want safe", b, p.Failed)
		}
	}
	refusedNotShown(t, prove(t, o, local("open-work")), "origin/main, as last fetched")
	proofRefused(t, prove(t, o, local("main")), "the default branch")
	proofRefused(t, prove(t, o, local("checked-out")), "checked out in the worktree")
	p := prove(t, o, local("abcd-reserved/iss-1"))
	proofRefused(t, p, "reservation branch")
	if !strings.Contains(p.Settle, "abcd reserve --sweep --apply") {
		t.Errorf("the reservation refusal does not name the sweep: %q", p.Settle)
	}
	// A branch standing where abcd's folder or a record's branch stands is
	// left to a person, who deletes it from their own terminal.
	for _, b := range []string{"abcd/reserve", "abcd/status", "abcd/reserve/iss-5/x", "abcd-status/octo/x"} {
		p := prove(t, o, local(b))
		proofRefused(t, p, "stands where abcd's own folder of branches or a record's branch stands")
		if !strings.Contains(p.Settle, "from their own terminal") || !strings.Contains(p.Settle, "`git branch -D "+b+"`") || strings.Contains(p.Settle, "git push") {
			t.Errorf("%s: the refusal does not leave the local delete to a person: %q", b, p.Settle)
		}
	}
}

// TestAStrayRemoteBranchIsLeftToAPersonPastTheRuleset: origin's branch
// standing where abcd's folder stands is left to a person's push, and one
// below a record's branch also needs an administrator to let the delete past
// origin's ruleset for its family.
func TestAStrayRemoteBranchIsLeftToAPersonPastTheRuleset(t *testing.T) {
	for b, ruleset := range map[string]bool{"abcd": false, "abcd/status": false, "abcd/reserve/iss-5/x": true, "abcd-status/octo/x": true} {
		s := strayBranchSettle(b, true)
		if !strings.Contains(s, "`git push origin --delete "+b+"`") || !strings.Contains(s, "from their own terminal") {
			t.Errorf("%s: the settle line does not leave origin's delete to a person: %q", b, s)
		}
		if got := strings.Contains(s, "administrator"); got != ruleset {
			t.Errorf("%s: the settle line names the ruleset %v; want %v: %q", b, got, ruleset, s)
		}
	}
}

// TestDeleteProofJudgesARemoteBranchAtOriginsTip pins the remote branch's
// proof: judged at the tip origin holds now, refused while a pull request is
// open on it, while the forge cannot answer, and when origin's tip moved past
// what this checkout fetched; a branch the forge records merged at that tip
// is safe, as is one origin does not hold.
func TestDeleteProofJudgesARemoteBranchAtOriginsTip(t *testing.T) {
	repo, origin := proofRepo(t)
	remote := func(b string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: b}
	}
	branchWith(repo, "feat", "f.txt")
	repo.Git("push", "-q", "origin", "feat")
	tip := repo.Git("rev-parse", "feat")

	none := forgeSaying(`[]`)
	refusedNotShown(t, prove(t, DeleteProofOptions{Forge: none}, remote("feat")), "origin/main")
	proofRefused(t, prove(t, DeleteProofOptions{}, remote("feat")), "no forge was asked")
	failing := viewing(func(string, ...string) (string, error) { return "", errors.New("gh: not signed in") })
	proofRefused(t, prove(t, DeleteProofOptions{Forge: failing}, remote("feat")), "could not be asked")
	open := forgeSaying(`[{"number":7,"headRefName":"feat","headRefOid":"` + tip + `","baseRefName":"main","state":"OPEN"}]`)
	proofRefused(t, prove(t, DeleteProofOptions{Forge: open}, remote("feat")), "pull request #7 is open")
	merged := forgeSaying(`[{"number":7,"headRefName":"feat","headRefOid":"` + tip + `","baseRefName":"main","state":"MERGED"}]`)
	if p := prove(t, DeleteProofOptions{Forge: merged}, remote("feat")); !p.Safe {
		t.Errorf("merged at origin's tip: refused (%s), want safe", p.Failed)
	}
	if p := prove(t, DeleteProofOptions{Forge: none}, remote("gone")); !p.Safe {
		t.Errorf("a branch origin does not hold: refused (%s), want safe", p.Failed)
	}
	proofRefused(t, prove(t, DeleteProofOptions{Forge: merged}, guard.DeleteTarget{
		Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "upstream", Branch: "feat"}), "only a delete on origin")

	// Another copy moves origin's feat past the merged tip: the work the
	// delete would take is a commit this checkout has never seen.
	other := filepath.Join(t.TempDir(), "other")
	repo.Git("clone", "-q", "--branch", "feat", origin, other)
	repo.Git("-C", other, "commit", "-q", "--allow-empty", "-m", "later")
	repo.Git("-C", other, "push", "-q", "origin", "feat")
	proofRefused(t, prove(t, DeleteProofOptions{Forge: merged}, remote("feat")), "has not fetched")
	repo.Git("fetch", "-q", "origin")
	refusedNotShown(t, prove(t, DeleteProofOptions{Forge: merged}, remote("feat")), "origin/main")

	unreachable := func(string, string, []string) (map[string]string, error) { return nil, errors.New("no route") }
	proofRefused(t, prove(t, DeleteProofOptions{Forge: merged, RemoteRefs: unreachable}, remote("feat")), "could not be read")
}

// TestDeleteProofJudgesAWorktreeRemoval pins the worktree's proof: a clean
// worktree on a merged branch nothing holds is safe; one holding an
// untracked or an ignored file, one a process works in, the main working
// tree and a path git does not list are refused.
func TestDeleteProofJudgesAWorktreeRemoval(t *testing.T) {
	repo, _ := proofRepo(t)
	wt := func(p string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo.Root(), Path: p}
	}
	add := func(name string) string {
		p := filepath.Join(t.TempDir(), name)
		repo.Git("worktree", "add", "-q", "-b", name, p, "main")
		repo.Git("-C", p, "commit", "-q", "--allow-empty", "-m", name)
		return p
	}
	done := add("done")
	repo.Git("merge", "-q", "--ff-only", "done")
	publish(repo)
	idle := DeleteProofOptions{Probe: idleProbe()}
	if p := prove(t, idle, wt(done)); !p.Safe {
		t.Fatalf("a clean, merged, idle worktree: refused (%s), want safe", p.Failed)
	}

	busy := idle
	busy.Probe.Processes = cwds(filepath.Join(done, "sub"))
	proofRefused(t, prove(t, busy, wt(done)), "it may be in use")

	unfetched := idle
	unfetched.Probe.Reservations = claim.Snapshot{}
	p := prove(t, unfetched, wt(done))
	proofRefused(t, p, "never been fetched")
	if !strings.Contains(p.Settle, "abcd peers") {
		t.Errorf("the unfetched reservations refusal does not say how to fetch them: %q", p.Settle)
	}

	if err := os.MkdirAll(filepath.Join(done, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(done, ".abcd", ".work.local", "NEXT.md"), "handover\n")
	proofRefused(t, prove(t, idle, wt(done)), "git has not committed")

	unmerged := add("unmerged")
	refusedNotShown(t, prove(t, idle, wt(unmerged)), "origin/main, as last fetched")
	untracked := add("untracked")
	repo.Git("merge", "-q", "--ff-only", "untracked")
	publish(repo)
	write(t, filepath.Join(untracked, "notes.txt"), "notes\n")
	proofRefused(t, prove(t, idle, wt(untracked)), "git has not committed")

	proofRefused(t, prove(t, idle, wt(repo.Root())), "main working tree")
	proofRefused(t, prove(t, idle, wt(t.TempDir())), "no worktree git lists")
}

// TestDeleteProofOfAWorktreeWritesNothingInTheLocalTier: proving a worktree
// removal reads the reservations this checkout last fetched and writes
// nothing (iss-2612020755476787). The proof judges the holds and when they
// were fetched, never the generated files, which claim.View keeps in the
// local tier once origin's default branch declares one and a live
// reservation has a footprint; `guard check` and the guard hook prove a `git
// worktree remove` line with this prover, so each wrote that file.
func TestDeleteProofOfAWorktreeWritesNothingInTheLocalTier(t *testing.T) {
	repo, origin := proofRepo(t)
	repo.Write(".gitattributes", "*.gen linguist-generated\n")
	repo.Write("a.gen", "a\n")
	repo.Commit("declare a generated file")
	publish(repo)
	root := repo.Root()
	tier := filepath.Join(root, filepath.FromSlash(localtier.RelDir))
	if err := os.MkdirAll(tier, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	co := claim.Options{Now: at(now), Home: filepath.Dir(origin),
		ForgeUser: func(string) (string, int64, error) { return "a-tester", 1, nil }}
	if _, err := claim.Reserve(root, claim.Request{Record: "iss-2612010000000001", Footprint: []string{"a.txt"}}, co); err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "done")
	repo.Git("worktree", "add", "-q", "-b", "done", done, "main")
	repo.Git("-C", done, "commit", "-q", "--allow-empty", "-m", "done")
	repo.Git("merge", "-q", "--ff-only", "done")
	publish(repo)

	// claim.View keeps the set here, so the proof below is shown to keep
	// none where one would be kept.
	kept := filepath.Join(root, filepath.FromSlash(localtier.GeneratedSetRel))
	if _, err := claim.View(root, now); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(kept); err != nil {
		t.Fatalf("claim.View kept no generated set (%v), so this test proves nothing", err)
	}
	if err := os.Remove(kept); err != nil {
		t.Fatal(err)
	}
	before := tierFiles(t, tier)

	o := DeleteProofOptions{Probe: ProbeOptions{Processes: cwds(), Now: stale()}}
	p := prove(t, o, guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: root, Path: done})
	if strings.Contains(p.Failed, "never been fetched") {
		t.Fatalf("the proof read no reservations (%s), so this test proves nothing", p.Failed)
	}
	if after := tierFiles(t, tier); !maps.Equal(before, after) {
		t.Fatalf("proving the removal changed the local tier:\nbefore %v\nafter  %v", before, after)
	}
}

// tierFiles is every file under dir, by its path there, with its size and
// modification time.
func tierFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out[rel] = fmt.Sprintf("%d bytes at %d", info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestDeleteProofKeepsABranchItsDefaultHolds pins ancestry alone as proof: a
// branch whose tip the default branch already holds deletes nothing it
// lacks, whether it was merged by a fast-forward with no pull request,
// pushed to origin so, or cut and never committed to. A local branch the
// repository does not hold is safe even where a branch below its name exists.
func TestDeleteProofKeepsABranchItsDefaultHolds(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "ff", "ff.txt")
	repo.Git("push", "-q", "origin", "ff")
	repo.Git("merge", "-q", "--ff-only", "ff")
	publish(repo)
	repo.Git("branch", "fresh")
	branchWith(repo, "nest/sub", "n.txt")

	none := DeleteProofOptions{Forge: forgeSaying(`[]`)}
	for _, target := range []guard.DeleteTarget{
		{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "ff"},
		{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "ff"},
		{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "fresh"},
		{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "nest"},
	} {
		if p := prove(t, none, target); !p.Safe {
			t.Errorf("%s: refused (%s), want safe", target, p.Failed)
		}
	}
	refusedNotShown(t, prove(t, none, guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "nest/sub"}),
		"origin/main, as last fetched")
}

// TestDeleteProofRefusesOnceItsTimeRunsOut pins the budget: a forge slower
// than what is left of it is no answer, and a target asked after it lapsed is
// refused unread, since a host that times out the hook would run the delete.
func TestDeleteProofRefusesOnceItsTimeRunsOut(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "feat", "f.txt")
	repo.Git("push", "-q", "origin", "feat")
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	slow := viewing(func(string, ...string) (string, error) { <-release; return `[]`, nil })
	// The budget leaves time for origin's addresses to be read and the
	// forge's repository matched, and none for the slow listing.
	p := NewDeleteProver(DeleteProofOptions{Forge: slow, Budget: 2 * time.Second})
	target := guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "feat"}
	proofRefused(t, p.ProveDelete(target), "could not be asked")
	later := target
	later.Branch = "later"
	proofRefused(t, p.ProveDelete(later), "ran out")
}

// TestDeleteProofProvesEachTargetOnce pins the memo: the hook judges a line
// against the session's registry and the workdir's with one prover, and the
// second judgement reuses the first's proof rather than asking the forge and
// spending the budget again.
func TestDeleteProofProvesEachTargetOnce(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "feat", "f.txt")
	repo.Git("push", "-q", "origin", "feat")
	asked := 0
	counting := viewing(func(string, ...string) (string, error) { asked++; return `[]`, nil })
	p := NewDeleteProver(DeleteProofOptions{Forge: counting})
	target := guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "feat"}
	first := p.ProveDelete(target)
	once := asked
	second := p.ProveDelete(target)
	if once == 0 || asked != once || first != second {
		t.Errorf("the forge was asked %d times for the first proof and %d for the second, proofs %+v and %+v; want none for the second and one proof",
			once, asked-once, first, second)
	}
}

// TestDeleteProofNamesWhatIsMissing pins two refusals' words: a repository
// with no origin says so rather than asking for a fetch that cannot run, and
// a worktree path git does not list asks for the full path.
func TestDeleteProofNamesWhatIsMissing(t *testing.T) {
	repo, _ := sweepRepo(t)
	proofRefused(t, prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "x"}),
		"no remote named origin")
	repo2, _ := proofRepo(t)
	p := prove(t, DeleteProofOptions{Probe: idleProbe()}, guard.DeleteTarget{Kind: guard.DeleteWorktree, Dir: repo2.Root(), Path: filepath.Join(repo2.Root(), "lane-3")})
	proofRefused(t, p, "no worktree git lists")
	if !strings.Contains(p.Settle, "full path") {
		t.Errorf("the unlisted worktree's settle does not ask for the full path: %q", p.Settle)
	}
}

// TestDeleteProofRefusesABranchGitFindsByAnotherCase: on a file system that
// folds case, git resolves a loose branch spelled in another case and deletes
// it, so a name git resolves is never read as absent.
func TestDeleteProofRefusesABranchGitFindsByAnotherCase(t *testing.T) {
	repo, _ := proofRepo(t)
	branchWith(repo, "feat/x", "x.txt")
	if _, err := os.Stat(filepath.Join(repo.Root(), ".git", "refs", "heads", "Feat", "X")); err != nil {
		t.Skip("this file system keeps case apart, so git cannot resolve a branch spelled otherwise")
	}
	proofRefused(t, prove(t, DeleteProofOptions{}, guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: "Feat/X"}),
		"spelled otherwise")
}

// TestDeleteProofRefusesABranchAStoppedRebaseOrBisectHolds: git lists a
// worktree whose bisect or rebase stopped as detached, yet the branch it
// started from, and each branch a rebase's --update-refs list will rewrite,
// is still in use there (`git branch -d` refuses it), so a merged branch held
// that way is not proven safe to delete; a state file that cannot be read
// names no branch for certain, so no branch is.
func TestDeleteProofRefusesABranchAStoppedRebaseOrBisectHolds(t *testing.T) {
	repo, _ := proofRepo(t)
	local := func(b string) guard.DeleteTarget {
		return guard.DeleteTarget{Kind: guard.DeleteLocalBranch, Dir: repo.Root(), Branch: b}
	}
	o := DeleteProofOptions{}
	for _, b := range []string{"bisected", "listed", "free"} {
		repo.Git("branch", b)
	}
	// A worktree already named held makes git give the next one the id
	// held1: the refusal names the checkout, never git's admin dir.
	repo.Git("worktree", "add", "-q", "--detach", filepath.Join(t.TempDir(), "held"), "main")
	held := filepath.Join(t.TempDir(), "held")
	repo.Git("worktree", "add", "-q", held, "bisected")
	repo.Git("-C", held, "bisect", "start")
	repo.Git("-C", held, "checkout", "-q", "--detach", "main")
	gitDir := repo.Git("-C", held, "rev-parse", "--path-format=absolute", "--git-dir")
	list := filepath.Join(gitDir, "rebase-merge", "update-refs")
	if err := os.MkdirAll(filepath.Dir(list), 0o755); err != nil {
		t.Fatal(err)
	}
	tip := repo.Git("rev-parse", "main")
	if err := os.WriteFile(list, []byte("refs/heads/listed\n"+tip+"\n"+tip+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if p := prove(t, o, local("free")); !p.Safe {
		t.Fatalf("premise: a merged branch nothing holds is safe: %s", p.Failed)
	}
	wts, err := gitutil.ListWorktrees(repo.Root(), gitutil.MaxWorktreeListing)
	if err != nil {
		t.Fatal(err)
	}
	at := ""
	for _, wt := range wts {
		if fsutil.RealExistingPath(wt.Path) == fsutil.RealExistingPath(held) {
			at = fsutil.RedactHome(wt.Path)
		}
	}
	for b, says := range map[string]string{"bisected": "checked out in " + at, "listed": "a rebase stopped in " + at + " will rewrite it"} {
		p := prove(t, o, local(b))
		proofRefused(t, p, says)
		if strings.Contains(p.Failed, "held1") {
			t.Errorf("%s: the refusal names git's admin dir, not the checkout: %s", b, p.Failed)
		}
	}

	if err := os.WriteFile(list, []byte("refs/heads/listed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	proofRefused(t, prove(t, o, local("free")), "could not be read")
}

// TestARemoteBranchProofRestsOnOriginBeingOneRepository: origin fetched from
// one repository and pushed to another, with the branch only in the one the
// push reaches, fails the proof before origin's tip is read, so no answer of
// the proof, a branch origin's fetch address does not hold among them, comes
// before the check that origin is one repository.
func TestARemoteBranchProofRestsOnOriginBeingOneRepository(t *testing.T) {
	repo, _ := proofRepo(t)
	other := filepath.Join(t.TempDir(), "other.git")
	gittest.InitBare(t, other)
	repo.Git("config", "remote.origin.pushurl", other)
	branchWith(repo, "topic", "topic.txt")
	repo.Git("push", "-q", other, "topic")
	read := false
	o := DeleteProofOptions{Forge: forgeSaying(`[]`), RemoteRefs: func(dir, remote string, refs []string) (map[string]string, error) {
		read = true
		return lsRemoteRefs(dir, remote, refs)
	}}
	target := guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "topic"}
	proofRefused(t, prove(t, o, target), "origin is read from one repository and pushed to another")
	if read {
		t.Error("origin's tip was read before origin was shown to be one repository")
	}
}

// TestARemoteDeleteRefusedForItsOwnReasonAsksNoForge: a delete on another
// remote, and a delete of a reservation branch on origin, are refused for
// their own reasons, with their own advice, whether no forge client is given
// or one answers for another repository, and no forge call is made.
func TestARemoteDeleteRefusedForItsOwnReasonAsksNoForge(t *testing.T) {
	repo, _ := proofRepo(t)
	rec := &recorder{}
	foreign := rec.wrap(func(_ string, args ...string) (string, error) {
		if isRepoView(args) {
			return otherView, nil
		}
		return `[]`, nil
	})
	for name, o := range map[string]DeleteProofOptions{"no forge": {}, "a forge for another repository": {Forge: foreign}} {
		p := prove(t, o, guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "upstream", Branch: "feat"})
		proofRefused(t, p, "only a delete on origin can be proven")
		r := prove(t, o, guard.DeleteTarget{Kind: guard.DeleteRemoteBranch, Dir: repo.Root(), Remote: "origin", Branch: "abcd-reserved/iss-1"})
		proofRefused(t, r, "reservation branch")
		if !strings.Contains(r.Settle, "abcd reserve --sweep --apply") {
			t.Errorf("%s: the reservation refusal's advice %q does not name the sweep", name, r.Settle)
		}
	}
	if calls := rec.all(); len(calls) != 0 {
		t.Fatalf("the forge was asked %v", calls)
	}
}

// askedProver passes each target on to a prover and records it.
type askedProver struct {
	p     guard.DeleteProver
	asked []guard.DeleteTarget
}

func (a *askedProver) ProveDelete(t guard.DeleteTarget) guard.DeleteProof {
	a.asked = append(a.asked, t)
	return a.p.ProveDelete(t)
}

// TestAPushThatPrunesOrMirrorsIsRefusedUnread pins git's behaviour against a
// bare origin and the guard's answer to it: a push with --prune and a pattern
// refspec, or with --mirror, however spelled, deletes a branch origin holds
// and this copy lacks, which the line never names, so the guard refuses each
// such push without asking the prover anything. A push with --prune and a
// branch named on its own deletes nothing, and is refused all the same,
// because which refspecs prune is git's to settle. A plain push, and a push
// under remote.<name>.prune (which only a fetch reads), delete nothing.
func TestAPushThatPrunesOrMirrorsIsRefusedUnread(t *testing.T) {
	for _, c := range []struct {
		line          string
		args          []string
		deletes, held bool
	}{
		{`git push --prune origin 'refs/heads/*:refs/heads/*'`, []string{"push", "-q", "--prune", "origin", "refs/heads/*:refs/heads/*"}, true, true},
		{`git push --pru origin 'refs/heads/*:refs/heads/*'`, []string{"push", "-q", "--pru", "origin", "refs/heads/*:refs/heads/*"}, true, true},
		{`git push origin --all --prune`, []string{"push", "-q", "origin", "--all", "--prune"}, true, true},
		{`git push --prune origin main`, []string{"push", "-q", "--prune", "origin", "main"}, false, true},
		{`git push --mirror origin`, []string{"push", "-q", "--mirror", "origin"}, true, true},
		{`git push --mirr origin`, []string{"push", "-q", "--mirr", "origin"}, true, true},
		{`git -c remote.origin.mirror=true push origin`, []string{"-c", "remote.origin.mirror=true", "push", "-q", "origin"}, true, true},
		{`git -c remote.origin.prune=true push origin 'refs/heads/*:refs/heads/*'`, []string{"-c", "remote.origin.prune=true", "push", "-q", "origin", "refs/heads/*:refs/heads/*"}, false, false},
		{`git push origin main`, []string{"push", "-q", "origin", "main"}, false, false},
	} {
		t.Run(c.line, func(t *testing.T) {
			repo, _ := proofRepo(t)
			repo.Git("push", "-q", "origin", "main:refs/heads/gone")
			reg, err := guard.Load(repo.Root())
			if err != nil {
				t.Fatal(err)
			}
			p := &askedProver{p: NewDeleteProver(DeleteProofOptions{Forge: forgeSaying(`[]`), Probe: idleProbe()})}
			d, err := reg.ReadingFrom(guard.NewFiles(repo.Root())).ProvingDeletes(p).Check(c.line)
			if err != nil {
				t.Fatal(err)
			}
			if held := d.Verdict == guard.VerdictBlock; held != c.held {
				t.Errorf("the guard's verdict is %q under %q, want held %v", d.Verdict, d.EntryID, c.held)
			}
			if len(p.asked) != 0 {
				t.Errorf("the prover was asked %+v of a push whose deletes the line does not name", p.asked)
			}
			repo.Git(c.args...)
			deleted := repo.Git("ls-remote", "origin", "refs/heads/gone") == ""
			if deleted != c.deletes {
				t.Errorf("git deleted origin's gone: %v, want %v", deleted, c.deletes)
			}
		})
	}
}
