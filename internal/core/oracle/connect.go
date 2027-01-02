package oracle

// connect.go is the setup's write (itd-2609081951381895 scope 5, criteria 7
// and 8): given a provider's base URL, its first allowlist and where its key
// lives, verify the connection with one call, then write the key into its home
// and the provider block into the machine's ~/.abcd.noindex/config.json. Nothing is
// written into the repository or into the harness's settings, and a
// verification that fails writes nothing at all.
//
// The key is kept through the credential store's walkthrough
// (itd-2609221017023290): in one of its three homes, the external setup, the
// abcd-only file or the platform keychain, verified first with this adapter's
// own call. A fourth answer, none, is a local server that takes no key.
//
// A setup names its block's API kind (kinds.go): none, or openai, is an
// OpenAI-compatible provider at the base URL given; vertex is Gemini on Vertex
// AI (spc-2612081304326083 step 5), whose address is derived from a project
// and a location by the adapter's one function (vertexai.BaseURL), or given
// as a gateway's base URL, and is held to the vertex kind's own address
// check. A vertex setup names its model, keeps its key in a home (never
// none), and sets no stream_usage; its block is written with api vertex.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/adapter/vertexai"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The homes a provider's key may live in (the intent's Decision 4): the
// credential store's three, and none.
const (
	// KeyHomeExternal is a setup outside abcd (an environment variable or an
	// existing tool's configuration); abcd stores only where it is.
	KeyHomeExternal = credential.HomeExternal
	// KeyHomeABCD is abcd-only: the owner-only ~/.abcd.noindex/credentials.json.
	KeyHomeABCD = credential.HomeABCD
	// KeyHomeKeychain is the platform keychain.
	KeyHomeKeychain = credential.HomeKeychain
	// KeyHomeNone is a server that takes no key (a local one).
	KeyHomeNone = "none"
)

// ValidProviderName reports whether name may name a provider block.
func ValidProviderName(name string) bool { return providerNameRe.MatchString(name) && name != Harness }

// KeyHomes returns the homes in the order the setup offers them.
func KeyHomes() []string { return append(credential.Homes(), KeyHomeNone) }

// ConnectRequest is one provider's setup.
type ConnectRequest struct {
	// Roots are where the configuration in force is read: the oracle.denylist
	// a model is held to, and the provider blocks a name must not repeat. The
	// writes land under Roots.Home alone.
	Roots    layered.Roots
	Provider string
	// API is the block's kind: "" or KindOpenAI for an OpenAI-compatible
	// provider, KindVertex for Gemini on Vertex AI.
	API     string
	BaseURL string
	// Project and Location derive a vertex block's address
	// (vertexai.BaseURL) in place of BaseURL; Location "" is global. Neither
	// is taken by another kind.
	Project  string
	Location string
	// Models is the first allowlist; the verification call asks for the first.
	Models []string
	// Home is where the key lives: one of KeyHomes.
	Home string
	// KeyName is the credential's name; "" names it after the provider.
	KeyName string
	// Key is the value, for the abcd and keychain homes. It is never echoed.
	Key string
	// ReplaceKey lets the verified Key replace the keychain's item for
	// KeyName (credential.Choice.Replace): set only on the person's yes at
	// their own terminal, after the item's value was refused.
	ReplaceKey bool
	// Pointer is where the key is, for the external home.
	Pointer credential.Pointer
	// Timeout bounds the verification call; 0 keeps its own short bound.
	Timeout time.Duration
	// StreamUsage is the block's stream_usage, written as given: false sends
	// the verification call, and every call after it, without asking for
	// usage in the stream (openaiapi.StreamUsageField). nil asks, and a
	// refusal of that (HTTP 400 or 422) has the verification asked once more
	// without it, writing false when that succeeds.
	StreamUsage *bool
	// Pick, when Models is empty, chooses one model from the listed ids,
	// newest first (newestFirst). Connect calls it after listing with the key
	// it holds; nil refuses as today. A kind that cannot list its models
	// (vertex with an API key) calls it with no ids, for a typed name.
	Pick func(ctx context.Context, listed []string) (string, error)
	// Beside, with a Pick to make, are the models the block lists after the
	// one picked: the others a person named, kept when the one to verify is
	// chosen again.
	Beside []string
	// Progress, when set, is told what the setup is waiting on (the listing,
	// the verification call) before it waits, and the function it returns
	// is called when the wait ends: a terminal's spinner.
	Progress func(what string) (done func())
	// Limits are the spending figures written with the block, into its entry of
	// spending (spending.go); one that is absent stays as an entry of that name
	// already holds it.
	Limits LimitFigures
	// KeptLimits is the entry of spending that stood under Provider before the
	// setup, as the person was shown it and agreed to it
	// (APIConfig.KeptLimits). A setup over an entry that is not this one is
	// refused.
	KeptLimits json.RawMessage
}

// VerifyError is a verification call the service refused: the model asked,
// the address, and the status it answered, so a front door at a terminal can
// ask again for the model a 404 names or the key a 401 or 403 refuses,
// keeping every other answer. Nothing was written.
type VerifyError struct {
	Model   string
	BaseURL string
	// Status is the HTTP status, 0 when the call got none.
	Status int
	// KeyRefused is a refusal of the key (401, 403, or Google's 400 naming
	// the key invalid).
	KeyRefused bool
	// Said is the service's own reason for the refusal, scrubbed, "" when
	// it gave none that could be quoted.
	Said string
	err  error
}

func (e *VerifyError) Error() string { return e.err.Error() }
func (e *VerifyError) Unwrap() error { return e.err }

// ModelNotFound reports whether the service answered that the model asked is
// not there (HTTP 404).
func (e *VerifyError) ModelNotFound() bool { return e.Status == 404 }

