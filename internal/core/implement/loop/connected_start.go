package loop

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// connected_start.go holds the rules of the person's own set-up for a connected
// review (spc-2612281014127771 step 4, dcn-2612280908059111,
// dcn-2612280935503964, dcn-2612280935497933). One that does not hold refuses a
// run at its start, saying why and what to change, and is asked again before
// each request, where the review waits on it and nothing is sent. A start also
// refuses every other cause that would keep each review waiting for a person and
// can be known without calling the provider, and warns where a figure has less
// left than one request costs, which time clears. What only the key's value or
// the change itself would show is the step's to find.

// setupFault is one rule that does not hold: why, and what to change, "" where
// there is no change to offer.
type setupFault struct{ why, change string }

// sentence is the fault as a waiting place says it.
func (f *setupFault) sentence() string {
	if f.change == "" {
		return f.why
	}
	return f.why + ": " + f.change
}

// connectedRole is the loop's role whose place the setting's role names.
func connectedRole(s *oracle.Connected) string {
	if s.Role == oracle.ConnectedSecurity {
		return RoleSecurity
	}
	return RoleRuthless
}

// placeChange is what removes a setting that does not say which place it names.
func placeChange() string {
	return "set " + oracle.ConnectedKey + "'s place to " + oracle.ConnectedFirst + " or " + oracle.ConnectedSecond +
		", or leave it out where the run runs one, in " + layered.Config.MachineOrigin()
}

// connectedStartRefusal refuses a run whose connected review could not be
// given, before anything of the run is written, and returns what a run that may
// start is to be told. Nothing applies where nothing would be sent: the
// unattended drive, a planning run, a repository whose own file keeps the role's
// review with the host, and a provider of a kind abcd sends a build's review to
// none of. A writer not yet known stops nothing.
func connectedStartRefusal(repoRoot string, o Options, review ReviewSet, planning bool) (warnings []string, err error) {
	if planning || o.driverIsSelf || drivenBy(o) {
		return nil, nil
	}
	refusal := func(f *setupFault) error {
		return refuse(StageReview, "", "", fsutil.RedactHome(f.why), f.change+"; nothing was written")
	}
	roots := o.roots(repoRoot)
	// A setting that is there and cannot be read would have every step refused,
	// whatever the repository keeps with the host: the role it names is not known.
	// A file no setting can be looked for in is left to what reads it, so a run
	// with no setting starts as it did.
	s, _, loadErr := oracle.LoadConnected(roots)
	if errors.Is(loadErr, oracle.ErrConnectedUnreadable) {
		return nil, refusal(&setupFault{loadErr.Error(), "set " + oracle.ConnectedKey + " as it takes it (role is " + oracle.ConnectedCode +
			" or " + oracle.ConnectedSecurity + "), or take it out, in " + layered.Config.MachineOrigin()})
	}
	if loadErr != nil || s == nil || !s.Admitted {
		return nil, nil
	}
	role := connectedRole(s)
	// A repository's setting that cannot be read is the step's to wait on.
	if home, _ := reviewsKeptHome(roots, role, defaultCommit(repoRoot)); home != "" {
		return nil, nil
	}
	st := State{Review: &review}
	vs := roundReviewers(st, role)
	for i := range vs {
		if _, why := connectedNames(s, vs, i); why != "" {
			return nil, refusal(&setupFault{why, placeChange()})
		}
	}
	if f := modelFault(s.Model); f != nil {
		return nil, refusal(f)
	}
	if f := writerFault(o.Runners, s.Model); f != nil {
		return nil, refusal(f)
	}
	// A model trial asks codex nothing, so codex takes no place in one.
	st.Trial = o.Trial
	if f := filesFault(roots, o.Runners, st, Lane{}, role, defaultCommit(repoRoot)); f != nil {
		return nil, refusal(f)
	}
	origin := layered.Config.MachineOrigin()
	api, apiErr := oracle.LoadAPI(roots)
	if apiErr != nil {
		return nil, refusal(&setupFault{apiErr.Error(), "put right what it names, in your own settings or the repository's"})
	}
	p, ok := api.Provider(s.Provider)
	if !ok {
		return nil, refusal(&setupFault{fmt.Sprintf("%s names provider %s, which is not configured on this computer", oracle.ConnectedKey,
			layered.BoundKey(s.Provider)),
			"set it up with `abcd ahoy connect` at a terminal, or name a configured provider in " + oracle.ConnectedKey + ", in " + origin})
	}
	if f := providerFault(api, p); f != nil {
		return nil, refusal(f)
	}
	if f := admitFault(api, p, s.Model); f != nil {
		return nil, refusal(f)
	}
	smallest, f := moneyFault(roots, o.now, p.Name, s.Model)
	if f != nil {
		return nil, refusal(f)
	}
	if p.Key != "" {
		if err := credential.Held(roots.Home, p.Key); err != nil {
			return nil, refusal(&setupFault{fmt.Sprintf("the key of provider %s cannot be used: %v", p.Name, err),
				credential.Remedy(p.Key, err)})
		}
	}
	if f := listFault(repoRoot, roots, api, p, role); f != nil {
		return nil, refusal(f)
	}
	short, f := shortFigures(roots, o.now, p.Name, smallest)
	if f != nil {
		return nil, refusal(f)
	}
	for _, why := range short {
		warnings = append(warnings, "connected review: each review of this run waits until there is room again: "+why)
	}
	return warnings, nil
}

