package fence

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/gitutil"
)

const rootSHA = "0123456789012345678901234567890123456789"

// mac is the machine the tests derive for, whatever they run on.
var mac = machine{os: "darwin", arch: "arm64"}

// yard is a made-up person's home with one project, two lanes, two profiles and
// two providers in it. Nothing of this machine's own home is read.
type yard struct {
	t                      *testing.T
	home, abcd, main       string
	tree, other            string // two lanes' worktrees
	laneDir, run, check    string
	gitDir, out, temp      string
	profile, stage, signIn string
}

func (y *yard) dir(parts ...string) string {
	y.t.Helper()
	p := filepath.Join(parts...)
	if err := os.MkdirAll(p, 0o700); err != nil {
		y.t.Fatal(err)
	}
	return p
}

func (y *yard) file(body string, parts ...string) string {
	y.t.Helper()
	p := filepath.Join(parts...)
	y.dir(filepath.Dir(p))
	if err := os.WriteFile(p, []byte(body), 0o700); err != nil {
		y.t.Fatal(err)
	}
	return p
}

func (y *yard) link(target string, parts ...string) string {
	y.t.Helper()
	p := filepath.Join(parts...)
	y.dir(filepath.Dir(p))
	if err := os.Symlink(target, p); err != nil {
		y.t.Fatal(err)
	}
	return p
}

func (y *yard) remove(p string) {
	y.t.Helper()
	if err := os.RemoveAll(p); err != nil {
		y.t.Fatal(err)
	}
}

func newYard(t *testing.T) *yard {
	t.Helper()
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	y := &yard{t: t, home: filepath.Join(top, "home")}
	y.abcd = abcdhome.Path(y.home)
	y.main = y.dir(y.home, "proj")
	y.dir(y.main, ".git", "objects")
	y.dir(y.main, ".githooks")
	y.file("secret name", y.main, ".abcd/.work.local/private-names.txt")
	y.file("{}", y.main, ".abcd/.work.local/run/run-1/state.json")
	y.file("# an intent", y.main, ".abcd/development/intents/planned/itd-1-a.md")
	y.laneDir = y.dir(y.main, ".abcd/.work.local/run/run-1/lane-1")
	y.run = y.dir(y.abcd, "fence", rootSHA, "run-1")
	y.check = y.dir(y.abcd, "fence/checks/c1")
	y.dir(y.check, "turn")
	y.temp = y.dir(y.abcd, "fence/t/abcdefgh/t")
	y.gitDir = y.dir(y.run, "git/r1/.git")
	y.out = y.dir(y.run, "git/r1/out")
	y.dir(y.gitDir, "objects/info")
	y.dir(y.gitDir, "refs/heads/build")
	y.dir(y.gitDir, "logs/refs/heads/build")
	y.dir(y.gitDir, "worktrees/run-1-lane-1")
	y.tree = y.dir(y.abcd, "worktrees", rootSHA, "run-1-lane-1")
	y.file("gitdir: "+filepath.Join(y.gitDir, "worktrees/run-1-lane-1")+"\n", y.tree, ".git")
	y.other = y.dir(y.abcd, "worktrees", rootSHA, "run-1-lane-2")
	y.dir(y.main, ".git/worktrees/run-1-lane-2")
	y.file("gitdir: "+filepath.Join(y.main, ".git/worktrees/run-1-lane-2")+"\n", y.other, ".git")
	y.profile = y.dir(y.abcd, "profiles/work")
	y.dir(y.abcd, "profiles/spare")
	y.stage = y.dir(y.abcd, "stage-homes/work/aaaa/home")
	y.dir(y.abcd, "stage-homes/work/bbbb/home")
	y.dir(y.abcd, "stage-homes/spare/cccc/home")
	y.signIn = y.dir(y.abcd, "opencode/one")
	y.dir(y.abcd, "opencode/two")
	y.file("{}", y.abcd, "config.json")
	y.file("", y.home, "tools/abcd")
	y.file("", y.home, "tools/harness/claude")
	y.file("", y.home, "tools/bash")
	y.dir(y.home, "sdk/go")
	y.dir(y.home, "go/pkg/mod")
	return y
}

// programs fills in what every launch of an agent starts.
func (y *yard) programs(l Launch) Launch {
	l.Home, l.Temp, l.Endpoint = y.home, y.temp, "https://api.anthropic.com"
	l.Harness = []string{filepath.Join(y.home, "tools/harness")}
	l.Shell = filepath.Join(y.home, "tools/bash")
	if l.Kind != LoginStatus {
		l.Abcd = filepath.Join(y.home, "tools/abcd")
	}
	return l
}

