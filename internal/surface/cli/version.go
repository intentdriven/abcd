package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/update"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/urlguard"
)

// newReleaseFetcher is the seam through which `update --check` reaches the
// network. It is a package var so a test can inject a recording stub and prove
// two things: the check path fetches exactly once, and NO other path
// (`--version`, ahoy, session-start, install) ever constructs it — the
// zero-network invariant of adr-38 tier 1.
// It trusts the roots releaseCheckRoots loads.
var newReleaseFetcher = func() vintage.ReleaseFetcher {
	return vintage.NewGitHubReleaseFetcherWithRoots(releaseCheckRoots())
}

// releaseCheckRoots loads the roots the check trusts, the update path's: loaded
// with the CA overrides out of the environment; a pool that cannot be loaded falls
// back as that path's does.
var releaseCheckRoots = urlguard.OverrideFreeRoots

// resolveUpdateTarget is the disk-only install classification the next-step
// line consults; a package var so a test can pin a shape without a PATH fixture.
var resolveUpdateTarget = ahoy.ResolveUpdateTarget

// checkSource names the network source `update --check` consulted, so the
// report says where "latest" came from (AC5).
const checkSource = "github.com/intentdriven/abcd releases"

// versionOutput is `abcd --version`'s structured result: identity, install mode,
// vintage, and staleness relative to the on-disk reference. The vintage fields
// come from one comparator (ahoy.Vintage), shared with `abcd ahoy` and the
// session-start notice. Check is populated only by `update --check`.
type versionOutput struct {
	core.VersionInfo
	InstallMode string `json:"install_mode,omitempty"`
	Vintage     string `json:"vintage"`
	Staleness   string `json:"staleness"`
	// SupersededRoot is present only when the running binary is served from a
	// plugin root other than the one this session resolves: the silent shape of
	// iss-2609020113012227, where a binary path pinned in a command page reaches
	// a superseded root whose binary answers confidently. The rest of the report
	// is unchanged: this is a note beside the answer, never a different answer.
	SupersededRoot string       `json:"superseded_root,omitempty"`
	Check          *checkResult `json:"check,omitempty"`
	// Copies is every copy of abcd on this computer, read from the disk
	// (itd-2611251834407931); omitted when there is only the one running.
	Copies *versionCopies `json:"copies,omitempty"`
	// Level is, under update --check, each plugin copy behind the latest
	// release with the host's command that levels it: what a yes to abcd
	// update would run, so it can be put to the person before it is given.
	Level []copies.Step `json:"level,omitempty"`
}

// versionCopies is the copies as `abcd --version` carries them: the inventory
// and, while the copies behind wait for a held release, that release.
type versionCopies struct {
	copies.Inventory
	Held *copies.Held `json:"held,omitempty"`
	// notice is what the plain form says of a held release.
	notice copies.Notice
}

// ahoyOutput is `abcd ahoy`'s bare render: the detection envelope plus the
// shared vintage/staleness, so the JSON surface relays them too (AC3).
type ahoyOutput struct {
	ahoy.DetectionResult
	Vintage   string `json:"vintage"`
	Staleness string `json:"staleness"`
	// SupersededRoot, for the reason versionOutput carries it: this render
	// reports the same vintage/staleness pair through the same comparator, so a
	// superseded root produces the same confident wrong answer here.
	SupersededRoot string `json:"superseded_root,omitempty"`
	// ReadmeTool is the README question pair, while it is open, as the host's
	// question tool takes it: one call per ask of the detection's README view,
	// Q1 alone, then the parts as tabs of at most four (spc-2610031704338417).
	// The plugin page passes each on unchanged.
	ReadmeTool []*hostQuestionCall `json:"readme_tool,omitempty"`
	// Copies is every copy of abcd on this computer, beneath the version
	// block (itd-2611251834407931).
	Copies *copiesView `json:"copies,omitempty"`
	// SessionsTool is the live brief session questions, while they are open,
	// as the host's question tool takes them: Q1 alone, then Q2 alone
	// (spc-2610141709430146 step 6). The plugin page passes each on
	// unchanged.
	SessionsTool []*hostQuestionCall `json:"sessions_tool,omitempty"`
}

