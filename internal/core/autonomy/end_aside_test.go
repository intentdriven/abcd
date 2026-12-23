package autonomy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBackKeepsARecordItCannotReadWhole: `abcd mode back` ends the mode over
// a record it cannot read, or can read only in part, and first keeps the
// file under a name of its own in the store's folder, naming it in a note,
// so the steps it held can still be read.
func TestBackKeepsARecordItCannotReadWhole(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(t *testing.T, p string)
	}{
		{"does not parse", func(t *testing.T, p string) {
			if err := os.WriteFile(p, []byte(`{"schema_version": 1, "queue": [{"step": "keep me"`), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"writable by others", func(t *testing.T, p string) { mustChmod(t, p, 0o666) }},
		{"writable by the group", func(t *testing.T, p string) { mustChmod(t, p, 0o620) }},
		{"another schema", func(t *testing.T, p string) {
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			raw = bytes.Replace(raw, []byte(`"schema_version": 1`), []byte(`"schema_version": 2`), 1)
			if err := os.WriteFile(p, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"partly of the wrong shape", func(t *testing.T, p string) {
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			raw = bytes.Replace(raw, []byte(`"stops": null`), []byte(`"stops": "not a list"`), 1)
			if !bytes.Contains(raw, []byte("not a list")) {
				t.Fatalf("the fixture has no stops to spoil:\n%s", raw)
			}
			if err := os.WriteFile(p, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, o := awayFor(t)
			if _, err := queueStep(root, "keep me", o); err != nil {
				t.Fatal(err)
			}
			st := storeFor(t, root, o)
			c.spoil(t, st.RecordPath())
			before, err := os.ReadFile(st.RecordPath())
			if err != nil {
				t.Fatal(err)
			}
			res, err := Back(root, Caller{}, o)
			if err != nil {
				t.Fatal(err)
			}
			matches, _ := filepath.Glob(filepath.Join(st.Dir(), RecordFile+".unreadable-*"))
			if len(matches) != 1 {
				t.Fatalf("kept copies %v, want one; notes %q", matches, res.Notes)
			}
			if got, err := os.ReadFile(matches[0]); err != nil || !bytes.Equal(got, before) {
				t.Errorf("the kept copy holds %q (err %v), want the record as it stood", got, err)
			} else if !bytes.Contains(got, []byte("keep me")) {
				t.Errorf("the kept copy does not hold the queued step: %q", got)
			}
			if notes := strings.Join(res.Notes, "\n"); !strings.Contains(notes, filepath.Base(matches[0])) {
				t.Errorf("notes %q do not name the kept copy %s", notes, filepath.Base(matches[0]))
			}
			rec, err := st.Read()
			if err != nil || rec == nil || rec.Closed == nil {
				t.Errorf("after back the record reads %+v, err %v; want it closed", rec, err)
			}
		})
	}
}
