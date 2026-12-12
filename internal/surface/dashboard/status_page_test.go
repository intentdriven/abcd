package dashboard

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	coredash "github.com/intentdriven/abcd/internal/core/dashboard"
)

// The status row, run in the fake DOM (spc-2610040741034208 step 11;
// decisions 49, 50, 73 and 95). The page reads a real board model, built
// from a checkout laid under t.TempDir(), as /board.json would serve it.

// boardModel is the board model a holder builds for a checkout of its own.
func boardModel(t *testing.T) string {
	t.Helper()
	p := newBoardProject(t)
	return string(coredash.NewHolder(p.sources()).Current(context.Background()).BoardJSON())
}

// boardFetch answers the page's fetch of the board with model, and records
// each fetch as the spy does.
const boardFetch = `
const BOARD = __BOARD__;
fetch = (url) => { calls.push(["fetch", String(url)]); return Promise.resolve({ ok: true, json: () => Promise.resolve(JSON.parse(JSON.stringify(BOARD))) }); };
`

// runBoard is runFrame with the board model served: the page has read it
// before the test's own lines run.
func runBoard(t *testing.T, test string) map[string]any {
	t.Helper()
	setup := strings.Replace(boardFetch, "__BOARD__", boardModel(t), 1)
	var out map[string]any
	runPage(t, setup, testLayers+chordHelpers+"\n(async () => {\nawait sleep(20);\n"+test+"\nconsole.log(JSON.stringify(out));\n})().catch((e) => { console.log(JSON.stringify({ error: String(e && e.stack || e) })); });\n", &out)
	if e, ok := out["error"]; ok {
		t.Fatalf("the page failed: %v", e)
	}
	return out
}

// The status row is one row that never wraps: every tile in it, of one
// fixed size, its words cut rather than wrapped. Its pager shows only when
// the row holds more than it shows, moves a tile at a time or to either
// end, and says so when a press cannot move it.
func TestStatusRowPagesAndNeverWraps(t *testing.T) {
	out := runBoard(t, `
chord("tf"); press(act("go"));
const row = document.querySelector(".status-row");
out.tiles = row.querySelectorAll(".tile").length;
out.onlyTiles = [...row.children].every((c) => c.classList.contains("tile"));
const pager = document.querySelector(".status-pager");
out.pagerWhenFits = visible(pager);
row.box = { left: 0, top: 0, width: 500, height: 96 };
Object.defineProperty(row, "scrollWidth", { get: () => 6 * 212 - 12, configurable: true });
row.scrollTo = (o) => { row.scrollLeft = o.left; };
renderFrame();
out.pagerShown = visible(pager);
const pg = (a) => pager.querySelector('[data-act="status-' + a + '"]');
press(pg("next")); out.next = row.scrollLeft;
press(pg("last")); out.last = row.scrollLeft;
press(pg("next")); out.stillLast = row.scrollLeft;
await sleep(60);
out.said = frameEl("announce").textContent;
press(pg("prev")); out.prev = row.scrollLeft;
press(pg("first")); out.first = row.scrollLeft;
out.at = pager.getAttribute("data-at");
`)
	want(t, out, map[string]any{
		"tiles": 6, "onlyTiles": true, "pagerWhenFits": false, "pagerShown": true,
		"next": 212, "last": 760, "stillLast": 760, "prev": 548, "first": 0, "at": "start",
		"said": "Already at the last tiles.",
	})
	css := string(boardStyle)
	for name, re := range map[string]string{
		"the row never wraps and scrolls sideways": `\.status-row\s*\{[^}]*flex-wrap:\s*nowrap[^}]*overflow-x:\s*auto`,
		"the row snaps to a tile":                  `\.status-row\s*\{[^}]*scroll-snap-type:\s*x`,
		"a tile is of one fixed size":              `\.tile\s*\{[^}]*flex:\s*0 0 [0-9]+px[^}]*height:\s*[0-9]+px`,
		"a tile's words are cut, not wrapped":      `\.tile-label, \.tile-value, \.tile-line\s*\{[^}]*text-overflow:\s*ellipsis[^}]*white-space:\s*nowrap`,
		"a derived figure is drawn dashed":         `\.tile\[data-derived="yes"\]\s*\{[^}]*border-style:\s*dashed`,
	} {
		if !regexp.MustCompile(re).MatchString(css) {
			t.Errorf("the stylesheet does not hold it: %s", name)
		}
	}
}

