---
id: spc-2610040741034208
slug: a-product-thinker-opens-abcd-s-dashboard
intent: itd-2610032150577708
origin: researcher-authored
production_mode: hand-written
---
# a-product-thinker-opens-abcd-s-dashboard-in-a-web-browser-on

## Summary

This spec delivers
[itd-2610032150577708](../../intents/planned/itd-2610032150577708-a-product-thinker-opens-abcd-s-dashboard.md)
(the product thinker's dashboard, in a browser through Tailscale) under its
standing rule,
[adr-2610032150581128](../../decisions/adrs/2610032150581128-abcd-is-reachable-on-a-network-only.md).
The settled records are designed to here, never reopened: the intent's
decisions 1 to 92, with the twelve interaction rules R1 to R12 that its
decision 72 sets; its sixteen product criteria (P1 to P16 below, in the
intent's order: the eight of 2026-10-04, decision 24's, the three of the
third round of mock-ups and the four of the fifth); its seven technical checks
(T1 to T7); its three scope conditions; and the ADR's Decision with its
interview section and its requirements. One finding of this design reopened
T1's wording, and the product thinker settled it (D1, the intent's decision
21).

The design is the fifth and final round of mock-ups (2026-12-02, decisions 72
to 88), built on the four before it (decisions 25 to 71). Step 1 is built: a
`dashboard` verb starts and stops one server on this computer, reachable only
from devices on the person's own Tailscale network, which it identifies by
asking Tailscale itself who each connecting device is. The steps after it
draw one board in the browser, in two views, the product thinker's and the
technical facilitator's, chosen on the device. The board opens with one row
of status tiles, then what is being built (intents, then issues), then, for
the facilitator, the agents, the preflights and the merge queue, and for both
what lies on this computer. The island at the top says what waits on the
person looking and grows into Waiting on you; Live opens the day's history;
the facilitator's decisions timeline and the product thinker's brief open
over the whole screen. Every layer follows R1 to R12. Record prose is drawn
by the record site's one renderer, in process. The brief is read on the
dashboard, edited as suggestions and commented in a draft that stays on the
device until it is submitted, and the facilitator answers it through a
review verb in their own session. The page changes nothing else: answering
what waits is the acting-from-the-dashboard draft's (decision 27). The five
choices the mock-ups leave open are decided while the product thinker is
away (D29 to D33), each recorded with its grounds and how to reverse it, and
each theirs to reverse.

Where the code cannot yet supply what a panel of the mock-up shows, a step
adds it through the verb that owns it, before the step that draws the panel;
the panel says plainly that a thing is not recorded yet until then.

## Scope

In:

- The `dashboard` verb on the CLI and the plugin surface: `start`, `stop`,
  `status` (the bare verb) and the hidden `serve` that only `start` launches
  (built in step 1), and `review` (the facilitator) and `confirm` (the product
  thinker), both run in a session, never from the page.
- `internal/surface/dashboard`: the one package that opens a listener; the
  listener, the connection gate and the HTTP server (built), and the board
  page, its one stylesheet and its one script, embedded in the binary, with
  the fixed routes the page reads.
- `internal/adapter/tailscale`: the `tailscale` command as an adapter (built),
  and the stable user id of a connecting device's person and of this
  computer's own user (step 2).
- `internal/core/dashboard` (new, transport-agnostic): the shared snapshot,
  the board model for both views, the redaction every served text passes
  through, the brief chapter table, and the reader of the review store the
  brief editor writes, with its state transitions (step 18 not built, dcn-2612050937559614).
- `internal/core/site`: an exported in-process render of one document through
  the existing `Renderer` (`RenderDocument`), and the brief citation scan
  (`ScanBriefCitations`) beside `scanMentions`.
- `internal/surface/cli`: the verbs, the session-start greeting line and the
  board's facilitator row for waiting reviews, both counts only, on the
  inbox's pattern (`inboxGreeting` and `boardInbox` in `report.go`).
- The records the mock-up's panels need and abcd does not keep yet, each
  added through the verb that owns it (steps 3 to 9): the status line's last
  payload, the release cut in the dry run's report, the merge queue in the
  heartbeat, a decision's door, risk, reversal, origin and review, a
  prompt's agent and end, the answers abcd takes, a hand-back's candidate
  wordings, and a list of the ideas judged in private.
- The browser audit: a script, and a job in the optional screenshots
  workflow, that drive the page in Chromium and WebKit at the phone, tablet
  and desktop sizes against a fixture, gating nothing (D27).
- Pages and record: `commands/dashboard.md`, `docs/how-to/dashboard.md`, the
  regenerated `docs/reference/cli/commands.md`, the brief surface chapter
  `04-surfaces/36-dashboard.md`, a glossary entry that keeps the dashboard
  apart from the roadmap dashboard, and the ADR amended in the open for the
  hand-back answer route (step 21, dcn-2612050959292450), not for the
  review's submit, which is not built here (dcn-2612050937559614).

Out:

- The home network without Tailscale, with its one-time code, its seven-day
  device lifetime, its idle switch-off and its Wi-Fi warning: the draft
  itd-2610040740108331 (decision 9). The ADR's requirements that govern only
  that draft are mapped below to it, not built here.
- Acting from the dashboard: answering a request, a hand-back or a choice
  from the window (decisions 27, 41 and 57), answering or confirming the
  brief's review (D16), rewriting the brief outside the review exchange, and
  approving intents:
  itd-2610040740122709. The window shows what waits, read only, and where to
  answer it. The auto switch, Mark reviewed and Reverse… show their state
  and name the command or session where each is changed, and change nothing
  from the page (D30). One act is built here instead, under intent decision
  94: answering a hand-back by choosing one of its offered wordings (step 21,
  dcn-2612050959292450), the dashboard's one write. Any other acting waits
  for the ADR's amendment, and any such write is then taken only from the
  owner's checked device, on the
  terms decision 27 sets for answers.
- Other team members: itd-2610040740135705.
- Any project but abcd's own record (decision 13, scope condition 3).
- `site.Build`, `site setup` and `ui.json`: the dashboard neither runs the
  build nor reads or writes the composition (the record review's finding 4).
- A published or static copy of any page (itd-139 is superseded, decision 2).
- Session transcripts (decision 34).
- Any network call the server itself makes (D19).
- A key's share of the budget, which the Spend tile would compare the spend
  against: the key routes' budget is the draft itd-2611011230226453. Until it
  ships, the tile says the spend the launch ledger estimates and is never
  orange.
- The date of the next release cut, which scheduled cuts would set: the draft
  itd-2611301548189679. Until it ships, the tile says what the last dry run
  found and names no date.
- Exporting a lab or an idea to a file, and reading one in on another
  computer: decision 80 draws the button as not built yet, an idea judged in
  private is never exported, and whether a lab may be is a later intent's
  question (D32).

## Design

### How the dashboard is reached, and how a device is identified

The interview settled that the first version is reached through Tailscale
only, that a device on the person's own Tailscale network is let in already,
and that the identity comes from Tailscale's own lookup of the connecting
device, never from a header a local program could write (decisions 4 and 9;
T2). T1 adds the means: loopback only, published by Tailscale Serve.

Reading Tailscale's source for this design (`ipn/ipnlocal/serve.go`,
`proxymap/proxymap.go`, main branch, read 2026-10-04) shows the two cannot
both hold. Serve's reverse proxy reaches a loopback backend from tailscaled
itself, and it does not register that connection in the table tailscaled
keeps for proxied connections (the code carries a TODO saying so), so a
lookup of the backend's peer address names no device. Behind Serve the only
statement of who is connecting is the `Tailscale-User-Login` header, which
any program on the computer can send to a loopback port.

The options, each judged against T1, T2 and the rule that a new dependency
needs the person's sign-off:

1. **Serve to loopback, trusting Serve's identity headers.** Meets T1; fails
   T2 by construction. Rejected.
2. **Serve to a Unix socket readable only by the person.** Close to T1's
   intent, since nothing on the network stack listens; but the identity is
   still a header, so T2 fails for any program the person runs, and the
   sandboxed Tailscale app on macOS has not been shown able to reach a
   socket in the person's folders. Rejected.
3. **`tsnet`, an embedded Tailscale node.** Meets T2 strongly; but it is a
   large new dependency needing sign-off, it adds a second device to the
   tailnet that someone must authorise, and its listener is not loopback
   either. Kept as the fallback if option 4 fails its first-step check.