// verifyError wraps a failed setup's error as a VerifyError when the
// verification call answered a status, and returns it as it is otherwise.
func verifyError(err error, req ConnectRequest) error {
	st, ok := modelapi.Status(err)
	if !ok {
		return err
	}
	keyRefused := st.KeyRefused || st.Code == 401 || st.Code == 403
	return &VerifyError{Model: req.Models[0], BaseURL: req.BaseURL, Status: st.Code, KeyRefused: keyRefused, Said: st.Said, err: err}
}

// progress starts the wait what on req's Progress, and returns its end.
func (req ConnectRequest) progress(what string) func() {
	if req.Progress == nil {
		return func() {}
	}
	if done := req.Progress(what); done != nil {
		return done
	}
	return func() {}
}

// ConnectResult is what the setup did. It never carries the key.
type ConnectResult struct {
	Provider string `json:"provider"`
	// API is the block's kind when it names one (vertex); "" for an
	// OpenAI-compatible block, which names none.
	API     string   `json:"api,omitempty"`
	BaseURL string   `json:"base_url"`
	Models  []string `json:"models"`
	KeyHome string   `json:"key_home"`
	KeyName string   `json:"key_name,omitempty"`
	// Verified is the verification call's record.
	Verified CallRecord `json:"verified"`
	// StreamUsage is the stream_usage written into the block, nil when none
	// was (the block then asks for usage in the stream).
	StreamUsage *bool `json:"stream_usage,omitempty"`
	// StreamUsageNote says why stream_usage false was written when the
	// setup chose it itself, after the server refused the field; "" when it
	// did not.
	StreamUsageNote string `json:"stream_usage_note,omitempty"`
	// AnsweredIn is how long the verification call took, in milliseconds.
	AnsweredIn int64 `json:"answered_ms"`
	// Wrote names each file written, in the tilde form.
	Wrote []string `json:"wrote"`
	// Diagnostics are the configuration read's non-fatal reports (APIConfig's),
	// for the front door to print on stderr; the JSON form omits them, so they
	// are said once and never mixed into what a machine reader parses.
	Diagnostics []string `json:"-"`
	// LimitsBefore is the entry of spending under the provider's name as the
	// setup's write found it, nil where there was none: UndoConnect puts it back.
	LimitsBefore json.RawMessage `json:"-"`
}

// verifyTimeout bounds the verification call end to end, its first byte
// included: one short exchange (sixteen tokens at most) keeps its own short
// bound, never a dispatched step's, which allows a streamed answer many
// minutes (iss-2610030931521214). A ConnectRequest's Timeout replaces it.
var verifyTimeout = 120 * time.Second

// verifyBrief is the verification call's brief: one short exchange, judged
// only on the provider answering in the protocol's shape.
var verifyBrief = modelapi.Brief{
	Instructions: "abcd is verifying a provider connection. Reply with the single word: ok",
	Input:        "ok",
}

// Connect verifies the connection with one call and, only when it succeeds,
// writes the key and the provider block. Every fault the configuration read
// would refuse is refused first, before the call.
//
// With no model named and Pick given, Connect first lists the service's
// models with the key it holds (pickModel), and the model picked is the
// allowlist; from there the path is the same. No listing is taken as the
// verification (itd-2610030821294016 decision 2): the completion to the model
// picked is.
func Connect(ctx context.Context, req ConnectRequest) (ConnectResult, error) {
	picking := len(req.Models) == 0 && req.Pick != nil
	if err := checkConnect(&req, picking); err != nil {
		return ConnectResult{}, err
	}
	if err := checkConnectKey(req); err != nil {
		return ConnectResult{}, err
	}
	cfg, err := loadForConnect(req)
	if err != nil {
		return ConnectResult{}, err
	}
	var opts []modelapi.Option
	if req.Timeout > 0 {
		opts = append(opts, modelapi.WithTimeout(req.Timeout), modelapi.WithFirstByteTimeout(req.Timeout))
	}
	if picking {
		// The listing is a call made with the key, so what no pick could mend
		// is refused before it.
		if err := checkConnectReads(req, cfg.denylist); err != nil {
			return ConnectResult{}, fmt.Errorf("%w; nothing was written", err)
		}
		m, err := pickModel(ctx, req, cfg.denylist, opts)
		if err != nil {
			return ConnectResult{}, err
		}
		req.Models = listedAfter(m, req.Beside)
	}
	// A model picked was offered from the denylist's survivors; the check
	// stands here too, for a caller that did not run CheckConnect first.
	if err := checkConnectDenied(req, cfg.denylist); err != nil {
		return ConnectResult{}, err
	}
	if err := checkConnectReads(req, cfg.denylist); err != nil {
		return ConnectResult{}, fmt.Errorf("%w; nothing was written", err)
	}
	res := ConnectResult{Provider: req.Provider, API: req.API, BaseURL: req.BaseURL, Models: append([]string(nil), req.Models...),
		KeyHome: req.Home, Diagnostics: append([]string(nil), cfg.Diagnostics...)}
	// fellBack is set when the server refused the verification's usage
	// request and answered it asked again without (providerService).
	var fellBack bool
	svc := providerService(Provider{Name: req.Provider, API: req.API, BaseURL: req.BaseURL, Key: req.KeyName, Models: req.Models, StreamUsage: req.StreamUsage},
		cfg.denylist, &res.Verified, &fellBack, opts...)
	verify := svc.Verify
	svc.Verify = func(ctx context.Context, key string) error {
		done := req.progress("asking " + req.Models[0] + " for 16 tokens")
		start := time.Now()
		err := verify(ctx, key)
		res.AnsweredIn = time.Since(start).Milliseconds()
		done()
		return err
	}
	block := connectBlock(req)
	if req.Home == KeyHomeNone {
		if err := svc.Verify(ctx, ""); err != nil {
			return ConnectResult{}, verifyError(fmt.Errorf("%w; the verification call failed, so nothing was written", err), req)
		}
	} else {
		// The store's walkthrough refuses a key it cannot keep before the
		// call, so a setup that cannot store its key is never billed for.
		walked, err := credential.Walk(ctx, req.Roots.Home, svc, credential.Choice{Home: req.Home, Value: req.Key, Pointer: req.Pointer, Replace: req.ReplaceKey})
		if err != nil {
			return ConnectResult{}, verifyError(fmt.Errorf("oracle adapter: %w", err), req)
		}
		res.KeyName = req.KeyName
		// What the key's write touched is named by the store's one list
		// (credential.WritesFor), the list a guided setup shows before the
		// command runs, so the two cannot drift apart; nothing, when the same
		// key was already held there.
		if walked.Changed {
			res.Wrote = append(res.Wrote, credential.WritesFor(req.Home, req.KeyName)...)
		}
	}
	res.StreamUsage = req.StreamUsage
	if fellBack {
		off := false
		res.StreamUsage = &off
		res.StreamUsageNote = fmt.Sprintf("the server refused the verification call while it asked for usage in the stream (%s) "+
			"and answered when asked again without it, so the block sets %s to false: its calls are sent without the field, "+
			"and a call whose answer carries no usage records its token counts and cost as not reported",
			openaiapi.StreamUsageField, streamUsageKey)
	}
	if res.StreamUsage != nil {
		block[streamUsageKey] = *res.StreamUsage
	}
	before, err := writeProviderBlock(req.Roots.Home, req.Provider, block, req.Limits, req.KeptLimits)
	if err != nil {
		// A route added to the file since it was read. The write's own words
		// speak of a file holding the block, which this one does not, so the
		// setup's words and its ways on take their place.
		var stranded *UnlistedRoutesError
		late := errors.As(err, &stranded)
		if late {
			err = strandedRefusal(req, stranded, cfg.denylist)
		}
		switch {
		case len(res.Wrote) > 0:
			err = fmt.Errorf("%w; the key was stored in the %s home under %s, and the provider block was not written",
				err, req.Home, req.KeyName)
		case late:
			err = fmt.Errorf("%w; nothing was written", err)
		}
		return ConnectResult{}, err
	}
	res.LimitsBefore = before
	res.Wrote = append(res.Wrote, layered.Config.MachineOrigin())
	return res, nil
}

