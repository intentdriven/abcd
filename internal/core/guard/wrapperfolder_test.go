package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// A wrapper that names a folder (env -C, --chdir, sudo -D) opens what its
// command names in that folder. The line's redirections are still opened in the
// shell's own folder. Where the line does not fix the wrapper's folder, a
// script is read in the line's folder as well.

// TestAScriptIsReadInTheFolderTheWrapperNames: a script, a startup file and a
// program run directly are read where the wrapper runs them, in a string and
// on the line itself.
func TestAScriptIsReadInTheFolderTheWrapperNames(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"sub/s.sh":    hazardLine,
		"sub/rc":      hazardLine,
		"sub/run.sh":  "#!/bin/sh\n" + hazardLine,
		"sub/ok.sh":   "echo hi",
		"sub/here.sh": "echo hi",
		"ok.sh":       "echo hi",
		"here.sh":     hazardLine,
	})
	block := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptHazardEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	// A string that runs a shell again is warned about wherever it runs.
	warned := func(cmd string) scriptCase { return scriptCase{cmd, VerdictWarn, "execute-string-uninspectable"} }
	runScriptCases(t, dir, []scriptCase{
		block(`env -C sub bash s.sh`),
		block(`env -Csub bash ./s.sh`),
		block(`env --chdir=sub bash s.sh`),
		block(`env --chdir sub sh s.sh`),
		block(`env -C {d}/sub bash s.sh`),
		block(`sudo -D sub bash s.sh`),
		block(`nice env -C sub bash s.sh`),
		block(`env -C sub ./run.sh`),
		block(`env -C sub bash -c 'bash ./s.sh'`),
		// Past the depth the guard reads, as the same chain is anywhere.
		{`env -C sub sh -c "sh -c 'bash s.sh'"`, VerdictBlock, "script-unread"},
		block(`env -C sub sh -c './run.sh'`),
		block(`env -C sub BASH_ENV=rc bash -c true`),
		block(`BASH_ENV=rc env -C sub bash -c true`),
		block(`env -C sub bash --rcfile rc -i`),
		block(`env -C sub -S 'bash s.sh'`),
		allow(`env -C sub -S 'bash ok.sh'`),
		block(`env -C sub setsid bash s.sh`),
		block(`env -C sub setsid bash -c 'bash ./s.sh'`),
		allow(`env -C sub setsid bash ok.sh`),
		// A redirection is the shell's own, opened in the line's folder.
		block(`env -C sub bash < here.sh`),
		allow(`env -C sub bash < ok.sh`),
		// Everyday work in another folder.
		allow(`env -C sub bash ok.sh`),
		allow(`env -C sub bash here.sh`),
		warned(`env -C sub bash -c 'bash ./here.sh'`),
		// A substitution in a double-quoted string is the line's own shell's.
		block(`env -C sub bash -c "$(bash here.sh)"`),
		allow(`env -C sub bash -c 'git status'`),
		allow(`env -C sub make test`),
		allow(`env -C sub go test ./...`),
		allow(`env -C sub npm run build`),
		block(`env -C sub bash {d}/here.sh`),

		// A folder the line does not fix: the line's own is read as well.
		block(`env -C "$D" bash here.sh`),
		block(`env -C "$PWD" bash -c 'bash ./here.sh'`),
		block(`env -C "$(pwd)" sh -c 'bash here.sh'`),
		allow(`env -C "$D" bash ok.sh`),
		warned(`env -C "$D" bash -c 'bash ./ok.sh'`),
		allow(`env -C "$D" bash -c 'git status'`),
		allow(`env -C "$D" make test`),
	})
}

