package site

// The composition manifest, `.abcd/site.json`.
//
// The manifest names WHERE every block of the site comes from and carries no
// prose of its own (adr-47 decision 2). It is decoded with unknown fields
// REFUSED, at every depth: a key the binary does not read is a composition
// instruction somebody wrote and the build silently ignored, which is the exact
// failure mode a manifest exists to prevent. The same strictness is what makes
// the file a contract rather than a suggestion.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// ManifestRelPath is the committed composition manifest.
const ManifestRelPath = ".abcd/site.json"

// maxManifestBytes bounds the manifest read. It is configuration, not content.
const maxManifestBytes = 256 * 1024

// pageRootPrefixes are the only directories a composed page may come from, the
// same closed set assetRootPrefix is for pictures and for the same reason: the
// build INLINES what it reads here into `index.html`, so a page path that is
// merely a valid repo-relative path reaches `.git/config` (a credential-bearing
// remote URL, and on a CI runner the checkout token in an `http.…extraheader`
// line), `.env`, and the gitignored `.abcd/.work.local/` tier — and publishes
// whichever it names. `docs/` is the documentation the landing page is composed
// from; `site-src/` is the site's own static input. Nothing else is prose the
// site was built to render (iss-2609081940475662).
var pageRootPrefixes = []string{"docs/", "site-src/"}

// quoteSource is the closed set of files ONE quote-type manifest path field may
// name — the fields that select a SPAN of a file rather than inlining the whole
// of it.
//
// They used to pass the relative-path check and then only refuseGitDir, which is
// the denylist refusePageSource was closed against for a reason that applies
// here unchanged: `.git` and `.env` are the destinations somebody thought of,
// and the gitignored `.abcd/.work.local/` tier, the private record and every
// file a future contributor adds are the ones nobody did. A heading-selected
// span is published as verbatim as a whole page, and policyQuote renders the
// ENTIRE matched section whenever `part` is anything but first-bullet — so a
// manifest naming a local scratch file with a matching heading published that
// file to the public site (iss-2609090951279243).
//
// Each field gets its OWN set rather than the page roots, because each reads a
// different kind of file, and the reason a set is wider (or narrower) than the
// page roots is stated on it below.
type quoteSource struct {
	// under admits any path beneath one of these directory prefixes. Each entry
	// ends in "/", so `docs/` never admits `docsy/`.
	under []string
	// directlyIn admits a file sitting DIRECTLY in one of these directories and
	// nothing in a subdirectory of one, which is how a set reaches a directory
	// whose subtree it must not reach.
	directlyIn []string
	// rootMarkdown admits a markdown file at the repository root itself.
	rootMarkdown bool
	// markdownIn admits a markdown file sitting DIRECTLY in one of these
	// directories, and no other file there.
	markdownIn []string
	// what says, in the refusal, what the field is for — the reader's next move
	// is an edit to this key, and the reason it is fenced is the useful half.
	what string
}

var (
	// identity.file is a heading extract, and the canonical identity block lives
	// in the durable design record rather than in the documentation — so the set
	// adds `.abcd/development/`, the committed record tier that is present in
	// every checkout. It reaches neither `.abcd/work/` nor the gitignored
	// `.abcd/.work.local/` tier.
	identitySource = quoteSource{
		under: []string{"docs/", "site-src/", ".abcd/development/"},
		what:  "the hero quotes a heading span of it, and a span is published as verbatim as a page",
	}
	// ui_strings is the site's OWN input rather than repository prose, so its
	// set is NARROWER than the page roots: the documentation declares no
	// interface strings.
	uiStringsSource = quoteSource{
		under: []string{"site-src/"},
		what:  "it declares the interface strings the site renders",
	}
	// docs.index and docs.cli name documentation PAGES, so their set is narrower
	// than the page roots too — the site's own source holds no documentation.
	docsRefSource = quoteSource{
		under: []string{"docs/"},
		what:  "it names a documentation page the site links",
	}
	// record_pages.contributors.policy.file: the contribution policy is a
	// community-health file, which the forge reads from the repository ROOT or
	// from `.github/`, and neither is a page root, so the set adds a markdown
	// file directly in either. Both hold committed, forge-published prose and no
	// gitignored tier; `.env`, `.git/config` and the forge configuration beside
	// the markdown in `.github/` are not markdown and stay refused.
	policySource = quoteSource{
		under:        []string{"docs/", "site-src/"},
		rootMarkdown: true,
		markdownIn:   []string{".github/"},
		what:         "the contributors page publishes the section it selects, verbatim",
	}
	// checks.unresolved_reference_baseline is CONFIGURATION rather than prose:
	// it is decoded against a fixed schema with unknown fields refused, and only
	// the LENGTH of its list reaches the site. It sits beside the manifest, so
	// it is held to the manifest's own directory and no deeper — which closes
	// the `.abcd/.work.local/` tier a bare `.abcd/` prefix would leave open,
	// while still letting a repository name a baseline it has yet to write.
	baselineSource = quoteSource{
		directlyIn: []string{".abcd/"},
		what:       "it is the ratchet the reference check measures against",
	}
)

