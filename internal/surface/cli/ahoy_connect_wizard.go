package cli

// ahoy_connect_wizard.go asks, in a terminal, only for what the flags leave
// out (the Connect lab, frozen as connect-mock-v1-final): the kind, the name,
// the project and location of a vertex block or the address of an
// OpenAI-compatible one, where the key lives, the key, and then (through the
// setup itself) the model and the uses. Every screen draws the answers so
// far as a tree above the question, grey, a flag's value with its flag; the
// step being asked shows its placeholder in blue. A choice is the shared
// arrow-key list (ask.Terminal), a text a typed line, the key hidden. ESC
// goes back to the step asked before; from the first it cancels, and nothing
// is written.

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/vertexai"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// The setup's steps, in the order they are asked.
const (
	stepKind     = "kind"
	stepName     = "name"
	stepProject  = "project"
	stepLocation = "location"
	stepAddress  = "address"
	stepHome     = "home"
	stepEnv      = "env"
	stepKey      = "key"
	stepModel    = "model"
	stepUse      = "use"
)

// Where an answer came from.
const (
	fromAsked   = "asked"
	fromDefault = "default"
	fromGiven   = "given"
)

// errCancelled is ESC at the first step asked: nothing is written.
var errCancelled = errors.New("cancelled")

// wizardAnswer is one step's value and where it came from: a flag's name, a
// default, the positional argument, or asked.
type wizardAnswer struct {
	value, from string
}

// connectWizard is a terminal setup's answers.
type connectWizard struct {
	r    *connectRun
	vals map[string]wizardAnswer
	// keyShown is the Key row's value: "pasted · N characters", or the key
	// saved in the keychain.
	keyShown string
	// errLine is a refusal of the last answer, drawn above the question
	// asked again.
	errLine string
	// noSaved asks for a fresh paste even where the keychain holds a key:
	// the saved one was refused.
	noSaved bool
	// beforeKey refuses, before the key is asked, a setup that could not
	// finish whatever the key.
	beforeKey func() error
}

// newConnectWizard reads what the flags answered.
func newConnectWizard(r *connectRun, args []string, apiGiven bool) *connectWizard {
	w := &connectWizard{r: r, vals: map[string]wizardAnswer{}}
	q := &r.req
	set := func(step, value, from string) {
		if value != "" {
			w.vals[step] = wizardAnswer{value, from}
		}
	}
	switch {
	case apiGiven:
		kind := q.API
		if kind == "" {
			kind = oracle.KindOpenAI
		}
		set(stepKind, kind, "--api")
	case q.BaseURL != "":
		set(stepKind, oracle.KindOpenAI, "--base-url")
	}
	if len(args) > 0 {
		set(stepName, args[0], fromGiven)
	} else if k, ok := w.vals[stepKind]; ok && k.from != fromAsked {
		set(stepName, defaultName(k.value), fromDefault)
	}
	set(stepProject, q.Project, "--project")
	set(stepLocation, q.Location, "--location")
	if w.kind() == oracle.KindVertex && q.Location == "" && q.BaseURL == "" && (q.Project != "" || apiGiven) {
		set(stepLocation, "global", fromDefault)
	}
	set(stepAddress, q.BaseURL, "--base-url")
	set(stepHome, q.Home, "--home")
	set(stepEnv, q.Pointer.Env, "--env")
	if q.Pointer.File != "" {
		set(stepEnv, q.Pointer.File, "--file")
	}
	if len(q.Models) > 0 {
		set(stepModel, q.Models[0], "--model")
	}
	if r.useGiven {
		set(stepUse, r.use, "--use")
	}
	return w
}

// defaultName is the name a provider of kind takes when none is given.
func defaultName(kind string) string {
	if kind == oracle.KindVertex {
		return "vertex"
	}
	return "openrouter"
}

func (w *connectWizard) kind() string { return w.vals[stepKind].value }

