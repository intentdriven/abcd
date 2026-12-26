package writewall

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// sandboxExec is macOS's own program, run by its full path so that no PATH and
// no checkout chooses it.
const sandboxExec = "/usr/bin/sandbox-exec"

// harmless is what each trial starts under the wall.
const harmless = "/usr/bin/true"

// nestedRefusal is what sandbox-exec says where it is started inside a sandbox:
// the one failure that lets a command run without the wall.
const nestedRefusal = "sandbox_apply: Operation not permitted"

// trialTimeout bounds one trial.
var trialTimeout = 30 * time.Second

// ErrTrialTimedOut is a trial that did not end within its limit, which the
// computer's load can cause: no fault of the command or of the rules.
var ErrTrialTimedOut = errors.New("the trial did not end")

// seatbelt is macOS's wall.
type seatbelt struct{ program string }

// Wrap tries the wall around a harmless program first, since macOS starts no
// sandbox inside another and no mark in an environment can be trusted to say
// whether one is there. It tries the empty rules and then the real ones, so
// that a fault in the rules is never read as a sandbox already around. Only the
// program's own refusal to nest says that one is: a program that is missing, a
// start that fails and a trial that does not end are faults, and nothing runs.
//
// sandbox-exec replaces itself with the command, so the command keeps the
// process id, the arguments, the signals and the exit status it would have had.
func (s seatbelt) Wrap(ctx context.Context, p Protection, argv []string) ([]string, error) {
	out, err := s.trial(ctx, []string{s.program, "-p", "(version 1)(allow default)"})
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.Is(err, ErrTrialTimedOut):
		return nil, fmt.Errorf("the write protection could not be tried: %w", err)
	case errors.As(err, &exit) && strings.Contains(string(out), nestedRefusal):
		return nil, &CannotError{Reason: fmt.Sprintf("%s cannot start a sandbox inside the one already around this run (%s), whose rules alone then apply",
			s.program, firstLine(out, err))}
	default:
		return nil, fmt.Errorf("the write protection could not be tried: %s did not start a sandbox here: %s", s.program, firstLine(out, err))
	}
	rules, params := profile(p)
	wrapped := []string{s.program}
	wrapped = append(wrapped, params...)
	wrapped = append(wrapped, "-p", rules)
	if out, err := s.trial(ctx, wrapped); errors.Is(err, ErrTrialTimedOut) {
		return nil, fmt.Errorf("the write protection's rules could not be tried: %w", err)
	} else if err != nil {
		return nil, fmt.Errorf("the write protection's rules do not load: %s", firstLine(out, err))
	}
	return append(wrapped, argv...), nil
}

func (s seatbelt) trial(ctx context.Context, wrap []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, trialTimeout)
	defer cancel()
	args := append(append([]string{}, wrap[1:]...), harmless)
	cmd := exec.CommandContext(ctx, wrap[0], args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("%w within %s, as can happen on a heavily loaded computer", ErrTrialTimedOut, trialTimeout)
	}
	return out, err
}

func firstLine(out []byte, err error) string {
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if line == "" {
		return err.Error()
	}
	return strconv.QuoteToASCII(line)
}

// profile is p as a Seatbelt profile, with the -D definitions its parameters
// name. No path is written into the profile's text. A later rule wins, so the
// personal folders come first, then what is let through inside them, then the
// settings, which stay refused even there.
//
// /bin/ps runs outside the sandbox: it has the setuid bit, which macOS refuses
// inside one, abcd and its tests start it, and it writes no file.
func profile(p Protection) (string, []string) {
	var params []string
	n := 0
	filters := func(filter string, paths []string) []string {
		var out []string
		for _, path := range paths {
			name := "P" + strconv.Itoa(n)
			n++
			params = append(params, "-D", name+"="+path)
			out = append(out, fmt.Sprintf("(%s (param %q))", filter, name))
		}
		return out
	}
	var b strings.Builder
	b.WriteString("(version 1)\n(allow default)\n(allow process-exec* (with no-sandbox) (literal \"/bin/ps\"))\n")
	rule := func(head string, f []string) {
		if len(f) > 0 {
			fmt.Fprintf(&b, "(%s %s)\n", head, strings.Join(f, " "))
		}
	}
	rule("deny file-write*", filters("subpath", p.Personal))
	rule("allow file-write*", filters("subpath", p.Open))
	rule("deny file-write*", append(filters("subpath", p.Folders), filters("literal", p.Files)...))
	rule("deny file-write-unlink", filters("literal", p.Anchors))
	return b.String(), params
}
