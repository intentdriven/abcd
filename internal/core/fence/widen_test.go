package fence

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// paths are the fields of a Launch that name one path each, by name, with how
// each is set.
func paths(l *Launch) map[string]*string {
	m := map[string]*string{"Home": &l.Home, "Folder": &l.Folder, "Temp": &l.Temp, "Dir": &l.Dir, "Checkout": &l.Checkout,
		"MainCheckout": &l.MainCheckout, "BriefDir": &l.BriefDir, "ReceiptDir": &l.ReceiptDir, "GitDir": &l.GitDir, "HooksDir": &l.HooksDir,
		"BundleDir": &l.BundleDir, "Profile": &l.Profile, "StageHome": &l.StageHome, "ConfigDir": &l.ConfigDir, "SignInDir": &l.SignInDir,
		"Abcd": &l.Abcd, "Shell": &l.Shell, "Go.Root": &l.Go.Root, "Go.ModCache": &l.Go.ModCache, "Gate": &l.Gate}
	if len(l.Harness) > 0 {
		m["Harness"] = &l.Harness[0]
	}
	return m
}

// full are launches that between them set every path there is.
func (y *yard) full() []Launch {
	walled, signed := y.lane(), y.lane()
	walled.Profile, walled.StageHome = y.profile, y.stage
	signed.SignInDir, signed.ConfigDir = y.signIn, y.dir(y.run, "config/x")
	return append(y.every(), walled, signed)
}

// TestEveryPathIsJudged: each path of each launch is refused when it is given
// through a link, with a ".." or a "." in it, relative, with a character a
// fence could read as a quote or a pattern, or where nothing is.
func TestEveryPathIsJudged(t *testing.T) {
	y := newYard(t)
	links := y.dir(filepath.Dir(y.home), "links")
	n, all := 0, y.full()
	for i, base := range all {
		for name, field := range paths(&base) {
			if *field == "" {
				continue
			}
			good := *field
			n++
			parent, leaf := filepath.Split(good)
			direct := filepath.Join(links, string(base.Kind)+string(rune('a'+i))+name+"-direct")
			around := direct + "-around"
			y.link(good, direct)
			y.link(filepath.Clean(parent), around)
			// A launch can do without these two, so one that is not there is named
			// and not given (TestTheHooksFolder, TestAModuleCacheThatIsNotThere).
			optional := name == "HooksDir" || name == "Go.ModCache"
			for why, bad := range map[string]string{
				"a link to it":             direct,
				"a link above it":          filepath.Join(around, leaf),
				"a way up":                 parent + "x/../" + leaf,
				"a dot":                    parent + "./" + leaf,
				"a trailing slash":         good + "/",
				"a doubled slash":          parent + "/" + leaf,
				"a relative path":          leaf,
				"a tilde":                  "~/" + leaf,
				"a single quote":           y.dir(filepath.Dir(y.home), "it's"),
				"a double quote":           y.dir(filepath.Dir(y.home), `a"b`),
				"a back quote":             y.dir(filepath.Dir(y.home), "a`b"),
				"a backslash":              y.dir(filepath.Dir(y.home), `a\b`),
				"a newline":                y.dir(filepath.Dir(y.home), "a\nb"),
				"an escape":                y.dir(filepath.Dir(y.home), "a\x1bb"),
				"a text-direction control": y.dir(filepath.Dir(y.home), "a‮b"),
				"a star":                   y.dir(filepath.Dir(y.home), "a*"),
				"a bracket":                y.dir(filepath.Dir(y.home), "a[b]"),
				"a NUL":                    good + "\x00",
				"nothing there":            good + "-absent",
			} {
				if optional && (why == "nothing there" || why == "a way up") {
					continue
				}
				l := all[i]
				l.Harness = slices.Clone(l.Harness)
				*paths(&l)[name] = bad
				if p, err := deriveOn(mac, l); err == nil {
					t.Errorf("%s: %s given as %s (%q) passed: %+v", l.Kind, name, why, bad, p)
				}
			}
		}
	}
	if n < 60 {
		t.Errorf("only %d paths were tried", n)
	}
}

