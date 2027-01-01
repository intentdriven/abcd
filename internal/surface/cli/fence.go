package cli

// fence.go is the front doors' part of spc-2610161751056096 step 8: before a
// run's first launch, a run that asks for the fence is refused where it cannot
// have it, and a run whose machine switched it off says so once. A run whose
// roles all stay on the host is not judged.

import (
	"context"
	"errors"
	"fmt"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/fence/srt"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// loopRoles are the roles a build or a step may hand to a runner, and
// drainRoles a drain's.
var (
	loopRoles  = []string{loop.RoleImplementer, loop.RoleRuthless, loop.RoleSecurity, loop.RoleAuditor, loop.RoleJudge}
	drainRoles = append([]string{loop.RoleDrainJudge}, loopRoles...)
)

// fenceInstallCommand is the install the offer names and runs.
const fenceInstallCommand = "npm install -g " + srt.InstallSpec

// fenceInstallTimeout bounds that install.
const fenceInstallTimeout = 5 * time.Minute

// The system, and what is asked of the machine; a test stands each in.
var (
	fenceGOOS = runtime.GOOS
	// fenceNotYet is why no run on goos can be fenced yet, "" where one can.
	// macOS's is emptied on top of step 11 of the plan, after the trials
	// (dcn-2612311425092979), and Linux's by step 33.
	fenceNotYet = func(goos string) string {
		switch goos {
		case "darwin":
			return "abcd does not yet start an agent inside the fence"
		case "linux":
			return "abcd has no Linux fence yet"
		}
		return "abcd has no fence for this system"
	}
	// The programs are admitted by the runner's own rule, then the trial runs
	// in the account's own home.
	fenceCheck = func(ctx context.Context, cfg *runner.Config, repo string, runsTests bool) (fence.Fence, fence.Evidence, error) {
		home, err := gitutil.AccountHome()
		if err != nil {
			return nil, fence.Evidence{}, fmt.Errorf("the account's home cannot be told: %w", err)
		}
		// The runtime and its interpreter are refused in or around any folder a
		// launch of the run may write.
		a := fenceAdapter(home, fenceGuards(repo), append(append(fenceGuards(repo),
			abcdhome.Path(home, "worktrees"), abcdhome.Path(home, gitutil.FenceFolder)), runner.WalledFolders(home)...))
		ev, err := runner.CheckFence(ctx, a, home, cfg.Sandbox().Hosts, runsTests)
		return a, ev, err
	}
	// fenceAdapter is the fence the run is checked with and started through.
	fenceAdapter = func(home string, guards, writable []string) fence.Fence {
		return &srt.Adapter{Home: home, Guards: guards, Writable: writable}
	}
	fenceRuntimeMissing = func(repo string) bool {
		_, err := runner.Admit(srt.Name, fenceGuards(repo)...)
		return errors.Is(err, runner.ErrNotOnPath)
	}
	fenceInstall = func(ctx context.Context, cmd *cobra.Command, repo string) error {
		guards := fenceGuards(repo)
		env, err := fenceInstallEnv(os.Environ(), guards)
		if err != nil {
			return err
		}
		out, err := runner.Exec(ctx, runner.Command{Name: "npm", Args: []string{"install", "-g", srt.InstallSpec},
			Guards: guards, Env: env, Timeout: fenceInstallTimeout})
		for _, said := range [][]byte{out.Stdout, out.Stderr} {
			if len(said) > 0 {
				w := cmd.ErrOrStderr()
				fmt.Fprintln(w, wholeLines(summaryFrame(w, false), fsutil.RedactHome(string(said))))
			}
		}
		return err
	}
	// fenceGoOld reports whether the go of a Go project is one whose module
	// downloads fail inside the fence on macOS.
	fenceGoOld = func(ctx context.Context, repo string) bool {
		if _, err := os.Stat(filepath.Join(repo, "go.mod")); err != nil {
			return false
		}
		out, err := runner.Exec(ctx, runner.Command{Name: "go", Args: []string{"env", "GOVERSION"}, Dir: repo,
			Guards: fenceGuards(repo), Timeout: fenceGoTimeout})
		v := strings.TrimSpace(string(out.Stdout))
		return err == nil && version.IsValid(v) && version.Compare(v, "go1.27") < 0
	}
)

// fenceGoTimeout bounds the question of go's version.
const fenceGoTimeout = 30 * time.Second

// fenceGuards are the folders the check and the install keep out of: the
// working tree and the main checkout it belongs to.
func fenceGuards(repo string) []string {
	guards := []string{repo}
	if main, linked := gitutil.LinkedWorktree(repo); linked {
		guards = append(guards, main)
	}
	return guards
}

// fenceInstallNames are what the install carries of the person's environment:
// what npm needs of a shell, the locale, the temporary folder, and the proxy and
// certificate settings. Nothing else reaches npm or the scripts it runs.
var fenceInstallNames = []string{
	"HOME", "USER", "LOGNAME", "SHELL", "TERM", "TMPDIR", "LANG",
	"LC_ALL", "LC_COLLATE", "LC_CTYPE", "LC_MESSAGES", "LC_MONETARY", "LC_NUMERIC", "LC_TIME",
	"NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE", "SSL_CERT_DIR",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
}

// fenceInstallEnv is the change the install's environment takes: every variable
// off fenceInstallNames is taken out, as is a proxy address that holds a
// password, and PATH is led by the admitted node and holds no folder of a
// guarded one, since npm and the scripts it runs look node up there.
func fenceInstallEnv(environ, guards []string) ([]string, error) {
	node, err := runner.Admit("node", guards...)
	if err != nil {
		return nil, fmt.Errorf("the install runs npm on node: %w", err)
	}
	var env []string
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		if name == "PATH" {
			path := []string{filepath.Dir(node)}
			for _, dir := range filepath.SplitList(value) {
				if filepath.IsAbs(dir) && !insideAny(dir, guards) {
					path = append(path, dir)
				}
			}
			env = append(env, "PATH="+strings.Join(path, string(os.PathListSeparator)))
			continue
		}
		proxy := strings.HasSuffix(strings.ToUpper(name), "_PROXY")
		if !slices.Contains(fenceInstallNames, name) || (proxy && strings.Contains(value, "@")) {
			env = append(env, name)
		}
	}
	return env, nil
}

