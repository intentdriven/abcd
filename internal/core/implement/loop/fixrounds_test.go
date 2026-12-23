package loop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// The fix-round rulings of 2026-09-29: DQ1a (an undecided criterion in the
// fidelity audit reopens the work exactly as a not-met one does) and DR1 (the
// fix rounds a lane may take before it is handed back are a per-run value set
// beside --pace, default 3, raised to 5 on 2 December 2026), on itd-50's criteria 1 and 2 and
// itd-2609211116005482's falsified pick.

// TestAnUndecidedCriterionReopensTheWorkLikeANotMet is ruling DQ1a: an audit
// whose criterion reads INCONCLUSIVE fails the round, so the lane goes to a
// fresh implementer briefed on that criterion, and never to its landing.
func TestAnUndecidedCriterionReopensTheWorkLikeANotMet(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implementedOnce(t, repo, id, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	handBack(t, repo, id, stages, RoleAuditor, "INCONCLUSIVE")

	st, _ := ReadState(repo.Root(), id)
	vs := st.Lanes[0].Validation[0].Validators
	a := vs[len(vs)-1] // the auditor, after each reviewer role's reviewers
	if a.Verdict != "INCONCLUSIVE" || a.Pass {
		t.Fatalf("an undecided audit does not pass the round: %+v", a)
	}
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleImplementer || res.Stage != StageValidate {
		t.Fatalf("an undecided audit hands the lane to a fresh implementer, never to its landing: %+v %v", res, err)
	}
	brief, err := os.ReadFile(filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Brief)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"undecided", "ac-1"} {
		if !strings.Contains(string(brief), want) {
			t.Fatalf("the fix brief names the undecided criterion (%q):\n%s", want, brief)
		}
	}
}

// TestTheFixRoundCapIsSetBesideThePace is ruling DR1: a run's fix-round cap is
// 5 when nothing sets it (iss-2612021201375528), the repository's pace.fix_rounds over the bundled
// value, --fix-rounds over every layer; the run keeps it in its state and its
// record names it; a malformed value is refused naming the accepted form and
// writes no state; a resume naming another cap is refused.
func TestTheFixRoundCapIsSetBesideThePace(t *testing.T) {
	t.Run("bundled", func(t *testing.T) {
		repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
		res, err := startedOnce(t, repo, "itd-10")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := ReadState(repo.Root(), res.RunID)
		if f := st.Pace.FixRounds; f.Value != BundledFixRounds || f.Layer != "bundled" || BundledFixRounds != 5 {
			t.Fatalf("the bundled cap is 5 fix rounds: %+v", f)
		}
		if note := paceRecord(t, st); !strings.Contains(note, "5 fix rounds") {
			t.Fatalf("the run record names the cap: %q", note)
		}
	})
	t.Run("repo", func(t *testing.T) {
		repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
		repoConfig(t, repo, `{"pace": {"fix_rounds": 5}}`)
		res, err := Start(repo.Root(), "itd-10", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if f := res.Pace.FixRounds; f.Value != 5 || f.Layer != "repo" {
			t.Fatalf("the repository's cap wins over the bundled one: %+v", f)
		}
	})
	t.Run("flag", func(t *testing.T) {
		repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
		repoConfig(t, repo, `{"pace": {"fix_rounds": 5}}`)
		res, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
		if err != nil {
			t.Fatal(err)
		}
		st, _ := ReadState(repo.Root(), res.RunID)
		if f := st.Pace.FixRounds; f.Value != 1 || f.Layer != "flag" || f.Origin != "--fix-rounds 1" {
			t.Fatalf("--fix-rounds wins over every layer and is kept in the run: %+v", f)
		}
		again, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
		if err != nil || !again.Resumed {
			t.Fatalf("the same cap resumes: %+v %v", again, err)
		}
		before := stateBytes(t, repo.Root(), res.RunID)
		_, err = Start(repo.Root(), "itd-10", Options{FixRounds: strp("4")})
		if r := mustRefusal(t, err); r.Stage != StagePace || !strings.Contains(r.Reason, "--fix-rounds 4") {
			t.Fatalf("a resume naming another cap is refused, naming it: %+v", r)
		}
		if !bytes.Equal(before, stateBytes(t, repo.Root(), res.RunID)) {
			t.Fatal("a refused resume changes nothing")
		}
	})
	for _, bad := range []string{"three", "-1", "65", "1.5", ""} {
		t.Run("malformed "+bad, func(t *testing.T) {
			repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
			_, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp(bad)})
			r := mustRefusal(t, err)
			if r.Stage != StagePace || !strings.Contains(r.Remedy, "--fix-rounds") {
				t.Fatalf("a malformed cap is refused naming the accepted form: %+v", r)
			}
			runTierAbsent(t, repo.Root())
		})
	}
}

