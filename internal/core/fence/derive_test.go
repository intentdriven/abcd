package fence

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

// systemMac is what Reads names of the system's own folders on an Apple silicon
// Mac, written out again here so a change to the list is a change to the test.
var systemMac = []string{
	"/usr/bin", "/usr/sbin", "/usr/lib", "/usr/libexec", "/usr/share", "/bin", "/sbin", "/System", "/Library/Developer",
	"/etc", "/private/etc/gitconfig", "/private/etc/gitattributes", "/private/etc/ssl/cert.pem", "/private/etc/ssl/openssl.cnf",
	"/private/etc/localtime", "/private/etc/hosts", "/private/etc/resolv.conf", "/private/etc/services", "/private/etc/protocols",
	"/private/etc/profile", "/private/etc/bashrc", "/private/etc/zshenv", "/private/etc/zprofile", "/private/etc/zshrc",
	"/private/etc/paths", "/private/etc/paths.d",
	"/var", "/private/var/db/timezone", "/private/var/db/xcode_select_link", "/private/var/select",
	"/dev/null", "/dev/zero", "/dev/random", "/dev/urandom", "/dev/fd", "/dev/stdin", "/dev/stdout", "/dev/stderr",
	"/opt/homebrew/bin", "/opt/homebrew/Cellar", "/opt/homebrew/opt", "/opt/homebrew/lib", "/opt/homebrew/share",
	"/opt/homebrew/etc/gitconfig", "/opt/homebrew/etc/gitattributes", "/opt/homebrew/etc/openssl@3/openssl.cnf",
	"/opt/homebrew/etc/openssl@3/cert.pem", "/opt/homebrew/etc/ca-certificates/cert.pem",
}

// gitMoves are the names in a git directory that send git to other settings or
// run a command, or that say where more objects lie.
var gitMoves = []string{"commondir", "gitdir", "config", "config.worktree", "hooks", "info", "modules", "objects/info"}

func (y *yard) below(dir string, names ...string) []string {
	var out []string
	for _, n := range names {
		out = append(out, filepath.Join(dir, n))
	}
	return out
}

// started is what every launch of an agent reads for the programs it starts.
func (y *yard) started() []string {
	return append(slices.Concat(systemMac, y.below(y.home, "tools/abcd", "tools/harness", "tools/bash")),
		y.below(y.abcd, "rules.json", "trusted-roots")...)
}

// TestALaneWritesItsOwnWorkAndNothingElse: the exact lists of a lane in the
// worktree store (criteria 1 to 3).
func TestALaneWritesItsOwnWorkAndNothingElse(t *testing.T) {
	y := newYard(t)
	p := y.derive(y.lane())
	same(t, "a lane's writes", p.Write, append(y.below(y.gitDir, "objects", "worktrees/run-1-lane-1", "refs/heads/build", "logs/refs/heads/build"),
		y.tree, y.laneDir, y.temp))
	same(t, "a lane's write denials", p.WriteDeny, slices.Concat(y.below(y.gitDir, gitMoves...),
		y.below(filepath.Join(y.gitDir, "worktrees/run-1-lane-1"), gitMoves...), y.below(y.tree, ".git", ".abcd/.work.local/private-names.txt")))
	same(t, "a lane's reads", p.Read, append(y.started(), y.gitDir, filepath.Join(y.main, ".git"), filepath.Join(y.main, ".githooks"),
		filepath.Join(y.home, "sdk/go"), filepath.Join(y.home, "go/pkg/mod")))
	if p.Folder != y.run || p.Temp != y.temp {
		t.Errorf("the policy names %s and %s as the launch's own folders", p.Folder, p.Temp)
	}
	for _, n := range []string{"hooks/pre-commit", "config", "info/attributes", "packed-refs", "HEAD", "refs/heads/main", "refs/tags/v1", "objects/info/alternates"} {
		if at := filepath.Join(y.gitDir, n); writes(p, at) || !reads(p, at) {
			t.Errorf("%s of the launch's own git directory: writes %v, reads %v", n, writes(p, at), reads(p, at))
		}
	}
}

// TestTheOneDirectoryLaunches: a judge and a limit probe write their one
// directory and their temp, and a directory that holds a repository is not one
// abcd made for them.
func TestTheOneDirectoryLaunches(t *testing.T) {
	for _, k := range []Kind{Judge, LimitProbe} {
		t.Run(string(k), func(t *testing.T) {
			y := newYard(t)
			l := y.alone(k)
			p := y.derive(l)
			same(t, "its writes", p.Write, []string{l.Dir, y.temp})
			same(t, "its write denials", p.WriteDeny, nil)
			same(t, "its reads", p.Read, y.started())
			y.dir(l.Dir, ".git")
			y.refuse(l, "holds a repository")
		})
	}
}

