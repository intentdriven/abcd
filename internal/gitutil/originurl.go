package gitutil

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// noSuchRemote is the status `git remote get-url` ends with where there is no
// remote of the name, from git 2.30. An older git ends with 128, which other
// failures end with too, so there the list of remotes decides.
const noSuchRemote = 2

// originURLCap bounds git's answer to where origin is.
const originURLCap = 4096

// ErrOriginUnread is OriginURL's answer where git could not read where origin
// is.
var ErrOriginUnread = errors.New("git could not read where origin is")

// originError says what happened in words of its own and keeps the cause for
// errors.Is: git's own text, which may quote a URL, is never printed.
type originError struct{ said, cause error }

func (e originError) Error() string   { return e.said.Error() }
func (e originError) Unwrap() []error { return []error{e.said, e.cause} }

// OriginURL is the URL of the remote origin of the repository holding root. It
// is "" with a nil error when git itself reports the remote as absent, so
// no caller can mistake a failed git for a checkout without origin. Any other
// failure is an error saying which of two things happened: git did not answer
// before ctx's deadline (ErrGitTimedOut), or it could not read the URL
// (ErrOriginUnread).
func OriginURL(ctx context.Context, root string) (string, error) {
	out, err := RunCappedContext(ctx, root, originURLCap, "remote", "get-url", "origin")
	switch {
	case err == nil:
		return strings.TrimSpace(out), nil
	case errors.Is(err, context.DeadlineExceeded):
		return "", originError{said: fmt.Errorf("%w where origin is", ErrGitTimedOut), cause: err}
	case ExitCode(err) == noSuchRemote || lacksOrigin(ctx, root):
		return "", nil
	}
	return "", originError{said: ErrOriginUnread, cause: err}
}

// lacksOrigin reports whether git lists the repository's remotes and origin is
// not among them.
func lacksOrigin(ctx context.Context, root string) bool {
	out, err := RunCappedContext(ctx, root, originURLCap, "remote")
	return err == nil && !slices.Contains(strings.Fields(out), "origin")
}
