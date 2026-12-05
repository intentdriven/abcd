// Part status: the status row, first on the board (spc-2610040741034208
// step 11). One row of tiles that never wraps: it scrolls inside its card,
// snaps to a tile, takes a swipe, and pages with |< < > >| at its top right.
// Each tile is drawn in the views it names, in the chosen view's words. A
// tile that opens covers the whole status section (decision 73), solid,
// with its ✕ at the top left, and ends with how to read it; a tile that only
// says shows its how-to-read as a tooltip. A derived figure is drawn dashed
// and a stated one solid, with the legend under the row (decision 95); a
// figure no record holds reads as not recorded yet, never as zero.
//
// It also holds the board model's loading: the page fetches /board.json at
// the start and again whenever the live stream (/events) says a section
// changed, and redraws only the sections that changed.

// board is the last board model the page read, or null before the first.
let board = null;

// status holds the status section's own elements, made once.
const status = { section: null, row: null, pager: null, legend: null, shells: new Map() };

// statusTilesShown is the model's tiles the chosen view draws.
function statusTilesShown() {
  if (!board || !board.status) return [];
  return (board.status.tiles || []).filter((t) => (t.views || []).includes(page.view));
}

// tileWords is a tile's or a row's words in the chosen view.
function tileWords(w) {
  return (w && w[page.view]) || { label: "", value: "" };
}

function statusSection() {
  if (status.section) return status.section;
  const heading = el("h2", { class: "vh", id: "dash-status-title", text: "Status" });
  const pager = el("div", { class: "status-pager", role: "group", "aria-label": "Page the status row" });
  const pages = [
    ["first", "First tiles", "|<"], ["prev", "Earlier tiles", "<"],
    ["next", "Later tiles", ">"], ["last", "Last tiles", ">|"],
  ];
  for (const [act, label, words] of pages) {
    const b = button({ class: "status-page", "data-act": "status-" + act, "aria-label": label, title: label, text: words });
    b.addEventListener("click", () => pageStatus(act));
    pager.append(b);
  }
  const row = el("div", { class: "status-row", role: "list", "aria-labelledby": "dash-status-title", tabindex: "-1" });
  row.addEventListener("scroll", () => updatePager(), { passive: true });
  const legend = el("p", { class: "status-legend" });
  const section = el("section", { class: "status card", "data-section": "status", "aria-labelledby": "dash-status-title" },
    heading, pager, row, legend);
  status.section = section;
  status.row = row;
  status.pager = pager;
  status.legend = legend;
  return section;
}

// tileStep is how far one press of < or > moves the row: one tile and the
// gap after it.
function tileStep() {
  const first = status.row.querySelector(".tile");
  if (!first) return 0;
  const box = first.getBoundingClientRect();
  return box.width + 12;
}

// pageStatus moves the row by a tile or to its ends; the row snaps to a tile.
// A press that cannot move the row says where it already is.
function pageStatus(act) {
  const row = status.row;
  const step = tileStep();
  const end = Math.max(0, row.scrollWidth - row.clientWidth);
  const from = row.scrollLeft;
  let to = from;
  if (act === "first") to = 0;
  else if (act === "last") to = end;
  else if (act === "prev") to = Math.max(0, from - step);
  else if (act === "next") to = Math.min(end, from + step);
  if (to === from) {
    say(to <= 0 ? "Already at the first tiles." : "Already at the last tiles.");
    return;
  }
  row.scrollTo({ left: to, behavior: reduced() ? "auto" : "smooth" });
  updatePager(to);
}

// updatePager shows the pager only when the row holds more than it shows,
// and marks the ends the row stands at.
function updatePager(at) {
  const row = status.row;
  const left = at === undefined ? row.scrollLeft : at;
  const end = Math.max(0, row.scrollWidth - row.clientWidth);
  status.pager.hidden = end <= 0;
  setAttr(status.pager, "data-at", left <= 0 ? "start" : left >= end ? "end" : "middle");
}

// figureNode is one figure as a tile draws it: its name and its value, or
// not recorded yet; a derived figure carries the derived mark.
function figureNode(f) {
  const recorded = !!f.recorded;
  const value = recorded ? f.value : (board && board.legend && board.legend.not_recorded) || "not recorded yet";
  return el("span", { class: "figure", "data-kind": f.kind, "data-recorded": recorded ? "yes" : "no", title: f.definition },
    el("span", { class: "figure-name", text: f.name }), el("span", { class: "figure-value", text: value }));
}