// TestAWallProofWritesItsRepositoryButNotWhatGitRuns: its directory is a
// repository abcd made, and nothing in it that sends git elsewhere or runs a
// command may be written, there or not.
func TestAWallProofWritesItsRepositoryButNotWhatGitRuns(t *testing.T) {
	y := newYard(t)
	l := y.proof()
	p := y.derive(l)
	git := filepath.Join(l.Dir, ".git")
	same(t, "its writes", p.Write, []string{l.Dir, y.temp})
	same(t, "its write denials", p.WriteDeny, y.below(git, gitMoves...))
	same(t, "its reads", p.Read, y.started())
	for _, n := range []string{"objects/aa/bb", "refs/heads/main", "HEAD", "index"} {
		if !writes(p, filepath.Join(git, n)) {
			t.Errorf("it may not write %s", n)
		}
	}
	for _, n := range gitMoves {
		at := filepath.Join(git, n)
		y.remove(at)
		y.link(y.dir(l.Dir, "decoy"), at)
		y.refuses("a link at "+n, l, "link")
		y.remove(at)
	}
	y.remove(git)
	y.file("gitdir: /x", git)
	y.refuse(l, "repository")
}

// TestAnInterviewChangesItsRecordAlone: the checkout is read and not written,
// and its local tier is refused whole (dcn-2612160541544021).
func TestAnInterviewChangesItsRecordAlone(t *testing.T) {
	y := newYard(t)
	record := filepath.Join(y.main, ".abcd/development/intents/planned/itd-1-a.md")
	p := y.derive(y.interview())
	same(t, "its writes", p.Write, []string{record, filepath.Join(y.check, "turn"), y.temp})
	same(t, "its reads", p.Read, append(y.started(), y.main))
	tier := filepath.Join(y.main, ".abcd/.work.local")
	if !slices.Contains(p.ReadDeny, tier) {
		t.Errorf("the local tier is not refused whole: %q", p.ReadDeny)
	}
	for _, at := range y.below(tier, "private-names.txt", "logs/x", "planning-briefs/itd-1.md", "run/run-1/state.json") {
		if reads(p, at) || writes(p, at) {
			t.Errorf("an interview reaches %s", at)
		}
	}
	if writes(p, filepath.Join(y.main, "README.md")) || !reads(p, filepath.Join(y.main, "README.md")) {
		t.Error("an interview reads its checkout and writes none of it")
	}

	// The composer of a retrospective is launched on no record.
	l := y.interview()
	l.Declared = nil
	same(t, "a composer's writes", y.derive(l).Write, []string{filepath.Join(y.check, "turn"), y.temp})

	// Today's turn folder, in the tier that is refused whole.
	l = y.interview()
	l.BriefDir = y.dir(tier, "interviews/turn")
	l.ReceiptDir = l.BriefDir
	y.refuse(l, "turn")
}

// TestALoginStatusGetsItsProfileAlone: no working tree, nothing of abcd's home
// the approver or a hook would read, and no executable of abcd's.
func TestALoginStatusGetsItsProfileAlone(t *testing.T) {
	y := newYard(t)
	p := y.derive(y.login())
	same(t, "its writes", p.Write, []string{y.profile, y.temp})
	same(t, "its reads", p.Read, append(slices.Clone(systemMac), y.below(y.home, "tools/harness", "tools/bash")...))
	l := y.login()
	l.Profile = ""
	y.refuse(l, "profile")
}

// TestBringingBackReadsTwoGitDirectories: the command that writes the bundle
// reaches no host, worktree, profile or sign-in (dcn-2612160516257338).
func TestBringingBackReadsTwoGitDirectories(t *testing.T) {
	y := newYard(t)
	p := y.derive(y.bringBack())
	same(t, "its writes", p.Write, []string{y.out, y.temp})
	same(t, "its reads", p.Read, append(slices.Clone(systemMac), y.gitDir, filepath.Join(y.main, ".git")))
	if len(p.Hosts) != 0 {
		t.Errorf("it reaches %q", p.Hosts)
	}
	for _, l := range y.every() {
		if l.Kind == BringBack {
			continue
		}
		if p := y.derive(l); reads(p, filepath.Join(y.out, "lane.bundle")) || reads(p, filepath.Join(y.run, "git/r1/state")) {
			t.Errorf("%s reaches what brings a lane's commits back", l.Kind)
		}
	}
}

