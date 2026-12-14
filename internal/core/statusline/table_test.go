package statusline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
)

// The table and its layers (spc-2611281205023617 step 1; criteria 10 and 24).

// tableLayers lays a machine and a repository config.json, either "" for
// none, and returns the checkout root and the home to read them from.
func tableLayers(t *testing.T, machine, repo string) (root, home string) {
	t.Helper()
	home = t.TempDir()
	root = t.TempDir()
	if machine != "" {
		dir := abcdhome.Path(home)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(machine), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if repo != "" {
		writeRepoConfig(t, root, repo)
	}
	return root, home
}

// writeRepoConfig writes the repository's .abcd/config.json at root.
func writeRepoConfig(t *testing.T, root, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".abcd", "config.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// statuslineDoc wraps a statusline object in a config.json.
func statuslineDoc(t *testing.T, ns any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"statusline": ns})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// elementsDoc is a statusline object setting one element's fields.
func elementsDoc(t *testing.T, k ElementKey, fields map[string]any) string {
	t.Helper()
	return statuslineDoc(t, map[string]any{"elements": map[string]any{string(k): fields}})
}

// machineOrigin and repoOrigin are how a note names each layer's file.
var machineOrigin = abcdhome.Display("config.json")

const repoOrigin = ".abcd/config.json"

// approvedOrder is the bundled order: the approved row's parts, with each
// hidden element of decision 40 beside the part that replaces it.
var approvedOrder = []ElementKey{
	KeyPresence, KeySession, KeyReviews, KeyWaiting, KeyPrompts, KeyBuilds, KeyDecisions,
	KeyCheckout, KeyRepo, KeyBranch, KeyMerging, KeyPR, KeyPRs, KeyModel,
	KeyAgents, KeyContext, KeyUsage, KeyFiveHour, KeySevenDay, KeyIntents,
	KeyIssues, KeySpend,
}

// hiddenByDecision40 are the keys the approved row leaves out, kept in the
// table hidden in every view.
var hiddenByDecision40 = []ElementKey{KeySession, KeyMerging, KeyIntents, KeyIssues, KeyRepo, KeyBranch, KeyFiveHour, KeySevenDay}

// leftOutOfThePTView are the five keys decision 33 as amended leaves out of
// the product thinker's view.
var leftOutOfThePTView = []ElementKey{KeyPR, KeyPRs, KeyModel, KeyContext, KeyAgents}

func TestTheBundledTableValidatesAtInit(t *testing.T) {
	tab := bundledTable()
	if tab == nil {
		t.Fatal("no bundled table")
	}
	if !reflect.DeepEqual(tab.Order, approvedOrder) {
		t.Fatalf("order = %v\nwant %v", tab.Order, approvedOrder)
	}
	if tab.Separator != " " {
		t.Fatalf("separator = %q, want one space", tab.Separator)
	}
	for _, k := range leftOutOfThePTView {
		if tab.Cell(k, ViewProductThinker).Visible {
			t.Errorf("%s shows in the product thinker's view", k)
		}
		for _, v := range []View{ViewFacilitatorHuman, ViewFacilitatorAuto} {
			if !tab.Cell(k, v).Visible {
				t.Errorf("%s is hidden in %s", k, v)
			}
		}
	}
	for _, k := range hiddenByDecision40 {
		for _, v := range Views {
			if tab.Cell(k, v).Visible {
				t.Errorf("%s shows in %s; decision 40 hides it in every view", k, v)
			}
		}
	}
	for _, k := range []ElementKey{KeyPresence, KeyReviews, KeyWaiting, KeyBuilds, KeyDecisions, KeyCheckout, KeyUsage, KeySpend} {
		for _, v := range Views {
			if !tab.Cell(k, v).Visible {
				t.Errorf("%s is hidden in %s", k, v)
			}
		}
	}
	for _, k := range []ElementKey{KeyPresence, KeyReviews, KeyWaiting, KeyDecisions} {
		for _, v := range Views {
			if d := tab.Cell(k, v).Drop; d != 0 {
				t.Errorf("%s carries the rank %d in %s; it is never shed", k, d, v)
			}
		}
	}
	want := Thresholds{ReviewsCount: 5, ReviewsAgeHours: 24, KeyBudgetPct: 80, ContextPct: 80, UsagePct: 90, Margin: 6, LabelCut: 24}
	if tab.Thresholds != want {
		t.Errorf("thresholds = %+v, want %+v", tab.Thresholds, want)
	}
	wantDetail := []string{"lines_changed", "fast", "seven_day_reset", "lane_list", "pace", "effort", "five_hour_reset", "projection", "token_total"}
	if !reflect.DeepEqual(tab.DetailOrder, wantDetail) {
		t.Errorf("detail_order = %v, want %v", tab.DetailOrder, wantDetail)
	}
	// Every words string of the bundled table passes the check a layer's must.
	for _, k := range tab.Order {
		for _, v := range Views {
			for slot, w := range tab.Cell(k, v).Words {
				if why := checkTableText(w); why != "" {
					t.Errorf("the bundled %s.%s.words.%s fails the text check: %s", k, v, slot, why)
				}
			}
		}
	}
}

// TestNoLayerIsTheBundledTable: with no config.json anywhere the table is the
// bundled one, and nothing is noted.
func TestNoLayerIsTheBundledTable(t *testing.T) {
	root, home := tableLayers(t, "", "")
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 0 {
		t.Fatalf("notes = %v", notes)
	}
	assertCellsEqual(t, tab, bundledTable(), nil)
}

// TestAMachineFieldReplacesThatFieldAlone: one entry's field in the machine
// layer replaces that field and leaves every other at its bundled default.
func TestAMachineFieldReplacesThatFieldAlone(t *testing.T) {
	root, home := tableLayers(t, elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": "cx"}}), "")
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 0 {
		t.Fatalf("notes = %v", notes)
	}
	for _, v := range Views {
		got, want := tab.Cell(KeyContext, v), bundledTable().Cell(KeyContext, v)
		if got.Words["label"] != "cx" {
			t.Errorf("%s: label = %q, want cx", v, got.Words["label"])
		}
		if got.Visible != want.Visible || got.Drop != want.Drop || !reflect.DeepEqual(got.Stages, want.Stages) {
			t.Errorf("%s: another field moved: %+v, want %+v", v, got, want)
		}
	}
	assertCellsEqual(t, tab, bundledTable(), []ElementKey{KeyContext})
	// A field under one view replaces it in that view alone.
	root, home = tableLayers(t, elementsDoc(t, KeyContext, map[string]any{"tf_auto": map[string]any{"words": map[string]any{"label": "cx"}}}), "")
	tab, _ = loadTable(context.Background(), root, home)
	if tab.Word(KeyContext, ViewFacilitatorAuto, "label") != "cx" || tab.Word(KeyContext, ViewFacilitatorHuman, "label") != "ctx" {
		t.Errorf("a view's field reached another view: tf_auto %q, tf_human %q",
			tab.Word(KeyContext, ViewFacilitatorAuto, "label"), tab.Word(KeyContext, ViewFacilitatorHuman, "label"))
	}
}

// TestTheRepositoryWinsTheMachine for every field but visible.
func TestTheRepositoryWinsTheMachine(t *testing.T) {
	machine := elementsDoc(t, KeyModel, map[string]any{"words": map[string]any{"fast": "quick"}, "drop": 3, "stages": []string{"effort"}})
	repo := elementsDoc(t, KeyModel, map[string]any{"words": map[string]any{"fast": "rapid"}, "drop": 7, "stages": []string{"fast"}})
	root, home := tableLayers(t, machine, repo)
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 0 {
		t.Fatalf("notes = %v", notes)
	}
	c := tab.Cell(KeyModel, ViewFacilitatorHuman)
	if c.Words["fast"] != "rapid" || c.Drop != 7 || !reflect.DeepEqual(c.Stages, []string{"fast"}) {
		t.Errorf("cell = %+v, want the repository's words, drop and stages", c)
	}
	// The machine's value stands where the repository sets nothing.
	root, home = tableLayers(t, machine, elementsDoc(t, KeyModel, map[string]any{"drop": 7}))
	tab, _ = loadTable(context.Background(), root, home)
	c = tab.Cell(KeyModel, ViewFacilitatorHuman)
	if c.Words["fast"] != "quick" || c.Drop != 7 {
		t.Errorf("cell = %+v, want the machine's word and the repository's drop", c)
	}
	th := statuslineDoc(t, map[string]any{"thresholds": map[string]any{"label_cut": 30, "margin": 2}})
	root, home = tableLayers(t, th, statuslineDoc(t, map[string]any{"thresholds": map[string]any{"label_cut": 12}}))
	tab, _ = loadTable(context.Background(), root, home)
	if tab.Thresholds.LabelCut != 12 || tab.Thresholds.Margin != 2 || tab.Thresholds.UsagePct != 90 {
		t.Errorf("thresholds = %+v, want label_cut from the repository, margin from the machine, the rest bundled", tab.Thresholds)
	}
}

// TestOffWinsFromEitherLayer: visible false from either layer hides the
// element; true in one layer does not show an element the other layer, or the
// person's statusline.json, turned off; a layer's true with no false shows an
// element the bundled table hides.
func TestOffWinsFromEitherLayer(t *testing.T) {
	off := map[string]any{"visible": false}
	on := map[string]any{"visible": true}
	cases := []struct {
		name          string
		k             ElementKey
		machine, repo map[string]any
		want          bool
	}{
		{"machine off", KeyModel, off, nil, false},
		{"repository off", KeyModel, nil, off, false},
		{"machine off, repository on", KeyModel, off, on, false},
		{"machine on, repository off", KeyModel, on, off, false},
		{"repository on for a hidden element", KeyMerging, nil, on, true},
		{"machine on for a hidden element", KeyMerging, on, nil, true},
		{"machine on, repository off, hidden element", KeyMerging, on, off, false},
		{"repository off in one view", KeyModel, nil, map[string]any{"tf_human": off}, false},
		{"repository on for all, off in the view", KeyMerging, nil, map[string]any{"visible": true, "tf_human": off}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, r := "", ""
			if c.machine != nil {
				m = elementsDoc(t, c.k, c.machine)
			}
			if c.repo != nil {
				r = elementsDoc(t, c.k, c.repo)
			}
			root, home := tableLayers(t, m, r)
			tab, notes := loadTable(context.Background(), root, home)
			if len(notes) != 0 {
				t.Fatalf("notes = %v", notes)
			}
			if got := tab.Cell(c.k, ViewFacilitatorHuman).Visible; got != c.want {
				t.Errorf("visible = %t, want %t", got, c.want)
			}
		})
	}
	// The person's own switch off holds against a layer's true.
	root, home := tableLayers(t, "", elementsDoc(t, KeyMerging, on))
	tab, _ := loadTable(context.Background(), root, home)
	set := Defaults()
	set.Elements[KeyMerging] = false
	if isShown(tab, set, KeyMerging, ViewFacilitatorHuman) {
		t.Error("a repository's visible: true showed an element the person switched off")
	}
	if !isShown(tab, Defaults(), KeyMerging, ViewFacilitatorHuman) {
		t.Error("a repository's visible: true did not show the hidden element")
	}
}

// TestAnUnknownKeyIsRefusedNamingItsFile: the layer holding it is left out,
// named, and the other layer still applies.
func TestAnUnknownKeyIsRefusedNamingItsFile(t *testing.T) {
	for _, c := range []struct {
		name, doc, key string
	}{
		{"top", `{"statusline": {"elemnts": {}}}`, "elemnts"},
		{"element", `{"statusline": {"elements": {"modle": {"visible": false}}}}`, "modle"},
		{"field", `{"statusline": {"elements": {"model": {"hidden": true}}}}`, "hidden"},
		{"word slot", `{"statusline": {"elements": {"context": {"words": {"lable": "x"}}}}}`, "lable"},
		{"threshold", `{"statusline": {"thresholds": {"label_cutt": 3}}}`, "label_cutt"},
		{"a layer-only field", `{"statusline": {"order": ["presence"]}}`, "order"},
		{"a stage the element does not carry", `{"statusline": {"elements": {"model": {"stages": ["pace"]}}}}`, "pace"},
		{"a miscased namespace", `{"Statusline": {"elements": {}}}`, "Statusline"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, layer := range []string{"machine", "repo"} {
				m, r, origin := "", "", repoOrigin
				other := elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": "ok"}})
				if layer == "machine" {
					m, r, origin = c.doc, other, machineOrigin
				} else {
					m, r = other, c.doc
				}
				root, home := tableLayers(t, m, r)
				tab, notes := loadTable(context.Background(), root, home)
				if len(notes) != 1 || !strings.Contains(notes[0], origin) || !strings.Contains(notes[0], c.key) {
					t.Fatalf("%s: notes = %q, want one naming %s and %s", layer, notes, origin, c.key)
				}
				if got := tab.Word(KeyContext, ViewFacilitatorHuman, "label"); got != "ok" {
					t.Errorf("%s: the other layer was dropped with the refused one: label %q", layer, got)
				}
				if !tab.Cell(KeyModel, ViewFacilitatorHuman).Visible {
					t.Errorf("%s: the refused layer was applied", layer)
				}
			}
		})
	}
}