// TestALaneThatExhaustsItsFixRoundsIsHandedBack is DR1's bound on itd-50's
// criterion 2: once a lane has taken the run's cap of fix rounds and the next
// round still does not pass, no further fix round starts: the lane stops as
// unachievable, the run starts nothing further, and the intent is handed back
// to the person, loudly, with the last round's findings; every later step
// refuses naming the hand-back.
func TestALaneThatExhaustsItsFixRoundsIsHandedBack(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	l := implemented(t, repo, id, stages, "one.txt")

	handBack(t, repo, id, stages, RoleRuthless, reviewerReturn("FIX FIRST"))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	fix := laneCommit(t, repo, l, "fix.txt")
	fixed(t, repo, id, stages, "applied the finding in "+fix+"\n", fix)

	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	handBack(t, repo, id, stages, RoleAuditor, "NOT_MET")
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Awaiting != nil || res.Stage != StageHandedBack || res.Complete || res.HandBack == nil {
		t.Fatalf("a round past the cap hands the lane back and starts no fix round: %+v", res)
	}
	st, _ := ReadState(repo.Root(), id)
	lane := st.Lanes[0]
	hb := lane.HandBack
	if lane.Stage != StageHandedBack || hb == nil || hb.Verdict != VerdictUnachievable || hb.Round != 2 || hb.FixRounds != 1 {
		t.Fatalf("the lane stops as unachievable after its one fix round: %+v", lane)
	}
	if len(hb.Findings) != 1 || !strings.HasSuffix(hb.Findings[0], "round-2/intent-auditor/"+VerdictFileName) || len(hb.NotMet) != 1 || hb.NotMet[0] != "ac-1" {
		t.Fatalf("the hand-back carries the last round's findings: %+v", hb)
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, lane.ID, "validate", "round-2", FixDirName)); !os.IsNotExist(err) {
		t.Fatalf("no fix brief is written past the cap: %v", err)
	}
	for _, want := range []string{"itd-10", "handed back", "unachievable", "1 fix round", "ac-1", hb.Findings[0]} {
		if !strings.Contains(res.Next, want) {
			t.Fatalf("the hand-back is loud, naming %q: %s", want, res.Next)
		}
	}
	var record strings.Builder
	for _, e := range st.Record {
		record.WriteString(e.Stage + " " + e.Note + "\n")
	}
	if !strings.Contains(record.String(), "handed-back") || !strings.Contains(record.String(), "unachievable") {
		t.Fatalf("the run record names the hand-back:\n%s", record.String())
	}

	before := stateBytes(t, repo.Root(), id)
	_, err = advance(repo.Root(), id, stages, Options{})
	if r := mustRefusal(t, err); r.Stage != string(StageHandedBack) || !strings.Contains(r.Reason, "unachievable") || !strings.Contains(r.Remedy, "itd-10") {
		t.Fatalf("a handed-back lane starts nothing further, and says why: %+v", r)
	}
	// The run stays live by construction until terminal liveness lands with
	// itd-50's drafts/ move, so both the refusal and the pick's exclusion name
	// the way out: the run's own directory (iss-2609301303434847).
	runDir := RunRelDir + "/" + id
	if r := mustRefusal(t, err); !strings.Contains(r.Remedy, runDir) {
		t.Fatalf("the refusal names the way out, removing %s: %+v", runDir, r)
	}
	set, err := candidates(repo.Root(), "")
	if err != nil {
		t.Fatal(err)
	}
	var excluded *Excluded
	for i := range set.Excluded {
		if set.Excluded[i].ID == "itd-10" {
			excluded = &set.Excluded[i]
		}
	}
	if excluded == nil || !strings.Contains(excluded.Reason, runDir) || strings.Contains(excluded.Reason, "resume it") {
		t.Fatalf("the pick excludes the handed-back intent naming the way out, not a step that refuses: %+v", excluded)
	}
	if !bytes.Equal(before, stateBytes(t, repo.Root(), id)) {
		t.Fatal("a step on a handed-back lane changes nothing")
	}
	again, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil || !again.Resumed || !strings.Contains(again.Next, "handed back") {
		t.Fatalf("building the intent again names the hand-back rather than starting over: %+v %v", again, err)
	}
}