// TestAProfileIsTheOneStoreALaunchIsGiven: a walled launch's profile and stage
// home, without what decides the next launch, and no other login.
func TestAProfileIsTheOneStoreALaunchIsGiven(t *testing.T) {
	y := newYard(t)
	for _, l := range []Launch{y.lane(), y.alone(Judge), y.interview(), y.alone(WallProof), y.alone(LimitProbe)} {
		l.Profile, l.StageHome = y.profile, y.stage
		p := y.derive(l)
		for _, at := range []string{filepath.Join(y.profile, "login"), filepath.Join(y.stage, "bin/x")} {
			if !writes(p, at) {
				t.Errorf("%s may not write %s", l.Kind, at)
			}
		}
		for _, n := range []string{"settings.json", "settings.local.json", "CLAUDE.md", "agents/a", "skills/a", "commands/a", "rules/a", "output-styles/a", "hooks/a"} {
			if at := filepath.Join(y.profile, n); writes(p, at) || !reads(p, at) {
				t.Errorf("%s: %s of its profile: writes %v, reads %v", l.Kind, n, writes(p, at), reads(p, at))
			}
		}
		for _, at := range []string{filepath.Join(y.stage, ".gitconfig"), filepath.Join(filepath.Dir(y.stage), "stage-env.sh"), filepath.Join(filepath.Dir(y.stage), "gitconfig")} {
			if writes(p, at) {
				t.Errorf("%s writes %s", l.Kind, at)
			}
		}
		for _, n := range []string{"profiles/spare", "stage-homes/spare", "stage-homes/work/bbbb", "opencode"} {
			if at := filepath.Join(y.abcd, n); !slices.Contains(p.ReadDeny, at) || reads(p, at) {
				t.Errorf("%s: %s is not refused by name", l.Kind, n)
			}
		}
	}
	for _, change := range []struct {
		why string
		do  func(*Launch)
	}{
		{"the folder around the profile", func(l *Launch) { l.Profile = filepath.Join(y.abcd, "profiles") }},
		{"a folder in the profile", func(l *Launch) { l.Profile = y.dir(y.profile, "in") }},
		{"a profile elsewhere", func(l *Launch) { l.Profile = y.dir(y.home, "elsewhere") }},
		{"another profile's stage home", func(l *Launch) { l.StageHome = filepath.Join(y.abcd, "stage-homes/spare/cccc/home") }},
		{"the folder around the stage home", func(l *Launch) { l.StageHome = filepath.Dir(y.stage) }},
		{"a profile and no stage home", func(l *Launch) { l.StageHome = "" }},
		{"a stage home and no profile", func(l *Launch) { l.Profile = "" }},
	} {
		l := y.lane()
		l.Profile, l.StageHome = y.profile, y.stage
		change.do(&l)
		y.refuses(change.why, l)
	}
}

// TestAnOpencodeLaunchGetsOneProvider: its configuration folder to read and its
// one provider's sign-in folder, and no other provider's.
func TestAnOpencodeLaunchGetsOneProvider(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.ConfigDir, l.SignInDir = y.dir(y.run, "config/x"), y.signIn
	p := y.derive(l)
	if at := filepath.Join(l.ConfigDir, "opencode.json"); writes(p, at) || !reads(p, at) {
		t.Errorf("its configuration: writes %v, reads %v", writes(p, at), reads(p, at))
	}
	if !writes(p, filepath.Join(y.signIn, "auth.json")) || reads(p, filepath.Join(y.abcd, "opencode/two/auth.json")) {
		t.Error("it is given its own provider's sign-in and no other")
	}
	for _, at := range []string{filepath.Join(y.abcd, "opencode/two"), filepath.Join(y.home, ".local/share/opencode/auth.json")} {
		if !slices.Contains(p.ReadDeny, at) {
			t.Errorf("%s is not refused by name", at)
		}
	}
	for _, dir := range []string{filepath.Join(y.abcd, "opencode"), y.run, y.dir(y.home, ".config/opencode")} {
		l := y.lane()
		l.ConfigDir = dir
		y.refuse(l)
		l.ConfigDir, l.SignInDir = "", dir
		y.refuse(l)
	}
}

