// The dashboard's browser audit (spc-2610040741034208 D27). Never served and
// never embedded: the binary embeds web/ alone, and nothing under audit/ is
// named by its embed directive.
//
// It drives the board the test-only fixture serves (TestServeAuditFixture,
// started by scripts/dashboard-audit.sh) in real browsers, in Chromium and
// WebKit, at the phone (393 x 852) and the tablet (1180 x 820) by touch, and
// the desktop at 1440 and 960 and a window 800 wide by mouse and keys, in the
// light with motion and in the dark under reduced motion. It fails on: a
// sideways scroll of the page; an element that moves sideways or changes
// width by more than 0.5 px while the page stands; a layer that does not grow
// from its origin, close one at a time back to its origin, keep its way out
// at its top right (dcn-2612050825351710) or its actions in its foot (R1 to
// R6); a theme switch that does not take the other theme, keep it across a
// reload, give it back, or sit in reach in the top-right corner (the
// person's ruling of 3 December); a confirm that does
// not open on Cancel (R9); a list that stays open after a choice (R11); a
// control under 24 px; a motion still running after 480 ms; anything moving
// under reduced motion; a fresh load that is not the product thinker's view
// with the view button hidden (P14); any request off the host; any error the
// page reports, read at the end of the run, with the one refusal each WebKit
// screenshot causes set apart by when it arrived (errors.js); and the fog
// under the corners (dcn-2612050810393987), with long text put on the board:
// a corner that carries a band or takes presses, a shown control with no fog of its own (or one fog for a whole corner)
// or with no board seen just past its controls, a last line that cannot
// scroll clear of the bottom corners, a focused control hidden under a
// corner, and (in Chromium, the one engine Playwright can tell to) a fog
// that is not solid and unblurred under reduced transparency. Each fog check
// leaves a shot beside the report. A rule
// whose layer no step has drawn yet (a cover, a whole-screen layer, a layer
// that can be ripped out, a pill's overlay) is reported as not drawn yet. It gates nothing.
//
// Usage: node audit.js <base-url> <report-dir> [engine,engine]
// Playwright is the pinned copy the script fetched and checked (adr-47),
// loaded by path from the folder ABCD_AUDIT_MODULES names, never found by a
// lookup through the folders above this one. Exits 0 when every check passes in
// every engine that ran, 1 otherwise, 2 when no engine could start.

'use strict';

const fs = require('fs');
const path = require('path');
const modules = process.env.ABCD_AUDIT_MODULES || '';
if (!path.isAbsolute(modules)) {
  console.error('audit.js: ABCD_AUDIT_MODULES must name, by absolute path, the folder holding the checked Playwright');
  process.exit(2);
}
const playwright = require(path.join(modules, 'playwright'));
const { errorLog } = require(path.join(__dirname, 'errors.js'));

const [, , base, reportDir, enginesArg] = process.argv;
if (!base || !reportDir) {
  console.error('usage: node audit.js <base-url> <report-dir> [engine,engine]');
  process.exit(2);
}
const origin = new URL(base).origin;
const ENGINES = (enginesArg || 'chromium,webkit').split(',').filter(Boolean);

const SIZES = [
  { name: 'phone-393', width: 393, height: 852, touch: true, mobile: true },
  { name: 'tablet-1180', width: 1180, height: 820, touch: true, mobile: false },
  { name: 'desktop-1440', width: 1440, height: 900, touch: false },
  { name: 'desktop-960', width: 960, height: 800, touch: false },
  { name: 'window-800', width: 800, height: 800, touch: false },
];
const SCHEMES = [
  { name: 'light-motion', colorScheme: 'light', reducedMotion: 'no-preference' },
  { name: 'dark-reduced', colorScheme: 'dark', reducedMotion: 'reduce' },
];
const MOTION_LIMIT_MS = 480;
const DRIFT_PX = 0.5;

function sel(name) { return '[data-frame="' + name + '"]'; }

// logs holds each page's error log (errors.js).
const logs = new WeakMap();

