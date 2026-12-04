package statusline

// The table: one entry per element, a column per view, the thresholds beside
// it (itd-2611031342000215 decisions 13 and 28; spc-2611281205023617 step 1).
//
// The bundled table is DATA, defaults/table.json, embedded and checked at init
// as defaults/statusline.json is, so a malformed default is a build-time panic.
// It carries the row's order and separator, which no layer may change, and for
// every element its fields: whether it shows (`visible`), its words (`words`,
// a map of named slots), the detail stages it carries (`stages`) and the rank
// the fit sheds it at (`drop`). A field set at an entry's top applies to every
// view; a field set under a view (`pt`, `tf_human`, `tf_auto`) applies to that
// view alone and wins the entry's top.
//
// Two layers override it, through internal/core/layered under the one
// namespace `statusline`: the machine's ~/.abcd.noindex/config.json, then the
// repository's .abcd/config.json, read from the working tree as a file with no
// git question. Each field is replaced whole (a word slot is its own field).
// For every field but `visible` the repository's value wins the machine's;
// `visible: false` from either layer hides the element, which is
// spc-2611251806215442's rule (switches.go), and only a layer's `true` with no
// layer's `false` shows an element the bundled table hides.
//
// THE TABLE'S TEXT IS CHECKED AS IT LOADS. A repository's file is written by
// whoever commits to it and its words reach the terminal, so every `words` and
// `stages` string from either layer is judged before any of it reaches an
// element (checkTableText); a refused string is named by its file and key,
// never echoed, and its field renders at the bundled value. The bundled table
// passes the same check at init.

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// View is one column of the table: the product thinker's view, the
// facilitator's working by hand, and the facilitator's under auto.
type View string

const (
	ViewProductThinker   View = "pt"
	ViewFacilitatorHuman View = "tf_human"
	ViewFacilitatorAuto  View = "tf_auto"
)

// Views lists the table's columns in their fixed order.
var Views = []View{ViewProductThinker, ViewFacilitatorHuman, ViewFacilitatorAuto}

// TableNamespace is the key the table's layers sit under in config.json.
const TableNamespace = "statusline"

// maxTableTextRunes bounds every words and stages string a layer sets.
const maxTableTextRunes = 40

// declaredEmoji are the figures the bundled table declares. A joiner or a
// variation selector inside one of them is admitted by the text check, which
// sets these sequences aside before it judges a string, since Sanitize maps a
// joiner to '?' and a joined figure would otherwise fail the table's own check.
var declaredEmoji = []string{"👤", "🛠️", "⚖️", "👷"}

// elementWords names each element's word slots. A layer may set only these.
var elementWords = map[ElementKey][]string{
	KeyReviews:   {"figure"},
	KeyWaiting:   {"label"},
	KeyBuilds:    {"figure"},
	KeyDecisions: {"figure"},
	KeyPRs:       {"label"},
	KeyModel:     {"fast"},
	KeyAgents:    {"figure", "failed"},
	KeyContext:   {"label"},
	KeyUsage:     {"label"},
	KeyFiveHour:  {"label"},
	KeySevenDay:  {"label"},
	KeyIntents:   {"label"},
	KeyIssues:    {"label"},
	KeySpend:     {"label"},
}

// elementStages names the detail stages each element can carry. An element's
// `stages` is a subset of its own; the table's detail_order is all of them.
var elementStages = map[ElementKey][]string{
	KeySession: {"lines_changed", "token_total"},
	KeyBuilds:  {"lane_list"},
	KeyModel:   {"fast", "effort"},
	KeyUsage:   {"seven_day_reset", "pace", "five_hour_reset", "projection"},
}

// unranked are the parts the fit never sheds: they carry no drop rank, and a
// layer setting one is refused.
var unranked = map[ElementKey]bool{KeyPresence: true, KeyReviews: true, KeyWaiting: true, KeyPrompts: true, KeyDecisions: true}

// personKeys are the person's own settings, kept in statusline.json because
// they are about the terminal the row is drawn on: a config.json naming one
// under `statusline`, or under an element, is refused by name (decision 13).
var personKeys = map[string]bool{
	"presence": true, "text_mode": true, "theme": true, "links": true,
	"colours": true, "colors": true, "colour": true, "color": true,
	"foreground": true, "background": true, "disabled": true, "previous_command": true,
}

