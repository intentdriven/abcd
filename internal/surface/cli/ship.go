package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/intentdriven/abcd/internal/core/release"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// emitCut is the front door's half of the release cut: it walks the LIVE cobra
// tree and the live manifests for the current surface, then hands them to the
// core, which owns every judgement. It is the same split as GuardSurface, for
// the same reason — internal/core may not know cobra.
func emitCut(repoRoot string) (release.Cut, error) {
	current, err := SurfaceSnapshot(repoRoot)
	if err != nil {
		return release.Cut{}, err
	}
	return release.Emit(repoRoot, current)
}

// ingestCut is emitCut's write-half twin: the same live-surface walk, plus the
// two things a core must never reach for itself — the untrusted payload, and the
// clock. The date lands in a durable release heading, so it is an argument a test
// can pin rather than a wall-clock read buried in a writer.
func ingestCut(repoRoot string, raw []byte, at time.Time) (release.IngestResult, error) {
	current, err := SurfaceSnapshot(repoRoot)
	if err != nil {
		return release.IngestResult{}, err
	}
	return release.Ingest(repoRoot, current, raw, at)
}

// planCut is ingestCut's practice run: the same live-surface walk and the
// same judgement of the payload, reported as the writes the ingest would make
// (release.PlanIngest), writing nothing.
func planCut(repoRoot string, raw []byte, at time.Time) (release.IngestPlan, error) {
	current, err := SurfaceSnapshot(repoRoot)
	if err != nil {
		return release.IngestPlan{}, err
	}
	return release.PlanIngest(repoRoot, current, raw, at)
}

// shipResult is what the ingest step reports: the release record that landed,
// plus the staged payload when one was asked for. The IngestResult is embedded
// so its JSON shape is unchanged for a ship that stages nothing — the payload is
// an addition to the report, not a new dialect of it.
type shipResult struct {
	release.IngestResult
	Payload *launch.PayloadRenderResult `json:"payload,omitempty"`
	// PayloadRefusal is present exactly when the composed payload was refused:
	// the host's signal to recompose against its reasons. Exit 2 without it is a
	// stop.
	PayloadRefusal *release.PayloadRefusal `json:"payload_refusal,omitempty"`
	// Archive is the release's plugin archive, rendered to report its address
	// and digest, when the repository declares that its release publishes it
	// (adr-2609231048308186). The catalog is not moved to it here: `abcd launch
	// pin` moves it once the release serves the archive (iss-2612040956085416).
	Archive *shipArchive `json:"archive,omitempty"`
	// ArchiveUnpinned says why a written ship left the catalog untouched: the
	// repository does not declare that its release publishes the archive.
	ArchiveUnpinned string `json:"archive_unpinned,omitempty"`
	// Preflight is the repo-relative directory of the cut's pre-flight report,
	// written whenever the ship runs the gate suite (it renders a payload).
	Preflight string `json:"preflight_report,omitempty"`
	// MacOSSuiteWarning is the macos-suite row's warning, when the macOS suite's
	// verdict is not known: said at the cut, not only in the pre-flight report,
	// since it means nobody knows whether the suite passes on what ships.
	MacOSSuiteWarning string `json:"macos_suite_warning,omitempty"`
	// AllowedDirty is every uncommitted path --allow-dirty carried into the cut.
	AllowedDirty []string `json:"allowed_dirty,omitempty"`
	// Parity is the payload's file-level diff against the anchor release's, and
	// DeepSmoke the deep installability tier, both run by the cut's precheck
	// whenever the ship renders a payload.
	Parity    *launch.ParityReport    `json:"parity,omitempty"`
	DeepSmoke *launch.DeepSmokeReport `json:"deep_smoke,omitempty"`
	// RetrospectiveOwed is the one line a written cut ends with: a retrospective
	// for the release is owed, and the command that writes it (itd-24 criterion
	// 8, decision 1). It is said once, here, and gates nothing.
	RetrospectiveOwed string `json:"retrospective_owed,omitempty"`
	// cutFreeze is the cut's base judged against the freeze `abcd reserve
	// rel-<tag>` noted in this copy (iss-2612022218224985) for the release
	// the cut derives, or why there is none; a payload naming another tag is
	// refused at the ingest. The ingest refuses a base that
	// is not the freeze commit, and a freeze it cannot judge, unless
	// --refreeze gave the reason it carries.
	cutFreeze
}

// cutFreeze is a cut's freeze as the emit and the roll report it: the
// judgement, or why there is none.
type cutFreeze struct {
	// Freeze is the cut's base judged against the freeze noted in this copy.
	Freeze *release.FreezeCheck `json:"freeze,omitempty"`
	// FreezeUnjudged says why a noted freeze could not be read or judged.
	FreezeUnjudged string `json:"freeze_unjudged,omitempty"`
	// FreezeUnrecorded says that this copy holds no freeze for the release,
	// so the cut's base is judged against none.
	FreezeUnrecorded string `json:"freeze_unrecorded,omitempty"`
	// Refreeze is the reason --refreeze gave for a roll past a freeze that
	// could not be judged; a judged freeze carries its reason in Freeze.
	Refreeze string `json:"refreeze,omitempty"`
}

// shipFreeze judges the cut's base against the freeze noted for release tag
// in this copy (release.JudgeFreeze). A tag that names no release judges
// nothing; a copy that holds no note for it says so, and a note that cannot
// be read or judged says why.
func shipFreeze(root, tag string) cutFreeze {
	if tag == "" {
		return cutFreeze{}
	}
	f, ok, err := release.ReadFreeze(root, tag)
	switch {
	case err != nil:
		return cutFreeze{FreezeUnjudged: fsutil.RedactHome(scrubPaths(err))}
	case !ok:
		return cutFreeze{FreezeUnrecorded: "no freeze is recorded in this copy for rel-" + tag +
			", so the cut's base is judged against none; a release's freeze is noted by the reservation that reserves it afresh, " +
			"in that copy's " + release.FreezeNotePath(tag) + ", and a take-over or renewal in another copy takes none of its own"}
	}
	c, err := release.JudgeFreeze(root, f, time.Now())
	if err != nil {
		return cutFreeze{FreezeUnjudged: fsutil.RedactHome(scrubPaths(err))}
	}
	return cutFreeze{Freeze: &c}
}

