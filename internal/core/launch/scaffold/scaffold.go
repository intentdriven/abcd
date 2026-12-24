package scaffold

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// maxWorkflowBytes caps a guarded read of an existing scaffolded file. A
// workflow or runbook is a short text file; a larger one is not one we wrote, and
// the drift check refuses it rather than streaming it unbounded.
const maxWorkflowBytes = 1 << 20

// ErrScaffoldBlocked is returned when a scaffold run refuses because an existing
// file differs from the machinery and --confirm was not given.
var ErrScaffoldBlocked = errors.New("scaffold refused: an existing file was hand-edited (pass --confirm to overwrite)")

// FileStatus is one scaffolded file's disposition in the report. Every value
// means what it says on disk: "written" is written, never merely planned.
type FileStatus string

const (
	// StatusWritten — the file was actually written (created, or overwritten under
	// confirm). Only set AFTER the write succeeds.
	StatusWritten FileStatus = "written"
	// StatusCurrent — the file already matches the machinery; nothing was written.
	StatusCurrent FileStatus = "current"
	// StatusRefused — the file exists and differs, and --confirm was not given, so
	// it was left untouched.
	StatusRefused FileStatus = "refused"
	// StatusKept — a file that belongs to the repository, not to abcd, left
	// exactly as it is: a seed file (PlannedFile.Seed) that already exists, or a
	// file the run never opened — an existing CHANGELOG.md, or the repository's
	// own release workflow beside the gate. Detail says why it was left alone.
	StatusKept FileStatus = "kept"
	// StatusSkipped — the file WOULD have been written, but the run refused (a
	// sibling was hand-edited) or a write faulted first, so it was NOT written. The
	// scaffold is all-or-nothing, so this reports honestly that nothing landed.
	StatusSkipped FileStatus = "skipped"
)

// disposition is the pre-write classification of a target: what it is on disk,
// independent of --confirm. It never claims a write happened.
type disposition int

const (
	dispAbsent  disposition = iota // no file → will be created
	dispCurrent                    // byte-identical to the machinery → no-op
	dispDiffers                    // present and different → refuse or (with --confirm) overwrite
)

// FileOutcome is the per-file result of a scaffold run.
type FileOutcome struct {
	Path   string     `json:"path"`
	Status FileStatus `json:"status"`
	// Detail explains a refusal (why the file was left alone).
	Detail string `json:"detail,omitempty"`
}

// Report is the outcome of a scaffold run.
type Report struct {
	Substitutions Substitutions `json:"-"`
	// Kind is the declared artefact kind the file set was chosen by.
	Kind launch.ArtefactKind `json:"kind"`
	// CallStanza is what to add to the repository's own release workflow to
	// call the gate; present only when such a workflow was left alone.
	CallStanza    string `json:"call_stanza,omitempty"`
	DefaultBranch string `json:"default_branch"`
	// BranchNote says DefaultBranch is a guess, and how to set it right; empty
	// where the forge or origin/HEAD named it.
	BranchNote string `json:"branch_note,omitempty"`
	// NotStartedWorkflows names the repository's own workflows that run on a
	// published release or a pushed tag, which a release made by
	// auto-release.yml does not start. Empty where there is no auto-release.yml.
	NotStartedWorkflows []string `json:"not_started_workflows,omitempty"`
	// EmptyBuildJob is the release workflow or gate this run wrote, or found as
	// written, whose build job builds nothing until it is filled.
	EmptyBuildJob string `json:"empty_build_job,omitempty"`
	// GoVersion is what the scaffolded workflows will RESOLVE, not a value written
	// into them: they point setup-go at go.mod, so this reports the go directive
	// the run read. It is reported because an adopter should see which toolchain
	// their release lane is about to use, and see it before the first tag.
	// Empty, and absent from the JSON, for a repository with no go.mod: there is
	// no toolchain its release resolves, so none is named.
	GoVersion string `json:"go_version,omitempty"`
	// CIChecks are the managed repo's own pull-request check names the
	// scaffolded files were wired to (DeriveCIChecks); empty when none was found or
	// the only workflows could not be read.
	CIChecks []string `json:"ci_checks"`
	// UnreadWorkflows names the workflow files the read could not take whole, so
	// CIChecks may be short by whatever they report.
	UnreadWorkflows []string      `json:"unread_workflows,omitempty"`
	Files           []FileOutcome `json:"files"`
	Wrote           int           `json:"wrote"`
	Refused         int           `json:"refused"`
	// NoOp is true when every file was already current (the idempotent re-run).
	NoOp bool `json:"no_op"`
	// DependencyReauthor reports whether the repository is opted in to the
	// dependency-bump re-authoring, by the flag or by its declaration.
	DependencyReauthor bool `json:"dependency_reauthor"`
	// WillNotRelease is the newest dated CHANGELOG version when this run brings
	// auto-release.yml in: dated before the workflow arrived, it is never
	// released. Empty when the workflow was already there, since a version dated
	// after it arrived is released.
	WillNotRelease string `json:"will_not_release,omitempty"`
	// ChangelogUnread reports that this run brings auto-release.yml in and could
	// not read CHANGELOG.md to name that version.
	ChangelogUnread bool `json:"changelog_unread,omitempty"`
}