// CheckConnect refuses, before the key is asked for, a request Connect would
// refuse on what needs no key: the provider's name, the base URL, the models
// named, the home and the key's name, the configuration in force, a
// provider already configured there, a home that can keep nothing, a model
// named that its denylist refuses, and a block that would leave a file every
// later read refuses, for every kind. A front door that reads the key from the
// person runs it first, so nobody pastes a key for a setup that cannot finish.
// The key itself, absent here, is Connect's to check. For a vertex setup it
// derives the address first, so the refusals of a project or a location come
// before the key too.
func CheckConnect(req ConnectRequest) error {
	if err := checkConnect(&req, len(req.Models) == 0 && req.Pick != nil); err != nil {
		return err
	}
	cfg, err := loadForConnect(req)
	if err != nil {
		return err
	}
	if err := checkConnectDenied(req, cfg.denylist); err != nil {
		return err
	}
	return checkConnectReads(req, cfg.denylist)
}

// connectBlock is the provider block a setup writes, but for a stream_usage its
// verification may settle, which no read refuses.
func connectBlock(req ConnectRequest) map[string]any {
	block := map[string]any{"base_url": req.BaseURL, "models": req.Models}
	if req.API != "" {
		block["api"] = req.API
	}
	if req.Home != KeyHomeNone {
		block["key"] = req.KeyName
	}
	if req.StreamUsage != nil {
		block[streamUsageKey] = *req.StreamUsage
	}
	return block
}

// connectEdit is the one change a setup makes to the machine's file: the block
// under name, and figures in that name's entry of spending. before is set to
// the entry as the change found it, which must be kept, the entry the person
// agreed to. The setup's look before its call and its write both make this
// change, so the two judge one file.
func connectEdit(name string, block map[string]any, figures LimitFigures, kept json.RawMessage, before *json.RawMessage) machineEdit {
	return func(origin string, oracleObj, spending map[string]json.RawMessage) error {
		if err := providerBlockEdit(name, block)(origin, oracleObj, spending); err != nil {
			return err
		}
		*before = spending[name]
		if err := agreedLimits(origin, name, *before, kept); err != nil {
			return err
		}
		_, err := figures.write(origin, name, oracleObj, spending)
		return err
	}
}

// unpickedModel stands in a block for the model still to be picked.
const unpickedModel = "abcd-model-not-yet-picked"

// checkConnectReads refuses, before a key is used or any call made, a setup
// whose write would be refused: one that would leave the machine's file in a
// state every later command refuses. A route the block would strand is the
// person's own, so none is changed or removed: each is named. With the model
// still to be picked, what is refused is what no pick could mend.
func checkConnectReads(req ConnectRequest, denylist []DenyEntry) error {
	picking := len(req.Models) == 0
	if picking {
		req.Models = listedAfter(unpickedModel, req.Beside)
	}
	stranded, err := readSetup(req)
	if picking && stranded != nil {
		// A pick is one model, so routes that all name one model of this
		// provider's can still be met by picking it.
		if m, ok := oneModelOf(req, stranded.Routes, denylist); ok {
			req.Models = listedAfter(m, req.Beside)
			stranded, err = readSetup(req)
		} else {
			req.Models = req.Beside
		}
	}
	if stranded != nil {
		return strandedRefusal(req, stranded, denylist)
	}
	return err
}

// listedAfter is a block's list: first, the model the verification asks for,
// then each of rest that is not it.
func listedAfter(first string, rest []string) []string {
	out := []string{first}
	for _, m := range rest {
		if m != first {
			out = append(out, m)
		}
	}
	return out
}

// oneModelOf is the one model every one of routes names, where they are all to
// req's provider and its block can list that model here.
func oneModelOf(req ConnectRequest, routes []UnlistedRoute, denylist []DenyEntry) (string, bool) {
	k, err := kindNamed(req.API)
	if err != nil {
		return "", false
	}
	m := routes[0].Model
	for _, u := range routes {
		if u.Provider != req.Provider || u.Model != m {
			return "", false
		}
	}
	return m, canList(k, len(req.Beside), []string{m}, denylist)
}