// TestAHandedBackPickNamesThePickFalsified is itd-2609211116005482's criterion
// on the pick's falsifier: a run `abcd build next` started whose lane is handed
// back past the cap records the pick as falsified, and the intent's grounds
// entry is not edited.
func TestAHandedBackPickNamesThePickFalsified(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("0")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implemented(t, repo, id, stages, "one.txt")
	// Mark the run as one a pick started, as `abcd build next` writes it.
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(id)))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	st.Pick = &RunPick{Lane: "lane-1", Entry: "picked by run " + id}
	out, _ := json.Marshal(st)
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
	handBack(t, repo, id, stages, RoleRuthless, reviewerReturn("FIX FIRST"))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.HandBack == nil {
		t.Fatalf("with no fix round allowed, the first failing round hands the lane back: %+v %v", res, err)
	}
	st, _ = ReadState(repo.Root(), id)
	found := false
	for _, e := range st.Record {
		if e.Stage == "pick" && strings.Contains(e.Note, "falsified") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the run record names the pick as falsified: %+v", st.Record)
	}
}

// TestAVersion5StateRunsOnTheBundledCap: version 6 added the fix-round cap, so
// a version-5 file is read as a run on the bundled cap and written back at
// version 6, and a version-5 file carrying a cap or a hand-back is not one
// version 5 wrote, and is refused.
func TestAVersion5StateRunsOnTheBundledCap(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(start.RunID)))
	current := stateBytes(t, repo.Root(), start.RunID)
	if err := os.WriteFile(path, downgraded(t, current, 5), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(repo.Root(), start.RunID)
	if err != nil || st.SchemaVersion != SchemaVersion || st.FixRoundCap() != BundledFixRounds {
		t.Fatalf("a version-5 file reads as a run on the bundled cap: %+v %v", st.Pace, err)
	}
	carrying := strings.Replace(string(current), fmt.Sprintf(`"schema_version": %d,`, SchemaVersion), `"schema_version": 5,`, 1)
	if err := os.WriteFile(path, []byte(carrying), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = ReadState(repo.Root(), start.RunID)
	if r := mustRefusal(t, err); r.Stage != "state" || !strings.Contains(r.Reason, "fix-round cap") {
		t.Fatalf("a version-5 file carrying a cap is refused: %+v", r)
	}
}

// TestAnAuditWithNoReadableVerdictIsNamedAndCountsForNothing is itd-50's
// criterion 5: an intent-auditor's return the loop cannot read as a verdict
// the request issued is refused, starts no fix round and counts nothing
// against the cap, and the run's record names it as an inconclusive audit,
// once for the same return however often it is handed in. The record is the
// run's summary, as `abcd implement record` renders it.
func TestAnAuditWithNoReadableVerdictIsNamedAndCountsForNothing(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implemented(t, repo, id, stages, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleAuditor {
		t.Fatalf("want the intent-auditor handed out: %+v %v", res, err)
	}
	rel := res.Awaiting.Receipt
	path := filepath.Join(repo.Root(), filepath.FromSlash(rel))
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	inconclusive := func() []Entry {
		t.Helper()
		rec, err := ReadRecord(repo.Root(), id)
		if err != nil {
			t.Fatal(err)
		}
		var out []Entry
		for _, e := range rec.Record {
			if e.Stage == StageAuditInconclusive {
				out = append(out, e)
			}
		}
		return out
	}
	for range 2 {
		_, err = Receipt(repo.Root(), id, path, stages, Options{})
		if r := mustRefusal(t, err); r.Stage != "receipt" || !strings.Contains(r.Reason, "not a fidelity verdict") {
			t.Fatalf("an unreadable audit is refused at the receipt: %+v", r)
		}
		got := inconclusive()
		if len(got) != 1 {
			t.Fatalf("the run's record names the inconclusive audit once, however often the return is handed in: %+v", got)
		}
		for _, want := range []string{rel, "round 1", "no fix round", "counts against nothing"} {
			if got[0].Lane != "lane-1" || !strings.Contains(got[0].Note, want) {
				t.Fatalf("the record's line names the lane and %q: %+v", want, got[0])
			}
		}
	}
	st, _ := ReadState(repo.Root(), id)
	lane := st.Lanes[0]
	if lane.Stage != StageValidate || len(lane.Validation) != 1 || lane.Validation[0].Fix != "" {
		t.Fatalf("an unreadable audit starts no fix round: %+v", lane)
	}
	vs := lane.Validation[0].Validators
	if a := vs[len(vs)-1]; a.Role != RoleAuditor || a.Verdict != "" || a.Pass {
		t.Fatalf("an unreadable audit records no verdict: %+v", a)
	}

	// The cap is one fix round, and the round's own audit is still owed: a
	// readable verdict handed in at the same path is taken as the round's,
	// with no round spent on the unreadable one.
	body := auditorVerdict(t, filepath.Join(filepath.Dir(path), AuditRequestFileName), "MET")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Receipt(repo.Root(), id, path, stages, Options{}); err != nil {
		t.Fatalf("a readable verdict after an unreadable one is taken: %v", err)
	}
	st, _ = ReadState(repo.Root(), id)
	lane = st.Lanes[0]
	vs = lane.Validation[0].Validators
	if a := vs[len(vs)-1]; len(lane.Validation) != 1 || a.Verdict != "MET" || !a.Pass {
		t.Fatalf("the round's audit is the readable verdict, in round 1: %+v", lane.Validation)
	}
	if got := inconclusive(); len(got) != 1 {
		t.Fatalf("a readable verdict adds no inconclusive line: %+v", got)
	}
}

// TestAnInconclusiveAuditsLineIsBoundedWhateverTheReturnHolds: what an
// unreadable audit adds to the run's state is bounded however large its
// return and however often it changes. Three returns near the read cap,
// echoed whole by the decoder's refusal and each a byte apart, add one short
// line for the round, naming the return by its digest; the state stays small,
// and a readable verdict handed in after them is still taken.
func TestAnInconclusiveAuditsLineIsBoundedWhateverTheReturnHolds(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implemented(t, repo, id, stages, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleAuditor {
		t.Fatalf("want the intent-auditor handed out: %+v %v", res, err)
	}
	path := filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Receipt))
	before := len(stateBytes(t, repo.Root(), id))
	var first string
	for i, tail := range []string{"a", "b", "c"} {
		raw := []byte(`{"_type":"` + strings.Repeat("<", 250000) + tail + `"}`)
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = answerDigest(raw)
		}
		_, err = Receipt(repo.Root(), id, path, stages, Options{})
		if r := mustRefusal(t, err); r.Stage != "receipt" {
			t.Fatalf("an unreadable audit is refused at the receipt: %+v", r)
		}
	}
	if grew := len(stateBytes(t, repo.Root(), id)) - before; grew > 4096 {
		t.Fatalf("three large unreadable returns grew the state by %d bytes; one short line is the most they add", grew)
	}
	st, _ := ReadState(repo.Root(), id)
	var lines []Entry
	for _, e := range st.Record {
		if e.Stage == StageAuditInconclusive {
			lines = append(lines, e)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0].Note, first) || !strings.Contains(lines[0].Note, "round 1") {
		t.Fatalf("the round's unreadable audits are named in one line, naming the first return by its digest %s: %+v", first, lines)
	}
	body := auditorVerdict(t, filepath.Join(filepath.Dir(path), AuditRequestFileName), "MET")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Receipt(repo.Root(), id, path, stages, Options{}); err != nil {
		t.Fatalf("a readable verdict after large unreadable ones is taken: %v", err)
	}
}

