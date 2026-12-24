---
name: abcd
description: "Render the status board, or say what one record id is and its next move: Writes nothing; refuses any other positional argument."
argument-hint: "[<record-id> [--edit]]"
block: people
---

# `/abcd` where-am-i

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain abcd`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Run the abcd binary's read-only status board for the current repo and show it to
the user. This command writes nothing in the repository. The only writes are
the CLI front door's, made before this command as before others: It narrows
an existing `~/.abcd.noindex` this account owns to the account alone where its
permissions are wider, and, where that folder exists without its
`gitignore-laid` marker, lays `~/.abcd.noindex/.gitignore` and that marker
once.

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" --format markdown
```

Paste its output to the user unchanged, in one fenced block: add nothing inside the fence, and retell none of it outside the fence. The output is the view for the product thinker, a few plain lines: what is being built, the next three things to build, and how many more are ready or parked. It is drawn for a person to read as it stands.

## In a terminal

Bare `abcd` in a terminal, with no `--format`, draws the product thinker's
view as a summary instead of the rows: what is building, grouped into
issues and intents rather than a row each, what is ready to build with the
next one up in grey, what is parked, the facilitator mode with where it is
set, and the copy of abcd in use, then `abcd --list` as the command to run:

      abcd product

      ●    3  building
         ├─ Issues                    2
         └─ Intents                   1
      ✓   40  ready to build
              next: Setting abcd up is short, plain, an…
      ✗  268  parked
        auto  facilitator
              set by the project
         dev  in use
              build from source

      Run abcd --list

It is never wider than 52 columns, plain in a pipe, and carries no record id
and no other command. A doubt stands under the title as a few words with
the command that clears it (`! Plugin copies differ`, `! Facilitator mode not
read`). `abcd --list` draws the items themselves, in either view: each record
being built, then each intent ready to build in pick order, its title over
its id and state in grey, and the first one's record as the command to run.
`--list` beside `--format`, a record id or `--version` is refused (exit 2);
`--json` carries every item whichever is asked. `--format text` draws the rows
this page describes below.

## Who merges