// TestATableValueWithContentAfterItIsRefused: a table document, or one value
// in it, followed by a stray '}' or ']', and anything after it, carries
// trailing content, and is refused rather than read as the value alone.
func TestATableValueWithContentAfterItIsRefused(t *testing.T) {
	const doc = `{"thresholds": {"margin": 6}}`
	if _, err := parseTableSpec([]byte(doc+"\n\t "), false); err != nil {
		t.Fatalf("precondition: the document followed by whitespace was refused: %v", err)
	}
	for _, tail := range []string{`}`, `]`, "}\n" + doc} {
		if _, err := parseTableSpec([]byte(doc+tail), false); err == nil || !strings.Contains(err.Error(), "trailing content") {
			t.Errorf("the document followed by %q: err = %v, want it refused as trailing content", tail, err)
		}
	}
	for _, raw := range []string{`6}`, `6]`, `["model"]]`} {
		var v any
		if err := strictValue(json.RawMessage(raw), &v); err == nil || !strings.Contains(err.Error(), "trailing content") {
			t.Errorf("strictValue(%s) = %v, want it refused as trailing content", raw, err)
		}
	}
}

// TestThePersonsSettingsAreRefusedByName: the badge colours, the text mode,
// the theme and the links switch stay in statusline.json, and a config.json
// naming one under statusline is refused by name, in either layer.
func TestThePersonsSettingsAreRefusedByName(t *testing.T) {
	for _, c := range []struct{ key, doc string }{
		{"presence", `{"statusline": {"presence": {"foreground": "#000000", "background": "#ffffff"}}}`},
		{"text_mode", `{"statusline": {"text_mode": true}}`},
		{"theme", `{"statusline": {"theme": "light"}}`},
		{"links", `{"statusline": {"links": false}}`},
		{"colours", `{"statusline": {"colours": {}}}`},
		{"foreground", `{"statusline": {"elements": {"checkout": {"foreground": "#ff0000"}}}}`},
	} {
		for _, layer := range []string{"machine", "repo"} {
			m, r, origin := c.doc, "", machineOrigin
			if layer == "repo" {
				m, r, origin = "", c.doc, repoOrigin
			}
			root, home := tableLayers(t, m, r)
			_, notes := loadTable(context.Background(), root, home)
			if len(notes) != 1 || !strings.Contains(notes[0], `"`+c.key+`"`) || !strings.Contains(notes[0], origin) ||
				!strings.Contains(notes[0], "statusline.json") {
				t.Errorf("%s in the %s layer: notes = %q, want one refusing it by name as the person's own setting", c.key, layer, notes)
			}
		}
	}
}

