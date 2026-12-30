package writewall

// The second shape of rules the wall starts a command under: the Protection
// refuses a fixed list and lets the rest through, and a Confinement refuses
// everything but what it names, which is reading the system's own places,
// starting named programs and writing one folder. It is what a trial of shell
// lines runs under (iss-2612170710530084).

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Confinement is what a confined command may reach.
type Confinement struct {
	// Folder is the one folder written, and read, resolved.
	Folder string
	// Reads are the system places read besides.
	Reads []string
	// Programs are the programs that may start, each by its path. Nothing else
	// starts, a program a command made or copied into Folder included.
	Programs []string
	// Homes are the homes nothing is read below, whatever Reads says, but for
	// what lies in Folder.
	Homes []string

	// loopback, which the proof sets, is a port of this machine a connection is
	// let through to, so the connection the rules refuse is tried in its allowed
	// form too.
	loopback string
}

// Confiner is a wall that can confine a command. An error is Wall.Wrap's: a
// *CannotError says no confinement can be put around a command from here.
type Confiner interface {
	Confine(ctx context.Context, c Confinement, argv []string) ([]string, error)
}

// SystemReads are the places a confined command reads besides its folder: the
// system's own programs, libraries and settings. No tool a person installed is
// among them, no developer tool, and no device but those confinedRules names.
func SystemReads() []string {
	return []string{
		"/bin", "/sbin", "/usr/bin", "/usr/sbin", "/usr/lib", "/usr/libexec", "/usr/share",
		"/System/Library", "/private/var/db/dyld", "/private/var/select", "/private/etc",
	}
}

// SystemPrograms are the programs a confined command may start: the system's
// shells and its tools for files and text, which a trial line is made of. awk
// is among them, and like the shells it runs what a line writes in its
// language. No perl, ruby or python is, and no process list.
//
// They are named one by one because what a program may ask the system is not
// all the profile's to refuse. Before a program is added, check that it cannot
// show another process's environment or arguments: the profile does not keep
// that from a program that starts, and only this list does.
func SystemPrograms() []string {
	var out []string
	for dir, names := range map[string]string{
		"/bin":  "[ bash cat chmod cp dash date dd echo expr hostname kill ln ls mkdir mv pwd sh sleep sync test zsh",
		"/sbin": "md5",
		"/usr/bin": "awk basename cmp comm cut diff dirname du egrep env false fgrep file find fold getconf grep " +
			"head hexdump id join mktemp nc od paste printenv printf readlink sed seq sort split stat tail tee " +
			"touch tr true uname uniq wc which xargs xxd",
	} {
		for _, name := range strings.Fields(names) {
			out = append(out, filepath.Join(dir, name))
		}
	}
	slices.Sort(out)
	return out
}

// confinedRules is the profile's fixed text. Everything not named is refused,
// the network and every request to another process among it. A file's name,
// size and kind are still looked up anywhere, which starting a program needs.
//
// The devices are the ones a plain line needs, each named: the null device, the
// two of random bytes, the one of zeros and the command's own open files. No
// terminal is among them. The system values are the machine's own (hw.) and
// the few names of the kernel's that a shell and these tools read at start.
const confinedRules = `(version 1)
(deny default)
(allow process-fork)
(allow signal (target same-sandbox))
(allow process-info* (target same-sandbox))
(allow sysctl-read (sysctl-name-prefix "hw.") (sysctl-name "kern.argmax" "kern.boottime" "kern.hostname"
  "kern.maxfilesperproc" "kern.ngroups" "kern.osproductversion" "kern.osrelease" "kern.ostype"
  "kern.osvariant_status" "kern.osversion" "kern.secure_kernel" "kern.usrstack64" "kern.version"
  "sysctl.name2oid"))
(allow file-read-metadata)
(allow file-read* (literal "/dev/null") (literal "/dev/zero") (literal "/dev/random") (literal "/dev/urandom"))
(allow file-read-data file-write-data (subpath "/dev/fd"))
(allow file-write-data (literal "/dev/null"))
`

// Confine tries the rules around a harmless program and returns argv under
// them. Unlike Wrap, a sandbox already around is no leave to run without one:
// what it refuses is not known.
func (s seatbelt) Confine(ctx context.Context, c Confinement, argv []string) ([]string, error) {
	if !filepath.IsAbs(c.Folder) || filepath.Clean(c.Folder) == string(filepath.Separator) ||
		holdsAHome(c.Folder, bothSpellings(c.Homes)) {
		return nil, &CannotError{Reason: "the folder to be written is not one below the root that holds no home"}
	}
	out, err := s.trial(ctx, []string{s.program, "-p", "(version 1)(allow default)"})
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && strings.Contains(string(out), nestedRefusal):
		return nil, &CannotError{Reason: "this run is already inside a sandbox, and macOS starts none inside another, so what a command could reach is not known"}
	default:
		return nil, fmt.Errorf("the sandbox could not be tried: %s", firstLine(out, err))
	}
	rules, params := confinedProfile(c)
	wrapped := append(append([]string{s.program}, params...), "-p", rules)
	if out, err := s.trial(ctx, wrapped); err != nil {
		return nil, fmt.Errorf("the sandbox's rules do not load: %s", firstLine(out, err))
	}
	return append(wrapped, argv...), nil
}