// howNode is a tile's how-to-read in the chosen view, and for the
// facilitator the code each figure is read by.
function howNode(t) {
  const lines = (t.how && t.how[page.view]) || [];
  const box = el("div", { class: "tile-how" });
  for (const l of lines) box.append(el("p", { text: l }));
  for (const f of t.figures || []) {
    const parts = [f.name + ": " + f.definition, f.basis, "From " + f.source + "."];
    if (page.view === "tf" && f.reader) parts.push("Read by " + f.reader + ".");
    box.append(el("p", { class: "figure-how", "data-kind": f.kind, text: parts.join(" ") }));
  }
  return box;
}

function tileTitle(t) {
  const lines = (t.how && t.how[page.view]) || [];
  return lines.join(" ");
}

function makeTile(t) {
  const face = el("span", { class: "tile-face" },
    el("span", { class: "tile-label" }), el("span", { class: "tile-value" }), el("span", { class: "tile-line" }));
  const node = t.kind === "opens"
    ? button({ class: "tile", role: "listitem", "aria-haspopup": "dialog", "aria-expanded": "false" }, face)
    : el("div", { class: "tile", role: "listitem", tabindex: "0" }, face);
  node.dataset.tile = t.key;
  if (t.kind === "opens") node.addEventListener("click", () => openTile(node.dataset.tile, node));
  return node;
}

function updateTile(node, t) {
  const w = tileWords(t.words);
  setText(node.querySelector(".tile-label"), w.label);
  setText(node.querySelector(".tile-value"), w.value);
  setText(node.querySelector(".tile-line"), w.line || "");
  setAttr(node, "data-state", t.state);
  setAttr(node, "data-kind", t.kind);
  const kinds = (t.figures || []).filter((f) => f.recorded).map((f) => f.kind);
  setAttr(node, "data-derived", kinds.length && kinds.every((k) => k === "derived") ? "yes" : "no");
  setAttr(node, "title", tileTitle(t));
  setAttr(node, "aria-label", [w.label, w.value, w.line].filter(Boolean).join(", "));
}

// renderStatus draws the status row from the model, in place.
function renderStatus() {
  if (!board) return;
  const section = statusSection();
  if (!section.isConnected) {
    frame.board.prepend(section);
    if (frame.quiet) frame.quiet.hidden = true;
    // Contents lists only what exists (D34): the entry comes with the row.
    addContentsEntry({ key: "status", group: "board", words: "Status", icon: "contents", open: showStatus });
  }
  keyed(status.row, statusTilesShown(), (t) => t.key, makeTile, updateTile);
  const lg = board.legend || {};
  const stated = tileWords(lg.stated), derived = tileWords(lg.derived);
  keyed(status.legend, [
    { key: "stated", w: stated }, { key: "derived", w: derived },
  ], (r) => r.key, (r) => el("span", { class: "legend-item", "data-kind": r.key }, el("span", { class: "legend-mark" }), el("span", { class: "legend-words" })),
  (n, r) => setText(n.querySelector(".legend-words"), r.w.label + ": " + (r.w.line || "")));
  for (const [key, shell] of status.shells) if (shell.layer) fillTile(shell, key);
  updatePager();
}

// tileShell is the layer an opened tile shows, built once per tile.
function tileShell(key) {
  let s = status.shells.get(key);
  if (s) return s;
  s = layerShell({ name: "tile-" + key, title: "" });
  s.node.classList.add("tile-open");
  s.rows = el("div", { class: "tile-rows" });
  s.how = el("div", { class: "tile-how-box" });
  s.body.append(s.rows, s.how);
  status.shells.set(key, s);
  return s;
}

function fillTile(s, key) {
  const t = statusTilesShown().find((x) => x.key === key);
  if (!t) {
    if (s.layer) closeLayer(s.layer, { keepFocus: true });
    return;
  }
  const w = tileWords(t.words);
  setText(s.title, w.label);
  keyed(s.rows, t.detail || [], (r) => r.key, () => el("div", { class: "tile-row" },
    el("span", { class: "row-label" }), el("span", { class: "row-value" }), el("span", { class: "row-line" })),
  (n, r) => {
    const rw = tileWords(r.words);
    setText(n.querySelector(".row-label"), rw.label);
    setText(n.querySelector(".row-value"), rw.value);
    setText(n.querySelector(".row-line"), rw.line || "");
    const f = (t.figures || []).find((x) => x.id === r.figure);
    setAttr(n, "data-kind", f ? f.kind : "stated");
  });
  s.how.replaceChildren(howNode(t));
  const figs = el("div", { class: "tile-figures" });
  for (const f of t.figures || []) figs.append(figureNode(f));
  s.how.prepend(figs);
}