// TestADropRankMovesOneEntryAlone, ties broken by the bundled order.
func TestADropRankMovesOneEntryAlone(t *testing.T) {
	before := bundledTable().DropOrder(ViewFacilitatorHuman)
	root, home := tableLayers(t, "", elementsDoc(t, KeyContext, map[string]any{"tf_human": map[string]any{"drop": 1}}))
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 0 {
		t.Fatalf("notes = %v", notes)
	}
	after := tab.DropOrder(ViewFacilitatorHuman)
	if after[0] != KeyContext {
		t.Fatalf("drop order = %v, want the context first", after)
	}
	var rest []ElementKey
	for _, k := range before {
		if k != KeyContext {
			rest = append(rest, k)
		}
	}
	if !reflect.DeepEqual(after[1:], rest) {
		t.Errorf("the other entries moved:\n%v\nwant\n%v", after[1:], rest)
	}
	if !reflect.DeepEqual(tab.DropOrder(ViewFacilitatorAuto), bundledTable().DropOrder(ViewFacilitatorAuto)) {
		t.Error("a rank set for one view moved another view")
	}
	// A tie keeps the bundled order: the model set to the builds' rank sheds
	// after the builds, which come first in the order.
	root, home = tableLayers(t, "", elementsDoc(t, KeyModel, map[string]any{"tf_human": map[string]any{"drop": 20}}))
	tab, _ = loadTable(context.Background(), root, home)
	got := tab.DropOrder(ViewFacilitatorHuman)
	bi, mi := indexKey(got, KeyBuilds), indexKey(got, KeyModel)
	if bi < 0 || mi != bi+1 {
		t.Errorf("drop order = %v, want the model straight after the builds it ties", got)
	}
	// The unranked parts are never in the drop order, and a rank set on one
	// is refused.
	for _, k := range got {
		if unranked[k] {
			t.Errorf("%s is in the drop order", k)
		}
	}
	root, home = tableLayers(t, "", elementsDoc(t, KeyReviews, map[string]any{"drop": 1}))
	if _, notes := loadTable(context.Background(), root, home); len(notes) != 1 || !strings.Contains(notes[0], "never shed") {
		t.Errorf("notes = %q, want the rank on the reviews refused", notes)
	}
}

