package runner

// wrap.go is the launch point behind the fence
// (spc-2610161751056096, step 10). Where a launch is to be fenced, the runner
// says what the launch is (a fence.Launch), makes the folders that launch alone
// uses, derives its policy just before the one Wrap it is used for, and starts
// the command the fence gives. The harness's own argv is handed on unchanged.
// What no kind of launch abcd fences describes is refused with reason `fenced`
// before its harness is started.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// wrapFunc puts one command behind the fence: argv and env as they would have
// started, and the command that starts them there. served is the server of the
// launch's load gate, nil where it is served none.
type wrapFunc func(argv, env []string, served *GateServer) (fence.Command, error)

// fenceShell is the shell a fenced harness is given to start: the system's own,
// which lies on the read list.
var fenceShell = "/bin/bash"

// modelEndpoint is where the claude harness sends a model's requests unless the
// launch's environment names another address.
const modelEndpoint = "https://api.anthropic.com"

// TurnFiles are where a fenced interview turn's files lie, each in turn/ of the
// launch's own folder, which the caller made for this one start.
type TurnFiles struct {
	// Folder is the launch's own folder (fence.NewCheckFolder).
	Folder string
	// Brief and Receipt take the request's place for this start.
	Brief, Receipt string
	// Ended is called once the harness has ended, before the fence removes the
	// launch's folders: it keeps what the turn left, or says why it is not to be
	// believed, which ends the launch.
	Ended func() error
}

// fencedKind is what kind of fenced launch req is, or why no kind abcd fences
// describes it. A launch in one directory of abcd's own is judged as that here,
// and derive holds the directory to it.
func fencedKind(req Request) (fence.Kind, error) {
	fi, err := os.Lstat(filepath.Join(req.Dir, ".git"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if req.Turn != nil {
			return "", errors.New("an interview runs in a checkout, and this directory is none")
		}
		return fence.Judge, nil
	case err != nil:
		return "", errors.New("whether the working directory holds a repository could not be told")
	case !fi.IsDir():
		return "", errors.New("the working directory is a linked worktree, and abcd does not yet start an agent inside the fence in one")
	case req.Turn != nil:
		return fence.Interview, nil
	}
	return "", errors.New("the working directory holds a repository of its own, and abcd does not yet start an agent inside the fence in one")
}

// fenceSaid is the last line abcd's own fence script wrote of why, as far as it
// fits, for the person to read. It says nothing of whether the fence went up.
func fenceSaid(stderr []byte) string {
	lines := bytes.Split(bytes.TrimRight(stderr, "\n"), []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if why, ok := bytes.CutPrefix(lines[i], []byte("abcd fence: ")); ok {
			return ": " + string(why[:min(len(why), 300)])
		}
	}
	return ""
}

// fenceDown is the failure of a launch of name whose fence did not report
// itself up: nothing of it was started, or, where the mark that reports it could
// not be written, what had started was ended.
func fenceDown(files fenceFiles, runner, name string, stderr []byte) *Failure {
	said := fenceSaid(stderr)
	if _, why, ok := strings.Cut(said, fence.MarkUnwritten); ok {
		return failAt(ErrNotStarted, runner, ReasonFenced,
			"%s was ended as it started, since abcd could not write the mark that says its fence is up%s; %s",
			name, termsafe.Sanitize(fsutil.RedactHome(why)), files.off())
	}
	return notFenced(files, runner, fmt.Errorf("the fence did not go up for %s%s", name, said))
}

// notFenced is the failure of a launch that asked for the fence and cannot have
// it.
func notFenced(files fenceFiles, runner string, why error) *Failure {
	return failAt(ErrNotStarted, runner, ReasonFenced, "%s, so nothing was started; %s",
		termsafeError(why), files.off())
}

// termsafeError is err as it may be printed.
func termsafeError(err error) string { return termsafe.Sanitize(fsutil.RedactHome(err.Error())) }

// ownDir makes the one directory of a launch that works in none of the
// person's, and gives it by its real path with what removes it. A fenced launch
// gets one below abcd's fence folder, since it may write no shared temporary
// folder; an unfenced one gets one in the system's, as before.
func ownDir(word fenceWord, run, pattern string) (string, func(), error) {
	if word.asked {
		home, err := gitutil.AccountHome()
		if err != nil {
			return "", nil, err
		}
		dir, err := fence.NewWorkFolder(home, run)
		if err != nil {
			return "", nil, err
		}
		return dir, func() { word.left(fence.RemoveAll(filepath.Dir(dir))) }, nil
	}
	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		return "", nil, err
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, err
	}
	return real, func() { _ = os.RemoveAll(dir) }, nil
}