// A tile that opens covers the whole status section, solid, its ✕ last in
// its head at the top right and its how-to-read last; each figure it shows is marked as
// stated or derived, and one no record holds reads as not recorded yet.
// Escape closes it, back to the tile.
func TestOpenedTileCoversItsSection(t *testing.T) {
	out := runBoard(t, `
const section = document.querySelector('[data-section="status"]');
const tile = section.querySelector('[data-tile="release"]');
press(tile);
const layer = document.querySelector('[data-layer="tile-release"]');
out.open = !!layer && visible(layer);
out.inSection = section.contains(layer);
out.kind = layer.dataset.kind;
out.covered = section.classList.contains("covered");
out.lastIsX = layer.querySelector(".layer-head").lastElementChild.classList.contains("x");
const body = layer.querySelector(".layer-body");
const lastBox = body.children[body.children.length - 1];
out.howLast = !!lastBox.querySelector(".tile-how");
const figs = [...layer.querySelectorAll(".figure")];
out.figures = figs.length;
out.kinds = figs.every((f) => f.dataset.kind === "stated" || f.dataset.kind === "derived");
out.notRecorded = figs.filter((f) => f.dataset.recorded === "no").every((f) => f.querySelector(".figure-value").textContent === "not recorded yet");
out.noZero = figs.filter((f) => f.dataset.recorded === "no").every((f) => !/^\$?0/.test(f.querySelector(".figure-value").textContent));
const legend = [...section.querySelectorAll(".legend-item")].map((l) => l.dataset.kind).join(",");
out.legend = legend;
esc();
out.closed = !layer.isConnected || !visible(layer);
out.uncovered = !section.classList.contains("covered");
out.focusBack = document.activeElement === tile;
`)
	want(t, out, map[string]any{
		"open": true, "inSection": true, "kind": "cover", "covered": true, "lastIsX": true,
		"howLast": true, "kinds": true, "notRecorded": true, "noZero": true, "legend": "stated,derived",
		"closed": true, "uncovered": true, "focusBack": true,
	})
	if n, _ := out["figures"].(float64); n == 0 {
		t.Error("the opened tile shows no figure")
	}
}

// The status row follows the card rules (dcn-2612050906194802): its track
// gives each tile's shadow room with padding and keeps the tiles in place
// with a negative margin of the same size, so a shadow is never clipped; a
// hover draws no fill and no footer; the pager's buttons are 32 px targets
// round a 16 px glyph, 44 px on a touch screen through padding, inset from
// the card's corner by at least its radius.
func TestStatusCardsFollowTheCardRules(t *testing.T) {
	css := string(boardStyle)
	rule := func(sel string) string {
		m := regexp.MustCompile(regexp.QuoteMeta(sel) + `\s*\{([^}]*)\}`).FindStringSubmatch(css)
		if m == nil {
			t.Fatalf("no rule for %s", sel)
		}
		return m[1]
	}
	row := rule(".status-row")
	pad := regexp.MustCompile(`padding:\s*var\((--space-\d)\) var\((--space-\d)\) var\((--space-\d)\)`).FindStringSubmatch(row)
	margin := regexp.MustCompile(`margin:\s*calc\(-1 \* var\((--space-\d)\)\) calc\(-1 \* var\((--space-\d)\)\) calc\(-1 \* var\((--space-\d)\)\)`).FindStringSubmatch(row)
	if pad == nil || margin == nil || pad[1] != margin[1] || pad[2] != margin[2] || pad[3] != margin[3] {
		t.Errorf("the track's padding %v and negative margin %v do not match, so a shadow can be clipped", pad, margin)
	}
	for _, sel := range []string{"button.tile:hover", ".tile:hover"} {
		if m := regexp.MustCompile(regexp.QuoteMeta(sel) + `[^{]*\{([^}]*)\}`).FindStringSubmatch(css); m != nil &&
			regexp.MustCompile(`background|::after|::before|content:`).MatchString(m[1]) {
			t.Errorf("a hover on a tile draws a fill or a footer: %s", m[1])
		}
	}
	page := rule(".status-page")
	for _, want := range []string{"min-width: 32px", "height: 32px", "font-size: 16px"} {
		if !strings.Contains(page, want) {
			t.Errorf("the pager's button lacks %q", want)
		}
	}
	if !regexp.MustCompile(`@media \(pointer: coarse\)\s*\{\s*\.status-page\s*\{\s*padding:\s*6px;`).MatchString(css) {
		t.Error("the pager's button is not 44 px on a touch screen")
	}
	// The pager stands in from the card's corner: the card's padding and
	// the pager's margin together reach at least the card's radius, 24 px.
	if !strings.Contains(rule(".status.card"), "padding: var(--space-4) var(--space-4)") ||
		!strings.Contains(rule(".status-pager"), "margin: var(--space-2) var(--space-2)") {
		t.Error("the pager is not inset from the card's corner by its radius")
	}
}

