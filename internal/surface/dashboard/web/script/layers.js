// Part layers: the layer engine every layer of the board opens through, by
// the intent's interaction rules (decision 72):
//
//   R1  a layer grows out of what opened it (the motion part);
//   R2  a covering layer covers its parent, which grows downward to fit;
//   R3  Escape or the way out closes one layer, the top one, and the person
//       is on the layer beneath, the focus back on what opened the closed one;
//   R4  every layer's way out is the last control of its head, at its top
//       right: ✕, or ← on a layer that steps back; a confirm's is its Cancel
//       (the person's ruling of 4 December, dcn-2612050825351710);
//   R5  a layer's tools sit in its head just left of its way out;
//   R6  its actions sit in a fixed foot, the main one last;
//   R7  a layer ripped out floats and stays out: nothing puts it back, and it
//       stays open while the person works, until its ✕ or Escape;
//   R9  a confirm opens on Cancel and keeps the focus inside it;
//   R10 a whole-screen layer hides every corner but what it keeps;
//   R11 a list that leads elsewhere closes on a choice;
//   R13 a pill that opens into its overlay takes the whole width: it covers
//       both corner groups, which are hidden and out of reach while it is
//       open, its own controls take the top-right corner's place, and the
//       corners come back when it closes (dcn-2612050856425107).
//
// A layer is one of six kinds: a pop, opened beside its origin, one at a
// time and closed by a press elsewhere unless ripped out; a cover, over its
// parent on the board; a whole-screen layer; a pill's overlay, the width of
// the screen across its top; a float; and the confirm, which is modal. A layer is built once as a shell (layerShell) and opened and
// closed through openLayer and closeLayer as often as it is needed.

// layers is the stack of open layers, the bottom one first.
const layers = [];

// torn holds the name of every layer ripped out on this page: opened again,
// it is still out.
const torn = new Set();

let shellCount = 0;

// layerShell builds a layer once: its head, holding its title, its tools and
// its way out last, at the top right; its body; and its foot. o.name names the layer,
// o.title is its title, o.back makes its way out a step back (←), and o.rip
// gives it the rip-out tool.
function layerShell(o) {
  const titleId = "dash-layer-" + (++shellCount) + "-title";
  const shell = { name: o.name, layer: null };
  shell.x = button({ class: "x", "aria-label": o.back ? "Back" : "Close", title: o.back ? "Back" : "Close" }, icon(o.back ? "back" : "close"));
  shell.title = el("h2", { class: "layer-title", id: titleId, text: o.title });
  shell.tools = el("div", { class: "layer-tools" });
  shell.head = el("div", { class: "layer-head" }, shell.title, shell.tools, shell.x);
  shell.body = el("div", { class: "layer-body" });
  shell.foot = el("div", { class: "layer-foot" });
  shell.node = el("section", { class: "layer", "data-layer": o.name, role: "dialog", "aria-labelledby": titleId }, shell.head, shell.body, shell.foot);
  shell.x.addEventListener("click", () => { if (shell.layer) closeLayer(shell.layer); });
  if (o.rip) {
    shell.rip = button({ class: "tool", "data-act": "rip", "aria-label": "Rip out: keep it open while you work", title: "Rip out" }, icon("rip"));
    shell.rip.addEventListener("click", () => { if (shell.layer) ripOut(shell.layer); });
    shell.tools.append(shell.rip);
  }
  return shell;
}