// admits reports whether p is in the set.
func (q quoteSource) admits(p string) bool {
	for _, prefix := range q.under {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	for _, dir := range q.directlyIn {
		if rest, ok := strings.CutPrefix(p, dir); ok && rest != "" && !strings.Contains(rest, "/") {
			return true
		}
	}
	isMarkdown := strings.HasSuffix(strings.ToLower(p), ".md")
	if q.rootMarkdown && !strings.Contains(p, "/") && isMarkdown {
		return true
	}
	for _, dir := range q.markdownIn {
		if rest, ok := strings.CutPrefix(p, dir); ok && isMarkdown && !strings.Contains(rest, "/") {
			return true
		}
	}
	return false
}

// describe names the set, so a refusal says where the file may live instead.
func (q quoteSource) describe() string {
	var parts []string
	parts = append(parts, q.under...)
	for _, dir := range q.directlyIn {
		parts = append(parts, dir+" itself")
	}
	if q.rootMarkdown {
		parts = append(parts, "a markdown file at the repository root")
	}
	for _, dir := range q.markdownIn {
		parts = append(parts, "a markdown file directly in "+dir)
	}
	return strings.Join(parts, " or ")
}

// ErrManifestInvalid is returned for a manifest the build cannot act on.
var ErrManifestInvalid = errors.New("site: manifest is invalid")

// The layouts the composer implements. A manifest naming any other layout is
// refused at load rather than at render, so the failure names the manifest.
const (
	LayoutCardsFromH2  = "cards-from-h2"
	LayoutLeadInCards  = "lead-in-cards"
	LayoutProse        = "prose"
	LayoutInstall      = "install"
	figureFirstImage   = "first-image"
	featureShippedPR   = "shipped-intent-press-release"
	featurePickNewest  = "newest-with-audit-MET"
	featurePartPR      = "press-release"
	featurePartFirstAC = "first-acceptance-criterion"
	// iconsBeforeLeadIn is the one icon rule the composer implements: an image
	// on its own line before a bold lead-in paragraph is that card's icon.
	iconsBeforeLeadIn = "image-before-lead-in"
	// tabsArrangement is the one tab arrangement the composer implements. The
	// value is a description rather than an enum, and it is compared exactly for
	// that reason: a manifest describing a DIFFERENT arrangement is asking for
	// something this build cannot do, and the honest answer is to say so rather
	// than to render the only arrangement there is and let the description rot.
	tabsArrangement = "left-h2s, then lead-h3s and remaining-h2s as a labelled group"
	// changelogFile is the release record the build reads. A manifest naming a
	// different `release.from` is pointing the site at a source nothing consults.
	changelogFile = "CHANGELOG.md"
)

// Manifest is `.abcd/site.json`.
//
// Every field here is either CONSUMED by this build or DEFERRED to a named
// later slice — and a deferred field is still validated, so a typo in it fails
// today rather than in three slices' time. Nothing is parsed and quietly
// dropped: a key the binary reads but never acts on is indistinguishable, to
// the person who wrote it, from a key that works.
type Manifest struct {
	SchemaVersion int `json:"schema_version"`
	// Mode says which route the file declares. Absent, it is a composition:
	// every block below names where the site's text comes from. ModeProject
	// makes it a project site's SETTINGS (itd-2610091010348892, the product
	// thinker's ruling of 2026-10-15): the hosting block and the switch, and
	// no composition at all, because a project site renders only what abcd
	// already writes to the repository (project.go). validate refuses every
	// composition key in a settings file, so the two shapes never mix.
	Mode string `json:"mode,omitempty"`
	// Purpose documents this file for the humans who edit it. It is the one
	// field with nothing to consume it, by design: it is never rendered, and
	// the single-source rule would forbid rendering it if it were.
	Purpose   string     `json:"purpose"`
	Identity  BlockRef   `json:"identity"`
	UIStrings string     `json:"ui_strings"`
	Home      Home       `json:"home"`
	Record    RecordOpts `json:"record"`
	// Docs names the documentation pages the site's docs surface renders.
	// A docs.index says the site serves a /docs/ tree, so the header links it
	// and a link to a docs page reaches its route; without one both go
	// (iss-2609260928152365). The rest of the block is DEFERRED to the
	// docs-surface slice and validated here as paths.
	Docs DocsRefs `json:"docs"`
	// RecordPages carries the record explorer's selectors.
	// DEFERRED: consumed by spc-38's pages half; validated here as paths.
	RecordPages RecordPages `json:"record_pages"`
	// Checks declares which gates this repo arms.
	// DEFERRED: consumed by `abcd lint site` (spc-37, spc-38). The build
	// MEASURES the unresolved references and publishes the count; the ratchet
	// that refuses a larger one is that verb's.
	Checks ManifestGate `json:"checks"`
	// Pages switches pages of the closed page set off (itd-2609061543533170).
	// Absent, every page renders; the set is the same for every repository and
	// a switch can only take a page away, never add one.
	Pages PageSwitches `json:"pages"`
	// Hosting names where `abcd site setup` puts the rendered site. Absent,
	// setup derives it; the build never reads it.
	Hosting *Hosting `json:"hosting,omitempty"`
}

// BlockRef selects a span of a file by heading.
type BlockRef struct {
	File    string `json:"file"`
	Heading string `json:"heading"`
}

// Home is the landing page's composition.
type Home struct {
	Hero     Hero      `json:"hero"`
	Chapters []Chapter `json:"chapters"`
}

// Hero names the page the headline, lede and figure come from.
type Hero struct {
	Page   string `json:"page"`
	Figure string `json:"figure"`
}

// Chapter is one lettered section of the landing page.
type Chapter struct {
	Letter  string   `json:"letter"`
	Page    string   `json:"page"`
	Layout  string   `json:"layout"`
	Feature *Feature `json:"feature,omitempty"`
	// Icons declares how a card gets its picture: an image on its own line
	// before a bold lead-in paragraph is that card's icon.
	Icons string `json:"icons,omitempty"`
	// TablePortraits names the chapter whose sections supply the portraits that
	// sit above this chapter's table column labels.
	TablePortraits string  `json:"table_portraits,omitempty"`
	Figure         *Figure `json:"figure,omitempty"`
	Lead           string  `json:"lead,omitempty"`
	// Release names where the chapter's release links read from. The build reads
	// `from` (the changelog) and links the released asset names, which the
	// committed install-surface agreement test holds to `assets`.
	Release *Release `json:"release,omitempty"`
	After   string   `json:"after,omitempty"`
	// Tabs describes the arrangement the install layout builds.
	Tabs string   `json:"tabs,omitempty"`
	Left []string `json:"left,omitempty"`
}

// Feature declares the quoted record block a chapter closes with.
type Feature struct {
	Kind  string   `json:"kind"`
	Pick  string   `json:"pick"`
	Parts []string `json:"parts"`
}

// Figure declares a chapter's lifted illustration.
type Figure struct {
	Kind string `json:"kind"`
	// LabelsFromPage asks that every label in the figure be a phrase on the page
	// it illustrates, so a diagram cannot drift from the prose beside it.
	// CONSUMED by `abcd lint site`'s loop-figure gate (spc-37, ported from the
	// script's closing check). Validated here too — it is meaningless without a
	// figure to check — so a manifest that asks for it and names no figure is
	// refused at load rather than at render.
	LabelsFromPage bool `json:"labels-from-page,omitempty"`
}

// Release names where the install chapter reads version and asset names from.
type Release struct {
	From   string `json:"from"`
	Assets string `json:"assets"`
}

// RecordOpts carries the working-tier publication opt-ins (adr-32, itd-140).
// Each store it names sits in the working tier, so publishing it is the
// repository's choice, and without the switch the store is not in the export at
// all rather than merely hidden by the pages.
type RecordOpts struct {
	IssueLedger bool `json:"issue_ledger"`
	// Decisions publishes the decision records, `.abcd/work/decisions/`, as the
	// decision log page and a page per record (itd-2609151138388536).
	Decisions bool `json:"decisions"`
	// Elsewhere says the record is built and served at another address,
	// for a composed site whose own deploy narrows to its documentation
	// (spc-2610142146250176 step 3). Absent, the record is this site's own.
	Elsewhere *RecordElsewhere `json:"elsewhere,omitempty"`
}

// RecordElsewhere is where a composed site's record is built instead, and
// the two cut-over switches (spc-2610142146250176 step 4). Each is off until
// the person turns it on, one committed change apiece, so declaring the
// address changes nothing the site serves:
//
//   - Forward answers each of the record's addresses here (/record, /record/
//     and every page below it, /record.json) with a 301 to the same path at
//     Address, by rules the build adds to the redirect map it copies from
//     site-src/redirects. The host keeps the query string itself.
//   - Narrow builds none of the record's pages, no record.json and no
//     record.js, drops the record's blocks from `_headers`, and points
//     every link the site draws into the record at Address. The contributors
//     and references pages stay: the project route builds neither
//     (dcn-2611201438402486). The record's other keys stay as they are, read
//     by nothing while it is on, so turning it off again restores the record
//     unchanged.
type RecordElsewhere struct {
	// Address is an https directory URL: the project route's GitHub Pages
	// address, for abcd's own site.
	Address string `json:"address"`
	Forward bool   `json:"forward"`
	Narrow  bool   `json:"narrow"`
}

// recordElsewhere is the record's address where the site narrows to its
// documentation, and empty where it builds its own record.
func (m Manifest) recordElsewhere() string {
	if e := m.Record.Elsewhere; e != nil && e.Narrow {
		return e.Address
	}
	return ""
}

// recordForwardTo is the address the record's paths forward to, and empty
// where they do not.
func (m Manifest) recordForwardTo() string {
	if e := m.Record.Elsewhere; e != nil && e.Forward {
		return e.Address
	}
	return ""
}

// validate refuses an address the host cannot forward to, or the build
// cannot link: an https URL with a host, naming a directory, with nothing
// a path cannot carry.
func (e *RecordElsewhere) validate(bad func(string, ...any) error) error {
	if e == nil {
		return nil
	}
	u, err := url.Parse(e.Address)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(e.Address, "?") || strings.HasSuffix(e.Address, "#") ||
		!strings.HasSuffix(u.Path, "/") || strings.ContainsAny(e.Address, " \t\n") {
		return bad("record.elsewhere.address %q is not an https directory URL (https://host/path/, ending in a slash, with no query or fragment)", e.Address)
	}
	return nil
}

// DocsRefs names the documentation pages the site links its docs surface to.
type DocsRefs struct {
	Index string `json:"index"`
	CLI   string `json:"cli"`
}

// RecordPages carries the explorer pages' selectors.
type RecordPages struct {
	Contributors Contributors `json:"contributors"`
}

// Contributors names the attribution policy span the contributors page quotes.
type Contributors struct {
	Policy PolicyRef `json:"policy"`
}

// PolicyRef selects a part of a span of a file by heading.
type PolicyRef struct {
	File    string `json:"file"`
	Heading string `json:"heading"`
	Part    string `json:"part"`
}

// ManifestGate is the check declaration. The gates themselves are a later
// slice; the manifest records which of them this repo arms.
type ManifestGate struct {
	EveryTextNodeHasSource        bool   `json:"every_text_node_has_source"`
	DocsLintOnRenderedText        bool   `json:"docs_lint_on_rendered_text"`
	CommandSnippetsPinnedToCLIRef bool   `json:"command_snippets_pinned_to_cli_reference"`
	UnresolvedReferenceBaseline   string `json:"unresolved_reference_baseline"`
}

// LoadManifest reads and validates the composition manifest at repoRoot.
func LoadManifest(repoRoot string) (Manifest, error) {
	return loadManifestAt(repoRoot, ManifestRelPath)
}

// loadManifestAt reads and validates the composition or settings file at rel.
func loadManifestAt(repoRoot, rel string) (Manifest, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Manifest{}, err
	}
	defer root.Close()
	data, err := fsutil.ReadGuardedInRoot(root, rel, maxManifestBytes)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("%w: %s: %v", ErrManifestInvalid, rel, err)
	}
	if err := jsonstrict.NoTrailing(dec); err != nil {
		return Manifest{}, fmt.Errorf("%w: %s: %v", ErrManifestInvalid, rel, err)
	}
	if err := m.validateAt(rel); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// validate refuses a manifest the composer cannot act on. Every refusal names
