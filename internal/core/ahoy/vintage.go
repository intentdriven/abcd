package ahoy

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// currentVintage is the seam for reading the running binary's build vintage. A
// package var so the refusal, notice, and render paths can be exercised with an
// explicit vintage without rebuilding the test binary; production reads the real
// embedded build info.
var currentVintage = vintage.CurrentBuildVintage

// SetCurrentVintageForTest overrides the build-vintage seam and returns a
// restore func. It is a test-only seam (in the manner of this package's history
// hooks): a go-test binary is itself unstamped, so without an override every
// install path in a front-door test package would hit the itd-111
// unknown-vintage refusal. Front-door test packages, which cannot reach the
// unexported seam, install a deterministic vintage through this. Production never
// calls it — it reads the embedded build info.
func SetCurrentVintageForTest(f func() vintage.Current) (restore func()) {
	prev := currentVintage
	currentVintage = f
	return func() { currentVintage = prev }
}

// VintageSourceCheckoutTip is the VintageStatus.Source a dogfood comparison
// reports — the one reference that is ancestry-guarded and so the one whose
// staleness may claim a direction (see Staleness).
const VintageSourceCheckoutTip = "checkout tip"

// VintageStatus is the assembled vintage picture for a repo: the install mode,
// the comparator's report, and the human name of the reference compared against.
// It is the single source the `version` and `ahoy` renders, the session-start
// notice, and the install refusal all consume — one comparison, many renders.
type VintageStatus struct {
	Mode     string         // install mode ("dev (tip build)" / "pinned" / "" / shadowed)
	Report   vintage.Report // outcome + current + expected
	Source   string         // reference name: "checkout tip" / "plugin manifest" / "download record"; "" when the current vintage is undeterminable
	RepoRoot string         // the source checkout root, when the tip was the reference
}

// Vintage assembles the running binary's vintage picture for cwd. It resolves the
// install mode and the plugin root, reads the binary's own build vintage, and
// picks the applicable disk reference: the source checkout tip when cwd is
// abcd's own checkout (the dogfood case), otherwise the version the plugin
// root's own manifest names. It never touches the network.
func Vintage(cwd string) VintageStatus {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		abs = cwd
	}
	pluginRoot, pluginOK := resolvePluginRoot()
	mode := detectInstallMode(pluginRoot, pluginOK)
	ref, source := "", VintageSourceManifest
	if pluginOK {
		ref, source = rootReference(pluginRoot)
	}
	return vintageFromRef(currentVintage(), mode, abs, core.Version, ref, source)
}

// VintageSourceManifest and VintageSourceDownloadRecord name the two
// references a plugin root is judged against.
const (
	VintageSourceManifest       = "plugin manifest"
	VintageSourceDownloadRecord = "download record"
)

// rootReference is the release a plugin root is judged against, and its name:
// the version the root's own manifest names, which one root has whichever
// session asks (iss-2611251806207803); without a readable manifest, the
// root's own download record, called what it is. The plugin data folder the
// environment names is never the reference: a root provisioned under one
// folder was judged against another's record, and one binary gave three
// answers about itself.
func rootReference(pluginRoot string) (string, string) {
	raw, err := fsutil.ReadGuarded(filepath.Join(pluginRoot, filepath.FromSlash(copies.ManifestRel)), maxPathEntryBytes)
	if err == nil {
		var m struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(raw, &m) == nil {
			if v := copies.Normalize(m.Version); v != "" {
				return v, VintageSourceManifest
			}
		}
	}
	if tag := metaReleaseTag(filepath.Join(pluginRoot, ".binary-meta")); tag != "" {
		return tag, VintageSourceDownloadRecord
	}
	return "", VintageSourceManifest
}

// vintageFrom is the pure assembly, split from Vintage so its branch selection
// can be exercised with an explicit current vintage, a fixture checkout, and an
// explicit version/pin — no rebuild of the test binary required.
func vintageFrom(cur vintage.Current, mode, cwd, version, pinTag string) VintageStatus {
	return vintageFromRef(cur, mode, cwd, version, pinTag, VintageSourceManifest)
}