// Whatever a hover or a focus shows on a tile goes when the pointer or the
// focus leaves: the status section reads the same after as before.
func TestStatusHoverLeavesNothingBehind(t *testing.T) {
	out := runBoard(t, `
const section = document.querySelector('[data-section="status"]');
const markup = () => { const parts = []; for (const n of section.querySelectorAll("*")) parts.push(n.localName + [...n.attributes].map((a) => a.name + "=" + a.value).join(" ") + "|" + (n.hidden ? "h" : "")); return parts.join("\n"); };
const before = markup();
for (const tile of section.querySelectorAll(".tile")) {
  for (const type of ["pointerover", "pointerenter", "mouseover", "focus", "focusin"]) tile.dispatchEvent(new FEvent(type, { bubbles: true }));
  for (const type of ["pointerout", "pointerleave", "mouseout", "blur", "focusout"]) tile.dispatchEvent(new FEvent(type, { bubbles: true }));
}
out.same = markup() === before;
`)
	want(t, out, map[string]any{"same": true})
}

// streamSetup serves the board model at a generation and with a stream
// token the test moves, can hold the page's fetches until the test lets
// them answer, and stands in the live streams the page opens, the newest of
// which the test makes speak, or ends as a server does for good. Each fetch
// answers with the model as the server read it when the fetch was sent.
const streamSetup = `
const BOARD = __BOARD__;
let serverGen = 5;
let serverToken = "token-one";
let holdFetch = __HOLD__;
const held = [];
const fetched = [];
fetch = (url) => {
  fetched.push(String(url));
  const model = JSON.parse(JSON.stringify(BOARD));
  model.generation = serverGen;
  model.stream_token = serverToken;
  const res = { ok: true, json: () => Promise.resolve(model) };
  if (holdFetch) return new Promise((r) => held.push(() => r(res)));
  return Promise.resolve(res);
};
const streams = [];
EventSource = function (url) {
  this.url = String(url); this.readyState = 1; this.listeners = {};
  this.addEventListener = (type, f) => { (this.listeners[type] = this.listeners[type] || []).push(f); };
  this.close = () => { this.readyState = 2; };
  streams.push(this);
};
const speak = (type, data) => {
  const s = streams[streams.length - 1];
  if (s) for (const f of s.listeners[type] || []) f({ type, data: JSON.stringify(data) });
};
const endStream = (s) => { s.readyState = 2; for (const f of s.listeners.error || []) f({ type: "error" }); };
`

// runStream runs the page over streamSetup; hold makes the first fetch wait.
func runStream(t *testing.T, hold bool, test string) map[string]any {
	t.Helper()
	setup := strings.Replace(streamSetup, "__BOARD__", boardModel(t), 1)
	setup = strings.Replace(setup, "__HOLD__", strconv.FormatBool(hold), 1)
	var out map[string]any
	runPage(t, setup, "(async () => {\nawait sleep(20);\n"+test+"\nconsole.log(JSON.stringify(out));\n})().catch((e) => { console.log(JSON.stringify({ error: String(e && e.stack || e) })); });\n", &out)
	if e, ok := out["error"]; ok {
		t.Fatalf("the page failed: %v", e)
	}
	return out
}

