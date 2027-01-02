package cli

// ahoy_connect.go is the front door of the OpenAI-compatible API adapter
// (itd-2609081951381895): `abcd ahoy --providers`, the read that explains the
// adapter, lists what is configured and says where a key can live, and
// `abcd ahoy connect <provider>`, the write that verifies a provider with one
// call and then stores its block and its key. Its --guide form
// (ahoy_connect_guide.go) writes nothing and ends by printing that command.
//
// The key arrives on stdin, or from the keychain at the person's own
// choice, and nowhere else: never as a flag (a process listing and a shell
// history keep argv), and never at a prompt that echoes (the install
// prompter echoes every answer into its transcript, and a host's question
// tool would put it in an agent's context). Piped, it is read whole; at a
// terminal it is read on hidden input (term.ReadHiddenBack), echo off, after
// one line on stderr (spc-2610031241482088, step 2). A key the keychain
// already holds under the name is used only when the person picks it at
// their terminal, from a list that names the host it will be sent to; off a
// terminal, and with --json, it is never reused, and one that another
// configured provider's block reads is never offered. A saved key is
// replaced only on the person's yes at their terminal. The key is not
// printed, not logged and not part of any error.
//
// --use, which work the provider takes, is the person's choice, and it is
// refused off a terminal, writing nothing. That is a mistake filter in
// adr-42's sense, not a wall: a process with a pseudo-terminal passes it,
// and one that can run the platform's keychain tool or edit the
// configuration needs no abcd verb at all.
//
// With no --model, at a terminal (stdin, stdout and stderr all terminals, the
// letter adr-49 sets for drawing), the setup lists the service's models with
// the key, the person picks one in the plain-Terminal list, and a real
// completion to it verifies the connection before anything is written. Off a
// terminal a run with no --model is refused, naming both ways on.
//
// --api vertex sets up Gemini on Vertex AI (spc-2612081304326083 step 5): the
// address is derived from --project and --location (global unless named), or
// given as a gateway's --base-url, never both; --model is required, since the
// kind lists no models, and is refused before the key is asked; --home none,
// --stream-usage and --guide are refused. The key arrives as above, on stdin
// alone, and is kept in its home; the block is written naming api vertex.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// dispatchNote is what a configured provider does to a delegated step: a verb
// whose agent's role points at it sends the step there itself, a provider that
// holds a key takes only the self-contained agents (ruling DR5) and, beside
// them, a build's connected review, and no provider is sent the audit of one
// intent.
var dispatchNote = "a delegating verb whose agent's oracle.roles entry points at a provider sends the step there itself " +
	"and ingests the answer, and every other step runs on the host; a provider whose block names a key takes only " +
	"self-contained agents (" + strings.Join(oracle.SelfContained(), ", ") + "), under ruling DR5 of 2026-09-29, " +
	"with one exception, a build's connected review (oracle.connected_review), which sends a change's files to a vertex " +
	"provider listed in oracle.bundled_context_providers in " + abcdhome.Display("config.json") + "; that list admits no " +
	"other file-reading agent yet; the audit of one intent is sent to no provider, keyed or not, since its request " +
	"does not carry the delivered code, so it runs on the host with --route intent-auditor=host-decides"

// providerView is one configured provider as the board shows it: the block,
// whether its key resolves and the home it resolves from (never the key).
type providerView struct {
	oracle.Provider
	KeyState string `json:"key_state"`
	KeyHome  string `json:"key_home,omitempty"`
	// Where the block has spending figures, the three below say of them what the
	// setup's JSON does (otherLimits): what they do today, the environment
	// variable its key is kept in, by name alone, and the prices of its models.
	LimitsNote  string      `json:"limits_note,omitempty"`
	KeyVariable string      `json:"key_variable,omitempty"`
	Prices      *pricesView `json:"prices,omitempty"`
}

// providersBoard is `ahoy --providers`.
type providersBoard struct {
	Explanation string                `json:"explanation"`
	Providers   []providerView        `json:"providers"`
	Denylist    []oracle.DenyEntry    `json:"denylist"`
	Routes      []oracle.PointedRoute `json:"routes"`
	KeyHomes    string                `json:"key_homes"`
	Homes       []string              `json:"homes"`
	Setup       string                `json:"setup"`
	Dispatch    string                `json:"dispatch"`
	Diagnostics []string              `json:"diagnostics"`
}

// setupExample is the walkthrough's command, the key piped in.
const setupExample = "abcd ahoy connect openrouter --base-url https://openrouter.ai/api/v1 " +
	"--model typesafe/jev-1.13 --home abcd < <a file holding only the key>"