// the key, because the reader's next move is an edit to this file.
func (m Manifest) validate() error { return m.validateAt(ManifestRelPath) }

// validateAt is validate for the file at rel, which each refusal names.
func (m Manifest) validateAt(rel string) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s: %s", ErrManifestInvalid, rel, fmt.Sprintf(format, args...))
	}
	if m.SchemaVersion != 1 {
		return bad("schema_version is %d, want 1", m.SchemaVersion)
	}
	switch m.Mode {
	case "":
	case ModeProject:
		return m.validateProject(bad)
	default:
		return bad("mode %q is not a route abcd builds (omit it for a composition, or %q for a project site's settings)", m.Mode, ModeProject)
	}
	if m.Identity.File == "" || m.Identity.Heading == "" {
		return bad("identity.file and identity.heading are both required — the hero renders from the Identity block")
	}
	if !fsutil.ValidRelPath(m.Identity.File) {
		return bad("identity.file %q is not a repo-relative path", m.Identity.File)
	}
	// identity.file is a heading extract rather than a whole-file page source,
	// so it keeps its home in the durable record outside docs/ — but inside a
	// closed set of its own, and a heading extract out of .git/config is still a
	// quote out of .git/config.
	if err := refuseQuoteSource(bad, "identity.file", m.Identity.File, identitySource); err != nil {
		return err
	}
	if m.UIStrings == "" || !fsutil.ValidRelPath(m.UIStrings) {
		return bad("ui_strings %q is not a repo-relative path", m.UIStrings)
	}
	if err := refuseQuoteSource(bad, "ui_strings", m.UIStrings, uiStringsSource); err != nil {
		return err
	}
	if m.Home.Hero.Page == "" || !fsutil.ValidRelPath(m.Home.Hero.Page) {
		return bad("home.hero.page %q is not a repo-relative path", m.Home.Hero.Page)
	}
	if err := refusePageSource(bad, "home.hero.page", m.Home.Hero.Page); err != nil {
		return err
	}
	if m.Home.Hero.Figure != "" && m.Home.Hero.Figure != figureFirstImage {
		return bad("home.hero.figure %q is not a figure rule (want %q)", m.Home.Hero.Figure, figureFirstImage)
	}
	if len(m.Home.Chapters) == 0 {
		return bad("home.chapters is empty — the landing page is composed of chapters")
	}
	letters := map[string]bool{}
	for i, ch := range m.Home.Chapters {
		where := fmt.Sprintf("home.chapters[%d]", i)
		if ch.Letter == "" {
			return bad("%s.letter is empty", where)
		}
		if letters[ch.Letter] {
			return bad("%s.letter %q is used twice — a chapter's letter is its identity", where, ch.Letter)
		}
		letters[ch.Letter] = true
		if !fsutil.ValidRelPath(ch.Page) {
			return bad("%s.page %q is not a repo-relative path", where, ch.Page)
		}
		if err := refusePageSource(bad, where+".page", ch.Page); err != nil {
			return err
		}
		switch ch.Layout {
		case LayoutCardsFromH2, LayoutLeadInCards, LayoutProse, LayoutInstall:
		default:
			return bad("%s.layout %q is not a layout the composer implements (%s)", where, ch.Layout,
				strings.Join([]string{LayoutCardsFromH2, LayoutLeadInCards, LayoutProse, LayoutInstall}, ", "))
		}
		if ch.Layout == LayoutInstall && ch.Lead == "" {
			return bad("%s.lead is required for the install layout — it names the section whose sub-headings become the CLI tabs", where)
		}
		if ch.Feature != nil {
			if ch.Feature.Kind != featureShippedPR {
				return bad("%s.feature.kind %q is not a feature the composer implements (want %q)", where, ch.Feature.Kind, featureShippedPR)
			}
			if ch.Feature.Pick != featurePickNewest {
				return bad("%s.feature.pick %q is not a pick rule the composer implements (want %q)", where, ch.Feature.Pick, featurePickNewest)
			}
			for _, p := range ch.Feature.Parts {
				if p != featurePartPR && p != featurePartFirstAC {
					return bad("%s.feature.parts names %q, which is not a quotable part (%s, %s)", where, p, featurePartPR, featurePartFirstAC)
				}
			}
		}
		if ch.Figure != nil {
			if ch.Figure.Kind != figureFirstImage {
				return bad("%s.figure.kind %q is not a figure rule (want %q)", where, ch.Figure.Kind, figureFirstImage)
			}
			// Only the prose layout lifts a figure out of its page. A figure
			// declared on any other layout is read and then dropped, which is the
			// failure this validation exists to prevent — including the deferred
			// `labels-from-page`, which would be asking `lint site` to compare a
			// diagram nothing renders.
			if ch.Layout != LayoutProse {
				return bad("%s.figure is declared on the %q layout, which lifts no figure (only %q does)",
					where, ch.Layout, LayoutProse)
			}
		}
		if ch.Icons != "" && ch.Icons != iconsBeforeLeadIn {
			return bad("%s.icons %q is not an icon rule the composer implements (want %q)", where, ch.Icons, iconsBeforeLeadIn)
		}
		if ch.Tabs != "" && ch.Tabs != tabsArrangement {
			return bad("%s.tabs describes %q, but the composer builds one arrangement: %q", where, ch.Tabs, tabsArrangement)
		}
		if ch.Release != nil {
			if ch.Release.From != changelogFile {
				return bad("%s.release.from is %q, but the build reads releases from %q", where, ch.Release.From, changelogFile)
			}
			if ch.Release.Assets == "" {
				return bad("%s.release.assets is empty; it names the workflow whose published asset names the page links", where)
			}
		}
	}
	if err := m.validateDeferred(bad); err != nil {
		return err
	}
	if err := m.Pages.validate(bad); err != nil {
		return err
	}
	if err := m.Record.Elsewhere.validate(bad); err != nil {
		return err
	}
	return m.Hosting.validate(bad)
}