// Request is the input to a scaffold run.
type Request struct {
	RepoRoot string
	// Confirm overwrites a file that exists and differs from the machinery (the
	// transparent-confirm on a hand-edited workflow). Absent, such a file is
	// refused and left untouched, and the run reports ErrScaffoldBlocked.
	Confirm bool
	// DependencyReauthor opts the repository in to the dependency-bump
	// re-authoring (itd-2609221842494980): the run seeds the declaration at
	// ReauthorConfPath when it is absent. A repository whose declaration exists
	// is opted in whether or not this is set, so a later plain run keeps the
	// workflow current; one with neither receives none of it.
	DependencyReauthor bool
	// Forge names the repository's default branch; nil where the checkout
	// names no forge, and origin/HEAD or the checked-out branch stands in, as
	// they do when the forge fails. GitHub's forge ends `gh` after
	// github.Timeout.
	Forge BranchForge
}

// Scaffold writes the changelog-driven release machinery into RepoRoot: a
// generic (bare-repo) release.yml, auto-release.yml, the adr-37 runbook and the
// reviews-charter check, wired to the repo's own default branch and to the check
// names its own pull-request CI reports. The Go toolchain is not wired in: the
// workflows point setup-go at the repo's go.mod, so they follow its go directive
// with no re-scaffold. It is idempotent and fail-safe:
//
//   - a file absent on disk is written;
//   - a file byte-identical to the machinery is a no-op (StatusCurrent);
//   - a file that exists and DIFFERS (hand-edited, or a stale scaffold) is REFUSED
//     and left untouched unless Confirm is set, in which case it is overwritten.
//
// A run that refuses any file returns ErrScaffoldBlocked with the report, so the
// caller can render exactly what was and was not touched — no partial half-write.
func Scaffold(req Request) (Report, error) {
	// The file set is chosen by the declared artefact kind, so a repository
	// that has not declared one — or declares one abcd does not know — is
	// refused before anything is rendered or written (itd-2609150819432059).
	art, err := launch.LoadArtefact(req.RepoRoot)
	if err != nil {
		return Report{}, err
	}
	branch, guessed, why := ResolveDefaultBranch(context.Background(), req.RepoRoot, req.Forge)
	_, goVersion := DeriveRepoFacts(req.RepoRoot)
	own := ""
	subs := BareSubstitutions(branch)
	if !art.IsPlugin() {
		own = findOwnReleaseWorkflow(req.RepoRoot)
		subs = GateSubstitutions(branch, own)
	}
	subs.GoModule = isGoModule(req.RepoRoot)
	if !subs.GoModule {
		goVersion = ""
	}
	subs.CIChecks, subs.UnreadWorkflows = DeriveCIChecks(req.RepoRoot)
	if subs.CIChecks == nil {
		subs.CIChecks = []string{} // --json reports an empty list, never null
	}
	rendered, err := Render(subs)
	if err != nil {
		return Report{}, err
	}

	report := Report{Substitutions: subs, Kind: art.Kind, CallStanza: subs.CallStanza,
		DefaultBranch: branch, GoVersion: goVersion, CIChecks: subs.CIChecks, UnreadWorkflows: subs.UnreadWorkflows}
	if guessed {
		report.BranchNote = branchGuessNote(req.RepoRoot, branch, why)
	}
	if own == "" || fileAt(req.RepoRoot, AutoReleaseYMLPath) {
		report.NotStartedWorkflows = notStartedByAutoRelease(req.RepoRoot, art.IsPlugin())
	}
	var planned []PlannedFile
	var kept []FileOutcome
	if art.IsPlugin() {
		planned = []PlannedFile{
			{Path: ReleaseYMLPath, Data: rendered.ReleaseYML},
			{Path: AutoReleaseYMLPath, Data: rendered.AutoReleaseYML},
			{Path: RunbookPath, Data: rendered.Runbook},
			{Path: CheckReviewsPath, Data: rendered.CheckReviews},
		}
	} else {
		// The changelog is the release record once it exists, so it is laid
		// only when absent and never drift-checked afterwards.
		if _, err := os.Lstat(filepath.Join(req.RepoRoot, ChangelogPath)); err == nil {
			kept = append(kept, FileOutcome{Path: ChangelogPath, Status: StatusKept,
				Detail: "left alone: the changelog is this repository's release record"})
		} else {
			planned = append(planned, PlannedFile{Path: ChangelogPath, Data: []byte(ChangelogAnchor)})
		}
		planned = append(planned, PlannedFile{Path: GateWorkflowPath, Data: rendered.ReleaseYML})
		if own == "" {
			planned = append(planned, PlannedFile{Path: AutoReleaseYMLPath, Data: rendered.AutoReleaseYML})
		} else {
			kept = append(kept, FileOutcome{Path: own, Status: StatusKept,
				Detail: "left alone: this repository's own release workflow; add the job below to it so it calls " +
					GateWorkflowName + " before its build step"})
		}
		planned = append(planned,
			PlannedFile{Path: RunbookPath, Data: rendered.Runbook},
			PlannedFile{Path: CheckReviewsPath, Data: rendered.CheckReviews})
	}
	// The dependency-bump re-authoring is opt-in per repository: its
	// declaration's presence, or the flag that seeds it. The declaration is a
	// seed — the repository's owner and rows once written — while the workflow
	// and its script are machinery, drift-checked like the release workflows.
	optedIn := req.DependencyReauthor
	if _, err := os.Lstat(filepath.Join(req.RepoRoot, ReauthorConfPath)); err == nil {
		optedIn = true
	}
	if optedIn {
		report.DependencyReauthor = true
		planned = append(planned,
			PlannedFile{Path: ReauthorConfPath, Data: rendered.ReauthorConf, Seed: true},
			PlannedFile{Path: ReauthorYMLPath, Data: rendered.ReauthorYML},
			PlannedFile{Path: subs.ReauthorScript(), Data: rendered.ReauthorScript})
	}
	for _, f := range planned {
		if f.Path != AutoReleaseYMLPath {
			continue
		}
		if _, err := os.Lstat(filepath.Join(req.RepoRoot, filepath.FromSlash(f.Path))); errors.Is(err, os.ErrNotExist) {
			dated, _, err := changelog.DatedReleases(req.RepoRoot)
			report.ChangelogUnread = err != nil
			if len(dated) > 0 {
				report.WillNotRelease = dated[0].Version
			}
		}
	}
	outcomes, wrote, refused, err := WriteFiles(req.RepoRoot, planned, req.Confirm)
	report.Files, report.Wrote, report.Refused = append(outcomes, kept...), wrote, refused
	gate := ReleaseYMLPath
	if !art.IsPlugin() {
		gate = GateWorkflowPath
	}
	for _, o := range outcomes {
		if o.Path == gate && (o.Status == StatusWritten || o.Status == StatusCurrent) {
			report.EmptyBuildJob = gate
		}
	}
	if err != nil {
		return report, err
	}
	report.NoOp = wrote == 0
	return report, nil
}