// Thresholds are the figures the elements are judged against.
type Thresholds struct {
	ReviewsCount    int `json:"reviews_count"`
	ReviewsAgeHours int `json:"reviews_age_hours"`
	KeyBudgetPct    int `json:"key_budget_pct"`
	ContextPct      int `json:"context_pct"`
	UsagePct        int `json:"usage_pct"`
	Margin          int `json:"margin"`
	LabelCut        int `json:"label_cut"`
}

// thresholdBounds are each threshold's admitted range, inclusive.
var thresholdBounds = map[string][2]int{
	"reviews_count": {1, 1000}, "reviews_age_hours": {1, 10000}, "key_budget_pct": {1, 100},
	"context_pct": {1, 100}, "usage_pct": {1, 100}, "margin": {0, 200}, "label_cut": {5, 200},
}

// Cell is one element's resolved fields in one view.
type Cell struct {
	Visible bool
	Words   map[string]string
	Stages  []string
	// Drop is the rank the fit sheds the element at, lower first, ties by
	// order; 0 for an unranked part, which is never shed.
	Drop int
}

// HasStage reports whether the cell carries the detail stage s.
func (c Cell) HasStage(s string) bool {
	for _, x := range c.Stages {
		if x == s {
			return true
		}
	}
	return false
}

// Table is the resolved table the row renders from.
type Table struct {
	Order       []ElementKey
	Separator   string
	DetailOrder []string
	Thresholds  Thresholds
	cells       map[ElementKey]map[View]Cell
}

// Cell returns k's fields in view v; an element the table does not hold is a
// hidden cell.
func (t *Table) Cell(k ElementKey, v View) Cell {
	if t == nil {
		return Cell{}
	}
	return t.cells[k][v]
}

// Word returns k's word slot in view v.
func (t *Table) Word(k ElementKey, v View, slot string) string { return t.Cell(k, v).Words[slot] }

// fieldSpec is one layer's fields for an entry or a view. A nil pointer is a
// field the layer does not set. refusedWords and refusedStages mark a field
// the text check refused: overlay puts the bundled value back at that layer's
// turn, so neither a lower layer's value nor the entry-wide one shows through.
type fieldSpec struct {
	Visible *bool             `json:"visible"`
	Words   map[string]string `json:"words"`
	Stages  *[]string         `json:"stages"`
	Drop    *int              `json:"drop"`

	refusedWords  map[string]bool
	refusedStages bool
}

// entrySpec is one layer's entry: fields for every view, then per view.
type entrySpec struct {
	fieldSpec
	Views map[View]fieldSpec
}

// tableSpec is one layer's table: the bundled file, or a config.json's
// `statusline` object.
type tableSpec struct {
	SchemaVersion int
	Separator     *string
	Order         []ElementKey
	Elements      map[ElementKey]entrySpec
	DetailOrder   *[]string
	Thresholds    map[string]int

	// refusedDetailOrder marks a detail_order the text check refused, which
	// overlay resets to the bundled order as it does a refused words field.
	refusedDetailOrder bool
}

//go:embed defaults/table.json
var tableJSON []byte

// bundled is the binary's own table, resolved once at init.
var bundled, bundledSpec = mustBundledTable()

func mustBundledTable() (*Table, tableSpec) {
	spec, err := parseTableSpec(tableJSON, true)
	if err != nil {
		panic("statusline: the bundled table is malformed: " + err.Error())
	}
	if refused := checkSpecText(&spec, "the bundled table"); len(refused) > 0 {
		panic("statusline: the bundled table fails its own text check: " + strings.Join(refused, "; "))
	}
	t, err := resolveBundled(spec)
	if err != nil {
		panic("statusline: the bundled table fails validation: " + err.Error())
	}
	for _, k := range allKeys {
		if t.cells[k] == nil {
			panic("statusline: the bundled table's order does not name " + string(k))
		}
	}
	return t, spec
}