// TestARefusalNamesThePathAndHidesTheHome, with a control character shown by
// its code and not written out.
func TestARefusalNamesThePathAndHidesTheHome(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Dir = y.dir(y.home, "a\x1b[31mb")
	_, err := deriveOn(mac, l)
	if err == nil {
		t.Fatal("it passed")
	}
	if strings.Contains(err.Error(), "\x1b") || strings.Contains(err.Error(), y.home) || !strings.Contains(err.Error(), "31mb") {
		t.Errorf("the refusal reads %q", err)
	}
}

// TestNoStoreIsGivenNorAFolderAroundOne: for every store the policy denies,
// each field that takes a folder of the caller's refuses the store, a folder in
// it, the folder around it and the home itself.
func TestNoStoreIsGivenNorAFolderAroundOne(t *testing.T) {
	y := newYard(t)
	extra := y.dir(y.home, "kept/elsewhere")
	base := y.lane()
	base.Stores = []string{extra}
	stores := slices.DeleteFunc(y.derive(base).ReadDeny, func(s string) bool { return covers([]string{y.tree}, s) })
	if len(stores) < 14 {
		t.Fatalf("only %d stores are denied: %q", len(stores), stores)
	}
	set := map[string]func(*Launch, string){
		"Harness":     func(l *Launch, p string) { l.Harness = append(slices.Clone(l.Harness), p) },
		"Go.Root":     func(l *Launch, p string) { l.Go.Root = p },
		"Go.ModCache": func(l *Launch, p string) { l.Go.ModCache = p },
		"Dir":         func(l *Launch, p string) { l.Dir = p },
		"BriefDir":    func(l *Launch, p string) { l.BriefDir = p },
		"HooksDir":    func(l *Launch, p string) { l.HooksDir = p },
		"Shell":       func(l *Launch, p string) { l.Shell = p },
		"Abcd":        func(l *Launch, p string) { l.Abcd = p },
	}
	for _, s := range stores {
		if _, err := os.Lstat(s); err != nil {
			y.dir(s)
		}
		at := []string{s, filepath.Dir(s), y.home, filepath.Dir(y.home), y.abcd}
		if fi, err := os.Stat(s); err == nil && fi.IsDir() {
			at = append(at, y.dir(s, "in"))
		}
		for name, do := range set {
			for _, p := range at {
				if fi, err := os.Stat(p); name == "HooksDir" && (!covers([]string{y.main}, p) || err != nil || !fi.IsDir()) {
					continue // it is named and not given (TestTheHooksFolder)
				}
				l := base
				do(&l, p)
				if got, err := deriveOn(mac, l); err == nil {
					t.Errorf("%s = %s passed, with %s a store: %q %q", name, p, s, got.Write, got.Read)
				}
			}
		}
	}
	for _, p := range []string{"/Library/Keychains", "/Library", "/Users", "/Volumes", "/private/tmp", "/dev", "/", "/System/Volumes", "/System"} {
		l := y.lane()
		l.Harness = []string{p}
		if _, err := deriveOn(mac, l); err == nil {
			t.Errorf("%s passed as a harness's folder", p)
		}
	}
}

// TestAnInterviewInAFolderAroundAStoreIsRefused: the checkout is read whole, so
// a home folder that is itself a repository cannot hold an interview.
func TestAnInterviewInAFolderAroundAStoreIsRefused(t *testing.T) {
	y := newYard(t)
	l := y.interview()
	l.Dir, l.Checkout, l.MainCheckout = y.home, y.home, y.home
	y.dir(y.home, ".git/objects")
	y.file("", y.home, l.Declared[0])
	y.refuse(l)

	l = y.interview()
	l.Stores = []string{filepath.Join(y.main, "secrets/key")}
	y.refuse(l, "secrets/key")
}