In a repository abcd manages the board also draws a `facilitator:` line: the
repository's `facilitator.mode`, whose setting decides it, and what the merge
gate does with a ready pull request in it. The mode is read as the
gate reads it (the default branch's committed `.abcd/config.json` beside the
machine layer, never the checkout's working tree), and the layer that set it.
So an `auto` written in the checkout but not on the default branch changes
neither. The board reads the default branch as this checkout last fetched it
and asks the network nothing, while the gate fetches it first, so after the
mode changes on origin the two can disagree until the next fetch. Under `human` the gate merges once
the technical facilitator approves the head; under `auto` it merges
autonomously once a review pair has passed the head. The product view's rows
(`--format text` and `--format markdown`; the terminal summary draws the mode
and where it is set) draw one line above the version (`facilitator: human (left to each contributor: not set,
the bundled default): merges once the technical facilitator approves`, or
`facilitator: auto (the project enforces it, set in .abcd/config.json at
origin/main): merges autonomously, once a review pair passes`, or `facilitator: human (left to each contributor: this
computer's, set in ~/.abcd.noindex/config.json): …`); the facilitator view draws the same as a row
after the status block, said of the head. A pull request a contributor opens needs an approval of
its head by someone with write access in either mode, which the line does not
repeat. `--json` carries it as `facilitator` (`key`, `mode`, `layer`, `origin`,
and `home_refused` when a refused home decided it). The repository's committed
value decides, so a `human` in `~/.abcd.noindex/config.json` does not hold a
repository that commits `auto`; only where the repository commits none does
that file decide, and a refused home then reads as `human`
(`facilitator: human (left to each contributor: abcd could not read your own
settings file safely): merges once the technical facilitator approves`). A
repository with no commit has no default branch that could say anything, so the
line reads the computer's file alone. When the mode cannot be read, or the
repository has commits and no default branch to read it at, the line says
`facilitator: not read`, with the refusal in brackets, and `--json` carries only
`key` and the refusal as `error`. This is not `/abcd:mode`'s `facilitator`
state, which says whose answer the loop is waiting on right now;
`facilitator.mode` declares who merges.

## The version

The last line of the board's rows is the installed abcd version, in both
views and both forms (`abcd vX.Y.Z`, a list item in the markdown form), and
`--json` carries it as `version`. The version in use also stands near the top
of the rows, under the checkout's heading (under the view label in the
product view): `abcd v0.17.1 · plugin, user scope` names the copy answering
and its version, and `--json` carries it as `in_use` (`version`, `what`,
`differ`, `behind`, `context`, `step`, `notes`, `held`, `gaps`). The terminal summary
of either view names it as its last count, the version as the key
(`v0.17.1  in use`) and what the copy is in grey beneath; a build from source
is `dev`, its commit left to `--json`.
Relay it when the person asks which abcd they are running. When the copies on
the computer differ, the board adds one warning naming the copy behind
(`! This session's plugin behind: v0.18.1`, or `! 2 copies behind v0.18.2`
with each copy beneath), then `abcd update`, the one step that levels every
copy, and grey notes: that the host's `/plugin` updates one scope, and to start
a new session when the session's own plugin is behind. Relay them as printed,
and offer to run `abcd update`, which levels every copy on the person's yes.
When the newest installed release, or a later one, was found held for its plugin
catalogue within the last day, and no plugin copy from abcd's marketplace stands
at it (one that
does shows the catalogue has since named it), the notes say that it waits for
the catalogue, how long ago the catalogue was read, that `abcd update --check`
looks again and that `abcd update` levels the copies once
it is out; there is no `step`, and `in_use.held` carries the `release`, the
release its catalogue names instead (`catalogue_names`) and `read_at`. Relay it,
and do not offer the update yet; you may offer `abcd update --check`, which
reads the catalogue again and keeps or drops the record.
When the session's plugin is behind copies that already agree, the warning
says only to start a new session. A `! A second plugin copy` line names the
host command that removes a plugin copy at project scope; give it to the
person to run, and never run it yourself. A project copy that the project's
committed settings enable is the repository's own, and gets no such line. It is the version `abcd --version` reports, read off the
binary with no network. When the user asks how abcd was installed, how old it
is, or whether it has drifted from the reference it should match, run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" --version --json
```

and tell them the `name`, `version`, `vintage` and `staleness`, plus
`install_mode` when it is present. The key is omitted when no abcd-owned `PATH`
entry resolves (nothing installed yet, a foreign or dangling entry, or an
unresolved plugin root); then say abcd is not on `PATH` yet and point at
`ahoy install` (see *Binary resolution* below) rather than inventing a mode.
Whether a newer release exists is the update verb's check
(`/abcd:update`); ask it only when the user does.

**If `superseded_root` is present, say it FIRST.** It means the binary that just
answered, and so the version on the board, is served from a plugin root other
than the one this session resolves: the version reported is true of that root
and false of this machine. A plugin root is named for the commit it was
installed from, so an absolute binary path pinned into a page expires on the
next update while the root it names stays on disk and keeps answering. Relay
the note as abcd printed it, without paraphrasing: it names both roots, each by
the commit its root was installed from, and abcd has already replaced any
control and bidirectional characters in those names. Never rebuild the names
from a path, and never re-decorate them. Then re-run the board through this
session's own plugin root (reload the plugin surface if the path this page gave
you is the stale one) before reporting a version at all. The note is silent
when the answering binary sits in a source checkout of abcd, whose currency the
`staleness` field already reports.

## The view for the facilitator

When the user asks for the full board, run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" --view facilitator --format markdown
```

and paste it the same way. For the fields below, when you need to reason over
them rather than show them, run `"${CLAUDE_PLUGIN_ROOT}/abcd" --json`: it carries
every field whichever view it names (`view`).

`abcd --view facilitator` with no `--format` draws a summary instead of the
rows (`--format text` draws the rows): what is building, ready to build and parked, the
next intent up in grey under ready, the model roles and the facilitator mode
with where each is set, a count line for each thing waiting on someone (records
that differ at peers, worktrees to clear, reports in the inbox, dependency bumps,
findings owed) with the command that clears it, a short warning for each doubt
(a review out of date, a docs review owed before the cut, the facilitator mode
or the readiness not read, no abcd record), the copy of abcd in use after the
counts, and the build of the next intent up as the command to run:

      abcd facilitator

      ! 1 review out of date
        abcd intent consistency

      ●    0  building
      ✓   40  ready to build
              next: Setting abcd up is short, plain, an…
      ✗  268  parked
          18  model roles
              from the project's table
        auto  facilitator
              set by the project

      Run abcd build itd-2610240823055889

