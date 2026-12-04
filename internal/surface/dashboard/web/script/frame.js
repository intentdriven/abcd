// Part frame: the board's frame as the page draws it, its corners and its
// board, found once by their data-frame names, and the redraw every later
// part's drawing joins. The page lays itself out by its own width, in the
// four bands the stylesheet names; the script needs no width of its own.

// frameNames are the board's own elements the page carries.
const frameNames = ["app", "board", "quiet", "contents", "view", "layers", "scrim", "announce"];

// findFrame holds a reference to each of the board's own elements.
function findFrame() {
  for (const name of frameNames) {
    frame[name] = document.querySelector('[data-frame="' + name + '"]');
  }
  frame.viewFace = frame.view.querySelector('[data-part="face"]');
  frame.viewName = frame.view.querySelector('[data-part="name"]');
}

// renderFrame redraws what changed, in place: each part's drawing, in the
// order the parts run. A live update calls it too, so it never replaces an
// element a person is about to press (decision 50).
function renderFrame() {
  for (const draw of redrawers) draw();
}
