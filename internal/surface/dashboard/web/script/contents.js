// Part contents: Contents, the board's own list, opened from the top-left
// corner or with Alt+Shift+D. It has two groups, the board's sections and
// what opens over the board, and Switch view… at its foot on every device
// (D29). It lists only what exists: each later part that draws a section or
// a layer adds its entry (D34), so until then it holds Switch view… alone.
// Any choice closes it (R11).

// contentsEntries are the entries the parts add, each with its key, its
// group ("board" or "over"), its words, its icon and what it opens.
const contentsEntries = [];

// addContentsEntry adds an entry: o.key, o.group, o.words, o.icon, and
// o.open(origin), which opens or shows what the entry leads to.
function addContentsEntry(o) {
  contentsEntries.push(o);
}

const contentsGroups = [
  { group: "board", words: "On the board" },
  { group: "over", words: "Opens over the board" },
];

let contentsShell = null;

// listEntry is one entry of a list that leads elsewhere: a press closes the
// list first, then does what the entry does, with the list's own origin as
// the origin of whatever it opens.
function listEntry(shell, o) {
  const b = button({ class: "entry", "data-entry": o.key }, icon(o.icon), el("span", { class: "entry-words", text: o.words }));
  b.addEventListener("click", () => {
    const l = shell.layer;
    const origin = l ? l.origin : null;
    if (l) closeLayer(l, { keepFocus: true });
    o.act(origin);
  });
  return b;
}

function contentsLayer() {
  if (contentsShell) return contentsShell;
  const s = layerShell({ name: "contents", title: "Contents" });
  s.groups = el("div", { class: "contents-groups" });
  s.switchView = listEntry(s, { key: "switch-view", words: "Switch view…", icon: "swap", act: (origin) => askView(otherView(), origin) });
  s.foot2 = el("div", { class: "contents-foot" }, s.switchView);
  s.body.append(s.groups, s.foot2);
  contentsShell = s;
  return s;
}

// renderContents draws the groups that hold an entry, in place.
function renderContents() {
  const s = contentsLayer();
  const rows = contentsGroups.filter((g) => contentsEntries.some((e) => e.group === g.group));
  keyed(s.groups, rows, (g) => g.group, (g) => {
    const label = el("h3", { class: "contents-group-name", text: g.words });
    return el("div", { class: "contents-group", role: "group", "aria-label": g.words }, label, el("div", { class: "contents-list" }));
  }, (node, g) => {
    const list = node.querySelector(".contents-list");
    keyed(list, contentsEntries.filter((e) => e.group === g.group), (e) => e.key, (e) => listEntry(s, { key: e.key, words: e.words, icon: e.icon, act: e.open }));
  });
}

// toggleContents opens Contents from its corner, or closes it.
function toggleContents() {
  const s = contentsLayer();
  if (s.layer) {
    closeLayer(s.layer);
    return;
  }
  renderContents();
  openLayer(s, { kind: "pop", origin: frame.contents });
}

redrawers.push(() => { if (contentsShell) renderContents(); });

starters.push(() => {
  frame.contents.addEventListener("click", toggleContents);
});
