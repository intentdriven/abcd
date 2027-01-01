package loop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// releasedDrainKeys are the keys drain.json can hold as v0.19.1 reads them at
// schema version 5, by the type that holds them, read from that release's own
// source.
const releasedDrainKeys = `
Cost: amount unit
DrainForming: hold lead members
DrainFormingMember: hold issue
DrainHold: claimed_at commit expires_at fork_allowed fork_unchecked
DrainJudgement: answer applied at hold issue kind note reason remedy_sha256 route
DrainJudging: adapter_asked answer hold issue remedy_sha256 request requested_at routed_asked
DrainLane: bundle ci_minutes issue opened_at outcome pr run_id split
DrainLapse: dropped_at issue lapsed_at requested_at
DrainOriginWait: hourly_since kind next_probe_at probes since
DrainPendingHandBack: at blob issue kind why
DrainRoute: at blob draft from home issue kind question reason route rule wrote
DrainSkip: at reason target
DrainState: bundle_max ended_at forming hand_backs in_work_max judge_fallbacks judgements judging lanes lapsed
  max next_eligible_at origin_wait pace pending_hand_backs rule schema_version skips started_at stopped
  updated_at waiting waiting_until window_started_at
FallbackReceipt: asked at detail ran reason role spent
LocalPin: context_length kv_cache_type quantisation runtime runtime_version weights_file weights_sha256
LocalServed: context_length model quantisation runtime_version tool_calls weights_sha256
Pace: fix_rounds pause_minutes sub_agents work_minutes
PaceValue: layer origin value
Pin: allow_fallbacks canonical_slug data_collection order quantizations require_parameters
RouteRecord: asked model override ran
Sides: cost effort_asked finish_reason harness_version local local_pin local_served model_asked
  pin_config_sha256 prompt_sha256 provider_pin served_models served_provider unpinned usage
Spend: charged_runs cost usage
Unpinned: field reason
Usage: cache_read_tokens cache_write_tokens completion_tokens prompt_tokens reasoning_tokens
`

// unstoredDrainKeys are keys that a type drain.json holds can be stored with,
// and that no drain stores there. FallbackReceipt.place is a lane's review's
// (codex_place.go), never a drain's judgement's, and a drain state holding one
// is refused on write and on read
// (TestADrainNeverStoresAFallbackReceiptsPlace). DrainJudging.fenced_end is
// kept beside the state and taken out of what is stored
// (TestADrainKeepsAFencedEndBesideItsState).
var unstoredDrainKeys = []string{"FallbackReceipt.place", "DrainJudging.fenced_end"}

// TestTheDrainStateStoresOnlyKeysTheReleaseReads: the hooks run the installed
// release, which reads drain.json strictly and up to schema version 5, the
// version this build writes for every state but one waiting on a connected
// review, so one key it does not know makes it refuse the whole state
// (dcn-2612042325075359). Words go in a key there is, or in a file beside the
// state; a key added on purpose changes the list here once every release a hook
// can run reads it.
func TestTheDrainStateStoresOnlyKeysTheReleaseReads(t *testing.T) {
	var want []string
	holder := ""
	for _, w := range strings.Fields(releasedDrainKeys) {
		if name, ok := strings.CutSuffix(w, ":"); ok {
			holder = name
			continue
		}
		want = append(want, holder+"."+w)
	}
	got := storedKeys(reflect.TypeOf(DrainState{}))
	for _, k := range got {
		if !slices.Contains(want, k) && !slices.Contains(unstoredDrainKeys, k) {
			t.Errorf("drain.json would hold %s, which the installed release refuses the whole state over", k)
		}
	}
	for _, k := range want {
		if !slices.Contains(got, k) {
			t.Errorf("drain.json no longer holds %s, so this build refuses a state the release wrote with it", k)
		}
	}
	for _, k := range unstoredDrainKeys {
		if !slices.Contains(got, k) || slices.Contains(want, k) {
			t.Errorf("%s needs no place among the keys a drain never stores: take it out", k)
		}
	}
}

