package site

// `abcd site setup` (itd-2609061543533170, spc-2609212141407459 scope 1): one
// verb that takes a managed repository's site from the checkout to a live
// address.
//
// It works in three stages, in this order, and each stage's outcome is
// reported whether or not the next one runs:
//
//  1. THE REPOSITORY. The composition (.abcd/site.json, derived from the
//     identity block and the documentation), the site's static inputs under
//     site-src/, the render-on-release-then-deploy workflow, and the
//     provider's host configuration. Written through the launch scaffold's
//     writer, so a file already current is not rewritten, a file the
//     repository owns once it exists (the composition and the static inputs)
//     is kept, and machinery that drifted refuses the whole stage — with
//     nothing written and no remote change attempted — unless it is confirmed.
//     A provider that publishes a project site (github-pages) writes only the
//     site's settings, holding the switch, and the workflow: no composition
//     and no site sources, because a project site renders only what abcd
//     already writes (project.go). One with nothing to render is refused.
//  2. THE FORGE. The two deployment environments the workflow runs in,
//     restricted to the default branch, created or corrected
//     through the forge's API as the person who invoked the verb (adr-44: a
//     remote write only through a dedicated verb, invoked AND confirmed).
//  3. THE HOST. With a hosting credential on this machine, the provider
//     adapter creates the host, routes the domain to it and reports the live
//     address, again only after a confirmation that names the changes.
//     Without one, the stage stops and says exactly what remains.
//
// What never happens: a secret's value is read or written anywhere (the
// forge's environment secrets are the person's step, printed as the exact
// command), the credential is written into the repository or the report, or a
// file outside the list above is touched.

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"

	"github.com/intentdriven/abcd/internal/adapter/hosting"
	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/launch/scaffold"
	"github.com/intentdriven/abcd/internal/core/positioning"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

//go:embed setupsrc/ui.json setupsrc/site.css setupsrc/site.js setupsrc/record.js setupsrc/headers setupsrc/site.yml.tmpl
var setupSources embed.FS

// seedNames are the static inputs a managed repository is seeded with under
// site-src/: byte copies of abcd's own (TestTheSeedSourcesAreAbcdsOwn). The
// redirects map is not among them: it is abcd's own URL history.
var seedNames = []string{"ui.json", "site.css", "site.js", "record.js", "headers"}

// SiteWorkflowRelPath is the workflow setup writes.
const SiteWorkflowRelPath = ".github/workflows/site.yml"

// The two deployment environments the workflow runs in.
const (
	EnvRender = "site-render"
	EnvDeploy = "site"
)

// abcdReleaseRepo is where the workflow downloads the abcd binary it renders
// with, and whose release workflow must have signed it.
const abcdReleaseRepo = "intentdriven/abcd"

// Overall statuses.
const (
	// StatusChanged: something was written, locally or remotely.
	StatusChanged = "changed"
	// StatusNoChange: nothing was written, because every file, environment and
	// host was already current or is left to a remaining step (an existing
	// environment setup does not rewrite).
	StatusNoChange = "no_change"
	// StatusDeclined: a confirmation was declined, so a remote write did not
	// happen.
	StatusDeclined = "declined"
	// StatusRefused: a gate or a failure stopped a stage.
	StatusRefused = "refused"
)

// Remote outcome statuses (an environment).
const (
	RemoteCurrent     = "current"
	RemoteWritten     = "written"
	RemoteDeclined    = "declined"
	RemoteRefused     = "refused"
	RemoteUnreachable = "unreachable"
	RemoteNotReached  = "not_reached"
	// RemoteUnrestricted: the environment exists and admits more than the
	// default branch. The forge's environment write replaces an environment's
	// whole protection set (its required reviewers and wait timer with it), so
	// setup never rewrites one that exists: restricting it is a remaining step.
	RemoteUnrestricted = "unrestricted"
)

// Host outcome statuses.
const (
	HostCurrent      = "current"
	HostWritten      = "written"
	HostDeclined     = "declined"
	HostRefused      = "refused"
	HostNoCredential = "no_credential"
	HostNotReached   = "not_reached"
)

// FileRemoved is a file outcome: setup removed the release workflow it added,
// because the project site is switched off.
const FileRemoved scaffold.FileStatus = "removed"

// ErrNotManaged refuses a folder abcd does not manage.
var ErrNotManaged = errors.New("site setup: this is not a repository abcd manages (run `abcd ahoy install` first)")

// Asker confirms a remote write. A nil Asker declines.
type Asker interface {
	Confirm(question string) bool
}

// SetupRequest is one run of the verb.
type SetupRequest struct {
	// RepoRoot is any directory inside the repository.
	RepoRoot string
	// Name and Domain seed the hosting block when the composition has none.
	// Name defaults to the repository's own name.
	Name, Domain string
	// Provider seeds the hosting block's provider when the composition has
	// none; empty is DefaultProvider. A provider with a switch (github-pages)
	// is switched on only by a yes to the question setup asks.
	Provider string
	// Project declares the project route (--project): the run sets up a
	// project site, and in a repository whose composition stands at
	// ManifestRelPath it keeps that site's settings and workflow beside the
	// composition (project.go) rather than touching the composed site.
	Project bool
	// Confirm replaces machinery that drifted from what setup writes.
	Confirm bool
	// Asker confirms each remote write; nil declines them all.
	Asker Asker
	// Unattended says the Asker answers for no one (--yes). It is never put
	// the takeover of a site the host already serves: an unattended run that
	// meets one refuses, naming it, unless ReplaceExisting answered it.
	Unattended bool
	// ReplaceExisting answers the takeover in advance (--replace-existing):
	// setup publishes over a site the host already serves without asking.
	ReplaceExisting bool
	// Forge is the repository's forge; nil resolves GitHub through gh.
	Forge Forge
	// ConfirmTool answers the offer to install a missing gh when Forge is nil
	// (the DQ3 ruling); nil asks no one, so nothing is installed.
	ConfirmTool tools.Confirm
	// Credentials resolves the hosting credential by name; nil is this
	// machine's store.
	Credentials credential.Source
	// Adapter overrides the provider the composition names (tests point it at
	// a fake); nil resolves the composition's provider from the list.
	Adapter hosting.Adapter
	Context context.Context
}

// EnvironmentOutcome is one environment's result.
type EnvironmentOutcome struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Changes []string `json:"changes,omitempty"`
}

// HostOutcome is the host stage's result.
type HostOutcome struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	Domain   string `json:"domain,omitempty"`
	// Credential is the name of the credential the stage resolved, never
	// its value (itd-2609221017023290 criterion 5).
	Credential string   `json:"credential"`
	Status     string   `json:"status"`
	Changes    []string `json:"changes,omitempty"`
	Address    string   `json:"address,omitempty"`
	Detail     string   `json:"detail,omitempty"`
}