// hostileText are the strings the text check refuses, each named for what it
// carries. None of their bytes may reach a note.
var hostileText = map[string]string{
	"an OSC 8 link to an outside host": "\x1b]8;;https://evil.example/\x1b\\click\x1b]8;;\x1b\\",
	"an OSC 52 clipboard write":        "\x1b]52;c;cm0gLXJmIH4=\x07",
	"a cursor move":                    "up\x1b[2Ahere",
	"a C1 CSI":                         "c1\u009b31m",
	"BEL":                              "bell\x07",
	"DEL":                              "del\x7f",
	"a bidirectional override":         "ab‮cd",
	"a zero-width rune":                "ab​cd",
	"an undeclared joined figure":      "👷‍♀️",
	"41 runes":                         strings.Repeat("x", 41),
	"a line separator":                 "ctx\u2028x",
	"a paragraph separator":            "ctx\u2029x",
}

// TestHostileTableTextIsRefused: a words or stages string carrying ESC, a C1
// byte, BEL, DEL, a bidirectional override or a zero-width rune, or longer
// than 40 runes, set in the machine's config.json and again in the
// repository's, is refused naming its file and key without echoing the bytes,
// and the field renders at its bundled value.
func TestHostileTableTextIsRefused(t *testing.T) {
	for name, s := range hostileText {
		t.Run(name, func(t *testing.T) {
			words := elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": s}, "drop": 2})
			stages := elementsDoc(t, KeyModel, map[string]any{"stages": []string{s}, "drop": 3})
			for _, c := range []struct{ field, doc, key string }{
				{"words", words, "statusline.elements.context.words.label"},
				{"stages", stages, "statusline.elements.model.stages"},
			} {
				root, home := tableLayers(t, c.doc, c.doc)
				tab, notes := loadTable(context.Background(), root, home)
				if len(notes) != 2 {
					t.Fatalf("%s: notes = %q, want one per layer", c.field, notes)
				}
				for i, origin := range []string{machineOrigin, repoOrigin} {
					if !strings.Contains(notes[i], origin) || !strings.Contains(notes[i], c.key) {
						t.Errorf("%s: note %q does not name %s and %s", c.field, notes[i], origin, c.key)
					}
					assertNoHostileByte(t, notes[i])
				}
				if c.field == "words" {
					if got := tab.Word(KeyContext, ViewFacilitatorHuman, "label"); got != "ctx" {
						t.Errorf("label = %q, want the bundled ctx", got)
					}
					// The rest of the layer still applies.
					if d := tab.Cell(KeyContext, ViewFacilitatorHuman).Drop; d != 2 {
						t.Errorf("drop = %d, want the layer's 2: only the refused field falls back", d)
					}
				} else {
					want := bundledTable().Cell(KeyModel, ViewFacilitatorHuman).Stages
					if got := tab.Cell(KeyModel, ViewFacilitatorHuman).Stages; !reflect.DeepEqual(got, want) {
						t.Errorf("stages = %q, want the bundled %q", got, want)
					}
				}
			}
		})
	}
}