// TestAStandingAuditReturnIsNotNamedInconclusive: an intent-auditor's return
// the loop reads where it stands, rather than one an agent or a runner handed
// in, may still be being written, so its refusal writes no audit-inconclusive
// line. Only an `implement receipt` hand-in and a drive's runner hand-in name
// the audit (receipt); a step's standing read calls handIn as this test does,
// and a stop's or take-over's collection (collectArrived) is held by
// TestAStopsCollectionDoesNotNameAnAuditInconclusive.
func TestAStandingAuditReturnIsNotNamedInconclusive(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	l := implemented(t, repo, id, stages, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleAuditor {
		t.Fatalf("want the intent-auditor handed out: %+v %v", res, err)
	}
	path := filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Receipt))
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A commit past the round's head, so the standing read reaches the
	// verifier rather than stopping at its no-work check.
	laneCommit(t, repo, l, "past.txt")
	_, err = handIn(repo.Root(), id, path, stages, Options{}, nil, true)
	if r := mustRefusal(t, err); !strings.Contains(r.Reason, "not a fidelity verdict") {
		t.Fatalf("the standing return reaches the audit's verifier and is refused there: %+v", r)
	}
	st, _ := ReadState(repo.Root(), id)
	for _, e := range st.Record {
		if e.Stage == StageAuditInconclusive {
			t.Fatalf("a standing return writes no inconclusive line: %+v", e)
		}
	}
}