// openTile opens a tile over the whole status section (decision 73).
function openTile(key, origin) {
  const s = tileShell(key);
  fillTile(s, key);
  openLayer(s, { kind: "cover", origin, parent: status.section });
}

// showStatus brings the status row into view and puts the focus on it.
function showStatus() {
  const s = statusSection();
  if (typeof s.scrollIntoView === "function") s.scrollIntoView({ block: "start", behavior: reduced() ? "auto" : "smooth" });
  status.row.focus({ preventScroll: true });
}

// streamGeneration is the newest generation the live stream named, on
// connecting or with a change, or null before it named one; chased is the
// one a fetch was last sent after because the model read was older.
let streamGeneration = null;
let chased = null;

// applyBoard takes a board model the server sent and redraws. A model older
// than the generation the stream already named (a change that fell between
// the fetch and the stream's start) is drawn and fetched again, once for
// that generation.
function applyBoard(model) {
  if (!model || typeof model !== "object") return;
  board = model;
  renderFrame();
  listen();
  const g = model.generation;
  if (typeof g === "number" && streamGeneration !== null && g < streamGeneration && chased !== streamGeneration) {
    chased = streamGeneration;
    loadBoard(false);
  }
}

// streamSaid reads the generation an event's data names, or null.
function streamSaid(ev) {
  try {
    const g = JSON.parse(ev && ev.data).generation;
    return typeof g === "number" ? g : null;
  } catch (e) {
    return null;
  }
}

// loadBoard fetches the board model; fresh asks Live's refresh (D26).
function loadBoard(fresh) {
  if (typeof fetch !== "function") return;
  const p = fetch(fresh ? "/board.json?fresh=1" : "/board.json", { credentials: "same-origin", cache: "no-store" });
  if (!p || typeof p.then !== "function") return;
  p.then((r) => (r && r.ok ? r.json() : null)).then(applyBoard).catch(() => {});
}

// stream is the one live stream the page keeps (D8) and the token it was
// opened with, or null before the first model named one.
let stream = null;
// shownAgain is set once the page listens for being shown again.
let shownAgain = false;

// listen opens the live stream with the token the model the page holds
// names, and opens it again when a model names another one: a server that
// started again draws a new token and refuses the old one. Each connect,
// the first and every reconnect, names the server's generation: one that
// differs from the model the page holds means a change went by while the
// stream was down, so the page fetches the model again. A stream the
// server ends for good sends the page for the model, which names a
// restarted server's token; one ended with the same token (the server's
// limit on streams) is opened again only when the page is shown again.
function listen() {
  if (typeof EventSource !== "function" || !board || typeof board.stream_token !== "string" || !board.stream_token) return;
  const token = board.stream_token;
  if (stream && stream.token === token) return;
  if (stream && typeof stream.es.close === "function") stream.es.close();
  streamGeneration = null;
  chased = null;
  const es = new EventSource("/events?token=" + encodeURIComponent(token));
  stream = { es, token };
  if (!es || typeof es.addEventListener !== "function") return;
  es.addEventListener("generation", (ev) => {
    if (!stream || stream.es !== es) return;
    const g = streamSaid(ev);
    if (g === null) return;
    streamGeneration = g;
    if (board && board.generation !== g) loadBoard(false);
  });
  es.addEventListener("changed", (ev) => {
    if (!stream || stream.es !== es) return;
    const g = streamSaid(ev);
    if (g !== null) streamGeneration = g;
    loadBoard(false);
  });
  es.addEventListener("error", () => {
    if (!stream || stream.es !== es || es.readyState !== 2) return;
    loadBoard(false);
    if (shownAgain) return;
    shownAgain = true;
    document.addEventListener("visibilitychange", () => {
      if (document.hidden) return;
      if (stream && stream.es.readyState === 2) stream = null;
      loadBoard(false);
    });
  });
}

redrawers.push(renderStatus);

starters.push(() => {
  loadBoard(false);
});