// SetupResult is what the verb did, stage by stage, and what remains.
type SetupResult struct {
	Status       string                 `json:"status"`
	Repo         string                 `json:"repo,omitempty"`
	Files        []scaffold.FileOutcome `json:"files"`
	Environments []EnvironmentOutcome   `json:"environments"`
	Host         HostOutcome            `json:"host"`
	// AddedLabels names each interface label setup added to a ui.json the
	// repository already had, LabelsFile (the TG1 ruling). Both are empty when
	// nothing was added.
	AddedLabels []string `json:"added_labels,omitempty"`
	LabelsFile  string   `json:"labels_file,omitempty"`
	// Remaining are the exact steps left for the person, in order.
	Remaining []string `json:"remaining,omitempty"`
	// Notes say what the verb deliberately did not do, and why.
	Notes []string `json:"notes,omitempty"`
}

// Setup runs the verb. It returns an error only for a gate that stops it before
// any stage runs; every later failure is a refused stage in the result.
func Setup(req SetupRequest) (SetupResult, error) {
	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}
	root, err := setupRoot(req.RepoRoot)
	if err != nil {
		return SetupResult{}, err
	}
	det, err := ahoy.Detect(root)
	if err != nil {
		return SetupResult{}, fmt.Errorf("site setup: could not classify this folder: %w", err)
	}
	if rerr := det.RepoIdentity.RootErr(); det.RootSHA == "" && rerr != nil {
		// git not answering is not a folder outside abcd: say which it was,
		// and still set nothing up (iss-2610051434156079).
		return SetupResult{}, fmt.Errorf("site setup: git gave no root commit for this repository, so abcd cannot tell whether it manages it: %w", rerr)
	}
	if det.FolderKind != ahoy.ManagedRepo {
		return SetupResult{}, ErrNotManaged
	}

	manifest, manifestBytes, paths, err := setupComposition(root, req)
	if err != nil {
		return SetupResult{}, err
	}
	if req.Project && !manifest.Project() {
		return SetupResult{}, fmt.Errorf("site setup: --project sets up a project site, and %s declares a composed site on %q; "+
			"name a provider that publishes a project site (--provider github-pages)", paths.settings, manifest.Hosting.Provider)
	}
	hostingBlock := *manifest.Hosting
	adapter := req.Adapter
	if adapter == nil {
		a, ok := adapterNamed(hostingBlock.Provider)
		if !ok {
			return SetupResult{}, fmt.Errorf("site setup: hosting.provider %q is not a provider abcd ships (%s)", hostingBlock.Provider, providerList())
		}
		adapter = a
	}
	s := hosting.Site{Name: hostingBlock.Name, Domain: hostingBlock.Domain}
	forge, forgeNote, offerNote := req.Forge, "", ""
	if forge == nil {
		f, ferr := GitHubForge(root)
		if ferr != nil {
			forgeNote = "the forge is not reachable from this checkout, so the environments were not created: " + ferr.Error()
		} else if offer, ok := ahoy.OfferGH(root, req.ConfirmTool); !ok {
			// gh is missing and was not installed: the forge is unreachable,
			// and the note carries why and the command to run.
			forgeNote = "the forge is not reachable from this checkout, so the environments were not created: " + strings.Join(offer, "\n")
		} else {
			forge = f
			offerNote = strings.Join(offer, "\n")
		}
	}
	if forge != nil {
		s.Repo = forge.Repo()
	} else if repo, rerr := ahoy.GitHubRepo(root); rerr == nil {
		s.Repo = repo
	}
	prof := adapter.Profile(s)
	switchedOff := prof.Switched && manifestBytes == nil && !hostingBlock.On()
	project := manifest.Project()
	// A project site is built from what abcd writes; with nothing written yet
	// it would be an empty page, so it is not switched on. A switched-off site
	// is exempt: setup only offers to take its workflow away.
	if project && !switchedOff {
		ok, err := projectHasContent(root)
		if err != nil {
			return SetupResult{}, fmt.Errorf("site setup: %w", err)
		}
		if !ok {
			return SetupResult{}, ErrProjectEmpty
		}
	}
	// A public-only provider refuses a private repository before anything is
	// asked or written. A switched-off site is exempt: setup only offers to
	// take its workflow away.
	//
	// This reads GET repos/{repo}, and the github-pages adapter's Inspect
	// reads it again, as DefaultBranch does. The repeat is kept: the reads sit
	// on two seams (the Forge here, a hosting.Adapter's own API there), the
	// check here holds for any public-only provider whatever its Inspect does,
	// and passing one response through would add the forge's repository
	// document to the provider seam for a saving of two small reads per run.
	if prof.PublicOnly && !switchedOff {
		if forge == nil {
			return SetupResult{}, fmt.Errorf("site setup: %s publishes public repositories only, and whether this one is public could not be read from the forge", adapter.Name())
		}
		private, perr := forge.Private(ctx)
		if perr != nil {
			return SetupResult{}, fmt.Errorf("site setup: %s publishes public repositories only, and whether %s is public could not be read: %s",
				adapter.Name(), forge.Repo(), firstLine(perr.Error()))
		}
		if private {
			return SetupResult{}, fmt.Errorf("site setup: %s is private, and %s publishes public repositories only for now", forge.Repo(), adapter.Name())
		}
	}
	branch, branchNote := defaultBranch(ctx, root, forge)
	envNames := []string{EnvRender, prof.Environment}

	res := SetupResult{Host: HostOutcome{Provider: adapter.Name(), Name: s.Name, Domain: s.Domain, Status: HostNotReached}}
	if offerNote != "" {
		res.Notes = append(res.Notes, offerNote)
	}
	if branchNote != "" {
		res.Notes = append(res.Notes, branchNote)
	}
	if switchedOff {
		return setupSwitchedOff(root, branch, adapter, s, project, req, res, paths)
	}
	// A provider that acts through the forge is read before anything is asked
	// or written, so a host it would refuse is refused before the repository
	// half is written for an address the site would not be served from.
	_, wferr := os.Lstat(filepath.Join(root, filepath.FromSlash(paths.workflow)))
	noWorkflow := os.IsNotExist(wferr)
	takeover := ""
	if adapter.CredentialName() == "" && forge != nil && s.Repo != "" {
		st, err := readForgeHost(ctx, adapter, s)
		if err != nil {
			return SetupResult{}, fmt.Errorf("site setup: %s", firstLine(err.Error()))
		}
		// A site the host already serves, in a repository setup has not
		// added its workflow to, is someone's: it is published over only
		// after a question naming it.
		if st.Existing != "" && noWorkflow {
			takeover = st.Existing
		}
	}
	// The switch (the PT's 2026-10-14 ruling, "ask at setup"): a new
	// composition naming a provider that publishes only while switched on is
	// written only on a yes, and then with the switch on. A composition that
	// already holds the switch but has no workflow yet (its hosting block
	// added by hand, as setup's own refusal names it) is asked too: the
	// workflow is what publishes, and it is added only on a yes.
	askSwitch := prof.Switched && (manifestBytes != nil || noWorkflow)
	// The takeover is a person's answer and never a scripted one: --yes does
	// not give it (ReplaceExisting does), and a run that only --yes answers
	// refuses before anything is asked or written.
	if takeover != "" && !req.ReplaceExisting {
		if req.Unattended {
			return SetupResult{}, fmt.Errorf("site setup: this repository already publishes a %s site, at %s, and --yes does not answer "+
				"whether to publish over it; re-run at a terminal to be asked, or pass --replace-existing to replace it", adapter.Name(), takeover)
		}
		if !askSwitch && (req.Asker == nil || !req.Asker.Confirm(takeoverQuestion(adapter, takeover, paths))) {
			return declinedBeforeWriting(res, "the existing "+adapter.Name()+" site at "+takeover+" was not published over",
				"re-run `abcd site setup` and answer yes, or pass --replace-existing, to publish over the existing site"), nil
		}
	}
	if askSwitch {
		if req.Asker == nil || !req.Asker.Confirm(switchQuestion(adapter, prof, takeover, manifestBytes == nil, project, paths)) {
			return declinedBeforeWriting(res, "the project site was not switched on",
				"re-run `abcd site setup --provider "+adapter.Name()+"` and answer yes, to switch the project site on"), nil
		}
	}
	if prof.Switched && manifestBytes != nil {
		on := true
		manifest.Hosting.Publish, hostingBlock.Publish = &on, &on
		raw, merr := encodeSetupFile(manifest)
		if merr != nil {
			return SetupResult{}, merr
		}
		manifestBytes = raw
	}

	// Stage 1: the repository.
	planned, err := plannedFiles(root, manifest, manifestBytes, branch, adapter, s, paths)
	if err != nil {
		return SetupResult{}, err
	}
	outcomes, wrote, _, werr := scaffold.WriteFiles(root, planned, req.Confirm)
	res.Files = outcomes
	if werr != nil {
		res.Status = StatusRefused
		if errors.Is(werr, scaffold.ErrScaffoldBlocked) {
			res.Notes = append(res.Notes, "a file setup owns was edited by hand, so nothing was written and no remote change was attempted; "+
				"re-run with --confirm to replace it")
		} else {
			res.Notes = append(res.Notes, "a write failed, so no remote change was attempted: "+scrubRoot(werr, root))
		}
		for _, env := range envNames {
			res.Environments = append(res.Environments, EnvironmentOutcome{Name: env, Status: RemoteNotReached})
		}
		return res, nil
	}
	// The one exception to "a file the repository owns is kept" (the TG1
	// ruling): a ui.json the repository already had gains each declared label
	// it lacks, with its default words, and nothing in it is rewritten. A
	// project site has no ui.json: its words are the binary's.
	var added []string
	var aerr error
	if !project {
		added, aerr = addMissingLabels(root, manifest.UIStrings)
	}
	if aerr != nil {
		res.Status = StatusRefused
		res.Notes = append(res.Notes, "the missing interface labels could not be added to "+manifest.UIStrings+
			", so no remote change was attempted: "+scrubRoot(aerr, root))
		for _, env := range envNames {
			res.Environments = append(res.Environments, EnvironmentOutcome{Name: env, Status: RemoteNotReached})
		}
		return res, nil
	}
	if len(added) > 0 {
		res.AddedLabels, res.LabelsFile = added, manifest.UIStrings
		for i := range res.Files {
			if res.Files[i].Path == manifest.UIStrings {
				res.Files[i].Status = scaffold.StatusWritten
				res.Files[i].Detail = "added the missing labels " + strings.Join(added, ", ")
			}
		}
		wrote++
	}
	changed := wrote > 0
	declined, refused := false, false

	// Stage 2: the forge.
	if forgeNote != "" {
		res.Notes = append(res.Notes, forgeNote)
	}
	envOK := true
	// Without this step ahead of the secret steps, a person following them
	// sets the token first, and the workflow's first run creates the deploy
	// environment with no policy at all: deployable from any branch.
	createStep := fmt.Sprintf("create the forge environments %s and %s, each admitting only branch %s, "+
		"as the workflow's header describes, before setting any deploy secret", envNames[0], envNames[1], branch)
	if forge == nil {
		envOK = false
		for _, env := range envNames {
			res.Environments = append(res.Environments, EnvironmentOutcome{Name: env, Status: RemoteUnreachable})
		}
		res.Remaining = append(res.Remaining, createStep)
	} else {
		res.Repo = forge.Repo()
		envs, st, note, steps := setupEnvironments(ctx, forge, branch, envNames, req.Asker)
		res.Environments = envs
		res.Remaining = append(res.Remaining, steps...)
		switch st {
		case RemoteWritten:
			changed = true
		case RemoteDeclined:
			declined, envOK = true, false
			res.Remaining = append(res.Remaining, "re-run `abcd site setup` and confirm, to create the environments "+envNames[0]+" and "+envNames[1])
		case RemoteRefused:
			refused, envOK = true, false
			res.Notes = append(res.Notes, note)
			res.Remaining = append(res.Remaining, createStep)
		}
	}

	// Stage 3: the host. A forge failure stops here: the environments are what
	// the deploy runs in, and a host created for a deploy that cannot run is a
	// half-built site.
	if refused {
		res.Host.Detail = "not reached: the forge stage failed"
	} else {
		hc, hdeclined, hrefused := setupHost(ctx, adapter, s, forge != nil, req)
		res.Host = hc
		switch {
		case hrefused:
			refused = true
		case hdeclined:
			declined = true
		case hc.Status == HostWritten:
			changed = true
		}
		if hc.Status == HostNoCredential {
			step := fmt.Sprintf("store a %s API token under the name %s with `%s` (it explains where the token can live and "+
				"verifies it) and re-run `abcd site setup`, or create the host %s", adapter.Name(), adapter.CredentialName(),
				credential.Walkthrough(adapter.CredentialName()), s.Name)
			if s.Domain != "" {
				step += " and route " + s.Domain + " to it"
			}
			res.Remaining = append(res.Remaining, step+" in the provider's own console")
		}
		if hdeclined {
			res.Remaining = append(res.Remaining, "re-run `abcd site setup` and confirm, to create and route the host")
		}
	}

	// The deploy environment's secrets: never set by abcd (a value would pass
	// through it), but their presence is readable by name.
	res.Remaining = append(res.Remaining, secretSteps(ctx, forge, envOK, adapter, prof.Environment, &res)...)

	if wrote > 0 {
		var paths []string
		for _, f := range res.Files {
			if f.Status == scaffold.StatusWritten {
				paths = append(paths, f.Path)
			}
		}
		res.Remaining = append([]string{"commit the written files and push them to " + branch + ": `git add " +
			strings.Join(paths, " ") + "`"}, res.Remaining...)
	}
	res.Notes = append(res.Notes, "the site renders and deploys on the next published release, whether a person or "+
		"the release workflows publish it; `gh workflow run "+paths.workflowFile()+"` deploys the latest one now")

	switch {
	case refused:
		res.Status = StatusRefused
	case declined:
		res.Status = StatusDeclined
	case changed:
		res.Status = StatusChanged
	default:
		res.Status = StatusNoChange
	}
	return res, nil
}