// insideAny reports whether dir, as written or where its links lead, is one of
// roots or lies in one.
func insideAny(dir string, roots []string) bool {
	for _, root := range roots {
		for _, d := range []string{filepath.Clean(dir), fsutil.RealExistingPath(dir)} {
			for _, r := range []string{filepath.Clean(root), fsutil.RealExistingPath(root)} {
				if fsutil.PathWithin(d, r, fsutil.CaseFoldingFS()) {
					return true
				}
			}
		}
	}
	return false
}

// fenceAsk is what a front door says of its run.
type fenceAsk struct {
	prefix, repo string
	// checks is a run that runs a full check of its own, and tests one that
	// starts an agent that runs tests.
	checks, tests bool
	// noOffer is a run that installs nothing: one answered in advance, or one
	// that started itself again.
	noOffer bool
	// walled is a run whose agents sign in on a profile and are handed no key.
	walled bool
}

// fenceRefusal is why a run may not start and what to do next.
type fenceRefusal struct{ reason, remedy string }

// fenceRun judges a run that starts agents, before anything is created. It
// returns cfg carrying the check's evidence where the check passed, cfg as it
// is where nothing is to be fenced, and otherwise the refusal.
func fenceRun(cmd *cobra.Command, cfg *runner.Config, a fenceAsk) (*runner.Config, *fenceRefusal) {
	w := cmd.ErrOrStderr()
	switch cfg.Sandbox().Off {
	case runner.OffUnset:
		return cfg, nil
	case runner.OffTrue:
		fenceSayUnfenced(w, a.prefix)
		return cfg, nil
	}
	asked := cfg.FenceAsked()
	off := cfg.FenceSwitchOff() + " to run without a fence"
	if why := fenceNotYet(fenceGOOS); why != "" {
		return nil, &fenceRefusal{asked + ", and " + why, off}
	}
	by, ev, err := fenceCheck(cmd.Context(), cfg, a.repo, a.tests)
	if err != nil && !a.noOffer && fenceRuntimeMissing(a.repo) && offerFence(cmd, a) {
		by, ev, err = fenceCheck(cmd.Context(), cfg, a.repo, a.tests)
	}
	if err != nil {
		remedy := off
		if fenceRuntimeMissing(a.repo) {
			remedy = "install it with `" + fenceInstallCommand + "`, or " + off
		}
		return nil, &fenceRefusal{asked + ", and the fence does not hold on this machine: " +
			termsafe.Sanitize(fsutil.RedactHome(err.Error())), remedy}
	}
	if ev.Warning != "" {
		fmt.Fprintf(w, "%s: warning: %s\n", a.prefix, wholeField(summaryFrame(w, false), ev.Warning))
	}
	fenceSayFenced(cmd, a)
	say := func(line string) { fmt.Fprintf(w, "%s: %s\n", a.prefix, line) }
	return cfg.Telling(say).WithFence(by, ev), nil
}

// fencedSaid marks a command that has said what a fenced run is told.
const fencedSaid = "abcd.fenced-said"