// admitFault is a model the provider may not be asked for: one on the denylist,
// whose file the reason names, or one its block does not list.
func admitFault(api *oracle.APIConfig, p oracle.Provider, model string) *setupFault {
	err := api.Admit(p.Name, model)
	if err == nil {
		return nil
	}
	change := "name in " + oracle.ConnectedKey + " a model that oracle.api." + p.Name + ".models lists, in " +
		layered.Config.MachineOrigin() + ", or add this one to that list, in " + p.Origin
	if denied := api.Refuses(p.Name, model); denied != nil && denied.Error() == err.Error() {
		change = "take that entry out of oracle.denylist in the file the reason names, or name a model it does not match in " +
			oracle.ConnectedKey + ", in " + layered.Config.MachineOrigin()
	}
	return &setupFault{fmt.Sprintf("the model %s cannot be asked of provider %s, %v", spannedModel(model), p.Name, err), change}
}

// listFault is a list of parts, for a provider elsewhere, that would keep every
// review of this project waiting: one that cannot be read, or one that names
// another project of this history and not this one.
func listFault(repoRoot string, roots layered.Roots, api *oracle.APIConfig, p oracle.Provider, role string) *setupFault {
	if !elsewhere(api, p) {
		return nil
	}
	base := defaultCommit(repoRoot)
	if base == "" {
		base = "HEAD"
	}
	if _, err := oracle.LoadBundle(roots, bundleKind(role), firstCommits(repoRoot, base)); err != nil {
		return &setupFault{err.Error(), "put " + oracle.BundlesKey + " right, in " + layered.Config.MachineOrigin() +
			", or this checkout's history where the reason names that"}
	}
	return nil
}

// shortFigures are the figures of block with less left than smallest, the least
// a request to the model can cost, each as the ledger says it, with when there is
// room again: a turn of its period, or the end of the calls still open. A ledger
// that cannot be judged by is a fault: only the person clears that.
func shortFigures(roots layered.Roots, now func() time.Time, block string, smallest int64) ([]string, *setupFault) {
	if smallest <= 0 {
		return nil, nil
	}
	table, err := connectedRates()
	if err != nil {
		return nil, &setupFault{err.Error(), "update abcd"}
	}
	ledger := &spendlimit.Ledger{Roots: roots, Now: now}
	ledger.UseTable(table)
	short, err := ledger.Short(block, smallest)
	if err != nil {
		return nil, &setupFault{err.Error(), "put right what it names"}
	}
	said := make([]string, 0, len(short))
	for _, why := range short {
		// A connected review's ceiling is abcd's own to work out, so no advice
		// to lower it is passed on.
		if fit, ok := why.(*spendlimit.DoesNotFit); ok {
			said = append(said, fit.Waits())
			continue
		}
		said = append(said, why.Error())
	}
	return said, nil
}