// steps is the steps this provider needs, in order.
func (w *connectWizard) steps() []string {
	s := []string{stepKind, stepName}
	switch w.kind() {
	case oracle.KindVertex:
		if _, ok := w.vals[stepAddress]; ok {
			// A vertex block given an address (a gateway) needs no project.
			s = append(s, stepAddress)
		} else {
			s = append(s, stepProject, stepLocation)
		}
	case oracle.KindOpenAI:
		s = append(s, stepAddress)
	}
	s = append(s, stepHome)
	switch w.vals[stepHome].value {
	case oracle.KeyHomeExternal:
		s = append(s, stepEnv)
	case oracle.KeyHomeABCD, oracle.KeyHomeKeychain:
		s = append(s, stepKey)
	}
	return append(s, stepModel, stepUse)
}

// stepLabel is a step's row label in the tree.
func stepLabel(step string) string {
	return map[string]string{stepKind: "Kind", stepName: "Name", stepProject: "Project", stepLocation: "Location",
		stepAddress: "Address", stepHome: "Key lives", stepEnv: "Variable", stepKey: "Key", stepModel: "Model", stepUse: "Used for"}[step]
}

// ollamaLabel names a local Ollama server as the person knows the machine.
func ollamaLabel() string {
	if runtime.GOOS == "darwin" {
		return "Ollama on this Mac"
	}
	return "Ollama on this machine"
}

// keychainLabel is the keychain as the person knows it.
func keychainLabel() string {
	if runtime.GOOS == "darwin" {
		return "macOS keychain"
	}
	return "the keychain"
}

// shown is a step's value as the tree draws it.
func (w *connectWizard) shown(step string) string {
	v := w.vals[step].value
	switch step {
	case stepKind:
		return map[string]string{oracle.KindVertex: "Gemini on Vertex AI", oracle.KindOpenAI: "OpenAI-compatible"}[v]
	case stepHome:
		return map[string]string{oracle.KeyHomeKeychain: keychainLabel(), oracle.KeyHomeABCD: "abcd's key file",
			oracle.KeyHomeExternal: "a variable", oracle.KeyHomeNone: "no key"}[v]
	case stepKey:
		return w.keyShown
	case stepUse:
		if v == "" {
			return ""
		}
		uses, _ := oracle.ParseUses(v)
		if len(uses) == 0 {
			return "nothing yet"
		}
		if len(uses) > 2 {
			return fmt.Sprintf("%d jobs", len(uses))
		}
		labels := useLabels()
		var out []string
		for _, u := range uses {
			out = append(out, labels[u])
		}
		return strings.Join(out, ", ")
	}
	return v
}

// useLabels is each use's label by its --use word.
func useLabels() map[string]string {
	labels := map[string]string{}
	for _, u := range oracle.UsesFor(false) {
		labels[u.Name] = u.Label
	}
	return labels
}

// tree draws the title and the answers so far: every row grey, the step
// being asked (cur) with its placeholder in blue, an unanswered one a grey
// dot. cur "" asks nothing.
func (w *connectWizard) tree(cur string) []string {
	f := summaryFrame(w.r.cmd.ErrOrStderr(), false)
	m := f.Mode
	version := core.Version
	if version == "" {
		version = "dev"
	}
	mid, last, dot, more := "├─", "└─", "·", "…"
	if f.ASCII {
		mid, last, dot, more = "|-", "`-", ".", "..."
	}
	out := []string{"", "  " + m.Paint(term.RoleTitle, "abcd ahoy connect") + "  " + m.Paint(term.RoleMode, termsafe.Sanitize(version))}
	steps := w.steps()
	pad := func(s string, n int) string { return s + strings.Repeat(" ", max(n-textwidth.Columns(s), 1)) }
	for i, s := range steps {
		br := mid
		if i == len(steps)-1 {
			br = last
		}
		val := termsafe.Sanitize(w.shown(s))
		src := ""
		if from := w.vals[s].from; strings.HasPrefix(from, "--") || from == fromDefault {
			src = from
		}
		row := pad(stepLabel(s), 10) + " "
		switch {
		case s == cur:
			if val == "" {
				val = more
			}
			out = append(out, "  "+m.Paint(term.RoleHint, br+" "+row)+paintBlue(m, pad(val, 24))+" "+m.Paint(term.RoleHint, src))
			continue
		case val == "":
			val = dot
		}
		out = append(out, "  "+m.Paint(term.RoleHint, br+" "+row+pad(val, 24)+" "+src))
	}
	return append(out, "")
}