// PlannedFile is one file a WriteFiles run places, at a slash-separated
// repo-relative Path.
type PlannedFile struct {
	Path string
	Data []byte
	// Seed marks a file the repository owns once it exists: written when
	// absent, and otherwise left exactly as it is (StatusKept), never refused
	// and never overwritten, --confirm or not. Machinery is the opposite: abcd
	// owns its bytes, so a copy that differs is refused or, confirmed, replaced.
	Seed bool
}

// SeedKeptDetail is the Detail of every seed file WriteFiles keeps: the same
// reason for each, so a renderer may leave it unsaid where another kept
// file's reason is not.
const SeedKeptDetail = "present: the repository's own, left as it is"

// WriteFiles is the scaffold's writer, shared with every verb that lays
// machinery into a managed repository (`abcd site setup` is the second). It is
// idempotent and fail-safe:
//
//   - a file absent on disk is written;
//   - a file byte-identical to the planned bytes is a no-op (StatusCurrent);
//   - a machinery file that exists and DIFFERS is REFUSED and left untouched
//     unless confirm is set, in which case it is overwritten;
//   - a seed file that exists is kept (StatusKept) whatever it holds.
//
// A run that refuses any file writes NOTHING and returns ErrScaffoldBlocked with
// the outcomes, so the caller can render exactly what was and was not touched —
// no partial half-write.
//
// Every read and write resolves through an os.Root opened on repoRoot, so a
// planned path whose directory is a symlink leading out of the repository (a
// committed `.github -> ../elsewhere`) is never read or written there: the
// classify read fails, the file is refused, and under confirm its write fails.
func WriteFiles(repoRoot string, planned []PlannedFile, confirm bool) (outcomes []FileOutcome, wrote, refused int, err error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("scaffold: open the repository: %w", err)
	}
	defer root.Close()
	// First pass: classify every file WITHOUT writing. A refusal on any file with
	// confirm unset aborts the whole run before a single write, so the scaffold is
	// all-or-nothing rather than half-applied. Nothing is marked "written" here —
	// a planned write is only tentative until the second pass commits it, so the
	// report never claims a file landed that did not (the StatusWritten contract).
	outcomes = make([]FileOutcome, len(planned))
	writeNeeded := make([]bool, len(planned))
	overwrite := make([]bool, len(planned))
	for i, p := range planned {
		disp, detail := classify(root, p.Path, p.Data)
		switch {
		case disp == dispCurrent:
			outcomes[i] = FileOutcome{Path: p.Path, Status: StatusCurrent}
		case disp == dispAbsent:
			writeNeeded[i] = true
			outcomes[i] = FileOutcome{Path: p.Path, Status: StatusSkipped} // provisional until written
		case p.Seed:
			outcomes[i] = FileOutcome{Path: p.Path, Status: StatusKept, Detail: SeedKeptDetail}
		case confirm:
			writeNeeded[i] = true
			overwrite[i] = true
			outcomes[i] = FileOutcome{Path: p.Path, Status: StatusSkipped} // provisional until written
		default:
			refused++
			outcomes[i] = FileOutcome{Path: p.Path, Status: StatusRefused, Detail: detail}
		}
	}

	if refused > 0 {
		// Abort all-or-nothing: nothing is written. Every file that WOULD have been
		// written stays StatusSkipped with a reason, so the per-file report and the
		// wrote/refused counters match what is actually on disk.
		for i := range outcomes {
			if writeNeeded[i] {
				outcomes[i].Detail = "not written: the run refused because another file was hand-edited (all-or-nothing)"
			}
		}
		return outcomes, 0, refused, ErrScaffoldBlocked
	}

	// Second pass: commit the writes. Every file that reaches here is either a
	// create or a confirmed overwrite; a file becomes StatusWritten only once its
	// write actually succeeds.
	for i, p := range planned {
		if !writeNeeded[i] {
			continue
		}
		if err := fsutil.WriteFileAtomicPreserveModeInRoot(root, p.Path, p.Data); err != nil {
			// The atomic writer never leaves a half-written file; the files written
			// before this fault are marked written, this one and any later planned
			// file stay StatusSkipped (not written), so the report matches disk.
			outcomes[i].Detail = "not written: a write faulted on this file"
			return outcomes, wrote, 0, fmt.Errorf("scaffold: write %s: %w", p.Path, err)
		}
		outcomes[i].Status = StatusWritten
		if overwrite[i] {
			outcomes[i].Detail = "overwritten under --confirm"
		}
		wrote++
	}
	return outcomes, wrote, 0, nil
}

