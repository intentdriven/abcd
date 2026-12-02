package site

// `abcd site build` — the whole render, from repository to output tree.
//
// The order is: read the committed inputs (manifest, allowlist, baseline,
// package metadata), read the record ONCE through the lint engine's own scan,
// walk git history ONCE (the composed route only: a project site reads none),
// then compose. Nothing here reaches the network, and nothing writes outside
// the output directory: every write goes through an os.Root opened at the
// destination, so a path arriving from a manifest cannot escape it even by
// construction.
//
// The build is transport-agnostic. It returns a Result describing what it wrote;
// the front door prints it.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// DefaultOutDir is where the build writes when the caller names no directory.
const DefaultOutDir = "site"

// The committed sources the build copies into the output tree verbatim, and the
// names they take there. Cloudflare reads the destinations; the sources are
// reviewable files with comments, which the destinations keep. The one
// addition is the record's forwards around the redirect map, where the
// composition asks for them (withRecordForwards). A site narrowed to its
// documentation copies no record.js, and its header map loses the record's
// blocks (withoutRecordHeaders).
var copiedSources = []struct{ src, dst string }{
	{"site-src/redirects", "_redirects"},
	{"site-src/headers", "_headers"},
	{"site-src/site.css", "site.css"},
	{"site-src/site.js", "site.js"},
	// The chart's runtime, loaded by `/record/graph/` alone. It is a separate
	// file so the landing page never pays for it.
	{"site-src/record.js", "record.js"},
}

// outDirState is what the build found where it is about to write.
type outDirState int

const (
	outDirAbsent  outDirState = iota // nothing there yet
	outDirEmpty                      // there, holding nothing
	outDirOurs                       // there, holding a tree this build wrote
	outDirForeign                    // there, holding something else entirely
)

// inspectOutDir reports what is in the output directory, without changing it.
// outDir has passed resolveOutDir; rootCommit is the repository's identity the
// marker must name for the directory to read as ours. A marker that is present
// but says something else — another repository's, a symlink, an oversize or
// non-regular file — makes the directory foreign, not an error: the build
// cannot tell it apart from one it did not write, which is the refusal. A
// repository with NO identity (no root commit) can own nothing: its non-empty
// output is foreign before the marker is read, because a marker it could
// accept is one every other identity-less tree writes too.
func inspectOutDir(outDir, rootCommit string) (outDirState, error) {
	entries, err := os.ReadDir(outDir)
	switch {
	case os.IsNotExist(err):
		return outDirAbsent, nil
	case err != nil:
		return 0, err
	case len(entries) == 0:
		return outDirEmpty, nil
	case rootCommit == "":
		return outDirForeign, nil
	}
	data, err := fsutil.ReadGuarded(filepath.Join(outDir, siteMarkerName), maxSiteMarkerBytes)
	switch {
	case err == nil:
		if markerIdentifies(data, rootCommit) {
			return outDirOurs, nil
		}
		return outDirForeign, nil
	case os.IsNotExist(err), errors.Is(err, fsutil.ErrNotRegular), errors.Is(err, fsutil.ErrTooBig), errors.Is(err, syscall.ELOOP):
		return outDirForeign, nil
	default:
		return 0, err
	}
}

// errForeignOutDir is the refusal. It names the directory, says why it stopped,
// and says what would make it proceed — because the reader is looking at a build
// that did nothing, and the useful question is which case they are in.
//
// There are three, and the third is the one worth spelling out: a tree left by a
// build from before the marker existed is genuinely ours, and neither "use an
// empty directory" nor "use one an earlier build wrote" tells that reader
// anything they can act on. Emptying it themselves does.
func errForeignOutDir(outDir, rootCommit string) error {
	if rootCommit == "" {
		return fmt.Errorf("site: %s is not empty, and this repository has no root commit for a %s to name, so this build cannot tell the directory apart from one it did not write; refusing to remove it — point --out at an empty directory, or empty this one yourself if it is an old build's output",
			outDir, siteMarkerName)
	}
	return fmt.Errorf("site: %s is not empty and holds no %s naming this repository's build, so this build cannot tell it apart from a directory it did not write; refusing to remove it — point --out at an empty directory, or empty this one yourself if it is an old build's output",
		outDir, siteMarkerName)
}