// vintageFromRef is vintageFrom with the reference's name.
func vintageFromRef(cur vintage.Current, mode, cwd, version, pinTag, source string) VintageStatus {
	// An undeterminable current vintage is terminal: no reference can make an
	// unknown binary fresh, so report it directly. The rebuild fix — not a disk
	// reference — is the out, so no Source is named.
	if !cur.Known {
		return VintageStatus{Mode: mode, Report: vintage.Report{Outcome: vintage.Unknown, Current: cur.Revision}}
	}
	// Dogfood: the embedded revision against the source checkout tip. The
	// provider self-verifies (by ancestry) that cwd is abcd's own checkout, so a
	// non-dogfood cwd yields Unknown here and falls through to the pinned
	// comparison below rather than reporting a spurious stale.
	if rep := vintage.Compare(cur, vintage.CheckoutTip(cwd, cur.Revision)); rep.Outcome != vintage.Unknown {
		return VintageStatus{Mode: mode, Report: rep, Source: VintageSourceCheckoutTip, RepoRoot: cwd}
	}
	// Everywhere else: the stamped version against the root's own reference.
	// A "dev"/empty version is itself undeterminable as a pinned vintage.
	pinCur := vintage.Current{Revision: version, Known: version != "" && version != "dev"}
	return VintageStatus{
		Mode:   mode,
		Report: vintage.Compare(pinCur, vintage.PinnedVersion(pinTag)),
		Source: source,
	}
}

// DogfoodReport is the source-checkout-tip comparison the session-start notice
// consumes. It is scoped to the dogfood case on purpose: a pinned install in a
// user's own repo must never be nagged, so IsDogfood gates the whole notice.
type DogfoodReport struct {
	IsDogfood bool            // cwd is abcd's own source checkout (the binary was built from it)
	Outcome   vintage.Outcome // Fresh (silent) / Stale / Unknown (a dirty rebuild)
	Revision  string          // the binary's embedded revision (full)
	Tip       string          // the checkout tip it should match (full)
}

// DogfoodStaleness reports whether the running binary trails the tip of the
// source checkout it was built from, for the session-start notice. It reads the
// binary's own build vintage and compares against cwd's HEAD.
func DogfoodStaleness(cwd string) DogfoodReport {
	return dogfoodStalenessFrom(currentVintage(), cwd)
}

// dogfoodStalenessFrom is the pure core, split so the fresh/stale/unknown and
// not-dogfood branches can be exercised with an explicit current vintage against
// a fixture checkout. IsDogfood is true only when the binary's embedded revision
// is contained in cwd's history — proof cwd is abcd's own checkout — so a pinned
// install elsewhere yields no notice.
func dogfoodStalenessFrom(cur vintage.Current, cwd string) DogfoodReport {
	if cur.Revision == "" {
		return DogfoodReport{} // no embedded revision: nothing to locate against a tip
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		abs = cwd
	}
	head, err := gitutil.Run(abs, "rev-parse", "HEAD")
	if err != nil || head == "" {
		return DogfoodReport{}
	}
	// The binary's revision must be a commit in this checkout for the comparison
	// to be about THIS checkout at all; --is-ancestor also fixes the direction.
	if _, err := gitutil.Run(abs, "merge-base", "--is-ancestor", cur.Revision, head); err != nil {
		return DogfoodReport{}
	}
	r := DogfoodReport{IsDogfood: true, Revision: cur.Revision, Tip: head}
	switch {
	case !cur.Known:
		// A dirty rebuild atop a real commit: the revision no longer identifies
		// what is running, so the vintage is unknown and worth surfacing.
		r.Outcome = vintage.Unknown
	case cur.Revision == head:
		r.Outcome = vintage.Fresh
	default:
		r.Outcome = vintage.Stale
	}
	return r
}

