package autonomy

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// TestAnUnlockedBackKeepsAStepAWriterBesideItDropped: a settling that writes
// between an unlocked close's writes leaves the step in neither file; the
// close reads again and gives it back to the record it closes.
func TestAnUnlockedBackKeepsAStepAWriterBesideItDropped(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueStep(root, "the step being settled", o); err != nil {
		t.Fatal(err)
	}
	was := unlockedWritten
	t.Cleanup(func() { unlockedWritten = was })
	wrote := false
	unlockedWritten = func() {
		if wrote {
			return
		}
		wrote = true
		// The other writer's record.json: the step gone from it, unclosed.
		var r v0191Record
		if err := json.Unmarshal(mustFile(t, st.RecordPath()), &r); err != nil {
			t.Fatal(err)
		}
		r.Queue, r.Closed = nil, nil
		raw, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(st.RecordPath(), append(raw, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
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
	res, err := Back(root, Caller{Agent: "CLAUDECODE", Session: "sess-unlocked"}, o)
	close(release)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	if !wrote {
		t.Fatalf("the close was not made without the lock: %q", res.Notes)
	}
	rec, err := st.Read()
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(rec.Lines(), "\n"); !strings.Contains(lines, "the step being settled") {
		t.Errorf("the step is in neither file after the close:\n%s", lines)
	}
}
