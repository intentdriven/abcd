package dashboard

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// The frame's behaviour, run in the fake DOM (spc-2610040741034208 step 10;
// the intent's rules R1 to R12, decisions 83 and 85, D18, D21, D28, D29,
// D34). Each test drives the page as a person would and checks what a
// person would see.

// testLayers adds, through the layer engine every later step uses, the
// layers step 10 does not draw itself: a section with a card that covers
// it, a pop inside the card, a whole-screen layer, and a pop that can be
// ripped out. Each grows from a button of its own on the board.
const testLayers = `
const boardEl = frameEl("board");
const section = document.createElement("section");
section.className = "test-section";
const cardBtn = document.createElement("button"); cardBtn.type = "button"; cardBtn.textContent = "Open the card";
const wholeBtn = document.createElement("button"); wholeBtn.type = "button"; wholeBtn.textContent = "Open the timeline";
const keepBtn = document.createElement("button"); keepBtn.type = "button"; keepBtn.textContent = "Open the brief";
const ripBtn = document.createElement("button"); ripBtn.type = "button"; ripBtn.textContent = "Open what waits";
section.append(cardBtn, wholeBtn, keepBtn, ripBtn);
boardEl.append(section);
const cardShell = layerShell({ name: "test-card", title: "A card" });
const popBtn = document.createElement("button"); popBtn.type = "button"; popBtn.textContent = "Its details";
cardShell.body.append(popBtn);
const popShell = layerShell({ name: "test-pop", title: "Details" });
const wholeShell = layerShell({ name: "test-whole", title: "Timeline" });
const keepShell = layerShell({ name: "test-keep", title: "Brief" });
const ripShell = layerShell({ name: "test-rip", title: "Waiting", rip: true });
const openCard = () => openLayer(cardShell, { kind: "cover", origin: cardBtn, parent: section });
const openPop = () => openLayer(popShell, { kind: "pop", origin: popBtn });
const openWhole = () => openLayer(wholeShell, { kind: "whole", origin: wholeBtn });
const openKeep = () => openLayer(keepShell, { kind: "whole", origin: keepBtn, keep: ["contents"] });
const openRip = () => openLayer(ripShell, { kind: "pop", origin: ripBtn });
cardBtn.addEventListener("click", openCard);
popBtn.addEventListener("click", openPop);
wholeBtn.addEventListener("click", openWhole);
keepBtn.addEventListener("click", openKeep);
ripBtn.addEventListener("click", openRip);
const names = () => layers.map((l) => l.name).join(",");
const isOpen = (shell) => shell.node.isConnected && !shell.node.hidden;
`

// chordTo sends Control-C, then Control-T (to TF) or Control-P (to PT).
const chordHelpers = `
function chord(to) {
  key({ key: "c", code: "KeyC", ctrlKey: true });
  clock += 300;
  return key({ key: to === "tf" ? "t" : "p", code: to === "tf" ? "KeyT" : "KeyP", ctrlKey: true });
}
const confirmNode = () => document.querySelector('[data-layer="confirm"]');
const confirmOpen = () => { const c = confirmNode(); return !!c && visible(c); };
const act = (name) => confirmNode().querySelector('[data-act="' + name + '"]');
function openContents() { press(frameEl("contents")); return document.querySelector('[data-layer="contents"]'); }
`

func runFrame(t *testing.T, test string) map[string]any {
	t.Helper()
	var out map[string]any
	runPage(t, "", testLayers+chordHelpers+"\n(async () => {\n"+test+"\nconsole.log(JSON.stringify(out));\n})().catch((e) => { console.log(JSON.stringify({ error: String(e && e.stack || e) })); });\n", &out)
	if e, ok := out["error"]; ok {
		t.Fatalf("the page failed: %v", e)
	}
	return out
}

// want compares each named field of out with its wanted value.
func want(t *testing.T, out map[string]any, fields map[string]any) {
	t.Helper()
	for k, v := range fields {
		if got := fmt.Sprint(out[k]); got != fmt.Sprint(v) {
			t.Errorf("%s = %s, want %v", k, got, v)
		}
	}
}

// Escape and ✕ close one layer, the top one, and the person is on the layer
// beneath with the focus on what opened the closed one (R1 to R3, P13). One
// pop is open at a time: Contents opened over a card's pop takes its place,
// and the card stays.
func TestLayersCloseOneAtATime(t *testing.T) {
	out := runFrame(t, `
press(cardBtn);
press(popBtn);
out.opened = names();
out.coverIn = cardShell.node.parentNode === section;
// A confirm over them closes first, back to what asked.
chord("tf");
out.withConfirm = names();
out.esc1 = esc();
out.after1 = names();
out.focus1 = document.activeElement === frameEl("view");
esc();
out.after2 = names();
out.focus2 = document.activeElement === popBtn;
press(popBtn);
press(popShell.x);
out.afterX = names();
out.focusX = document.activeElement === popBtn;
press(popBtn);
openContents();
out.withContents = names();
esc();
out.after3 = names();
out.focus3 = document.activeElement === frameEl("contents");
esc();
out.after4 = names();
out.focus4 = document.activeElement === cardBtn;
out.cardGone = !isOpen(cardShell);
out.esc5 = esc();
out.viewKept = page.view;
`)
	want(t, out, map[string]any{
		"opened": "test-card,test-pop", "coverIn": true,
		"withConfirm": "test-card,test-pop,confirm",
		"esc1":        true, "after1": "test-card,test-pop", "focus1": true,
		"after2": "test-card", "focus2": true,
		"afterX": "test-card", "focusX": true,
		"withContents": "test-card,contents",
		"after3":       "test-card", "focus3": true,
		"after4": "", "focus4": true, "cardGone": true,
		"esc5": false, "viewKept": "pt",
	})
}

