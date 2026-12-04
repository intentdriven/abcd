package launch

// preflight_report.go — the pre-flight report a preview and a cut both leave
// (itd-65 AC7, spc-2609201955279019 piece 5): one writer both callers share.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// Report modes: which run wrote the report.
const (
	ModePreview = "preview"
	ModeCut     = "cut"
)

// Report verdicts.
const (
	VerdictClear   = "clear"
	VerdictRefused = "refused"
)

// preflightReportRelDir is where every report lands: the gitignored local
// tier's logs, one directory per run. It is never committed, and the dirty-tree
// gate never reads it as dirt.
const preflightReportRelDir = localTierPrefix + "logs/launch"

// PreflightReport is one run's pre-flight record: every gate, every refusal,
// every warning, and the dirty-tree override when one was used.
type PreflightReport struct {
	Mode     string        `json:"mode"`
	At       time.Time     `json:"at"`
	Version  string        `json:"version,omitempty"`
	Verdict  string        `json:"verdict"`
	Refusals []string      `json:"refusals"`
	Warnings []string      `json:"warnings"`
	Gates    []GateSummary `json:"gates"`
	// AllowDirty records that --allow-dirty waived the dirty-tree gate, and
	// Dirty every uncommitted path the gate saw.
	AllowDirty bool     `json:"allow_dirty"`
	Dirty      []string `json:"dirty,omitempty"`
	// Parity is the file-level diff against the previous release's payload,
	// and DeepSmoke the deep installability tier, when the run made them.
	Parity    *ParityReport    `json:"parity,omitempty"`
	DeepSmoke *DeepSmokeReport `json:"deep_smoke,omitempty"`
	// Targets lists every planned intent that names a release it must land by
	// and has not shipped (itd-2609212103572513). It is a report, not a gate:
	// it never changes the verdict.
	Targets []TargetedIntent `json:"targets,omitempty"`
	// Cut is the release cut the preview read beside the bundle: the next
	// tag, the base tag and the guard's findings (spc-2610040741034208 step
	// 4). A preview's report carries it once the front door hands it in; a
	// cut's report, and a report written before it was kept, carry none.
	Cut *ReleaseCut `json:"cut,omitempty"`
}

// ReleaseCut is the release cut a preview reads beside its bundle, as the
// pre-flight report keeps it (spc-2610040741034208 step 4, D25): the tag the
// next release would carry, the tag the cut is measured from, and every
// finding the unfixed-findings guard names, each by its record id and
// severity. It is the source of the dashboard's Next release and Next release
// cut tiles, so the dashboard reads a record `abcd launch --dry-run` owns
// rather than cutting a release itself. The cut is read above this package
// (internal/core/release reaches it through the changelog), so the front door
// hands it in as data. Every field is optional: a report written before the
// cut was kept reads with Cut nil, and a cut that could not be read keeps
// only why.
type ReleaseCut struct {
	// NextTag is the derived version as a git tag, empty when the cut
	// releases nothing or refused before deriving one.
	NextTag string `json:"next_tag,omitempty"`
	// BaseTag is the release tag the cut is measured from, empty when none
	// resolved.
	BaseTag string `json:"base_tag,omitempty"`
	// Findings is every finding the guard names: the unfixed ones that
	// block, the waived ones it lets through, and the ones deleted instead
	// of answered.
	Findings []CutFinding `json:"findings,omitempty"`
	// Error says why the cut could not be read, in place of the rest.
	Error string `json:"error,omitempty"`
}

// CutFinding is one finding the guard names: its record id, its severity as
// the record states it ("" when it states none), and which of the guard's
// lists named it.
type CutFinding struct {
	ID       string `json:"id"`
	Severity string `json:"severity"`
	Status   string `json:"status"`
}

// The guard's lists a CutFinding comes from.
const (
	CutFindingUnfixed = "unfixed"
	CutFindingWaived  = "waived"
	CutFindingDeleted = "deleted"
)

// PreflightReport is the preview's pre-flight record. The clock is the
// caller's: a report is a durable artefact, and a core that read the clock
// itself would put an unpinnable input inside it.
func (r DryRunReport) PreflightReport(at time.Time) PreflightReport {
	rep := newPreflightReport(ModePreview, at, r.Version, r.WouldRefuseOn, r.Warnings, r.Gates, false, nil)
	rep.Parity, rep.DeepSmoke = r.Parity, r.DeepSmoke
	rep.Targets = r.Targets
	return rep
}

