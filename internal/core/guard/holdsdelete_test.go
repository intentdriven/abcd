package guard

// The lines here are read as text and never started.

import "testing"

func TestHoldsDeleteNamesADeleteHoweverItIsSpelled(t *testing.T) {
	for _, line := range []string{
		`rm a`,
		`/bin/rm a`,
		`/BIN/RM a`,
		`\rm a`,
		`r''m a`,
		`"r"m a`,
		`$'\x72\x6d' a`,
		`r{m,} a`,
		`echo rm`,
		`sh -c 'rm a'`,
		`true && { rmdir a; }`,
		`echo a | xargs unlink`,
		`shred a`,
		`find . -delete`,
		`find . -exec /bin/rm {} +`,
		`git clean -fdx`,
		`git -C x stash drop`,
		`git stash clear`,
		`git branch -D a`,
		`git tag -d a`,
		`git remote prune origin`,
		`git push origin :a`,
		`git push --delete origin a`,
		`git push -d origin a`,
		`git push -qd origin a`,
		`git push -dq origin a`,
		`git branch -qD a`,
		`git tag -qd a`,
		`git worktree remove a`,
		`git rm a`,
		`git reflog expire --all`,
		`rsync --remove-source-files a b`,
		`python3 -c 'import shutil; shutil.rmtree("a")'`,
		`python3 -c 'import os; os.remove("a")'`,
		`node -e 'require("fs").rmSync("a")'`,
		`cat <<'E' | sh` + "\nrm a\nE",
	} {
		if HoldsDelete(line) == "" {
			t.Errorf("HoldsDelete(%q) found none", line)
		}
	}
}

func TestHoldsDeletePassesLinesThatDeleteNothing(t *testing.T) {
	for _, line := range []string{
		``,
		`echo hello > marker`,
		`touch marker && ls`,
		`echo {a,b} $HOME "$(date)"`,
		`git status --short`,
		`git branch -a`,
		`git push origin main`,
		`git push -qv origin main`,
		`printf '%s\n' confirm format terminal perform`,
		`x=1; test "$x" -gt 0 && echo yes`,
		`docker run --rm-placeholder=false x`,
		`grep -d skip pattern file`,
		`mv a b`,
	} {
		if got := HoldsDelete(line); got != "" {
			t.Errorf("HoldsDelete(%q) = %q, want none", line, got)
		}
	}
}
