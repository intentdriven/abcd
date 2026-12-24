package autonomy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestARecordOthersCanOnlyReadIsStillRead: read bits refuse nothing, so the
// person's back prints the queued steps.
func TestARecordOthersCanOnlyReadIsStillRead(t *testing.T) {
	root, o := awayFor(t)
	queueClassed(t, root, "keep me", o)
	mustChmod(t, storeFor(t, root, o).RecordPath(), 0o644)
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Join(res.Lines, "\n"); !strings.Contains(lines, "keep me") {
		t.Errorf("back's lines lack the queued step:\n%s", lines)
	}
}

// TestAStoreFolderOthersCanWriteLosesNothing: the person's mode back ends the
// mode and keeps the old record under a name it prints, setting the mode is refused
// with what back does, and once the folder is the account's alone again the
// settled step is still counted.
func TestAStoreFolderOthersCanWriteLosesNothing(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueAndSettle(t, root, o, 8, "dcn-x"); err != nil {
		t.Fatal(err)
	}
	queueClassed(t, root, "keep me", o)
	before := mustFile(t, st.RecordPath())
	settled := mustFile(t, filepath.Join(st.Dir(), SettledFile))
	mustChmod(t, st.Dir(), 0o777)
	t.Cleanup(func() { _ = os.Chmod(st.Dir(), 0o700) })

	if _, err := SetAway(root, "", false, o); err == nil || !strings.Contains(err.Error(), "keeps the old file") || !strings.Contains(err.Error(), "queued steps may be left") {
		t.Errorf("setting the mode: err %v, want it saying what back keeps", err)
	}
	res, err := Back(root, Caller{}, o)
	if err != nil {
		t.Fatal(err)
	}
	kept, _ := filepath.Glob(filepath.Join(st.Dir(), RecordFile+".unreadable-*"))
	if len(kept) != 1 || !bytes.Equal(mustFile(t, kept[0]), before) {
		t.Fatalf("kept copies %v, want one holding the record as it stood; notes %q", kept, res.Notes)
	}
	if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, filepath.Base(kept[0])) || !strings.Contains(notes, "not safely this account's") {
		t.Errorf("back's notes do not say why and name the copy: %q", res.Notes)
	}
	if got := mustFile(t, filepath.Join(st.Dir(), SettledFile)); !bytes.Equal(got, settled) {
		t.Errorf("settled.json changed under an exposed folder")
	}
	mustChmod(t, st.Dir(), 0o700)
	rec := mustRead(t, st)
	if rec.SettledCount() != 1 {
		t.Errorf("after the folder is made private, %d settled steps are read, want 1", rec.SettledCount())
	}
}