// bundledTable returns the binary's own table.
func bundledTable() *Table { return bundled }

// knownKey reports whether k names an element this binary knows.
func knownKey(k ElementKey) bool {
	for _, x := range allKeys {
		if x == k {
			return true
		}
	}
	return false
}

// parseTableSpec decodes one table document. bundledFile admits the fields only
// the bundled file carries (schema_version, separator, order); a layer naming
// them is refused as an unknown key. Every unknown key, a person's setting
// named by name, and a value of the wrong type is an error.
func parseTableSpec(raw []byte, bundledFile bool) (tableSpec, error) {
	var top map[string]json.RawMessage
	if err := strictObject(raw, &top); err != nil {
		return tableSpec{}, err
	}
	spec := tableSpec{Elements: map[ElementKey]entrySpec{}}
	for _, k := range sortedKeys(top) {
		v := top[k]
		switch {
		case k == "elements":
			var els map[string]json.RawMessage
			if err := strictObject(v, &els); err != nil {
				return tableSpec{}, fmt.Errorf("elements: %w", err)
			}
			for _, name := range sortedKeys(els) {
				key := ElementKey(name)
				if bundledFile {
					if !validKeyName(name) {
						return tableSpec{}, fmt.Errorf("elements names %s, which is not an element key", quoteKey(name))
					}
				} else if !knownKey(key) {
					return tableSpec{}, fmt.Errorf("elements.%s is an unknown key; no element is called that", quoteKey(name))
				}
				e, err := parseEntry(key, els[name])
				if err != nil {
					return tableSpec{}, fmt.Errorf("elements.%s: %w", name, err)
				}
				spec.Elements[key] = e
			}
		case k == "detail_order":
			var d []string
			if err := strictValue(v, &d); err != nil {
				return tableSpec{}, fmt.Errorf("detail_order: %w", err)
			}
			spec.DetailOrder = &d
		case k == "thresholds":
			var th map[string]json.RawMessage
			if err := strictObject(v, &th); err != nil {
				return tableSpec{}, fmt.Errorf("thresholds: %w", err)
			}
			spec.Thresholds = map[string]int{}
			for _, name := range sortedKeys(th) {
				if _, ok := thresholdBounds[name]; !ok {
					return tableSpec{}, fmt.Errorf("thresholds.%s is an unknown key; the thresholds are %s", quoteKey(name), strings.Join(sortedBoundNames(), ", "))
				}
				var n int
				if err := strictValue(th[name], &n); err != nil {
					return tableSpec{}, fmt.Errorf("thresholds.%s: %w", name, err)
				}
				b := thresholdBounds[name]
				if n < b[0] || n > b[1] {
					return tableSpec{}, fmt.Errorf("thresholds.%s is %d, outside %d to %d", name, n, b[0], b[1])
				}
				spec.Thresholds[name] = n
			}
		case bundledFile && k == "schema_version":
			if err := strictValue(v, &spec.SchemaVersion); err != nil {
				return tableSpec{}, fmt.Errorf("schema_version: %w", err)
			}
		case bundledFile && k == "separator":
			var s string
			if err := strictValue(v, &s); err != nil {
				return tableSpec{}, fmt.Errorf("separator: %w", err)
			}
			spec.Separator = &s
		case bundledFile && k == "order":
			if err := strictValue(v, &spec.Order); err != nil {
				return tableSpec{}, fmt.Errorf("order: %w", err)
			}
		case personKeys[k]:
			return tableSpec{}, fmt.Errorf("%s is the person's own setting, kept in %s; a config.json may not set it", quoteKey(k), SettingsDisplay)
		default:
			return tableSpec{}, fmt.Errorf("%s is an unknown key; the namespace takes elements, detail_order, thresholds", quoteKey(k))
		}
	}
	return spec, nil
}