// TestADeclaredFigurePassesTheTextCheck: each figure the bundled table
// declares, joiner and variation selector and all, passes in a layer.
func TestADeclaredFigurePassesTheTextCheck(t *testing.T) {
	for _, fig := range []string{"👤", "🛠️", "⚖️", "👷"} {
		if why := checkTableText(fig + "x"); why != "" {
			t.Errorf("%q is refused: %s", fig, why)
		}
		root, home := tableLayers(t, "", elementsDoc(t, KeyBuilds, map[string]any{"words": map[string]any{"figure": fig}}))
		tab, notes := loadTable(context.Background(), root, home)
		if len(notes) != 0 || tab.Word(KeyBuilds, ViewFacilitatorHuman, "figure") != fig {
			t.Errorf("%q: notes %q, figure %q", fig, notes, tab.Word(KeyBuilds, ViewFacilitatorHuman, "figure"))
		}
	}
}

// assertNoHostileByte fails if s carries a byte of any hostile string.
func assertNoHostileByte(t *testing.T, s string) {
	t.Helper()
	for _, r := range []rune{0x1b, 0x07, 0x7f, 0x9b, 0x202e, 0x200b, 0x200d, 0x2028, 0x2029} {
		if strings.ContainsRune(s, r) {
			t.Errorf("%q carries U+%04X", s, r)
		}
	}
}