// checkResult is the explicit network check's outcome, named source and all.
type checkResult struct {
	Latest  string `json:"latest,omitempty"`
	Source  string `json:"source"`
	Verdict string `json:"verdict"`
	// NextStep names the command that takes the update, rendered through the
	// update verb's own dispatch for this install's shape (`abcd update` for a
	// swappable copy, the host's plugin update for a plugin root, brew for a
	// Cellar install). Set only when an update is available.
	NextStep string `json:"next_step,omitempty"`
	// Hold is why a newer release is out but not offered yet: a host plugin
	// catalogue abcd publishes to does not name it (iss-2612131157019899).
	// NextStep is empty then, since abcd update would hold it too.
	Hold *update.Hold `json:"hold,omitempty"`
	// state is the outcome as update --check's plain output draws it: one of
	// the checkState values. Never serialised; Verdict is the JSON's.
	state checkState
	// looked is the one line the plain form says of a catalogue read made for
	// the command-path binary with no plugin step to level: that the release
	// still waits, or why the read could not tell. Never serialised.
	looked string
}

// checkState is the outcome of the release check.
type checkState int

const (
	checkUnknown checkState = iota
	checkCurrent
	checkBehind
	checkDevBuild
	checkHeld
)

// runVersion prints abcd's version, install mode and vintage — `abcd
// --version` — and, when check is set, the explicit network check `abcd update
// --check` adds to the same report.
func runVersion(cmd *cobra.Command, asJSON, check bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	v := core.NewVersion()
	vin := ahoy.Vintage(cwd)
	out := versionOutput{
		VersionInfo:    v,
		InstallMode:    vin.Mode,
		Vintage:        vin.DisplayVintage(),
		Staleness:      vin.Staleness(),
		SupersededRoot: supersededRootNote(),
	}
	// The ONLY network path in itd-111 (adr-38 tier 2): an explicit --check
	// fetches the latest release once and compares through the same comparator
	// as every disk path.
	if check {
		out.Check = runReleaseCheck(cmd.ErrOrStderr(), v.Version)
	}
	if out.Check != nil && out.Check.Latest != "" && out.Check.Hold == nil {
		// A levelling plan the catalogue holds is no plan: a yes would run
		// none of it.
		if _, out.Level = checkLevel(cmd.ErrOrStderr(), cwd, out.Check); out.Check.Hold != nil {
			out.Level = nil
		}
	}
	// After the check, so a hold it recorded or dropped is what is read.
	if inv := ahoy.Copies(cwd); len(inv.Copies) > 1 || inv.Verdict == copies.Differ {
		n, _ := copiesNotice(inv)
		out.Copies = &versionCopies{Inventory: inv, Held: n.Held, notice: n}
	}
	return render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) { renderVersion(w, out) })
}

// renderVersion prints the version report out holds, the check's lines
// after it when update --check made one.
func renderVersion(w io.Writer, out versionOutput) {
	wf := summaryFrame(w, false)
	fmt.Fprintf(w, "%s %s\n", wholeField(wf, out.Name), wholeField(wf, out.Version))
	if out.InstallMode != "" {
		fmt.Fprintf(w, "  install:   %s\n", wholeField(wf, out.InstallMode))
	}
	fmt.Fprintf(w, "  vintage:   %s\n", wholeField(wf, out.Vintage))
	fmt.Fprintf(w, "  staleness: %s\n", wholeField(wf, out.Staleness))
	// Never --json-only: a field only a machine sees is invisible to the
	// reader whose question this answers wrongly.
	if out.SupersededRoot != "" {
		fmt.Fprintf(w, "  note:      %s\n", wholeField(wf, out.SupersededRoot))
	}
	if out.Check != nil {
		if out.Check.Latest != "" {
			fmt.Fprintf(w, "  latest:    %s (source: %s)\n", wholeField(wf, out.Check.Latest), wholeField(wf, out.Check.Source))
		}
		fmt.Fprintf(w, "  check:     %s\n", wholeField(wf, out.Check.Verdict))
		if out.Check.NextStep != "" {
			fmt.Fprintf(w, "  next:      %s\n", termsafe.SanitizeLine(out.Check.NextStep))
		}
	}
	if out.Copies != nil && out.Check == nil {
		fmt.Fprintf(w, "  copies:    %d, %s\n", len(out.Copies.Copies), wholeField(wf, copies.Summary(out.Copies.Inventory)))
		for _, c := range out.Copies.Copies {
			fmt.Fprintf(w, "    %s\n", wholeField(wf, copyLine(c)))
		}
		switch {
		case out.Copies.Held != nil:
			fmt.Fprintf(w, "  next:      %s\n", wholeField(wf, strings.Join(out.Copies.notice.Notes, "; ")))
		case out.Copies.Verdict == copies.Differ:
			fmt.Fprintf(w, "  next:      %s, then start a new session\n", copies.LevelCommand)
		}
	}
}