// Every layer's way out is the last control of its head, at its top right:
// ✕, or ← on a layer that steps back, with the layer's tools just left of it
// (R4, R5, as the person ruled on 4 December, dcn-2612050825351710). A
// confirm's way out is its Cancel, which it opens on (R9).
func TestEveryLayerClosesTopRight(t *testing.T) {
	out := runFrame(t, `
const checks = [];
function check(node) {
  const head = node.querySelector(".layer-head");
  const inHead = head ? [...head.querySelectorAll("button, a, [tabindex]")] : [];
  const last = inHead[inHead.length - 1];
  const tools = head ? head.querySelector(".layer-tools") : null;
  checks.push({
    name: node.dataset.layer,
    headFirst: !!head && head === node.firstElementChild,
    xLast: !!head && head.lastElementChild === last && !!last && last.classList.contains("x"),
    toolsBefore: !!tools && !!last && tools.nextElementSibling === last,
    label: last ? last.getAttribute("aria-label") : "",
    shown: visible(last),
  });
}
const contents = openContents(); check(contents); esc();
chord("tf"); press(act("go"));
press(frameEl("view")); check(document.querySelector('[data-layer="view"]')); esc();
press(cardBtn); check(cardShell.node); press(popBtn); check(popShell.node); esc(); esc();
press(wholeBtn); check(wholeShell.node); esc();
press(ripBtn); check(ripShell.node); press(ripShell.tools.querySelector('[data-act="rip"]')); check(ripShell.node); esc();
const back = layerShell({ name: "test-back", title: "An item", back: true });
openLayer(back, { kind: "pop", origin: cardBtn }); check(back.node); esc();
out.checks = checks;
`)
	checks, _ := out["checks"].([]any)
	if len(checks) != 8 {
		t.Fatalf("checked %d layers, want 8: %v", len(checks), out["checks"])
	}
	for _, c := range checks {
		m := c.(map[string]any)
		if m["headFirst"] != true || m["xLast"] != true || m["toolsBefore"] != true || m["shown"] != true {
			t.Errorf("layer %v: its way out is not the last control of its head, its tools just before it: %v", m["name"], m)
		}
		if l := fmt.Sprint(m["label"]); l != "Close" && !(m["name"] == "test-back" && l == "Back") {
			t.Errorf("layer %v: its way out is labelled %q", m["name"], l)
		}
	}
	// The stylesheet keeps the head's order: nothing moves the way out, the
	// title takes the room between, and the tools sit at the end beside it.
	css := string(boardStyle)
	if !regexp.MustCompile(`\.layer-head\s*\{[^}]*display:\s*flex`).MatchString(css) || !regexp.MustCompile(`\.layer-title\s*\{[^}]*flex:\s*1`).MatchString(css) {
		t.Error("the stylesheet does not lay the head out as a row whose title fills the room")
	}
	for _, m := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(css, -1) {
		if regexp.MustCompile(`(\.x|\.layer-tools|\.layer-title)\b[^,]*$`).MatchString(strings.TrimSpace(m[1])) && regexp.MustCompile(`(^|[;\s])order:|flex-direction:\s*row-reverse`).MatchString(m[2]) {
			t.Errorf("the stylesheet reorders the head: %s { %s }", strings.TrimSpace(m[1]), strings.TrimSpace(m[2]))
		}
		if regexp.MustCompile(`\.layer-head\s*$`).MatchString(strings.TrimSpace(m[1])) && regexp.MustCompile(`flex-direction:\s*row-reverse|direction:\s*rtl`).MatchString(m[2]) {
			t.Errorf("the stylesheet reverses the head: %s", strings.TrimSpace(m[2]))
		}
	}
}

// A layer ripped out floats and stays out: no control puts it back, other
// layers opening and closing leave it open, a press elsewhere leaves it, a
// redraw leaves it, and it closes only by its ✕ or Escape (R7). Opened
// again, it is still out.
func TestRippedOutStaysOut(t *testing.T) {
	out := runFrame(t, `
press(ripBtn);
const rip = ripShell.tools.querySelector('[data-act="rip"]');
out.ripOffered = visible(rip);
press(rip);
const layer = layers.find((l) => l.name === "test-rip");
out.torn = layer.torn && ripShell.node.classList.contains("torn");
out.noWayBack = !ripShell.node.querySelector('[data-act="rip"]') && !document.querySelector('[data-act="dock"]');
const contents = openContents();
out.bothOpen = isOpen(ripShell) && isOpen({ node: contents });
esc();
out.afterContents = isOpen(ripShell);
press(cardBtn); esc();
out.afterCard = isOpen(ripShell);
frameEl("board").dispatchEvent(new FEvent("pointerdown", { bubbles: true }));
out.afterPress = isOpen(ripShell);
renderFrame();
out.afterRedraw = isOpen(ripShell) && ripShell.node.classList.contains("torn");
press(ripShell.x);
out.closedByX = !isOpen(ripShell);
press(ripBtn);
out.stillOut = ripShell.node.classList.contains("torn") && !ripShell.node.querySelector('[data-act="rip"]');
esc();
out.closedByEsc = !isOpen(ripShell);
// A pop that was not ripped out closes on a press elsewhere; the card under
// it does not.
press(cardBtn); press(popBtn);
frameEl("board").dispatchEvent(new FEvent("pointerdown", { bubbles: true }));
out.popClosedByPress = !isOpen(popShell) && isOpen(cardShell);
`)
	want(t, out, map[string]any{
		"ripOffered": true, "torn": true, "noWayBack": true, "bothOpen": true,
		"afterContents": true, "afterCard": true, "afterPress": true, "afterRedraw": true,
		"closedByX": true, "stillOut": true, "closedByEsc": true, "popClosedByPress": true,
	})
}

// A whole-screen layer hides every corner but what it keeps (R10), and the
// corners come back as they were when it closes.
func TestWholeScreenLayersHideTheCorners(t *testing.T) {
	out := runFrame(t, `
chord("tf"); press(act("go"));
const cs = () => [...document.querySelectorAll("[data-corner] button")].filter(visible).map((b) => b.dataset.frame).join(",");
out.before = cs();
press(wholeBtn);
out.during = cs();
out.ownX = visible(wholeShell.x);
esc();
out.after = cs();
press(keepBtn);
out.keep = cs();
esc();
out.afterKeep = cs();
// A view button nobody has revealed stays hidden after a whole layer.
`)
	want(t, out, map[string]any{
		"before": "contents,theme,view", "during": "", "ownX": true, "after": "contents,theme,view",
		"keep": "contents", "afterKeep": "contents,theme,view",
	})
}

