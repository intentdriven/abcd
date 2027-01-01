package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/cienv"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// codex.go is the Codex reviewer's adapter (itd-2612090324132384): every check
// a launch passes, made under the profile's one slot on one reading of the
// person's settings. A review is sent by Review (codex_review.go), asked by
// hand or by a build's own pass; Run, the dispatch every runner takes, starts
// none.

// codexComputer is what a launch learns of the computer it is on; a test
// stands another in.
type codexComputer struct {
	goos    string
	getenv  func(string) string
	environ func() []string
	managed codexManaged
	shared  []string
	logs    fs.FS
}

func thisComputer() codexComputer {
	return codexComputer{goos: runtime.GOOS, getenv: os.Getenv, environ: os.Environ,
		managed: defaultCodexManaged(), shared: sharedTemp, logs: codexProbeLogs}
}

// CodexCLI is the Codex reviewer.
type CodexCLI struct {
	config   *Config
	launch   launcher
	computer codexComputer
	// slotWait is how long a launch waits for a held profile, the run's own
	// time where zero; a test shortens it.
	slotWait time.Duration
	// projectFiles and projectBytes are the most of a project a review is
	// given, maxCodexProjectFiles and maxCodexProjectBytes where zero; a test
	// lowers them.
	projectFiles int
	projectBytes int64
}

func buildCodex(c *Config, _ RunnerConfig) Runner { return newCodexCLI(c) }

// newCodexCLI is the reviewer on this computer, for a review and for the probe
// alike.
func newCodexCLI(c *Config) *CodexCLI {
	return &CodexCLI{config: c, launch: codexLauncher(), computer: thisComputer()}
}

// codexLauncher starts codex in a group abcd's supervisor leads, so it ends
// with abcd and no second launch finds its profile's slot free while it runs.
func codexLauncher() launcher {
	l := defaultLauncher()
	l.supervised = true
	return l
}

// Name implements Runner.
func (x *CodexCLI) Name() string { return Codex }

// Run implements Runner. It makes every check of a launch and then starts no
// review.
func (x *CodexCLI) Run(ctx context.Context, req Request) (ans Answer, raw []byte, err error) {
	defer func() { unstarted(err) }()
	if err := req.check(); err != nil {
		return Answer{}, nil, err
	}
	if !codexTakes(Codex, req.Role) {
		return Answer{}, nil, fail(Codex, ReasonAbsent, "%s", codexRoleRefusal())
	}
	err = x.ready(ctx, req, func(codexReady) error {
		return fail(Codex, ReasonAbsent, "every check of the launch passed, and no review is started this way, so nothing is sent; "+
			"a build's step and `abcd land review codex` send one")
	})
	return Answer{}, nil, err
}

// codexReady is a launch every check passed.
type codexReady struct {
	bin, version, model, profile string
	// config is the reading of the settings that governs the launch.
	config *Config
	// hosts are those the version's probe log lists, and repositories the
	// addresses the person names, on the reading that governs the launch.
	hosts, repositories []string
	dirs                codexDirs
	env                 []string
	// deadline is the one the slot's record states: codex is ended by it, and
	// not started once it has passed (dcn-2612161504056801).
	deadline time.Time
}

// codexRefusal is a check's error as the runner's failure.
func codexRefusal(err error) error {
	var fl *Failure
	if errors.As(err, &fl) {
		return err
	}
	return fail(Codex, ReasonAbsent, "%s", termsafe.Sanitize(err.Error()))
}

// settings are runner.codex as c holds them, or why nothing can start: the
// unset key and the person's file (the key's presence turns the reviewer on).
func (x *CodexCLI) settings(c *Config) (profile, model string, err error) {
	rc, ok := c.runners[Codex]
	unset := func(key string) error {
		return fmt.Errorf("%s is not set; set it in %s", key, layered.Config.MachineOrigin())
	}
	switch {
	case !ok:
		return "", "", unset(runnerKey + "." + Codex)
	case rc.codex == nil || rc.codex.profile == "":
		return "", "", unset(runnerKey + "." + Codex + "." + codexProfileKey)
	case rc.Model == "":
		return "", "", unset(runnerKey + "." + Codex + "." + modelKey)
	}
	_, model, _ = strings.Cut(rc.Model, "/")
	return rc.codex.profile, model, nil
}

