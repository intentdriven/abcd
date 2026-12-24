package history

// listing_test.go — the listing reads a record's header and no more, and
// returns exactly what reading every record whole returns.

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// countListingReads counts the bytes the listing's reader hands back.
func countListingReads(t *testing.T) *int64 {
	t.Helper()
	var read int64
	real := readRecordPrefix
	readRecordPrefix = func(path string, limit int64, enough func([]byte) bool) ([]byte, error) {
		data, err := real(path, limit, enough)
		read += int64(len(data))
		return data, err
	}
	t.Cleanup(func() { readRecordPrefix = real })
	return &read
}

const listingHead = "---\nschema: 2\nsession_id: s\nroot_commit: r\nsource_sha256: h\nsource_kind: native\n"

// writeSized writes head and lengthens the file to size with a hole.
func writeSized(t *testing.T, path, head string, size int64) {
	t.Helper()
	if err := os.WriteFile(path, []byte(head), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
}

// heapAfterGC is the heap still live once two collections have run.
func heapAfterGC() int64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}

// testStamp is a context stamp of the shape the store keeps.
const testStamp = "abcd.context-stamp/reading/rdg-2601010000000001/0123456789ab"

// writeRecords writes n records of one body into dir in the store's own format.
func writeRecords(t *testing.T, dir string, n int, body string) {
	t.Helper()
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		r := Record{
			SessionID: fmt.Sprintf("session-%d", i), RootCommit: strings.Repeat("a", 40),
			CapturedAt: at.Add(time.Duration(i) * time.Second), SourceKind: RouteNative, SourceTool: ToolHost,
			SourceSHA256: strings.Repeat("b", 64), AgentID: fmt.Sprintf("agent-%d", i),
			ContextStamps: []string{testStamp},
		}
		name := filepath.Join(dir, recordFilename(r.CapturedAt, r.SessionID, r.AgentID))
		if err := os.WriteFile(name, marshalRecord(r, body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListKeepsNoRecordBody(t *testing.T) {
	dir := t.TempDir()
	writeRecords(t, dir, 64, strings.Repeat("x", 1<<20))

	before := heapAfterGC()
	got, err := listRecords(dir)
	if err != nil {
		t.Fatal(err)
	}
	kept := heapAfterGC() - before
	if len(got) != 64 {
		t.Fatalf("listed %d records, want 64", len(got))
	}
	if kept >= 8<<20 {
		t.Errorf("the listing of 64 records of 1 MiB keeps %d MiB after a collection, want under 8", kept>>20)
	}
	runtime.KeepAlive(got)
}

func TestListReadsOnlyRecordHeaders(t *testing.T) {
	dir := t.TempDir()
	writeRecords(t, dir, 64, strings.Repeat("x", 1<<20))
	var total int64
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		total += info.Size()
	}
	read := countListingReads(t)
	got, err := listRecords(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 64 {
		t.Fatalf("listed %d records, want 64", len(got))
	}
	if *read == 0 || *read*100 >= total {
		t.Errorf("the listing read %d of the store's %d bytes, want under 1 percent", *read, total)
	}
}

// A record counts as the stored copy only while it reads whole: a drain removes
// the staged copy of a transcript it takes to be stored.
func TestARecordThatNoLongerReadsIsNotAStoredCopy(t *testing.T) {
	repoRoot, home := setupStore(t)
	drain := func() DrainResult {
		t.Helper()
		if _, err := Stage(repoRoot, testRootSHA, mainStage("sess-again"), []byte("assistant: done\n")); err != nil {
			t.Fatal(err)
		}
		res, err := Drain(repoRoot, testRootSHA, DrainBudget{})
		if err != nil || len(res.Failed) != 0 {
			t.Fatalf("Drain: %+v, %v", res.Failed, err)
		}
		return res
	}
	first := drain().Captured
	if len(first) != 1 {
		t.Fatalf("captured %d records, want 1", len(first))
	}
	// The listing gets the header, and the file passes the size cap once it has.
	read := readRecordPrefix
	t.Cleanup(func() { readRecordPrefix = read })
	readRecordPrefix = func(path string, limit int64, enough func([]byte) bool) ([]byte, error) {
		data, err := read(path, limit, enough)
		if err == nil && filepath.Base(path) == filepath.Base(first[0].Path) {
			if err := os.Truncate(path, limit+1); err != nil {
				t.Fatal(err)
			}
		}
		return data, err
	}

	again := drain().Captured
	if len(again) != 1 || filepath.Base(again[0].Path) == filepath.Base(first[0].Path) {
		t.Fatalf("the transcript staged again was stored as %+v, want one new record", again)
	}
	if data, err := fsutil.ReadGuarded(again[0].Path, maxTranscriptBytes); err != nil {
		t.Errorf("the new record does not read: %v", err)
	} else if _, body, err := parseRecord(data); err != nil || body != "assistant: done\n" {
		t.Errorf("the new record holds %q, %v", body, err)
	}
	if names := stagedNames(t, home); len(names) != 0 {
		t.Errorf("staged copy survived: %v", names)
	}
}

// A header of the writer's own shape, every field and a run of context stamps
// with it, is settled by the first piece.
func TestAWrittenHeaderIsReadInOnePiece(t *testing.T) {
	full := Record{
		SessionID: "0f8fad5b-d9cb-469f-a165-70867728950e", RootCommit: strings.Repeat("a", 40),
		CapturedAt: time.Date(2026, 1, 2, 3, 4, 5, 123456789, time.UTC), SourceKind: RouteNative, SourceTool: ToolHost,
		SourceSHA256: strings.Repeat("b", 64), Secrets: 123, HomePaths: 4567, AgentID: "a0123456789abcdef",
		ParentAgentID: "a123456789abcdef0", AgentType: "plugin-name:agent-name", SpawnDepth: 3,
		SpawnToolUseID: "toolu_01ABCDEFGHJKLMNPQRSTUVWX", LineageSource: "hook", SpawnAttribution: "sidecar",
		AdoptedProject: "-Users-someone-projects-a-repository-name",
	}
	main := Record{SessionID: full.SessionID, RootCommit: full.RootCommit, CapturedAt: full.CapturedAt,
		SourceKind: RouteNative, SourceTool: ToolHost, SourceSHA256: full.SourceSHA256}
	stamped := full
	for i := range 40 {
		stamped.ContextStamps = append(stamped.ContextStamps, fmt.Sprintf("abcd.context-stamp/reading/rdg-%016d/0123456789ab", i))
	}
	for name, r := range map[string]Record{"main": main, "sub-agent": full, "40 stamps": stamped} {
		header := len(marshalRecord(r, "")) - len(marshalBody(""))
		t.Logf("%s header: %d bytes", name, header)
		if header > fsutil.FirstPieceBytes {
			t.Errorf("the %s header is %d bytes, over the first piece of %d", name, header, fsutil.FirstPieceBytes)
		}
	}
}

// listWholeFiles is the listing as it was: every record read whole.
func listWholeFiles(t *testing.T, dir string) []Record {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []Record
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		data, err := fsutil.ReadGuarded(p, maxTranscriptBytes)
		if err != nil {
			continue
		}
		r, _, err := parseRecord(data)
		if err != nil {
			continue
		}
		r.Path = p
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].CapturedAt.Equal(out[j].CapturedAt) {
			return out[i].CapturedAt.After(out[j].CapturedAt)
		}
		return out[i].Path > out[j].Path
	})
	return out
}