// releaseTagRe is a release's one spelling, vX.Y.Z with plain numbers.
var releaseTagRe = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})$`)

// judgeShipFreeze is the roll's freeze gate: the cut's base against the
// freeze noted for the release the cut derives. The tag is the one the
// ingest derives and holds the payload to (emitCut, release.Emit), never one
// read out of the payload, whose bytes a front door does not judge. A cut
// the derivation refuses has no tag, and the ingest writes nothing for it,
// so its own refusal is the one shown; a derivation that fails, or a cut
// that would roll with no release tag, is refused here
// (dcn-2612030358585337). A base that is not
// the freeze commit, or a noted freeze that cannot be read or judged, is
// refused before anything is written, unless refreeze says why the cut goes
// ahead, which the report then carries (dcn-2612030049215303). A copy that
// holds no note cuts, and says so.
func judgeShipFreeze(root, refreeze string) (cutFreeze, error) {
	cut, err := emitCut(root)
	if err != nil {
		return cutFreeze{}, &exitError{Code: 2, Msg: "abcd launch ship: the cut could not be derived to judge its freeze: " +
			scrubPaths(err) + " (nothing was written)"}
	}
	if !cut.Ready {
		return cutFreeze{}, nil
	}
	tag := cut.NextTag
	if !releaseTagRe.MatchString(tag) {
		return cutFreeze{}, &exitError{Code: 2, Msg: "abcd launch ship: the cut derives no release tag to judge its freeze for (" +
			termsafe.Sanitize(strconv.Quote(tag)) + "), so it is not rolled (nothing was written)"}
	}
	cf := shipFreeze(root, tag)
	switch {
	case cf.FreezeUnjudged != "":
		if refreeze == "" {
			return cutFreeze{}, &exitError{Code: 2, Msg: "abcd launch ship: the cut's freeze cannot be judged: " +
				termsafe.Sanitize(cf.FreezeUnjudged) + "; pass --refreeze <reason> to cut without judging it, fetch origin " +
				"when the branch the freeze names no longer resolves, or, when the note itself is unreadable, release rel-" + tag +
				" from this copy and reserve it again, which takes a new freeze at the default branch as it stands then, " +
				"after the release has re-armed the merges it withdrew, and drops the old one with no reason recorded " +
				"(nothing was written)"}
		}
		cf.Refreeze = termsafe.Sanitize(refreeze)
	case cf.Freeze != nil && !cf.Freeze.Held:
		if refreeze == "" {
			return cutFreeze{}, &exitError{Code: 2, Msg: "abcd launch ship: the cut is not on its freeze: " + termsafe.Sanitize(cf.Freeze.Line()) +
				"; cut from the freeze commit, fetch origin first when the branch's commit named is behind origin's, " +
				"or pass --refreeze <reason> to cut from this base (nothing was written)"}
		}
		cf.Freeze.Refreeze = termsafe.Sanitize(refreeze)
	}
	return cf, nil
}

// shipArchive is the archive half of a ship's report: the archive the release
// will publish and the address it will be served at. The archive itself is not
// kept — the release workflow renders it again from the tagged commit and
// publishes that render, and `abcd launch pin` pins the served bytes once the
// release is published (iss-2612040956085416).
type shipArchive struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	URL     string `json:"url"`
	Files   int    `json:"files"`
}

// releaseRenderRequest assembles the render input for a completed cut.
//
// It is the one place the derived version crosses from the cut into a manifest.
// Everything the core needs is assembled HERE — the version from the cut, the
// tier from the version delta, the date from the same clock the heading was
// dated with, the source commit from git — because internal/core/launch must not
// read a clock or shell out to decide what a durable artefact says.
func releaseRenderRequest(repoRoot, dest string, cut release.Cut, at time.Time) (launch.PayloadRenderRequest, error) {
	next, err := launch.ParseSemver(strings.TrimPrefix(cut.NextTag, "v"))
	if err != nil {
		return launch.PayloadRenderRequest{}, err
	}
	// A first release has no tag behind it: it moves from 0.0.0.
	var prev launch.Semver
	if cut.BaseTag != "" {
		if prev, err = launch.ParseSemver(strings.TrimPrefix(cut.BaseTag, "v")); err != nil {
			return launch.PayloadRenderRequest{}, err
		}
	}
	sha, err := gitutil.Run(repoRoot, "rev-parse", "HEAD")
	if err != nil {
		return launch.PayloadRenderRequest{}, err
	}
	return launch.PayloadRenderRequest{
		RepoRoot: repoRoot,
		Dest:     dest,
		Version:  next.String(),
		// The cut renders AFTER its own writes (the dated heading and the
		// release page), so the tree is dirty by construction with the
		// cut's expected output; the cut ran the dirty-tree gate in its
		// pre-flight, before any of them.
		Dirty: launch.DirtySkip,
		Entry: launch.ChangelogEntry{
			Tier:      launch.BumpTier(prev, next),
			Reason:    bumpReason(cut),
			Date:      at,
			SourceSHA: sha,
		},
	}, nil
}

// renderReleasePayload stages the versioned release payload for a completed cut.
func renderReleasePayload(repoRoot, dest string, cut release.Cut, at time.Time) (launch.PayloadRenderResult, error) {
	req, err := releaseRenderRequest(repoRoot, dest, cut, at)
	if err != nil {
		return launch.PayloadRenderResult{}, err
	}
	return launch.RenderPayload(req)
}

// shipArchiveRender is the archive render a written cut makes after its
// ingest. It is a package var so a test can make it refuse there and prove the
// verb rolls the cut's record back through the ingest's own undo plan.
var shipArchiveRender = renderReleaseArchive

// renderReleaseArchive renders the cut's plugin archive from the working tree —
// staging the payload at dest, packing the zip under zipDir — and reports its
// release address and digest. It does NOT pin them: the catalog keeps naming
// the previous release's archive until the release serves this one, and
// `abcd launch pin` moves the entry then (iss-2612040956085416), so a listed
// archive always exists. It returns the archive, and the staged render for a
// caller that asked to keep it.
func renderReleaseArchive(repoRoot, dest, zipDir string, cut release.Cut, at time.Time) (shipArchive, launch.PayloadRenderResult, error) {
	req, err := releaseRenderRequest(repoRoot, dest, cut, at)
	if err != nil {
		return shipArchive{}, launch.PayloadRenderResult{}, err
	}
	a, staged, err := launch.RenderPluginArchive(req, zipDir)
	if err != nil {
		return shipArchive{}, staged, err
	}
	url, err := launch.ArchiveReleaseURL(repoRoot, a.Version)
	if err != nil {
		return shipArchive{}, staged, err
	}
	return shipArchive{Name: a.Name, Version: a.Version, SHA256: a.SHA256, URL: url, Files: a.Files}, staged, nil
}

// refreshSurfaceSnapshot rewrites the committed surface snapshot from the live
// tree, when the repository keeps one. The snapshot is found and written inside
// an os.Root on repoRoot, so a directory on the way that links out of the
// repository is an error, not a file rewritten elsewhere.
func refreshSurfaceSnapshot(repoRoot string) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat(SurfaceSnapshotPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data, err := GenerateSurface(repoRoot)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomicPreserveModeInRoot(root, SurfaceSnapshotPath, data)
}

// archiveUnpinnedReason is what a written ship reports when it leaves the
// catalog alone: the pin is made only on the positive declaration, so a reader
// of either rendering learns the catalog was not touched, and why.
const archiveUnpinnedReason = `the version-location contract does not declare "publishes_plugin_archive": true, ` +
	`so no release uploads a plugin archive and the catalog was left untouched`

// publishedVersion is the version a launch would publish: the version of the
// newest dated CHANGELOG heading (adr-37), which is the release auto-release.yml
// turns into a tag.
//
// It is resolved at the front door rather than inside internal/core/launch for
// two reasons. adr-19 leaves no version key in the committed manifests, so there
// is nothing there for the launch core to read; and the one reader of that
// heading lives in internal/core/changelog, which imports launch — so the front
// door is the only place the two can meet without a cycle.
//
// An absent or unreadable release record yields the empty string, which the
// retention gate reports as a refusal. Naming no version is the honest answer; a
// launch preview must never invent one.
func publishedVersion(repoRoot string) string {
	v, found, err := changelog.LatestChangelogVersion(repoRoot)
	if err != nil || !found {
		return ""
	}
	return v.String()
}

// rollbackCut undoes a cut whose payload render refused: it applies the core's
// undo of the cut's writes (the CHANGELOG heading, the release page, the archive
// move), restores every other file a caller saved before the cut, and removes the staging directory
// the precheck proved was empty or absent, so nothing outside the render's own
// output is touched.
//
// It returns the sentence appended to the refusal rather than an error, because
// what an operator reading exit 2 most needs to know is whether a durable write
// survived — and a rollback that itself failed is the one case where they must
// recover by hand.
func rollbackCut(repoRoot, dest string, undo release.UndoPlan, others ...savedFile) string {
	var failures []string
	for _, f := range undo.Apply(repoRoot) {
		failures = append(failures, termsafe.Sanitize(scrubPaths(errors.New(f))))
	}
	for _, f := range others {
		if err := f.restore(repoRoot); err != nil {
			failures = append(failures, f.rel+": "+scrubPaths(err))
		}
	}
	if dest != "" {
		if err := os.RemoveAll(dest); err != nil {
			failures = append(failures, "the payload destination: "+scrubPaths(err))
		}
	}
	if len(failures) > 0 {
		return "\n  THE ROLLBACK FAILED — recover by hand: " + strings.Join(failures, "; ")
	}
	return "\n  the release record and page were rolled back and nothing was staged"
}

// savedFile is a repository file's pre-ship bytes, held so a refused ship can
// put it back. present is false for a file that did not exist, which the
// restore removes again.
//
// The restore touches a file only when it differs from what was saved: a fault
// that stopped the cut before it wrote a file (an unwritable directory, say)
// would stop the restore's rewrite the same way, and report a rollback failure
// for a file the cut never changed.
type savedFile struct {
	rel     string
	data    []byte
	present bool
}

// maxSavedFileBytes caps what saveFile holds of one file: the catalog and
// the surface snapshot are each well under it.
const maxSavedFileBytes = 4 << 20

// readSavedFile reads rel as a regular file inside an os.Root on repoRoot.
func readSavedFile(repoRoot, rel string) ([]byte, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return fsutil.ReadGuardedInRoot(root, rel, maxSavedFileBytes)
}

// saveFile reads rel's current bytes, inside the repository.
func saveFile(repoRoot, rel string) (savedFile, error) {
	data, err := readSavedFile(repoRoot, rel)
	if os.IsNotExist(err) {
		return savedFile{rel: rel}, nil
	}
	if err != nil {
		return savedFile{}, err
	}
	return savedFile{rel: rel, data: data, present: true}, nil
}

// restore puts the saved bytes back, reading, removing and writing inside an
// os.Root on repoRoot.
func (f savedFile) restore(repoRoot string) error {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	cur, err := fsutil.ReadGuardedInRoot(root, f.rel, maxSavedFileBytes)
	switch {
	case os.IsNotExist(err):
		if !f.present {
			return nil
		}
	case err != nil:
		return err
	case f.present && bytes.Equal(cur, f.data):
		return nil
	case !f.present:
		if err := root.Remove(f.rel); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return fsutil.WriteFileAtomicPreserveModeInRoot(root, f.rel, f.data)
}

// bumpReason is the human sentence adr-20's changelog entry records: the impact
// that decided the version and the records that carried it, so a published
// manifest says WHY it is this version and not merely what it is.
func bumpReason(cut release.Cut) string {
	if len(cut.DecidedBy) == 0 {
		return string(cut.Impact)
	}
	return string(cut.Impact) + ": " + strings.Join(cut.DecidedBy, ", ")
}

// newLaunchShipCommand builds `abcd launch ship`, the release-cut write verb.
//
// It has the dual-mode shape of the disembark synthesis verbs, and for the same
// reason: a deterministic step and a host-delegated one are two halves of ONE
// verb, not two commands that could drift apart.
//
//   - WITHOUT --changelog-json it runs the EMIT step: derive the version from
//     the records that shipped, run the surface guardrail, and render the cut a
//     changelog composer works from. This step writes nothing.
//   - WITH --changelog-json it runs the INGEST step: validate the host's composed
//     prose against the cut's record set (the completeness bijection) and write
//     the dated CHANGELOG heading. The payload is untrusted host output and is
//     read behind the shared guarded-operand path.
//
// Exit codes are the machine seam an autonomous run gates on, following `abcd
// intent ready`:
//
//	0  the cut is ready — it may go to the composer; with a payload, the dated
//	   section is written.
//	1  the cut REFUSES. The whole report is rendered first and every refusal
//	   names the specific record, version, or surface that blocks it; the code
//	   is the only extra signal. A refusal is a result, not a crash.
//	2  a structural fault — the repository could not be read, an operand was
//	   unusable, or the composed changelog does not describe the cut. The
//	   diagnostic is path-scrubbed. Nothing is written on this path.
func newLaunchShipCommand(asJSON *bool) *cobra.Command {
	var changelogJSON string
	var payloadDir string
	var refreeze string
	var allowDirty, fetchBaseline, dryRun bool
	var shipRoute *routeFlag
	cmd := &cobra.Command{
		Use: "ship [--changelog-json <file|->] [--payload-dir <dir>] [--allow-dirty] [--fetch-baseline] [--refreeze <reason>] [--dry-run]",
		Long: "Cut a release from HEAD, deriving its version and changelog from the records that shipped\n" +
			"since the last tag. A fresh cut runs the pre-flight gates before it writes anything.\n\n" +
			"The dirty-tree gate, the check for uncommitted records, and the check that the plugin\n" +
			"payload is committed each compare the working tree with HEAD with the repository's\n" +
			"content filters switched off, so no program a filter names runs. Where a filter the\n" +
			"repository marks required (filter.<name>.required, which `git lfs install --local` sets)\n" +
			"meets file timestamps git saved that do not match the working tree, git refuses the\n" +
			"comparison, and the cut is refused rather than read as committed; --allow-dirty does not\n" +
			"waive that refusal.\n\n" +
			"None of these comparisons looks inside a checked-out submodule, so uncommitted content\n" +
			"inside one does not make the tree dirty and no program the submodule's own\n" +
			"configuration names runs; a submodule moved to a different commit still does.\n\n" +
			"Where the environment asks for the write protection (ABCD_PROTECT_RUNS=1, which a repository's\n" +
			"own scripts set) and the person's own protect.off is set, on a system abcd can protect (macOS),\n" +
			"every form of the verb is refused before anything is read or written (exit 2): a release is not\n" +
			"cut from a computer whose test runs are not protected. No repository is read for the request.\n\n" +
			"With --changelog-json, --dry-run is a practice run: the composed changelog is judged against\n" +
			"the cut exactly as the real ingest judges it, the pre-flight gates run when the ship renders a\n" +
			"payload, and the report names every file the cut would write and the tag, push and release\n" +
			"that follow it, with who makes each: the auto-release workflow where the repository has the\n" +
			"one abcd writes, and otherwise you for the tag and the push. Nothing is written: no\n" +
			"pre-flight report, no release record, no rendered archive and no staged payload. It reads the\n" +
			"parity baseline already in the checkout, so --fetch-baseline is refused beside it.\n\n" +
			"A release reserved with `abcd reserve rel-<tag>` has a freeze: origin's default branch when the\n" +
			"reservation was made, noted in that copy's local tier. The emit step names it and the time since\n" +
			"it was taken. With --changelog-json, the practice run included, the cut's base on the default\n" +
			"branch (HEAD's merge base with it) must be the freeze commit, or the ship is refused before it\n" +
			"writes anything; a noted freeze that cannot be read or judged is refused the same way, naming the\n" +
			"way past it. --refreeze <reason> cuts past either, and the report carries the reason. A copy that\n" +
			"holds no freeze for the release says so (freeze_unrecorded) and judges the cut against none.\n\n" +
			"Each phase the verb runs is timed: the emit step, and the ingest step's pre-flight, release\n" +
			"record and payload render each append one line, a gate's refusal timed as refused, to\n" +
			".abcd/.work.local/logs/launch/cut-timing.jsonl in the main checkout, under the cut's base tag;\n" +
			"`abcd launch --dry-run` times its preview there too. `abcd reflect` shows the cut beside the\n" +
			"previous one. A practice run times nothing, and an ingest that refuses the composed changelog adds\n" +
			"no line of its own; a pre-flight that ran before it keeps its line.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// A release is not cut from a computer whose test runs are not
			// protected (iss-2612241040255608).
			if why := releaseUnprotected(); why != "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + why}
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			// The cut itself — the derivation, the guard, the deferral read — is
			// the same for every kind; the declaration only decides whether there
			// is a plugin payload to stage.
			art, err := launchArtefact("abcd launch ship", cwd)
			if err != nil {
				return err
			}
			if payloadDir != "" && !art.IsPlugin() {
				return &exitError{Code: 2, Msg: "abcd launch ship: --payload-dir stages a plugin payload, and the declared artefact kind is " +
					string(art.Kind) + " (" + launch.ArtefactRelPath + "), which ships none (nothing was written)"}
			}
			// The payload is rendered by the INGEST step, from a version only a
			// completed cut has. Asking the emit step for one is an operand
			// error, refused before anything is read or staged.
			if payloadDir != "" && changelogJSON == "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: --payload-dir needs --changelog-json — " +
					"the release payload is staged by the ingest step, which the deterministic emit step does not run"}
			}
			if allowDirty && changelogJSON == "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: --allow-dirty waives the dirty-tree gate, and the " +
					"deterministic emit step renders no payload, so it runs no gate to waive"}
			}
			if fetchBaseline && changelogJSON == "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: --fetch-baseline reads the baseline a payload render's parity " +
					"diff compares against, and the deterministic emit step renders no payload"}
			}
			// The practice run checks a composed changelog; the emit step reads
			// none and writes nothing already, so a --dry-run beside it is
			// refused rather than ignored.
			if dryRun && changelogJSON == "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: --dry-run checks a composed changelog, and the deterministic " +
					"emit step reads none and writes nothing but its timing line; pass --changelog-json <file|-> to practise the ingest, " +
					"or run `abcd launch --dry-run` to preview the cut"}
			}
			// A fetch lays the downloaded baseline on disk, and a practice run
			// writes nothing: it reads the baseline already in the checkout.
			if cmd.Flags().Changed("refreeze") && strings.TrimSpace(refreeze) == "" {
				return &exitError{Code: 2, Msg: "abcd launch ship: --refreeze takes the reason the cut leaves its freeze, " +
					"which the report carries (nothing was written)"}
			}
			if dryRun && fetchBaseline {
				return &exitError{Code: 2, Msg: "abcd launch ship: --fetch-baseline downloads the parity baseline, and a practice " +
					"run writes nothing; --dry-run reads the baseline already in the checkout, so drop --fetch-baseline " +
					"(nothing was written)"}
			}
			// Both steps dispatch the composer: the emit step hands the host
			// its request block, the ingest step returns its receipt. The route
			// is resolved first, so a refused --route or routing table stops
			// the verb before anything is read, staged or written.
			route, err := shipRoute.resolve(cmd, "abcd launch ship", changelogAgent)
			if err != nil {
				return err
			}
			// --refreeze admits a base at the roll, which only an ingest makes:
			// one from --changelog-json, or from a composer on a provider.
			if cmd.Flags().Changed("refreeze") && changelogJSON == "" && (route == nil || !route.OnProvider()) {
				return &exitError{Code: 2, Msg: "abcd launch ship: --refreeze admits a base past the freeze at the roll, and the " +
					"deterministic emit step refuses no base; pass it with --changelog-json <file|->"}
			}
			if changelogJSON != "" {
				if err := hostPayloadOnProvider("abcd launch ship", route,
					"run `abcd launch ship` without --changelog-json, which sends the cut there and ingests the answer"); err != nil {
					return err
				}
			}
			// The cut is a fact about the repository, not about the directory
			// the operator stands in (iss-2609251713073532).
			root, err := gitutil.CheckoutRoot(cwd, "the release record")
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			// Read the payload before anything else: it is untrusted host input,
			// and reading it through the shared guarded-operand path keeps the
			// ingest seam behind exactly the trust boundary the other delegated
			// verbs use. An empty flag is the sentinel for deterministic mode.
			raw, err := readSynthesisPayload(cmd, changelogJSON)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			if raw != nil {
				return runShipIngest(cmd, root, raw, payloadDir, refreeze, allowDirty, fetchBaseline, dryRun, *asJSON, route, nil)
			}
			if err := shipRoute.admit("abcd launch ship", route); err != nil {
				return err
			}

			// A composer on a provider is paid for its answer, so the refusal the
			// ingest would give comes before it is called.
			if route != nil && route.OnProvider() {
				if err := refuseStaleRates(root); err != nil {
					return err
				}
			}

			// The emit step is timed once it reports a cut, a refused cut
			// timed refused; a fault that reports none writes nothing.
			clock := newCutClock(cmd, root)
			clock.begin(reflect.PhaseEmit)
			cut, err := emitCut(root)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			clock.end(!cut.Ready)
			// The emit step ends with the receipts protocol (itd-93 AC8), so a
			// first-time operator learns it from the verb, not a failed release.
			proto, err := release.ReceiptsProtocolFor(root)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			// A refused cut goes to no composer, so it carries no request block.
			if !cut.Ready {
				route = nil
			}
			emitted := shipEmit{Cut: cut, ReceiptsProtocol: proto}
			// A composer routed to a provider is sent the emitted cut, and the
			// release is ingested from its answer as it would be from the host's.
			if route != nil && route.OnProvider() {
				prompt, err := agentPrompt(changelogAgent)
				if err != nil {
					return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
				}
				input, err := json.Marshal(emitted)
				if err != nil {
					return err
				}
				d, fell, err := shipRoute.dispatch(cmd, "abcd launch ship", route,
					openaiapi.Brief{Instructions: prompt, Input: string(input)}, jsonContract)
				if err != nil {
					return err
				}
				if d != nil {
					return runShipIngest(cmd, root, d.payload, "", refreeze, false, false, false, *asJSON, route, d)
				}
				route = fell
			}
			// The freeze is judged for the render, after any dispatch: it is
			// the operator's, never sent to a composer.
			emitted.cutFreeze = shipFreeze(root, cut.NextTag)
			if rerr := render(cmd.OutOrStdout(), *asJSON, withRequest(emitted, route), func(w io.Writer) {
				renderCut(w, "abcd launch ship", cut)
				renderFreeze(w, emitted.cutFreeze, false)
				renderRequestLine(w, route)
				renderReceiptsProtocol(w, proto)
			}); rerr != nil {
				return rerr
			}
			if !cut.Ready {
				return &exitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&changelogJSON, "changelog-json", "",
		"path to the host-composed changelog JSON (or - for stdin); absent runs the deterministic emit step")
	cmd.Flags().StringVar(&payloadDir, "payload-dir", "",
		"stage the versioned release payload in this directory (must be empty and outside the repository)")
	cmd.Flags().BoolVar(&allowDirty, "allow-dirty", false,
		"cut from a working tree with uncommitted changes; the pre-flight report records the override and every path it carried "+
			"(waives the dirty-tree gate only — never lockstep, the archive render's clean-payload refusal, the cut's uncommitted-records "+
			"refusal, or the findings gate's refusal of an uncommitted open/ issue record)")
	cmd.Flags().BoolVar(&fetchBaseline, "fetch-baseline", false,
		"read the parity baseline from the anchor tag's published plugin archive, verified against the release's checksums.txt "+
			"(a network fetch; default: a fresh render at the tag)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, dryRunFlagUsage)
	cmd.Flags().StringVar(&refreeze, "refreeze", "",
		"cut from a base past the freeze the release's reservation noted, or past one that cannot be judged, saying why; "+
			"the report carries the reason")
	shipRoute = addRouteFlag(cmd, changelogAgent)
	return cmd
}