// validateDeferred checks the keys this build does not act on yet.
//
// They are validated anyway, and that is the point of the rule: a manifest key
// nobody reads is indistinguishable, to the person who wrote it, from one that
// works. A path typo in `record_pages` would otherwise sit in the file being
// silently correct for however many slices it takes to reach its consumer, and
// then fail in a change that did not cause it.
func (m Manifest) validateDeferred(bad func(string, ...any) error) error {
	// DEFERRED to the docs-surface slice. Checked in a fixed order, because a
	// manifest with two bad paths must name the same one on every run — an error
	// message that changes between identical builds is a bug report nobody can
	// reproduce.
	for _, f := range []struct{ key, path string }{
		{"docs.index", m.Docs.Index},
		{"docs.cli", m.Docs.CLI},
	} {
		if f.path == "" {
			continue
		}
		if !fsutil.ValidRelPath(f.path) {
			return bad("%s %q is not a repo-relative path", f.key, f.path)
		}
		if err := refuseQuoteSource(bad, f.key, f.path, docsRefSource); err != nil {
			return err
		}
	}
	// DEFERRED to spc-38's pages half (the contributors page).
	policy := m.RecordPages.Contributors.Policy
	if policy.File != "" {
		if !fsutil.ValidRelPath(policy.File) {
			return bad("record_pages.contributors.policy.file %q is not a repo-relative path", policy.File)
		}
		// A quote, not a whole-file page source, so the attribution policy stays
		// quotable from a contribution guide at the repository root or in
		// .github/ — but from
		// nowhere the page roots and that root allowance do not cover. This is
		// the field with the widest blast radius: policyQuote publishes the
		// whole matched section whenever `part` is not first-bullet.
		if err := refuseQuoteSource(bad, "record_pages.contributors.policy.file", policy.File, policySource); err != nil {
			return err
		}
		if policy.Heading == "" {
			return bad("record_pages.contributors.policy.heading is empty; the page quotes a span selected by heading")
		}
	}
	// DEFERRED to `abcd lint site`.
	if b := m.Checks.UnresolvedReferenceBaseline; b != "" {
		if !fsutil.ValidRelPath(b) {
			return bad("checks.unresolved_reference_baseline %q is not a repo-relative path", b)
		}
		if err := refuseQuoteSource(bad, "checks.unresolved_reference_baseline", b, baselineSource); err != nil {
			return err
		}
	}
	return nil
}