// openLayer opens a shell's layer and returns it, or returns it as it is
// when it is open already. o.kind is "pop" (the default), "cover", "whole",
// "pill", "float" or "confirm"; o.origin is what opened it; o.parent is what a cover
// covers; o.keep lists the corners a whole-screen layer leaves showing, by
// their frame names; o.onClose runs when it closes.
function openLayer(shell, o) {
  if (shell.layer && layers.includes(shell.layer)) return shell.layer;
  const kind = o.kind || "pop";
  const layer = {
    name: shell.name, shell, node: shell.node, kind, origin: o.origin || null,
    parent: o.parent || null, keep: o.keep || [], modal: kind === "confirm",
    torn: torn.has(shell.name), onClose: o.onClose || null,
  };
  // One pop at a time: a new pop, or a pill's overlay over the corners the
  // pops grow from, closes every other pop that was not ripped out, unless
  // it holds the new one's origin.
  if (kind === "pop" || kind === "pill") {
    for (const l of [...layers].reverse()) {
      if (l.kind === "pop" && !l.torn && !(layer.origin && l.node.contains(layer.origin))) closeLayer(l, { keepFocus: true });
    }
  }
  const node = shell.node;
  node.dataset.kind = kind;
  node.classList.toggle("torn", layer.torn);
  if (layer.torn && shell.rip) shell.rip.remove();
  if (kind === "cover" && layer.parent) {
    layer.parent.classList.add("covered");
    layer.parent.append(node);
  } else {
    frame.layers.append(node);
  }
  node.hidden = false;
  shell.layer = layer;
  layers.push(layer);
  expanded(layer, true);
  settle();
  focusInto(node);
  grow(node, layer.origin);
  return layer;
}

// closeLayer closes a layer, closing every layer above it first, one at a
// time, the top one first. o.quiet closes it with no motion; o.keepFocus
// leaves the focus where the person put it.
function closeLayer(layer, o) {
  o = o || {};
  const i = layers.indexOf(layer);
  if (i < 0) return;
  while (layers.length - 1 > i) closeLayer(layers[layers.length - 1], { quiet: o.quiet, keepFocus: true });
  layers.pop();
  const node = layer.node;
  if (!o.quiet) ghost(node, layer.origin);
  node.hidden = true;
  node.remove();
  if (layer.kind === "cover" && layer.parent) layer.parent.classList.remove("covered");
  layer.shell.layer = null;
  expanded(layer, false);
  settle();
  if (!o.keepFocus) {
    if (shown(layer.origin)) layer.origin.focus({ preventScroll: true });
    else if (layers.length) focusInto(layers[layers.length - 1].node);
    else if (shown(frame.contents)) frame.contents.focus({ preventScroll: true });
  }
  if (layer.onClose) layer.onClose();
}

// closeTop closes the top layer, and reports whether there was one.
function closeTop() {
  if (!layers.length) return false;
  closeLayer(layers[layers.length - 1]);
  return true;
}

// ripOut lifts a layer out to float: there is no way back in (R7).
function ripOut(layer) {
  layer.torn = true;
  torn.add(layer.name);
  layer.node.classList.add("torn");
  const had = layer.shell.rip && layer.shell.rip.contains(document.activeElement);
  if (layer.shell.rip) layer.shell.rip.remove();
  if (had) layer.shell.x.focus({ preventScroll: true });
  say("Ripped out. It stays open while you work; close it with its close button or Escape.");
}

// expandingKinds are the layers their origin opens: a pop, a cover, a
// whole-screen layer or a pill's overlay. A confirm is a question about
// something else, so its origin is not marked as open while it asks.
const expandingKinds = new Set(["pop", "cover", "whole", "pill"]);

// expanded marks the control that opened a layer as open or closed.
function expanded(layer, on) {
  const origin = layer.origin;
  if (!expandingKinds.has(layer.kind)) return;
  if (origin && origin.hasAttribute && origin.hasAttribute("aria-expanded")) setAttr(origin, "aria-expanded", on ? "true" : "false");
}