// readSetup reads the machine's file as req's setup would write it, as the
// write reads it (the machine's file alone, editMachineOracleLocked) and as the
// commands run where the setup is run read it, with the repository's layer: a
// repository's route to a name hides the machine's from the second read, so
// neither read stands for the other. stranded is a refusal for routes to models
// their blocks do not list, err any other.
func readSetup(req ConnectRequest) (stranded *UnlistedRoutesError, err error) {
	home := req.Roots.Home
	raw, refusal, err := fsutil.ReadHomeDeclaration(home, abcdhome.Rel(layered.Config.MachineRel), layered.MaxFileBytes)
	switch {
	case refusal == fsutil.DeclarationAbsent && errors.Is(err, os.ErrNotExist):
		raw = nil
	case refusal != fsutil.DeclarationOK || err != nil:
		return nil, fmt.Errorf("oracle adapter: %s could not be read safely, so provider %s was not set up",
			layered.Config.MachineOrigin(), req.Provider)
	}
	var before json.RawMessage
	body, err := editedMachineOracle(layered.Config.MachineOrigin(), raw,
		connectEdit(req.Provider, connectBlock(req), req.Limits, req.KeptLimits, &before))
	if err != nil {
		return nil, err
	}
	err = readProposed(layered.Roots{Home: home}, body)
	if err == nil {
		err = readProposed(req.Roots, body)
	}
	switch {
	case err == nil:
		return nil, nil
	case errors.As(err, &stranded):
		return stranded, nil
	}
	return nil, fmt.Errorf("oracle adapter: provider %s was not set up, since every later command would refuse the file it would write: %w",
		req.Provider, err)
}

// strandedRefusal is a setup's refusal of a file in which routes would name
// models their blocks do not list: each route by its key and model, and the
// ways on. A route to the provider being set up has no block in the file yet,
// so its ways are the setup's own; one to another provider has its block there.
// denylist is the one in force where the setup is run.
func strandedRefusal(req ConnectRequest, refused *UnlistedRoutesError, denylist []DenyEntry) error {
	k, err := kindNamed(req.API)
	if err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	var own, other []UnlistedRoute
	for _, u := range refused.Routes {
		if u.Provider == req.Provider {
			own = append(own, u)
		} else {
			other = append(other, u)
		}
	}
	origin := layered.Config.MachineOrigin()
	var parts []string
	if len(own) > 0 {
		ways := "take those routes out of " + origin + " by hand and connect again"
		if missing := modelsOf(own); canList(k, len(req.Models), missing, denylist) {
			ways = "name those models too (--model " + strings.Join(missing, " --model ") + ", after the one to verify), or " + ways
		}
		parts = append(parts, fmt.Sprintf("%s already routes to it with a model its block would not list (%s); %s",
			origin, namedRoutes(own), ways))
	}
	if len(other) > 0 {
		parts = append(parts, fmt.Sprintf("%s routes to another provider with a model that provider's block does not list (%s); in that file, by hand, %s",
			origin, namedRoutes(other), refused.handEdits(other, denylist)))
	}
	return fmt.Errorf("oracle adapter: provider %s was not set up, since every later command would refuse the file: %s; no route was changed",
		req.Provider, strings.Join(parts, "; and "))
}

// namedRoutes is routes, each by its key and what it names.
func namedRoutes(routes []UnlistedRoute) string {
	named := make([]string, len(routes))
	for i, u := range routes {
		named[i] = u.Key + " -> " + layered.BoundKey(u.Provider+"/"+u.Model)
	}
	return strings.Join(named, ", ")
}

// checkConnectDenied refuses a model named that an oracle.denylist entry in
// force matches, naming the entry. It needs no key, so CheckConnect runs it
// before the key is asked for; Connect runs it again on what it will verify.
func checkConnectDenied(req ConnectRequest, denylist []DenyEntry) error {
	for _, m := range req.Models {
		if e, denied := Denied(denylist, m); denied {
			return fmt.Errorf("oracle adapter: provider %s %s", req.Provider, deniedError(m, e))
		}
	}
	return nil
}

// loadForConnect reads the configuration in force for a setup and refuses a
// provider it already configures, and limits under its name nobody agreed to.
func loadForConnect(req ConnectRequest) (*APIConfig, error) {
	cfg, err := LoadAPI(req.Roots)
	if err != nil {
		return nil, fmt.Errorf("%w; fix the configuration before adding a provider to it", err)
	}
	if _, exists := cfg.providers[req.Provider]; exists {
		return nil, fmt.Errorf("oracle adapter: provider %s is already configured in %s; "+
			"abcd never replaces a block unasked, so edit or remove it there to change it", req.Provider, layered.Config.MachineOrigin())
	}
	if err := agreedLimits(layered.Config.MachineOrigin(), req.Provider, cfg.spending[req.Provider], req.KeptLimits); err != nil {
		return nil, err
	}
	if err := checkConnectHome(req); err != nil {
		return nil, err
	}
	return cfg, nil
}

// checkConnectHome refuses a setup whose home could keep nothing, or not what
// this one would keep there, while no key has been asked for and nothing sent.
func checkConnectHome(req ConnectRequest) error {
	home := req.Roots.Home
	if home == "" {
		return fmt.Errorf("oracle adapter: provider %s was not set up: there is no home to keep it in, since HOME is unset "+
			"or lies inside a git working tree that is not your own; run abcd with your own HOME", req.Provider)
	}
	if err := fsutil.HomeScopeWritable(home, abcdhome.Rel(), configLockFileName); err != nil {
		return fmt.Errorf("oracle adapter: provider %s was not set up, since %s could not be written: %w",
			req.Provider, layered.Config.MachineOrigin(), err)
	}
	if req.Home == KeyHomeNone {
		return nil
	}
	if err := credential.CheckHome(home, req.KeyName, req.Home); err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	return nil
}

