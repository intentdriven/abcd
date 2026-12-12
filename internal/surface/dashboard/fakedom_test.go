package dashboard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The board's script, run for real: node loads a small DOM built from the
// embedded page, then the embedded /dashboard.js as the browser receives it,
// then a test's own lines, which drive the page the way a person would and
// print what they found as one line of JSON. As the brief session's page
// tests do (internal/surface/session/web), a machine without node skips
// these tests; the required lanes and the audit have it.
//
// The DOM is just big enough for the frame: elements and text, attributes,
// classes, data attributes, a selector engine for simple compound selectors
// with descendant and child combinators, events that capture and bubble,
// focus, cloning, and a box for every element so the motion has something
// to measure. Every way a page can talk to a server is a spy that records
// the call; storage is a spy too.

const fakeDOM = `
const out = {};
const calls = [];          // every way the page could reach a server, or keep a value
const animations = [];     // every motion the page started
const media = {};          // the media queries that match
let clock = 1000000;       // Date.now, moved by the test
Date.now = () => clock;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

class FEvent {
  constructor(type, init = {}) {
    Object.assign(this, { key: "", code: "", ctrlKey: false, metaKey: false, altKey: false, shiftKey: false, button: 0, isComposing: false }, init);
    this.type = type; this.bubbles = init.bubbles !== false; this.defaultPrevented = false; this.stopped = false;
    this.target = null; this.currentTarget = null;
  }
  preventDefault() { this.defaultPrevented = true; }
  stopPropagation() { this.stopped = true; }
  stopImmediatePropagation() { this.stopped = true; }
}
class FTarget {
  constructor() { this.listeners = []; }
  addEventListener(type, fn, opts) { const capture = opts === true || !!(opts && opts.capture); this.listeners.push({ type, fn, capture }); }
  removeEventListener(type, fn, opts) { const capture = opts === true || !!(opts && opts.capture); this.listeners = this.listeners.filter((l) => !(l.type === type && l.fn === fn && l.capture === capture)); }
  fire(ev, capture) {
    ev.currentTarget = this;
    for (const l of this.listeners.slice()) {
      if (l.type !== ev.type || l.capture !== capture) continue;
      if (typeof l.fn === "function") l.fn.call(this, ev); else l.fn.handleEvent(ev);
    }
  }
  dispatchEvent(ev) {
    ev.target = this;
    const path = [];
    for (let n = this; n; n = n === document.documentElement ? null : n.parentNode) path.push(n);
    if (path[path.length - 1] === document.documentElement) path.push(document);
    if (path[path.length - 1] === document) path.push(window);
    for (let i = path.length - 1; i > 0 && !ev.stopped; i--) path[i].fire(ev, true);
    if (!ev.stopped) { this.fire(ev, true); this.fire(ev, false); }
    if (ev.bubbles) for (let i = 1; i < path.length && !ev.stopped; i++) path[i].fire(ev, false);
    return !ev.defaultPrevented;
  }
}
class FNode extends FTarget {
  constructor() { super(); this.parentNode = null; this.childNodes = []; }
  get parentElement() { return this.parentNode && this.parentNode.nodeType === 1 ? this.parentNode : null; }
  get firstChild() { return this.childNodes[0] || null; }
  get lastChild() { return this.childNodes[this.childNodes.length - 1] || null; }
  get nextSibling() { const p = this.parentNode; return p ? p.childNodes[p.childNodes.indexOf(this) + 1] || null : null; }
  get previousSibling() { const p = this.parentNode; return p ? p.childNodes[p.childNodes.indexOf(this) - 1] || null : null; }
  contains(n) { for (let x = n; x; x = x.parentNode) if (x === this) return true; return false; }
  get isConnected() { for (let x = this; x; x = x.parentNode) if (x === document.documentElement) return true; return false; }
  remove() { detach(this); }
}
class FText extends FNode {
  constructor(t) { super(); this.nodeType = 3; this.data = String(t); }
  get textContent() { return this.data; }
  set textContent(v) { this.data = String(v); }
  get nodeValue() { return this.data; }
  set nodeValue(v) { this.data = String(v); }
  cloneNode() { return new FText(this.data); }
}
function detach(n) {
  const p = n.parentNode;
  if (!p) return;
  if (n.contains(document.activeElement)) document.activeElement = document.body;
  p.childNodes.splice(p.childNodes.indexOf(n), 1);
  n.parentNode = null;
}
function dataName(k) { return "data-" + String(k).replace(/[A-Z]/g, (c) => "-" + c.toLowerCase()); }
let defaultBox = { left: 100, top: 100, width: 200, height: 48 };
const SVG_NS_URI = "http://www.w3.org/2000/svg";
class FElement extends FNode {
  constructor(tag, ns) {
    super();
    this.nodeType = 1;
    this.namespaceURI = ns || "http://www.w3.org/1999/xhtml";
    this.localName = String(tag).toLowerCase();
    this.tagName = ns ? this.localName : this.localName.toUpperCase();
    this.attrs = new Map();
    this.box = null;
    this.scrollTop = 0; this.scrollLeft = 0;
    const self = this;
    const styles = {};
    this.style = new Proxy(styles, {
      get: (o, k) => k === "setProperty" ? (a, b) => { o[a] = String(b); } : k === "removeProperty" ? (a) => { delete o[a]; } : k === "getPropertyValue" ? (a) => o[a] || "" : (o[k] === undefined ? "" : o[k]),
      set: (o, k, v) => { o[k] = String(v); return true; },
    });
    this.classList = {
      contains: (c) => self.className.split(/\s+/).includes(c),
      add: (...cs) => { for (const c of cs) if (!self.classList.contains(c)) self.className = (self.className + " " + c).trim(); },
      remove: (...cs) => { self.className = self.className.split(/\s+/).filter((x) => x && !cs.includes(x)).join(" "); },
      toggle: (c, on) => { if (on === undefined) on = !self.classList.contains(c); if (on) self.classList.add(c); else self.classList.remove(c); return on; },
    };
    this.dataset = new Proxy({}, {
      get: (_, k) => { const v = self.getAttribute(dataName(k)); return v === null ? undefined : v; },
      set: (_, k, v) => { self.setAttribute(dataName(k), String(v)); return true; },
      deleteProperty: (_, k) => { self.removeAttribute(dataName(k)); return true; },
      has: (_, k) => self.hasAttribute(dataName(k)),
    });
  }
  get className() { return this.getAttribute("class") || ""; }
  set className(v) { this.setAttribute("class", v); }
  get id() { return this.getAttribute("id") || ""; }
  set id(v) { this.setAttribute("id", v); }
  get title() { return this.getAttribute("title") || ""; }
  set title(v) { this.setAttribute("title", v); }
  get type() { return this.getAttribute("type") || ""; }
  set type(v) { this.setAttribute("type", v); }
  // hidden is an HTML element's property alone: on an SVG element, as in a
  // browser, it is a plain property that leaves the attribute alone.
  get hidden() { return this.namespaceURI === SVG_NS_URI ? this.svgHidden : this.attrs.has("hidden"); }
  set hidden(v) { if (this.namespaceURI === SVG_NS_URI) { this.svgHidden = v; return; } if (v) this.attrs.set("hidden", ""); else this.attrs.delete("hidden"); }
  get inert() { return this.attrs.has("inert"); }
  set inert(v) { if (v) this.attrs.set("inert", ""); else this.attrs.delete("inert"); }
  get disabled() { return this.attrs.has("disabled"); }
  set disabled(v) { if (v) this.attrs.set("disabled", ""); else this.attrs.delete("disabled"); }
  get tabIndex() { const v = this.getAttribute("tabindex"); return v === null ? (/^(BUTTON|A|INPUT|TEXTAREA|SELECT)$/.test(this.tagName) ? 0 : -1) : Number(v); }
  set tabIndex(v) { this.setAttribute("tabindex", String(v)); }
  get attributes() { return [...this.attrs].map(([name, value]) => ({ name, value })); }
  setAttribute(k, v) { this.attrs.set(String(k), String(v)); }
  getAttribute(k) { return this.attrs.has(k) ? this.attrs.get(k) : null; }
  removeAttribute(k) { this.attrs.delete(k); }
  hasAttribute(k) { return this.attrs.has(k); }
  toggleAttribute(k, on) { if (on === undefined) on = !this.attrs.has(k); if (on) this.attrs.set(k, ""); else this.attrs.delete(k); return on; }
  append(...ns) { for (const n of ns) this.insertBefore(typeof n === "string" ? new FText(n) : n, null); }
  prepend(...ns) { const first = this.firstChild; for (const n of ns) this.insertBefore(typeof n === "string" ? new FText(n) : n, first); }
  appendChild(n) { return this.insertBefore(n, null); }
  insertBefore(n, ref) {
    if (n === ref) return n;
    detach(n);
    n.parentNode = this;
    const i = ref ? this.childNodes.indexOf(ref) : -1;
    if (i < 0) this.childNodes.push(n); else this.childNodes.splice(i, 0, n);
    return n;
  }
  removeChild(n) { detach(n); return n; }
  replaceChildren(...ns) { while (this.childNodes.length) detach(this.childNodes[0]); this.append(...ns); }
  get children() { return this.childNodes.filter((c) => c.nodeType === 1); }
  get childElementCount() { return this.children.length; }
  get firstElementChild() { return this.children[0] || null; }
  get lastElementChild() { const c = this.children; return c[c.length - 1] || null; }
  get nextElementSibling() { const p = this.parentNode; if (!p) return null; const c = p.children; return c[c.indexOf(this) + 1] || null; }
  get previousElementSibling() { const p = this.parentNode; if (!p) return null; const c = p.children; return c[c.indexOf(this) - 1] || null; }
  get textContent() { return this.childNodes.map((c) => c.textContent).join(""); }
  set textContent(v) { while (this.childNodes.length) detach(this.childNodes[0]); if (v !== "" && v !== null && v !== undefined) this.append(String(v)); }
  matches(sel) { return matchesList(this, sel); }
  closest(sel) { for (let n = this; n && n.nodeType === 1; n = n.parentNode) if (n.matches(sel)) return n; return null; }
  querySelectorAll(sel) { const out = []; const walk = (n) => { for (const c of n.children) { if (c.matches(sel)) out.push(c); walk(c); } }; walk(this); return out; }
  querySelector(sel) { return this.querySelectorAll(sel)[0] || null; }
  getElementsByTagName(t) { return this.querySelectorAll(t); }
  click() { if (this.disabled) return; this.dispatchEvent(new FEvent("click", { bubbles: true })); }
  focus() { if (visible(this) && (this.tabIndex >= 0 || this.hasAttribute("tabindex"))) { const was = document.activeElement; if (was === this) return; document.activeElement = this; if (was && was.dispatchEvent) was.dispatchEvent(new FEvent("focusout", { bubbles: true })); this.dispatchEvent(new FEvent("focusin", { bubbles: true })); } }
  blur() { if (document.activeElement === this) document.activeElement = document.body; }
  getBoundingClientRect() { const b = this.box || defaultBox; return { left: b.left, top: b.top, width: b.width, height: b.height, right: b.left + b.width, bottom: b.top + b.height, x: b.left, y: b.top }; }
  get offsetWidth() { return this.getBoundingClientRect().width; }
  get offsetHeight() { return this.getBoundingClientRect().height; }
  get clientWidth() { return this.getBoundingClientRect().width; }
  get clientHeight() { return this.getBoundingClientRect().height; }
  get scrollWidth() { return this.clientWidth; }
  get scrollHeight() { return this.clientHeight; }
  scrollIntoView() {}
  scrollTo() {}
  animate(frames, opts) {
    const a = { el: this, frames, opts: typeof opts === "number" ? { duration: opts } : opts || {}, onfinish: null, playState: "running", cancel() { this.playState = "idle"; } };
    a.finished = new Promise((res) => setTimeout(() => { a.playState = "finished"; if (a.onfinish) a.onfinish(); res(a); }, 1));
    animations.push(a);
    return a;
  }
  getAnimations() { return []; }
  cloneNode(deep) {
    const c = new FElement(this.localName, this.namespaceURI === "http://www.w3.org/1999/xhtml" ? null : this.namespaceURI);
    for (const [k, v] of this.attrs) c.attrs.set(k, v);
    if (deep) for (const k of this.childNodes) c.appendChild(k.cloneNode(true));
    return c;
  }
}
// The selector engine: a list of complex selectors, each compounds joined by
// a descendant space or a child >; a compound is a tag, ids, classes and
// attribute tests.
function parseCompound(s) {
  const c = { tag: null, ids: [], classes: [], attrs: [] };
  const re = /^(\*|[a-zA-Z][\w-]*)|#([\w-]+)|\.([\w-]+)|\[\s*([\w:-]+)\s*(?:([~^$*|]?=)\s*(?:"([^"]*)"|'([^']*)'|([^\]\s]+)))?\s*\]/g;
  let m, at = 0;
  while ((m = re.exec(s)) !== null) {
    if (m.index !== at) throw new Error("selector not understood: " + s);
    at = re.lastIndex;
    if (m[1]) c.tag = m[1] === "*" ? null : m[1].toLowerCase();
    else if (m[2]) c.ids.push(m[2]);
    else if (m[3]) c.classes.push(m[3]);
    else c.attrs.push({ name: m[4], op: m[5] || "", value: m[6] !== undefined ? m[6] : m[7] !== undefined ? m[7] : m[8] });
    if (m[0] === "") break;
  }
  if (at !== s.length) throw new Error("selector not understood: " + s);
  return c;
}
function matchCompound(el, c) {
  if (!el || el.nodeType !== 1) return false;
  if (c.tag && el.localName !== c.tag) return false;
  for (const id of c.ids) if (el.id !== id) return false;
  for (const k of c.classes) if (!el.classList.contains(k)) return false;
  for (const a of c.attrs) {
    const v = el.getAttribute(a.name);
    if (v === null) return false;
    if (a.op === "=" && v !== a.value) return false;
    if (a.op === "^=" && !v.startsWith(a.value)) return false;
    if (a.op === "~=" && !v.split(/\s+/).includes(a.value)) return false;
  }
  return true;
}
const selCache = new Map();
function parseComplex(s) {
  if (selCache.has(s)) return selCache.get(s);
  const parts = s.trim().replace(/\s*>\s*/g, " > ").split(/\s+/);
  const seq = [];
  let comb = " ";
  for (const p of parts) { if (p === ">") { comb = ">"; continue; } seq.push({ comb, c: parseCompound(p) }); comb = " "; }
  selCache.set(s, seq);
  return seq;
}
function matchComplex(el, seq, i) {
  if (!matchCompound(el, seq[i].c)) return false;
  if (i === 0) return true;
  if (seq[i].comb === ">") return matchComplex(el.parentNode, seq, i - 1);
  for (let p = el.parentNode; p && p.nodeType === 1; p = p.parentNode) if (matchComplex(p, seq, i - 1)) return true;
  return false;
}
function matchesList(el, sel) {
  for (const s of sel.split(",")) { const seq = parseComplex(s); if (matchComplex(el, seq, seq.length - 1)) return true; }
  return false;
}
// visible says whether a person could see and reach an element: connected, and
// no ancestor hidden or inert.
function visible(n) {
  if (!n || !n.isConnected) return false;
  for (let x = n; x && x.nodeType === 1; x = x.parentNode) if (x.attrs.has("hidden") || x.inert) return false;
  return true;
}
// The page's markup, parsed. The page is abcd's own and well formed: this
// reads its tags, attributes, text and comments, and nothing more.
const VOID = new Set(["meta", "link", "br", "img", "input", "hr", "source", "area", "col", "wbr"]);
function decode(t) { return t.replace(/&(amp|lt|gt|quot|#39|#(\d+));/g, (m, n, d) => d ? String.fromCodePoint(+d) : { amp: "&", lt: "<", gt: ">", quot: '"', "#39": "'" }[n]); }
function parsePage(src) {
  const root = new FElement("#root");
  let cur = root, svg = 0;
  const re = /<!--[\s\S]*?-->|<!doctype[^>]*>|<\/([a-zA-Z][\w-]*)\s*>|<([a-zA-Z][\w-]*)((?:\s+[\w:-]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?)*)\s*(\/?)>|([^<]+)/gi;
  let m;
  while ((m = re.exec(src)) !== null) {
    if (m[1]) {
      const tag = m[1].toLowerCase();
      if (tag === "svg") svg--;
      for (let n = cur; n !== root; n = n.parentNode) if (n.localName === tag) { cur = n.parentNode; break; }
    } else if (m[2]) {
      const tag = m[2].toLowerCase();
      if (tag === "svg") svg++;
      const el = new FElement(tag, svg > 0 ? "http://www.w3.org/2000/svg" : null);
      const ar = /([\w:-]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g;
      let a;
      while ((a = ar.exec(m[3])) !== null) el.setAttribute(a[1], decode(a[2] !== undefined ? a[2] : a[3] !== undefined ? a[3] : a[4] !== undefined ? a[4] : ""));
      cur.appendChild(el);
      if (m[4] === "/" || VOID.has(tag)) { if (tag === "svg") svg--; continue; }
      cur = el;
    } else if (m[5]) {
      if (m[5].trim() || cur.localName !== "#root") cur.appendChild(new FText(decode(m[5])));
    }
  }
  return root.children.find((c) => c.localName === "html");
}
const PAGE = __PAGE__;
const html = parsePage(PAGE);
const winListeners = new FTarget();
let width = 1440, height = 900;
globalThis.document = Object.assign(new FTarget(), {
  documentElement: html,
  head: html.querySelector("head"),
  body: html.querySelector("body"),
  readyState: "complete",
  get title() { const t = html.querySelector("title"); return t ? t.textContent : ""; },
  set title(v) { const t = html.querySelector("title"); if (t) t.textContent = v; calls.push(["title", String(v)]); },
  createElement: (t) => new FElement(t),
  createElementNS: (ns, t) => new FElement(t, ns),
  createTextNode: (t) => new FText(t),
  getElementById: (id) => html.querySelector("#" + id),
  querySelector: (s) => html.querySelector(s),
  querySelectorAll: (s) => html.querySelectorAll(s),
  set cookie(v) { calls.push(["cookie", String(v)]); },
  get cookie() { return ""; },
});
document.activeElement = document.body;
const winObj = Object.assign(winListeners, {
  get innerWidth() { return width; }, get innerHeight() { return height; },
  matchMedia: (q) => ({ matches: !!media[q], media: q, addEventListener() {}, removeEventListener() {}, addListener() {}, removeListener() {} }),
  requestAnimationFrame: (f) => setTimeout(() => f(clock), 0),
  cancelAnimationFrame: (h) => clearTimeout(h),
  getComputedStyle: () => ({ getPropertyValue: () => "" }),
  scrollTo() {},
});
const spy = (name) => function (...a) { calls.push([name, ...a.map((x) => typeof x === "string" ? x : typeof x)]); if (new.target) return this; return new Promise(() => {}); };
const storage = (name, seed) => ({
  getItem: (k) => { calls.push([name + ".getItem", k]); return Object.prototype.hasOwnProperty.call(seed, k) ? seed[k] : null; },
  setItem: (k, v) => { calls.push([name + ".setItem", k, String(v)]); },
  removeItem: (k) => { calls.push([name + ".removeItem", k]); },
  clear: () => { calls.push([name + ".clear"]); },
  key: () => null, get length() { return 0; },
});
const storedSeed = {};
for (const [k, v] of Object.entries({
  window: winObj,
  fetch: spy("fetch"),
  XMLHttpRequest: function () { return { open: spy("xhr.open"), send: spy("xhr.send"), setRequestHeader() {} }; },
  EventSource: spy("EventSource"),
  WebSocket: spy("WebSocket"),
  navigator: { userAgent: "fake", sendBeacon: spy("sendBeacon"), clipboard: { writeText: spy("clipboard") } },
  localStorage: storage("localStorage", storedSeed),
  sessionStorage: storage("sessionStorage", storedSeed),
  history: { pushState: spy("history.pushState"), replaceState: spy("history.replaceState"), state: null },
  location: { href: "http://dash.test/?view=tf#view=tf", search: "?view=tf", hash: "#view=tf", pathname: "/", assign: spy("location.assign"), replace: spy("location.replace"), reload: spy("location.reload") },
  matchMedia: winObj.matchMedia,
  requestAnimationFrame: winObj.requestAnimationFrame,
  cancelAnimationFrame: winObj.cancelAnimationFrame,
  getComputedStyle: winObj.getComputedStyle,
  Event: FEvent, KeyboardEvent: FEvent, MouseEvent: FEvent,
  addEventListener: winObj.addEventListener.bind(winObj),
  removeEventListener: winObj.removeEventListener.bind(winObj),
})) Object.defineProperty(globalThis, k, { value: v, configurable: true, writable: true });
// How a person acts: a key press goes to what has the focus, a press of a
// pointer to what is under it, a click after it.
function key(o) {
  const ev = new FEvent("keydown", Object.assign({ bubbles: true }, o));
  (document.activeElement || document.body).dispatchEvent(ev);
  return ev.defaultPrevented;
}
const esc = () => key({ key: "Escape", code: "Escape" });
function press(el) {
  if (!visible(el)) throw new Error("pressed an element nobody can see: " + describe(el));
  el.dispatchEvent(new FEvent("pointerdown", { bubbles: true }));
  el.dispatchEvent(new FEvent("pointerup", { bubbles: true }));
  el.focus();
  el.click();
}
function describe(el) {
  if (!el || el.nodeType !== 1) return String(el);
  return el.localName + (el.className ? "." + el.className.split(/\s+/).join(".") : "") + (el.getAttribute("aria-label") ? "[" + el.getAttribute("aria-label") + "]" : "") + (el.textContent ? "(" + el.textContent.trim().slice(0, 40) + ")" : "");
}
// The board's own elements, found by their frame names.
const frameEl = (name) => document.querySelector('[data-frame="' + name + '"]');
`

// pageScript is a node program: the fake DOM over the embedded page, the
// embedded script as served, then the test's own lines.
func pageScript(setup, test string) string {
	page, _ := json.Marshal(string(boardPage))
	var b strings.Builder
	b.WriteString(strings.Replace(fakeDOM, "__PAGE__", string(page), 1))
	b.WriteString(setup)
	b.WriteString("\n")
	b.Write(boardScript)
	b.WriteString("\n")
	b.WriteString(test)
	b.WriteString("\nconsole.log(JSON.stringify(out));\n")
	return b.String()
}

// runPage runs the page under node and decodes the JSON the test printed
// last into into.
func runPage(t *testing.T, setup, test string, into any) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	path := filepath.Join(t.TempDir(), "page.mjs")
	if err := os.WriteFile(path, []byte(pageScript(setup, test)), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := exec.Command(node, path).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, got)
	}
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), into); err != nil {
		t.Fatalf("node said %s", got)
	}
}