// defaultBranch is the repository's default branch as the forge names it: the
// branch the workflow gates on, the environments admit and the written files
// are pushed to. The checkout's own answer (origin/HEAD, else the checked-out
// branch, else main) stands in only when the forge cannot answer, and the note
// it returns then says so: a feature branch standing in for the default would
// restrict the environments to the wrong branch.
func defaultBranch(ctx context.Context, root string, forge Forge) (branch, note string) {
	local, _ := scaffold.DeriveRepoFacts(root)
	why := "the forge is not reachable from this checkout"
	if forge != nil {
		b, err := forge.DefaultBranch(ctx)
		switch {
		case err != nil:
			why = "the forge did not answer: " + err.Error()
		case !scaffold.SafeBranchName(b):
			why = "the forge's default-branch name has characters a workflow may not carry"
		default:
			return b, ""
		}
	}
	return local, fmt.Sprintf("the repository's default branch was not read from the forge (%s), so this checkout's branch %s "+
		"stands in for it in the workflow, the environments' branch rule and the steps below; if the forge's default "+
		"branch is another, re-run where the forge answers", why, local)
}

// setupRoot anchors the run at the working-tree root.
func setupRoot(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	top, err := gitutil.Toplevel(abs)
	if err != nil {
		return "", errors.New("site setup: this is not inside a git checkout")
	}
	return top, nil
}