// checkConnect refuses a malformed request on everything but the key's value
// (checkConnectKey), never echoing the key. A request that picks its model
// after a listing (picking) names none yet.
func checkConnect(req *ConnectRequest, picking bool) error {
	switch {
	case !providerNameRe.MatchString(req.Provider):
		return fmt.Errorf("oracle adapter: provider name %q is not lower case letters, digits, - and _", layered.BoundKey(req.Provider))
	case req.Provider == Harness:
		return fmt.Errorf("oracle adapter: %q names the host's own leg and is reserved", Harness)
	}
	k, err := connectKind(req, picking)
	if err != nil {
		return err
	}
	if len(req.Limits) > 0 {
		if err := req.Limits.check(); err != nil {
			return fmt.Errorf("oracle adapter: provider %s: %w", req.Provider, err)
		}
		if req.Home == KeyHomeNone && req.Limits.Any() {
			return fmt.Errorf("oracle adapter: provider %s takes no key, so it spends nothing and takes no spending limit; nothing was written", req.Provider)
		}
	}
	// The address is held to the block's own kind's check, the one the
	// configuration read applies, so a setup never writes a block the read
	// refuses.
	if err := k.ValidateBase(req.BaseURL); err != nil {
		return fmt.Errorf("oracle adapter: %w", err)
	}
	if len(req.Models) == 0 && !picking {
		return errors.New("oracle adapter: no model is listed; a provider serves only the models it lists, so the setup lists at least one")
	}
	// Beside counts only with a pick to make, whose model takes one place.
	named := req.Models
	if picking {
		named = req.Beside
	}
	if len(named) > MaxModels || (picking && len(named) == MaxModels) {
		return fmt.Errorf("oracle adapter: %d models are listed; a provider lists at most %d", len(named), MaxModels)
	}
	seen := map[string]bool{}
	for _, m := range named {
		if !k.ValidModel(m) {
			return fmt.Errorf("oracle adapter: model %q is not a model identifier", layered.BoundKey(m))
		}
		if seen[m] {
			return fmt.Errorf("oracle adapter: model %s is listed twice", m)
		}
		seen[m] = true
	}
	switch req.Home {
	case KeyHomeNone:
		if req.Key != "" || req.Pointer != (credential.Pointer{}) {
			return errors.New("oracle adapter: a key was given for a provider set up with no key; choose a home to keep it")
		}
		req.KeyName = ""
		return nil
	case KeyHomeExternal:
		if req.Key != "" {
			return errors.New("oracle adapter: the external home keeps where the key is, never the key, and a key was given")
		}
		if req.Pointer == (credential.Pointer{}) {
			return errors.New("oracle adapter: the external home needs where the key is: an environment variable, or a file and its field")
		}
	case KeyHomeABCD, KeyHomeKeychain:
		if req.Pointer != (credential.Pointer{}) {
			return fmt.Errorf("oracle adapter: the %s home keeps the key itself, and a pointer was given", req.Home)
		}
	default:
		return fmt.Errorf("oracle adapter: key home %q is not one of external, abcd, keychain, none", layered.BoundKey(req.Home))
	}
	if req.KeyName == "" {
		req.KeyName = req.Provider
	}
	if !credential.ValidName(req.KeyName) {
		return fmt.Errorf("oracle adapter: key name %q is not a plain credential name", layered.BoundKey(req.KeyName))
	}
	return nil
}

// connectKind resolves the kind a setup names and settles what that kind
// takes. An OpenAI-compatible setup takes no project or location, and its
// API is left "" so its block names no kind, as before kinds existed. A
// vertex setup derives its address from its project and location
// (vertexai.BaseURL, which holds both to the strict rules, a location of ""
// read as global) unless it gives a gateway's base URL instead, never both;
// it names its model, since the kind lists none; it keeps its key in a home,
// since Vertex is reached with an API key; and it sets no stream_usage.
func connectKind(req *ConnectRequest, picking bool) (kind, error) {
	k, err := kindNamed(req.API)
	if err != nil {
		return kind{}, fmt.Errorf("oracle adapter: %w", err)
	}
	if k.Name != KindVertex {
		if req.Project != "" || req.Location != "" {
			return kind{}, fmt.Errorf("oracle adapter: a project and a location derive a vertex block's address; a block of api %s takes its base URL alone", k.Name)
		}
		req.API = ""
		return k, nil
	}
	switch {
	case req.BaseURL != "" && (req.Project != "" || req.Location != ""):
		return kind{}, errors.New("oracle adapter: a vertex block's address is derived from its project and location or given as a gateway's base URL, never both")
	case req.BaseURL == "" && req.Project == "":
		return kind{}, errors.New("oracle adapter: a vertex block needs its project, from which (with its location, global unless named) its address is derived, or a gateway's base URL")
	case req.BaseURL == "":
		if req.Location == "" {
			req.Location = "global"
		}
		base, err := vertexai.BaseURL(req.Project, req.Location)
		if err != nil {
			return kind{}, fmt.Errorf("oracle adapter: %w", err)
		}
		req.BaseURL = base
	}
	switch {
	case len(req.Models) == 0 && !picking:
		return kind{}, fmt.Errorf("oracle adapter: a block of api %s cannot list its service's models, so name a model with --model, or run the command in a terminal to type one; the first is the one the verification asks", k.Name)
	case req.Home == KeyHomeNone:
		return kind{}, fmt.Errorf("oracle adapter: a block of api %s is reached with an API key, so the key's home is external, abcd or keychain, never none", k.Name)
	case req.StreamUsage != nil:
		return kind{}, fmt.Errorf("oracle adapter: %s is refused on a block of api %s: %s", streamUsageKey, k.Name, k.Refuses[streamUsageKey])
	}
	return k, nil
}

