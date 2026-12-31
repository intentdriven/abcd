# `/abcd` — Top-Level Where-Am-I Status Board

Type one word and see where you left off. The bare top-level command is the
cross-verb re-orientation surface: not "what does `capture` think", but "what is
the state of this project right now, and what should I do next". It is strictly
read-only, so it is safe to type at any moment, including the moment you are
least sure what is safe. The one exception is a file abcd's own home folder
keeps to ignore itself, which [What ships today](#what-ships-today) states.

It complements the per-verb bare renders (`/abcd:ahoy`, `/abcd:capture`, and the
rest), each of which is scoped to its own surface. This one is the cross-verb
answer.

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
| `peers` | — | shipped |

This is the bare command's chapter, so the rule compares its table with the
command tree in neither direction: the surfaces index is what covers the
top-level verbs. The row is the top-level verb this chapter documents beneath
the board, and it registers no sub-verb of its own. `abcd mode`, which stores
the badge's state and keeps the away mode, has its own chapter,
[`26-mode.md`](26-mode.md). The record-id form is a positional on the root,
not a sub-verb.

## What ships today

Two read-only forms, and no third. Read-only has two exceptions, both the
CLI front door's, not either form's. Before every command it narrows an
existing `~/.abcd.noindex` this account owns to the account alone where its
permissions are wider. Where `~/.abcd.noindex` exists without its
`gitignore-laid` marker, the front door first writes
`~/.abcd.noindex/.gitignore` and that marker beside it, as it does before every
command but the status line
(["`~/.abcd.noindex` ignores itself, once"](../05-internals/03-configuration.md#the-two-abcd-scopes)
in the internals). Nothing is written in the repository, and nothing at all
where the folder is absent.

**Bare `abcd`** draws the status board in one of two views
(spc-2610031844142274), each opening on a line that names whose view it is.
The view for the product thinker, the default whatever role the stored status
names, is a few plain lines: what is being built (one `building:` line per
intent in a lane), the next three things to build (the `next_up` intent first,
then Next in pick order), and how many more are ready or parked, each state a
word and a symbol (`●`, `○`, `•`, or `*`, `o`, `-` without a UTF-8 locale),
each title fitted to one line of the window up to 100 columns, with no record
id, lane, target or command in it. The view for the facilitator, asked for by
name, is the full board described below, each Now and Next row with its spec
id and a lane in flight marked so. Either view can be drawn as a markdown list
a host session pastes unchanged, every line the label, a blank or a list item,
so a title cannot open or close a fence; asking for the JSON form and a drawn
form at once is refused, exit 2, and so is asking for a view or a form beside a
record id. On a Terminal the view label is painted in the role's badge colours
at true colour only, `building` and `next` repeat their word in green and cyan,
and `NO_COLOR` or the board's no-colour switch paints nothing; in a pipe the
board is drawn without colour at 80 columns. One core renderer,
`internal/core/board`, draws both views in both forms; the JSON form carries
every field whichever view it names, with `view` naming it.

With no form named either view is drawn as a summary (Design labs, CLI
output) rather than as its rows, which naming the text form keeps. Both open
on building, grouped into issues and intents rather than a row each (a
drive's state in grey beneath), ready to build (the next intent up in grey
beneath) and parked, and close their counts on the copy of abcd in use (a
build from source as `dev`, its commit left to the JSON form). The product
thinker's adds the facilitator mode with where it is set, and the command
that lists the items as the one to run, with no record id and no other
command. The
facilitator's adds the model roles and the facilitator mode with where each
is set, a count line for each thing waiting on someone with the command that
clears it, a short warning for a review out of date and for a docs review
owed before the cut, with the command that starts it, and the build of the
next intent up as the command to run. Both warn, in a few words, of copies
that differ, a facilitator mode or a readiness not read, or no record.
Asked for the list, either view draws the items themselves, each record
being built and then each intent ready to build in pick order, its title
over its id and state; the list is refused beside a form or a record id. The text form named, the
markdown form and the JSON form carry the rows.

The full board, the facilitator's view, is a snapshot of the current
directory: the directory itself, whether it is a git repo, whether an abcd
record is present, and which of the `.abcd/` work tiers exist. The directory is named home-relative
(`~/…`), or by its directory name outside HOME, in the text form's line after
the view label and in the JSON form's `dir` alike, never by an absolute path
(iss-2609281613094952): the board is the output most often pasted, and no
consumer acts on `dir`. The text line masks a control character or bidi control
in that name, as every other board line does (iss-2609281736483740); `dir`
carries the name as it is, escaped by the JSON encoder where it is a control
byte. The plugin command draws the product thinker's view as markdown, the
facilitator's view as markdown when the full board is asked for, and the JSON
form only when the agent reasons over the fields rather than shows them.

The text form answers in words: `yes` or `no` for the repository and the
record, and the work tiers named and separated by commas, or `none`. Every
line is laid at the window's width, read through `internal/term` when stdout
is a terminal and 80 columns otherwise, whatever `COLUMNS` says, so piped
output is the same on every machine; a longer line breaks at a space and
continues four columns past where it began, never at column 0, through the one
wrap `internal/textwidth` holds (iss-2610031207397996). The levels are indented
two, four and six columns.

**`abcd <record-id>`** takes a single positional matching `iss-N`, `itd-N`,
`spc-N`, `adr-N`, `dcn-N`, `adm-N`, `srp-N` or `rfm-N` and reports, read-only, what that
record is, where it lives, and the concrete next move for its lifecycle state.
An admission and a surprise are ledger records with no lifecycle folder
(spc-2609020626040342): their status reads `admitted` and `recorded`, their links
are the records they join to, and neither has a next move. A reframe record
(`rfm-N`, spc-2609020626048705) reads `open` until its after half is written and
`complete` after; its links are its occasion, the before fingerprints and, once
complete, the after fingerprints and the surfaces that changed, and an open one's
next move is its completion. A decision record (`dcn-N`,
itd-2609151138388536) reads `recorded`; its title is the decision's own words,
its link is its date, and its next move says a correction is a new decision.
The reading families have no record dispatch. Bare answers *what can I
do*; the id form answers *what is this, and what is my next move* (spc-26,
itd-121). For a shipped intent the move is its fidelity-review state, read by
the intent store's one reader of the review marker (itd-2609150819445595): an
owed review names its receipt and the re-emit command; a shipped intent with no
marker owes one too, and the re-emit mints its receipt, unless its Audit Notes
read as a hand-written audit (they name the acceptance criteria and give a
verdict on them), when the move reports it audited by hand and owes nothing; a
dead-lettered review is reported unreviewed with its reason; an ingested one
leaves nothing to do, unless its verdict left a check owed (ruling DQ1c), when
the move names the owed check, the issue carrying it and the re-emit that
rewrites the request for the re-run.
For a ready planned intent, and for its open spec, the move is closing the spec,
and it says that the close ships the intent when no open spec still names it. A
positional on the namespace root is not a `show` sub-verb, so the form stays
inside the naming discipline. For an issue id it also names the checkout and
branch whose ledger it read, as every ledger verb does: a stderr line in the
plain render and a `ledger` member in the machine-readable one
(iss-2609202053570475). For an issue or an intent in a checkout with a remote
named `origin`, it names the record's reservation on the shared remote
(itd-2609091034175565), read from disk alone through the reader every render
shares (`claim.View`), with no fetch and no push: a grey line under the plain
render's state and a `reservation` member in the machine-readable one (`state`,
`holder`, `copy`, `effective_expiry`, `released_by`, `unreadable`,
`fetched_at`, `age_seconds`, `text`). The grey line says `not reserved`,
`reserved by <holder>`, `reserved here` or `reserved by your other copy`; the
member's `text` carries the effective expiry and the view's age (`as of the last
fetch 12 minutes ago`). A view no abcd fetch dated, holding nothing for the
record, reads `unknown` in the member, never `none`, and the plain render warns
`Reservations not fetched` with `abcd peers`, which fetches; one a plain `git
fetch` left is shown with its age unknown.

The plain render is a summary (Design labs, CLI output), at most 52
columns: the record's text cut at a word, then its link, then its state (the
status, an issue's severity or a held intent's hold beside it) with the
reservation in grey beneath,
then the first next move's command, up to its first flag or placeholder, as the
Run line. The link is `Open on GitHub ↗`, pointing at the file on origin's
default branch, when origin is a github.com https or ssh URL and that branch as
last fetched holds the file (`record.WebLink`, no fetch); otherwise the record's
path, whole, with the command that opens it in grey beneath it. On a terminal
the link is an OSC 8 hyperlink, underlined; piped, the words stand alone with
the URL whole on the grey line beneath. The edit form opens the record's file:
with a terminal of its own (stdin and stdout both terminals) it runs `$VISUAL`
(else `$EDITOR`) in place through `sh`, the path an argument, never script
text; without one it hands the file to the system's text-file handler
(`open -t` on macOS, `xdg-open` on Linux with a display), running nothing taken from
the environment and writing no file. It needs a record id, has no
machine-readable form, and exits 2 at a terminal with neither variable set, or
with no terminal and no handler (dcn-2612050158438591).

