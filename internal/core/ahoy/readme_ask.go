package ahoy

// The README question pair, asked at a terminal and relayed through the
// plugin page (spc-2610031704338417 step 4, for itd-2610031348087517).
//
// Q1, keyed readme, stands alone: yes asks Q2; no stores readme.parts: [],
// which is never asked again; deciding later (the default, and end of input)
// stores nothing. Q2 asks one on/off question per offered part, keyed
// readme.<part>, in the fixed order: the host's question tool shows them as
// tabs of at most four, a terminal one at a time. A project not declared
// public is not asked about the release and build badges. Any decide-later
// answer stores nothing, since the stored set is one answer.
//
// Each part's question carries what the part is (its help here), its current
// setting, the change-later line naming --readme-parts, and an example: the
// exact lines it would write in this project, or the reason it writes none.
// Both front doors build their words from this help: the terminal through
// HelpedPrompter, the plugin page from the README view detection carries.

import (
	"errors"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ReadmePromptKey keys Q1; each part's question is keyed ReadmePromptKey + "."
// + the part's name, as the status line's elements are keyed statusline.<el>.
const ReadmePromptKey = "readme"

// readmePartKeyPrefix keys each part's question.
const readmePartKeyPrefix = ReadmePromptKey + "."

// readmeChangeLater is every README question's change-later line.
const readmeChangeLater = "abcd ahoy install --readme-parts <list>|none"

// readmeNowUnset is a part's current setting while the pair is unanswered:
// abcd keeps no part until it is, so every part is off.
const readmeNowUnset = "not set, so off"

// readmeNotPublic is the one line saying the badges go by the declaration in
// abcd's settings, said where the project is not declared public.
const readmeNotPublic = "No release or build badge is offered: the project is not declared public in abcd's settings."

// readmeQ1Choices are Q1's answers; deciding later is its default.
var readmeQ1Choices = []string{"yes", "no", SetupLaterValue}

// readmeQ1 is Q1's help as every project sees it. readmeQ1For adds, for this
// project, which parts are offered.
var readmeQ1 = PromptHelp{
	Key: ReadmePromptKey,
	About: "abcd can keep parts of README.md current, read from the project, each in its own marked place; " +
		"your own words are never touched. Should abcd keep parts of README.md current?",
	ChangeLater: readmeChangeLater,
	Choices: []ChoiceHelp{
		{Value: "yes", Meaning: "Asks next which parts, one question for each part."},
		{Value: "no", Meaning: "Keeps no part, and is not asked again; abcd's parts are removed."},
		{Value: SetupLaterValue, Meaning: "Stores nothing, so the next setup run asks again."},
	},
}

// readmePartAbout says what each part is, ending on its own question.
var readmePartAbout = map[string]string{
	"release-badge": "A badge of the latest release, kept live by the forge. Keep the release badge in README.md?",
	"build-badge":   "A badge of whether the build passes, drawn by the forge. Keep the build badge in README.md?",
	"abcd-badge":    "A badge saying the project is managed with abcd. Keep the managed-with-abcd badge in README.md?",
	"licence":       "A line naming the licence, read from LICENSE. Keep the licence line in README.md?",
	"links":         "Links to the project's guides, such as its changelog. Keep the links in README.md?",
	"contents":      "A table of contents for the README's sections. Keep the table of contents in README.md?",
}

// readmePartOn is each part's default: the licence and the links on, the
// table of contents off ("if the owner wants one"), the release and build
// badges on where they are offered, and the managed-with-abcd badge off
// (decision 2).
var readmePartOn = map[string]bool{
	"release-badge": true, "build-badge": true, "abcd-badge": false,
	"licence": true, "links": true, "contents": false,
}

// readmePartChoices are a part's answers, in the order every part's question
// offers them, whatever its default: an answer put first would read as
// recommended, and abcd's options widen rather than recommend. The default is
// what an empty answer, or the end of input, takes at the stdin door.
var readmePartChoices = []ChoiceHelp{
	{Value: "on", Meaning: "Writes it, and rewrites it from the project on every setup run."},
	{Value: "off", Meaning: "Leaves it out; a copy abcd wrote before is removed."},
	{Value: SetupLaterValue, Meaning: "Stores no parts, so the next setup run asks again."},
}

// readmeForgeBadge reports whether the part is a forge badge, offered only in
// a project declared public.
func readmeForgeBadge(name string) bool { return name == "release-badge" || name == "build-badge" }

// readmePartDefault is the part's default answer, on or off.
func readmePartDefault(name string) string {
	if readmePartOn[name] {
		return "on"
	}
	return "off"
}

// readmeHelp is the help for a README question key as every project sees it,
// with no current setting and no example: those are per run (ReadmeView).
func readmeHelp(key string) (PromptHelp, bool) {
	if key == ReadmePromptKey {
		return readmeQ1, true
	}
	name, ok := strings.CutPrefix(key, readmePartKeyPrefix)
	if !ok {
		return PromptHelp{}, false
	}
	about, known := readmePartAbout[name]
	if !known {
		return PromptHelp{}, false
	}
	return PromptHelp{
		Key:         key,
		About:       about,
		ChangeLater: readmeChangeLater,
		Choices:     append([]ChoiceHelp(nil), readmePartChoices...),
	}, true
}

// choiceValues is the values of choices, in order.
func choiceValues(choices []ChoiceHelp) []string {
	out := make([]string, len(choices))
	for i, c := range choices {
		out[i] = c.Value
	}
	return out
}

// ReadmeView is the README question as detection carries it while the pair
// is unanswered, for a front door that relays it: each part, and the
// questions themselves, built from the same help the terminal asks with.
type ReadmeView struct {
	// Public is the owner's declaration in abcd's settings (repo.visibility);
	// Declaration, where it is not public, is the one line saying the badges
	// go by it, said above Q2's first tab.
	Public      bool             `json:"public"`
	Declaration string           `json:"declaration,omitempty"`
	Parts       []ReadmePartView `json:"parts"`
	// Asks are Q1 alone, then the offered parts in calls of at most four
	// tabs, each as the shared question type.
	Asks []question.Ask `json:"asks"`
	// helps is each offered part's help, its example cut to the rows limit
	// once, which the terminal asks with.
	helps map[string]PromptHelp
}

// ReadmePartView is one part as the view carries it. Every string is
// terminal-safe: an example line and a reason are read from the project.
type ReadmePartView struct {
	Name    string `json:"name"`
	Offered bool   `json:"offered"`
	Now     string `json:"now"`
	Default string `json:"default"`
	// Example is the exact lines the part would write in this project;
	// Reason, where it would write none, why.
	Example []string `json:"example,omitempty"`
	Reason  string   `json:"reason,omitempty"`
	// short is Reason in a few words, where the derivation gives one; the
	// question says it when the whole reason does not fit.
	short string
	// own marks a part the page already has, which is not offered.
	own bool
}

// readmeView is the README view of the project at cwd, and false once the
// pair is answered (or the config cannot be read): only an unanswered pair is
// asked.
func readmeView(cwd string, l question.Limits) (ReadmeView, bool) {
	cfg, err := readConfig(cwd)
	if err != nil {
		return ReadmeView{}, false
	}
	if _, answered := subMap(cfg, "readme")["parts"]; answered {
		return ReadmeView{}, false
	}
	return buildReadmeView(cwd, storedVisibility(cwd), l), true
}

// storedVisibility is the project's declared visibility in abcd's settings,
// "" where none is saved or they cannot be read, which is not public.
func storedVisibility(cwd string) string {
	cfg, err := readConfig(cwd)
	if err != nil {
		return ""
	}
	vis, _ := stringVal(subMap(cfg, "repo"), "visibility")
	return vis
}

// readmeOffers reports whether the pair asks about the derived part in a
// project that is public or not.
func readmeOffers(d readmeDerived, public bool) bool {
	return !d.Own && (public || !readmeForgeBadge(d.Name))
}

// readmeNothingToOffer is the one rule every caller asks by: the pair is
// unanswered and would offer no part in a project of visibility vis, the page
// having every one that could be offered. vis is the visibility in force for
// the caller: the stored one, or the one its run saves.
func readmeNothingToOffer(cwd, vis string) bool {
	cfg, err := readConfig(cwd)
	if err != nil {
		return false
	}
	if _, answered := subMap(cfg, "readme")["parts"]; answered {
		return false
	}
	// The managed-with-abcd badge is offered to any project, and nearly every
	// page lacks it: look for it before deriving every part, which reads the
	// project and asks git for its remote.
	page := &readmeSource{root: cwd}
	if !page.ownPage().has("abcd-badge", "", "") {
		return false
	}
	s := readmeSettings{Parts: readmePartOrder, Visibility: vis}
	return !slices.ContainsFunc(deriveReadmeParts(cwd, s), func(d readmeDerived) bool {
		return readmePartIndex(d.Name) >= 0 && readmeOffers(d, s.public())
	})
}

// buildReadmeView derives every part as it would be written in the project at
// cwd, whose declared visibility is vis, and builds the questions, each cut to
// fit l, the question limits in force there.
func buildReadmeView(cwd, vis string, l question.Limits) ReadmeView {
	s := readmeSettings{Parts: readmePartOrder, Visibility: vis}
	v := ReadmeView{Public: s.public(), Parts: []ReadmePartView{}, Asks: []question.Ask{}, helps: map[string]PromptHelp{}}
	if !v.Public {
		v.Declaration = readmeNotPublic
	}
	for _, d := range deriveReadmeParts(cwd, s) {
		if readmePartIndex(d.Name) < 0 {
			continue
		}
		pv := ReadmePartView{
			Name:    d.Name,
			Offered: readmeOffers(d, v.Public),
			Now:     readmeNowUnset,
			Default: readmePartDefault(d.Name),
			own:     d.Own,
		}
		if d.Reason == "" {
			for _, ln := range strings.Split(d.Body, "\n") {
				pv.Example = append(pv.Example, termsafe.Sanitize(ln))
			}
		} else {
			pv.Reason = termsafe.Sanitize(strings.TrimPrefix(d.Reason, d.Name+" omitted: "))
			pv.short = termsafe.Sanitize(d.Short)
		}
		v.Parts = append(v.Parts, pv)
	}
	n := 1
	v.Asks = append(v.Asks, question.Ask{Questions: []question.Question{
		valueQuestion(n, v.q1Help(), readmeQ1Choices, SetupLaterValue),
	}})
	var call []question.Question
	for _, pv := range v.offered() {
		n++
		h := pv.help(l)
		v.helps[pv.Name] = h
		call = append(call, valueQuestion(n, h, choiceValues(h.Choices), pv.Default))
		if len(call) == question.Default.QuestionsPerCall[1] {
			v.Asks = append(v.Asks, question.Ask{Questions: call})
			call = nil
		}
	}
	if len(call) > 0 {
		v.Asks = append(v.Asks, question.Ask{Questions: call})
	}
	for i, a := range v.Asks {
		v.Asks[i] = question.Safe(a)
	}
	return v
}

// offered is the parts the pair asks about, in the fixed order.
func (v ReadmeView) offered() []ReadmePartView {
	var out []ReadmePartView
	for _, pv := range v.Parts {
		if pv.Offered {
			out = append(out, pv)
		}
	}
	return out
}

// q1Help is Q1's help in this project: which parts are offered, and, where
// the project is not declared public, that the badges go by that declaration.
func (v ReadmeView) q1Help() PromptHelp {
	h := readmeQ1
	body, ask, _ := strings.Cut(h.About, " Should ")
	offers := "It offers a licence line, links to the guides, a table of contents, release and build badges, " +
		"and a managed-with-abcd badge, off unless you turn it on."
	if !v.Public {
		offers = "It offers a licence line, links to the guides, a table of contents and a managed-with-abcd " +
			"badge, off unless you turn it on. " + readmeNotPublic
	}
	if own := v.ownParts(); len(own) > 0 {
		offers = v.offersBesideOwn(own)
	}
	h.About = body + " " + offers + " Should " + ask
	h.Now = "not set"
	return h
}

// ownParts names the parts the page already has in its own form.
func (v ReadmeView) ownParts() []string {
	var out []string
	for _, pv := range v.Parts {
		if pv.own {
			out = append(out, pv.Name)
		}
	}
	return out
}

// readmeOfferWords is each part as the first question offers it, the
// managed-with-abcd badge last, with its default.
var readmeOfferWords = []struct{ name, words string }{
	{"licence", "a licence line"},
	{"links", "links to the guides"},
	{"contents", "a table of contents"},
	{"release-badge", "a release badge"},
	{"build-badge", "a build badge"},
	{"abcd-badge", "a managed-with-abcd badge, off unless you turn it on"},
}

// offersBesideOwn is the first question's sentence where the page already has
// the parts own: what is offered, and what is left out.
func (v ReadmeView) offersBesideOwn(own []string) string {
	var offered []string
	for _, w := range readmeOfferWords {
		if slices.ContainsFunc(v.offered(), func(pv ReadmePartView) bool { return pv.Name == w.name }) {
			offered = append(offered, w.words)
		}
	}
	s := "It offers " + planJoin(offered) + ". The page already has " + readmePartPhrase(own) + ", so those are left out."
	if !v.Public {
		s += " " + readmeNotPublic
	}
	return s
}

// help is the part's help in this project: its current setting, and its
// example cut to the lines the question can quote within the limits l, or the
// reason it writes none, said as fully as the limits allow.
func (pv ReadmePartView) help(l question.Limits) PromptHelp {
	h, _ := readmeHelp(readmePartKeyPrefix + pv.Name)
	h.Now = pv.Now
	h.ExampleNone = fitReason(h, l, pv.Default, pv.Reason, pv.short)
	h.Example, h.ExampleLeft = fitExample(h, l, pv.Example, pv.Default)
	return h
}

// readmeReasonNotShown is said where neither a part's reason nor its short
// form can be quoted within the limits (too tall for the rows, or tripping a
// style rule); the view's reason keeps it whole.
const readmeReasonNotShown = "its reason is not shown here"

// fitReason is the first of reasons (the whole reason, then its short form)
// that the question h asks still passes the limits l with, else
// readmeReasonNotShown; "" where there is no reason.
func fitReason(h PromptHelp, l question.Limits, def string, reasons ...string) string {
	if len(reasons) == 0 || reasons[0] == "" {
		return ""
	}
	for _, r := range reasons {
		h.ExampleNone = r
		if r != "" && measureFits(h, l, def) {
			return r
		}
	}
	return readmeReasonNotShown
}

// measureFits is fitsLimits, through which the cuts measure each candidate
// question, so a test can count how many they build.
var measureFits = fitsLimits

// fitsLimits reports whether the question h asks, with def its default,
// passes every limit l sets (question.CheckLimits): the rows (l.Rows at its
// columns, the limit in force in the repository, layered.QuestionLimits) and
// the style rules alike. The host's question hook denies
// a setup question on any finding but the rows (guard_question.go), so a
// quoted README line that trips a style rule (an em dash in a list item, a
// bold or dunder heading, iss-2610120129098206) would close the page's whole
// call; the cut leaves it out instead.
func fitsLimits(h PromptHelp, l question.Limits, def string) bool {
	q := valueQuestion(0, h, choiceValues(h.Choices), def)
	q.Chip = setupChip(1)
	return len(question.CheckLimits(question.Ask{Questions: []question.Question{q}}.Fields(), l, question.Addressee{})) == 0
}

// fitExample is lines, or as many of the first of them as the question h asks
// can quote within the limits (fitsLimits), and how many it leaves out, which
// the question's lead says (PromptHelp.ExampleIntro). It stops before the
// first line too tall for the rows or tripping a style rule. The lines shown
// are exact; none is cut.
func fitExample(h PromptHelp, l question.Limits, lines []string, def string) ([]string, int) {
	return fitLines(lines, l.Rows, func(ex []string, left int) bool {
		h.Example, h.ExampleLeft = ex, left
		return measureFits(h, l, def)
	})
}

// fitLines is fitExample's cut, with fits judging the first lines of an
// example and how many it leaves out. Every line takes at least one row, so
// no example of more lines than rows, the rows limit in force, can fit: the
// cut starts there, not at the last line, and fits is called at most rows+1
// times however many lines there are (a README of
// thousands of headings, read whole, is one contents line each). It keeps the
// longest run of first lines that fits, so a line that trips a rule ends the
// run before it. Where not even one line fits, it shows none and leaves them
// all out.
func fitLines(lines []string, rows int, fits func(ex []string, left int) bool) ([]string, int) {
	if len(lines) == 0 || len(lines) <= rows && fits(lines, 0) {
		return lines, 0
	}
	for k := min(len(lines)-1, rows); k >= 1; k-- {
		if fits(lines[:k:k], len(lines)-k) {
			return lines[:k:k], len(lines) - k
		}
	}
	return nil, len(lines)
}

// asksReadme reports whether this run puts the pair to a person: the pair is
// unanswered (no flag, nothing stored), a person is answering at a terminal,
// the run is not --yes, and the config the answer is stored in exists. A gap
// the run's first detection left out for having nothing to offer counts too:
// the run may since have declared the project public, which offers the badges
// (askReadme asks nothing where it still offers no part).
func (a *applyCtx) asksReadme(ans readmeAnswer) bool {
	if ans.flagSet || ans.storedSet || a.autoYes || !atTerminal(a.prompter) ||
		!a.has(ReadmeOfferGapID) && !a.det.readmeUnoffered {
		return false
	}
	return readmeStorable(a.cwd)
}

// readmeStorable reports whether the repository at cwd has the config the
// pair's answer is stored in: without one (the starter files declined) the
// pair is not asked, and the run reports it skipped (optionalAsked).
func readmeStorable(cwd string) bool {
	cfg, err := readConfig(cwd)
	return err == nil && cfg != nil
}

// askReadme asks the pair and returns the chosen parts, and false when the
// answer is to decide later, at Q1 or at any part, which stores nothing.
// Taking a part's default answers it: on or off. Any answer but on or off
// (no answer at all, which a door that draws the question gives for deciding
// later, included) decides later, and the parts after it are not asked.
func (a *applyCtx) askReadme(vis string) ([]string, bool) {
	v := buildReadmeView(a.cwd, vis, a.limits)
	if len(v.offered()) == 0 {
		return nil, false // the page has its own of every part: nothing to ask
	}
	switch strings.ToLower(strings.TrimSpace(promptHelped(a.prompter, v.q1Help(), readmeQ1Choices, SetupLaterValue))) {
	case "yes":
	case "no":
		return []string{}, true
	default:
		return nil, false
	}
	parts := []string{}
	for _, pv := range v.offered() {
		h := v.helps[pv.Name]
		switch strings.ToLower(strings.TrimSpace(promptHelped(a.prompter, h, choiceValues(h.Choices), pv.Default))) {
		case "on":
			parts = append(parts, pv.Name)
		case "off":
		default:
			return nil, false
		}
	}
	return parts, true
}

// questionLimits resolves the question limits in force in the repository at
// abs (layered.QuestionLimits, itd-2610301914350541), which the README pair is
// cut to. It returns the limits, and with them the reason a layer was not
// read ("" when every layer was), in which case the limits are the defaults;
// or the refusal of a value read, on which nothing is asked.
func questionLimits(abs string) (question.Limits, string, error) {
	roots, _ := layered.RootsFor(abs)
	v, err := layered.QuestionLimits(roots)
	var unread *layered.UnreadError
	switch {
	case err == nil:
		return v.V, "", nil
	case errors.As(err, &unread):
		return v.V, termsafe.SanitizeLine(fsutil.RedactHome(err.Error())), nil
	}
	return question.Limits{}, "", err
}

// limitsRefusal is the install's refusal of a question value: the resolver's
// words, naming the key, the value, the bounds (or the limit in force) and
// the file, and that nothing is asked until it is fixed. It is one line: the
// file's own line separators are masked (termsafe.SanitizeLine).
func limitsRefusal(err error) string {
	return termsafe.SanitizeLine(fsutil.RedactHome(err.Error())) + "; abcd asks no question until the value is fixed there, so nothing was asked or written"
}

// LimitsUnread is why a question-limits layer was not read, "" when every
// layer was: the run's questions were measured at abcd's defaults, which the
// front door says in the gate's limits form (limitsUnreadLineFor).
func (r InstallResult) LimitsUnread() string { return r.limitsUnread }