// paintBlue paints s blue, the step being asked; Mono leaves it plain.
func paintBlue(m term.ColorMode, s string) string {
	if m == term.Mono {
		return s
	}
	return "\x1b[34m" + s + "\x1b[0m"
}

// above is the tree for the step asked, with the last refusal under it.
func (w *connectWizard) above(cur string) []string {
	lines := w.tree(cur)
	if w.errLine != "" {
		m := summaryFrame(w.r.cmd.ErrOrStderr(), false).Mode
		lines = append(lines, "  "+m.Paint(term.RoleDanger, "✗ "+termsafe.Sanitize(w.errLine)), "")
		w.errLine = ""
	}
	return lines
}

// askBefore asks every step up to the model that no flag answered, from the
// step at start; a step asked before is asked again only when ESC went back
// to it. ESC at the first step asked is errCancelled.
func (w *connectWizard) askBefore(start int, back bool) error {
	i := start
	for {
		steps := w.steps()
		if i >= len(steps) || steps[i] == stepModel {
			return w.apply()
		}
		s := steps[i]
		a, answered := w.vals[s]
		if answered && (a.from != fromAsked || !back) {
			i++
			continue
		}
		back = false
		if s == stepKey && w.beforeKey != nil {
			// What needs no key is refused before the key is asked for.
			if err := w.apply(); err != nil {
				return err
			}
			if err := w.beforeKey(); err != nil {
				return err
			}
		}
		err := w.ask(s)
		if errors.Is(err, ask.ErrBack) {
			j := w.lastAskedBefore(s)
			if j < 0 {
				return errCancelled
			}
			i, back = j, true
			continue
		}
		if err != nil {
			return err
		}
		i++
	}
}

// lastAskedBefore is the index of the last step before step that was asked,
// -1 when none was.
func (w *connectWizard) lastAskedBefore(step string) int {
	steps := w.steps()
	at := len(steps)
	for i, s := range steps {
		if s == step {
			at = i
		}
	}
	for j := at - 1; j >= 0; j-- {
		if w.vals[steps[j]].from == fromAsked {
			return j
		}
	}
	return -1
}

// apply writes the answers into the request.
func (w *connectWizard) apply() error {
	q := &w.r.req
	q.Provider = w.vals[stepName].value
	if k := w.kind(); k == oracle.KindVertex {
		q.API = k
		if w.vals[stepAddress].value == "" {
			q.Project, q.Location = w.vals[stepProject].value, w.vals[stepLocation].value
		}
	} else {
		q.API = ""
	}
	q.BaseURL = w.vals[stepAddress].value
	q.Home = w.vals[stepHome].value
	if q.Home == oracle.KeyHomeExternal && q.Pointer.File == "" {
		q.Pointer.Env = w.vals[stepEnv].value
	}
	return nil
}

// choice is one row of a step's list: its value, label and grey note.
type choice struct{ value, label, note string }

// choose asks one step as a list, with a typed row when typed is set.
func (w *connectWizard) choose(step, title string, choices []choice, typed string) (string, error) {
	opts := make([]question.Option, len(choices))
	for i, c := range choices {
		opts[i] = question.Option{Value: c.value, Label: c.label, Meaning: c.note}
	}
	q := question.Question{ID: step, Chip: "Setup", Ask: title, Options: opts, Typed: typed,
		Default: w.vals[step].value,
		Later:   backRow}
	return w.put(step, question.Ask{Questions: []question.Question{q}})
}