// purgeOutDir clears a directory a previous build wrote, keeping the marker.
//
// The ENTRIES go, not the directory: a caller may be sitting in it, it may be a
// mount point, and re-creating it would change what it is. The directory has
// passed resolveOutDir and refuseTrackedOutDir — this is the mechanism, not the
// decision — and every removal goes through the os.Root openOutDir returned, so
// the path cannot be re-pointed between the decision and the removal.
//
// The marker STAYS, and that is the whole subtlety here. `os.ReadDir` returns
// names in order and `.abcd-site-build` sorts ahead of everything, so removing
// it like any other entry would remove it first — and a purge interrupted after
// that point (killed process, full disk, one unremovable file) leaves a
// non-empty directory carrying no marker, which every later build then refuses.
// The tool would jam on its own wreckage and need a human with `rm` to get it
// going again. Keeping the marker costs nothing: the build rewrites it with
// identical bytes, so it is present at every instant and correct at the end.
// (For a tree with no root commit that jam IS the design: it owns nothing, so
// its non-empty output is emptied by hand every time; the marker it keeps here
// is documentation, never a claim it could accept.)
//
// A symlink among the entries is removed as a LINK; `Root.RemoveAll` does not
// follow it, so nothing outside this directory is reachable from here.
func purgeOutDir(root *os.Root) error {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == siteMarkerName {
			continue
		}
		if err := root.RemoveAll(e.Name()); err != nil {
			return err
		}
	}
	return nil
}

// The installer: one committed template, served at one route. It is NOT in
// copiedSources because it is the one copied file the build adds a byte to —
// the stamp comment — and a reader is owed the difference being deliberate.
const (
	installTemplateRelPath = "site-src/install.sh.tmpl"
	installScriptName      = "install.sh"
)

// renderInstallScript renders the committed installer to the bytes served at
// /install.sh: the template, plus one comment naming the build that published
// it.
//
// The template is complete shell and the render is a copy — nothing is
// substituted, because a reader who verifies the script against the file in the
// repository must find them the same, and a template with holes in it makes that
// comparison a judgement call. The stamp is a COMMENT, and it goes after the
// shebang, which must stay on the first line for the kernel and for `sh` to read
// it.
//
// A build with no version and no commit adds nothing. "built from " naming
// nothing is worse than silence: it looks like a stamp that failed rather than a
// build that had nothing to stamp.
func renderInstallScript(tmpl []byte, stamp BuildStamp) []byte {
	var parts []string
	if v := stampWord(strings.TrimPrefix(stamp.Version, "v")); v != "" {
		parts = append(parts, "v"+v)
	}
	if c := stampWord(stamp.Commit); c != "" {
		parts = append(parts, c)
	}
	if len(parts) == 0 {
		return tmpl
	}
	comment := "# built from " + strings.Join(parts, " ") + "\n"

	body := string(tmpl)
	if !strings.HasPrefix(body, "#!") {
		return []byte(comment + body)
	}
	// After the shebang LINE, so a script that is one line long still gets a
	// stamp on a line of its own.
	cut := strings.Index(body, "\n")
	if cut < 0 {
		return []byte(body + "\n" + comment)
	}
	return []byte(body[:cut+1] + comment + body[cut+1:])
}