// TestADrainNeverStoresAFallbackReceiptsPlace: a drain state whose judge
// fallback receipt names a `place` is not written, to drain.json or to the copy
// kept of an ended drain, and a drain.json holding one, which no drain wrote,
// is refused when it is read, without the path being echoed.
func TestADrainNeverStoresAFallbackReceiptsPlace(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	root := repo.Root()
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, dirPerm); err != nil {
		t.Fatal(err)
	}
	st := writtenDrain()
	unplaced := runner.FallbackReceipt{At: st.UpdatedAt, Role: RoleDrainJudge, Asked: "opencode",
		Reason: runner.ReasonFailed, Detail: "it did not run", Ran: runner.Host}
	placed := unplaced
	placed.Place = "lane-1/a-review.json"
	st.JudgeFallbacks = []runner.FallbackReceipt{unplaced, placed}
	const named = "`place` on judge fallback receipt 2"

	if err := writeDrain(root, st); err == nil || !strings.Contains(err.Error(), named) {
		t.Errorf("a drain state naming a receipt's place is written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(DrainStateRel))); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the refused state reached drain.json: %v", err)
	}
	// The copy kept of an ended drain is encoded by the same function.
	if data, err := encodeDrain(st); err == nil {
		t.Errorf("a drain state naming a receipt's place is encoded: %s", data)
	}

	writeDrainAt(t, root, st, drainSchemaVersionUnreviewed)
	_, _, err := readDrain(root)
	rf := mustRefusal(t, err)
	if !strings.Contains(rf.Reason, named) || strings.Contains(rf.Reason, placed.Place) {
		t.Errorf("a drain.json naming a receipt's place is refused naming the key, not the path: %q", rf.Reason)
	}

	st.JudgeFallbacks = []runner.FallbackReceipt{unplaced}
	if err := writeDrain(root, st); err != nil {
		t.Fatalf("the same state with no place is written: %v", err)
	}
	if got, _, err := readDrain(root); err != nil || len(got.JudgeFallbacks) != 1 {
		t.Fatalf("and it reads: %+v %v", got.JudgeFallbacks, err)
	}
}

// TestADrainKeepsAFencedEndBesideItsState: the mark of a request a fenced run
// ended is read back with the state, for that request alone, and drain.json
// never holds its key.
func TestADrainKeepsAFencedEndBesideItsState(t *testing.T) {
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	root := repo.Root()
	if err := fsutil.EnsureRealDirAll(root, RunRelDir, dirPerm); err != nil {
		t.Fatal(err)
	}
	marked := func() bool {
		t.Helper()
		got, _, err := readDrain(root)
		if err != nil || got.Judging == nil {
			t.Fatalf("the state reads: %+v %v", got.Judging, err)
		}
		return got.Judging.FencedEnd
	}

	st := writtenDrain()
	st.Judging.FencedEnd = true
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(DrainStateRel)))
	if err != nil || strings.Contains(string(data), "fenced_end") {
		t.Errorf("drain.json holds the mark: %v\n%s", err, data)
	}
	if !st.Judging.FencedEnd || !marked() {
		t.Error("the mark is not kept with the request")
	}

	changed := writtenDrain()
	changed.Judging.RemedySHA256 = strings.Repeat("ef", 32)
	writeDrainAt(t, root, changed, drainSchemaVersionUnreviewed)
	if marked() {
		t.Error("the mark of one request is read over another")
	}

	st.Judging.FencedEnd = false
	if err := writeDrain(root, st); err != nil {
		t.Fatal(err)
	}
	if marked() {
		t.Error("a request no longer marked reads as marked")
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(drainFencedJudgeRel))); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the mark's file stays: %v", err)
	}
}

// storedKeys is every key a value of t is stored with, as <type>.<key>, those
// of abcd's own types it holds included.
func storedKeys(t reflect.Type) []string {
	seen := map[reflect.Type]bool{}
	var keys []string
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
			walk(t.Elem())
			return
		case reflect.Struct:
		default:
			return
		}
		if seen[t] || !strings.Contains(t.PkgPath(), "/abcd/") {
			return
		}
		seen[t] = true
		for i := range t.NumField() {
			f := t.Field(i)
			key := strings.Split(f.Tag.Get("json"), ",")[0]
			if !f.IsExported() || key == "-" {
				continue
			}
			if !f.Anonymous || key != "" {
				keys = append(keys, t.Name()+"."+key)
			}
			walk(f.Type)
		}
	}
	walk(t)
	return keys
}
