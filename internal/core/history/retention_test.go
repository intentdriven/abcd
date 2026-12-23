package history

// retention_test.go — no value the store keeps may hold the large text it was
// cut from. A listing reads each record's header alone, and what a listing, a
// thread or a redaction keeps is its own copy.

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func TestThreadsKeepNoRecordBody(t *testing.T) {
	line := func(role, id, content string) string {
		return fmt.Sprintf(`{"type":%q,"timestamp":"2026-01-01T00:00:00Z","message":{"id":%q,"role":%q,"content":%q}}`, role, id, role, content)
	}
	// Delegates of many large turns between a small head and a small tail: the
	// spine shows only those two, so only they may be kept.
	turns := []string{line("user", "", "head")}
	for i := range 4 {
		turns = append(turns, line("assistant", fmt.Sprintf("m%d", i), strings.Repeat("y", 256<<10)))
	}
	turns = append(turns, line("user", "", "tail"))
	dir := t.TempDir()
	writeRecords(t, dir, 8, strings.Join(turns, "\n"))
	records, err := listRecords(dir)
	if err != nil {
		t.Fatal(err)
	}

	before := heapAfterGC()
	threads, _ := loadThreads(records, ModeSpine)
	kept := heapAfterGC() - before
	if len(threads) != 8 {
		t.Fatalf("loaded %d threads, want 8", len(threads))
	}
	if got := threads[0].turns[0].raw; len(got) != 1 || got[0] != turns[0] {
		t.Fatalf("the head turn keeps %d source lines, want its own one", len(got))
	}
	if kept >= 2<<20 {
		t.Errorf("8 spine threads over 8 MiB of bodies keep %d KiB after a collection, want under 2 MiB", kept>>10)
	}
	runtime.KeepAlive(threads)
	// Alive across both measurements, or whatever the listing still held would
	// be freed between them and hide what the threads keep.
	runtime.KeepAlive(records)
}

func TestUnframedScalarsKeepNoTranscript(t *testing.T) {
	body := []byte(strings.Repeat("x", 1<<20))
	var scalars [][]string
	before := heapAfterGC()
	for range 8 {
		framed, err := frameLineage(CaptureMeta{AgentID: "agent-1", Tool: ToolHost}, body)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := unframeLineage(framed)
		if err != nil {
			t.Fatal(err)
		}
		scalars = append(scalars, got)
	}
	kept := heapAfterGC() - before
	if scalars[0][0] != "agent-1" {
		t.Fatalf("first scalar = %q", scalars[0][0])
	}
	if kept >= 1<<20 {
		t.Errorf("the scalars of 8 frames over 1 MiB each keep %d KiB after a collection, want under 1 MiB", kept>>10)
	}
	runtime.KeepAlive(scalars)
}
