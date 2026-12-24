package autonomy

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// TestAThirdShorterSetKeepsTheFirstEnd: the window's note names the end the
// window first ran to, however often it was shortened.
func TestAThirdShorterSetKeepsTheFirstEnd(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	first := showTime(mustRead(t, st).Until)
	for i, d := range []time.Duration{48 * time.Hour, 24 * time.Hour} {
		until := o.now().Add(d).Format(time.RFC3339)
		if _, err := SetAway(root, until, false, after(o, time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	notes := mustRead(t, st).Notices
	if len(notes) != 1 || !strings.Contains(notes[0], "earlier than the "+first) {
		t.Errorf("notes = %q, want one naming the first end %s", notes, first)
	}
}

// TestAnAgentsBackLeavesAPersonsClosedExtrasAlone: on a record the person has
// closed, an unlocked agent's back writes over no extras.json it cannot read.
func TestAnAgentsBackLeavesAPersonsClosedExtrasAlone(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, Caller{}, o); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(st.Dir(), ExtrasFile)
	mustWrite(t, p, []byte("{"))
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
	res, err := Back(root, pathsAgent, after(o, time.Minute))
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFile(t, p); !bytes.Equal(got, []byte("{")) {
		t.Errorf("extras.json was written over, with no copy: %q (notes %q)", got, res.Notes)
	}
}