// backRow is every step's last row, the list's way to decide later: it goes
// back a step as ESC does, and from the first step cancels.
var backRow = question.Option{Value: "#back", Label: "Back", Meaning: "the step before; from the first, nothing is written"}

// text asks one step as a typed line.
func (w *connectWizard) text(step, title string) (string, error) {
	q := question.Question{ID: step, Chip: "Setup", Ask: title, Typed: "Type it, then ENTER",
		Later: backRow}
	return w.put(step, question.Ask{Questions: []question.Question{q}})
}

// put draws a step's question under the tree on the shared list.
func (w *connectWizard) put(step string, a question.Ask) (string, error) {
	cmd := w.r.cmd
	in, _ := cmd.InOrStdin().(*os.File)
	got, err := connectPut(ask.Terminal{In: in, Out: cmd.ErrOrStderr(), Getenv: os.Getenv,
		Mode: summaryFrame(cmd.ErrOrStderr(), false).Mode, ASCII: !term.UTF8Locale(os.Getenv), Roots: w.r.req.Roots,
		Above: w.above(step), Back: true, Erase: true, Fresh: true}, a)
	switch {
	case err != nil:
		return "", err
	case len(got) != 1 || got[0].Later:
		return "", ask.ErrBack
	}
	return got[0].Value, nil
}

// connectPut is the shared list's Put; tests replace it.
var connectPut = func(t ask.Terminal, a question.Ask) ([]ask.Answer, error) {
	if t.In == nil {
		return nil, errors.New("the question needs a terminal, and stdin is not one")
	}
	return t.Put(a)
}

// ask asks one step and records its answer, checking it first; a refused
// answer is asked again with the refusal above it.
func (w *connectWizard) ask(step string) error {
	for {
		v, err := w.askOnce(step)
		if err != nil {
			return err
		}
		if msg := checkAnswer(step, v, w); msg != "" {
			w.errLine = msg
			continue
		}
		w.vals[step] = wizardAnswer{v, fromAsked}
		return nil
	}
}

func (w *connectWizard) askOnce(step string) (string, error) {
	switch step {
	case stepKind:
		return w.choose(step, "Which service?", []choice{
			{oracle.KindVertex, "Gemini on Vertex AI", "a Vertex API key"},
			{oracle.KindOpenAI, "OpenAI-compatible", "OpenAI, OpenRouter, a local server"},
		}, "")
	case stepName:
		d := defaultName(w.kind())
		return w.choose(step, "What should abcd call it?", []choice{{d, d, ""}}, "Another name…")
	case stepProject:
		return w.text(step, "Which Google Cloud project?")
	case stepLocation:
		return w.choose(step, "Which location?", []choice{
			{"global", "global", "Google picks the region"},
			{"europe-west2", "europe-west2", "London"},
			{"europe-west4", "europe-west4", "Netherlands"},
			{"us-central1", "us-central1", "Iowa"},
		}, "Another location…")
	case stepAddress:
		return w.choose(step, "Where is it?", []choice{
			{"https://openrouter.ai/api/v1", "OpenRouter", "openrouter.ai"},
			{"https://api.openai.com/v1", "OpenAI", "api.openai.com"},
			{"http://localhost:11434/v1", ollamaLabel(), "localhost:11434"},
		}, "Another address…")
	case stepHome:
		// The three homes; a server that takes no key is set up with
		// --home none, which the list does not offer (the frozen mock).
		kept := "asked once, kept by the system"
		if runtime.GOOS == "darwin" {
			kept = "asked once, kept by macOS"
		}
		return w.choose(step, "Where should the key live?", []choice{
			{oracle.KeyHomeKeychain, keychainLabel(), kept},
			{oracle.KeyHomeABCD, "abcd's key file", abcdhome.Display() + ", owner only"},
			{oracle.KeyHomeExternal, "An environment variable", "abcd keeps only its name"},
		}, "")
	case stepEnv:
		v := "OPENAI_API_KEY"
		if w.kind() == oracle.KindVertex {
			v = "GOOGLE_API_KEY"
		}
		return w.choose(step, "Which variable holds the key?", []choice{{v, v, "set in this shell"}}, "Another variable…")
	case stepKey:
		return w.askKey()
	}
	return "", fmt.Errorf("no question for %s", step)
}