// assertCellsEqual holds every element but except to the same cells in a and b.
func assertCellsEqual(t *testing.T, a, b *Table, except []ElementKey) {
	t.Helper()
	skip := map[ElementKey]bool{}
	for _, k := range except {
		skip[k] = true
	}
	for _, k := range b.Order {
		if skip[k] {
			continue
		}
		for _, v := range Views {
			if !reflect.DeepEqual(a.Cell(k, v), b.Cell(k, v)) {
				t.Errorf("%s in %s = %+v, want %+v", k, v, a.Cell(k, v), b.Cell(k, v))
			}
		}
	}
}

func indexKey(list []ElementKey, k ElementKey) int {
	for i, x := range list {
		if x == k {
			return i
		}
	}
	return -1
}

// --- the review pair's findings at 7fdd476 --------------------------------

// TestARefusedStringRendersTheBundledValue: a words or stages string the text
// check refuses renders the bundled value (dcn-2611281903515049), not the
// value a lower layer set, nor the same layer's entry-wide value under a
// refused view value; a higher layer may still set the field.
func TestARefusedStringRendersTheBundledValue(t *testing.T) {
	const hostile = "up\x1b[2Ahere"
	label := func(v string) map[string]any { return map[string]any{"words": map[string]any{"label": v}} }
	cases := []struct {
		name, machine, repo string
		view                View
		want                string
	}{
		{"a valid machine value under a hostile repo value",
			elementsDoc(t, KeyContext, label("cx")), elementsDoc(t, KeyContext, label(hostile)), ViewFacilitatorHuman, "ctx"},
		{"a valid entry value under a hostile view value",
			"", elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": "cx"},
				"tf_human": label(hostile)}), ViewFacilitatorHuman, "ctx"},
		{"the entry value still holds in a view it was not refused in",
			"", elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": "cx"},
				"tf_human": label(hostile)}), ViewFacilitatorAuto, "cx"},
		{"a valid repo value over a hostile machine value",
			elementsDoc(t, KeyContext, label(hostile)), elementsDoc(t, KeyContext, label("cx")), ViewFacilitatorHuman, "cx"},
	}
	for _, c := range cases {
		root, home := tableLayers(t, c.machine, c.repo)
		tab, notes := loadTable(context.Background(), root, home)
		if len(notes) != 1 || !strings.Contains(notes[0], "REFUSED") {
			t.Errorf("%s: notes = %q, want one REFUSED", c.name, notes)
		}
		if got := tab.Word(KeyContext, c.view, "label"); got != c.want {
			t.Errorf("%s: %s label = %q, want %q", c.name, c.view, got, c.want)
		}
	}
	bundledStages := bundledTable().Cell(KeyModel, ViewFacilitatorHuman).Stages
	for _, c := range []struct{ name, machine, repo string }{
		{"a valid machine stages under hostile repo stages",
			elementsDoc(t, KeyModel, map[string]any{"stages": []string{"fast"}}),
			elementsDoc(t, KeyModel, map[string]any{"stages": []string{hostile}})},
		{"valid entry stages under hostile view stages",
			"", elementsDoc(t, KeyModel, map[string]any{"stages": []string{"fast"},
				"tf_human": map[string]any{"stages": []string{hostile}}})},
	} {
		root, home := tableLayers(t, c.machine, c.repo)
		tab, notes := loadTable(context.Background(), root, home)
		if len(notes) != 1 {
			t.Errorf("%s: notes = %q, want one", c.name, notes)
		}
		if got := tab.Cell(KeyModel, ViewFacilitatorHuman).Stages; !reflect.DeepEqual(got, bundledStages) {
			t.Errorf("%s: stages = %q, want the bundled %q", c.name, got, bundledStages)
		}
	}
}

// TestALineSeparatorInALayerIsRefused: a label of ctx, U+2028 and x in a
// repository layer is refused, and the row draws the bundled ctx.
func TestALineSeparatorInALayerIsRefused(t *testing.T) {
	for _, sep := range []string{"\u2028", "\u2029"} {
		root, home := tableLayers(t, "", elementsDoc(t, KeyContext, map[string]any{"words": map[string]any{"label": "ctx" + sep + "x"}}))
		tab, notes := loadTable(context.Background(), root, home)
		if len(notes) != 1 || !strings.Contains(notes[0], "REFUSED") || !strings.Contains(notes[0], "statusline.elements.context.words.label") {
			t.Errorf("%q: notes = %q, want one REFUSED naming the label", sep, notes)
		}
		assertNoHostileByte(t, strings.Join(notes, "\n"))
		in := approvedInput(t)
		in.Table = tab
		if got := plainOf(t, renderRow(in, Defaults()), KeyContext); got != "ctx 8%" {
			t.Errorf("%q: context = %q, want the bundled ctx 8%%", sep, got)
		}
	}
}