// PreflightReport is the cut's pre-flight record, for the version the cut will
// carry (empty when the cut has not derived one yet).
func (p PayloadPrecheck) PreflightReport(at time.Time, version string) PreflightReport {
	rep := newPreflightReport(ModeCut, at, version, p.Refusals, p.Warnings, p.Gates, p.AllowDirty, p.Dirty)
	rep.Parity, rep.DeepSmoke = p.Parity, p.DeepSmoke
	return rep
}

func newPreflightReport(mode string, at time.Time, version string, refusals, warnings []string,
	gates []GateSummary, allowDirty bool, dirty []string) PreflightReport {
	rep := PreflightReport{
		Mode: mode, At: at.UTC(), Version: version, Verdict: VerdictClear,
		Refusals: append([]string{}, refusals...), Warnings: append([]string{}, warnings...),
		Gates: gates, AllowDirty: allowDirty, Dirty: dirty,
	}
	if len(rep.Refusals) > 0 {
		rep.Verdict = VerdictRefused
	}
	return rep
}

// WritePreflightReport writes rep as preflight.json and preflight.md into a
// directory of its own under .abcd/.work.local/logs/launch/, named for the
// report's instant, and returns that directory repo-relative. Two runs in one
// second get two directories: the directory is created exclusively, never
// reused.
//
// repoRoot is resolved through its symlinks before the directory proof: the
// launch verbs hand in the shell's logical working directory, and a checkout
// entered through a symlinked path is the user's own, so only a symlink at or
// below the checkout's .abcd is refused (the iss-2609261108448674 sweep).
func WritePreflightReport(repoRoot string, rep PreflightReport) (string, error) {
	repoRoot = fsutil.RealExistingPath(repoRoot)
	if err := fsutil.EnsureRealDirAll(repoRoot, filepath.FromSlash(preflightReportRelDir), 0o755); err != nil {
		return "", fmt.Errorf("the pre-flight report directory: %w", err)
	}
	stamp := rep.At.UTC().Format("20060102T150405Z")
	rel := ""
	for n := 0; ; n++ {
		name := stamp
		if n > 0 {
			name = fmt.Sprintf("%s-%03d", stamp, n)
		}
		candidate := path.Join(preflightReportRelDir, name)
		err := os.Mkdir(filepath.Join(repoRoot, filepath.FromSlash(candidate)), 0o755)
		if err == nil {
			rel = candidate
			break
		}
		if !errors.Is(err, os.ErrExist) || n >= 999 {
			return "", fmt.Errorf("the pre-flight report directory: %w", err)
		}
	}
	dir := filepath.Join(repoRoot, filepath.FromSlash(rel))
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	if err := fsutil.WriteFileAtomic(filepath.Join(dir, "preflight.json"), append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	if err := fsutil.WriteFileAtomic(filepath.Join(dir, "preflight.md"), []byte(rep.Markdown()), 0o644); err != nil {
		return "", err
	}
	return rel, nil
}

// Markdown renders the report for a person: the verdict, every refusal, every
// warning, the override when one was used, and the gate table.
func (rep PreflightReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Launch pre-flight report (%s)\n\n", rep.Mode)
	fmt.Fprintf(&b, "- at: %s\n", rep.At.UTC().Format(time.RFC3339))
	if rep.Version != "" {
		fmt.Fprintf(&b, "- version: %s\n", rep.Version)
	}
	fmt.Fprintf(&b, "- verdict: **%s**\n", rep.Verdict)
	if rep.AllowDirty {
		fmt.Fprintf(&b, "- --allow-dirty: the dirty-tree gate was waived for %d uncommitted path(s)\n", len(rep.Dirty))
	}
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n## %s\n\n", title)
		for _, l := range lines {
			fmt.Fprintf(&b, "- %s\n", l)
		}
	}
	section("Refusals", rep.Refusals)
	section("Warnings", rep.Warnings)
	if rep.AllowDirty {
		section("Carried by --allow-dirty", rep.Dirty)
	}
	if len(rep.Targets) > 0 {
		lines := make([]string, 0, len(rep.Targets))
		for _, t := range rep.Targets {
			line := fmt.Sprintf("%s targets %s (%s)", t.ID, t.Target, t.Path)
			if t.Invalid != "" {
				line += "; not a legal target: " + t.Invalid
			}
			lines = append(lines, line)
		}
		section("Targeted, not shipped", lines)
	}
	if rep.Cut != nil {
		b.WriteString(rep.Cut.Markdown())
	}
	if rep.Parity != nil {
		b.WriteString(rep.Parity.Markdown())
	}
	b.WriteString("\n## Gates\n\n| Gate | Tier | Status | Detail |\n|---|---|---|---|\n")
	for _, g := range rep.Gates {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", g.Name, orDash(g.Tier), g.Status, strings.ReplaceAll(g.Detail, "|", "\\|"))
	}
	return b.String()
}

