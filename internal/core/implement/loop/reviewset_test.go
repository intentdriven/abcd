package loop

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// The review set and the class map (itd-2610240922461281, spc-2610240951109420
// step 1): review.reviewers, review.judge and review.max_reviewers resolved
// once when a run starts, the class map models.classes read from the machine
// or the bundled default alone, and the set kept in the run's state.

func reviewRole(t *testing.T, rs *ReviewSet, role string) RoleReviewers {
	t.Helper()
	if rs == nil {
		t.Fatal("the run carries no review set")
	}
	for _, r := range rs.Roles {
		if r.Role == role {
			return r
		}
	}
	t.Fatalf("the review set names no %s: %+v", role, *rs)
	return RoleReviewers{}
}

func classesOf(r RoleReviewers) []string {
	out := make([]string, 0, len(r.Reviewers))
	for _, c := range r.Reviewers {
		out = append(out, c.Class)
	}
	return out
}

func reviewRecord(t *testing.T, st State) string {
	t.Helper()
	for _, e := range st.Record {
		if e.Stage == StageReview {
			return e.Note
		}
	}
	t.Fatalf("the run record names no review set: %+v", st.Record)
	return ""
}

// TestTheBundledReviewSetIsOneReviewerPerRole: with no review set in any
// layer, each reviewer role runs once, at the research class
// (iss-2612021707229946, narrowing itd-2611101419006280 decision 4; a second
// reviewer is review.reviewers' to ask for), named with the model the bundled
// map holds for it, the judge is the top class and waits on calibration, and
// the payload, the state and the record name the bundled layer. The package's
// fixtures run the pair abcd's own repository configures (TestMain), so this
// test puts the shipped list back for its own run.
func TestTheBundledReviewSetIsOneReviewerPerRole(t *testing.T) {
	fixture := BundledReviewers
	BundledReviewers = shippedReviewers
	t.Cleanup(func() { BundledReviewers = fixture })
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	res, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleRuthless, RoleSecurity} {
		r := reviewRole(t, res.Review, role)
		if got := strings.Join(classesOf(r), ","); got != "research" || r.Layer != "bundled" || r.Origin != "bundled" {
			t.Fatalf("%s = %+v, want research alone from the bundled layer", role, r)
		}
		if r.Reviewers[0].Model != BundledClasses[ClassResearch] || r.Reviewers[0].MapLayer != "bundled" {
			t.Fatalf("the class names the model the bundled map holds: %+v", r.Reviewers)
		}
	}
	j := res.Review.Judge
	if j == nil || j.Class != ClassTop || j.Model != BundledClasses[ClassTop] || j.Layer != "bundled" || j.Status != JudgeWaiting || j.Active() {
		t.Fatalf("the bundled judge is top, waiting: %+v", j)
	}
	if res.Review.MaxReviewers.Value != 2 || res.Review.MaxReviewers.Layer != "bundled" {
		t.Fatalf("the ceiling stays two, so a configured pair still fits: %+v", *res.Review)
	}
	st, err := ReadState(repo.Root(), res.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(classesOf(reviewRole(t, st.Review, RoleSecurity)), ","); got != "research" {
		t.Fatalf("the state keeps the set: %s", got)
	}
	if st.Review.Judge == nil || st.Review.Judge.Status != JudgeWaiting {
		t.Fatalf("the state keeps the judge waiting: %+v", st.Review.Judge)
	}
	note := reviewRecord(t, st)
	for _, want := range []string{"research (" + BundledClasses[ClassResearch], "bundled", "judge top (" + BundledClasses[ClassTop]} {
		if !strings.Contains(note, want) {
			t.Fatalf("the record names %q: %q", want, note)
		}
	}
	if strings.Contains(note, "default (") {
		t.Fatalf("the record names no second reviewer: %q", note)
	}
	if len(res.Diagnostics) != 0 {
		t.Fatalf("the bundled set says nothing on stderr: %q", res.Diagnostics)
	}

	// review.reviewers stays the way to run two: abcd's own repository names
	// both classes, and each role runs the pair from the repository's layer.
	os.RemoveAll(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir)))
	repoConfig(t, repo, `{"review": {"reviewers": ["research", "default"]}}`)
	res, err = Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleRuthless, RoleSecurity} {
		if r := reviewRole(t, res.Review, role); strings.Join(classesOf(r), ",") != "research,default" || r.Layer != "repo" || r.Clamped != 0 {
			t.Fatalf("%s runs the configured pair: %+v", role, r)
		}
	}
}

