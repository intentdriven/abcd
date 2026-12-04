package launch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDryRunReportCarriesTheCut: the preview's pre-flight report keeps the
// release cut beside the bundle — the next tag, the base tag and every
// finding the guard names, each by its record id and severity — in its JSON
// and its Markdown; the exported reader returns the newest preview's report
// with it; a cut report and an older preview, written before the cut was
// kept, read as they were, the older one with no cut; and a cut that could
// not be read keeps only why.
func TestDryRunReportCarriesTheCut(t *testing.T) {
	root := t.TempDir()

	if _, ok, err := ReadLatestPreview(root); err != nil || ok {
		t.Fatalf("a checkout with no report read ok=%v, %v; want nothing and no error", ok, err)
	}

	older := PreflightReport{Mode: ModePreview, At: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC), Version: "0.4.0", Verdict: VerdictClear}
	if _, err := WritePreflightReport(root, older); err != nil {
		t.Fatalf("WritePreflightReport: %v", err)
	}
	got, ok, err := ReadLatestPreview(root)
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

	got, ok, err = ReadLatestPreview(root)
	if err != nil || !ok {
		t.Fatalf("ReadLatestPreview: ok=%v, %v", ok, err)
	}
	if got.Mode != ModePreview || got.Cut == nil {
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
	got, _, _ = ReadLatestPreview(root)
	if got.Cut == nil || got.Cut.Error == "" || got.Cut.NextTag != "" || len(got.Cut.Findings) != 0 {
		t.Errorf("an unread cut read back as %+v, want its reason alone", got.Cut)
	}
	if md := got.Markdown(); !strings.Contains(md, "not read: the release record could not be read") {
		t.Errorf("the Markdown report does not say why the cut was not read:\n%s", md)
	}
}