// OwnDir is ownDir for a caller that launches on c: the drain's judge and a
// model-matrix judge.
func (c *Config) OwnDir(run, pattern string) (string, func(), error) {
	return ownDir(c.word(), run, pattern)
}

// fencedProofNames are the variables a walled launch's shell holds behind the
// fence beside the stage's own list: git's settings and the folders abcd sets
// (fencedEnv), and what the fence's runtime sets for its way out, read from the
// version abcd is tested against. A name that is not here fails the proof.
var fencedProofNames = []string{
	"GIT_CONFIG_COUNT", "GIT_CONFIG_KEY_0", "GIT_CONFIG_KEY_1", "GIT_CONFIG_KEY_2",
	"GIT_CONFIG_VALUE_0", "GIT_CONFIG_VALUE_1", "GIT_CONFIG_VALUE_2",
	"DEVELOPER_DIR", "GOTMPDIR", "SSL_CERT_FILE",
	"SANDBOX_RUNTIME", "NODE_USE_ENV_PROXY",
	"ALL_PROXY", "all_proxy", "GRPC_PROXY", "grpc_proxy", "FTP_PROXY", "ftp_proxy",
	"RSYNC_PROXY", "DOCKER_HTTP_PROXY", "DOCKER_HTTPS_PROXY",
	"GIT_SSH_COMMAND", "SRT_SSH_PROXY_COMMAND", "GIT_CONFIG_PARAMETERS",
	"CLOUDSDK_PROXY_TYPE", "CLOUDSDK_PROXY_ADDRESS", "CLOUDSDK_PROXY_PORT",
	"CLOUDSDK_PROXY_USERNAME", "CLOUDSDK_PROXY_PASSWORD",
}

// fencedProofAddresses are the variables whose value behind the fence is the
// address of the launch's own way out, which carries that way's own token. The
// launch's environment is rid of the person's values of them first (fencedEnv).
var fencedProofAddresses = []string{
	"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy",
	"GRPC_PROXY", "grpc_proxy", "FTP_PROXY", "ftp_proxy", "DOCKER_HTTP_PROXY", "DOCKER_HTTPS_PROXY",
}

// start is one fenced start of the claude harness.
type start struct {
	word fenceWord
	kind fence.Kind
	// dir is the working directory, "" for a login status, which names none.
	dir, checkout  string
	abcd, harness  string
	profile, stage string
	declared       []string
	turn           *TurnFiles
	run            string
}