// TestAStoreBehindALinkIsDeniedWhereItLies: a store kept elsewhere through a
// link is denied by both its names, and neither can be given.
func TestAStoreBehindALinkIsDeniedWhereItLies(t *testing.T) {
	y := newYard(t)
	dots := y.dir(y.home, "dotfiles")
	y.link(y.dir(dots, "ssh"), y.home, ".ssh")
	y.link(y.dir(dots, "config"), y.home, ".config")
	p := y.derive(y.lane())
	for _, at := range []string{filepath.Join(y.home, ".ssh"), filepath.Join(dots, "ssh"), filepath.Join(y.home, ".config/gh"), filepath.Join(dots, "config/gh")} {
		if !slices.Contains(p.ReadDeny, at) {
			t.Errorf("%s is not refused by name", at)
		}
	}
	l := y.lane()
	l.Harness = []string{dots}
	y.refuse(l)
	l.Harness = []string{y.dir(dots, "ssh/in")}
	y.refuse(l)
}

// TestAStoreBehindALinkThatLeadsNowhere, as into a disk that is not there, is
// denied by its own name and by its target as far as that resolves, and the
// launch goes on: the store cannot be read while nothing is there, and is
// refused under both names when something is.
func TestAStoreBehindALinkThatLeadsNowhere(t *testing.T) {
	y := newYard(t)
	real := y.dir(y.home, "disks/real")
	y.link(real, y.home, "disks/mine")
	y.link(filepath.Join(y.home, "disks/mine/gone/gnupg"), y.home, ".gnupg")
	y.link("../elsewhere/aws", y.home, "dots/aws")
	y.link("dots/aws", y.home, ".aws")
	y.file("", y.home, "plain")
	y.link(filepath.Join(y.home, "plain/netrc"), y.home, ".netrc")
	y.file("", y.home, ".docker")
	for _, l := range y.every() {
		p := y.derive(l)
		for _, at := range y.below(y.home, ".gnupg", "disks/real/gone/gnupg", ".aws", "elsewhere/aws", ".netrc", "plain/netrc", ".docker/config.json") {
			if !slices.Contains(p.ReadDeny, at) {
				t.Errorf("%s: %s is not refused by name: %q", l.Kind, at, p.ReadDeny)
			}
		}
	}
	l := y.lane()
	l.Harness = []string{real}
	y.refuse(l, "credential store")

	// A target no fence could be given refuses as a store named so does.
	y.remove(filepath.Join(y.home, ".netrc"))
	y.link(filepath.Join(y.home, "it's/netrc"), y.home, ".netrc")
	y.refuse(y.lane(), "quote")
}

// TestAHarnessBesideAStoreIsGiven: a harness that installs itself in ~/.claude
// is given by its own folder, and the folder that holds its sign-in is not.
func TestAHarnessBesideAStoreIsGiven(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Harness = []string{y.dir(y.home, ".claude/local")}
	if p := y.derive(l); !reads(p, filepath.Join(y.home, ".claude/local/claude")) || reads(p, filepath.Join(y.home, ".claude/.credentials.json")) {
		t.Errorf("a harness in ~/.claude: %q", p.Read)
	}
	l.Harness = []string{filepath.Join(y.home, ".claude")}
	y.refuse(l, ".credentials.json")
}

