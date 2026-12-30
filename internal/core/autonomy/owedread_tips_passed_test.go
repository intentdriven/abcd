package autonomy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
)

// TestTheStopSaysThatTheDropTipsWerePassedOver: a tips' file that fails the
// reader's checks leaves every dropped branch owed again, so the reading notes
// why and the stop's text carries the note. With no tips' file there is
// nothing to say.
func TestTheStopSaysThatTheDropTipsWerePassedOver(t *testing.T) {
	const said = "the checklist's drop tips were passed over"
	f := newFx(t)
	f.worktreeWith("feat/superseded")
	f.recordCreated("feat/superseded", sessMe)
	f.writeDroppedAt(map[string]string{"feat/superseded": f.head("feat/superseded")})

	owed, _ := f.readAway()
	if has(owed, OwedUnpushed, "feat/superseded") || strings.Contains(strings.Join(owed.Notes, "\n"), said) {
		t.Fatalf("with no tips' file: notes %q, %s", owed.Notes, describe(owed))
	}

	tips := filepath.Join(f.root, filepath.FromSlash(checklist.DroppedHeadsRelPath))
	if err := os.WriteFile(tips, []byte(`{"unknown_key":1}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	owed, rec := f.readAway()
	if !has(owed, OwedUnpushed, "feat/superseded") {
		t.Fatalf("a tips' file passed over leaves the dropped branch owed: %s", describe(owed))
	}
	if notes := strings.Join(owed.Notes, "\n"); !strings.Contains(notes, said) {
		t.Errorf("the notes do not say the tips were passed over: %q", notes)
	}
	if v := Judge(rec, owed, StopInput{SessionID: sessMe}, SessionState{}, f.now); !strings.Contains(v.Reason, said) {
		t.Errorf("the stop's reason does not say the tips were passed over:\n%s", v.Reason)
	}
}
