package launch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDryRunReportCarriesTheCut: the preview's pre-flight report keeps the
// release cut beside the bundle — the next tag, the base tag and every
// finding the guard names, each by its record id and severity — in its JSON
// and its Markdown; the reader returns the newest preview's report
// with it; a cut report and an older preview, written before the cut was
// kept, read as they were, the older one with no cut; and a cut that could
// not be read reads back as the one fixed reason.
func TestDryRunReportCarriesTheCut(t *testing.T) {
	root := t.TempDir()

	if _, ok, err := ReadLatestPreview(context.Background(), root, previewNow); err != nil || ok {
		t.Fatalf("a checkout with no report read ok=%v, %v; want nothing and no error", ok, err)
	}

	older := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), Version: "0.4.0", Verdict: VerdictClear}
	if _, err := WritePreflightReport(root, older); err != nil {
		t.Fatalf("WritePreflightReport: %v", err)
	}
	got, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok {
		t.Fatalf("the older preview did not read: ok=%v, %v", ok, err)
	}
	if got.Cut != nil || got.Version != "0.4.0" {
		t.Errorf("the older preview read as %+v, want its version and no cut", got)
	}

	rep := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), Version: "0.4.1", Verdict: VerdictClear,
		Cut: &ReleaseCut{NextTag: "v0.4.1", BaseTag: "v0.4.0", Findings: []CutFinding{
			{ID: "iss-90", Severity: "major", Status: CutFindingWaived},
			{ID: "iss-91", Severity: "critical", Status: CutFindingUnfixed},
		}}}
	rel, err := WritePreflightReport(root, rep)
	if err != nil {
		t.Fatalf("WritePreflightReport: %v", err)
	}
	// A cut written after the preview is not the preview: the reader skips it.
	cut := PreflightReport{Mode: ModeCut, At: time.Date(2026, 12, 4, 22, 0, 0, 0, time.UTC), Version: "0.4.1", Verdict: VerdictClear}
	if _, err := WritePreflightReport(root, cut); err != nil {
		t.Fatalf("WritePreflightReport: %v", err)
	}

	got, ok, err = ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok {
		t.Fatalf("ReadLatestPreview: ok=%v, %v", ok, err)
	}
	if got.Cut == nil || got.Version != "0.4.1" {
		t.Fatalf("the newest preview read as %+v, want the preview with its cut", got)
	}
	if got.Cut.NextTag != "v0.4.1" || got.Cut.BaseTag != "v0.4.0" || len(got.Cut.Findings) != 2 ||
		got.Cut.Findings[0] != (CutFinding{ID: "iss-90", Severity: "major", Status: CutFindingWaived}) ||
		got.Cut.Findings[1] != (CutFinding{ID: "iss-91", Severity: "critical", Status: CutFindingUnfixed}) {
		t.Errorf("the cut read back as %+v", *got.Cut)
	}

	md, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel), "preflight.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## Release cut", "next tag: v0.4.1", "base tag: v0.4.0", "iss-90 (major, waived)", "iss-91 (critical, unfixed)"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("the Markdown report does not say %q:\n%s", want, md)
		}
	}

	unread := (&ReleaseCut{Error: "the release record could not be read"})
	rep.Cut, rep.At = unread, rep.At.Add(time.Hour*2)
	if _, err := WritePreflightReport(root, rep); err != nil {
		t.Fatal(err)
	}
	got, _, _ = ReadLatestPreview(context.Background(), root, previewNow)
	if got.Cut == nil || got.Cut.Error != CutUnreadReason || got.Cut.NextTag != "" || len(got.Cut.Findings) != 0 {
		t.Errorf("an unread cut read back as %+v, want the fixed reason alone", got.Cut)
	}
}

// previewAt lays a preview's report for instant at, through the writer, and
// returns its directory, absolute.
func previewAt(t *testing.T, root string, at time.Time, cut *ReleaseCut) string {
	t.Helper()
	rel, err := WritePreflightReport(root, PreflightReport{Mode: ModePreview, At: at, Version: "0.4.1", Verdict: VerdictClear, Cut: cut})
	if err != nil {
		t.Fatalf("WritePreflightReport: %v", err)
	}
	return filepath.Join(root, filepath.FromSlash(rel))
}