// shipEmit is the emit step's report: the cut, unchanged in shape (embedded,
// so its JSON fields stay where they were), plus the receipts protocol it ends
// with.
type shipEmit struct {
	release.Cut
	ReceiptsProtocol release.ReceiptsProtocol `json:"receipts_protocol"`
	// cutFreeze is the cut's base judged against the freeze `abcd reserve
	// rel-<tag>` noted for the release in this copy (iss-2612022218224985), or
	// why there is none. The emit step refuses nothing on it: the roll does.
	cutFreeze
}

// renderFreeze is the freeze line of a cut's render: the judgement, why a
// noted freeze was not judged, or that this copy holds none.
func renderFreeze(w io.Writer, cf cutFreeze, roll bool) {
	fc := cf.Freeze
	switch {
	case cf.FreezeUnjudged != "" && cf.Refreeze != "":
		fmt.Fprintf(w, "  freeze:     not judged: %s; cut without it (--refreeze: %s)\n",
			termsafe.Sanitize(cf.FreezeUnjudged), termsafe.Sanitize(cf.Refreeze))
	case cf.FreezeUnjudged != "":
		fmt.Fprintf(w, "  freeze:     not judged: %s; the roll refuses it without --refreeze <reason>\n", termsafe.Sanitize(cf.FreezeUnjudged))
	case cf.FreezeUnrecorded != "":
		fmt.Fprintf(w, "  freeze:     NONE RECORDED: %s\n", termsafe.Sanitize(cf.FreezeUnrecorded))
	case fc == nil:
	case !fc.Held && fc.Refreeze == "" && !roll:
		fmt.Fprintf(w, "  freeze:     %s; the roll refuses this base without --refreeze <reason>\n", termsafe.Sanitize(fc.Line()))
	default:
		fmt.Fprintf(w, "  freeze:     %s\n", termsafe.Sanitize(fc.Line()))
	}
}

