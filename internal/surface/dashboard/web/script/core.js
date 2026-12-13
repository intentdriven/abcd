"use strict";
// abcd's dashboard: the board's one script (spc-2610040741034208).
//
// It is served as /dashboard.js, joined from the parts under web/script in
// the order page.go lists them, each under a comment naming its part. This
// part holds what every other part uses: the page's state, the helpers that
// build elements, the live region and the keyed redraw.
//
// The script builds every element itself and sets words as text nodes; it
// never turns a string into markup (D21). It finds the board's own elements
// once, by their data-frame names, and holds them by reference, so an id in
// a record's or a chapter's prose can never meet one of the board's.

// SVG_NS is the name of SVG's namespace, which createElementNS needs; it is
// a name, and nothing is loaded from it.
const SVG_NS = "http://www.w3.org/2000/svg";

// page is the state the page keeps, and only on this device: nothing here is
// sent to the server (D18), and nothing but the theme is kept in a store.
// Every load starts as the product thinker with the view button hidden
// (decision 85).
const page = {
  view: "pt",
  viewShown: false,
  // theme is "light" or "dark" once the person chose one that differs from
  // the device's setting, and "" while the page follows the device.
  theme: "",
  // pressing is the control under a pointer that is down: a redraw never
  // replaces it (decision 50).
  pressing: null,
};

// frame holds the board's own elements, found once at the start.
const frame = {};

// starters run once, in order, when the page starts: each part that needs
// to set something up at the start adds its function here.
const starters = [];

// redrawers run on every redraw of the frame, in order.
const redrawers = [];

// el makes an element: props sets its attributes ("text" adds its words as a
// text node, "on" its listeners, "class" its classes), and each kid is an
// element or words.
function el(tag, props, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (v === null || v === undefined || v === false) continue;
    if (k === "class") n.className = v;
    else if (k === "text") n.append(document.createTextNode(String(v)));
    else if (k === "on") for (const [type, fn] of Object.entries(v)) n.addEventListener(type, fn);
    else if (/^(on|style$)/i.test(k)) throw new Error("el sets no " + k + " attribute; a listener or the stylesheet does");
    else n.setAttribute(k, v === true ? "" : String(v));
  }
  for (const kid of kids) {
    if (kid === null || kid === undefined || kid === false) continue;
    n.append(typeof kid === "string" ? document.createTextNode(kid) : kid);
  }
  return n;
}

// button makes a button of type button, so no press ever submits a form.
function button(props, ...kids) {
  return el("button", Object.assign({ type: "button" }, props), ...kids);
}

// icon is one of the page's inline symbols, hidden from screen readers: the
// control it sits in carries the words.
function icon(name) {
  const svg = document.createElementNS(SVG_NS, "svg");
  svg.setAttribute("class", "i");
  svg.setAttribute("aria-hidden", "true");
  svg.setAttribute("focusable", "false");
  const use = document.createElementNS(SVG_NS, "use");
  use.setAttribute("href", "#dash-i-" + name);
  svg.append(use);
  return svg;
}

// setText changes a node's words only when they changed, keeping the node.
function setText(node, words) {
  const w = String(words);
  if (node.textContent !== w) node.textContent = w;
}

// setAttr changes an attribute only when it changed.
function setAttr(node, name, value) {
  const v = String(value);
  if (node.getAttribute(name) !== v) node.setAttribute(name, v);
}

// say announces words to screen readers through the page's polite live
// region. Emptying it first makes a repeated announcement heard again.
function say(words) {
  const region = frame.announce;
  if (!region) return;
  region.textContent = "";
  setTimeout(() => { region.textContent = String(words); }, 30);
}

// reduced reports the system's reduced-motion setting, read at each motion
// rather than once, so a change takes effect at once.
function reduced() {
  return !!(window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches);
}

// shown reports whether a person can see and reach a node: connected, and
// nothing above it hidden or inert.
function shown(node) {
  if (!node || !node.isConnected) return false;
  for (let n = node; n && n.nodeType === 1; n = n.parentNode) {
    if (n.hidden || n.hasAttribute("inert")) return false;
  }
  return true;
}

// keyed redraws parent's children from rows, keyed by key(row): a child whose
// key is still there is kept and updated in place, a new key is made, a key
// gone is removed, and the order is the rows'. What a person is pressing is
// never replaced, only updated.
function keyed(parent, rows, key, make, update) {
  const have = new Map();
  for (const c of parent.children) if (c.dataset.key !== undefined) have.set(c.dataset.key, c);
  let at = 0;
  for (const row of rows) {
    const k = String(key(row));
    let n = have.get(k);
    if (n) have.delete(k);
    else {
      n = make(row);
      n.dataset.key = k;
    }
    if (update) update(n, row);
    const here = parent.children[at] || null;
    if (here !== n) parent.insertBefore(n, here);
    at++;
  }
  for (const n of have.values()) n.remove();
}

// focusInto moves the focus into a container: to the control marked as its
// default, or its first control but a way out, or its way out.
function focusInto(box) {
  const all = focusables(box);
  const pick = all.find((c) => c.hasAttribute("data-default")) || all.find((c) => !c.classList.contains("x")) || all[0];
  if (pick) pick.focus({ preventScroll: true });
}

// focusables lists the controls in box a person can reach, in order.
function focusables(box) {
  return [...box.querySelectorAll("button, a[href], input, textarea, select, [tabindex]")]
    .filter((c) => shown(c) && !c.disabled && c.tabIndex >= 0);
}
