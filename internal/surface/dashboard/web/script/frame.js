// Part frame: the board's frame as the page draws it, its corners and its
// board, found once by their data-frame names, and the redraw every later
// part's drawing joins. The page lays itself out by its own width, in the
// four bands the stylesheet names; the script needs no width of its own.

// frameNames are the board's own elements the page carries.
const frameNames = ["app", "board", "quiet", "contents", "view", "theme", "layers", "scrim", "announce"];

// findFrame holds a reference to each of the board's own elements.
function findFrame() {
  for (const name of frameNames) {
    frame[name] = document.querySelector('[data-frame="' + name + '"]');
  }
  frame.viewFace = frame.view.querySelector('[data-part="face"]');
  frame.viewName = frame.view.querySelector('[data-part="name"]');
  frame.toDark = frame.theme.querySelector('[data-part="to-dark"]');
  frame.toLight = frame.theme.querySelector('[data-part="to-light"]');
}

// renderFrame redraws what changed, in place: each part's drawing, in the
// order the parts run. A live update calls it too, so it never replaces an
// element a person is about to press (decision 50).
function renderFrame() {
  for (const draw of redrawers) draw();
}

// The theme switch, in the top-right corner, on every page (the page
// standard's R3-7; the person's ruling of 3 December, dcn-2612050825351710).
// The page follows the device's light or dark setting until the switch is
// pressed. A press takes the other theme; a choice that differs from the
// device is kept in this browser alone, under the standard's one storage
// key, and a choice that matches it is forgotten, so the page follows the
// device again. Nothing is sent to the server. A stored value is read
// through an allowlist: anything else is dropped, and a store that is
// missing or throws leaves the page following the device.

const DESIGN_KEY = "abcd.design.v1:dashboard";
const DESIGN_MAX = 4096;
const THEMES = ["light", "dark"];

// deviceTheme is the device's own setting.
function deviceTheme() {
  return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

// shownTheme is the theme the page shows.
function shownTheme() {
  return page.theme || deviceTheme();
}

// storedChoices reads the visitor's stored choices as stored, in the
// standard's shape, or nothing.
function storedChoices() {
  let raw = null;
  try {
    raw = localStorage.getItem(DESIGN_KEY);
  } catch (e) {
    return null;
  }
  if (typeof raw !== "string" || raw.length > DESIGN_MAX) return null;
  let stored = null;
  try {
    stored = JSON.parse(raw);
  } catch (e) {
    return null;
  }
  const got = stored && typeof stored === "object" && stored.v === 1 ? stored.choices : null;
  if (!got || typeof got !== "object" || Array.isArray(got)) return null;
  return got;
}

// readChoices reads the visitor's stored choices, keeping only those the
// page knows, with values on their list.
function readChoices() {
  const got = storedChoices() || {};
  const kept = {};
  if (typeof got.theme === "string" && THEMES.includes(got.theme)) kept.theme = got.theme;
  return kept;
}

// keepTheme stores the theme chosen, or forgets it when it is "". Every
// other choice stored under the key is kept as it was stored, for the part
// that reads it.
function keepTheme(theme) {
  const got = storedChoices() || {};
  const choices = {};
  for (const k of Object.keys(got)) if (k !== "theme" && k !== "__proto__") choices[k] = got[k];
  if (theme) choices.theme = theme;
  try {
    if (Object.keys(choices).length) localStorage.setItem(DESIGN_KEY, JSON.stringify({ v: 1, choices }));
    else localStorage.removeItem(DESIGN_KEY);
  } catch (e) {
    // A store that refuses keeps nothing: the switch still works on this load.
  }
}

// renderTheme draws the theme the page shows, and the switch's words and
// picture for the other one.
function renderTheme() {
  const root = document.documentElement;
  if (page.theme) setAttr(root, "data-theme", page.theme);
  else if (root.hasAttribute("data-theme")) root.removeAttribute("data-theme");
  const to = shownTheme() === "dark" ? "light" : "dark";
  const words = "Switch to the " + to + " theme";
  setAttr(frame.theme, "aria-label", words);
  setAttr(frame.theme, "title", words);
  // The pictures are SVG elements, which have no hidden property of their
  // own: the attribute is what hides one.
  frame.toDark.toggleAttribute("hidden", to !== "dark");
  frame.toLight.toggleAttribute("hidden", to !== "light");
}

// switchTheme takes the other theme on this device.
function switchTheme() {
  const to = shownTheme() === "dark" ? "light" : "dark";
  page.theme = to === deviceTheme() ? "" : to;
  keepTheme(page.theme);
  renderTheme();
  say("The " + to + " theme, on this device.");
}

redrawers.push(renderTheme);

starters.push(() => {
  page.theme = readChoices().theme || "";
  if (page.theme === deviceTheme()) page.theme = "";
  frame.theme.addEventListener("click", switchTheme);
  const scheme = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;
  if (scheme && scheme.addEventListener) scheme.addEventListener("change", renderTheme);
});