// refuseStaleRates refuses a cut of the tree at root where its rate table is not fit
// to ship: its prices are about to run out, or it cannot be read. A release already in
// flight keeps the cut's own refusal, which writes nothing either.
func refuseStaleRates(root string) error {
	stale := launch.RateTableRefusals(rateTablePreflight(root, time.Now()))
	if len(stale) == 0 {
		return nil
	}
	inFlight, _, err := changelog.ReleaseInFlight(root)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
	}
	if inFlight {
		return nil
	}
	return &exitError{Code: 2, Msg: "abcd launch ship: this tree's rate table is not fit to ship, so nothing was written:\n  " +
		termsafe.SanitizeBlock(strings.Join(stale, "\n  "))}
}

// runShipIngest is the ingest step of `abcd launch ship`: validate the composed
// prose against the cut, write the dated heading, and — when the repository
// declares that its release publishes the plugin archive — render that archive
// and report its address and digest, leaving the catalog to `abcd launch pin`;
// with --payload-dir, keep the staged payload too.
//
// The render waits on the positive declaration, not on the version-location
// contract alone: only a release workflow that uploads the archive makes its
// address resolve, and a managed repository's scaffolded workflows upload none.
//
// d is the dispatched step when a provider composed raw, whose receipt the
// render carries in place of the host's.
//
// dryRun makes it the practice run (spc-2610301431131636 step 2): every check
// runs as it does for the real ingest, the pre-flight gates included, and
// every write — the pre-flight report, the release record, the archive render
// and the staged payload — is reported instead of made. A refusal is the real
// run's, rendered by the same code.
func runShipIngest(cmd *cobra.Command, cwd string, raw []byte, payloadDir, refreeze string, allowDirty, fetchBaseline, dryRun, asJSON bool, route *oracle.Route, d *dispatched) error {
	archive, err := launch.DeclaresPluginArchive(cwd)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
	}
	// The freeze is judged first, before the pre-flight writes its report:
	// a cut on a later default branch than the one its release was reserved
	// on is refused with nothing written (iss-2612022218224985).
	freeze, err := judgeShipFreeze(cwd, refreeze)
	if err != nil {
		return err
	}
	stage := archive || payloadDir != ""
	// The dirty-tree gate is part of the pre-flight suite, which runs on the
	// render path only; a ship that renders nothing has no gate to waive.
	if allowDirty && !stage {
		return &exitError{Code: 2, Msg: "abcd launch ship: --allow-dirty waives the dirty-tree gate, and this ship " +
			"renders no payload (no --payload-dir, and the repository does not publish a plugin archive), so it runs no gate to waive"}
	}
	if fetchBaseline && !stage {
		return &exitError{Code: 2, Msg: "abcd launch ship: --fetch-baseline reads the baseline a payload render's parity diff " +
			"compares against, and this ship renders no payload (no --payload-dir, and the repository does not publish a plugin archive)"}
	}

	// Refused whatever the ship renders, and whether or not a preview was read first.
	if err := refuseStaleRates(cwd); err != nil {
		return err
	}

	// Every render refusal that does not need a version is made BEFORE the
	// ingest step writes the dated heading. That heading is a durable release
	// record: a render that refuses after it lands leaves a release in flight,
	// and every retry is then refused for being in flight. The version-free
	// half of the render is therefore run first, and it writes nothing.
	var (
		staging = payloadDir
		zipDir  string
		// res accumulates the pre-flight half of the report before the ingest
		// fills in the rest.
		res           shipResult
		preflightNote string
		// planned is the practice run's report, filled as the run reaches
		// each write it would make.
		planned dryrun.Plan
	)
	// A release already in flight is the cut's own refusal (release-in-flight,
	// exit 1), and that is the one to show. The pre-flight's parity diff would
	// refuse the same window first, as a baseline this checkout cannot read, and
	// name --baseline, a flag this verb does not take (iss-2609252117203691). The
	// ingest below refuses without writing, so skipping the pre-flight keeps
	// nothing from a cut that could have landed.
	res.cutFreeze = freeze
	// Each phase this run makes is timed; a practice run times nothing, as it
	// writes nothing. A phase a refusal returns from is timed as refused.
	var clock *cutClock
	if !dryRun {
		clock = newCutClock(cmd, cwd)
	}
	defer clock.close()
	precheck := stage
	if stage {
		inFlight, _, err := changelog.ReleaseInFlight(cwd)
		if err != nil {
			return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
		}
		precheck = !inFlight
	}
	if precheck {
		clock.begin(reflect.PhasePreflight)
		if archive {
			scratch, err := os.MkdirTemp("", "abcd-ship-")
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			defer func() { _ = os.RemoveAll(scratch) }()
			zipDir = filepath.Join(scratch, "archive")
			if err := os.Mkdir(zipDir, 0o700); err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			if staging == "" {
				staging = filepath.Join(scratch, "payload")
			}
		}
		// The pre-flight suite runs here, BEFORE the cut writes anything, so the
		// dirty-tree gate reads the tree the cut starts from; the render after
		// the ingest skips it, because by then the cut's own writes are on disk.
		// The cut always runs the deep installability tier and the parity
		// diff against its anchor tag, before it writes anything.
		parity, err := launchParityInput(cwd, "", fetchBaseline, cmd.ErrOrStderr())
		if err != nil {
			return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
		}
		// The cut reads the macOS suite's latest verdict here too, from what
		// `abcd status` kept: a failing macOS test refuses before anything is
		// written, and a doubt is kept in the pre-flight report.
		opts := launch.PrecheckOptions{DocAudit: docAuditPreflight(cwd), Parity: parity, DeepSmoke: subprocessPageRunner,
			MacOSSuite: launchMacOSSuite(cwd)}
		if allowDirty {
			opts.Dirty = launch.DirtyAllow
		}
		pre, perr := launch.PrecheckPayload(cwd, staging, opts)
		// The report is written whatever the verdict: a refused cut is the one
		// whose record matters most. A precheck that stopped before its gates (a
		// structural fault) has no gate to report, and writes nothing.
		if len(pre.Gates) > 0 && dryRun {
			// The report is a dated directory the real run makes; the practice
			// run names it and makes nothing.
			planned.Effects = append(planned.Effects, dryrun.Effect{Effect: "record the pre-flight report",
				Target: "a new dated directory of the local tier's launch log (preflight.json and preflight.md)"})
			preflightNote = "; the real run would record the pre-flight report in the local tier"
		} else if len(pre.Gates) > 0 {
			report := pre.PreflightReport(time.Now(), "")
			report.Targets = launchTargets(cwd, cmd.ErrOrStderr())
			preflightDir, failure := writePreflight(cwd, report)
			preflightNote = "; pre-flight report: " + preflightDir
			if failure != "" {
				preflightNote = "; the pre-flight report was not written: " + failure
			}
			res.Preflight = preflightDir
		}
		for _, w := range pre.Warnings {
			if strings.HasPrefix(w, "macos-suite: ") {
				res.MacOSSuiteWarning = w
			}
		}
		if perr != nil {
			return &exitError{Code: 2, Msg: "abcd launch ship: " + launchPayloadRefusal(perr) + preflightNote}
		}
		if allowDirty {
			res.AllowedDirty = pre.Dirty
		}
		res.Parity, res.DeepSmoke = pre.Parity, pre.DeepSmoke
		if archive {
			if err := launch.PrecheckPluginArchive(cwd); err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			dirty, err := launch.DirtyPayloadFiles(cwd, pre.Bundle)
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
			}
			if len(dirty) > 0 {
				return &exitError{Code: 2, Msg: "abcd launch ship: the payload carries uncommitted changes (" +
					termsafe.Sanitize(strings.Join(dirty, ", ")) + ") — the archive rendered from this tree would not be " +
					"the archive the release renders from the commit; commit or discard them first"}
			}
		}
		clock.end(false)
	}
	at := time.Now()
	var ingested release.IngestResult
	if dryRun {
		var plan release.IngestPlan
		plan, err = planCut(cwd, raw, at)
		ingested = plan.Result
		planned.Writes = append(planned.Writes, plan.Plan.Writes...)
		planned.Effects = append(planned.Effects, plan.Plan.Effects...)
		// The real run times each phase it makes: the pre-flight once it has
		// run, the ingest unless it refuses the composed changelog, and the
		// render behind a written record.
		var payload *release.PayloadRefusal
		phases := 0
		if precheck {
			phases++
		}
		if !errors.As(err, &payload) {
			phases++
		}
		if stage && err == nil && plan.Result.Written {
			phases++
		}
		if w, ok := cutTimingWrite(cwd, phases); ok && phases > 0 {
			planned.Writes = append(planned.Writes, w)
		}
	} else {
		clock.begin(reflect.PhaseIngest)
		ingested, err = ingestCut(cwd, raw, at)
		// A payload the ingest refuses is the composer's to recompose: a
		// refusal of the verb's own input adds no line. A cut the ingest
		// refuses is timed as refused.
		var payload *release.PayloadRefusal
		if errors.As(err, &payload) {
			clock.drop()
		} else {
			clock.end(err != nil || !ingested.Written)
		}
	}
	var refused *release.PayloadRefusal
	if errors.As(err, &refused) {
		// The composer's payload is refused: render the cut and every reason,
		// and exit 2 WITH payload_refusal — the host's signal to recompose
		// (commands/launch.md, the retry loop).
		res.IngestResult, res.PayloadRefusal = ingested, refused
		if rerr := render(cmd.OutOrStdout(), asJSON, res, func(w io.Writer) {
			renderIngest(w, res)
		}); rerr != nil {
			return rerr
		}
		if asJSON {
			return &exitError{Code: 2}
		}
		// The reasons are on stdout already; stderr says so once.
		return &exitError{Code: 2, Msg: fmt.Sprintf("abcd launch ship: the composed payload was refused "+
			"(%d reason(s), listed above) — nothing was written; recompose it against them", len(refused.Reasons))}
	}
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(err)}
	}
	res.IngestResult = ingested
	if ingested.Written && !archive {
		res.ArchiveUnpinned = archiveUnpinnedReason
	}
	if dryRun {
		return renderShipDryRun(cmd, cwd, res, planned, stage && ingested.Written, archive, payloadDir, asJSON, route, raw)
	}
	// Render only behind a written record: a refused cut has no version to
	// stamp, and a refused document must leave the filesystem exactly as it
	// found it.
	if stage && ingested.Written {
		clock.begin(reflect.PhaseRender)
		// The staging directory is removed on a refusal only when the operator
		// named it; the scratch one goes with the deferred cleanup regardless.
		var rerr error
		if archive {
			var a shipArchive
			var staged launch.PayloadRenderResult
			a, staged, rerr = shipArchiveRender(cwd, staging, zipDir, ingested.Cut, at)
			if rerr == nil {
				res.Archive = &a
				if payloadDir != "" {
					res.Payload = &staged
				}
			}
		} else {
			var staged launch.PayloadRenderResult
			staged, rerr = renderReleasePayload(cwd, payloadDir, ingested.Cut, at)
			if rerr == nil {
				res.Payload = &staged
			}
		}
		if rerr != nil {
			// The precheck cleared everything version-free, so a refusal here
			// is version-shaped and rare — but the record is already on disk,
			// so it is rolled back rather than left as an untaggable release in
			// flight.
			return &exitError{Code: 2, Msg: "abcd launch ship: " + scrubPaths(rerr) +
				rollbackCut(cwd, payloadDir, ingested.Undo)}
		}
		clock.end(false)
	}
	if ingested.Written && ingested.Cut.NextTag != "" {
		res.RetrospectiveOwed = reflect.Nudge(ingested.Cut.NextTag)
	}
	var out any = withReceipt(res, route, raw)
	if d != nil {
		out = withDispatchReceipt(res, d)
	}
	if rerr := render(cmd.OutOrStdout(), asJSON, out, func(w io.Writer) {
		renderIngest(w, res)
		if d != nil {
			renderDispatchLine(w, d)
		} else {
			renderReceiptLine(w, route, raw)
		}
		if res.RetrospectiveOwed != "" {
			fmt.Fprintf(w, "\n%s\n", res.RetrospectiveOwed)
		}
	}); rerr != nil {
		return rerr
	}
	if !res.Cut.Ready {
		return &exitError{Code: 1}
	}
	return nil
}