// runAhoyProviders is `ahoy --providers`. It writes nothing and makes no call.
func runAhoyProviders(cmd *cobra.Command, cwd string, asJSON bool) error {
	roots, notes := layered.RootsFor(cwd)
	for _, n := range notes {
		fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
	}
	cfg, err := oracle.LoadAPI(roots)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd ahoy --providers: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))}
	}
	b := providersBoard{
		Explanation: oracle.AdapterExplanation,
		Providers:   []providerView{},
		Denylist:    cfg.Denylist(),
		Routes:      cfg.Routes(),
		KeyHomes:    oracle.KeyHomesProse,
		Homes:       oracle.KeyHomes(),
		Setup:       setupExample,
		Dispatch:    dispatchNote,
		Diagnostics: append([]string{}, cfg.Diagnostics...),
	}
	if b.Routes == nil {
		b.Routes = []oracle.PointedRoute{}
	}
	if b.Denylist == nil {
		b.Denylist = []oracle.DenyEntry{}
	}
	for _, p := range cfg.Providers() {
		state, home := keyState(roots.Home, p.Key)
		v := providerView{Provider: p, KeyState: state, KeyHome: home}
		if p.DailyLimitUSD != nil || p.WeeklyLimitUSD != nil || p.MonthlyLimitUSD != nil || p.RunLimitUSD != nil || len(p.UnusableLimits) > 0 {
			v.LimitsNote, v.KeyVariable, v.Prices = limitsNoteOf(p), keyVariable(roots.Home, p.Key), pricesOf(p)
		}
		b.Providers = append(b.Providers, v)
	}
	return render(cmd.OutOrStdout(), asJSON, b, func(w io.Writer) {
		line := func(s string) { fmt.Fprintf(w, "  %s\n", termsafe.Sanitize(s)) }
		fmt.Fprintln(w, "abcd ahoy --providers")
		line(b.Explanation)
		if len(b.Providers) == 0 {
			line("providers: none configured, so every delegated step runs on the host")
		}
		for _, p := range b.Providers {
			name := p.Name
			if p.API != "" {
				name += " (api " + p.API + ")"
			}
			key := "no key"
			if p.Key != "" {
				key = "key " + p.Key + " (" + p.KeyState + ")"
				if p.KeyHome != "" {
					key = "key " + p.Key + " (" + p.KeyState + ", " + p.KeyHome + " home)"
				}
			}
			line(fmt.Sprintf("provider %s: %s, %s, models %s", name, p.BaseURL, key, strings.Join(p.Models, ", ")))
			// One fault can stand for every figure of an entry, and is said once.
			var faults []string
			for _, u := range p.UnusableLimits {
				faults = append(faults, u.Error())
			}
			slices.Sort(faults)
			for _, fault := range slices.Compact(faults) {
				line(fault)
			}
			if len(faults) > 0 {
				line("provider " + p.Name + ": " + limitsNoteOf(p.Provider))
			}
		}
		deny := make([]string, len(b.Denylist))
		for i, e := range b.Denylist {
			deny[i] = e.Pattern + " (" + e.Origin + ")"
		}
		if len(deny) == 0 {
			line("denylist (oracle.denylist): none written; a provider serves only the models it lists")
		} else {
			line("denylist (oracle.denylist), which refuses a model even when a provider lists it: " + strings.Join(deny, ", "))
		}
		// Route spells a judgement route as the configuration does, so a
		// shadow route never reads as the bare form that turns a type on.
		for _, r := range b.Routes {
			line(fmt.Sprintf("%s %s -> %s (%s)", r.Kind, r.Name, r.Target.Route(), r.Target.Origin))
		}
		for _, d := range b.Diagnostics {
			line(d)
		}
		line(b.KeyHomes)
		line("set one up, the key piped in on stdin and never typed at a prompt: " + b.Setup)
		line(b.Dispatch + ".")
	})
}

// printConfigDiagnostics says the provider configuration read's non-fatal
// reports (oracle.APIConfig.Diagnostics: a route skipped, and why) on w, one
// line each. It is the one printer every front door that reads the
// configuration and is not the board uses, so a skipped route is said the
// same way wherever it is met.
func printConfigDiagnostics(w io.Writer, diagnostics []string) {
	for _, d := range diagnostics {
		fmt.Fprintf(w, "abcd %s\n", termsafe.Sanitize(fsutil.RedactHome(d)))
	}
}