// TestAStoreThatCannotBeJudgedRefusesTheLaunch: a denial is never left out
// without a word.
func TestAStoreThatCannotBeJudgedRefusesTheLaunch(t *testing.T) {
	for why, make := range map[string]func(*yard){
		"a link to itself": func(y *yard) { y.link(filepath.Join(y.home, ".netrc"), y.home, ".netrc") },
		"two links in a ring": func(y *yard) {
			y.link(filepath.Join(y.home, "b"), y.home, ".gnupg")
			y.link(filepath.Join(y.home, ".gnupg"), y.home, "b")
		},
	} {
		t.Run(why, func(t *testing.T) {
			y := newYard(t)
			make(y)
			for _, l := range y.every() {
				y.refuse(l, "leads back to itself")
			}
		})
	}
	t.Run("a link into a folder that cannot be looked in", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root looks in every folder")
		}
		y := newYard(t)
		shut := y.dir(y.home, "shut")
		y.link(filepath.Join(shut, "in/ssh"), y.home, ".ssh")
		if err := os.Chmod(shut, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(shut, 0o700) })
		y.refuse(y.lane(), ".ssh")
	})
	t.Run("a folder that cannot be listed", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root lists every folder")
		}
		y := newYard(t)
		l := y.login()
		dir := filepath.Join(y.abcd, "profiles")
		if err := os.Chmod(dir, 0o300); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		y.refuse(l)
	})
	t.Run("another profile with a quote in its name", func(t *testing.T) {
		y := newYard(t)
		y.dir(y.abcd, "profiles/it's")
		y.refuse(y.login(), "another login's profile")
	})
	t.Run("a store named badly", func(t *testing.T) {
		y := newYard(t)
		for _, s := range []string{"", "x", "~/x", y.home + "/a/../b", y.home + "/it's"} {
			l := y.lane()
			l.Stores = []string{s}
			y.refuse(l)
		}
	})
}

// TestASecondNameForAStoreIsCaught: the same file or folder under another
// spelling is judged by what it is and not by how it is written.
func TestASecondNameForAStoreIsCaught(t *testing.T) {
	y := newYard(t)
	key := y.file("k", y.home, ".netrc")
	twin := filepath.Join(y.home, "tools/twin")
	if err := os.Link(key, twin); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	l := y.lane()
	l.Harness = []string{twin}
	y.refuse(l)
	l.Harness = []string{filepath.Join(y.home, "tools")}
	l.Abcd, l.Shell = "", ""
	y.refuse(l)
}

// TestAnotherSpellingOnAVolumeThatFoldsCase: a path spelled otherwise than it
// is on disk names the same file there, so it is refused and not compared.
func TestAnotherSpellingOnAVolumeThatFoldsCase(t *testing.T) {
	y := newYard(t)
	for name, p := range map[string]string{
		"Dir":     filepath.Join(y.abcd, "WorkTrees", rootSHA, "run-1-lane-1"),
		"Profile": filepath.Join(y.abcd, "profiles/Work"),
		"Harness": filepath.Join(y.home, ".SSH"),
		"Temp":    filepath.Join(y.abcd, "fence/T/abcdefgh/t"),
		"Go.Root": filepath.Join(y.home, "SDK/go"),
	} {
		y.dir(y.home, ".ssh")
		l := y.lane()
		l.Profile, l.StageHome = y.profile, y.stage
		*paths(&l)[name] = p
		y.refuses(name, l)
	}
	if !fsutil.CaseFoldingFS() {
		return
	}
	// The refusal names the part that differs and how it is written on disk.
	l := y.lane()
	l.Go.Root = filepath.Join(y.home, "SDK/go")
	y.refuse(l, `"SDK"`, `"sdk"`)
	// A composed and a decomposed letter are one name there.
	l = y.lane()
	y.dir(y.home, "café")
	l.Go.Root = filepath.Join(y.home, "café")
	y.refuse(l)
}