// checkLevel is the levelling the check names for its latest release: the
// inventory and the steps, and, with a step for a copy from abcd's
// marketplace, the catalogue's hold, set on res (iss-2612131157019899). A binary behind
// has its hold from the release check already; a current one, and a dev
// build, which abcd update would swap only past the same hold, read it here.
// A current binary under a catalogue ahead of its release has no hold: as
// abcd update draws it, each copy from abcd's marketplace stays where it is
// (dcn-2612131417099703). With no step to read the catalogue for, a current or
// dev build reads it where the binary on the command path is behind and a hold
// is on record, to keep or drop that record, since the notice sends the person
// to this check, and what that read found is res.looked.
func checkLevel(errw io.Writer, cwd string, res *checkResult) (copies.Inventory, []copies.Step) {
	inv, steps := planLevel(cwd, res.Latest)
	if res.state == checkCurrent || res.state == checkDevBuild {
		read := false
		look := func() *update.Hold {
			read = true
			h := holdFor(res.Latest, false, resolveUpdateTarget(), "")
			noteLatestHold(errw, res.Latest, h)
			return h
		}
		h := levelHold(steps, look)
		if res.state == checkCurrent && catalogueAhead(h, res.Latest) {
			return inv, stranded(steps)
		}
		res.Hold = h
		if !read && pathBinaryBehind(inv, res.Latest) {
			if _, held := readReleaseHeld(); held {
				switch h := look(); {
				case h == nil || catalogueAhead(h, res.Latest):
				case h.Shape == update.HoldCatalogueBehind:
					res.looked = copies.Held{Release: res.Latest}.Waits()
				default:
					res.looked = h.Summary
				}
			}
		}
	}
	return inv, steps
}

// pathBinaryBehind reports whether the binary on the command path is a release
// older than latest.
func pathBinaryBehind(inv copies.Inventory, latest string) bool {
	return slices.ContainsFunc(inv.Copies, func(c copies.Copy) bool {
		return c.Kind == copies.KindPathBinary && ahoy.ReleaseOlder(c.Version, latest)
	})
}

// runReleaseCheck fetches the latest release exactly once and compares it
// against the running version through the shared comparator, naming the source.
// errw takes the one note of a hold that could not be recorded.
func runReleaseCheck(errw io.Writer, currentVersion string) *checkResult {
	res := &checkResult{Source: checkSource}
	// The single network touch: Expected() performs the one fetch.
	exp := vintage.ReleaseProvider(newReleaseFetcher()).Expected()
	if !exp.Known {
		res.Verdict = "the latest release could not be determined (no network, or the source is unreachable)"
		return res
	}
	// The tag is read off an HTTP redirect, so one without the shape the update
	// path holds a tag to is no release.
	if !ahoy.ReleaseTagShape.MatchString(exp.Revision) {
		res.Verdict = "the latest release could not be determined (the source named no release tag)"
		return res
	}
	res.Latest = termsafe.Sanitize(exp.Revision)
	cur := vintage.Current{Revision: currentVersion, Known: currentVersion != "" && currentVersion != "dev"}
	if !cur.Known {
		res.Verdict = "latest is " + res.Latest + "; this is an unversioned (dev) build, so there is nothing to compare"
		res.state = checkDevBuild
		return res
	}
	// Compare through the shared comparator over the tag already fetched, so the
	// fetch is not repeated.
	if vintage.Compare(cur, vintage.PinnedVersion(exp.Revision)).Outcome == vintage.Fresh {
		res.Verdict = "up to date"
		res.state = checkCurrent
	} else {
		// A newer release is offered only once its plugin catalogue names
		// it, as abcd update offers it (iss-2612131157019899).
		h := holdFor(exp.Revision, false, resolveUpdateTarget(), "")
		noteLatestHold(errw, exp.Revision, h)
		if h != nil {
			res.state = checkHeld
			res.Hold = h
			res.Verdict = "update held: " + h.Summary + "; " + h.Detail
			return res
		}
		res.state = checkBehind
		res.Verdict = "update available: " + currentVersion + " -> " + res.Latest
		// The next line is the verb (itd-130): classify the install on disk —
		// no second fetch — and name the command its shape takes.
		res.NextStep = update.NextStep(resolveUpdateTarget())
	}
	return res
}
