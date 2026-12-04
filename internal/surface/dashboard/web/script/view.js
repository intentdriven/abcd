// Part view: the two views, the product thinker's and the technical
// facilitator's, chosen on this device alone (decisions 83 and 85, D18). Every
// load starts as the product thinker, with the view button hidden. Control-C
// then Control-T (to the facilitator), Control-C then Control-P (to the
// product thinker), or Switch view… in Contents shows the button; its menu
// holds the two views and nothing more. Every change of view asks first, on
// a confirm that opens on Cancel (R9). A switch sends nothing to the server
// and keeps nothing in a store: the server never gates by view.

const VIEWS = {
  pt: { name: "Product thinker", face: "PT", who: "product thinker", line: "What waits on you and how the work you asked for is going." },
  tf: { name: "Technical facilitator", face: "TF", who: "technical facilitator", line: "The agents at work, the checks and the decisions taken on auto." },
};

function otherView() {
  return page.view === "pt" ? "tf" : "pt";
}

// revealViewButton shows the view button, once a way to switch was used.
function revealViewButton() {
  if (page.viewShown) return;
  page.viewShown = true;
  renderView();
}

// askView asks before taking view `to` on this device.
function askView(to, origin) {
  revealViewButton();
  const v = VIEWS[to];
  if (to === page.view) {
    say("You already have the " + v.who + "'s view.");
    frame.view.focus({ preventScroll: true });
    return;
  }
  askConfirm({
    title: "Take the " + v.who + "'s view?",
    line: "This device then shows what waits on the " + v.who + ". No other device changes.",
    go: "Switch view",
    icon: "swap",
    origin: origin || frame.view,
    onGo: () => setView(to),
  });
}

// setView takes view `to`, once the person confirmed it.
function setView(to) {
  page.view = to;
  renderFrame();
  say("You now have the " + VIEWS[to].who + "'s view on this device.");
  frame.view.focus({ preventScroll: true });
}

let viewShell = null;

function viewLayer() {
  if (viewShell) return viewShell;
  const s = layerShell({ name: "view", title: "Switch view" });
  s.menu = el("div", { class: "view-menu", role: "menu", "aria-label": "Views" });
  s.items = {};
  for (const key of ["pt", "tf"]) {
    const v = VIEWS[key];
    const item = button({ class: "entry view-item", role: "menuitemradio", "aria-checked": "false", "data-entry": "view-" + key },
      el("span", { class: "face", "data-face": key, text: v.face }),
      el("span", { class: "view-words" }, el("span", { class: "view-item-name", text: v.name }), el("span", { class: "view-item-line", text: v.line })),
      el("span", { class: "tick" }, icon("check")));
    item.addEventListener("click", () => {
      const l = s.layer;
      if (l) closeLayer(l, { keepFocus: true });
      if (key === page.view) frame.view.focus({ preventScroll: true });
      else askView(key, frame.view);
    });
    s.items[key] = item;
    s.menu.append(item);
  }
  s.body.append(s.menu);
  viewShell = s;
  return s;
}

// renderView draws the view the device holds, in place: the page's view,
// the button's face, name and words, and the menu's tick.
function renderView() {
  const v = VIEWS[page.view];
  setAttr(frame.app, "data-view", page.view);
  frame.view.hidden = !page.viewShown;
  setAttr(frame.view, "aria-label", "Your view: " + v.who + ". Switch view");
  setAttr(frame.viewFace, "data-face", page.view);
  setText(frame.viewFace, v.face);
  setText(frame.viewName, v.name);
  if (viewShell) {
    for (const key of ["pt", "tf"]) {
      setAttr(viewShell.items[key], "aria-checked", key === page.view ? "true" : "false");
      viewShell.items[key].toggleAttribute("data-default", key === page.view);
    }
  }
}

// toggleViewMenu opens the view button's menu, or closes it.
function toggleViewMenu() {
  const s = viewLayer();
  if (s.layer) {
    closeLayer(s.layer);
    return;
  }
  renderView();
  openLayer(s, { kind: "pop", origin: frame.view });
}

redrawers.push(renderView);

starters.push(() => {
  frame.view.addEventListener("click", toggleViewMenu);
});