// renderShipDryRun ends the practice run of `launch ship --changelog-json`:
// it adds what a written cut would do after its release record — the archive
// render and the staged payload, when the ship renders one — to the plan, and
// renders the practice run, the cut's report and the gates' results beside
// it. A refused cut is still exit 1, as the real run's is.
func renderShipDryRun(cmd *cobra.Command, cwd string, res shipResult, plan dryrun.Plan, renders, archive bool,
	payloadDir string, asJSON bool, route *oracle.Route, raw []byte) error {
	if renders && archive {
		target := "the plugin archive rendered from this tree"
		if next, err := launch.ParseSemver(strings.TrimPrefix(res.Cut.NextTag, "v")); err == nil {
			if url, err := launch.ArchiveReleaseURL(cwd, next.String()); err == nil {
				target = url
			}
		}
		// The catalog is not written: it keeps the previous release's pin until
		// `abcd launch pin` moves it to the published archive (iss-2612040956085416).
		plan.Effects = append(plan.Effects, dryrun.Effect{Effect: "render the plugin archive to report its digest", Target: target})
	}
	if renders && payloadDir != "" {
		plan.Effects = append(plan.Effects, dryrun.Effect{Effect: "stage the release payload", Target: fsutil.RedactHome(payloadDir)})
	}
	if res.Written && res.Cut.NextTag != "" {
		res.RetrospectiveOwed = reflect.Nudge(res.Cut.NextTag)
	}
	if err := renderDryRun(cmd.OutOrStdout(), asJSON, "abcd launch ship", withReceipt(res, route, raw), plan, func(w io.Writer) {
		renderCut(w, "abcd launch ship", res.Cut)
		renderFreeze(w, res.cutFreeze, true)
		if res.ArchiveUnpinned != "" {
			fmt.Fprintf(w, "  archive:    would not be pinned — %s\n", res.ArchiveUnpinned)
		}
		renderMacOSSuiteWarning(w, res.MacOSSuiteWarning)
		renderDeepSmoke(w, res.DeepSmoke)
		renderParity(w, res.Parity)
		renderReceiptLine(w, route, raw)
	}); err != nil {
		return err
	}
	if !res.Cut.Ready {
		return &exitError{Code: 1}
	}
	return nil
}