// stampWord reduces one stamp field to what may appear inside a shell comment.
//
// The fields are repository facts — a version parsed out of the changelog, a
// git object name — so this is not defence against an attacker. It is defence
// against the OUTPUT FORMAT: a comment is terminated by a newline, and this file
// is a script people pipe into a shell, so a stamp carrying one would not
// corrupt a document, it would add a COMMAND. Nothing downstream would notice,
// because the result is still a valid script.
//
// The rule is a whitelist rather than an escape, because there is no escaping
// inside a `#` comment: the only safe answer to a character that could end the
// line is to not write it. What survives is what a version or an object name is
// made of; a field left empty by it is treated as a field that said nothing.
func stampWord(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '-', r == '_', r == '+':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// pluginManifestRelPath carries the package's own metadata: its name, its forge
// URL, its licence and its author. The site reads them rather than restating
// them, so there is one place a rename has to happen.
const pluginManifestRelPath = ".claude-plugin/plugin.json"

const maxPluginManifestBytes = 256 * 1024

// RepoMeta is the package metadata the site links and credits from.
type RepoMeta struct {
	Name       string `json:"name"`
	Repository string `json:"repository"`
	License    string `json:"license"`
	Author     struct {
		Name string `json:"name"`
	} `json:"author"`
	// AuthorName flattens Author.Name for the footer.
	AuthorName string `json:"-"`
}

// LoadRepoMeta reads the package manifest. An absent one is a state: the pages
// that would carry a forge link render without it. A repository address the
// manifest does not give is the origin remote's on github.com, when it has one:
// a managed repository need carry no package manifest, and the line every page
// opens with links the repository (itd-2610091010348892).
func LoadRepoMeta(repoRoot string) (RepoMeta, error) {
	m, err := loadPackageMeta(repoRoot)
	if err != nil || m.Repository != "" {
		return m, err
	}
	if repo, rerr := ahoy.GitHubRepo(repoRoot); rerr == nil {
		m.Repository = "https://github.com/" + repo
	}
	return m, nil
}

// loadRepoMetaFor reads the repository facts a build or a gate renders from.
// A composed site reads the package manifest (LoadRepoMeta). A project site
// reads the origin remote alone (projectRepoMeta): the manifest is a file a
// person writes, so its name, author, licence and repository address are not
// something abcd wrote, and on a fork its address is the upstream's.
func loadRepoMetaFor(repoRoot string, project bool) (RepoMeta, error) {
	if project {
		return projectRepoMeta(repoRoot), nil
	}
	return LoadRepoMeta(repoRoot)
}

// projectRepoMeta is a project site's repository facts: the repository's
// address on GitHub and its name there, both from the origin remote, and
// nothing else. With no GitHub origin there is no address and no name, and
// the pages that would carry them render without them.
func projectRepoMeta(repoRoot string) RepoMeta {
	repo, err := ahoy.GitHubRepo(repoRoot)
	if err != nil {
		return RepoMeta{}
	}
	_, name, _ := strings.Cut(repo, "/")
	return RepoMeta{Name: name, Repository: "https://github.com/" + repo}
}

// loadPackageMeta reads the package manifest alone.
func loadPackageMeta(repoRoot string) (RepoMeta, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return RepoMeta{}, err
	}
	defer root.Close()
	data, err := fsutil.ReadGuardedInRoot(root, pluginManifestRelPath, maxPluginManifestBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return RepoMeta{}, nil
		}
		return RepoMeta{}, err
	}
	var m RepoMeta
	if err := json.Unmarshal(data, &m); err != nil {
		return RepoMeta{}, fmt.Errorf("site: %s: %w", pluginManifestRelPath, err)
	}
	// The repository address becomes an href on every emitted page (the forge
	// link and the release-download links derive from it). It is repository text
	// like any other — the same reason LoadBibliography screens its URLs — so an
	// executable scheme is refused here rather than escaped downstream: escaping
	// an attribute is no defence against a well-formed javascript: address.
	if m.Repository != "" {
		if scheme, bad := executableScheme(m.Repository); bad {
			return RepoMeta{}, fmt.Errorf("site: %s: repository addresses the %q scheme, which runs code in the reader's browser; the site links to it from every page", pluginManifestRelPath, scheme)
		}
	}
	m.AuthorName = m.Author.Name
	return m, nil
}

// Request is one build.
type Request struct {
	// RepoRoot is the repository to render.
	RepoRoot string
	// OutDir is where to write, absolute or relative to the caller's cwd.
	OutDir string
	// Stamp is the build metadata the footer and record.json carry. Every field
	// is injected so a test can pin the output byte for byte; empty fields are
	// filled from the repository (the version from the changelog, the commit
	// from git HEAD).
	Stamp BuildStamp
	// Lanes reads the build's state file for the record health page's Now / Next /
	// Later block (itd-2609212103568351); nil reads as an absent state file.
	// The front door hands in the implement loop's reader, which this package
	// cannot import.
	Lanes statusblock.LaneReader
	// LeaveUI renders without completing the repository's ui.json: the gate's
	// own render (Check) writes only inside its output directory, so an older
	// file is refused there by name and completed by `site build` or
	// `site setup` alone.
	LeaveUI bool
	// BasePath is the path the site is served below on its host ("/widgets/"
	// for a project's GitHub Pages address); empty is the root. Every
	// root-absolute URL the build writes is placed under it (basepath.go).
	BasePath string
	// Project builds a project site (project.go): `.abcd/site.json` holds
	// its settings, and every page is derived from what abcd writes. A build
	// whose flag and settings file disagree is refused.
	Project bool
}

// Result describes what a build wrote.
type Result struct {
	OutDir string `json:"out_dir"`
	// Files are the output-relative paths written, sorted.
	Files []string `json:"files"`
	// Bytes is the total size written.
	Bytes int64 `json:"bytes"`
	// Pages is how many HTML pages the explorer rendered, beyond the landing
	// page: one per route and one per record.
	Pages int `json:"pages"`
	// Records, Links and Mentions summarise the exported graph.
	Records  int `json:"records"`
	Links    int `json:"links"`
	Mentions int `json:"mentions"`
	// Unresolved is the number of typed references the record cannot account
	// for; Baseline the committed ratchet's size.
	Unresolved int `json:"unresolved"`
	Baseline   int `json:"baseline"`
	// Overlaps is the packing's sanity count over BOTH arrangements. It is zero
	// or the chart is wrong, and it is reported rather than assumed.
	Overlaps int `json:"overlaps"`
	// Version and Commit are what the footer says the site was built from.
	Version string `json:"version"`
	Commit  string `json:"commit"`
	// AddedLabels names each interface label the build added to the
	// repository's ui.json, LabelsFile, because the file declared none for it
	// (the TG1 ruling). Both are empty when nothing was added.
	AddedLabels []string `json:"added_labels,omitempty"`
	LabelsFile  string   `json:"labels_file,omitempty"`
}