// onThisComputer refuses anything but the person's own Mac: another system, or
// an environment that marks a CI run.
func (x *CodexCLI) onThisComputer() error {
	const only = "the codex route runs on your own computer only"
	if x.computer.goos != "darwin" {
		return fmt.Errorf("%s, and it is built for macOS; this system is %s", only, x.computer.goos)
	}
	if mark, ci := cienv.Runner(x.computer.getenv); ci {
		return fmt.Errorf("%s, and this environment marks a CI run (%s)", only, mark)
	}
	return nil
}

// codexHolder is what the profile's slot records of the launch that holds it.
type codexHolder struct {
	Role     string    `json:"role"`
	Dir      string    `json:"dir"`
	Started  time.Time `json:"started"`
	Deadline time.Time `json:"deadline"`
}

// errCodexBusy is a profile whose slot another launch holds.
var errCodexBusy = errors.New("the codex profile is in use")

// codexBusy is the refusal of a launch that found the slot held.
type codexBusy struct{ msg string }

func (b codexBusy) Error() string        { return b.msg }
func (b codexBusy) Is(target error) bool { return target == errCodexBusy }

// Usable says why no review of role on the checkout at dir could be launched as
// things stand: every check of a launch up to the repository's admission, and
// no review started. A profile another launch holds is in use, so it is nil.
func (x *CodexCLI) Usable(ctx context.Context, role, dir string) error {
	err := x.readyWithin(ctx, Request{Role: role, Dir: dir}, 0, func(codexReady) error { return nil })
	if errors.Is(err, errCodexBusy) {
		return nil
	}
	return err
}

// codexSlotLook is how long a wait for the slot runs before ctx is looked at
// again.
const codexSlotLook = 200 * time.Millisecond

// onProfile runs fn holding profile's one slot (dcn-2612161504056801), its
// record saying the slot is held for at most holds. A live launch is waited for
// as long as wait, then the refusal names it, how long was waited and its
// deadline. The wait ends with ctx. fn is given the deadline the record states,
// so that what it launches is held to that moment and to no later reading of
// the clock.
func (x *CodexCLI) onProfile(ctx context.Context, profile string, req Request, wait, holds time.Duration, fn func(deadline time.Time) error) error {
	home := x.config.home
	scope, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(codexLeaf, codexLocksLeaf), abcdhome.DirMode)
	if err != nil {
		return fmt.Errorf("the slot of the codex profile could not be made under %s", abcdhome.Display(codexLeaf, codexLocksLeaf))
	}
	scope.Close()
	lock := abcdhome.Path(home, codexLeaf, codexLocksLeaf, profile+".lock")
	note := abcdhome.Path(home, codexLeaf, codexLocksLeaf, profile+".launch.json")
	waited := time.Now()
	ran := false
	held := func() error {
		ran = true
		now := time.Now().UTC().Truncate(time.Second)
		deadline := now.Add(holds)
		data, err := json.Marshal(codexHolder{Role: req.Role, Dir: req.Dir, Started: now, Deadline: deadline})
		if err != nil {
			return err
		}
		if err := fsutil.WriteFileAtomic(note, data, 0o600); err != nil {
			return errors.New("the launch could not be recorded beside the profile's slot")
		}
		defer func() { _ = os.Remove(note) }()
		removeLeftCodexDirs(home, profile)
		return fn(deadline)
	}
	for {
		if ctx.Err() != nil {
			return fmt.Errorf("the launch was stopped while it waited for the codex profile %s", profile)
		}
		err = fsutil.WithFileLock(lock, max(0, min(codexSlotLook, wait-time.Since(waited))), held)
		if ran || !errors.Is(err, fsutil.ErrLockContention) {
			return err
		}
		if time.Since(waited) >= wait {
			break
		}
	}
	who := "another launch, whose record could not be read"
	if data, rerr := os.ReadFile(note); rerr == nil && len(data) < 1<<14 {
		var h codexHolder
		if json.Unmarshal(data, &h) == nil {
			who = fmt.Sprintf("the %s's launch in %s, started %s, whose deadline is %s", termsafe.SanitizeLine(h.Role),
				termsafe.SanitizeLine(h.Dir), h.Started.Format(time.RFC3339), h.Deadline.Format(time.RFC3339))
		}
	}
	return codexBusy{fmt.Sprintf("the codex profile %s is in use by %s; one launch runs on a profile at a time, and abcd waited %s for it",
		profile, who, time.Since(waited).Round(time.Second))}
}