// A pill opened into its overlay takes the whole width, hiding the corners
// as a whole-screen layer does (R13, dcn-2612050856425107): both
// corner groups are hidden and out of reach while it is open, a confirm over
// it included; the focus moves into it and its own controls, its tools and
// then its way out, sit last in its head, at the top right; it closes back
// to its pill, and the corners come back as they were. No step draws a pill
// yet, so a test-only one stands in.
func TestPillOverlayTakesTheWholeWidth(t *testing.T) {
	out := runFrame(t, `
const pillBtn = document.createElement("button");
pillBtn.type = "button"; pillBtn.textContent = "2 need you"; pillBtn.setAttribute("aria-expanded", "false");
boardEl.append(pillBtn);
const pillShell = layerShell({ name: "test-pill", title: "Needs you" });
const newView = button({ class: "tool", "data-act": "new-view", "aria-label": "Open in a new view" }, icon("rip"));
pillShell.tools.append(newView);
pillBtn.addEventListener("click", () => openLayer(pillShell, { kind: "pill", origin: pillBtn }));
chord("tf"); press(act("go"));
const corners = () => [...document.querySelectorAll("[data-corner] > [data-frame]")];
const cs = () => corners().filter(visible).map((b) => b.dataset.frame).join(",");
const reach = () => corners().filter((b) => !b.hidden && !b.hasAttribute("inert")).map((b) => b.dataset.frame).join(",");
out.before = cs(); out.reachBefore = reach();
openContents();
press(pillBtn);
out.during = cs(); out.reachDuring = reach();
out.stack = names();
out.kind = pillShell.node.dataset.kind;
out.focusIn = pillShell.node.contains(document.activeElement);
out.expanded = pillBtn.getAttribute("aria-expanded");
out.boardReach = !frameEl("board").hasAttribute("inert");
const head = pillShell.head;
const inHead = [...head.querySelectorAll("button")];
out.headOrder = inHead.map((b) => b.dataset.act || b.getAttribute("aria-label")).join(",");
out.lastIsX = inHead[inHead.length - 1] === pillShell.x && head.lastElementChild === pillShell.x;
chord("pt");
out.underConfirm = cs(); out.reachUnderConfirm = reach();
esc();
out.afterConfirm = cs();
press(pillShell.x);
out.after = cs(); out.reachAfter = reach();
out.focusBack = document.activeElement === pillBtn;
out.expandedAfter = pillBtn.getAttribute("aria-expanded");
press(pillBtn);
esc();
out.afterEsc = cs();
out.focusBackEsc = document.activeElement === pillBtn;
`)
	want(t, out, map[string]any{
		"before": "contents,theme,view", "reachBefore": "contents,theme,view",
		"during": "", "reachDuring": "", "stack": "test-pill", "kind": "pill",
		"focusIn": true, "expanded": "true", "boardReach": true,
		"headOrder": "new-view,Close", "lastIsX": true,
		"underConfirm": "", "reachUnderConfirm": "", "afterConfirm": "",
		"after": "contents,theme,view", "reachAfter": "contents,theme,view",
		"focusBack": true, "expandedAfter": "false",
		"afterEsc": "contents,theme,view", "focusBackEsc": true,
	})
	// The overlay runs the width of the screen across its top, edge to edge.
	css := string(boardStyle)
	rule := regexp.MustCompile(`\.layer\[data-kind="pill"\]\s*\{([^}]*)\}`).FindStringSubmatch(css)
	if rule == nil {
		t.Fatal("the stylesheet draws no pill overlay")
	}
	for _, re := range []string{`position:\s*absolute`, `top:\s*var\(--edge\)`, `left:\s*var\(--edge\)`, `right:\s*var\(--edge\)`} {
		if !regexp.MustCompile(re).MatchString(rule[1]) {
			t.Errorf("the pill overlay lacks %s: %s", re, rule[1])
		}
	}
	if regexp.MustCompile(`(max-)?width:\s*(min|calc|[0-9])`).MatchString(rule[1]) {
		t.Errorf("the pill overlay is narrower than the screen: %s", rule[1])
	}
}

// A list that leads elsewhere closes on a choice (R11): Contents and the
// view menu.
func TestListsCloseOnAChoice(t *testing.T) {
	out := runFrame(t, `
let contents = openContents();
press(contents.querySelector('[data-entry="switch-view"]'));
out.contentsClosed = !visible(contents);
out.confirmAfterContents = confirmOpen();
press(act("cancel"));
press(frameEl("view"));
let menu = document.querySelector('[data-layer="view"]');
press(menu.querySelector('[data-entry="view-tf"]'));
out.menuClosedOther = !visible(menu);
out.confirmOther = confirmOpen();
out.stack = names();
`)
	want(t, out, map[string]any{
		"contentsClosed": true, "confirmAfterContents": true,
		"menuClosedOther": true, "confirmOther": true, "stack": "confirm",
	})
}

// A switch offers only the other state, never the one it is in
// (dcn-2612050906192285). From the product thinker's view the view button's
// menu, Switch view… and the chord all offer the facilitator's view alone,
// and from the facilitator's the reverse, each confirm naming the view it
// takes; a chord to the view already held offers nothing. The theme switch
// keeps the same rule (TestThemeSwitchesAndStaysOnTheDevice).
func TestViewSwitchOffersOnlyTheOtherView(t *testing.T) {
	out := runFrame(t, `
const offered = () => [...document.querySelectorAll('[data-layer="view"] [data-entry]')].filter(visible).map((e) => e.dataset.entry + ":" + e.getAttribute("role")).join(",");
const title = () => confirmOpen() ? confirmNode().querySelector(".confirm-title").textContent : "";
const views = { pt: "product thinker", tf: "technical facilitator" };
for (const [from, to] of [["pt", "tf"], ["tf", "pt"]]) {
  const o = out[from] = {};
  o.at = page.view;
  chord(from);
  o.sameChord = title();
  o.sameView = page.view;
  press(frameEl("view"));
  o.menu = offered();
  press(document.querySelector('[data-layer="view"] [data-entry="view-' + to + '"]'));
  o.menuAsks = title();
  press(act("cancel"));
  press(openContents().querySelector('[data-entry="switch-view"]'));
  o.contentsAsks = title();
  press(act("cancel"));
  chord(to);
  o.chordAsks = title();
  press(act("go"));
  o.after = page.view;
}
`)
	for from, to := range map[string]string{"pt": "tf", "tf": "pt"} {
		who := map[string]string{"pt": "product thinker", "tf": "technical facilitator"}[to]
		m, _ := out[from].(map[string]any)
		ask := "Take the " + who + "'s view?"
		want(t, m, map[string]any{
			"at": from, "sameChord": "", "sameView": from,
			"menu": "view-" + to + ":menuitem", "menuAsks": ask, "contentsAsks": ask, "chordAsks": ask,
			"after": to,
		})
	}
}

