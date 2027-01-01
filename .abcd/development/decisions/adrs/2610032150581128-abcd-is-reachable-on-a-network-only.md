---
id: adr-2610032150581128
slug: abcd-is-reachable-on-a-network-only
status: accepted
date: 2026-10-03
supersedes: null
superseded_by: null
related_intents: [itd-2610032150577708, itd-2610032150580455, itd-2610040740108331, itd-2610091016262335]
related_rfcs: []
related_adrs: [adr-38, adr-2609091248200336, adr-2610091016270711, adr-2610161400542916]
---

# ADR-2610032150581128: abcd is reachable on a network only through the dashboard, only while the person runs it, and only for people the person lets in

## Context

The product thinker asked on 2026-10-03 for a web dashboard of an abcd-managed project, reachable from a phone, an iPad and a computer on the local network, and later from anywhere through Tailscale (itd-2610032150577708, itd-2610032150580455). Until now abcd never listens on a network: it makes outbound calls only when asked (adr-38, brief invariant 7) and keeps its files in folders the person handed it. A page anyone on the same network can open is a new trust boundary: a guest on the home Wi-Fi, a device that resolves a hostile page's name to the person's computer, or a link copied into the wrong chat can all reach it. The product thinker confirmed on 2026-10-03 that this rule is its own record, apart from the feature.

## Decision

Proposed by the facilitator; the details are put to the product thinker at the dashboard's planning interview, informed by the state-of-the-art pass:

Accepted on 2026-10-05, in the change that lands the first step of spc-2610040741034208 (itd-2610032150577708 decision 22: a rule is in force when the code that enforces it lands), with brief invariant 7's inbound clause. The interview of 2026-10-04 below settles what this Decision left open, as amended by decisions 21 and 23.

Two people are named apart, as the role model does: the person who starts the dashboard at the computer (often the technical facilitator) and the people they let in (the product thinker on a phone, an iPad or another computer).

- abcd listens on a network only while someone has started the dashboard on purpose, and stops when they stop it. Whether it may run unattended for days (which reach from anywhere, itd-2610032150580455, needs) is decided at the dashboard's interview; it never starts by itself.
- The dashboard is the only listener abcd has. A later one (an MCP server over HTTP, which brief invariant 3 anticipates) is admitted only under these same conditions, by amending this ADR in the open.
- Only the people let in can open it: access is granted by something the person who started it hands over (for example a one-time pairing link), never by being on the same local network alone. Whether being on the person's own private Tailscale network counts as let in is decided at that draft's interview.
- What the page may change, if anything, is decided at the interview; until it is, the page shows and changes nothing.
- Nothing the page serves leaves the person's own devices: no third-party scripts, fonts or trackers.

### The product thinker's interview of 2026-10-04

