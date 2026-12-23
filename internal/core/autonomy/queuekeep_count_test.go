package autonomy

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// stepWithNoMark appends to record.json a step that carries no handle, class
// or mark.
func stepWithNoMark(t *testing.T, st Store, at time.Time, words string) {
	t.Helper()
	var r v0191Record
	if err := json.Unmarshal(mustFile(t, st.RecordPath()), &r); err != nil {
		t.Fatal(err)
	}
	r.Queue = append(r.Queue, v0191Step{Step: words, At: at, From: "/older"})
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, st.RecordPath(), append(raw, '\n'))
}

// TestEveryLostOpenStepIsCounted: the count of open steps whose words are lost
// takes in a step with no handle, class or mark, where a record is replaced
// and where record.json is missing.
func TestEveryLostOpenStepIsCounted(t *testing.T) {
	for name, want := range map[string]struct {
		lose  func(t *testing.T, st Store, now time.Time)
		words string
	}{
		"replaced":            {olderBuildSets, "the words of 2 open steps it held are gone"},
		"record.json missing": {func(t *testing.T, st Store, _ time.Time) { mustRemove(t, st.RecordPath()) }, "the words of 2 open steps it held are not known"},
	} {
		t.Run(name, func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			queueClassed(t, root, "publish the release", o)
			stepWithNoMark(t, st, o.now(), "a step with no mark")
			if _, err := Back(root, pathsAgent, o); err != nil {
				t.Fatal(err)
			}
			want.lose(t, st, o.now().Add(time.Minute))
			if notes := strings.Join(mustRead(t, st).Notices, "\n"); !strings.Contains(notes, want.words) {
				t.Errorf("notes = %q, want %q", notes, want.words)
			}
		})
	}
}

// TestStepsReplacedFromAnOpenRecordAreCounted: a record replaced while its
// side files still hold it open names how many of its steps are not in the
// record that replaced it.
func TestStepsReplacedFromAnOpenRecordAreCounted(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	queueClassed(t, root, "tag the release", o)
	olderBuildSets(t, st, o.now().Add(time.Minute))
	const words = "the words of 2 open steps it held are gone"
	if notes := strings.Join(mustRead(t, st).Notices, "\n"); !strings.Contains(notes, words) {
		t.Errorf("notes = %q, want %q", notes, words)
	}
}

// TestARecordOverAnUnacknowledgedCloseWaitsForAck: a closed record that
// replaced one an agent's session closed, with no step of its own, waits for
// the person's acknowledgement.
func TestARecordOverAnUnacknowledgedCloseWaitsForAck(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	now := o.now().Add(time.Minute).UTC().Format(time.RFC3339)
	mustWrite(t, st.RecordPath(), []byte(`{"schema_version":1,"set_by":"alice","set_from":"/older","start":"`+now+
		`","until":"`+now+`","open_ended":false,"hold_pushes":false,"queue":[],"handed_back":[],"stops":[],`+
		`"closed":{"by":"alice","from":"/older","at":"`+now+`"}}`))
	if rec := mustRead(t, st); !rec.Unacknowledged() || !rec.Closed.MarkLost {
		t.Errorf("closing = %+v, want one that waits for the acknowledgement", rec.Closed)
	}
}

// TestTheSettledCountOutlivesAnUnreadableSettledFile: a close made while
// settled.json does not read keeps the count of the steps it held, so their
// loss is still named once the file is moved out.
func TestTheSettledCountOutlivesAnUnreadableSettledFile(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := queueAndSettle(t, root, o, 1, "dcn-settled-for-the-test"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(st.Dir(), SettledFile)
	mustWrite(t, p, []byte("{"))
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	mustRemove(t, p)
	const words = "so the settled steps it held (1) cannot be shown"
	if notes := strings.Join(mustRead(t, st).Notices, "\n"); !strings.Contains(notes, words) {
		t.Errorf("notes = %q, want %q", notes, words)
	}
}