// ErrNoManifest is returned when the repository declares no composition.
var ErrNoManifest = errors.New("site: this repo declares no site composition (" + ManifestRelPath + " is absent)")

// LabelsAddedError is a build that failed after it added missing interface
// labels to the repository's ui.json (the TG1 ruling): the write stands, so the
// error names the file and each label added, and unwraps to the failure.
type LabelsAddedError struct {
	File   string
	Labels []string
	Err    error
}

func (e *LabelsAddedError) Error() string { return e.Err.Error() }
func (e *LabelsAddedError) Unwrap() error { return e.Err }

// Build renders the site into req.OutDir. A failure after it completed the
// repository's ui.json is a *LabelsAddedError, so the change it took is never
// silent (ADR 2609301720596683).
func Build(req Request) (Result, error) {
	var added labelsAdded
	res, err := build(req, &added)
	if err != nil && len(added.labels) > 0 {
		return Result{}, &LabelsAddedError{File: added.file, Labels: added.labels, Err: err}
	}
	return res, err
}

// labelsAdded is what build wrote to the repository's ui.json, recorded as
// soon as it is written so a later failure can name it.
type labelsAdded struct {
	file   string
	labels []string
}

// build is Build's body.
func build(req Request, written *labelsAdded) (Result, error) {
	repoRoot := req.RepoRoot
	outDir, err := resolveOutDir(repoRoot, req.OutDir)
	if err != nil {
		return Result{}, err
	}
	base, err := NormaliseBasePath(req.BasePath)
	if err != nil {
		return Result{}, err
	}

	// The two version instructions are opposites — "stamp exactly this" and
	// "stamp no version at all" — so a build given both would have to silently
	// discard one and publish its output under the other's name.
	if req.Stamp.Preview && req.Stamp.Version != "" {
		return Result{}, errors.New("site: a preview build carries no version, so --preview and --version cannot be given together")
	}

	// Refuse EARLY. The render below is minutes of work, and a build that waits
	// until the writes to discover it may not touch the directory has spent them
	// for nothing. The PURGE waits, though: it happens at the first write, so a
	// failure anywhere in between leaves the previous output standing rather than
	// clearing a good tree in exchange for one that never arrived.
	rootCommit, err := gitutil.RootCommit(repoRoot)
	if err != nil {
		// Never the identity-less build: that one writes an "unknown" marker
		// and refuses a non-empty directory as a repository with no root
		// commit, neither of which a git that did not answer is evidence of.
		return Result{}, fmt.Errorf("site: reading this repository's root commit, which names the build in its %s: %w", siteMarkerName, err)
	}
	outState, err := inspectOutDir(outDir, rootCommit)
	if err != nil {
		return Result{}, err
	}
	if outState == outDirForeign {
		return Result{}, errForeignOutDir(outDir, rootCommit)
	}
	if outState == outDirOurs {
		if err := refuseTrackedOutDir(outDir); err != nil {
			return Result{}, err
		}
	}

	manifest, err := loadRoute(repoRoot, req.Project)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, ErrNoManifest
		}
		return Result{}, err
	}
	// A ui.json written before a label existed gains that label with its
	// default words, and nothing else changes (the TG1 ruling); a label the
	// file carries, blank or not, is still judged by LoadUI. A project site
	// reads its interface words from the binary and touches no file.
	var addedLabels []string
	var ui UI
	if manifest.Project() {
		if ui, err = projectUI(); err != nil {
			return Result{}, err
		}
	} else {
		if !req.LeaveUI {
			if addedLabels, err = addMissingLabels(repoRoot, manifest.UIStrings); err != nil {
				return Result{}, err
			}
			written.file, written.labels = manifest.UIStrings, addedLabels
		}
		if ui, err = LoadUI(repoRoot, manifest.UIStrings); err != nil {
			return Result{}, err
		}
	}
	repo, err := loadRepoMetaFor(repoRoot, manifest.Project())
	if err != nil {
		return Result{}, err
	}

	lintRoot, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Result{}, err
	}
	lintCfg, err := loadRecordConfig(lintRoot, manifest.Project())
	lintRoot.Close()
	if err != nil {
		return Result{}, err
	}
	graph, err := lint.LoadRecordGraph(lintCfg, repoRoot)
	if err != nil {
		return Result{}, err
	}
	graph = withoutPrincipleNodes(graph)
	// The principle store joins the graph here, from its files: the file name
	// is the handle every page carries and the H1 is the title, and a
	// repository that keeps none simply has none — the pages that would list
	// them are omitted.
	principles, err := LoadPrinciples(repoRoot, PrinciplesDir(lintCfg))
	if err != nil {
		return Result{}, err
	}
	// A project site shows nothing read from git history (project.go), so
	// the project route does not walk it at all: hist stays nil, and every
	// page and record.json are built without it.
	var hist *History
	if !manifest.Project() {
		h, err := LoadHistory(repoRoot)
		if err != nil {
			return Result{}, err
		}
		hist = &h
	}

	stamp := req.Stamp
	if stamp.Commit == "" {
		stamp.Commit = HeadCommit(repoRoot)
	}
	releases, _, err := changelog.DatedReleases(repoRoot)
	if err != nil {
		return Result{}, err
	}
	version, releaseDate := "", ""
	if len(releases) > 0 {
		version, releaseDate = releases[0].Version, releases[0].Date
	}
	// A preview takes no version — not the pinned one, and not the changelog
	// fallback. The fallback is the whole defect: a build of main is ahead of the
	// newest release, so stamping it with that release's number publishes a
	// provenance a reader could go and check against a different tree.
	if !stamp.Preview && stamp.Version == "" {
		stamp.Version = version
	}
	if stamp.GeneratedAt == "" && len(releases) > 0 {
		// With no injected stamp the build still refuses to read the clock: the
		// newest release's own date is a fact about the tree, and a build of one
		// tree must produce one set of bytes.
		stamp.GeneratedAt = releases[0].Date
	}

	// The READ containment root, opened once at the repository for the whole
	// build. Every repo-relative source read below resolves through it, so a
	// committed directory symlink planted as an ANCESTOR of a source path cannot
	// walk the read outside the repository — the counterpart of the destination
	// os.Root the writes already go through (gh #487).
	srcRoot, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Result{}, err
	}
	defer srcRoot.Close()

	c := &composer{
		repoRoot: repoRoot, root: srcRoot, manifest: manifest, ui: ui, repo: repo,
		assets: newAssetPipe(repoRoot, srcRoot, base), graph: graph, stamp: stamp,
		beta: isPreOne(version), version: version, releaseDate: releaseDate, base: base,
		identityLoc: manifest.Identity,
	}
	if hist != nil {
		c.history = *hist
	}
	compose := c.ComposeLanding
	if manifest.Project() {
		if c.identityLoc, err = projectIdentity(repoRoot); err != nil {
			return Result{}, err
		}
		c.project, c.assets.project = true, true
		if c.policies, err = projectPolicies(); err != nil {
			return Result{}, err
		}
		compose = c.ComposeAbout
		// Nothing abcd wrote for the about page is an empty site, refused here
		// as setup refuses it, before anything is written.
		about, err := c.aboutSources()
		if err != nil {
			return Result{}, err
		}
		if about.empty() {
			return Result{}, ErrProjectEmpty
		}
	}
	html, err := compose()
	if err != nil {
		return Result{}, err
	}

	export, err := buildRecordExport(repoRoot, manifest.Checks.UnresolvedReferenceBaseline, graph, principles, hist, stamp, manifest.Record)
	if err != nil {
		return Result{}, err
	}
	recordJSON, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return Result{}, err
	}
	recordJSON = append(recordJSON, '\n')

	// The record explorer. Its optional inputs — a bibliography, a principle
	// store, a changelog — each omit the page they feed rather than failing.
	// A project site has no references page: its headings and numbering are
	// ACKNOWLEDGEMENTS.md's, a person's own file (project.go).
	var bib *Bibliography
	if !manifest.Project() {
		if bib, err = LoadBibliography(repoRoot, CSLRelPath, AcknowledgementsRelPath); err != nil {
			return Result{}, err
		}
	}
	recordRoot := ""
	if len(lintCfg.Roots) > 0 {
		recordRoot = lintCfg.Roots[0]
	}
	ex, err := newExplorer(c, export, bib, recordRoot)
	if err != nil {
		return Result{}, err
	}
	if ex.pages.status && manifest.recordElsewhere() == "" {
		block, err := statusblock.Read(repoRoot, req.Lanes, nil)
		if err != nil {
			return Result{}, err
		}
		ex.status = &block
	}
	pages, err := ex.Pages()
	if err != nil {
		return Result{}, err
	}

	res := Result{
		OutDir:      fsutil.RepoRelativePath(repoRoot, outDir),
		Records:     len(export.Nodes) + len(export.Decisions),
		Links:       len(export.Edges),
		Mentions:    len(export.Mentions),
		Unresolved:  len(export.Health.Unresolved),
		Baseline:    export.Health.BaselineCount,
		Overlaps:    export.Layout.Overlaps,
		Version:     stamp.Version,
		Commit:      stamp.Commit,
		AddedLabels: addedLabels,
	}
	if len(addedLabels) > 0 {
		res.LabelsFile = manifest.UIStrings
	}

	// The output tree is a RENDER of this commit, not an accumulation of every
	// build that ever ran here. A file left by an earlier one is stale the moment
	// this build does not rewrite it, and it is stale INVISIBLY — it is served,
	// and it looks exactly like a file that built.
	//
	// Every rule runs again here, at the instant of the first destructive step
	// — the path, the marker, the ownership — and the purge goes through the
	// handle regateOutDir opened over the real directory, never by path.
	root, err := regateOutDir(repoRoot, outDir, rootCommit)
	if err != nil {
		return Result{}, err
	}
	defer root.Close()

	write := func(rel string, data []byte) error {
		if !fsutil.ValidRelPath(rel) {
			return fmt.Errorf("site: refusing to write %q: not a relative path inside the output directory", rel)
		}
		// A build makes all of this again from the record, and one a power cut
		// stopped is purged by the next, as long as the marker survives. So the
		// marker earns a flush, below, and nothing written here does.
		if err := fsutil.WriteRebuildableInRoot(root, rel, data, 0o644); err != nil {
			return err
		}
		res.Files = append(res.Files, rel)
		res.Bytes += int64(len(data))
		return nil
	}

	// FIRST, before anything else in the tree: a build killed halfway must still
	// leave a directory the next one recognises as its own. With the marker
	// written last, the wreckage of a failed build would carry none, and every
	// later build would refuse it — the tool jammed on its own debris, freed only
	// by hand. A tree with no root commit is freed by hand regardless: it has
	// no identity for the marker to name, and the next build refuses its
	// non-empty output by design.
	//
	// Durably, because a marker emptied by a power cut beside surviving files
	// reads as a directory this build does not own, and that also needs a hand.
	marker := siteMarker(rootCommit)
	if err := writeDurable(root, siteMarkerName, marker, 0o644); err != nil {
		return Result{}, err
	}
	res.Files = append(res.Files, siteMarkerName)
	res.Bytes += int64(len(marker))
	if err := write("index.html", []byte(html)); err != nil {
		return Result{}, err
	}
	// The record export is the record's, and a site narrowed to its
	// documentation publishes none of the record (RecordElsewhere.Narrow).
	if manifest.recordElsewhere() == "" {
		if err := write("record.json", recordJSON); err != nil {
			return Result{}, err
		}
	}
	// Written in a fixed order, so two builds of one tree write the same files
	// in the same sequence and the reported list is a function of the record.
	routes := make([]string, 0, len(pages))
	for route := range pages {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	for _, route := range routes {
		if err := write(route, []byte(pages[route])); err != nil {
			return Result{}, err
		}
	}
	res.Pages = len(pages)
	// A project site's static files are the binary's own: nothing is read
	// from the repository.
	statics, readStatic := copiedSources, func(src string) ([]byte, error) {
		return fsutil.ReadGuardedInRoot(srcRoot, src, maxAssetBytes)
	}
	if manifest.Project() {
		statics, readStatic = projectCopies, func(src string) ([]byte, error) {
			return setupSources.ReadFile("setupsrc/" + src)
		}
	}
	// A composed site narrowed to its documentation ships none of the
	// record's surface: not the chart's script, which only a record page
	// loads, and not a header block for a record path it serves nothing at.
	// The project route's copies are its own and keep the script.
	narrowed := manifest.recordElsewhere() != "" && !manifest.Project()
	for _, cp := range statics {
		if narrowed && cp.dst == recordScriptOutRel {
			continue
		}
		forwards := cp.dst == redirectsOutRel && manifest.recordForwardTo() != ""
		data, err := readStatic(cp.src)
		if err != nil {
			// A repository with no redirect map of its own still serves the
			// record's forwards when it asks for them.
			if os.IsNotExist(err) && !forwards {
				continue
			}
			if !os.IsNotExist(err) {
				return Result{}, err
			}
		}
		if forwards {
			data = withRecordForwards(data, manifest.recordForwardTo())
		}
		if narrowed && cp.dst == headersOutRel {
			data = withoutRecordHeaders(data)
		}
		if err := write(cp.dst, data); err != nil {
			return Result{}, err
		}
	}
	// The installer. A repository that commits no template serves no /install.sh
	// — the same graceful absence every other copied source has. A project
	// site serves none: the template is a site source.
	switch tmpl, err := fsutil.ReadGuardedInRoot(srcRoot, installTemplateRelPath, maxAssetBytes); {
	case manifest.Project():
	case err == nil:
		if err := write(installScriptName, renderInstallScript(tmpl, stamp)); err != nil {
			return Result{}, err
		}
	case os.IsNotExist(err):
	default:
		return Result{}, err
	}
	for _, pair := range c.assets.Copies() {
		data, err := fsutil.ReadGuardedInRoot(srcRoot, pair[0], maxAssetBytes)
		if err != nil {
			return Result{}, err
		}
		if err := write(path.Clean(pair[1]), data); err != nil {
			return Result{}, err
		}
	}
	sort.Strings(res.Files)
	return res, nil
}