// classify reports whether rel, read inside root, is absent (→ dispAbsent, write
// it), byte-equal to want (→ dispCurrent, no-op), or present-and-different (→
// dispDiffers, refuse or overwrite under --confirm). A non-regular leaf
// (symlink/FIFO/device), an unreadable existing file, or a path whose directory
// resolves outside root is treated as dispDiffers — the scaffold never writes
// through a symlink silently and never assumes an unreadable file is safe to
// clobber. The string is a refusal reason, set only for dispDiffers.
func classify(root *os.Root, rel string, want []byte) (disposition, string) {
	got, err := fsutil.ReadGuardedInRoot(root, rel, maxWorkflowBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return dispAbsent, ""
		}
		// A symlink leaf is refused as non-regular before anything is read;
		// ELOOP is folded in too, so the symlink case (named first in this
		// function's contract) never falls through to the generic branch below.
		if errors.Is(err, fsutil.ErrNotRegular) || errors.Is(err, syscall.ELOOP) {
			return dispDiffers, "existing path is not a regular file (a symlink or non-regular leaf is never written through)"
		}
		if errors.Is(err, fsutil.ErrTooBig) {
			return dispDiffers, "existing file exceeds the size cap; this is not machinery abcd wrote"
		}
		// Path-free: this reason reaches the --dry-run report and its --json, a
		// success envelope the CLI's error-path scrubber never sees (iss-81).
		return dispDiffers, "existing file is unreadable: " + pathFreeReason(err)
	}
	if string(got) == string(want) {
		return dispCurrent, ""
	}
	return dispDiffers, "existing file differs from the current machinery (hand-edited or stale)"
}

