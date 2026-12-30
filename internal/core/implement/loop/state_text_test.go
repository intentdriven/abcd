package loop

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A run's stored hand-back text (iss-2610121516559163): a lane's hand-back is
// read back from state.json and echoed on `implement record --json`,
// `implement status --json` and, by the call that routes it, `drain --json`.
// A state file whose hand-back carries a control, bidi or zero-width rune in
// any of its text is refused as the run's state, never echoing the value.

// schemaVersionPrevious is the state version just before SchemaVersion: the
// version a run's state migrates from when the loop next writes it. Named
// from SchemaVersion so a bump moves it with the current version
// (iss-2610142134346602).
const schemaVersionPrevious = SchemaVersion - 1

// TestTheStoredTextTestsReadTheVersionJustBeforeTheCurrent: the tests that
// read a forged state at the current version and at the earlier one it
// migrates from name that earlier version as schemaVersionPrevious, never a
// fixed older version a later bump leaves behind (iss-2610142134346602).
func TestTheStoredTextTestsReadTheVersionJustBeforeTheCurrent(t *testing.T) {
	if schemaVersionPrevious != schemaVersionUnconnected {
		t.Fatalf("the version before %d is the newest version read but never written: %d, %d", SchemaVersion, schemaVersionPrevious, schemaVersionUnconnected)
	}
	// The needles are joined at run time so this file's own source matches
	// only where a test passes the version, not where this test names it.
	previous, fixed := "schemaVersion"+"Previous", "schemaVersion"+"Unkept"
	for _, file := range []string{"pace_stored_test.go", "receipt_text_test.go", "state_text_test.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(src), previous+")") && !strings.Contains(string(src), previous+"}") {
			t.Errorf("%s reads no state at the version just before the current one", file)
		}
		if strings.Contains(string(src), fixed) {
			t.Errorf("%s reads version 9 as the version before the current %d", file, SchemaVersion)
		}
	}
}

// capHandBack is a hand-back shaped as the fix-round cap writes one.
var capHandBack = map[string]any{
	"at": "2026-10-12T09:00:00Z", "verdict": VerdictUnachievable, "round": 2, "fix_rounds": 1,
	"verdicts": "ruthless-reviewer FIX FIRST, security-reviewer SHIP, intent-auditor NOT_MET",
	"findings": []any{"lane-1/ruthless-2.md"}, "not_met": []any{"c1"}, "undecided": []any{"c2"},
}

// unmeetableCapHandBack is capHandBack as a round whose audit judged a
// criterion unmeetable as written hands the lane back (itd-50, criterion 2),
// a field only the version after schemaVersionUnmeetable and later keep.
var unmeetableCapHandBack = func() map[string]any {
	hb := map[string]any{"unmeetable": []any{"ac-1: it asks for a write the record forbids"}}
	for k, v := range capHandBack {
		hb[k] = v
	}
	hb["fix_rounds"] = 0
	return hb
}()

// handBackForgeries lists every text of a stored hand-back, each string field
// and each element of a list, by the path forgeHandBack takes.
func handBackForgeries(hb map[string]any) []string {
	var out []string
	for k, v := range hb {
		switch v := v.(type) {
		case string:
			if k != "at" {
				out = append(out, k)
			}
		case []any:
			for i := range v {
				out = append(out, fmt.Sprintf("%s.%d", k, i))
			}
		}
	}
	slices.Sort(out)
	return out
}