// renderCut writes the human rendering of a cut, shared by the preview (`launch
// --dry-run`) and the ship verb so the two can never describe the same
// repository differently.
//
// Every value that came out of a record — a title, a path, a refusal quoting
// either — is sanitised: record frontmatter and prose are author-supplied text
// that reaches a terminal here.
func renderCut(w io.Writer, verb string, cut release.Cut) {
	f := summaryFrame(w, false)
	base := "(no release tag)"
	if cut.BaseTag != "" {
		base = wholeField(f, cut.BaseTag)
	}
	if cut.Ready {
		fmt.Fprintf(w, "%s — %s -> %s (%s)\n", verb, base, wholeField(f, cut.NextTag), wholeField(f, string(cut.Impact)))
	} else {
		fmt.Fprintf(w, "%s — REFUSED (base %s)\n", verb, base)
	}
	if len(cut.DecidedBy) > 0 {
		fmt.Fprintf(w, "  decided by: %s\n", wholeField(f, strings.Join(cut.DecidedBy, ", ")))
	}
	fmt.Fprintf(w, "  guard:      %s\n", wholeField(f, guardLine(cut.Guard)))
	fmt.Fprintf(w, "  findings:   %s\n", wholeField(f, findingsLine(cut.Findings)))
	// A waived finding is named in the terminal render, not only in --json. A
	// deferral an operator cannot see in the report they actually read is
	// indistinguishable from having ignored the finding, which is the thing the
	// waiver exists to be the opposite of.
	for _, fd := range cut.Findings.Waived {
		fmt.Fprintf(w, "    deferred: %s [%s] — %s\n",
			wholeField(f, fd.ID), wholeField(f, fd.Severity), wholeField(f, fd.Reason))
	}
	renderEntries(w, "added", cut.Added)
	renderEntries(w, "removed", cut.Removed)
	renderPageSet(w, cut)
	// Every planned intent that names a release it must land by, reported and
	// never refused on (itd-2609212103572513). A target the cut passes is
	// marked as moving to next, so the dry run says what the write will do
	// rather than leaving the comparison with the derived tag to the reader
	// (iss-2610020718369838); a target past the cut keeps its line unchanged.
	moving := map[string]bool{}
	for _, m := range cut.Moves {
		moving[m.ID+"\x00"+m.Path] = true
	}
	for _, tg := range cut.Targets {
		line := targetLine(tg)
		if moving[tg.ID+"\x00"+tg.Path] {
			line += "; the cut moves it to " + launch.TargetNext
		}
		fmt.Fprintf(w, "  targeted:   %s\n", wholeField(f, line))
	}
	if cut.TargetsError != "" {
		fmt.Fprintf(w, "  targeted:   not read — %s\n", wholeField(f, scrubPaths(errors.New(cut.TargetsError))))
	}
	for _, u := range cut.ReportsNotRead {
		fmt.Fprintf(w, "  reports:    %s\n", wholeField(f, "not read — "+u.ID+": "+u.Reason+"; its line acknowledges nobody"))
	}
	if cut.FidelityNote != "" {
		fmt.Fprintf(w, "  docs review: %s\n", wholeField(f, cut.FidelityNote))
	}
	if d := cut.DocsReview; d != nil {
		for _, p := range d.OwedPins() {
			fmt.Fprintf(w, "  docs owed:  %s\n", wholeField(f, docsOwedText(p, d.Ref)))
		}
	}
	if cut.DocsReviewError != "" {
		fmt.Fprintf(w, "  docs owed:  not read — %s\n", wholeField(f, scrubPaths(errors.New(cut.DocsReviewError))))
	}
	// Every forward-looking marker whose records have all reached the tree,
	// reported for removal and never refused on (iss-2611031731385043): the
	// marker said its record was not here yet, which is no longer true, and a
	// marker that outlives its reason makes a pending citation look dead.
	for _, m := range cut.References.StaleMarkers {
		fmt.Fprintf(w, "  stale marker: %s:%d — %s now in the tree; remove the forward-looking marker\n",
			wholeField(f, m.File), m.Line, wholeField(f, strings.Join(m.IDs, ", ")))
	}
	for _, refusal := range cut.Refusals {
		fmt.Fprintf(w, "  refused (%s):\n", wholeField(f, string(refusal.Kind)))
		// SanitizeBlock, not Sanitize: a refusal reason IS lines — the surface
		// guard names one break per line, the stale-intent refusal one intent,
		// this gate one finding — and Sanitize masks a newline to '?', so the
		// split that follows found nothing to split and printed the whole list
		// as one unreadable line. The line breaks here are the render's own, not
		// injected by an untrusted value, which is exactly the case
		// SanitizeBlock exists for.
		for _, line := range strings.Split(termsafe.SanitizeBlock(refusal.Reason), "\n") {
			// A line's own indent (a bullet under its heading) is kept as
			// blanks the render lays; the rest is a field.
			text := strings.TrimLeft(line, " ")
			fmt.Fprintf(w, "    %s%s\n", strings.Repeat(" ", len(line)-len(text)), wholeField(f, text))
		}
	}
}