// Every load starts as the product thinker, with no view button, whatever a
// store, the address or an earlier visit says (decision 85, P14).
func TestViewStartsAsProductThinker(t *testing.T) {
	var out map[string]any
	runPage(t, `
storedSeed.view = "tf"; storedSeed["abcd.view"] = "tf"; storedSeed.role = "tf";
storedSeed["abcd.design.v1:dashboard"] = JSON.stringify({ v: 1, choices: { view: "tf", role: "tf" } });
`, `
out.view = page.view;
out.app = frameEl("app").dataset.view;
out.button = visible(frameEl("view"));
// The theme's one read is the only read of a store, and it keeps no view.
out.read = calls.filter((c) => /Storage\.getItem$/.test(c[0]) && c[1] !== "abcd.design.v1:dashboard").length;
`, &out)
	want(t, out, map[string]any{"view": "pt", "app": "pt", "button": false, "read": 0})
}

// A change of view asks first, by the chords, the view button's menu and
// Switch view…; nothing changes before the confirm, Cancel changes nothing,
// and the confirmed switch says so (decision 83, R9, P15).
func TestViewSwitchAsksFirst(t *testing.T) {
	out := runFrame(t, `
// A lone Control-T is the browser's.
out.loneT = key({ key: "t", code: "KeyT", ctrlKey: true });
out.loneShows = visible(frameEl("view"));
// The chord shows the button and asks.
out.chordPrevented = chord("tf");
out.shownAfterChord = !frameEl("view").hidden;
out.asked = confirmOpen();
out.viewWhileAsking = page.view;
press(act("cancel"));
out.afterCancel = page.view + "/" + frameEl("app").dataset.view;
chord("tf");
press(act("go"));
out.afterGo = page.view + "/" + frameEl("app").dataset.view;
await sleep(60);
out.said = frameEl("announce").textContent;
out.buttonSays = frameEl("view").getAttribute("aria-label");
// The chord to the view already held asks nothing.
chord("tf");
out.sameAsks = confirmOpen();
// Too slow a chord is no chord.
key({ key: "c", code: "KeyC", ctrlKey: true });
clock += 5000;
key({ key: "p", code: "KeyP", ctrlKey: true });
out.slowAsks = confirmOpen();
// The menu asks too.
press(frameEl("view"));
press(document.querySelector('[data-entry="view-pt"]'));
out.menuAsks = confirmOpen();
out.menuView = page.view;
press(act("go"));
out.menuAfter = page.view;
// So does Switch view… in Contents.
const contents = openContents();
press(contents.querySelector('[data-entry="switch-view"]'));
out.contentsAsks = confirmOpen();
out.contentsView = page.view;
press(act("go"));
out.contentsAfter = page.view;
`)
	want(t, out, map[string]any{
		"loneT": false, "loneShows": false,
		"chordPrevented": true, "shownAfterChord": true, "asked": true, "viewWhileAsking": "pt",
		"afterCancel": "pt/pt", "afterGo": "tf/tf",
		"sameAsks": false, "slowAsks": false,
		"menuAsks": true, "menuView": "tf", "menuAfter": "pt",
		"contentsAsks": true, "contentsView": "pt", "contentsAfter": "tf",
	})
	if s := fmt.Sprint(out["said"]); !strings.Contains(strings.ToLower(s), "technical facilitator") {
		t.Errorf("the switch announced %q", s)
	}
	if s := fmt.Sprint(out["buttonSays"]); !strings.Contains(strings.ToLower(s), "technical facilitator") {
		t.Errorf("the view button says %q after the switch", s)
	}
}

// The confirm is two lines, opens on Cancel, keeps its actions in its foot
// with the main one last, and keeps the focus inside it (R9, R6, R12).
func TestConfirmOpensOnCancel(t *testing.T) {
	out := runFrame(t, `
chord("tf");
const c = confirmNode();
out.focus = document.activeElement === act("cancel");
out.modal = c.getAttribute("role") + "/" + c.getAttribute("aria-modal");
const lines = [c.querySelector("h2"), c.querySelector("p")];
out.lines = lines.filter(Boolean).length;
out.labelled = c.getAttribute("aria-labelledby") === lines[0].id && c.getAttribute("aria-describedby") === lines[1].id;
const foot = c.querySelector(".layer-foot");
const btns = [...foot.querySelectorAll("button")];
out.foot = btns.map((b) => b.dataset.act).join(",");
out.footOnly = [...c.querySelectorAll("button")].length === btns.length;
// Tab from the last control comes back to the first, and Shift-Tab back.
act("go").focus();
out.tabWraps = key({ key: "Tab", code: "Tab" }) && document.activeElement === act("cancel");
out.shiftTabWraps = key({ key: "Tab", code: "Tab", shiftKey: true }) && document.activeElement === act("go");
// What lies under it cannot be reached.
out.boardInert = !visible(frameEl("contents"));
press(act("cancel"));
out.focusBack = document.activeElement === frameEl("view");
out.boardBack = visible(frameEl("contents"));
// Opened from Contents, it opens on Cancel too.
const contents = openContents();
press(contents.querySelector('[data-entry="switch-view"]'));
out.focusFromContents = document.activeElement === act("cancel");
`)
	want(t, out, map[string]any{
		"focus": true, "modal": "alertdialog/true", "lines": 2, "labelled": true,
		"foot": "cancel,go", "footOnly": true, "tabWraps": true, "shiftTabWraps": true,
		"boardInert": true, "focusBack": true, "boardBack": true, "focusFromContents": true,
	})
}

// Switch view… is in Contents, at its foot, on every device (D29): the
// script draws it whatever the device, and no rule of the stylesheet, at
// any width, pointer or hover, hides Contents' foot, the entry or an entry
// of Contents. How each device draws it is the browser audit's to check.
func TestSwitchViewIsInContentsOnEveryDevice(t *testing.T) {
	out := runFrame(t, `
const contents = openContents();
const entries = [...contents.querySelectorAll("[data-entry]")].filter(visible);
const last = entries[entries.length - 1];
out.n = entries.length;
out.last = last ? last.dataset.entry : "";
out.words = last ? last.textContent.trim() : "";
out.foot = !!(last && last.closest(".contents-foot"));
`)
	want(t, out, map[string]any{"n": 1, "last": "switch-view", "words": "Switch view…", "foot": true})

	if bad := rulesHidingSwitchView(string(boardStyle)); len(bad) > 0 {
		t.Errorf("the stylesheet hides Switch view… or Contents' foot:\n%s", strings.Join(bad, "\n"))
	}
	for _, probe := range []string{
		"@media (pointer: coarse) { .contents-foot { display: none } }",
		"@container app (max-width: 600px) { [data-layer=\"contents\"] [data-entry=\"switch-view\"] { visibility: hidden; } }",
		"@media (hover: none) { .entry { display:none } }",
	} {
		if len(rulesHidingSwitchView(probe)) == 0 {
			t.Errorf("the scan let %q through", probe)
		}
	}
}