// checkConnectKey refuses a request whose home stores a key and that carries
// none, or one the store would refuse, before any call.
func checkConnectKey(req ConnectRequest) error {
	if req.Home != KeyHomeABCD && req.Home != KeyHomeKeychain {
		return nil
	}
	if req.Key == "" {
		return fmt.Errorf("oracle adapter: the %s home stores a key, and none was given", req.Home)
	}
	// The store's own value checks, before the listing and the call rather
	// than after them.
	if err := credential.CheckValue(req.Key); err != nil {
		return err
	}
	// With no home there is nowhere to fit it: the home is what is refused.
	if req.Roots.Home == "" {
		return nil
	}
	return credential.CheckFits(req.KeyName, credential.Choice{Home: req.Home, Value: req.Key, Replace: req.ReplaceKey})
}

// pickModel lists the service's models with the key req holds and asks
// req.Pick for one (spc-2610031241482088, "No --model: list with the key,
// then pick"). The key is the one the verification will use: the value given
// for the abcd and keychain homes, the pointer's value for the external home
// (resolved now, as the walkthrough resolves it again before its call), none
// for a keyless server. Only the ids validModel admits and the denylist does
// not refuse are offered: the adapter keeps ids that carry characters a shell
// acts on, and a picked model is printed and written. The filter is the
// adapter's keep, so its read for the key split across adjacent ids reads the
// ids offered. A listing that fails, a listing with nothing to offer, a pick
// that is cancelled, and a pick of an id that was not offered each return an
// error that says which, and nothing has been written.
func pickModel(ctx context.Context, req ConnectRequest, denylist []DenyEntry, opts []modelapi.Option) (string, error) {
	key := ""
	switch req.Home {
	case KeyHomeABCD, KeyHomeKeychain:
		key = req.Key
	case KeyHomeExternal:
		// The pointer is resolved here for the listing and again by the
		// walkthrough for the verification, so a file pointer's value can
		// change between the two while the person picks: the listing then
		// read with one value and the call verified with another. That is
		// accepted, because nothing wrong persists: the external home stores
		// the pointer, never the value, the verification is the one test of
		// it, and a value that fails the call writes nothing.
		v, err := credential.ResolvePointer(req.Roots.Home, req.KeyName, req.Pointer)
		if err != nil {
			return "", fmt.Errorf("oracle adapter: %w; the models were not listed, and nothing was written", err)
		}
		key = v
	}
	p := Provider{Name: req.Provider, API: req.API, BaseURL: req.BaseURL, Key: req.KeyName, StreamUsage: req.StreamUsage}
	k, err := kindOf(p)
	if err != nil {
		return "", fmt.Errorf("oracle adapter: provider %s: %w; nothing was written", req.Provider, err)
	}
	client, err := k.Open(p, key, opts...)
	if err != nil {
		return "", fmt.Errorf("oracle adapter: provider %s: %w; nothing was written", req.Provider, err)
	}
	lister, ok := client.(modelLister)
	if !ok {
		// A kind that lists no models for its key (Vertex with an API key:
		// express mode documents generateContent, streamGenerateContent and
		// countTokens alone) is asked for a typed name, held to the kind's
		// own model check and the denylist.
		picked, err := req.Pick(ctx, nil)
		if err != nil {
			return "", fmt.Errorf("oracle adapter: provider %s: no model was named (%w), so nothing was written", req.Provider, err)
		}
		if !k.ValidModel(picked) {
			return "", fmt.Errorf("oracle adapter: provider %s: %q is not a model identifier a block of api %s lists, so nothing was written",
				req.Provider, layered.BoundKey(picked), k.Name)
		}
		return picked, nil
	}
	// Only the ids validModel admits and the denylist does not refuse are
	// kept, and the adapter reads the key split across adjacent ids in what
	// is kept, so the ids it checks are the ids offered.
	done := req.progress("asking " + req.Provider + " which models it serves")
	listing, err := lister.Models(ctx, func(id string) bool {
		_, denied := Denied(denylist, id)
		return validModel(id) && !denied
	})
	done()
	var le *openaiapi.ListError
	if errors.As(err, &le) && le.NeedsKey && key != "" {
		// The key it holds was refused (401 or 403): the same refusal as
		// the verification's, so a terminal asks for the key again.
		return "", &VerifyError{BaseURL: req.BaseURL, Status: le.Status, KeyRefused: true,
			err: fmt.Errorf("oracle adapter: provider %s: the model list could not be read, since it refused the key: %w; nothing was written", req.Provider, err)}
	}
	if err != nil {
		return "", fmt.Errorf("oracle adapter: provider %s: the model list could not be read: %w; name a model with --model, and nothing was written",
			req.Provider, err)
	}
	offered := newestFirst(listing.IDs, listing.Created)
	picked, err := req.Pick(ctx, offered)
	if err != nil {
		return "", fmt.Errorf("oracle adapter: provider %s: no model was picked (%w), so nothing was written", req.Provider, err)
	}
	for _, id := range offered {
		if id == picked {
			return picked, nil
		}
	}
	return "", fmt.Errorf("oracle adapter: provider %s: the model picked, %q, is not one the service listed, so nothing was written",
		req.Provider, layered.BoundKey(picked))
}

// configLockFileName is the lock the provider block's write takes, beside
// ~/.abcd.noindex/config.json.
const configLockFileName = ".config.json.lock"

// configLockTimeout bounds the wait for another setup writing the file.
var configLockTimeout = 5 * time.Second

// writeProviderBlock sets oracle.api.<name> in ~/.abcd.noindex/config.json, with
// figures in that name's entry of spending, keeping every other key, written
// atomically at mode 0600. before is that entry as this write found it, nil where
// there was none, for UndoConnect to put back; it must be kept, the entry the
// person agreed to. The file is read, changed and renamed into place under its
// lock (fsutil.WithFileLockIn), so concurrent
// setups never lose each other's blocks, and a block another setup wrote
// after this one's check is refused rather than replaced.
func writeProviderBlock(home, name string, block map[string]any, figures LimitFigures, kept json.RawMessage) (before json.RawMessage, err error) {
	err = editMachineOracle(home, connectEdit(name, block, figures, kept, &before))
	return before, err
}

