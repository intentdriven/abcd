package loop

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// connected_bundle.go is what a provider elsewhere takes of a connected review
// (spc-2612281014127771 step 6): only the parts on the person's list for this
// project, within their cap. It also asks again, as the request is about to
// leave, for what the request was prepared under.

// elsewhere reports whether what is sent to p leaves this computer. A Vertex
// block counts as elsewhere whatever address it names.
func elsewhere(api *oracle.APIConfig, p oracle.Provider) bool {
	return p.Kind() == oracle.KindVertex || !api.IsLocal(p.Name)
}

// prepared is the provider block a request is prepared for and, for one
// elsewhere, the person's list and cap; bundle is nil for one on this
// computer, which takes every part. base is the default branch's commit the
// project is told from.
type prepared struct {
	provider oracle.Provider
	bundle   *oracle.Bundle
	base     string
}

// maxFirstCommits bounds the listing of a history's first commits, some twenty
// thousand of them; a longer one is not read, and the review waits.
const maxFirstCommits = 1 << 20

// preparedFor reads the list and cap that hold for role's review on provider.
// base is the commit the reviewed range is judged against, the default
// branch's.
func (p *placeCall) preparedFor(api *oracle.APIConfig, provider oracle.Provider, role, base string) (prepared, error) {
	out := prepared{provider: provider, base: base}
	if !elsewhere(api, provider) {
		return out, nil
	}
	b, err := p.bundleFor(role, base)
	if err != nil {
		return out, err
	}
	out.bundle = &b
	return out, nil
}

// bundleFor reads the person's list and cap for role's review of this project,
// which base's history tells.
func (p *placeCall) bundleFor(role, base string) (oracle.Bundle, error) {
	return oracle.LoadBundle(p.cr.Roots, bundleKind(role), firstCommits(p.root, base))
}

// firstCommits lists the first commits of base's history for oracle.LoadBundle.
// A step's base is the default branch's commit the lane stands on, never the
// checkout's HEAD or the change under review, neither of which may move which
// entry holds; a start with no default branch to read asks of HEAD, which only
// says whether the run starts. The first-parent line ends at the project's own,
// whatever a merge brought in. A shallow clone lacks the oldest ones, and a
// replace ref or graft could name others.
func firstCommits(root, base string) func(firstParent bool) ([]string, error) {
	return func(firstParent bool) ([]string, error) {
		if err := gitutil.RequireFullHistory(root); err != nil {
			return nil, err
		}
		args := []string{"rev-list", "--max-parents=0"}
		if firstParent {
			args = append(args, "--first-parent")
		}
		list, err := gitutil.RunCappedAsStored(root, maxFirstCommits, append(args, base, "--")...)
		if err != nil {
			return nil, err
		}
		return strings.Fields(list), nil
	}
}

// bundleKind is the kind of list role's review reads.
func bundleKind(role string) string {
	if role == RoleSecurity {
		return oracle.BundleSecurityReview
	}
	return oracle.BundleCodeReview
}

// unlisted is what a request is screened with where the person's list is not
// read: it cannot be, or the provider's block is not found or does not read.
// The diff, the changed files and, as under any list, the instructions are
// screened, and a rule that keeps the change with the host still finds it
// there. The commit messages are scanned for keys and secrets alone: a private
// name or an embargoed advisory in one is not looked for. The lane, the brief,
// the reports and the resolutions are not read, so none of them can give the
// place to the host. Nothing so screened is sent.
func (w prepared) unlisted() prepared {
	w.bundle = &oracle.Bundle{Entries: []string{oracle.PartDiff, oracle.PartChangedFiles}}
	return w
}

// keeps reports whether part is on the list in force.
func (w prepared) keeps(part string) bool { return w.bundle == nil || w.bundle.Has(part) }

// limit is the most bytes one request holds: the smaller of the limit on a
// whole request and the person's cap.
func (w prepared) limit() int {
	if w.bundle != nil && w.bundle.Cap > 0 {
		return min(w.bundle.Cap, connectedMaterialLimit)
	}
	return connectedMaterialLimit
}

