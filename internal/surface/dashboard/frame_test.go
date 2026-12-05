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
const board = frameEl("board");
const section = document.createElement("section");
section.className = "test-section";
const cardBtn = document.createElement("button"); cardBtn.type = "button"; cardBtn.textContent = "Open the card";
const wholeBtn = document.createElement("button"); wholeBtn.type = "button"; wholeBtn.textContent = "Open the timeline";
const keepBtn = document.createElement("button"); keepBtn.type = "button"; keepBtn.textContent = "Open the brief";
const ripBtn = document.createElement("button"); ripBtn.type = "button"; ripBtn.textContent = "Open what waits";
section.append(cardBtn, wholeBtn, keepBtn, ripBtn);
board.append(section);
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

// Every layer's way out is its first control, at the top left of its head:
// ✕, or ← on a layer that steps back (R4). A confirm's way out is its
// Cancel, which it opens on (R9).
func TestEveryLayerClosesTopLeft(t *testing.T) {
	out := runFrame(t, `
const checks = [];
function check(node) {
  const head = node.querySelector(".layer-head");
  const first = node.querySelector("button, a, [tabindex]");
  checks.push({
    name: node.dataset.layer,
    headFirst: !!head && head === node.firstElementChild,
    xFirst: !!head && head.firstElementChild === first && first.classList.contains("x"),
    label: first ? first.getAttribute("aria-label") : "",
    shown: visible(first),
  });
}
const contents = openContents(); check(contents); esc();
chord("tf"); press(act("go"));
press(frameEl("view")); check(document.querySelector('[data-layer="view"]')); esc();
press(cardBtn); check(cardShell.node); press(popBtn); check(popShell.node); esc(); esc();
press(wholeBtn); check(wholeShell.node); esc();
press(ripBtn); press(ripShell.tools.querySelector('[data-act="rip"]')); check(ripShell.node); esc();
const back = layerShell({ name: "test-back", title: "An item", back: true });
openLayer(back, { kind: "pop", origin: cardBtn }); check(back.node); esc();
out.checks = checks;
`)
	checks, _ := out["checks"].([]any)
	if len(checks) != 7 {
		t.Fatalf("checked %d layers, want 7: %v", len(checks), out["checks"])
	}
	for _, c := range checks {
		m := c.(map[string]any)
		if m["headFirst"] != true || m["xFirst"] != true || m["shown"] != true {
			t.Errorf("layer %v: its way out is not its first control at the top left: %v", m["name"], m)
		}
		if l := fmt.Sprint(m["label"]); l != "Close" && !(m["name"] == "test-back" && l == "Back") {
			t.Errorf("layer %v: its way out is labelled %q", m["name"], l)
		}
	}
	css := string(boardStyle)
	if !regexp.MustCompile(`\.layer-head\s*\{[^}]*display:\s*flex`).MatchString(css) || !regexp.MustCompile(`\.layer-head\s*>\s*\.x\s*\{[^}]*order:\s*-1`).MatchString(css) {
		t.Error("the stylesheet does not hold the head's way out at its start")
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
		"before": "contents,view", "during": "", "ownX": true, "after": "contents,view",
		"keep": "contents", "afterKeep": "contents,view",
	})
}

// A list that leads elsewhere closes on a choice (R11): Contents and the
// view menu, whatever is chosen.
func TestListsCloseOnAChoice(t *testing.T) {
	out := runFrame(t, `
let contents = openContents();
press(contents.querySelector('[data-entry="switch-view"]'));
out.contentsClosed = !visible(contents);
out.confirmAfterContents = confirmOpen();
press(act("cancel"));
press(frameEl("view"));
let menu = document.querySelector('[data-layer="view"]');
press(menu.querySelector('[data-entry="view-pt"]'));
out.menuClosedSame = !visible(menu);
out.noConfirmSame = !confirmOpen();
press(frameEl("view"));
press(menu.querySelector('[data-entry="view-tf"]'));
out.menuClosedOther = !visible(menu);
out.confirmOther = confirmOpen();
out.stack = names();
`)
	want(t, out, map[string]any{
		"contentsClosed": true, "confirmAfterContents": true,
		"menuClosedSame": true, "noConfirmSame": true,
		"menuClosedOther": true, "confirmOther": true, "stack": "confirm",
	})
}