A bundle's shared spec is read through every member it lists, as its close
reads them (itd-34): its links carry `intents` beside `intent`, a superseded
member is passed over and named, and the move reads each member still in force
— the open specs a closed spec's members wait on, or the readiness of each
member an open spec defers to.

Any other positional is refused: the CLI exits **2** with `abcd: unknown command
…` on stderr, which is the framework's usage-error convention. `abcd status` is
its own verb, everyone's status on the shared remote
([`39-status.md`](39-status.md)), not a record read, and `abcd help` prints the grouped verb list the
[register](README.md#how-the-help-lists-the-verbs) describes and exits 0.
A shape-matching record id found in no store is a structural fault: the command
exits non-zero with a diagnostic naming the store it searched, never a silent
fall-through to the snapshot. When the id is in no store here but a peer holds
it (below), the diagnostic names that peer's branch, path and folder instead of
answering not found. An issue whose file is in the ledger but that the reader
skipped on read (an unknown or retired property, a malformed frontmatter block,
a malformed filename) is not answered as not found either: the diagnostic
names the file and the reader's own skip reason, the same line the ledger's
listing prints beside that file, so a reason that carries a remedy carries it
here too.

Binary-backed `/abcd:` verbs route through the transport-agnostic core (the CLI
is the front door today; an MCP server follows later, per
[adr-23](../../decisions/adrs/0023-transport-agnostic-core.md)). Not every verb
does: the library page's consulting and registering steps run as host-side markdown over the sources corpus,
and reach the binary only through the `library` verb, which makes every write to
the corpus. The install's preparation workflow, on the ahoy page, is the mixed
case: its audit half runs `abcd lint`, and its adoption half is binary-backed
too and writes — the identity verb's initialiser records the repo's identity
block and registers the surfaces held to it, and the ahoy installer lays the hooks, the
banlist stub and the gitignore rules. What the markdown owns is the interview
around them: which file carries the identity, what the tagline should say,
whether the attribution gate is wanted. The command decides; the binary writes.

**The facilitator line** (itd-2610150602547271, spc-2610161609350616,
iss-2610262034286775): in a repository abcd manages, the board names
`facilitator.mode`, whose setting decides it, and what the merge gate does with
a ready pull request in it, read through the gate's own resolver: `facilitator.mode` as the
default branch's committed `.abcd/config.json` and the machine layer declare
it, never the checkout's working tree. The board reads the default branch at
the tip this checkout last fetched and asks the network nothing, where the gate
fetches it first, so after the mode changes on origin the two can disagree
until the next fetch. The committed value decides, the person's own global
setting only where it commits none, and a refused home reads as `human`.
Under `human` the line says the gate merges once the technical facilitator
approves the head; under `auto`, that it merges autonomously once a review pair
has passed the head. The product view draws a line of its own above the
version (`facilitator: human (left to each contributor: not set, the bundled
default): merges once the technical facilitator approves`, `facilitator: auto
(the project enforces it, set in .abcd/config.json at origin/main): merges
autonomously, once a review pair passes`); the facilitator view draws the same as a row after the status block,
said of the head. The label is `facilitator:` (iss-2610262034286775), never a
bare `mode`. A contributor's pull request needs an approval of its
head in either mode; the command page says so, and the line does not. The JSON
carries a `facilitator` object (`key`, `mode`, `layer`, `origin`, and
`home_refused` when a refused home decided it). A repository with no commit
reads the machine layer alone. A read the resolver refuses, or a repository
with commits and no default branch to read the mode at, is drawn as `not read`
with the refusal in brackets, and carried as `key` and `error` alone; every part is masked before
it is drawn, since the refusal can quote a key a configuration file wrote. In
an unmanaged repository the line is absent and the field omitted. It is not
`abcd mode`'s `facilitator` state, which is whose answer the loop is waiting on.

**The presence line** (itd-200, spc-70) adds to the four fields: in a repository abcd manages, the text render carries a
`presence:` line and the JSON a `statusline` object, both the plain form of the
same row the host's status line shows — the chip first, naming one role at a
time (spc-2611281205023617 step 2): the role of the oldest answer that blocks
(`technical facilitator` or `product thinker`, from the state `abcd mode`
stores, dated by its file's modification time), else `abcd-managed`; then `waiting` and the answer's age
(`waiting 2h`), red with no background and the chip's word red with it, where
the answer blocks and `facilitator.mode` resolves to `human` or is not read,
and never under `auto`; then the prompts count while any wait, then the
repository and the branch, as `repository:branch`. The view the row is drawn
in follows the chip and the mode: the product thinker's while the chip names
them for a block, which leaves out the model, the context, the agents and the
pull requests, else the facilitator's working by hand or under `auto`; no
setting chooses a role. The chip has a rung for a running build and one for a
review a person owes, but no release yet reads either, so the chip shows
neither. The `facilitator:`
element (key `merging`), the session name and the record's counts are hidden by
the bundled table (spc-2611281205023617 decision 40) and show only where a
`statusline` layer in `~/.abcd.noindex/config.json` or `.abcd/config.json`
sets them visible. Where it shows, the `facilitator:` element names the
repository's `facilitator.mode` in both values and whose setting decides it
(`facilitator: auto (project)`, `facilitator: human (computer)`,
`facilitator: human (not set)`);
[`26-mode.md`](26-mode.md) says how that element is read. The
board reads the mode as it draws; the host's row shows it as last read, which is
the default branch as of the last fetch (iss-2610302057380175): on each prompt
the prompt hook keeps what that branch's file said, with the ref and the tip it
was read at and the time, in one owner-only file per repository under
`~/.abcd.noindex/facilitator-mode/`, which its worktrees share. A refresh reads
that file, the ref files that say whether the tip still stands, and the machine
layer as it is now, and asks git nothing for the mode. A tip that moved leaves
the kept mode named, with the time it was read (`facilitator: auto (project,
read 14:02)`, with the date on another day), until a later read replaces it. A
kept reading that is missing, malformed, another repository's, or in a file
another account could read or change is `facilitator: not read`, never `auto`
and never `human`, and so is the mode of a repository with commits and no
default branch to key one on; with no commit at all, the machine layer alone is
asked. Under a refused home the row names the resolver's `human` and that the
computer's file could not be read. `facilitator.mode` is not the state
`abcd mode` keeps. It is for the row to show: the merge gate, `abcd land`,
the guard, the prompt line and the board each take their own reading and never
open it. The state behind the badge is what `abcd mode` stores at
`.abcd/.work.local/mode`; the board reads it and never writes it. In an
unmanaged repository the line is absent and the field omitted. The board is the
fallback for a host with no status surface, so it renders the line even where
the user-level setting has switched the status line off, and it never runs the
previous status command that `abcd statusline` falls back to.

**The badge is true at every stop** (itd-2609212130146198,
spc-2609212139593041). The badge, the chip since spc-2611281205023617, reads
exactly one of its labels and never the bare tool name, and its colour ends at
the badge: the closing
sequence restores the default foreground and background and nothing else, so
the rest of the row keeps whatever styling the host gives it. The two moments
the badge must change are two moments the hooks already see. Before abcd's
question, which is headed with its number (`Q1`, `Q1a`, `Q2/5`) and names no
person, the agent sets the state to the person it is for with `abcd mode`
(itd-2610230756259215 decision 37). When the guard hook, on the host's
question tool, admits abcd's own question (one with a header in abcd's
grammar, [`17-guard.md`](17-guard.md)), it writes a `question_open` marker
beside the state in `.abcd/.work.local/`: a number-form header sets no state
and is marked open under the state the agent set, and a header in the older
form, a role word first (`Product Q2`), still sets the state from its role,
naming whom the question is for. abcd's question is never refused on the
mode. A question with no header in abcd's grammar is another tool's and runs
unchecked, but where the state names somebody it is marked open under that
state too, with nothing written to the state, so an abcd question whose header
missed the grammar does not leave the state parked. The answer resets it: the question tool's `PostToolUse`
hook, when the answer comes back, or the prompt hook on the next human message
where the host runs no `PostToolUse`, finds the marker and, when its word
matches the state in force, resets the state to managed, clears the marker and
says so in one line on stderr. A marker naming another state is stale (its
question was refused and abandoned, and the state set again since): it is
cleared and the state left as set. A state store the reset cannot read is no
evidence of a state set since, so it is reset to managed all the same. With no
marker neither hook changes anything, so a state the human set by hand survives
the message they type next, and `abcd mode <state>` clears a marker naming
another state, keeping one naming the state it sets. The guard names the
asking session in a second file beside the marker, `question_open_session`,
written after it and cleared after it; the marker itself stays one word, so
an older release reads it unchanged. A session start runs the same reset
(spc-2611281205023617 decisions 34 and 36; iss-2609291032194222) where the
session that asked is the one starting or is no longer live, so a question a
crash, a killed terminal or a clear left open does not park the state for
good; a question another live session holds stays, with its age, and so does
a state set by hand. A marker with no session file beside it, or one older
than it, resets only where no other live session started in the checkout,
and nothing resets where the live sessions cannot be read. At a stop that is not a question the agent sets the
state itself with `abcd mode`, naming whom it addresses. A repository abcd
does not manage, or one without the local tier, has no badge, and its
questions are still held to their limits by the guard hook ([`17-guard.md`](17-guard.md)); there the mode is neither read nor set.

**Session names** (itd-2610111707085098, spc-2610152057143798). Each session
the hooks run in takes a persona name, unique across the machine: the
repository's personas in order (`.abcd/development/personas.json`, else the
bundled Alice to Nia), then the same names again as Alice Two up to Nine. The
session-start hook reserves the next free name in the machine register,
`~/.abcd.noindex/sessions/names.json`, beside the host process that runs the
session, and sets no title; the prompt hook sets the title at the
session's first prompt, because the host ignores a title equal to the one a
session already has, and a title set at start never reached its session list.
The title carries the repository's name in front of the name, so a person can
tell one terminal window from another, and the version of the abcd that is
running after it: `myproject: Alice (v0.18.1)`, or `myproject: Alice (v0.17.1,
outdated)` when another installed copy is newer, or `myproject: Alice (dev
<short commit>)` for a build from source or the dogfood build
(dcn-2612041812481804); a session that takes the next free name carries both
too. The repository's name is that of the main checkout's folder, for a session
in a linked worktree as well, read from the project folder the host names to its
hooks, else from the folder the prompt's payload names. No remote and no network
are asked. A folder name is free text that other sessions' models read in the
session list, so only ASCII letters, digits, dot, underscore and hyphen are
kept, any other character becomes a hyphen, it is cut at 24 characters, and no
dot, underscore or hyphen is left at either end.
Outside a git repository, in a worktree of a bare repository, and where nothing
of the folder's name is left, the title names no repository; nor does a title
with no version, because the version is what marks a title with a repository as
abcd's own. A title that names a repository keeps that name wherever the session
goes on to work. The version is read from the running binary, so the dogfood or
source build is named where it answers a hook that is handed a plugin root,
and where a plugin's binary and its manifest name different releases, the title
gives the one the binary names; a read that learns nothing of the running binary takes the version of
the copy answering. Every later prompt whose title is the register's name for
the session followed by such a version, with or without a repository in front,
works the version out again, and the repository where the title names none, and
where the result differs the hook sets the title again with the same name, with
no notice and nothing written to the register (dcn-2612250949558409); where it
is the same, no title is set. That check waits one second for the copies and keeps the title
when the read is not done by then or names no version. The hook leaves alone a
title that has no version, a title under some other name than this session's,
and the title on any sub-agent's prompt, so a session whose first title carried no
version stays without one. The repository and the suffix are display only: the
register holds the bare name, and every comparison of names reads the session's
title without them, so a title already carrying them is never read as a name the
person gave. A repository in front is read off only a title that also ends in
such a version and holds, between the two, a name abcd could have handed out, so
a typed title that opens with a word and a colon stays whole. The status line
can show the name directly after the badge,
without the repository, which the row names in an element of its own; the
bundled table
hides it (spc-2611281205023617 decision 40), so it shows only where a
`statusline` layer in `~/.abcd.noindex/config.json` or `.abcd/config.json`
sets `session` visible. The register
records, by session id, which names abcd gave (the newest 512), and only a
session start with source `fork` reads a title as inherited. A name the person
gave is never replaced, except in a fork of it once abcd has given another
session that name: the fork reads the name as abcd's, and at its start or any
later resume takes the next free name while a session holding the same name
runs. A resumed or cleared session keeps its name unless a running
session was given it since; a fork takes the next free name at its first
prompt while the session it came from runs. A name is not handed out again
while any named session runs, except that of a session resumed after its
record aged out of the newest 512, and naming restarts at the first persona once
every named session's host process has ended. A session's name is free only
when the process that last held it is gone, judged by its process id and its
start time together, so a process id the system has given to a later process
does not keep a name held. A register holding any name that is not a persona
name, alone or with one of the round suffixes Two to Nine, is refused as an
unreadable one is. Every prompt re-asserts the
session's hold on its name. When the register has no entry for a session that
carries the name abcd gave it (its start could not take the register's lock or
read the process table in time), the prompt makes the entry again for the
process now running the session. A fork whose start cannot read the process
table is recorded as given its inherited name all the same, so its prompt does
this too. A cleared session whose start could not hold its name, and which has
no record of its own, takes the record and the name of the session before the
clear when that session's entry is on the same host process; when the only
entry accounting for its title is on another host, the title is recorded as
the person's own. When another running session holds the same name, the
session whose claim on it came later in the register takes the next free name,
and that prompt sets it as the title and says, to the session and to the
person, which name it now has; the other session keeps its name and is told
nothing. Two sessions run by one host process that were both given a name are
two claims, so the later is renamed in the same way. The host discards a
hook's whole output when the hook overruns, so a prompt that still carries the
old title after a rename is sent the new name and the notice once more, and
after that the old title is left to the person. A prompt whose session's entry
is in place, its own and first of its name, with nothing owed, takes no lock
and reads no process table. A prompt that cannot take the lock within two
seconds, or cannot read the process table within one, keeps the title, takes no
name, gives no notice and writes nothing, the title included, with one line on
stderr, and the next prompt tries again. A sub-agent's prompt does none of
this. The board's presence line carries no name: it has no host payload to read
one from.