// withHandBack returns state with lane 0's hand-back replaced by hb, one field
// (a key, or key.index into a list) suffixed with bad when field is set, and
// the version set.
func withHandBack(t *testing.T, state []byte, hb map[string]any, field, bad string, version int) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(state, &doc); err != nil {
		t.Fatal(err)
	}
	cp := map[string]any{}
	for k, v := range hb {
		if l, ok := v.([]any); ok {
			v = slices.Clone(l)
		}
		cp[k] = v
	}
	if field != "" {
		key, idx, isList := strings.Cut(field, ".")
		if isList {
			var i int
			fmt.Sscan(idx, &i)
			l := cp[key].([]any)
			l[i] = l[i].(string) + bad
		} else {
			cp[key] = cp[key].(string) + bad
		}
	}
	lane := doc["lanes"].([]any)[0].(map[string]any)
	lane["hand_back"], lane["stage"] = cp, string(StageHandedBack)
	doc["schema_version"] = version
	unreviewOlder(doc)
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestARunStateRefusesHandBackTextItNeverWrites: a hand-back a lane's
// receipt wrote and one shaped as the fix-round cap writes it, each read back at
// three versions: the current one, the one just before it (schemaVersionPrevious)
// and the last that names the classes the old way (schemaVersionUnrenamed), which
// the read migrates; and one naming a criterion an audit judged unmeetable, read
// back at two: the current one and the first that carries it
// (schemaVersionUnmeetable + 1). Each with one text
// forged with U+202E or U+009B is refused as the run's state by the read, the record and the
// drain's call that routes the lane's hand-back, none echoing the rune.
func TestARunStateRefusesHandBackTextItNeverWrites(t *testing.T) {
	repo := drainRepo(t)
	first := drainedToLaneOnce(t, repo, DrainOptions{})
	id := first.Start.RunID
	handBackLaneOf(t, repo, id, Options{}, LaneHandBack{Kind: HandBackDesignFinding, Reason: "the fix changes the record's shape", Home: "the parser's ADR"})
	st, err := ReadState(repo.Root(), id)
	if err != nil || st.Lanes[0].HandBack == nil || st.Lanes[0].HandBack.Home != "the parser's ADR" || st.Lanes[0].HandBack.Discarded == "" {
		t.Fatalf("a receipt's hand-back round-trips: %+v %v", st.Lanes[0].HandBack, err)
	}
	good := stateBytes(t, repo.Root(), id)
	var doc map[string]any
	if err := json.Unmarshal(good, &doc); err != nil {
		t.Fatal(err)
	}
	receiptHandBack := doc["lanes"].([]any)[0].(map[string]any)["hand_back"].(map[string]any)
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(id)))
	defer func() {
		if err := os.WriteFile(path, good, 0o600); err != nil {
			t.Fatal(err)
		}
	}()
	forged := 0
	every := []int{SchemaVersion, schemaVersionUnrenamed, schemaVersionPrevious}
	for name, fixture := range map[string]struct {
		hb       map[string]any
		versions []int
	}{
		"the receipt's": {receiptHandBack, every}, "the cap's": {capHandBack, every},
		// An earlier version that carries it is refused for that alone.
		"the unmeetable audit's": {unmeetableCapHandBack, []int{SchemaVersion, schemaVersionUnmeetable + 1}},
	} {
		hb := fixture.hb
		for _, version := range fixture.versions {
			if err := os.WriteFile(path, withHandBack(t, good, hb, "", "", version), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := ReadState(repo.Root(), id); err != nil {
				t.Fatalf("%s hand-back at version %d round-trips: %v", name, version, err)
			}
			if _, err := ReadRecord(repo.Root(), id); err != nil {
				t.Fatalf("%s hand-back at version %d reaches the record: %v", name, version, err)
			}
			for _, field := range handBackForgeries(hb) {
				for _, bad := range []string{"‮", "\u009b"} {
					what := fmt.Sprintf("%s hand-back, version %d, %s with %q", name, version, field, bad)
					if err := os.WriteFile(path, withHandBack(t, good, hb, field, bad, version), 0o600); err != nil {
						t.Fatal(err)
					}
					reads := map[string]func() error{
						"the read":   func() error { _, err := ReadState(repo.Root(), id); return err },
						"the record": func() error { _, err := ReadRecord(repo.Root(), id); return err },
						"the drain":  func() error { _, err := Drain(repo.Root(), Options{}, DrainOptions{}); return err },
					}
					for how, read := range reads {
						r := mustRefusal(t, read())
						noRawRune(t, what+", "+how, r)
						if r.Stage != "state" || !strings.Contains(r.Reason, StateRelPath(id)+" carries a hand-back the loop never writes") ||
							r.Remedy != "the loop is the file's only writer; restore it or remove the run directory "+runRel(id) {
							t.Fatalf("%s, %s: refused as the run's state: %+v", what, how, r)
						}
					}
					forged++
				}
			}
		}
	}
	t.Logf("%d forged hand-back texts refused", forged)
}