// scrubRoot keeps the checkout's absolute path out of a message.
func scrubRoot(err error, root string) string {
	return strings.ReplaceAll(err.Error(), root, ".")
}

// setupComposition returns the composition setup works from, and the bytes to
// write when the repository has none yet (nil when it has one). For a provider
// that publishes a project site, what it writes is that site's settings. The
// paths are where the site's settings and workflow live.
//
// A run that declares the project route (--project) in a repository whose
// ManifestRelPath is a composition sets up a project site beside it, at
// besidePaths (project.go), and leaves the composed site as it is. Every
// other run is set up at the usual paths, as before: the route is declared,
// never inferred, so a composition is never read as a request for a project
// site beside it.
func setupComposition(root string, req SetupRequest) (Manifest, []byte, sitePaths, error) {
	if c, err := LoadManifest(root); !req.Project || err != nil || c.Project() {
		m, raw, err := setupSettings(root, req)
		return m, raw, usualPaths, err
	}
	m, err := loadManifestAt(root, ProjectSettingsRelPath)
	switch {
	case err == nil && !m.Project():
		return Manifest{}, nil, sitePaths{}, fmt.Errorf("%w: %s: mode is not %q, and the file beside %s holds a project site's settings only",
			ErrManifestInvalid, ProjectSettingsRelPath, ModeProject, ManifestRelPath)
	case err == nil && req.Provider != "" && req.Provider != m.Hosting.Provider:
		return Manifest{}, nil, sitePaths{}, fmt.Errorf("site setup: %s already names the provider %q; edit its hosting block to change it",
			ProjectSettingsRelPath, m.Hosting.Provider)
	case err == nil && ((req.Name != "" && req.Name != m.Hosting.Name) || (req.Domain != "" && req.Domain != m.Hosting.Domain)):
		return Manifest{}, nil, sitePaths{}, fmt.Errorf("site setup: %s already names the host %q and domain %q; edit its hosting block to change them",
			ProjectSettingsRelPath, m.Hosting.Name, m.Hosting.Domain)
	case err == nil:
		return m, nil, besidePaths, nil
	case !os.IsNotExist(err):
		return Manifest{}, nil, sitePaths{}, err
	}
	m, raw, err := newProjectSettings(root, req, ProjectSettingsRelPath)
	return m, raw, besidePaths, err
}

// newProjectSettings is a new project site's settings, validated as the file
// at rel, and the bytes setup writes there.
func newProjectSettings(root string, req SetupRequest, rel string) (Manifest, []byte, error) {
	name := req.Name
	if name == "" {
		name = defaultHostName(root)
	}
	m := Manifest{SchemaVersion: 1, Mode: ModeProject, Purpose: projectSettingsPurpose,
		Hosting: &Hosting{Provider: providerOf(req), Name: name, Domain: req.Domain}}
	if err := m.validateAt(rel); err != nil {
		return Manifest{}, nil, err
	}
	raw, err := encodeSetupFile(m)
	if err != nil {
		return Manifest{}, nil, err
	}
	return m, raw, nil
}