// TestAWriteIsPlacedInTheFolderTheWrapperNames: a file a command writes and the
// same line then runs is one file wherever the wrapper puts both.
func TestAWriteIsPlacedInTheFolderTheWrapperNames(t *testing.T) {
	dir := scriptTree(t, map[string]string{"ok.sh": "echo hi", "sub/ok.sh": "echo hi"})
	written := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptWrittenEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	runScriptCases(t, dir, []scriptCase{
		written(`env -C sub cp ok.sh new.sh && bash sub/new.sh`),
		written(`env -C sub cp ok.sh new.sh && env -C sub bash new.sh`),
		written(`env -C sub cp ok.sh new.sh && env -C sub bash -c 'bash new.sh'`),
		written(`env -C "$D" cp ok.sh new.sh && bash new.sh`),
		// A redirection is opened in the line's folder.
		written(`env -C sub true > new.sh && bash new.sh`),
		allow(`env -C sub cp ok.sh copy.sh && env -C sub bash ok.sh`),
		allow(`env -C sub cp ok.sh copy.sh && bash ok.sh`),
	})
}

// TestASettingsFileIsReadInTheFolderTheWrapperNames: a settings file a command
// is pointed at is read where the command opens it.
func TestASettingsFileIsReadInTheFolderTheWrapperNames(t *testing.T) {
	const id = "agent-launch-claude-unchecked-settings"
	dir := scriptTree(t, map[string]string{
		"w/sub/allow.json": `{"permissions": {"allow": ["Bash(*)"]}}`,
		"w/sub/plain.json": `{"model": "sonnet"}`,
		"w/plain.json":     `{"permissions": {"allow": ["Bash(*)"]}}`,
	})
	runExtendCases(t, dir, []extendCase{
		{`env -C sub claude -p x --settings allow.json`, VerdictBlock, id, ""},
		{`env -C "$D" claude -p x --settings plain.json`, VerdictBlock, id, ""},
		{`env -C sub claude -p x --settings plain.json`, VerdictAllow, "", ""},
	})
}

// TestTheTextGhPostsIsReadInTheFolderTheWrapperNames: a body file is read where
// gh opens it.
func TestTheTextGhPostsIsReadInTheFolderTheWrapperNames(t *testing.T) {
	root, reg := forgeRepo(t, forgeOptedIn)
	const clean = "plain text\n\nAssisted-by: None\n"
	writeFixture(t, filepath.Join(root, "body.md"), clean)
	writeFixture(t, filepath.Join(root, "sub", "body.md"), forgeFooter()+"\n")
	writeFixture(t, filepath.Join(root, "sub", "clean.md"), clean)
	if d := forgeCheck(t, reg, "env -C sub gh pr create --title t --body-file body.md"); d.Verdict != VerdictBlock || d.EntryID != forgeTextEntryID {
		t.Errorf("a body file in the wrapper's folder: %q via %q", d.Verdict, d.EntryID)
	}
	if d := forgeCheck(t, reg, "env -C sub gh pr create --title t --body-file clean.md"); d.Verdict != VerdictAllow {
		t.Errorf("a clean body file in the wrapper's folder: %q via %q", d.Verdict, d.EntryID)
	}
}

func writeFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTheApproverPlacesAWrappedPathInTheWrappersFolder: a removal, a write and a
// link are judged where the wrapper's command makes them, and everyday work in
// a folder of the tree is approved.
func TestTheApproverPlacesAWrappedPathInTheWrappersFolder(t *testing.T) {
	r := plainRig(t)
	// Outside the tree and the temporary directory. Nothing is run or written.
	const outside = "/usr/local"
	writeFixture(t, filepath.Join(r.dir, "sub", "ok.sh"), "echo hi\n")
	protected := refusedAs(protectedPathEntryID)
	removal := refusedAs(outsideRemovalEntryID, criticalRemovalEntryID)
	unfixed := refusedAs(unfixedPathEntryID)
	r.run(t, []approveCase{
		{`env -C ` + outside + ` rm f`, removal},
		{`env --chdir=/usr/local rm -f x`, removal},
		{`env -C ` + outside + ` bash -c 'rm f'`, removal},
		{`sudo -D ` + outside + ` rm f`, removal},
		{`env -C / rm -rf etc`, removal},
		{`env -C .git tee config`, protected},
		{`env -C .git sh -c 'echo x > config'`, protected},
		{`env -C sub ln -s ../.git g && tee sub/g/config`, protected},
		{`env -C "$D" rm f`, unfixed},
		{`env -C sub rm f`, nil},
		{`env -C sub rm -f ../x`, nil},
		{`env -C sub tee notes.txt`, nil},
		{`env -C sub bash -c 'rm -f x && echo y > z'`, nil},
		{`env -C sub bash ok.sh`, nil},
		{`env -C sub make test`, nil},
		// An unpack lands in the wrapper's folder, as after a cd there.
		{`cd sub && tar -xf a.tar`, nil},
		{`env -C sub tar -xf a.tar`, nil},
		{`env -C ` + outside + ` ls`, nil},
		{`env -C ` + outside + ` cat f`, nil},
		// A redirection is opened in the line's folder.
		{`env -C ` + outside + ` ls > listing.txt`, nil},
	})
}