// TestAFolderOfAnotherShapeIsRefused: every folder below abcd's home is the
// launch's own by its place, and no folder around or beside it is.
func TestAFolderOfAnotherShapeIsRefused(t *testing.T) {
	y := newYard(t)
	for _, c := range []struct {
		why, field string
		l          Launch
		p          string
	}{
		{"every lane's worktree", "Dir", y.lane(), filepath.Join(y.abcd, "worktrees", rootSHA)},
		{"the store of worktrees", "Dir", y.lane(), filepath.Join(y.abcd, "worktrees")},
		{"a folder in the worktree", "Dir", y.lane(), y.dir(y.tree, "internal")},
		{"the main checkout", "Dir", y.lane(), y.main},
		{"the folder around the main checkout", "Dir", y.lane(), y.home},
		{"the main git directory", "Dir", y.lane(), filepath.Join(y.main, ".git")},
		{"the run's folder for briefs", "BriefDir", y.lane(), filepath.Dir(y.laneDir)},
		{"every run's folder", "ReceiptDir", y.lane(), filepath.Join(y.main, ".abcd/.work.local/run")},
		{"the local tier", "ReceiptDir", y.lane(), filepath.Join(y.main, ".abcd/.work.local")},
		{"a folder of the checkout", "ReceiptDir", y.lane(), filepath.Join(y.main, ".githooks")},
		{"the temp's parent", "Temp", y.lane(), filepath.Dir(y.temp)},
		{"the temp's sibling", "Temp", y.lane(), y.dir(y.abcd, "fence/t/abcdefgh/s")},
		{"every temp", "Temp", y.lane(), filepath.Join(y.abcd, "fence/t")},
		{"the system's temp", "Temp", y.lane(), filepath.Dir(y.home)},
		{"the fence folder", "Folder", y.lane(), filepath.Join(y.abcd, "fence")},
		{"a folder of checks for a lane", "Folder", y.lane(), y.check},
		{"a run's folder for an interview", "Folder", y.interview(), y.run},
		{"a folder outside abcd's home", "Folder", y.interview(), y.dir(y.home, "folder")},
		{"the main git directory as its own", "GitDir", y.lane(), filepath.Join(y.main, ".git")},
		{"another run's git directory", "GitDir", y.lane(), y.dir(y.abcd, "fence", rootSHA, "run-2/git/r1/.git")},
		{"the folder around the git directory", "GitDir", y.lane(), filepath.Dir(y.gitDir)},
		{"another launch's bundle folder", "BundleDir", y.bringBack(), y.dir(y.run, "git/r2/out")},
		{"the folder around the bundle", "BundleDir", y.bringBack(), filepath.Dir(y.out)},
		{"the folder its settings are in", "ConfigDir", y.lane(), y.run},
		{"its configuration where a turn may write", "ConfigDir", y.interview(), y.dir(y.check, "turn/config")},
		{"a project as a judge's directory", "Dir", y.alone(Judge), y.main},
		{"a turn's folder that holds the settings", "BriefDir", y.interview(), y.check},
		{"another turn's folder", "BriefDir", y.interview(), y.dir(y.abcd, "fence/checks/c2/turn")},
		{"a gate folder elsewhere in abcd's home", "Gate", y.lane(), y.gate("elsewhere/abcd-gate-1")},
		{"a folder of fence/gate abcd did not name", "Gate", y.lane(), y.gate("fence/gate/other")},
	} {
		*paths(&c.l)[c.field] = c.p
		if c.l.Kind == Judge || (c.l.Kind == Interview && c.field == "BriefDir") {
			c.l.BriefDir, c.l.ReceiptDir = c.p, c.p
		}
		y.refuses(c.why, c.l)
	}
}

// gate is a folder laid out as a gate folder is, at rel below abcd's home.
func (y *yard) gate(rel string) string {
	at := y.dir(y.abcd, rel)
	y.dir(at, GateAsk)
	y.dir(at, GateAnswer)
	return at
}

// TestTheRepositoryItselfIsNoWorktree: a lane writes its own worktree, so the
// checkout it works for and the main git directory are refused as one, each for
// that reason and not for what else is wrong with them.
func TestTheRepositoryItselfIsNoWorktree(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Dir = y.main
	y.refuses("the main checkout", l, "git directory in it")
	l.Dir = y.dir(y.main, ".git/modules/x")
	y.file("gitdir: "+filepath.Join(y.gitDir, "worktrees/run-1-lane-1"), l.Dir, ".git")
	y.refuses("a worktree in the main git directory", l, "the main checkout's git directory")

	y.dir(y.gitDir, "worktrees/run-1-lane-2")
	l = y.lane()
	l.Dir, l.Checkout, l.BriefDir, l.ReceiptDir = y.other, y.other, "", ""
	y.refuses("the run's checkout, a linked worktree", l, "is the checkout")
}

