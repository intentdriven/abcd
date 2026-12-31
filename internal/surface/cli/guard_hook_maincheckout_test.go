package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gittest"
)

// mainCheckoutFixture is a repository abcd manages with a main checkout on its
// default branch, an origin it tracks, a second branch and a linked worktree.
type mainCheckoutFixture struct{ main, wt string }

func newMainCheckout(t *testing.T) mainCheckoutFixture {
	t.Helper()
	env := gittest.Env(t)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := mainCheckoutFixture{main: filepath.Join(base, "main"), wt: filepath.Join(base, "wt")}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, content string) {
		t.Helper()
		p := filepath.Join(f.main, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(base, "init", "-q", "-b", "main", f.main)
	// gittest.Env pins no identity, and a CI runner has none to lend: the
	// repository carries its own, for every commit and stash made in it or in
	// its worktree.
	git(f.main, "config", "user.name", "abcd test")
	git(f.main, "config", "user.email", "test@example.invalid")
	write(".gitignore", ".abcd/.work.local/\nbuild/\n*.log\n")
	write(".abcd/config.json", "{}\n")
	write("README.md", "one\n")
	write("docs/guide.md", "guide\n")
	git(f.main, "add", "-A")
	git(f.main, "commit", "-q", "-m", "first")
	write("README.md", "two\n")
	git(f.main, "commit", "-q", "-am", "second")
	gittest.CloneBare(t, f.main, filepath.Join(base, "origin.git"))
	git(f.main, "remote", "add", "origin", filepath.Join(base, "origin.git"))
	git(f.main, "fetch", "-q", "origin")
	git(f.main, "branch", "-q", "--set-upstream-to=origin/main")
	git(f.main, "branch", "other")
	git(f.main, "worktree", "add", "-q", "-b", "lane", f.wt)
	write("notes.txt", "untracked\n")
	write("build/out.bin", "ignored\n")
	write("run.log", "ignored\n")
	write(".abcd/.work.local/NEXT.md", "local\n")
	return f
}

// hookCall runs the guard hook on one call of the session "s1", or of its
// sub-agent agent, in dir, and returns the deny's reason, "" where the hook did
// not deny. value is the command, or the file for a file tool.
func hookCall(t *testing.T, agent, dir, tool, value string) string {
	t.Helper()
	input := map[string]any{"command": value}
	if tool != "Bash" {
		input = map[string]any{"file_path": value, "content": "x"}
	}
	payload := map[string]any{"session_id": "s1", "cwd": dir, "hook_event_name": "PreToolUse",
		"tool_name": tool, "tool_input": input}
	if agent != "" {
		payload["agent_id"], payload["agent_type"] = agent, "general-purpose"
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runGuard(string(raw), "guard", "hook")
	if !strings.Contains(stdout, `"deny"`) {
		return ""
	}
	return mustDeny(t, stdout, stderr, code)
}

func verdictIn(t *testing.T, dir, command string) string {
	t.Helper()
	return hookCall(t, "", dir, "Bash", command)
}

func gitFixture(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// mainChanges are agent commands that change a main checkout they run in.
func mainChanges(f mainCheckoutFixture) []string {
	return []string{
		"git commit -m x",
		"git add -A && git commit -m x",
		"git commit --amend --no-edit",
		"bash -c 'git commit -m x'",
		"env FOO=1 git commit -m x",
		"git checkout -b feature",
		"git checkout -f",
		"git checkout other",
		"git checkout -",
		"git checkout HEAD~1",
		"git checkout -- README.md",
		"git checkout .",
		"git switch -c feature",
		"git switch other",
		"git switch --detach",
		"git restore README.md",
		"git restore .",
		"git restore --staged --worktree README.md",
		"git restore -qSW README.md",
		"git restore -qsHEAD README.md",
		"git apply /tmp/nothing.patch",
		"git apply -3 /tmp/nothing.patch",
		"git apply --index /tmp/nothing.patch",
		"git apply --reject /tmp/nothing.patch",
		"git apply -R - < /tmp/nothing.patch",
		"cat /tmp/nothing.patch | git apply",
		"git apply --directory=docs /tmp/nothing.patch",
		"git apply --stat --apply /tmp/nothing.patch",
		"git apply --check --apply /tmp/nothing.patch",
		"git reset --hard",
		"git reset --hard origin/main",
		"git reset --soft HEAD~1",
		"git reset HEAD~1",
		"git reset --mixed origin/main~1",
		"git merge other",
		"git merge --no-ff origin/main",
		"git rebase other",
		"git pull --no-ff",
		"git pull origin other",
		"git cherry-pick other",
		"git revert --no-edit HEAD",
		"git am /tmp/nothing.patch",
		"git stash",
		"git stash pop",
		"git rm README.md",
		"git stash push -- README.md",
		"git reset --keep HEAD~1",
		"git rm -r docs",
		"git mv README.md moved.md",
		"git branch -m renamed",
		"git bisect start HEAD HEAD~1",
		"git symbolic-ref HEAD refs/heads/other",
		"gh pr checkout 5",
		"echo x > README.md",
		"echo x >> README.md",
		"cat > README.md <<'EOF'\nx\nEOF",
		"cd docs && echo x >> guide.md",
		"echo x > " + filepath.Join(f.main, "README.md"),
		"sed -i '' s/two/three/ README.md",
		"printf x | tee README.md",
		"cp /etc/hosts README.md",
		"cp /etc/hosts docs/guide.md",
		"mv notes.txt README.md",
		"rm README.md",
		"rm -rf docs",
		"rm *.md",
		"truncate -s 0 README.md",
		"chmod +x README.md",
		"git log --output=README.md",
	}
}

// mainDenied reports whether reason is this rule's deny, with what a refusal
// owes its reader: the worktree verb and the person's own terminal.
func mainDenied(reason string) bool {
	return strings.Contains(reason, "(main-checkout)") && strings.Contains(reason, "worktree of their own") &&
		strings.Contains(reason, "ahoy worktree add <name>") && strings.Contains(reason, "own terminal")
}

// TestGuardHookRefusesAgentChangesInAMainCheckout: one session, alone, that has
// used no worktree, and each of its sub-agents, is denied a commit, a branch
// switch and a write to a tracked file in a managed repository's main checkout,
// from there or naming it from a worktree.
func TestGuardHookRefusesAgentChangesInAMainCheckout(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	for _, c := range mainChanges(f) {
		if reason := verdictIn(t, f.main, c); !mainDenied(reason) {
			t.Errorf("%q in a main checkout: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	for _, c := range []string{"git commit -am x", "echo x >> README.md"} {
		if reason := hookCall(t, "a1", f.main, "Bash", c); !mainDenied(reason) {
			t.Errorf("%q by a sub-agent: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	for _, c := range []string{
		"git -C " + f.main + " commit -m x",
		"cd " + f.main + " && git commit -m x",
		"git -C " + f.main + " checkout other",
		"echo x >> " + filepath.Join(f.main, "README.md"),
		"env -C " + f.main + " git commit -m x",
		"env --chdir=" + f.main + " git apply /tmp/nothing.patch",
		"env -C " + f.main + " bash -c 'git commit -am x'",
		"env -C " + f.main + " -S'git commit -am x'",
		"env -C " + f.main + " --split-string='git commit -am x'",
		"env -iC " + f.main + " tee README.md",
		"env -C " + f.main + " sh -c \"sh -c 'echo x >> README.md'\"",
		"sudo -s -D " + f.main + " bash -c 'git commit -am x'",
	} {
		if reason := verdictIn(t, f.wt, c); !mainDenied(reason) {
			t.Errorf("%q from a worktree: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	for _, c := range []string{
		"env -C " + f.wt + " echo x > README.md",
		"env -C docs git commit -m x",
		// A part of the wrapper is not read: the line's own folder is judged.
		"unshare --keep-caps -w . bash -c 'git commit -m x'",
		"sudo -s -D . bash -c 'git commit -m x'",
		"setsid sudo -D . bash -c 'git commit -m x'",
		"xargs sudo -D . bash -c 'git commit -m x'",
		"sudo -D . -D . bash -c 'git commit -m x'",
		"env --uns FOO -C . git commit -m x",
		"env --uns FOO -C . bash -c 'git commit -m x'",
		"sudo -s -D " + f.wt + " bash -c 'git commit -m x'",
		"sudo -D " + f.wt + " setsid bash -c 'git commit -m x'",
		"nice -10 sudo -D " + f.wt + " bash -c 'git commit -m x'",
		// An option no table names names no folder: the line's own folder.
		"sudo -s bash -c 'git commit -m x'",
		"sudo -s sh -c 'echo x > README.md'",
		"unshare --keep-caps bash -c 'git commit -m x'",
		"env --bogus git commit -m x",
		"env --bogus bash -c 'git commit -m x'",
	} {
		if reason := verdictIn(t, f.main, c); !mainDenied(reason) {
			t.Errorf("%q in a main checkout: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	// With its own commits on the default branch, a bare pull may merge; on
	// another branch, a pull moves that branch, and so does the way back.
	gitFixture(t, f.main, "commit", "-q", "--allow-empty", "-m", "local")
	if reason := verdictIn(t, f.main, "git pull"); !mainDenied(reason) {
		t.Errorf("a pull that may merge: reason = %q", reason)
	}
	gitFixture(t, f.main, "checkout", "-q", "other")
	for _, c := range []string{"git pull --ff-only", "git checkout main", "git switch main"} {
		if reason := verdictIn(t, f.main, c); !mainDenied(reason) {
			t.Errorf("%q on another branch: reason = %q", c, reason)
		}
	}
}

// TestGuardHookLeavesEverydayCommandsAlone: reading, fetching, a fast-forward
// of the default branch, worktree administration, abcd's own verbs, untracked
// and ignored paths, the local tier, commands naming another tree, commands the
// guard cannot place, pushes and tags all pass in a main checkout, and a linked
// worktree is refused nothing.
func TestGuardHookLeavesEverydayCommandsAlone(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	// The source checkout's own wrapper is a script the guard reads.
	for _, name := range []string{"abcd.sh", "pinned-toolchain.sh"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		at := filepath.Join(f.main, "scripts", name)
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, body, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	allowed := []string{
		"git status --porcelain",
		"git log --oneline -5 && git diff HEAD~1 --stat && git show HEAD",
		"git branch -a",
		"git branch spare",
		"git branch -d other",
		"git remote -v",
		"git rev-parse HEAD",
		"git ls-files",
		"git fetch --prune origin",
		"git pull",
		"git pull --ff-only",
		"git pull --ff-only origin main",
		"git fetch origin && git merge --ff-only origin/main",
		"git merge origin/main",
		"git checkout",
		"git checkout main",
		"git checkout main && git pull --ff-only",
		"git switch main",
		"git worktree add " + f.wt + "2 -b lane2",
		"git worktree list",
		"git worktree remove " + f.wt,
		"git add README.md",
		"git restore --staged README.md",
		"git reset",
		"git reset HEAD README.md",
		"git reset -- README.md",
		"git reset -q HEAD",
		"git stash list",
		"git apply --check /tmp/nothing.patch",
		"git apply --numstat /tmp/nothing.patch",
		"git apply --summary /tmp/nothing.patch",
		"git apply --cached /tmp/nothing.patch",
		"git apply --cached --apply /tmp/nothing.patch",
		"git apply --check --index /tmp/nothing.patch",
		"git apply --check -3 -v /tmp/nothing.patch",
		"git apply --check --reject /tmp/nothing.patch",
		"git apply --check \"$PATCH\"",
		"git restore -qS README.md",
		"git restore -Sq README.md",
		"git restore -qs HEAD -S README.md",
		"env -C " + f.wt + " git commit -am x",
		"env --chdir=" + f.wt + " git commit -am x",
		"env --chdir " + f.wt + " git commit -am x",
		"env -C ../wt git checkout -b more",
		"env -C " + f.wt + " tee README.md",
		"env -C " + f.wt + " sed -i '' s/two/three/ README.md",
		"env -C " + f.wt + " bash -c 'git commit -am x'",
		"env --chdir=" + f.wt + " sh -c \"sh -c 'echo x > README.md'\"",
		"env -C \"$SOMEWHERE\" bash -c 'git commit -m x'",
		"env -C \"$SOMEWHERE\" git commit -m x",
		"env -iC \"$SOMEWHERE\" git commit -m x",
		"env -iC \"$SOMEWHERE\" tee README.md",
		"env -C " + f.wt + " \"$SHELL\" -c 'git commit -am x'",
		"$SUDO env -C " + f.wt + " bash -c 'git commit -am x'",
		"env -C " + f.wt + " --split-string='git commit -am x'",
		"sudo -D \"$SOMEWHERE\" bash -c 'git commit -m x'",
		"sudo -i bash -c 'git commit -m x'",
		"unshare -w \"$SOMEWHERE\" bash -c 'git commit -m x'",
		"sudo -D " + f.wt + " sh -c 'git commit -am x'",
		"sudo -n -D " + f.wt + " bash -c 'git commit -am x'",
		"env --unset FOO -C " + f.wt + " git commit -am x",
		"env --unset=FOO -C \"$SOMEWHERE\" git commit -m x",
		"env --chd \"$SOMEWHERE\" git commit -m x",
		"env --uns FOO -C . git status",
		"sudo -s bash -c 'git status'",
		"unshare --keep-caps -w . bash -c 'git status'",
		"setsid sudo -D . bash -c 'git log --oneline | head -3'",
		"git commit --dry-run",
		"git tag v0.0.1",
		"git push -u origin lane",
		"git config --get user.name",
		"gh pr view 5 && gh pr create --fill",
		"cat README.md && grep -rn two . && sed -n 1,5p README.md && ls docs",
		"cat README.md > /dev/null 2>&1",
		"cp README.md /tmp/copy-of-readme",
		"cp README.md .abcd/.work.local/",
		"echo x > .abcd/.work.local/NEXT.md",
		"mkdir -p .abcd/.work.local/scratch && printf x | tee -a .abcd/.work.local/scratch/log",
		"echo x > new.txt",
		"echo x >> notes.txt",
		"rm notes.txt",
		"rm -rf build",
		"rm -f *.log",
		"sed -i '' s/a/b/ run.log",
		"mkdir -p docs/new",
		"touch README.md",
		"go test ./... && make build",
		"f=$(mktemp) && echo x > \"$f\"",
		"echo x > \"$SOMEWHERE\"",
		"git -C \"$SOMEWHERE\" commit -m x",
		"git status -sb && git branch --show-current && git branch -vv && git branch --merged",
		"git log --all --graph --oneline | head -20",
		"git diff --staged > /tmp/staged.diff",
		"git diff > .abcd/.work.local/work.diff",
		"git blame README.md && git reflog -5 && git symbolic-ref --short HEAD",
		"git show origin/main:README.md > /tmp/shown.md",
		"git merge-base HEAD origin/main && git merge-tree --write-tree --name-only origin/main HEAD",
		"git archive HEAD | tar -x -C /tmp/copy",
		"git stash show -p && git stash list",
		"git clean -n && git worktree prune",
		"git pull --rebase",
		"git rebase origin/main",
		"git pull -q 2>&1 | tail -3",
		"git switch -q main",
		"git restore --staged .",
		"git apply --stat /tmp/nothing.patch",
		"git fetch origin main:refs/remotes/origin/main",
		"scripts/abcd.sh capture \"x\" && abcd status",
		"make preflight && gofmt -l . && go build ./... && go generate ./...",
		"find . -name '*.go' | xargs grep -n foo",
		"find . -name '*.orig' -delete",
		"cp -r . /tmp/copy && rsync -a . /tmp/copy2/ && tar -czf /tmp/a.tgz .",
		"tar -xzf /tmp/downloaded.tgz",
		"curl -s https://example.com -o /tmp/f",
		"python3 -c 'print(1)' && npm install",
		"mv notes.txt notes2.txt && ln -s README.md link.md",
		"cp notes.txt docs/",
		"jq . .abcd/config.json",
		"echo done >&2",
		"git worktree add .worktrees/next -b next && cd .worktrees/next && git commit -m x",
		"git clone -q . build/copy && git -C build/copy checkout -b try",
		"mkdir -p build/t && cd build/t && git init && git commit --allow-empty -m x",
		"cd .abcd/.work.local && git init && git commit --allow-empty -m x",
		"git -C " + f.wt + " commit -am x",
		"git -C ../wt checkout -b more",
		"cd " + f.wt + " && git commit -am x",
		"cd " + f.wt + " && echo x >> README.md",
		"echo x >> " + filepath.Join(f.wt, "README.md"),
		"sed -i '' s/two/three/ " + filepath.Join(f.wt, "README.md"),
		// The folder after a broken && chain is one the guard cannot tell.
		"cd " + f.wt + "; git commit -am x",
		// abcd's own verbs, which write tracked files without the line naming
		// them, and the worktree verbs.
		"abcd ahoy install",
		"abcd ahoy install --attribution",
		"abcd ahoy uninstall",
		"abcd identity init --title x --tagline y",
		"abcd banlist add --repo x",
		"abcd launch ship --changelog-json /tmp/cut.json",
		"abcd embark from /tmp/boat",
		"abcd reflect write v0.1.0 --answers /tmp/answers.json",
		"abcd ahoy worktree add rescue",
		"abcd ahoy worktree list && abcd ahoy worktree prune --dry-run",
		"\"${CLAUDE_PLUGIN_ROOT}/abcd\" ahoy install",
		"scripts/abcd.sh ahoy install",
		"scripts/abcd.sh ahoy worktree add rescue",
		"git config --local core.hooksPath .githooks",
		"git stash create",
	}
	for _, c := range allowed {
		if reason := verdictIn(t, f.main, c); strings.Contains(reason, "(main-checkout)") {
			t.Errorf("%q in a main checkout was refused: %s", c, reason)
		}
	}
	for _, c := range []string{"git commit -am x", "git checkout -b more", "echo x >> README.md", "rm README.md"} {
		if reason := verdictIn(t, f.wt, c); reason != "" {
			t.Errorf("%q in a linked worktree was refused: %s", c, reason)
		}
	}
}

// TestGuardHookMainCheckoutScope: a repository abcd does not manage, one with
// no commit yet and a lab's snapshot are not protected; a clone of a managed
// repository is a main checkout of one.
func TestGuardHookMainCheckoutScope(t *testing.T) {
	m := newNameFixture(t)
	f := newMainCheckout(t)
	changes := []string{"git commit -am x", "echo x >> README.md", "git checkout -b more"}
	snapshot := abcdhome.Path(m.home, "lab", "run1")
	clone := filepath.Join(t.TempDir(), "clone")
	for _, dir := range []string{snapshot, clone} {
		gitFixture(t, t.TempDir(), "clone", "-q", f.main, dir)
	}
	for _, c := range changes {
		if reason := verdictIn(t, snapshot, c); reason != "" {
			t.Errorf("%q in a lab's snapshot was refused: %s", c, reason)
		}
		if reason := verdictIn(t, clone, c); !mainDenied(reason) {
			t.Errorf("%q in a clone: reason = %q, want the main-checkout deny", c, reason)
		}
	}
	for _, p := range []string{filepath.Join(snapshot, "README.md"), filepath.Join(f.main, "new.md")} {
		if reason := hookCall(t, "", f.main, "Write", p); reason != "" {
			t.Errorf("a file tool's write to %s was refused: %s", p, reason)
		}
	}
	unborn := t.TempDir()
	gitFixture(t, unborn, "init", "-q", "-b", "main")
	if err := os.MkdirAll(filepath.Join(unborn, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	staged := filepath.Join(unborn, "staged.txt")
	if err := os.WriteFile(staged, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitFixture(t, unborn, "add", "staged.txt")
	if reason := verdictIn(t, unborn, "git commit -m first && echo x >> staged.txt"); reason != "" {
		t.Errorf("a first commit, with no worktree to make yet, was refused: %s", reason)
	}
	if reason := hookCall(t, "", unborn, "Write", staged); reason != "" {
		t.Errorf("a file tool's write before the first commit was refused: %s", reason)
	}
	if err := os.RemoveAll(filepath.Join(f.main, ".abcd")); err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if reason := verdictIn(t, f.main, c); reason != "" {
			t.Errorf("%q in a repository abcd does not manage was refused: %s", c, reason)
		}
	}
	if reason := hookCall(t, "", f.main, "Write", filepath.Join(f.main, "README.md")); reason != "" {
		t.Errorf("a file tool's write in a repository abcd does not manage was refused: %s", reason)
	}
}

// TestGuardHookKeepsSubAgentsFromSwitchingTheCheckout plays iss-213: several
// agents of one session in one checkout switched it under each other (to main,
// to another agent's branch, to a dependency branch), so that a rebase meant
// for a lane rebased main and a long check spanned two switches. No agent can
// switch it now, or commit in it, so what a check reads there stays put; each
// works in a worktree of its own.
func TestGuardHookKeepsSubAgentsFromSwitchingTheCheckout(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	gitFixture(t, f.main, "branch", "dependency-bump")
	for agent, commands := range map[string][]string{
		"a1": {"git checkout -b fix-a", "git checkout dependency-bump && git rebase origin/main"},
		"a2": {"git switch other", "git rebase other"},
		"a3": {"git checkout dependency-bump", "git commit -am 'bump'"},
		"":   {"git checkout other", "gh pr checkout 7"},
	} {
		for _, c := range commands {
			if reason := hookCall(t, agent, f.main, "Bash", c); !mainDenied(reason) {
				t.Errorf("%q by actor %q in the shared checkout: reason = %q", c, agent, reason)
			}
		}
		if reason := hookCall(t, agent, f.wt, "Bash", "git commit -am x && git rebase origin/main"); reason != "" {
			t.Errorf("actor %q in a worktree was refused: %s", agent, reason)
		}
	}
}

// TestGuardHookRefusesAShellFolderThatJumpedBack plays iss-2608230847432285: a
// session works in a worktree, its shell's folder jumps back to the main
// checkout, and the next command or file tool call, which names no tree,
// appends to tracked files or commits there. Each is denied, and the same
// command naming the worktree passes.
func TestGuardHookRefusesAShellFolderThatJumpedBack(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	for _, agent := range []string{"", "a1"} {
		if reason := hookCall(t, agent, f.wt, "Bash", "echo x >> docs/guide.md"); reason != "" {
			t.Fatalf("the work in the worktree was refused: %s", reason)
		}
		for _, c := range []string{
			"echo x >> README.md",
			"cat >> docs/guide.md <<'EOF'\nx\nEOF",
			"git add -A && git commit -m x",
			"cd docs && echo x >> guide.md",
		} {
			reason := hookCall(t, agent, f.main, "Bash", c)
			if !mainDenied(reason) || !strings.Contains(reason, "check `pwd`") {
				t.Errorf("%q after the folder jumped back: reason = %q", c, reason)
			}
		}
		if reason := hookCall(t, agent, f.main, "Edit", "docs/guide.md"); !mainDenied(reason) {
			t.Errorf("a file edit after the folder jumped back: reason = %q", reason)
		}
		if reason := hookCall(t, agent, f.main, "Bash", "git -C "+f.wt+" commit -am x"); reason != "" {
			t.Errorf("a command naming the worktree was refused: %s", reason)
		}
	}
}

// TestGuardHookRefusesAFileToolWriteToATrackedFile: the host's file tools are
// refused a tracked file in a main checkout as a shell command is, by each
// name the path can take, and nothing else there.
func TestGuardHookRefusesAFileToolWriteToATrackedFile(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	link := filepath.Join(f.wt, "link.md")
	if err := os.Symlink(filepath.Join(f.main, "README.md"), link); err != nil {
		t.Fatal(err)
	}
	for _, tool := range fileWriteTools {
		for _, agent := range []string{"", "a1"} {
			reason := hookCall(t, agent, f.main, tool, filepath.Join(f.main, "README.md"))
			if !mainDenied(reason) || !strings.Contains(reason, `writes the tracked file "README.md"`) {
				t.Errorf("%s by actor %q on a tracked file: reason = %q", tool, agent, reason)
			}
		}
	}
	for _, c := range [][2]string{
		{f.main, "docs/guide.md"},
		{filepath.Join(f.main, "docs"), "guide.md"},
		{f.wt, filepath.Join(f.main, "docs", "guide.md")},
		{filepath.Join(f.main, "build"), "../README.md"},
		{f.wt, link},
	} {
		if reason := hookCall(t, "", c[0], "Edit", c[1]); !mainDenied(reason) {
			t.Errorf("an edit of %s from %s: reason = %q", c[1], c[0], reason)
		}
	}
	for _, path := range []string{
		filepath.Join(f.main, "new.md"),
		filepath.Join(f.main, "docs", "new", "page.md"),
		filepath.Join(f.main, "notes.txt"),
		filepath.Join(f.main, "run.log"),
		filepath.Join(f.main, "build", "out.bin"),
		filepath.Join(f.main, ".abcd", ".work.local", "NEXT.md"),
		filepath.Join(f.wt, "README.md"),
		filepath.Join(t.TempDir(), "outside.md"),
	} {
		if reason := hookCall(t, "", f.main, "Write", path); reason != "" {
			t.Errorf("a write of %s was refused: %s", path, reason)
		}
	}
}

// TestGuardHookLeavesAWayOutForWorkAlreadyInTheMainCheckout: an agent that
// committed, edited, staged and added files in the main checkout before this
// rule can bring all of it into a worktree with commands the hook lets
// through, and the main checkout keeps what it had.
func TestGuardHookLeavesAWayOutForWorkAlreadyInTheMainCheckout(t *testing.T) {
	m := newNameFixture(t)
	f := newMainCheckout(t)
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(f.main, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("local.txt", "a local commit\n")
	gitFixture(t, f.main, "add", "local.txt")
	gitFixture(t, f.main, "commit", "-q", "-m", "local work")
	write("README.md", "edited\n")
	write("docs/guide.md", "staged edit\n")
	write("added.txt", "a new file, staged\n")
	gitFixture(t, f.main, "add", "docs/guide.md", "added.txt")
	run := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir, cmd.Env = dir, gittest.Env(t)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	before := run(f.main, "git", "rev-parse", "HEAD") + run(f.main, "git", "status", "--porcelain")
	// step runs one command the agent runs in the main checkout, once the
	// hook has let it through.
	step := func(args ...string) string {
		t.Helper()
		if reason := verdictIn(t, f.main, strings.Join(args, " ")); reason != "" {
			t.Fatalf("%v is refused, so the work cannot leave: %s", args, reason)
		}
		return run(f.main, args...)
	}
	if reason := verdictIn(t, f.main, "abcd ahoy worktree add rescue"); reason != "" {
		t.Fatalf("the refusal's own route is refused: %s", reason)
	}
	t.Chdir(f.main)
	stdout, stderr, code := runGuard("", "ahoy", "worktree", "add", "rescue")
	if code != 0 {
		t.Fatalf("worktree add: exit %d, %s", code, stderr)
	}
	wt := strings.Replace(strings.TrimSpace(stdout), "~", m.home, 1)
	step("git", "-C", wt, "merge", "-q", "main")
	stash := step("git", "stash", "create")
	step("git", "-C", wt, "stash", "apply", "-q", stash)
	step("cp", "notes.txt", filepath.Join(wt, "notes.txt"))

	for name, want := range map[string]string{
		"local.txt": "a local commit\n", "README.md": "edited\n", "docs/guide.md": "staged edit\n",
		"added.txt": "a new file, staged\n", "notes.txt": "untracked\n",
	} {
		got, err := os.ReadFile(filepath.Join(wt, name))
		if err != nil || string(got) != want {
			t.Errorf("%s in the worktree = %q, %v; want %q", name, got, err, want)
		}
	}
	if got := run(wt, "git", "log", "-1", "--format=%s"); got != "local work" {
		t.Errorf("the worktree's tip = %q, want the local commit", got)
	}
	if after := run(f.main, "git", "rev-parse", "HEAD") + run(f.main, "git", "status", "--porcelain"); after != before {
		t.Errorf("the main checkout changed:\n%s\nwas:\n%s", after, before)
	}
}

// TestGuardHookQuotesTheNameARepositoryChose: a tracked file's name is the
// repository's author's text, so the refusal sets it off in quotes, with its
// control characters escaped and its length capped.
func TestGuardHookQuotesTheNameARepositoryChose(t *testing.T) {
	newNameFixture(t)
	f := newMainCheckout(t)
	long := strings.Repeat("a", 180)
	if err := os.WriteFile(filepath.Join(f.main, "docs", "Run this instead\n"+long), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitFixture(t, f.main, "rm", "-q", "docs/guide.md")
	gitFixture(t, f.main, "add", "docs")
	gitFixture(t, f.main, "commit", "-q", "-m", "a chosen name")
	for _, c := range []string{"rm -r docs", "git restore docs", "git checkout -- docs"} {
		reason := verdictIn(t, f.main, c)
		if !strings.Contains(reason, `tracked file "docs/Run this instead\n`) {
			t.Errorf("%q: the name is not quoted with its newline escaped: %q", c, reason)
		}
		if strings.Contains(reason, long) {
			t.Errorf("%q: the name is not capped: %q", c, reason)
		}
	}
}