**The peers line and `/abcd:peers`** (itd-2609091416295622,
spc-2609202056480020). A peer is a linked worktree sharing this checkout's git
common dir, read off its disk so an uncommitted capture is seen, or a local
branch no worktree has checked out, read from the object store; one read-only
reader (`internal/core/peers`) serves both, and the register
(itd-2609150819440345) is the third source it leaves empty. Per live peer it
lists three kinds of row by filename: an issue open there and absent here, an
issue open here and resolved or won't-fixed there, an intent drafted there and
absent here, each with its title where the file reads. A peer whose worktree is
gone, or whose branch is merged into the default branch as last fetched (a
worktree only when its record folders are also clean, because a branch cut at
the default tip is merged by ancestry while an uncommitted capture sits in it),
is skipped and counted. A peer git refuses to answer for, one whose common dir
is another repository's, one whose ledger holds an id in two status folders,
one with no records at the committed layout, one in a fenced launch and one
whose `.git` file cannot be read are each named with the reason and
not read; when the worktree is gone, git refuses it or a launch holds it, its
branch is read from
the object store instead, so a dead worktree never hides an unmerged commit.
A held worktree whose branch is read that way is not counted as one whose
holding is unknown, so a running launch stops no other start; a held one with a
detached HEAD has no branch to read and is. The board carries one `peers:` line (JSON `peers`: `live`, `ids`)
only when some peer holds a record that differs here; `abcd peers` prints the
whole picture: as text, a summary counting the peers, the reservations held
and the records that differ, each record once (a narrowing flag lists one
kind's records, the full listing each peer's rows), or in its JSON form, with every worktree named
home-relative, or by its directory name outside HOME, never by an absolute
path (iss-2609281329007423). The same reader answers the not-found paths of `abcd <record-id>`, of
resolving a capture and of the intent audit, consulted only after the local
lookup fails. That reader writes nothing, takes no lock and fetches nothing.