// A stream that drops and connects again names the server's generation: the
// same one as the model the page holds fetches nothing, and another one
// (a change went by while the stream was down) fetches the model again.
func TestAReconnectFetchesTheChangeItMissed(t *testing.T) {
	out := runStream(t, false, `
out.streams = streams.length + " " + (streams[0] && streams[0].url);
out.first = fetched.length;
speak("generation", { generation: 5 }); await sleep(20);
out.sameGeneration = fetched.length;
serverGen = 6;
speak("generation", { generation: 6 }); await sleep(20);
out.reconnected = fetched.length;
out.generation = board.generation;
speak("generation", { generation: 6 }); await sleep(20);
out.again = fetched.length;
serverGen = 7;
speak("changed", { generation: 7, sections: ["status"] }); await sleep(20);
out.changed = fetched.length;
out.changedGeneration = board.generation;
`)
	want(t, out, map[string]any{
		"streams": "1 /events?token=token-one", "first": 1, "sameGeneration": 1, "reconnected": 2, "generation": 6,
		"again": 2, "changed": 3, "changedGeneration": 7,
	})
}

// A change between a fetch and the stream's word is not lost, whichever
// answers first: the page's first fetch, then the stream it opens naming a
// newer generation; or the stream naming a change, then a fetch the server
// answered before it with the older model.
func TestAChangeBeforeTheStreamStartsIsFetched(t *testing.T) {
	t.Run("the fetch answers first", func(t *testing.T) {
		out := runStream(t, false, `
out.first = fetched.length;
out.before = board.generation;
serverGen = 6;
speak("generation", { generation: 6 }); await sleep(20);
out.after = fetched.length;
out.generation = board.generation;
`)
		want(t, out, map[string]any{"first": 1, "before": 5, "after": 2, "generation": 6})
	})
	t.Run("the stream answers first", func(t *testing.T) {
		out := runStream(t, false, `
out.first = fetched.length;
holdFetch = true;
speak("changed", { generation: 6, sections: ["status"] }); await sleep(20);
out.asked = fetched.length;
serverGen = 6;
holdFetch = false;
held.shift()(); await sleep(20);
out.after = fetched.length;
out.generation = board.generation;
`)
		want(t, out, map[string]any{"first": 1, "asked": 2, "after": 3, "generation": 6})
	})
}

// The page opens its stream only once it has read the board, with the
// stream token the board named.
func TestThePageOpensItsStreamWithTheTokenItRead(t *testing.T) {
	out := runStream(t, true, `
out.before = streams.length;
held.shift()(); await sleep(20);
out.after = streams.length;
out.url = streams[0] && streams[0].url;
`)
	want(t, out, map[string]any{"before": 0, "after": 1, "url": "/events?token=token-one"})
}

// A server that starts again draws a new token and ends the old stream for
// good; the page fetches the board, which names the new token, opens its
// stream again with it, and follows the new server's generations with no
// reload. A stream ended with the same token is not opened again on its
// own, and costs one fetch.
func TestARestartedServerIsFollowedWithItsNewToken(t *testing.T) {
	out := runStream(t, false, `
out.first = streams[0].url;
serverToken = "token-two";
serverGen = 1;
endStream(streams[0]); await sleep(20);
out.streams = streams.length;
out.second = streams[1] && streams[1].url;
out.token = board.stream_token;
out.generation = board.generation;
const n = fetched.length;
speak("generation", { generation: 1 }); await sleep(20);
out.sameGeneration = fetched.length - n;
serverGen = 2;
speak("changed", { generation: 2, sections: ["status"] }); await sleep(20);
out.followed = board.generation;
const m = fetched.length;
endStream(streams[1]); await sleep(50);
out.afterSameToken = streams.length;
out.fetchedAfterSameToken = fetched.length - m;
`)
	want(t, out, map[string]any{
		"first": "/events?token=token-one", "streams": 2, "second": "/events?token=token-two",
		"token": "token-two", "generation": 1, "sameGeneration": 0, "followed": 2,
		"afterSameToken": 2, "fetchedAfterSameToken": 1,
	})
}