// keyState says whether a named credential resolves through the store, and
// from which home: set, not set, refused (the store is unsafe), or none for a
// keyless provider. Never the value.
func keyState(home, name string) (state, from string) {
	if name == "" {
		return "none", ""
	}
	_, err := credential.Store(home).Resolve(name)
	switch {
	case err == nil:
		from, _ = credential.Where(home, name)
		return "set", from
	case errors.Is(err, credential.ErrNotSet):
		return "not set", ""
	}
	return "refused: " + err.Error(), ""
}

// newAhoyConnectCommand builds `ahoy connect <provider>`.
func newAhoyConnectCommand(asJSON *bool) *cobra.Command {
	var baseURL, home, keyName, resume, answer, api, project, location, use, limitsTo string
	var guide, streamUsage, clearLimits bool
	var limitsGiven func() []givenLimit
	var models []string
	var ptr credential.Pointer
	cmd := &cobra.Command{
		Use:  "connect [<provider>]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// A --env or --file no pointer takes ends the call here.
			for _, f := range []struct {
				name, value string
				check       func(string) error
			}{{"env", ptr.Env, credential.CheckEnvName}, {"file", ptr.File, credential.CheckFilePath}} {
				if !cmd.Flags().Changed(f.name) {
					continue
				}
				if err := f.check(f.value); err != nil {
					return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+err.Error()+"; nothing was written")
				}
			}
			if api != "" && !slices.Contains(oracle.Kinds(), api) {
				return &exitError{Code: 2, Msg: fmt.Sprintf("abcd ahoy connect: --api %s is not one of %s",
					termsafe.Sanitize(layered.BoundKey(api)), strings.Join(oracle.Kinds(), " | "))}
			}
			vertex := api == oracle.KindVertex
			if guide && (vertex || project != "" || location != "") {
				return &exitError{Code: 2, Msg: "abcd ahoy connect --guide: the guide sets up an OpenAI-compatible provider alone; " +
					"a vertex block is set up by the command itself, `abcd ahoy connect <provider> --api vertex --project <project> " +
					"[--location <location>] --model <model> --home <home>`, run in a terminal"}
			}
			if guide {
				return runConnectGuide(cmd, args, baseURL, resume, cmd.Flags().Changed("answer"), answer, *asJSON)
			}
			if resume != "" || cmd.Flags().Changed("answer") {
				return &exitError{Code: 2, Msg: "abcd ahoy connect: --resume and --answer take the guided setup's next turn; add --guide"}
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			roots, notes := layered.RootsFor(cwd)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			// Picking draws a list, so it needs what drawing needs: every
			// stream a terminal (adr-49).
			atTerminal := connectIsTerminal(cmd.InOrStdin()) && connectIsTerminal(cmd.OutOrStdout()) &&
				connectIsTerminal(cmd.ErrOrStderr())
			useGiven := cmd.Flags().Changed("use")
			provider := ""
			if len(args) > 0 {
				provider = args[0]
			}
			// A vertex block lists no models for its key, so at a terminal its
			// model is typed, and off one the setup's own refusal
			// (oracle.CheckConnect) names --model.
			limits := limitsGiven()
			var besideStray []string
			cmd.Flags().Visit(func(f *pflag.Flag) {
				if f.Name != "limits-to" && f.Name != "clear-limits" && f.Name != "json" {
					besideStray = append(besideStray, f.Name)
				}
			})
			strayGiven := cmd.Flags().Changed("limits-to") || clearLimits
			if clearLimits && cmd.Flags().Changed("limits-to") {
				besideStray = append(besideStray, "limits-to")
			}
			if len(models) == 0 && !atTerminal && !vertex && !useGiven && len(limits) == 0 && !strayGiven && provider != "" {
				return &exitError{Code: 2, Msg: "abcd ahoy connect: no model is named; name one with --model, " +
					"or run the command in a terminal to pick one from the models the service lists"}
			}
			req := oracle.ConnectRequest{Roots: roots, Provider: provider, API: api, BaseURL: baseURL, Project: project, Location: location,
				Models: models, Home: home, KeyName: keyName, Pointer: ptr}
			// Unset, the setup asks for usage in the stream and settles the
			// block's stream_usage itself when the server refuses it.
			if cmd.Flags().Changed("stream-usage") {
				req.StreamUsage = &streamUsage
			}
			r := &connectRun{cmd: cmd, req: req, asJSON: *asJSON, atTerminal: atTerminal, use: use, useGiven: useGiven,
				limits: limits, strayGiven: strayGiven, limitsTo: limitsTo, clearLimits: clearLimits, besideStray: besideStray,
				args: args, apiGiven: cmd.Flags().Changed("api")}
			return r.run()
		},
	}
	enumFlag(cmd.Flags(), &api, "api", "", "the provider's API kind: ", oracle.Kinds(),
		"; omitted, openai, an OpenAI-compatible service at --base-url; vertex is Gemini on Vertex AI with a Vertex API key, its address derived from --project and --location")
	cmd.Flags().StringVar(&baseURL, "base-url", "", "the provider's base URL: https, or http to a server on this machine; "+
		"for --api vertex, a gateway's address of a Vertex shape, in place of --project and --location")
	cmd.Flags().StringVar(&project, "project", "", "with --api vertex: the Google Cloud project id (6 to 30 lower case letters, digits and -, a letter first and no - last) the address is derived from")
	cmd.Flags().StringVar(&location, "location", "", "with --api vertex: the Vertex location the address is derived from, global (the default) or a region such as europe-west4")
	cmd.Flags().StringArrayVar(&models, "model", nil, "a model the provider may serve, repeated for each (the first allowlist; the verification call asks for the first); "+
		"omitted at a terminal, the service's models are listed with the key and you pick one; required with --api vertex, which lists no models; "+
		"a route "+abcdhome.Display("config.json")+" already holds to this provider must name one of them, or nothing is written")
	enumFlag(cmd.Flags(), &home, "home", "", "where the key lives: ", oracle.KeyHomes(),
		"; external reads --env, or --file and --field; abcd reads it from stdin, hidden at a terminal, into the owner-only "+credential.StorePath+
			"; keychain reads it from stdin, hidden at a terminal, into the platform keychain; none is a server that takes no key")
	cmd.Flags().StringVar(&use, "use", "", "what the provider is used for, comma-separated: "+strings.Join(oracle.UseNames(), ", ")+
		" (cold readings, release notes, the drain's checks), or none; written as routes to its first model in "+abcdhome.Display("config.json")+
		"; on a provider already configured, changes only its uses, with no key and no call; a provider that holds a key takes readings and drain alone; the person's own choice, so refused off a terminal")
	limitsGiven = addLimitFlags(cmd)
	cmd.Flags().StringVar(&limitsTo, "limits-to", "", "give the limits kept under <provider>, a name no provider has any more, to the provider named here, which must have none of its own; "+
		"starts no setup, and takes no other flag; the person's own choice, so refused off a terminal")
	cmd.Flags().BoolVar(&clearLimits, "clear-limits", false, "take out the limits kept under <provider>, a name no provider has any more; "+
		"starts no setup, and takes no other flag; the person's own choice, so refused off a terminal")
	cmd.Flags().StringVar(&keyName, "key", "", "the credential's name (default: the provider's name)")
	cmd.Flags().BoolVar(&streamUsage, "stream-usage", true, "whether calls ask the server for usage in the stream ("+openaiapi.StreamUsageField+"), written into the block as stream_usage; "+
		"omitted, the verification asks, and a server that refuses it is asked once more without it and the block is written with false; refused with --api vertex, with either value")
	pointerFlags(cmd, &ptr)
	cmd.Flags().BoolVar(&guide, "guide", false, "work the values out one question a turn and print the command to paste into a terminal; writes nothing, and the provider name is optional")
	cmd.Flags().StringVar(&resume, "resume", "", "with --guide: the last turn's resume object, or - to read it from stdin")
	cmd.Flags().StringVar(&answer, "answer", "", "with --guide and --resume: the answer to the question the resume object leaves open")
	return cmd
}

