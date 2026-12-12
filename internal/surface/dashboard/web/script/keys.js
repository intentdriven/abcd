// Part keys: the board's keys. Escape closes the top layer (R3). Tab stays
// inside a confirm (R9). Alt+Shift+D opens or closes Contents. Control-C then
// Control-T asks to take the technical facilitator's view, and Control-C then
// Control-P the product thinker's, each within a second and a half; Control-C
// alone still copies, and a lone Control-T or Control-P stays the browser's.

// CHORD_MS is how long after Control-C its second key counts.
const CHORD_MS = 1500;

let chordAt = -Infinity;

function plainCtrl(e) {
  return e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey;
}

// trapTab keeps the focus inside the top layer while it is a confirm.
function trapTab(e) {
  const top = layers[layers.length - 1];
  if (!top || !top.modal) return;
  const all = focusables(top.node);
  if (!all.length) return;
  const first = all[0];
  const last = all[all.length - 1];
  const at = document.activeElement;
  if (!top.node.contains(at)) {
    e.preventDefault();
    first.focus({ preventScroll: true });
  } else if (e.shiftKey && at === first) {
    e.preventDefault();
    last.focus({ preventScroll: true });
  } else if (!e.shiftKey && at === last) {
    e.preventDefault();
    first.focus({ preventScroll: true });
  }
}

function onKey(e) {
  if (e.isComposing) return;
  if (e.key === "Escape") {
    if (closeTop()) e.preventDefault();
    return;
  }
  if (e.key === "Tab") {
    trapTab(e);
    return;
  }
  const modal = layers.some((l) => l.modal);
  if (e.altKey && e.shiftKey && !e.ctrlKey && !e.metaKey && e.code === "KeyD") {
    if (modal) return;
    e.preventDefault();
    toggleContents();
    return;
  }
  if (plainCtrl(e) && e.code === "KeyC") {
    chordAt = Date.now();
    return;
  }
  if (plainCtrl(e) && (e.code === "KeyT" || e.code === "KeyP")) {
    const fresh = Date.now() - chordAt < CHORD_MS;
    chordAt = -Infinity;
    if (!fresh || modal) return;
    e.preventDefault();
    askView(e.code === "KeyT" ? "tf" : "pt", frame.view);
  }
}

starters.push(() => {
  document.addEventListener("keydown", onKey);
});