// TestAStopsCollectionDoesNotNameAnAuditInconclusive: a stop or a take-over
// collects every return standing at its await's path whose agent it cannot
// show alive (collectArrived), a host-run agent's included, which may still be
// writing it. Such a return, refused, writes no audit-inconclusive line, so it
// cannot take the round's one line from a return later handed in.
func TestAStopsCollectionDoesNotNameAnAuditInconclusive(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("1")})
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implemented(t, repo, id, stages, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleAuditor {
		t.Fatalf("want the intent-auditor handed out: %+v %v", res, err)
	}
	path := filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Receipt))
	if err := os.WriteFile(path, []byte(`{"_type":"abcd/intent-fid`), 0o600); err != nil {
		t.Fatal(err)
	}
	notes := collectArrived(repo.Root(), id, stages, nil, nil, Options{})
	if !strings.Contains(notes["lane-1"], "did not verify") {
		t.Fatalf("the collection reads the half-written return and names its refusal: %+v", notes)
	}
	inconclusive := func() int {
		st, _ := ReadState(repo.Root(), id)
		n := 0
		for _, e := range st.Record {
			if e.Stage == StageAuditInconclusive {
				n++
			}
		}
		return n
	}
	if n := inconclusive(); n != 0 {
		t.Fatalf("a collected return writes no inconclusive line: %d", n)
	}
	// The round's line is still the hand-in's to write.
	if err := os.WriteFile(path, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = Receipt(repo.Root(), id, path, stages, Options{})
	mustRefusal(t, err)
	if n := inconclusive(); n != 1 {
		t.Fatalf("a hand-in after the collection names the round's audit once: %d", n)
	}
}