// fenceSayFenced says, once, what a person is told as a fenced run starts: what
// of it is not fenced, and what the fence leaves open where its agents run
// tests (spc-2610161751056096, "Ports on this computer").
func fenceSayFenced(cmd *cobra.Command, a fenceAsk) {
	if cmd.Annotations[fencedSaid] != "" {
		return
	}
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[fencedSaid] = "yes"
	w := cmd.ErrOrStderr()
	say := func(line string) { fmt.Fprintf(w, "%s: %s\n", a.prefix, line) }
	// The limit ruled to be said to every fenced run (dcn-2612311146337555).
	say("an agent inside the fence can start a background service already installed on your account, " +
		"and what that service does is not held by the fence")
	if left := runner.FenceLeftOut(os.Environ(), a.walled); len(left) > 0 {
		say("a fenced agent is not given these variables of your environment, or is given them with another value: " +
			termsafe.Sanitize(strings.Join(left, ", ")))
	}
	if a.checks {
		say("the run's full check runs unfenced")
	}
	if !a.tests {
		return
	}
	say("an agent that runs tests can reach any server that starts listening on this computer after the agent's fence went up, " +
		"for as long as that server runs; a server that passes traffic on takes the agent past the list of hosts it may reach")
	say("where this computer's firewall lets it, a computer nearby may connect to a server a test is listening with")
	say("an agent listening on a free port that abcd's list does not name receives whatever you later send to that port")
	if fenceGOOS == "darwin" && fenceGoOld(cmd.Context(), a.repo) {
		say("this go is older than 1.27, so a module that is missing from your module cache cannot be fetched inside the fence")
	}
}

// fenceSayUnfenced says that a run's agents start without the fence, and where
// that was set.
func fenceSayUnfenced(w io.Writer, prefix string) {
	fmt.Fprintf(w, "%s: the agents this run starts are not fenced: runner.sandbox.off is true in %s\n",
		prefix, abcdhome.Display("config.json"))
}

// fenceNotice is what a command says of the fence for agents the loop does not
// start, a matrix run's copies and judges and a Codex review asked for by hand:
// the notices of the configuration and of its roots, and, where the machine
// switched the fence off, that line. A run that asks for the fence is refused by
// the launch itself, before anything of it is claimed or sent. A configuration
// that does not load is the run's to report, and the notes of its roots are said
// all the same. noted is a run that has said those notes already, as an
// experiment's screens do with the plan they show, so none is said twice.
//
// fenced is the word on the fence this read of the configuration gave, which a
// matrix run is held to (matrix.Told); ok is false where none was read.
func fenceNotice(cmd *cobra.Command, prefix, repo string, noted bool) (fenced, ok bool) {
	roots, notes := layered.RootsFor(repo)
	if !noted {
		for _, n := range notes {
			fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
		}
	}
	cfg, err := runner.Load(roots)
	if err != nil {
		return false, false
	}
	printRunnerDiagnostics(cmd, cfg)
	if cfg.Sandbox().Off == runner.OffTrue {
		fenceSayUnfenced(cmd.ErrOrStderr(), prefix)
	}
	return cfg.Fenced(), true
}

// offerFence asks to install the runtime that makes the fence, and installs it
// only on a typed yes. Only a person at a terminal with no host session is
// asked, so no agent's answer and no flag installs anything.
func offerFence(cmd *cobra.Command, a fenceAsk) bool {
	if c := readCaller(); !c.terminal || c.look.state != noHostSession {
		return false
	}
	w := cmd.ErrOrStderr()
	fmt.Fprintf(w, "%s: the program that makes the fence, %s, is not installed. To install it abcd would run:\n  %s\n",
		a.prefix, srt.Name, fenceInstallCommand)
	fmt.Fprintln(w, "The install runs with your own rights, and may run install scripts of the package and of what it depends on; "+
		"only the package's own version is fixed.")
	if !ask.NewLines(cmd.InOrStdin()).Confirm(w, "Install it now? [y/N] ") {
		return false
	}
	if err := fenceInstall(cmd.Context(), cmd, a.repo); err != nil {
		fmt.Fprintf(w, "%s: the install did not finish: %s\n", a.prefix, wholeField(summaryFrame(w, false), fsutil.RedactHome(err.Error())))
		return false
	}
	return true
}

// fenceBuild is fenceLoop for a build or a step, whose run may only plan a
// draft: plans says whether it does, and such a run hands no role to a runner,
// so it is not judged.
func fenceBuild(cmd *cobra.Command, cfg *runner.Config, prefix, repo string, plans func() (bool, error)) (*runner.Config, error) {
	if !cfg.Launches(loopRoles...) {
		return cfg, nil
	}
	if only, err := plans(); err != nil || only {
		return cfg, err
	}
	return fenceLoop(cmd, cfg, prefix, repo, loopRoles)
}

// fenceLoop is fenceRun for a build, a step or a drain: nothing is judged where
// none of roles is routed to a runner, and a refusal is the loop's.
func fenceLoop(cmd *cobra.Command, cfg *runner.Config, prefix, repo string, roles []string) (*runner.Config, error) {
	if !cfg.Launches(roles...) {
		return cfg, nil
	}
	fenced, no := fenceRun(cmd, cfg, fenceAsk{prefix: prefix, repo: repo, checks: true, tests: cfg.Launches(loop.RoleImplementer)})
	if no != nil {
		return nil, &loop.Refusal{Stage: "fence", Reason: no.reason, Remedy: no.remedy + "; nothing was started"}
	}
	return fenced, nil
}