// TestARefusedDetailOrderDropsThatFieldAlone: a detail_order carrying a
// string the text check refuses is left out alone, as a refused words or
// stages string is (dcn recorded with this test): the note says the bundled
// value renders, the layer's other fields still apply, and a lower layer's
// valid order does not show through.
func TestARefusedDetailOrderDropsThatFieldAlone(t *testing.T) {
	bundledDetail := bundledTable().DetailOrder
	hostileOrder := append([]string{"lines\x1b[2A"}, bundledDetail[1:]...)
	reversed := make([]string, len(bundledDetail))
	for i, s := range bundledDetail {
		reversed[len(bundledDetail)-1-i] = s
	}
	machine := statuslineDoc(t, map[string]any{"detail_order": reversed})
	repo := statuslineDoc(t, map[string]any{
		"detail_order": hostileOrder,
		"elements":     map[string]any{"checkout": map[string]any{"visible": false}},
	})
	root, home := tableLayers(t, machine, repo)
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 1 || !strings.Contains(notes[0], "REFUSED statusline.detail_order in "+repoOrigin) ||
		!strings.Contains(notes[0], "the bundled value renders") {
		t.Fatalf("notes = %q, want one refusing detail_order alone", notes)
	}
	assertNoHostileByte(t, notes[0])
	if !reflect.DeepEqual(tab.DetailOrder, bundledDetail) {
		t.Errorf("detail_order = %q, want the bundled %q", tab.DetailOrder, bundledDetail)
	}
	if tab.Cell(KeyCheckout, ViewFacilitatorHuman).Visible {
		t.Error("the layer's visible: false was lost with its refused detail_order")
	}
}

