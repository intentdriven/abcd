// The dashboard audit's error log: the errors a page reports, kept apart
// from the one refusal each of WebKit's screenshots causes. Never served and
// never embedded, like the audit beside it.
//
// Playwright's WebKit screenshot puts a style element into the page before
// every shot, whatever the shot's options say, to bring the page's
// animations into step. The board's content security policy refuses that
// element, and WebKit reports the refusal as the page's own error. So the
// log sets errors apart by what the harness was doing when they arrived,
// never by their words: in WebKit, the first error that arrives while a shot
// is being taken is that shot's own refusal. Any further error in the same
// shot, every error outside a shot, and every error in another engine (whose
// shots add nothing to the page) is the page's.

'use strict';

// errorLog starts the log for one run in one engine.
function errorLog(engine) {
  const page = [];
  const setApart = [];
  let shooting = false;
  let inThisShot = 0;
  return {
    // page holds the errors the page reported.
    page,
    // setApart holds the refusals WebKit's own shots caused.
    setApart,
    // record files one error by when it arrived.
    record(text) {
      if (shooting && engine === 'webkit' && inThisShot === 0) {
        inThisShot++;
        setApart.push(text);
        return;
      }
      page.push(text);
    },
    // shot runs take, which takes one screenshot, then flush, which lets
    // anything the shot set off reach the log, as one shot.
    async shot(take, flush) {
      if (shooting) throw new Error('errors.js: a shot inside a shot');
      shooting = true;
      inThisShot = 0;
      try {
        const out = await take();
        if (flush) await flush();
        return out;
      } finally {
        shooting = false;
      }
    },
  };
}

module.exports = { errorLog };