// parseEntry decodes one element's entry.
func parseEntry(k ElementKey, raw json.RawMessage) (entrySpec, error) {
	var obj map[string]json.RawMessage
	if err := strictObject(raw, &obj); err != nil {
		return entrySpec{}, err
	}
	e := entrySpec{Views: map[View]fieldSpec{}}
	top := map[string]json.RawMessage{}
	for _, name := range sortedKeys(obj) {
		switch View(name) {
		case ViewProductThinker, ViewFacilitatorHuman, ViewFacilitatorAuto:
			var vobj map[string]json.RawMessage
			if err := strictObject(obj[name], &vobj); err != nil {
				return entrySpec{}, fmt.Errorf("%s: %w", name, err)
			}
			f, err := parseFields(k, vobj)
			if err != nil {
				return entrySpec{}, fmt.Errorf("%s.%w", name, err)
			}
			e.Views[View(name)] = f
		default:
			top[name] = obj[name]
		}
	}
	f, err := parseFields(k, top)
	if err != nil {
		return entrySpec{}, err
	}
	e.fieldSpec = f
	return e, nil
}

// parseFields decodes the four fields of an entry or a view.
func parseFields(k ElementKey, obj map[string]json.RawMessage) (fieldSpec, error) {
	var f fieldSpec
	for _, name := range sortedKeys(obj) {
		v := obj[name]
		switch name {
		case "visible":
			var b bool
			if err := strictValue(v, &b); err != nil {
				return f, fmt.Errorf("visible: %w", err)
			}
			f.Visible = &b
		case "words":
			var w map[string]json.RawMessage
			if err := strictObject(v, &w); err != nil {
				return f, fmt.Errorf("words: %w", err)
			}
			f.Words = map[string]string{}
			for _, slot := range sortedKeys(w) {
				if !contains(elementWords[k], slot) {
					return f, fmt.Errorf("words.%s is an unknown key; %s", quoteKey(slot), slotsPhrase(k))
				}
				var s string
				if err := strictValue(w[slot], &s); err != nil {
					return f, fmt.Errorf("words.%s: %w", slot, err)
				}
				f.Words[slot] = s
			}
		case "stages":
			var s []string
			if err := strictValue(v, &s); err != nil {
				return f, fmt.Errorf("stages: %w", err)
			}
			f.Stages = &s
		case "drop":
			if unranked[k] {
				return f, fmt.Errorf("drop: %s is never shed, so it takes no rank", k)
			}
			var n int
			if err := strictValue(v, &n); err != nil {
				return f, fmt.Errorf("drop: %w", err)
			}
			if n < 1 || n > 1000 {
				return f, fmt.Errorf("drop is %d, outside 1 to 1000", n)
			}
			f.Drop = &n
		default:
			if personKeys[name] {
				return f, fmt.Errorf("%s is the person's own setting, kept in %s; a config.json may not set it", quoteKey(name), SettingsDisplay)
			}
			return f, fmt.Errorf("%s is an unknown key; an entry takes visible, words, stages, drop and the views pt, tf_human, tf_auto", quoteKey(name))
		}
	}
	return f, nil
}

// checkTableText judges one words or stages string, and says why it is
// refused, or "" for a string it admits. The declared figures are set aside
// first and the rest judged: no C0 or C1 control, no DEL, nothing Sanitize
// would change, no rune IsHidden reports, no line or paragraph separator
// (SanitizeLine's two), and no more than 40 runes in all.
func checkTableText(s string) string {
	if !utf8.ValidString(s) {
		return "it is not valid UTF-8"
	}
	if n := utf8.RuneCountInString(s); n > maxTableTextRunes {
		return fmt.Sprintf("it is %d runes long, past the %d-rune bound", n, maxTableTextRunes)
	}
	rest := s
	for _, e := range declaredEmoji {
		rest = strings.ReplaceAll(rest, e, "")
	}
	for _, r := range rest {
		switch {
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			return "it carries a control character"
		case r == 0x2028 || r == 0x2029:
			return "it carries a line or paragraph separator"
		case termsafe.IsHidden(r):
			return "it carries a bidirectional control or a zero-width rune"
		}
	}
	if termsafe.SanitizeLine(rest) != rest {
		return "it carries a character the terminal mask would change"
	}
	return ""
}

