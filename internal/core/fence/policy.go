package fence

import (
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// Policy is what one launch may do, and everything it does not name is refused.
// Each path is absolute, literal and never a pattern, and stands for itself and
// everything beneath it. A path on a deny list is refused whatever allows it.
type Policy struct {
	// Write are the paths the launch may write. It may read them too.
	Write []string
	// WriteDeny are the paths it may not write, there or not. A folder around
	// one may not be moved away either, or another put in its place.
	WriteDeny []string
	// Read are the paths it may read beside those it may write. Where a path of
	// the system's is a link, it stands for the link, so a program can follow
	// it, and for nothing the link leads to.
	Read []string
	// ReadDeny are the paths it may not read, there or not.
	ReadDeny []string
	// RunsTests says the launch may listen on this computer's ports and connect
	// to them, but to none that something listens on or has bound when the
	// fence goes up, in the protocol it is held in, and it may listen on none
	// of ListenDeny. Without it the launch opens no port of its own.
	RunsTests  bool
	ListenDeny []int
	// OwnProcessesOnly says the launch may look into its own processes and no
	// other: not at their arguments, their environment or their open files.
	OwnProcessesOnly bool
	// Hosts are the hosts it may reach: a name or an address with an optional
	// port, or "*." before a name for every host below it.
	Hosts []string
	// LeftOut names what the launch was described with and is not given
	// without being refused for it: a host pattern too broad to allow, a hooks
	// folder outside the repository, or a folder that is not there.
	LeftOut []string
	// Folder and Temp are the launch's own, as Launch gives them. The fence
	// keeps its settings in Folder, which is on no list above.
	Folder, Temp string
}

// machine is the system a policy is for.
type machine struct{ os, arch string }

// Derive is the policy of one launch on this machine, or the reason it has
// none. It reads no settings file, no environment variable and no process's
// home, so nothing but the Launch and what lies on disk at its paths decides.
//
// It refuses what it cannot judge and drops no denial: a path that is missing,
// that goes through a link, that is spelled otherwise than on disk or that
// holds a quote, a pattern or a control character; a folder that is not where
// abcd keeps that launch's own; a credential store, or a folder in or around
// one; a store that cannot be resolved. It makes and changes nothing.
func Derive(l Launch) (Policy, error) {
	return deriveOn(machine{os: runtime.GOOS, arch: runtime.GOARCH}, l)
}

func deriveOn(m machine, l Launch) (Policy, error) {
	d := &deriver{l: l, fold: m.os == "darwin" || fsutil.CaseFoldingFS(), listed: map[string][]string{}, looked: map[string]looked{}}
	system := systemReads(m)
	if system == nil {
		return Policy{}, errors.New("fence: no list of the folders a launch may read is written for " + m.os)
	}
	d.read = append(d.read, system...)
	d.fits()
	d.own()
	d.gate()
	switch l.Kind {
	case Lane:
		d.lane()
	case Judge, WallProof, LimitProbe:
		d.alone()
	case Interview:
		d.interview()
	case BringBack:
		d.bringBack()
	}
	d.stores(m)
	d.login()
	d.programs()
	d.hosts()
	d.settle()
	if d.err != nil {
		return Policy{}, d.err
	}
	p := Policy{
		Write: list(d.write), WriteDeny: list(d.writeDeny), Read: list(d.read), ReadDeny: list(d.readDeny),
		RunsTests: l.RunsTests, OwnProcessesOnly: true,
		Hosts: list(d.host), LeftOut: list(d.leftOut), Folder: l.Folder, Temp: l.Temp,
	}
	if l.RunsTests {
		p.ListenDeny = slices.Clone(shippedPorts)
	}
	return p, nil
}

// CheckPolicy is what a fence is checked with on this machine, so that the
// check's trial judges what a launch gets: the reads Derive gives every launch,
// the credential stores it refuses every launch with stores among them, hosts,
// and where tests run the ports it keeps shut. home is the person's. The trial
// adds its own folders.
func CheckPolicy(home string, stores, hosts []string, runsTests bool) (Policy, error) {
	m := machine{os: runtime.GOOS, arch: runtime.GOARCH}
	d := &deriver{l: Launch{Home: home, Stores: stores}, abcd: abcdhome.Path(home),
		fold: m.os == "darwin" || fsutil.CaseFoldingFS(), listed: map[string][]string{}, looked: map[string]looked{}}
	system := systemReads(m)
	if system == nil {
		return Policy{}, errors.New("fence: no list of the folders a launch may read is written for " + m.os)
	}
	d.read = append(d.read, system...)
	d.stores(m)
	if d.err != nil {
		return Policy{}, d.err
	}
	p := Policy{Read: list(d.read), ReadDeny: list(d.readDeny), Hosts: list(hosts), RunsTests: runsTests, OwnProcessesOnly: true}
	if runsTests {
		p.ListenDeny = slices.Clone(shippedPorts)
	}
	return p, nil
}

// list is in in one order, each entry once.
func list(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}

// deriver builds one policy. The first thing it cannot accept is kept in err,
// after which every step does nothing, and no policy is given.
type deriver struct {
	l    Launch
	abcd string // abcd's home
	fold bool   // names are compared as a volume that folds case does
	err  error

	write, writeDeny, read, readDeny, host, leftOut []string

	given  []grant
	kept   []store
	listed map[string][]string
	looked map[string]looked
}

// looked is what one path was found to be.
type looked struct {
	fi  fs.FileInfo
	err error
}

// grant is a path of the caller's that the policy allows. A fixed one decides
// what the launch runs, so it may not lie where the launch writes.
type grant struct {
	what, path   string
	write, fixed bool
}

// store is a path that no grant may hold, be or lie in, but for the folder in,
// which is allowed to hold it and denies it inside.
type store struct{ what, path, in string }

// fits refuses a kind that is not one, a field the kind needs and lacks, and a
// field it has no use for.
func (d *deriver) fits() {
	l := d.l
	agents := []Kind{Lane, Judge, Interview, WallProof, LimitProbe}
	started := append(slices.Clone(agents), LoginStatus)
	every := append(slices.Clone(started), BringBack)
	inRepo := []Kind{Lane, Interview, BringBack}
	opencode := []Kind{Lane, Judge, Interview, LimitProbe}
	if !slices.Contains(every, l.Kind) {
		d.fail("the kind of launch is not one abcd knows")
		return
	}
	for _, f := range []struct {
		what       string
		set        bool
		need, also []Kind
	}{
		{"a home directory", l.Home != "", every, nil},
		{"a folder for abcd's own files", l.Folder != "", every, nil},
		{"a temporary folder", l.Temp != "", every, nil},
		{"tests to run", l.RunsTests, nil, []Kind{Lane}},
		{"a working directory", l.Dir != "", agents, nil},
		{"a checkout", l.Checkout != "", inRepo, agents},
		{"a main checkout", l.MainCheckout != "", inRepo, agents},
		{"a brief's folder", l.BriefDir != "", []Kind{Judge, Interview, WallProof, LimitProbe}, []Kind{Lane}},
		{"a receipt's folder", l.ReceiptDir != "", []Kind{Judge, Interview, WallProof, LimitProbe}, []Kind{Lane}},
		{"declared records", len(l.Declared) > 0, nil, []Kind{Interview}},
		{"a git directory of its own", l.GitDir != "", []Kind{Lane, BringBack}, nil},
		{"a hooks folder", l.HooksDir != "", nil, []Kind{Lane}},
		{"a bundle's folder", l.BundleDir != "", []Kind{BringBack}, nil},
		{"a gate folder", l.Gate != "", nil, agents},
		{"a profile directory", l.Profile != "", []Kind{LoginStatus}, agents},
		{"a stage's home", l.StageHome != "", nil, agents},
		{"a configuration folder", l.ConfigDir != "", nil, opencode},
		{"a provider's sign-in folder", l.SignInDir != "", nil, opencode},
		{"abcd's executable", l.Abcd != "", agents, nil},
		{"a harness", len(l.Harness) > 0, started, nil},
		{"a shell", l.Shell != "", started, nil},
		{"a Go toolchain", l.Go != Go{}, nil, []Kind{Lane}},
		{"a model endpoint", l.Endpoint != "", started, nil},
		{"added hosts", len(l.Hosts) > 0, nil, started},
	} {
		switch {
		case !f.set && slices.Contains(f.need, l.Kind):
			d.fail("it is given no %s", strings.TrimPrefix(strings.TrimPrefix(f.what, "a "), "added "))
		case f.set && !slices.Contains(f.need, l.Kind) && !slices.Contains(f.also, l.Kind):
			d.fail("it is given %s, which this kind of launch has no use for", f.what)
		}
	}
	for _, p := range []struct {
		both string
		a, b bool
	}{
		{"a checkout and a main checkout", l.Checkout != "", l.MainCheckout != ""},
		{"a brief's folder and a receipt's", l.BriefDir != "", l.ReceiptDir != ""},
		{"a profile directory and a stage's home", l.Profile != "" && l.Kind != LoginStatus, l.StageHome != ""},
	} {
		if p.a != p.b {
			d.fail("it is given one of %s and not the other", p.both)
		}
	}
	if l.Profile != "" && (l.ConfigDir != "" || l.SignInDir != "") {
		d.fail("it is given a drive's profile and another harness's configuration or sign-in, and runs on one login")
	}
}

// own judges the home and the two folders every launch has.
func (d *deriver) own() {
	d.folder("the home directory", d.l.Home)
	if d.err != nil {
		return
	}
	d.abcd = abcdhome.Path(d.l.Home)
	p := d.below(d.l.Folder)
	ofRun := len(p) == 3 && p[0] == fences && rootCommit(p[1])
	ofNone := len(p) == 3 && p[0] == fences && p[1] == checks
	switch d.l.Kind {
	case Lane, BringBack:
		ofNone = false
	case Interview, LoginStatus, WallProof:
		ofRun = false
	}
	if !ofRun && !ofNone {
		d.refuse("the folder for abcd's own files", d.l.Folder, "is not where abcd keeps one for this kind of launch")
	}
	d.private("the folder for abcd's own files", d.l.Folder)
	if p := d.below(d.l.Temp); len(p) != 4 || p[0] != fences || p[1] != temps || p[3] != temps {
		d.refuse("the temporary folder", d.l.Temp, "is not where abcd makes one")
	}
	d.private("the temporary folder", d.l.Temp)
	d.allow(grant{what: "the temporary folder", path: d.l.Temp, write: true}, true)
}

// lane gives a role its worktree, its brief's and receipt's folders and what a
// commit writes in the git directory of its own.
func (d *deriver) lane() {
	l := d.l
	d.repository()
	stored := d.tree()
	d.allow(grant{what: "the worktree", path: l.Dir, write: true}, stored)

	for _, f := range []struct{ what, path string }{{"the brief's folder", l.BriefDir}, {"the receipt's folder", l.ReceiptDir}} {
		if f.path == "" {
			continue
		}
		// A run's own state lies a level up, and every other run's beside it.
		if p := under(filepath.Join(l.Checkout, localTier), f.path); len(p) < 3 || p[0] != "run" {
			d.refuse(f.what, f.path, "is not a lane's folder in a run of the checkout")
		}
		d.folder(f.what, f.path)
		d.allow(grant{what: f.what, path: f.path, write: true}, d.below(l.Checkout) != nil)
	}

	git := filepath.Join(l.Dir, ".git")
	fi := d.walk("the worktree's .git", git, false)
	if d.err != nil {
		return
	}
	if fi.IsDir() {
		d.refuse("the worktree", l.Dir, "has a git directory in it, and a lane's worktree is a linked one")
		return
	}
	d.writeDeny = append(d.writeDeny, git)
	d.commits(git)
	d.hooks()

	// An earlier launch could write the worktree, so a link on the way to its
	// private list is refused and not followed.
	list := filepath.Join(l.Dir, privateList)
	d.walk("the worktree's list of private names", list, true)
	d.writeDeny, d.readDeny = append(d.writeDeny, list), append(d.readDeny, list)
}

// commits gives the parts of the launch's own git directory that a commit in
// the worktree whose .git file is git writes, and the two directories to read.
func (d *deriver) commits(git string) {
	name := d.pointer(git, filepath.Join(d.l.GitDir, "worktrees"), filepath.Join(d.l.MainCheckout, ".git", "worktrees"))
	d.gitDirs()
	if d.err != nil {
		return
	}
	for _, p := range []string{"objects", "worktrees/" + name, "refs/heads/build", "logs/refs/heads/build"} {
		at := filepath.Join(d.l.GitDir, p)
		d.folder("the git directory's "+p, at)
		d.allow(grant{what: "the git directory's " + p, path: at, write: true}, true)
	}
	d.keepGit(d.l.GitDir)
	d.keepGit(filepath.Join(d.l.GitDir, "worktrees", name))
}

// keepGit refuses writes to every name in a git directory that could redirect
// the git that reads it next, or have it run something.
func (d *deriver) keepGit(dir string) {
	for _, n := range gitRedirects {
		d.writeDeny = append(d.writeDeny, filepath.Join(dir, n))
	}
}

// gitDirs judges the launch's own git directory and gives it and the main
// checkout's to read: the first finds its older objects in the second.
func (d *deriver) gitDirs() {
	p := under(d.l.Folder, d.l.GitDir)
	if len(p) != 3 || p[0] != "git" || p[2] != ".git" {
		d.refuse("the git directory", d.l.GitDir, "is not where abcd makes one for a launch")
	}
	d.private("the git directory", d.l.GitDir)
	d.allow(grant{what: "the git directory", path: d.l.GitDir}, true)
	d.allow(grant{what: "the main checkout's git directory", path: filepath.Join(d.l.MainCheckout, ".git")}, false)
}

// hooks gives the folder core.hooksPath names to read where it lies in the main
// checkout, and names it as left out where it lies outside the repository.
func (d *deriver) hooks() {
	l := d.l
	if l.HooksDir == "" || d.absent("the hooks folder", l.HooksDir, true) {
		return
	}
	d.folder("the hooks folder", l.HooksDir)
	switch {
	case d.err != nil || within(l.Dir, l.HooksDir) || within(filepath.Join(l.MainCheckout, ".git"), l.HooksDir):
	case !within(l.MainCheckout, l.HooksDir):
		d.leftOut = append(d.leftOut, "the hooks folder "+d.show(l.HooksDir)+", which lies outside the repository")
	case d.overlap(l.HooksDir, filepath.Join(l.MainCheckout, localTier)):
		d.refuse("the hooks folder", l.HooksDir, "is in or around the checkout's local tier")
	default:
		d.allow(grant{what: "the hooks folder", path: l.HooksDir}, false)
	}
}

// alone gives a launch the one directory abcd made for it.
func (d *deriver) alone() {
	l := d.l
	if l.Dir != l.BriefDir || l.Dir != l.ReceiptDir {
		d.fail("its working directory, its brief's folder and its receipt's are not the one directory abcd makes for it")
	}
	if l.Checkout != "" {
		d.repository()
	}
	d.private("the working directory", l.Dir)
	git := filepath.Join(l.Dir, ".git")
	fi := d.walk("the working directory's .git", git, true)
	if l.Kind == WallProof {
		// abcd makes this one a repository, for the approver to judge against.
		if fi != nil && !fi.IsDir() {
			d.refuse("the working directory", l.Dir, "holds a .git that is not the repository abcd makes there")
		}
		d.keepGit(git)
	} else if fi != nil {
		d.refuse("the working directory", l.Dir, "holds a repository, and the one abcd makes for this launch holds none")
	}
	if p := d.below(l.Dir); len(p) != 4 || p[0] != fences || p[1] != works || p[3] != works {
		d.refuse("the working directory", l.Dir, "is not one abcd makes for this launch")
	}
	d.allow(grant{what: "the working directory", path: l.Dir, write: true}, true)
}

// interview gives one turn its folder and its declared records to write and the
// checkout to read, whose local tier is refused whole (dcn-2612160541544021).
func (d *deriver) interview() {
	l := d.l
	if l.Dir != l.Checkout {
		d.fail("an interview runs in the checkout itself, and its working directory is another")
	}
	d.repository()
	d.allow(grant{what: "the checkout", path: l.Dir}, d.worktree(l.Dir))
	if turn := filepath.Join(l.Folder, "turn"); l.BriefDir != turn || l.ReceiptDir != turn {
		d.refuse("the turn's folder", l.BriefDir, "is not turn/ in the launch's own folder")
	}
	d.folder("the turn's folder", l.BriefDir)
	d.allow(grant{what: "the turn's folder", path: l.BriefDir, write: true}, true)
	for _, r := range l.Declared {
		if !fsutil.ValidRelPath(r) || !strings.HasPrefix(r, records) {
			d.refuse("the declared record", r, "is not one below "+records)
			return
		}
		at := filepath.Join(l.Dir, filepath.FromSlash(r))
		if fi := d.walk("the declared record", at, false); fi != nil && !fi.Mode().IsRegular() {
			d.refuse("the declared record", at, "is not a file")
		} else if fi != nil && !oneName(fi) {
			d.refuse("the declared record", at, "has more than one name, so a write to it would change a file elsewhere")
		}
		d.allow(grant{what: "the declared record", path: at, write: true}, d.below(l.Dir) != nil)
	}
	d.keep("the checkout's local tier", filepath.Join(l.Dir, localTier), l.Dir)
}

// bringBack gives abcd's own command the two git directories to read and the
// one fresh folder to write (dcn-2612160516257338).
func (d *deriver) bringBack() {
	d.repository()
	d.gitDirs()
	if d.l.BundleDir != filepath.Join(filepath.Dir(d.l.GitDir), "out") {
		d.refuse("the bundle's folder", d.l.BundleDir, "is not the one beside the git directory")
	}
	d.private("the bundle's folder", d.l.BundleDir)
	d.allow(grant{what: "the bundle's folder", path: d.l.BundleDir, write: true}, true)
}

// stores puts every credential store and private list on the denied reads.
func (d *deriver) stores(m machine) {
	l := d.l
	for _, s := range homeStores {
		d.keep("the credential store", filepath.Join(l.Home, s), "")
	}
	if m.os == "darwin" {
		d.keep("the login keychain", filepath.Join(l.Home, keychains), "")
	}
	if d.err != nil {
		return
	}
	d.keep("abcd's credential file", filepath.Join(d.abcd, credential.StoreFileName), "")
	for _, s := range l.Stores {
		d.keep("the credential store", s, "")
	}
	for _, c := range []string{l.Checkout, l.MainCheckout} {
		if c == "" {
			continue
		}
		in := ""
		if l.Kind == Interview && c == l.Dir {
			in = c
		}
		d.keep("a checkout's list of private names", filepath.Join(c, privateList), in)
	}
	d.keepOthers("another login's profile", filepath.Join(d.abcd, profiles), l.Profile)
	stage := ""
	if l.StageHome != "" {
		stage = filepath.Dir(l.StageHome)
	}
	d.keepOthers("another stage's home", filepath.Join(d.abcd, stageHomes), stage)
	d.keepOthers("another provider's sign-in", filepath.Join(d.abcd, providerKeys), l.SignInDir)
}

// login gives the launch the one login it runs on: a drive's profile with the
// home its stage's shell has, or one provider's sign-in folder.
func (d *deriver) login() {
	l := d.l
	if d.err != nil {
		return
	}
	if l.Profile != "" {
		p := d.below(l.Profile)
		if len(p) != 2 || p[0] != profiles {
			d.refuse("the profile directory", l.Profile, "is not one profile's")
			return
		}
		d.folder("the profile directory", l.Profile)
		d.allow(grant{what: "the profile directory", path: l.Profile, write: true}, true)
		for _, n := range profileHeld {
			d.writeDeny = append(d.writeDeny, filepath.Join(l.Profile, n))
		}
		if l.StageHome != "" {
			if h := d.below(l.StageHome); len(h) != 4 || h[0] != stageHomes || h[1] != p[1] || h[3] != "home" {
				d.refuse("the stage's home", l.StageHome, "is not one of the profile's")
			}
			d.folder("the stage's home", l.StageHome)
			d.allow(grant{what: "the stage's home", path: l.StageHome, write: true}, true)
			d.writeDeny = append(d.writeDeny, filepath.Join(l.StageHome, ".gitconfig"))
			for _, n := range stageReads {
				at := filepath.Join(filepath.Dir(l.StageHome), n)
				d.walk("the stage's "+n, at, true)
				d.read = append(d.read, at)
			}
		}
	}
	if l.SignInDir != "" {
		if p := d.below(l.SignInDir); len(p) != 2 || p[0] != providerKeys {
			d.refuse("the sign-in folder", l.SignInDir, "is not one provider's")
		}
		d.folder("the sign-in folder", l.SignInDir)
		d.allow(grant{what: "the sign-in folder", path: l.SignInDir, write: true}, true)
	}
	if l.ConfigDir != "" {
		if p := under(l.Folder, l.ConfigDir); len(p) == 0 || p[0] == "git" {
			d.refuse("the configuration folder", l.ConfigDir, "is not one in the launch's own folder")
		}
		d.folder("the configuration folder", l.ConfigDir)
		d.allow(grant{what: "the configuration folder", path: l.ConfigDir, fixed: true}, true)
	}
}

// programs gives the files a launch starts, and the files of abcd's home its
// approver and hooks judge by, each by name.
func (d *deriver) programs() {
	l := d.l
	if d.err != nil {
		return
	}
	file := func(what, p string, own bool) {
		if p == "" {
			return
		}
		if fi := d.walk(what, p, false); fi != nil && (!fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0) {
			d.refuse(what, p, "is not a program")
		}
		d.allow(grant{what: what, path: p, fixed: true}, own)
	}
	// A drive runs a copy of abcd that lies in abcd's home.
	file("abcd's executable", l.Abcd, d.below(l.Abcd) != nil)
	file("the shell", l.Shell, false)
	for _, h := range l.Harness {
		d.walk("the harness", h, false)
		d.allow(grant{what: "the harness", path: h, fixed: true}, false)
	}
	for _, g := range []struct {
		what, path string
		optional   bool
	}{{"the Go toolchain", l.Go.Root, false}, {"the module cache", l.Go.ModCache, true}} {
		if g.path != "" && !(g.optional && d.absent(g.what, g.path, false)) {
			d.folder(g.what, g.path)
			d.allow(grant{what: g.what, path: g.path, fixed: true}, false)
		}
	}
	if l.Abcd != "" {
		for _, n := range homeReads {
			at := filepath.Join(d.abcd, n)
			d.walk("abcd's "+n, at, true)
			d.read = append(d.read, at)
		}
	}
}

// settle holds every grant against every store, against the folder abcd keeps
// its own files in and against the repository, and every fixed one against what
// the launch may write. A denied write lies in a folder a launch may write, so
// an earlier one could have left a link at its name, which refuses.
func (d *deriver) settle() {
	for _, p := range d.writeDeny {
		d.walk("a path it may not write,", p, true)
	}
	for _, g := range d.given {
		if g.write && d.l.MainCheckout != "" {
			if d.holds(g.path, d.l.Checkout) || d.holds(g.path, d.l.MainCheckout) {
				d.refuse(g.what, g.path, "is the checkout, or around it")
			}
			if d.overlap(g.path, filepath.Join(d.l.MainCheckout, ".git")) {
				d.refuse(g.what, g.path, "is in or around the main checkout's git directory")
			}
		}
		for _, s := range d.kept {
			if s.in != g.path && d.overlap(g.path, s.path) {
				d.refuse(g.what, g.path, "is in or around "+s.what+" "+d.show(s.path))
			}
		}
		if d.holds(g.path, d.l.Folder) {
			d.refuse(g.what, g.path, "holds the folder abcd keeps the launch's settings in")
		}
		if !g.fixed {
			continue
		}
		for _, w := range d.given {
			if w.write && d.overlap(g.path, w.path) {
				d.refuse(g.what, g.path, "is in or around "+w.what+", which the launch may write")
			}
		}
	}
}