// TestAStoreWriteFromAWrappersFolderIsRefused: the folders abcd keeps a
// person's settings in are reached by a wrapper's folder as by any path.
func TestAStoreWriteFromAWrappersFolderIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	store := abcdhome.Path(files.home, allowStoreLeaf)
	for cmd, id := range map[string]string{
		`env -C ` + store + ` tee x.json`:                                        allowStoreEntryID,
		`env -C ` + store + ` cp /tmp/a x.json`:                                  allowStoreEntryID,
		`env -C ` + abcdhome.Path(files.home) + ` sh -c 'cp /tmp/c config.json'`: facilitatorStoreEntryID,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != id {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, id)
		}
	}
	for _, cmd := range []string{
		`env -C /tmp tee x.json`,
		`env -C ` + store + ` cat x.json`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want no block", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAStagePlacesARunInTheFolderTheWrapperNames: a walled stage's own rules read
// a wrapped command's paths where it opens them.
func TestAStagePlacesARunInTheFolderTheWrapperNames(t *testing.T) {
	f, _, _ := stageFiles(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	proved := filepath.Join(root, "claude", "versions", "9.8.7")
	writeFixture(t, proved, "the harness")
	f = f.WithStageHarness(proved)
	for _, line := range []string{
		`env -C ` + filepath.Dir(proved) + ` ./9.8.7 --version`,
		`env -C sub cp /bin/ls tool && sub/tool`,
		`env -C sub cp /bin/ls tool && env -C sub ./tool`,
	} {
		if a := approveShell(clean(), f, line); a.Allow || a.EntryID != stageAgentEntryID {
			t.Errorf("%q: allowed %v under %q, want %q", line, a.Allow, a.EntryID, stageAgentEntryID)
		}
	}
	if a := approveShell(clean(), f, `env -C sub ls`); !a.Allow {
		t.Errorf("an everyday wrapped command: refused under %q: %s", a.EntryID, a.Reason)
	}
}

// TestAWrappedEverydayCommandIsRefusedNoMoreThanTheBareOne: everyday work
// behind a wrapper that names a folder of the tree is not refused or warned
// about where the same command without one is not.
func TestAWrappedEverydayCommandIsRefusedNoMoreThanTheBareOne(t *testing.T) {
	r := plainRig(t)
	for _, line := range []string{
		`rm -f x.o`,
		`find . -name '*.o' -delete`,
		`find . -name '*.o' -exec rm {} ';'`,
		`xargs rm -f`,
		`nice rm -f x`,
		`timeout 5 make test`,
		`tee log.txt`,
		`cp a b`,
		`mv a b`,
		`sed -i '' s/a/b/ f`,
		`tar -xf a.tar`,
		`git status`,
		`go build -o bin/x ./...`,
		`bash -c 'mkdir -p out && cp a out/'`,
	} {
		bare := approveShell(clean(), r.files(), line)
		wrapped := approveShell(clean(), r.files(), "env -C sub "+line)
		if bare.Allow && !wrapped.Allow {
			t.Errorf("%q: allowed %v bare and %v wrapped (%s: %s)", line, bare.Allow, wrapped.Allow, wrapped.EntryID, wrapped.Reason)
		}
		before, err1 := Defaults().ReadingFrom(r.files()).Check(line)
		after, err2 := Defaults().ReadingFrom(r.files()).Check("env -C sub " + line)
		if err1 != nil || err2 != nil || before.Verdict == VerdictAllow && after.Verdict != VerdictAllow {
			t.Errorf("%q: %q bare and %q wrapped (%s)", line, before.Verdict, after.Verdict, after.EntryID)
		}
	}
}

// TestASplitStringIsReadInTheFolderHoweverItsOptionIsWritten: env's split
// string runs in env's folder, with its option glued, long, clustered, or on a
// second env.
func TestASplitStringIsReadInTheFolderHoweverItsOptionIsWritten(t *testing.T) {
	dir := scriptTree(t, map[string]string{"sub/s.sh": hazardLine, "sub/ok.sh": "echo hi"})
	block := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptHazardEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	runScriptCases(t, dir, []scriptCase{
		block(`env -C sub -S'bash s.sh'`),
		block(`env -C sub --split-string='bash s.sh'`),
		block(`env -C sub -iS 'bash s.sh'`),
		block(`env -C sub -iS'bash s.sh'`),
		block(`env -C sub env -S'bash s.sh'`),
		allow(`env -C sub -S'bash ok.sh'`),
		allow(`env -C sub --split-string='bash ok.sh'`),
		allow(`env -C sub -S'make test'`),
	})

	r := plainRig(t)
	const outside = "/usr/local"
	removal := refusedAs(outsideRemovalEntryID, criticalRemovalEntryID)
	protected := refusedAs(protectedPathEntryID)
	r.run(t, []approveCase{
		{`env -C ` + outside + ` -S'rm f'`, removal},
		{`env -C ` + outside + ` --split-string='rm f'`, removal},
		{`env -C ` + outside + ` -iS 'rm f'`, removal},
		{`env -C ` + outside + ` env -S'rm f'`, removal},
		{`env -C .git -S'tee config'`, protected},
		{`env -C .git --split-string='tee config'`, protected},
		{`env -C sub -S'rm -f x'`, nil},
		{`env -C sub --split-string='tee notes.txt'`, nil},
	})

	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	store := abcdhome.Path(files.home, allowStoreLeaf)
	for _, cmd := range []string{
		`env -C ` + store + ` -S'tee x.json'`,
		`env -C ` + store + ` --split-string='tee x.json'`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict != VerdictBlock || d.EntryID != allowStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, allowStoreEntryID)
		}
	}
}