// rulesHidingSwitchView names each rule of a stylesheet whose selector
// reaches Contents' foot, Switch view… or an entry, and whose body hides
// what it selects.
func rulesHidingSwitchView(css string) []string {
	reaches := regexp.MustCompile(`contents-foot|switch-view|\[data-entry|\.entry\b|\[data-layer="?contents"?\]`)
	hides := regexp.MustCompile(`display:\s*none|visibility:\s*hidden|content-visibility:\s*hidden|opacity:\s*0(\.0*)?\s*(;|!|$)`)
	var bad []string
	for _, m := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(css, -1) {
		if reaches.MatchString(m[1]) && hides.MatchString(m[2]) {
			bad = append(bad, strings.TrimSpace(m[1])+" { "+strings.TrimSpace(m[2])+" }")
		}
	}
	return bad
}

// A switch of view sends nothing to the server and keeps nothing: no
// request of any kind, no cookie, no store, no change to the address (D18).
func TestTheViewIsNeverSentToTheServer(t *testing.T) {
	out := runFrame(t, `
calls.length = 0;
chord("tf"); press(act("go"));
press(frameEl("view")); press(document.querySelector('[data-entry="view-pt"]')); press(act("go"));
const contents = openContents(); press(contents.querySelector('[data-entry="switch-view"]')); press(act("go"));
await sleep(60);
out.view = page.view;
out.calls = calls.filter((c) => c[0] !== "title");
`)
	if out["view"] != "tf" {
		t.Fatalf("the view after three switches is %v, want tf", out["view"])
	}
	if calls, _ := out["calls"].([]any); len(calls) != 0 {
		t.Errorf("switching the view reached out: %v", calls)
	}
}

// themeKey is the page standard's one storage key, for the board.
const themeKey = "abcd.design.v1:dashboard"

// themeRead reads what the theme switch shows: the theme the page carries
// on its root, the switch's words and which picture shows.
const themeRead = `
const root = document.documentElement;
const sw = frameEl("theme");
const read = () => ({
  attr: root.getAttribute("data-theme") || "",
  label: sw.getAttribute("aria-label"),
  pic: [...sw.querySelectorAll("svg")].filter((s) => !s.hasAttribute("hidden")).map((s) => s.dataset.part).join(","),
  corner: sw.parentNode.dataset.corner,
});
`

// Every page carries a light and dark switch, in the top-right corner, as a
// floating control (the person's ruling of 3 December,
// dcn-2612050825351710). It follows the device until pressed; a press takes
// the other theme and keeps a choice that differs from the device in this
// browser alone, under the standard's one key; a choice that matches the
// device is forgotten. Nothing reaches the server, the address or a cookie.
func TestThemeSwitchesAndStaysOnTheDevice(t *testing.T) {
	for _, device := range []string{"light", "dark"} {
		t.Run(device, func(t *testing.T) {
			other := map[string]string{"light": "dark", "dark": "light"}[device]
			var out map[string]any
			setup := ""
			if device == "dark" {
				setup = `media["(prefers-color-scheme: dark)"] = true;`
			}
			runPage(t, setup, themeRead+`
out.fresh = read();
calls.length = 0;
press(sw);
out.pressed = read();
out.focus = document.activeElement === sw;
out.wrote = calls.filter((c) => c[0] === "localStorage.setItem").map((c) => c.slice(1));
press(sw);
out.back = read();
out.forgot = calls.filter((c) => c[0] === "localStorage.removeItem").map((c) => c[1]);
out.reached = calls.filter((c) => !/^localStorage\.(getItem|setItem|removeItem)$/.test(c[0]) && c[0] !== "title");
`, &out)
			wantRead := func(name string, attr, to string) {
				t.Helper()
				m, _ := out[name].(map[string]any)
				want(t, m, map[string]any{"attr": attr, "label": "Switch to the " + to + " theme", "pic": "to-" + to, "corner": "tr"})
			}
			wantRead("fresh", "", other)
			wantRead("pressed", other, device)
			wantRead("back", "", other)
			if out["focus"] != true {
				t.Error("the switch lost the focus when pressed")
			}
			wrote := fmt.Sprint(out["wrote"])
			if wrote != fmt.Sprint([]any{[]any{themeKey, `{"v":1,"choices":{"theme":"` + other + `"}}`}}) {
				t.Errorf("the press stored %s, want the %s theme under %s alone", wrote, other, themeKey)
			}
			if f := fmt.Sprint(out["forgot"]); f != "["+themeKey+"]" {
				t.Errorf("going back to the device's theme forgot %s, want %s", f, themeKey)
			}
			if r, _ := out["reached"].([]any); len(r) != 0 {
				t.Errorf("the theme switch reached out: %v", r)
			}
		})
	}
	// A kept choice holds on the next load, and the switch offers the way back.
	var out map[string]any
	runPage(t, `storedSeed[`+fmt.Sprintf("%q", themeKey)+`] = JSON.stringify({ v: 1, choices: { theme: "dark" } });`, themeRead+`out.loaded = read();`, &out)
	m, _ := out["loaded"].(map[string]any)
	want(t, m, map[string]any{"attr": "dark", "label": "Switch to the light theme", "pic": "to-light"})

	// A choice another part stores under the same key outlives a theme press.
	out = nil
	runPage(t, `storedSeed[`+fmt.Sprintf("%q", themeKey)+`] = JSON.stringify({ v: 1, choices: { theme: "dark", density: "roomy" } });`, themeRead+`
calls.length = 0;
press(sw);
out.wrote = calls.filter((c) => /^localStorage\.(setItem|removeItem)$/.test(c[0])).map((c) => c.slice(0, 3));
`, &out)
	if w := fmt.Sprint(out["wrote"]); w != fmt.Sprint([]any{[]any{"localStorage.setItem", themeKey, `{"v":1,"choices":{"density":"roomy"}}`}}) {
		t.Errorf("forgetting the theme dropped another stored choice: %s", w)
	}

	// The stylesheet's dark tokens apply by either road, with the same values.
	css := string(boardStyle)
	media := regexp.MustCompile(`@media \(prefers-color-scheme: dark\) \{\s*:root:not\(\[data-theme="light"\]\) \{([^}]*)\}`).FindStringSubmatch(css)
	chosen := regexp.MustCompile(`(?m)^:root\[data-theme="dark"\] \{([^}]*--canvas[^}]*)\}`).FindStringSubmatch(css)
	norm := func(b string) string { return strings.Join(strings.Fields(b), " ") }
	if media == nil || chosen == nil || norm(media[1]) != norm(chosen[1]) {
		t.Error("the dark tokens chosen by the switch are not the device's dark tokens")
	}
}