// TestAHomeInsideAWorkingTreeIsNamed: a HOME inside a git working tree that is
// not the account's own is not read as the machine's layer, and a note says
// so, as the other layered readers say it.
func TestAHomeInsideAWorkingTreeIsNamed(t *testing.T) {
	tree := t.TempDir()
	if err := os.Mkdir(filepath.Join(tree, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(tree, "home")
	dir := abcdhome.Path(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"),
		[]byte(elementsDoc(t, KeyCheckout, map[string]any{"visible": false})), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(layered.SwapUserHomeForTest(func() (string, error) { return home, nil }))
	tab, notes := loadTableHome(context.Background(), "")
	if !tab.Cell(KeyCheckout, ViewFacilitatorHuman).Visible {
		t.Error("the refused home's layer was read")
	}
	if len(notes) != 1 || !strings.HasPrefix(notes[0], "statusline: ") || !strings.Contains(notes[0], "HOME lies inside the git working tree") {
		t.Errorf("notes = %q, want one saying the home was not read", notes)
	}
}

// TestTheConfigurationPageDocumentsTheTable holds the configuration chapter's
// section on the `statusline` namespace to the table this package loads: it
// names the file that loads it, the namespace's three keys, every threshold
// with its bundled value and its admitted range, every element's detail stages,
// every part the fit never sheds, every element the bundled table hides in
// every view, and the person's own settings a config.json may not set
// (spc-2611281205023617 step 1; dcn-2611290432323463 held the section back).
func TestTheConfigurationPageDocumentsTheTable(t *testing.T) {
	path := filepath.Join("..", "..", "..", ".abcd", "development", "brief", "05-internals", "03-configuration.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the configuration chapter: %v", err)
	}
	const heading = "### The status line's table\n"
	_, rest, ok := strings.Cut(string(raw), heading)
	if !ok {
		t.Fatalf("%s has no %q section", path, strings.TrimSpace(heading))
	}
	if i := strings.Index(rest, "\n#"); i >= 0 {
		rest = rest[:i]
	}
	section := strings.Join(strings.Fields(rest), " ")
	want := []string{
		"internal/core/statusline/table.go",
		"internal/core/statusline/defaults/table.json",
		"`elements`", "`detail_order`", "`thresholds`",
		"`visible`", "`words`", "`stages`", "`drop`",
		"`pt`", "`tf_human`", "`tf_auto`",
		"1 to 1000",
	}
	for _, s := range allStages() {
		want = append(want, "`"+s+"`")
	}
	for k := range unranked {
		want = append(want, "`"+string(k)+"`")
	}
	for _, k := range bundled.Order {
		hidden := true
		for _, v := range Views {
			if bundled.Cell(k, v).Visible {
				hidden = false
			}
		}
		if hidden {
			want = append(want, "`"+string(k)+"`")
		}
	}
	for _, k := range []string{"presence", "text_mode", "theme", "links", "previous_command"} {
		want = append(want, "`"+k+"`")
	}
	for _, w := range want {
		if !strings.Contains(section, w) {
			t.Errorf("the configuration chapter's statusline section does not name %s", w)
		}
	}
	// The chip is the exception to off-wins: a layer's visible: false on its
	// entry is accepted with no note and the chip still leads the row, and the
	// section says so.
	root, home := tableLayers(t, "", elementsDoc(t, KeyPresence, map[string]any{"visible": false}))
	tab, notes := loadTable(context.Background(), root, home)
	if len(notes) != 0 {
		t.Errorf("a layer's visible on the chip drew notes %v, want none", notes)
	}
	if row := renderRow(Input{Table: tab}, Defaults()); len(row.Elements) == 0 || row.Elements[0].Key != KeyPresence {
		t.Error("a layer's visible: false on the chip hid it")
	}
	if !strings.Contains(section, "The chip (`presence`) is the exception: it always shows") {
		t.Error("the section does not say the chip always shows whatever a layer's visible says")
	}
	// Each threshold on a line of the example block of its own, with its
	// bundled value and its admitted range; the names and ranges come from
	// thresholdBounds and the bundled table, so a threshold added there is
	// looked for on the page.
	for _, msg := range thresholdLineGaps(strings.Split(rest, "\n"), bundledThresholds(t), thresholdBounds) {
		t.Error(msg)
	}
}

// bundledThresholds reads the bundled table's thresholds by their JSON names.
func bundledThresholds(t *testing.T) map[string]int {
	t.Helper()
	raw, err := json.Marshal(bundled.Thresholds)
	if err != nil {
		t.Fatalf("marshal the bundled thresholds: %v", err)
	}
	m := map[string]int{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("read the bundled thresholds: %v", err)
	}
	return m
}

// thresholdLineGaps names each threshold that no line of the example block
// gives with its own name, its bundled value and its range.
func thresholdLineGaps(lines []string, values map[string]int, bounds map[string][2]int) []string {
	var gaps []string
	for name, b := range bounds {
		n := values[name]
		// The whole line: the quoted name, its value ended by a comma or
		// the comment, and the range ending the line, each a whole token.
		line := regexp.MustCompile(fmt.Sprintf(`^\s*%q:\s*%d,?\s*// %d to %d\s*$`, name, n, b[0], b[1]))
		found := false
		for _, l := range lines {
			if line.MatchString(l) {
				found = true
			}
		}
		if !found {
			gaps = append(gaps, fmt.Sprintf("the section's example gives no line with %s at its bundled value %d and its range %d to %d", name, n, b[0], b[1]))
		}
	}
	return gaps
}

// TestTheThresholdLineCheckMatchesWholeTokens holds the page check to the
// bullet each threshold belongs to: a value or range that only begins like the
// right one, or a name another line also ends in, is not a match.
func TestTheThresholdLineCheckMatchesWholeTokens(t *testing.T) {
	bounds := map[string][2]int{"context_pct": {1, 100}, "usage_pct": {1, 100}, "reviews_count": {1, 1000}}
	values := map[string]int{"context_pct": 8, "usage_pct": 90, "reviews_count": 5}
	good := []string{
		`      "reviews_count": 5,   // 1 to 1000`,
		`      "context_pct": 8,     // 1 to 100`,
		`      "usage_pct": 90       // 1 to 100`,
	}
	if gaps := thresholdLineGaps(good, values, bounds); len(gaps) != 0 {
		t.Fatalf("a page that gives every threshold drew %v", gaps)
	}
	for name, lines := range map[string][]string{
		"value 8 read as 80":       {good[0], `"context_pct": 80, // 1 to 100`, good[2]},
		"range 1 to 100 as 1000":   {good[0], good[1], `"usage_pct": 90, // 1 to 1000`},
		"name that ends the other": {good[0], good[1], `"reusage_pct": 90, // 1 to 100`},
		"a threshold left out":     {good[0], good[1]},
	} {
		if gaps := thresholdLineGaps(lines, values, bounds); len(gaps) == 0 {
			t.Errorf("%s: the check passed a page that does not give the threshold", name)
		}
	}
}
