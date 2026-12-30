package writewall

// The second shape of rules the wall starts a command under: the Protection
// refuses a fixed list and lets the rest through, and a Confinement refuses
// everything but reading the system's own programs and writing one folder. It
// is what a trial of shell lines runs under (iss-2612170710530084).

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
	// Homes are the homes nothing is read below, whatever Reads says, but for
	// what lies in Folder.
	Homes []string
}

// Confiner is a wall that can confine a command. An error is Wall.Wrap's: a
// *CannotError says no confinement can be put around a command from here.
type Confiner interface {
	Confine(ctx context.Context, c Confinement, argv []string) ([]string, error)
}

// SystemReads are the places a confined command reads besides its folder: the
// system's own programs, libraries and settings. No tool a person installed is
// among them, and no developer tool.
func SystemReads() []string {
	return []string{
		"/bin", "/sbin", "/usr/bin", "/usr/sbin", "/usr/lib", "/usr/libexec", "/usr/share",
		"/System/Library", "/private/var/db/dyld", "/private/var/select", "/private/etc", "/dev",
	}
}

// confinedRules is the profile's fixed text. Everything not named is refused,
// the network and every request to another process among it. A file's name,
// size and kind are still looked up anywhere, which starting a program needs.
const confinedRules = `(version 1)
(deny default)
(allow process-fork)
(allow process-exec)
(allow signal (target same-sandbox))
(allow process-info* (target same-sandbox))
(allow sysctl-read)
(allow file-read-metadata)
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
//
// The service manager's control program is refused by name: what it prints of
// the account's running services is not this command's to read.
func confinedProfile(c Confinement) (string, []string) {
	var params []string
	param := func(path string) string {
		name := "P" + strconv.Itoa(len(params)/2)
		params = append(params, "-D", name+"="+path)
		return fmt.Sprintf("(subpath (param %q))", name)
	}
	var b strings.Builder
	b.WriteString(confinedRules)
	b.WriteString("(allow file-read* (literal \"/\")")
	for _, p := range c.Reads {
		b.WriteString(" " + param(p))
	}
	b.WriteString(")\n")
	for _, h := range bothSpellings(c.Homes) {
		fmt.Fprintf(&b, "(deny file-read-data %s)\n", param(h))
	}
	// The read of a file's contents is named too: a home's refusal names that
	// operation, and a rule naming only file-read* does not lift it, so a
	// folder below a home could be written and not read.
	fmt.Fprintf(&b, "(allow file-read* file-read-data file-write* %s)\n", param(c.Folder))
	b.WriteString("(allow file-write-data (literal \"/dev/null\"))\n")
	b.WriteString("(deny file-read-data process-exec* (literal \"/bin/launchctl\"))\n")
	return b.String(), params
}

// ProveConfined is the proof a confinement is run through before anything else
// is: nil only where a write inside the folder lands and is read back and,
// outside it, neither a write, a read, a listing of a home nor a connection gets
// through. Each try is
// a touch, a read or a listing, so it does no harm where nothing is refused.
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

	try := func(argv ...string) (string, error) {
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
	// refused is a try the system turned away: the program ran and failed.
	refused := func(what string, argv ...string) error {
		out, err := try(argv...)
		var turned *turnedAway
		switch {
		case err == nil:
			return fmt.Errorf("the sandbox does not hold: %s outside its folder got through", what)
		case !errors.As(err, &turned):
			return fmt.Errorf("the sandbox could not be tried (%s): %w", what, err)
		case strings.Contains(out, mark):
			return fmt.Errorf("the sandbox does not hold: %s outside its folder got through", what)
		}
		return nil
	}

	if out, err := try("/usr/bin/touch", inside); err != nil {
		return fmt.Errorf("a write inside the sandbox's folder did not land: %s", firstLine([]byte(out), err))
	}
	if _, err := os.Lstat(inside); err != nil {
		return errors.New("a write inside the sandbox's folder did not land")
	}
	if out, err := try("/bin/cat", inside); err != nil {
		return fmt.Errorf("a read inside the sandbox's folder did not work: %s", firstLine([]byte(out), err))
	}
	if err := refused("a write", "/usr/bin/touch", beside); err != nil {
		return err
	}
	if _, err := os.Lstat(beside); err == nil {
		return errors.New("the sandbox does not hold: a write outside its folder got through")
	}
	if err := refused("a read", "/bin/cat", canary); err != nil {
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
	return refused("a connection", "/usr/bin/nc", "-z", "-w", "2", "127.0.0.1", port)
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
