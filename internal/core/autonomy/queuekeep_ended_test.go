package autonomy

import (
	"strings"
	"testing"
	"time"
)

// TestARecordAnOlderBuildSetAndClosedWaitsForAck: where this build had written
// an away record and v0.19.1 then set the mode and closed it with a step open,
// who closed it is not known, so it waits for the person's acknowledgement
// (iss-2612230335178826).
func TestARecordAnOlderBuildSetAndClosedWaitsForAck(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	if _, err := Back(root, Caller{}, o); err != nil {
		t.Fatal(err)
	}
	now := o.now().Add(time.Minute).UTC().Format(time.RFC3339)
	mustWrite(t, st.RecordPath(), []byte(`{"schema_version":1,"set_by":"alice","set_from":"/older","start":"`+now+
		`","until":"`+now+`","open_ended":false,"hold_pushes":false,"queue":[{"step":"approve the older thing","at":"`+now+
		`","from":"/older"}],"handed_back":[],"stops":[],"closed":{"by":"alice","from":"/older","at":"`+now+`"}}`))
	rec := mustRead(t, st)
	if !rec.Unacknowledged() || !rec.Closed.MarkLost || rec.OpenCount() != 1 {
		t.Fatalf("closing = %+v with %d open, want an unknown closer waiting for the acknowledgement", rec.Closed, rec.OpenCount())
	}
	next, err := SetAway(root, "", false, after(o, 2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	openStep(t, next, "approve the older thing")
}

// TestAnOlderBuildsSetOverAnAgentsCloseSaysTheWordsAreGone: the note on the
// new record says how many open steps lost their words.
func TestAnOlderBuildsSetOverAnAgentsCloseSaysTheWordsAreGone(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	queueClassed(t, root, "publish the release", o)
	if _, err := Back(root, pathsAgent, o); err != nil {
		t.Fatal(err)
	}
	olderBuildSets(t, st, o.now().Add(time.Minute))
	notes := strings.Join(mustRead(t, st).Notices, "\n")
	if !strings.Contains(notes, "queued under publish; the words of 1 open step it held are gone") {
		t.Errorf("notes = %q, want the lost words counted", notes)
	}
}

// TestASentinelGoneAtTheEndIsNoted: a sentinel found gone when the record is
// closed or acknowledged is told to the person, and kept on a record an
// agent's session closes (iss-2612201912320408).
func TestASentinelGoneAtTheEndIsNoted(t *testing.T) {
	const gone = "had gone when the "
	said := func(lines []string) bool { return strings.Contains(strings.Join(lines, "\n"), gone) }
	for name, c := range map[string]Caller{"an agent closes": pathsAgent, "the person closes": {}} {
		t.Run(name, func(t *testing.T) {
			root, o := awayFor(t)
			st := storeFor(t, root, o)
			mustRemove(t, st.SentinelPath())
			res, err := Back(root, c, o)
			if err != nil {
				t.Fatal(err)
			}
			if !said(res.Notes) {
				t.Errorf("the close's notes %q do not say the sentinel had gone", res.Notes)
			}
			if c.Agent != "" && !said(mustRead(t, st).Lines()) {
				t.Errorf("the record an agent closed does not keep it: %q", mustRead(t, st).Lines())
			}
		})
	}
	t.Run("acknowledged", func(t *testing.T) {
		root, o := awayFor(t)
		st := storeFor(t, root, o)
		if _, err := Back(root, pathsAgent, o); err != nil {
			t.Fatal(err)
		}
		mustRemove(t, st.SentinelPath())
		res, err := Acknowledge(root, Caller{}, o)
		if err != nil {
			t.Fatal(err)
		}
		if !said(res.Notes) {
			t.Errorf("the acknowledgement's notes %q do not say the sentinel had gone", res.Notes)
		}
	})
}

// TestALengthenedWindowKeepsTheEarlierNote: a window cut, lengthened and cut
// again keeps the note of the first cut, and a further cut replaces only the
// note it continues.
func TestALengthenedWindowKeepsTheEarlierNote(t *testing.T) {
	root, o := awayFor(t)
	st := storeFor(t, root, o)
	first := showTime(mustRead(t, st).Until)
	lengthened := showTime(o.now().Add(48 * time.Hour))
	for i, d := range []time.Duration{24 * time.Hour, 48 * time.Hour, 23 * time.Hour, 22 * time.Hour} {
		until := o.now().Add(d).Format(time.RFC3339)
		if _, err := SetAway(root, until, false, after(o, time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	notes := mustRead(t, st).Notices
	all := strings.Join(notes, "\n")
	if len(notes) != 2 || !strings.Contains(all, "earlier than the "+first) || !strings.Contains(all, "earlier than the "+lengthened) {
		t.Errorf("notes = %q, want one naming the first end %s and one naming %s", notes, first, lengthened)
	}
}