// staleBinaryRefusal returns the reason `ahoy install` must refuse to run
// through this binary, or "" to proceed. It refuses in two cases (AC2 and
// design decision 7): a build vintage that cannot be determined (an unstamped
// or modified/dirty build), and a dogfood binary behind its own source tip.
// Everything else — a determinable vintage that is not a dogfood-stale binary —
// proceeds. The check is disk-only; it never touches the network.
//
// A go run build of the checkout being installed, or the build its
// scripts/abcd.sh has just made of it, is current by construction and proceeds:
// neither stamps a revision, so its vintage reads unknown, yet it is built from
// this tree as it stands (iss-2610240824047504, iss-2610241240133009). Any other
// unstamped binary in a source checkout of abcd, a copy left in its local tier
// and run directly included, is told to run through that script, since
// `make build` in a linked worktree makes another unstamped binary.
func staleBinaryRefusal(cur vintage.Current, cwd string) string {
	if !cur.Known && goRunOfCheckout(cwd) {
		return ""
	}
	if !cur.Known {
		if top, err := gitutil.Toplevel(cwd); err == nil && top != "" && abcdrepo.LooksLikeSourceTree(top) {
			return "the running abcd binary's vintage cannot be determined (an unstamped or modified/dirty build), so it may be applying stale install logic. In this source checkout, run it as `scripts/abcd.sh ahoy install`, which builds the tree as it stands into the checkout's local tier; where that tier cannot be written, or to proceed anyway, re-run with --allow-stale-binary."
		}
		return "the running abcd binary's vintage cannot be determined (an unstamped or modified/dirty build), so it may be applying stale install logic. Rebuild it with `make build`, or re-run with --allow-stale-binary to proceed anyway."
	}
	if rep := dogfoodStalenessFrom(cur, cwd); rep.IsDogfood && rep.Outcome == vintage.Stale {
		return fmt.Sprintf("the running abcd binary was built from commit %s but this checkout is at %s — it is behind its own source and may apply stale install logic. Rebuild it with `make build`, or re-run with --allow-stale-binary to proceed anyway.",
			shortRev(rep.Revision), shortRev(rep.Tip))
	}
	return ""
}

// DisplayVintage renders the vintage for a one-line surface: a short revision
// for a checkout-tip comparison, the version verbatim for a pinned one, and
// "unknown" when it could not be determined.
func (v VintageStatus) DisplayVintage() string {
	if v.Report.Outcome == vintage.Unknown && v.Report.Current == "" {
		return "unknown"
	}
	if v.Report.Current == "" {
		return "unknown"
	}
	if isHexSHA(v.Report.Current) {
		return shortRev(v.Report.Current)
	}
	return v.Report.Current
}

// Staleness renders the comparator verdict in the words a surface prints.
//
// Every verdict names the reference it was reached against, because the
// comparison is disk-only by design (itd-111): a bare "up to date" read as
// "current" to a user several releases behind, whose binary merely matched its
// own install's pin (iss-2610040758303107). A fresh pinned install also names
// `abcd update --check`, the one verb that asks for the newest release. The
// checkout-tip line does not: a source build is unversioned, and the check
// answers it only with "nothing to compare".
func (v VintageStatus) Staleness() string {
	switch v.Report.Outcome {
	case vintage.Fresh:
		ref := v.renderRef()
		if v.Source == VintageSourceCheckoutTip {
			return "up to date with the checkout tip (" + ref + ")"
		}
		src := v.Source
		if src == "" {
			src = "reference"
		}
		return "up to date with the " + src + " (" + ref + "); run `abcd update --check` to compare with the newest release"
	case vintage.Stale:
		ref := v.renderRef()
		// Only the checkout-tip comparison is ancestry-guarded, so only it may
		// claim a direction. A version/pin comparison is string equality — a
		// binary newer than its pin is the same inequality read the other way —
		// so it stays non-directional ("differs from"), the caution skew.go
		// already takes.
		if v.Source == VintageSourceCheckoutTip {
			return "stale — behind the checkout tip (" + ref + ")"
		}
		src := v.Source
		if src == "" {
			src = "reference"
		}
		return "stale — differs from the " + src + " (" + ref + ")"
	default:
		return "unknown"
	}
}

// renderRef renders the reference a verdict was reached against: a short
// revision for a checkout tip, the tag otherwise. A version/tag reference comes
// from the plugin-cache manifest, which is not shape-checked upstream, so it is
// sanitised like every other untrusted string this repo renders to a terminal
// (as skew.go does).
func (v VintageStatus) renderRef() string {
	ref := v.Report.Expected
	if isHexSHA(ref) {
		return shortRev(ref)
	}
	return termsafe.Sanitize(ref)
}

// isDevOrUnknown reports a version that cannot take part in a comparison: none
// recorded, or a local dev build's (detect's version.upgrade gap,
// iss-2608241115259170).
func isDevOrUnknown(v string) bool { return v == "" || v == "dev" }

// metaReleaseTag extracts release_tag from one bootstrap-written key=value
// record, or "" when the file is absent, unreadable, or carries no tag.
func metaReleaseTag(path string) string {
	return metaField(path, "release_tag")
}

// isHexSHA reports whether s is a full 40-character hex commit SHA — the shape
// the checkout-tip comparison keys on, distinct from a version string.
func isHexSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// shortRev abbreviates a commit SHA for a one-line surface.
func shortRev(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:12]
}