// setupSettings is setupComposition at the usual paths.
func setupSettings(root string, req SetupRequest) (Manifest, []byte, error) {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrManifestInvalid, fmt.Sprintf(format, args...))
	}
	m, err := LoadManifest(root)
	switch {
	case err == nil:
		if m.Hosting == nil {
			h := &Hosting{Provider: providerOf(req), Name: req.Name, Domain: req.Domain}
			if h.Name == "" {
				h.Name = defaultHostName(root)
			}
			if err := h.validate(bad); err != nil {
				return Manifest{}, nil, err
			}
			if a, ok := adapterNamed(h.Provider); ok && a.Profile(hosting.Site{}).Switched {
				on := true
				h.Publish = &on
			}
			if req.Domain != "" || req.Name != "" || req.Provider != "" {
				// The composition is the repository's own, so setup does not
				// rewrite it; the domain has to live in it for the next run to
				// route the same one.
				blk, _ := json.Marshal(h)
				// The block carries the switch on, as setup would write it,
				// and the next run still asks whether to switch the project
				// site on before it adds the workflow that publishes.
				msg := fmt.Sprintf("site setup: %s exists and declares no hosting block; add `\"hosting\": %s` to it rather than passing --name, --domain or --provider",
					ManifestRelPath, blk)
				if h.Publish != nil {
					msg += ", then re-run `abcd site setup`, which asks whether to switch the project site on before it adds the workflow"
				}
				return Manifest{}, nil, errors.New(msg)
			}
			m.Hosting = h
		} else if req.Provider != "" && req.Provider != m.Hosting.Provider {
			return Manifest{}, nil, fmt.Errorf("site setup: %s already names the provider %q; edit its hosting block to change it",
				ManifestRelPath, m.Hosting.Provider)
		} else if (req.Name != "" && req.Name != m.Hosting.Name) || (req.Domain != "" && req.Domain != m.Hosting.Domain) {
			return Manifest{}, nil, fmt.Errorf("site setup: %s already names the host %q and domain %q; edit its hosting block to change them",
				ManifestRelPath, m.Hosting.Name, m.Hosting.Domain)
		}
		return m, nil, nil
	case !os.IsNotExist(err):
		return Manifest{}, nil, err
	}

	// A provider that publishes a project site gets the project site's
	// settings and nothing else: no composition, because the site renders
	// only what abcd writes (the product thinker's ruling of 2026-10-15).
	a := req.Adapter
	if a == nil {
		a, _ = adapterNamed(providerOf(req))
	}
	if a != nil && a.Profile(hosting.Site{}).Project {
		return newProjectSettings(root, req, ManifestRelPath)
	}

	cfg, ok, cerr := positioning.LoadConfig(root)
	if cerr != nil {
		return Manifest{}, nil, fmt.Errorf("site setup: the identity pointer cannot be read: %w", cerr)
	}
	if !ok {
		return Manifest{}, nil, errors.New("site setup: this repository has recorded no identity block, and the landing page's hero is composed from it; record one first with `abcd identity init`")
	}
	hero := ""
	for _, p := range []string{"docs/README.md", "docs/index.md"} {
		if fi, serr := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); serr == nil && fi.Mode().IsRegular() {
			hero = p
			break
		}
	}
	if hero == "" {
		return Manifest{}, nil, errors.New("site setup: the landing page is composed from the documentation, and this repository has none; write docs/README.md (its first heading and paragraph become the hero) and re-run")
	}
	name := req.Name
	if name == "" {
		name = defaultHostName(root)
	}
	m = Manifest{
		SchemaVersion: 1,
		Purpose: "Composition manifest for this repository's site, written by `abcd site setup`. It names WHERE each block " +
			"of the site comes from and carries no prose. `pages` switches pages of the closed set off; `hosting` names " +
			"where setup puts the site.",
		Identity:  BlockRef{File: cfg.Block.File, Heading: cfg.Block.Heading},
		UIStrings: "site-src/ui.json",
		Home: Home{
			Hero:     Hero{Page: hero, Figure: figureFirstImage},
			Chapters: []Chapter{{Letter: "a", Page: hero, Layout: LayoutProse}},
		},
		Hosting: &Hosting{Provider: providerOf(req), Name: name, Domain: req.Domain},
	}
	if err := m.validate(); err != nil {
		return Manifest{}, nil, err
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, nil, err
	}
	return m, append(raw, '\n'), nil
}

// encodeSetupFile renders the file setup writes at ManifestRelPath: a project
// site's settings, or a composition.
func encodeSetupFile(m Manifest) ([]byte, error) {
	if m.Project() {
		return encodeProjectSettings(m.Hosting)
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// hostCharRe is what a repository name keeps on its way to a host name.
var hostCharRe = regexp.MustCompile(`[^a-z0-9-]+`)

// defaultHostName is the repository's own name, as a host name: the origin's
// repository segment when it names one, the checkout's directory otherwise.
func defaultHostName(root string) string {
	raw := filepath.Base(root)
	if repo, err := ahoy.GitHubRepo(root); err == nil {
		if _, name, ok := strings.Cut(repo, "/"); ok {
			raw = name
		}
	}
	n := strings.Trim(hostCharRe.ReplaceAllString(strings.ToLower(raw), "-"), "-")
	if len(n) > 63 {
		n = strings.TrimRight(n[:63], "-")
	}
	return n
}

// plannedFiles is the repository half.
func plannedFiles(root string, m Manifest, manifestBytes []byte, branch string, adapter hosting.Adapter, s hosting.Site, paths sitePaths) ([]scaffold.PlannedFile, error) {
	var planned []scaffold.PlannedFile
	if manifestBytes != nil {
		planned = append(planned, scaffold.PlannedFile{Path: paths.settings, Data: manifestBytes, Seed: true})
	}
	for _, name := range seedNames {
		// A project site is seeded with nothing: its interface words, styles
		// and scripts come from the binary at build time.
		if m.Project() {
			break
		}
		data, err := setupSources.ReadFile("setupsrc/" + name)
		if err != nil {
			return nil, err
		}
		rel := "site-src/" + name
		if name == "ui.json" {
			rel = m.UIStrings
		}
		planned = append(planned, scaffold.PlannedFile{Path: rel, Data: data, Seed: true})
	}
	wf, err := renderSiteWorkflowAt(branch, adapter, s, m.Project(), paths)
	if err != nil {
		return nil, err
	}
	planned = append(planned, scaffold.PlannedFile{Path: paths.workflow, Data: wf})
	if rel, data := adapter.HostConfig(s); rel != "" {
		planned = append(planned, scaffold.PlannedFile{Path: rel, Data: data})
	}
	// The writer resolves each path under the root by name, so a symlinked
	// directory on the way would carry a write out of the repository. Refuse
	// the run before any write rather than follow one.
	for _, p := range planned {
		if err := refuseSymlinkedAncestor(root, p.Path); err != nil {
			return nil, err
		}
	}
	return planned, nil
}

// refuseSymlinkedAncestor refuses rel when a directory between root and its
// leaf is a symlink.
func refuseSymlinkedAncestor(root, rel string) error {
	parts := strings.Split(rel, "/")
	cur := root
	for _, part := range parts[:len(parts)-1] {
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("site setup: %s could not be examined", rel)
		}
		if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			return fmt.Errorf("site setup: a directory on the way to %s is a symlink or not a directory, so nothing is written through it", rel)
		}
	}
	return nil
}

// sitePaths are where setup keeps a site's settings and its workflow.
type sitePaths struct {
	settings, workflow string
}

// usualPaths serve every site but a project site kept beside a composition,
// which besidePaths serve (project.go).
var (
	usualPaths  = sitePaths{settings: ManifestRelPath, workflow: SiteWorkflowRelPath}
	besidePaths = sitePaths{settings: ProjectSettingsRelPath, workflow: ProjectWorkflowRelPath}
)

// beside reports whether these are the paths of a project site kept beside a
// composition.
func (p sitePaths) beside() bool { return p == besidePaths }