// askKey is the key step: a key already saved in the chosen keychain for
// this name is used, and none is asked; otherwise the key is pasted on
// hidden input under the tree.
func (w *connectWizard) askKey() (string, error) {
	q := &w.r.req
	name := q.KeyName
	if name == "" {
		name = w.vals[stepName].value
	}
	if w.vals[stepHome].value == oracle.KeyHomeKeychain && !w.noSaved {
		if key, ok := connectSavedKey(q.Roots.Home, name); ok {
			q.Key = key
			w.keyShown = "saved · in " + keychainLabel()
			return "saved", nil
		}
	}
	errOut := w.r.cmd.ErrOrStderr()
	m := summaryFrame(errOut, false).Mode
	lines := append(w.above(stepKey), "  "+m.Paint(term.RoleTitle, "Paste the key for "+termsafe.Sanitize(w.vals[stepName].value)))
	fmt.Fprint(errOut, strings.Join(lines, "\n")+"\n")
	key, trimmed, err := readConnectKeyAfter(w.r.cmd, "  "+m.Paint(term.RoleHint, "Paste the key, then Enter. It is never shown."))
	fmt.Fprintf(errOut, "\x1b[%dA\r\x1b[J", len(lines)+2)
	if errors.Is(err, term.ErrInterrupted) {
		return "", &exitError{Code: ask.ExitInterrupted, Msg: "abcd ahoy connect: interrupted while the key was pasted; nothing was written"}
	}
	if err != nil {
		return "", &exitError{Code: 2, Msg: "abcd ahoy connect: " + err.Error()}
	}
	w.r.trimmed = trimmed
	q.Key = key
	w.keyShown = fmt.Sprintf("pasted · %d characters", len([]rune(key)))
	return "pasted", nil
}

// connectSavedKey is the key the keychain already holds for name
// (credential.Saved); tests replace it, so no test reads the real keychain.
var connectSavedKey = credential.Saved

// checkAnswer refuses an answer the setup could not use, in a few words,
// "" when it is fine.
func checkAnswer(step, v string, w *connectWizard) string {
	switch step {
	case stepName:
		if !oracle.ValidProviderName(v) {
			return "a name is lower-case letters, digits, - and _"
		}
	case stepProject:
		if _, err := vertexai.BaseURL(v, "global"); err != nil {
			return "a project id is 6 to 30 lower-case letters, digits and -, starting with a letter"
		}
	case stepLocation:
		if _, err := vertexai.BaseURL("abcd-check", v); err != nil {
			return "a location is global or a region such as europe-west4"
		}
	case stepAddress:
		if !strings.HasPrefix(v, "https://") && !strings.HasPrefix(v, "http://localhost") && !strings.HasPrefix(v, "http://127.0.0.1") {
			return "an address starts with https://, or http:// for a server on this machine"
		}
	case stepEnv:
		if v == "" || strings.ContainsAny(v, " =") {
			return "a variable name is letters, digits and _"
		}
	}
	return ""
}

// spinnerUnder draws what the setup waits on under the tree, a turning mark
// and the key line, erasing it all when the wait ends.
func (w *connectWizard) spinnerUnder(step string) func(string) func() {
	errOut := w.r.cmd.ErrOrStderr()
	spin := connectSpinner(errOut)
	if spin == nil {
		return nil
	}
	return func(what string) func() {
		lines := w.tree(step)
		fmt.Fprint(errOut, strings.Join(lines, "\n")+"\n")
		done := spin(what)
		return func() {
			done()
			fmt.Fprintf(errOut, "\x1b[%dA\r\x1b[J", len(lines))
		}
	}
}