The dashboard's first version is reached through Tailscale only (itd-2610032150577708 decision 9): it listens on this computer's own Tailscale addresses alone, over plain HTTP with no certificate (decision 23: a certificate would publish the computer's name for good, and Tailscale already encrypts the connection), never through Serve or Funnel (decision 21: Serve hides which device connects); it is started by hand and runs until stopped (decision 12). On Tailscale the person's own devices are let in already (decision 4), which overrides the security review's "pairing still applies" below for the tailnet: the identity is taken from Tailscale's own lookup of the connecting device, never from a header a local program could write. The local-network requirements below (an explicit address, the one-time code, the capped device lifetime of seven days, the idle switch-off, the Wi-Fi warning) govern the later home-network draft itd-2610040740108331. The only writes are notes and "Still right" on the brief, from a device the dashboard let in, with cross-origin protection, held in the checkout's local tier until the technical facilitator reviews them (decisions 11, 16 and 17).

### Requirements the spec carries

_From the security review of 2026-10-03 (Fable 5.1, verdict "block as drafted" until these are carried); each has one defensible answer, so none is put to the product thinker._

- It listens on this computer alone unless an address is chosen on that run; never every address at once, and never an address reachable from the internet without a second, explicit choice. The start line names every address it listens on, and abcd checks that it can reach itself there (a firewall that silently drops the traffic is reported).
- Letting a device in is its own step. Its link is single-use, expires within ten minutes, is never written where a transcript, a log or a screen-share could keep it, and is in the scanner's pattern set.
- A device let in holds a session abcd can list and revoke, with a capped lifetime; pages are never cached.
- A device not let in sees the pairing page and nothing else, and its requests read nothing from the project.
- Only the expected host names are answered; others are refused before anything is read.
- Server timeouts, size limits and a cap on live-update connections; one shared reading of the project, however many devices watch.
- The page is drawn by the record site's one renderer, from records looked up by id; no file is served from a requested path; the content-security policy loads nothing from outside the computer and the page cannot be framed.
- Nothing is changed through the page over plain HTTP.
- On the local network it runs in the foreground, stops itself when idle and after a hard limit, and says so; running unattended is allowed only behind Tailscale Serve (never Funnel), where pairing still applies and the Tailscale identity is a label, never a key.
- The start line says the page is only as private as the network: anyone who can read the Wi-Fi can read it. The person confirms on each run that the network is their own.

### Amendment of 2026-10-14: the brief session's relay is the second listener

Amended in the open, as the second bullet above requires, by the change that lands `abcd session serve` (itd-2610091016262335, spc-2610141709430146). On 2026-10-14 the product thinker ruled that a team's live brief session runs on the team's own machine over Tailscale or on the team's own relay, with Tailscale and the rascals pattern offered as built-in defaults. They also signed off on the relay living inside the abcd binary. Both rulings are recorded in itd-2610091016262335's Decisions and in adr-2610091016270711. That makes a second listener the product thinker's decision in substance. This amendment writes down the terms it runs under, which the facilitator settled on delegation:

- **It is the session relay and nothing else.** `internal/surface/session` is the second package that may open a listener, beside `internal/surface/dashboard`. `TestOnlyTheDashboardOpensAListener` becomes a two-entry allowlist, and each entry cites this record.
- **It listens only while someone has started it on purpose,** on loopback unless an address is chosen on that run. A non-loopback address (`--listen`) is the second, explicit choice the security review requires. It is meant for the team's own relay deployment, which runs behind its host's proxy (`--behind-proxy`).
- **On a person's own machine, it is reached through Tailscale Serve, on the tailnet only, and never through Funnel.** Decision 21's objection to Serve (that Serve hides which device connects) does not bind here, because the relay never admits anyone by device identity. Admission is by the host's join code, and team membership is by GitHub's own answer on the presented token. Funnel would expose the person's computer to the internet, so a guest outside the tailnet joins through the team's relay instead.
- **It holds no project content at rest.** A session's edits are opaque bytes in memory, dropped when the host closes the session or it goes idle. Nothing is written to disk, and no token, secret or brief text is logged.
- **The rest of this record holds for it unchanged:** limits on message size, connections and sessions; refusal of unexpected origins; and nothing third-party served from the person's computer.

This refines the dashboard's rule and does not relax it. The dashboard stays Tailscale-address-only and never uses Serve or Funnel.

### Amendment of 2026-10-16: a local session's relay serves its own page

Amended in the open by adr-2610161400542916. On the host's own computer, `abcd session start` runs the session relay and also serves the session page from it, so nothing reaches abcdesign.app. Every term of the 2026-10-14 amendment holds, with these additions:
- It answers only its own tailnet name and loopback, as hosts and as page origins. Any other host is refused before anything is read.
- It serves the page's embedded files from a fixed route table. No file is served from a requested path.
- The page is never framed.

Team membership is still decided by GitHub's answer on a GitHub App user access token, now obtained through GitHub's device flow, with no secret on the host's computer. Tailscale Serve's identity headers stay a label the relay does not read, for the reasons that record gives. Funnel stays out. Someone outside the tailnet reaches a local session only when the host shares the computer with them through Tailscale, and joins it as a guest.

### Amendment of 2026-12-30: three listeners that only try a sandbox

Amended in the open, as the second bullet above requires. A session decided it on 2026-12-30, with the technical facilitator on auto.

Three listeners in abcd are opened only to try a sandbox: two in the Codex probe (`internal/core/runner`), which the person runs by hand (`scripts/probe-codex.sh`), and one in the confinement's own check (`internal/core/writewall`), which `abcd guard probe` makes before it runs a line, in an agent's run too. The probe's first counts connections from a sandboxed command. Its second stands in for a model provider for one launch of Codex, so that what Codex does with a request for more rights is seen without a model having to make one.

- **Each listens on this computer's loopback address alone,** at a port the system picks. No other computer can reach it.
- **Each is open for one trial only** and is closed when that trial ends: the check's when the check returns, the probe's counting one when the probe returns, its answering one when the launch it serves ends.
- **None serves anything of the project.** The check reads nothing from a connection and sends nothing. The probe's counting listener reads what arrives, discards it and answers with a fixed, empty reply. It keeps only the count of connections, and a counted connection can fail that item of the probe, never pass it.
- **The answering listener replies to Codex with fixed content.** To the first request for an answer under that launch's path it sends one call asking to run a harmless command of the probe's beyond the sandbox, which Codex is expected to refuse; to each later one, an end; to anything else, not found. It reads and discards what arrives, looks only at whether a sign-in header is present, never at its value, and keeps counts: how many answers were asked for, and whether such a header came. The path is new for each launch but stands on Codex's command line, so it keeps nothing out.
- **They are no way into abcd,** so what this record asks of a page or a relay, such as being started on purpose and letting a person in, does not apply to them. A program on this computer can connect while one is open. From the check's and the counting listener it gets nothing of the project and nothing of use. From the answering one, if it has the port and the path, it gets the same fixed answer as Codex, which holds the probe's command and the paths that command names, and nothing of the project. Its requests can change what the probe records: which request gets the call, the note of a sign-in header, and the count of answers asked for, which can drop the reason that Codex never asked (the item still cannot pass).
- **`TestOnlyTheDashboardOpensAListener` names all three files** and holds each to that one form: one listener, on the loopback address with the port left to the system, closed by a defer in the same function.

Any other listener still needs an amendment of this record.

### Amendment of 2026-12-31: a fourth trial listener, in the fence's own check

Amended in the open, as the second bullet above requires, by the change that adds the listener. A session decided it on 2026-12-31, with the technical facilitator on auto.

abcd puts a fence round the agents of a run on the strength of one trial launch (`internal/core/fence/srt`), so that trial has to see the fence refuse a connection, as well as a read and a write.

- **It listens on `127.0.0.1` alone,** at a port the system picks. No other computer can reach it.
- **It is open for the length of one check:** it is up before the fence is, and is closed by a defer in the function that opens it.
- **It carries random words and nothing else.** The trial inside the fence tries to connect and write its word, and a word that arrives refuses the fence. Before it, abcd runs the same try outside the fence with a second word, and a check that does not hear that one refuses, since the trial's silence would then show nothing. abcd connects last itself, with a third word that ends the reading. The listener sends nothing and keeps only which of the first two arrived.
- **It is no way into abcd,** on the same terms as the three above. A program on this computer can connect while it is open: it gets nothing, and it can at most make the check fail, which refuses the fence.
- **`TestOnlyTheDashboardOpensAListener` names `internal/core/fence/srt/trial.go`** and holds it to the one form the three are held to.

## Alternatives Considered

- Never listen, and publish a static site instead (the superseded itd-139's route), or rebuild the existing record site on change and serve the folder: rejected by the record review of 2026-10-03. The site build needs a composition only `site setup` plants, takes minutes, and rewrites a committed file on every build; it shows the facilitator's tiles and record ids, not what waits on the product thinker; and serving the folder still needs a listener and this rule.
- Listen on the network with no access control, as many local development servers do: simplest, and the commonest cause of exposed local dashboards.
- Listen only on this computer and reach it from other devices through a tunnel: safe, but a phone on the home network cannot open it without extra software, which the request rules out until Tailscale.
- The proposed rule above: reachable on the network, on purpose, and only for people let in.

## Consequences

- abcd gains its first listening surface. Changes to it are reviewed as the principle adversarial-review-scales-with-blast-radius requires, and the spec states its bind address, its access check and its limits.
- The rule is held by tests, not by prose: one package alone may open a listener (the shape of invariant 15's store-path test), and a test proves the page loads nothing from outside the person's computer.
- This refines adr-38 and brief invariant 7 with an inbound clause; it does not supersede adr-38, whose outbound rule stands.
- Pairing state lives under abcd's home (adr-2609091248200336), never beside the project.
- Brief invariant 7's network trichotomy gains an inbound clause when this is accepted; the brief's invariants are edited in the change that accepts it.
- Tailscale (itd-2610032150580455) is a second way in under the same rule.
