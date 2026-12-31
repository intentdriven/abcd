---
id: adr-2612301145285541
slug: abcd-manages-the-tailscale-share-of-a
status: proposed
date: 2026-12-30
supersedes: null
superseded_by: null
related_intents: [itd-2612301143198696, itd-2610091016262335]
related_rfcs: []
related_adrs: [adr-2610161400542916, adr-2610032150581128]
---

# ADR-2612301145285541: abcd manages the Tailscale share of a local live session itself

## Context

A local live session runs on the host's own computer and reaches teammates through Tailscale Serve. abcd v0.19.3 prints the step for the host to run, `tailscale serve --bg <port>`, and changes nothing in Tailscale.

That was chosen on purpose. Decision 5 of adr-2610161400542916 says `abcd session start` prints the one Tailscale Serve step and the link to open. The spec that built it, spc-2610141709430146, says abcd asks Tailscale for the computer's name through a read-only adapter, changes nothing there and prints the step. Its wording first appears in commit bb18211d8a of 16 October 2026, with the code in commit 9baf9b93ce the same day.

None of those places records why abcd prints the step instead of running it. What the record does show is two things near it. The adapter that `session start` reads Tailscale through was built for the dashboard and is written to change nothing, under decisions about the dashboard alone (decisions 21 and 23 of itd-2610032150577708). And iss-2612240125252367, filed later, advised against running the step for the person, because doing so could end a share of their own at the same address.

The first use of a live session on v0.19.3, on 30 December 2026, needed the host to run a Tailscale command and approve Serve by hand, and left closing the share to the host as well. The product thinker ruled that day that abcd manages the share itself and tells the person what it did.

## Decision

abcd will switch on the Tailscale share a local session needs, and switch it off when the session is over.

1. abcd switches on, changes and switches off only a share it made itself.
2. abcd never publishes a session on the open internet. It does not use Funnel.
3. A share abcd makes lives no longer than the session. Where a session ends without abcd's own cleanup, nothing is left shared, or the next `abcd session start` finds what was left and takes it down.
4. Where a share the person already has is in the way, abcd says so, and uses another port or stops.
5. abcd says in one line what it shared and who can reach it, and says so again when it turns the share off.
6. Where Serve is not yet approved, abcd explains the approval, shows the link to it, waits, and goes on by itself.
7. An option keeps the present behaviour for a person who would rather manage Tailscale by hand: abcd names the step and changes nothing.

The concern behind the advice in iss-2612240125252367, a person's own share being ended, is answered by term 1. The read-only rule of the dashboard's decisions is not changed: the dashboard still uses neither Serve nor Funnel.

The code changes only when itd-2612301143198696 is built. Until then `session start` behaves as adr-2610161400542916 says.

## Alternatives Considered

- **Keep printing the step.** abcd stays read-only towards Tailscale. Rejected by the ruling: the host opens and closes the share by hand every time.
- **Run the step in the background (`tailscale serve --bg`) and turn it off at the end.** Tailscale keeps such a share after the session and across restarts, so abcd would have to remember it and remove it itself after every kind of ending.
- **Run the share in the foreground for as long as the session runs.** The candidate the product thinker's addition asks to check. Tailscale's documentation, read on 30 December 2026, says `tailscale serve` without `--bg` runs in the foreground and stops sharing on Ctrl-C or when the terminal closes (https://tailscale.com/docs/reference/examples/serve). The source of release v1.106.7, read the same day, shows the daemon removing a foreground share when the command's connection to it ends (`ipn/ipnlocal/local.go`), and refusing a foreground share on a port already served (`ipn/ipnlocal/serve.go`). This was read, not tried. It covers the command ending in any way. It does not by itself cover abcd ending while the command it started keeps running. The planning interview and the spec choose between this and the next.
- **Speak to the Tailscale daemon from abcd's own process**, so that the share ends with abcd itself. It ties abcd to an interface of the daemon instead of the documented command. Not studied.

## Consequences

- Hosting a local session becomes one command once Serve is approved.
- abcd changes something on the host's computer outside its own files for this, so it has to know what Tailscale already serves before it shares, and to check that its share exists before it says a session is ready. The serve command's exit status is not enough: in the v1.106.7 source (`cmd/tailscale/cli/serve_legacy.go`) it can end successfully, having shared nothing, while an approval is outstanding.
- Tailscale's documentation says the serve command sends the person to a web page to approve what is not yet enabled, HTTPS certificates among it (https://tailscale.com/docs/features/tailscale-serve, read 30 December 2026). Who on a tailnet may approve was not found there.
- The clause of adr-2610161400542916 decision 5 that has `session start` print the Tailscale Serve step holds only for the by-hand option once this is in force. Its other terms stand.
- Terms 1 and 2 are trust rules. They are written into the brief's session chapter when the intent is planned.