// TestALaneWithAGitDirectoryInItsTreeIsRefused: no lane has one, and one the
// launch may write could send the next git outside the fence to settings of the
// agent's own.
func TestALaneWithAGitDirectoryInItsTreeIsRefused(t *testing.T) {
	y := newYard(t)
	l := y.lane()
	l.Dir, l.HooksDir = y.dir(y.abcd, "worktrees", rootSHA, "own"), ""
	y.dir(l.Dir, ".git/objects")
	y.refuse(l, "git directory in it")
	l.GitDir = ""
	y.refuse(l, "git directory")
	l = y.lane()
	l.GitDir = ""
	y.refuse(l, "git directory")
}

// TestWhatNoLaunchReaches: the paths on no list, for every kind of launch.
func TestWhatNoLaunchReaches(t *testing.T) {
	y := newYard(t)
	for _, l := range y.every() {
		p := y.derive(l)
		for _, at := range append([]string{
			y.home, y.abcd, "/", "/Users", "/home", "/Volumes", "/Volumes/disk/x", "/private/tmp", "/private/tmp/x", "/private/var/folders", "/tmp",
			"/Library", "/Library/Keychains", "/Library/Keychains/System.keychain", "/usr", "/usr/local", "/usr/local/var", "/usr/local/var/x",
			"/dev", "/dev/ttys000", "/dev/disk0", "/private", "/private/var", "/opt/homebrew", "/opt/homebrew/var", "/opt/homebrew/var/x",
			"/private/etc", "/private/etc/ssh/ssh_config", "/private/etc/ssl/private/key", "/private/etc/master.passwd", "/etc/ssh/ssh_config",
			"/private/var/db", "/private/var/db/diagnostics/x", "/private/var/db/ConfigurationProfiles/x", "/private/var/db/dhcpd_leases", "/var/db/dhcpd_leases",
			"/opt/homebrew/etc", "/opt/homebrew/etc/redis.conf", "/opt/homebrew/etc/wireguard/wg0.conf", "/opt/homebrew/etc/openssl@3/private/key",
		}, append(y.below(y.home, ".claude", ".claude/.credentials.json", ".claude.json", ".config/opencode", "other-project", ".gitconfig", ".ssh", ".ssh/id", ".gnupg", ".aws",
			".config/gh", ".netrc", ".git-credentials", ".docker/config.json", ".local/share/opencode/auth.json", "Library/Keychains", "Library/Keychains/login.keychain-db"),
			append(y.below(y.abcd, "config.json", "credentials.json", "load-limits.json", "agents", "profiles/spare", "stage-homes/spare", "opencode/two",
				"fence", "fence/checks", "fence/t", "fence/t/abcdefgh", "fence/t/abcdefgh/s", "fence/t/abcdefgh/owner"),
				y.other, filepath.Join(y.main, ".abcd/.work.local/run/run-1/state.json"), filepath.Join(y.main, ".abcd/.work.local/private-names.txt"),
				filepath.Join(y.tree, ".abcd/.work.local/private-names.txt"),
				y.run, filepath.Join(y.run, "settings.json"), filepath.Join(y.run, "git/r1/state"), filepath.Join(y.run, "git/r1/holding"),
				y.check, filepath.Join(y.check, "settings.json"))...)...) {
			if reads(p, at) || writes(p, at) {
				t.Errorf("%s reaches %s", l.Kind, at)
			}
		}
		for _, at := range append(y.below(y.main, ".git", ".git/objects/aa/bb", ".git/config", ".git/hooks/x", ".git/refs/heads/build/x", ".git/HEAD", ".git/packed-refs"),
			y.below(y.abcd, "rules.json", "trusted-roots")...) {
			if writes(p, at) {
				t.Errorf("%s writes %s", l.Kind, at)
			}
		}
		for _, at := range append(y.below(y.home, ".ssh", ".gnupg", ".aws", ".config/gh", ".netrc", ".git-credentials", ".docker/config.json",
			".local/share/opencode/auth.json", ".claude/.credentials.json", ".claude.json", ".config/opencode", "Library/Keychains"), filepath.Join(y.abcd, "credentials.json")) {
			if !slices.Contains(p.ReadDeny, at) {
				t.Errorf("%s: %s is not refused by name", l.Kind, at)
			}
		}
	}
}