// renderPageSet lists the intents the release page will be composed from — the
// entries the core marked in_press_release — or says no page will be written.
func renderPageSet(w io.Writer, cut release.Cut) {
	f := summaryFrame(w, false)
	var set []release.Entry
	for _, e := range cut.Added {
		if e.InPressRelease {
			set = append(set, e)
		}
	}
	if len(set) == 0 {
		fmt.Fprintf(w, "  release page: none (no user-facing intent shipped; %s stays as it is)\n", release.PageFile)
		return
	}
	fmt.Fprintf(w, "  release page: %d intent(s)\n", len(set))
	for _, e := range set {
		fmt.Fprintf(w, "    %-8s %s\n", wholeField(f, e.ID), wholeField(f, e.Title))
	}
}

// renderIngest writes the human rendering of a completed ship: the same cut
// report the emit step renders, then what landed in the release record.
//
// The cut is rendered FIRST and unchanged, so the two halves of one verb read
// identically — an operator comparing a dry preview with the ship that followed
// is comparing the same lines, not two dialects of the same report.
// renderMacOSSuiteWarning prints the cut's macos-suite warning, if any.
func renderMacOSSuiteWarning(w io.Writer, warning string) {
	if warning != "" {
		fmt.Fprintf(w, "  warning:    %s\n", termsafe.Sanitize(warning))
	}
}

