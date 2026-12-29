package gitutil_test

import (
	"context"
	"errors"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// A checkout with no origin is told apart from a git that did not say: only
// the first is answered with no URL and no error.
func TestOriginURLTellsNoRemoteFromNoAnswer(t *testing.T) {
	ctx := context.Background()
	repo := gittest.NewRepo(t)
	if url, err := gitutil.OriginURL(ctx, repo.Root()); url != "" || err != nil {
		t.Errorf("with no origin: %q, %v", url, err)
	}
	repo.Git("remote", "add", "origin", "https://github.com/o/r.git")
	if url, err := gitutil.OriginURL(ctx, repo.Root()); url != "https://github.com/o/r.git" || err != nil {
		t.Errorf("with an origin: %q, %v", url, err)
	}

	_, err := gitutil.OriginURL(ctx, t.TempDir()) // no checkout, so git fails
	if !errors.Is(err, gitutil.ErrOriginUnread) || errors.Is(err, gitutil.ErrGitTimedOut) {
		t.Fatalf("outside a checkout: %v", err)
	}
	if err.Error() != gitutil.ErrOriginUnread.Error() {
		t.Errorf("the error says more than its own words: %v", err)
	}

	spent, cancel := context.WithTimeout(ctx, 0)
	defer cancel()
	_, err = gitutil.OriginURL(spent, repo.Root())
	if !errors.Is(err, gitutil.ErrGitTimedOut) || !errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, gitutil.ErrOriginUnread) {
		t.Errorf("on a spent deadline: %v", err)
	}
}

// A git before 2.30 ends with 128, not 2, where there is no remote of the name.
// The missing remote is still told apart from a URL git could not read.
func TestOriginURLOnAGitThatEndsWith128ForNoRemote(t *testing.T) {
	ctx := context.Background()
	repo := gittest.NewRepo(t)
	gittest.ShimGit(t, []string{"remote", "get-url", "origin"}, "", 128)
	if url, err := gitutil.OriginURL(ctx, repo.Root()); url != "" || err != nil {
		t.Errorf("with no origin: %q, %v", url, err)
	}
	repo.Git("remote", "add", "origin", "https://github.com/o/r.git")
	if _, err := gitutil.OriginURL(ctx, repo.Root()); !errors.Is(err, gitutil.ErrOriginUnread) {
		t.Errorf("with an origin git does not read: %v", err)
	}
}
