# `/abcd:dashboard` — The Product Thinker's Dashboard, Through Tailscale

`/abcd:dashboard` runs one of abcd's network listeners (the others are the
brief session relay and, only while the session setup waits for GitHub's answer
to the sign-in app's manifest, a listener on this computer's loopback address;
the relay is in [`37-session.md`](37-session.md)): a server on this
computer that the product thinker opens from a phone, an iPad or another
computer on their own Tailscale network (itd-2610032150577708,
spc-2610040741034208). Who may reach it, and on what terms, is the standing
rule [adr-2610032150581128](../../decisions/adrs/2610032150581128-abcd-is-reachable-on-a-network-only.md)
and brief invariant 7's inbound clause
([`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md)).

This chapter describes what ships with the spec's first step: the verb's
start, stop and status, the listener, the identity check at the connection,
and the server's hardening. The server answers one fixed page naming the
person it let in; the summary, the item pages and the brief come with the
later steps.

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only: the snapshot carries no bucket field, so a bucket that is
> wrong but legal passes, and that cell stays a review-grain claim._

| Verb | Bucket | Status |
|---|---|---|
| `start` | — | shipped |
| `stop` | — | shipped |
| `status` | — | shipped |

The server process is a hidden sub-verb that only start runs, so it has no row.

## Where it listens, and who gets an answer

The server listens on this computer's own Tailscale addresses, the ones
Tailscale names for it inside 100.64.0.0/10 and fd7a:115c:a1e0::/48, and on
nothing else: never the unspecified address, never loopback, never an address
of the local network. It serves plain HTTP with no certificate, because a
certificate would publish the computer's Tailscale name in the public
certificate-transparency logs for good, while Tailscale already encrypts and
authenticates every connection (decision 23). Nothing is published through
Tailscale Serve or Funnel: Serve hides which device connects (decision 21), and
start refuses a port that Serve's or Funnel's own configuration names.

Each connection is judged before a byte is sent. A peer address outside the
Tailscale prefixes is closed at once, with no lookup. Otherwise Tailscale's own
lookup is asked who is at that address, and the connection is let in only when
it names an untagged device of a person: a tag names a machine, not a person.
Any untagged device on the person's Tailscale network is let in, whoever's it
is, which is the cost decision 4 accepted. A device shared into the network
from another account belongs to someone else, which decision 4 did not settle,
and is refused like a tagged one until the product thinker decides. A lookup
that fails, a tagged or shared-in device, and a connection past the cap are
closed having been sent nothing, so a device off the network gets no answer at
all. A connection from one of the
dashboard's own addresses is this computer itself: it may make start's
one-time check of its own address and nothing else, and once that check has
answered it is closed before any lookup. So neither another account on this
computer nor a Tailscale Serve or Funnel set up later to forward to the
dashboard gets an answer, and the dashboard is opened from another device. Another of the person's devices can relay the dashboard with its own Serve, or
put it on the open internet with Funnel; the connection then comes from that
device, which the lookup names as the person's. Decision 4 did not settle a
relay either, so until the product thinker decides, a request carrying a header
only a proxy adds is dropped with nothing served, before the host check: the
headers Tailscale's Serve and Funnel add (X-Forwarded-Host, X-Forwarded-For and
X-Forwarded-Proto, Tailscale-Funnel-Request, and Serve's Tailscale-User-*,
Tailscale-Headers-Info and Tailscale-App-Capabilities; any Tailscale- or
X-Forwarded- header is read as one), and the standard Forwarded and Via. A raw
TCP relay, Serve's TCP forwarding, adds no header and looks like the relaying
device itself: it cannot be told apart, and stays a residual. No request header
ever decides who is connecting: a forged identity header is refused, with a
failing lookup at the connection and with a passing one as a relay.
Lookups are cached for each address for thirty seconds and at most four run at
once; a connection waiting on one counts against the cap of thirty-two open
connections.

## The server's hardening

A request whose host is not the computer's Tailscale name, with or without the
port, is answered 421 before any route runs, which defeats a page that points a
name of its own at this address. Every response, refusals included, carries a
content-security policy that loads nothing from anywhere but this server and
forbids framing, together with no-sniff, no-referrer, no-store and a
same-origin opener policy. Headers must arrive within five seconds and a
request within fifteen; a response may take thirty, an idle connection lives
sixty; headers are capped at 16 KiB and bodies at 64 KiB. Routes are a fixed
table and no route joins a request path onto a folder. No route writes yet:
any method but reading is refused, and Go's cross-origin protection already
judges a write by its origin against its host, which is how the later notes
are guarded over plain HTTP.

## Starting, stopping, reading the state

Start refuses outside a checkout abcd manages, when a dashboard already runs
on this computer, when Tailscale is not running or reports a release older
than the one this abcd was shown to read, when the `tailscale` command found
sits in the working tree or in a folder anyone can write, and when the port is
Serve's or Funnel's. It finds the command on the path, then in the macOS app's
bundle. It launches the server as a detached process in its own session, so
closing the Terminal does not stop it, hands it its configuration and a
one-time value over a pipe rather than its command line, passes it nothing of
its own environment but the path and the home folder, so no token in the
Terminal lives on in a process that faces the network, and waits for it to
report that it is listening. It then fetches its own address through
Tailscale with the one-time value, which the server answers once for each
address and to this computer alone, so the gate judges this computer as it
judges any device, and only when that answers does it print one line: where to open it, that anyone on the
Tailscale network can, and every address it listens on. An address the fetch
cannot connect to at all is dropped: the server stops listening on it and
refuses this computer there as on an answered one, and the line names it and
why. A fetch that connects but is not answered, or no address answering, stops
the server and names the address that could not be reached. The default port is
8080.

Stop reads the run file and signals only the process start launched, checked
by its process id, its start time and its executable read again just before
the signal, then waits for it to exit, checks once that its addresses answer
nothing (an address something still answers fails the stop and keeps the run
file), and removes the run file. A run file naming a process that is gone, or one
that is another program, is removed with nothing signalled. Nothing stops a
process by name or pattern, and abcd installs no login item, launch agent or
service unit, so the dashboard never starts by itself.

Status, which is also the bare verb, reads whether the server runs, its
address and since when, and how many devices opened a page in this run. Its
full listing adds the addresses it listens on and one row per device that
opened it, each by its Tailscale device name and person, the owner's marked,
with when it last did.
The run file and the devices list live in `~/.abcd.noindex/dashboard/` and name
no project content. A device is shut out by removing it from the Tailscale
network; abcd keeps no device list of its own on the tailnet.

## Exit codes

`0` done; `1` a failure: after something started (the server could not be
reached and was stopped, it did not stop in time, or something still answers
at its address after it stopped, its run file kept either way), when whether
abcd manages the checkout could not be read (before the start verb starts
anything), or when the run file cannot be read safely or is not one abcd
wrote; `2` refused, with nothing started or stopped.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd dashboard`

Sub-verbs: `abcd dashboard serve`, `abcd dashboard start`, `abcd dashboard status`, `abcd dashboard stop`.

| Flag | Type |
|---|---|
| `--list` | bool |

### `abcd dashboard serve`

Sub-verbs: none.

Flags: none.

### `abcd dashboard start`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--port` | int |

### `abcd dashboard status`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--list` | bool |

### `abcd dashboard stop`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