// applied is the list and cap as the record names them, "" for a provider on
// this computer.
func (w prepared) applied() string {
	if w.bundle == nil {
		return ""
	}
	return w.bundle.Applied()
}

// allowed is what of the change may go, nil for everything.
func (w prepared) allowed() *landreview.Allowed {
	b := w.bundle
	if b == nil {
		return nil
	}
	a := &landreview.Allowed{
		CommitMessages: b.Has(oracle.PartCommitMessages),
		// A changed file travels in the diff and its own section, so a list
		// without the diff leaves every one of them out.
		Changed: func(path string) bool {
			return b.Has(oracle.PartDiff) && (b.Has(oracle.PartChangedFiles) || b.Named(path))
		},
	}
	if b.NamesPaths() {
		a.Added = b.Named
	}
	return a
}

// bundleMoved is said where the list or cap a request was prepared under no
// longer stands as it did.
const bundleMoved = "your oracle.bundles list or cap for this review changed"

// since asks again, as the request is about to leave, for what it was prepared
// under: home says why the place is the host's now, changed why nothing may be
// sent under what stands now; both are "" where all of it still stands. A
// person can change any of it while a step waits for a lock, so st and r are
// read at the asking (stillOurs).
func (p *placeCall) since(st State, lane Lane, r ValidationRound, vi int, was prepared) (home, changed string) {
	v := r.Validators[vi]
	home, homeErr := reviewsKeptHome(p.cr.Roots, v.Role, diffBase(lane))
	if home != "" {
		return home, ""
	}
	latest, err := p.setting()
	switch {
	case err != nil:
		return "", "your connected review setting cannot be read again, so nothing was sent: " + err.Error()
	case !sameConnected(latest, p.o.Connected):
		if named, unclear := connectedNames(latest, r.Validators, vi); unclear == "" && !named {
			return "your settings no longer name this place", ""
		}
		return "", "your settings changed while this step ran, so nothing was sent"
	case homeErr != nil:
		return "", homeErr.Error() + "; nothing was sent"
	case latest != nil && matrix.KnownModel(latest.Model) && !differsFromAll(v.WriterModels, latest.Model):
		return "", fmt.Sprintf("%s counts as a model that wrote the change (%s) now, so nothing was sent", latest.Model,
			writersPhrase(v.WriterModels))
	}
	now, err := p.stillPrepared(st, lane, v.Role, was)
	if err != nil {
		return "", err.Error() + "; nothing was sent"
	}
	if !reflect.DeepEqual(now.bundle, was.bundle) {
		return "", bundleMoved + " while this step ran, so nothing was sent"
	}
	return "", ""
}

// stillPrepared reads the provider configuration again and holds it to the
// rules of the set-up, and to the block the request was prepared for.
func (p *placeCall) stillPrepared(st State, lane Lane, role string, was prepared) (prepared, error) {
	api, err := oracle.LoadAPI(p.cr.Roots)
	if err != nil {
		return prepared{}, err
	}
	name := was.provider.Name
	provider, ok := api.Provider(name)
	if !ok {
		return prepared{}, errors.New("the provider block " + name + " is no longer configured")
	}
	// The runner configuration is read again: a route taken away since the step
	// read it may have left no reviewer that opens files.
	runners, err := runner.Load(p.cr.Roots)
	if err != nil {
		return prepared{}, fmt.Errorf("the runner configuration could not be read again: %w", err)
	}
	for _, f := range []*setupFault{filesFault(p.cr.Roots, runners, st, lane, role, diffBase(lane)), providerFault(api, provider)} {
		if f != nil {
			return prepared{}, errors.New(f.sentence())
		}
	}
	if !reflect.DeepEqual(provider, was.provider) {
		return prepared{}, errors.New("the provider block " + name + " changed while this step ran")
	}
	if err := api.Admit(name, p.o.Connected.Model); err != nil {
		return prepared{}, err
	}
	return p.preparedFor(api, provider, role, was.base)
}