// withRecordForwards is the redirect map with the record's forwards to addr
// (RecordElsewhere.Forward), or the map unchanged when addr is empty: each of
// the record's addresses answers with a 301 to the same path there, and the
// host carries the query string over by itself.
//
// The host applies a static rule only ahead of every rule with a splat, so
// the two static forwards go before the committed map and the one splat after
// it. A committed rule for one of the same paths is below a static forward
// and never fires, which is the forward's point.
func withRecordForwards(committed []byte, addr string) []byte {
	if addr == "" {
		return committed
	}
	var b strings.Builder
	b.WriteString(recordForwardsHead(addr))
	b.Write(committed)
	if len(committed) > 0 && committed[len(committed)-1] != '\n' {
		b.WriteString("\n")
	}
	b.WriteString("\n# The record's pages, after every static rule.\n")
	b.WriteString("/record/* " + addr + "record/:splat 301\n")
	return []byte(b.String())
}

// recordForwardsHead is what withRecordForwards writes above the committed
// map for addr. The link-target gate strips its lines back off a rule's line
// in the built map, so a finding names the line the rule has in the committed
// file it tells the reader to fix.
func recordForwardsHead(addr string) string {
	return "# The record is built at " + addr + " (record.elsewhere in " + ManifestRelPath + "),\n" +
		"# so `abcd site build` forwards its addresses there.\n" +
		"/record " + addr + "record 301\n" +
		"/record.json " + addr + "record.json 301\n\n"
}