func TestListMatchesReadingEveryRecordWhole(t *testing.T) {
	body := strings.Repeat("a body line\n", 90000) // over 1 MiB
	record := listingHead + "---\n" + body
	write := func(name, content string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	type listingCase struct {
		name string
		lay  func(*testing.T, string)
		want int
		read int // the bytes the listing must read; 0 is not held
	}
	cases := []listingCase{
		{name: "a main-thread record", lay: write("a.md", record), want: 1},
		{name: "every field", lay: write("a.md", listingHead+"source_tool: host\ncaptured_at: 2026-01-02T03:04:05.000000006Z\n"+
			"redacted_secrets: 2\nredacted_home_paths: 3\nagent_id: a1\nparent_agent_id: a0\nagent_type: general\nspawn_depth: 2\n"+
			"spawn_tool_use_id: toolu_1\nlineage_source: hook\nspawn_attribution: sidecar\nadopted_project: p\n"+
			"context_stamps: "+testStamp+",junk,"+testStamp+"\n---\n"+body), want: 1},
		{name: "a fused kind", lay: write("a.md", strings.Replace(record, "source_kind: native", "source_kind: specstory-import", 1)), want: 1},
		{name: "a fused kind against its tool", lay: write("a.md", strings.Replace(record, "source_kind: native", "source_kind: specstory-import\nsource_tool: other", 1)), want: 0},
		{name: "several records, two captured together", lay: func(t *testing.T, dir string) {
			for name, at := range map[string]string{"a.md": "2026-01-01T00:00:00Z", "b.md": "2026-03-01T00:00:00Z", "c.md": "2026-02-01T00:00:00Z", "d.md": "2026-02-01T00:00:00Z"} {
				write(name, listingHead+"captured_at: "+at+"\n---\n"+body)(t, dir)
			}
		}, want: 4},
		{name: "a record at the size cap", lay: func(t *testing.T, dir string) {
			writeSized(t, filepath.Join(dir, "a.md"), listingHead+"---\n", maxTranscriptBytes)
		}, want: 1},
		{name: "a record over the size cap", lay: func(t *testing.T, dir string) {
			writeSized(t, filepath.Join(dir, "a.md"), listingHead+"---\n", maxTranscriptBytes+1)
		}, want: 0},
		{name: "no opening fence", lay: write("a.md", body), want: 0, read: fsutil.FirstPieceBytes},
		{name: "the opening fence alone", lay: write("a.md", "---\n"), want: 0},
		{name: "a header that never ends", lay: write("a.md", listingHead+body), want: 0},
		{name: "a closing fence with no newline", lay: write("a.md", listingHead+"---"), want: 0},
		{name: "a missing field", lay: write("a.md", "---\nsession_id: s\nroot_commit: r\n---\n"+body), want: 0},
		{name: "an unreadable captured_at", lay: write("a.md", listingHead+"captured_at: yesterday\n---\n"+body), want: 0},
		{name: "an empty file", lay: write("a.md", ""), want: 0},
		{name: "a file shorter than a fence", lay: write("a.md", "--"), want: 0},
		{name: "a link to a record", lay: func(t *testing.T, dir string) {
			target := filepath.Join(t.TempDir(), "elsewhere.md")
			if err := os.WriteFile(target, []byte(record), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(dir, "a.md")); err != nil {
				t.Fatal(err)
			}
		}, want: 0},
		{name: "a pipe", lay: func(t *testing.T, dir string) {
			if err := syscall.Mkfifo(filepath.Join(dir, "a.md"), 0o600); err != nil {
				t.Skipf("no named pipes here: %v", err)
			}
		}, want: 0},
		{name: "a directory named like a record", lay: func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "a.md"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, want: 0},
		{name: "a record under another name", lay: write("a.txt", record), want: 0},
	}
	// headerClosingAt is a record whose closing fence starts at byte at.
	headerClosingAt := func(at int) string {
		head := listingHead + "pad: "
		return head + strings.Repeat("p", at-len(head)) + "\n---\n" + body
	}
	// pieces is what reading in doubling pieces takes to cover n bytes.
	pieces := func(n int) int {
		total := 0
		for piece := fsutil.FirstPieceBytes; total < n; piece *= 2 {
			total += piece
		}
		return total
	}
	// Each offset around the first two piece borders, so the closing fence
	// falls before, across and after each, and a header longer than both.
	var ats []int
	for delta := -8; delta <= 8; delta++ {
		ats = append(ats, fsutil.FirstPieceBytes+delta, 3*fsutil.FirstPieceBytes+delta)
	}
	ats = append(ats, 10*fsutil.FirstPieceBytes+100)
	for _, at := range ats {
		cases = append(cases, listingCase{name: fmt.Sprintf("a header closing at byte %d", at),
			lay: write("a.md", headerClosingAt(at)), want: 1, read: pieces(at + len("\n---\n"))})
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			c.lay(t, dir)
			read := countListingReads(t)
			got, err := listRecords(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != c.want {
				t.Fatalf("listed %d records, want %d", len(got), c.want)
			}
			if whole := listWholeFiles(t, dir); !reflect.DeepEqual(got, whole) {
				t.Errorf("the listing differs from reading every record whole:\n got %+v\nwant %+v", got, whole)
			}
			if c.read > 0 && *read != int64(c.read) {
				t.Errorf("the listing read %d bytes, want %d", *read, c.read)
			}
		})
	}
}