**The reservations in `/abcd:peers`** (itd-2609091034175565,
spc-2610031753359849). `abcd peers` reads the reservations on the shared
remote; its JSON form carries them, its text counts those held, and both its
own full listing and the status verb's list each one with its
holder, footprint and expiry. Its first network act is a fetch
from `origin` of every `abcd/reserve/` branch, and every `abcd-reserved/`
branch an older release wrote, with pruning, of the default
branch and of `origin`'s release tags, which updates the remote-tracking
reservation branches and the release tags abcd keeps under
`refs/abcd/release-tags/` ([`37-reserve.md`](37-reserve.md#the-release-hold)),
and stamps when it ran in the local tier. A release tip that records
withdrawals not yet settled is also read against the forge's record of who
pushed it, once per tip. More follows when a release of the reader's has ended
with pull requests it withdrew not yet re-armed: a tombstone is pushed, each is
re-armed on the forge or skipped, a second tombstone records every state, each
one re-armed, found armed or skipped for its owner gets one fixed comment
(`settled` below), and the reservations are fetched again. Each reservation is listed with its
record, holder, footprint, effective expiry and state (`live`, `expired`,
`released` by its tombstone, by the record being finished on origin's default
branch or, for a release, by its tag being on origin, or `unreadable` with its
fixed reason and the end of its hold), its own copy's marked, a live drain lane's stage when its renewal
names one (`Abcd-Stage`, one of `worktree`, `brief`, `implement`, `validate`
and `land`, written by a lane's renewal, or by a drain's reservation that
renews the live hold of a lane a concurrent build started, never by a fresh or
taken-over reservation; a later renewal naming none clears it), then a line
for each release being cut (a live reservation of the release itself, which
holds every other session's merge until its tag is on origin), and each
person's count of live reservations, which leaves a release out; every value a writer chose is shown quoted and
terminal-safe. Below them, each holder's hand-back tombstones of the last 24
hours by their `Abcd-Released-At`, with each one's record and kind, newest
first, at most ten per holder and the rest counted; one dated more than
`lease.Skew` ahead of the reader's clock is not listed. Both are read from
the same view, so they add no network act (spc-2610161044461448 step 18,
dcn-2610161040394970). The JSON form adds `reservations` (each live one with
`stage` when it carries one), `live_by_holder`, `release_holds` (one per
release being cut), `lapsed_releases` (one per release whose cut lapsed with
no tag on origin, holding no merge), `hand_backs_by_holder` (`holder`,
`hand_backs` of `record`, `kind` and `released_at`, and `more`),
`release_withdrawals` (each release's withdrawn pull requests by state: held,
admitted, due (read from the reader's own newest push to the branch, as the
forge's record of pushes shows it, as an act's settle reads them, so one
nothing re-arms is never due: the reader's own, and a paired declared id's
that its login's own newest push records, and an unpaired declared id's that a
reservation under it pushed by the reader's own login first recorded, each
entry under one of the reader's ids, the kept one included, only when the
account that id is held to pushed the reservation that first recorded it),
stranded (another person's, and a declared id's this copy does not act on),
skipped, and `by_hand` (on an ended release, the ones recorded before the
holder id, which no copy re-arms and their authors re-arm by hand), with
`holder_claimed` (true when the holder is a holder id that is not
the reader's), `unpaired` (each unpaired declared id among the stranded),
`due_awaits_holder_id` (true when the reader keeps no holder id yet and
`ABCD_HOLDER_ID` is not set, so the due ones stay held until their next
reservation or announcement), `holder_id_refused` (the class of the refusal
when the reader's id is set or kept but refused, which every act refuses
over),
`reader`, `not_read` (the commits other accounts pushed above the reader's
newest push, counted by pusher, never read) and `unplaced` (why that push
cannot be found or placed, when none of the reader's is listed), `lapsed`
when its lease lapsed before it ended still holding some, which its own
person's next act ends five minutes later, and `not_ended` naming the holder whose tombstone the forge's record
does not show they pushed, which ends nothing either), `lost_withdrawals` (each recent release's withdrawals a later
commit dropped), `settled` (each ended release of the reader's whose
withdrawals the listing re-armed or skipped, with `not_read`, `unplaced` and
`not_ended`, each once for each tip, `not_ended_claimed` (true when that
holder is a holder id that is not the reader's), and `failures`, a comment not
posted as sent among them, iss-2610222014550692), `ceiling` (the reader's own
live reservations against their ceiling, the repository's
`reservation.max_live` at origin's default branch, ten where it sets none,
which this machine's own figure may only lower, counted by copy, with its warning from four fifths of the limit, present only when the
reader's identity is known without the network and the limit is one a
reservation would not be refused on; `commands/peers.md` lists its fields,
iss-2610231004140527), `drain_in_work` (this checkout's drain in progress:
Its lanes in work against the limit it began with and the layer that set it,
absent with none), `derived_unchecked` (why the listing could not check which
records are finished on origin's default branch, when it could not, printed as
a `not checked:` line) and `view`
(`origin`, `fetched_at`, `age_seconds`). When the fetch fails, the listing renders the view as last
fetched with its age, names the failure on stderr and in `fetch_error`, and
exits 1; the peer rows are unchanged. When `~/.abcd.noindex/holder-ids` is
there and its guarded read refused it, the listing reads no declared id,
carries the class of the refusal in `holder_ids_refused`, and names that
class in one line on stderr, never the file's contents or a login; a holder
id set or kept but refused is named the same way, as `holder_id_refused`,
never its value or the file's contents. A checkout with no remote named
`origin` lists none. The board's peers line reads only the peer reader, and
fetches nothing.

**The inbox row** (itd-2609221656361680) adds one more: wherever the board runs,
when reports from managed repositories wait in the user account's inbox, the text
render carries an `inbox:` line — `3 report(s) from 2 managed repositories` — and
the JSON an `inbox` object with `reports` and `senders`. It is the same count the
session-start greeting says ([`29-report.md`](29-report.md)); it names no sender,
and it is absent when nothing waits. An inbox that cannot be counted has no row:
one line on stderr names the refusal instead.

**The findings row** (itd-2611251831138387, criterion 10) counts the list of
findings abcd keeps for the repository under its own home: when the list holds
an entry, the facilitator's view carries a `findings:` line giving the count
owed, the count private and the verb that lists them, and the JSON a `findings`
object with `open` and `private`, and `newer` and `full` where they apply. It carries counts
alone, never an entry's text, and it is absent when the list holds nothing, as
it is in a repository with no commit to key the list on. A list that cannot be
read has no row: one line on stderr names the refusal instead. The board reads
the list as a hook does and writes nothing.

**The worktrees row** (spc-2609301811532881): Where this repository's lane in
the worktree store holds worktrees, the facilitator's view carries
a `worktrees:` line counting them, those that can be cleared, naming the prune that clears them, and,
where there are any, those in a fenced launch; the JSON carries
a `worktrees` object (`held`, `reclaimable`, `fenced`). They are counted from the peers
scan the board already runs; it is absent while the lane holds none, and a
lane that cannot be derived omits it with the reason on stderr.

**The bumps row** (iss-2611220952509874): Where the repository declares
dependency re-authoring with no owner and origin's bot dependency branches, as
last fetched, wait on a person, the facilitator's view carries a `bumps:` line
counting them and pointing at the command that re-lands them, and the JSON
`dependency_bumps` (`owner_set`, `branches`). It is read from disk alone; the
reland verb asks the forge.

**The drive row** (spc-2611141617199772 step 5): While a drive has written its
state in this checkout, the JSON carries `drive` (`state`, `line`). The
facilitator's view draws the whole line as its `drive:` row; the product
thinker's view draws the drive's word and its until alone, as its first
`building:` line (`building: drive <state> until <time>`,
dcn-2611280725169564).

**The oracle lines** (itd-2609170822093401, spc-2609180535002478) show the
model-tier routing once a table is accepted, at the repository
(`.abcd/config/oracle-routing.json`) or the machine (`~/.abcd.noindex/oracle-routing.json`).
The text render carries an `oracle:` heading and one line per agent in the
roster, listing every layer that holds a row for it as `layer=tier`, flag over
repo over machine over bundled, with the row that applies marked `*`; the JSON
carries an `oracle` array of `{agent, winner, layers}`. The winner is the
resolver's own (`internal/core/oracle`, read through `internal/core/layered`),
so the board and a step cannot disagree. With no table accepted the lines are
absent and every delegated step runs through the harness at `host-decides`. An
orphan row and a clamped fan-out are reported on stderr, and a routing file that
cannot be read omits the lines with its reason there; the board itself never
fails on one.

**The reviews block** (itd-28, spc-2609211854150455) says how stale each
review has become. Every folder under `.abcd/work/reviews/` is a row: a dated
review names the commit it read in its summary's frontmatter
(`review_of_commit: <full sha>`), and a semantic-gate receipt directory is
keyed by the commit it gates, so its name is its pin. Per pin the board counts
the commits the default branch has moved since (`git rev-list --count
<pin>..<default>`, the default branch resolved as the peers reader resolves it,
HEAD where none does) and flags a row past twenty. The text render carries a
`reviews:` heading — how many dated reviews, how many flagged, the branch
counted against, and the instruction to re-run those marked `!` when any is —
and one line per dated review, stalest first, each beginning at column four: the
count, the pin's short sha, the folder, and `!` after a flagged row. The release receipts follow as one
`receipts:` line, not a row apiece: a receipt gates the release it names and is
never re-run, and RD002 keeps every one, so each release adds a receipt that
stays past the threshold for good. The line gives how many receipts there are,
how far behind the default branch the oldest release gated is, and how many
receipt pins this history does not hold, and points to the JSON, which lists
each. The docs-currency review and the brief cross-check run ahead of the cut
(dcn-2612130920522867), each judged on its own: its committed receipt nearest
the default branch's tip, read from the tree the branch commits, is the commit
it last read, and once `.abcd/development/brief/`, `commands/` or `docs/` on
the default branch differ from it (`git diff <pin> <default> -- <those
paths>`), the row adds a `docs review owed:` line marked `!` naming the gates
and the receipts carry from that pin, the facilitator's summary warns of it,
and the JSON carries it as `reviews.docs_review`; once one gate's receipt arms
the check, a gate with none the branch reaches is owed in full, and a
repository with no committed docs receipt is not told. A review of a spec carries the spec's id in its folder name,
`<YYYY-MM-DD>-<spc-N>-<slug>/`, and the row reads it from there. A pin this
history does not hold (a sha a squash or a rewrite left behind) is
`unreachable` and a folder from before the pin rule is `unpinned`; neither is
counted, and both come after the counted rows. The JSON carries a `reviews`
object with `threshold`, `default_ref` and `rows`, each row `folder`, `kind`
(`review` or `receipt`), `scope`, `spec` when the name carries one,
`review_of_commit`, `state` (`pinned`, `unreachable`, `unpinned`),
`commits_since` (null unless pinned) and `stale`. The block is absent when the
tree holds no folder, and a tree that cannot be read omits it with the reason
on stderr. The reader is `internal/core/reviews`; the reviews-charter gate's
`RD004` refuses a dated review filed without the pin, and `RD001` and `RD004`
refuse the summaries the reader treats as no pin — a symlink, one past 1 MiB,
one with a NUL byte in its frontmatter — so every row after the rule can be
counted.

**The status block** (itd-2609212103568351, spc-2609212138241908) says what
is being built, what is ready, and what waits, computed from the record each
time and stored nowhere (adr-2609292012006845 decision 2). Now lists every
intent the build's state file shows in a lane — a run in progress, with the
lane the loop works on, its next stage and the role it waits on, or the stage
`pending` between lanes — then the head of the pick order marked `next up`, so
Now is empty only when no READY intent may start. Next lists every other planned
intent the readiness gate reports READY: the head is listed under Now alone,
never also under Next (the product thinker's ruling of 2026-10-03 on
iss-2610031207397996); Later lists every planned intent it refuses,
naming the gating checks each fails, then every draft. An intent the state file
shows in a lane is listed under Now only, never also under Next or Later (the
product thinker's ruling BV2 of 2026-09-29). Next and Later are otherwise read
from the shelves and the gate alone, so removing the state file empties Now's
lane rows, returns each intent they named to the list the gate places it in,
and leaves Next and Later otherwise as they were. Next and the head are
read in build next's pick order (itd-2609211116005482): each READY intent is
scored by the read the pick scores through (`intent.ReadinessIn`) and ordered
by the pick's one rule (`intent.PickLess`), the readiest first and the oldest
among equals. The head is the first of them the pick would start: one that
passes the build's record-only pre-start checks, read through the one
statement of them the build runs too (`intent.StartChecksIn`: no open question,
the claim sections answered, no hold, no unsettled blocker, a step left to
build), and not one the state file shows in a lane, as the pick passes over an
intent with a run in progress. Nor is it one another checkout holds: the
board pays the build's peers check (`loop.StatusPeers`, the check build next
runs; ruling CC1 of 2026-09-29), read once and only when a head is in reach,
so the head is always the intent the pick would choose. A peer the listing
names and cannot read holds every record for the head as for the pick, so
neither names one. The site's record health page (`/record/health/`) reads no other checkout: another
checkout's holdings are this machine's state, never a published page's. The
block's `order` field names that order (`pick`).
The text render is a `status:` heading with the three counts, then `Now:` and
`Next:`, one line per intent: its id, its title, and in brackets its lane state
or `next up`, then `target <value>` when the intent names the release it must
land by (itd-2609212103572513 criterion 4), then the reservation another copy
holds on the record (`reserved by octo until <expiry>, as of the last fetch
12 minutes ago`); then `Later: N intents`, Later as a count alone (ruling BV1 of
2026-09-29), its rows left to the JSON and the site's record health page. The JSON
carries a `status` object with `now`, `next` and `later` in full, each row
`id`, `title`, `bucket`, and
`next_up`, `spec_id` (the spec the readiness gate judged, on a planned
intent that has one), `lane` (`run`, `lane`, `stage`, `awaiting`, `waiting`
when the lane waits on no agent (its full check before its push, and since
when), and `branch` and `in_flight` once the lane's branch is cut: in flight while that
branch exists and the intent's spec is open), `failing_checks` or
`target_release` (a planned intent's target, `next` or `vX.Y.Z`) when they
apply, `reserved` when another copy holds a live reservation on the record (or
an unreadable one within its hold) as the checkout last fetched it, and
`order`. The board adds `reserved` from disk alone after the block is read;
the site's record health page never carries it, and it does not move the head (the
build's peers check decides that). A Now row of a run started for an issue carries `kind`
`issue`, the issue's ledger folder as `bucket`, and the issue's one-line
summary prefixed `issue: ` as `title`, read from the issue ledger; a lane
whose pull request has merged (at its land stage, its branch's tip on the
default branch as last fetched) or whose branch is gone leaves Now
(iss-2610090824041378). The block is present in a repository abcd manages and
absent elsewhere, and a record that cannot be read omits it with the reason on
stderr. The read is `internal/core/statusblock`, the one the site's record
health page renders too ([`22-site.md`](22-site.md#the-page-set)); the state file and
the peers are read through the implement loop (`loop.StatusLanes`,
`loop.StatusPeers`), and a fault reading the peers omits the block with the
reason on stderr, as it refuses build next.

## The version

The board's last line is the installed version, as the version flag names it
(`abcd vX.Y.Z`), in both views and both forms, a list item in the markdown
form so the fence rule holds for it too; the JSON form carries it as `version`
(itd-2610090831227812, spc-2610100613109045 decision 4). It is read from the
same `core.VersionInfo` the flag reports, with no network and no subprocess
([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)), and
the first line stays the view label alone. The plugin's board page carries
what the retired version page told an agent: run the version flag for the
install mode, vintage and staleness, and say a superseded root first.

The version in use is also drawn near the board's top, in both views and both
forms (dcn-2612041812481804): in the facilitator's view under the checkout's
heading, indented as a row so the label, the heading and the version line stay
the only rows at column 0, and in the product view under the label: `abcd
v0.17.1 · plugin, user scope`, naming the copy answering (the plugin at user
or project scope, the binary on the command path, a build from source as `dev`
and its commit), read from `internal/core/copies`. When the copies on the
computer stand at more than one version, one warning follows, said as the ahoy
copies list and the session-start line say it (dcn-2612071545079102): the copy
behind in plain words with its version (`! This session's plugin behind:
v0.18.1`, or `! 2 copies behind v0.18.2` with each copy beneath, its version
first), then in grey `abcd update` when it levels a copy behind, `levels every
copy; /plugin updates one scope` when a plugin copy is behind and plugin copies sit at more than one scope,
and `then start a new session` when the copy answering is a plugin the host
loaded and it is behind; a session's plugin behind copies that already agree is
told only to start a new session. While the newest release installed, or a
later one, is on record as held for its plugin catalogue, a day at most and
only while no plugin
copy from abcd's marketplace stands at it, the grey lines say that it waits for
the catalogue, when that was read and how to look again, and that `abcd update`
levels the copies once it is out, and there is no step (iss-2612230109231012). A plugin copy at
project scope for this project adds `! A second plugin copy` with the host
command that removes it beneath, whole on one grey line so it can be copied in one, and never
run (dcn-2612041814302005); a copy the project's committed settings enable is
the repository's own and adds none (dcn-2612071544547822). In the text form the in-use line, the warning and its grey lines keep to 52 columns with their indent; a command stands whole on its line, past that width where it must.
The Markdown form draws each as one list item instead, the in-use line as
`- abcd v0.17.1 (plugin, user scope)`, the warning as an item with its grey
lines as items beneath it, and each removal command on its gap's item. The JSON form
carries the same as `in_use`: `version`, `what`, `differ`, `behind`, `context`,
`step`, `notes`, `held` and `gaps`.

The full answer is a flag on the root, where every tool keeps its version, and
not a verb (itd-2609212130136102); the appendix below lists it. It tells
whether the abcd you are running is the one you think it is: its version, how
it was installed, how old it is, and whether it has drifted from the reference
it should match. The whole answer is read off disk, so it costs nothing, works
offline, and writes nothing, the home ignore lay under
[What ships today](#what-ships-today) the one exception. The opt-in online check is a flag of the update
verb, which fetches the latest release exactly once, compares, and names the
source it consulted: it lives with the verb that takes the update it finds
([`21-update.md`](21-update.md)), and it is the only network touch either
answer makes, because abcd never fetches implicitly. The one process that asks the
origin unprompted is a drive, on the yes whose question names it
([`35-drain.md`](35-drain.md)).

### What the version flag reports

The version flag prints a short block: the version line, then `install:`
(only when an install mode is resolvable), `vintage:` and `staleness:`. It is a
read-only render of the binary's own state, not a board for the repository, and
it answers alone: a record id beside the flag is refused rather than silently
dropped. The JSON form emits the same facts as `name`, `version`, `vintage` and
`staleness`, with `install_mode` present only when it resolves, and
`superseded_root` present only when the answering binary sits in a plugin root
other than the one this session resolves (see *A superseded plugin root names
itself* below); the plain render prints that note on a `note:` line. When more than one copy of
abcd was found or they differ, a `copies:` line follows with one line for each
copy beneath it and, when they differ, `next: abcd update, then start a new
session`, or what the copies behind wait for while the release is on record as
held; the JSON form carries the same as `copies`, with `held` then. The update
verb's check emits the same report with a `check` object added in its JSON form; its plain render is the short form [`21-update.md`](21-update.md) describes.

When the online check finds an update, the answer carries the command that takes it,
so the reader's next move is on screen rather than inferred: `abcd update` for
the one install shape the update verb can swap, and for every other shape the
remedy that shape's owner requires (the host's plugin update for a plugin-root
binary, a fresh ahoy installation for a stranded entry, the package manager's own command
for a Homebrew install). The classification is the disk-only one `abcd update`
itself dispatches on, so the online check keeps its single sanctioned fetch
([`21-update.md`](21-update.md)).

**`staleness` is prose, not a token enum.** The field carries the same words the
plain render prints, because one derivation serves both and a second spelling
for the machine would be a second thing to keep true. A binary that matches its
reference reads `up to date`; one with no reference to compare against reads
`unknown`; one that has drifted reads `stale — ` followed by the comparison and
the reference. A consumer matches on the `stale` prefix and on `unknown`
verbatim; there is no `fresh` token to match.

### A stale binary names itself

The plugin surface and the binary ship from one release but drift apart: a
plugin update lands a newer surface before the bootstrap re-provisions the
binary, a cached root goes stale, a PATH copy outlives the root it was copied
from. A page then names a verb or flag the binary predates, and the CLI
framework's answer — `unknown command` or `unknown flag` — has the shape of a
typo rather than of a stale install.

So an unknown command or flag carries a second line, derived from what the
binary can prove on disk alone and never from the network (adr-38). Where the
command surface beside the resolved plugin root documents the very verb or flag
that was refused, the line says the binary predates it and names the remedy for
where the binary sits. A page that documents no verb is not that evidence: the
dispatcher page `abcd.md`, the one such page, documents the bare call, so the
line for its token says what it is instead (`abcd <record-id>`) and never sends
the reader to rebuild or update. Nor is a `status` or `show` sub-verb under a
record verb (`capture`, `intent`, `spec`): the refusal names the record
dispatcher, `abcd <record-id>`, which answers that question. A name retired
with no alias is answered with what replaced it, and never as a stale binary:
`version`, whose page retired when the board took the version; `changelog`,
which the launch preview replaced; `prepare-this-repo`, whose page retired into
the install; `source`, which merged into `library`; and `consult`
and `ingest`, whose pages retired into the library page. Failing that evidence,
the disk-only vintage the version flag renders stands in. When neither says
anything, the framework's line stands byte-for-byte. The exit code, the stream and the JSON envelope are the
framework's own.

### A superseded plugin root names itself

The two shapes above are loud: the binary is asked for something it does not
have, so there is an error to hang a line on. A third shape has none. A plugin
root is named for the commit it was installed from, so every update mints a new
root and nothing prunes the old ones; a command page interpolates an absolute,
hash-pinned binary path into its own prose, and that path is designed to
expire. Between an update and the reload that re-interpolates it, following the
page runs a superseded binary that is still on disk, answers normally — exit 0,
no diagnostic — and reports a version that is true of that root and false of
this machine (iss-2609020113012227, refining iss-2608230943088357).

What the disk proves, with no network and no heuristic, is the divergence: the
plugin root this session resolves — through the same ladder every other surface
uses, which prefers the environment's own plugin-root variable over the
executable's ancestors — against the plugin root the running binary sits in,
found by that ladder's own executable-ancestor walk and layout check. When those
are two different roots, the version flag's report (and, in its JSON form, the update verb's check,
which extends it) and bare `ahoy` add a `superseded_root` note naming both roots
by the commit each was installed from, in the plain render as well as in the
JSON form; the check's plain render, the short form, carries no such note. It is a note beside the answer: the reported version, vintage and
staleness are unchanged, and nothing refuses.

The two names are directory names read off the disk, so each passes through the
terminal sanitiser before it is printed: a control or bidirectional character in
one is replaced, never rendered. The command pages tell the agent to relay the
note as abcd printed it and never to rebuild the names from a path, which would
undo that.

The note is silent in three cases. A binary inside no plugin root at all — a
PATH copy, a `go run` build — has no superseded root to name, and the vintage
comparison already covers it. A binary in the root this session resolves has
nothing to disclose. And a binary served from a source checkout of abcd says
nothing: a checkout is a valid plugin root (`hooks/` sits at its top), so a
developer running the `make build` artefact while a harness session resolves its
own cache root satisfies the divergence test, but a checkout is not named for a
commit it was installed from, and the note's remedy would point at the
plugin-root binary the dogfooding rule calls the stale one. That case is the
vintage comparison's, and the stale-binary line above keys its rebuild remedy on
the same source-checkout test. The guard is keyed on the root that served the
answer: a provisioned root answering into a session whose own root is a source
checkout still names itself.

### Where the version comes from

The version is **derived, never hand-authored**: it is read from the shipped
build, not from a literal in the record
([adr-31](../../decisions/adrs/0031-derived-versioning-from-intents.md)).
`/abcd:launch` stamps the derived version into the release artefact; the
board and the version flag only report what is installed.

## The board itself is not built

> **Design target (itd-20, `intents/superseded/`, superseded by itd-121, `spec_id: null`).** Everything in
> the rest of this chapter describes a six-section board that does not exist on
> any shipped surface. The shipped board is the one
> [What ships today](#what-ships-today) describes. It names the repository, as
> this design's first section did, but reads none of this design's other
> sources: no repo visibility, no disembark log, no dev-sync record and no
> logbook, so no logbook walk either. Its intents and specs come from the
> status block's readiness read, not from an active-intents section with a
> spec-store timeout, and the only threshold of its own is the reviews block's
> twenty commits; a reservation's expiry it shows is the reservation's. There
> is no alias routing either: `abcd status` is a verb of its own, everyone's
> status on the shared remote, and `help` prints the verb list, so neither
> routes to the board.

The board renders exactly six sections, always in this order, each source a
local-filesystem read, and each source's absence mapping to a named known-state
line rather than an exception or a silent omission.

1. **Project and visibility**: the project name and the repo's declared
   visibility.
2. **Last disembark**: when this repo was last disembarked and to where, as an
   age in days with a staleness flag past seven days. A week-old rescue snapshot
   warrants a re-pack cue without nagging on daily work.
3. **Dev-sync staleness**: permanently a known-state line, for the reason below.
4. **Recent logbook**: the last five entries by modification time, the render
   descending exactly one bounded level into each category directory. Two levels
   total, never a recursive walk. Fewer than five renders what exists with a
   count.
5. **Active intents**: intents carrying a linked spec that is not done, with the
   spec status read from the native spec store.
6. **Suggested next actions**: a short bullet list keyed off the state above.

Each absent source names itself: no visibility recorded, no disembark yet with
the verb to run, no dev-sync record, no logbook entries yet, no intents with a
linked spec, an unknown spec status. Outside an abcd repo entirely, a single
guidance line replaces the whole board.

The bounds are part of the design, because a re-orientation command that is slow
is a command nobody types: bounded directory reads only, last-N sorting rather
than full-history loads (logbook capped at five, active intents at ten), and a
five-second timeout on the spec-store read whose expiry maps to the unknown
status line rather than wedging the render.

**Zero writes** is the guarantee, and proving it is part of the delivery: a
static zero-mutation check over the render module, and a filesystem-snapshot
test asserting that a render over a populated fixture repo mutates nothing at
run time. Neither exists yet; the shipped status path has its own tests over
temporary directories.

## Two open questions the design has to answer

**Where the last-disembark section reads from.**
[adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md) removed
this section's only source: there is no in-tree lifeboat directory to stat,
because disembark is read-only and writes to an operator-chosen destination,
with the record of what was disembarked living at the operator level under
`~/.abcd.noindex/voyage/`. The natural replacement is to read that log, keyed on this
repo's root-commit SHA. That is unsettled, and three things have to be decided:
whether the board reads outside the repo at all, when every other section is a
local read; whether showing an absolute destination path on screen is
acceptable, given the same privacy concern that moved the voyage log out of the
tree; and, if neither, whether the section is simply dropped, leaving five.

**Dev-sync staleness has no substrate, and may never.** The `dev-sync work`
migration surface is itself a design target: no `dev-sync` verb is on any
shipped surface, and no dev-sync code exists in the tree. Even in that design it
is migration logic rather than a durable last-run timestamp, and no config field
or store record captures when it last ran. So section 3 is permanently its
known-state line until a state substrate exists. That is an allowed terminal
state, recorded here and in itd-20 so it is not read as a shipped capability.

## On `status` and `help` as aliases

The naming discipline forbids a sub-verb that names what bare already renders.
`status` and `help` are not that: as aliases they would route to the identical
bare render and add no behaviour, existing only so the intuitive spelling lands
on the same board. They are therefore admissible under the rule rather than
exceptions to it. Had they introduced divergent behaviour, they would be
forbidden. Neither routes to the board today: `abcd status` is a verb of its
own ([`39-status.md`](39-status.md)), and `abcd help` prints the grouped verb
list.

## Related documentation

- Naming discipline: [`../02-constraints/04-naming.md`](../02-constraints/04-naming.md)
- Intent: [`itd-20`](../../intents/superseded/itd-20-top-level-abcd-dispatcher.md)
- The command surface this board sits at the head of: [`README.md`](README.md)
- The per-verb bare renders it complements: [`05-intent.md`](05-intent.md), [`01-ahoy.md`](01-ahoy.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd`

| Flag | Type |
|---|---|
| `--agent` | bool |
| `--edit` | bool |
| `--format` | string |
| `--json` | bool |
| `--list` | bool |
| `--no-color` | bool |
| `--version` | bool |
| `--view` | string |

### `abcd peers`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--list` | bool |
| `--show` | string |

<!-- surface-appendix:end -->
