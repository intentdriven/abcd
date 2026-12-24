# `/abcd:agents` — List and Add Up the Agents abcd Started

`/abcd:agents` reads the launch ledger (itd-2611031342011261,
spc-2611041701500441): one entry per agent abcd starts, under abcd's home on the
machine that launched. It is a person's verb, listed in the records group, and
it runs in the process, touching no network.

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
| `held` | — | shipped |

Bare, the verb adds up the launches of the session the command runs under: how
many, by how they ended, the money spent per key, the estimate, the tokens and
the API time; a flag names one run, another session or every launch instead.
Its full listing shows, over the same scope, one row per launch: its id, how it
ended, the session or run that asked for it, its work, billing route, model and
figures, and the JSON carries that listing whichever form is asked. With no session to name
and no scope given it says so in one line when nothing is on record, and refuses at
exit 2 when launches are, as it does for two scopes at once.

The sub-verb for held calls is the detection half of iss-2612011407194598
(dcn-2612141233545122), and reads a host session's transcripts rather than the
ledger. It names each sub-agent's foreground shell call, edit, write or
notebook edit with no result for longer than the host's default ten-minute shell
limit allows (twelve minutes by default, never under eleven; a machine that
raises the host's limit raises the threshold to match), which can only be
waiting on a person: the agent's transcript, the call's id, the age, the start
and the command or file, clipped and made terminal-safe
(`internal/core/heldcall`). A call queued behind another of its turn, of any
tool, starts when that one ends. The agent tool and a server's tools can run
long and are never held, so a stall behind one of them, such as a server call or
a web fetch itself waiting on a person, is silent; every hold on record was a
shell call, and reporting the long-running tools would wake a watch on agents
still working. It reads the sub-agents folder of the session folder it is named,
each transcript from its last 64 MiB; one untouched for a day, since a held
agent writes nothing, is read from its last 64 KiB and further back, within the
same 64 MiB, until the read holds the start of the turn of its first unanswered
call, because a held write carries its whole content on one line, or, with
every call in it answered, the end of a turn, because a turn's read-only shell
calls run side by side and can be answered out of order. It follows no
link and lists at most fifty holds. A call already reported is named back by its
id as printed, in which every character but letters, digits and four marks is
shown as an underscore. It refuses at exit 2 when no session folder is named, since a verb
cannot learn a session's transcript path; only the hooks are handed one. It
exits 1 when a call is held, as the other finding verbs do, and 0 when none is.
Watching, it reads again every two minutes by default and exits on the first
hold the caller has not named as already reported, so a session running it in
the background is woken, and re-armed, is not woken again by the same call. It
signals no agent. A drive needs no watch: its lanes run the host in print mode,
where a permission question goes to abcd's guard or is refused.

## The record

`runner.RecordLaunch` is the one way an entry is written. It writes the entry
marked running, runs the launch it is handed, and completes the entry from what
the launch returned; handed no launch, it writes the placeholder for a role
handed to the host. The runner's dispatcher wraps every adapter run in it, so a
build's and a drain's lanes, the drain's judge and the planning interviewer are
covered, and a launcher outside the dispatcher calls the same function. A launch
it cannot record is not started.

The store is `~/.abcd.noindex/agents/`, one file per launch holding one line of
JSON. The run state names nothing of it, and its schema version does not move.
A reader takes what it knows, names an entry above its own version and any file
it cannot read, and never writes; running is judged on the process, and an entry
whose process is gone reads as lost. The billing route is what abcd handed or
what the stream shows, never an account it looked up: a named key is the key
route, a stream carrying rate-limit windows is the subscription's, and neither is
unknown. Only a key's cost counts as spend, and no key's value is ever read or
written. Any other cost is an estimate of work abcd did not bill to a key it
named. It may still be billed, and whoever relays the figure says so: where usage
credits are switched on in the provider's account, a subscription's work past its
plan's limit is billed to them (iss-2612240537541421), and a launch placed in
neither route may have used a key abcd did not hand over.

Retention is pruned by the next writer: 30 days and 20,000 entries unless
`ledger.retention_days` or `ledger.retention_count` says otherwise, and never
inside 32 days, the longest calendar month a key's budget counts plus a day. The
store holds every repository's launches and each launch prunes it by the figures
it read, so only the machine's figure binds every launch: a repository's figure
holds for that repository's launches, and only where it is longer, and another
repository's launch still prunes by its own. The next writer also clears a
temporary file a crash left more than a day ago.

An entry holds no prompt, no answer and no credential. A key is named by its
credential-store name, and a launch handed a name shaped like a value is refused;
a failure's reason has every secret span sealed, and a validator's refusal, which
quotes the answer, is recorded only as a refusal.

The status line's row and an unattended run's summary read this ledger once they
ship; they are the spec's remaining steps.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd agents`

Sub-verbs: `abcd agents held`.

| Flag | Type |
|---|---|
| `--all` | bool |
| `--list` | bool |
| `--run` | string |
| `--session` | string |

### `abcd agents held`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--after` | duration |
| `--poll` | duration |
| `--session-dir` | string |
| `--skip` | stringArray |
| `--watch` | bool |

<!-- surface-appendix:end -->