// Every load starts as the product thinker, with no view button, whatever a
// store, the address or an earlier visit says (decision 85, P14).
func TestViewStartsAsProductThinker(t *testing.T) {
	var out map[string]any
	runPage(t, `
storedSeed.view = "tf"; storedSeed["abcd.view"] = "tf"; storedSeed.role = "tf";
`, `
out.view = page.view;
out.app = frameEl("app").dataset.view;
out.button = visible(frameEl("view"));
out.read = calls.filter((c) => /Storage\.getItem$/.test(c[0])).length;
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

// Switch view… is in Contents, at its foot, on every device: a phone, a
// tablet and the desktop at each width the audit checks, by finger or by
// mouse (D29).
func TestSwitchViewIsInContentsOnEveryDevice(t *testing.T) {
	out := runFrame(t, `
const devices = [[393, true], [1180, true], [1440, false], [960, false], [800, false]];
out.devices = [];
for (const [w, coarse] of devices) {
  width = w;
  media["(pointer: coarse)"] = coarse; media["(hover: none)"] = coarse; media["(any-pointer: coarse)"] = coarse;
  const contents = openContents();
  const entries = [...contents.querySelectorAll("[data-entry]")].filter(visible);
  const last = entries[entries.length - 1];
  out.devices.push({ w, coarse, n: entries.length, last: last ? last.dataset.entry : "", words: last ? last.textContent.trim() : "", foot: !!(last && last.closest(".contents-foot")) });
  esc();
}
`)
	devices, _ := out["devices"].([]any)
	if len(devices) != 5 {
		t.Fatalf("checked %d devices: %v", len(devices), out)
	}
	for _, d := range devices {
		m := d.(map[string]any)
		if m["n"] != float64(1) || m["last"] != "switch-view" || m["words"] != "Switch view…" || m["foot"] != true {
			t.Errorf("at %v wide (coarse pointer %v), Contents holds %v entries ending %v %q, at its foot %v; want Switch view… alone, at its foot", m["w"], m["coarse"], m["n"], m["last"], m["words"], m["foot"])
		}
	}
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
out.checked = menu.querySelector('[data-entry="view-tf"]').getAttribute("aria-checked");
`)
	want(t, out, map[string]any{
		"sameEntry": true, "stillOpen": true, "sameButton": true, "sameParts": true,
		"sameItem": true, "checked": "true",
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
	out := runFrame(t, `
// Remove the test's own layers' buttons: they are not the frame's.
section.remove();
const notBuilt = [];   // [selector, decision]: none in step 10
const seen = new Set();
const results = [];
const state = () => names() + "|" + page.view + "|" + page.viewShown + "|" + (document.activeElement && describe(document.activeElement));
function controls() {
  return [...document.querySelectorAll("button, a[href], [role=button], [tabindex]")].filter((c) => visible(c) && c.tabIndex >= 0 && !c.closest(".ghost"));
}
function key0(c) { return (c.closest("[data-layer]") ? c.closest("[data-layer]").dataset.layer + ":" : "") + (c.dataset.act || c.dataset.entry || c.dataset.frame || c.getAttribute("aria-label") || c.textContent.trim()); }
// Back to a fresh load, then the presses of path again: each control is
// pressed from the state the presses before it reached.
function reset() {
  while (layers.length) closeLayer(layers[layers.length - 1], { quiet: true });
  page.view = "pt"; page.viewShown = false; renderFrame();
  document.activeElement = document.body;
}
function find(k) { return controls().find((c) => key0(c) === k); }
function replay(path) { reset(); for (const k of path) press(find(k)); }
async function explore(path) {
  replay(path);
  for (const k of controls().map(key0)) {
    if (seen.has(k)) continue;
    seen.add(k);
    replay(path);
    const c = find(k);
    if (c.disabled || c.getAttribute("aria-disabled") === "true") { results.push({ k, disabled: true, listed: notBuilt.some(([s]) => c.matches(s)) }); continue; }
    if (c.localName === "a") {
      const target = c.getAttribute("href").startsWith("#") ? document.getElementById(c.getAttribute("href").slice(1)) : null;
      results.push({ k, led: !!target });
      continue;
    }
    const before = state();
    press(c);
    results.push({ k, led: before !== state() });
    if (path.length < 5) await explore([...path, k]);
  }
}
await explore([]);
out.results = results;
`)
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
	for _, k := range []string{"contents", "contents:Close", "contents:switch-view", "confirm:cancel", "confirm:go", "view", "view:Close", "view:view-pt", "view:view-tf"} {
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