// TestDryRunReportReaderRefusesSymlinks: the reader never follows a symlink
// to a report: not a symlinked reports' directory, not a symlinked run
// directory, not a symlinked preflight.json; each is refused or skipped, and
// the newest real report beneath is read instead where there is one.
func TestDryRunReportReaderRefusesSymlinks(t *testing.T) {
	elsewhere := t.TempDir()
	planted := previewAt(t, elsewhere, time.Date(2026, 12, 4, 23, 0, 0, 0, time.UTC), &ReleaseCut{NextTag: "v9.9.9"})

	t.Run("the reports' directory", func(t *testing.T) {
		root := t.TempDir()
		logs := filepath.Join(root, ".abcd", ".work.local", "logs")
		if err := os.MkdirAll(logs, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Dir(planted), filepath.Join(logs, "launch")); err != nil {
			t.Fatal(err)
		}
		if rep, ok, _ := ReadLatestPreview(context.Background(), root, previewNow); ok {
			t.Errorf("read through a symlinked reports' directory: %+v", rep)
		}
	})

	t.Run("a run directory", func(t *testing.T) {
		root := t.TempDir()
		real := previewAt(t, root, time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), &ReleaseCut{NextTag: "v0.4.1"})
		if err := os.Symlink(planted, filepath.Join(filepath.Dir(real), filepath.Base(planted))); err != nil {
			t.Fatal(err)
		}
		rep, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
		if err != nil || !ok || rep.Cut == nil || rep.Cut.NextTag != "v0.4.1" {
			t.Errorf("read %+v (ok=%v, %v), want the real report beneath the symlinked run directory", rep.Cut, ok, err)
		}
	})

	t.Run("a report file", func(t *testing.T) {
		root := t.TempDir()
		previewAt(t, root, time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), &ReleaseCut{NextTag: "v0.4.1"})
		later := previewAt(t, root, time.Date(2026, 12, 4, 23, 0, 0, 0, time.UTC), nil)
		leaf := filepath.Join(later, "preflight.json")
		if err := os.Remove(leaf); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(planted, "preflight.json"), leaf); err != nil {
			t.Fatal(err)
		}
		rep, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
		if err != nil || !ok || rep.Cut == nil || rep.Cut.NextTag != "v0.4.1" {
			t.Errorf("read %+v (ok=%v, %v), want the real report beneath the symlinked one", rep.Cut, ok, err)
		}
	})
}

// TestDryRunReportReaderNormalisesAHandLaidReport: a report the dry run did
// not write is read only in the shapes the dry run writes: a tag not of a
// release tag's shape dropped, a finding kept only with an issue id and one
// of the guard's lists, a severity outside the schema read as none, the
// reason replaced by the one fixed sentence; a directory not named as the writer names one, or a
// report whose recorded instant is not its directory's, is not read at all.
func TestDryRunReportReaderNormalisesAHandLaidReport(t *testing.T) {
	root := t.TempDir()
	dir := previewAt(t, root, time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC), &ReleaseCut{
		NextTag: "v0.4.1\x1b[2J", BaseTag: "v0.4.0",
		Findings: []CutFinding{
			{ID: "iss-90", Severity: "major\u202e", Status: CutFindingWaived},
			{ID: "iss-91\x1b]8;;", Severity: "critical", Status: CutFindingUnfixed},
			{ID: "iss-92", Severity: "critical", Status: "ignored"},
			{ID: "iss-93", Severity: "minor", Status: CutFindingDeleted},
		},
		Error: "line one\u2028" + strings.Repeat("\u0007z", 300),
	})
	rep, ok, err := ReadLatestPreview(context.Background(), root, previewNow)
	if err != nil || !ok || rep.Cut == nil {
		t.Fatalf("ReadLatestPreview: %+v, ok=%v, %v", rep, ok, err)
	}
	c := rep.Cut
	if c.NextTag != "" || c.BaseTag != "v0.4.0" {
		t.Errorf("tags = %q, %q; want the malformed next tag dropped and the base tag kept", c.NextTag, c.BaseTag)
	}
	want := []CutFinding{{ID: "iss-90", Severity: "", Status: CutFindingWaived}, {ID: "iss-93", Severity: "minor", Status: CutFindingDeleted}}
	if len(c.Findings) != len(want) || c.Findings[0] != want[0] || c.Findings[1] != want[1] {
		t.Errorf("findings = %+v, want %+v", c.Findings, want)
	}
	if c.Error != CutUnreadReason {
		t.Errorf("the reason another hand wrote was kept: %q", c.Error)
	}

	// The same report under a later name than its instant is not read, nor
	// is one under a name the writer never gives.
	for _, name := range []string{"20991231T000000Z", "zzz-latest"} {
		forged := filepath.Join(filepath.Dir(dir), name)
		if err := os.Mkdir(forged, 0o755); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "preflight.json"))
		if err != nil {
			t.Fatal(err)
		}
		forgedData := strings.Replace(string(data), "v0.4.0", "v8.8.8", 1)
		if err := os.WriteFile(filepath.Join(forged, "preflight.json"), []byte(forgedData), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if rep, _, _ := ReadLatestPreview(context.Background(), root, previewNow); rep.Cut == nil || rep.Cut.BaseTag != "v0.4.0" {
		t.Errorf("a report laid under a name not its own was read: %+v", rep.Cut)
	}
}