func (y *yard) lane() Launch {
	return y.programs(Launch{Kind: Lane, Folder: y.run, Dir: y.tree, Checkout: y.main, MainCheckout: y.main,
		BriefDir: y.laneDir, ReceiptDir: y.laneDir, GitDir: y.gitDir, HooksDir: filepath.Join(y.main, ".githooks"),
		Go: Go{Root: filepath.Join(y.home, "sdk/go"), ModCache: filepath.Join(y.home, "go/pkg/mod")}})
}

// alone is a launch in one directory abcd made for it.
func (y *yard) alone(k Kind) Launch {
	dir := y.dir(filepath.Dir(y.home), "one")
	return y.programs(Launch{Kind: k, Folder: y.check, Dir: dir, BriefDir: dir, ReceiptDir: dir})
}

// proof is a wall proof in a directory laid out as the runner's ProveWall lays
// it out (TestTheWallProofsDirectoryIsTheRunnersOwn).
func (y *yard) proof() Launch {
	y.t.Helper()
	l := y.alone(WallProof)
	l.Dir = y.dir(filepath.Dir(y.home), "proof")
	l.BriefDir, l.ReceiptDir = l.Dir, l.Dir
	if _, err := gitutil.Run(l.Dir, "init", "-q", "--template=", "--object-format=sha1"); err != nil {
		y.t.Fatal(err)
	}
	for _, n := range []string{"settings.json", "settings.local.json"} {
		y.file("{}", l.Dir, ".claude", n)
	}
	return l
}

func (y *yard) interview() Launch {
	turn := filepath.Join(y.check, "turn")
	return y.programs(Launch{Kind: Interview, Folder: y.check, Dir: y.main, Checkout: y.main, MainCheckout: y.main,
		BriefDir: turn, ReceiptDir: turn, Declared: []string{".abcd/development/intents/planned/itd-1-a.md"}})
}

func (y *yard) login() Launch {
	return y.programs(Launch{Kind: LoginStatus, Folder: y.check, Profile: y.profile})
}

func (y *yard) bringBack() Launch {
	return Launch{Kind: BringBack, Home: y.home, Folder: y.run, Temp: y.temp, Checkout: y.main, MainCheckout: y.main,
		GitDir: y.gitDir, BundleDir: y.out}
}

// every is one launch of each kind.
func (y *yard) every() []Launch {
	return []Launch{y.lane(), y.alone(Judge), y.interview(), y.proof(), y.alone(LimitProbe), y.login(), y.bringBack()}
}

func (y *yard) derive(l Launch) Policy {
	y.t.Helper()
	p, err := deriveOn(mac, l)
	if err != nil {
		y.t.Fatalf("%s: %v", l.Kind, err)
	}
	return p
}

// refuse asserts that l is refused with a reason that holds each of words, and
// that no policy comes with the refusal.
func (y *yard) refuse(l Launch, words ...string) {
	y.t.Helper()
	p, err := deriveOn(mac, l)
	if err == nil {
		y.t.Errorf("%s was given a policy: write %q read %q", l.Kind, p.Write, p.Read)
		return
	}
	for _, w := range words {
		if !strings.Contains(err.Error(), w) {
			y.t.Errorf("%s was refused with %q, which does not say %q", l.Kind, err, w)
		}
	}
	if p.Write != nil || p.Read != nil || p.Hosts != nil {
		y.t.Errorf("%s was refused and still given %+v", l.Kind, p)
	}
}

// refuses is refuse in a test of its own.
func (y *yard) refuses(name string, l Launch, words ...string) {
	y.t.Helper()
	outer := y.t
	defer func() { y.t = outer }()
	outer.Run(name, func(t *testing.T) { y.t = t; y.refuse(l, words...) })
}

// same compares two lists whatever their order, and names what differs.
func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	for _, g := range got {
		if !slices.Contains(want, g) {
			t.Errorf("%s holds %s, which no rule names", what, g)
		}
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("%s lacks %s", what, w)
		}
	}
}

// systemLinks are the entries that are links: each lets a program follow it,
// and stands for nothing it leads to.
var systemLinks = []string{"/etc", "/var"}

func covers(list []string, p string) bool {
	return slices.ContainsFunc(list, func(e string) bool {
		return p == e || (!slices.Contains(systemLinks, e) && strings.HasPrefix(p, strings.TrimSuffix(e, "/")+"/"))
	})
}

// writes and reads are what a fence that keeps the policy would let through.
func writes(p Policy, at string) bool {
	return covers(p.Write, at) && !covers(p.WriteDeny, at) && !covers(p.ReadDeny, at)
}

func reads(p Policy, at string) bool {
	return (covers(p.Write, at) || covers(p.Read, at)) && !covers(p.ReadDeny, at)
}
