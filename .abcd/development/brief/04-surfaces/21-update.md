# `/abcd:update` — Complete a Chosen Update

The verb's check says whether a newer release exists, and `/abcd:update` is the one
command that acts on that: it fetches the release, verifies the platform binary
against that release's own checksums and against the build provenance the
release workflow signed for it, and swaps the installed copy atomically. A
person types one verb and either has the new version or has a refusal that names
the way forward instead, such as the command that owns the file.

The two checks prove different things. The checksums are published on the same
release page as the binary, so they prove only that the download arrived
intact: whoever could replace the binary could replace them with it. The build
provenance does not trust the page. It must be signed for this repository's
release workflow as it stands on the main branch, run on a GitHub-hosted
runner, and it must name both the exact bytes fetched and the commit the release
tag points at. The bytes must also claim the release: the main-module version
Go stamps into the build from the tag the release workflow built at, read from
the binary and never by running it, must be the requested tag. A file that already matches the
release's checksums is held to the same checks before it is called current. Where the provenance cannot be verified,
offline included, the verb refuses and nothing is swapped.

The verb is the explicit ask. abcd never checks for or applies updates on its own
([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)), with one
exception the person says yes to: a drive, whose question names the check, takes a
newer stable release at a lane boundary, through these same checks and then a live
proof of the staged binary
([proposed adr-2611062149324491](../../decisions/adrs/2611062149324491-an-unattended-process-replaces-its-own.md);
[the drain chapter](35-drain.md)). It shares the verification and the swap with this
verb, and keeps the previous binary beside the installed one where this verb removes
it. Otherwise this verb, with its check, reaches the release origin only when invoked
([itd-130](../../intents/shipped/itd-130-abcd-update-completes-a-chosen-update-in.md),
spc-32). It is not the only **command** that reaches it. The launch preview and
the release cut reach it too, and only when asked to read the parity baseline
from a release's published plugin archive rather than render it fresh: they
fetch that archive and the release's checksums, hold the one to the other, and
announce each fetch on stderr as they make it. An ahoy installation reaches it
too, only on a yes to its question naming the abcd download, which it asks when
nothing occupies the `PATH` entry and no verified plugin cache can supply the
copy, and never when the run is told to assume yes: it fetches the release binary and holds it to
this verb's checksum and provenance checks. The release origin is not this
verb's only destination either: to verify a fetched
binary's build provenance, the verb also reaches GitHub's API, for the binary's
attestations and for the commit the release tag names, and Sigstore's TUF
repository, for the trusted root the signature is checked against. Each is
reached only after a release has been chosen, so none of them discovers an
update.

Nor are commands the only code paths to that origin. `hooks/bootstrap.sh` pins the
same repository, resolves its latest release over the network, and downloads the
checksum-verified asset — and the hook configuration fires it whenever the plugin
root holds no binary, so it reaches the origin without the user naming a network
action in that moment. adr-38 admits it as a tier of its own: provisioning
completes a chosen update, it never discovers one.

Nor is this verb the only command that reaches GitHub's API and Sigstore's TUF
repository. An ahoy installation reaches both: before it promotes the plugin's
cached release binary to the owned copy on `PATH`, or adopts an owned copy
already there, it holds that binary to this verb's own provenance check, for the
release the cache's record or the copy's build metadata names. Like this verb's,
that reach is keyed by a release already chosen, so it discovers nothing.

