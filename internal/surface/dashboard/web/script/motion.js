// Part motion (D28): every layer grows out of what opened it and shrinks
// back into it. A layer that opens inside its origin's space is revealed by
// a clip that starts at the origin's box; one that opens beside its origin
// moves and scales out of it. Closing changes the state at once and leaves a
// ghost, a copy with no ids and no data, that shrinks back into the origin
// and is removed. Each motion ends within 480 ms; under the system's
// reduced-motion setting nothing moves and no ghost is left. The motions
// carry no state, so dropping them changes nothing else.

// MOTION holds the durations and curves, from the page standard's motion
// tokens: open in 280 ms, close in 200, both well inside the 480 ms bound.
const MOTION = {
  open: 280,
  close: 200,
  easeOpen: "cubic-bezier(.2,.8,.2,1)",
  easeClose: "cubic-bezier(.4,0,.2,1)",
};

// boxOf is an element's box on the screen, or null for one that is not
// there or has no size.
function boxOf(node) {
  if (!node || !node.isConnected || !node.getBoundingClientRect) return null;
  const r = node.getBoundingClientRect();
  return r.width || r.height ? r : null;
}

// within reports whether box o lies inside box b, give or take two pixels.
function within(o, b) {
  return o.left >= b.left - 2 && o.top >= b.top - 2 && o.right <= b.right + 2 && o.bottom <= b.bottom + 2;
}

function px(n) { return n.toFixed(1) + "px"; }

// clipFrom is the clip that shows only box o of an element whose box is b.
function clipFrom(o, b) {
  return "inset(" + px(o.top - b.top) + " " + px(b.right - o.right) + " " + px(b.bottom - o.bottom) + " " + px(o.left - b.left) + " round 12px)";
}

// scaleFrom is the transform that puts an element whose box is b on box o.
function scaleFrom(o, b) {
  const sx = Math.max(0.05, o.width / b.width);
  const sy = Math.max(0.05, o.height / b.height);
  return "translate(" + px(o.left - b.left) + ", " + px(o.top - b.top) + ") scale(" + sx.toFixed(3) + ", " + sy.toFixed(3) + ")";
}

// grow opens node out of origin. The node is already in its place.
function grow(node, origin) {
  if (reduced() || !node.animate) return null;
  const o = boxOf(origin);
  const b = boxOf(node);
  if (!o || !b) return null;
  const opts = { duration: MOTION.open, easing: MOTION.easeOpen };
  if (within(o, b)) return node.animate([{ clipPath: clipFrom(o, b) }, { clipPath: "inset(0px round 0px)" }], opts);
  return node.animate([
    { transformOrigin: "0 0", transform: scaleFrom(o, b), opacity: 0.4 },
    { transformOrigin: "0 0", transform: "none", opacity: 1 },
  ], opts);
}

// ghostAttrs are the attributes a ghost never carries: no id, no data, no
// name a person or a screen reader could reach.
function isGhostAttr(name) {
  return name === "id" || name === "for" || name === "role" || name === "tabindex" || name === "name" ||
    name.startsWith("data-") || name.startsWith("aria-");
}

// ghost leaves a copy of node where it is, before node closes, and shrinks
// the copy back into origin; the copy is removed when it has finished, and
// in any case soon after. It does nothing under reduced motion.
function ghost(node, origin) {
  if (reduced() || !node.animate || !frame.layers) return null;
  const b = boxOf(node);
  if (!b) return null;
  const host = frame.layers;
  const hb = host.getBoundingClientRect();
  const g = node.cloneNode(true);
  for (const n of [g, ...g.querySelectorAll("*")]) {
    for (const a of [...n.attributes]) if (isGhostAttr(a.name)) n.removeAttribute(a.name);
  }
  g.classList.add("ghost");
  g.removeAttribute("hidden");
  g.setAttribute("aria-hidden", "true");
  g.setAttribute("inert", "");
  g.style.position = "absolute";
  g.style.margin = "0";
  g.style.left = px(b.left - hb.left);
  g.style.top = px(b.top - hb.top);
  g.style.width = px(b.width);
  g.style.height = px(b.height);
  host.append(g);
  const o = boxOf(origin);
  const gb = boxOf(g) || b;
  const opts = { duration: MOTION.close, easing: MOTION.easeClose };
  let a;
  if (o && within(o, gb)) a = g.animate([{ clipPath: "inset(0px round 0px)" }, { clipPath: clipFrom(o, gb) }], opts);
  else if (o) a = g.animate([{ transformOrigin: "0 0", transform: "none", opacity: 1 }, { transformOrigin: "0 0", transform: scaleFrom(o, gb), opacity: 0.3 }], opts);
  else a = g.animate([{ opacity: 1 }, { opacity: 0 }], opts);
  const drop = () => g.remove();
  a.onfinish = drop;
  setTimeout(drop, MOTION.close + 200);
  return g;
}