// The copied files a narrowed composed site treats as the record's: the
// header map it filters, and the chart's script it does not copy.
const (
	headersOutRel      = "_headers"
	recordScriptOutRel = "record.js"
)

// withoutRecordHeaders is the header map less every block for a record path
// (/record, anything under /record/, /record.json and /record.js), for a site
// narrowed to its documentation (RecordElsewhere.Narrow). The map is read in
// paragraphs, blank-line separated, so a block's own comment goes with it: a
// paragraph that held a record block and is left with no path at all is
// dropped whole. Every other paragraph is kept byte for byte, the file's
// opening comment included. As the host reads the map, an indented line
// belongs to the path above it whatever comes between, so a record block
// runs to the next path line, across blank lines and column-0 comments, and
// every indented line in it goes, an indented comment included; a paragraph
// left holding only such lines is dropped whole, as one holding the block's
// path is. A CRLF map is read as LF, and the map keeps its final newline when
// its last paragraph was a record block's.
func withoutRecordHeaders(committed []byte) []byte {
	text := strings.ReplaceAll(string(committed), "\r\n", "\n")
	var kept []string
	inRecord := false
	for _, para := range strings.Split(text, "\n\n") {
		var lines []string
		paths, dropped := 0, 0
		for _, line := range strings.Split(para, "\n") {
			trimmed := strings.TrimSpace(line)
			indented := trimmed != "" && (line[0] == ' ' || line[0] == '\t')
			switch {
			case trimmed == "" || (!indented && strings.HasPrefix(trimmed, "#")):
			case !indented:
				inRecord = isRecordPath(trimmed)
				if inRecord {
					dropped++
					continue
				}
				paths++
			case inRecord:
				dropped++
				continue
			}
			lines = append(lines, line)
		}
		if dropped > 0 && paths == 0 {
			continue
		}
		kept = append(kept, strings.Join(lines, "\n"))
	}
	out := strings.Join(kept, "\n\n")
	if strings.HasSuffix(text, "\n") && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return []byte(out)
}