// readKey reads a piped key from stdin for ahoy credential, as it always
// has: one trailing line ending is the pipe's own and is dropped, and
// nothing else is trimmed or refused here, so the store's own value check
// judges the rest. ahoy connect reads through readKeyTrimmed instead.
func readKey(in io.Reader) (string, error) {
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		return "", errors.New("the key is read only when it is piped in on stdin, and stdin is a terminal; " +
			"pipe it in from a file or a variable instead (" + setupExample + ")")
	}
	raw, err := io.ReadAll(io.LimitReader(in, credential.MaxValueBytes+3))
	if err != nil {
		return "", errors.New("the key could not be read from stdin")
	}
	key := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	if key == "" {
		return "", errors.New("the chosen home stores a key, and none arrived on stdin; pipe it in (" + setupExample + ")")
	}
	return key, nil
}

// readKeyTrimmed reads a piped key from stdin. One trailing line ending is
// the pipe's own; past it, white space at either end is trimmed, since a
// key never carries it and a paste often does (iss-2612111650057157), and
// trimmed says so. White space inside the key is refused (errInnerSpace).
// It reads no terminal: ahoy connect reads the key hidden there
// (readConnectKey) and calls this only off one, so a terminal is refused
// naming the pipe it needs.
func readKeyTrimmed(in io.Reader) (key string, trimmed bool, err error) {
	if f, ok := in.(*os.File); ok && term.IsTerminal(f) {
		return "", false, errors.New("the key is read only when it is piped in on stdin, and stdin is a terminal; " +
			"pipe it in from a file or a variable instead (" + setupExample + ")")
	}
	raw, err := io.ReadAll(io.LimitReader(in, credential.MaxValueBytes+3))
	if err != nil {
		return "", false, errors.New("the key could not be read from stdin")
	}
	key, trimmed = trimKey(strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r"))
	if key == "" {
		return "", false, errors.New("the chosen home stores a key, and none arrived on stdin; pipe it in (" + setupExample + ")")
	}
	if innerSpace(key) {
		return "", false, errInnerSpace
	}
	return key, trimmed, nil
}

// trimKey trims the white space at either end of a key, reporting whether
// there was any.
func trimKey(s string) (string, bool) {
	t := strings.TrimSpace(s)
	return t, t != s
}

// errInnerSpace refuses a key with white space inside it, which a key never
// holds: trimming takes what a paste carries at its ends, never the middle.
var errInnerSpace = errors.New("the key holds white space inside it, which a key never does, so nothing was sent; paste the key alone")

// innerSpace reports whether key holds white space.
func innerSpace(key string) bool { return strings.ContainsFunc(key, unicode.IsSpace) }

// readConnectKey reads the key for the setup of provider: piped, as
// readKeyTrimmed reads it; at a terminal, on hidden input, after one line on
// stderr saying so, trimmed the same way. An empty answer is refused as an
// empty pipe is. Ctrl-C during the paste is term.ErrInterrupted, the
// terminal restored.
func readConnectKey(cmd *cobra.Command, provider string) (string, bool, error) {
	return readConnectKeyAfter(cmd, fmt.Sprintf("  Paste the key for %s, then Enter. It is never shown.", termsafe.Sanitize(provider)))
}

// readConnectKeyAfter is readConnectKey with the prompt line given: the
// setup's own screen titles the step and says the rest in grey.
func readConnectKeyAfter(cmd *cobra.Command, prompt string) (string, bool, error) {
	in := cmd.InOrStdin()
	if !connectIsTerminal(in) {
		return readKeyTrimmed(in)
	}
	errOut := cmd.ErrOrStderr()
	if _, err := fmt.Fprintln(errOut, prompt); err != nil {
		return "", false, err
	}
	// Keys typed during a wait never become part of the key.
	if f, ok := in.(*os.File); ok {
		_ = term.DiscardInput(f)
	}
	raw, err := connectReadHidden(in, errOut)
	if err != nil {
		return "", false, err
	}
	key, trimmed := trimKey(raw)
	if key == "" {
		return "", false, errors.New("the chosen home stores a key, and none was pasted; run the command again and paste it, or pipe it in (" + setupExample + ")")
	}
	if innerSpace(key) {
		return "", false, errInnerSpace
	}
	return key, trimmed, nil
}

// errPickLater is the picker's decide later: no model was picked, so the
// setup ends with nothing written.
var errPickLater = errors.New("you chose to decide later; run the command again to pick")

// The terminal seams of `ahoy connect`: whether a stream is a terminal, the
// hidden read of the key, and the picker. Tests replace them, since a test's
// streams are buffers.
var (
	connectIsTerminal = func(s any) bool {
		if w, ok := s.(io.Writer); ok {
			s = streamOf(w) // a --json stdout's next-steps wrapper (next_steps.go)
		}
		f, ok := s.(*os.File)
		return ok && term.IsTerminal(f)
	}
	connectReadHidden = func(in io.Reader, out io.Writer) (string, error) {
		f, ok := in.(*os.File)
		if !ok {
			return "", errors.New("hidden input needs a terminal, and stdin is not one")
		}
		// ESC alone goes back a step (term.ErrBack); a paste keeps every
		// byte it carries.
		return term.ReadHiddenBack(f, out)
	}
	connectPick = terminalPick
)

// pickQuestion is the model question over the listed ids, each offered once
// in the service's order: the list refuses two choices with one value, and a
// service may list an id twice. Which ids sit side by side is judged before
// this (the adapter's split-key check), so dropping a repeat moves nothing
// the person has not been cleared to see.
func pickQuestion(host string, ids []string) question.Ask {
	seen := make(map[string]bool, len(ids))
	choices := make([]question.Option, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			choices = append(choices, question.Option{Value: id, Label: id})
		}
	}
	return question.Ask{Questions: []question.Question{{
		ID:   "model",
		Chip: "Setup",
		Material: []question.Block{{Kind: question.KindParagraph,
			Text: fmt.Sprintf("%s lists %d models. Type part of a name to narrow the list.", host, len(choices))}},
		Ask:  "Which model should abcd verify and set up?",
		List: &question.List{Choices: choices},
		// No listed id can take this value: validModel admits no '#'.
		Later: question.Option{Value: "#later", Label: "Decide later",
			Meaning: "Nothing is set up or written; run the command again to pick."},
	}}}
}