// TestNoGrantHoldsTheSettingsFolder: the shapes above already keep every grant
// off it, so this holds the last check itself, for the grants of later steps.
func TestNoGrantHoldsTheSettingsFolder(t *testing.T) {
	y := newYard(t)
	for _, at := range []string{y.run, filepath.Dir(y.run)} {
		d := &deriver{l: Launch{Home: y.home, Folder: y.run}, looked: map[string]looked{}, given: []grant{{what: "a grant", path: at}}}
		if d.settle(); d.err == nil {
			t.Errorf("a grant of %s was let stand", at)
		}
	}
}

// TestAWorktreeOfAnotherRepository: what a worktree's .git file and the
// checkout's say must be the repository the launch belongs to.
func TestAWorktreeOfAnotherRepository(t *testing.T) {
	y := newYard(t)
	elsewhere := y.dir(y.home, "other-project")
	y.dir(elsewhere, ".git/worktrees/run-1-lane-1")
	git := filepath.Join(y.tree, ".git")
	good := "gitdir: " + filepath.Join(y.gitDir, "worktrees/run-1-lane-1")
	for why, body := range map[string]string{
		"another repository's": "gitdir: " + filepath.Join(elsewhere, ".git/worktrees/run-1-lane-1"),
		"another lane's":       "gitdir: " + filepath.Join(y.gitDir, "worktrees/run-1-lane-2"),
		"no pointer":           "hello",
		"two lines":            good + "\ngitdir: x",
		"empty":                "",
		"too long":             "gitdir: /" + strings.Repeat("a/", 1<<15),
	} {
		y.file(body, git)
		y.refuses(why, y.lane())
	}
	y.remove(git)
	y.link(y.file(good, y.home, "pointer"), git)
	y.refuse(y.lane())
	y.remove(git)
	y.refuse(y.lane())

	y.file(good, git)
	y.derive(y.lane())
	l := y.lane()
	l.MainCheckout = elsewhere
	y.refuse(l)

	// Before abcd points the worktree at the launch's own git directory it
	// names the main one, and the run's checkout may be a worktree itself.
	y.dir(y.main, ".git/worktrees/run-1-lane-1")
	y.file("gitdir: "+filepath.Join(y.main, ".git/worktrees/run-1-lane-1"), git)
	y.derive(y.lane())
	l = y.lane()
	l.Checkout = y.other
	l.BriefDir = y.dir(y.other, ".abcd/.work.local/run/run-1/lane-1")
	l.ReceiptDir = l.BriefDir
	p := y.derive(l)
	for _, at := range []string{y.main, y.other, y.tree} {
		if list := filepath.Join(at, ".abcd/.work.local/private-names.txt"); !slices.Contains(p.ReadDeny, list) {
			t.Errorf("%s is not refused by name", list)
		}
	}
}

// TestTheWorktreesOwnPrivateList is refused there or not, and a link an earlier
// launch left on the way to it refuses the next one.
func TestTheWorktreesOwnPrivateList(t *testing.T) {
	y := newYard(t)
	list := filepath.Join(y.tree, ".abcd/.work.local/private-names.txt")
	check := func() {
		t.Helper()
		if p := y.derive(y.lane()); !slices.Contains(p.WriteDeny, list) || !slices.Contains(p.ReadDeny, list) {
			t.Errorf("the worktree's list is not refused: %q %q", p.WriteDeny, p.ReadDeny)
		}
	}
	check()
	y.file("name", list)
	check()
	y.remove(list)
	y.link(y.file("decoy", y.tree, "decoy"), list)
	y.refuse(y.lane())
	y.remove(filepath.Join(y.tree, ".abcd"))
	y.link(y.dir(y.tree, "elsewhere"), y.tree, ".abcd")
	y.refuse(y.lane())
}