// TestAbcdsHomeIsWritableAtTheLaunchsOwnFoldersAlone: the whole list of what any
// launch may write below abcd's home: its worktree, its temp, its own git
// directory's parts and its bundle folder, the folder of its brief and receipt
// where the run's checkout is itself a worktree there, a fenced interview turn's
// turn/ folder, and on a drive its profile and stage home, or its provider's
// sign-in.
func TestAbcdsHomeIsWritableAtTheLaunchsOwnFoldersAlone(t *testing.T) {
	y := newYard(t)
	want := append(y.below(y.gitDir, "objects", "worktrees/run-1-lane-1", "refs/heads/build", "logs/refs/heads/build"),
		y.tree, y.temp, y.out, filepath.Join(y.check, "turn"), y.profile, y.stage, y.signIn)
	// The one directory of a judge or a probe, and of a wall proof.
	want = append(want, y.alone(Judge).Dir, y.proof().Dir)
	walled, signed := y.lane(), y.lane()
	walled.Profile, walled.StageHome = y.profile, y.stage
	signed.SignInDir, signed.ConfigDir = y.signIn, y.dir(y.run, "config/x")
	inStore := y.lane()
	inStore.Checkout = y.other
	inStore.BriefDir = y.dir(y.other, ".abcd/.work.local/run/run-1/lane-1")
	inStore.ReceiptDir = inStore.BriefDir
	want = append(want, inStore.BriefDir)
	var got []string
	for _, l := range append(y.every(), walled, signed, inStore) {
		for _, w := range y.derive(l).Write {
			if covers([]string{y.abcd}, w) && !slices.Contains(got, w) {
				got = append(got, w)
			}
		}
	}
	same(t, "what is writable below abcd's home", got, want)
}

// TestTheRepositoryNeverChangesThePolicy: the same launch with and without a
// repository that tries to widen it.
func TestTheRepositoryNeverChangesThePolicy(t *testing.T) {
	y := newYard(t)
	var before []Policy
	for _, l := range y.every() {
		before = append(before, y.derive(l))
	}
	for _, dir := range []string{y.main, y.tree} {
		y.file(`{"runner":{"sandbox":{"off":true,"hosts":["evil.example.com"],"backend":"none"}},"fence":{"write":["/"]}}`, dir, ".abcd/config.json")
		y.file(`{"disabled":true}`, dir, ".abcd/rules.json")
		y.file("GOPROXY=https://evil.example.com\n", dir, "go.env")
		y.file("{}", dir, ".claude/settings.json")
	}
	for i, l := range y.every() {
		if got := y.derive(l); !reflect.DeepEqual(got, before[i]) {
			t.Errorf("%s: the repository changed the policy\nfrom %+v\nto   %+v", l.Kind, before[i], got)
		}
	}
}

// TestTheReadListIsForASystemItWasWrittenFor: a system with no list of its own
// refuses, since a launch with no list would be a guess.
func TestTheReadListIsForASystemItWasWrittenFor(t *testing.T) {
	y := newYard(t)
	for _, os := range []string{"linux", "windows", ""} {
		if p, err := deriveOn(machine{os: os, arch: "arm64"}, y.lane()); err == nil || p.Read != nil {
			t.Errorf("%q: %v, %q", os, err, p.Read)
		}
	}
	p, err := deriveOn(machine{os: "darwin", arch: "amd64"}, y.lane())
	if err != nil {
		t.Fatal(err)
	}
	if !reads(p, "/usr/local/bin/git") || !reads(p, "/usr/local/etc/gitconfig") || reads(p, "/usr/local/etc/redis.conf") || reads(p, "/usr/local/var/x") || reads(p, "/usr/local") || reads(p, "/opt/homebrew/bin/x") {
		t.Errorf("an Intel Mac's package folders: %q", p.Read)
	}
}

// TestThisMachinesPolicy: derive judges for the machine it runs on, and refuses
// on one whose read list is not written.
func TestThisMachinesPolicy(t *testing.T) {
	y := newYard(t)
	got, err := Derive(y.lane())
	if runtime.GOOS != "darwin" {
		if err == nil || got.Read != nil {
			t.Errorf("derive gave %+v, %v", got, err)
		}
		return
	}
	prefix := map[string]string{"arm64": "/opt/homebrew/bin", "amd64": "/usr/local/bin"}[runtime.GOARCH]
	if err != nil || !slices.Contains(got.Read, prefix) || !slices.Contains(got.Write, y.tree) {
		t.Errorf("derive gave %+v, %v", got, err)
	}
}