// Markdown renders the cut's section of the report: the tags, and each
// finding the guard names by its record id, severity and list; or why the cut
// was not read.
func (c ReleaseCut) Markdown() string {
	var b strings.Builder
	b.WriteString("\n## Release cut\n\n")
	if c.Error != "" {
		fmt.Fprintf(&b, "- not read: %s\n", c.Error)
		return b.String()
	}
	fmt.Fprintf(&b, "- next tag: %s\n", orDash(c.NextTag))
	fmt.Fprintf(&b, "- base tag: %s\n", orDash(c.BaseTag))
	if len(c.Findings) == 0 {
		b.WriteString("- findings the guard names: none\n")
	}
	for _, f := range c.Findings {
		sev := f.Severity
		if sev == "" {
			sev = "no severity"
		}
		fmt.Fprintf(&b, "- %s (%s, %s)\n", f.ID, sev, f.Status)
	}
	return b.String()
}

// maxPreflightReportBytes caps a report on read. A report is a few gate rows
// and their findings; one near this size is not one the launch verbs wrote.
const maxPreflightReportBytes = 8 << 20

// maxPreviewDirs bounds how many report directories readLatestPreview looks
// in, newest first, for a preview: cuts write reports too, and a run of cuts
// with no preview between them is short.
const maxPreviewDirs = 64

// readLatestPreview reads the newest preview's pre-flight report in the
// checkout at repoRoot (spc-2610040741034208 step 11 exports it when the
// dashboard's tiles call it; an exported function nothing outside its package
// reaches fails the reach audit until then): the report `abcd launch --dry-run` last left in the
// local tier, which the dashboard's Next release and Next release cut tiles
// read (spc-2610040741034208 step 4). It writes nothing. Every level from the
// checkout down to the reports' directory is walked as a real directory and
// never through a symlink, and each report is read as a regular file within
// its cap. ok is false, with no error, when no preview's report is there; a
// report written before the cut was kept reads with Cut nil, and a directory
// or report that cannot be read is skipped for the next newest. An error
// means the reports' directory is there and could not be read, and names no
// path.
func readLatestPreview(repoRoot string) (PreflightReport, bool, error) {
	repoRoot = fsutil.RealExistingPath(repoRoot)
	if ok, err := fsutil.ProbeRealDirAll(repoRoot, preflightReportRelDir); err != nil {
		return PreflightReport{}, false, errors.New("the pre-flight reports' directory is not a real directory, so no report was read")
	} else if !ok {
		return PreflightReport{}, false, nil
	}
	dir, err := fsutil.OpenRealDirIn(repoRoot, preflightReportRelDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return PreflightReport{}, false, nil
		}
		return PreflightReport{}, false, errors.New("the pre-flight reports' directory could not be opened, so no report was read")
	}
	defer dir.Close()
	f, err := dir.Open(".")
	if err != nil {
		return PreflightReport{}, false, errors.New("the pre-flight reports' directory could not be listed")
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return PreflightReport{}, false, errors.New("the pre-flight reports' directory could not be listed")
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && e.Type()&os.ModeSymlink == 0 {
			names = append(names, e.Name())
		}
	}
	// A directory is named for its report's instant (and a suffix for a
	// second run in the same second), so the names sort by age.
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	if len(names) > maxPreviewDirs {
		names = names[:maxPreviewDirs]
	}
	for _, name := range names {
		data, err := fsutil.ReadGuardedInRoot(dir, name+"/preflight.json", maxPreflightReportBytes)
		if err != nil {
			continue
		}
		var rep PreflightReport
		if err := json.Unmarshal(data, &rep); err != nil || rep.Mode != ModePreview {
			continue
		}
		return rep, true, nil
	}
	return PreflightReport{}, false, nil
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
