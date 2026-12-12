// Part start: the page starts once its markup is there. It finds the
// board's own elements, runs what each part set up, in the parts' order,
// and draws the frame.

function start() {
  findFrame();
  for (const run of starters) run();
  renderFrame();
}

if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start, { once: true });
else start();