// The switch reads a stored theme through its allowlist: a value it does not
// know, a stored text that is not the standard's shape, one too long to be
// its own, and a store that throws all leave the page following the device,
// with nothing of the stored text on the page.
func TestThemeDropsAStoredValueItDoesNotKnow(t *testing.T) {
	for name, seed := range map[string]string{
		"unknown theme": `storedSeed[K] = JSON.stringify({ v: 1, choices: { theme: "sepia" } });`,
		"markup":        `storedSeed[K] = JSON.stringify({ v: 1, choices: { theme: 'dark"><img src=x onerror=go()>' } });`,
		"not a string":  `storedSeed[K] = JSON.stringify({ v: 1, choices: { theme: ["dark"] } });`,
		"other version": `storedSeed[K] = JSON.stringify({ v: 2, choices: { theme: "dark" } });`,
		"choices list":  `storedSeed[K] = JSON.stringify({ v: 1, choices: ["dark"] });`,
		"not JSON":      `storedSeed[K] = "dark";`,
		"too long":      `storedSeed[K] = JSON.stringify({ v: 1, choices: { theme: "dark", pad: "x".repeat(5000) } });`,
		"proto":         `storedSeed[K] = '{"v":1,"choices":{"__proto__":{"theme":"dark"}}}';`,
		"store throws":  `storedSeed[K] = JSON.stringify({ v: 1, choices: { theme: "dark" } }); localStorage.getItem = () => { throw new Error("denied"); }; localStorage.setItem = () => { throw new Error("denied"); };`,
	} {
		t.Run(name, func(t *testing.T) {
			var out map[string]any
			runPage(t, `const K = `+fmt.Sprintf("%q", themeKey)+`; `+seed, themeRead+`
out.loaded = read();
out.leaked = /sepia|onerror|xxxx/.test(JSON.stringify([root, ...document.querySelectorAll("*")].map((n) => [...n.attributes].map((a) => a.value))));
press(sw);
out.pressed = read();
`, &out)
			m, _ := out["loaded"].(map[string]any)
			want(t, m, map[string]any{"attr": "", "label": "Switch to the dark theme"})
			if out["leaked"] == true {
				t.Error("the stored text reached the page")
			}
			// The switch still works on this load, whatever the store did.
			p, _ := out["pressed"].(map[string]any)
			want(t, p, map[string]any{"attr": "dark"})
		})
	}
}

// A redraw keeps what a person is about to press: the same element, in the
// same place, its words changed in place (decision 50, P12).
func TestRedrawKeepsWhatIsAboutToBePressed(t *testing.T) {
	out := runFrame(t, `
const contents = openContents();
const entry = contents.querySelector('[data-entry="switch-view"]');
entry.dispatchEvent(new FEvent("pointerdown", { bubbles: true }));
renderFrame(); renderFrame();
out.sameEntry = contents.querySelector('[data-entry="switch-view"]') === entry && entry.isConnected;
out.stillOpen = visible(contents);
entry.dispatchEvent(new FEvent("pointerup", { bubbles: true }));
esc();
chord("tf");
const btn = frameEl("view");
const parts = [...btn.querySelectorAll("*")];
press(act("go"));
out.sameButton = frameEl("view") === btn;
out.sameParts = parts.every((p) => p.isConnected && btn.contains(p));
out.label = btn.textContent.trim();
press(btn);
const menu = document.querySelector('[data-layer="view"]');
const item = menu.querySelector('[data-entry="view-pt"]');
item.dispatchEvent(new FEvent("pointerdown", { bubbles: true }));
renderFrame();
out.sameItem = menu.querySelector('[data-entry="view-pt"]') === item;
out.offers = [...menu.querySelectorAll("[data-entry]")].filter(visible).map((e) => e.dataset.entry).join(",");
`)
	want(t, out, map[string]any{
		"sameEntry": true, "stillOpen": true, "sameButton": true, "sameParts": true,
		"sameItem": true, "offers": "view-pt",
	})
	if l := fmt.Sprint(out["label"]); !strings.Contains(l, "Technical facilitator") {
		t.Errorf("the view button reads %q after the switch", l)
	}
}

// Under the system's reduced-motion setting nothing moves: no motion is
// started and no ghost is left. Without it, each motion ends within 480 ms
// and each ghost is removed (D28).
func TestReducedMotionMovesNothing(t *testing.T) {
	steps := `
const contents = openContents(); esc();
chord("tf"); press(act("go"));
press(frameEl("view")); esc();
press(cardBtn); press(popBtn); esc(); esc();
const ghostsNow = document.querySelectorAll(".ghost").length;
// A ghost is a picture: nothing in it can be found, named or reached.
const leaks = [];
for (const n of document.querySelectorAll(".ghost, .ghost *")) {
  for (const a of n.attributes) {
    const own = n.classList.contains("ghost") && (a.name === "aria-hidden" || a.name === "inert");
    if (!own && (a.name === "id" || a.name === "for" || a.name === "role" || a.name === "tabindex" || a.name === "name" || a.name.startsWith("data-") || a.name.startsWith("aria-"))) leaks.push(n.localName + "[" + a.name + "]");
  }
}
await sleep(700);
out.animations = animations.length;
out.longest = Math.max(0, ...animations.map((a) => a.opts.duration || 0));
out.ghostsNow = ghostsNow;
out.ghostsLeft = document.querySelectorAll(".ghost").length;
out.ghostLeaks = leaks.join(",");
`
	reduced := runFrame(t, `media["(prefers-reduced-motion: reduce)"] = true;`+steps)
	want(t, reduced, map[string]any{"animations": 0, "ghostsNow": 0, "ghostsLeft": 0})

	moving := runFrame(t, steps)
	if n, _ := moving["animations"].(float64); n == 0 {
		t.Error("without reduced motion, no layer moved")
	}
	if l, _ := moving["longest"].(float64); l <= 0 || l > 480 {
		t.Errorf("the longest motion lasts %v ms, want at most 480", l)
	}
	if g, _ := moving["ghostsNow"].(float64); g == 0 {
		t.Error("closing left no ghost to shrink back")
	}
	want(t, moving, map[string]any{"ghostsLeft": 0, "ghostLeaks": ""})

	css := string(boardStyle)
	if !regexp.MustCompile(`@media\s*\(prefers-reduced-motion:\s*reduce\)\s*\{[^@]*animation:\s*none\s*!important[^@]*transition:\s*none\s*!important`).MatchString(css) {
		t.Error("the stylesheet does not stop every animation and transition under reduced motion")
	}
}