// TestTheFolderIsReadAtTheCommandsOwnWord: an option that takes the folder as
// the next word, clustered or shortened, sets the folder of the command after
// it, for every reader.
func TestTheFolderIsReadAtTheCommandsOwnWord(t *testing.T) {
	dir := scriptTree(t, map[string]string{"sub/s.sh": hazardLine, "sub/ok.sh": "echo hi"})
	block := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptHazardEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	runScriptCases(t, dir, []scriptCase{
		block(`env -iC sub bash s.sh`),
		block(`env --chd sub bash s.sh`),
		block(`env --chd=sub bash s.sh`),
		block(`sudo -nD sub bash s.sh`),
		block(`sudo -nu me -D sub bash s.sh`),
		block(`env -iC sub bash -c 'bash ./s.sh'`),
		block(`sudo -nD sub bash -c 'bash ./s.sh'`),
		allow(`env -iC sub bash ok.sh`),
		allow(`env --chd sub bash ok.sh`),
		allow(`sudo -nD sub bash ok.sh`),
	})

	r := plainRig(t)
	const outside = "/usr/local"
	removal := refusedAs(outsideRemovalEntryID, criticalRemovalEntryID)
	r.run(t, []approveCase{
		{`env -iC ` + outside + ` rm f`, removal},
		{`env --chd ` + outside + ` rm f`, removal},
		{`env --chd=/usr/local rm f`, removal},
		{`sudo -nD ` + outside + ` rm f`, removal},
		{`sudo -nu me -D ` + outside + ` rm f`, removal},
		{`env -iC ` + outside + ` bash -c 'rm f'`, removal},
		{`env -iC sub rm f`, nil},
		{`env --chd sub rm f`, nil},
		{`env -iC sub tee notes.txt`, nil},
		{`sudo -nD sub tee notes.txt`, nil},
	})

	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	store := abcdhome.Path(files.home, allowStoreLeaf)
	for _, cmd := range []string{
		`env -iC ` + store + ` tee x.json`,
		`env --chd ` + store + ` tee x.json`,
		`sudo -nD ` + store + ` tee x.json`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict != VerdictBlock || d.EntryID != allowStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, allowStoreEntryID)
		}
	}

	root, forge := forgeRepo(t, forgeOptedIn)
	writeFixture(t, filepath.Join(root, "body.md"), "plain text\n\nAssisted-by: None\n")
	writeFixture(t, filepath.Join(root, "sub", "body.md"), forgeFooter()+"\n")
	for _, prefix := range []string{`env -iC sub `, `env --chd sub `, `env -C sub -S'gh pr create --title t --body-file body.md' #`} {
		if d := forgeCheck(t, forge, prefix+`gh pr create --title t --body-file body.md`); d.Verdict != VerdictBlock || d.EntryID != forgeTextEntryID {
			t.Errorf("%q: %q via %q", prefix, d.Verdict, d.EntryID)
		}
	}
}