// checkSpecText applies checkTableText to every words and stages string of a
// spec and to its detail_order, removes each refused field from it and marks
// it refused, so overlay renders the bundled value there, and returns one
// note per refusal, naming origin and the key, never the bytes.
func checkSpecText(spec *tableSpec, origin string) []string {
	var notes []string
	refuse := func(key, why string) {
		notes = append(notes, "statusline: REFUSED "+TableNamespace+"."+key+" in "+origin+" — "+why+"; the bundled value renders")
	}
	fix := func(prefix string, f *fieldSpec) {
		for _, slot := range sortedKeys(f.Words) {
			if why := checkTableText(f.Words[slot]); why != "" {
				refuse(prefix+"words."+slot, why)
				delete(f.Words, slot)
				if f.refusedWords == nil {
					f.refusedWords = map[string]bool{}
				}
				f.refusedWords[slot] = true
			}
		}
		if f.Stages != nil {
			for _, s := range *f.Stages {
				if why := checkTableText(s); why != "" {
					refuse(prefix+"stages", why)
					f.Stages = nil
					f.refusedStages = true
					break
				}
			}
		}
	}
	for _, k := range sortedElementKeys(spec.Elements) {
		e := spec.Elements[k]
		fix("elements."+string(k)+".", &e.fieldSpec)
		for _, v := range Views {
			if f, ok := e.Views[v]; ok {
				fix("elements."+string(k)+"."+string(v)+".", &f)
				e.Views[v] = f
			}
		}
		spec.Elements[k] = e
	}
	if spec.DetailOrder != nil {
		for _, s := range *spec.DetailOrder {
			if why := checkTableText(s); why != "" {
				refuse("detail_order", why)
				spec.DetailOrder = nil
				spec.refusedDetailOrder = true
				break
			}
		}
	}
	return notes
}

// checkStages refuses a stage an element cannot carry, or a detail_order that
// is not exactly the table's stages in some order. It runs after the text
// check, so a stage it names is one already judged safe to print.
func checkStages(spec tableSpec) error {
	for _, k := range sortedElementKeys(spec.Elements) {
		e := spec.Elements[k]
		check := func(at string, f fieldSpec) error {
			if f.Stages == nil {
				return nil
			}
			seen := map[string]bool{}
			for _, s := range *f.Stages {
				if !contains(elementStages[k], s) {
					return fmt.Errorf("elements.%s%sstages names %s, which %s does not carry; %s", k, at, quoteKey(s), k, stagesPhrase(k))
				}
				if seen[s] {
					return fmt.Errorf("elements.%s%sstages names %s twice", k, at, s)
				}
				seen[s] = true
			}
			return nil
		}
		if err := check(".", e.fieldSpec); err != nil {
			return err
		}
		for _, v := range Views {
			if f, ok := e.Views[v]; ok {
				if err := check("."+string(v)+".", f); err != nil {
					return err
				}
			}
		}
	}
	if spec.DetailOrder != nil {
		want := allStages()
		got := append([]string(nil), *spec.DetailOrder...)
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			return fmt.Errorf("detail_order must name each detail stage once (%s)", strings.Join(want, ", "))
		}
	}
	return nil
}