// defaultCommit is the default branch's commit, "" where it cannot be read:
// the checkout's own file is then all there is to judge by.
func defaultCommit(repoRoot string) string {
	ref := gitutil.DefaultRef(repoRoot)
	if ref == "" {
		return ""
	}
	sha, err := gitutil.RunCappedAsStored(repoRoot, 4096, "rev-parse", "--verify", "--quiet", ref+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(sha) {
		return ""
	}
	return sha
}

// modelFault is a model whose name cannot be compared with a writer's, so
// nothing would show it is another model than wrote the change.
func modelFault(model string) *setupFault {
	if matrix.KnownModel(model) {
		return nil
	}
	return &setupFault{fmt.Sprintf("the model %s cannot be compared with the models that write, since its name %s", spannedModel(model), noFamily),
		"name a model of a family abcd knows in " + oracle.ConnectedKey + ", in " + layered.Config.MachineOrigin()}
}

// writerFault is a model that matches the one writer abcd knows before a run
// has written anything: the model the implementer's runner is set to.
func writerFault(runners *runner.Config, model string) *setupFault {
	if runners == nil {
		return nil
	}
	name := runners.RouteFor(RoleImplementer).Runner
	rc, ok := runners.Runner(name)
	if !ok || !writerKnown(rc.Model) || matrix.OtherModel(rc.Model, model) {
		return nil
	}
	return &setupFault{fmt.Sprintf("%s counts as the model that writes the change (%s, set for the implementer's runner %s)",
		spannedModel(model), spannedModel(rc.Model), name),
		"name another model in " + oracle.ConnectedKey + ", or set the implementer's runner another, in " + layered.Config.MachineOrigin()}
}

// filesFault is a set-up with a connected review in use, its place a review of
// role, that leaves neither review role a reviewer that can open the
// repository's files. The connected model and codex are each sent a request and
// no repository (dcn-2612261157562447), and RepoPrompt, where oracle.review
// names it, is sent every review the host would run as text. A claude or
// opencode runner's reviewer opens files, and so does the host's otherwise.
// A review already made is judged by who made it, whatever the settings say now.
// lane is the lane whose latest round is judged, the zero value before any;
// trusted is the commit a repository's own rule is also read at.
func filesFault(roots layered.Roots, runners *runner.Config, st State, lane Lane, role, trusted string) *setupFault {
	rv, err := oracle.LoadReview(roots)
	text := err == nil && rv.Route == oracle.ReviewRP && rv.RP != nil
	routeOf := func(r string) string {
		if runners == nil {
			return runner.Host
		}
		return runners.RouteFor(r).Runner
	}
	keptHome := func(r string) bool {
		home, _ := reviewsKeptHome(roots, r, trusted)
		return home != ""
	}
	codexAsks := func(r string) bool { return !st.Trial && routeOf(r) == runner.Codex && !keptHome(r) }

	// left is how many of role r's reviews still to be made neither the
	// connected model nor codex takes, codex whether codex takes one, where
	// codexToo lets it, and read whether a review made already opened files.
	// due is set where the model has still to take a place of role.
	due := false
	left := func(r string, codexToo bool) (n int, codex, read bool) {
		vs := roundReviewers(st, r)
		if rounds := lane.Validation; len(rounds) > 0 {
			held := slices.DeleteFunc(slices.Clone(rounds[len(rounds)-1].Validators),
				func(v ValidatorRun) bool { return v.Role != r })
			if len(held) > 0 {
				vs = held
			}
		}
		// A place is taken once as it falls due, so only one not yet handed out
		// can still be, and only where none of the role's was taken before.
		free := 0
		modelHad, codexHad := false, false
		for _, v := range vs {
			switch {
			case v.Connected == nil:
				if v.Verdict == "" && !lane.awaited(v.Return) {
					free++
				}
			case v.Connected.Codex:
				codexHad = true
				codex = codex || v.Connected.Status != ConnectedHost
			default:
				modelHad = true
			}
			switch {
			case v.Connected != nil && v.Connected.Status != ConnectedHost:
			case v.Verdict != "":
				read = read || !answeredByReviewRoute(v.Route)
			case !lane.answeredByRepoPrompt(v.Return):
				n++
			}
		}
		if r == role && !modelHad && free > 0 {
			n, free, due = n-1, free-1, true
		}
		if codexToo && !codexHad && free > 0 && codexAsks(r) {
			n, codex = n-1, true
		}
		return n, codex, read
	}
	var codexRoles []string
	for _, r := range reviewRoles {
		n, codex, read := left(r, true)
		if read || n > 0 && (!leftToHost(routeOf(r)) || !text) {
			return nil
		}
		if codex {
			codexRoles = append(codexRoles, r)
		}
	}
	why := "neither review role would be left a reviewer that can open files: the connected model takes a place of the " + role
	if len(codexRoles) > 0 {
		why += ", codex, which is given no files, takes a place of the " + strings.Join(codexRoles, " and of the ")
	}
	if text {
		why += ", and " + oracle.ReviewKey + " sends every review the host would run to RepoPrompt as text"
	}

	// Only a change that removes the cause by itself is offered, so none leads
	// to another set-up refused here.
	var changes []string
	if text && slices.ContainsFunc(reviewRoles, func(r string) bool { n, _, _ := left(r, true); return n > 0 }) {
		changes = append(changes, "take "+oracle.ReviewKey+" rp out of your settings")
	}
	for _, r := range reviewRoles {
		if n, _, _ := left(r, false); n > 0 && !keptHome(r) {
			to := "give the " + r + " to the claude or opencode runner"
			if !text && routeOf(r) == runner.Codex {
				to += " or to the host"
			}
			changes = append(changes, to+" (roles."+r+".runner, a runner named there being enabled)")
		}
	}
	// A request already made stays made, whatever the setting says later.
	// Taking the setting out still gives the host every place of the model's
	// not yet asked, and where none was asked it takes the rule away.
	if !lane.modelAsked() || lane.modelUnasked() || due {
		changes = append(changes, "take "+oracle.ConnectedKey+" out")
	}
	if len(changes) == 0 {
		return &setupFault{why: why}
	}
	return &setupFault{why, strings.Join(changes, ", or ") + ", in " + layered.Config.MachineOrigin()}
}

// answeredByRepoPrompt reports whether RepoPrompt has answered the review out
// at ret, its verdict not yet recorded.
func (l Lane) answeredByRepoPrompt(ret string) bool {
	return slices.ContainsFunc(l.Awaits, func(a Await) bool {
		return a.Receipt == ret && a.Answered != nil && a.Answered.Route == oracle.ReviewRP
	})
}

// modelAsked reports whether the connected model has been asked for a review of
// the lane's latest round, its answer filed or still to come.
func (l Lane) modelAsked() bool {
	n := len(l.Validation)
	return n > 0 && slices.ContainsFunc(l.Validation[n-1].Validators, func(v ValidatorRun) bool {
		return v.Connected != nil && !v.Connected.Codex &&
			(v.Connected.Status == ConnectedSent || v.Connected.Status == ConnectedFiled)
	})
}

// modelUnasked reports whether a place of the lane's latest round is the
// connected model's and waits or is held.
func (l Lane) modelUnasked() bool {
	n := len(l.Validation)
	return n > 0 && slices.ContainsFunc(l.Validation[n-1].Validators, func(v ValidatorRun) bool {
		return v.Connected != nil && !v.Connected.Codex &&
			(v.Connected.Status == ConnectedWaiting || v.Connected.Status == ConnectedHeld)
	})
}

// modelsPlaceRole is the role of a place of the lane's latest round that is the
// connected model's and was not given back to the host, "" for none.
func (l Lane) modelsPlaceRole() string {
	if n := len(l.Validation); n > 0 {
		for _, v := range l.Validation[n-1].Validators {
			if v.connectedModels() && !v.Connected.Codex {
				return v.Role
			}
		}
	}
	return ""
}

// providerFault is what stands against the block itself: a Vertex block with no
// key, one that would spend under no limit abcd holds, one elsewhere with no
// key, and one elsewhere the person has not listed as one a checkout's text may
// go to. A Vertex block counts as elsewhere whatever address it names.
func providerFault(api *oracle.APIConfig, p oracle.Provider) *setupFault {
	origin := layered.Config.MachineOrigin()
	block := "oracle.api." + p.Name
	vertex, away := p.Kind() == oracle.KindVertex, elsewhere(api, p)
	switch {
	case vertex && p.Key == "":
		return &setupFault{fmt.Sprintf("the Vertex block %s names no key, so nothing it costs is held to a limit", p.Name),
			"name a key in " + block + ", in " + origin}
	case p.Kind() == oracle.KindOpenAI && p.Key != "":
		return &setupFault{fmt.Sprintf("provider %s is of the chat-completions kind and takes a key, and abcd holds no spending limit for it", p.Name),
			"name a Vertex block, or a provider on this computer that takes no key, in " + oracle.ConnectedKey + ", in " + origin}
	case away && p.Key == "":
		return &setupFault{fmt.Sprintf("provider %s is not on this computer and takes no key", p.Name),
			"name a key in " + block + ", or a provider on this computer, in " + origin}
	case away && !slices.Contains(api.BundledContextProviders(), p.Name):
		return &setupFault{fmt.Sprintf("provider %s is not on this computer and is not listed as one a checkout's text may go to", p.Name),
			"add " + p.Name + " to oracle.bundled_context_providers, in " + origin}
	}
	return nil
}

// moneyFault is what the ledger holds against a request on block before its
// text is known: no weekly limit, a figure that cannot be read, no current price
// for model, a newer table that has priced here, and a figure smaller than what
// the request's output limit alone costs. A block that spends nothing has none.
// smallest is that cost, the least a request to model can come to, 0 where the
// block spends nothing.
func moneyFault(roots layered.Roots, now func() time.Time, block, model string) (smallest int64, fault *setupFault) {
	figure := func(err error) *setupFault {
		if err == nil {
			return nil
		}
		return &setupFault{err.Error(), "set a weekly figure for " + block + " that holds one request, or raise it, under spending in " +
			layered.Config.MachineOrigin()}
	}
	ledger := &spendlimit.Ledger{Roots: roots, Now: now}
	if held, err := ledger.Holds(block); err != nil || !held {
		return 0, figure(err)
	}
	table, err := connectedRates()
	if err != nil {
		return 0, &setupFault{err.Error(), "update abcd"}
	}
	ledger.UseTable(table)
	today := now().UTC().Truncate(24 * time.Hour)
	rate, none := table.Entry(model)
	if none == "" && today.After(rate.LastDay()) {
		none = fmt.Sprintf("its price was read on %s and was trusted until %s",
			rate.Read.Format(time.DateOnly), rate.LastDay().Format(time.DateOnly))
	}
	if none != "" {
		var priced []string
		for _, r := range table.Rates {
			if !today.After(r.LastDay()) {
				priced = append(priced, r.Model)
			}
		}
		change := "update abcd, whose table holds the prices"
		if len(priced) > 0 {
			change = "name a model priced now (" + strings.Join(priced, ", ") + ") in " + oracle.ConnectedKey +
				" and in oracle.api." + block + ".models, in " + layered.Config.MachineOrigin() + ", or update abcd"
		}
		return 0, &setupFault{fmt.Sprintf("the model %s has no current price, so what its review costs cannot be set aside: %s",
			spannedModel(model), none), change}
	}
	if err := ledger.Superseded(model); err != nil {
		// The record cannot be read, or the folder holding it cannot be opened.
		change := "put right what the reason is about: the folder " + abcdhome.Display("spend") + ", or the price record it holds"
		var newer *spendlimit.Unpriced
		if errors.As(err, &newer) {
			change = "update abcd in every checkout on this computer that sends a review"
		}
		return 0, &setupFault{err.Error(), change}
	}
	limit, err := connectedOutput(model)
	if err != nil {
		return 0, nil
	}
	ceiling, err := connectedCeiling(rate, 0, limit, now())
	if err != nil {
		return 0, nil
	}
	return ceiling, figure(ledger.TooLow(block, ceiling))
}

// connectedCeiling is the most a request of size bytes asking for at most limit
// tokens of answer can cost at rate: each byte counted as a token, the most a
// text comes to, and the answer as long as the request states, with any
// thinking the model counts beside that, priced as late as the call can end.
func connectedCeiling(rate spendlimit.Rate, size int, limit int64, now time.Time) (int64, error) {
	out := int(limit)
	return rate.Cost(spendlimit.Reply{Usage: modelapi.Usage{PromptTokens: &size, CompletionTokens: &out},
		OutputLimit: limit}, now.Add(connectedLongest))
}