// TestAnUnmeetableCriterionHandsTheLaneBackAtOnce is itd-50's criterion 2, its
// second ending: an audit that judges a criterion unmeetable as written stops
// the lane as unachievable on that round, with fix rounds left under the cap,
// and starts nothing further; the hand-back names the criterion and the
// auditor's reason, sanitised, so the person replans from it.
func TestAnUnmeetableCriterionHandsTheLaneBackAtOnce(t *testing.T) {
	repo := briefRepo(t, agentsMarked)
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	id, stages := start.RunID, DefaultStages()
	implementedOnce(t, repo, id, "one.txt")
	passRound(t, repo, id, stages, RoleRuthless, RoleSecurity)
	// The reason runs past the 200 bytes the state keeps, with a two-byte rune
	// across the cut, so the cut walks back to a rune start.
	handBack(t, repo, id, stages, RoleAuditor, unmeetablePrefix+"it asks for a write the record forbids\u001b[31m"+strings.Repeat("é", 150))

	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Awaiting != nil || res.Stage != StageHandedBack || res.Complete || res.HandBack == nil {
		t.Fatalf("an unmeetable criterion hands the lane back and starts no fix round: %+v", res)
	}
	st, err := ReadState(repo.Root(), id)
	if err != nil {
		t.Fatalf("the state the hand-back wrote reads back: %v", err)
	}
	lane := st.Lanes[0]
	hb := lane.HandBack
	if lane.Stage != StageHandedBack || hb == nil || hb.Verdict != VerdictUnachievable || hb.Round != 1 || hb.FixRounds != 0 {
		t.Fatalf("the lane stops as unachievable on its first round, with no fix round taken: %+v", hb)
	}
	if len(hb.Unmeetable) != 1 || !strings.HasPrefix(hb.Unmeetable[0], "ac-1: it asks for a write the record forbids") || strings.ContainsRune(hb.Unmeetable[0], '\u001b') {
		t.Fatalf("the hand-back names the unmeetable criterion and its reason, sanitised: %q", hb.Unmeetable)
	}
	kept, cut := strings.CutSuffix(strings.TrimPrefix(hb.Unmeetable[0], "ac-1: "), "…")
	if !cut || len(kept) > unmeetableReasonBytes || len(kept) < unmeetableReasonBytes-1 || !utf8.ValidString(kept) {
		t.Fatalf("a reason past %d bytes is cut on a rune start and marked cut: %d bytes, cut %v: %q", unmeetableReasonBytes, len(kept), cut, hb.Unmeetable[0])
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, lane.ID, "validate", "round-1", FixDirName)); !os.IsNotExist(err) {
		t.Fatalf("no fix brief is written for an unmeetable criterion: %v", err)
	}
	for _, want := range []string{"itd-10", "handed back", "unachievable", "unmeetable as written", "in the auditor's words: ac-1: \"it asks for a write the record forbids"} {
		if !strings.Contains(res.Next, want) {
			t.Fatalf("the hand-back is loud, naming %q: %s", want, res.Next)
		}
	}
	_, err = advance(repo.Root(), id, stages, Options{})
	if r := mustRefusal(t, err); r.Stage != string(StageHandedBack) || !strings.Contains(r.Reason, "unmeetable as written") {
		t.Fatalf("a later step starts nothing further and names the unmeetable criterion: %+v", r)
	}
	// Version 33 is the first to keep it: a file stating version 32 that
	// carries it is not one that version wrote.
	editState(t, repo.Root(), id, func(doc map[string]any) { doc["schema_version"] = schemaVersionUnmeetable })
	if _, err := ReadState(repo.Root(), id); err == nil || !strings.Contains(err.Error(), "`unmeetable`") {
		t.Fatalf("a version-32 file carrying an unmeetable criterion is refused, naming it: %v", err)
	}
	// The round's audit keeps it too, and is refused on its own once the
	// hand-back carries none.
	editState(t, repo.Root(), id, func(doc map[string]any) {
		delete(doc["lanes"].([]any)[0].(map[string]any)["hand_back"].(map[string]any), "unmeetable")
	})
	if _, err := ReadState(repo.Root(), id); err == nil || !strings.Contains(err.Error(), "`unmeetable` on lane-1's round 1 audit") {
		t.Fatalf("a version-32 file whose round audit alone carries an unmeetable criterion is refused, naming it: %v", err)
	}
}