// resolveBundled turns the bundled spec into a whole table: every element in
// the order, every field resolved for every view.
func resolveBundled(spec tableSpec) (*Table, error) {
	if spec.SchemaVersion != 1 {
		return nil, fmt.Errorf("schema_version must be 1, got %d", spec.SchemaVersion)
	}
	if spec.Separator == nil || *spec.Separator == "" {
		return nil, errors.New("no separator")
	}
	if len(spec.Order) == 0 || spec.Order[0] != KeyPresence {
		return nil, errors.New("the order does not open with the chip")
	}
	if err := checkStages(spec); err != nil {
		return nil, err
	}
	if spec.DetailOrder == nil {
		return nil, errors.New("no detail_order")
	}
	t := &Table{
		Order:       append([]ElementKey(nil), spec.Order...),
		Separator:   *spec.Separator,
		DetailOrder: append([]string(nil), *spec.DetailOrder...),
		cells:       map[ElementKey]map[View]Cell{},
	}
	seen := map[ElementKey]bool{}
	for _, k := range spec.Order {
		if seen[k] {
			return nil, fmt.Errorf("the order names %s twice", k)
		}
		seen[k] = true
		e, ok := spec.Elements[k]
		if !ok {
			return nil, fmt.Errorf("the order names %s, which has no entry", k)
		}
		t.cells[k] = map[View]Cell{}
		for _, v := range Views {
			f := e.Views[v]
			c := Cell{Words: map[string]string{}}
			switch {
			case f.Visible != nil:
				c.Visible = *f.Visible
			case e.Visible != nil:
				c.Visible = *e.Visible
			default:
				return nil, fmt.Errorf("%s has no visible for %s", k, v)
			}
			for _, slot := range elementWords[k] {
				w, ok := f.Words[slot]
				if !ok {
					w, ok = e.Words[slot]
				}
				if !ok {
					return nil, fmt.Errorf("%s has no word %s for %s", k, slot, v)
				}
				c.Words[slot] = w
			}
			switch {
			case f.Stages != nil:
				c.Stages = append([]string(nil), *f.Stages...)
			case e.Stages != nil:
				c.Stages = append([]string(nil), *e.Stages...)
			default:
				return nil, fmt.Errorf("%s has no stages for %s", k, v)
			}
			switch {
			case unranked[k]:
			case f.Drop != nil:
				c.Drop = *f.Drop
			case e.Drop != nil:
				c.Drop = *e.Drop
			default:
				return nil, fmt.Errorf("%s has no drop for %s", k, v)
			}
			t.cells[k][v] = c
		}
	}
	for k := range spec.Elements {
		if !seen[k] {
			return nil, fmt.Errorf("%s has an entry but no place in the order", k)
		}
	}

	th := spec.Thresholds
	for name := range thresholdBounds {
		if _, ok := th[name]; !ok {
			return nil, fmt.Errorf("no threshold %s", name)
		}
	}
	t.Thresholds = thresholdsOf(th)
	return t, nil
}

func thresholdsOf(m map[string]int) Thresholds {
	return Thresholds{
		ReviewsCount: m["reviews_count"], ReviewsAgeHours: m["reviews_age_hours"], KeyBudgetPct: m["key_budget_pct"],
		ContextPct: m["context_pct"], UsagePct: m["usage_pct"], Margin: m["margin"], LabelCut: m["label_cut"],
	}
}

// layerSpec is one layer that loaded, with the name its notes use.
type layerSpec struct {
	origin string
	spec   tableSpec
}

// loadTableHome resolves the table for the checkout at root: the bundled table
// with the machine's and then the repository's config.json over it. It reads
// two small files and asks git nothing. A layer that cannot be read, or whose
// `statusline` object holds an unknown key, a person's setting or a value of
// the wrong type, is left out whole and named in a note; a words or stages
// string the text check refuses is left out alone, its field at the bundled
// value, and named. The row always renders.
func loadTableHome(ctx context.Context, root string) (*Table, []string) {
	r, note := layered.HomeRoots()
	t, notes := loadTable(ctx, root, r.Home)
	if note != "" {
		// A home refused as the machine's layer is said, as every layered
		// reader says it: its visible: false would otherwise stop applying
		// with nothing on stderr.
		notes = append([]string{"statusline: " + termsafe.Sanitize(note)}, notes...)
	}
	return t, notes
}

// loadTable is loadTableHome with the machine layer's home given; "" reads no
// machine layer.
func loadTable(ctx context.Context, root, home string) (*Table, []string) {
	var layers []layerSpec
	var notes []string
	if home != "" {
		l, n := readLayer(ctx, layered.Roots{Home: home}, layered.Config.MachineOrigin())
		notes = append(notes, n...)
		if l != nil {
			layers = append(layers, *l)
		}
	}
	if root != "" {
		l, n := readLayer(ctx, layered.Roots{Repo: root, HomeRefused: true}, layered.Config.RepoOrigin())
		notes = append(notes, n...)
		if l != nil {
			layers = append(layers, *l)
		}
	}
	if len(layers) == 0 {
		return bundled, notes
	}
	return overlay(bundled, layers), notes
}