The check is a flag of this verb (itd-2609212130136102): in the JSON form it emits the version report [`08-abcd.md`](08-abcd.md#what-the-version-flag-reports) describes with a `check` object, and its plain render is the short form described below (install, vintage and staleness in the verbose form); it fetches the latest
release's tag once, compares, and names its source, swapping nothing and taking
no tag. When an update is available, its closing line (`next_step` in the JSON form) names the command to type,
chosen by the same on-disk classification this verb dispatches on, so the check
never constructs the updater that swaps a binary.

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
| `news` | — | shipped |

The verb's one argument is an optional release tag, and the check is a flag.
A lowercase word that is not a release tag (every release tag starts with `v`
and a digit) is a mistyped sub-verb, refused as an unknown command with exit 2
before anything is resolved or fetched. Naming a release is the person's act:
the shell guard refuses an agent an update with a tag
([`17-guard.md`](17-guard.md)), and leaves the bare form, the check and the news
to it.

- **News** is the moment after an abcd update
  (itd-2610161617096084, itd-2610161616086564). Bare, it prints what the agent
  relays at the start of its first reply: one line per release this computer
  has not been shown, from the digest of changes the binary carries
  (`internal/core/releasedigest`), naming how many changes each made and how
  many need the person here, then, for each change that can need them, one
  line written for the person after a check of this machine and the
  repository (`internal/core/afterupdate`, iss-2612021704499060): needs you,
  naming the file or command, only where the check finds something to do,
  already fine here where it finds nothing, nothing to check here where there
  is nothing it can read, and could not read where the check could not run
  or its shared budget of bytes, entries and time ran out; a line naming any release the digest
  cannot describe with where its notes are, and, where the update brings this
  repository setup it never answered, the offer to run setup again. Its full
  form prints every change, those needing action first, with the record each
  cites, then what waits here. A third read form takes one record id, an
  intent or an issue, and prints the whole text of the change that cites it
  in the releases since the last update. None of the three writes. Two forms write, and only
  under `~/.abcd.noindex/after-update/`, never in the repository: one records
  the person's answer to the offer, yes or not now, once per repository and
  release, and one records that the news was read where no offer was made.
  The plugin page runs them only with a person's reply. A yes is followed by
  ahoy's only-waiting install, the setup that waits. Its words are numbers,
  checked release tags, core's titles and the digest, never the repository's
  text, and nothing is fetched.

## Behaviour

The verb takes an optional release tag; with none, it resolves the latest. The dispatch
 is keyed on what actually runs: the first `abcd` on `PATH`. Only a
regular file proven to be abcd's own is ever swapped, and there are three proofs,
tried in order:

| Proof | What establishes it |
|---|---|
| `release-manifest` | the file's digest appears in a published release's checksums. The strongest, and the only one that also DATES the file, so it is tried first |
| `running-executable` | the file IS the executable this process runs from. Nothing else can be, so no forge object is consulted |
| `path-entry-record` | `~/.abcd.noindex/path-entry` records this exact file as the copy abcd installed, and the bytes still hash to what was recorded |

The last two exist because the first one dies with the release object
(iss-2609012000222546). Release assets are deletable, and an ownership proof
resting on them stops proving the day they are deleted, stranding an install with
no way forward. Both replacements are independent of what the forge still serves —
one is a property of the running process, the other a claim abcd wrote on this
machine — so a deleted release costs the receipt its vintage and never its
ownership.

Everything else on `PATH` is a loud refusal naming its remedy rather than a swap:
a plugin-root binary belongs to the plugin update, a Homebrew-resolved install to
`brew upgrade`, a stranded owned entry to a fresh ahoy installation, an owned pin into a
superseded plugin vintage to that same ahoy installation, a track-latest dev shim
to a mode switch first, and a foreign occupant to whoever put it there, its
remedy asking for that occupant to be removed or renamed. Two more answer the
cases where there is nothing to act on at all: no `abcd` anywhere on `PATH`, and
an entry whose install shape abcd cannot classify, which fails closed rather than
fetching.

Three further refusals arrive after the dispatch, each needing something only
the release origin can supply. A bare update whose resolved latest release is
older than the newest release this machine has installed or verified is refused
before anything is fetched, because the publisher may have withdrawn the newer
one; naming the older release is the way back to it on purpose. Once the release
checksums are in hand, a regular file that none of the three proofs vouches for
is refused. That one deliberately does not ask for a deletion — removing the
file would destroy the only tool able to fetch a replacement — and names the
reinstall route that overwrites the entry in place instead. And a binary whose
build provenance cannot be verified is refused, offline included, whether it is
the downloaded release or a file that already matches the release's checksums
and would otherwise be called current; its remedy is to retry once GitHub's API
and the TUF repository are reachable, or to check the release by hand against
the same policy and copy it over the installed one.

Before anything is asked, the installed file is compared with the resolved
release: its digest against the release's checksums for this platform and, on a
match, its build provenance and build metadata, the checks a swap holds a current
file to. A file already that release's verified build is answered up to date,
and a file abcd would refuse to replace is refused, both with no question
(iss-2611101258315374). A tag abcd resolved rather than one the caller typed is
confirmed before the fetch only when a swap would happen, unless the caller has
already said yes, and the question names both releases: `Update <old> to <new>?
[y/N]`. The swap re-runs the comparison, so nothing read before the answer is
trusted after it. The question is only put where somebody is there
to answer it: the input the answer is read from and the stream the question is
written to both have to be a terminal, so a hooked or scripted run is never left
blocking on a read. Under the invocation the plugin command issues, pre-confirmed
and in JSON, nothing is written to stdout until the receipt (stderr carries `Running …` for each plugin copy levelled), so there the resolved tag is
first named in the receipt itself.

The transport is pinned: no proxy or CA overrides from the environment (set ones
are ignored and named in the receipt), redirects only onto the release origin's
own hosts, every hop re-checked. The redirect rule holds for every destination:
the API and the TUF repository are reached directly over the same transport, and
a redirect from either is followed only onto those same release hosts. The
release is verified in full, against its checksums and its build provenance,
before anything is written, then staged beside the target and swapped in
atomically, so a failed download, verification, staging write or swap leaves no
partial file. Download progress goes to stderr, and only when stderr is a
terminal, as one line drawn in place and cleared when the download ends: stdout
carries the receipt and nothing else, and a piped or hooked run shows no
progress.

The target file is not quite the only thing the verb touches. Where this machine's
install record names the very entry just refreshed, abcd re-stamps that record
with the digest the release checksums proved, so the file it updated does not read
as somebody else's binary the next time an install shape is judged. The re-stamp
runs on an already-current outcome too, and it does nothing at all where no record
names that path.

The verb also records the release it installed or verified, on a swap and on an
already-current answer alike, as this machine's newest release: the mark the
newest-release refusal above is judged against, kept in the user-level abcd home
beside the install record. A bare update only ever raises the mark, so a release
at or below it changes nothing. A release the person named is recorded whatever
the mark said, so naming an older release lowers the mark to it, and that is the
one way the mark goes down. The plugin bootstrap raises the same mark whenever it
provisions a release it verified against the published checksums. A mark that
cannot be written leaves the update in place and says so in a note on stderr.

A release is offered only once the host plugin catalogue names it
(iss-2612131157019899), and the surfaces that say a copy is behind reach no
network, so the verb and its check leave them what they read
(iss-2612230109231012). A bare run or a check that finds the catalogue behind the
latest release records it as held, in the same abcd home (`release-held`): the
release, the one the catalogue names and when it was read. One that finds the
release named, or the catalogue past it, removes the record, and a bare run
refused as older than the newest-release mark removes a record of a release
newer than the latest. A catalogue that
could not be read or that names another digest, a release named on the command
line, and a run that reads no catalogue change nothing. A record that could not
be kept is one note on stderr, never a failed run. A check that plans no plugin
step still reads the catalogue where the binary on the command path is behind and
a hold is on record. The session-start line, the
board, ahoy and the version flag read it for a day, while it names the newest
release installed or a later one and no plugin copy from abcd's marketplace stands at that
release, which would show the catalogue has named it: each then says what the
copies behind wait for, since this verb would hold the binary and the plugin
copies alike, how long ago the catalogue was read, and that the check looks
again.

## An update says so once

Every swap of the abcd binary announces itself once, when it completes, in one
wording: `abcd updated from <old> to <new>` (`update.UpdatedFormat`, the ruling
CJ1b of 2026-09-29). `abcd update` says the same in the CLI's short form
(`Updated to <new>` over `from <old>`, iss-2612041752017561), and the
plugin bootstrap (`hooks/bootstrap.sh`) opens its success notice with it when
the release it installs replaces an earlier one, and records the replaced
release as `previous_tag` in the `binary-meta` it writes at the swap (the ruling
CJ1). A first install, a copy out of the cache at the same release and the
per-session fast path replace no release and print no such line. The session
start check never prints that line, with one exception: the bootstrap salvage
that the `PreToolUse`, `PostToolUse`, `PermissionRequest` and `PreCompact`
hooks run discards its output (the events other than `SessionStart` that
`05-internals/03-configuration.md` names as reaching the script), so a swap made
there adds
`transition_unseen=yes` to the `binary-meta` it writes, and the next session
start shows the line once. Once is a claim per release: the session check
creates `cache/update-shown-<new>` in the plugin data directory, or
`.update-shown-<new>` in the plugin root when the bootstrap ran in its degraded
per-root mode and wrote the root's `.binary-meta`, with one exclusive create
(`O_CREATE|O_EXCL`). Of any number of sessions starting together, the one whose
create succeeds shows the line; a claim path that already exists, or a create
that fails for any other reason, shows nothing, so the line never repeats. That
empty claim file is the session check's single write, and claims for earlier
releases stay where they are. A directory failing the shape check every reader
of the data directory applies, or a tag outside the release-tag alphabet, shows
nothing and writes nothing.

What the update changed is said apart from that line, after the person's
first message (spc-2610170635097509). When this computer has not been shown
the news up to the running release, or the update brings the repository setup
it never answered and the offer for the running release was not answered
here, session start prints one constant sentence to the session's context,
with no version and no count, telling the agent to run this verb's news
sub-verb and relay what it prints at the start of its first reply. Working
that out reads only what is on this computer: the binary's version and the
digest it carries, the repository's `setup_version` checked to be exactly a
release tag, the binary record's `previous_tag`, the setup answers records,
the store under `~/.abcd.noindex/after-update/`, and, where an offer could be
due, the repository files setup reads to tell which of its questions apply;
nothing is fetched or written. The
sub-verb is described under [Sub-verbs](#sub-verbs); the setup a yes runs is
the ahoy chapter's.

## The receipt

Four terminal outcomes ship, and the receipt's `action` field names which one
happened:

| `action` | What it means |
|---|---|
| `swapped` | the file was replaced, and the render reads `Updated to <tag>`, with `from <old> · verified` in grey on the line below |
| `already-current` | the target's digest already equals the release's and its build provenance verifies as that release's, so the binary is left untouched, and the render reads `Up to date: <tag>` over `verified` |
| `refused` | a dispatch, ownership, newest-release or provenance refusal, naming its shape and its remedy |
| `held` | the release is out but a plugin catalogue abcd publishes to does not name it yet, so nothing was installed; the run exits 0, and the receipt's `hold` says what it waits for |

On a run that reached the release origin, the receipt carries beside `action` the
origin, the tag, the asset and its digest, the target path (redacted to `~`), and
the ownership proof that allowed the swap. A swap or an already-current answer
also carries `attested_by`, the signer identity of the build provenance the
binary verified against: the release workflow on the main branch. It carries
`env_ignored` when proxy or CA overrides were scrubbed. A refusal receipt is
deliberately thinner: a refusal raised before any fetch carries the target path
and a block naming shape, detail and remedy, and nothing else, because there is
no release it could name. In the JSON form a refusal of either kind is one document on stdout: the receipt,
carrying the three fields of the global refusal envelope (`"abcd": "error"`,
`error`, `exit_code`) beside its own, so a reader expecting one document gets
the refusal whole rather than a receipt followed by a second envelope.

The plain render is the CLI's short form (iss-2612041752017561): an empty line,
the title `abcd update` (with the mode in grey, `check` for the check), an empty
line, `Current <version>` and a grey `Checking for the latest release…`
(`Checking release <tag>…` for a named release) while the release is looked up, then one line saying what happened and its context in
grey beneath, within 52 columns, then an empty line. On a terminal the checking
line is erased when the answer is ready, so the answer takes its place;
elsewhere it stays as a plain line. The Current line names the running binary
when that is the file being updated and a stamped release, and otherwise the
release the check found the file to be. The path, origin, digest and provenance signer are
left to the JSON form, where every field above stays, and to the verbose form, which adds
them as grey lines; a digest or a signer's address stands whole on its line even
where it runs past the width. Colour is used only on a terminal, and never under
`NO_COLOR` or `TERM=dumb`.

**The plugin copies are levelled too** (dcn-2612041806159538,
itd-2611251834407931). Once the binary stands at the release, swapped or
already current, the run reads the host's record of installed plugins
(`plugins/installed_plugins.json` in the host's configuration folder) and,
for each abcd plugin copy at an older release, runs the host's own
`claude plugin update <plugin> --scope <scope>`, the command the host's
`plugin update --help` shows, in the project's folder for a project copy.
Only a copy from abcd's own marketplace (`abcd@abcd-marketplace`) is given
that command; a copy from another marketplace is levelled in words.
It runs only on the person's yes: at a terminal the run names each command on
stderr and asks once there,
`Level the plugin (user) to v0.18.1? [y/N]`, and the yes flag on the
command line is that yes. On the plugin surface that yes is the person's own:
the command page runs the check in its JSON form first, whose `level` list names
each plugin copy's host command, puts the plan to the person, and passes
the yes flag only on their yes (dcn-2612041912499655); under the yes flag each host
command is printed on stderr, `Running …`, before it runs. abcd passes the
host no yes of its own and attaches
the terminal, so the host asks what it asks; the host's output goes to stderr. It then reads the record again
and draws each copy as it stands: `✓ Plugin, user scope: v0.18.1` over a grey
`from v0.17.1 · start a new session to load it`, or `✗ … still v0.17.1` with
the reason and the command to try again. Without a yes (piped, the JSON form
without the yes flag, or a no) nothing runs, and each copy is drawn `↑` with the
command that levels it. Where the host's help shows no scoped update command,
the step is said in words. A copy at or past the release is left alone: the
host's update moves a copy forward only. A plugin copy at project scope is
named `! A second plugin copy` with
`claude plugin uninstall <plugin> --scope project --keep-data`, printed and
never run, since abcd keeps one copy, at user scope (dcn-2612041814302005);
a copy at local scope is such a gap too, its command naming `--scope local`.
A copy whose project's committed settings enable it is declared by the
repository and is no gap: no removal is printed, and the run levels it like
every other copy (dcn-2612071544547822).
The JSON form carries the same as `copies`: the target, the steps, whether the
person declined, what the second read showed, and the gaps. When more than
one copy was found and they all stand at one release, the receipt says so in
grey, `every copy of abcd found agrees at v0.18.1` (or `read agrees …; one
could not be read` when a copy's version was not read). A refused update
levels nothing. The check draws the same lines against the latest
release, when that release is known, and runs none of them; a build from source
is offered no removal of a second copy, and a binary behind a held release is
drawn the hold alone. The version flag adds a `copies:` line
with one line for each copy beneath it, and `next: abcd update, then start a
new session` when they differ; the line appears only when more than one copy
was found or they differ, and not under the check; its JSON form carries the
inventory as `copies`. While the release is on record as held, the `next:`
line says what the copies behind wait for instead, and `copies.held` carries
the hold.

An old version number is only derivable when a release manifest dated the file it
replaced. A file swapped under either local proof has no published release naming
those bytes, so the receipt reads `from an unpublished build` and the verbose form
reports the old digest on its `replaced` line, with the proof that allowed the
swap, instead. An absent old version is therefore the
documented shape, never a broken receipt.

## References

- Plugin command: [`commands/update.md`](../../../../commands/update.md)
- Intent / spec: [itd-130](../../intents/shipped/itd-130-abcd-update-completes-a-chosen-update-in.md) / [spc-32](../../specs/closed/spc-32-abcd-update-completes-a-chosen-update-in.md)
- Staleness check it completes: [`08-abcd.md` § The version](08-abcd.md#the-version)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd update`

Sub-verbs: `abcd update news`.

| Flag | Type |
|---|---|
| `--check` | bool |
| `--verbose` | bool |
| `--yes` | bool |

### `abcd update news`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answer` | string |
| `--change` | string |
| `--full` | bool |
| `--seen` | bool |

<!-- surface-appendix:end -->