// TestADeniedWriteBehindALinkRefuses: a fence compares where a path leads, so a
// denial whose name is a link would guard the link and not the file.
func TestADeniedWriteBehindALinkRefuses(t *testing.T) {
	y := newYard(t)
	walled := y.lane()
	walled.Profile, walled.StageHome = y.profile, y.stage
	for _, at := range y.derive(walled).WriteDeny {
		if fi, err := os.Lstat(at); err == nil && !fi.IsDir() {
			continue // the worktree's .git file (TestAWorktreeOfAnotherRepository)
		}
		y.remove(at)
		y.link(y.dir(y.tree, "decoy"), at)
		y.refuses(filepath.Base(at), walled, "link")
		y.remove(at)
	}
}

// TestDeclaredPathsStayRecords: an interview's declared path is a record file
// of its checkout, however it is written.
func TestDeclaredPathsStayRecords(t *testing.T) {
	y := newYard(t)
	y.file("", y.main, "README.md")
	y.file("", y.main, ".githooks/pre-commit")
	y.file("", y.main, ".git/config")
	y.file("", y.main, ".abcd/config.json")
	y.link(filepath.Join(y.main, "README.md"), y.main, ".abcd/development/link.md")
	y.file("", y.main, ".abcd/development/it's.md")
	for _, d := range []string{"", ".", "..", "/etc/passwd", "../x", ".abcd/development/../config.json", ".abcd/development", ".abcd/development/intents",
		".abcd/development/", ".abcd", "README.md", ".githooks/pre-commit", ".git/config", ".GIT/config", ".abcd/config.json",
		".abcd/.work.local/private-names.txt", ".abcd/development/link.md", ".abcd/development/it's.md", ".abcd/development/absent.md",
		".abcd/Development/intents/planned/itd-1-a.md", filepath.Join(y.main, ".abcd/development/intents/planned/itd-1-a.md")} {
		l := y.interview()
		l.Declared = []string{d}
		y.refuses(d, l)
	}
	l := y.interview()
	if err := os.Link(filepath.Join(y.abcd, "config.json"), filepath.Join(y.main, ".abcd/development/twin.md")); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	l.Declared = []string{".abcd/development/twin.md"}
	y.refuse(l, "more than one name")
}