// shortListLen is how many of the newest models the first list shows.
const shortListLen = 5

// allModelsValue is the value of the short list's last row, which opens the
// whole list. No listed id can take it: validModel admits no '#'.
const allModelsValue = "#all"

// shortPickQuestion is the first model question over a long listing: the
// newest few, newest first, and one row that opens them all.
func shortPickQuestion(ids []string) question.Ask {
	a := pickQuestion("", ids[:shortListLen])
	q := &a.Questions[0]
	q.Material = []question.Block{{Kind: question.KindParagraph, Text: "Newest first."}}
	q.Ask = "Which model?"
	q.List.Choices = append(q.List.Choices, question.Option{Value: allModelsValue, Label: fmt.Sprintf("All models (%d)…", len(ids))})
	return a
}

// typedModelQuestion asks for a model's name, typed: the kind lists no
// models for its key.
func typedModelQuestion() question.Ask {
	return question.Ask{Questions: []question.Question{{
		ID:   "model",
		Chip: "Setup",
		Material: []question.Block{{Kind: question.KindParagraph,
			Text: "Vertex lists no models for an API key, so type the model's name, gemini-3.8-flash for one."}},
		Ask:   "Which model?",
		Typed: "Type the model's name",
		Later: question.Option{Value: "#later", Label: "Decide later",
			Meaning: "Nothing is set up or written; run the command again to pick."},
	}}}
}

