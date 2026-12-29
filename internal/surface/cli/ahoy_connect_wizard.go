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
	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"net/url"
	"os"
	"runtime"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/vertexai"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
	"github.com/spf13/cobra"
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
	// errDetail is the service's own words for the last refusal, drawn
	// grey under errLine.
	errDetail string
	// noSaved asks for a fresh paste even where the keychain holds a key:
	// the saved one was refused.
	noSaved bool
	// usingSaved is set while the key sent is the one the keychain held.
	usingSaved bool
	// replaceOK is the person's yes to replacing the saved key, asked once.
	replaceOK bool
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
	var rows []stepRow
	for _, s := range w.steps() {
		src := ""
		if from := w.vals[s].from; strings.HasPrefix(from, "--") || from == fromDefault {
			src = from
		}
		rows = append(rows, stepRow{label: stepLabel(s), value: w.shown(s), source: src, current: s == cur})
	}
	return stepTree(f, w.cols(), "abcd ahoy connect", rows)
}

// stepRow is one step of a run of questions: its value, "" until it is
// answered, where the value came from, and whether it is the one being asked.
type stepRow struct {
	label, value, source string
	current              bool
}

// stepTree draws the title of command's questions and its steps as a connected
// tree, every row grey, the step being asked with its value, or … until it is
// answered, in blue, and a later one a grey dot; a blank line stands above and
// below.
func stepTree(f summary.Frame, cols int, command string, steps []stepRow) []string {
	m := f.Mode
	version := core.Version
	if version == "" {
		version = "dev"
	}
	mid, last, dot, more := "├─", "└─", "·", "…"
	if f.ASCII {
		mid, last, dot, more = "|-", "`-", ".", "..."
	}
	out := []string{"", "  " + m.Paint(term.RoleTitle, command) + "  " + m.Paint(term.RoleMode, termsafe.Sanitize(version))}
	pad := func(s string, n int) string { return s + strings.Repeat(" ", max(n-textwidth.Columns(s), 1)) }
	for i, s := range steps {
		br := mid
		if i == len(steps)-1 {
			br = last
		}
		val := termsafe.Sanitize(s.value)
		row := pad(s.label, 10) + " "
		// What stands beside the values keeps one column. A row with nothing
		// there is not cut or wrapped in a narrow window for the blanks to it.
		cell := func(val string) (value, gap string) {
			if s.source == "" && textwidth.Columns("  "+br+" "+row)+25 >= cols {
				return val, ""
			}
			return pad(val, 24), " "
		}
		if room := cols - 1 - textwidth.Columns("  "+br+" "+row); room > 0 && textwidth.Columns(val) > room {
			// A value wider than the window (a long address) is broken by
			// character onto rows of its own, never cut: the end of a host
			// says who receives the key.
			out = append(out, brokenRow(m, br, row, val, s.source, room, s.current, f.ASCII, i == len(steps)-1)...)
			continue
		}
		switch {
		case s.current:
			if val == "" {
				val = more
			}
			value, gap := cell(val)
			out = append(out, "  "+m.Paint(term.RoleHint, br+" "+row)+paintBlue(m, value)+gap+m.Paint(term.RoleHint, s.source))
			continue
		case val == "":
			val = dot
		}
		value, gap := cell(val)
		out = append(out, "  "+m.Paint(term.RoleHint, br+" "+row+value+gap+s.source))
	}
	return append(out, "")
}

// cols is the window's width, as the shared list measures it: the terminal
// on stdin, else COLUMNS, else 80.
func (w *connectWizard) cols() int {
	in, _ := w.r.cmd.InOrStdin().(*os.File)
	c, _ := term.Size(in, os.Getenv)
	return c
}