func renderIngest(w io.Writer, res shipResult) {
	renderCut(w, "abcd launch ship", res.Cut)
	renderFreeze(w, res.cutFreeze, true)
	if res.PayloadRefusal != nil {
		fmt.Fprintf(w, "  payload refused: %d reason(s) — nothing was written; recompose against them\n",
			len(res.PayloadRefusal.Reasons))
		for _, r := range res.PayloadRefusal.Reasons {
			fmt.Fprintf(w, "    [%s] %s: %s\n", r.Code, termsafe.Sanitize(r.At), termsafe.Sanitize(r.Detail))
		}
		return
	}
	if !res.Written {
		return
	}
	fmt.Fprintf(w, "  wrote:      %s\n", res.Path)
	fmt.Fprintf(w, "    %s\n", res.Heading)
	fmt.Fprintf(w, "    %d line(s), citing %s\n", res.Lines, termsafe.Sanitize(strings.Join(res.Cited, ", ")))
	// Every target the cut passed without shipping it, moved to `next` in the
	// same write and named in the section (itd-2609212103572513 criterion 3).
	for _, m := range res.Moved {
		fmt.Fprintf(w, "  moved:      %s targets next (targeted %s)\n", termsafe.Sanitize(m.ID), termsafe.Sanitize(m.From))
	}
	if res.Page.Written {
		fmt.Fprintf(w, "  page:       %s\n", res.Page.Path)
		fmt.Fprintf(w, "    %s\n", termsafe.Sanitize(res.Page.Heading))
		fmt.Fprintf(w, "    %d headline(s), %d listed, %d quote(s)\n", res.Page.Headlines, res.Page.Listed, res.Page.Quotes)
		if res.Page.Archived != "" {
			fmt.Fprintf(w, "    archived the previous page to %s\n", termsafe.Sanitize(res.Page.Archived))
		}
	} else {
		fmt.Fprintf(w, "  page:       %s\n", termsafe.Sanitize(res.Page.Reason))
	}
	if res.Archive != nil {
		fmt.Fprintf(w, "  archive:    %s (%d file(s)), published by the release run\n", res.Archive.Name, res.Archive.Files)
		fmt.Fprintf(w, "    url:    %s\n", termsafe.Sanitize(res.Archive.URL))
		fmt.Fprintf(w, "    sha256: %s\n", res.Archive.SHA256)
		fmt.Fprintf(w, "    catalog: still names the previous release; once the release is published, run abcd launch pin --tag %s and land the change\n", "v"+res.Archive.Version)
	}
	if res.ArchiveUnpinned != "" {
		fmt.Fprintf(w, "  archive:    not pinned — %s\n", res.ArchiveUnpinned)
	}
	if res.Preflight != "" {
		fmt.Fprintf(w, "  preflight:  %s\n", termsafe.Sanitize(res.Preflight))
	}
	renderMacOSSuiteWarning(w, res.MacOSSuiteWarning)
	if len(res.AllowedDirty) > 0 {
		fmt.Fprintf(w, "  allowed:    %d uncommitted path(s) carried by --allow-dirty: %s\n",
			len(res.AllowedDirty), termsafe.Sanitize(strings.Join(res.AllowedDirty, ", ")))
	}
	renderDeepSmoke(w, res.DeepSmoke)
	renderParity(w, res.Parity)
	if res.Payload == nil {
		return
	}
	// The staged path is an operator-supplied absolute location, so it is
	// reported through the same sanitiser every other outside string uses.
	fmt.Fprintf(w, "  payload:    %s\n", termsafe.Sanitize(res.Payload.DisplayDest))
	fmt.Fprintf(w, "    %d file(s), version %s in %s\n",
		res.Payload.Files, res.Payload.Version, strings.Join(res.Payload.Manifests, ", "))
}

// guardLine renders the guardrail verdict, keeping a REFUSED guard visually
// distinct from a passing one: conflating "nothing broke" with "I could not
// tell" is the whole risk the guardrail exists to close.
func guardLine(g changelog.SurfaceGuard) string {
	line := string(g.Status)
	if line == "" {
		line = "(not run)"
	}
	if g.Status == changelog.SurfaceGuardNotArmed {
		return "not armed: " + g.Reason
	}
	if len(g.Breaks) > 0 {
		line += fmt.Sprintf(" (%d surface change(s))", len(g.Breaks))
	}
	return line
}

// findingsLine renders the unfixed-findings verdict, counting both what blocks
// the cut and what was consciously deferred past it. The waived count is shown
// on a PASS: a release that carries deferrals is a different fact from one that
// carries none, and a line that reported only "passed" would hide it.
func findingsLine(g changelog.FindingGuard) string {
	line := string(g.Status)
	if line == "" {
		line = "(not run)"
	}
	// Before the first release there is no tag to count from.
	since := g.BaseTag
	if since == "" {
		since = "the first commit"
	}
	if len(g.Unfixed) > 0 {
		line += fmt.Sprintf(" (%d unfixed finding(s) recorded, raised or reopened since %s)", len(g.Unfixed), since)
	}
	// A deletion is counted on its own line-fragment rather than folded into the
	// unfixed count: the two are different defects with different remedies, and a
	// single number would let a removed record read as one still sitting in open/
	// — which is the confusion the deletion check exists to end.
	if len(g.Deleted) > 0 {
		line += fmt.Sprintf(" (%d record(s) deleted from the ledger since %s)", len(g.Deleted), since)
	}
	// The uncommitted open records are counted like the other two halves, and
	// named once, by the refusal the cut raises for them whatever else is
	// present (iss-2610072347238476, iss-2610090642371836): naming the paths
	// here too would print them twice.
	if len(g.Uncommitted) > 0 {
		line += fmt.Sprintf(" (%d open record(s) differ from HEAD)", len(g.Uncommitted))
	}
	if len(g.Waived) > 0 {
		line += fmt.Sprintf(" (%d deferred)", len(g.Waived))
	}
	return line
}

// renderEntries lists one side of the cut, marking the records the changelog
// prose must NOT cite so a reader can see why a record is present but silent.
func renderEntries(w io.Writer, label string, entries []release.Entry) {
	f := summaryFrame(w, false)
	fmt.Fprintf(w, "  %-11s %d record(s)\n", label+":", len(entries))
	for _, e := range entries {
		note := ""
		if !e.InChangelog {
			note = "  (excluded from the changelog)"
		}
		if e.InPressRelease {
			note = "  (on the release page)"
		}
		fmt.Fprintf(w, "    [%-9s] %-8s %s%s\n", wholeField(f, string(e.Impact)), wholeField(f, e.ID), wholeField(f, e.Title), note)
		// A record that TRIED to say it shipped elsewhere and failed says so here.
		// It is in the cut precisely because the value could not be read, so
		// without this line the operator sees an ordinary entry and never learns
		// the exclusion they wrote did not take. The field was reachable only in
		// --json before, which made "reported, not silent" true for a machine and
		// false for the person running the documented ship flow.
		if e.ShippedInErr != "" {
			fmt.Fprintf(w, "      ! %s — still in this cut\n", wholeField(f, e.ShippedInErr))
		}
	}
}

// targetLine renders one targeted intent for a terminal. Every value came out
// of a record, so each is sanitised.
func targetLine(tg launch.TargetedIntent) string {
	line := fmt.Sprintf("%s targets %s, not shipped (%s)",
		termsafe.Sanitize(tg.ID), termsafe.Sanitize(tg.Target), termsafe.Sanitize(tg.Path))
	if tg.Invalid != "" {
		line += "; " + termsafe.Sanitize(tg.Invalid)
	}
	return line
}

// launchTargets reads the targeted intents the preview and the cut's
// pre-flight report list, from the intent store of the checkout dir sits in.
// A store it cannot read is said on stderr and lists nothing: the list is a
// report, and a report must never stop a launch.
func launchTargets(dir string, stderr io.Writer) []launch.TargetedIntent {
	repoRoot, err := gitutil.CheckoutRoot(dir, "the intent store")
	if err != nil {
		fmt.Fprintf(stderr, "abcd launch: the targeted intents were not read: %s\n", termsafe.Sanitize(scrubPaths(err)))
		return nil
	}
	targets, err := intent.Targets(repoRoot)
	if err != nil {
		fmt.Fprintf(stderr, "abcd launch: the targeted intents were not read: %s\n", termsafe.Sanitize(scrubPaths(err)))
		return nil
	}
	return targets
}