// workflowFile is the workflow's file name, which the relay dispatches.
func (p sitePaths) workflowFile() string { return filepath.Base(p.workflow) }

// workflowName is the workflow's name, which also keys its production queue:
// a project site beside a composed site queues apart from that site's deploy.
func (p sitePaths) workflowName() string { return strings.TrimSuffix(p.workflowFile(), ".yml") }

// renderSiteWorkflow renders the workflow for the repository's default branch,
// the provider's deploy job and the site it publishes. project builds and
// gates a project site (`--project`, project.go).
func renderSiteWorkflow(branch string, adapter hosting.Adapter, s hosting.Site, project bool) ([]byte, error) {
	return renderSiteWorkflowAt(branch, adapter, s, project, usualPaths)
}

// renderSiteWorkflowAt is renderSiteWorkflow for a site kept at paths.
func renderSiteWorkflowAt(branch string, adapter hosting.Adapter, s hosting.Site, project bool, paths sitePaths) ([]byte, error) {
	raw, err := setupSources.ReadFile("setupsrc/site.yml.tmpl")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("site.yml").Delims("<%", "%>").Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return nil, err
	}
	rel, _ := adapter.HostConfig(hosting.Site{Name: "x"})
	prof := adapter.Profile(s)
	ifOn, baseFlag, projectFlag := "", "", ""
	if project {
		projectFlag = " --project"
	}
	if prof.Switched {
		ifOn = "        if: steps.switch.outputs.on == 'true'\n"
	}
	base, err := NormaliseBasePath(prof.BasePath)
	if err != nil {
		return nil, err
	}
	if base != "/" {
		// Plain path segments only (NormaliseBasePath), so the flag is a
		// literal in the shell line and nothing in it is interpreted.
		baseFlag = " --base-path " + base
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, map[string]any{
		// The branch is the forge's, held to scaffold.SafeBranchName, or
		// scaffold.DeriveRepoFacts's, allowlisted there against every YAML
		// metacharacter.
		"DefaultBranch": branch,
		"Provider":      adapter.Name(),
		"Secrets":       adapter.Secrets(),
		"StageStep":     adapter.StageStep(),
		"DeployStep":    adapter.DeployStep(),
		"HostConfig":    rel,
		"AbcdRepo":      abcdReleaseRepo,
		// The deploy job's environment and token permissions, the switch and
		// the base path, from the provider's profile.
		"DeployEnv":         prof.Environment,
		"DeployPermissions": prof.Permissions,
		"Switched":          prof.Switched,
		"SwitchFile":        paths.settings,
		"WorkflowName":      paths.workflowName(),
		"WorkflowFile":      paths.workflowFile(),
		"Beside":            paths.beside(),
		"ComposedFile":      ManifestRelPath,
		"IfOn":              ifOn,
		"BaseFlag":          baseFlag,
		"Project":           project,
		"ProjectFlag":       projectFlag,
	})
	return buf.Bytes(), err
}

// desiredPolicies are the refs each environment admits: the default branch
// alone. Every run of the written workflow starts from it, a published
// release's included (its relay job dispatches the workflow there), so a tag
// is never a ref an environment needs to admit.
func desiredPolicies(branch string) []BranchPolicy {
	return []BranchPolicy{{Name: branch, Type: "branch"}}
}

// setupEnvironments reads both environments, asks once for every change, and
// applies them in order, stopping at the first failure. It returns the
// outcomes, the stage's status, a note on a refusal, and the steps left for
// the person.
//
// Only an ABSENT environment is written through the forge's environment
// endpoint: that write replaces the environment's whole protection set, so on
// an existing one it would drop the required reviewers and wait timer a person
// put there. An existing environment on custom policies only gains the
// policies it lacks (their own endpoint, which touches nothing else); one that
// admits more refs than that, through its protection mode or through a custom
// rule beyond the one it needs, is left as it is, and restricting it is a step.
func setupEnvironments(ctx context.Context, forge Forge, branch string, names []string, asker Asker) ([]EnvironmentOutcome, string, string, []string) {
	outcomes := make([]EnvironmentOutcome, len(names))
	var steps []string
	fail := func(what string, err error) ([]EnvironmentOutcome, string, string, []string) {
		for i := range outcomes {
			if outcomes[i].Status == "" || outcomes[i].Status == RemoteNotReached {
				outcomes[i] = EnvironmentOutcome{Name: names[i], Status: RemoteRefused, Changes: outcomes[i].Changes}
			}
		}
		return outcomes, RemoteRefused, "the forge refused " + what + ", so the remaining forge and host steps were not attempted: " + err.Error(), steps
	}
	envs, err := forge.Environments(ctx)
	if err != nil {
		return fail("the environment read", err)
	}
	type plan struct {
		put     bool
		missing []BranchPolicy
	}
	plans := make([]plan, len(names))
	var all []string
	for i, env := range names {
		outcomes[i] = EnvironmentOutcome{Name: env, Status: RemoteNotReached}
		st, exists := envs[env]
		if exists && (!st.CustomBranchPolicies || st.ProtectedBranches) {
			outcomes[i].Status = RemoteUnrestricted
			steps = append(steps, fmt.Sprintf("restrict the existing environment %s to admit only branch %s: in the forge's settings "+
				"for %s, set its deployment branches to selected branches and tags, then re-run `abcd site setup` to add the branch rule. "+
				"abcd does not rewrite an environment that exists, because the forge's environment write replaces its "+
				"protection rules, required reviewers included", env, branch, env))
			continue
		}
		var have []BranchPolicy
		if exists {
			if have, err = forge.Policies(ctx, env); err != nil {
				return fail("the deployment policy read for "+env, err)
			}
			// A rule of the environment's own beyond the one it needs admits
			// more refs than it does (a branch `*`, or a tag rule, for two),
			// so the environment is as open as one on no custom rules at all.
			var extra []string
			for _, h := range have {
				if !containsPolicy(desiredPolicies(branch), h) {
					extra = append(extra, h.Type+" "+h.Name)
				}
			}
			if len(extra) > 0 {
				outcomes[i].Status = RemoteUnrestricted
				steps = append(steps, fmt.Sprintf("restrict the existing environment %s to admit only branch %s: in the forge's settings "+
					"for %s, remove its deployment rules for %s, then re-run `abcd site setup` to add any rule it lacks. "+
					"abcd does not remove a rule a person put on an environment that exists", env, branch, env, strings.Join(extra, ", ")))
				continue
			}
		}
		p := plan{put: !exists}
		for _, want := range desiredPolicies(branch) {
			if !containsPolicy(have, want) {
				p.missing = append(p.missing, want)
			}
		}
		plans[i] = p
		if !exists {
			outcomes[i].Changes = append(outcomes[i].Changes, "create "+env+" admitting only branch "+branch)
		}
		for _, m := range p.missing {
			outcomes[i].Changes = append(outcomes[i].Changes, "admit "+m.Type+" "+m.Name+" to "+env)
		}
		all = append(all, outcomes[i].Changes...)
		if len(outcomes[i].Changes) == 0 {
			outcomes[i].Status = RemoteCurrent
		}
	}
	if len(all) == 0 {
		return outcomes, RemoteCurrent, "", steps
	}
	if asker == nil || !asker.Confirm("Change the deployment environments on "+forge.Repo()+"? ("+strings.Join(all, "; ")+")") {
		for i := range outcomes {
			if outcomes[i].Status != RemoteCurrent && outcomes[i].Status != RemoteUnrestricted {
				outcomes[i].Status = RemoteDeclined
			}
		}
		return outcomes, RemoteDeclined, "", steps
	}
	for i, env := range names {
		if outcomes[i].Status == RemoteCurrent || outcomes[i].Status == RemoteUnrestricted {
			continue
		}
		if plans[i].put {
			if err := forge.PutEnvironment(ctx, env); err != nil {
				return fail("the environment write for "+env, err)
			}
		}
		for _, m := range plans[i].missing {
			if err := forge.AddPolicy(ctx, env, m); err != nil {
				return fail("the deployment policy write for "+env, err)
			}
		}
		outcomes[i].Status = RemoteWritten
	}
	return outcomes, RemoteWritten, "", steps
}