// Every enabled control the frame draws leads somewhere: a press opens a
// layer, closes one back to the layer beneath, or changes the view. No
// control is disabled in step 10, so none is on the list of controls a
// recorded decision draws as not built yet (D34).
func TestEveryControlLeadsSomewhere(t *testing.T) {
	controlsLeadSomewhere(t, runFrame(t, exploreControls), nil)
	// With a board model read, the status row's controls too: its tiles,
	// its pager, an opened tile's way out and its Contents entry.
	controlsLeadSomewhere(t, runBoard(t, exploreControls), []string{"contents:status", "tile-release:Close"})
}

// exploreControls presses every control the page draws, from every state
// five presses reach, and records whether each led somewhere.
const exploreControls = `
// Remove the test's own layers' buttons: they are not the frame's.
section.remove();
const notBuilt = [];   // [selector, decision]: none in step 10
const seen = new Set();
const results = [];
const state = () => names() + "|" + page.view + "|" + page.viewShown + "|" + document.documentElement.getAttribute("data-theme") + "|" + (document.activeElement && describe(document.activeElement));
function controls() {
  return [...document.querySelectorAll("button, a[href], [role=button], [tabindex]")].filter((c) => visible(c) && c.tabIndex >= 0 && !c.closest(".ghost"));
}
function key0(c) { return (c.closest("[data-layer]") ? c.closest("[data-layer]").dataset.layer + ":" : "") + (c.dataset.act || c.dataset.entry || c.dataset.frame || c.getAttribute("aria-label") || c.textContent.trim()); }
// Back to a fresh load, then the presses of path again: each control is
// pressed from the state the presses before it reached.
function reset() {
  while (layers.length) closeLayer(layers[layers.length - 1], { quiet: true });
  page.view = "pt"; page.viewShown = false; page.theme = ""; renderFrame();
  document.activeElement = document.body;
}
function find(k) { return controls().find((c) => key0(c) === k); }
function replay(path) { reset(); for (const k of path) press(find(k)); }
// The paths are walked shortest first, so a control is tried, and what it
// leads to followed, from the fewest presses that find it, however many
// controls the page draws ahead of it. Each state is followed once, from
// the first path that reaches it.
const queue = [[]];
reset();
const followed = new Set([state()]);
async function explore(path) {
  replay(path);
  for (const k of controls().map(key0)) {
    // A control is tried once for each view and stack of open layers it
    // is found in: the view button's menu offers a different view in each.
    replay(path);
    const at = names() + "|" + page.view + "|" + k;
    if (seen.has(at)) continue;
    seen.add(at);
    const c = find(k);
    if (c.disabled || c.getAttribute("aria-disabled") === "true") { results.push({ k, disabled: true, listed: notBuilt.some(([s]) => c.matches(s)) }); continue; }
    if (c.localName === "a") {
      const target = c.getAttribute("href").startsWith("#") ? document.getElementById(c.getAttribute("href").slice(1)) : null;
      results.push({ k, led: !!target });
      continue;
    }
    const before = state();
    press(c);
    const after = state();
    results.push({ k, led: before !== after });
    if (path.length < 6 && !followed.has(after)) {
      followed.add(after);
      queue.push([...path, k]);
    }
  }
}
while (queue.length) await explore(queue.shift());
out.results = results;
`

// controlsLeadSomewhere holds what exploreControls found: every enabled
// control led somewhere, every disabled one is on the list of controls a
// recorded decision draws as not built yet, and the frame's controls and
// extra were all reached.
func controlsLeadSomewhere(t *testing.T, out map[string]any, extra []string) {
	t.Helper()
	results, _ := out["results"].([]any)
	if len(results) < 8 {
		t.Fatalf("pressed only %d controls: %v", len(results), out["results"])
	}
	found := map[string]bool{}
	for _, r := range results {
		m := r.(map[string]any)
		found[fmt.Sprint(m["k"])] = true
		if m["disabled"] == true {
			if m["listed"] != true {
				t.Errorf("control %v is disabled but no recorded decision draws it as not built yet", m["k"])
			}
			continue
		}
		if m["led"] != true {
			t.Errorf("control %v leads nowhere", m["k"])
		}
	}
	for _, k := range append([]string{"contents", "theme", "contents:Close", "contents:switch-view", "confirm:cancel", "confirm:go", "view", "view:Close", "view:view-pt", "view:view-tf"}, extra...) {
		if !found[k] {
			t.Errorf("control %s was never reached: %v", k, out["results"])
		}
	}
}

// The script's one element maker refuses an inline handler or an inline
// style, whatever its case: the page's policy would refuse both, and a later
// step's words never reach either.
func TestScriptSetsNoHandlerOrStyleAttribute(t *testing.T) {
	out := runFrame(t, `
const refused = [];
for (const [tag, props] of [["button", { onclick: "go()" }], ["a", { ONMOUSEOVER: "go()" }], ["div", { style: "color: red" }], ["div", { Style: "color: red" }], ["img", { onerror: "go()" }]]) {
  try { el(tag, props); } catch (e) { refused.push(Object.keys(props)[0]); }
}
out.refused = refused.join(",");
const ok = el("div", { class: "fine", "data-x": "1", "aria-label": "Fine", title: "on the board" });
out.made = ok.className + "/" + ok.dataset.x + "/" + ok.getAttribute("aria-label");
`)
	want(t, out, map[string]any{"refused": "onclick,ONMOUSEOVER,style,Style,onerror", "made": "fine/1/Fine"})
}

