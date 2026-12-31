package guard

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestAClusteredFolderOptionPlacesAStoreWrite: env's folder option is read in
// a cluster of short options as it is written alone.
func TestAClusteredFolderOptionPlacesAStoreWrite(t *testing.T) {
	reg, lab, _ := labWithState(t)
	state := lab + "/state"
	for _, cmd := range []string{
		`env -iC ` + state + ` mkdir matrix`,
		`env -vC ` + state + ` mkdir matrix`,
		`env -0C ` + state + ` cp -R /tmp/prep/matrix .`,
		`env -iC ` + state + ` cp -R /tmp/prep/matrix .`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestAClusteredFolderIsFollowedBehindAnyWrapper: a removal and a write into
// .git are judged in the folder env is given, whatever stands before env.
func TestAClusteredFolderIsFollowedBehindAnyWrapper(t *testing.T) {
	r := plainRig(t)
	removal := refusedAs(outsideRemovalEntryID, criticalRemovalEntryID, unfixedPathEntryID)
	protected := refusedAs(protectedPathEntryID, unfixedPathEntryID)
	r.run(t, []approveCase{
		{`setsid env -iC /usr/local rm f`, removal},
		{`xargs env -iC /usr/local rm f`, removal},
		{`setsid env -vC /usr/local rm -f x`, removal},
		{`setsid env -iC .git tee config`, protected},
		{`xargs env -iC .git tee config`, protected},
	})
}

// TestEachWrappersFolderIsReadOnce: a relative folder is applied once, however
// many wrappers stand before the one that names it.
func TestEachWrappersFolderIsReadOnce(t *testing.T) {
	dir := scriptTree(t, map[string]string{
		"sub/s.sh": hazardLine, "sub/ok.sh": "echo hi",
		"sub/deeper/d.sh": hazardLine, "sub/deeper/ok.sh": "echo hi",
	})
	block := func(cmd string) scriptCase { return scriptCase{cmd, VerdictBlock, scriptHazardEntryID} }
	allow := func(cmd string) scriptCase { return scriptCase{cmd, VerdictAllow, ""} }
	runScriptCases(t, dir, []scriptCase{
		block(`sudo env -C sub xargs bash s.sh`),
		block(`nice -n 10 env -C sub setsid bash s.sh`),
		block(`xargs nice env -C sub bash s.sh`),
		block(`sudo env -C sub nice env -C deeper xargs bash d.sh`),
		block(`env -C sub nohup env -C deeper setsid bash d.sh`),
		allow(`sudo env -C sub xargs bash ok.sh`),
		allow(`sudo env -C sub nice env -C deeper xargs bash ok.sh`),
	})
}

// TestAnOptionNoTableNamesLeavesTheFolderUnfixed: env, sudo and unshare name
// folders, so an option of theirs the guard does not know leaves the folder
// unfixed.
func TestAnOptionNoTableNamesLeavesTheFolderUnfixed(t *testing.T) {
	r := plainRig(t)
	refused := refusedAs(unfixedPathEntryID)
	r.run(t, []approveCase{
		{`env --no-such-option rm f`, refused},
		{`env -Z rm f`, refused},
		{`env -"$O" sub rm f`, refused},
		{`sudo -s rm f`, refused},
		{`sudo --no-such-option rm f`, refused},
		{`unshare -R /r rm f`, refused},
		{`sudo -s make test`, nil},
		{`env --no-such-option make test`, nil},
		{`sudo -u"$U" tee notes.txt`, nil},
		{`sudo --user="$U" rm f`, nil},
		{`env --ignore-env rm f`, nil},
		{`env --unset=HOME rm f`, nil},
	})
}

// TestEverydayWrappedLinesStayApproved: the lines people write behind a
// wrapper, with relative writes and removals in the tree.
func TestEverydayWrappedLinesStayApproved(t *testing.T) {
	r := plainRig(t)
	var cases []approveCase
	for _, line := range []string{
		`env A=1 B=2 make test`,
		`env -i PATH=/usr/bin:/bin make test`,
		`env A=1 tee notes.txt`,
		`env -u HOME rm -f x.o`,
		`npx prettier --check .`,
		`npx rimraf dist`,
		`npm exec eslint .`,
		`go run ./cmd/x`,
		`sudo -u nobody ls`,
		`sudo -n -E tee notes.txt`,
		`nice -n 10 make test`,
		`nice -10 rm -f x.o`,
		`timeout 30 go test ./...`,
		`timeout -s KILL 30 rm -f x.o`,
		`env -C sub make test`,
		`env -C sub npx prettier --write .`,
		`env -iC sub rm -f x.o`,
	} {
		cases = append(cases, approveCase{line, nil})
	}
	r.run(t, cases)
}

// folderWork is the work counted placing the command at every command word of
// line, the folder reading alone.
func folderWork(t *testing.T, line string) int {
	t.Helper()
	segs, err := tokenize(line)
	if err != nil {
		t.Fatal(err)
	}
	walkSegments(segs)
	dir := t.TempDir()
	rc := newReadCtx(NewFiles(dir))
	st := &shellState{dir: filepath.Clean(dir), dirOK: true}
	n := 0
	workTally = &n
	defer func() { workTally = nil }()
	for _, s := range segs {
		for _, a := range commandSites(s) {
			openedStates(rc, s, st, a.idx)
		}
		commandStates(rc, s, st)
	}
	return n
}

// TestWrapperFoldersStayLinear: the folders wrappers name are settled once for
// a command, not once for each of its words.
func TestWrapperFoldersStayLinear(t *testing.T) {
	if raceEnabled {
		t.Skip("a deterministic count gains nothing under -race; the uninstrumented run asserts it")
	}
	for _, shape := range []struct {
		name  string
		build func(int) string
	}{
		{"a chain of env", func(n int) string {
			return "xargs " + strings.Repeat("env ", n) + "-C sub true; git push --force origin main"
		}},
		{"runners on both sides of a folder", func(n int) string {
			return strings.Repeat("npx ", n/2) + "env -C sub " + strings.Repeat("npx ", n/2) + "true; git push --force origin main"
		}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			small, large := shape.build(64), shape.build(256)
			lo, hi := folderWork(t, small), folderWork(t, large)
			growth := float64(hi) / float64(max(lo, 1))
			t.Logf("%d -> %d bytes of input; %d -> %d units of work; growth %.2fx (bar %.1fx)", len(small), len(large), lo, hi, growth, linearWorkBar)
			if lo == 0 || growth > linearWorkBar || float64(hi)/float64(len(large)) > workPerByteBar {
				t.Errorf("the folder reading of %d bytes did %d units of work, %d of %d bytes: want linear", len(large), hi, lo, len(small))
			}
		})
	}
}

// TestAnUnreadOptionLeavesTheLinesOwnReadingWhole: where a wrapper names no
// folder and only an option no table names leaves it open, what the line's own
// folder lacks is noted as on the line.
func TestAnUnreadOptionLeavesTheLinesOwnReadingWhole(t *testing.T) {
	root, forge := forgeRepo(t, forgeOptedIn)
	segs, err := tokenize(`sudo -s gh pr create --title t --body-file body.md`)
	if err != nil {
		t.Fatal(err)
	}
	walkSegments(segs)
	sigs, _ := forge.readScripts(segs, newReadCtx(NewFiles(root)), nil)
	noted := false
	for _, sig := range sigs {
		noted = noted || strings.Contains(sig.reason, "does not exist")
	}
	if !noted {
		t.Errorf("the body file the line's own folder lacks was not noted: %v", sigs)
	}
}