// settle makes what lies under the top layers out of reach: under a confirm,
// everything else; under a whole-screen layer, the board, the layers beneath
// it and every corner it does not keep (R9, R10); under a pill's overlay,
// every corner, which it covers (R13). The scrim lies just under the top
// confirm.
function settle() {
  let modal = -1;
  let whole = -1;
  let pill = false;
  layers.forEach((l, i) => { if (l.modal) modal = i; if (l.kind === "whole") whole = i; if (l.kind === "pill") pill = true; });
  const under = Math.max(modal, whole);
  layers.forEach((l, i) => { l.node.toggleAttribute("inert", i < under); });
  frame.board.toggleAttribute("inert", under >= 0);
  const keep = new Set();
  if (modal < 0) layers.forEach((l) => { if (l.kind === "whole") l.keep.forEach((k) => keep.add(k)); });
  for (const c of frame.app.querySelectorAll("[data-corner] > [data-frame]")) {
    // Under a confirm the corners stay in sight, dimmed by its scrim, and
    // out of reach; a whole-screen layer hides all but what it keeps (R10);
    // a pill's overlay covers them all, a confirm over it included (R13).
    const hidden = pill || (modal < 0 && whole >= 0 && !keep.has(c.dataset.frame));
    c.toggleAttribute("inert", modal >= 0 || hidden);
    c.classList.toggle("covered", hidden);
  }
  const scrim = frame.scrim;
  if (modal >= 0) {
    frame.layers.insertBefore(scrim, layers[modal].node);
    scrim.hidden = false;
  } else {
    scrim.hidden = true;
  }
}

// confirmShell is the one confirm, built once: a two-line question, Cancel
// first and focused, the main action last, both in its foot (R6, R9, R12).
let confirmShell = null;

function confirmLayer() {
  if (confirmShell) return confirmShell;
  const s = { name: "confirm", layer: null };
  s.icon = el("div", { class: "confirm-icon", "aria-hidden": "true" });
  s.title = el("h2", { class: "confirm-title", id: "dash-confirm-title" });
  s.line = el("p", { class: "confirm-line", id: "dash-confirm-line" });
  s.cancel = button({ class: "btn", "data-act": "cancel", "data-default": "" }, "Cancel");
  s.go = button({ class: "btn primary", "data-act": "go" });
  s.foot = el("div", { class: "layer-foot" }, s.cancel, s.go);
  s.node = el("section", {
    class: "layer confirm", "data-layer": "confirm", role: "alertdialog", "aria-modal": "true",
    "aria-labelledby": "dash-confirm-title", "aria-describedby": "dash-confirm-line",
  }, s.icon, s.title, s.line, s.foot);
  s.cancel.addEventListener("click", () => { if (s.layer) closeLayer(s.layer); });
  s.go.addEventListener("click", () => {
    const l = s.layer;
    if (!l) return;
    const then = s.onGo;
    closeLayer(l, { keepFocus: true });
    if (then) then();
  });
  confirmShell = s;
  return s;
}

// askConfirm asks before a change: o.title and o.line are its two lines,
// o.go names the main action, o.icon its picture, o.origin what asked, and
// o.onGo runs only once the person confirms.
function askConfirm(o) {
  const s = confirmLayer();
  setText(s.title, o.title);
  setText(s.line, o.line);
  setText(s.go, o.go);
  s.icon.replaceChildren(icon(o.icon || "swap"));
  s.onGo = o.onGo;
  return openLayer(s, { kind: "confirm", origin: o.origin });
}

starters.push(() => {
  // A press elsewhere closes the pops it is outside of, unless they were
  // ripped out; it never closes a cover, a whole-screen layer or a confirm.
  document.addEventListener("pointerdown", (e) => {
    const t = e.target;
    page.pressing = t && t.closest ? t.closest("button, a, [tabindex]") : null;
    if (layers.some((l) => l.modal)) return;
    for (const l of [...layers].reverse()) {
      if (!layers.includes(l) || l.kind !== "pop" || l.torn) continue;
      if (l.node.contains(t) || (l.origin && l.origin.contains(t))) continue;
      if (layers.slice(layers.indexOf(l) + 1).some((u) => u.node.contains(t))) continue;
      closeLayer(l, { keepFocus: true });
    }
  }, true);
  const release = () => { page.pressing = null; };
  document.addEventListener("pointerup", release, true);
  document.addEventListener("pointercancel", release, true);
  frame.scrim.addEventListener("click", () => {
    const top = layers[layers.length - 1];
    if (top && top.modal) closeLayer(top);
  });
});