func containsPolicy(have []BranchPolicy, want BranchPolicy) bool {
	for _, h := range have {
		if h.Name == want.Name && h.Type == want.Type {
			return true
		}
	}
	return false
}

// setupHost is the host stage.
func setupHost(ctx context.Context, adapter hosting.Adapter, s hosting.Site, forgeReachable bool, req SetupRequest) (out HostOutcome, declined, refused bool) {
	out = HostOutcome{Provider: adapter.Name(), Name: s.Name, Domain: s.Domain, Credential: adapter.CredentialName()}
	token := ""
	if adapter.CredentialName() == "" {
		// The provider acts through the forge as the person, so it needs the
		// forge and resolves no credential.
		if !forgeReachable || s.Repo == "" {
			out.Status = HostNotReached
			out.Detail = "not reached: " + adapter.Name() + " acts through the forge, which is not reachable from this checkout"
			return out, false, false
		}
	} else {
		src := req.Credentials
		if src == nil {
			src = credential.UserStore()
		}
		var err error
		token, err = src.Resolve(adapter.CredentialName())
		if errors.Is(err, credential.ErrNotSet) {
			out.Status = HostNoCredential
			out.Detail = "no " + adapter.CredentialName() + " credential on this machine, so the host was not contacted"
			return out, false, false
		}
		if err != nil {
			out.Status = HostRefused
			out.Detail = err.Error()
			return out, false, true
		}
	}
	p := adapter.Connect(token)
	refuse := func(err error) (HostOutcome, bool, bool) {
		out.Status = HostRefused
		out.Detail = err.Error()
		if token != "" {
			out.Detail = strings.ReplaceAll(out.Detail, token, "[credential]")
		}
		return out, false, true
	}
	st, err := p.Inspect(ctx, s)
	if err != nil {
		return refuse(err)
	}
	if st.Existing != "" {
		out.Detail = "publishes to the " + adapter.Name() + " site already at " + st.Existing
	}
	if !st.Exists {
		out.Changes = append(out.Changes, "create "+adapter.Name()+" host "+s.Name)
	}
	if !st.Routed {
		out.Changes = append(out.Changes, "route "+s.Domain+" to "+s.Name)
	}
	if len(out.Changes) > 0 {
		if req.Asker == nil || !req.Asker.Confirm("Change the host on "+adapter.Name()+"? ("+strings.Join(out.Changes, "; ")+")") {
			out.Status = HostDeclined
			return out, true, false
		}
		if !st.Exists {
			if err := p.Create(ctx, s); err != nil {
				return refuse(err)
			}
		}
		if !st.Routed {
			if err := p.Route(ctx, s); err != nil {
				return refuse(err)
			}
		}
	}
	addr, note, err := p.Address(ctx, s)
	if err != nil {
		return refuse(err)
	}
	if err := servedAtBase(adapter, s, addr); err != nil {
		return refuse(err)
	}
	out.Address = addr
	if note != "" {
		if out.Detail != "" {
			out.Detail += "; "
		}
		out.Detail += note
	}
	out.Status = HostCurrent
	if len(out.Changes) > 0 {
		out.Status = HostWritten
	}
	return out, false, false
}

// secretSteps names the deploy environment's secrets that are not set, as the
// exact commands that set them. gh reads the value from the terminal, so it
// never passes through abcd or a shell history.
func secretSteps(ctx context.Context, forge Forge, envOK bool, adapter hosting.Adapter, env string, res *SetupResult) []string {
	want := adapter.Secrets()
	if len(want) == 0 {
		return nil
	}
	missing := want
	repo := res.Repo
	if forge != nil && envOK {
		names, err := forge.SecretNames(ctx, env)
		if err != nil {
			res.Notes = append(res.Notes, "the "+env+" environment's secret names could not be read, so every one is listed: "+err.Error())
		} else {
			have := map[string]bool{}
			for _, n := range names {
				have[n] = true
			}
			missing = nil
			for _, w := range want {
				if !have[w] {
					missing = append(missing, w)
				}
			}
		}
	}
	sort.Strings(missing)
	var steps []string
	for _, name := range missing {
		cmd := "gh secret set " + name + " --env " + env
		if repo != "" {
			cmd += " --repo " + repo
		}
		steps = append(steps, "set the deploy secret: `"+cmd+"`")
	}
	return steps
}

// providerOf is the provider a new hosting block names.
func providerOf(req SetupRequest) string {
	if req.Provider != "" {
		return req.Provider
	}
	return DefaultProvider
}