// refuseGitDir refuses a manifest path that names the git directory. EVERY path
// field passes it, deferred ones included: each names a file the build reads and
// renders some span of, and fsutil.ValidRelPath accepts ".git/config" because it
// is a clean, relative, in-root path. The refusal is fsutil.InsideGitDir, shared
// with the positioning registry's identical gate (iss-150) so the two cannot
// drift — a case-fold or a segment rule fixed in one is fixed in both.
func refuseGitDir(bad func(string, ...any) error, key, p string) error {
	if fsutil.InsideGitDir(p) {
		return bad("%s %q is inside .git, which is not a composition source", key, p)
	}
	return nil
}

// refuseQuoteSource is the gate on the QUOTE-type path fields: every path the
// build reads to select a span of, held to the closed set declared for that
// field. The .git refusal runs first so the shared, case-folding message names
// that destination for what it is rather than reporting it as merely out of set.
func refuseQuoteSource(bad func(string, ...any) error, key, p string, q quoteSource) error {
	if err := refuseGitDir(bad, key, p); err != nil {
		return err
	}
	if q.admits(p) {
		return nil
	}
	return bad("%s %q is outside %s — %s", key, p, q.describe(), q.what)
}

// refusePageSource is the gate on the two WHOLE-FILE page sources —
// home.hero.page and home.chapters[].page. loadPage composes everything the
// named file holds into `index.html`, so the selection is closed to the page
// roots rather than merely denied the worst known destination: a denylist of
// .git and .env leaves the gitignored local tier, the private record, and every
// file a future contributor adds still reachable.
func refusePageSource(bad func(string, ...any) error, key, p string) error {
	if err := refuseGitDir(bad, key, p); err != nil {
		return err
	}
	for _, prefix := range pageRootPrefixes {
		if strings.HasPrefix(p, prefix) {
			return nil
		}
	}
	return bad("%s %q is outside %s — a composed page is inlined whole into the published site, so it comes from the documentation or the site's own source",
		key, p, strings.Join(pageRootPrefixes, " or "))
}

// FeatureWants reports whether a chapter's feature block quotes the named part.
func (f *Feature) FeatureWants(part string) bool {
	if f == nil {
		return false
	}
	for _, p := range f.Parts {
		if p == part {
			return true
		}
	}
	return false
}
