package guard

import (
	"testing"
)

// TestASourceInsideAShellStringIsJudgedByWhatRunsBeforeIt: a file sourced
// inside a `bash -c` or `zsh -c` string, then a relative write, is allowed
// from a worktree in the store when nothing that runs before the source can
// write the file, as at v0.18.3: the shell that runs the string is not a
// command that writes it, since the string's own commands are what it runs.
// So a plain env file, a missing one, and an activate script uv wrote are
// left alone inside a string as they are outside one.
func TestASourceInsideAShellStringIsJudgedByWhatRunsBeforeIt(t *testing.T) {
	files := map[string]string{"env.sh": "FOO=1\nexport FOO\n"}
	for _, name := range []string{"uv-tool", "uv-pipx", "uv-project-prompt", "uv-app-support"} {
		files[name+"/.venv/bin/activate"] = readStockActivate(t, name)
	}
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, files)
	lines := []string{}
	for _, sh := range []string{"bash", "zsh"} {
		lines = append(lines,
			sh+` -c 'source ./env.sh && touch stamp'`,
			sh+` -c '. ./env.sh; touch stamp'`,
			sh+` -c 'source ./missing.sh && touch stamp'`,
			sh+` -c 'source ./env.sh && pip freeze > requirements.txt'`,
		)
		for _, name := range []string{"uv-tool", "uv-pipx", "uv-project-prompt", "uv-app-support"} {
			lines = append(lines,
				sh+` -c 'source `+name+`/.venv/bin/activate && pip freeze > requirements.txt'`,
				sh+` -c '. `+name+`/.venv/bin/activate && cp a.txt b.txt'`,
			)
		}
	}
	for _, cmd := range lines {
		if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictAllow {
			t.Errorf("Check(%q) = %q via %q, %v; want it allowed, as at v0.18.3", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAShellStringsCarrierStillCountsWhatItWrites: the command that runs a
// string still writes what its own redirections write, before the string
// runs, so a string that sources the file its carrier truncates is refused;
// a carrier whose redirection writes into a lab's records is refused; and a
// line refused for what the string itself runs (a write of the file before
// its source, a sourced file that can cd, two sources, an earlier command
// that writes the file) is refused as before.
func TestAShellStringsCarrierStillCountsWhatItWrites(t *testing.T) {
	wt := worktreeInStore(t)
	writeFixtures(t, wt.files.dir, map[string]string{
		"env.sh": "FOO=1\nexport FOO\n", "env2.sh": "BAR=1\nexport BAR\n", "cd.sh": "cd ../..\n",
	})
	// Each is refused through the lab store's rule; a line that writes
	// the file it then runs is refused first by the rule for that
	// (script-written-then-run), and the lab store's rule is among its
	// matches.
	for _, cmd := range labValueLines(wt, []string{
		`bash -c 'source ./env.sh && touch stamp' > env.sh`,
		`zsh -c 'source ./env.sh && touch stamp' >> ./env.sh`,
		`bash -c 'bash -c "source ./env.sh && touch stamp"' > env.sh`,
		`bash -c 'echo x > env.sh; source ./env.sh; touch stamp'`,
		`bash -c 'source ./cd.sh && touch stamp'`,
		`bash -c 'source ./env.sh; source ./env2.sh; touch stamp'`,
		`touch env.sh; bash -c 'source ./env.sh && touch stamp'`,
		`cp /tmp/x env.sh && bash -c 'source ./env.sh && touch stamp'`,
	}) {
		d, err := wt.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || !containsString(d.Matches, labMatrixStoreEntryID) {
			t.Errorf("Check(%q) = %q via %q (matches %v), %v; want a block the lab store's rule matches", cmd, d.Verdict, d.EntryID, d.Matches, err)
		}
	}
	for _, cmd := range labValueLines(wt, []string{
		`bash -c 'source ./env.sh && touch stamp' > @L@/state/matrix/r/run.json`,
		`bash -c 'source ./env.sh' > @L@/state/matrix/r/run.json`,
	}) {
		if d, err := wt.Check(cmd); err != nil || d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want it refused", cmd, d.Verdict, d.EntryID, err)
		}
	}
}