// writeProviderBlockLocked is the provider block's write under a lock the
// caller holds, through dir.
func writeProviderBlockLocked(home string, dir *os.Root, name string, block map[string]any) error {
	return editMachineOracleLocked(home, dir, providerBlockEdit(name, block))
}

// providerBlockEdit sets oracle.api.<name> to block, refusing a name the file
// already holds.
func providerBlockEdit(name string, block map[string]any) machineEdit {
	return func(origin string, oracleObj, _ map[string]json.RawMessage) error {
		api := map[string]json.RawMessage{}
		if v, ok := oracleObj["api"]; ok {
			if err := json.Unmarshal(v, &api); err != nil || api == nil {
				return fmt.Errorf("oracle adapter: %s: oracle.api is not an object, so the provider block was not written", origin)
			}
		}
		if _, exists := api[name]; exists {
			return fmt.Errorf("oracle adapter: provider %s is already configured in %s; "+
				"abcd never replaces a block unasked, so edit or remove it there to change it", name, origin)
		}
		enc, err := json.Marshal(block)
		if err != nil {
			return err
		}
		api[name] = enc
		oracleObj["api"], err = json.Marshal(api)
		return err
	}
}

// machineEdit changes the two blocks of ~/.abcd.noindex/config.json the adapter
// writes, oracle and spending, in one write; origin names the file.
type machineEdit func(origin string, oracleObj, spending map[string]json.RawMessage) error

// editMachineOracle changes the oracle and spending objects of
// ~/.abcd.noindex/config.json through edit, keeping every other key, written
// atomically at mode 0600 under the file's lock: the provider block's write, the
// routes a setup writes for its uses (uses.go) and the spending figures
// (spending.go) are all made through it.
func editMachineOracle(home string, edit machineEdit) error {
	origin := layered.Config.MachineOrigin()
	rel := abcdhome.Rel(layered.Config.MachineRel)
	// The machine layer refuses a file behind a symlinked ~/.abcd.noindex, so a block
	// written through the link would land wherever it points (a dotfiles
	// checkout) and never be read back.
	// ~/.abcd.noindex is created, judged and opened in one walk relative to home's
	// descriptor, and the lock and the file are reached through it, so a link
	// swapped in after the judgement is refused rather than written through
	// (iss-2609281310017733).
	dir, err := fsutil.EnsureHomeScope(home, path.Dir(rel), abcdhome.DirMode)
	if errors.Is(err, fsutil.ErrHomeScopeSymlinked) {
		return fmt.Errorf("oracle adapter: the provider block was not written to %s: %v", origin, err)
	}
	if err != nil {
		return fmt.Errorf("oracle adapter: %s could not be created, so the provider block was not written", abcdhome.Display())
	}
	defer dir.Close()
	err = fsutil.WithFileLockIn(dir, configLockFileName, configLockTimeout, func() error {
		return editMachineOracleLocked(home, dir, edit)
	})
	switch {
	case errors.Is(err, fsutil.ErrLockContention):
		return fmt.Errorf("oracle adapter: %s is being written by another abcd, so the provider block was not written; retry", origin)
	case errors.Is(err, fsutil.ErrLockPathUnsafe):
		// A retry cannot cure a symlinked or non-regular lock, so the
		// refusal names it rather than reading as contention.
		return fmt.Errorf("oracle adapter: the lock %s is not a regular file (a symlink, or something else), so it is refused and the provider block was not written; remove it, and the next setup creates it afresh", abcdhome.Display(configLockFileName))
	}
	return err
}

// editMachineOracleLocked is editMachineOracle's read, change and write, run
// under the file's lock. What it is about to write is read first, as every
// later command reads the file, and where that read refuses it nothing is
// written, so a writer here cannot leave behind a file every command rejects.
func editMachineOracleLocked(home string, dir *os.Root, edit machineEdit) error {
	origin := layered.Config.MachineOrigin()
	rel := abcdhome.Rel(layered.Config.MachineRel)
	// Read through dir, the directory the write below goes through, never by
	// walking ~/.abcd.noindex again: a same-uid swap of ~/.abcd.noindex between the two walks
	// would otherwise read one directory's file and write it, with the new
	// block, into the other (iss-2609290300313698).
	raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(dir, home, rel, layered.MaxFileBytes, 0)
	switch {
	case refusal == fsutil.DeclarationAbsent && errors.Is(err, os.ErrNotExist):
	case refusal != fsutil.DeclarationOK || err != nil:
		return fmt.Errorf("oracle adapter: %s could not be read safely, so the provider block was not written", origin)
	}
	body, err := editedMachineOracle(origin, raw, edit)
	if errors.Is(err, errNothingToWrite) {
		return nil
	} else if err != nil {
		return err
	}
	// The machine's own file alone is judged here: a repository's layer adds
	// nothing a writer of this file could put right.
	if err := readProposed(layered.Roots{Home: home}, body); err != nil {
		return fmt.Errorf("oracle adapter: %s was not written, since every later command would refuse it: %w", origin, err)
	}
	if err := fsutil.WriteFileAtomicInRoot(dir, path.Base(rel), body, 0o600); err != nil {
		return fmt.Errorf("oracle adapter: %s could not be written, so the provider block was not written", origin)
	}
	return nil
}

