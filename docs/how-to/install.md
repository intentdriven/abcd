# Install

You can use `abcd` by installing it as a [plugin](#plugin) *(for a compatible agent harness)*, download a command-line app [binary](#cli), or by [building](#build) it directly.

## Plugin

This repository is also its own plugin marketplace, so a compatible agent
harness can install the `/abcd:*` surface — the commands under
[`commands/`](https://github.com/intentdriven/abcd/tree/main/commands/), the agents under [`agents/`](https://github.com/intentdriven/abcd/tree/main/agents/) and the hook
wiring in [`hooks/`](https://github.com/intentdriven/abcd/tree/main/hooks/) — straight from it. Add the marketplace, then
install the plugin. Run them one at a time: the add opens a prompt for the
marketplace source, and a second line pasted alongside it becomes part of that
source, so the add fails.

```text
/plugin marketplace add intentdriven/abcd
```

Once the marketplace is added:

```text
/plugin install abcd@abcd-marketplace
```

Install it at user scope when you are asked for a scope: abcd keeps one copy
of its plugin per computer. A second copy at project scope is not loaded while
the user-scope copy is installed, so it only drifts; `abcd ahoy` names one and
prints the command that removes it.

`abcd-marketplace` is the marketplace name declared in the
[repository](https://github.com/intentdriven/abcd)'s plugin marketplace manifest; `abcd` is the single plugin it lists,
sourced from the latest release's plugin archive. Take a newer release with:

```text
/plugin update abcd
```

The listing names that release's `abcd-plugin-vX.Y.Z.zip` by its download
address and its SHA-256, so an install or update receives exactly the cut
release, with its version stamped in, and the harness refuses any download whose
digest differs. The archive is published with the release's binaries, in its
`checksums.txt` and its build-provenance attestation.

The plugin needs Claude Code v2.1.224 or later, the first version that installs a plugin from an archive. <!-- docs-lint: allow -->

The plugin provisions its own binary; this repository commits none. The
verified artefact is kept once in the plugin's persistent per-plugin download
cache, which the harness keeps for the plugin across updates, and a plugin update — which lands in a fresh,
empty plugin root — is provisioned by a re-verified copy out of that cache
rather than a fresh download. [`hooks/bootstrap.sh`](https://github.com/intentdriven/abcd/blob/main/hooks/bootstrap.sh) runs
first at session start: when the cache already holds the artefact for the
resolved release it copies it into the plugin root with no network —
authenticating the cached hash against the release's published `checksums.txt`
when online, or noting in its success line that it provisioned from an
unauthenticated cache when offline. Only an empty, stale, or unavailable cache
falls back to downloading the release binary and `checksums.txt` and verifying
the binary's SHA-256 against the manifest. The manifest sits on the same
release page as the binary, so a download is also checked against its signed
build provenance when the GitHub CLI, `gh`, is installed and signed in: the
bootstrap runs `gh attestation verify` on it, held to this repository's release
workflow on `main` and to the commit the release tag names, and installs nothing if that
check fails, or if the GitHub API cannot say which commit the tag names. abcd
does not require `gh`. Without it, with a `gh` older than 2.68, or with a `gh`
that is not signed in, the download installs
on the checksum alone, and the success line carries a warning that says so,
why, and the `gh attestation verify` command that checks the installed binary
by hand. Whenever a run has established that
manifest trust — an authenticated cache hit, or a fresh verified download — it
also writes `~/.abcd.noindex/cache-attestation`, a small home-scoped record naming the
data directory, the manifest-verified SHA-256, the release, and the trust it
rests on; an offline run writes nothing there and leaves an existing record as
it was, and a run that cannot write a new record removes the old one rather
than leave it vouching for an earlier release. The same run raises
`~/.abcd.noindex/release-mark`, the newest release this machine has installed
or verified, which `abcd update` records too. A release older than that mark is
not installed: not a cached copy, and not a latest release that has fallen back
below it because the newer one was withdrawn. Going back is your choice, made by
naming the tag, `abcd update <tag>`, which installs that release and records it
as the newest. The plugin stays where it is on a way back: the harness's plugin
update installs only the release the plugin catalogue names, so `abcd update`
runs none, and says so for each plugin copy below the release you named. A mismatch, a manifest that doesn't
list the platform, or a platform outside the released matrix (darwin and linux
on amd64 and arm64) installs nothing and says why in plain language. A plugin
root that already holds the binary costs one file test and no network.

Session start is not the only chance. Every other live-session hook that needs
the binary resolves it the same way the command files do — the plugin root
first, then an `abcd` on `PATH` — and when the plugin root is empty, the hooks
that run before a command, after a question is answered, at a command's approval
prompt and before a compaction first attempt the bootstrap themselves, at most
once per ten-minute window. The hook that runs when you send a message makes no
attempt: it has too little time for a slow connection, and says instead what a
command does next. While any bootstrap runs, the one at session start included,
the host shows a one-line abcd status message in place of its usual spinner
text, so a slow first download reads as a wait rather than a hang.

The binary is tens of megabytes, so each attempt has one deadline for the whole
of it, the download and its checks together: 200 seconds at session start, and
540 seconds in the hooks before a command, after a question, at an approval
prompt and before a compaction. A download cut on a slow connection reports that
it did not finish in so many seconds because the connection is too slow for it.
After a cut at session start, the next command tries once with the longer
deadline. When that one runs out of time too, no other command tries until the
next session start. No partial file is kept, so each try starts from the
beginning. The [terminal installer](#cli) has no time limit: on a connection too
slow for both, run it and copy the `abcd` it installs into the plugin root, at
the path the message names.

Session end is one deliberate exception: it resolves the plugin root then
`PATH` but never downloads, because a fetch there would race the host's
shutdown and lose the very transcript it exists to capture — so it says in one
line if the transcript was not captured rather than blocking on a bootstrap.
The hooks that run when a turn ends, when a turn ends on an error, when a
sub-agent starts or finishes, and when an approval prompt is left waiting
download nothing either: each resolves the plugin root then
`PATH` and says in one line what did not happen. The hook that runs as a shell
command's approval prompt opens attempts the bootstrap, as the hook before a
command does.
Session start is the other exception, in the other direction: it resolves the
plugin root alone, and when that is empty it fails closed rather than reaching
for `PATH` at all. A session where provisioning cannot succeed degrades loudly
rather than silently: each affected hook says in one line what is inactive (the
rules loader, the shell guard, the transcript capture) and that the
[install](#cli) command restores it — after which the hooks resolve the
`PATH` binary with no session restart needed, because that install also records
the binary as this machine's own and makes the folder it installs into, and
each folder it adds above it, writable by you alone whatever your umask. A
folder that already stood keeps its mode, so when a hook refuses one for a
write bit, the line names the `chmod go-w` that clears it.

That `PATH` rung is narrow on purpose, and it is owned-only. A hook takes an
`abcd` from `PATH` only when the lookup yields an absolute path, in a directory
outside the one the session is working in, where the binary (followed through
at most four symlinks to the file they name) is a regular file you own that
neither its group nor other accounts can write; where every directory its path
is read through, from the filesystem root to the one holding it and to the one
holding each link on the way, is owned by you or root, writable by neither its
group nor other accounts, whether or not it carries the sticky bit, and outside
the folder the session is working in, the path being read one part at a time
so that a folder link on the way brings in the directory holding it and those
above its target; **and**
`~/.abcd.noindex/path-entry` records that exact path as the `abcd` installed on this
machine. A directory or binary its group can write is refused even when that
group holds only you: a shell script cannot read a group's members on every
system, so the hooks take the stricter reading, and the line naming the refusal
gives the `chmod go-w` that clears it. On macOS these checks, like the status
line's, also read each directory's and the binary's access-control list, and
refuse one whose allow entry lets anyone but its owner write, add or delete
there; the line names the `chmod -a#` that removes that entry by its number,
and the `chmod -N` that clears the whole list, the deny entries macOS puts on
a home folder with it; those deny entries pass. The
[install](#cli) command writes that record, and so does abcd's
own install verb — whichever entry it leaves on `PATH`: the copy of the
verified release binary, the track-latest shim `--dev` writes, and a symlink
into the plugin root that an earlier release wrote and that still works. The
copy is made only from a cache that `~/.abcd.noindex/cache-attestation` vouches for —
the directory it names, holding the hash it names, at a release no older than
the newest-release mark — so a data directory pointed at by an environment
variable alone is never promoted onto `PATH`, and neither is an older release's
copy restored into the attested directory. Before it writes the copy, the
install verb also verifies the cached binary's signed build provenance, the
same check `abcd update` makes, bound to the commit of the release the
attestation names, so it reaches GitHub's attestations and git APIs and the
Sigstore TUF repository; when that check fails or cannot run, offline
included, it writes no entry and says what failed. An entry that already holds
those bytes is not written again, but its provenance is still checked, and
if that fails it is left as it is and reported as not verified. Neither
record counts when `~/.abcd.noindex` is a symlink — a dotfiles checkout, say — and
nothing abcd writes goes through one: the hooks, the install verb and the
installer each refuse it and say so, as the rules loader refuses a
`rules.json` there, so replace the link with a real directory before
installing. With no verified copy to make, the install writes no entry rather than a symlink into
the plugin root, which the next plugin update would break: it says which record
is missing or disagrees, and names the command to run first, the
[install](#cli) command, after which re-running the install adopts the copy
the installer wrote, once that copy passes the same build-provenance check,
bound to the release its build metadata names. Every later install checks the
copy again, whether or not the cache is there. A copy that fails, or that cannot be checked, is
left as it is and not adopted: the install says what failed, gives the
`gh attestation verify` command for that file, and reports itself only partly
done rather than set up. A symlink into the plugin root that an earlier release
wrote is named by `abcd ahoy` as a gap while it still works, and an entry the
record names that has since stopped resolving is reported as abcd's own and
replaced by the install. The record is read
only from a home directory the session can trust: one that is absolute and
not inside the repository being installed, since a home the environment can
point anywhere could name the attestation too. A refused home is named as the
reason, and the remedy is to start the session with an ordinary home rather
than with network access. Uninstalling
takes the record away with the entry, so nothing that lands in that directory
later inherits the claim. A binary nothing recorded is ignored with one line
naming it and the reason, and the hook takes its degraded path instead; an
entry an earlier release left unrecorded is named as a gap by `abcd ahoy`, and
re-running the install records it in place. The rule is what
stands between the session and a plausible `abcd` earlier on `PATH` than yours:
a `.` entry, a vendored directory inside a checkout, a shared world-writable
directory, or simply a file someone else put there. For `PreToolUse` the
degraded path is the loud `UNGUARDED` line and exit 1, which this hook protocol
reads as non-blocking: the command you asked for still runs, unguarded, with
that line in front of you. A guard killed by a signal while it judged the
command is the exception: that command is held, exit 2, with a `FAILED TO RUN`
line saying the guard was stopped before it finished. Exit 1 is the one status that both lets the command
through and puts the warning where a human sees it, because a `PreToolUse` hook
that exits 0 has its stderr discarded. What the degraded path never returns is
that exit 0 with nothing on stdout, which the harness reads as the guard's own
approval — a binary abcd cannot vouch for is never given the guard's verdict to
answer with. Blocking is the harness's deny, a JSON decision on stdout, and only
a real `block` verdict from a resolved binary reaches it. A repository you have merely cloned does not get to supply the shell
guard or the rules loader for the session that is reading it.

The same principle bounds where those two read their configuration. The rules
loader and the shell guard both read `.abcd/` from one repository root resolved
for the session, and that root is never taken from a directory above your
working tree. When `git` will not name the tree — a checkout owned by a
different user account, a container bind mount, a shared CI checkout — the root
is recovered from the `.git` marker instead, and a root your account does not
own is refused: the session falls back to its own working directory, nothing
above it is read, and one line names the directory refused and what the session
reads instead. From a directory with no `.abcd/` of its own, the bundled rule
defaults and bundled hazard registry stand in for the repository's. The refusal
bounds the walk, not the working directory, so a session started at the refused
checkout itself still reads that checkout's `.abcd/`. Laying out a real
repository in a shared directory anyone can write is otherwise enough to supply
both, and no property of the tree tells that apart from a checkout that is
honestly someone else's. If such a checkout is genuinely yours to trust,
declare it once, from an account you control:

```sh
mkdir -p ~/.abcd.noindex && printf '%s\n' '/path/to/checkout' >> ~/.abcd.noindex/trusted-roots
```

One absolute path per line; `#` starts a comment. The declaration is read only
from your home directory, and only while that file is yours and not writable by
others — a file inside the checkout can never vouch for the checkout. Nothing
infers the exception for you.

That covers the hooks. For the `abcd` command in your own terminal, keep the
[install](#cli) below, or put abcd on your `PATH` by running the plugin-root
binary once by its absolute path — `'<plugin-root>/abcd' ahoy install`. That
run copies the release binary the session's hooks verified and cached; where no
verified copy is cached it writes nothing and names the [install](#cli)
command instead. The path is absolute because `abcd` is not on your `PATH`
yet, which is what that one run fixes. `<plugin-root>` is the directory the agent harness unpacked
the abcd plugin into, with the binary sitting directly inside it as `abcd`; the
bootstrap's success notice prints that full binary path, so the shortest route
is to copy the command straight out of the notice. That notice appears once per
plugin root — later sessions take the fast path and stay silent — so if it has
scrolled away and you would rather not go looking for the directory, the
[install](#cli) command below needs no plugin root at all and gets you to
the same place.

When a plugin update brings a newer release, the bootstrap's success notice
opens with `abcd updated from <old> to <new>`, once, in the session that
installs it; `abcd update` says `Updated to <new>`, with the release it
replaced on the line beneath. If the new
release was installed by a hook that shows no output, the next session start
prints that line instead, once.

A release is published before the plugin catalogue names it: the catalogue is
moved to the new release by a change of its own, shortly after. Until it is,
`abcd update` and `abcd update --check` say `Held: <release> is out, but its
plugin catalogue is not yet`, name the release the catalogue still points at,
and install nothing, so `abcd update` never leaves the binary and the plugin on
different releases. A binary that already stands at the release (a drive's own
update, the install script or the one-time PATH setup can put it there) is reported
up to date, and its plugin copies wait the same way: no plugin update runs until
the catalogue has moved. Run `abcd update` again once it has. For 24 hours after
`abcd update` or `abcd update --check` finds a release held, while that release
is the newest installed or a later one and no plugin copy from abcd's
marketplace stands at it, the line at a session's start, the board, `abcd ahoy`
and `abcd --version` say that the copies behind wait for the catalogue and how
long ago abcd read it, instead of telling you to run a command that cannot help
yet; `abcd update --check` looks again. A plugin copy from abcd's marketplace at
that release shows the catalogue has named it, so they then give the usual step
for any copy still behind. abcd keeps that reading in `~/.abcd.noindex/release-held`, and
the next run that finds the catalogue moved removes it. A release you
name that the catalogue has already moved past is installed, but no plugin
update runs for it, since it would install the catalogue's newer release: the
receipt says each plugin copy stays where it is.

When `abcd update` levels a plugin copy from abcd's marketplace, it first has
the harness refresh its own copy of that marketplace, with the harness's
marketplace update command, and only then runs its plugin update: the plugin
update reads that local copy, and a stale one would report the previous release
as the latest beside abcd's own receipt. Both commands are named before the one
question, and `--yes` runs both. If the refresh fails, abcd says so and leaves
the plugin copy as it is.

The agent's first reply in that session then says what the update changed:
one line per release this computer has not been shown, naming how many
changes it made and which of them need you to act. Where the update brings
setup this repository has never answered, the reply also offers to run setup
again. `abcd update news` prints the same lines, and `abcd update news --full`
lists every change: per release, what needs you first, then the headline
changes, then the rest as new or fixed, one line each with the record it
cites. `abcd update news --change <record-id>` prints one change in full.

For a stronger root of trust than same-origin checksums, build from source —
`go build ./cmd/abcd` — and place the binary in the plugin root and on your
`PATH` yourself. A binary placed there by hand takes the same no-network fast
path. A plugin root provisioned from the cache carries no root-local
`.binary-meta`: its provenance lives in the data directory's
`cache/binary-meta`, and it records whichever release the bootstrap last cached
— so a hand-built binary reports that release's vintage. Replace or remove the
cached provenance you control if you want a hand-built binary to stop reporting
a release it did not come from.

## abcd's own folder

abcd keeps what belongs to your account rather than to one repository in one
folder in your home directory, `~/.abcd.noindex`: the `path-entry` and
`cache-attestation`, `release-mark` and `release-held` records, the `trusted-roots`, `filter-roots` and
`rules.json` declarations, the transcript, worktree and sources stores, and the run logs.
The `.noindex` ending is a name the Mac's search indexer passes over, so a new
worktree or transcript there sets off no indexing; abcd changes only the name
of its own folder and never the computer's search settings. On Linux the
ending changes nothing.

abcd keeps this folder readable only by you. It makes the folder, and each
folder it makes inside it, so that only your account can open them. If the
folder already exists and other accounts can open it (made by hand with
`mkdir`, or by an earlier abcd), the next abcd command closes it to your
account alone, which closes everything inside it too. A `~/.abcd.noindex` that
is a symlink, or that belongs to another account, is left as it is.

If your home folder is itself a git repository, a dotfiles repository you push
somewhere, abcd keeps its folder out of it. The first time an abcd command
other than the status line runs with `~/.abcd.noindex` in place, it writes `~/.abcd.noindex/.gitignore` holding `*`,
so a `git add -A` in your home stages nothing abcd keeps there that your home
repository does not already track; an ignore file never untracks a file already
committed. It does this once:
a file beside it, `gitignore-laid`, records that it did, and while that file
stands abcd never writes `.gitignore` again. To let your home repository track
abcd's folder, delete `.gitignore`; abcd leaves it deleted. Credentials are the
exception: abcd never stores one in its folder while your home is a git
repository, whether `.gitignore` is there or not.

If an earlier abcd left a `~/.abcd` folder in your home directory, every abcd
command and hook stops before it writes anything and names the two commands
that move you on. In an agent session no tool runs at all, because the safety
check blocks every command, the rename included, so run them in a plain
Terminal window, in this order, then start the session again:

```sh
mv ~/.abcd ~/.abcd.noindex
```

```sh
find ~/.abcd.noindex/worktrees -type d -exec test -e {}/.git \; -prune -exec test -f {}/.git \; -exec git -C {} worktree repair \;
```

The first renames the folder. The second reconnects the worktrees kept in it,
at any depth: git records each worktree's location in full, so until
`git worktree repair` runs in it, its repository lists the moved worktree as
prunable, and a prune would delete its link. Each `repair: gitdir incorrect`
line it prints is a link it fixed, not a failure, and `abcd ahoy` names any
worktree still unlinked, with the command that repairs it. A session that
worked inside a worktree under the old folder opens from that worktree's new
path.

If both `~/.abcd` and `~/.abcd.noindex` exist, abcd moves neither and names
both. That happens when something older ran after the rename and created a
new, small `~/.abcd`: look inside it, move it out of your home folder, then run
the repair command above again.

A project abcd manages keeps naming `~/.abcd/rules.json` and
`~/.abcd/trusted-roots` in the managed block of its conventions file until
abcd's setup runs in that project again. `abcd ahoy` reports that block as
outdated, and the setup, the `install` sub-verb of `abcd ahoy`, rewrites the
block alone, leaving every line around it as it was. Scripts of your own that name `~/.abcd` are yours to
update.

## The status line

Where the agent harness renders a status line by running a command, `abcd ahoy
install` offers to make that line abcd's own in the repositories abcd manages.
It explains the offer, asks once, and lets you switch on or off each part the
line shows by default after the badge. On consent the line leads with a
badge saying whether abcd is here and whose answer the loop is waiting on;
right after it, only when there are some, a count of the approval prompts
recorded as waiting or refused while nobody was at the terminal in the last 24
hours (`2 prompts waited, 1 refused`; abcd does not see a prompt being
answered); then the repository and branch as one `repo:branch` part, the
model and the context figure in the facilitator's view, and one usage figure.
The session's name and the record's intent and issue counts are hidden unless
`statusline.elements.<key>.visible` is `true` in `~/.abcd.noindex/config.json`
or the repository's `.abcd/config.json`. In every other repository the status
command you had before runs untouched, because abcd records it and hands the
payload straight through. Declining writes nothing. `--yes` never takes this
choice for you. Switch the line, or any part it shows, off at any time in
`~/.abcd.noindex/statusline.json`.

The status line is the one thing abcd changes in the harness's user settings,
and it changes one entry there, `statusLine`, only after you say yes:

- **You see the change first.** The question shows that entry as it is now and
  as it will be.
- **A copy is kept.** Before the file changes, abcd copies it into
  `~/.abcd.noindex/backups/`, which keeps the newest 10. Without a copy, nothing
  is written.
- **The write is checked.** abcd reads the file back, and puts the copy back if
  it does not say what was written.
- **Only a trusted abcd is wired.** The line runs the abcd your install
  recorded on your `PATH`, and only when that binary (or the file it links to)
  is yours and writable by nobody else, every folder it sits in is writable by
  nobody but its owner and owned by you or by root, and none of it is inside
  the project. A folder your group can write, such as a shared
  `/usr/local/bin`, is refused, unless that group's sole member is its owner,
  as a user-private-group umask of 002 leaves a folder made by hand; the
  group's members are read from the machine's account files, and where those
  cannot say, as on macOS, the folder carries an access-control list, or it
  lies on a filesystem other than a local one such as ext4, xfs, btrfs or
  tmpfs (a network or FUSE mount, say), the folder is refused. On macOS a folder or binary whose access-control list lets
  another account write is refused too. The install step puts abcd in
  `~/.local/bin`, which passes. It never runs the plugin's own copy, which the
  next plugin update deletes.

The status line writes one file only, and only when it shows abcd's own row:
the share of the context window the session has used, in
`~/.abcd.noindex/fill/`, from which abcd's prompt hook decides how much of the
rules and memory to bring back (see
[Library and memory](../explanation/memory.md)). It is time-bounded: abcd's own
work stops at half a second and your previous status command at five seconds, so a
slow disk or a hung command never freezes the line.

`abcd ahoy` reports any hook in those settings that runs abcd, and a status line
that runs an abcd failing those checks; each session start prints one line
naming such an entry. abcd's hooks live in its plugin, so remove such a hook
yourself: abcd never edits the file to take one out. The same install step
repairs abcd's own status line when it points at an abcd that is gone or
untrusted.

Run `abcd ahoy uninstall` before you remove abcd. It puts back the status
command you had before, keeping a copy of the file first.

### Session names

Each session abcd's hooks run in takes a name, so you can tell sessions apart
and address one. A session is addressed by its whole listed title, not by the
persona name alone. The names are the repository's personas in order
(Alice, Bob, Carol and on through the list), then the same names again as
Alice Two, Bob Two and so on. The name is chosen when the session starts, so
the order is the order sessions start in, and it appears from the session's
first prompt: in its prompt border and in the harness's session list, with the
repository's name in front of it and the version of abcd the session runs after
it, as `myproject: Alice (v0.18.1)`, or `myproject: Alice (v0.17.1, outdated)`
when a newer copy of abcd is installed on the computer (run `abcd update` to
level them), or `myproject: Alice (dev 4360bef39482)` for a build from source.
A session's next prompt retitles it, with the same name, whenever the version in
the title differs from the running one (restarting a session on an upgraded abcd
brings that about) or the title names no repository yet. A session whose first
title carried no version keeps it that way. The bundled status line hides the
name; a machine or repository `statusline.elements.session.visible: true` shows
it there, directly after the badge, without the repository's name, which the
line has an element of its own for.

- **The repository is the main checkout's folder.** A session working in a
  linked worktree is named after the main checkout, not the worktree. Only the
  folder name's plain letters, digits, dots, underscores and hyphens are kept,
  any other character becomes a hyphen, it is cut at 24 characters, and no dot,
  underscore or hyphen is left at either end. Outside
  a git repository, or in a worktree of a bare repository, the title has no
  repository in it. A checkout that another account owns is named without its
  repository too. Once a title names one, it keeps it, whichever folder the
  session goes on to work in.
- **Other sessions see the folder's name.** The title shows it in the session
  list, for a private repository as for any other.

- **Your own name wins.** A session you name yourself, when you start it or
  at any point after, keeps your name, and abcd sets none. The one exception
  is a fork of it once abcd has given another session that same name: the
  fork takes the name as abcd's, and at its start or any later resume takes
  the next free name while a session holding that name is running.
- **A name lasts the session.** A compacted or resumed session keeps its name.
  The one exception: if a session that is running now was given that name
  while this one was not running, the resumed session takes the next free name at its first
  prompt, so two running sessions never share one. A forked session starts
  with the name of the session it came from; when abcd gave that name and that
  session is still running, the fork takes the next free name at its own first
  prompt.
- **abcd never gives two running sessions the same name**, across every
  repository on the machine; a name you type yourself is not checked against
  the names abcd gave, so it can match one. A name is not handed out again
  while any named session is still running, and naming starts again at the
  first persona once every named session has ended, by exit or by a crash.
  abcd remembers the names it gave to the newest 512 sessions; a session
  resumed after that record is gone keeps its title without holding the name,
  so a later session can be given it too.
- **The repository chooses the names.** They come from the `personas` list in
  `.abcd/development/personas.json`. Every name there must be one word of two
  to sixteen plain letters (A to Z), a capital first and lower case after it,
  with none repeated; otherwise
  abcd uses its own list (Alice to Nia) for the whole repository and says so
  in one line on the hook's error output.
- **Where it is kept.** The names in use are recorded in
  `~/.abcd.noindex/sessions/names.json`, readable and writable by your account
  alone. abcd tells a running session from an ended one by its process, which
  it reads on macOS and Linux; elsewhere sessions are not named.
- **Naming never holds a session up.** If the record cannot be read or written
  within two seconds, or the process list cannot be read, the session starts
  unnamed and one line on the hook's error output says why.
- **Each prompt checks that the session still holds its name.** A resumed
  session whose name could not be recorded when it started is recorded at its
  next prompt. If two running
  sessions carry one name, the one that claimed it later takes the next free
  name, and that prompt tells you and the session which name it now has. If
  the next prompt still shows the old name, the new name and the message are
  sent once more; after that, the old name is yours to keep if you chose it.
  If the check cannot finish in time, the prompt changes nothing and tries
  again next time.

## Where your session transcripts are kept

Session transcripts go into one store on your machine, at
`~/.abcd.noindex/transcripts/`, filed under each repository's root-commit id so one
repository's sessions are never mixed with another's. Nothing has to be set up
first: the store is created the first time a session ends, so a repository where
you have only enabled the plugin still records. Every stored transcript is
redacted on write — no live secret and no absolute home path survives into a
record — and `abcd history list`, `show` and `staged` read it back.

If you would rather one checkout kept its own transcripts with it, say so once,
from your own home directory:

```sh
mkdir -p ~/.abcd.noindex && printf '%s\n' '/path/to/checkout' >> ~/.abcd.noindex/local-transcript-roots
```

One absolute path per line; `#` starts a comment. That checkout then keeps its
transcripts at `.abcd/.work.local/transcripts/` inside itself — a directory
git ignores, so they are never a commit candidate. As with `trusted-roots`
above, the declaration is read only from your home directory and only while
that file is yours and not writable by others: a file inside a checkout can
never decide where your session record is kept.

If you have transcripts from an earlier abcd under `~/.abcd.noindex/history/`, they
are moved into the store the first time abcd looks at it, with a line saying
how many moved and a `transcripts.moved` note left at the old path.

## Content filters in abcd's everyday reads

Several abcd reads ask git which files in a checkout differ from the last
commit: `abcd peers` checking a sibling worktree's records, a capture marking a
record not yet committed, the cold-reading assembler refusing an uncommitted
input, and an interview watching the working tree. Where the timestamps git
saved for a file do not match it, git reads it again through any content filter the
repository configures (`filter.<name>.clean`, which Git LFS sets, for example),
and that filter is a program the repository names. abcd switches the
repository's filters off for these reads, so no such program runs. The cost is
that a file a filter would have rewritten can show as changed, and a filter the
repository marks required makes the read fail rather than pass.

These reads do not look inside a checked-out submodule either, because there git
would read the submodule's own configuration and run the filters it names. A
submodule moved to a different commit still shows as changed; uncommitted
content inside a submodule does not.

If you trust a checkout's filters and want them on for these reads, list it
once, from your own home directory:

```sh
mkdir -p ~/.abcd.noindex && printf '%s\n' '/path/to/checkout' >> ~/.abcd.noindex/filter-roots
```

One absolute path per line; `#` starts a comment. A linked worktree is a
checkout of its own, listed by its own path. As with `trusted-roots` above, the
declaration is read only from your home directory, only while that file is
yours and not writable by others, and never through a symbolic link: a
repository cannot switch its own filters on. A file abcd ignores for one of
those reasons is named, with the check it failed, by `abcd ahoy` as a
`filter_roots.ignored` note, whichever folder you run it from. The release gates of
`abcd launch` keep the filters off whatever the file lists.

## CLI

One command, no administrator rights. It runs the installer published with
the latest release, which checks what it downloads before it installs anything.

### macOS and Linux

```sh
curl -fsSL https://github.com/intentdriven/abcd/releases/latest/download/install.sh | sh
```

The installer detects your operating system and architecture, downloads the
binary and the `checksums.txt` manifest from the same release, verifies the
binary's SHA-256 against the manifest (and refuses to install on any mismatch,
or if the manifest doesn't list the binary at all), then installs to
`~/.local/bin`, the single-user location. When the GitHub CLI, `gh` 2.68 or
later, is installed and signed in, it also checks the binary against its
signed build record with `gh attestation verify`, held to this repository's
release workflow on `main` and to the commit the latest release's tag names,
and installs nothing if that check fails or that commit cannot be looked up.

If you do not have `gh`, the download is checked only against the
`checksums.txt` published beside it on the same release page, not against the
signed build record, and the installer prints a warning saying so, with the
`gh attestation verify` command that checks the installed binary by hand.

With or without `gh`, the installer runs the downloaded binary's `--version`
before it installs it, and installs nothing if that names another release than
the latest. If the temporary directory cannot run programs, it installs without
that comparison and prints a warning saying so. It does the same when there is
no `gh` 2.68 or later and GitHub does not say which tag is the latest.

If an earlier abcd left a `~/.abcd` folder and there is no `~/.abcd.noindex`, the
installer puts the binary in place and records nothing, and the binary stops
until you rename the folder. Run the installer again after the rename.

To install somewhere else, end the command with `sh -s -- --bin-dir <dir>`
instead of `sh`.

If curl cannot fetch the installer, it prints an error and nothing is
installed, but `sh` still exits 0, since it was handed nothing to run. Read
the output rather than the exit status.

The command trusts curl's defaults and your environment for the one download
that decides what runs: the installer itself. To tighten that download, run
this form instead:

```sh
curl -q --proto '=https' --proto-redir '=https' --tlsv1.2 --noproxy '*' -fsSL https://github.com/intentdriven/abcd/releases/latest/download/install.sh | sh
```

Each added flag narrows how that download can be rerouted or weakened:

- `-q` stops curl reading a `~/.curlrc` first, a configuration file that can
  add options you did not type, such as a proxy or a different certificate
  store.
- `--proto '=https'` refuses every protocol but HTTPS, so the script cannot
  arrive over plain HTTP.
- `--proto-redir '=https'` holds every redirect to HTTPS as well. GitHub
  answers the download with a redirect to the host that stores release files,
  and curl otherwise follows a redirect to plain HTTP.
- `--tlsv1.2` refuses a connection that negotiates a TLS version older than
  1.2.
- `--noproxy '*'` connects directly, ignoring any proxy the environment names
  (`HTTPS_PROXY`, `ALL_PROXY` and their kin), so a proxy cannot hand you a
  different script. The installer ignores those variables for its own
  downloads in either form.

This form still trusts a certificate store your environment names in
`CURL_CA_BUNDLE`, `SSL_CERT_FILE` or `SSL_CERT_DIR`, which the installer clears
before its own downloads. Unset any of those you did not set yourself before
you run it.

### Windows

Not yet. The released matrix is darwin and linux on amd64 and arm64. Windows
users can run the command above inside WSL.

### Afterwards

If `abcd` isn't found by name afterwards, `~/.local/bin` isn't on your `PATH`.
Add this line to your shell profile:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Or let setup add it: abcd's setup, run at a terminal, asks whether to add that
line to the file your shell reads, names the file, and adds the line only if
you say yes. For zsh that is `.zshrc` in the folder `ZDOTDIR` names, or
`~/.zshrc` when it names none; a `ZDOTDIR` outside your home folder is not
edited. For bash on macOS it is the first of `~/.bash_profile`,
`~/.bash_login` and `~/.profile` that exists, else a new `~/.bash_profile`; on
Linux it is `~/.bashrc`. It keeps a copy of the file in
`~/.abcd.noindex/backups/` first, never edits a file that is a link to one kept
elsewhere, and abcd's uninstall takes the line out again. Open a new terminal
afterwards.

The installer records that install as this machine's `abcd` in
`~/.abcd.noindex/path-entry`, replacing whatever the record named before, so
run it only for the install you want the hooks to use. If the directory it
installed to is not on your `PATH`, it prints the line to add. `abcd ahoy`
reports the same gap as a named
finding with the same one-line fix, and the `install` sub-verb it points at
writes its own `PATH` entry to `~/.local/bin` unless you point it elsewhere
with `--bin-dir`. abcd never escalates privileges: a
directory it can't write to is an error, not a prompt for your password.

Already have an `abcd` in a system directory from an earlier install? Delete it
(`rm /usr/local/bin/abcd`, with whatever rights put it there) — otherwise it
comes first on `PATH` and keeps answering instead of the new one. `abcd ahoy`
names it in a gap rather than removing it: abcd does not touch a binary it does
not own.

Prefer to inspect before running? Download the installer instead of piping
it: `curl -q --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSLO https://github.com/intentdriven/abcd/releases/latest/download/install.sh`.
The release attests it like the binaries, so you can check it was built by
this repository's release workflow on `main`, from the commit the release's
tag names, with the same policy `abcd update` holds the binary to: `gh
attestation verify install.sh --hostname github.com --repo intentdriven/abcd
--cert-identity
https://github.com/intentdriven/abcd/.github/workflows/release.yml@refs/heads/main
--source-ref refs/heads/main --deny-self-hosted-runners --source-digest
<commit>`, where `<commit>` is what `gh api repos/intentdriven/abcd/commits/<tag>
-H 'Accept: application/vnd.github.sha'` prints for the release's tag. Read
it, then run `sh install.sh`. It does exactly what it says: two
downloads from [the latest release](https://github.com/intentdriven/abcd/releases/latest),
a checksum verification, a `gh attestation verify` when `gh` can run one,
bound to the commit GitHub's API names for the latest release's tag (or the
warning when it cannot), a copy into a directory you own, a two-line
record in `~/.abcd.noindex/path-entry` naming what it just installed and that binary's
SHA-256, and the release in `~/.abcd.noindex/release-mark`, the newest-release
mark the plugin's bootstrap and `abcd update` keep, which it only ever raises.
The path-entry record is what the plugin's hooks read before they will run an
`abcd` off your `PATH`. You can do the same by hand: grab the binary for your
platform plus `checksums.txt` from the releases page, run `shasum -a 256 -c`
(or `sha256sum -c`) against the matching line, and copy the binary anywhere on
your `PATH`; write the same two lines yourself (`path=<where you put it>` and
`binary_sha256=<its digest>`) if you want the hooks to accept it as well as
your terminal. Every release is built and published by CI from the exact tagged
commit, with the checksums generated over the same bytes that are uploaded.

To move a `~/.local/bin` install to a later release, run `abcd update`. It
first compares your binary with the latest release: when they match it says
`Up to date: <release>` and asks nothing, and otherwise it asks `Update <old>
to <new>? [y/N]` before it fetches the binary. `abcd
update --check` reports whether one is available and names the command your
install shape takes, since a plugin-root binary takes a plugin update and a
package-manager install takes the manager's own upgrade. `abcd update` checks
more than the checksum: before it swaps anything it verifies the release's
signed build provenance, proving the binary was built by this repository's
release workflow on `main` from the commit the release's tag names, and it
refuses the swap, naming what failed, when that cannot be verified, offline
included. To do the same check by hand, run `gh attestation verify <binary>
--repo intentdriven/abcd --cert-identity
https://github.com/intentdriven/abcd/.github/workflows/release.yml@refs/heads/main
--source-ref refs/heads/main --deny-self-hosted-runners --source-digest
<commit>`, where `<commit>` is what `gh api repos/intentdriven/abcd/commits/<tag> -H
'Accept: application/vnd.github.sha'` prints for the release's tag.

abcdev.app serves the same script at `/install.sh`, built from the same
source; the release's copy is the one the command above runs, because it is
attested with the release.

## What adopting a repository commits

Running the `install` sub-verb of `abcd ahoy` inside a repository adopts it,
and it is how you prepare, onboard or bootstrap a repository for agent work:
it lays down the `.abcd/` layout and the commit gates. The layout is the three
tiers `abcd lint` checks for: `.abcd/development/` and `.abcd/work/`, the
shared tiers, and `.abcd/.work.local/`, which stays on this machine. The two
shared tiers reach a clone only where git carries them: after a public setup of
a repository that tracked no record under `.abcd/` (a tracked settings file is
not one), git ignores the whole of `.abcd/`, both of them included, and no clone
gets them. A missing
tier is created with one starter file, because git keeps no empty folder and
the tier would otherwise be missing from every clone: `.abcd/development/`
gets a `README.md` saying what the tier holds, and `.abcd/work/` a
`decisions/` folder whose `README.md` says how a decision is recorded. Each
decision is a file of its own there, written by
`abcd decide "<text>" --no-rule-text`, so two
branches that each record one merge without a conflict, and the install adds
no merge attribute or driver for it. A starter file already there is left as
it is, and so is a single `DECISIONS.md` log a repository already keeps: the
install never opens it, it stays as frozen earlier history, and new decisions
go to the folder. By default the install writes
abcd's name into none of the
repository's conventions files; the managed block that documents the rule
loader, and names abcd, goes into `AGENTS.md`, and only into `AGENTS.md`, when
you ask for it with `--docs-target agents_md`. abcd writes no other
conventions file. A repository whose saved setting names `CLAUDE.md`
(`claude_md` or `both`) is still read as set up and still uninstalls cleanly,
but setup stops before changing anything and names the one setting to change:
`--docs-target agents_md` moves the block out of `CLAUDE.md` and into
`AGENTS.md`, and `--docs-target skip` takes it out of both.

A repository with no `.abcd/docs-lint.json` gets one, the documentation
check's settings. Its `roots`, the documents the check reads, list `docs` when
that folder exists and `README.md` when that file exists, as they are at
install time, so the check runs from the start rather than refusing over a
document that is not there. With neither, `roots` is empty: `abcd lint docs`
then reads nothing and says so in a warning, until you add your documentation
to that list. A repository that already has the file keeps it as it is. A
project declared public gets no such file, because git then ignores `.abcd/`.

Some agent tools read a conventions file of their own, such as `CLAUDE.md`,
in place of `AGENTS.md` whenever it exists, so `AGENTS.md` stays hidden from
that tool. Setup looks for each such file at the repository root and never
changes one that holds your own words: it names it in a warning, printed before
anything else, which says which tool reads it and that the way to end it is to
move those words into `AGENTS.md` and remove the file. A file that only repeats
`AGENTS.md` (a link to it, that link saved as a plain file in a checkout
without links, an exact copy, a single line that loads it, or nothing once
abcd's block is taken out) is offered for removal, one question
per file, with the answers `retire`, `keep` and `later`. The question is asked
only at a terminal: `--yes` and a piped install never ask it, and list
`conventions.retire_offered` under `optional_skipped` instead. A removal
happens only on `retire`, only if the file still only repeats `AGENTS.md` at
that moment, and only in your working tree, for you to commit. Setup does not
edit `.abcd/docs-lint.json`: if the removed file is listed in its `roots`, the
documentation check refuses to run until you take the entry out, and `abcd ahoy`
names it as a `docs_lint.root_missing` note, as it does for any `roots` entry
that does not exist, however the file went.

Setup also warns about what hides `AGENTS.md` from outside the repository's own
files, and changes nothing for it: a personal conventions file at the
repository root that the agent tool reads, a conventions file such as
`CLAUDE.md` in any folder above the repository, and an installed agent tool
older than the release that reads `AGENTS.md` on its own. The agent tool's
user-level file in your home folder's settings folder is not named, since it
leaves `AGENTS.md` read. Each warning is printed with the others, before the
headline, and none stops setup. For the folders above the repository, setup
only asks whether a file of that name exists: it reads nothing in it and takes
no settings from above the repository. A settings folder it cannot search is
passed over, and a folder it cannot look into at all ends the look. The version check runs the agent tool's own version command once, with a
short time limit, and says nothing when the tool is absent, does not answer, or
prints no version. It never runs a command it cannot trust: one found inside
the repository, or one that others can write, is passed over without a word.

Outside `.abcd/`, a default adoption names abcd in exactly three committed
files, and nowhere else:

- `.githooks/pre-commit` and `.githooks/pre-merge-commit`, the name-guard hooks,
  which check each commit and merge for the names this machine bans, and run
  the `abcd` binary only where a clone opts in.
- The fenced block in `.gitignore`, between `# BEGIN ABCD` and `# END ABCD`,
  whose header asks you not to edit it by hand.

This mention is deliberate. abcd recognises its own hooks and fence by the
markers they carry, so a hook whose marker is renamed or stripped reads as
someone else's hook, a fence without its markers reads as drifted, and
`abcd ahoy` reports either as a gap.

The fence carries only the entries your `.gitignore` does not already list. A
line you wrote yourself outside the fence, such as `.abcd/.work.local/`, stays
the one in force and is not repeated inside it; the fence is written even when
that leaves it empty, so `abcd ahoy` still finds it.

With `--visibility public` the fence holds `/.abcd/`, which keeps all of
`.abcd/` out of git, abcd's records included. Where your repository already
commits records (git tracks a file below `.abcd/development/`, `.abcd/work/` or
`.abcd/memory/`) when abcd first writes the fence, it lists
`.abcd/.work.local/` there instead, since an ignore rule cannot untrack a
committed file and would only hide each new record. A settings file that git
tracks, such as `.abcd/config.json`, does not count.

Once the fence holds `/.abcd/`, abcd replaces that line only on your own yes,
typed at a terminal. It asks where your repository has since come to commit
records, or where you change the visibility to private. The question names the
lines a yes takes out, lines you added inside the fence included, counts the
files git would stop ignoring and names the first few (a line abcd does not
write stands in quotation marks); `?` lists every line and file. Where the
count cannot be the whole, it says "at least". On a no the line stays.
`.gitignore` is shared, so after you push, a yes holds for everybody who
pulls. With `--yes`, or with no terminal, the line stays and the report says
so. It stays too, unasked, where git cannot list the files or does not confirm
that `.abcd/.work.local/` would still be ignored. Until your yes, the fence
stays where it is in the file and git ignores what it did. A yes holds for the
fence the question showed: if it changed meanwhile, nothing is taken out.
After a yes, the report says which lines are gone and which files now show in
`git status`, or tells you to look there where it cannot count them. Read `git
status` before your next `git add`.

`.abcd/.work.local/`, abcd's private working folder, is to stay on your
machine. Where git would not ignore it, setup adds that one line
to `.gitignore` where git obeys it, moving and changing nothing else, without
asking, and says so. Where git still lists the folder with the line there, the
report names the files under what needs you: read `git status` before your
next `git add`.

`README.md` is not among those three files. abcd writes in it only after you answer yes to
the README question below, and only the parts you choose; the marks around
each part name abcd, as the fence in `.gitignore` does.

## The README parts abcd keeps current

Setup can keep a few parts of your project's `README.md` current. Each part is
read from the project on this computer and sits inside its own marked place.
Setup asks before it writes any, never writes a title, and never touches your
own words. It writes in your working tree and commits nothing: committing
`README.md` is yours to do.

The parts, in the order abcd places them:

| Part | What it writes | Left out, with the reason said, when |
| --- | --- | --- |
| `release-badge` | a badge of the latest release, linked to the forge's latest-release page | the project is not declared public; there is no `origin` remote abcd can read, or it is not on github.com |
| `build-badge` | the forge's own status badge for one workflow, linked to that workflow's runs | as the release badge; or `.github/workflows/` holds no workflow file, or several and none is `ci.yml` or `ci.yaml` |
| `abcd-badge` | a "managed with abcd" badge linked to abcd's repository | only by one of the checks below, since it reads nothing from the project |
| `licence` | one line naming the licence and linking the file, or linking it unnamed | there is no `LICENSE`, `LICENSE.md` or `LICENSE.txt` at the root |
| `links` | links to `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md` and `CODE_OF_CONDUCT.md`, each looked for at the root, then in `.github/`, then in `docs/` | none of the four is found |
| `contents` | a list of links to the README's own level-two and level-three headings | the README has no level-two heading |

A part your page already has in your own words is neither offered nor written,
and the report says which parts those are: your own release or build badge, a
licence heading, sentence, badge or link, links to every file the `links` part
would name, or a table of contents. A badge your forge works out about a
repository counts where its address names yours whole, and a badge that states
a licence outright counts. A licence heading is one about the licence and
nothing else, such as `## License` or `## License and copyright`, not "License
keys"; a sentence counts where it says your project is licensed or released
under a named licence, not where it says so of something else it names; a link
counts where it leads to a licence file at your repository's root. A table of
contents is a heading of that name, or links to two or more of your level-two
headings set out as a list or a line of links. Code, comments, link definitions
nothing uses and abcd's own parts are not read for this, and a part abcd's mark
is already on is kept current as before. Where your page has every part setup
could offer, it asks nothing about the README.

The two forge badges go by what you declared in abcd's settings
(`repo.visibility` in `.abcd/config.json`, which `--visibility public` sets):
abcd reads no visibility from the forge, and a project not declared public is
not offered them. That declaration does more than offer badges.
`'<plugin-root>/abcd' ahoy install` writes an ignore rule for it, so that git
ignores `/.abcd/` and `/memory/`: abcd's records stay out of your commits, and
then agents' record commands, builds and drains are refused. A setting you type by hand writes no
ignore rule until you run the install again. Where your repository already
commits records when abcd first writes that rule (git tracks a file below
`.abcd/development/`, `.abcd/work/` or `.abcd/memory/`), only the local folder
`.abcd/.work.local/` is ignored inside `.abcd/`, the records are committed as
before and nothing is refused on their account. A settings file that git tracks,
such as `.abcd/config.json`, does not count.

The badge images are drawn when someone reads the page, so
no version number is written into the file. The licence is named only from an
`SPDX-License-Identifier:` line in the file's first twenty lines, or from the
standard first line of the MIT, Apache 2.0, BSD 2-Clause, BSD 3-Clause, ISC or
Mozilla Public License 2.0 text; any other licence file is linked without being
named. A heading whose anchor abcd cannot be sure of is listed in `contents`
without a link, and a note says which.

Before a part is written it passes three checks, and a part that fails one is
left out with the finding named. A badge's addresses must use https and the
one host allowed for that badge, and may carry no query key the forge does not
read: an `origin` remote ending `?token=abc` is refused naming `token`. Every
part passes abcd's outbound scrub. Where the project keeps
`.abcd/docs-lint.json`, every part passes its banned tokens too. Setup reads
files and the `origin` remote's address and asks the network nothing.

A part looks like this in `README.md`:

```markdown
<!-- BEGIN ABCD:licence sha256=<64 hex digits> -->
Licensed under the MIT License; see [LICENSE](LICENSE).
<!-- END ABCD:licence -->
```

The opening mark carries a hash of the text abcd wrote. Each setup run reads
every chosen part from the project again and rewrites one that has gone stale,
wherever in the file you moved it; a run in which every part is current leaves
the file's bytes and time stamp as they were. A part whose text does not
match its hash was edited by hand: setup names it and its line
(`licence part edited by hand at line 4; left as it is`), leaves it, and still
writes the others. Two marks for one part, or a mark with no partner, leaves
the whole file as it is and names the line. A new part goes beside the nearest
part already there, else after a leading frontmatter block, else after the
first level-one heading, a `# ` line or an HTML `<h1>` line, else at the top. A
line inside a `<pre>`, `<script>`, `<style>` or `<textarea>` block is not taken
for that heading.
Where that place is inside your own HTML, such as a centred `<div>` or a
`<details>` section, the part goes after it instead. Taking a part out again
takes its one blank line with it, so adding parts and removing them leaves the
file as it was, byte for byte. Where you have since written a paragraph above
the part, that line stays, so it does not run into the text below.
Marks shown inside a code block, as above, are not read as a part. A project
with no `README.md` gets one holding only the chosen parts, with no title and
no prose.

### Parts inside an HTML header

A part whose opening mark sits inside an HTML block, such as a centred header
written in `<p>` or `<div>` tags with no blank line before the mark, is written
as HTML, because the forge shows Markdown there as plain text. A badge is one
`<a>` around one `<img>`; the licence, the links and the contents are each one
line of links joined by a middle dot, with short labels (`MIT licence`,
`Contributing`, `Security`), and the contents lists the level-two headings
only. Anywhere else a part is written as the table above says. There is no
setting for it: where you put the marks decides. To put parts in a header, write
each part's two marks where you want it, with nothing between them and the
hash of the empty text (`e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`)
in the opening mark, then run setup:

```html
<p>
<!-- BEGIN ABCD:release-badge sha256=e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 -->
<!-- END ABCD:release-badge -->
<img src="https://img.shields.io/badge/Go-1.26-00ADD8" alt="Go 1.26">
</p>
```

A new part placed beside such a part goes on the line next to it, with no
blank line, so it joins the same row; a part setup takes out leaves no blank
line behind. A blank line ends an HTML block, so a mark after one is written
as Markdown again.

### The question

At a terminal, in a run without `--yes`, setup asks whether abcd should keep
parts of `README.md` current: `yes`, `no`, or `later`, the default. `yes` goes
on to one question per part offered, each saying what the part is, its
current setting, how to change it later, and the exact lines it would write in
this project or the reason it writes none. Each part's answer is `on`, `off`
or `later`. The licence and the links start on; the table of contents and the
managed-with-abcd badge start off; the two forge badges start on where they
are offered. Through the plugin, your agent harness asks the same questions
with its own question tool: the first one alone, then the parts as tabs of at
most four.

The answer is saved as `readme.parts` in `.abcd/config.json`. A list of parts
is rewritten on every later setup run. `no` saves an empty list, takes out the
parts whose text is still abcd's, and is not asked again. `later`, at the first
question or at any part, saves nothing, so the next setup run asks again. The
answer is kept in `.abcd/config.json`, so the question is asked only once
abcd's starter files exist.

### Answering it with `--readme-parts`

```sh
'<plugin-root>/abcd' ahoy install --readme-parts licence,links
```

```sh
'<plugin-root>/abcd' ahoy install --readme-parts none
```

`<plugin-root>` is the folder described under [Plugin](#plugin); once abcd is
on your `PATH`, `abcd` alone takes the place of the quoted path. The flag takes the parts you want, comma-separated, or `none`, which answers
no. It answers the question in any run, `--yes` included, and is saved as the
question's answer is. A name that is not one of the six parts, an empty name,
or `none` beside a part is refused with exit 2, naming the parts, before
anything is written. A value that differs from the saved one is shown as a
change (`readme.parts: licence -> licence,links`), and a part you drop is
taken out of `README.md` where its text is still abcd's. Until abcd's starter
files exist there is nowhere to save the answer, so the run leaves `README.md`
as it is and says so.

### What `--yes` does

`--yes` never answers the README question. While the question is unanswered,
a `--yes` run without `--readme-parts` leaves `README.md` as it is, or absent
if there was none, lists `readme.offered` under `optional_skipped`, and its
summary says "The README question was not asked" and names `--readme-parts`.
Once a list of parts is saved, a `--yes` run keeps those parts current like
any other setup run. A run whose answers
are piped in is not asked either, and reports it the same way.

### Uninstall

`abcd ahoy uninstall` takes out every part whose text still matches its hash,
whatever `readme.parts` says, and leaves each part edited by hand, naming it.
Two marks for one part, or a mark with no partner, leaves the file untouched
and names the line. A `README.md` holding no part is never written. A
`README.md` that abcd created is deleted once nothing but blank lines is left
in it; one you made is kept, even when empty. The uninstall's text names what
it did on its `readme:` line, for example
`readme: links removed; licence edited by hand, left`.

## Live brief sessions

In a live brief session the team edits the project's brief together during a
call, on the host's own computer over Tailscale, on the team's own relay on
Render, or both ([Run a brief session relay](run-a-brief-session-relay.md)).
Setup asks whether to set them up.

### The questions

At a terminal, in a run without `--yes`, setup asks "Set up live brief
sessions?": `yes`, `no`, or `later`, the default. A run that also asks about
your own account (the abcd download, the shell settings, the status line or
who you commit as on this machine) holds the question for the next run and
lists `sessions.offered` under `optional_skipped`. `yes` goes on to "Where may
sessions run?": `local`, `cloud`, `both` or `later`. Each question says what
it decides, its current setting and how to change it later. Through the
plugin, your agent harness asks the same two questions with its own question
tool, one at a time.

The answer is saved as `sessions.live` in `.abcd/config.json`: `local`,
`cloud`, `both`, or `none` for a no. A no is never asked again. `later`, at
either question, saves nothing, so the next setup run asks again, and so do
`abcd session start` and `abcd session blueprint`, run at a terminal. The
answer is kept in `.abcd/config.json`, so the questions are asked only once
abcd's starter files exist.

Setup only records the answer. The setting up itself is
`abcd session setup`, which you run in a Terminal of your own: it registers
the team's own GitHub sign-in app from a form GitHub opens already filled in,
keeps only the app's public client id, and says what is left to do. It runs by
hand at any time, after a no too.

### Answering it with `--live-sessions`

```sh
'<plugin-root>/abcd' ahoy install --live-sessions both
```

```sh
'<plugin-root>/abcd' ahoy install --live-sessions none
```

The flag takes `local`, `cloud`, `both`, or `none`, which answers no. It
answers the questions in any run, `--yes` included, and is saved as their
answer is. Any other value is refused with exit 2, naming the four, before
anything is written. A value that differs from the saved one is shown as a
change (`sessions.live: not set -> both`).

### What `--yes` does

`--yes` never answers the questions. While they are unanswered, a `--yes` run
without `--live-sessions` lists `sessions.offered` under `optional_skipped`,
and its summary says "The live brief session question was not asked" and
names `--live-sessions`. A run whose answers are piped in is not asked either,
and reports it the same way.

## Build

```bash
make preflight   # the pre-push gate: it waits its turn at the load gate
                 # (a records-only change holds no whole run's place and
                 # waits only at the narrow gate),
                 # then runs the load check (load-check, a
                 # warning, never a failure), then fmt-check, lint-reviews,
                 # lint-issues, record-lint, issue-drift,
                 # docs-lint, check-attribution, secrets-check, vulncheck,
                 # site-render, smoke and
                 # evals-cold-reading, and the fenced lane (fence, which
                 # says it was skipped where no fence goes up), then
                 # build, vet, test and race, all on the toolchain go.mod declares;
                 # the test and race stages replay what Go's test cache holds
                 # for unchanged inputs, rerun what is declared or found reading
                 # past it, and report how many; CI's test steps reuse nothing.
                 # Its last lines give each stage's time and the whole run's,
                 # with each wait for its turn apart:
                 #   preflight: stage unit: 3m12s
                 #   preflight: checked in 41m07s (waited 6m12s: load gate 10s, race gate 6m02s)
go run ./cmd/abcd            # bare status board for the current directory
go run ./cmd/abcd --version  # print the version
make build                   # cross-compile bin/abcd-<goos>-<arch>
```