// A control says it is expanded while the layer it opens is open, and only
// then: a pop, a cover and a whole-screen layer mark their origin; a confirm,
// a question about something else, marks nothing, so Contents and the view
// button read as closed while a confirm they led to asks.
func TestLayersMarkOnlyWhatTheyExpand(t *testing.T) {
	out := runFrame(t, `
const contentsBtn = frameEl("contents");
const viewBtn = frameEl("view");
const ex = (b) => b.getAttribute("aria-expanded");
out.before = ex(contentsBtn);
const contents = openContents();
out.open = ex(contentsBtn);
press(contents.querySelector('[data-entry="switch-view"]'));
out.confirm = confirmOpen();
out.underConfirm = ex(contentsBtn);
press(act("cancel"));
out.afterCancel = ex(contentsBtn);
press(viewBtn);
out.menuOpen = ex(viewBtn);
press(document.querySelector('[data-entry="view-tf"]'));
out.viewUnderConfirm = ex(viewBtn);
press(act("cancel"));
chord("tf");
out.viewUnderChord = ex(viewBtn);
esc();
cardBtn.setAttribute("aria-expanded", "false");
wholeBtn.setAttribute("aria-expanded", "false");
press(cardBtn);
out.cover = ex(cardBtn);
esc();
out.coverClosed = ex(cardBtn);
press(wholeBtn);
out.whole = ex(wholeBtn);
esc();
out.wholeClosed = ex(wholeBtn);
`)
	want(t, out, map[string]any{
		"before": "false", "open": "true", "confirm": true, "underConfirm": "false", "afterCancel": "false",
		"menuOpen": "true", "viewUnderConfirm": "false", "viewUnderChord": "false",
		"cover": "true", "coverClosed": "false", "whole": "true", "wholeClosed": "false",
	})
}

// The corners carry no band: each floating control sits on a small fog of
// its own (never one patch for a corner, so the board between two controls
// stays plain), a blurred, lightened patch of the page colour that fades out
// a short way past its edge, beneath the control so its own fill is
// unchanged (the control makes no stacking context that would lift its fog
// above its fill); the corner itself lets presses through to the page and
// its controls take them; with no backdrop filter the patch is near solid,
// and under reduced transparency solid and unblurred; and the board keeps
// clear of the corners at both ends, so its last line and any focused
// control can scroll out from under them (dcn-2612050810393987).
func TestCornersFloatOnTheirOwnFog(t *testing.T) {
	css := string(boardStyle)
	rule := func(selector string) string {
		m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(selector) + `\s*\{([^{}]*)\}`).FindStringSubmatch(css)
		if m == nil {
			return ""
		}
		return m[1]
	}
	block := func(at string) string {
		i := strings.Index(css, at)
		if i < 0 {
			return ""
		}
		depth, j := 0, strings.Index(css[i:], "{")+i
		for k := j; k < len(css); k++ {
			switch css[k] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					return css[j : k+1]
				}
			}
		}
		return ""
	}
	has := func(where, body string, res ...string) {
		t.Helper()
		for _, re := range res {
			if !regexp.MustCompile(re).MatchString(body) {
				t.Errorf("%s does not hold %s", where, re)
			}
		}
	}

	has("the tokens", css, `--fog-reach:\s*14px`, `--fog-blur:\s*6px`, `--fog-tint:\s*55%`)
	corner := rule(".corner")
	has(".corner", corner, `pointer-events:\s*none`)
	if regexp.MustCompile(`background(-color)?:\s*(?:[^;]*\b(?:var\(--(?:surface|canvas)|#|rgb))`).MatchString(corner) {
		t.Errorf(".corner carries a band of its own: %s", corner)
	}
	has(".corner > *", rule(".corner > *"), `pointer-events:\s*auto`, `position:\s*relative`)
	if m := regexp.MustCompile(`(?m)^\s*\.corner[^\s>,{]*::before`).FindString(css); m != "" {
		t.Errorf("a corner draws one fog for all its controls (%s); each control draws its own", strings.TrimSpace(m))
	}
	for _, m := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(css, -1) {
		sel := m[1]
		if strings.Contains(sel, "::before") || !regexp.MustCompile(`\.corner\s*>|corner-btn|view-btn`).MatchString(sel) {
			continue
		}
		if regexp.MustCompile(`isolation:|z-index:\s*-?[0-9]|opacity:|transform:|(^|[^-])filter:|will-change:|contain:`).MatchString(m[2]) {
			t.Errorf("%s makes the control a stacking context, which lifts its fog above its fill: %s", strings.TrimSpace(sel), strings.TrimSpace(m[2]))
		}
	}
	fog := rule(`.corner > :is(button, a, select, [role="button"], .control)::before`)
	has("the corner's fog", fog,
		`content:\s*""`, `position:\s*absolute`, `z-index:\s*-1`, `pointer-events:\s*none`,
		`inset:\s*calc\(-1\s*\*\s*var\(--fog-reach\)\)`,
		`background:\s*color-mix\(in oklab,\s*var\(--canvas\)\s*var\(--fog-tint\),\s*transparent\)`,
		`-webkit-backdrop-filter:\s*blur\(var\(--fog-blur\)\)`, `[^-]backdrop-filter:\s*blur\(var\(--fog-blur\)\)`,
		`mask-image:\s*radial-gradient\(farthest-side,\s*#000 62%,\s*transparent 100%\)`)
	has("the fallback with no backdrop filter", block("@supports not ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)))"),
		`::before\s*\{[^}]*background:\s*color-mix\(in oklab,\s*var\(--canvas\)\s*92%,\s*transparent\)`)
	has("the reduced-transparency rule", block("@media (prefers-reduced-transparency: reduce)"),
		`::before\s*\{[^}]*backdrop-filter:\s*none`, `::before\s*\{[^}]*background:\s*var\(--canvas\)`)
	board := rule(".board")
	has(".board", board, `scroll-padding-block:\s*calc\(var\(--edge\)\s*\+\s*var\(--corner\)`,
		`padding:\s*calc\(var\(--edge\) \+ var\(--corner\)[^;]*calc\(var\(--edge\) \+ var\(--corner\)`)
}