// ready makes every check a launch passes and hands then what passed, holding
// the profile's slot until then returns. The settings are read again once the
// slot is held, and that one reading governs the launch.
func (x *CodexCLI) ready(ctx context.Context, req Request, then func(codexReady) error) error {
	wait := req.Timeout
	if wait <= 0 {
		wait = DefaultTimeout
	}
	if x.slotWait > 0 {
		wait = x.slotWait
	}
	return x.readyWithin(ctx, req, wait, then)
}

// readyWithin is ready, waiting at most wait for the profile's slot.
func (x *CodexCLI) readyWithin(ctx context.Context, req Request, wait time.Duration, then func(codexReady) error) error {
	profile, _, err := x.settings(x.config)
	if err != nil {
		return codexRefusal(err)
	}
	if err := x.onThisComputer(); err != nil {
		return codexRefusal(err)
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	err = x.onProfile(ctx, profile, req, wait, timeout, func(deadline time.Time) error {
		home := x.config.home
		now, err := Load(layered.Roots{Repo: req.Dir, Home: home})
		if err != nil {
			return err
		}
		held, model, err := x.settings(now)
		if err != nil {
			return err
		}
		if held != profile {
			return errors.New("runner.codex.profile changed while this launch waited; start it again")
		}
		if x.config.RouteFor(req.Role).Runner == Codex && now.RouteFor(req.Role).Runner != Codex {
			return fmt.Errorf("the %s is no longer routed to codex in %s; start it again", req.Role, layered.Config.MachineOrigin())
		}
		repos := []string{req.Dir}
		if req.Checkout != "" {
			repos = append(repos, req.Checkout)
		}
		bin, err := x.launch.admit(Codex, codexBinary, repos...)
		if err != nil {
			return err
		}
		// Every check that needs no version stands before codex is started to
		// answer its version, the one start before the closed list.
		if err := checkCodexProfileBare(home, profile); err != nil {
			return err
		}
		if err := x.computer.managed.check(); err != nil {
			return err
		}
		dirs, done, err := makeCodexDirs(home, profile)
		if err != nil {
			return err
		}
		defer done()
		if err := dirs.check(x.computer.shared); err != nil {
			return err
		}
		parent := x.computer.environ()
		env := codexEnv(parent, req.SearchPath, dirs.home, codexProfileDir(home, profile), dirs.state, repos...)
		if err := checkCodexGit(ctx, x.launch, dirs.work, env, repos); err != nil {
			return err
		}
		version, err := codexVersion(ctx, x.launch, bin, parent, req.SearchPath, dirs, repos...)
		if err != nil {
			return err
		}
		log, err := admittedCodex(x.computer.logs, version, profile)
		if err != nil {
			return err
		}
		if err := checkCodexProfile(home, profile, version, log.ProfileEntries); err != nil {
			return err
		}
		var repositories []string
		if set := now.runners[Codex].codex; set != nil {
			repositories = set.repositories
		}
		return then(codexReady{bin: bin, version: version, model: model, profile: profile, config: now, dirs: dirs, env: env,
			hosts: log.Hosts, repositories: repositories, deadline: deadline})
	})
	if errors.Is(err, errCodexBusy) && wait == 0 {
		return err
	}
	if err != nil {
		return codexRefusal(err)
	}
	return nil
}