4. **TLS on this computer's own Tailscale addresses, with Tailscale's
   certificate, and Tailscale's lookup on each connecting address.** The
   listener binds only the computer's tailnet addresses (its 100.64.0.0/10
   and fd7a:115c:a1e0::/48 addresses), serves HTTPS with the certificate
   `tailscale cert` issues for the computer's own name, and asks `tailscale
   whois` about each connection's real peer address, which the tailnet has
   already authenticated. No header is trusted, no Serve or Funnel
   configuration is made, and the standard library suffices (`crypto/tls`,
   `os/exec`).

- **D1 (facilitator, decided; the product thinker confirmed T1's rewording on 2026-10-04, the intent's decision 21):**
  option 4. It is the only standard-library route that meets T2 and the
  ADR's "never from a header", and it keeps T1's ends: nothing answers off
  the tailnet, Funnel is never involved, one package alone listens. It
  changes T1's means, which the product thinker accepted, so step 1 does not
  land until the product thinker confirms T1 reworded as: "Given the
  dashboard runs, when its listeners are enumerated, then it listens on this
  computer's own Tailscale addresses only, over HTTPS with Tailscale's
  certificate, never through Funnel, and a test proves one package alone
  opens a listener." The ADR's interview paragraph is amended to match in
  step 1. Should the product thinker prefer `tsnet` (option 3), the
  dependency is the sign-off and step 1 changes its listener alone.

- **D1a (the product thinker, 2026-10-04, the intent's decision 23): no
  certificate in the first version.** Told that `tailscale cert` publishes
  the computer's tailnet name in the public certificate-transparency logs for
  good, and that Tailscale already encrypts and authenticates every
  connection, the product thinker chose plain HTTP on the computer's own
  Tailscale addresses. Option 4 holds with its TLS removed: the listener binds
  the tailnet addresses only and serves HTTP; the gate and the lookup (D2) are
  unchanged; D4 is retired. The browser labels the page "Not secure", and
  writes are judged by `http.CrossOriginProtection`'s Origin-against-Host
  check (no `Sec-Fetch-Site` over plain HTTP). A certificate stays possible
  later, with the product thinker's consent to the publication.

- **D2 (facilitator, decided): the gate is at the connection, before any byte is sent.**
  On accept, the server checks that the peer address is a tailnet address
  and that the lookup names an untagged node; otherwise it closes the
  connection having sent no byte. So a device off the tailnet, or anything
  reaching the address some other way, gets no answer at all, which is P2
  read literally. Lookups are cached by peer address for 30 seconds and at
  most four run at once; a connection waiting on one counts against the
  connection cap. A tagged node is refused: a tag names a machine, not a
  person, and decision 4 lets in the person's devices. Every untagged node
  the lookup names is let in, whoever's it is, as decision 4's accepted cost
  says.

- **D3 (facilitator, decided): the `tailscale` command is the adapter.**
  abcd does not speak Tailscale's local API itself: how to reach it differs
  between the macOS app, the macOS standalone build and Linux, and the
  command already knows. The command is resolved once at `start`, from
  `PATH` and then the macOS app's bundled command, and refused when it sits
  in a world-writable folder or inside the working tree, the conditions the
  plugin hooks already refuse for `abcd` itself. Step 1 records the
  Tailscale version floor its probes established, with the source beside
  the constant.

- **D4 (retired by D1a; kept as written for the later certificate): the certificate is held in memory only.**
  `start` runs `tailscale cert --cert-file - --key-file - <name>` and parses
  both from its output; no key is written to disk. The server fetches it
  again when it is within 14 days of expiry. As with Serve, issuing a
  certificate publishes the computer's tailnet name in the public
  certificate-transparency logs; the docs page says so, and the name is all
  that is published.

Step 1 opens with a dated receipt in the local tier, taken against a real
tailnet before any code: the lookup names a phone's node by its address,
and fails for a non-tailnet address and for a loopback one, on macOS (app)
and Linux. No certificate is requested (D1a). If the lookup does not behave so, step 1 stops and the choice goes back to the
product thinker with option 3.

### The `dashboard` verb

- `abcd dashboard start [--port N]`: refuses outside a managed checkout,
  when a dashboard already runs on this computer (one per computer, D5),
  when Tailscale is not running, when the port is one Tailscale's own Serve
  or Funnel configuration names. It
  launches the hidden `serve` as a detached child in its own process group,
  waits on an inherited pipe for the child to report it is listening, then
  fetches its own address through the tailnet with a one-time value only
  this run knows, and only then prints one line:
  "abcd dashboard: open http://<name>:<port> on a device on your Tailscale
  network; anyone on that network can open it. `abcd dashboard stop` stops
  it." If the self-fetch fails, it stops the child and says that the
  address could not be reached from this computer. The default port is 8080.
- `abcd dashboard stop`: reads the run file, checks that its process is the
  one `start` launched (process id, start time and executable, re-read just
  before the signal), sends it SIGTERM, waits for the listener to close, and
  removes the run file. It never signals by name or pattern.
- `abcd dashboard status [--json]` (and the bare verb): whether it runs,
  where, since when, and the devices that opened it in this run, each by its
  Tailscale device name and person.
- `abcd dashboard serve`: hidden; refuses unless its readiness pipe is open,
  so nothing but `start` starts the server (P8, "never starts by itself").
  abcd installs no login item, launch agent or service unit.
- `review` and `confirm` are described under the handback below.

- **D5 (facilitator, decided): one dashboard per computer, as a detached
  child, with its run file under abcd's home.** `start` returning lets the
  person close the Terminal, which "running until stopped" (decision 12)
  needs. The run file and the devices-seen list live at
  `~/.abcd.noindex/dashboard/` through `internal/abcdhome`, as the ADR places
  such state; they name no project content.
- **D6 (facilitator, decided): no device list of abcd's own on the
  tailnet.** A device is let in by being on the person's Tailscale (decision
  4), so it is shut out the same way, in Tailscale; `status` lists who
  opened the dashboard so the person can see whom to remove, and the docs
  page says how. Revocation from the computer (decision 5) belongs to the
  home-network draft, where abcd itself lets devices in.

### The server

One `http.Server` on the gated listener, in `internal/surface/dashboard`:

- Host check first: a request whose `Host` is not the computer's tailnet
  name (with or without the port) is answered 421 before any handler runs,
  which defeats a page that rebinds a name to this address.
- Limits: `ReadHeaderTimeout` 5 s, `ReadTimeout` 15 s, `WriteTimeout` 30 s
  (lifted per stream through `http.ResponseController` for live updates
  alone), `IdleTimeout` 60 s, `MaxHeaderBytes` 16 KiB, request bodies capped
  at 64 KiB with `http.MaxBytesReader`, at most 32 open connections.
- Every response carries `Content-Security-Policy: default-src 'self';
  script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self';
  object-src 'none'; base-uri 'none'; form-action 'self';
  frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: no-referrer`, `Cache-Control: no-store`,
  `Cross-Origin-Opener-Policy: same-origin` and, from step 10, which serves
  the first script, `Cross-Origin-Resource-Policy: same-origin`.
- Routes are a fixed table. Records are found by id in the snapshot; brief
  chapters by key in the snapshot's chapter table; a private row by its key
  in the snapshot's store table; the page, the stylesheet and the one script
  are embedded in the binary and served by fixed name. No handler joins a
  request path onto a folder. The table: `GET /` (the board page),
  `/dashboard.css`, `/dashboard.js`, `/board.json` (the board model, D18),
  `/events` (the live stream, D8), `/item/<id>.json` (one record, P3),
  `/brief.json` (the brief's contents), `/brief/<part>/<chapter>.json` (one
  chapter), `/computer.json` and `/computer/<store>/<key>.json` (the private
  stores, D22), and `/self-check` (step 1).
- The only route that accepts anything but GET is the hand-back answer
  (step 21, dcn-2612050959292450), added only by the change that amends the
  ADR in the open for it. The brief review's submit, `POST /reviews`, is not
  built (step 18, dcn-2612050937559614): the brief is read only here.

- **D7 (facilitator, decided): identity before content.** The steps put the
  gate in step 1 and the first project content in a later step, the reverse of the
  outline the planning suggested (pages, then Tailscale), so that no build
  of the dashboard ever serves the record to an unidentified connection,
  including one from another account on the same computer.

### The board: one page, two views

The server answers `/` with one fixed page: the board's frame, its four
corners and its sections, empty. Its one script, `/dashboard.js`, reads the
board model, `/board.json`, and draws every section into the frame; its one
stylesheet, `/dashboard.css`, lays it out. Both are embedded in the binary,
the icons are inline SVG symbols in the page, and nothing is loaded from
anywhere else.

- **D17 (facilitator, decided): the board is drawn in the browser from one
  model; record prose is drawn on the server.** Round 5's layers grow out of
  what opened them, cover their parent, stack and close one at a time, and an
  agent can be dragged, none of which a page without a script can do. The
  model carries text, numbers and states, never markup, and the script builds
  the page from it with text nodes alone. Prose from the record (an item's
  body, a brief chapter) is the one exception: it arrives already rendered by
  the record site's one renderer (T4, D9) and is placed as the renderer wrote
  it. To reverse: render each section on the server as a fragment and keep
  the script for the layers only; the model's fields stay as they are.
- **D18 (facilitator, decided): one model carries both views, and the server
  never gates by view.** Every load starts as the product thinker (decision
  85), the view is the device's choice after a confirm (decision 83), and
  decision 4 lets every device the gate admits see the dashboard. So each row
  of the model carries the product thinker's words and the facilitator's
  words side by side, with the role it waits on, as the mock-up's data does,
  and the script draws the chosen view's words, orange for what waits on the
  chosen role and grey for the other (decision 46). What the server gates, it
  gates by the Tailscale user the gate named, never by the view: the private
  stores (D22) and, in the acting draft, answers (decision 27). A switch of
  view sends nothing to the server.

Each row of the model has a key the page keys on (a record id, or a stable
key the snapshot mints), the role it waits on (the product thinker, the
facilitator, or none), its state, its words for each view, its times, and
what it leads to. The product thinker's words carry no record handle,
command, path or lane word (P1); a golden test over those fields of the
model refuses any.

### What each view shows

PT is the product thinker's view and TF the facilitator's; what both show
says neither. This is the finished board; which step draws each part, and
why no step draws a control before what it opens, is under the steps' rule
(D34).

**The corners.**

- Top left, Contents (also Alt+Shift+D): two groups, the board's sections and
  then what opens over the board (TF: the decisions timeline; PT: the brief),
  with Switch view… at its foot on every device (D29). It closes on any
  choice (R11).
- Top centre, the island: a solid pill, 480 × 48 on a wide screen (440 wide up
  to 1080 px, 380 up to 860, 250 × 44 on the phone), with the building chip
  (on the phone a pulsing dot) and what is needed of the person looking, with
  a count. A hover only highlights it. A request that arrives while the page
  is open flashes it three times, leaves an amber ring on it until it is
  opened, and is announced to screen readers (decision 55). A click grows
  Waiting on you out of it.
- Top right: Brief (PT), which opens the brief; nothing for TF.
- Bottom left: the view button, hidden on every load (decision 85) until
  Control-C then Control-T (to TF), Control-C then Control-P (to PT), or
  Contents' Switch view… (D29); then it shows the role's face and
  name, and a click opens a menu of the two views and nothing more. A choice
  asks first: two lines naming the role the person takes on this device, on a
  confirm that opens on Cancel (R9).
- Bottom right: Live, a pulsing dot and how long since the last change.

**The status row** (first on the board, untitled for the eye, its heading
kept for screen readers). One row of tiles that never wraps, scrolls inside
its card, snaps to a tile, takes a swipe, and pages with `|< < > >|` at its
top right. Each tile is one of decision 49's four kinds:

- Whose turn (leads to Waiting on you): yours, theirs or nobody's, and the
  oldest wait's age.
- Brief changes (PT) or Reviews owed (TF) (opens): the facilitator's answers
  to the product thinker's review that wait for their confirmation, and the
  oldest's age; amber at five, or once the oldest is a day old.
- Requests (opens): the agents' requests held at the host's prompt, or refused
  by abcd, in the last day, by state; orange for the role that can answer
  while any waits.
- Being built (leads to What's being built): how many, and which.
- Decided without you (PT, opens: the day's decisions on auto in plain words,
  and the history) or Decisions today (TF, leads to the timeline, with how
  many need review).
- Agents (TF, leads to Agents): at work now, and started this session.
- Next release (PT) or Next release cut (TF) (opens): what the last dry run
  found and whether the findings guard blocks the cut.
- Checkout (TF, only says): the repository, the branch, uncommitted changes.
- This branch and Pull requests (TF, lead to the merge queue): the branch's
  pull request, and the open ones and the person's own.
- Model and Context (TF, only say): the model and effort of this project's
  newest session, and the share of its context window used, amber at 80 %
  (D35).
- Usage (only says): the account's five-hour and seven-day windows and when
  each starts again, labelled as the account's, since they count every
  project's sessions; amber at 90 %.
- Spend (only says): this project's launches alone (D35), what keys spent as
  spend, and what the rest would have cost as an estimate, which is no money
  spent; orange for TF while a key is past its share, once shares exist.

An opened tile covers the whole status section (decision 73), solid, with its
✕ at the top left and its links in a fixed foot, and ends with how to read
it: what it says, when it turns amber, where it comes from (in plain words
for PT). Under the row, for TF, the status card's foot holds two lines, auto
as the project's setting and each person's away with its end (decision 78),
and at its bottom right where auto is changed: by hand, in `.abcd/config.json`
on the default branch, which no verb sets today (decision 77, D30).

**What's being built** (a heading, and a legend: stated solid, derived
dashed, tap a dashed mark for its rule). Intents first, then issues, each a
full-width card holding one paged row of item cards of one fixed size (300 ×
250; 258 × 254 on the phone). An item card holds its title (PT's words, or
TF's with its short id), a line on where it stands, a progress bar at its
lower left (step N of M), its computed order as a small dashed badge before
the title, and its pills stacked in its lower-right corner (decisions 65 and
66): one word each, pulsing as R8 says, each with a ? that explains it in the
view's words. The derived marks are dashed and name their rule when tapped
(decision 51): the reverse of a stated link, shown on the other record; a
priority inherited from the intent an issue holds up; the computed order; and
the flow's zones. An orange pill opens
the window. A tap on a card grows it over its whole section (decision 73):
its lanes, each an icon with its number and its stages plan, plan review,
build, review, audit and land, done ones light green with a tick, the active
one pulsing, a held one orange or grey (decision 68); or, by the Lanes or Flow
tool at its top right, the flow (decisions 70 and 76); its facts (its spec
and step, its reservation's footprint, its pull request, where it is now);
and in its fixed foot Its decisions, Show in Agents, Answer what waits or See
what waits, and Read it, which opens the item's record over the card (P3,
D33). The rip-out tool lifts the card out to float over the board until
it is closed (R7).

**Waiting on you.** The island's panel grows out of the pill over the whole
width, 8 px from each edge (6 on the phone), the island's words staying at the
middle of its head, its ✕ at the top left over Contents and its rip-out at
the top right over Brief (decisions 74 and 82). It lists what waits on the
chosen role: a request held at the host's prompt or refused by abcd, with
which agent, what it wanted as its program and sub-command words alone, and
since when (P9, D36); a hand-back that needs a
wording; the facilitator's answers to the product thinker's review; the
questions queued for the person's return; an open finding the release guard
holds; a one-way door abcd held on auto rather than take, which waits on the
facilitator (decision 53, step 6's mark); a key past its share; and, for TF,
the product thinker's review of the brief. Under a line follows what waits on
the other role, grey and read only (P11), then Answered today, folded. An item grows out of its row over the
whole panel, with ← and its buttons in a fixed foot. Ripped out, the panel
floats (560 px wide on a wide screen; on the phone the full width and at most
55 % of the height), names only what waits, stays open while the person
works, and closes only by ✕, Escape or the island.

**The window.** Every orange field, and every grey one read only, opens one
movable window (decisions 41 and 47): ✕ at the top left, a tinted bar to drag
by mouse or finger, a grip that the arrow keys move (Shift moves further),
and its actions in a fixed foot. It shows the request (which agent, its
program and sub-command words, since when, and whether it still waits or
abcd refused it; the redacted command line only on the owner's checked
device, D36) or the
choice (numbered, as a terminal interview lists it, with nothing chosen),
and its foot says where to answer it: in this intent the dashboard takes no
answer (decision 27). For a request that waits on the other role it says in
one line whose it is (decision 84).

**Live.** A pop from the Live corner. Opening it refreshes every section at
once and says when (decisions 60 and 86, D26), then lists the day's history
newest first (decisions, changes, answers), each with Show, which leads back
to what it concerns; an entry that arrives while it is open leaves the others
where they are and shows a button marked newer above them. Its fixed foot's
main button opens the decisions timeline (TF).

**The decisions timeline** (TF; a whole-screen layer, R10). It grows out of
Live, or out of Contents, the agents' foot or the Decisions today tile. Three
counts head it, their numbers 44 px (38 on the phone), each with its filter
under it: decided on auto (High risk, Low risk, All), need your review (All,
Needs review, Reviewed, with All chosen on opening, decision 87) and held for
you (Can undo, Can't undo, All). Its entries are grouped by intent, then by
run: the decision in one line, its grounds with links back into the board,
can undo or can't undo, the steps to reverse it, the files it touched, the
agent, run and intent, and whether it was reviewed and by whom. Each entry's
foot shows Reverse… and Mark reviewed as text that says where each is done,
not as controls: the steps to reverse it, taken in a session, and
`abcd decide --reviewed <dcn-id>`, typed by a person at a terminal (D30,
D39). Each key term carries a ?.

**Agents** (TF). Graph, List and full screen are tools at its top right
(decision 79); a legend (running, waiting, queued or done) ends with a hint
that an agent can be dragged. The graph sits in a window of fixed height (560
px; 520 up to 1080 px wide; 420 on the phone), pans by drag and zooms with +,
− and fit, and in full screen also with the wheel and 0 for fit. This
project's agents alone stand (D35) in columns, session, run, lane, agent,
and on the phone as an indented
flowchart; an edge's line says its state; the inferred edge is dashed and
labelled (decision 51); an agent can be dragged with its links following, or
moved with Alt and an arrow. The list is the graph's text twin. An agent's
details cannot be selected: ✕ at the top left, what it is doing, who started
it and what it started, and in the fixed foot Its decisions, Its reservation
and Copy as JSON. Full screen is the whole screen with the one control that
leaves it (R10). The agents' foot holds Decisions timeline, with the count
that needs review, and Reservations, with its count, which covers the agents
card, or the whole screen in full screen, and lists each reservation's
record, holder, footprint, when it was last renewed and when it lapses.

**Preflights and the merge queue** (TF). Side by side, half the width each and
the same height, three rows to a page; stacked on the phone. Preflights shows
the load gate's slots (how many whole runs at once, who holds one, who
waits): this project's runs each with its branch or lane, its stage and how
long it has run, and anything else at the gate, another project's or another
account's, as a bare count (D35); then the receipts minted, the race gate's
holder on the same terms, and memory against the floor. The
merge queue shows its entries in order with their checks, then the pull
requests: drafts, open ones and those merged today.

**On this computer** (private, decision 34). Labs, ideas judged in private and
worktrees, each a store with its count and two rows to a page; each row opens
read only in the window and closes with OK (decision 64): a lab with what it
tests, what it tried and where it stands (TF also: its question, its pinned
commit and each probe); an idea with its verdict and how it was judged; a
worktree with what it is, what is unsaved and who uses it (TF also: its
branch, its changed files and its receipt). A lab or an idea shows Export as
JSON drawn dashed and disabled as not built yet, with the file's name
(decision 80, D32), the one control D34 exempts. It is served
only to a device checked as this computer's owner's (D22); any other device
sees one line saying that private items show only on the owner's own checked
devices.

**The brief** (PT; a whole-screen layer that hides the island, the view
button and Live, decision 88). ✕ and Contents at the top left, Submit changes
with its count at the top right. The whole brief, chapter by chapter, each
headed with when it changed and when the person last confirmed it and how
many records rely on it (P4). A paragraph edited in place is kept as a
suggestion as it is typed, read as struck and inserted words; Comment, in its
own column beside the paragraph (under it on the phone), opens a comment on
the selected words with an optional kind (question, disagree, out of date); Still
right sits under each chapter. Submit changes, or ✕ with changes in the draft,
lists them by chapter and asks; the confirm opens on Cancel (P10); the
submitted page says where the review is kept.

**The review exchange** (a whole-screen layer that hides every control but its
✕). The review's state, step by step: the product thinker's suggestions and
comments, the submit, the facilitator's inbox, their answers and what was
applied, and the answers back, each thread placed again by its words or shown
as passage changed.

**Nobody waiting.** The island says nobody is needed, and each section shows
its quiet state in one line.

### The interaction rules, and where each holds

| Rule | Where it holds |
|---|---|
| R1 grow from the origin | Waiting on you from the pill; an item from its row; a card from its tile or item; an item's record from Read it; the window from what opened it; every confirm; the sheet; Contents, the view menu, Live, an agent's details, a derived mark's rule and the note from their buttons; the timeline from Live, Contents, the agents' foot or its tile; full screen from its tool; the reservations from their button |
| R2 cover the parent | a card over its section; an item's record over its opened card; an item over Waiting on you; the reservations over the agents card, or over the whole screen in full screen |
| R3 close one layer | Escape and ✕, top layer first: confirm, sheet, comment, pops, item, panel, window, record, card, timeline, reservations, full screen |
| R4 way out top left | every pop, the window, a card, an item's record, Waiting on you and its items (← only), the timeline, full screen, the reservations, the brief, the exchange |
| R5 tools top right | rip-out and Lanes or Flow on a card; rip-out on Waiting on you; Graph, List and full screen on the agents |
| R6 actions in a fixed foot | the window, an item in Waiting on you, an opened card, Live, an agent's details, the sheet, every confirm |
| R7 ripped out stays out | Waiting on you and an opened card: no way back in |
| R8 what works pulses | pills, lanes' stages, the flow's zones and arrows, the agents' graph, the preflight slots, the island's chip |
| R9 a change of view or mode asks | the view switch by button, chord or Switch view…; Submit. Graph or List and Lanes or Flow do not ask; Auto, Allow and Refuse ask too once a later change lets the page act (D30) |
| R10 whole screen hides the rest | the timeline and full screen hide every corner; the brief hides the island, the view button and Live; the exchange hides all but its ✕ |
| R11 a list that leads elsewhere closes | Contents, the brief's contents, the view menu, Live's links |
| R12 plain words, ? for the rest | every line of the page and every confirm (two lines each) |

Every confirm opens on Cancel, and a click lands only once the layer it lands
in has finished growing, as a person's would.

- **D28 (facilitator, decided): motion.** A layer that opens inside its
  origin's space (the panel from the pill, a card over its section, the
  timeline over the screen) is revealed by a clip that starts at the origin's
  box; one that opens beside its origin (a menu, the window, a confirm) moves
  and scales out of it. Closing changes the state at once and leaves a ghost,
  a copy with no ids and no data, that shrinks back into the origin and is
  removed. Each motion ends within 480 ms on an easing curve; under the
  system's reduced-motion setting nothing moves. To reverse: drop the
  motions, which carry no state.

### Layouts: the phone, the tablet and the desktop

The audit checks five sizes: the four the mock-up rounds checked, the phone
at 393 × 852 and the tablet at 1180 × 820, each by finger taps, and the
desktop at 1440 and at 960 wide, by mouse and keys; and a window 800 wide,
by mouse and keys, which falls in the band up to 860 px that none of the four
reaches. The page lays itself out by its own width (container queries), in
four bands:

- above 1080 px: the board as the desktop shows it;
- up to 1080 px: narrower padding, the graph 520 px high, the island 440 wide;
- up to 860 px (a narrow window, checked at 800): On this computer's stores
  in one column, the island 380 wide;
- up to 600 px, the phone: one column; the corners 12 px from the edges;
  tiles 156 × 118 and item cards 258 × 254; the graph 420 px high; the island
  250 × 44 with its chip as a dot; Waiting on you 6 px from each edge, and
  ripped out at most 55 % of the height; the window never taller than the
  room above the bottom corners; Submit changes, the view button and Brief as
  round buttons with a badge for a count; Live 86 px wide without its age;
  preflights and the merge queue stacked; the timeline's counts in one
  column.

Nothing on the phone moves sideways (decision 50, P12). Every card, tile,
item card, chip slot, counter and mark has a fixed width; counters use figures
of equal width; a chip whose words change cuts a long word with an ellipsis;
meters are painted; overlays open over the page and push nothing; a section a
card covers grows downward only; a live redraw touches only what changed and
never replaces what is about to be pressed; a paged row keeps its place; and
the page itself never scrolls sideways at any size. Light and dark follow the
system's setting; tap targets are at least 24 px (WCAG 2.2 AA); every live
change is announced to screen readers.

### One snapshot for every viewer

`internal/core/dashboard` builds an immutable snapshot of the project, and
the server holds the current one behind an atomic pointer that every request
reads. One goroutine rebuilds it when a cheap fingerprint changes, polled
every two seconds: HEAD, and the sizes and modification times of the record
folders, the brief, the run and drain state, the away record, the launch
ledger, the reservation refs as last fetched, the spot-check store's local
ref, the load gate's hold records, and the review store the brief editor writes. Every
machine-wide source is cut to this project as it is read (D35). The snapshot
holds every panel's part of
the board model, read as the table below says, the record graph
(`lint.LoadRecordGraph`, with the issue ledger included), the file dates
(`site.LoadHistory`, reloaded only when HEAD moves), the brief chapter table
with its citation counts, and the reviews with their anchors re-attached.
Every text field passes through the redaction of D20 as the snapshot is
built, so nothing unredacted is held where a handler can reach it.

- **D8 (facilitator, decided): live updates are one event stream per page,
  capped.** `GET /events` sends one `changed` event, carrying the snapshot's
  generation and the sections whose part changed, when the generation moves;
  the page fetches the board model again and redraws only those sections, as
  decision 50 asks. At most 16 streams are open, four per device; one past
  the cap is refused with 503 and the page falls back to fetching the model
  when it returns to the foreground. A connection the gate refuses never
  reaches the snapshot.
- **D26 (facilitator, decided): Live's refresh is a read.** Opening Live asks
  `GET /board.json?fresh=1`, which rebuilds the snapshot through the same
  path as the poll, at most once every five seconds for the whole server,
  and answers with the model and the time it was built. It changes nothing
  in the project and is no write route.

### What each panel reads

Every source is local: a file abcd's own verbs, hooks and sessions write, read
through the reader named. Where a source needs the network (the reservations
on origin, the forge's pull requests), the panel reads the copy a verb last
fetched and says how old it is. A gap names the step that adds the record
through the verb that owns it; until that step lands, the panel says the
thing is not recorded yet.

| Panel | Source today: verb, reader, where | Gap, and the step that fills it |
|---|---|---|
| Whose turn | `abcd mode`: `mode.ReadAt`, `.abcd/.work.local/mode` and its open-question marker | none |
| Away (status foot) | `abcd mode`: `autonomy.AwayAt`, `~/.abcd.noindex/away/<root>/record.json` (set by, until) | none |
| Auto (status foot) | the bare board's `landing.ShownFacilitator`, `.abcd/config.json` on the default branch as last fetched | no verb sets it, and the page changes it in no step (D30) |
| Requests (P9) | written by `abcd hook permission-request`: `autonomy.Store.Prompts`, `~/.abcd.noindex/away/<root>/prompts.json` (outcome, and a summary that keeps only a command's program and sub-command words, never a flag, path, quoted string or assignment, while away or a run is going), the one source `/board.json` takes (D36); `.abcd/.work.local/permission-prompts.jsonl` (the agent's type, and the command line redacted, read by no verb today), served only as a private row (D36) | the away store names no agent, and no entry names its run or lane; a waiting prompt is never closed: step 7 |
| Questions queued for the person's return | `abcd mode queue`: the away record's queue | none |
| Hand-backs | written by `abcd drain`: the live drain's `HandBacks` in `.abcd/.work.local/run/drain.json` (the whole state's reader is unexported; step 11 exports a read-only one); and the hand-backs this checkout routed, ended drains' included, in the `handbacks/` folder of the spot-check store's local copy, the ref `refs/abcd/spotcheck`, read with git from the local ref alone, never fetched, so D19 holds (the store exports no reader; step 13 exports a read-only one) | the candidate wordings the lane's judge proposed are kept in neither: step 8 keeps them in the drain's state only |
| Answered today | none | answers abcd takes are not recorded: step 8; an answer at the host's own prompt is not seen by abcd, and shows only as a wait that ended |
| Brief changes, Reviews owed | the review store (D14), written by the brief editor | read in step 19 (step 18 not built, dcn-2612050937559614) |
| Being built, lanes, stages, flow | `abcd build` and `abcd implement`: `loop.ListRuns` and `loop.ReadState` (no network), `.abcd/.work.local/run/<run>/state.json`, its `control.json`, and the drain's lanes; plan and plan review from the run's auto-plan record, review from validation, audit from the validator's audit | none; `abcd implement status` is never called, since it renews reservations and pushes |
| Intents, issues, specs | the board, `abcd intent`, `abcd capture`: `lint.LoadRecordGraph`, `intent.Load`, `spec.Load`, `spec.ReadSteps`, the committed record folders | none |
| Computed order | the bare board's `statusblock.Read` with `intent.PickLess` | none |
| Reverse link (derived) | the reverse of each stated `blocked_by` or `builds_on` edge of the record graph, drawn on the other record | none |
| Inherited priority (derived, decision 51) | the ledger records no priority field; an issue a stated link shows holding an intent takes that intent's place in the computed order | none; the mark names that rule |
| Decisions, Decisions today, the timeline | `abcd decide`: `decisions.ReadListing`, `.abcd/work/decisions/` (id, slug, date, one line); the automated facilitator's decisions in the spot-check store's `decisions/` folder, from the same local ref, never fetched, through step 13's reader, read and served by step 15 | door, risk, reversal, files, agent, run and intent, taken on auto, reviewed and by whom: step 6 |
| Agents | `abcd agents`: `runner.ReadLedger`, `~/.abcd.noindex/agents/`; a run's `control.json`; live sessions from `occupancy.Live`, their names from `~/.abcd.noindex/sessions/`; all three hold every project's, and are cut to this one (D35) | none; the tree is session, run, lane, agent by each launch's orchestrator, run and lane, and an agent the host starts itself shows as its launch's one placeholder; the inferred edge is two reservations' overlapping footprints (derived) |
| Reservations | `abcd peers` and `abcd status`: `claim.View` (disk only) and `claim.LastFetched`, the refs `origin/abcd-reserved/*` as last fetched | none; the layer says when they were fetched |
| Preflights | `abcd implement load`: `implement.CheckLoad`, `implement.PreflightSlots`, `implement.ReadWholeRunMarkers`, the waiters from the process table (`machineload.QueueAhead`, `RaceAhead`), the hold records `~/.abcd.noindex/load-wait*.json` (their reader is unexported; step 14 exports a read-only one), the receipts through `landing.Receipt`; every one but the receipts is machine-wide, and other accounts' runs are in the process table too, so each is cut to this project and the rest is counted (D35) | none |
| Merge queue, This branch, Pull requests | none local: the live state needs the forge; the landings cache keeps merged pull requests only | step 5: `abcd implement heartbeat` records the queue's entries and checks and the open pull requests |
| Checkout | `gitutil.StatusContext` | none |
| Model, Context | written by `abcd statusline`: context only, `~/.abcd.noindex/fill/<session>.json`, one file per session of every project | model, effort and the root commit of the session's checkout, so the newest session whose file names this root commit is read (D35): step 3 |
| Usage | none kept | the account's five-hour and seven-day windows and when each starts again: step 3 |
| Spend | `abcd agents`: `runner.ReadLedger`'s totals over this project's launches alone (D35): `SpendByKey`, money a key spent, shown as spend, and `EstimateUSD`, what the rest would have cost, shown as an estimate and never as money spent | a key's share: the draft itd-2611011230226453, not this spec |
| Next release cut | `abcd launch --dry-run`: `.abcd/.work.local/logs/launch/<stamp>/preflight.json` (verdict, refusals, gates); `changelog.GuardFindings`; a `rel-v*` reservation through `claim.View` | the cut (next and base tag, its findings) is not in the report: step 4; the date: the draft itd-2611301548189679 |
| Labs | `abcd lab`: `lab.List`, `~/.abcd.noindex/lab/<root>/` | no outcome or running state per probe: a probe's outcome is derived from its exit file and drawn dashed, and one with none reads as not finished |
| Ideas judged in private | none: only rendered Markdown under `~/.abcd.noindex/ideas/<root>/` | step 9: `abcd ideate list` reads them, and `ideate record` keeps the verdict's fields beside the Markdown |
| Worktrees | `abcd ahoy worktree list`: `worktree.List` with no forge (git only); ahead and behind from git; changes from `gitutil.StatusContext`; the receipt from `landing.Receipt`; who uses it from `loop.HeldWorktrees` and `occupancy.Live` | none |
| The brief | the brief folder, walked into the chapter table (no exported enumerator exists, and `internal/core/dashboard` keeps its own); `site.LoadHistory` for the dates | `site.ScanBriefCitations`: step 17 |
| An item's record (P3) | `intent.Load`, `spec.Load`, the issue's file; the site's renderer has no exported entry for one document (`renderBody` is unexported) | `site.RenderDocument`: step 12 |

### What the page never serves

- **D19 (facilitator, decided): the server makes no network call of its
  own.** It runs no `git fetch`, no `gh`, no forge or Tailscale API call
  beyond the gate's lookup. Every panel reads what abcd's verbs, hooks and
  sessions already wrote; what comes from the network is the copy a verb last
  fetched, with its age. A test spies on the commands the snapshot runs and
  refuses any that reach a network.
- **D20 (facilitator, decided): one redaction, at the model's edge.** Every
  text field of the model, the record prose included, passes through one
  function before the snapshot holds it: the home folder becomes `~`
  (`fsutil.RedactHome`), the checkout's root a repository-relative path
  (`fsutil.RedactRoot`), a path under abcd's home its `~/.abcd.noindex/`
  form with the root commit as `<root>` (`abcdhome.Display`), a secret in a
  command line or a URL masked (`scanner.Redact`,
  `gitutil.ScrubURLCredentials`), and a control, bidi or zero-width rune
  masked (`termsafe`). A test seeds every source with the test's home path,
  the checkout's absolute root, a root commit and a token, and a second
  checkout of another project with its own paths, and asserts that no
  response carries any of them. Pattern redaction narrows what leaks; it
  cannot prove a command line holds no secret, so no command line reaches
  `/board.json` at all (D36).
- **D21 (facilitator, decided): the script writes text, never markup.** It
  builds every element itself and sets words with text nodes; the one markup
  it places is a record's or a chapter's prose as the renderer returned it.
  The content-security policy forbids inline script, and a test over the
  script refuses `innerHTML`, `outerHTML`, `insertAdjacentHTML`,
  `document.write` and `eval` outside the one function that places rendered
  prose.
- **D22 (facilitator, decided): the private stores go only to the owner's
  checked device.** A device is checked as the owner's when the gate's lookup
  names a person whose Tailscale stable user id equals this computer's own
  user's (step 2), never by a login or a display name. The stores are served
  at their own routes, never in `/board.json`, and every other device gets the
  same one line and nothing of them. What a store shows is this project's
  alone, read from the stores keyed on its root commit (decision 34). The
  check has one residual the intent admits: a raw TCP relay on another of the
  owner's own nodes adds no header and reaches the dashboard as that node,
  which carries the owner's own user id, so whoever sits behind such a relay
  is taken for the owner, private stores included. The docs page of step 20
  says so, with how to see and remove such a relay in Tailscale, and
  `TestDocsPageStatesTheRelayResidual` reads the page for it. Tests:
  `TestPrivateStoresServeOnlyTheOwnersDevice`,
  `TestPrivateStoresAreNotInTheBoardModel`.
- **D35 (facilitator, decided): every machine-wide source is cut to this
  project before the snapshot holds it.** The launch ledger, the live
  sessions, the status line's fill files, the load gate's holds and markers
  and the process table hold the person's other projects, with their
  repository, checkout and absolute folder, and the load gate's waiters can
  be another account's. A row belongs to this project when its checkout is
  this checkout or one of its linked worktrees (the checkouts `git worktree
  list` names, all on this root commit), or, for the status line, when its
  file names this root commit. Every other row at the load gate is a bare
  count, with no path, branch, lane, session, model, cost or process id;
  every other row elsewhere is dropped. Spend sums this project's launches
  alone; Model and Context read this project's newest session; Usage is
  labelled as the account's, since the windows count every project. Tests:
  `TestBoardModelReadsThisProjectOnly`, and `TestNoResponseCarriesAPathOrASecret`
  with a second checkout seeded. To reverse: none is needed for safety;
  widening it would need its own decision.
- **D36 (facilitator, decided): no command line in the board model.** The
  Requests panel, Waiting on you and the window take only the away store's
  summary, which keeps a command's program and sub-command words and never a
  flag, a path, a quoted string or an assignment
  (`autonomy/prompts.go`), and the host's waiting message in its known shape.
  The prompt log's redacted command line is a private row at
  `/computer/requests/<key>.json`, served only to the owner's checked device
  (D22), never in `/board.json`. Test: `TestBoardModelCarriesNoCommandLine`,
  which seeds prompts holding a flag value, a path, a quoted string and an
  assignment and finds none of them in the model. To reverse: none is needed
  for safety; showing more needs a redactor that can prove its output.

Never served, to any device:

- a secret: a token, a key, a password, or a credential in a URL, as far as
  D20's redaction finds one; and no command line at all outside the owner's
  checked device (D36), since no pattern can promise a command line holds no
  secret; nor the content of an environment file;
- another project's or another account's rows from a machine-wide source,
  beyond a bare count at the load gate (D35);
- an absolute path: the home folder, the checkout's root, the root commit's
  key under abcd's home (D20);
- session transcripts (decision 34);
- a private store, to any device but the owner's checked one (D22);
- the product thinker's draft before it is submitted, which never reaches the
  server (D23);
- a file by a path a request names (no route joins a path onto a folder);
- anything to a connection the gate did not let in, a host it does not
  answer, or a request a proxy relayed (step 1, unchanged).

### Record prose

All record prose is drawn by the record site's one renderer, in process. The
site's `Renderer` already renders a document body (`renderBody`, used by the
record pages and by `CheckRecordBody`, both unexported); step 12 exports one
entry, `(*Renderer).RenderDocument(rel, content string) (string, error)`,
which strips the frontmatter and renders the body, and the dashboard calls it
with its own link and image hooks.

- **D9 (facilitator, decided): render in process, never through the build.**
  `site.Build` needs a composition only `site setup` plants, takes minutes,
  and rewrites `ui.json`; the dashboard needs one document at a time. The
  dashboard's link hook maps a link to a record file to the layer that opens
  that record, a link to a brief chapter to that chapter in the brief, keeps
  an absolute `https:` link as a link, and draws every other destination as
  plain text: a repository path, a relative or protocol-relative address, a
  fragment, and any other scheme (`http:`, `javascript:`, `data:` and the
  rest), since no file is served from a path. Test:
  `TestLinkHookDrawsOtherDestinationsAsText`. Its image hook draws
  the alt text: the CSP and the no-path rule leave no route for an image
  file, and the record's prose carries almost none. Its two interface
  strings (the copy button's labels) are the dashboard's own; it reads no
  `ui.json`.

An item's record (P3) opens from Read it in an opened card's foot as a layer
that grows out of the button and covers that card, its section growing to
fit (D33), readable on a phone: for an intent,
its announcement (the press release), its checklist of what done means (the
acceptance criteria), its decisions, the problems linked to it (issues
joined by a typed link or a body mention, each opening its own record) and
the work notes (its spec's body); its other sections follow under one
disclosure. Any other record (an issue, a spec, a decision) is its whole
body. Every id is checked against the record id validators and looked up in
the snapshot; anything else is 404. Rendered prose carries the renderer's
heading ids, so every id it places is given a prefix of its own when a
record or a brief chapter is placed (records from step 12, chapters from step
17, through the same renderer), and the script finds the board's own
elements by references it holds, never by an id a record or a chapter could
also carry. Test: `TestRecordHeadingIdsNeverMeetTheBoards` (fake DOM), over
a record in step 12 and extended to a chapter in step 17.

- **D10 (facilitator, decided): Waiting on you shows, and says where to
  answer.** Each row opens the window read only, with one line naming where
  the answer is given: the asking session, at the host's own prompt, for a
  request; `abcd drain` for a hand-back; `abcd mode back` for what was queued
  for the person's return; `abcd dashboard confirm` or `review` for the
  brief's review; the facilitator's own session for a one-way door held on
  auto, where they take it or leave it and record which with `abcd decide`;
  and the release cut's own steps for a finding its guard holds. A
  question's own text is shown where abcd recorded it (a hand-back's
  question, a queued step) and not where it did not: the open-question marker
  names only the role, and the board's design review settled that the role
  is what can be read (itd-2610031214560142). When nothing waits, the
  section says so in one line.

### The brief

The chapter table is built from the brief folder at snapshot time: each
numbered chapter in each numbered part, plus `00-meta.md`, keyed by part and
chapter file stem. Glossary entries are not chapters. No exported reader
walks the whole brief today, so `internal/core/dashboard` keeps the table
itself. `/brief.json` serves the contents (the parts and their chapters, with
the dates and counts below); `/brief/<part>/<chapter>.json` serves one
chapter, rendered, with the commit and the digest it was rendered from. The
brief layer draws the chapters in order, fetching each as it nears the
screen, and its own Contents lists them and closes on a choice (R11). Each
chapter:

- opens with a heading line giving the day the chapter changed and the day
  the person viewing last confirmed it, or never. The change is the day the
  last commit touched the file, or today, not yet committed, when the working
  tree differs from HEAD. The confirmation is the newest Still right stamp:
  the stamps the review store holds (the brief editor's own draft date is
  the editor's, step 18 not built, dcn-2612050937559614) for the Tailscale person the gate named, matched by
  their stable user id (step 2) and never by the login name.
- says under the heading how many intents and decisions rely on it, folded
  until tapped, opening onto their titles, each opening its record. Round 5's
  mock-up leaves this line out; P4 keeps it. Disclosure is used only for
  these appendages (the citations, the threads list and the passages that
  changed); the chapter's own text is never folded.
- shows its threads in place: the draft's suggestions as struck and inserted
  words, the comments in their own column beside the paragraph (under it on
  the phone), the words they mark highlighted by the CSS highlight API where
  the browser has it, without changing the text; then the submitted threads
  still open, read only, with their state.

- **D11 (facilitator, decided): the citation count comes from a body scan,
  not from `record.json`.** The research summary placed the count in
  `record.json`'s mentions, but that pass reads only record handles (`adr`,
  `itd`, `iss`, `spc`), and no brief chapter is a record node. So
  `ScanBriefCitations` reads intent and decision bodies once each, through
  the same containment root and guarded read as `scanMentions`, and counts
  a record once per chapter for a link resolving to the chapter's file, or,
  for the invariants chapter, for the words "brief invariant <n>".

### The brief's review: the draft, the threads and the submit

Not built on the dashboard (step 18, dcn-2612050937559614): since intent
decision 93 the brief is read only here and the brief editor carries the
draft, the threads and the submit this section describes. Step 19 reads the
reviews the editor submitted, and the field checks below apply to its import.

A paragraph edited in place is kept as a suggestion as it is typed (decision
52): the script compares the paragraph's text with the text the server
rendered, word by word, and draws the removed words struck and the added
words marked, with no mode to switch. Comment, on selected words, takes an
optional text of at most 2,000 characters and an optional kind, question
(the default), disagree or out of date (decision 14); a comment with no text
is a mark (D13). Still right stamps a chapter. Each suggestion, comment and
stamp is one thread of the review; suggestions cover text only (decision
52).

The anchor is taken against the chapter's text as the server renders it
(its visible text with whitespace runs collapsed, the copy buttons left
out), so the server, not the browser, is the authority on where words are;
the chapter's JSON carries that text's commit and digest. An anchor holds
the chapter by its key in the chapter table, the commit (HEAD, and the
SHA-256 of the chapter's bytes as rendered, since the working tree may
differ), the selected words exactly (at most 1,000 characters), up to 32
characters before and after them, and their start and end offsets. On
submit, the server checks each anchor's words against the chapter as it is
then, by the order below; a thread it cannot place is kept and marked as its
passage changed, never refused, since a draft may wait on the device for
days.

- **D37 (facilitator, decided): a review's fields are checked before
  anything is stored, and name no file.** A thread names its chapter by the
  chapter table's key alone; the server derives the file from the table and
  never reads or writes a file a request body, an imported file or a stored
  review names. One function checks every field of a review, on the submit
  and on the import (D24) alike, and a review is refused whole, with nothing
  stored, when any thread names a chapter the table does not hold, a commit
  that is not a full object name, a digest that is not 64 hexadecimal
  characters, a kind outside the three, or offsets outside the words; when it
  passes the caps under Writes; or when one of the review's own fields is
  outside its shape. The key the page's script mints for a draft is 32
  lowercase hexadecimal characters. The person is two fields: their Tailscale
  stable user id, decimal digits and at most 20 of them, and their login
  name, one word of 1 to 64 characters drawn from ASCII letters, digits and
  `.@_+-`, the shape of a login (an address or a user name), so it holds no
  space, no quote, no control, bidi or zero-width rune, no line break and no
  colon, and cannot carry a sentence. The device is the node's name, a DNS label of 1 to 63
  lowercase letters, digits and hyphens. On the submit the person and the
  device come from the gate's lookup (steps 1 and 2), never from the body;
  on the import they come from the file and pass the same check. The one
  line `abcd dashboard review --apply` prints outside the `untrusted:` frame,
  the credit, reads the login name alone, as `brief review <dbr-id> by
  <login name>`, and `--apply` checks that field again before it builds the
  line, so a store edited by hand puts no other words there and the line can
  never take a trailer's shape; the user id, the device and the key are never
  printed. Tests: `TestReviewIdentityFieldsAreChecked`
  (a login name holding a line break and a trailer-shaped line after it, one
  holding a colon, one holding a bidi rune, one holding a space, one holding
  a non-ASCII letter, one of 65 characters, a device
  outside the label's shape, a user id with a letter, and a key that is not
  32 hexadecimal characters, each refused whole with nothing stored, created
  in step 19 on the import alone, since step 18's submit is not built and the
  review is submitted from the brief editor (dcn-2612050937559614)),
  `TestApplyCreditsOnlyACheckedPerson` (step 19: a stored review whose login
  name was edited by hand to hold a line break, which `--apply` refuses,
  printing no credit line and writing no chapter). To reverse: none is
  needed for safety.

On every snapshot each thread is re-attached against the chapter as it is
now, in this order: by position, when the words at the stored offsets are
the words stored; by the exact words, the prefix and suffix choosing among
several matches and the nearest to the old position winning a tie; by
similar words, the best window of about the same length whose word-level
similarity is at least 0.75; otherwise its passage changed. The stored
anchor is never rewritten; the attachment is computed, so reading writes
nothing. A thread whose passage changed is listed under the chapter with its
old words struck through and its comment or suggestion; nothing deletes a
thread (P5), and the facilitator can attach it again by hand.

- **D12 (facilitator, decided): anchoring as above.** It follows the
  annotation model the 2026-10-04 research recommends (a quote with context,
  a position, the file and the commit) with the order and the never-lose
  rule it found. The 0.75 threshold is a named constant with its fixture
  table, and it is the one number expected to move after use.
- **D13 (facilitator, decided): a comment may have no text.** The
  criterion's marked sentence is then a selection saved as a question with
  nothing written, which still goes to the facilitator.
- **D23 (facilitator, decided): the draft stays on the device until it is
  submitted.** The script keeps the draft in the device's own browser
  storage, keyed by the dashboard's address and the brief's commit, and
  sends nothing of it until Submit changes is confirmed (P10). Where the
  browser refuses storage (a private window), the draft lives in the open
  page alone, and the brief says so in one line. Closing the brief with ✕
  while the draft holds changes opens the same list by chapter and asks, as
  Submit changes does; the confirm opens on Cancel. The device clears a
  submitted draft only once the server answers that it stored the review. To
  reverse: keep drafts on the server, which widens the ADR's write rule
  further.

The store is one folder per review in the main checkout's local tier,
`.abcd/.work.local/dashboard/reviews/<id>/`, the main checkout found as the
banlist already finds it (`banlist.PrimaryWorktreeRoot`). A review's id is
minted by `recordid.Minter` in a family of its own, `dbr`, which is not a
record family. The submit writes the review once: its threads (each with
its chapter, anchor, kind, and comment text or suggested words), the draft's
key, the person (their stable user id and login name) and the device the
gate named, each checked as D37 says, and the time. Each answer, confirmation and
application the verbs record afterwards is a file of its own beside it.
Every file is made with an exclusive create, and nothing rewrites one; a
thread's state (open, answered, confirmed, declined, applied, resolved) is
computed from the files. At most 50 open reviews and 1,000 open threads are
held; past that the submit is refused, and the brief says the facilitator
has many to read first.

- **D14 (facilitator, decided): the review store is its own folder in the
  main checkout's local tier, and closed reviews stay there.** The main
  checkout, because the facilitator's session may run in a linked worktree
  of the same checkout, which `git worktree remove` deletes with its local
  tier; never `.abcd/.work.local/reviews/`, which holds the intent audit's
  requests and findings. Reviews do not graduate into a committed file: the
  words are the product thinker's own and abcd's repository is public; the
  public trace is the brief change the facilitator's pull request makes. To
  reverse: move the folder; nothing else names it.
- **D24 (facilitator, decided): across machines, one exported file.** On the
  computer that runs the dashboard, `abcd dashboard review --export <id>`
  writes the review and its answers as one file, `<id>.abcd-review.json`, in
  the main checkout's local tier unless the person names a path, and
  `--import <file>` on another computer reads it into that checkout's store;
  the answers travel back the same way (decision 71). Nothing goes on a
  branch of the project's remote. The file holds the review's words and
  anchors and no absolute path, through the same redaction as D20. The
  import checks the id's shape (the `dbr` family's) before it names any
  folder, decodes strictly (`jsonstrict.Decode`), keeps the submit's caps,
  checks every thread and the review's key, person and device as D37 does,
  and refuses an id already held with different content. Tests:
  `TestReviewIdentityFieldsAreChecked` (D37), and
  `TestImportRefusesATraversingID`, with an id that
  climbs out of the store, an id of another family, and a file past the
  caps.

### Writes

The one write route is the hand-back answer (step 21,
dcn-2612050959292450). It accepts only JSON (`application/json`, decoded with
`jsonstrict.Decode`, so an unknown field is refused) holding four fields:
the hand-back's id, its routed time, the chosen wording's number and the
digest of the wording the page drew, each checked to its shape before
anything is read: the id in the drain's hand-back id shape, the routed time
as RFC 3339 in UTC, the number a small positive integer within the offered
count, and the digest 64 lowercase hexadecimal characters of SHA-256 over
the wording's bytes. The id is looked up only among this checkout's
hand-backs that still wait, never as a path. It accepts it only from the computer owner's checked device (step 2, D39),
through the gate's own Tailscale lookup (D2), and only through Go's
`http.CrossOriginProtection`, which over plain HTTP judges by the request's
Origin against its Host (D1a). Its body stays within the server's 64 KiB
cap. The server re-reads the offered wordings from its own store and refuses
the answer unless the page's digest equals its own digest of the wording it
holds under that number and routed time, so the answer is bound to the
wording the page drew; it stores no text the page sent. The answers log line
carries the checked person, by stable user id and login name, beside the
role, each checked to D37's shape before the append, so the line still holds
no free text. It takes the answer once: the check that the hand-back still waits
and the append to the answers log both run under the log's lock. The route
is added only by the change that amends adr-2610032150581128 in the open for
it, and in that change the ADR's sentence naming notes and Still right as
the only writes names this route instead, since decision 93 moved notes and
Still right to the brief editor. The brief review's submit, `POST /reviews`,
is not built (step 18, dcn-2612050937559614).

### The exchange: from the submit to the brief's change

A submitted review reaches the facilitator by two counts-only lines, on the
inbox's pattern:

- the session-start hook prints to the session, when any wait, how many
  threads wait for the facilitator's answer and how many answers wait for
  the product thinker's confirmation, naming `abcd dashboard review`;
- the board's facilitator rows gain the same two counts beside its inbox
  row; the product thinker's view of the board carries no such line
  (itd-2610031214560142, decision 6).

`abcd dashboard review` hands back the oldest open thread, one at a time:
the chapter, the words as they now stand (or the old words, when its passage
changed), the kind, and the comment or the suggestion, under an `untrusted:`
line, as the inbox frames a report. The facilitator gives one of decision
52's four answers: accept (`--accept`), accept with a change
(`--accept-with <text>`), decline with a reason (`--decline <reason>`), or
ask (`--ask <question>`); or later (`--later`, which leaves it queued and
asked again next session). A thread whose passage changed is attached again
by hand (`--attach <words>`). A Still right stamp is acknowledged
(`--acknowledge`) and resolves, since the tap is itself the product
thinker's confirmation. In a Terminal the verb asks through the
plain-Terminal question layout; with `--json` the plugin page asks one
question at a time.

The answers then show on the product thinker's dashboard (the Brief changes
tile and Waiting on you) and are counted in their next session's greeting.
`abcd dashboard confirm` hands back the oldest answered thread, quoting the
words, the thread and the answer; the product thinker answers yes, no or
later. On no, the thread returns to the facilitator with the refusal in its
history. On yes, it is confirmed, and nothing in the brief has changed yet.

`abcd dashboard review --apply <id>`, in the facilitator's session, applies a
review's confirmed suggestions to the brief in the facilitator's working tree
by a three-way merge of the chapter as the review read it, as it is now, and
as the suggestion has it (decision 52). A conflict is handed to the
facilitator, who keeps the brief's wording, takes the suggestion or writes
their own, through the same verb. The verb writes only the chapter files
the chapter table names, each found by its key (D37), and commits nothing;
it prints the line that credits the product thinker as the review's author,
built from the review's id and its checked login name alone (D37), and the
facilitator commits the change and opens its pull request as any
other. Test: `TestApplyWritesOnlyBriefChapters`, with a stored review whose
chapter key the table does not hold.

- **D15 (facilitator, decided): counts only on the session channel.** A
  session-start hook's output enters the session's context, and a review's
  words came in over a network page that anyone on the tailnet can reach;
  the hook's own design already keeps repository-derived words off that
  channel. The words travel only through the review verb, framed as data.
- **D16 (facilitator, decided): answering, confirming and applying happen
  in a session, not on the dashboard,** because answering from the dashboard
  is itd-2610040740122709 (decision 27); the review exchange's layer draws
  each thread's state read only (D31). Nothing in the
  brief changes before the product thinker's yes, and the apply is the one
  thing that changes it then.

### How the steps land

- **D34 (facilitator, decided): no step draws a control before what it
  opens.** A control whose layer, section or record lands in a later step is
  drawn by that later step and not before, so no step ships a button that
  does nothing (wired or it isn't done). Contents lists only what exists, and
  each step that draws a section or a layer adds its entry; a tile is drawn
  by the step that lands what it leads to or opens; a foot gains a button in
  the step that lands the button's target; and a count a gap step supplies
  is drawn once that step has landed. Each step's `needs` names, directly,
  every step whose control it extends or whose layer its controls open:
  step 10 for Contents, the corners and the layer engine, step 11 for the
  status row, step 12 for the opened card's foot, and step 13 for the window,
  the island and Live. One exemption: a control a recorded decision draws
  dashed and disabled, as not built yet, which in this intent is Export as
  JSON on a lab or an idea alone (decision 80, D32). It carries
  `aria-disabled="true"`, no handler, and a label that says not built yet and
  names the file it would write, so it promises nothing it does not do.
  Reverse… and Mark reviewed (step 15) and where auto is changed (step 14)
  are text, not controls (D30), so they hold nothing to press. Test: each
  drawing step's `TestEveryControlLeadsSomewhere` (fake DOM) presses every
  enabled control the step's fixture draws and finds a layer, a section or a
  record behind each; for every disabled control it asserts that the test's
  own list names it with the decision that draws it, that its label says not
  built yet, and that a press changes nothing; a disabled control the list
  does not name fails it. To reverse: none is needed; the rule only orders
  the work.
- **D25 (facilitator, decided): the dashboard reads, and the verb that owns
  a record writes it.** Each gap in the table above is filled by the verb
  whose record it is, in a step of its own that lands before the panel that
  draws it, so the record serves the terminal as well as the page and the
  dashboard never writes a project record. A field a gap step adds is
  optional in its record, so a record written before the step reads as not
  recorded yet. To reverse a gap step: drop the field; its panel falls back
  to its one line.
- **D38 (facilitator, decided): forge text the heartbeat keeps never reaches
  a session.** `abcd implement heartbeat` prints its file's summary and
  every change line to the session that runs it, an away session among
  them, and a pull request's title is anyone's words. So step 5 keeps the
  merge queue and the pull-request listing under a key of their own in the
  heartbeat's file, outside its items and its changes; each title is cut to
  a fixed length and passes `termsafe` before it is stored; and the verb
  prints only counts for them, as D15 does for reviews. Test:
  `TestHeartbeatPrintsNoForgeText`, which stores a title holding an
  instruction and control characters and finds none of its words in either
  of the verb's outputs: the plain lines, and the `--json` shape with its
  `summary`, `changes` and `items` (`internal/surface/cli/implement_heartbeat.go`),
  nor in its notices on standard error. To reverse: none is needed for
  safety.
- **D39 (facilitator, decided while the product thinker is away,
  dcn-2612021747502168): marking a decision reviewed is a person's act,
  typed at a terminal.** `abcd decide --reviewed <dcn-id>` writes its mark
  only when every check below passes, in this order, and writes nothing and
  names the check when one fails. First, the away record for this checkout
  does not hold (`autonomy.AwayAt`), so the session that records decisions
  on auto while the person is away is refused whether or not a run is live;
  a record the read cannot make refuses too, since `AwayAt` fails open and a
  mark must not, and the refusal names `abcd mode back`. Second, the process
  is no part of a run and no agent abcd launched, and no agent host's
  session marker is set: the test `owedAtTerminal` makes
  (`internal/surface/cli/capture_owed.go`), over `owedSessionMarkers` and the
  stage's variables. Third, standard input and standard output are both a
  terminal. Fourth, the verb prints the decision's one line, passed through
  `termsafe` as the listing prints it (`internal/surface/cli/decide.go`), so
  a control sequence in a recorded decision cannot show the person a line
  that is not the record's, and asks for its id, and the person types it back on the terminal; a different answer, an
  empty one or an end of input refuses. No flag supplies the answer, there
  is no `--yes`, and `--json` changes only the output's form. The mark
  records who and when: who is the checkout's git author name
  (`identity.EffectiveIdentity`), as `decide accept` stamps an ADR's
  acceptor, and when is the instant in UTC; the timeline's "by whom" reads
  that name. The name says whose checkout the mark was made in; what makes
  the mark a person's is the four checks, and the record claims no more. The
  line naming the act among `personOnlyActs` (`internal/core/autonomy`) stays
  as prose that routes an away agent's wish to `abcd mode queue`; it is
  advice, and these checks are the enforcement. **Residual:** an agent of the
  same account that forges a terminal, clears the markers and the home it
  reads the away record from, and types the id, or that edits the record file
  by hand, is not told apart by any check a
  process can make, as `owedAtTerminal` says of its own test; such a mark is
  a change to a committed record, so it reaches the default branch only in a
  pull request whose diff shows it and whose commit carries its
  `Assisted-by:` trailer. `--file` takes repository-relative paths only,
  refusing an absolute one and one that climbs out of the repository. Any
  later write from the page (the auto switch, Mark reviewed, Reverse…) is
  taken only from the owner's checked device, on the terms decision 27 sets
  for answers (D30). Tests: `TestDecideReviewedIsAPersonsAct`, one case each
  and nothing written in any refused case: a host session with the away
  record holding and no live run (refused); the away record holding at a
  terminal with no marker (refused); the away record unreadable (refused); a
  run's stage set (refused); a host session marker set at a terminal
  (refused); standard input not a terminal, and standard output not a
  terminal (each refused); the id typed wrong, typed empty, and input ended
  (each refused); a `--yes` flag (refused as unknown); a decision whose line
  holds a control sequence, printed for confirmation with the sequence made
  inert; and at a terminal with
  no marker, no stage and no away record, the id typed back, the mark written
  with the git author name and the instant. `TestDecideFileTakesRepositoryPathsOnly`.
  To reverse (dcn-2612021747502168): drop the terminal and typed-id checks,
  keeping the away and run refusals, which lets a host session mark
  decisions reviewed.

### The browser audit

- **D27 (facilitator, decided): the browser checks run beside the build,
  never in it.** adr-47 keeps Node out of the build and sanctions Playwright
  only in an optional CI job, `site-screenshots.yml`, which gates nothing. The
  dashboard's audit is a second job in that workflow, on its own trigger
  paths (`internal/surface/dashboard/**`), which installs Chromium and WebKit
  and runs `internal/surface/dashboard/audit/audit.js` against a test-only
  fixture server (`TestServeAuditFixture`, a test that serves the board on
  loopback from a fixed model holding every panel's states, and listens only
  in a test file). The required lanes hold the same rules without a browser:
  Go tests over the model and the routes, and fake-DOM tests of the script
  run through `node` when it is installed and skipped when it is not, as
  `internal/surface/session/web` does. Locally the audit runs with `make
  dashboard-audit`, which calls `scripts/dashboard-audit.sh`: it starts the
  fixture server, installs the pinned Playwright and its two browsers into a
  temporary folder outside the repository, as the workflow does, runs the
  audit, and writes its report to the main checkout's `logs/` in the local
  tier. The target is part of no gate: neither `make precheck` nor `make
  preflight` calls it. Each step that changes the page runs it before it
  lands and keeps the report as a dated receipt in the main checkout's local
  tier. The audit drives the phone at 393 × 852 and the tablet at 1180 × 820
  by touch, and the desktop at 1440, 960 and 800 wide by mouse and keys, in
  both engines, and fails on: any sideways scroll of the
  page; any element that moves sideways or changes width by more than 0.5 px
  while the fixture sends live changes (decision 50); a layer that does not
  grow from its origin, cover its parent, close one at a time to the layer
  beneath, or keep its way out at the top right (dcn-2612050825351710)
  and its actions in its foot
  (R1 to R6); a ripped-out layer that goes back in (R7); a confirm that does
  not open on Cancel (R9); a whole-screen layer that leaves another control
  showing (R10); a list that stays open after a choice (R11); a control
  under 24 px; a motion still running after 480 ms; and anything moving
  under reduced motion. To reverse: drop the job; the required tests stand.

### Choices decided while the product thinker is away

The mock-ups leave five choices open. The product thinker is away, so each is
decided here, recorded with its grounds and how to reverse it, and each is
theirs to reverse on their return.

- **D29 (decided while the product thinker is away,
  dcn-2612021650180590): Switch view… is in Contents on every device.** The
  key sequence of decision 85 stays as a shortcut beside it, and the view
  button stays hidden until the first switch. Grounds: a browser on Windows
  or Linux keeps Control-T for a new tab, so the sequence never reaches the
  page there, and a menu entry is reachable by keyboard, pointer, touch and
  screen reader alike. Step 10. To reverse: show the entry on touch screens
  only, and change step 10's tests.
- **D30 (decided while the product thinker is away,
  dcn-2612021650250274): the auto switch, Mark reviewed and Reverse… change
  nothing from the page in this intent.** Each shows its state and names the
  command or session where it is changed. Acting from the page waits for
  adr-2610032150581128 to be amended in the open, and any such write is then
  taken only from the owner's checked device, on decision 27's terms (D39).
  Grounds: each is a write, the auto setting a file committed on the default
  branch that no verb sets, and the ADR lets the page write nothing but the
  one route it names; acting from the page is itd-2610040740122709. Steps 14
  and 15. To reverse: amend the ADR and add the writes as steps. Overridden
  for one act by intent decision 94 (dcn-2612050959292450): answering a
  hand-back by choosing one of its offered wordings is built here as step 21,
  which amends the ADR in the open to name that route; the three controls
  above stay as this decision sets them.
- **D31 (decided while the product thinker is away,
  dcn-2612021650256118): the facilitator answers a brief review in their
  session.** `abcd dashboard review` takes the answers; the page draws the
  exchange read only. Grounds: an answer on the page would be a second write
  route open to every admitted device, and the apply that follows makes a
  pull request, which is outward. Step 19. To reverse: add an answer route
  after amending the ADR, taken only from the owner's checked device.
- **D32 (decided while the product thinker is away,
  dcn-2612021650326908): no export or import of a lab or an idea in this
  intent.** The button stays drawn as not built yet; an idea judged in
  private is never exported, and whether a lab may be is a later intent's
  question. Grounds: no verb does either today, a private verdict is the
  person's alone (decision 34), and a file that carries one off the computer
  needs rules of its own. Step 16. To reverse: draft that intent and point
  the button at its verb.
- **D33 (decided while the product thinker is away,
  dcn-2612021650339711): an item's whole record opens over its card.** Read
  it, in the foot of the opened card, opens the record (P3) in both views as
  a layer that grows out of the button and covers the card, its section
  growing to fit; Escape or its ✕ returns to the card, and a second Escape to
  the board. Grounds: R1 to R3 have a layer grow from what opened it, cover
  the layer it opened from, and close one at a time; a whole-screen layer
  would skip the card it came from and hide the corners, which R10 keeps for
  the timeline, the brief, the exchange and full screen. Step 12. To
  reverse: open the record over the whole screen, and change step 12's
  tests.

## Trust boundary

Each requirement of adr-2610032150581128, where it is enforced, and the test
that proves it. Tests named here are in `internal/surface/dashboard` unless
another package is given.

- **Listens only while started on purpose; never starts by itself.** The
  hidden `serve` refuses without `start`'s readiness pipe; nothing installs
  a login item. `TestOnlyStartStartsTheServer`,
  `TestStopLeavesNothingListening`, `TestStopChecksTheProcessBeforeSignalling`.
- **The dashboard is the only listener abcd has.** A source scan of every
  non-test Go file for `net.Listen`, `net.ListenTCP`, `net.ListenConfig`,
  `tls.Listen`, `http.ListenAndServe` and their kin allows one package.
  `TestOnlyTheDashboardOpensAListener` and `TestListenerScannerIsArmed`, the
  shape of `TestOnlyTheHomeResolverNamesTheHome`.
- **Only the people let in can open it** (on the tailnet, per decision 4,
  the identity from Tailscale's lookup, never a header): the connection gate
  (D2). `TestListensOnTailnetAddressesOnly`,
  `TestConnectionWithoutIdentityGetsNoBytes`, `TestTaggedNodeIsRefused`,
  `TestTailscaleHeadersAreIgnored` (a forged `Tailscale-User-Login` is
  refused, at the connection with a failing lookup and as a relay with a
  passing one, and reaches no route). Two cases decision 4 did not settle
  are refused, as the intent's decisions 89 and 90 rule while the product
  thinker is away (dcn-2612021754185609, dcn-2612021754240259), keeping the
  facilitator's safe default
  ([dcn-2610050000000002](../../../work/decisions/dcn-2610050000000002-decided-without-asking-facilitator.md)). A device shared into the
  tailnet from another account (the lookup's `Node.Sharer` set) belongs to
  someone else and is refused at the connection with no byte, like a tagged
  one: `TestASharedInNodeIsRefused`, and `TestWhoIsReportsASharer`
  (`internal/adapter/tailscale`). A request another of the person's nodes
  relays with its own Serve, or puts on the open internet with Funnel,
  comes from that node, which the lookup names as the person's; it is
  dropped with no byte, before the host check, when it carries any header
  only a proxy adds: the ones Tailscale's Serve and Funnel set
  (`X-Forwarded-Host` on every proxied request, `X-Forwarded-For`,
  `X-Forwarded-Proto`, `Tailscale-Funnel-Request`, `Tailscale-User-Login`,
  `Tailscale-User-Name`, `Tailscale-User-Profile-Pic`,
  `Tailscale-Headers-Info`, `Tailscale-App-Capabilities`; read from
  `ipn/ipnlocal/serve.go` at tailscale commit 9128778b6515 and Tailscale's
  Serve documentation, 2026-10-05), any other `Tailscale-` or
  `X-Forwarded-` header, `Forwarded` and `Via`:
  `TestARelayedRequestIsRefused`. **Residual:** a raw TCP relay (Serve's
  TCP forwarding; with the PROXY protocol turned on, Go's HTTP server
  answers the preamble 400 Bad Request and serves nothing) adds no header and reaches the
  dashboard as the relaying node itself, so it cannot be told apart from
  that node opening the dashboard and is let in like it. This computer itself, at one of the listening
  addresses, may make `start`'s single-use self-check and nothing else, and
  is refused before any lookup once it has answered (D7: another account on
  the same computer, or a Serve or Funnel configured after `start`):
  `TestThisComputerIsRefusedOnceTheSelfCheckAnswered`.
- **What the page may change**: a hand-back's answer alone, chosen from its
  offered wordings, through one route, once the ADR names it (step 21,
  dcn-2612050959292450); before step 21 no route writes, and the brief's
  review is not written here (step 18 not built, dcn-2612050937559614).
  `TestOnlyTheAnswerRouteWrites` enumerates the route table.
- **Nothing leaves the person's devices**: no third-party script, font or
  tracker. `TestPagesLoadNothingFromOffTheHost` parses the page, the
  stylesheet and the script for anything loaded and refuses an absolute or
  protocol-relative address; `TestSecurityHeadersOnEveryResponse` holds the
  CSP, and from step 10 `Cross-Origin-Resource-Policy: same-origin`, on
  every route; `TestLinkHookDrawsOtherDestinationsAsText` (D9).
- **Nothing served carries a secret or an absolute path** (D20).
  `TestNoResponseCarriesAPathOrASecret` (`internal/core/dashboard` and
  `internal/surface/dashboard`) seeds every source with the test's home
  folder, the checkout's absolute root, the root commit's key, a token and a
  second checkout of another project, then walks every route as an admitted
  device and refuses any of them in any response.
- **No command line outside the owner's device** (D36).
  `TestBoardModelCarriesNoCommandLine`,
  `TestRequestCommandLineServedOnlyToTheOwner`.
- **Nothing of another project or another account** (D35).
  `TestBoardModelReadsThisProjectOnly`.
- **A review names no file, and its fields are checked before anything is
  stored** (D24, D37). `TestReviewIdentityFieldsAreChecked` (on the import,
  step 19), `TestImportRefusesATraversingID`, `TestApplyWritesOnlyBriefChapters`,
  `TestApplyCreditsOnlyACheckedPerson`.
- **Words from the forge or the network never reach a session** (D15, D38).
  `TestSessionStartGreetingCountsOnly`, `TestHeartbeatPrintsNoForgeText`
  (`internal/surface/cli`, the plain output and `--json` alike).
- **A review mark is a person's act** (D39): refused while the away record
  holds, in a run, from an agent abcd launched or a host session, and off a
  terminal, and written only once the person types the id back.
  `TestDecideReviewedIsAPersonsAct` (`internal/surface/cli`).
- **The server reaches no network of its own** (D19).
  `TestSnapshotMakesNoNetworkCall` runs the snapshot with a command spy and
  no network, and refuses any `git fetch`, `gh` or forge call.
- **The page writes no markup from data** (D21). `TestScriptSetsNoMarkup`
  scans the embedded script; `TestRecordTextIsDrawnAsText` (fake DOM) feeds
  a record title and a thread holding markup and finds only text nodes.
- **A private store reaches the owner's checked device alone** (decision 34,
  D22). `TestPrivateStoresServeOnlyTheOwnersDevice`,
  `TestPrivateStoresAreNotInTheBoardModel`,
  `TestOwnerCheckUsesTheStableUserIDNotTheLogin`
  (`internal/adapter/tailscale`). Session transcripts are read by no route:
  `TestNoRouteReadsTranscripts`. The residual D22 names, a raw TCP relay on
  another of the owner's nodes, is said on the docs page (step 20),
  `TestDocsPageStatesTheRelayResidual`.
- **A view grants nothing** (decisions 48 and 83, D18). The server never
  reads the chosen view; `TestTheViewIsNeverSentToTheServer` (fake DOM)
  switches the view and counts no request.
- **Listens on this computer alone unless an address is chosen; never every
  address; the start line names every address; abcd checks it can reach
  itself.** Under D1 the addresses are the computer's own tailnet addresses,
  never the unspecified address. `TestListensOnTailnetAddressesOnly`,
  `TestStartLineNamesAddressAndWhoCan`, `TestStartChecksItCanReachItself`.
- **Letting a device in is its own step, with a single-use link**: the
  home-network draft itd-2610040740108331; on the tailnet a device is let in
  by Tailscale (decision 4).
- **A device let in holds a session abcd can list and revoke; pages are
  never cached.** No-store on every response, in
  `TestSecurityHeadersOnEveryResponse`. Sessions and revocation from the
  computer are the home-network draft's (D6); `status` lists the devices
  seen, in `TestStatusListsDevicesSeen` (`internal/surface/cli`).
- **A device not let in sees nothing and its requests read nothing from the
  project.** The gate runs before TLS, and the snapshot is reached only from
  a handler. `TestConnectionWithoutIdentityGetsNoBytes` counts snapshot
  reads through a spy and expects none.
- **Only the expected host names are answered, before anything is read.**
  `TestUnexpectedHostIsRefusedBeforeAnyRead`.
- **Timeouts, size limits, a cap on live updates, one shared reading.**
  `TestServerLimits`, `TestLiveUpdateConnectionsAreCapped`,
  `TestOneSnapshotServesEveryViewer`.
- **Drawn by the one renderer from records looked up by id; no file served
  from a requested path; CSP self only; no framing.**
  `TestPagesRenderThroughTheSiteRenderer` (`RenderDocument` equals the
  record page's body for a fixture, in `internal/core/site`),
  `TestRecordsAreLookedUpByIDOnly` (traversal and encoded paths are 404 and
  open no file), `TestSecurityHeadersOnEveryResponse`.
- **Nothing is changed over plain HTTP.** Under D1a the dashboard serves
  plain HTTP, so the requirement reads: nothing is changed except by a
  connection the gate let in, through cross-origin protection.
  `TestWritesNeedTailnetIdentity` (step 1: no write route exists, and a write
  from a connection the lookup did not name gets no byte),
  `TestWritesNeedCrossOriginProtection` (step 21). `TestPlainHTTPIsNeverAnswered`
  was written for the TLS listener and is retired with D4.
- **On the local network: foreground, idle stop, Wi-Fi warning; running
  unattended only behind Serve.** The home-network draft. Under D1 nothing
  is published through Serve or Funnel at all; `start` refuses a port a
  Serve or Funnel configuration names, in `TestStartRefusesAServedPort`.
- **Pairing state lives under abcd's home.** The run file and the devices
  seen do, through `internal/abcdhome`, held by its existing boundary test.
- **Reviews in the checkout's local tier until reviewed** (T7, D14): kept
  by the brief editor, which writes the review store; this dashboard only
  reads it (step 18 not built, dcn-2612050937559614).
- **The session channel carries counts only** (D15).
  `TestSessionStartGreetingCountsOnly` (`internal/surface/cli`) stores a
  review holding an instruction and asserts stdout carries none of its words.

## How each acceptance criterion is met

Browser checks below are the audit's (D27), at the phone, the tablet and the
desktop, in Chromium and WebKit.

- **P1** (what waits, then what is being built and the next few, in plain
  words): steps 11, 12 and 13. `TestProductThinkersWordsCarryNoHandles`
  (golden over the model's product-thinker fields: no record handle, command,
  path or lane word), and the browser check that the island, the status row
  and the first row of what is being built are on the phone's first screen;
  the dated receipt from a phone on the tailnet in step 20.
- **P2** (off the tailnet nothing answers): step 1, D2.
  `TestConnectionWithoutIdentityGetsNoBytes`, and the receipt from a phone
  off the tailnet in step 20.
- **P3** (the whole private record behind an item): step 12.
  `TestItemRecordShowsTheWholePrivateRecord`, `TestRecordsAreLookedUpByIDOnly`.
- **P4** (each chapter laid out for a phone, with its dates and reliance,
  folded): step 17. `TestBriefChapterHeading`, `TestBriefCitationCounts`, and
  the browser check of a chapter at the phone size.
- **P5** (a comment stays attached, or is shown struck through): the brief editor, not this dashboard, since step 18 is not built (dcn-2612050937559614).
- **P6** (what was touched reaches the facilitator's next session one at a
  time; the answer comes back; the brief waits for a yes): step 19.
  `TestReviewHandsBackOneThreadAtATime`, `TestAnswersReachDashboardAndSession`,
  `TestBriefUnchangedUntilConfirmed`.
- **P7** (Still right shows today and goes to review like any comment): the date
  in the brief editor, not this dashboard, since step 18 is not built (dcn-2612050937559614); step 19 for the review. `TestStillRightResolvesOnAcknowledgement`.
- **P8** (one start line; stop answers nothing; never starts by itself):
  step 1. `TestStartLineNamesAddressAndWhoCan`,
  `TestStopLeavesNothingListening`, `TestOnlyStartStartsTheServer`.
- **P9** (requests held at the host's prompt, or refused by abcd, listed in
  what waits with the agent, the want, the time and the state): steps 7 and
  13. `TestPromptRecordNamesTheAgent`, `TestWaitingPromptClosesWhenItsSessionMovesOn`
  (`internal/core/autonomy`), `TestWaitingOnYouListsHeldAndRefusedRequests`,
  `TestBoardModelCarriesNoCommandLine` (the want as program and sub-command
  words alone, D36).
- **P10** (closing the brief lists the changes by chapter and asks, on
  Cancel; nothing leaves the device before): the brief editor, not this dashboard, since step 18 is not built (dcn-2612050937559614).
- **P11** (what waits on the other role is never orange and opens read
  only): step 13. `TestOtherRolesWaitIsNeverOrange` (model),
  `TestOtherRolesRequestOpensReadOnly` (fake DOM), and the browser check in
  both views.
- **P12** (nothing on the phone moves sideways or changes width; no sideways
  scroll): step 10 for the rules, and every step that draws a section for its
  own. `TestRedrawKeepsWhatIsAboutToBePressed` (fake DOM), and the browser
  check's 0.5 px bound under live changes at the phone size.
- **P13** (Escape or ✕ closes one layer, back into its origin): step 10 for
  the layer engine and the layers it draws, and each step that draws a layer
  for its own. `TestLayersCloseOneAtATime`, `TestEveryLayerClosesTopLeft`
  (fake DOM), and the browser check over every layer the step draws.
- **P14** (every load is the product thinker's view with no view button):
  step 10. `TestViewStartsAsProductThinker` (fake DOM), and the browser check
  on a fresh load at every size.
- **P15** (a switch asks on a two-line confirm that opens on Cancel, and
  nothing changes before the confirm): step 10. `TestViewSwitchAsksFirst`,
  `TestConfirmOpensOnCancel` (fake DOM), and the browser check of the chords,
  the click and Switch view… on every device (D29).
- **P16** (after a confirmed switch, that device counts, colours and names
  what waits on the chosen role, and no other device changes): step 13.
  `TestChosenRoleDrivesTheIslandAndWhoseTurn` (fake DOM),
  `TestTheViewIsNeverSentToTheServer`, and the browser check with two pages
  open in different views.
- **T1** (listeners; one package listens): step 1, as reworded under D1.
- **T2** (identity from Tailscale's lookup, never a header): step 1; the
  stable user id from the same lookup in step 2.
- **T3** (host names, timeouts, caps, one snapshot, capped live updates):
  step 1 for the first three, step 11 for the last two.
- **T4** (one renderer, by id, no path, CSP, nothing off the host): step 10
  for the page, its script and stylesheet, step 12 for the renderer.
- **T5** (writes only from a tailnet device the gate let in, with
  cross-origin protection; reworded by decision 23): step 21, the one write
  route, narrowed to the owner's checked device (D39).
- **T6** (anchored by quote, offsets and commit; a thread whose passage
  changed kept): the brief editor, not this dashboard, since step 18 is not built (dcn-2612050937559614).
- **T7** (in the local tier until reviewed): the brief editor, not this dashboard, since step 18 is not built (dcn-2612050937559614).

## Decisions taken in this design

D1 to D28 and D34 to D39 above are the facilitator's, each with its reason
beside it. D1 alone changed something the product thinker accepted (T1's
means), and they confirmed it (the intent's decision 21). D16 restates
decisions 27 and 52 rather than adding to them; D17 to D28 carry the fifth
round of mock-ups into the build; D34 orders the steps; D35 to D39 bound
what the page serves and what the gap steps store, and D39, which makes a
review mark a person's act typed at a terminal, is recorded with its grounds
and how to reverse it (dcn-2612021747502168). D29 to D33 settle the
five choices the mock-ups leave open; each is decided while the product
thinker is away, is recorded as the decision it names, and is theirs to
reverse.

## Open Questions

_All resolved: the five choices the mock-ups leave open are D29 to D33 above,
decided while the product thinker is away (dcn-2612021650180590,
dcn-2612021650250274, dcn-2612021650256118, dcn-2612021650326908,
dcn-2612021650339711), each theirs to reverse._

## Footprint

- packages: internal/surface/dashboard, internal/core/dashboard, internal/adapter/tailscale, internal/core/site, internal/surface/cli, internal/core/statusline, internal/core/launch, internal/core/autonomy, internal/core/landing, internal/core/decisions, internal/core/implement, internal/core/implement/loop, internal/core/ideate, internal/core/spotcheck, scripts, Makefile, commands/dashboard.md, commands/decide.md, commands/drain.md, commands/ideate.md, commands/implement.md, .github/workflows, docs/how-to, docs/reference, .abcd/development/brief/02-constraints, .abcd/development/brief/04-surfaces, .abcd/development/brief/glossary, .abcd/development/decisions/adrs
- tests: TestOnlyTheDashboardOpensAListener, TestListenerScannerIsArmed, TestListensOnTailnetAddressesOnly, TestConnectionWithoutIdentityGetsNoBytes, TestTaggedNodeIsRefused, TestTailscaleHeadersAreIgnored, TestASharedInNodeIsRefused, TestARelayedRequestIsRefused, TestWhoIsReportsASharer, TestThisComputerIsRefusedOnceTheSelfCheckAnswered, TestUnexpectedHostIsRefusedBeforeAnyRead, TestServerLimits, TestSecurityHeadersOnEveryResponse, TestStartLineNamesAddressAndWhoCan, TestStartChecksItCanReachItself, TestStartRefusesAServedPort, TestStopLeavesNothingListening, TestStopChecksTheProcessBeforeSignalling, TestOnlyStartStartsTheServer, TestStatusListsDevicesSeen, TestWhoIsReportsTheStableUserID, TestSelfReportsThisComputersUser, TestOwnerCheckUsesTheStableUserIDNotTheLogin, TestStatusMarksTheOwnersDevices, TestStatuslineKeepsTheLastPayload, TestStatuslineReadsAnOlderFillFile, TestDryRunReportCarriesTheCut, TestHeartbeatRecordsTheMergeQueue, TestHeartbeatRecordsOpenPullRequests, TestHeartbeatPrintsNoForgeText, TestReadHeartbeatAcceptsAnOlderFile, TestDecideRecordsDoorRiskAndReversal, TestDecideStampsTheRunAndIntent, TestDecideMarksDecisionsTakenOnAuto, TestDecideHoldsAOneWayDoorOnAuto, TestDecideMarksReviewed, TestDecideReviewedIsAPersonsAct, TestDecideFileTakesRepositoryPathsOnly, TestReadListingAcceptsTheOlderShape, TestPromptRecordNamesTheAgent, TestWaitingPromptClosesWhenItsSessionMovesOn, TestPromptsReadAnOlderFile, TestAnswersLogRecordsModeBack, TestAnswersLogRecordsAHandBackAnswer, TestHandBackKeepsCandidateWordings, TestIdeateRecordKeepsTheVerdictFields, TestIdeateListShowsThisProjectsVerdicts, TestIdeateListReadsAnOlderVerdict, TestBoardPageIsFixedAndEmbedded, TestPagesLoadNothingFromOffTheHost, TestScriptSetsNoMarkup, TestServeAuditFixture, TestLayersCloseOneAtATime, TestEveryLayerClosesTopRight, TestThemeSwitchesAndStaysOnTheDevice, TestThemeDropsAStoredValueItDoesNotKnow, TestPillOverlayTakesTheWholeWidth, TestViewSwitchOffersOnlyTheOtherView, TestRippedOutStaysOut, TestWholeScreenLayersHideTheCorners, TestListsCloseOnAChoice, TestViewStartsAsProductThinker, TestViewSwitchAsksFirst, TestConfirmOpensOnCancel, TestSwitchViewIsInContentsOnEveryDevice, TestTheViewIsNeverSentToTheServer, TestRedrawKeepsWhatIsAboutToBePressed, TestReducedMotionMovesNothing, TestEveryControlLeadsSomewhere, TestOneSnapshotServesEveryViewer, TestLiveUpdateConnectionsAreCapped, TestLiveRefreshIsARead, TestNoResponseCarriesAPathOrASecret, TestBoardModelReadsThisProjectOnly, TestSnapshotMakesNoNetworkCall, TestNoRouteReadsTranscripts, TestProductThinkersWordsCarryNoHandles, TestOtherRolesWaitIsNeverOrange, TestStatusTilesReadTheirSources, TestReadDrainWritesNothing, TestStatusRowPagesAndNeverWraps, TestOpenedTileCoversItsSection, TestItemRecordShowsTheWholePrivateRecord, TestRecordsAreLookedUpByIDOnly, TestPagesRenderThroughTheSiteRenderer, TestLinkHookDrawsOtherDestinationsAsText, TestBuildingModelReadsRunsWithoutNetwork, TestLaneStagesMapFromTheRunState, TestDerivedMarksNameTheirRule, TestPillsStackAndExplain, TestOpenedCardCoversItsSection, TestRecordOpensOverItsCard, TestRecordHeadingIdsNeverMeetTheBoards, TestRecordTextIsDrawnAsText, TestWaitingOnYouListsHeldAndRefusedRequests, TestBoardModelCarriesNoCommandLine, TestRequestCommandLineServedOnlyToTheOwner, TestHandBacksReadFromTheDrainAndTheLocalRef, TestReadLocalWritesNothing, TestHeldOneWayDoorWaitsOnTheFacilitator, TestWindowSaysWhereToAnswer, TestHistoryListsTodayNewestFirst, TestOtherRolesRequestOpensReadOnly, TestChosenRoleDrivesTheIslandAndWhoseTurn, TestIslandFlashesOnANewItem, TestWindowMovesByKeysAndFinger, TestNewerEntriesWaitAboveTheList, TestAgentTreeFromTheLaunchLedger, TestInferredEdgeFromOverlappingFootprints, TestReservationsReadAsLastFetched, TestPreflightSlotsAndWaiters, TestReadHoldsWritesNothing, TestMergeQueueFromTheHeartbeat, TestStatusFootShowsAutoAndAwayApart, TestStatusFootChangesNothing, TestAgentDragAndAltArrow, TestFullScreenShowsOneControl, TestReservationsCoverTheAgents, TestTimelineGroupsByIntentThenRun, TestTimelineCountsAndFilters, TestDecidedWithoutYouInPlainWords, TestTimelineTakesNoWrite, TestTimelineReadsSpotcheckDecisionsFromTheLocalRef, TestTimelineHidesEveryControlButItsClose, TestPrivateStoresServeOnlyTheOwnersDevice, TestPrivateStoresAreNotInTheBoardModel, TestPrivateStoresReadThisProjectOnly, TestLabProbeOutcomeIsDerivedFromItsExit, TestWorktreeRowsReadGitOnly, TestExportIsDrawnNotBuilt, TestAnotherDeviceSeesOneLine, TestBriefChapterHeading, TestBriefCitationCounts, TestChapterTableRefusesAnUnknownChapter, TestBriefHidesIslandViewAndLive,TestOnlyTheAnswerRouteWrites, TestAnswerNeedsTheOwnersDevice, TestAnswerIsTakenOnce, TestAnswerBodyIsBounded, TestAnswerMatchesAnOfferedWording, TestAnswerRecordsTheProductThinkersChoice, TestChoiceCanBeLeftUnmade, TestWritesNeedTailnetIdentity, TestWritesNeedCrossOriginProtection,TestReviewIdentityFieldsAreChecked,TestSessionStartGreetingCountsOnly, TestBoardRowCountsReviews, TestReviewHandsBackOneThreadAtATime, TestAnswersReachDashboardAndSession, TestBriefUnchangedUntilConfirmed, TestApplyMergesOnlyConfirmedSuggestions, TestStillRightResolvesOnAcknowledgement, TestExportImportRoundTrips, TestImportRefusesATraversingID, TestApplyWritesOnlyBriefChapters, TestApplyCreditsOnlyACheckedPerson, TestAnswersLogRecordsReviewAnswers, TestExchangeHidesAllButItsClose, TestDocsPageStatesTheRelayResidual; the surface parity test; the browser audit (D27) at the phone, the tablet and the desktop at 1440, 960 and 800 wide, in Chromium and WebKit; dated receipts in the local tier; docs-lint and record-lint clean

## Steps

1. The verb and the gate: start, stop and status, the tailnet listener, the identity check and the hardening
   - criteria: P2, P8, T1 (as reworded under D1), T2, and T3's host names, timeouts and size caps; serves one fixed page naming the person let in and nothing of the project
   - held: until the product thinker confirms T1's rewording (D1); opens with the dated Tailscale receipt, and stops for the product thinker if it fails
   - security review: required before landing (listener, identity, process control)
   - record: adr-2610032150581128 moved to accepted with its interview paragraph amended to D1, and invariant 7 given its inbound clause, in the same change
   - packages: internal/surface/dashboard, internal/adapter/tailscale, internal/surface/cli, commands/dashboard.md, docs/reference, .abcd/development/decisions/adrs, .abcd/development/brief/02-constraints
   - tests: TestOnlyTheDashboardOpensAListener, TestListenerScannerIsArmed, TestListensOnTailnetAddressesOnly, TestConnectionWithoutIdentityGetsNoBytes, TestTaggedNodeIsRefused, TestTailscaleHeadersAreIgnored, TestASharedInNodeIsRefused, TestARelayedRequestIsRefused, TestWhoIsReportsASharer, TestThisComputerIsRefusedOnceTheSelfCheckAnswered, TestUnexpectedHostIsRefusedBeforeAnyRead, TestServerLimits, TestSecurityHeadersOnEveryResponse, TestWritesNeedTailnetIdentity, TestStartLineNamesAddressAndWhoCan, TestStartChecksItCanReachItself, TestStartRefusesAServedPort, TestStopLeavesNothingListening, TestStopChecksTheProcessBeforeSignalling, TestOnlyStartStartsTheServer, TestStatusListsDevicesSeen, each against a fake `tailscale` on PATH and watched fail first; the surface parity test with the new page; the command reference regenerated
   - needs: none
   - landed: f7fe95d79, 77ca9b27a
2. The stable user id: whose a connecting device is, and this computer's own user
   - criteria: T2's lookup carries the person's stable user id, which decision 34's check and D22 need; serves nothing new
   - security review: required before landing (identity)
   - packages: internal/adapter/tailscale, internal/surface/dashboard, internal/surface/cli
   - tests: TestWhoIsReportsTheStableUserID (the lookup's user profile id), TestSelfReportsThisComputersUser (the status report's own user id), TestOwnerCheckUsesTheStableUserIDNotTheLogin (two people sharing a login name, one id each; a tagged or shared-in node is never the owner), TestStatusMarksTheOwnersDevices (`internal/surface/cli`), each against the fake `tailscale` on PATH and watched fail first
   - needs: 1
   - landed: e03cc90b4
3. Gap: the status line's last payload, kept by `abcd statusline`
   - criteria: the source of the Model, Context and Usage tiles (D25)
   - adds: beside the context share in the session's fill file under abcd's home, the payload's model, effort, the five-hour and seven-day windows with when each starts again, the root commit of the session's checkout, and the time; every new field optional
   - security review: not required; it widens a file the verb already writes under abcd's home, with no project text
   - packages: internal/surface/cli, internal/core/statusline
   - tests: TestStatuslineKeepsTheLastPayload, TestStatuslineReadsAnOlderFillFile
   - needs: none
   - landed: 165c3311a
4. Gap: the release cut in the dry run's report, kept by `abcd launch --dry-run`
   - criteria: the source of the Next release and Next release cut tiles (D25)
   - adds: to the dry run's report in the local tier, the next tag, the base tag and the findings the guard names, each by its record id and severity
   - security review: not required; it adds fields to a report the verb already writes
   - packages: internal/core/launch, internal/surface/cli
   - tests: TestDryRunReportCarriesTheCut (the tags and the guard's findings, against a fixture ledger)
   - needs: none
   - landed: 165c3311a
5. Gap: the merge queue and the open pull requests, kept by `abcd implement heartbeat`
   - criteria: the source of the This branch, Pull requests and merge queue panels (D25)
   - adds: to the heartbeat's file in the local tier, under a key of its own outside the file's items and changes (D38), the merge queue's entries in order with their checks' states, and the open pull requests, drafts included, the person's own marked, with the time the forge answered; each title cut to a fixed length and passed through `termsafe` before it is stored; the verb prints only their counts
   - security review: required before landing (forge text stored where the verb prints into an away session)
   - packages: internal/core/autonomy, internal/core/landing, internal/surface/cli, commands/implement.md
   - tests: TestHeartbeatRecordsTheMergeQueue, TestHeartbeatRecordsOpenPullRequests (against a fake `gh`), TestHeartbeatPrintsNoForgeText (the plain lines, the `--json` shape's summary, changes and items, and the notices on standard error, D38), TestReadHeartbeatAcceptsAnOlderFile
   - needs: none
   - landed: 9019772fd
6. Gap: a decision's door, risk, reversal, origin and review, kept by `abcd decide`
   - criteria: the source of the decisions timeline and its tiles (decision 53, D25)
   - adds: `--door one-way|two-way`, `--risk high|low`, `--reverse <steps>` and `--file <path>` (repeatable, a repository-relative path only) on a recording; the run, the agent and the intent stamped from the live run when there is one; a mark on a decision recorded while the facilitator's mode is auto, and on auto a one-way door recorded as held for the facilitator, as decision 53 rules, with a line telling the agent it waits; and `abcd decide --reviewed <dcn-id>`, which marks one reviewed only when the away record does not hold, no run, launched agent or host session runs it, standard input and output are a terminal and the person types the id back, and records who marked it, the checkout's git author name, and when (D39). `decisions.ReadListing` reads every new field as optional
   - decided: D39, a review mark is a person's act typed at a terminal
   - security review: required before landing (a new person-only act, and paths written into a committed record)
   - packages: internal/core/decisions, internal/core/autonomy, internal/surface/cli, commands/decide.md, docs/reference
   - tests: TestDecideRecordsDoorRiskAndReversal, TestDecideStampsTheRunAndIntent, TestDecideMarksDecisionsTakenOnAuto, TestDecideHoldsAOneWayDoorOnAuto, TestDecideMarksReviewed, TestDecideReviewedIsAPersonsAct (each case D39 names: a host session with the away record holding and no live run, the away record holding or unreadable, a run's stage, a host session marker, input or output not a terminal, the id typed wrong or empty or input ended, a `--yes` flag, each refused with nothing written; and the mark written with the git author name and the instant once the id is typed back at a terminal), TestDecideFileTakesRepositoryPathsOnly, TestReadListingAcceptsTheOlderShape; the surface parity test; the command reference regenerated
   - needs: none
   - landed: 0e5061007
7. Gap: a request's agent and its end, kept by `abcd hook permission-request`
   - criteria: P9's which agent and whether it still waits (D25)
   - adds: the prompt log already carries the agent's type, so the new fields are the agent's type in the away store, and the run and lane in both when abcd launched the agent; a waiting entry closed, with how it ended, when the same session's next hook event shows the tool ran or was refused, or the session ends
   - security review: not required; the hook already writes both files, and the command line stays redacted as it is today
   - packages: internal/core/autonomy, internal/surface/cli
   - tests: TestPromptRecordNamesTheAgent, TestWaitingPromptClosesWhenItsSessionMovesOn, TestPromptsReadAnOlderFile
   - needs: none
8. Gap: the answers abcd takes, and a hand-back's candidate wordings, kept by `abcd mode back` and `abcd drain`
   - criteria: the source of Answered today and of a hand-back's choices (D25)
   - adds: an answers log in the main checkout's local tier, one line per answer a verb takes (`abcd mode back` for the queued steps it hands back, `abcd drain` for a hand-back answered), naming what was answered by its record id or key, the role, the time and the outcome, with no free text; and on each hand-back in the drain's state (`DrainState.HandBacks` in `.abcd/.work.local/run/drain.json`), an optional field holding the candidate wordings the lane's judge proposed, when it proposed any. The spot-check store's hand-back record (`refs/abcd/spotcheck`, written once and meant to reach origin) does not carry them
   - security review: not required; local-tier records of answers already given in a session
   - packages: internal/core/autonomy, internal/core/implement/loop, internal/surface/cli, commands/drain.md
   - tests: TestAnswersLogRecordsModeBack, TestAnswersLogRecordsAHandBackAnswer, TestHandBackKeepsCandidateWordings
   - needs: none
   - landed: 4719d3217
9. Gap: the ideas judged in private, listed by `abcd ideate list`
   - criteria: the source of the ideas store on this computer (decision 34, D25)
   - adds: `abcd ideate record --private` keeps the verdict's fields as JSON beside its Markdown (the idea, the verdict, each leg's outcome, the alternatives turned down with their reasons, the reframing); `abcd ideate list [--json]` lists this project's private verdicts newest first; one recorded before the step lists by its title and date alone
   - security review: not required; it reads the account's own store and serves nothing
   - packages: internal/core/ideate, internal/surface/cli, commands/ideate.md, docs/reference
   - tests: TestIdeateRecordKeepsTheVerdictFields, TestIdeateListShowsThisProjectsVerdicts, TestIdeateListReadsAnOlderVerdict; the surface parity test; the command reference regenerated
   - needs: none
10. The board's frame: the page, its script and stylesheet, the layers, Contents, the view switch and the layouts
   - criteria: P13, P14 and P15 for what it draws, P12's rules (D17, D21, D28, the four width bands), T4 for the page and its script; D29, D34; draws the empty frame, Contents holding Switch view… alone until a later step adds a section or a layer to it, the view button with its menu and its confirm, and the layer engine every later layer uses; it draws no island, Brief or Live, which steps 13 and 17 draw with what they open, and serves nothing of the project
   - adds: the audit's fixture server and harness (D27), and `make dashboard-audit` to run it locally outside every gate
   - decided: D29, Switch view… in Contents on every device
   - rules: an expanding pill takes the whole width (dcn-2612050856425107): the layer engine gives it a kind of its own that covers both corner groups, hidden and out of reach while it is open, with its own controls at the top right; every choice can be left unmade (dcn-2612050856427372), built by step 13 <!-- record-lint: forward-looking -->
   - seam: the script and the stylesheet are ordered parts under `internal/surface/dashboard/web/`, joined at embed time in one fixed list and served as one `/dashboard.js` and one `/dashboard.css`; every later step's part (status, building, record, island, window, live, agents, gates, timeline, computer, brief, exchange) is registered here as an empty file that its step fills, and there is no review part, the brief being read only; `TestBoardPageIsFixedAndEmbedded` holds the list (dcn-2612041900304038)
   - security review: required before landing (a script served over the network, the CSP and the cross-origin resource policy, what the page loads)
   - packages: internal/surface/dashboard, .github/workflows, scripts, Makefile
   - tests: TestBoardPageIsFixedAndEmbedded, TestPagesLoadNothingFromOffTheHost (the page, the script and the stylesheet), TestSecurityHeadersOnEveryResponse (every new route, `Cross-Origin-Resource-Policy: same-origin` among the headers), TestScriptSetsNoMarkup, TestServeAuditFixture; fake DOM: TestLayersCloseOneAtATime, TestEveryLayerClosesTopRight, TestThemeSwitchesAndStaysOnTheDevice, TestThemeDropsAStoredValueItDoesNotKnow, TestPillOverlayTakesTheWholeWidth, TestViewSwitchOffersOnlyTheOtherView, TestRippedOutStaysOut, TestWholeScreenLayersHideTheCorners, TestListsCloseOnAChoice, TestViewStartsAsProductThinker, TestViewSwitchAsksFirst, TestConfirmOpensOnCancel, TestSwitchViewIsInContentsOnEveryDevice, TestTheViewIsNeverSentToTheServer, TestRedrawKeepsWhatIsAboutToBePressed, TestReducedMotionMovesNothing, TestEveryControlLeadsSomewhere; the browser audit (D27) at the phone, the tablet and the desktop at 1440, 960 and 800 wide, in Chromium and WebKit, its receipt in the local tier
   - needs: 1
11. The snapshot, the board model, the redaction, and the status row's first tiles
   - criteria: P1 (the status row), T3 (one snapshot, capped live updates); D8, D18 to D20, D26, D35; draws the status row with the tiles whose sources stand by this step (Checkout, Model, Context, Usage, Spend, and Next release or Next release cut) and its Contents entry; each later tile is drawn by the step that lands what it leads to (D34); the drain state's whole reader exported read only, for step 12's lanes and step 13's hand-backs
   - security review: required before landing (the project's content served for the first time, the redaction, the machine-wide sources cut to this project, the live stream)
   - packages: internal/core/dashboard, internal/surface/dashboard, internal/core/implement/loop
   - tests: TestOneSnapshotServesEveryViewer, TestLiveUpdateConnectionsAreCapped, TestLiveRefreshIsARead, TestNoResponseCarriesAPathOrASecret (a second checkout seeded), TestBoardModelReadsThisProjectOnly (another checkout's launches and fill files dropped), TestSnapshotMakesNoNetworkCall, TestNoRouteReadsTranscripts, TestProductThinkersWordsCarryNoHandles, TestStatusTilesReadTheirSources (one golden per tile; a record without a gap step's field reads as not recorded yet; Spend's key spend and its estimate kept apart), TestReadDrainWritesNothing (`internal/core/implement/loop`); fake DOM: TestStatusRowPagesAndNeverWraps, TestOpenedTileCoversItsSection, TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit, with live changes sent by the fixture
   - needs: 3, 4, 10
12. What is being built, and an item's whole record
   - criteria: P1 (what is being built and the next few), P3, T4 (the one renderer); D9, D33; decisions 40, 51, 65, 66, 68 to 70, 73 and 76; draws the section and its Contents entry, the Being built tile, the cards with their Lanes or Flow tool and rip-out, a held stage orange or grey with no link yet, and Read it in the opened card's foot; the foot's other buttons, an orange pill's link and a held stage's link to the window wait for steps 13 to 15 (D34)
   - decided: D33, Read it opens the record over its card
   - security review: required before landing (record prose rendered and served, the link hook, the ids placed in the page)
   - packages: internal/core/dashboard, internal/core/site, internal/surface/dashboard
   - tests: TestItemRecordShowsTheWholePrivateRecord, TestRecordsAreLookedUpByIDOnly, TestPagesRenderThroughTheSiteRenderer (`internal/core/site`: `RenderDocument` equals the record page's body for a fixture), TestLinkHookDrawsOtherDestinationsAsText, TestBuildingModelReadsRunsWithoutNetwork, TestLaneStagesMapFromTheRunState, TestDerivedMarksNameTheirRule, TestStatusTilesReadTheirSources (extended: the Being built tile's golden, and its not-recorded-yet line with no run on record); the site's record-page tests unchanged; fake DOM: TestPillsStackAndExplain, TestOpenedCardCoversItsSection, TestRecordOpensOverItsCard, TestRecordHeadingIdsNeverMeetTheBoards (a record), TestRecordTextIsDrawnAsText, TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit
   - needs: 10, 11
13. Waiting on you, the island, the window, and Live
   - criteria: P9, P11, P16, P1 (what waits, first); D10, D36; decisions 41, 43, 47, 53 (a one-way door held on auto), 55 to 57, 60, 68 (a held stage), 74, 82 and 86; draws the island, Waiting on you and its Contents entry, the window, the Live corner, the Whose turn and Requests tiles, Answer what waits or See what waits in the opened card's foot, the orange pill's link to the window, a held stage's link to the window (step 12 draws the stage; orange for the role chosen, grey and read only for the other), and a one-way door step 6 marks as held on auto as an item of Waiting on you that waits on the facilitator; exports a read-only reader of the spot-check store's local ref, `spotcheck.ReadLocal` (the package exports none today), which reads `refs/abcd/spotcheck` with git alone, never fetches or pushes, and serves this step's hand-backs and step 15's decisions; reads hand-backs from the drain's state and through that reader, and the release guard's open findings; Live's Show is drawn for what has landed, and its timeline button waits for step 15 (D34)
   - rules: an expanding pill takes the whole width (dcn-2612050856425107), drawn here over step 10's pill layer, the needs-you pill first; every choice can be left unmade (dcn-2612050856427372): a chosen option is unchosen by pressing it again or by Clear beside Confirm, Confirm is disabled while nothing is chosen, and closing or collapsing leaves the hand-back waiting with nothing written <!-- record-lint: forward-looking -->
   - security review: required before landing (requests, hand-backs, held doors and findings served to every admitted device; the spot-check store's new reader; the command line's private row for the owner's checked device)
   - packages: internal/core/dashboard, internal/surface/dashboard, internal/core/spotcheck
   - tests: TestWaitingOnYouListsHeldAndRefusedRequests, TestBoardModelCarriesNoCommandLine, TestRequestCommandLineServedOnlyToTheOwner, TestHandBacksReadFromTheDrainAndTheLocalRef (no fetch), TestReadLocalWritesNothing (`internal/core/spotcheck`: a command spy sees no fetch and no push, and the ref, HEAD, the index and the working tree are as they were), TestHeldOneWayDoorWaitsOnTheFacilitator (a decision step 6 marks as held on auto is an item that waits on the facilitator, orange in the facilitator's view and grey in the product thinker's, its window naming the facilitator's session), TestOtherRolesWaitIsNeverOrange, TestWindowSaysWhereToAnswer, TestHistoryListsTodayNewestFirst, TestStatusTilesReadTheirSources (extended: the Whose turn and Requests tiles' goldens, and Requests reading as not recorded yet where a prompt lacks step 7's fields); fake DOM: TestOtherRolesRequestOpensReadOnly, TestChosenRoleDrivesTheIslandAndWhoseTurn, TestIslandFlashesOnANewItem (and announces it to screen readers), TestWindowMovesByKeysAndFinger, TestNewerEntriesWaitAboveTheList, TestEveryControlLeadsSomewhere (an orange pill and a held stage each open the window); the browser audit at every size in Chromium and WebKit, with two pages open in different views
   - needs: 2, 4, 6, 7, 8, 10, 11, 12
14. The facilitator's sections: the agents, the reservations, the preflights and the merge queue, and the status foot
   - criteria: decisions 31, 33, 42, 77 to 79; D30, D35; P11 for the facilitator's rows (an agent that waits on the other role pulses grey, never orange, and its details, this step's own layer, open read only); draws the sections and their Contents entries, the Agents, This branch and Pull requests tiles, Show in Agents in the opened card's foot, and the status foot, which shows auto and away and names, as text and not as a control, where auto is changed; the agents' foot's timeline button and an agent's Its decisions wait for step 15 (D34); the load gate's hold records given an exported read-only reader
   - decided: D30, the status foot changes nothing
   - security review: required before landing (process, session and reservation details served; machine-wide sources cut to this project)
   - packages: internal/core/dashboard, internal/surface/dashboard, internal/core/implement
   - tests: TestAgentTreeFromTheLaunchLedger (session, run, lane, agent; an agent the host started as its launch's one placeholder), TestInferredEdgeFromOverlappingFootprints, TestReservationsReadAsLastFetched, TestPreflightSlotsAndWaiters (another project's runs and another account's waiters a bare count), TestBoardModelReadsThisProjectOnly (extended to the agents, the live sessions and the load gate), TestReadHoldsWritesNothing (`internal/core/implement`), TestMergeQueueFromTheHeartbeat, TestStatusFootShowsAutoAndAwayApart, TestStatusFootChangesNothing, TestStatusTilesReadTheirSources (extended: the Agents, This branch and Pull requests tiles' goldens, and This branch and Pull requests reading as not recorded yet where the heartbeat's file lacks step 5's key); fake DOM: TestAgentDragAndAltArrow, TestFullScreenShowsOneControl, TestReservationsCoverTheAgents, TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit
   - needs: 5, 10, 11, 12
15. The decisions timeline, and the product thinker's Decided without you
   - criteria: decisions 45, 53, 61, 62 and 87; D30; draws the timeline and its Contents entry, Live's main button, the agents' foot timeline button with its count of what needs review, Its decisions on an agent and in the opened card's foot, Show on Live's decision entries, and the Decisions today and Decided without you tiles; Reverse… and Mark reviewed are drawn as text that says where each is done, not as controls, naming the session and `abcd decide --reviewed <dcn-id>` typed at a terminal (D30, D39); reads the committed decision records and, new to the page, the automated facilitator's decisions in the `decisions/` folder of the spot-check store's local ref, through step 13's `spotcheck.ReadLocal`, never fetched, serving only the fields the store cleaned when it wrote them
   - decided: D30, the timeline changes nothing
   - security review: required before landing (the spot-check store's decisions, a source new to the page, served to every admitted device; the store's local ref is no committed record)
   - packages: internal/core/dashboard, internal/surface/dashboard, internal/core/spotcheck
   - tests: TestTimelineGroupsByIntentThenRun, TestTimelineCountsAndFilters (risk; review with All chosen first; door), TestDecidedWithoutYouInPlainWords, TestTimelineTakesNoWrite, TestTimelineReadsSpotcheckDecisionsFromTheLocalRef (a command spy sees no fetch; a decision whose free text the store cleaned of a path and a control rune is served as the store holds it; a record on origin's tracking ref and not on the local ref is not read), TestNoResponseCarriesAPathOrASecret (extended: the spot-check store's decisions seeded with the test's home path and a token), TestStatusTilesReadTheirSources (extended: the Decisions today and Decided without you tiles' goldens, and both reading as not recorded yet where a decision lacks step 6's fields); fake DOM: TestTimelineHidesEveryControlButItsClose, TestEveryControlLeadsSomewhere (Reverse… and Mark reviewed are text, with nothing to press); the browser audit at every size in Chromium and WebKit
   - needs: 6, 10, 11, 12, 13, 14
16. On this computer: labs, ideas and worktrees, for the owner's checked device alone
   - criteria: decisions 34, 64 and 80; D22, D32, D34; draws the section and its Contents entry for the owner's checked device, each row opening read only in step 13's window and closing with OK, and the export button dashed and disabled as not built yet, naming the file it would write and the later intent's question (D32), the one control D34 exempts
   - decided: D32, no export or import of a lab or an idea in this intent
   - security review: required before landing (private stores served over the network)
   - packages: internal/core/dashboard, internal/surface/dashboard
   - tests: TestPrivateStoresServeOnlyTheOwnersDevice, TestPrivateStoresAreNotInTheBoardModel, TestPrivateStoresReadThisProjectOnly, TestLabProbeOutcomeIsDerivedFromItsExit, TestWorktreeRowsReadGitOnly, TestExportIsDrawnNotBuilt; fake DOM: TestAnotherDeviceSeesOneLine, TestEveryControlLeadsSomewhere (each row opens the window; Export as JSON is disabled, labelled not built yet and named on the test's list with decision 80, and a press changes nothing); the browser audit at every size in Chromium and WebKit, as the owner's device and as another
   - needs: 2, 9, 10, 11, 13
17. The brief: every chapter, with its dates and what relies on it
   - criteria: P4; decisions 44 and 88; draws the Brief corner and the brief's Contents entry (D34), and the brief as a whole-screen layer that hides step 13's island and Live and step 10's view button; places each chapter's rendered prose with its ids prefixed, as records are
   - security review: not required; it adds GET routes through step 11's model and step 12's renderer, and changes neither the gate nor the router's shape
   - packages: internal/core/dashboard, internal/core/site, internal/surface/dashboard
   - tests: TestBriefChapterHeading (changed date, uncommitted wording, never confirmed), TestBriefCitationCounts (`internal/core/site`: a path link, a mention of a brief invariant, a record counted once), TestChapterTableRefusesAnUnknownChapter; fake DOM: TestBriefHidesIslandViewAndLive, TestRecordHeadingIdsNeverMeetTheBoards (extended to a chapter), TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit
   - needs: 10, 12, 13
18. The brief's review: suggestions, comments and Still right in a draft on the device, and the submit
   - criteria: P5, P7 (the date), P10, T5, T6, T7; D12, D13, D14, D23, D37; the submit stores the draft's key and the person and device the gate's lookup names, the person by step 2's stable user id and login name, each checked as D37 says before anything is stored, and Still right's date reads the stamps by that user id
   - security review: required before landing (the one write route, and words from the network stored and drawn)
   - record: adr-2610032150581128 amended in the open in the same change, so its sentence on writes names the review's submit (decision 52)
   - packages: internal/core/dashboard, internal/surface/dashboard, .abcd/development/decisions/adrs
   - tests: TestThreadReattaches (position, exact words, similar words, passage changed, as a table), TestPassageChangedThreadIsKept, TestOnlyTheReviewRouteWrites, TestWritesNeedTailnetIdentity, TestWritesNeedCrossOriginProtection, TestReviewsLiveInTheLocalTier, TestServerNeverRewritesAReview, TestSubmitIsTakenOnce, TestReviewCapsRefuseALargeDraft, TestSubmitRefusesAnUnknownChapter, TestSubmitRefusesAMalformedAnchor, TestReviewIdentityFieldsAreChecked (on the submit, each case D37 names through the fake lookup, and a key outside its shape in the body); fake DOM: TestDraftNeverLeavesTheDevice, TestClosingWithChangesListsThemByChapter, TestSubmitConfirmOpensOnCancel, TestStillRightShowsTodayFromTheDraft, TestRecordTextIsDrawnAsText (a thread holding markup), TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit
   - needs: 2, 10, 17
   - not built: the brief on the dashboard is read only since intent decision 93 (dcn-2612050937559614); the dashboard serves no review write route, step 17 draws the brief's top-right corner as the link to the brief editor, and the ADR amendment this step carried moves to step 21
19. The exchange: review, confirm and apply in a session, the counts, and the exchange drawn on the dashboard
   - criteria: P6, P7 (the review); D15, D16, D24, D31, D37; draws the exchange read only, the Brief changes and Reviews owed tiles in step 11's row, and the review's rows in step 13's Waiting on you; the import checks the review's key, person and device each as D37 sets, and `--apply` builds its credit line from the checked login name alone (D37)
   - decided: D31, the facilitator answers in their session
   - security review: required before landing (words from the network reaching a session, the one verb that edits the brief, the exported file)
   - packages: internal/core/dashboard, internal/surface/cli, internal/surface/dashboard, commands/dashboard.md, docs/reference
   - tests: TestSessionStartGreetingCountsOnly, TestBoardRowCountsReviews, TestReviewHandsBackOneThreadAtATime (with the untrusted line), TestAnswersReachDashboardAndSession, TestBriefUnchangedUntilConfirmed, TestApplyMergesOnlyConfirmedSuggestions (a conflict handed back; nothing committed), TestStillRightResolvesOnAcknowledgement, TestExportImportRoundTrips (no absolute path in the file; written to the main checkout's local tier unless a path is named; a clashing id refused), TestImportRefusesATraversingID, TestReviewIdentityFieldsAreChecked (created here on the import alone, each case D37 names read from the file), TestApplyWritesOnlyBriefChapters, TestApplyCreditsOnlyACheckedPerson, TestAnswersLogRecordsReviewAnswers, TestStatusTilesReadTheirSources (extended: the Brief changes and Reviews owed tiles' goldens, and both quiet with no review stored); fake DOM: TestExchangeHidesAllButItsClose, TestEveryControlLeadsSomewhere; the page tests for commands/dashboard.md; the surface parity test; the command reference regenerated; the browser audit at every size in Chromium and WebKit
   - needs: 8, 10, 11, 13
   - reads: the reviews the brief editor submitted, not a dashboard store, since step 18 is not built (dcn-2612050937559614)
20. The docs page, the brief chapter, the receipts, and the close
   - criteria: the end-to-end receipts for P1, P2, P12 and step 21's answer; the docs page says what D22's check cannot tell apart (a raw TCP relay on another of the owner's nodes), that it holds for step 21's write as for private items, and how to see and remove such a relay; the intent's close
   - packages: docs/how-to, .abcd/development/brief/04-surfaces, .abcd/development/brief/glossary, internal/core/dashboard (tests only)
   - tests: TestDocsPageStatesTheRelayResidual (`internal/core/dashboard`, tests only: it reads `docs/how-to/dashboard.md` from the repository root and fails unless one section says that a raw TCP relay on another of the owner's own devices adds no header and is taken for the owner, private items and step 21's answer included, and says how to see and remove such a relay in Tailscale); docs-lint and record-lint clean; dated receipts in the local tier from a phone on the tailnet (the board in both views, an item's record, a hand-back answered by choosing an offered wording, nothing moving sideways under live changes) and from one off it (no answer); the browser audit's last receipt; a docs-fidelity review recorded for HEAD, then `abcd spec close spc-2610040741034208` (the intent already declares `impact: additive`) with a `Delivers: itd-2610032150577708` trailer
   - needs: 1, 2, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21
21. A hand-back answered on the dashboard by choosing one of its offered wordings
   - criteria: the criterion of 4 December on a hand-back answered by choosing a wording (intent decision 94); the person's rule that every choice can be left unmade; D39's terms for any write from the page (dcn-2612050959292450); the Writes section's terms (JSON only, strict decode, the 64 KiB cap, taken once under the log's lock)
   - security review: required before landing (the dashboard's one write route)
   - record: adr-2610032150581128 amended in the open in the same change, naming this route in place of the notes and Still right decision 93 moved to the brief editor, and the route-table test re-pointed
   - packages: internal/core/dashboard, internal/surface/dashboard, internal/core/autonomy, internal/core/implement/loop, .abcd/development/decisions/adrs
   - tests: TestOnlyTheAnswerRouteWrites, TestAnswerNeedsTheOwnersDevice, TestWritesNeedTailnetIdentity, TestWritesNeedCrossOriginProtection, TestAnswerIsTakenOnce (a hand-back no longer waiting refused; the check and the append under the answers log's lock), TestAnswerBodyIsBounded (a body that is not JSON, holds an unknown field, misses a field or passes the server's 64 KiB cap refused, and each field outside its shape refused: an id not in the hand-back shape or naming no waiting hand-back of this checkout, a routed time not RFC 3339 UTC, a number of zero or past the offered count, a digest not 64 lowercase hexadecimal characters; nothing appended), TestAnswerMatchesAnOfferedWording (the digest the page sends of the wording it drew must equal the server's digest of the wording it holds under that number and routed time, one refused case each for a wrong number, routed time and digest; no text from the page stored), TestAnswerRecordsTheProductThinkersChoice (the line carries the checked person's stable user id and login name beside the role, a login name outside D37's shape refused with nothing appended); fake DOM: TestChoiceCanBeLeftUnmade (press again or Clear unselects, Confirm disabled with nothing chosen, closing writes nothing), TestEveryControlLeadsSomewhere; the browser audit at every size in Chromium and WebKit
   - needs: 2, 8, 10, 11, 13
