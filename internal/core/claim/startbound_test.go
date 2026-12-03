package claim

import (
	"errors"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/procgroup"
)

// TestPersonalGitAbandonsAStalledStart: the git run under the person's own
// configuration, which the drain's order reaches through the reader's
// identity (ReaderHolder), starts through the bounded start, so a start that
// never returns is abandoned at its bound and answered as
// procgroup.ErrStartStalled with exit code -1, rather than holding the drain
// (iss-2612022354309162).
func TestPersonalGitAbandonsAStalledStart(t *testing.T) {
	repo := gittest.NewRepo(t)
	release := procgroup.StallStartsForTest(100*time.Millisecond, nil)
	t.Cleanup(release)
	type answer struct {
		code int
		err  error
	}
	got := make(chan answer, 1)
	go func() {
		_, code, err := personalGit(repo.Root(), "", nil, "config", "--get", "user.name")
		got <- answer{code, err}
	}()
	var a answer
	select {
	case a = <-got:
		release()
	case <-time.After(5 * time.Second):
		release()
		t.Fatal("personalGit had not returned 5s after its git start stalled")
	}
	if !errors.Is(a.err, procgroup.ErrStartStalled) || a.code != -1 {
		t.Errorf("personalGit = code %d, %v; want code -1 and procgroup.ErrStartStalled", a.code, a.err)
	}
}