// shoot saves a shot of the page beside the report, as one shot of the
// page's error log. In WebKit, Playwright puts a style element into the page
// before every shot, whatever the options say, to bring its animations into
// step; the board's content security policy refuses it and WebKit reports
// the refusal as a page error, which the log sets apart by when it arrived
// (errors.js). The shot keeps the caret as it is and lets animations run,
// so it changes nothing else on the page, and a short wait in the page
// after it lets the refusal reach the log before the shot ends.
function shoot(page, file) {
  return logs.get(page).shot(
    () => page.screenshot({ path: path.join(reportDir, file), caret: 'initial', animations: 'allow' }),
    () => page.evaluate(() => new Promise((r) => setTimeout(r, 50))),
  );
}

// One run: an engine, a size and a scheme. Each check adds a line.
async function run(browser, engine, size, scheme) {
  const results = [];
  const ok = (name, pass, detail) => results.push({ name, pass: !!pass, detail: detail || '' });
  const context = await browser.newContext({
    viewport: { width: size.width, height: size.height },
    hasTouch: size.touch,
    isMobile: size.mobile && engine !== 'firefox',
    colorScheme: scheme.colorScheme,
    reducedMotion: scheme.reducedMotion,
  });
  const page = await context.newPage();
  const offHost = [];
  const errors = errorLog(engine);
  logs.set(page, errors);
  page.on('request', (r) => { if (new URL(r.url()).origin !== origin) offHost.push(r.url()); });
  page.on('pageerror', (e) => errors.record(String(e)));
  page.on('console', (m) => { if (m.type() === 'error') errors.record(m.text()); });
  const press = async (selector) => {
    if (size.touch) await page.tap(selector);
    else await page.click(selector);
  };
  const motion = scheme.reducedMotion !== 'reduce';

  try {
    await page.goto(base, { waitUntil: 'load' });
    await page.waitForSelector(sel('contents'));

    // P14: a fresh load is the product thinker's, the view button hidden.
    const fresh = await page.evaluate(() => ({
      view: document.querySelector('[data-frame="app"]').dataset.view,
      hidden: document.querySelector('[data-frame="view"]').hidden,
    }));
    ok('a fresh load is the product thinker\'s view, with no view button', fresh.view === 'pt' && fresh.hidden, JSON.stringify(fresh));

    await checkLayout(page, ok, size, 'at rest');

    // The theme switch: the other theme, kept across a reload, given back.
    await checkTheme(page, ok, press, engine, size, scheme);

    // Contents: grows from its corner, its way out at its top right, Switch
    // view… at its foot, closed back into its corner.
    const contents = await openAndMeasure(page, press, sel('contents'), '[data-layer="contents"]', motion);
    ok('Contents grows from its corner (R1)', contents.grows, contents.growDetail);
    ok('Contents keeps its way out at its top right (R4)', contents.xTopRight, contents.xDetail);
    ok('every motion ends within 480 ms', contents.longest <= MOTION_LIMIT_MS && contents.runningAfter === 0, 'longest ' + contents.longest + ' ms; ' + contents.runningAfter + ' still running after ' + MOTION_LIMIT_MS + ' ms');
    if (!motion) ok('nothing moves under reduced motion', contents.started === 0, contents.started + ' motions started');
    const entries = await page.$$eval('[data-layer="contents"] [data-entry]', (es) => es.map((e) => e.textContent.trim()));
    ok('Contents holds Switch view… alone, at its foot, on this device (D29)', entries.length === 1 && entries[0] === 'Switch view…', JSON.stringify(entries));
    await checkLayout(page, ok, size, 'with Contents open');
    if (size.touch) await page.tap('[data-layer="contents"] .x');
    else await page.keyboard.press('Escape');
    await page.waitForTimeout(MOTION_LIMIT_MS);
    const afterClose = await page.evaluate(() => ({
      open: !!document.querySelector('[data-layer="contents"]'),
      focus: document.activeElement && document.activeElement.dataset.frame,
      ghosts: document.querySelectorAll('.ghost').length,
    }));
    ok('Contents closes back into its corner (R3)', !afterClose.open && afterClose.ghosts === 0 && (size.touch || afterClose.focus === 'contents'), JSON.stringify(afterClose));

    // Switch view…: the list closes on the choice (R11), the confirm opens on
    // Cancel with its actions in its foot (R6, R9), Cancel changes nothing.
    await press(sel('contents'));
    await page.waitForSelector('[data-layer="contents"] [data-entry="switch-view"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    await press('[data-layer="contents"] [data-entry="switch-view"]');
    await page.waitForSelector('[data-layer="confirm"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    const confirm = await readConfirm(page);
    ok('Contents closes on a choice (R11)', !confirm.contentsOpen, '');
    ok('the confirm opens on Cancel (R9)', confirm.focus === 'cancel', 'focus on ' + confirm.focus);
    ok('the confirm keeps its actions in its foot, the main one last (R6)', confirm.footLast && confirm.order === 'cancel,go', JSON.stringify(confirm));
    ok('the confirm is two lines (R12)', confirm.lines === 2, '');
    await checkLayout(page, ok, size, 'with the confirm open');
    await press('[data-layer="confirm"] [data-act="cancel"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    const cancelled = await page.evaluate(() => ({ view: document.querySelector('[data-frame="app"]').dataset.view, confirm: !!document.querySelector('[data-layer="confirm"]'), button: !document.querySelector('[data-frame="view"]').hidden }));
    ok('Cancel changes nothing, and the view button shows (D29)', cancelled.view === 'pt' && !cancelled.confirm && cancelled.button, JSON.stringify(cancelled));

    // The chord (by keys) or Switch view… (by touch) switches after a confirm.
    if (size.touch) {
      await press(sel('contents'));
      await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
      await press('[data-layer="contents"] [data-entry="switch-view"]');
    } else {
      await page.focus(sel('board'));
      await page.keyboard.press('Control+KeyC');
      await page.keyboard.press('Control+KeyT');
    }
    await page.waitForSelector('[data-layer="confirm"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    const asked = await readConfirm(page);
    ok(size.touch ? 'Switch view… asks first, on Cancel (P15)' : 'Control-C Control-T asks first, on Cancel (P15)', asked.focus === 'cancel' && asked.view === 'pt', JSON.stringify(asked));
    await press('[data-layer="confirm"] [data-act="go"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    const switched = await page.evaluate(() => ({ view: document.querySelector('[data-frame="app"]').dataset.view, face: document.querySelector('[data-frame="view"] [data-part="face"]').textContent }));
    ok('the confirmed switch takes the facilitator\'s view on this device', switched.view === 'tf' && switched.face === 'TF', JSON.stringify(switched));

    // The view button's menu: above the button, its way out at its top right,
    // closed on a choice, the other view asking first.
    const menu = await openAndMeasure(page, press, sel('view'), '[data-layer="view"]', motion);
    ok('the view menu grows from its button (R1)', menu.grows, menu.growDetail);
    ok('the view menu keeps its way out at its top right (R4)', menu.xTopRight, menu.xDetail);
    const above = await page.evaluate(() => {
      const m = document.querySelector('[data-layer="view"]').getBoundingClientRect();
      const b = document.querySelector('[data-frame="view"]').getBoundingClientRect();
      return { menuBottom: m.bottom, buttonTop: b.top };
    });
    ok('the view menu opens above its button, covering nothing of it', above.menuBottom <= above.buttonTop + 0.5, JSON.stringify(above));
    await checkLayout(page, ok, size, 'with the view menu open');
    await press('[data-layer="view"] [data-entry="view-pt"]');
    await page.waitForSelector('[data-layer="confirm"]');
    await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    const fromMenu = await readConfirm(page);
    ok('the view menu closes on a choice, and the other view asks first (R11, R9)', !fromMenu.menuOpen && fromMenu.focus === 'cancel', JSON.stringify(fromMenu));
    // One layer at a time: Escape closes the confirm alone.
    if (!size.touch) {
      await page.keyboard.press('Escape');
      await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
      const one = await page.evaluate(() => ({ confirm: !!document.querySelector('[data-layer="confirm"]'), view: document.querySelector('[data-frame="app"]').dataset.view, focus: document.activeElement && document.activeElement.dataset.frame }));
      ok('Escape closes the confirm alone, back to its origin (R3)', !one.confirm && one.view === 'tf' && one.focus === 'view', JSON.stringify(one));
    } else {
      await press('[data-layer="confirm"] [data-act="cancel"]');
      await page.waitForTimeout(motion ? MOTION_LIMIT_MS : 50);
    }

    // Decision 50: nothing moves sideways while the page stands.
    await checkStill(page, ok);

    for (const rule of ['R2 cover the parent', 'R7 ripped out stays out', 'R10 whole screen hides the rest', 'R13 a pill widens over both corners']) {
      results.push({ name: rule, pass: true, detail: 'no layer of this kind is drawn yet', notDrawn: true });
    }
    await shoot(page, engine + '-' + size.name + '-' + scheme.name + '.png');

    // The fog under the corners (dcn-2612050810393987), with long text and
    // buttons put on the board for the purpose, and the view button shown.
    await checkFog(page, ok, engine, size, scheme, context);

    // Read last, so every part of the run is covered, the fog's included.
    ok('nothing is loaded from off the host', offHost.length === 0, offHost.join(' '));
    ok('the page reports no error', errors.page.length === 0, errors.page.join(' | '));
  } catch (e) {
    ok('the run finished', false, String(e && e.stack || e));
  } finally {
    await context.close();
  }
  return results;
}

// checkTheme presses the theme switch in the top-right corner and checks
// that the page takes the other theme, keeps it across a reload, and gives
// the device's own back on a second press, with nothing sent.
async function checkTheme(page, ok, press, engine, size, scheme) {
  const read = () => page.evaluate(() => {
    const sw = document.querySelector('[data-frame="theme"]');
    const b = sw.getBoundingClientRect();
    const hit = document.elementFromPoint(b.left + b.width / 2, b.top + b.height / 2);
    return {
      attr: document.documentElement.getAttribute('data-theme') || '',
      canvas: getComputedStyle(document.body).backgroundColor,
      label: sw.getAttribute('aria-label'),
      icon: [...sw.querySelectorAll('svg')].filter((s) => getComputedStyle(s).display !== 'none' && s.getBoundingClientRect().width > 0).map((s) => s.dataset.part).join(','),
      corner: sw.parentNode.dataset.corner,
      inView: b.left >= 0 && b.top >= 0 && b.right <= innerWidth && b.bottom <= innerHeight && b.width >= 24 && b.height >= 24,
      onTop: !!hit && sw.contains(hit),
    };
  });
  const device = scheme.colorScheme;
  const other = device === 'dark' ? 'light' : 'dark';
  const before = await read();
  ok('the theme switch sits in reach in the top-right corner, offering the ' + other + ' theme', before.corner === 'tr' && before.inView && before.onTop && before.attr === '' && before.label === 'Switch to the ' + other + ' theme' && before.icon === 'to-' + other, JSON.stringify(before));
  await press('[data-frame="theme"]');
  await page.waitForTimeout(80);
  const pressed = await read();
  ok('the theme switch takes the ' + other + ' theme, its picture offering the ' + device + ' one', pressed.attr === other && pressed.canvas !== before.canvas && pressed.label === 'Switch to the ' + device + ' theme' && pressed.icon === 'to-' + device, JSON.stringify(pressed));
  await shoot(page, 'theme-' + engine + '-' + size.name + '-' + scheme.name + '.png');
  await page.reload({ waitUntil: 'load' });
  await page.waitForSelector('[data-frame="theme"]');
  const reloaded = await read();
  ok('the chosen theme is kept on this device across a reload', reloaded.attr === other && reloaded.canvas === pressed.canvas && reloaded.icon === 'to-' + device, JSON.stringify(reloaded));
  await press('[data-frame="theme"]');
  await page.waitForTimeout(80);
  await page.reload({ waitUntil: 'load' });
  await page.waitForSelector('[data-frame="theme"]');
  const back = await read();
  ok('a second press gives the device\'s own theme back, and it stays given back', back.attr === '' && back.canvas === before.canvas && back.icon === 'to-' + other, JSON.stringify(back));
  await page.waitForSelector('[data-frame="contents"]');
}

// openAndMeasure opens a layer from its control and measures how it grew,
// where its way out sits, and how long its motion runs.
async function openAndMeasure(page, press, opener, layerSel, motion) {
  await page.evaluate(() => { window.__auditStart = performance.now(); });
  await press(opener);
  await page.waitForSelector(layerSel);
  const m = await page.evaluate(({ layerSel, opener }) => {
    const layer = document.querySelector(layerSel);
    const o = document.querySelector(opener).getBoundingClientRect();
    const anims = document.getAnimations();
    const started = anims.length;
    const longest = anims.reduce((n, a) => Math.max(n, Number(a.effect && a.effect.getTiming().duration) || 0), 0);
    let grows = false;
    let detail = 'no motion';
    const mine = anims.find((a) => a.effect && a.effect.target === layer);
    if (mine) {
      mine.pause();
      mine.currentTime = 0;
      const b = layer.getBoundingClientRect();
      const clip = getComputedStyle(layer).clipPath;
      const near = (a, c) => Math.abs(a.left - c.left) < 6 && Math.abs(a.top - c.top) < 6 && Math.abs(a.width - c.width) < 6 && Math.abs(a.height - c.height) < 6;
      if (clip && clip.startsWith('inset(')) {
        const v = clip.slice(6).split(/[ )]/).filter((x) => x.endsWith('px')).map(parseFloat);
        const shown = { left: b.left + v[3], top: b.top + v[0], width: b.width - v[1] - v[3], height: b.height - v[0] - v[2] };
        grows = near(shown, o);
        detail = 'clip from ' + JSON.stringify(shown) + ' origin ' + JSON.stringify({ left: o.left, top: o.top, width: o.width, height: o.height });
      } else {
        grows = near(b, o);
        detail = 'box at start ' + JSON.stringify({ left: b.left, top: b.top, width: b.width, height: b.height }) + ' origin ' + JSON.stringify({ left: o.left, top: o.top, width: o.width, height: o.height });
      }
      mine.play();
    }
    return { started, longest, grows, detail };
  }, { layerSel, opener });
  await page.waitForTimeout(MOTION_LIMIT_MS);
  const after = await page.evaluate((layerSel) => {
    const layer = document.querySelector(layerSel);
    const lb = layer.getBoundingClientRect();
    const x = layer.querySelector('.layer-head > .x');
    const inHead = [...layer.querySelectorAll('.layer-head button, .layer-head a[href], .layer-head [tabindex]')];
    const last = inHead[inHead.length - 1];
    const xb = x ? x.getBoundingClientRect() : null;
    const running = document.getAnimations().filter((a) => a.playState === 'running').length;
    return {
      running,
      xTopRight: !!xb && last === x && lb.right - xb.right < lb.width / 4 && xb.left > lb.left + lb.width / 2 && xb.top - lb.top < Math.min(lb.height / 3, 64),
      xDetail: xb ? JSON.stringify({ fromRight: lb.right - xb.right, fromTop: xb.top - lb.top, layer: [lb.width, lb.height] }) : 'no way out',
    };
  }, layerSel);
  return {
    grows: motion ? m.grows : m.started === 0,
    growDetail: motion ? m.detail : 'reduced motion: ' + m.started + ' motions',
    started: m.started,
    longest: m.longest,
    runningAfter: after.running,
    xTopRight: after.xTopRight,
    xDetail: after.xDetail,
  };
}

async function readConfirm(page) {
  return page.evaluate(() => {
    const c = document.querySelector('[data-layer="confirm"]');
    const foot = c.querySelector('.layer-foot');
    const fb = foot.getBoundingClientRect();
    const btns = [...foot.querySelectorAll('button')];
    return {
      focus: document.activeElement && document.activeElement.dataset.act,
      order: btns.map((b) => b.dataset.act).join(','),
      footLast: c.lastElementChild === foot && [...c.children].every((k) => k === foot || k.getBoundingClientRect().bottom <= fb.top + 1) && btns.every((b) => b.getBoundingClientRect().top >= fb.top - 1),
      lines: (c.querySelector('h2') ? 1 : 0) + (c.querySelector('p') ? 1 : 0),
      contentsOpen: !!document.querySelector('[data-layer="contents"]'),
      menuOpen: !!document.querySelector('[data-layer="view"]'),
      view: document.querySelector('[data-frame="app"]').dataset.view,
    };
  });
}

// checkLayout fails on a sideways scroll and on a control under 24 px.
async function checkLayout(page, ok, size, when) {
  const l = await page.evaluate(() => {
    const d = document.documentElement;
    const board = document.querySelector('[data-frame="board"]');
    const small = [];
    for (const c of document.querySelectorAll('button, a[href], [role="menuitem"]')) {
      const r = c.getBoundingClientRect();
      const s = getComputedStyle(c);
      if (!r.width || !r.height || s.visibility === 'hidden' || c.closest('[inert]') || c.closest('.ghost')) continue;
      if (c.classList.contains('skip') && r.bottom < 0) continue;
      if (r.width < 24 || r.height < 24) small.push((c.getAttribute('aria-label') || c.textContent.trim()) + ' ' + Math.round(r.width) + 'x' + Math.round(r.height));
    }
    const wide = [];
    for (const e of document.querySelectorAll('body *')) {
      const r = e.getBoundingClientRect();
      if (!r.width || e.closest('.sprite') || e.closest('.vh') || e.classList.contains('skip')) continue;
      if (r.right > window.innerWidth + 0.5 || r.left < -0.5) wide.push(e.tagName.toLowerCase() + '.' + e.className + ' ' + Math.round(r.left) + '..' + Math.round(r.right));
    }
    return { page: d.scrollWidth - d.clientWidth, board: board.scrollWidth - board.clientWidth, small, wide };
  });
  ok('no sideways scroll ' + when, l.page <= 0.5 && l.board <= 0.5 && l.wide.length === 0, JSON.stringify({ page: l.page, board: l.board, wide: l.wide.slice(0, 5) }));
  ok('no control under 24 px ' + when, l.small.length === 0, l.small.join('; '));
}

// checkFog checks the spec's four checks for floating controls: the
// corners carry no band and each shown control floats on a fog of its own through
// which the board's text is seen; the last line scrolls clear of the bottom
// corners; no focused control is hidden under a corner; and under reduced
// transparency the fog is solid and unblurred (Chromium alone can be told
// to reduce transparency; WebKit cannot, and the report says so).
async function checkFog(page, ok, engine, size, scheme, context) {
  await page.evaluate(() => {
    const board = document.querySelector('[data-frame="board"]');
    const box = document.createElement('section');
    box.className = 'audit-text';
    const words = 'The facilitator answered the wording, the build moved on, and the next step waits its turn while the checks run. ';
    for (let i = 0; i < 40; i++) {
      const p = document.createElement('p');
      p.textContent = (i + 1) + '. ' + words.repeat(3);
      box.append(p);
      if (i % 4 === 0) {
        const b = document.createElement('button');
        b.type = 'button';
        b.textContent = 'Audit button ' + (i + 1);
        box.append(b);
      }
    }
    const last = document.createElement('p');
    last.className = 'audit-last';
    last.textContent = 'The last line of the board.';
    box.append(last);
    board.append(box);
  });
  const shot = (name) => shoot(page, 'fog-' + engine + '-' + size.name + '-' + scheme.name + '-' + name + '.png');

  // 1. No band; a fog under each shown control; the board seen through it.
  const fog = await page.evaluate(() => {
    const alphaOf = (c) => {
      // The alpha of a computed colour: rgba(), or a colour function's "/ alpha".
      const slash = /\/\s*([\d.]+%?)\s*\)$/.exec(c);
      if (slash) return slash[1].endsWith('%') ? parseFloat(slash[1]) / 100 : parseFloat(slash[1]);
      const rgba = /^rgba\([^,]+,[^,]+,[^,]+,\s*([\d.]+)\)$/.exec(c);
      if (rgba) return parseFloat(rgba[1]);
      return c === 'transparent' ? 0 : 1;
    };
    const board = document.querySelector('[data-frame="board"]');
    board.scrollTop = 160;
    const out = { corners: [], problems: [] };
    for (const c of document.querySelectorAll('[data-corner]')) {
      const shown = [...c.children].filter((k) => !k.hidden && getComputedStyle(k).visibility !== 'hidden' && k.getBoundingClientRect().width > 0);
      const cs = getComputedStyle(c);
      if (alphaOf(cs.backgroundColor) > 0) out.problems.push(c.dataset.corner + ' carries a band: ' + cs.backgroundColor);
      if (cs.pointerEvents !== 'none') out.problems.push(c.dataset.corner + ' takes presses: ' + cs.pointerEvents);
      if (getComputedStyle(c, '::before').content !== 'none') out.problems.push(c.dataset.corner + ' draws one fog for all its controls');
      if (!shown.length) continue;
      for (const k of shown) {
        const name = k.getAttribute('aria-label') || k.dataset.frame;
        if (getComputedStyle(k).pointerEvents === 'none') out.problems.push(name + ' takes no presses');
        const f = getComputedStyle(k, '::before');
        const blur = f.backdropFilter || f.webkitBackdropFilter || '';
        const a = alphaOf(f.backgroundColor);
        if (f.content === 'none' || !/blur\(/.test(blur) || !(a > 0 && a < 1)) out.problems.push(name + ' has no fog of its own: ' + JSON.stringify({ content: f.content, blur, bg: f.backgroundColor }));
      }
      // Just past the controls, inside the fog, a press reaches the board.
      const r = shown[shown.length - 1].getBoundingClientRect();
      const x = Math.min(window.innerWidth - 2, r.right + 6), y = r.top + r.height / 2;
      const hit = document.elementFromPoint(x, y);
      if (!hit || !board.contains(hit)) out.problems.push(c.dataset.corner + ': past its controls the point is ' + (hit ? hit.tagName.toLowerCase() + '.' + hit.className : 'nothing') + ', not the board');
      out.corners.push(c.dataset.corner);
    }
    return out;
  });
  ok('the corners carry no band, and each shown control floats on a fog of its own the board is seen through', fog.problems.length === 0 && fog.corners.length >= 2, JSON.stringify(fog));
  await shot('top');

  // 2. The last line scrolls clear of the bottom corners.
  const end = await page.evaluate(() => {
    const board = document.querySelector('[data-frame="board"]');
    board.scrollTop = board.scrollHeight;
    const last = document.querySelector('.audit-last').getBoundingClientRect();
    let top = window.innerHeight;
    for (const k of document.querySelectorAll('[data-corner="bl"] > *, [data-corner="br"] > *')) {
      const r = k.getBoundingClientRect();
      if (r.width && !k.hidden) top = Math.min(top, r.top);
    }
    return { lastBottom: last.bottom, controlsTop: top };
  });
  ok('the last line scrolls clear above the bottom corners', end.lastBottom <= end.controlsTop, JSON.stringify(end));
  await shot('end');

  // 3. No focused control is hidden under a corner.
  const hidden = [];
  await page.evaluate(() => { document.querySelector('[data-frame="board"]').scrollTop = 0; document.activeElement && document.activeElement.blur(); });
  for (let i = 0; i < 20; i++) {
    await page.keyboard.press('Tab');
    const r = await page.evaluate(() => {
      const f = document.activeElement;
      if (!f || !f.closest('.audit-text')) return null;
      const b = f.getBoundingClientRect();
      for (const k of document.querySelectorAll('[data-corner] > *')) {
        const c = k.getBoundingClientRect();
        if (!c.width || k.hidden) continue;
        if (b.left < c.right && b.right > c.left && b.top < c.bottom && b.bottom > c.top) return f.textContent + ' under ' + (k.getAttribute('aria-label') || k.dataset.frame);
      }
      return '';
    });
    if (r) hidden.push(r);
  }
  ok('no focused control is hidden under a corner', hidden.length === 0, hidden.join('; '));

  // 4. Under reduced transparency the fog is solid and unblurred.
  if (engine === 'chromium') {
    const cdp = await context.newCDPSession(page);
    await cdp.send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-transparency', value: 'reduce' }] });
    const solid = await page.evaluate(() => {
      const alphaOf = (c) => {
      // The alpha of a computed colour: rgba(), or a colour function's "/ alpha".
      const slash = /\/\s*([\d.]+%?)\s*\)$/.exec(c);
      if (slash) return slash[1].endsWith('%') ? parseFloat(slash[1]) / 100 : parseFloat(slash[1]);
      const rgba = /^rgba\([^,]+,[^,]+,[^,]+,\s*([\d.]+)\)$/.exec(c);
      if (rgba) return parseFloat(rgba[1]);
      return c === 'transparent' ? 0 : 1;
    };
      const out = [];
      for (const k of document.querySelectorAll('[data-corner] > *')) {
        if (k.hidden || !k.getBoundingClientRect().width) continue;
        const f = getComputedStyle(k, '::before');
        const blur = f.backdropFilter || f.webkitBackdropFilter || 'none';
        out.push({ control: k.getAttribute('aria-label') || k.dataset.frame, blur, alpha: alphaOf(f.backgroundColor) });
      }
      return out;
    });
    ok('under reduced transparency the fog is solid, with no blur', solid.length > 0 && solid.every((f) => f.blur === 'none' && f.alpha === 1), JSON.stringify(solid));
    await shot('reduced-transparency');
    await cdp.send('Emulation.setEmulatedMedia', { features: [] });
  } else {
    results_note(ok, 'under reduced transparency the fog is solid, with no blur');
  }
}

// results_note records a check this engine cannot be told to make.
function results_note(ok, name) {
  ok(name + ' (not emulated in this engine)', true, 'Playwright cannot set prefers-reduced-transparency here');
}

// checkStill fails when an element moves sideways or changes width by more
// than half a pixel while the page stands for a second.
async function checkStill(page, ok) {
  const snap = () => page.evaluate(() => [...document.querySelectorAll('body *')].map((e) => { const r = e.getBoundingClientRect(); return [r.left, r.width]; }));
  const a = await snap();
  await page.waitForTimeout(1000);
  const b = await snap();
  let moved = 0;
  for (let i = 0; i < Math.min(a.length, b.length); i++) {
    if (Math.abs(a[i][0] - b[i][0]) > DRIFT_PX || Math.abs(a[i][1] - b[i][1]) > DRIFT_PX) moved++;
  }
  ok('nothing moves sideways or changes width while the page stands (decision 50)', moved === 0 && a.length === b.length, moved + ' moved; no live change is drawn yet');
}

(async () => {
  fs.mkdirSync(reportDir, { recursive: true });
  const report = { base, started: new Date().toISOString(), engines: {}, failed: 0 };
  let ran = 0;
  for (const engine of ENGINES) {
    let browser;
    try {
      browser = await playwright[engine].launch();
    } catch (e) {
      report.engines[engine] = { skipped: String(e && e.message || e).split('\n')[0] };
      continue;
    }
    ran++;
    report.engines[engine] = { version: browser.version(), runs: {} };
    for (const size of SIZES) {
      for (const scheme of SCHEMES) {
        const results = await run(browser, engine, size, scheme);
        report.engines[engine].runs[size.name + ' ' + scheme.name] = results;
        report.failed += results.filter((r) => !r.pass).length;
      }
    }
    await browser.close();
  }
  report.finished = new Date().toISOString();
  fs.writeFileSync(path.join(reportDir, 'report.json'), JSON.stringify(report, null, 2) + '\n');
  const lines = ['dashboard audit of ' + base + ', ' + report.started, ''];
  for (const [engine, r] of Object.entries(report.engines)) {
    if (r.skipped) { lines.push(engine + ': not run: ' + r.skipped, ''); continue; }
    lines.push(engine + ' ' + r.version);
    for (const [name, results] of Object.entries(r.runs)) {
      const bad = results.filter((x) => !x.pass);
      lines.push('  ' + name + ': ' + (bad.length ? bad.length + ' failed' : 'all ' + results.length + ' checks passed'));
      for (const x of bad) lines.push('    FAIL ' + x.name + (x.detail ? ': ' + x.detail : ''));
      for (const x of results.filter((y) => y.notDrawn)) lines.push('    not drawn yet: ' + x.name);
    }
    lines.push('');
  }
  lines.push(ran === 0 ? 'no engine could start' : report.failed === 0 ? 'every check passed' : report.failed + ' checks failed');
  fs.writeFileSync(path.join(reportDir, 'report.txt'), lines.join('\n') + '\n');
  console.log(lines.join('\n'));
  process.exit(ran === 0 ? 2 : report.failed === 0 ? 0 : 1);
})();
