package srt

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/fsutil"
)

//go:embed raise.mjs
var raiseScript []byte

// launchEnv carries the command's environment to abcd's script, which hands it
// to the command inside the fence.
const launchEnv = "ABCD_FENCE_LAUNCH_ENV"

// systemPath is the PATH of abcd's script, of system folders alone.
const systemPath = "/usr/bin:/bin:/usr/sbin:/sbin"

// Wrap writes the fence's two files and the script into the launch's folder,
// which the launch may not write, and gives the command that runs argv with env
// behind the fence p. The caller starts it in the launch's working directory.
// An error, whatever it is for, leaves none of the launch's folders but a run's
// own, so the caller makes new ones for another wrap. Removal goes by name:
// where the temporary folder is not of the shape abcd makes, nothing is removed.
func (a *Adapter) Wrap(p fence.Policy, argv, env []string) (_ fence.Command, err error) {
	defer func() {
		if err != nil {
			err = errors.Join(err, discard(p))
		}
	}()
	if a.passed == nil {
		return fence.Command{}, errors.New("fence: no fence was checked, so none is put up")
	}
	if p.RunsTests && !a.forTests {
		return fence.Command{}, withOffSwitch(errors.New("fence: this launch runs tests, and the last check was not told that any would, so it tried nothing such a launch goes through"))
	}
	progs, err := a.find(a.admit, p.Write)
	if err != nil {
		return fence.Command{}, withOffSwitch(err)
	}
	if progs.stamp != a.passed.stamp || progs.command != a.passed.command || progs.node != a.passed.node {
		return fence.Command{}, withOffSwitch(errors.New("fence: the runtime or its interpreter is not the one the last check passed, so check it again"))
	}
	return a.wrap(progs, p, argv, env, "", 0)
}

func (a *Adapter) wrap(progs programs, p fence.Policy, argv, env []string, report string, trialPort int) (_ fence.Command, err error) {
	if len(argv) == 0 {
		return fence.Command{}, errors.New("fence: no command to fence")
	}
	if !filepath.IsAbs(p.Folder) || !madeTemp(p.Temp) {
		return fence.Command{}, errors.New("fence: the launch's folders are not ones abcd makes")
	}
	wrapDir := filepath.Dir(p.Temp)
	socket, home := filepath.Join(wrapDir, "s"), filepath.Join(wrapDir, "h")
	if bound := socketBound(); len(socket) > bound {
		return fence.Command{}, fmt.Errorf("fence: %s is %d bytes, and the runtime's sockets need a folder of at most %d", socket, len(socket), bound)
	}

	var id [8]byte
	rand.Read(id[:]) // never fails (crypto/rand)
	at := func(name string) string { return filepath.Join(p.Folder, "wrap-"+hex.EncodeToString(id[:])+"-"+name) }
	settingsPath, rulesPath, scriptPath := at("settings.json"), at("rules.json"), at("raise.mjs")
	upPath := at("up")
	// What decides the fence, and what says it went up, is not the launch's to
	// write, or to read.
	for _, kept := range []string{settingsPath, rulesPath, scriptPath, upPath, socket, home} {
		if within(p.Write, kept) || within(p.Read, kept) {
			return fence.Command{}, fmt.Errorf("fence: %s is where the launch may look, and the fence's own files never are", kept)
		}
	}
	if err := fence.LinksOut(p); err != nil {
		return fence.Command{}, err
	}
	for _, d := range []string{socket, home} {
		if err := fsutil.EnsureRealDir(d, 0o700); err != nil {
			return fence.Command{}, err
		}
	}

	cleanup := func() error {
		errs := []error{discard(p)}
		// A run's folder stays, and keeps all but the wrap's files.
		if !inFence(p.Folder, "checks") {
			for _, f := range []string{settingsPath, rulesPath, scriptPath, upPath} {
				if err := os.Remove(f); !errors.Is(err, os.ErrNotExist) {
					errs = append(errs, err)
				}
			}
		}
		return errors.Join(errs...)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, cleanup())
		}
	}()

	if err := a.writeChecked(settingsPath, settingsFor(p)); err != nil {
		return fence.Command{}, err
	}
	shape := rulesFor(p, a.reader(), report)
	shape.TrialPort, shape.Up = trialPort, upPath
	if err := a.writeChecked(rulesPath, shape); err != nil {
		return fence.Command{}, err
	}
	if err := writeNew(scriptPath, raiseScript); err != nil {
		return fence.Command{}, err
	}

	carried, err := json.Marshal(append([]string{}, env...))
	if err != nil {
		return fence.Command{}, err
	}
	return fence.Command{
		Argv: append([]string{progs.node, scriptPath, settingsPath, rulesPath, progs.library, "--"}, argv...),
		Env: []string{
			"PATH=" + systemPath,
			"HOME=" + home,
			// The runtime's own temporary files, and the launch's, which the
			// runtime sets inside the fence from the second.
			"TMPDIR=" + socket,
			"CLAUDE_CODE_TMPDIR=" + p.Temp,
			launchEnv + "=" + string(carried),
		},
		Up: func() bool {
			fi, err := os.Lstat(upPath)
			return err == nil && fi.Mode().IsRegular()
		},
		Cleanup: cleanup,
	}, nil
}

// madeTemp reports whether temp has the shape fence.NewTempFolder gives.
// Removal goes by name, so nothing of another shape is removed.
func madeTemp(temp string) bool {
	return filepath.IsAbs(temp) && filepath.Base(temp) == "t" && inFence(filepath.Dir(temp), "t")
}

// discard removes a launch's folders: the one holding its temporary folder, and
// its own where the wrap has no run. A run's folder stays.
func discard(p fence.Policy) error {
	if !madeTemp(p.Temp) {
		return nil
	}
	err := fence.RemoveAll(filepath.Dir(p.Temp))
	// A wrap with no run has a folder of its own, which goes whole.
	if filepath.IsAbs(p.Folder) && inFence(p.Folder, "checks") {
		err = errors.Join(err, fence.RemoveAll(p.Folder))
	}
	return err
}

// inFence reports whether dir is one folder of fence/<kind>.
func inFence(dir, kind string) bool {
	parent := filepath.Dir(dir)
	return filepath.Base(parent) == kind && filepath.Base(filepath.Dir(parent)) == "fence"
}

// within reports whether at is one of list, or lies beneath one.
func within(list []string, at string) bool {
	fold := runtime.GOOS == "darwin" || fsutil.CaseFoldingFS()
	for _, root := range list {
		if _, in := fsutil.RelWithin(root, at, fold); in {
			return true
		}
	}
	return false
}

// refused is a program's own report of a path it was kept from.
var refused = regexp.MustCompile(`^([^:]+):(?: line [0-9]+:)? (/.*?): Operation not permitted$`)

// Refusals reads what the programs of a launch said they were refused. It is a
// hint for the launch's record, never a gate, and its silence proves nothing:
// a program need not say anything.
func (a *Adapter) Refusals(stderr, transcript []byte) []fence.Refusal {
	var out []fence.Refusal
	seen := map[fence.Refusal]bool{}
	for _, text := range [][]byte{stderr, transcript} {
		for line := range strings.Lines(string(text)) {
			m := refused.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
			if m == nil {
				continue
			}
			r := fence.Refusal{Tool: m[1], Path: m[2]}
			if !seen[r] && len(out) < maxRefusals {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// maxRefusals bounds the list one launch's output can make.
const maxRefusals = 200