// wrap is how s is put behind the fence, nil where nothing asks for one.
func (s start) wrap() wrapFunc {
	if !s.word.asked {
		return nil
	}
	return func(argv, env []string, served *GateServer) (_ fence.Command, err error) {
		home, err := gitutil.AccountHome()
		if err != nil {
			return fence.Command{}, errors.New("the account's home cannot be told")
		}
		abcd := s.abcd
		// The policy names each file where it lies, through no link.
		if real, err := filepath.EvalSymlinks(abcd); abcd != "" && err == nil {
			abcd = real
		}
		l := fence.Launch{
			Kind: s.kind, Home: home, Dir: s.dir,
			Profile: s.profile, StageHome: s.stage,
			Abcd: abcd, Harness: []string{s.harness}, Shell: fenceShell,
			Hosts: slices.Clone(s.word.hosts),
		}
		if l.Stores, err = launchStores(home); err != nil {
			return fence.Command{}, err
		}
		switch s.kind {
		case fence.Judge, fence.WallProof, fence.LimitProbe:
			l.BriefDir, l.ReceiptDir = s.dir, s.dir
		}
		checkout := s.checkout
		if s.kind == fence.Interview && checkout == "" {
			// An interview runs in the checkout itself.
			checkout = s.dir
		}
		if checkout != "" && (s.kind == fence.Judge || s.kind == fence.Interview) {
			l.Checkout, l.MainCheckout = checkout, checkout
			if main, linked := gitutil.LinkedWorktree(checkout); linked {
				l.MainCheckout = main
			}
		}
		// The launch's own folders, made for this start and for no other. Until the
		// fence has taken them, this function removes what it made.
		taken := false
		defer func() {
			if taken {
				return
			}
			if l.Temp != "" {
				err = errors.Join(err, fence.RemoveAll(filepath.Dir(l.Temp)))
			}
			if l.Folder != "" {
				err = errors.Join(err, fence.RemoveAll(l.Folder))
			}
		}()
		if s.turn != nil {
			l.Folder = s.turn.Folder
			l.BriefDir, l.ReceiptDir = filepath.Dir(s.turn.Brief), filepath.Dir(s.turn.Receipt)
			l.Declared = slices.Clone(s.declared)
		} else if l.Folder, err = fence.NewCheckFolder(home, s.run); err != nil {
			return fence.Command{}, err
		}
		if l.Temp, err = fence.NewTempFolder(home, s.run); err != nil {
			return fence.Command{}, err
		}
		configDir := ""
		if s.profile == "" {
			// A launch on no profile is given a configuration folder of its own,
			// in its temporary folder, which goes with it.
			configDir = filepath.Join(l.Temp, "config")
			if err := os.Mkdir(configDir, 0o700); err != nil {
				return fence.Command{}, err
			}
		}
		if env, err = fencedEnv(env, l.Temp, configDir); err != nil {
			return fence.Command{}, err
		}
		l.Endpoint = modelEndpoint
		if at, ok := envValue(env, "ANTHROPIC_BASE_URL"); ok && at != "" {
			// abcd's own route to a model, which its launch is sealed with.
			l.Endpoint = at
		} else if at := os.Getenv("ANTHROPIC_BASE_URL"); s.profile == "" && at != "" && !atHost(at, claudeHost) {
			// The person's key is for that address, and is given to no other.
			return fence.Command{}, errors.New("ANTHROPIC_BASE_URL names another address than the harness's own, and abcd does not yet give a fenced launch one")
		}
		l.Gate, _ = envValue(env, GateDirEnv)
		policy, err := fence.Derive(l)
		if err != nil {
			return fence.Command{}, err
		}
		if l.Gate != "" {
			if err := keepOwnCheckout(policy.Write, served); err != nil {
				return fence.Command{}, err
			}
		}
		// A refused wrap removes the folders itself.
		taken = true
		fenced, err := s.word.by.Wrap(policy, argv, env)
		if remove := fenced.Cleanup; remove != nil {
			fenced.Cleanup = func() error {
				err := remove()
				s.word.left(err)
				return err
			}
		}
		return fenced, err
	}
}

// keepOwnCheckout refuses the policy of a launch served a gate that may write
// about the checkout abcd runs in: the waiter abcd starts reads the releases
// being cut there. served is the gate's server, which found that checkout before
// the launch; where it could not tell it, the launch is refused. Where abcd runs
// in the launch's own checkout, none is read and nothing is refused.
func keepOwnCheckout(writes []string, served *GateServer) error {
	own, err := served.abcdsCheckout()
	if err != nil {
		return fmt.Errorf("a launch served the load gate is not started where abcd cannot tell its own checkout: %w", err)
	}
	if own == "" {
		return nil
	}
	store := filepath.Join(own, ".git")
	if main, linked := gitutil.LinkedWorktree(own); linked && main != "" {
		store = filepath.Join(main, ".git")
	}
	for _, w := range writes {
		if holdsOnDisk(w, own) || holdsOnDisk(w, store) || holdsOnDisk(store, w) {
			return fmt.Errorf("the launch may write %s, which holds the checkout abcd runs in or lies in its git store", w)
		}
	}
	return nil
}

