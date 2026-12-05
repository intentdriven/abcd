package launch

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// previewNow is the instant the reader is asked at in these tests: after
// every honest report they lay.
var previewNow = time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)

// layReport writes a preflight.json under the reports' directory, in a run
// directory named name, holding body, as a hand other than the dry run's
// would lay it.
func layReport(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(preflightReportRelDir), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "preflight.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestDryRunReportReaderRefusesAReportFromTheFuture: a report whose run
// directory and recorded instant are both set after the instant the reader
// is asked at is never read, so it cannot stand above the dry runs that
// follow it; and sixteen such directories do not fill the reader's bound
// and hide the honest preview beneath them.
func TestDryRunReportReaderRefusesAReportFromTheFuture(t *testing.T) {
	t.Run("one forged pair", func(t *testing.T) {
		root := t.TempDir()
		previewAt(t, root, time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), &ReleaseCut{NextTag: "v0.4.1"})
		layReport(t, root, "20991231T000000Z",
			`{"mode":"preview","at":"2099-12-31T00:00:00Z","verdict":"clear","cut":{"next_tag":"v9.9.9"}}`)
		got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
		if err != nil || !ok || got.Cut == nil || got.Cut.NextTag != "v0.4.1" {
			t.Errorf("read %+v (ok=%v, %v), want the honest preview and not the report dated 2099", got.Cut, ok, err)
		}
	})
	t.Run("sixteen ahead", func(t *testing.T) {
		root := t.TempDir()
		previewAt(t, root, time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), &ReleaseCut{NextTag: "v0.4.1"})
		for i := 0; i < maxPreviewDirs+2; i++ {
			at := time.Date(2099, 1, 1, 0, 0, i, 0, time.UTC)
			layReport(t, root, at.Format("20060102T150405Z"),
				fmt.Sprintf(`{"mode":"cut","at":%q,"verdict":"clear"}`, at.Format(time.RFC3339)))
		}
		got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
		if err != nil || !ok || got.Cut == nil || got.Cut.NextTag != "v0.4.1" {
			t.Errorf("read %+v (ok=%v, %v), want the honest preview beneath the directories dated ahead", got.Cut, ok, err)
		}
	})
	t.Run("a report a moment ahead of the clock is read", func(t *testing.T) {
		root := t.TempDir()
		previewAt(t, root, previewNow.Add(30*time.Second), &ReleaseCut{NextTag: "v0.4.2"})
		got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
		if err != nil || !ok || got.Cut == nil || got.Cut.NextTag != "v0.4.2" {
			t.Errorf("read %+v (ok=%v, %v), want a report within the clock's allowance read", got.Cut, ok, err)
		}
	})
}

// TestDryRunReportReaderReturnsOnlyWhatTheTilesDraw: a hand-laid report
// holding hostile values in every field comes back as the summary the tiles
// draw: its version only in a release's shape, its verdict only one of the
// two, its refusals and warnings as counts and never as text, no path from
// its dirty list, and a cut that could not be read as the one fixed reason.
func TestDryRunReportReaderReturnsOnlyWhatTheTilesDraw(t *testing.T) {
	root := t.TempDir()
	at := time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)
	hostile := "/home/someone/secret\x1b[2J‮"
	body, err := json.Marshal(map[string]any{
		"mode": "preview", "at": at.Format(time.RFC3339),
		"version": "0.4.1" + hostile, "verdict": "clear" + hostile,
		"refusals": []string{hostile, hostile}, "warnings": []string{hostile},
		"gates":       []map[string]string{{"name": hostile, "status": "ran", "detail": hostile}},
		"allow_dirty": true, "dirty": []string{hostile},
		"targets": []map[string]string{{"id": "itd-1", "target": hostile, "path": hostile}},
		"cut":     map[string]string{"next_tag": "v0.4.1", "error": hostile},
	})
	if err != nil {
		t.Fatal(err)
	}
	layReport(t, root, at.Format("20060102T150405Z"), string(body))
	got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok {
		t.Fatalf("ReadLatestPreview: ok=%v, %v", ok, err)
	}
	if got.Version != "" || got.Verdict != "" {
		t.Errorf("version %q, verdict %q; want both dropped, neither in its shape", got.Version, got.Verdict)
	}
	if got.Refusals != 2 || got.Warnings != 1 {
		t.Errorf("refusals %d, warnings %d; want the counts 2 and 1", got.Refusals, got.Warnings)
	}
	if got.Cut == nil || got.Cut.Error != CutUnreadReason {
		t.Errorf("cut %+v; want the reason as the one fixed sentence", got.Cut)
	}
	if s := fmt.Sprintf("%#v %#v", got, *got.Cut); strings.Contains(s, "someone") || strings.ContainsAny(s, "\x1b‮") {
		t.Errorf("the summary carries the report's hostile text: %s", s)
	}

	layReport(t, root, at.Add(time.Minute).Format("20060102T150405Z"),
		fmt.Sprintf(`{"mode":"preview","at":%q,"version":"v0.4.2","verdict":"refused","refusals":["x"]}`, at.Add(time.Minute).Format(time.RFC3339)))
	got, ok, err = ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok || got.Version != "v0.4.2" || got.Verdict != VerdictRefused || got.Refusals != 1 || got.Cut != nil {
		t.Errorf("an honest report read as %+v (ok=%v, %v)", got, ok, err)
	}
}

// TestDryRunReportReaderReadsOnlyTheLocalTiersOwn: a report a commit
// carries in the local tier was not left there by a dry run in this
// checkout, so the reader passes over it, newest though it is, and reads
// the newest report git does not track.
func TestDryRunReportReaderReadsOnlyTheLocalTiersOwn(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write("README.md", "a project\n")
	repo.Commit("a project's first commit")
	root := repo.Root()
	honest := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC), Version: "0.4.0", Verdict: VerdictClear}
	if _, err := WritePreflightReport(root, honest); err != nil {
		t.Fatal(err)
	}
	carried := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), Version: "9.9.9", Verdict: VerdictClear}
	rel, err := WritePreflightReport(root, carried)
	if err != nil {
		t.Fatal(err)
	}
	repo.Git("add", "-f", rel+"/preflight.json")
	repo.Git("commit", "-q", "-m", "carry a report")
	got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok || got.Version != "0.4.0" {
		t.Errorf("read %+v (ok=%v, %v); want the untracked report, not the one a commit carries", got, ok, err)
	}
}

// TestDryRunReportReaderStopsAtItsBound: the git a report's tracked check
// asks is bound to the reader's context, so a git that never answers ends
// with the context, and the report it did not answer for is not read.
func TestDryRunReportReaderStopsAtItsBound(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Write("README.md", "a project\n")
	repo.Commit("a project's first commit")
	root := repo.Root()
	rep := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC), Version: "0.4.0", Verdict: VerdictClear}
	if _, err := WritePreflightReport(root, rep); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	done := make(chan bool, 1)
	go func() { _, ok, _ := ReadLatestPreview(ctx, root, previewNow); done <- ok }()
	select {
	case ok := <-done:
		if ok {
			t.Error("a report git never answered for was read")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the reader still waited on git ten seconds after a bound of 300 ms")
	}
}