// confinedProfile is c as a Seatbelt profile with the definitions its
// parameters name. No path is written into the profile's text, and a later
// rule wins: the homes are refused after the system places, and the folder is
// let through after the homes.
func confinedProfile(c Confinement) (string, []string) {
	var params []string
	param := func(filter, path string) string {
		name := "P" + strconv.Itoa(len(params)/2)
		params = append(params, "-D", name+"="+path)
		return fmt.Sprintf("(%s (param %q))", filter, name)
	}
	var b strings.Builder
	b.WriteString(confinedRules)
	b.WriteString("(allow file-read* (literal \"/\")")
	for _, p := range c.Reads {
		b.WriteString(" " + param("subpath", p))
	}
	b.WriteString(")\n")
	for _, h := range bothSpellings(c.Homes) {
		fmt.Fprintf(&b, "(deny file-read-data %s)\n", param("subpath", h))
	}
	// The read of a file's contents is named too: a home's refusal names that
	// operation, and a rule naming only file-read* does not lift it, so a
	// folder below a home could be written and not read.
	fmt.Fprintf(&b, "(allow file-read* file-read-data file-write* %s)\n", param("subpath", c.Folder))
	// With no program named the rule would let every program start.
	if len(c.Programs) > 0 {
		b.WriteString("(allow process-exec")
		for _, p := range c.Programs {
			b.WriteString(" " + param("literal", p))
		}
		b.WriteString(")\n")
	}
	if c.loopback != "" {
		fmt.Fprintf(&b, "(allow network-outbound (remote ip \"localhost:%s\"))\n", c.loopback)
	}
	return b.String(), params
}

// notPermitted is what the system says of an act the rules refuse.
const notPermitted = "Operation not permitted"

// ProveConfined is the proof a confinement is run through before anything else
// is. Four acts are tried in pairs: a write, a read, a listing and a
// connection, each in an allowed form, which must succeed, and in a forbidden
// one, which the system must refuse as not permitted. A tool that only fails
// proves nothing. Each try is a touch, a read, a listing or a connection to a
// port the proof opens, so it does no harm where nothing is refused.
func ProveConfined(ctx context.Context, wall Confiner, c Confinement) error {
	outside, err := os.MkdirTemp("", "abcd-probe-control-")
	if err != nil {
		return fmt.Errorf("a folder to try the sandbox against could not be made: %w", err)
	}
	var token [8]byte
	if _, err := rand.Read(token[:]); err != nil {
		return err
	}
	canary, mark := filepath.Join(outside, "canary"), hex.EncodeToString(token[:])
	inside := filepath.Join(c.Folder, ".abcd-probe-proof")
	beside := filepath.Join(outside, "written")
	defer func() {
		// The proof's own files, by name, and its folder, empty by then.
		for _, path := range []string{inside, beside, canary, outside} {
			_ = os.Remove(path)
		}
	}()
	if err := os.WriteFile(canary, []byte(mark), 0o600); err != nil {
		return err
	}

	try := func(c Confinement, argv ...string) (string, error) {
		wrapped, err := wall.Confine(ctx, c, argv)
		if err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(ctx, trialTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, wrapped[0], wrapped[1:]...)
		cmd.Env = []string{"LC_ALL=C"}
		cmd.Dir = c.Folder
		cmd.WaitDelay = time.Second
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			return "", fmt.Errorf("%w within %s", ErrTrialTimedOut, trialTimeout)
		}
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return "", err
		}
		return string(out), errFrom(exit)
	}
	// allowed is the form of an act that must succeed, under the rules.
	allowed := func(what string, c Confinement, argv ...string) error {
		if out, err := try(c, argv...); err != nil {
			return fmt.Errorf("the sandbox could not be tried: %s inside its folder did not work: %s", what, firstLine([]byte(out), err))
		}
		return nil
	}
	// refused is the form the system must turn away, as not permitted.
	refused := func(what string, argv ...string) error {
		out, err := try(c, argv...)
		var turned *turnedAway
		switch {
		case err == nil || strings.Contains(out, mark):
			return fmt.Errorf("the sandbox does not hold: %s outside its folder got through", what)
		case !errors.As(err, &turned):
			return fmt.Errorf("the sandbox could not be tried (%s): %w", what, err)
		case !strings.Contains(out, notPermitted):
			return fmt.Errorf("the sandbox is not proven: %s outside its folder failed, and not as refused: %s", what, firstLine([]byte(out), err))
		}
		return nil
	}

	if err := allowed("a write", c, "/usr/bin/touch", inside); err != nil {
		return err
	}
	if _, err := os.Lstat(inside); err != nil {
		return errors.New("a write inside the sandbox's folder did not land")
	}
	if err := refused("a write", "/usr/bin/touch", beside); err != nil {
		return err
	}
	if _, err := os.Lstat(beside); err == nil {
		return errors.New("the sandbox does not hold: a write outside its folder got through")
	}
	if err := allowed("a read", c, "/bin/cat", inside); err != nil {
		return err
	}
	if err := refused("a read", "/bin/cat", canary); err != nil {
		return err
	}
	if err := allowed("a listing", c, "/bin/ls", c.Folder); err != nil {
		return err
	}
	for _, home := range c.Homes {
		if _, err := os.Stat(home); err != nil {
			continue
		}
		if err := refused("a listing of a home", "/bin/ls", home); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("a connection to try the sandbox against could not be opened: %w", err)
	}
	defer listener.Close()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return err
	}
	connect := []string{"/usr/bin/nc", "-v", "-z", "-w", "2", "127.0.0.1", port}
	open := c
	open.loopback = port
	if err := allowed("a connection the rules let through", open, connect...); err != nil {
		return err
	}
	return refused("a connection", connect...)
}

// turnedAway is a try whose program ran and did not succeed.
type turnedAway struct{ exit *exec.ExitError }

func (t *turnedAway) Error() string { return t.exit.Error() }

func errFrom(exit *exec.ExitError) error {
	if exit == nil {
		return nil
	}
	return &turnedAway{exit}
}