// holdsOnDisk reports whether inner is outer or lies in it, by what is on disk,
// so a second spelling of a name is caught.
func holdsOnDisk(outer, inner string) bool {
	o, err := os.Stat(outer)
	if err != nil {
		return false
	}
	for at := inner; ; at = filepath.Dir(at) {
		if i, err := os.Stat(at); err == nil && os.SameFile(o, i) {
			return true
		}
		if at == filepath.Dir(at) {
			return false
		}
	}
}

// CheckFence asks by, before a run relies on it, whether it holds here, under
// what every launch of the run is given and refused (fence.CheckPolicy). home is
// the account's own, and hosts the machine's added ones.
func CheckFence(ctx context.Context, by fence.Fence, home string, hosts []string, runsTests bool) (fence.Evidence, error) {
	stores, err := launchStores(home)
	if err != nil {
		return fence.Evidence{}, err
	}
	trial, err := fence.CheckPolicy(home, stores, hosts, runsTests)
	if err != nil {
		return fence.Evidence{}, err
	}
	return by.Check(ctx, Admit, trial)
}

// launchStores are the credential stores a fenced launch is refused beside the
// fence's own list: the sign-in folders of the harnesses abcd starts, and the
// files a tool keeps a credential abcd was pointed at. They only ever add to
// what is refused.
func launchStores(home string) ([]string, error) {
	stores := []string{abcdhome.Path(home, codexLeaf), filepath.Join(home, ".codex")}
	if at := os.Getenv("CODEX_HOME"); filepath.IsAbs(at) {
		stores = append(stores, filepath.Clean(at))
	}
	files, err := credential.PointedFiles(home)
	if err != nil {
		return nil, errors.New("the index of where credentials are kept could not be read, so the stores it names could not be refused")
	}
	return append(stores, files...), nil
}

// The system a fenced environment is made for, and where Apple's starter for git
// and the folder behind it lie; a test stands each in.
var (
	fenceOS          = runtime.GOOS
	appleGit         = "/usr/bin/git"
	commandLineTools = "/Library/Developer/CommandLineTools"
)

// systemCertificates is macOS's certificate file, which a program reads its
// roots from in place of the trust service a fence keeps it from.
const systemCertificates = "/etc/ssl/cert.pem"

// fencedGitSettings are what a fenced launch's git is told whatever its files
// say: no background collection or maintenance, which writes where the fence
// refuses, and no signing, whose key it cannot read.
var fencedGitSettings = [][2]string{
	{"gc.auto", "0"},
	{"maintenance.auto", "false"},
	{"commit.gpgsign", "false"},
}

// fenceKey is the one variable of the person's a fenced launch on no profile is
// given beside the walled list: print mode signs in with it, and with no login.
const fenceKey = "ANTHROPIC_API_KEY"

// fencedCarry is what a fenced launch is given of env, the person's own
// environment: what a walled launch carries, and where the launch signs in with
// the person's key, that key.
func fencedCarry(env []string, signsIn bool) []string {
	out := stageEnv(env)
	if signsIn {
		if v, ok := envValue(env, fenceKey); ok {
			out = append(out, fenceKey+"="+v)
		}
	}
	return out
}

