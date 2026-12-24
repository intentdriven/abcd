package autonomy

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// TestAnUnlockedCloseStillNamesAnUnreadableSideFile: with the store's lock
// held, the person's back over a record an agent's session closed still says
// which side file does not read and where it is.
func TestAnUnlockedCloseStillNamesAnUnreadableSideFile(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(st.Dir(), ExtrasFile), []byte("{"))
	held, release := make(chan struct{}), make(chan struct{})
	done := make(chan error)
	go func() {
		done <- fsutil.WithFileLock(st.LockPath(), time.Second, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	res, err := Back(root, Caller{}, after(o, time.Minute))
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Unreadable, []string{ExtrasFile}) || res.Dir == "" {
		t.Errorf("unreadable %q in %q (notes %q), want %s and its folder", res.Unreadable, res.Dir, res.Notes, ExtrasFile)
	}
}

// TestWindowNotesAreTheFirstAndTheLatest: however often the window is cut,
// lengthened and cut again, the record keeps at most the first window note
// and the latest, so they push no other note out.
func TestWindowNotesAreTheFirstAndTheLatest(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	first := showTime(mustRead(t, st).Until)
	latest := showTime(o.now().Add(72 * time.Hour))
	for i, d := range []time.Duration{24 * time.Hour, 48 * time.Hour, 23 * time.Hour, 72 * time.Hour, 22 * time.Hour} {
		until := o.now().Add(d).Format(time.RFC3339)
		if _, err := SetAway(root, until, false, after(o, time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	notes := mustRead(t, st).Notices
	all := strings.Join(notes, "\n")
	if len(notes) != 2 || !strings.Contains(all, "earlier than the "+first) || !strings.Contains(all, "earlier than the "+latest) {
		t.Errorf("notes = %q, want two: one naming the first end %s and one naming %s", notes, first, latest)
	}
}