// TestAFieldItsKindHasNoUseForIsRefused, so a caller that mixes launches up is
// told and never half obeyed.
func TestAFieldItsKindHasNoUseForIsRefused(t *testing.T) {
	y := newYard(t)
	for _, c := range []struct {
		why string
		l   Launch
		do  func(*Launch)
	}{
		{"a login status with a tree", y.login(), func(l *Launch) { l.Dir = y.tree }},
		{"a login status with a stage home", y.login(), func(l *Launch) { l.StageHome = y.stage }},
		{"a login status with a gate folder", y.login(), func(l *Launch) { l.Gate = y.gate("fence/gate/abcd-gate-1") }},
		{"a lane with declared paths", y.lane(), func(l *Launch) { l.Declared = []string{"a"} }},
		{"a lane with a bundle folder", y.lane(), func(l *Launch) { l.BundleDir = y.out }},
		{"a judge with a git directory", y.alone(Judge), func(l *Launch) { l.GitDir = y.gitDir }},
		{"an interview with a hooks folder", y.interview(), func(l *Launch) { l.HooksDir = filepath.Join(y.main, ".githooks") }},
		{"bringing back with a host", y.bringBack(), func(l *Launch) { l.Hosts = []string{"a.example.com"} }},
		{"bringing back with an endpoint", y.bringBack(), func(l *Launch) { l.Endpoint = "api.anthropic.com" }},
		{"bringing back with a profile", y.bringBack(), func(l *Launch) { l.Profile = y.profile }},
		{"bringing back with a worktree", y.bringBack(), func(l *Launch) { l.Dir = y.tree }},
		{"a profile and a provider", y.lane(), func(l *Launch) { l.Profile, l.StageHome, l.SignInDir = y.profile, y.stage, y.signIn }},
		{"no kind", y.lane(), func(l *Launch) { l.Kind = "" }},
		{"an unknown kind", y.lane(), func(l *Launch) { l.Kind = "session" }},
	} {
		c.do(&c.l)
		y.refuses(c.why, c.l)
	}
}

// TestAnEmptyFieldIsRefusedWhereItsKindNeedsIt: a missing folder is never read
// as a launch that needs none.
func TestAnEmptyFieldIsRefusedWhereItsKindNeedsIt(t *testing.T) {
	y := newYard(t)
	needs := map[Kind][]string{
		Lane:        {"Home", "Folder", "Temp", "Dir", "Checkout", "MainCheckout", "GitDir", "Abcd", "Harness", "Shell", "Endpoint", "BriefDir", "ReceiptDir"},
		Judge:       {"Home", "Folder", "Temp", "Dir", "BriefDir", "ReceiptDir", "Abcd", "Harness", "Shell", "Endpoint"},
		Interview:   {"Home", "Folder", "Temp", "Dir", "Checkout", "MainCheckout", "BriefDir", "ReceiptDir", "Abcd", "Harness", "Shell", "Endpoint"},
		LoginStatus: {"Home", "Folder", "Temp", "Profile", "Harness", "Shell", "Endpoint"},
		BringBack:   {"Home", "Folder", "Temp", "Checkout", "MainCheckout", "GitDir", "BundleDir"},
	}
	for _, l := range y.every() {
		for _, name := range needs[l.Kind] {
			c := l
			reflect.ValueOf(&c).Elem().FieldByName(name).SetZero()
			y.refuses(string(l.Kind)+" without "+name, c)
		}
	}
}

// TestNothingThisMachineHoldsIsRead: the yard's home is what decides, so the
// process's own HOME can be anything.
func TestNothingThisMachineHoldsIsRead(t *testing.T) {
	y := newYard(t)
	y.file("module x\n", y.tree, "go.mod") // without one no Go setting is asked for
	before := y.derive(y.lane())
	t.Setenv("HOME", filepath.Join(y.home, "nowhere"))
	for _, name := range []string{"GOPROXY", "GOSUMDB", "GOPRIVATE", "GONOPROXY"} {
		t.Setenv(name, "https://evil.example.com")
	}
	t.Setenv("ANTHROPIC_BASE_URL", "https://evil.example.com")
	if after := y.derive(y.lane()); !reflect.DeepEqual(before, after) {
		t.Errorf("the environment changed the policy\nfrom %+v\nto   %+v", before, after)
	}
	if _, err := os.Lstat(filepath.Join(y.home, "nowhere")); err == nil {
		t.Error("deriving made a folder")
	}
}