// FenceLeftOut names, in order, the variables of environ a fenced launch is not
// given, or is given with another value, and never a value. The temporary
// folder, which is each launch's own, is not named. walled is a run whose
// launches sign in on a profile and are handed no key.
func FenceLeftOut(environ []string, walled bool) []string {
	given := fencedCarry(environ, !walled)
	// An environment the fence cannot make starts nothing, and the launch says
	// why.
	if launched, err := fencedEnv(given, "/launch-temp", ""); err == nil {
		given = launched
	}
	var out []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if name == "" || slices.Contains(fencedTemps, name) {
			continue
		}
		was, _ := envValue(environ, name)
		if now, ok := envValue(given, name); !ok || now != was {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// droppedInside are the variables of the launch's environment the fence sets
// itself, or that would point a program at a proxy or a command the fence does
// not let it use.
var droppedInside = []string{
	"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "FTP_PROXY", "GRPC_PROXY",
	"RSYNC_PROXY", "DOCKER_HTTP_PROXY", "DOCKER_HTTPS_PROXY", "GIT_SSH_COMMAND", "GIT_CONFIG_PARAMETERS",
}

// fencedTemps name a launch's temporary folder.
var fencedTemps = []string{"TMPDIR", "GOTMPDIR", "CLAUDE_CODE_TMPDIR"}

// certificateSettings name certificate files and folders.
var certificateSettings = []string{"SSL_CERT_FILE", "SSL_CERT_DIR", "NODE_EXTRA_CA_CERTS"}

// fencedEnv is env as a fenced launch is started with it: its temporary folder
// over the parent's, the certificate file and the git folder macOS needs, git's
// settings, and no certificate setting that names what the launch may not read.
// configDir, where given, is the harness's configuration folder.
func fencedEnv(env []string, temp, configDir string) ([]string, error) {
	out := slices.Clone(env)
	out = slices.DeleteFunc(out, func(kv string) bool {
		name, value, _ := strings.Cut(kv, "=")
		if value != "" && slices.Contains(certificateSettings, name) {
			return slices.ContainsFunc(filepath.SplitList(value), func(p string) bool { return !fence.ReadByEveryLaunch(p) })
		}
		return slices.Contains(droppedInside, strings.ToUpper(name))
	})
	for _, name := range fencedTemps {
		out = setEnv(out, name, temp)
	}
	if configDir != "" {
		out = setEnv(out, "CLAUDE_CONFIG_DIR", configDir)
	}
	if fenceOS == "darwin" {
		out = setEnv(out, "SSL_CERT_FILE", systemCertificates)
		starter, err := gitIsApplesStarter(out)
		if err != nil {
			return nil, err
		}
		if starter {
			// The starter looks for its tools through a service the fence refuses.
			if !fsutil.IsRealDir(commandLineTools) {
				return nil, errors.New("git here is Apple's starter, and the fence needs the folder " + commandLineTools +
					", which is not there; install the Command Line Tools with `xcode-select --install`")
			}
			out = setEnv(out, "DEVELOPER_DIR", commandLineTools)
		}
	}
	count := 0
	if at, ok := envValue(out, "GIT_CONFIG_COUNT"); ok {
		n, err := strconv.Atoi(at)
		if err != nil || n < 0 || n > 1000 {
			return nil, errors.New("GIT_CONFIG_COUNT in the launch's environment is not a count")
		}
		count = n
	}
	for _, s := range fencedGitSettings {
		i := strconv.Itoa(count)
		out = setEnv(out, "GIT_CONFIG_KEY_"+i, s[0])
		out = setEnv(out, "GIT_CONFIG_VALUE_"+i, s[1])
		count++
	}
	return setEnv(out, "GIT_CONFIG_COUNT", strconv.Itoa(count)), nil
}

// gitIsApplesStarter reports whether the git the launch's PATH finds is Apple's
// starter.
func gitIsApplesStarter(env []string) (bool, error) {
	path, _ := envValue(env, "PATH")
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		at := filepath.Join(dir, "git")
		fi, err := os.Stat(at)
		if err != nil || fi.IsDir() || fi.Mode().Perm()&0o111 == 0 {
			continue
		}
		real, err := filepath.EvalSymlinks(at)
		if err != nil {
			return false, errors.New("the git on PATH could not be examined")
		}
		return real == appleGit, nil
	}
	return false, nil
}

// envValue is the value env gives name, the last where it is given twice.
func envValue(env []string, name string) (string, bool) {
	for i := len(env) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(env[i], name+"="); ok {
			return v, true
		}
	}
	return "", false
}

// setEnv is env with name set to value and to nothing else.
func setEnv(env []string, name, value string) []string {
	env = slices.DeleteFunc(env, func(kv string) bool { return strings.HasPrefix(kv, name+"=") })
	return append(env, name+"="+value)
}