// readLayer reads one layer's `statusline` object, or nil when the layer is
// absent, holds none, or is left out (with the note saying why).
func readLayer(ctx context.Context, r layered.Roots, origin string) (*layerSpec, []string) {
	// Every key a refusal names is bounded where it is quoted (quoteKey, and
	// layered's own echoes), so the whole reason is kept, masked.
	refused := func(err error) []string {
		return []string{"statusline: IGNORED the " + TableNamespace + " settings in " + origin + " — " +
			termsafe.Sanitize(err.Error()) + "; the row renders without them"}
	}
	s, err := layered.LoadContext(ctx, layered.Config, r)
	if err != nil {
		msg := err.Error()
		if strings.HasPrefix(msg, origin) {
			msg = strings.TrimLeft(strings.TrimPrefix(msg, origin), " :")
		}
		return nil, refused(errors.New(msg))
	}
	found, err := s.Lookup(TableNamespace)
	if err != nil {
		return nil, refused(err)
	}
	if len(found) > 0 {
		spec, err := parseTableSpec(found[0].Raw, false)
		if err != nil {
			return nil, refused(err)
		}
		notes := checkSpecText(&spec, origin)
		if err := checkStages(spec); err != nil {
			return nil, append(notes, refused(err)...)
		}
		// The miscased and dotted spellings Lookup cannot see.
		if err := s.Claim(TableNamespace, "elements", "detail_order", "thresholds"); err != nil {
			return nil, append(notes, refused(errors.New(stripOrigin(err.Error(), origin)))...)
		}
		return &layerSpec{origin: origin, spec: spec}, notes
	}
	if err := s.Claim(TableNamespace, "elements", "detail_order", "thresholds"); err != nil {
		return nil, refused(errors.New(stripOrigin(err.Error(), origin)))
	}
	return nil, nil
}

func stripOrigin(msg, origin string) string {
	if i := strings.Index(msg, "): "); i >= 0 && strings.HasPrefix(msg, origin) {
		return msg[i+3:]
	}
	return msg
}

// overlay lays the layers, lowest first, over the base table. For every field
// but visible the last layer that sets it wins; for visible, see shownBy.
func overlay(base *Table, layers []layerSpec) *Table {
	t := &Table{
		Order:       base.Order,
		Separator:   base.Separator,
		DetailOrder: base.DetailOrder,
		Thresholds:  base.Thresholds,
		cells:       map[ElementKey]map[View]Cell{},
	}
	th := map[string]int{}
	for _, l := range layers {
		switch {
		case l.spec.DetailOrder != nil:
			t.DetailOrder = append([]string(nil), *l.spec.DetailOrder...)
		case l.spec.refusedDetailOrder:
			t.DetailOrder = base.DetailOrder
		}
		for k, v := range l.spec.Thresholds {
			th[k] = v
		}
	}
	if len(th) > 0 {
		cur := map[string]int{
			"reviews_count": base.Thresholds.ReviewsCount, "reviews_age_hours": base.Thresholds.ReviewsAgeHours,
			"key_budget_pct": base.Thresholds.KeyBudgetPct, "context_pct": base.Thresholds.ContextPct,
			"usage_pct": base.Thresholds.UsagePct, "margin": base.Thresholds.Margin, "label_cut": base.Thresholds.LabelCut,
		}
		for k, v := range th {
			cur[k] = v
		}
		t.Thresholds = thresholdsOf(cur)
	}
	for _, k := range base.Order {
		t.cells[k] = map[View]Cell{}
		for _, v := range Views {
			own := base.cells[k][v]
			c := own
			c.Words = copyWords(c.Words)
			var votes []*bool
			for _, l := range layers {
				e, ok := l.spec.Elements[k]
				if !ok {
					votes = append(votes, nil)
					continue
				}
				f := e.Views[v]
				votes = append(votes, pick(f.Visible, e.Visible))
				// A field the text check refused in this layer renders the
				// bundled value (dcn-2611281903515049): the view's refusal
				// holds against the entry's value, and the layer's against a
				// lower layer's; a higher layer may still set it.
				for _, slot := range elementWords[k] {
					if w, ok := f.Words[slot]; ok {
						c.Words[slot] = w
					} else if f.refusedWords[slot] {
						c.Words[slot] = own.Words[slot]
					} else if w, ok := e.Words[slot]; ok {
						c.Words[slot] = w
					} else if e.refusedWords[slot] {
						c.Words[slot] = own.Words[slot]
					}
				}
				switch {
				case f.Stages != nil:
					c.Stages = append([]string(nil), (*f.Stages)...)
				case f.refusedStages:
					c.Stages = append([]string(nil), own.Stages...)
				case e.Stages != nil:
					c.Stages = append([]string(nil), (*e.Stages)...)
				case e.refusedStages:
					c.Stages = append([]string(nil), own.Stages...)
				}
				if d := pick(f.Drop, e.Drop); d != nil {
					c.Drop = *d
				}
			}
			c.Visible = shownBy(c.Visible, votes)
			t.cells[k][v] = c
		}
	}
	return t
}