// pathFreeReason renders a filesystem error without the absolute path it was
// raised against — the scaffold report and its --json must never carry a
// developer-identity path (iss-81).
func pathFreeReason(err error) string {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return pe.Op + ": " + pe.Err.Error()
	}
	return err.Error()
}

// goVersionRe matches a major.minor[.patch] Go version — the only shape allowed
// into the rendered `go-version:` value, so a crafted go.mod cannot inject YAML.
// The patch is admitted so a repo pinning `go 1.25.6` scaffolds that exact
// toolchain rather than a floating minor that setup-go resolves on release day
// (iss-386); the allowlist stays injection-safe.
var goVersionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+(?:\.[0-9]+)?$`)

// goModVersionRe extracts the `go X.Y[.Z]` directive from go.mod, keeping the
// patch when the module declares one.
var goModVersionRe = regexp.MustCompile(`(?m)^go[ \t]+([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)

// branchNameRe is the injection-safe allowlist for a default-branch name written
// into the workflow YAML: git ref characters only, no whitespace or YAML
// metacharacters. A name outside it falls back to the safe default.
var branchNameRe = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// defaultGoVersion is the fallback when go.mod cannot be read or its version is
// not a clean major.minor.
const defaultGoVersion = "1.25"

// defaultBranch is the fallback default branch when the repo does not name one.
const defaultBranch = "main"

// DeriveRepoFacts reads the target repo's own default branch and Go version, both
// validated against an injection-safe allowlist. Anything malformed or absent
// falls back to a safe default, so a hostile ref name can never inject workflow
// content.
//
// Only the branch reaches the rendered YAML. The Go version is reported to the
// adopter — it is the toolchain their scaffolded workflows will resolve, since
// those point setup-go at go.mod — and is validated on the same terms anyway,
// because a report line is a place a hostile go.mod could otherwise write.
func DeriveRepoFacts(repoRoot string) (branch, goVersion string) {
	return deriveBranch(repoRoot), deriveGoVersion(repoRoot)
}

// SafeBranchName reports whether name is a default-branch name the rendered
// workflows may carry: the allowlist deriveBranch holds a local ref to, for a
// name read from elsewhere (the forge).
func SafeBranchName(name string) bool { return branchNameRe.MatchString(name) }

func deriveGoVersion(repoRoot string) string {
	data, err := fsutil.ReadGuarded(filepath.Join(repoRoot, "go.mod"), maxWorkflowBytes)
	if err != nil {
		return defaultGoVersion
	}
	m := goModVersionRe.FindSubmatch(data)
	if m == nil || !goVersionRe.Match(m[1]) {
		return defaultGoVersion
	}
	return string(m[1])
}

// deriveBranch resolves the repo's default branch from its committed git config
// (the symref origin/HEAD points at, or the checked-out HEAD), validated to the
// injection-safe allowlist. It reads git's plaintext refs directly rather than
// shelling out, so it stays dependency-free and works on a bare checkout.
func deriveBranch(repoRoot string) string {
	name, _ := localBranch(repoRoot)
	return name
}

// localBranch is deriveBranch saying whether origin/HEAD recorded the name,
// which is what tells a default branch from a guess at one.
func localBranch(repoRoot string) (name string, recorded bool) {
	gitDir, commonDir := resolveGitDir(repoRoot)
	// origin/HEAD, when set, names the remote default branch: a line
	// "ref: refs/remotes/origin/<branch>". It lives in the SHARED (common) git
	// dir, which for a linked worktree is not the worktree's own gitdir.
	if data, err := os.ReadFile(filepath.Join(commonDir, "refs", "remotes", "origin", "HEAD")); err == nil {
		if b := branchFromSymref(string(data), "refs/remotes/origin/"); b != "" {
			return b, true
		}
	}
	// Fall back to the checked-out branch (HEAD → "ref: refs/heads/<branch>"). HEAD
	// is per-worktree, so it is read from the worktree's own gitdir.
	if data, err := os.ReadFile(filepath.Join(gitDir, "HEAD")); err == nil {
		if b := branchFromSymref(string(data), "refs/heads/"); b != "" {
			return b, false
		}
	}
	return defaultBranch, false
}

// resolveGitDir returns the repo's git directory and its shared (common) git
// directory. In an ordinary checkout ".git" is a directory and the two coincide.
// In a linked worktree or a submodule ".git" is instead a FILE holding
// "gitdir: <path>": HEAD lives at that path, while refs/remotes lives in the
// shared dir named by the worktree's "commondir" file. Treating ".git" as always
// a directory (the pre-fix behaviour) made both ref reads fail in a worktree, so
// deriveBranch silently fell back to "main".
func resolveGitDir(repoRoot string) (gitDir, commonDir string) {
	dotGit := filepath.Join(repoRoot, ".git")
	info, err := os.Lstat(dotGit)
	if err != nil || info.IsDir() {
		return dotGit, dotGit
	}
	data, err := os.ReadFile(dotGit)
	if err != nil {
		return dotGit, dotGit
	}
	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, "gitdir:") {
		return dotGit, dotGit
	}
	target := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if target == "" {
		return dotGit, dotGit
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(repoRoot, target)
	}
	gitDir = filepath.Clean(target)
	commonDir = gitDir
	// A linked worktree's gitdir carries a "commondir" file pointing at the shared
	// git dir that holds refs/remotes.
	if cd, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		if c := strings.TrimSpace(string(cd)); c != "" {
			if !filepath.IsAbs(c) {
				c = filepath.Join(gitDir, c)
			}
			commonDir = filepath.Clean(c)
		}
	}
	return gitDir, commonDir
}

// branchFromSymref extracts and validates a branch name from a "ref: <prefix><branch>"
// symbolic-ref line. An unvalidated name yields "" so the caller falls back.
func branchFromSymref(content, prefix string) string {
	line := strings.TrimSpace(content)
	line = strings.TrimPrefix(line, "ref:")
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, prefix) {
		return ""
	}
	name := strings.TrimPrefix(line, prefix)
	if name == "" || !branchNameRe.MatchString(name) {
		return ""
	}
	return name
}