// TestTheReviewSetPayloadNamesEachValuesLayer: a machine list, a repository
// list for one role and a machine class each name their own layer and file.
func TestTheReviewSetPayloadNamesEachValuesLayer(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"review": {"reviewers": ["research"]}, "models": {"classes": {"research": "acme/big-1"}}}`)
	repoConfig(t, repo, `{"review": {"reviewers": {"security-reviewer": ["top", "small"]}}}`)
	res, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	ruth := reviewRole(t, res.Review, RoleRuthless)
	if strings.Join(classesOf(ruth), ",") != "research" || ruth.Layer != "machine" || ruth.Origin != abcdhome.Display("config.json") {
		t.Fatalf("the ruthless reviewer falls to the machine's list: %+v", ruth)
	}
	if c := ruth.Reviewers[0]; c.Model != "acme/big-1" || c.MapLayer != "machine" || c.MapOrigin != abcdhome.Display("config.json") {
		t.Fatalf("the machine's class names its model and file: %+v", c)
	}
	sec := reviewRole(t, res.Review, RoleSecurity)
	if strings.Join(classesOf(sec), ",") != "top,small" || sec.Layer != "repo" || sec.Origin != ".abcd/config.json" {
		t.Fatalf("the security reviewer takes the repository's list: %+v", sec)
	}
	if c := sec.Reviewers[1]; c.Model != BundledClasses[ClassSmall] || c.MapLayer != "bundled" {
		t.Fatalf("a class the machine leaves out is the bundled map's: %+v", c)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["review"]; !ok {
		t.Fatalf("the payload carries review beside pace: %s", raw)
	}
	if _, ok := payload["diagnostics"]; ok {
		t.Fatalf("the diagnostics go to stderr, not the payload: %s", raw)
	}
}

// TestARepositoryListAboveTheMachinesCeilingIsClamped: the repository's
// count applies only up to the machine's ceiling, and the clamp is one line
// naming both files.
func TestARepositoryListAboveTheMachinesCeilingIsClamped(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	machineConfig(t, `{"review": {"max_reviewers": 1}}`)
	repoConfig(t, repo, `{"review": {"reviewers": ["default", "top"]}}`)
	res, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleRuthless, RoleSecurity} {
		r := reviewRole(t, res.Review, role)
		if strings.Join(classesOf(r), ",") != "default" || r.Clamped != 2 {
			t.Fatalf("%s is clamped to the machine's one: %+v", role, r)
		}
	}
	if res.Review.MaxReviewers.Value != 1 || res.Review.MaxReviewers.Layer != "machine" {
		t.Fatalf("the ceiling names the machine: %+v", res.Review.MaxReviewers)
	}
	if len(res.Diagnostics) != 1 {
		t.Fatalf("one line on stderr, got %q", res.Diagnostics)
	}
	d := res.Diagnostics[0]
	if !strings.Contains(d, ".abcd/config.json") || !strings.Contains(d, abcdhome.Display("config.json")) || !strings.Contains(d, "review.max_reviewers") {
		t.Fatalf("the clamp names both files: %q", d)
	}

	// With no machine ceiling the bundled two applies, and a list of two is
	// not clamped.
	machineConfig(t, `{}`)
	os.RemoveAll(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir)))
	res, err = Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r := reviewRole(t, res.Review, RoleRuthless); strings.Join(classesOf(r), ",") != "default,top" || r.Clamped != 0 || len(res.Diagnostics) != 0 {
		t.Fatalf("two fit the bundled ceiling: %+v %q", r, res.Diagnostics)
	}
}

// TestTheRepositoryCannotSetTheCeilingOrTheClassMap: the ceiling and the class
// map are the machine's; a repository value of either is skipped with a
// warning naming the machine's file, and the run starts on the rest.
func TestTheRepositoryCannotSetTheCeilingOrTheClassMap(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	repoConfig(t, repo, `{"review": {"max_reviewers": 1}, "models": {"classes": {"research": "acme/cheap-1"}}}`)
	res, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil {
		t.Fatal(err)
	}
	r := reviewRole(t, res.Review, RoleRuthless)
	if strings.Join(classesOf(r), ",") != "research,default" || r.Reviewers[0].Model != BundledClasses[ClassResearch] {
		t.Fatalf("the repository's ceiling and map change nothing: %+v", r)
	}
	if res.Review.MaxReviewers.Layer != "bundled" {
		t.Fatalf("the ceiling stays the bundled one: %+v", res.Review.MaxReviewers)
	}
	joined := strings.Join(res.Diagnostics, "\n")
	if len(res.Diagnostics) != 2 || !strings.Contains(joined, "models.classes") || !strings.Contains(joined, "review.max_reviewers") ||
		strings.Count(joined, abcdhome.Display("config.json")) < 2 || !strings.Contains(joined, "skipped") {
		t.Fatalf("each is skipped with a warning naming the machine's file: %q", res.Diagnostics)
	}
}

// TestAnUnknownClassOrAnUncalibratedJudgeIsRefused: a class the map does not
// carry, and a judge no calibration has cleared, are refused at the review
// stage before anything is written; a list past two, or empty, and a class
// route that is not <provider>/<model> are refused there too.
func TestAnUnknownClassOrAnUncalibratedJudgeIsRefused(t *testing.T) {
	cases := []struct {
		name, repo, machine string
		want                []string
	}{
		{name: "unknown class", repo: `{"review": {"reviewers": ["top", "huge"]}}`,
			want: []string{`"huge"`, "models.classes", abcdhome.Display("config.json")}},
		{name: "unknown judge class", machine: `{"review": {"judge": "giant"}}`,
			want: []string{`"giant"`, "models.classes"}},
		{name: "uncalibrated judge", repo: `{"review": {"judge": "research"}}`,
			want: []string{"review.judge", "itd-81", "calibration"}},
		{name: "three reviewers", repo: `{"review": {"reviewers": ["research", "top", "default"]}}`,
			want: []string{"review.reviewers", "one or two"}},
		{name: "no reviewer", repo: `{"review": {"reviewers": []}}`,
			want: []string{"review.reviewers", "one or two"}},
		{name: "unknown role", repo: `{"review": {"reviewers": {"intent-auditor": ["research"]}}}`,
			want: []string{"intent-auditor", RoleRuthless}},
		{name: "misspelt key", repo: `{"review": {"reviewer": ["research"]}}`,
			want: []string{"review.reviewer"}},
		{name: "ceiling past two", machine: `{"review": {"max_reviewers": 3}}`,
			want: []string{"review.max_reviewers", "3"}},
		{name: "a route with no provider", machine: `{"models": {"classes": {"default": "sonnet"}}}`,
			want: []string{"models.classes.default", "<provider>/<model>"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
			if tc.repo != "" {
				repoConfig(t, repo, tc.repo)
			}
			if tc.machine != "" {
				machineConfig(t, tc.machine)
			}
			_, err := Start(repo.Root(), "itd-10", Options{})
			r := mustRefusal(t, err)
			if r.Stage != StageReview || r.Contention {
				t.Fatalf("want the review stage's refusal: %+v", r)
			}
			for _, w := range tc.want {
				if !strings.Contains(r.Reason+" "+r.Remedy, w) {
					t.Fatalf("the refusal names %q: %+v", w, r)
				}
			}
			runTierAbsent(t, repo.Root())
		})
	}
}

// TestACalibratedJudgeJoinsTheSet: once the judge's calibration clears (the
// fixture seam), the judge is kept in the set with its class, model and layer.
func TestACalibratedJudgeJoinsTheSet(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	repoConfig(t, repo, `{"review": {"judge": "research"}}`)
	res, err := Start(repo.Root(), "itd-10", Options{judgeCalibrated: func() (bool, string) { return true, "" }})
	if err != nil {
		t.Fatal(err)
	}
	j := res.Review.Judge
	if j == nil || j.Class != ClassResearch || j.Model != BundledClasses[ClassResearch] || j.Layer != "repo" || j.Origin != ".abcd/config.json" {
		t.Fatalf("the judge is kept with its class and layer: %+v", j)
	}
}

// TestARunningRunKeepsTheReviewSetItStartedWith: the set is read once, when
// the run starts; a resume reports the stored set whatever the files say by
// then, and writes nothing.
func TestARunningRunKeepsTheReviewSetItStartedWith(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	first, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	before := stateBytes(t, repo.Root(), first.RunID)
	repoConfig(t, repo, `{"review": {"reviewers": ["research"]}}`)
	machineConfig(t, `{"models": {"classes": {"research": "acme/other-1"}}}`)
	again, err := Start(repo.Root(), "itd-10", Options{})
	if err != nil || !again.Resumed {
		t.Fatalf("the run resumes: %+v %v", again, err)
	}
	r := reviewRole(t, again.Review, RoleRuthless)
	if strings.Join(classesOf(r), ",") != "research,default" || r.Reviewers[0].Model != BundledClasses[ClassResearch] {
		t.Fatalf("the resume keeps the set the run started with: %+v", r)
	}
	if string(before) != string(stateBytes(t, repo.Root(), first.RunID)) {
		t.Fatal("a resume writes nothing")
	}
}

// TestAStoredReviewSetTheLoopNeverWritesIsRefused: a review set read back
// from the state is held to what the resolver writes, and an older state
// carrying one is not one its version wrote.
func TestAStoredReviewSetTheLoopNeverWritesIsRefused(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	res, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(res.RunID)))
	orig, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	current := fmt.Sprintf(`"schema_version": %d`, SchemaVersion)
	unreviewed := fmt.Sprintf(`"schema_version": %d`, schemaVersionUnreviewed)
	for name, edit := range map[string]func(string) string{
		"a layer it never writes": func(s string) string {
			return strings.Replace(s, `"map_layer": "bundled"`, `"map_layer": "elsewhere"`, 1)
		},
		"a class it never names": func(s string) string { return strings.Replace(s, `"class": "top"`, `"class": "huge"`, 1) },
		"an older version":       func(s string) string { return strings.Replace(s, current, unreviewed, 1) },
	} {
		t.Run(name, func(t *testing.T) {
			edited := edit(string(orig))
			if edited == string(orig) {
				t.Fatalf("the edit changed nothing; the state is:\n%s", orig)
			}
			if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := ReadState(repo.Root(), res.RunID)
			if r := mustRefusal(t, err); r.Stage != "state" {
				t.Fatalf("want the state's refusal: %+v", r)
			}
		})
	}
	if err := os.WriteFile(path, orig, 0o600); err != nil {
		t.Fatal(err)
	}

	// A state written before review sets reads as a run with none.
	older := strings.Replace(string(orig), current, unreviewed, 1)
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(older), &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "review")
	delete(m, "admitted")
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := ReadState(repo.Root(), res.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Review != nil || st.SchemaVersion != SchemaVersion {
		t.Fatalf("an older run reads with no review set at the current version: %+v %d", st.Review, st.SchemaVersion)
	}
}

// unreviewOlder drops the review set from a state document whose
// schema_version an edit set below 15: a new run writes one, and no file of
// an earlier version carries it, so a test that reads a run as an older
// version reads it as that version would have written it.
// unmodelOlder drops what version 27 added (validate_other_model_test.go): the
// review set's class map and unlaunchable classes, each receipt's named model,
// and each reviewer's writers' and reviewer's models and its mark.
func unmodelOlder(doc map[string]any) {
	if rs, ok := doc["review"].(map[string]any); ok {
		delete(rs, "classes")
		delete(rs, "unlaunchable")
	}
	lanes, _ := doc["lanes"].([]any)
	for _, l := range lanes {
		lm, _ := l.(map[string]any)
		receipts, _ := lm["receipts"].([]any)
		for _, r := range receipts {
			if rm, ok := r.(map[string]any); ok {
				delete(rm, "named")
			}
		}
		rounds, _ := lm["validation"].([]any)
		for _, r := range rounds {
			rm, _ := r.(map[string]any)
			vs, _ := rm["validators"].([]any)
			for _, v := range vs {
				if vm, ok := v.(map[string]any); ok {
					delete(vm, "writer_models")
					delete(vm, "reviewer_model")
					delete(vm, "reviewer_named")
					delete(vm, "models_unrecorded")
				}
			}
		}
	}
}

func unreviewOlder(doc map[string]any) {
	var v int
	switch n := doc["schema_version"].(type) {
	case int:
		v = n
	case float64:
		v = int(n)
	default:
		return
	}
	if v <= schemaVersionUnrearmed {
		unrearmOlder(doc)
	}
	if v <= schemaVersionUndigested {
		undigestOlder(doc)
	}
	if v <= schemaVersionUnreviewed {
		delete(doc, "review")
	}
	if v <= schemaVersionUnadmitted {
		delete(doc, "admitted")
	}
	if v <= schemaVersionUnmodelled {
		unmodelOlder(doc)
	}
	if v <= schemaVersionUnkeyed {
		unkeyOlder(doc)
	}
	if v <= schemaVersionUnrenamed {
		unrenameOlder(doc)
	}
}

// unrearmOlder rewrites a state document as a version before 32 wrote it: no
// landing keeps its re-arms, the removal it last armed again for or the time
// of its own last arming.
func unrearmOlder(doc map[string]any) {
	lanes, _ := doc["lanes"].([]any)
	for _, l := range lanes {
		lm, _ := l.(map[string]any)
		if ld, ok := lm["landing"].(map[string]any); ok {
			delete(ld, "rearms")
			delete(ld, "rearmed_removal")
			delete(ld, "armed_at")
		}
	}
}

// undigestOlder rewrites a state document as a version before 31 wrote it:
// no validator keeps a digest of its return.
func undigestOlder(doc map[string]any) {
	lanes, _ := doc["lanes"].([]any)
	for _, l := range lanes {
		lm, _ := l.(map[string]any)
		rounds, _ := lm["validation"].([]any)
		for _, r := range rounds {
			rm, _ := r.(map[string]any)
			vs, _ := rm["validators"].([]any)
			for _, v := range vs {
				if vm, ok := v.(map[string]any); ok {
					delete(vm, "return_sha256")
				}
			}
		}
	}
}

// olderClasses maps each class name to the name the same class took before
// version 25 (itd-2611101419006280), the inverse of renamedClasses.
var olderClasses = map[string]string{ClassResearch: "top", ClassTop: "middle", ClassDefault: "below", ClassSmall: "smallest"}

// renameNewer rewrites a state document of a version before 25 as the read
// migrates it: every stored class label by its new name, and a stored judge
// active.
func renameNewer(doc map[string]any) {
	label := func(m map[string]any) {
		if c, ok := m["class"].(string); ok && c != "" {
			m["class"] = renamedClasses[c]
		}
	}
	each := func(v any, f func(map[string]any)) {
		list, _ := v.([]any)
		for _, x := range list {
			if m, ok := x.(map[string]any); ok {
				f(m)
			}
		}
	}
	if rv, ok := doc["review"].(map[string]any); ok {
		each(rv["roles"], func(r map[string]any) { each(r["reviewers"], label) })
		if j, ok := rv["judge"].(map[string]any); ok {
			label(j)
			j["status"] = JudgeActive
		}
	}
	each(doc["lanes"], func(l map[string]any) {
		each(l["awaits"], label)
		each(l["validation"], func(r map[string]any) { each(r["validators"], label) })
	})
}

// unrenameOlder rewrites a state document as a version before 25 wrote it:
// every stored class label by its old name, no judge's status and no
// effort. A judge that waits was never stored before version 25, so it is
// dropped.
func unrenameOlder(doc map[string]any) {
	label := func(m map[string]any) {
		if c, ok := m["class"].(string); ok && c != "" {
			m["class"] = olderClasses[c]
		}
		for _, k := range []string{"effort", "effort_layer", "effort_origin"} {
			delete(m, k)
		}
	}
	each := func(v any, f func(map[string]any)) {
		list, _ := v.([]any)
		for _, x := range list {
			if m, ok := x.(map[string]any); ok {
				f(m)
			}
		}
	}
	if rv, ok := doc["review"].(map[string]any); ok {
		each(rv["roles"], func(r map[string]any) { each(r["reviewers"], label) })
		if j, ok := rv["judge"].(map[string]any); ok {
			if j["status"] == JudgeWaiting {
				rv["judge"] = nil
			} else {
				delete(j, "status")
				label(j)
			}
		}
	}
	each(doc["lanes"], func(l map[string]any) {
		each(l["awaits"], label)
		each(l["validation"], func(r map[string]any) {
			each(r["validators"], func(v map[string]any) {
				label(v)
				if rt, ok := v["route"].(map[string]any); ok {
					delete(rt, "effort_asked")
				}
			})
		})
	})
}

// unkeyOlder rewrites a state document's rounds as a version before 20 wrote
// them (reviewers.go): one reviewer per role, with no index, class, model or
// model status, no await naming a reviewer, and no round's comparisons. A
// later reviewer of a role is dropped with its await.
func unkeyOlder(doc map[string]any) {
	lanes, _ := doc["lanes"].([]any)
	for _, l := range lanes {
		lm, ok := l.(map[string]any)
		if !ok {
			continue
		}
		dropped := map[string]bool{}
		rounds, _ := lm["validation"].([]any)
		for _, r := range rounds {
			rm, ok := r.(map[string]any)
			if !ok {
				continue
			}
			delete(rm, "comparisons")
			vs, _ := rm["validators"].([]any)
			kept := []any{}
			for _, v := range vs {
				vm, ok := v.(map[string]any)
				if !ok {
					continue
				}
				if _, later := vm["reviewer"]; later {
					dropped[fmt.Sprint(vm["return"])] = true
					continue
				}
				for _, k := range []string{"class", "model", "model_status"} {
					delete(vm, k)
				}
				kept = append(kept, vm)
			}
			rm["validators"] = kept
		}
		awaits, _ := lm["awaits"].([]any)
		var keptAwaits []any
		for _, a := range awaits {
			am, ok := a.(map[string]any)
			if !ok || dropped[fmt.Sprint(am["receipt"])] {
				continue
			}
			for _, k := range []string{"reviewer", "class", "model"} {
				delete(am, k)
			}
			keptAwaits = append(keptAwaits, am)
		}
		if awaits != nil {
			if len(keptAwaits) == 0 {
				delete(lm, "awaits")
			} else {
				lm["awaits"] = keptAwaits
			}
		}
	}
}

// olderState is a state file rewritten at version v, without the review set
// no file of a version before 15 carries.
func olderState(t *testing.T, data []byte, v int) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc["schema_version"] = v
	unreviewOlder(doc)
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestTheBundledMapReadsAsOtherClassByClass: every model the bundled class map
// ships is a name the comparison reads, and the models of every two different
// bundled classes are other models, as each pair was before the comparison
// read a version only from the numbers straight after the family. So a run on
// the bundled map is never handed back for a class no comparison can read,
// and its reviewer moves to every class the map holds beside the writer's.
func TestTheBundledMapReadsAsOtherClassByClass(t *testing.T) {
	classes := slices.Sorted(maps.Keys(BundledClasses))
	if len(classes) < 2 {
		t.Fatalf("premise: the bundled map holds more than one class: %v", classes)
	}
	for _, a := range classes {
		if !matrix.KnownModel(BundledClasses[a]) {
			t.Errorf("the %s class's %q is not a name the comparison reads", a, BundledClasses[a])
		}
		for _, b := range classes {
			if a != b && !matrix.OtherModel(BundledClasses[a], BundledClasses[b]) {
				t.Errorf("the %s class's %q and the %s class's %q read as one model", a, BundledClasses[a], b, BundledClasses[b])
			}
		}
	}
}