// isRecordPath reports whether a header block's path is one of the record's.
func isRecordPath(p string) bool {
	return p == "/record" || strings.HasPrefix(p, "/record/") || p == "/record.json" || p == "/record.js"
}

// isPreOne reports whether a version's major component is 0 — the rule the Beta
// badge renders on, so no copy changes at v1.
func isPreOne(version string) bool {
	if version == "" {
		return false
	}
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	return major == "0"
}

// Status is the read-only board the bare verb renders: what the repository has
// declared, and what the last build left behind.
type Status struct {
	Manifest  bool   `json:"manifest"`
	UIStrings bool   `json:"ui_strings"`
	UIPath    string `json:"ui_strings_path,omitempty"`
	Baseline  bool   `json:"baseline"`
	BaselineN int    `json:"baseline_entries"`
	// BaselinePath is the ratchet the board actually read: the manifest's
	// declaration where it makes one, the default otherwise.
	BaselinePath string `json:"baseline_path"`
	OutDir       string `json:"out_dir"`
	OutExists    bool   `json:"out_exists"`
	OutFiles     int    `json:"out_files"`
	// OutRefused is why the board did not look inside the output directory:
	// the same gate the build applies, reported rather than raised, because a
	// board that exits non-zero answers the question by refusing to answer it.
	OutRefused string `json:"out_refused,omitempty"`
	Chapters   int    `json:"chapters"`
	// Project says the file holds a project site's settings: no chapters and
	// no ui.json, every page built from what abcd writes (project.go).
	Project    bool `json:"project"`
	IssueLedge bool `json:"issue_ledger"`
	// Decisions says the decision records are published as the decision log
	// page and a page per record (RecordOpts.Decisions), the working tier's
	// other publication switch beside the issue ledger's.
	Decisions bool   `json:"decisions"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
}

// Describe reads the site's declared state without writing anything.
func Describe(repoRoot, outDir string) (Status, error) {
	if outDir == "" {
		outDir = DefaultOutDir
	}
	st := Status{OutDir: fsutil.RepoRelativePath(repoRoot, outDir), Commit: HeadCommit(repoRoot), BaselinePath: BaselineRelPath}
	baselineRel := ""
	m, err := LoadManifest(repoRoot)
	switch {
	case err == nil:
		st.Manifest = true
		st.Project = m.Project()
		st.Chapters = len(m.Home.Chapters)
		st.IssueLedge = m.Record.IssueLedger
		st.Decisions = m.Record.Decisions
		st.UIPath = m.UIStrings
		if root, rerr := os.OpenRoot(repoRoot); rerr == nil {
			if _, serr := root.Stat(m.UIStrings); serr == nil && !m.Project() {
				st.UIStrings = true
			}
			root.Close()
		}
		if baselineRel = m.Checks.UnresolvedReferenceBaseline; baselineRel != "" {
			st.BaselinePath = baselineRel
		}
	case os.IsNotExist(err):
	default:
		return Status{}, err
	}
	// The board reports the path it ACTUALLY read, so a reader can tell the
	// declared ratchet from the default one without opening the manifest.
	//
	// A baseline that is declared but missing, or present but unreadable, is
	// REPORTED here rather than raised. This verb is the read-only board, and a
	// broken baseline is precisely the kind of thing somebody runs it to
	// discover — a board that exits non-zero instead of saying "absent" answers
	// the question by refusing to answer it. `build` still refuses, because a
	// health count measured against nothing would be published as if it meant
	// something.
	b, ok, err := LoadBaseline(repoRoot, baselineRel)
	if err != nil {
		ok, b = false, Baseline{}
	}
	st.Baseline, st.BaselineN = ok, len(b.UnresolvedReferences)

	releases, _, err := changelog.DatedReleases(repoRoot)
	if err != nil {
		return Status{}, err
	}
	if len(releases) > 0 {
		st.Version = releases[0].Version
	}

	abs := outDir
	if !filepath.IsAbs(abs) {
		abs = joinRepo(repoRoot, outDir)
	}
	gated, gerr := resolveOutDir(repoRoot, abs)
	if gerr != nil {
		// Redacted at the source, so the text board and --json agree on this
		// field: OutRefused never carries an absolute developer-identity path
		// (iss-81); OutDir reaches the same end through fsutil.RepoRelativePath.
		st.OutRefused = fsutil.RedactHome(fsutil.RedactRoot(gerr.Error(), repoRoot, "."))
		return st, nil
	}
	entries, err := os.ReadDir(gated)
	if err == nil {
		st.OutExists = true
		st.OutFiles = len(entries)
	}
	return st, nil
}

// writeDurable is the write the marker takes, a seam for the test that holds it
// to the marker alone.
var writeDurable = fsutil.WriteFileAtomicInRoot