// TestAWrappersFolderTheLineDoesNotFixIsNotTheLinesOwn: a headless agent is
// refused a removal behind any wrapper given a folder the line does not fix.
func TestAWrappersFolderTheLineDoesNotFixIsNotTheLinesOwn(t *testing.T) {
	r := plainRig(t)
	refused := refusedAs(unfixedPathEntryID, outsideRemovalEntryID, criticalRemovalEntryID)
	r.run(t, []approveCase{
		{`sudo -D "$D" rm f`, refused},
		{`sudo -i rm f`, refused},
		{`sudo -s -D /usr/local rm f`, refused},
		{`sudo -R /r -D sub rm f`, refused},
		{`sudo -D /usr/local -D sub rm f`, refused},
		{`unshare -w "$D" rm f`, refused},
		{`setsid sudo -D /usr/local rm f`, refused},
		{`sudo -D "$D" bash -c 'rm f'`, refused},
		{`sudo -D "$D" make test`, nil},
		{`sudo -i make test`, nil},
		{`sudo -n rm f`, nil},
		{`unshare -n rm f`, nil},
	})
}

// TestAFolderTheLineFixesIsReadWhateverStandsBeforeIt: env's folder is read
// behind a wrapper the reading does not classify, and behind nice -10.
func TestAFolderTheLineFixesIsReadWhateverStandsBeforeIt(t *testing.T) {
	dir := scriptTree(t, map[string]string{"sub/s.sh": hazardLine, "sub/ok.sh": "echo hi"})
	block := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptHazardEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	runScriptCases(t, dir, []scriptCase{
		block(`nice -10 env -C sub bash s.sh`),
		block(`setsid env -C sub bash s.sh`),
		block(`xargs env -C sub bash s.sh`),
		block(`env -C . setsid env -C sub bash s.sh`),
		block(`env -C sub setsid env -C . bash s.sh`),
		block(`setsid env -C sub bash -c 'bash ./s.sh'`),
		allow(`nice -10 env -C sub bash ok.sh`),
		allow(`setsid env -C sub bash ok.sh`),
		allow(`xargs env -C sub bash ok.sh`),
	})
	r := plainRig(t)
	r.run(t, []approveCase{
		{`nice -10 env -C sub rm f`, nil},
		{`nice -10 env -C sub tee notes.txt`, nil},
		{`nice -10 git status`, nil},
		{`nice -10 env -C /usr/local rm f`, refusedAs(outsideRemovalEntryID, criticalRemovalEntryID)},
	})
}