func pick[T any](view, entry *T) *T {
	if view != nil {
		return view
	}
	return entry
}

func copyWords(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// --- small helpers ---------------------------------------------------------

// strictObject decodes raw as one JSON object, refusing null, another type,
// a key twice and trailing content.
func strictObject[T any](raw json.RawMessage, into *map[string]T) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("null is not an object")
	}
	if err := refuseDuplicates(raw); err != nil {
		return err
	}
	if err := strictValue(raw, into); err != nil {
		return err
	}
	if *into == nil {
		return errors.New("it is not an object")
	}
	return nil
}

func strictValue(raw json.RawMessage, into any) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("null is not a value")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("it does not decode as %s", typeWord(into))
	}
	if jsonstrict.NoTrailing(dec) != nil {
		return errors.New("trailing content")
	}
	return nil
}

func typeWord(v any) string {
	switch v.(type) {
	case *bool:
		return "true or false"
	case *int:
		return "a whole number"
	case *string:
		return "a string"
	case *[]string:
		return "a list of strings"
	case *[]ElementKey:
		return "a list of element keys"
	}
	return "an object"
}

// refuseDuplicates refuses an object holding one key twice at its top level.
func refuseDuplicates(raw json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return errors.New("it is not valid JSON")
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return errors.New("it is not an object")
	}
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return errors.New("it is not valid JSON")
		}
		k, _ := tok.(string)
		if seen[k] {
			return fmt.Errorf("it holds %s twice", quoteKey(k))
		}
		seen[k] = true
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return errors.New("it is not valid JSON")
		}
	}
	return nil
}

// quoteKey renders a key a file wrote for a note: bounded and %q-escaped, so
// no byte of it reaches a terminal raw.
func quoteKey(k string) string { return fmt.Sprintf("%q", layered.BoundKey(k)) }

func validKeyName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r == '_' || (r >= 'a' && r <= 'z')) {
			return false
		}
	}
	return true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func sortedKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedElementKeys(m map[ElementKey]entrySpec) []ElementKey {
	out := make([]ElementKey, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func sortedBoundNames() []string {
	out := make([]string, 0, len(thresholdBounds))
	for k := range thresholdBounds {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func allStages() []string {
	var out []string
	for _, s := range elementStages {
		out = append(out, s...)
	}
	sort.Strings(out)
	return out
}

func slotsPhrase(k ElementKey) string {
	if len(elementWords[k]) == 0 {
		return string(k) + " has no words"
	}
	return string(k) + "'s words are " + strings.Join(elementWords[k], ", ")
}

func stagesPhrase(k ElementKey) string {
	if len(elementStages[k]) == 0 {
		return "it carries no detail stage"
	}
	return "its stages are " + strings.Join(elementStages[k], ", ")
}

// DropOrder is the order the fit sheds whole elements in in view v: every
// ranked element, the lowest rank first, ties in the table's order. The
// unranked parts (the chip, the reviews, waiting and the decisions count) are
// never in it.
func (t *Table) DropOrder(v View) []ElementKey {
	var out []ElementKey
	for _, k := range t.Order {
		if !unranked[k] {
			out = append(out, k)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return t.Cell(out[i], v).Drop < t.Cell(out[j], v).Drop })
	return out
}