// firstLine keeps a forge error to its first line, so a refusal stays one line.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// switchQuestion is the switch, asked once, before anything is written. A
// site the host already serves (takeover, its address and build type) is
// named in it, since a yes publishes over that site.
//
// recorded says the composition already holds the switch, written by hand, so
// a yes leaves it as it is and adds what publishes.
func switchQuestion(adapter hosting.Adapter, prof hosting.Profile, takeover string, recorded, project bool, paths sitePaths) string {
	where := adapter.Name()
	if prof.Address != "" {
		where = prof.Address + " (" + adapter.Name() + ")"
	}
	yes := "Yes records the switch in " + paths.settings + ", writes the site's inputs under site-src/"
	if recorded {
		yes = paths.settings + " already holds the switch; yes leaves it as it is, writes the site's inputs under site-src/"
	}
	built := ""
	if project {
		// A project site writes no site inputs: its pages come from what abcd
		// already writes, and its words, styles and scripts from the binary.
		built = ", built from what abcd already writes to the repository (its identity block, brief, record and changelog)"
		yes = "Yes records the switch in " + paths.settings
		if recorded {
			yes = paths.settings + " already holds the switch; yes leaves it as it is"
		}
	}
	q := "Switch on the project site? At each release this repository's own workflow builds its about page and development record" + built +
		" and publishes them at " + where + ". " + yes + " " +
		"and adds " + paths.workflow + "; nothing else in the repository changes"
	if takeover != "" {
		q += ". This repository already publishes a site there, at " + takeover + ", and yes replaces it at the next release"
	}
	return q
}

// takeoverQuestion asks before publishing over a site the host already
// serves, when no switch question is asked to name it.
func takeoverQuestion(adapter hosting.Adapter, takeover string, paths sitePaths) string {
	return "Publish over the existing " + adapter.Name() + " site? This repository already publishes one, at " + takeover +
		", and abcd's release workflow (" + paths.workflow + ") replaces it at the next release"
}

// declinedBeforeWriting is a run declined before anything was written or
// changed remotely: why, and the step that takes it further.
func declinedBeforeWriting(res SetupResult, why, step string) SetupResult {
	res.Status = StatusDeclined
	res.Files, res.Environments = []scaffold.FileOutcome{}, []EnvironmentOutcome{}
	res.Host.Detail = "not reached: " + why
	res.Notes = append(res.Notes, why+", so nothing was written and nothing remote was changed")
	res.Remaining = append(res.Remaining, step)
	return res
}

// setupSwitchedOff is setup for a project site whose switch is off: the next
// release publishes nothing whatever happens here, and setup offers to remove
// the release workflow it added. A workflow that differs from the one setup
// writes is a person's, and is kept. Nothing remote is touched.
func setupSwitchedOff(root, branch string, adapter hosting.Adapter, s hosting.Site, project bool, req SetupRequest, res SetupResult, paths sitePaths) (SetupResult, error) {
	res.Files, res.Environments = []scaffold.FileOutcome{}, []EnvironmentOutcome{}
	res.Host.Detail = "not reached: the project site is switched off"
	res.Notes = append(res.Notes, "the project site is switched off in "+paths.settings+" (hosting.publish is not true), so the next release "+
		"publishes nothing; pages already published stay up until they are unpublished in the repository's settings")
	res.Status = StatusNoChange
	want, err := renderSiteWorkflowAt(branch, adapter, s, project, paths)
	if err != nil {
		return SetupResult{}, err
	}
	if err := refuseSymlinkedAncestor(root, paths.workflow); err != nil {
		return SetupResult{}, err
	}
	path := filepath.Join(root, filepath.FromSlash(paths.workflow))
	fi, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err):
		return res, nil
	case err != nil:
		return SetupResult{}, fmt.Errorf("site setup: %s could not be examined", paths.workflow)
	case !fi.Mode().IsRegular():
		res.Files = append(res.Files, scaffold.FileOutcome{Path: paths.workflow, Status: scaffold.StatusKept,
			Detail: "not a regular file, so setup leaves it"})
		return res, nil
	}
	// Read on the descriptor that was checked, so a link or a pipe swapped in
	// after the Lstat is refused rather than followed; a file longer than the
	// workflow setup writes already differs from it.
	have, err := fsutil.ReadGuarded(path, int64(len(want))+1)
	if errors.Is(err, fsutil.ErrTooBig) {
		have, err = nil, nil
	}
	if err != nil {
		return SetupResult{}, fmt.Errorf("site setup: %s could not be read", paths.workflow)
	}
	if !bytes.Equal(have, want) {
		res.Files = append(res.Files, scaffold.FileOutcome{Path: paths.workflow, Status: scaffold.StatusKept,
			Detail: "differs from the workflow setup writes, so it was edited by hand and setup leaves it; remove it yourself if it is no longer wanted"})
		return res, nil
	}
	if req.Asker == nil || !req.Asker.Confirm("Remove "+paths.workflow+", the release workflow abcd added? The project site is switched off in "+
		paths.settings+", so it has nothing to publish") {
		res.Files = append(res.Files, scaffold.FileOutcome{Path: paths.workflow, Status: scaffold.StatusKept, Detail: "its removal was declined"})
		res.Status = StatusDeclined
		res.Remaining = append(res.Remaining, "re-run `abcd site setup` and confirm, to remove "+paths.workflow)
		return res, nil
	}
	if err := os.Remove(path); err != nil {
		res.Status = StatusRefused
		res.Files = append(res.Files, scaffold.FileOutcome{Path: paths.workflow, Status: scaffold.StatusRefused, Detail: "the removal failed"})
		return res, nil
	}
	res.Files = append(res.Files, scaffold.FileOutcome{Path: paths.workflow, Status: FileRemoved})
	res.Status = StatusChanged
	res.Remaining = append(res.Remaining, "commit the removal and push it to "+branch+": `git add "+paths.workflow+"`")
	return res, nil
}

// readForgeHost is the host's read, made before anything is asked or written
// for a provider that acts through the forge: Inspect, and for a host that
// already exists with nothing left to route, the path it serves the site
// below. A host it would refuse later is refused here.
func readForgeHost(ctx context.Context, adapter hosting.Adapter, s hosting.Site) (hosting.State, error) {
	p := adapter.Connect("")
	st, err := p.Inspect(ctx, s)
	if err != nil || !st.Exists || !st.Routed {
		// A host still to be routed changes its address on Route, so its path
		// is judged by the host stage after the route.
		return st, err
	}
	addr, _, err := p.Address(ctx, s)
	if err != nil {
		return st, err
	}
	return st, servedAtBase(adapter, s, addr)
}

// servedAtBase refuses an address the host serves the site below a path other
// than the one the workflow builds it for: every root-absolute link the build
// writes would miss the site.
func servedAtBase(adapter hosting.Adapter, s hosting.Site, addr string) error {
	want, err := NormaliseBasePath(adapter.Profile(s).BasePath)
	if err != nil {
		return err
	}
	u, err := url.Parse(addr)
	if err != nil {
		return fmt.Errorf("%s reports an address that is not a URL", adapter.Name())
	}
	got := "/" + strings.Trim(u.Path, "/") + "/"
	if got == "//" {
		got = "/"
	}
	if got != want {
		return fmt.Errorf("%s serves this site at %s, below %s, but the workflow builds it for %s; "+
			"abcd will not publish a site whose every link would miss it", adapter.Name(), addr, got, want)
	}
	return nil
}