// TestNoProgramLiesWhereTheLaunchMayWrite, or an agent could change what runs
// it or judges it.
func TestNoProgramLiesWhereTheLaunchMayWrite(t *testing.T) {
	y := newYard(t)
	in := y.file("", y.tree, "bin/abcd")
	for name, do := range map[string]func(*Launch){
		"abcd":             func(l *Launch) { l.Abcd = in },
		"the harness":      func(l *Launch) { l.Harness = []string{in} },
		"the shell":        func(l *Launch) { l.Shell = in },
		"the toolchain":    func(l *Launch) { l.Go.Root = filepath.Dir(in) },
		"the module cache": func(l *Launch) { l.Go.ModCache = filepath.Dir(in) },
		"in the profile": func(l *Launch) {
			l.Profile, l.StageHome, l.Harness = y.profile, y.stage, []string{y.file("", y.profile, "claude")}
		},
		"abcd as a folder":          func(l *Launch) { l.Abcd = filepath.Join(y.home, "tools/harness") },
		"a harness in abcd's home":  func(l *Launch) { l.Harness = []string{y.dir(y.abcd, "agents")} },
		"abcd's own settings file":  func(l *Launch) { l.Abcd = filepath.Join(y.abcd, "config.json") },
		"a shell that cannot start": func(l *Launch) { l.Shell = filepath.Join(y.home, "plain") },
	} {
		if err := os.WriteFile(filepath.Join(y.home, "plain"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(y.abcd, "config.json"), 0o600); err != nil {
			t.Fatal(err)
		}
		l := y.lane()
		do(&l)
		y.refuses(name, l)
	}
	// A drive runs a copy of abcd that lies in abcd's home.
	l := y.lane()
	l.Abcd = y.file("", y.abcd, "run/drive-bin/abcd-1")
	if p := y.derive(l); !slices.Contains(p.Read, l.Abcd) || reads(p, filepath.Join(y.abcd, "run/drive-bin/abcd-2")) {
		t.Errorf("a drive's copy of abcd: %q", p.Read)
	}
}

// TestAFolderOthersCanReachIsNotTheLaunchsOwn: the folders abcd makes for one
// launch are this account's alone.
func TestAFolderOthersCanReachIsNotTheLaunchsOwn(t *testing.T) {
	y := newYard(t)
	j := y.alone(Judge)
	for _, c := range []struct {
		l   Launch
		dir string
	}{{y.lane(), y.temp}, {j, j.Dir}, {y.interview(), y.check}, {y.bringBack(), y.out}, {y.lane(), y.gitDir}} {
		if err := os.Chmod(c.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		y.refuse(c.l)
		if err := os.Chmod(c.dir, 0o700); err != nil {
			t.Fatal(err)
		}
		y.derive(c.l)
	}
}

// TestTheHooksFolder is read where it lies in the main checkout, and named as
// left out where it lies elsewhere.
func TestTheHooksFolder(t *testing.T) {
	y := newYard(t)
	outside := y.dir(y.home, "hooks")
	l := y.lane()
	l.HooksDir = outside
	p := y.derive(l)
	if reads(p, outside) || len(p.LeftOut) != 1 || !strings.Contains(p.LeftOut[0], "hooks") {
		t.Errorf("a hooks folder outside the repository: reads %v, left out %q", reads(p, outside), p.LeftOut)
	}
	for _, at := range []string{y.main, filepath.Join(y.main, ".abcd"), filepath.Join(y.main, ".abcd/.work.local"), y.laneDir} {
		l.HooksDir = at
		y.refuse(l)
	}
	l.HooksDir = y.dir(y.tree, ".githooks")
	if p := y.derive(l); len(p.LeftOut) != 0 {
		t.Errorf("the worktree's own hooks folder is left out: %q", p.LeftOut)
	}
	// A path git reads as no hooks: switched off, not installed yet, or a link
	// to nothing.
	y.link(filepath.Join(y.main, "gone"), y.main, "dangling")
	l.HooksDir = ""
	none := y.derive(l).Read
	for _, at := range []string{os.DevNull, filepath.Join(y.tree, ".husky/_"), filepath.Join(y.main, "absent"), filepath.Join(y.main, "dangling"), y.file("", y.main, "plain")} {
		l.HooksDir = at
		p := y.derive(l)
		if !slices.Equal(p.Read, none) || len(p.LeftOut) != 1 || !strings.Contains(p.LeftOut[0], "hooks folder") {
			t.Errorf("%s: read %q, left out %q", at, p.Read, p.LeftOut)
		}
	}
	// One that is there is still refused through a link, and where no path can
	// be told from the words.
	l.HooksDir = y.link(filepath.Join(y.main, ".githooks"), y.main, "hooklink")
	y.refuse(l, "link")
	l.HooksDir = ".githooks"
	y.refuse(l, "absolute")
}

// TestAModuleCacheThatIsNotThere, as before a person's first build, is named and
// not given. A toolchain that is not there refuses.
func TestAModuleCacheThatIsNotThere(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Go.ModCache = filepath.Join(y.home, "go/pkg/absent")
	if p := y.derive(l); slices.Contains(p.Read, l.Go.ModCache) || len(p.LeftOut) != 1 || !strings.Contains(p.LeftOut[0], "module cache") {
		t.Errorf("read %q, left out %q", p.Read, p.LeftOut)
	}
	l.Go.ModCache = y.file("", y.home, "go/pkg/file")
	y.refuse(l, "is not a folder")
	l = y.lane()
	l.Go.Root = filepath.Join(y.home, "sdk/absent")
	y.refuse(l, "toolchain")
}