// editedMachineOracle is the bytes a write of edit would put in the machine's
// file, which now holds raw (nil for no file), and errNothingToWrite, or the
// edit's own refusal, where it would write nothing.
func editedMachineOracle(origin string, raw []byte, edit machineEdit) ([]byte, error) {
	root := map[string]json.RawMessage{}
	if raw != nil {
		// The bytes re-read under the lock are the ones the rewrite trusts, so
		// they meet LoadAPI's duplicate-key check again: a key named twice would
		// otherwise collapse last-wins here and be rewritten without its other
		// spelling (iss-2609261312108500).
		if err := jsonstrict.NoDuplicateKeys(raw); err != nil {
			return nil, fmt.Errorf("oracle adapter: %s is refused: %v; the provider block was not written", origin, err)
		}
		if err := json.Unmarshal(raw, &root); err != nil || root == nil {
			return nil, fmt.Errorf("oracle adapter: %s is not a JSON object, so the provider block was not written", origin)
		}
	}
	oracleObj := map[string]json.RawMessage{}
	if v, ok := root["oracle"]; ok {
		if err := json.Unmarshal(v, &oracleObj); err != nil || oracleObj == nil {
			return nil, fmt.Errorf("oracle adapter: %s: oracle is not an object, so the provider block was not written", origin)
		}
	}
	spending := map[string]json.RawMessage{}
	if v, ok := root[spendingKey]; ok {
		if err := json.Unmarshal(v, &spending); err != nil || spending == nil {
			return nil, fmt.Errorf("oracle adapter: %s: %s is not an object, so nothing was written", origin, spendingKey)
		}
	}
	if err := edit(origin, oracleObj, spending); err != nil {
		return nil, err
	}
	var err error
	if root["oracle"], err = json.Marshal(oracleObj); err != nil {
		return nil, err
	}
	if len(spending) == 0 {
		delete(root, spendingKey)
	} else if root[spendingKey], err = json.Marshal(spending); err != nil {
		return nil, err
	}
	body, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

// AdapterExplanation is what the adapter is, what abcd would use it for and
// what works without it (criterion 6), in the words every surface uses: the
// ahoy gap, `abcd ahoy --providers` and the plugin page.
const AdapterExplanation = "An aggregator (OpenRouter, for one) serves many vendors' models behind one " +
	"OpenAI-compatible address and one key, and a local OpenAI-compatible server is reached the same way. " +
	"abcd would use one for decision models and cheap judgements pointed at it by name, and only for the models its " +
	"list names: a model the person does not list, a frontier model included, is never asked for, " +
	"and the record shows what answered. " +
	"Everything works without one: with no provider configured, " +
	"every delegated step runs on the host."

// KeyHomesProse is the prose above the choice of the key's home (criterion 8):
// the credential store's, which recommends the keychain in the prose and never
// as a marked option.
var KeyHomesProse = credential.HomesProse

// providerService is the credential walkthrough's service for a provider's
// key: what it unlocks, what works without it, and the adapter's own
// verification call, one short exchange with the first model listed. The
// call's record is written to rec when rec is non-nil.
//
// setup is non-nil for a setup's verification (Connect), the one place a
// call is asked twice: when p's block does not say whether to ask for usage
// in the stream and the server refuses the request that asked (HTTP 400 or
// 422, openaiapi.ErrUsageRefused), the call is asked once more without it,
// and *setup is set when that succeeds, for the block to say so. With setup
// nil (a configured provider's key verified again) a refusal is never
// retried and names the block's setting, as an ordinary call's does. Neither
// reads the generation record back, even on a block that sets
// read_generation.
func providerService(p Provider, denylist []DenyEntry, rec *CallRecord, setup *bool, opts ...modelapi.Option) credential.Service {
	return credential.Service{
		Name:      p.Key,
		Unlocks:   "calls to the model provider " + p.Name + " at " + p.BaseURL + ", for the models its allowlist names",
		WithoutIt: "everything: every delegated step runs on the host",
		Verify: func(ctx context.Context, key string) error {
			// The verification's own bounds come first, so a caller's option
			// replaces them.
			bounded := append([]modelapi.Option{modelapi.WithTimeout(verifyTimeout), modelapi.WithFirstByteTimeout(verifyTimeout)}, opts...)
			verify := func(p Provider) error {
				// The verification never reads the generation record back,
				// whatever the block says: its answer is discarded, so the
				// readback would be one request more for nothing.
				p.ReadGeneration = false
				_, r, err := complete(ctx, p, key, p.Models[0], verifyBrief,
					Settings{"max_tokens": json.RawMessage(`16`)}, nil, denylist, bounded...)
				r.Credential = p.Key
				if rec != nil {
					*rec = r
				}
				return err
			}
			err := verify(p)
			switch {
			case err == nil:
				return nil
			case setup == nil:
				return withStreamUsageSetting(err, p.Name)
			case p.StreamUsage == nil && errors.Is(err, openaiapi.ErrUsageRefused):
				off := false
				without := p
				without.StreamUsage = &off
				if err := verify(without); err != nil {
					return fmt.Errorf("%w; the verification was asked once more without %s after a first refusal, and was refused again",
						err, openaiapi.StreamUsageField)
				}
				*setup = true
				return nil
			case errors.Is(err, openaiapi.ErrStreamUsage):
				// The setup was told to ask, and the server refused the
				// field by name.
				return fmt.Errorf("%w; if this server does not take %s, run the setup again with --stream-usage=false, "+
					"and the block it writes sends its calls without it", err, openaiapi.StreamUsageField)
			}
			return err
		},
	}
}

// CredentialService is the walkthrough's service for the credential name, when
// a configured provider names it as its key: the walkthrough then verifies a
// key with that provider's own call. A name no provider names is not the
// adapter's. The configuration read's diagnostics come back beside it, for the
// front door to print on stderr, whether or not a provider names the name.
func CredentialService(roots layered.Roots, name string) (credential.Service, bool, []string, error) {
	cfg, err := LoadAPI(roots)
	if err != nil {
		return credential.Service{}, false, nil, err
	}
	for _, p := range cfg.Providers() {
		if p.Key == name && len(p.Models) > 0 {
			return providerService(p, cfg.denylist, nil, nil), true, cfg.Diagnostics, nil
		}
	}
	return credential.Service{}, false, cfg.Diagnostics, nil
}