// terminalPick is the picker the setup offers at a terminal: the
// plain-Terminal long list over the listed ids, typing to narrow
// (spc-2610030911534855), drawn on stderr. Over more than a few ids it first
// shows the newest few (the ids arrive newest first) and a row opening the
// whole list. With no ids (a kind that lists none for its key) it asks for a
// typed name. Ctrl-C is ask.ErrInterrupted; decide later is errPickLater.
func terminalPick(cmd *cobra.Command, roots layered.Roots, baseURL string, above func() []string) func(context.Context, []string) (string, error) {
	return func(_ context.Context, ids []string) (string, error) {
		in, ok := cmd.InOrStdin().(*os.File)
		if !ok {
			return "", errors.New("the list needs a terminal, and stdin is not one")
		}
		host := baseURL
		if u, err := url.Parse(baseURL); err == nil && u.Host != "" {
			host = u.Host
		}
		t := ask.Terminal{In: in, Out: cmd.ErrOrStderr(), Getenv: os.Getenv,
			Mode: term.ResolveColorMode(os.Getenv, false), ASCII: !term.UTF8Locale(os.Getenv), Roots: roots}
		put := func(a question.Ask) (string, error) {
			// Under a setup's answers, the list draws them above it, goes
			// back on ESC and leaves no record line, as every step does.
			if above != nil {
				t.Above, t.Back, t.Erase = above(), true, true
			}
			got, err := t.Put(a)
			switch {
			case err != nil:
				return "", err
			case len(got) != 1 || got[0].Later:
				return "", errPickLater
			}
			return got[0].Value, nil
		}
		switch {
		case len(ids) == 0:
			return put(typedModelQuestion())
		case len(ids) > shortListLen+1:
			// ESC in the whole list returns to the newest few.
			for {
				v, err := put(shortPickQuestion(ids))
				if err != nil || v != allModelsValue {
					return v, err
				}
				v, err = put(pickQuestion(host, ids))
				if !errors.Is(err, ask.ErrBack) {
					return v, err
				}
			}
		}
		return put(pickQuestion(host, ids))
	}
}