// TestAnUnfixedFolderIsOneFolderForAWriteAndItsRun: a file written and then run
// in a folder the line leaves unknown is refused behind env as without it.
func TestAnUnfixedFolderIsOneFolderForAWriteAndItsRun(t *testing.T) {
	dir := scriptTree(t, map[string]string{"ok.sh": "echo hi", "sub/ok.sh": "echo hi", "x/ok.sh": "echo hi"})
	written := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptWrittenEntryID} }
	runScriptCases(t, dir, []scriptCase{
		written(`cd x; env -C sub cp ok.sh new.sh; env -C sub bash new.sh`),
		written(`cd "$D" && env -C sub cp ok.sh new.sh && env -C sub bash new.sh`),
		written(`cd x; env -C "$D" cp ok.sh new.sh; env -C "$D" bash new.sh`),
		written(`cd x; sudo -D "$D" cp ok.sh new.sh; sudo -D "$D" bash new.sh`),
		written(`cd x; env -C sub cp ok.sh new.sh; bash new.sh`),
	})
}

// TestASecondReadingSaysNothingOfAMissingFile: where the folder is not fixed,
// the reading of the line's own folder refuses what it finds and notes nothing.
func TestASecondReadingSaysNothingOfAMissingFile(t *testing.T) {
	r := plainRig(t)
	r.run(t, []approveCase{
		{`env -C "$D" bash scripts/check.sh`, nil},
		{`env -C "$D" ./check.sh`, nil},
		{`env -C "$D" bash -c 'source ./env.sh'`, nil},
		{`sudo -D "$D" bash scripts/check.sh`, nil},
	})
	for _, cmd := range []string{`env -C "$D" bash scripts/check.sh`, `env -C "$D" bash -c 'source ./env.sh'`} {
		d, err := Defaults().ReadingFrom(r.files()).Check(cmd)
		if said := strings.Join(d.Diagnostics, "\n"); err != nil || strings.Contains(said, "does not exist") || strings.Contains(said, "names no file") {
			t.Errorf("Check(%q): %v, diagnostics %q", cmd, err, said)
		}
	}
	// The note on a body file the line's own folder lacks is one the reading
	// of a fixed folder alone gives; the decision shows one signal, so the
	// signals are read here.
	root, forge := forgeRepo(t, forgeOptedIn)
	segs, err := tokenize(`env -C "$D" gh pr create --title t --body-file body.md`)
	if err != nil {
		t.Fatal(err)
	}
	walkSegments(segs)
	sigs, _ := forge.readScripts(segs, newReadCtx(NewFiles(root)), nil)
	if len(sigs) == 0 {
		t.Error("a body file in a folder the line does not fix gave no signal")
	}
	for _, sig := range sigs {
		if strings.Contains(sig.reason, "does not exist") {
			t.Errorf("a body file in a folder the line does not fix: %q", sig.reason)
		}
	}
}

// TestEverydayWorkBehindMoreWrappersIsRefusedNoMore: the same line with the
// folder option and without it.
func TestEverydayWorkBehindMoreWrappersIsRefusedNoMore(t *testing.T) {
	r := plainRig(t)
	lines := []string{
		`rm -f x.o`,
		`tee log.txt`,
		`cp a b`,
		`make test`,
		`git status`,
		`go build -o bin/x ./...`,
		`bash -c 'mkdir -p out && cp a out/'`,
	}
	for _, pair := range [][2]string{
		{`env -i `, `env -iC sub `},
		{`env `, `env --chd sub `},
		{`sudo -n `, `sudo -nD sub `},
		{`nice -n 10 `, `nice -10 env -C sub `},
		{`env -i `, `env -C sub env -i `},
	} {
		for _, line := range lines {
			bare := approveShell(clean(), r.files(), pair[0]+line)
			wrapped := approveShell(clean(), r.files(), pair[1]+line)
			if bare.Allow && !wrapped.Allow {
				t.Errorf("%q: refused where %q is not (%s: %s)", pair[1]+line, pair[0]+line, wrapped.EntryID, wrapped.Reason)
			}
			before, err1 := Defaults().ReadingFrom(r.files()).Check(pair[0] + line)
			after, err2 := Defaults().ReadingFrom(r.files()).Check(pair[1] + line)
			if err1 != nil || err2 != nil || before.Verdict == VerdictAllow && after.Verdict != VerdictAllow {
				t.Errorf("%q: %q, and %q without the folder (%s)", pair[1]+line, after.Verdict, before.Verdict, after.EntryID)
			}
		}
	}
}