It is never wider than 52 columns, and plain in a pipe; the rows below are
`--format text`'s, `--format markdown`'s and `--json`'s.

The full board names the directory (`dir`, named
home-relative as `~/…`, or by its directory name outside HOME, never by an
absolute path), whether it is a git repo, whether the abcd development record is
present, and which `.abcd/` work tiers exist.

In a repository abcd manages the board also carries one line of presence — the
`statusline` object in the JSON (`state`, `plain`, `elements`), rendered as a
`presence:` line in the text form. It is the same row the host's status line
shows, in plain words: the chip first, naming one role at a time (the role
of the oldest answer that blocks, `technical facilitator` or `product
thinker`, from the state `/abcd:mode` stores; else `abcd-managed`), then `waiting` and how long the answer has waited
(`waiting 2h`) where it blocks and `facilitator.mode` is `human` or not read,
never under `auto`, the count of approval prompts that waited or were
refused while any did, then `repository:branch`. The view the row is drawn
in follows the chip: the product thinker's while the chip names them for a
blocking answer, which leaves the model and the context out. The `facilitator:` element
(key `merging`), the session name and the intent and issue counts are hidden by
the bundled table, and show only where a `statusline` layer in
`~/.abcd.noindex/config.json` or `.abcd/config.json` sets them visible. Where
it shows, the `facilitator:` element names the repository's
`facilitator.mode` and whose setting decides it, in both modes
(`facilitator: auto (project)`, `facilitator: human (computer)`,
`facilitator: human (not set)`; read as the merge gate reads it, from the
default branch's committed `.abcd/config.json` and the machine layer). The
board reads that mode as it draws. The host's status line
names it as last read instead: the prompt hook keeps the reading it takes on
each prompt, the default branch as of the last fetch, and the row shows the kept
one beside the computer's file as it is now, so a refresh asks git nothing for
it. After a fetch that moves the default branch the row goes on naming the kept
mode, with the time it was read (`facilitator: auto (project, read 14:02)`, the
date before it on another day), until the next prompt reads it again. With no
reading kept, or a kept file that is malformed, another repository's, or one
another account could read or change, it says `facilitator: not read`; under a
refused home, `facilitator: human (computer's file not read)`. The merge gate
does not rely on the row: it and everything else that decides a merge take
their own reading. `facilitator.mode` is not the state `/abcd:mode` keeps.
Relay the `plain` text when the
state is not `managed`: it says whose answer the loop is waiting on, and for
how long. The field
is omitted in a repository abcd does not manage. The board reads the state and
never changes it; `/abcd:mode` is the writer.

When a sibling worktree or a local branch of this checkout holds a record that
differs here, the board also carries a `peers` object (`live`, `ids`), rendered
as a `peers:` line. Relay it, and point at `/abcd:peers` for the whole picture.
It is omitted when no peer holds anything that differs.

The row itself is produced by `abcd statusline`, the verb the harness runs on
every status refresh with its JSON payload on stdin. In a managed repository it
prints abcd's row; anywhere else it runs the status command that was recorded
at install time and passes its output through unchanged, so the user's own line
is untouched. It writes nothing, and it is time-bounded: abcd's own work stops
at 500ms and the recorded command at 5s, and at either bound it prints what it
has and exits 0. Each element after the badge can be switched off in
`~/.abcd.noindex/statusline.json` (`merging` is the switch of the
`facilitator:` element, which names `facilitator.mode` in either mode, and
`prompts` the count of approval prompts recorded as
waiting or refused that `/abcd:mode` lists, `2 prompts waited, 1 refused`, the
row's third part after the badge and `waiting`, shown only above zero). A
switch there never shows an element the bundled table hides: Only
`statusline.elements.<key>.visible: true` in `~/.abcd.noindex/config.json` or
`.abcd/config.json` does, while neither sets it `false`. An element that
cannot be read drops and is named on stderr. `/abcd:ahoy install` offers and wires it, after a yes and only
to the trusted PATH install abcd recorded, never to the plugin's own copy;
nothing here invokes it.

When reports from managed repositories wait in the user account's inbox, the
board's JSON form carries an `inbox` object (`reports`, `senders`) in either
view, and the facilitator's view (`abcd --view facilitator`) draws it as an
`inbox:` row; the bare board, the product thinker's view, draws no such row.
Relay the count and point at `/abcd:inbox`, which lists them; the field is
omitted when nothing waits.

When the repository's list of findings holds an entry, the board carries a
`findings` object (`open`, `private`, and `newer` and `full` where they
apply), rendered as a `findings:` line in the facilitator's view; relay the
counts and point at `abcd capture owed`. When this repository's lane in the
worktree store holds worktrees, it carries `worktrees` (`held`,
`reclaimable`, and `fenced`, those in a fenced launch, where there are any), a
`worktrees:` line pointing at `abcd ahoy worktree prune`.
When origin's bot dependency branches, as last fetched, wait on a person
because the repository declares re-authoring with no owner, it carries
`dependency_bumps` (`owner_set`, `branches`), a `bumps:` line pointing at
`abcd launch reland`. While a drive has written its state in this checkout, it
carries `drive` (`state`, `line`): The facilitator's view draws the whole line
as its `drive:` row, and the product thinker's view draws the drive's state and
its until alone as its first `building:` line. Each field is omitted when it
has nothing to say.

Once a model-tier routing table is accepted — `.abcd/config/oracle-routing.json`
in the repository or `~/.abcd.noindex/oracle-routing.json` on the machine — the board
carries an `oracle` array, one object per agent (`agent`, `winner`, `layers`,
each layer with `layer`, `origin`, `tier` and `fan_out`), rendered as an
`oracle:` heading and one line per agent: every layer that holds a row as
`layer=tier`, highest precedence first, the one that applies marked `*`. Relay
the agents whose winning row is not the bundled one. The field is omitted when
no table is accepted, and every delegated step then runs through the harness at
`host-decides`. An orphan row (a name that is no agent) and a fan-out clamped
to the agent's ceiling are reported on stderr; a routing file that cannot be
read omits the lines and says why there.

When review folders sit under `.abcd/work/reviews/`, the board carries a
`reviews` object (`threshold`, `default_ref`, `rows`). Each row names the
folder (`folder`, `kind` — `review` or `receipt` — `scope`, and `spec` when the
folder is a spec's review), the commit it read (`review_of_commit`), and how
many commits the default branch has moved since (`commits_since`); `stale` is
true past the threshold of twenty. A row whose `state` is `unreachable` names a
commit this history no longer holds, and one that is `unpinned` predates the pin
rule; neither has a count. The text render is a `reviews:` heading and one line
per dated review, stalest first, a stale one marked `!`, then one `receipts:`
line: a release receipt gates the release it names and is never re-run, so the
line gives how many receipts there are, how far behind the oldest release it
gated is, and how many pins this history no longer holds, and `--json` lists
each receipt as a row. Relay the reviews marked `!` as reviews to re-run before
they are trusted, and a receipt's count as how old that release is, not as work
to do. The field is omitted when the tree holds no folder.

**A docs review owed.** The docs-currency review and the brief cross-check are
LLM work the host runs, so no CI job runs them; they run in the days before a
cut instead of on cut day (dcn-2612130920522867). Each is judged on its own:
the commit it last read is its committed receipt nearest the default branch's
tip, read from the tree the branch commits. Once `.abcd/development/brief/`,
`commands/` or `docs/` on the default branch differ from that commit, the
reviews row adds a `docs review owed:` line marked `!` for each commit owed
reviews read, naming the gates, the facilitator's summary warns `Docs review
owed before the cut`, and `reviews.docs_review` in the JSON carries `ref`,
`owed` and `gates`, each with `gate`, `reviewed`, `owed` and `merges` (the
commits on the first-parent line since that touched those paths, for display).
The command is `abcd launch receipts --carry <that commit>`: it names what each
reviewer reads again and carries a receipt whose reads did not change
(`/abcd:launch`, *Running the passes ahead of the cut*). Once one gate's
receipt arms the check, a gate with no committed receipt the branch reaches is
owed in full, against no commit and with no carry to run. A repository with no
committed docs receipt is never told a review is owed, and `docs_review` is
omitted.

In a repository abcd manages the board ends with the Now / Next / Later block,
the `status` object in the JSON (`now`, `next`, `later`, `order`), rendered as
a `status:` heading with the three counts, one line per intent under `Now:` and
`Next:`, and a closing `Later: N intents` line that gives Later as a count
alone: its rows are in the JSON and on the site's record health page. Now is every
intent a build run has in a lane (each row's `lane` names the run, the lane,
its next stage, the role it waits on or, in `waiting`, what it waits for when
no agent works (its full check before its push, and since when), its `branch`
once cut, and `in_flight` while that branch exists and the spec is open), then the intent
marked `next_up`. A run started for an issue shows the issue's one-line
summary as its title, prefixed `issue: `, with `kind` `issue` and its ledger
folder as `bucket`; a lane whose pull request has merged (at its land stage,
its branch's tip on the default branch as last fetched) or whose branch is
gone leaves Now. Next
is every other planned intent the readiness gate reports READY, since the
`next_up` intent is listed under Now alone; Later is every
planned intent the gate refuses, its `failing_checks` named, then the drafts.
A planned intent with a spec carries it as `spec_id` on its row. A planned
intent that names the release it must land by carries it as
`target_release` on its row, in any list, and its text line shows `target
<value>` in the brackets. An intent in a lane is listed under Now only, never also under Next or Later.
Next and the `next_up` intent are read
in `abcd build next`'s pick order (`order` is `pick`): the readiest first by the
pick's score, the oldest among equals, and the head passes over an intent that
`abcd build next` refuses from the record alone (an open question, an
unanswered claim section, a hold, an unsettled blocker, no step left to build)
or that is already in a lane, or that another checkout holds (build next's
peers check), so `next_up` is always the intent `abcd build next` would pick.
Relay Now first: it is what is being built and
what comes next. The block is computed each time and nothing stores it.

## Record-id dispatch

Bare answers *what can I do*; `abcd <id>` answers *what is this, and what is
my next move*. A positional matching `^(iss|itd|spc|adr|dcn|adm|srp|rfm)-[0-9]+$` locates the
record in its store — any status folder or bucket — and renders it read-only:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" <record-id> --json
```

The digits take one of two shapes, and both resolve: A short ordinal from
before ids were minted (`iss-188`), or the sixteen-digit timestamp the
minting verbs allocate (`iss-2609120452369809`). A ledger part-way through
adoption holds both, and neither is migrated away: Nothing renumbers an
existing record, because an id is a citation. An `N` in a placeholder such as
`<iss-N>` stands for either shape.

Summarise the `id`, `family`, `status`, `title`, `path`, the `links` edges
(`spec_id`, `specs`, `intent`, `intents`, `related_intents`, `related_issues`, `resolved_by.*`,
`superseded_by` and `held` as present; `specs` lists every spec realising an
intent that has more than one, with each one's status, or says the spec store
could not be read; `held` is a held intent's reason; `intents` is every member a bundle's shared spec lists), and each entry in `next_moves` — the concrete lifecycle move
(e.g. a draft intent points at the planning interview and `intent plan`; an
open issue points at `capture promote` / `resolve` / `wontfix`; decisions are
read). An admission (`adm-N`) and a surprise (`srp-N`) have no folder, so their
`status` is `admitted` or `recorded`; an admission's `links` are its `run`,
`proposal`, `proposal_path` and the standing `disposition`, a surprise's are
`occasioned_by` and `occasion_path`, and neither carries a next move. A reframe
(`rfm-N`) reads `open` or `complete`; its `links` are `occasioned_by`,
`occasion_path`, the three `*_before` fingerprints and, once complete, the three
`*_after` fingerprints and `changed`, and an open one's next move is
`capture reframe --complete <rfm-N>`. A decision record (`dcn-N`) reads
`recorded`; its title is the decision in its own words, its one `links` edge is
its `date`, and its next move says a correction is a new decision. The reading families
(`rdi-N`, `dsp-N`, `rdg-N`) are not dispatched. For an issue id the JSON also carries `ledger` — the `checkout` and
`branch` whose ledger was read — because the same id can sit in another
worktree's ledger in another state; name it when you report. For an issue or
an intent in a checkout with a remote named `origin`, the JSON also carries
`reservation`: the record's reservation on the shared remote as this checkout
last fetched it, read from disk with no fetch, with its `state` (`live`,
`expired`, `released`, `unreadable`, `none`, or `unknown` when nothing has been
fetched here), `holder`, `copy` (`this copy`, or `another copy` when it is the
user's own from elsewhere), `effective_expiry`, the view's `fetched_at` and
`age_seconds`, and `text`, the line the plain render prints. Say how old the
view is; `unknown` is never "free", and `abcd peers` fetches. A shipped intent's
move reads its fidelity-review marker: an owed review names its receipt and the
re-emit command (`abcd intent audit <itd-N>`); a shipped intent with no marker
owes one too, and the re-emit mints its receipt, unless its Audit Notes read
as a hand-written audit (they name the acceptance criteria and give a verdict
on them), when the move reports it audited by hand and owes nothing; a
dead-lettered review is reported unreviewed with its reason; an ingested
review leaves nothing to do. A
shape-matching id found in no store exits non-zero naming the stores
searched — unless a peer holds it (a sibling worktree or a local branch, see
`/abcd:peers`), in which case the refusal names that peer's branch, path and
folder instead; relay it, and do not recreate the record here. An issue whose
file is present but was skipped on read exits non-zero naming the file and the
skip reason, which carries the remedy where there is one; relay both, and do
not recreate the record. Any other positional is refused as an unknown command (exit 2).

In a terminal, `abcd <record-id>` without `--json` draws a summary: the record's
text cut at a word, then its link, then its state (the status, and an issue's
severity, or `held` for a held intent, whose reason is `links.held`) with its
reservation in grey beneath, then the first next move's
command as the Run line:

      abcd iss-2612040543305126

      The stop check asks for a preflight that is…
      Open on GitHub ↗

      Open · minor
      not reserved

      Run abcd capture promote iss-2612040543305126

The link reads `Open on GitHub ↗` and points at the file on origin's default
branch when that branch, as this checkout last fetched it, holds the file and
origin is a github.com https or ssh URL; nothing is fetched. Otherwise the
record's path stands whole in its place, with `abcd <record-id> --edit` in grey
beneath it. On a terminal the link is an OSC 8 hyperlink, underlined; piped,
the words stand alone with the URL whole on the grey line beneath. The Run
command is drawn whole, however wide.

`abcd <record-id> --edit` opens the record's file. When it has a terminal of
its own (stdin and stdout both terminals) it runs `$VISUAL` (else `$EDITOR`) in
place, through `sh` as git runs its editor, the path passed as an argument.
Without one it hands the file to the system's own handler for text files:
`open -t` on macOS, `xdg-open` on Linux with a display; that path runs nothing
taken from the environment and writes no file. It prints nothing; `--edit` with
no record id, with `--json`, at a terminal with neither variable set, or with no
terminal and no such handler exits 2 and opens nothing.
`abcd status` is not an alias of the board: It is a verb of its own,
everyone's status on the shared remote (`/abcd:status`).

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout. In a checkout the
person has listed in `~/.abcd.noindex/dogfood-roots`, or a worktree that
checkout records, `"${CLAUDE_PLUGIN_ROOT}/abcd" hook dogfood-binary` prints
the path of a build of the reviewed branch's tip, as the remote that line
declares last reported it, once it is ready: run that path in place of the
plugin-root binary, and the plugin-root binary while it prints nothing.

**When no binary resolves.** If every rung fails, the fix is **not** to install
Go. A compiler is a dependency of neither supported install route, which both
provision a prebuilt, checksum-verified binary. Tell the user to recover in this
order, no toolchain needed:

1. Restart a session with network access. `hooks/bootstrap.sh` re-provisions the
   plugin-root binary at the start of every session that can reach the release
   origin and finish within 200 seconds; an empty `.bootstrap.attempt` marker with
   no binary beside it means a previous provisioning began and did not finish. On
   a slower connection the next command tries with 540 seconds; a
   `.bootstrap.slow` marker means that ran out too, so no command tries again
   before the next session start. The terminal installer of step 3 has no time
   limit.
2. Reinstall the plugin from its marketplace when its remote is stale (for example
   one predating an organisation rename). Re-adding the marketplace re-points it at
   the live release origin; the install guide gives the exact steps.
3. Install the CLI binary with the one-liner in the README, which downloads and
   SHA-256-verifies the same prebuilt binary into `~/.local/bin`.

`go run ./cmd/abcd` and `go build ./cmd/abcd` serve only a source checkout of this
repo (contributors) or a platform carrying no released binary; they are never a
prerequisite for a plugin or CLI user.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain abcd` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd [<record-id>] [flags]`
  - An example call is `abcd`.
  - What usually follows:
    - `abcd <record-id>`, to see what one record on the board is and its next move.
    - `abcd capture "<text>" --remedy "<fix>"`, when the board shows a defect not yet on the ledger.
    - `abcd build next`, to start the readiest planned intent.
<!-- /generated -->

**User input:** $ARGUMENTS