// brokenRow draws one tree row whose value is wider than room: the value
// broken by character, the first piece beside the label and each further
// piece under it, the branch carried down, and the source after the last
// piece, or on a row of its own when it does not fit there. The value is
// blue when its step is the one asked (cur).
func brokenRow(m term.ColorMode, br, row, val, src string, room int, cur, ascii, last bool) []string {
	down := "│ "
	if ascii {
		down = "| "
	}
	if last {
		down = "  "
	}
	under := down + " " + strings.Repeat(" ", textwidth.Columns(row))
	paintVal := func(v string) string {
		if cur {
			return paintBlue(m, v)
		}
		return m.Paint(term.RoleHint, v)
	}
	pieces := textwidth.Break(val, room)
	var out []string
	for i, p := range pieces {
		lead := under
		if i == 0 {
			lead = br + " " + row
		}
		ln := "  " + m.Paint(term.RoleHint, lead) + paintVal(p)
		if i == len(pieces)-1 && src != "" && textwidth.Columns(p)+1+textwidth.Columns(src) <= room {
			ln += " " + m.Paint(term.RoleHint, src)
			src = ""
		}
		out = append(out, ln)
	}
	if src != "" {
		out = append(out, "  "+m.Paint(term.RoleHint, under+src))
	}
	return out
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
		f := summaryFrame(w.r.cmd.ErrOrStderr(), false)
		lines = append(lines, "  "+f.Mode.Paint(term.RoleDanger, "✗ "+termsafe.Sanitize(w.errLine)))
		if w.errDetail != "" {
			lines = append(lines, "    "+f.Mode.Paint(term.RoleHint, wholeField(f, "the service said: "+w.errDetail)))
		}
		lines = append(lines, "")
		w.errLine, w.errDetail = "", ""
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
			if s == stepKey {
				// ESC at the key leaves it unanswered: going forward asks
				// it again rather than sending no key.
				w.dropKey()
			}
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

// apply writes the answers into the request, every field on every pass, so
// an answer changed or cleared since the last pass leaves nothing of itself
// behind.
func (w *connectWizard) apply() error {
	q := &w.r.req
	q.Provider = w.vals[stepName].value
	q.API = ""
	if k := w.kind(); k == oracle.KindVertex {
		q.API = k
	}
	q.Project, q.Location = w.vals[stepProject].value, w.vals[stepLocation].value
	q.BaseURL = w.vals[stepAddress].value
	q.Home = w.vals[stepHome].value
	if env := w.vals[stepEnv]; env.from != "--file" {
		q.Pointer.Env = env.value
	}
	if _, ok := w.vals[stepKey]; !ok {
		q.Key, q.ReplaceKey = "", false
	}
	return nil
}

// choice is one row of a step's list: its value, label and grey note.
type choice struct{ value, label, note string }

// choose asks one step as a list, with a typed row when typed is set.
func (w *connectWizard) choose(step, title string, choices []choice, typed string) (string, error) {
	return w.chooseDefault(step, title, choices, w.vals[step].value, typed)
}

// chooseDefault is choose opening on the row def.
func (w *connectWizard) chooseDefault(step, title string, choices []choice, def string, typed ...string) (string, error) {
	t := ""
	if len(typed) > 0 {
		t = typed[0]
	}
	opts := make([]question.Option, len(choices))
	for i, c := range choices {
		opts[i] = question.Option{Value: c.value, Label: c.label, Meaning: c.note}
	}
	q := question.Question{ID: step, Chip: "Setup", Ask: title, Options: opts, Typed: t,
		Default: def,
		// The key step sends a saved key where the person picks it, so it is
		// read as an approval; every other step is a value of the setup.
		Choice: step != stepKey,
		Later:  backRow}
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
	t := ask.Terminal{In: in, Out: cmd.ErrOrStderr(), Getenv: os.Getenv,
		Mode: summaryFrame(cmd.ErrOrStderr(), false).Mode, ASCII: !term.UTF8Locale(os.Getenv), Roots: w.r.req.Roots,
		Above: w.above(step), Back: true, Erase: true}
	if step == stepEnv {
		// The list judges a typed value as checkAnswer does.
		t.Withhold = func(typed string) bool { return !credential.ValidEnvName(typed) }
	}
	got, err := connectPut(t, a)
	switch {
	case errors.Is(err, ask.ErrInterrupted):
		// Ctrl-C at a step's list is an interrupt, as at the paste and the
		// model list: 130 with no code. After a verification stored the key
		// and its block was taken back, run says so in place of "nothing
		// was written".
		return "", exitWith(ask.ExitInterrupted, refusal.None, "abcd ahoy connect: interrupted; nothing was written")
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
		if prev, ok := w.vals[step]; ok && prev.value != v {
			w.forget(step)
		}
		w.vals[step] = wizardAnswer{v, fromAsked}
		return nil
	}
}

// dependents are the steps whose answers rest on a step's: a changed kind
// changes where the service is, where its key lives, and the model; a
// changed home changes the variable and the key; a changed name changes the
// credential the key is kept under; a changed address, project or location
// changes the host the key goes to, and the model.
var dependents = map[string][]string{
	stepKind:     {stepAddress, stepProject, stepLocation, stepHome, stepEnv, stepKey, stepModel},
	stepHome:     {stepEnv, stepKey},
	stepName:     {stepKey},
	stepAddress:  {stepKey, stepModel},
	stepProject:  {stepKey, stepModel},
	stepLocation: {stepKey, stepModel},
}

// forget clears the answers that rested on step's old answer, so a step
// gone back to and changed asks again what it decides; an answer a flag
// gave stays. The key is always asked again, whatever its source, so a
// yes to replacing one credential never reaches another, and consent to a
// saved key never reaches another host.
func (w *connectWizard) forget(step string) {
	for _, d := range dependents[step] {
		if a, ok := w.vals[d]; ok && (a.from == fromAsked || a.from == fromDefault) {
			delete(w.vals, d)
		}
	}
	if _, ok := w.vals[stepKey]; !ok {
		w.dropKey()
		w.noSaved, w.replaceOK = false, false
	}
}

// dropKey leaves the key step unanswered, so it is asked on the way
// forward: the key, its row and whether it is the saved one are cleared.
func (w *connectWizard) dropKey() {
	delete(w.vals, stepKey)
	q := &w.r.req
	q.Key, q.ReplaceKey = "", false
	w.keyShown, w.usingSaved, w.r.trimmed = "", false, false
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
			{"http://127.0.0.1:11434/v1", ollamaLabel(), "127.0.0.1:11434"},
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

// keyName is the credential's name: --key, or the provider's name.
func (w *connectWizard) keyName() string {
	if n := w.r.req.KeyName; n != "" {
		return n
	}
	return w.vals[stepName].value
}

// host is where the key will be sent: the address's host, or the address
// a vertex block's project and location derive.
func (w *connectWizard) host() string {
	q := w.r.req
	base := q.BaseURL
	if base == "" && q.API == oracle.KindVertex {
		base, _ = vertexai.BaseURL(q.Project, q.Location)
	}
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return u.Host
	}
	return base
}

// The key step's two rows when the keychain already holds a key for the
// name.
const (
	keySaved = "#saved"
	keyPaste = "#paste"
)

// askKey is the key step. When the keychain is chosen and already holds a
// key under the name, and no other configured provider's block reads that
// credential, the step is a choice between that key, naming the host it
// will be sent to, and a new paste; the list opens on the paste, so the
// saved key is used only when the person picks it. Otherwise, or on the
// paste, the key is pasted on hidden input under the tree, and ESC there
// goes back. A paste that would replace a saved item asks first.
func (w *connectWizard) askKey() (string, error) {
	q := &w.r.req
	q.Key, q.ReplaceKey, w.usingSaved = "", false, false
	name := w.keyName()
	saved, hasSaved := "", false
	if w.vals[stepHome].value == oracle.KeyHomeKeychain && oracle.KeyUsedBy(q.Roots, name) == "" {
		saved, hasSaved = connectSavedKey(q.Roots.Home, name)
	}
	if hasSaved && !w.noSaved {
		v, err := w.chooseDefault(stepKey, "Which key?", []choice{
			{keySaved, "Use the key saved as " + name + " (sent to " + w.host() + ")", "kept in " + keychainLabel()},
			{keyPaste, "Paste a new key", "it replaces the saved one only if you say so"},
		}, keyPaste)
		if err != nil {
			return "", err
		}
		if v == keySaved {
			q.Key, w.usingSaved = saved, true
			w.keyShown = "saved · in " + keychainLabel()
			return "saved", nil
		}
	}
	key, err := w.pasteKey()
	if err != nil {
		return "", err
	}
	if hasSaved && key != saved {
		// A different key under a saved name replaces the item, and only
		// the person's yes at their terminal may do that.
		if !w.replaceOK {
			yes, err := connectConfirm(w.r.cmd, "Replace the key saved as "+name+"?")
			if err != nil {
				return "", err
			}
			if !yes {
				return "", keptSavedRefusal(name)
			}
			w.replaceOK = true
		}
		q.ReplaceKey = true
	}
	q.Key = key
	return "pasted", nil
}

// pasteKey reads the key on hidden input under the tree. ESC goes back.
func (w *connectWizard) pasteKey() (string, error) {
	errOut := w.r.cmd.ErrOrStderr()
	m := summaryFrame(errOut, false).Mode
	lines := append(w.above(stepKey), "  "+m.Paint(term.RoleTitle, "Paste the key for "+termsafe.Sanitize(w.vals[stepName].value)))
	fmt.Fprint(errOut, strings.Join(lines, "\n")+"\n")
	key, trimmed, err := readConnectKeyAfter(w.r.cmd, "  "+m.Paint(term.RoleHint, "Paste the key, then Enter. It is never shown.")+
		"\n\n"+ask.KeyLine(m, "ESC", "back", "ENTER", "done"))
	fmt.Fprintf(errOut, "\x1b[%dA\r\x1b[J", len(lines)+4)
	switch {
	case errors.Is(err, term.ErrBack):
		return "", ask.ErrBack
	case errors.Is(err, term.ErrInterrupted):
		return "", exitWith(ask.ExitInterrupted, refusal.None, "abcd ahoy connect: interrupted while the key was pasted; nothing was written")
	case err != nil:
		return "", refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: "+err.Error())
	}
	w.r.trimmed = trimmed
	w.keyShown = fmt.Sprintf("pasted · %d characters", len([]rune(key)))
	return key, nil
}

// refusedSaved is the key step after the saved key was refused (401, 403):
// the person is asked whether a new key may replace the saved one, and only
// a yes asks for the paste; a no ends the run, naming the walkthrough that
// manages the credential.
func (w *connectWizard) refusedSaved() error {
	name := w.keyName()
	// The refusal, and the service's reason, stand above the question.
	errOut := w.r.cmd.ErrOrStderr()
	lines := w.above(stepKey)
	fmt.Fprint(errOut, strings.Join(lines, "\n")+"\n")
	yes, err := connectConfirm(w.r.cmd, "Replace the key saved as "+name+"?")
	fmt.Fprintf(errOut, "\x1b[%dA\r\x1b[J", len(lines)+1)
	if err != nil {
		return err
	}
	if !yes {
		return keptSavedRefusal(name)
	}
	w.noSaved, w.usingSaved, w.replaceOK = true, false, true
	key, err := w.pasteKey()
	if err != nil {
		return err
	}
	w.r.req.Key, w.r.req.ReplaceKey = key, true
	return nil
}

// keptSavedRefusal ends a run whose saved key the person chose to keep.
func keptSavedRefusal(name string) error {
	return refused(2, refusal.AhoyConnectRefused, "abcd ahoy connect: the key saved as "+name+" was kept, so nothing was set up and nothing was written; "+
		"`abcd ahoy credential "+name+"` says where it lives and how to change it")
}

// connectConfirm asks a yes-or-no question at the terminal, no unless the
// person types y; tests replace it.
var connectConfirm = terminalConfirm

// terminalConfirm draws "<question> (y/N)" on stderr and reads one key in
// raw mode (ask.ConfirmKey): y answers yes, Ctrl-C interrupts, and every
// other key is no.
func terminalConfirm(cmd *cobra.Command, question string) (bool, error) {
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return false, nil
	}
	errOut := cmd.ErrOrStderr()
	yes, err := ask.ConfirmKey(in, errOut, fmt.Sprintf("  %s (y/N) ", wholeField(summaryFrame(errOut, false), question)))
	if errors.Is(err, ask.ErrInterrupted) {
		err = exitWith(ask.ExitInterrupted, refusal.None, "abcd ahoy connect: interrupted; nothing was written")
	}
	return yes, err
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
		// The address is held to the rule every block is (a host outside
		// ASCII is refused, so the host the key goes to reads as itself).
		if err := modelapi.ValidateBaseURL(v); err != nil {
			return "the address" + strings.TrimPrefix(err.Error(), "base_url")
		}
	case stepEnv:
		if !credential.ValidEnvName(v) {
			return "a variable name is letters, digits and _, no leading digit, at most 128"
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
