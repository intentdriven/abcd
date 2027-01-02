# CLI command reference

This page is generated from the abcd command tree by `GenerateReference` in
`internal/surface/cli`. It is a derived artefact: do not edit it by hand. A
drift test regenerates the tree and fails the build whenever this page and the
tree disagree, so the reference can never silently go stale. Regenerate it with
`go generate ./internal/surface/cli`.

Every user-facing command is listed with its sentence (what it does, what it
writes, and when it refuses), its usage line, and its flags; the
operator-internal hook entrypoints are omitted.

## `abcd`

Render the status board, or say what one record id is and its next move: Writes nothing; refuses any other positional argument.

**Usage:** `abcd [<record-id>] [flags]`

Agent-based configuration for development.

Bare `abcd` renders the read-only status board — what can I do. A single
positional matching a record id (`iss-N`, `itd-N`, `spc-N`, `adr-N`, `dcn-N`,
`adm-N`, `srp-N` or `rfm-N`) instead reports what that record is, where it
lives, and the next move for its lifecycle state — what is this. N is either
a short ordinal from before ids were minted or the sixteen-digit stamp minted
since; both resolve. The bare and the id form are strictly read-only; any
other positional is refused as an unknown command.

`--version` reports the running binary's version, install mode and vintage.
When that binary sits in a plugin root other than the one this session
resolves, the report — like bare `abcd ahoy` — adds a `superseded_root` note
naming both roots by the commit each was installed from; the version, vintage
and staleness it reports are unchanged.

**Flags:**

```
      --agent[=true|false]      with --help, list the verbs agents and hosts call as well, each naming the page to read next
      --edit[=true|false]       with a record id, open the record's file: in $VISUAL or $EDITOR at a terminal, else with the system's text-file handler
      --format string           the board's form: text | markdown (default text); markdown is a list a host session pastes unchanged; with no form named either view is a summary, and text names its full rows
      --json[=true|false]       emit machine-readable JSON on stdout; a refusal is a {"abcd":"error","error":…,"exit_code":…} object on stdout too, with "code", "hint" and "next" once the refusal is coded (abcd explain <code>), and exits non-zero
      --list[=true|false]       list the board's items, one row each: what is building, then what is ready to build in pick order, by id and title
      --no-color[=true|false]   render the banner and the board without color
      --version[=true|false]    print abcd's version, install mode, and vintage, from disk alone (the release check is: abcd update --check)
      --view string             the board's view: product | facilitator (default product)
```

**Example:**

```
abcd
```

### `abcd agents`

List the agents abcd started for this session and add them up: Writes nothing; refuses when launches are on record and no session or scope says whose.

**Usage:** `abcd agents [flags]`

List the agents abcd started and add them up, from the launch ledger on this
computer (`~/.abcd.noindex/agents/`): the launches by how they ended, the money spent
per key, the estimate, the tokens and the API time. --list shows one row per launch
naming the session or run that asked for it, the work, the billing route, the model,
the tokens, the cost, the API time and how it ended.

Bare, it lists this session's launches; --run <id> lists one run's, --session <id>
one session's and --all every one. Money is counted for launches billed to a named
key alone: a subscription's or an unplaced launch's cost is shown as an estimate,
and may still be billed: a subscription's to usage credits past the plan's limit,
an unplaced launch's to a key abcd did not hand over. Every cost is the harness's
own estimate, and the provider's invoice is the final figure. An entry whose process
is gone with no end written reads as lost. An entry it cannot read is named, never dropped.

With nothing on record it says so, session or no session. It reads only. Exit 2 on a
refusal: launches on record and no session or scope to say whose, or two scopes at once.

**Flags:**

```
      --all[=true|false]    list every launch the ledger holds
      --list[=true|false]   one row per launch: its id, how it ended, its work, route, model and figures; --json carries the same listing either way
      --run string          list the launches of this run
      --session string      list the launches this session asked for
```

**Example:**

```
abcd agents --all
```

#### `abcd agents held`

Name each sub-agent tool call waiting on a person, or watch for one: Writes nothing; refuses without --session-dir, and exits 1 when a call is held.

**Usage:** `abcd agents held [flags]`

Name each sub-agent tool call that is waiting on a person. The host runs a foreground
shell call for at most 10m by default and then writes its result, and a file
edit takes seconds, so a call with no result for longer than that never started: the
host is holding it for a confirmation, and in a session nobody is watching, the
sub-agent stands still until someone answers.

It reads the transcripts in --session-dir's subagents folder, the host session's
transcript path without its .jsonl, and reports each foreground shell call, edit, write
or notebook edit with no result for --after (default 12m, at least 11m): the
agent's transcript, the call's id, how long it has waited, when it started and the
command or file; the id keeps letters, digits and _ . : - and shows every other
character as _. A call queued behind another of the same turn, of any tool, starts
when that one ends. A call run in the background, the agent tool and a server's tools
can run long and are never held, so a stall behind one of them is silent. The floor
follows the host's default shell limit: on a machine that raises that limit, raise
--after to match. Each transcript is read from its last 64 MiB; one untouched for a
day from its last 64 KiB, read further back until it holds the start of the turn of
its first unanswered call; at most 50 holds are listed, and no link is followed.
With --watch it reads again every --poll (default 2m, at least 30s) and
exits on the first hold not skipped, so a session running it in the background is
woken; --skip <id>, repeated, leaves out calls already reported, by the id as
printed, so a watch re-armed after one does not fire again on it. It signals no
agent: stopping or answering the held one stays with the session that started it.

It reads only. Exit 0 when nothing is held, 1 when a call is held, 2 on a refusal:
no --session-dir, since abcd cannot know a session's transcripts from inside it, a
folder it cannot read, an --after under 11m, a minute past the host's own limit,
a --poll under 30s with --watch, or a watch stopped before any call was held.

**Flags:**

```
      --after duration       how long a call goes without a result before it counts as held; at least 11m (default 12m0s)
      --poll duration        with --watch, the wait between two reads; at least 30s (default 2m0s)
      --session-dir string   the host session's transcript folder, holding subagents/
      --skip stringArray     leave out the call with this tool_use id as printed, one already reported; repeat for more
      --watch[=true|false]   read again every --poll and exit on the first held call not skipped
```

**Example:**

```
abcd agents held --session-dir /work/example-session --watch
```

### `abcd ahoy`

Detect abcd's install state and list its gaps, or report one mode a flag names: Writes nothing; refuses any argument or two modes at once.

**Usage:** `abcd ahoy [--list | --show <part>] [flags]`

Detect abcd's install state in this folder and list its gaps.

The text is a summary: a short warning for what was not checked or is out of date,
how far this binary is behind what it is compared with, and the gaps by what
clears them, largest first: every gap an install closes in one row under
`abcd ahoy install`, every other gap in a row with its own step. --show gaps lists
every gap with its step, --show banlist the banlist's hooks, layers and reach, and
--list prints the whole detection. --json carries everything whichever is asked.

**Flags:**

```
      --dry-run[=true|false]     print the detection result as its JSON envelope, whether or not --json is passed
      --identity[=true|false]    check git's commit author and committer against the identity you recorded on this machine, exiting non-zero when either diverges or is a machine identity (for a pre-commit hook or CI)
      --list[=true|false]        print the whole detection: plugin root, vintage, every gap, the guard and the banlist
      --providers[=true|false]   explain the optional OpenAI-compatible provider adapter, list the providers configured on this machine and where a key can live
      --remote[=true|false]      audit this repository's GitHub settings against abcd's baseline, one line per setting, and say what the remote apply sub-verb would change
      --show string              list one part of the detection: gaps, banlist
```

**Example:**

```
abcd ahoy
```

#### `abcd ahoy connect`

Verify a provider and configure it, or guide setup: Writes ~/.abcd.noindex/ and the key's home, nothing guided; refuses no --model off a terminal.

**Usage:** `abcd ahoy connect [<provider>] [flags]`

**Flags:**

```
      --answer string               with --guide and --resume: the answer to the question the resume object leaves open
      --api string                  the provider's API kind: openai | vertex; omitted, openai, an OpenAI-compatible service at --base-url; vertex is Gemini on Vertex AI with a Vertex API key, its address derived from --project and --location
      --base-url string             the provider's base URL: https, or http to a server on this machine; for --api vertex, a gateway's address of a Vertex shape, in place of --project and --location
      --clear-limits[=true|false]   take out the limits kept under <provider>, a name no provider has any more; starts no setup, and takes no other flag; the person's own choice, so refused off a terminal
      --daily-limit string          the most the provider may spend in a UTC day, in US dollars (a figure such as 0.50, or default to clear it: there is none unless you set one); kept now; on a vertex provider with a key it holds a build's connected review, and no other call yet; kept only in ~/.abcd.noindex/config.json, never in a repository; on a provider already configured, changes only its limits, with no key and no call; a provider that holds no key spends nothing and takes none; the person's own choice, so refused off a terminal
      --env string                  for --home external: the environment variable that holds the value
      --field string                for --home external: the dotted field of --file that holds the value (auth.token)
      --file string                 for --home external: a tool's JSON configuration file under the home directory, written from ~/
      --guide[=true|false]          work the values out one question a turn and print the command to paste into a terminal; writes nothing, and the provider name is optional
      --home string                 where the key lives: external | abcd | keychain | none; external reads --env, or --file and --field; abcd reads it from stdin, hidden at a terminal, into the owner-only ~/.abcd.noindex/credentials.json; keychain reads it from stdin, hidden at a terminal, into the platform keychain; none is a server that takes no key
      --key string                  the credential's name (default: the provider's name)
      --limits-to string            give the limits kept under <provider>, a name no provider has any more, to the provider named here, which must have none of its own; starts no setup, and takes no other flag; the person's own choice, so refused off a terminal
      --location string             with --api vertex: the Vertex location the address is derived from, global (the default) or a region such as europe-west4
      --model stringArray           a model the provider may serve, repeated for each (the first allowlist; the verification call asks for the first); omitted at a terminal, the service's models are listed with the key and you pick one; required with --api vertex, which lists no models; a route ~/.abcd.noindex/config.json already holds to this provider must name one of them, or nothing is written
      --monthly-limit string        the most the provider may spend in a UTC month, in US dollars (a figure such as 8.00, or default to clear it: there is none unless you set one); kept now; on a vertex provider with a key it holds a build's connected review, and no other call yet; kept only in ~/.abcd.noindex/config.json, never in a repository; on a provider already configured, changes only its limits, with no key and no call; a provider that holds no key spends nothing and takes none; the person's own choice, so refused off a terminal
      --project string              with --api vertex: the Google Cloud project id (6 to 30 lower case letters, digits and -, a letter first and no - last) the address is derived from
      --resume string               with --guide: the last turn's resume object, or - to read it from stdin
      --run-limit string            the most one run may spend on the provider, in US dollars (a figure such as 1.00, or default to clear it: there is none unless you set one); read now, and no call is held by it yet; kept only in ~/.abcd.noindex/config.json, never in a repository; on a provider already configured, changes only its limits, with no key and no call; a provider that holds no key spends nothing and takes none; the person's own choice, so refused off a terminal
      --stream-usage[=true|false]   whether calls ask the server for usage in the stream (stream_options.include_usage), written into the block as stream_usage; omitted, the verification asks, and a server that refuses it is asked once more without it and the block is written with false; refused with --api vertex, with either value (default true)
      --use string                  what the provider is used for, comma-separated: readings, notes, drain (cold readings, release notes, the drain's checks), or none; written as routes to its first model in ~/.abcd.noindex/config.json; on a provider already configured, changes only its uses, with no key and no call; a provider that holds a key takes readings and drain alone; the person's own choice, so refused off a terminal
      --weekly-limit string         the most the provider may spend in a week, in US dollars (a figure such as 2.50, or default to clear it: there is none unless you set one); asked and kept now; on a vertex provider with a key it holds a build's connected review, and no other call yet; kept only in ~/.abcd.noindex/config.json, never in a repository; on a provider already configured, changes only its limits, with no key and no call; a provider that holds no key spends nothing and takes none; the person's own choice, so refused off a terminal
```

**Example:**

```
abcd ahoy connect local --base-url http://127.0.0.1:8080/v1 --model example-model --home none
```

#### `abcd ahoy credential`

List the credentials abcd reads, explain one, or verify and store it: Writes the chosen home only with --home; refuses a value the adapter's call fails.

**Usage:** `abcd ahoy credential [<name>] [flags]`

**Flags:**

```
      --env string     for --home external: the environment variable that holds the value
      --field string   for --home external: the dotted field of --file that holds the value (auth.token)
      --file string    for --home external: a tool's JSON configuration file under the home directory, written from ~/
      --home string    where the credential lives: external | abcd | keychain; external reads --env, or --file and --field; abcd reads it from stdin into the owner-only ~/.abcd.noindex/credentials.json; keychain reads it from stdin into the platform keychain
```

**Example:**

```
abcd ahoy credential
```

#### `abcd ahoy doctor`

Report every install gap, user-scope state included: Writes nothing; refuses any argument.

**Usage:** `abcd ahoy doctor`

**Example:**

```
abcd ahoy doctor
```

#### `abcd ahoy install`

Apply the install gaps the detection finds: Writes .abcd/, the name-guard hooks and the PATH entry, and installs a tool only on a yes; refuses a stale binary.

**Usage:** `abcd ahoy install [flags]`

**Flags:**

```
      --adopt[=true|false]                adopt an unmanaged repo without prompting
      --allow-stale-binary[=true|false]   proceed even when the running binary is stale against its source tip or its vintage cannot be determined; the default is to refuse before any write and name the rebuild fix
      --answered-in string                where an answers-file entry that names no place was answered: Terminal | Claude Code; Terminal, or the host whose question tool asked it, as its plugin page passes; recorded with each answer (default "Terminal")
      --answers string                    answer the setup questions from this answers file (JSON: schema_version, interview "setup", answers by question id), wherever the install runs; answering the plan screen (approve.plan) with proceed takes the plan's default for every value and offer it lists that the file does not answer, visibility, docs_target and the model routing tables among them; any other question the run asks that the file and no flag answers refuses with exit 2, naming its id, the flag and the file key
      --attribution[=true|false]          opt this repo into the committed prepare-commit-msg prompt asking every commit to declare whether a tool assisted it; the choice is recorded, so a later install without the flag keeps the hook
      --bin-dir string                    directory for the PATH entry (default ~/.local/bin, or an existing abcd install adopted in place); fails when it is not writable — abcd never escalates privileges
      --details[=true|false]              print the full record after the report: core's summary of every write and every note, each path written, the declined kinds of change and the gaps left
      --dev[=true|false]                  track-latest dogfood mode: the PATH entry rebuilds from the source tip on every call instead of pinning the built binary
      --docs-target string                whether AGENTS.md carries the managed block, which names abcd: agents_md | skip (default skip); claude_md and both are refused, with the one setting to change
      --install-tool strings              answer yes to installing this missing tool, one of gitleaks (repeatable): the answer a host's question tool relays; without it a tool is installed only on an answer typed at a terminal, never on the approve-everything flag, a piped answer or CI
      --live-sessions string              answer the live brief session question: local | cloud | both | none; local, cloud or both say where sessions may run, and none answers no and is not asked again; stored in .abcd/config.json as sessions.live and honoured in any run, the approve-everything flag included; abcd session setup then does the setting up
      --only-waiting[=true|false]         ask only the setup that waits after an abcd update: the questions this repository never answered and the settings whose default changed, never one answered or deferred with decide later; every kind of change is approved up front, as the yes to the offer abcd update news makes approves them; with the approve-everything flag no question is answered, so each still waits
      --oracle-backend string             oracle backend: host-delegated | native | cli | api | mcp
      --outbound[=true|false]             opt this repo into both outbound checks, which refuse a live agent-session URL or a tool attribution footer: the committed commit-msg hook over every commit message, and the shell guard's check of the title, body and body file a posting gh pr or gh issue command hands the forge, which also refuses a pull request body (gh pr create, new or edit) with no Assisted-by line in an accepted form, or one carrying a Co-authored-by line; it also sets this clone's git config --local abcd.binary to the abcd copy whose build provenance it verified and, where no core.hooksPath is set and no commit-msg hook is there, writes abcd's copy of that hook into the clone's git hooks directory, and says so when it cannot do either; the choice is recorded in .abcd/config.json as outbound.hook and outbound.forge, so a later install without the flag keeps both
      --readme-parts string               answer the README question: the parts of README.md abcd keeps current, comma-separated, each one of release-badge | build-badge | abcd-badge | licence | links | contents | none, where none stands alone, answers no and is not asked again; stored in .abcd/config.json and honoured in any run, the approve-everything flag included
      --refuse-adopt[=true|false]         decline to adopt an unmanaged repo
      --scan-deep string                  enable deep scan: true | false
      --visibility string                 repo visibility: private | public; the .gitignore line /.abcd/ is replaced only on a yes at a terminal
      --yes[=true|false]                  approve every resolvable change category without prompting; excludes recording who you commit as on this machine (asked only at a terminal), the status line and the model-tier routing tables, which need an answered prompt (run without --yes, or answer every prompt with: yes | abcd ahoy install); it never changes the repository's git identity, which is proposed only to a person at a terminal
```

**Example:**

```
abcd ahoy install
```

#### `abcd ahoy remote`

Apply abcd's GitHub settings baseline: Writes nothing bare, only the settings, rulesets and their mirrors through apply; refuses an unknown sub-verb.

**Usage:** `abcd ahoy remote`

**Example:**

```
abcd ahoy remote
```

##### `abcd ahoy remote apply`

Apply every GitHub setting the remote audit finds differing: Writes those settings, abcd's own rulesets and their mirrors; refuses an unconfirmed run.

**Usage:** `abcd ahoy remote apply [flags]`

**Flags:**

```
      --yes[=true|false]   confirm the remote change without being asked (never the install of a missing gh); without it an unanswered run declines and changes nothing
```

**Example:**

```
abcd ahoy remote apply
```

#### `abcd ahoy shared-folder`

Say what the shared folder is for, or choose it so a stop can cross accounts: Writes the choice given a folder; refuses no terminal or an unsafe folder.

**Usage:** `abcd ahoy shared-folder [<folder>] [--person <account>] [flags]`

Say what the shared folder is for and which one this account chose; with <folder>,
choose it. Run it in each account that takes part, naming the same folder, and
--person naming the account you stop from (this account when omitted). A run honours
a stop only from that account.

The shared folder is one option of setup, for a person who runs abcd unattended on a
second account of this computer. It holds what the two accounts pass between them: the
stop you set from your own account, which the runs of each account that chose it read before
their next move, and each
day's digest page. Every account on this machine can read what is in it, so it is meant
for a machine no other person shares. Declining leaves every other part of abcd working,
and a stop then reaches only runs in your own account. To decline, do nothing.

The folder must be a real directory, and one other accounts can write must carry
the sticky bit, and it must be owned by root or by you, each parent above it held
to the same rule, which keeps what you wrote there from other accounts' removal or moving.
/Users/Shared on macOS and /var/tmp on Linux both qualify. In
your own account this also makes the directory the stop lives in, named by your account's
number. On Linux an age cleaner may remove what has stood in a temporary tree for weeks, a
stop included; a folder an administrator makes elsewhere avoids that. The choice is written to ~/.abcd.noindex/shared-folder.json.

Choosing is the person's own act: the guard's rule refuses it to an agent, and it refuses
a caller with no terminal, under a host session, or where it cannot tell whether one is above it.
Exit 2 on a refusal, with nothing written. No network request.

**Flags:**

```
      --person string   the account you stop from; this account when omitted
```

**Example:**

```
abcd ahoy shared-folder /Users/Shared
```

#### `abcd ahoy uninstall`

Remove abcd from this repository, leaving .abcd/ in place: Writes the removal of the marker block, PATH copy, and provenance record; refuses any argument.

**Usage:** `abcd ahoy uninstall [flags]`

**Flags:**

```
      --bin-dir string   directory holding the PATH entry to remove; needed only when it was installed with --bin-dir into a directory that is not on PATH
```

**Example:**

```
abcd ahoy uninstall
```

#### `abcd ahoy worktree`

List this repository's worktrees and its lane in the worktree store: Writes nothing; refuses a store it cannot trust or a directory outside a checkout.

**Usage:** `abcd ahoy worktree`

**Example:**

```
abcd ahoy worktree
```

##### `abcd ahoy worktree add`

Add a worktree in this repository's lane of the worktree store: Writes the worktree, its start record and its local tier; refuses a taken or reserved name.

**Usage:** `abcd ahoy worktree add <name> [flags]`

**Flags:**

```
      --branch string   check out this existing local branch instead of making a new one
```

**Example:**

```
abcd ahoy worktree add example-lane
```

##### `abcd ahoy worktree list`

List this repository's worktrees and its lane, or every lane with --all: Writes nothing; refuses a store it cannot trust, or outside a checkout without --all.

**Usage:** `abcd ahoy worktree list [flags]`

**Flags:**

```
      --all[=true|false]   walk every lane in the worktree store on this machine
```

**Example:**

```
abcd ahoy worktree list
```

##### `abcd ahoy worktree prune`

Reclaim this lane's merged, clean worktrees and trim the Go cache: Writes the notes archive and removes both; refuses with no dry run or an untrusted store.

**Usage:** `abcd ahoy worktree prune [flags]`

**Flags:**

```
      --dry-run[=true|false]   archive, remove and trim nothing; report what a real run would, which the real run needs from within the last 30 minutes
      --yes stringArray        reclaim this quiet candidate too (repeatable); a name not in the lane refuses the run
```

**Example:**

```
abcd ahoy worktree prune --dry-run
```

##### `abcd ahoy worktree trim-cache`

Delete the Go build cache's oldest entries down to its size limit: Writes its answer for the next lane; refuses a cache it cannot prove is Go's.

**Usage:** `abcd ahoy worktree trim-cache [flags]`

Delete the oldest entries of the Go build cache until the rest fit its limit, keeping
every entry used in the last 3 hours whatever the limit; if those alone exceed it,
they stay and the line says so. The limit is `load.go_cache_limit_gib` in
`~/.abcd.noindex/config.json`, a whole number of GiB, 100 by default, and is never read from a
repository; a value it cannot use, a file it cannot read, or a key under `load`
that nothing reads (a misspelt one among them) deletes nothing.

It acts only on the directory `go env GOCACHE` reports, and only when that is a real
directory this account owns, has a Go build cache's shape and is not the home or above
it, and there only on the entries Go's own layout defines. A build running beside it
finds a miss and rebuilds, and an entry a build used since the walk stays, since each
one is read again just before it goes; a build that looks one up in the instant
between that read and the unlink can still fail to open it, and a rerun rebuilds it.
Judge it by the cache's size: a local snapshot can hold
what it deleted, so free disk can lag.

The build loop runs this detached when it makes a lane, at most once an hour
(`~/.abcd.noindex/go-cache-trim.json`), and the next lane says on stderr what it could not do.
A dry run deletes nothing and records nothing. Exits 0 when the cache was walked and
nothing refused, 1 when it was skipped or an entry could not be read or removed.

**Flags:**

```
      --dry-run[=true|false]   delete nothing; report what a real run would
```

**Example:**

```
abcd ahoy worktree trim-cache --dry-run
```

### `abcd announce`

Post a fixed-form announcement on the shared remote: Writes one commit to your status branch; refuses free text, a record not yet public and an embargoed one.

**Usage:** `abcd announce <kind> <item> [flags]`

abcd announce <kind> <item> [--expires-in <duration>]

Post a short fixed-form announcement on the shared remote, so every other
session sees what this one is doing. The kind is one of merging, merged, asking, answered, handed-over;
the item is the record it concerns (iss-N or itd-N) or a pull request (#N, or
the bare number, since a shell reads #N as a comment). --expires-in sets how
long it stands (default 30m, from 1m to 24h). An announcement carries no free text: a
question points at the item, and the conversation happens there.

The announcement is one commit that changes no file on your own status branch,
abcd/status/<your holder id> on the remote named origin (carrying on from
abcd-status/<your holder id> where an older release made only that), carrying the kind,
the item, you as sender (your holder id), this working copy, the time sent and
the expiry. The verb lists the status branches on origin (git ls-remote),
fetches each one named by a holder id or a lower-case GitHub username (the
names announcements had before the holder id, still read), with origin's default
branch, then makes one plain fast-forward push with the repository's hooks
running. A push that lost a race to another of your sessions is rebuilt on the
new tip and pushed again, up to three times; then it says "not sent" and why.
Nothing is ever forced.

A record must already be on origin's default branch, since an announcement is
public; a record the embargo store on this machine holds is refused, and so is
every announcement when that store cannot be checked. The sender is your holder
id, as reserve's holder is (`abcd reserve --holder` prints it), so no
announcement carries your GitHub login; the account is still worked out as
reserve's is: from user.email when it is a GitHub no-reply address, then
reservation.github_username in the machine configuration, then the session's
forge token, asked whose account it is. When git's identity is not a person's,
the token's account authors the announcement, and the identity git had is
shown nowhere.

abcd's own pushes announce first through this same code: abcd land, and a
build or drain lane's landing, post "merging <item>" and push only once it is
on origin. A push typed by hand with git push posts no announcement.

Exit 0 when the announcement reached origin; exit 2 on every refusal, when it
was not sent, and when a push was made but whether it landed cannot be told.
Nothing is pushed on a refusal except "not sent", which follows pushes origin
refused; the unknown outcome says a refused push may still have reached origin.

**Flags:**

```
      --expires-in duration   how long the announcement stands, from 1m to 24h (default 30m)
```

**Example:**

```
abcd announce merging iss-2609010000000001
```

### `abcd banlist`

Count both banned-names layers' entries, keys only: Writes nothing; refuses an unknown word without echoing it.

**Usage:** `abcd banlist`

**Example:**

```
abcd banlist
```

#### `abcd banlist add`

Add one banned-name entry to the layer a flag names: Writes that layer's store; refuses without exactly one of --private or --public.

**Usage:** `abcd banlist add --private|--public <key> <pattern|-> [flags]`

**Flags:**

```
      --private[=true|false]   the gitignored per-machine layer (.abcd/.work.local/private-names.txt)
      --public[=true|false]    the committed, CI-enforced layer (.abcd/docs-lint.json)
      --severity string        public entry severity: blocker | warn (default blocker)
      --successor string       public entry's replacement, cited in the finding (default "a generic term")
```

**Example:**

```
abcd banlist add --private acme-internal 'acme-internal\.example\.com'
```

#### `abcd banlist list`

Render the banned-names layers, private entries by key only: Writes nothing; refuses --private and --public together.

**Usage:** `abcd banlist list [--private | --public] [flags]`

**Flags:**

```
      --private[=true|false]   the gitignored per-machine layer (.abcd/.work.local/private-names.txt)
      --public[=true|false]    the committed, CI-enforced layer (.abcd/docs-lint.json)
```

**Example:**

```
abcd banlist list --private
```

#### `abcd banlist migrate`

Key a legacy private store in place, every line matching what it matched: Writes the private store; refuses when no private store exists.

**Usage:** `abcd banlist migrate`

Convert a legacy private store (.abcd/.work.local/private-names.txt with no
'# abcd-banlist: keyed' first line, every line a whole-line pattern) to the keyed
format: the declaration becomes line 1, and each pattern keeps its exact bytes under
the key the guard already names it by, entry-<its line>. Comments and blank lines
survive. add, remove and `abcd library sync-banlist` refuse a legacy store with entries
until it is migrated. A keyed store is left alone. No pattern is printed.

**Example:**

```
abcd banlist migrate
```

#### `abcd banlist remove`

Remove one banned-name entry from the layer a flag names: Writes that layer's store; refuses a public entry curated by hand.

**Usage:** `abcd banlist remove --private|--public <key> [flags]`

**Flags:**

```
      --private[=true|false]   the gitignored per-machine layer (.abcd/.work.local/private-names.txt)
      --public[=true|false]    the committed, CI-enforced layer (.abcd/docs-lint.json)
```

**Example:**

```
abcd banlist remove --private acme-internal
```

### `abcd build`

Start the loop that takes one READY intent to delivered: Writes the run's state and its reservation; refuses an open question, a hold or a peer holding it.

**Usage:** `abcd build <itd-N|iss-N> [--auto-plan] [--session <id>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--take-over] [--release] [flags]`

Start the implement loop for one intent, or resume the run already in progress for it.
An issue id starts the loop's issue-keyed lane instead (below).
A new run's checks run first, and every one must pass:
the intent is READY (planned, criteria written, its spec linked and written, and the spec
says nothing against being built), asks no open question, has no unanswered claim section,
is not held, names no unsettled blocker in its own or its spec's `blocked_by`, its spec
leaves a step to build, and no peer holds it (no sibling
worktree or local branch holds it in another bucket having changed it since its
merge-base with this checkout, so a branch holding this checkout's older copy
untouched does not count, nor does a branch no worktree has checked out, which the
passing row names; no session holds a live claim on it; and no other copy holds
a reservation on it on origin, as this checkout last fetched the reservations; a peer,
claim or view that cannot be read, or a copy that cannot be compared, counts as holding
it). The check reads the reservations from disk alone, and names another copy's with
its holder, its expiry and the view's age; this copy's own is never a holder. A refusal
names the check, the reason and the remedy, and writes nothing. `abcd build next` picks
the intent instead of taking one named.

In a checkout with a remote named origin, the run reserves its key there, as
`abcd reserve` does, once the checks pass and before the run is created. An intent's run
reserves only the step it opens next: a new run with the files the `- packages:` line of
the first step still to build names (one with no `- landed:` line), and a resumed one with
those of the steps its lanes are open on, or of the next step when none is, or its
`## Footprint` packages line when the steps cannot say: the spec lists no steps, its
steps section cannot be read, a step still to build names no packages, or an entry on
such a step's line names no path (an issue's found_at path for an issue id), so every
other participant sees it is taken. As each later step's lane opens, the run widens the
reservation to that step's packages, judged for overlap like any reservation; a peer's
hold on one of them holds back that step's lane alone, and the run's other lanes go on.
As each step lands, the run narrows the reservation to what the steps still in flight
need, the files their lanes' branches changed included, so a run waiting on a peer never
holds a landed step's packages, and a resume never takes back a path the narrowing gave
up. Narrowing waits only while a lane has been handed an implementer or a fix round and
has not reached its landing with nothing pending, its edits not yet committed; a resume
then keeps what the reservation still names. A spec whose
steps cannot say and whose footprint names no packages, or an issue with no found_at
path, is refused at the reservation and nothing is started. Another person's reservation, or your own from another copy, refuses
the start as contention; --take-over moves your own live reservation from another copy
to this one, never another person's. `abcd implement step` renews the reservation, fences
the landing's push and its arming with it and releases it once the run lands; a run
whose issue lane is handed
back releases it then. --release pushes the tombstone over this copy's reservation on the
key and changes nothing in the run's state: a later step meets it at the land fence, and
`abcd build` again reserves it anew. --release takes no other flag. The reservation needs
your GitHub username, read from a no-reply user.email or from
reservation.github_username in ~/.abcd.noindex/config.json.

When the checks pass, the run is created in this checkout's local tier,
`.abcd/.work.local/run/<run-id>/state.json`: one lane for the spec's first unlanded step,
the other unlanded steps pending, and the run record's first line. The tier itself is
never created: only a repository abcd manages has one. Starting again while the run is
in progress creates nothing and names the run without judging the checks again (the
run's own lanes change what they read), so a killed process resumes where it stopped.
A resumed run of an intent reads its spec again. A step's landed line counts only when every
commit id it names is on origin's default branch as last fetched (nothing is fetched); any
other line keeps the step as the run holds it, and a line says why. A lane on a step since
verified landed that holds no work (no commit past its base, no receipt the run took, no
review or pull request, no uncommitted, untracked or ignored file in its worktree) is
dropped, the worktree and branch the run made for it removed when clean and left, with the
reason, otherwise; a pending step verified landed is skipped; and the next unlanded step
whose needs are met opens. A drop does not stop an implementer still running for the lane.
The result names each in `dropped` and `skipped`, and a run left with no step to build is
finished, releasing the reservation only while this copy holds it. A lane holding any of
that work is kept, with a line naming it.

--session names the host session's id in the shared run state (`abcd implement join`):
a new run then claims the intent there for that session, the run id as its lane, so a
build of the same intent from any other checkout of the repository is refused as held
before this run's lane has moved or claimed anything, and the session's own claim on the
intent is not counted as a peer's. A session that has not joined is refused. Without it
the run holds no claim, and the result says so.

A new run is paced: a working window, a pause after it, a ceiling on the run's lanes and
validators alive at once, and the fix rounds a lane may take before its cap is judged. The
four numbers are read once, when the run starts: --pace <work-minutes>/<pause-minutes>,
--sub-agents <n> and --fix-rounds <n> for this run, else pace.work_minutes, pace.pause_minutes,
pace.sub_agents and pace.fix_rounds in the repository's .abcd/config.json, else in
~/.abcd.noindex/config.json, else the bundled 120/0 (no pause) with 2 sub-agents and 5 fix rounds. The result and the run
record name each number's layer. A malformed pace or ceiling, typed or configured, is
refused naming the value and the accepted form, and writes nothing. Starting again keeps
the run's pace; a flag naming another is refused. The window, the pause and the ceiling
bind through `abcd implement step`, which hands out work only while a slot under the
ceiling is free. A lane whose validators still do not pass after its fix rounds is
handed back while a security finding, or a major or critical one, stands: it stops as
unachievable with the last round's findings, the run starts nothing further for it, and
`abcd implement step` refuses naming the hand-back. Otherwise every finding left is minor
or nitpick, and the lane lands with each filed as an open issue in its records commit.

A new run reads its review set once, too: review.reviewers (one or two model classes per
code-review role, for both roles or per role; bundled: research alone), review.judge
(a class; bundled: top, which waits until a judge agent clears itd-81's calibration gate,
fixed at the run's start, and a judge a file names is refused until then) and, from
~/.abcd.noindex/config.json alone, review.max_reviewers (1 or 2, bundled 2) and the class map
models.classes (research, top, default, small, strongest first, each a <provider>/<model>
route over the bundled map) and each class's effort, models.effort (one of low, medium, high,
xhigh and max for every class, or an object naming one per class; bundled: high). A repository
list above the machine's ceiling is clamped with one line on stderr naming both files; a
repository's ceiling, class map or effort is skipped with a warning. An unknown class or
level, or a malformed set, is refused at the review stage and writes nothing.
The classes were renamed: top is now research, middle is top, below is default and smallest
is small. A file naming middle, below or smallest is refused with that mapping, and so is a
machine class map that sets top without research; a review list naming top, while
no file names research, default or small, runs and says on stderr what top now stands for.
The result's review and the run record name each class with its model and each layer.

The run then moves one step per `abcd implement step`, driven by the host session.

While the away mode holds (`abcd mode autonomous`), or its record cannot be read, starting or resuming a
run from a session whose setting reads as off a profile prints one line on stderr opening WARNING:,
after the move, naming what abcd cannot check and addressed to the person; it never refuses and the exit
code does not change. In the managed mode nothing prints. abcd reads one setting in the session's environment, and every doubt reads as off a profile, a host
reporting no such setting included. This reads one setting and proves no wall, and the setting's value
changes nothing the session holds. abcd start, typed by the person in a plain
terminal, starts a session on a profile. A profile is a separate login and settings on one operating-system
account, and a stage's shell reads what the account can.
abcd drain --drive is the unattended start: it runs agents of its own on a separate login, with named tools, checked at its start.

The runner configuration is read before the run is created: roles.<role>.runner (host,
the default, or a runner) and the runners this machine enables under runner.<name> in
~/.abcd.noindex/config.json, each model route admitted against its provider's allowlist. A fault,
a model route the allowlist does not admit included, is refused at the runner stage and
nothing is created or launched. Only a route in ~/.abcd.noindex/config.json hands a role to a
runner, which spends the person's own key: one the repository's .abcd/config.json sets to
a runner is skipped with a warning on stderr, and the role runs on the host as if unrouted.
One it sets to host keeps the role on the host over a runner route in ~/.abcd.noindex/config.json,
since that spends nothing of the person's, with a warning naming both routes.

The budget check runs last, once every other check passes: each runner a role of the
run is routed to is asked for its remaining quota, in agent runs, and compared with the
run's estimate on it (per step to build, one implementer and one round of the two
reviewers, and the fidelity audit once for an intent). An estimate over a runner's
quota is refused at the check budget, naming both numbers, and nothing is written. A
runner that reports no quota, the host included, is named and the check is skipped out
loud; neither shipped runner reports one. The result's budget line and the run record
say which.

An issue id (iss-N, validated by shape) is built as one lane. Its checks are the
repository's own drain rule, read as `abcd drain` reads it (the issue is open, nothing
open blocks it, its category and severity are ones the rule takes, it carries a remedy a
person wrote), and no peer holding it. The brief is the issue's record with its remedy
as the work and the repository's definition of done (a detector watched to fail before
the fix and pass after); the validators run without the fidelity audit (an issue has no
criteria); the implementer's receipt must name the issue in `resolves` unless an earlier
verified receipt of the lane did, and the landing resolves it with the commit named there.
A receipt carrying `handback` in its place ends the lane: its worktree and branch are
discarded and the issue is handed back by kind. `abcd drain` starts these runs one at a
time.

--auto-plan plans a draft intent with no person present, on the substitute for the
product thinker's sign-off adr-2610310235000654 records. The draft must carry its criteria,
ask no open question, answer its claim sections (a scope condition not yet stamped passes),
be one plan takes (kebab-case slug, no spec_id set), carry `pursued:` as its last ground no
run's pick wrote, carry an origin and production_mode from the vocabulary, not be held and
name no unsettled blocker, and no peer may hold it; a draft short of any is refused naming
the row, and nothing is written. Those rows check that the record is complete, not who wrote
it: for a draft an agent wrote end to end, the two reviews are the only gate. The run's one
lane hands the draft to two fresh ruthless-reviewer agents in turn, one for design and
feasibility and one for record discipline, always on the host, and the loop records each
verdict from its return. A review that does not pass, a draft whose bytes changed, or a
checkout that changed since the start, hands the lane back with the draft unplanned.
Once both pass, the plan stage checks the substitute again and runs `intent plan` in this
checkout, as a person's plan does, and the run is complete: the spec's steps, the commit and
the build of the planned intent are separate acts. The run reserves the draft's two paths and
releases them when its lane ends. On an intent already planned the flag has nothing to plan
and the run builds it; on an issue it is refused. `abcd intent plan` stays the human's act.

Exit 2 on a refusal, exit 3 when a peer holds the intent or the run state is locked
(back off and take other work).

**Flags:**

```
      --auto-plan[=true|false]   plan a draft intent with no person present, after two plan reviews, on adr-2610310235000654's substitute for the sign-off
      --fix-rounds string        the fix rounds a lane of this run may take before its cap is judged, a whole number from 0 (bundled: 5); wins over every configured layer
      --pace string              this run's working window and pause, <work-minutes>/<pause-minutes> (e.g. 90/240); wins over every configured layer
      --release[=true|false]     push the tombstone over this copy's reservation on the key, changing nothing in the run's state
      --session string           the host session's id in the shared run state; a new run claims the intent for it
      --sub-agents string        this run's ceiling on lanes and validators alive at once, a whole number; wins over every configured layer
      --take-over[=true|false]   move your own live reservation on the key from another copy to this one; never another person's
```

**Example:**

```
abcd build itd-2609010000000001
```

#### `abcd build next`

Pick the readiest planned intent and start its run: Writes the run's state and the reason as the lane's first commit; refuses when nothing passes the checks.

**Usage:** `abcd build next [--session <id>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--max <n>] [--until-empty] [flags]`

Pick the readiest planned intent, write down why, and start its run.

The candidates are the planned intents that pass every check `abcd build <itd-N>` runs
(READY, its spec saying nothing against being built, no open question, no unanswered claim
section, not held, no unsettled blocker in its own or its spec's `blocked_by`, a step left
to build, no peer holding it), less one this checkout already has
a run in progress for. In a checkout with a remote named origin, an intent whose spec's
`## Footprint` names no packages is excluded too, at the check footprint, since its start
would be refused at the reservation. Each is scored from its record, three parts at equal
weight, each 0 to 100: criteria clarity (the share of its acceptance criteria in
Given-When-Then form), a test path (its spec's `## Footprint` names tests) and the expected
footprint (100 divided by the packages that section names). In a checkout without origin,
a part whose section is absent reads zero, and the reason says the spec carries no
footprint. The readiest is taken; the oldest among equals,
and the reason then says the tie was broken by age.

The pick starts the run `abcd build <itd-N>` would start for that intent, with the pick in
the run's state. The reason is one `pursued:` grounds entry opening `picked by run <run-id>
on <date>`: every candidate with its score, the rule, the runner-up and why it lost, and the
falsifier. The lane's worktree stage appends it to the intent in the lane's own worktree and
commits it there as the lane branch's first commit, record-only, before the brief; the
receipt verifier does not count that commit as the implementer's. That commit is made as
your own git makes one: the repository's hooks run, and a hook that refuses it refuses the
stage; it is signed where your git configuration signs every commit; and staging the entry
passes it through the repository's clean filter, as Git LFS needs. A commit still waiting
after ten minutes on a signing prompt or a hook is stopped and refuses the stage, naming
the deadline. The checkout you run this
in is never written but for the run state. `abcd intent ready` keeps reporting the person's
entry as the most recent conjecture.

One pick by default, and nothing picks again once it is delivered. --max <n> (above 1) or
--until-empty begins a series instead, kept in .abcd/.work.local/run/next.json: one move
per invocation, and while a series is in progress every `abcd build next` continues it. A
move reads what the series' last pick has come to. While its run is in progress it picks
nothing and names the run to drive with `abcd implement step`. Once the run is delivered
(complete) or its lane stops (handed back, or its run directory removed), it picks again
among the rest, less every intent the series has picked (excluded at the check `series`),
writing that pick's reason the same way, until --max picks are made or no candidate is
left; either ends the series, exit 0, naming why and each exclusion. The series picks only
inside the pace rule's window: once the window has elapsed it writes next_eligible_at (now
plus the pause) and picks nothing before then; with no pause the next window opens at once.
Every run the series starts runs on the pace flags it began with. --session, --pace,
--sub-agents and --fix-rounds are `abcd build`'s own. A lane handed back after its fix
rounds falsifies the pick: the run record (`abcd implement record`) carries the pick's
score table and says so, and the intent's entry is not edited.

No candidate for a first pick is refused, naming each excluded intent and the check that
excluded it, and nothing is written. Refused too, writing nothing: --max 0 or a negative
--max, --max with --until-empty, and, while a series is in progress, a count or pace other than
the one it began with, and, until it is restored or removed, a series state that cannot be
read, does not parse, or names a count, a pick, an outcome, pace flags or a pace the series
never writes; and a pick whose reason the grounds writer's gate refuses, a defect to report.
Exit 2 on a refusal, exit 3 when the chosen intent's run is already in progress or the run
state or the series is locked.

**Flags:**

```
      --fix-rounds string          the fix rounds a lane of the new run may take before its cap is judged; wins over every configured layer
      --max int                    how many picks to make, one at a time under the pace rule; above 1 begins a series (default one pick)
      --pace string                the new run's working window and pause, <work-minutes>/<pause-minutes>; wins over every configured layer
      --session string             the host session's id in the shared run state; the new run claims the picked intent for it
      --sub-agents string          the new run's ceiling on lanes and validators alive at once; wins over every configured layer
      --until-empty[=true|false]   pick one at a time under the pace rule until no candidate is left; begins a series
```

**Example:**

```
abcd build next
```

### `abcd capture`

File an issue from quoted text, or render the ledger's status bare: Writes one record, open or resolved; refuses a missing --remedy, a lone word or no checkout.

**Usage:** `abcd capture [text] [flags]`

File an issue from quoted text, or show the ledger bare.

Bare, abcd capture writes nothing: it counts the open issues, by severity, the resolved and
the wontfix, and the reading items nobody has answered, with a short warning for records the
reader refused or that are not committed. abcd capture list --open (or --major, …) lists the
rows, abcd capture list --skipped the refused records, and abcd capture --show reading the
reading items; --json carries every count, recent issue and outstanding item.

which ledger? half-formed observation, question, or nitpick -> `abcd capture "…" --remedy "…"`; a user-facing change you want to ship -> `abcd intent "…"`
a big, unproven idea? `abcd ideate` runs the optional admission gauntlet and records the verdict either way

**Flags:**

```
      --blocked-by string            comma-separated iss-N ids this issue is blocked by; each must exist in the ledger — blocked_by is documented in .abcd/work/issues/README.md under "Derived priority" and in commands/capture.md under "Link"
      --category string              issue category: bug | documentation | drift | inconsistency | tech-debt | security | ux | process | architectural-insight | future-work-seed | observation | lapse (default observation)
      --fixed string                 what fixed the finding in the change at hand: the record is written straight into resolved/ (needs --impact)
      --found-at string              optional repo-relative path, which must exist in this checkout, or a conceptual location in words
      --found-during string          session/command context (default manual-capture)
      --impact string                with --fixed, the product impact the resolved record carries: additive | breaking | fix | internal
      --lapsed-at string             RFC 3339 instant a discipline gave way (the lapse, not the write-up)
      --production-mode string       how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: the repo's declared mode, else hand-written)
      --remedy abcd capture remedy   the proposed fix, one line (required); abcd capture remedy rewrites it later
      --reported-in stringArray      the address of the outside report the issue came from, in origin's repository (a numbered issue, pull request or discussion); repeat for more; the release note acknowledges the reporter
      --severity string              severity: nitpick | minor | major | critical (default minor)
      --show string                  bare, list what the board counts: reading names each reading item nobody has answered, each held one and each tree not read
      --slug string                  override the slug derived from the text
      --source string                surfacing channel: plan-review | impl-review | manual-test | review-followup | agent-finding | agent-observation | user-observation | drift-detection | memory-curation | managed-repo | security-advisory (default user-observation)
```

**Example:**

```
abcd capture "the board drops its last row on an empty ledger" --remedy "render the row before the count"
```

#### `abcd capture admit`

Admit one widening proposal into its run's candidate set: Writes its accepted disposition and an adm-N record; refuses before a committed comparative run.

**Usage:** `abcd capture admit <rdi-N> --grounds "<why>" [flags]`

**Flags:**

```
      --grounds string   why the proposal is admitted (free text, held to the grounds floor; on a standing acceptance it must be that acceptance's ground)
```

**Example:**

```
abcd capture admit rdi-2609010000000001 --grounds "the widened configuration is one the next release has to serve"
```

#### `abcd capture defer`

Carry an open major or critical issue past one release cut: Writes deferred_after and deferral_reason; refuses a minor or nitpick issue, or an empty reason.

**Usage:** `abcd capture defer <iss-N> --after <vX.Y.Z> --reason <text> [flags]`

**Flags:**

```
      --after string    the current anchor: the newest vX.Y.Z release tag, which the cut measures from (required)
      --reason string   why the finding is carried past this cut rather than fixed (required)
```

**Example:**

```
abcd capture defer iss-2609010000000001 --after v0.1.0 --reason "the fix needs the parser rewrite that lands next cycle"
```

#### `abcd capture disposition`

Answer one reading item with a disposition record: Writes the record keyed to the item; refuses a second answer without --supersedes.

**Usage:** `abcd capture disposition <rdi-N> --state <accepted|rejected|declined|held> (--grounds <text>, or --exit-condition <text> when held) [--supersedes <dsp-N>] [--recurs <rdi-N,...>] [flags]`

**Flags:**

```
      --exit-condition string        what would end a held disposition (required on held; a hold exits only through a superseding disposition that cites it)
      --grounds string               disposition_grounds: why this answer (free text; required on every state except held)
      --hold-frame-location string   RESERVED (dormant): the frame element a hold sits at; a populated value is refused until activation is ruled
      --hold-moscow string           RESERVED (dormant): must | should | could | wont; a populated value is refused until activation is ruled
      --recurs string                comma-separated prior rdi-ids this item recurs from — the researcher's confirmed recognition; the ingest's duplicates/refines link is only a proposal
      --state string                 the answer: accepted | rejected | declined | held (availability varies by the item's position)
      --supersedes string            the standing dsp-N this answer replaces; required once an item already carries one
```

**Example:**

```
abcd capture disposition rdi-2609010000000001 --state accepted --grounds "pursued: the tension is real and the next reading will show it again"
```

#### `abcd capture link`

Add or remove blocked_by edges on an issue: Writes the issue's blocked_by list; refuses an id the ledger does not hold.

**Usage:** `abcd capture link <iss-N> [--blocked-by <iss-M,...>] [--unblock <iss-M,...>] [flags]`

**Flags:**

```
      --blocked-by string   append: comma-separated iss-N ids this issue is blocked by; each must exist in the ledger — blocked_by is documented in .abcd/work/issues/README.md under "Derived priority" and in commands/capture.md under "Link"
      --unblock string      remove: comma-separated iss-N ids to drop from blocked_by; each must currently be in the list. With --blocked-by in the same call the removals are applied first, then the additions
```

**Example:**

```
abcd capture link iss-2609010000000001 --blocked-by iss-2609010000000002
```

#### `abcd capture list`

List the issues in one status folder or all three: Writes nothing; refuses when no status flag is given.

**Usage:** `abcd capture list (--open | --resolved | --wontfix | --all | --skipped) [--critical] [--major] [--minor] [--nitpick] [flags]`

**Flags:**

```
      --all[=true|false]        issues across all three states, one row each
      --critical[=true|false]   list the critical issues, one row each (alone: the open ones); combines with the other severities and a state
      --major[=true|false]      list the major issues, one row each (alone: the open ones); combines with the other severities and a state
      --minor[=true|false]      list the minor issues, one row each (alone: the open ones); combines with the other severities and a state
      --nitpick[=true|false]    list the nitpick issues, one row each (alone: the open ones); combines with the other severities and a state
      --open[=true|false]       issues currently in open/, one row each
      --resolved[=true|false]   issues currently in resolved/, one row each
      --skipped[=true|false]    the records the reader refused, each with its path, the layer that refused it and the error
      --wontfix[=true|false]    issues currently in wontfix/, one row each
```

**Example:**

```
abcd capture list --open
```

#### `abcd capture mentions`

List open issues that default-branch history names with no resolution behind them: Writes nothing; refuses outside a git checkout.

**Usage:** `abcd capture mentions [--ref <branch>] [--code | --record] [flags]`

**Flags:**

```
      --code[=true|false]     list the issues a commit named while changing something outside the ledger, one row each
      --record[=true|false]   list the issues named only by commits that touched the record, one row each
      --ref string            history to walk (default: the repository's default branch)
```

**Example:**

```
abcd capture mentions
```

#### `abcd capture migrate`

Rewrite retired promote back-links as related_intents and related_issues: Writes the records only with --apply, after its report; refuses outside a checkout.

**Usage:** `abcd capture migrate [--apply] [flags]`

**Flags:**

```
      --apply[=true|false]   write the rewritten records (default: report only, the dry run --apply needs from within the last 30 minutes)
```

**Example:**

```
abcd capture migrate
```

#### `abcd capture owed`

List, put or settle the findings owed a capture: Writes only the findings list under ~/.abcd.noindex/; refuses an act the entry's kind does not take.

**Usage:** `abcd capture owed [<handle>...] [--captured <iss-N> | --settled <record> | --refuted <test> | --own <run> | --not-a-finding <reason> | --private] | owed --untested|--doubt|--handed-up|--private - | owed --settled [flags]`

**Flags:**

```
      --captured string           settle the handles by the issue that captures them, fixed or not
      --doubt[=true|false]        put one finding in doubt on which side of the line it falls, read from standard input (-); cleared only by a record
      --handed-up[=true|false]    put one confirmed finding handed up by an agent that may not write, read from standard input (-)
      --not-a-finding string      settle lines the words put on the list, with one line of reason, kept when typed in the checkout the entry was put from
      --own string                settle failing checks as the change's own, naming the run on the base
      --private[=true|false]      with -, put one finding kept on the private list, read from standard input; beside handles, move them there
      --refuted string            settle the handles as refuted, naming the test that did it
      --settled string[="list"]   bare, list the last fifty settled entries; beside handles, settle them by a record (an open issue, a wontfix, an ADR or a decision)
      --untested[=true|false]     put one finding not yet tested, its line read from standard input (-)
```

**Example:**

```
abcd capture owed
```

#### `abcd capture promote`

Graduate an issue or an accepted reading item into an intent draft: Writes the draft and both back-links; refuses a promoted issue or an unaccepted item.

**Usage:** `abcd capture promote <iss-N> [--grounds "<token>: <text>"] | promote <rdi-N> [flags]`

**Flags:**

```
      --grounds string           optional; recorded when given — the conjecture being acted on, not the route taken: "<pursued|deferred|declined>: <what is expected, and what would show it wrong>"
      --intent string            link mode: link this existing itd-N instead of minting a draft (writes both halves of the join)
      --production-mode string   how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: the repo's declared mode, else hand-written)
```

**Example:**

```
abcd capture promote iss-2609010000000001
```

#### `abcd capture reframe`

Record a reframe a reading occasioned: Writes one rfm-N fingerprinting the frame before and after; refuses an uncommitted occasion or frame edit without --open.

**Usage:** `abcd capture reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds "<why>" [--open] | --complete <rfm-N> [flags]`

**Flags:**

```
      --complete string        the open reframe record (rfm-N) to finish once the rewrite is committed
      --grounds string         why the frame moved (free text, held to the grounds floor)
      --occasioned-by string   the record that occasioned the reframe: a reading item (rdi-N), a disposition (dsp-N) or a surprise (srp-N)
      --open[=true|false]      record the first half before the rewrite is committed; complete it after with --complete
```

**Example:**

```
abcd capture reframe --occasioned-by rdi-2609010000000001 --grounds "the reading showed the construal assumed a single operator" --open
```

#### `abcd capture remedy`

Write or replace the fix an open issue proposes: Writes the issue's remedy; refuses an empty text, the automatic filers' value or an issue that is not open.

**Usage:** `abcd capture remedy <iss-N> <text>`

**Example:**

```
abcd capture remedy iss-2609010000000001 "make the map before the first write"
```

#### `abcd capture reported`

Add an outside report's address to an open issue: Writes the issue's reported_in; refuses an address outside origin's repository or an issue that is not open.

**Usage:** `abcd capture reported <iss-N> <address>`

**Example:**

```
abcd capture reported iss-2609010000000001 https://github.com/owner/repo/issues/12
```

#### `abcd capture resolve`

Move an open issue to resolved/, naming what fixed it: Writes the moved record; refuses with no --impact or fresh dry run, or an id this ledger lacks.

**Usage:** `abcd capture resolve <iss-N> <note> --impact <additive|breaking|fix|internal> [--grounds "<token>: <text>"] [--intent itd-N] [--spec spc-N] [--commit sha] [--shipped-in vX.Y.Z] [--dry-run] [flags]`

**Flags:**

```
      --commit string            resolved_by provenance: the fixing commit sha (7-64 hex chars, a commit HEAD reaches)
      --dry-run[=true|false]     say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last 30 minutes
      --grounds string           optional; recorded when given — the conjecture being acted on, not the route taken: "<pursued|deferred|declined>: <what is expected, and what would show it wrong>"
      --impact string            product impact: additive | breaking | fix | internal (required)
      --intent string            resolved_by provenance: the itd-N that fixed it (must exist)
      --production-mode string   restamp how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: leave the record's existing stamp alone; refused on a record that predates disclosure)
      --shipped-in string        MIGRATION USE: the release that already carried this work (vX.Y.Z), leaving the record out of the current cut; unnecessary in a repo abcd managed from the start
      --spec string              resolved_by provenance: the spc-N that fixed it (must exist)
```

**Example:**

```
abcd capture resolve iss-2609010000000001 "fixed by the parser change" --impact fix --dry-run
```

#### `abcd capture surprise`

Record one surprise a reading item, admission or disposition occasioned: Writes one srp-N record; refuses an unresolved occasion or a text below the floor.

**Usage:** `abcd capture surprise --occasioned-by <rdi-N|adm-N|dsp-N> "<what was unexpected>" [flags]`

**Flags:**

```
      --occasioned-by string   the record that occasioned it: a reading item (rdi-N), an admission (adm-N) or a disposition (dsp-N)
```

**Example:**

```
abcd capture surprise --occasioned-by rdi-2609010000000001 "the proposal nobody expected ranked first"
```

#### `abcd capture wontfix`

Move an open issue to wontfix/ with the reason it is not acted on: Writes the moved record; refuses with no fresh dry run, or an id this ledger lacks.

**Usage:** `abcd capture wontfix <iss-N> <reason> [--grounds "declined: <text>"] [--duplicates <iss-N|itd-N,...>] [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]     say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last 30 minutes
      --duplicates string        comma-separated iss-N or itd-N ids this issue duplicates, written to its typed duplicates link; each must exist, and a link the record already carries is kept
      --grounds string           override the recorded grounds text (the token stays declined — a wontfix IS that non-action)
      --production-mode string   restamp how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: leave the record's existing stamp alone; refused on a record that predates disclosure)
```

**Example:**

```
abcd capture wontfix iss-2609010000000001 "the behaviour is the documented one" --dry-run
```

### `abcd checklist`

Count this working copy's checklist items by state, rows with --list: Writes nothing; refuses outside a git checkout.

**Usage:** `abcd checklist [flags]`

The working copy's checklist: what the session is working on, what it waits on
and what it has promised, kept in .abcd/.work.local/checklist.live.json so it
survives compaction and crashes. One list per working copy. An earlier abcd
knows the list as checklist.json beside it, where a folder keeps it from
writing over the list; a list such a release wrote there is read too.

Bare `abcd checklist` counts the items by state and names the few whose next
look has passed or that have been working longest; --list lists every item
by id and state, --state <state> the ids in one state, and `show <id>`
every field of one. None of them writes anything.
The reader validates and scans the file; one that fails is passed over for the
last copy a checked write produced, and the first line says why. `add`, `set`
and the bare list are the session's verbs; edit the file by hand and the reader
refuses what it cannot vouch for.

The branch tips its drops record are kept beside the list, in
checklist.dropped-heads.json, which is held to the same checks.

Every write validates the whole checklist against its schema and scans every
field for secrets. A refusal names the field and the rule or the pattern kind,
never the value, exits 2 and writes nothing. updated_by is the host's session
id where the host exports one, otherwise the name the away record would give
the writer. No verb makes a network request.

**Flags:**

```
      --list[=true|false]   list every item by id and state, one row each; writes nothing
      --state string        list only the items in one state: working | waiting | done | dropped
```

**Example:**

```
abcd checklist
```

#### `abcd checklist add`

Add an item under a new stable id: Writes the list, its last-good copy and checklist.dropped-heads.json; refuses a schema violation or a secret.

**Usage:** `abcd checklist add "<title>" [flags]`

Add one item under a new id: a short slug of the title, with -2, -3 and so on
when the slug is taken. The id never changes after; `set` and `show` take it.

The item is working, or waiting when --waits-on names what it waits on: a record
id, pr:<number>, person:<role> or slot:<kind>. --next-look is when to look again,
an RFC 3339 timestamp. --promise is "<trigger> => <act>", split at the first =>.
--owner-ref names the work the item is about, once per reference: a record id, pr:<number> or branch:<name>;
a repeat is kept once. The title is one line of at most 200 characters.

**Flags:**

```
      --next-look string        when to look at the item again, an RFC 3339 timestamp
      --owner-ref stringArray   the work the item is about, repeatable: a record id, pr:<number> or branch:<name>
      --promise string          a trigger and the act it promises, as "<trigger> => <act>"
      --waits-on string         what the item waits on: a record id, pr:<number>, person:<role> or slot:<kind>
```

**Example:**

```
abcd checklist add "Regenerate the CLI reference"
```

#### `abcd checklist render`

Print the checklist as one block of text, open items first: Writes nothing; refuses outside a git checkout.

**Usage:** `abcd checklist render`

Print the checklist as the text a session's context is given: the open items
first, then the done and dropped ones, each on one line. A checklist that fails
the reader's checks is passed over for the last good copy, with one line saying
why. Writes nothing.

**Example:**

```
abcd checklist render
```

#### `abcd checklist set`

Change an item's state or owner refs by its id: Writes the list, its last-good copy and checklist.dropped-heads.json; refuses an unknown id, state or ref.

**Usage:** `abcd checklist set <id> [--state <state>] [--owner-ref <ref>]... [--clear-owner-refs] [flags]`

Change one item, by the id `add` minted, which stays the same. --state sets its
state: working, waiting, done, dropped. --owner-ref adds a reference to the work the
item is about, once per reference (a record id, pr:<number> or branch:<name>), after the
ones it holds, a repeat kept once. --clear-owner-refs empties the list first, so
with --owner-ref it replaces the list. What no flag names is left as it was, and
at least one of the three is required. An unknown id, state or reference is
refused (exit 2).

--state dropped records the tip of each branch:<name> the item names
(dropped_heads), beside the list and never in it: the stop check leaves a
dropped branch out of the owed work only while its tip is still that one.
Changing a dropped item's references leaves the tip of a branch it still
names as it is. Removing a branch and naming it again in a later change
makes abcd note where it points by then.

**Flags:**

```
      --clear-owner-refs[=true|false]   empty the item's references before any --owner-ref is added
      --owner-ref stringArray           add a reference to the work the item is about, repeatable: a record id, pr:<number> or branch:<name>
      --state string                    the item's new state: working | waiting | done | dropped
```

**Example:**

```
abcd checklist set regenerate-the-cli-reference --state done
```

#### `abcd checklist show`

Show one checklist item, every field, by its id: Writes nothing; refuses an id the checklist does not hold.

**Usage:** `abcd checklist show <id>`

Show one item, every field, by the id `add` minted. Bare `abcd checklist`
lists them all. Writes nothing.

**Example:**

```
abcd checklist show regenerate-the-cli-reference
```

### `abcd completion`

Generate the autocompletion script for the specified shell

**Usage:** `abcd completion`

Generate the autocompletion script for abcd for the specified shell.
See each sub-command's help for details on how to use the generated script.

#### `abcd completion bash`

Generate the autocompletion script for bash

**Usage:** `abcd completion bash`

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(abcd completion bash)

To load completions for every new session, execute once:

#### Linux:

	abcd completion bash > /etc/bash_completion.d/abcd

#### macOS:

	abcd completion bash > $(brew --prefix)/etc/bash_completion.d/abcd

You will need to start a new shell for this setup to take effect.

**Flags:**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

#### `abcd completion fish`

Generate the autocompletion script for fish

**Usage:** `abcd completion fish [flags]`

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	abcd completion fish | source

To load completions for every new session, execute once:

	abcd completion fish > ~/.config/fish/completions/abcd.fish

You will need to start a new shell for this setup to take effect.

**Flags:**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

#### `abcd completion powershell`

Generate the autocompletion script for powershell

**Usage:** `abcd completion powershell [flags]`

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	abcd completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

**Flags:**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

#### `abcd completion zsh`

Generate the autocompletion script for zsh

**Usage:** `abcd completion zsh [flags]`

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(abcd completion zsh)

To load completions for every new session, execute once:

#### Linux:

	abcd completion zsh > "${fpath[1]}/_abcd"

#### macOS:

	abcd completion zsh > $(brew --prefix)/share/zsh/site-functions/_abcd

You will need to start a new shell for this setup to take effect.

**Flags:**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

### `abcd dashboard`

Report whether the dashboard runs, where, and the devices that opened it: Writes nothing; refuses any argument.

**Usage:** `abcd dashboard [flags]`

Start, stop and report the product thinker's dashboard: one server on this
computer, listening only on this computer's own Tailscale addresses, over plain
HTTP with no certificate, never through Serve or Funnel. Every connection is let
in only when Tailscale's own lookup of its address names a device of a person,
never from a header; any device on the Tailscale network can open it but a
tagged machine and this computer itself, which start checks once and then
refuses, so the dashboard is opened from another device. Until the product
thinker decides, a device shared in from another account and a request
another device's Serve or Funnel relays are refused too.

Bare `abcd dashboard` is `abcd dashboard status`. The server runs until `abcd
dashboard stop`, and never starts by itself. Its run file and the devices that
opened it live in `~/.abcd.noindex/dashboard/`.

Exit 2 on a refusal, with nothing started or stopped.

**Flags:**

```
      --list[=true|false]   list the addresses it listens on and one row per device that opened it in this run; --json carries the same either way
```

**Example:**

```
abcd dashboard
```

#### `abcd dashboard start`

Start the dashboard on this computer's own Tailscale addresses: Writes its run file under ~/.abcd.noindex/; refuses when Tailscale is not running.

**Usage:** `abcd dashboard start [flags]`

Start the dashboard on this computer's own Tailscale addresses and print one
line saying where to open it and who can. It refuses outside a checkout abcd
manages, when a dashboard already runs on this computer, when Tailscale is not
running, and when the port is one Tailscale's own Serve or Funnel configuration
uses. It returns once a fetch of its own address through Tailscale answers. An
address the fetch cannot connect to at all is dropped: its listener is closed,
and named with why in the line; if no address answers, or one that connects
does not, the server is stopped and the failure named.

**Flags:**

```
      --port int   the port to listen on, on each of this computer's Tailscale addresses (default 8080)
```

**Example:**

```
abcd dashboard start
```

#### `abcd dashboard status`

Report whether the dashboard runs, where, and the devices that opened it: Writes nothing; refuses any argument.

**Usage:** `abcd dashboard status [flags]`

Report whether the dashboard runs, where, since when, and how many devices
opened it in this run. --list names each device by its Tailscale device name
and person, and the addresses it listens on, marking
each the server checked as this computer's owner's: a person whose stable
Tailscale user id is this computer's own user's, never judged by a login name.
Writes nothing, and asks Tailscale nothing.

**Flags:**

```
      --list[=true|false]   list the addresses it listens on and one row per device that opened it in this run; --json carries the same either way
```

**Example:**

```
abcd dashboard status
```

#### `abcd dashboard stop`

Stop the dashboard after checking its process is the one start launched: Writes the run file's removal; refuses when another start or stop holds the lock.

**Usage:** `abcd dashboard stop`

Stop the dashboard this computer runs. It signals only the process start
launched, checked by its process id, start time and executable just before the
signal, waits until its addresses answer nothing, and removes the run file. A
run file naming a process that is gone or is another program is removed with
nothing signalled. It never stops anything by name.

**Example:**

```
abcd dashboard stop
```

### `abcd decide`

Record a decision, list them bare, or mint an ADR with --adr: Writes one decision record or one proposed ADR; refuses a text with nothing slug-able.

**Usage:** `abcd decide ["<text>" [--door <door>] [--risk <risk>] [--reverse "<steps>"] [--file <path>]... [--rule-text <path>]... [--rule-issue <iss-N>] [--no-rule-text] | --adr "<title>" | --list [--all] | --reviewed <dcn-id> [--keep]] [flags]`

Record a decision, list the decisions recorded, or mint an architecture decision record.

abcd decide "<text>" records a decision: one new file, .abcd/work/decisions/dcn-<id>-<slug>.md,
whose id is minted through the shared record-id seam and whose body is `<date> — <text>`.
Nothing is appended anywhere, so two branches that each record a decision merge with nothing
to reconcile. It needs the shared tier .abcd/work/, which `abcd ahoy install` lays.

abcd decide with no operand counts the decisions recorded, read from the folder each time, by
period (this week, this month, last month, earlier), counts the ADRs, and shows the newest
decision. abcd decide --list counts the decisions and lists the newest 20, one row each: the id,
then the decision cut to the width; --all lists every one. Where a frozen .abcd/work/DECISIONS.md
also exists, the list ends by naming it as earlier history it does not list. None writes
anything, and --json is the same listing, every decision, with or without --list or --all.

abcd decide --adr "<title>" mints an architecture decision record: its id is
`adr-<yymmddHHMMSS><rrrr>` and the store's skeleton lands under
.abcd/development/decisions/adrs/, with the filename ordered by the stamp, so two branches
deciding on the same day cannot allocate the same number. The hand-numbered records
0001-0058 keep their ids and their filenames. The ADR is EMPTY: the verb owns the id, the
date, the filename and the four sections, and states nothing; it lands `proposed` until
`abcd decide accept <adr-id>` accepts it.

A recording may also keep the decision's door (--door one-way|two-way: whether it can be
undone), its risk (--risk high|low), the steps that reverse it (--reverse) and the files it
touched (--file, repeatable, each a path relative to the repository's root). One recorded
inside a run in progress is stamped with the run, its intent and the agent; one recorded
while facilitator.mode is auto is marked as taken on auto, and on auto a one-way door is
held for the technical facilitator rather than acted on.

Where the repository arms record-lint's ruling_texts rule, a recording also says which texts on
who approves or does an act the decision changes: --rule-text <path> for each (repeatable), or
--no-rule-text for none. A named text this branch leaves as it was, or one git cannot say it
edits, needs --rule-issue <iss-N>, the open issue that lists it and will reword it. A decision
held for the facilitator changes no text: it names the issue, and is refused while this branch
changes a named text or git cannot say that it leaves one as it was. Elsewhere the three flags
may be given.

abcd decide --reviewed <dcn-id> marks a decision reviewed. It is a person's act, typed at a
terminal: it refuses while the away record holds or cannot be read, inside a run, an agent
abcd launched or an agent host's session, and when standard input or output is not a
terminal; it shows the decision's line and writes the mark only once its id is typed back.
No flag answers for the person. Lines record-lint reports as not the mark are written over.
The mark records the fixed words the person, the instant and the
verdict, accepted. With --keep the answer is keep instead, behind the same checks and the
same typed id: the verdict is kept, the decision is withdrawn and the earlier rule it would
have changed stands. An intent or open spec still citing it is named as needing rework, and
abcd intent ready and the build refuse it until each mention is reworked or written
`<dcn-id> (kept)`.

**Flags:**

```
      --adr[=true|false]            mint an architecture decision record from the operand as its title, instead of recording a decision
      --all[=true|false]            with --list, or alone, list every decision, newest first, one row each; writes nothing
      --door string                 whether the decision can be undone: one-way | two-way; on auto a one-way door is held for the technical facilitator
      --file stringArray            a file the decision touched, a path relative to the repository's root (repeatable)
      --keep[=true|false]           with --reviewed, answer keep: the decision is withdrawn and the earlier rule stands; plans citing it owe rework
      --list[=true|false]           count the decisions and list the newest 20, one row each; writes nothing
      --no-rule-text[=true|false]   the decision changes no text on who approves or does an act
      --reverse string              the steps that reverse the decision, in one line
      --reviewed string             mark the decision this id names reviewed: a person's act, typed at a terminal, never an agent's
      --risk string                 the decision's risk: high | low
      --rule-issue string           the open issue that rewords the named rule texts, where this branch is not shown to edit one
      --rule-text stringArray       a text on who approves or does an act that the decision changes, a path relative to the repository's root (repeatable)
```

**Example:**

```
abcd decide "Decisions are one flat file each" --no-rule-text
```

#### `abcd decide accept`

Accept a proposed ADR, stamping who accepted it and when: Writes its status and the stamp; refuses a record that is not proposed.

**Usage:** `abcd decide accept <adr-id>`

Accept a proposed architecture decision record: set `status: accepted` and stamp
`accepted_by` (the fixed words the person, never a git name or login) and `accepted_at` (the instant, UTC)
beneath it. Both id vintages resolve: adr-<yymmddHHMMSS><rrrr> and the hand-numbered adr-N.

Only a proposed record is accepted. A record that is already accepted, superseded or
deprecated is refused, so the stamp that says who accepted a decision is never
overwritten. Every byte of the record other than those three lines is left as it was.
An agent may run it; the commit's Assisted-by trailer discloses that it did.

**Example:**

```
abcd decide accept adr-2609010000000001
```

### `abcd disembark`

Pack a repository into a lifeboat, probing and planning first: Writes nothing in the source, only inside the lifeboat; refuses an unknown sub-verb.

**Usage:** `abcd disembark`

**Example:**

```
abcd disembark
```

#### `abcd disembark coverage`

Aggregate saved probe reports into the section-by-repository coverage table: Writes nothing; refuses a file that is not a probe report.

**Usage:** `abcd disembark coverage <report.json>...`

**Example:**

```
abcd disembark coverage probe-report.json
```

#### `abcd disembark graveyard`

Validate host-produced lesson JSON against a packed lifeboat: Writes the lessons that cite their evidence; refuses without --lessons-json.

**Usage:** `abcd disembark graveyard <lifeboat-dir> --lessons-json <file|-> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --lessons-json string    path to the host-produced lesson JSON (or - for stdin)
      --route stringArray      route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd disembark graveyard ../lifeboat --lessons-json lessons.json
```

#### `abcd disembark pack`

Pack a lifeboat from a repository into a destination directory: Writes the destination only; refuses to remove later work unasked, or with no secret scanner.

**Usage:** `abcd disembark pack <repo> <dest> [--replace] [flags]`

**Flags:**

```
      --include-ignored[=true|false]   also read files git ignores (widens the scan; the report says so)
      --replace[=true|false]           pack over a lifeboat holding later work or files of your own, removing them; the report names each
```

**Example:**

```
abcd disembark pack . ../lifeboat
```

#### `abcd disembark plan`

Show the file set a pack would write: Writes nothing; refuses a repository path that is not a directory.

**Usage:** `abcd disembark plan [repo] [flags]`

**Flags:**

```
      --include-ignored[=true|false]   also read files git ignores (widens the scan; the report says so)
```

**Example:**

```
abcd disembark plan .
```

#### `abcd disembark press-release`

Compose a lifeboat's press release, or validate the host's: Writes the press-release files in the lifeboat; refuses a host draft citing nothing resolvable.

**Usage:** `abcd disembark press-release <lifeboat-dir> [--press-release-json <file|->] [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]        check the input and report what would be written; write nothing
      --press-release-json string   path to host-produced press-release JSON (or - for stdin); absent runs deterministic mode
      --route stringArray           route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd disembark press-release ../lifeboat
```

#### `abcd disembark principles`

Distil a lifeboat's principles from its ADRs, or validate the host's: Writes the principles files in the lifeboat; refuses a directory that is not a lifeboat.

**Usage:** `abcd disembark principles <lifeboat-dir> [--principles-json <file|->] [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]     check the input and report what would be written; write nothing
      --principles-json string   path to host-produced principle JSON (or - for stdin); absent runs deterministic mode
      --route stringArray        route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd disembark principles ../lifeboat
```

#### `abcd disembark probe`

Report which brief sections a lifeboat could ground from a repository: Writes nothing; refuses a repository path that is not a directory.

**Usage:** `abcd disembark probe [repo] [--list] [flags]`

Probe a repository for what a lifeboat would carry: how many brief sections its
git history, conventions and abcd record ground, leave partial or leave blank. The
text counts the sections and the commits, says where they were read from, and names
the plan as the command to run next; --list prints every section with its status,
tier, confidence and evidence. --json is the coverage report, whichever is asked.

**Flags:**

```
      --include-ignored[=true|false]   also read files git ignores (widens the scan; the report says so)
      --list[=true|false]              print every section with its status, tier, confidence and evidence
```

**Example:**

```
abcd disembark probe .
```

#### `abcd disembark review`

Review a packed lifeboat against its source repository, or validate the host's verdict: Writes the review in the lifeboat; refuses an unregistered verdict.

**Usage:** `abcd disembark review <lifeboat-dir> <source-repo> [--review-json <file|->] [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --review-json string     path to the host-produced review verdict JSON (or - for stdin); absent runs deterministic mode
      --route stringArray      route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd disembark review ../lifeboat .
```

### `abcd docs`

Keep the citation baseline `abcd lint docs` enforces, and judge the brief against the binary: Writes nothing bare; refuses an unknown sub-verb.

**Usage:** `abcd docs`

**Example:**

```
abcd docs
```

#### `abcd docs cite`

Keep the citation baseline the docs lint enforces offline: Writes nothing bare, and only that baseline; refuses an unknown sub-verb.

**Usage:** `abcd docs cite`

**Example:**

```
abcd docs cite
```

##### `abcd docs cite confirm`

Record that a person verified a cited URL the fetcher could not read: Writes a dated manual entry in the baseline; refuses a URL the docs do not cite.

**Usage:** `abcd docs cite confirm [url...] [flags]`

Record that a human verified a cited URL the fetcher could not read.

Name the URLs directly, or pass --receipt with a receipt file. Both write the same dated manual entry: the baseline records THAT a human confirmed the citation and WHEN, never how. Only URLs the documentation actually cites can be confirmed.

**Flags:**

```
      --config string    path to docs-lint.json (default: <root>/.abcd/docs-lint.json)
      --receipt string   path to a JSON receipt listing the confirmed citations: schema_version 1 and a confirmed list, each entry a url with an optional final_url and verified_on (YYYY-MM-DD)
      --root string      repo root (default: current working directory)
```

**Example:**

```
abcd docs cite confirm https://example.com/article.html
```

##### `abcd docs cite refresh`

Fetch every cited URL once, the one documentation verb that reaches the network: Writes the citation baseline; refuses an unreadable docs-lint configuration.

**Usage:** `abcd docs cite refresh [flags]`

Fetch every cited URL once and rewrite the committed citation baseline.

This is the only abcd verb that reaches the network on behalf of documentation. Each URL gets exactly one bounded attempt; a failure is recorded as an outcome, never retried. Sources that refuse automated fetchers are printed as a manual checklist for `abcd docs cite confirm` rather than recorded as broken.

**Flags:**

```
      --config string   path to docs-lint.json (default: <root>/.abcd/docs-lint.json)
      --root string     repo root (default: current working directory)
```

**Example:**

```
abcd docs cite refresh
```

#### `abcd docs fidelity`

Judge the brief against every shipped surface and the saved docs review: Writes drafted edits only with --apply; refuses a surface no chapter names.

**Usage:** `abcd docs fidelity [flags]`

**Flags:**

```
      --apply[=true|false]        write the reviewer's drafted corrections into the brief and flag each for review
      --autonomous[=true|false]   an unattended run: apply the drafted corrections, list every applied edit, and hand the routine the reviewer's request; the refusals stay
      --intent strings            the intent(s) whose delivery is judged, named in every finding (repeatable)
      --report[=true|false]       the per-task pass: state every finding, refuse nothing, exit 0
```

**Example:**

```
abcd docs fidelity
```

##### `abcd docs fidelity record`

Save a docs review's verdict as the receipt for HEAD: Writes the receipt in the local tier; refuses a verdict naming no judge.

**Usage:** `abcd docs fidelity record --verdict-json <file|-> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --verdict-json string    the reviewer's verdict JSON (a file, or - for stdin)
```

**Example:**

```
abcd docs fidelity record --verdict-json verdict.json
```

### `abcd drain`

Fix the issues needing no decision, one lane at a time, and hand the rest back: Writes its state and a hand-back line; refuses without the rule's record.

**Usage:** `abcd drain [--drive [--yes] [--until <date>] [--profile <name>] [--no-self-update]] [--dry-run] [--list | --show <kind>] [--full] [--max <n>] [--in-work <n>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--judgement <file>] [--take-over] [--skip <iss-N|path> --reason <why>] [--unskip <iss-N|path>] [flags]`

Work the open issue ledger unattended: fix the issues that need no decision, and
hand the rest back by kind. Which issues need no decision is this repository's own
recorded decision: an accepted decision record whose frontmatter carries the four
fields drain_categories, drain_severities, drain_security and drain_remedy. The
rule reads the issue's fields, and beyond them only the release tags and, for a
consistency finding, the intent store: nothing open in blocked_by; no intent in
related_intents; a category the rule takes; a severity it takes; and a remedy:
field. abcd's strict baseline takes tech-debt, documentation, inconsistency, drift,
bug and ux at nitpick or minor, and hands every security issue to a person. A
repository's record may loosen those floors (major, critical, security), and every
floor it loosens is named. Four hand-backs hold whatever the record says. An issue
whose related_intents names an intent is handed back as promoted, naming the
intents: it goes through its intent (`abcd build <itd-N>`, or `abcd intent audit
<itd-N>` for an audit's owed check), and a person's own `abcd build <iss-N>` still
takes it where no other rule would hand it back; a record the consistency pass files
is the exception, since the intents
it names are the two it found contradicting: once a person has written its remedy,
it is judged by its other fields as if it named no intent, and an intent it was
promoted into still owns it. An issue carrying the decision_needed: marker a drain's
trust-rule hand-back wrote, whose remedy opens "Waits on", or whose deferral past
the current release tag is live, or names a release tag this checkout lacks, is
handed back too. Every other open issue is handed back, listed as ineligible or
unreadable, or skipped naming its blocker, by the rule that excluded it.

In a checkout with a remote named origin, the ledger is read from origin's default
branch, never from the checkout, which may be behind it: each move fetches the
reservations and that branch first, under the drain's lock and before any judgement
or reservation, and plans from what it fetched. A move that cannot read origin (the
fetch fails, the default branch cannot be read, or none can be named: no origin/HEAD
and no origin/main, master, trunk or develop) plans
nothing: it records the failure in the drain's state and waits as for an outage,
looking again after one minute, five, ten, then hourly, and exits 0 saying when.
While it waits a move takes no answer given, saying to give it again, finishes no
merged lane and renews no reservation, and one before the next look fetches nothing.
A probe that fails eight hours into the hourly stage gives up, as the outage gate
does: the drain ends (stopped "origin"), and the next abcd drain begins a new
drain, waiting again if origin still cannot be read.

--dry-run counts the open issues a drain can fix and those it cannot, with each
one's share, the second broken into one row per command that clears a kind, largest
first (notes and ideas, planned, serious, waiting on a ruling, needing a decision,
not ready yet, deferred, unreadable; under facilitator.mode auto a serious issue is
built as a planned one is, so the two share a row), a short warning for each thing
that makes the count doubtful, and the command to run next. --list is its detail:
every open issue's disposition, the eligible ones first in the
order a drain takes them (by category, then severity, then the issues naming a
file before the rest, then each account's own order on origin, drawn from the
holder git's identity names, when it names one, and the copy's key), and
writes nothing; on a copy with no key yet it takes each group oldest first and
says the copy's own order is drawn at its first move. --show <kind> lists the open
issues of one kind (can-fix or a row's kind). None of the three fetches anything: it plans from origin's default branch as
last fetched, and says how old that view is, how many commits the checkout is
behind it, and which issues open in the checkout it has already finished; when that
branch cannot be read, it plans from the checkout's own ledger and says why. The host
judgement over each eligible remedy does not run; it can only ever hand an issue
back. Under drain.bundle_max above 1 (1 by default; 1 to 10, set in ~/.abcd.noindex/config.json,
which a repository's .abcd/config.json may lower and never raise), it shows under each issue that would lead the members of its
category and directory its next lane would take, which the judgements, the
reservations and reservation.max_live may make fewer.

--drive makes the moves itself, from a plain terminal with no host session: it refuses
before anything is reserved when the claude runner is not enabled or admitted, when
it has no profile directory under ~/.abcd.noindex/profiles/ to run on, logged in, when a
wall does not hold or no git identity resolves, when a credential variable the harness would bill through is set
(a drive runs on a subscription alone, for now), when the judge is routed
to opencode, when a role is pinned to the host, when a reviewer's model in the review set is
one no route on this machine can launch (naming the role, the model and what to set), and when it is started from inside an
agent's own session. Its start is a short tree under the command and the abcd that runs, each row cut to the
window, and whole in one narrower than 50 columns, which wraps them: the lanes (no cap unless --max names one) with an estimate of the agent
runs (a lane's, with no cap), when it ends, what it runs on, the review and that usage
credits may be billed, then the question: a line of keys where keys are read (y starts, ESC or n cancels),
and a typed y elsewhere. ? there shows the full plan, wrapped at word breaks to the
window, with the drain it finds, when that began and last moved, the runner and the
route, and the models and efforts the review runs, and asks again; --yes is the
scripted answer, shows the tree and asks nothing, and with no terminal nothing
else answers. A profile is a separate login and
settings on this one account, not a boundary: a stage's shell reads what this account
can. With one directory there it runs on that one. With several it refuses, naming them,
until --profile <name> names the one to run on: letters and digits, with '.', '_' or '-'
after the first, naming a directory that meets every check the one directory does, and
the question names it. A run keeps the profile it
started on: a drive on another refuses before it takes that run's lane up, since that is
another subscription, and a limit waits for that profile's reset. Nothing moves a drive
from one profile to another. Where usage credits are switched on in the provider's
account (Settings > Usage), work the plan does not cover, such as work past its limit,
is billed to them; switch them off or cap them there, or ask whoever manages the
account, before an unattended drive. The drive then judges each eligible issue,
drives each lane to its landing, every role on that separate login, and runs each
landing's preflight behind the load gate, in a checkout of the lane's head the drive
makes itself and removes after, never in the lane's worktree, printing one line per
step and logging them in one log under .abcd/.work.local/logs/, whose path it says
once after the yes, under a header naming the issues the drain counts eligible and
the time it started. A lane that changes the Makefile, scripts/, the active
hooks, the forge's workflow folder (.github/) or abcd's configuration, receipts or
approvals is handed back at its landing, and an issue that names one is passed over,
whatever the case of the name: that change needs a person's own session. The driver's
commit, merge and reset hooks, and any
filter run inside those commands, get the stage's variables, while its network commands,
its other filters and its forge calls keep the person's environment. --max <n> is the
drive's own cap, the lanes it opens across every drain it works, and a drain the drive
begins has none of its own: when a drain ends at a cap of its own (one begun by a
session or an earlier release), the drive says "began drain
<n> of this drive" and begins the next itself, taking the ended drain's skip list as
its state left it and copying that state under .abcd/.work.local/run/drains/ (the
newest twenty are kept); a --max below zero is refused before the question. A drain
that finds nothing eligible does not end a drive with an end time: it says "nothing
is eligible; looking again at <time>", waits fifteen minutes and begins a drain that
reads origin afresh, reading waiting rather than stalled however long the ledger stays
empty; where the next look would fall after the end time, it says "nothing is
eligible; the drive ends at <time>, before it would look again" instead and waits
only until the end time, where the drive ends. A drive with no end time, and a
drain a session steps, still stop as empty. It ends at its own cap, on a stop, at its
end time, on a move refused in a way it cannot go past, when a check made before a
stage does not hold, or when the only lanes left in progress are ones it passed over,
since it may not save them; where one of those is a lane it set aside, having waited
on it as long as pace.stuck_minutes, it waits instead and tries that lane again once
an hour. A lane a session opened whose connected review waits, is held or first
falls due under the drive is passed over too, for a session to step, with no other
reviewer in its place; the drive renews that lane's reservation meanwhile. One with no end time also ends on a wait that runs, or
would run, past eight hours, and when a run gives up on a lost connection or the
drain gives up waiting on origin. With no --until the end time is seven
days on, or drive.until_days (1 to 31) in the repository's .abcd/config.json read at
origin's default branch, never in ~/.abcd.noindex/config.json; --until <date>, a date (the end of that
day here) or an RFC 3339 instant, sets one of the person's own. The start names the end and
its source, and the full plan the one command that carries the drive on to it after a reboot, a logout
or a crash, which nothing restarts: abcd drain --drive --until <instant>, with --max <n>
when the drive has a cap, printed once after the yes, or, where the board is drawn, shown under
its start-up steps and in its ? help; the whole plan heads the drive's log, --yes included, or prints after the yes
where no log can be opened. Until the end the run waits through
limits, outages, stuck queues and a disk below the load gate's floor at a capped
interval, says what it waits on, keeps
renewing what it holds, and at that time ends with the lane on its branch, an agent in a
call finishing that call first. The bound is a time, not a limit on what the run spends.
The first limit a run meets leaves its evidence under the same logs. One drive
holds a checkout at a time, whatever its profile; a second exits 3. A drive that stops short or
holds an issue back exits 3, however it was stopped, and one a failed check stopped exits 2.
A stop now lets the agent in a call finish that call, releases the lane's reservation (or,
where the stop cannot be applied, keeps it, left to lapse unless a live driver renews
it; where only some of the run's holds could be left, a renewal of the run keeps
every one), leaves the lane on its branch, and names the run, the lane and the command
that resumes it. A stop after the lane in hand lets that lane run to its end, opens no
further lane, leaves the drain open and exits 0, naming who set it and when. Where the
drive reads no key (a pipe, an input that is not the output's terminal, TERM dumb or
unset, or the plain look), the first interrupt is a stop after the lane in hand, the second a stop now
(exit 130), and any signal after that kills the running agent's process group and exits
at once (exit 130), naming when the reservation lapses. Where it reads keys, q on the
board or an interrupt asks whether to stop after the lane in hand, now, or not at all,
and sets nothing; a stop chosen there exits 0, a second interrupt within two seconds is a stop now
(exit 130), and once the drive is stopping now an interrupt kills. A termination or a
hang-up is a stop now (exit 143 or 129) and a further signal kills. Before the drive's
loop begins, during the start and its live proof, the first signal of any kind is a
stop now that exits 3. Ctrl-Z pauses the drive with every agent and preflight process
group it started, and fg continues them, saying how long it stood paused; a start while
a drive is paused names its pid and says fg there resumes it, Ctrl-C there stops it.
Without --drive a drain is one move, as below.

A drive on a release binary takes each newer stable release of abcd itself, on the yes
that names this: at a lane boundary, at most about once an hour, it asks the release
origin for its latest release, the one request a drive makes on its own
(adr-2611062149324491, proposed), and a newer one goes through what `abcd update`
holds a swap to, into a staging file beside the binary, then a read-only `drain
--dry-run`, then the live launch a drive proves itself with, before the binary is
touched. Then it swaps the binary, keeps the previous one beside it as .abcd.previous,
and starts itself again, asking nothing and going on from the drain's own state with
the skips it holds, the drive's --max, the lanes it has opened and the number of its
drain, and the pace flags it was given for the drains it begins, in one line naming both versions. A release that fails the checks or
the live launch is said once and is not taken again in this run, and the drive goes on
with the one it has; a read-only run that fails is said once per reason and tried again
at later checks; and a network fault, a rate limit or a timeout while fetching it, and a limit or an
outage met during the live launch, are no verdict on it, and the next check tries it
again, with one line each time. A release that starts and cannot go on is tried again for
about three minutes, and if it still cannot, before its first move, it goes back
to the kept copy, which carries on and does not try that release again. --no-self-update
turns all of this off. A source build, a plugin root's binary, a package manager's and
the track-latest shim never self-update, and the full plan says so. A drive still
compares the binary and the settings with what it started on before every stage. Each
drive runs its own copy, named by its digest, so drives from one build share it; a swap
ends any other drive on the same profile, whose settings it writes anew, whatever flags
that drive has, and the full plan of a start that may take a release says so in a line.

--take-over moves your own live reservation of an issue from another copy to this one
as the move reaches it, as `abcd build --take-over` does: a hosted session that
restarted lost its local tier, so its new copy reads its own reservations as another
copy's, which a plain move passes over naming the flag. It never moves another
person's reservation, and is given per move: a move without it passes such an issue
over again.

Without --dry-run, each invocation performs one move of the drain and exits. Before
the next eligible issue's lane opens, the host judges its remedy: on origin, the
drain first reserves the issue (passing over, with no push, any issue or footprint
another copy holds, and handing back as no-found-at, before any judgement, one whose
found_at names no path, to be given one naming the file the fix changes), then writes
a request (.abcd/.work.local/run/drain-judgement.request.md) asking whether the
remedy changes what a user sees or a trust boundary, and opens nothing. The host
writes its answer where the request says and hands it back with --judgement <file>,
which is validated strictly; a refused answer changes nothing. Each answer it takes is
one line of the answers log (.abcd/.work.local/answers.jsonl in the main checkout):
the issue, the role, the time and the outcome, never the reason. When your machine's
config routes the drain-judge role to the claude runner (roles.drain-judge.runner), the
same move asks that runner instead, on a brief of its own in a private directory
outside every working tree, and takes its answer as
--judgement would, abcd computing the remedy's digest itself; a runner that does not
answer leaves the request to the host, recorded as a fallback. A yes hands the
issue back before any lane opens, routed as a lane's hand-back of the same kind
(below); a no lets the lane open on the reservation. The drain releases that
reservation, and only it, with a fetch and one tombstone push whenever no lane will
open on it: on a yes, on an answer over an issue that has left the eligible set,
when the judgement is superseded (the order asks another issue, nothing eligible is
left, the drain stops, or a no comes once the window has elapsed), when the lane's
start is refused or fails, and when a request lapses unanswered. A yes's tombstone
publishes the hand-back on origin, its kind and the blob id of the issue's record
there, as a lane's hand-back does, when the drain's reservation is still the
issue's tip: every account's drain passes the issue over, pushing and asking
nothing, until a person changes that record, and no drain takes over or renews a
reservation a person made over it, lapsed or not. A yes whose reservation has
moved on (renewed, reserved again or taken over since, or released by a person),
or that took none because you held the issue live, publishes nothing yet: the
drain keeps the hand-back pending (pending_hand_backs in --json) and publishes it
over the issue's next release on origin, or, once the sweep has deleted that
release, as the first commit of a branch no one has made again since. A record
changed or finished on origin's default branch since, one origin holds in no one
file, or a tombstone the hand-back would take past its cap drops it, and the move
says it was dropped and why; a default branch that could not be read keeps it
pending. A handed_back:
line this checkout cannot write, not holding the record as origin does, is not
written here and is left to a checkout that holds the record. The reservation is taken once per request: one unanswered when it lapses is
dropped and the issue asked again only after the drain's other eligible work, and no
sooner than five minutes after it was dropped. The
judgement can never make an issue eligible:
an answer over an issue that has left the eligible set decides nothing, and one over
a remedy rewritten since the request is refused and asked again. Once judged, the
drain hands the next eligible issue, in that order, to the implement loop's issue-keyed
lane (the run `abcd build <iss-N>` starts), one lane at a time, and names the run to
drive with `abcd implement step`. Run it again once that lane is handed back or its
pull request is open, and it routes the lane's outcome and opens the next. A lane is
in work until its pull request is armed or left open, or it is handed back; one that
only owes the withdrawal of its pull request's arming is not counted, and is settled
before another lane opens. The lanes in work are held to drain.in_work_max (1 by
default; 1 to 10), read once, when the drain begins, from the repository's
.abcd/config.json at the commit origin names as its default branch's tip, never
from a working tree, or set for one drain with --in-work <n>, which wins; ~/.abcd.noindex/config.json
does not hold it and is refused if it does. The drain keeps the limit, with its layer
and origin, for its whole life (in_work_max in its state), and --in-work naming
another while it runs is refused. Below the limit a move asks or opens the next lane
beside those in work and names each; at it, or with nothing more to open, it names
the lanes to drive and neither stops nor waits. Each such sentence, and the wait at
the cap, names both counts: the lanes in work against the limit, and, where the
move's view of the reservations can tell them, your live reservations against your
ceiling and the layer that set it (in_work and held in --json). A lane whose
pull request is queued keeps its reservation until the merge, counted against the
ceiling and not against the limit. Under
drain.bundle_max above 1 (1 by default), a no on an issue that may lead does not
open its lane at once: that move and the ones after it reserve and judge each member in turn,
keeping every hold, a yes routing that member alone, and the lane opens with the lead
and the members a no took once none is left, the cap is reached or the next
reservation would reach reservation.max_live. The summary names each lane's lead and
members (bundle in --json) and the bundle forming (forming). A lane
that cannot finish does not hold the drain: each refused step of its run, until its
pull request is armed or left open, is logged on the lane (refused in the run's state: the stage, the check, the reason, a count
of the same refusal in a row, since when and when last it refused there, and why it
cannot change), and once the step has been refused the same way three times, or has
kept refusing at one stage for sixty minutes, from its first refusal there to its
last, a quiet of more than fifteen minutes starting the time afresh
(pace.stuck_refusals and pace.stuck_minutes in the config layers), the next move
hands the lane back as stuck, releases its reservation with a tombstone marking it
stuck, and takes up the next issue. At a lane's preflight every refusal counts as
the same way, whatever it says: a preflight that failed, one that was not run, and a
check after one that passed. Where a drive's preflight fails on a short disk, the drive
waits for room instead of counting it, until make itself has failed twice running on
that head, or a fourth such ending comes in a row. A refusal that cannot change (the issue
finished at the lane's base or on origin's default branch, the reservation now
another person's, the sync's merge conflicting in a file not declared generated)
hands it back at once; the wait for a preflight receipt, an outage's wait, a drive's
wait for free disk space, a land fence that cannot read origin and a release being cut
that holds merges are never counted, and a
step that succeeds as the move hands the lane back keeps it. `abcd implement step
--run <run-id> --discard <lane-id>` removes a stuck lane's worktree and branch, closes
its pull request and ends its run. Every move
that neither waits on origin nor stops at a given-up outage renews the reservation
of the lane in progress at half its lease, waiting on the pace or a judgement or not
(a lane handed back is renewed by none); once the lane's validators pass and it is
at its landing, the first renewal due at half its lease, a fence's renewal keeping the
footprint, narrows its footprint to the files the lane changed
within it, never widening it, and a lane its sync sends back to a fresh round
reserves its whole found_at again before it goes on, or is refused for you;
and the landing checks it before its push,
so a lane whose reservation became another person's pushes nothing and is handed
back as stuck. A move that neither waits on origin nor stops at a given-up outage
also finishes, before its window clock is read, each lane parked at land whose pushed
head is on the default branch, removing its worktree and branch, and names one whose
pull request a squash or rebase merged, its head not on the default branch, for you
to confirm and clean up. A move that finds a lane parked at land reads it from its pull
request, in one listing of your latest pull requests (gh pr list): a closed one
hands the lane back as closed, releasing its reservation with a tombstone marking
it closed; a conflicting one is not renewed and is named; an open one is
renewed and named as waiting, or, once the merge-queue watch finds it will not merge
on its own (it left the queue disarmed, or its head moved), as dropped, naming why
(parked in --json); the watch queues one it finds armed and CLEAN outside the queue.
A run a stop's mark stands on is named as stop-holds and nothing else is done for it,
its renewal apart, whatever the forge says of its pull request.
Before its records and push a
lane's sync fetches origin's default branch and merges it whenever it has moved, a
fresh round judging the merge: a conflict confined to files origin declares
linguist-generated goes back to an implementer to regenerate, any other hands the
lane back naming the files, nothing pushed, and a pull request that starts to
conflict on generated files alone, or in no file when this checkout merges, enters
the sync again, an armed merge withdrawn first; one whose head already holds the
default branch waits at exit 3. A lane
that finds a decision in its issue hands it back by kind, its work discarded, and
mints nothing, no intent and no issue: a user-visible change is routed home with
what to look at written onto the open issue as its handed_back: line, for a person,
or the technical facilitator under facilitator.mode auto, to decide; a trust or
safety rule is flagged as needing a decision record, with the question written onto
the open issue as its decision_needed: marker; a design finding or a second package
is flagged with the home the lane names. Every issue the rule hands back is flagged
naming the rule, less one this drain marked itself, which is counted once, as its
decision record. Nothing but the handed_back: line and the decision_needed: marker
is written to the ledger, and every hand-back is in the summary;
`abcd capture promote <iss-N>` stays a person's verb, or the technical
facilitator's under facilitator.mode auto. A drive in a checkout with a
remote named origin writes nothing in the checkout: it keeps each user-visible,
trust-rule, stuck and closed hand-back
as a note in ~/.abcd.noindex/handbacks/, under the repository's root commit, and
routes the hand-back home. A later `abcd drain` without --drive takes each note in,
where this checkout holds the issue's record as origin's default branch does at the
blob judged, and removes it: a trust rule's question as the marker; a user-visible
change's what to look at as the issue's handed_back: line, no draft minted; a stuck
or closed lane's stage, refusal and run's log command as handed_back:, which no
rule of the drain reads. Every move that plans, a drive's included, removes a note
whose issue is no longer open there, whose record
changed, or which origin shows promoted or marked, in one line. A note that cannot
be trusted is left where it is, and `abcd drain` without --drive names it on stderr.

The drain is paced as a run is: its window and pause are --pace, --sub-agents and
--fix-rounds as `abcd build` reads them, resolved when the drain begins. At the window's
end the drain's state (.abcd/.work.local/run/drain.json) takes next_eligible_at and
the call opens nothing; before that time a drain opens nothing, and after it the
next invocation continues. --max <n> caps the lanes the drain opens (the default
is all); at the cap, or when nothing eligible is left, held or not, the drain reports
and ends. When you hold your cap of live reservations (ten unless the repository's
reservation.max_live in .abcd/config.json at origin's default branch sets another,
from 1 to 100, or your machine's config.json lowers it), or every
eligible issue left is held by another, a move neither refuses nor ends: it reserves
and asks nothing, writes waiting_until fifteen minutes on (apart from the pace
window) and waiting, "cap" or "held", for which of the two it waits on, names the
reservations and pull requests or the holds it waits on, and keeps its judgements;
run it again at or after that time. A drain kept open only by lanes whose connected
review waits or is held writes waiting_until too, waiting "review", where a step may
move one with no act first, and no time where only held reviews stand. A move asks
what would refuse a lane's start over your connected review before it reserves or
asks a judgement, and stops there. Once a drain has ended, the
next `abcd drain` begins a new one. A cap named while a drain is in progress that
differs from the one it began with is refused. Every lane the drain opens runs on
the drain's pace; --pace, --sub-agents and --fix-rounds given while it runs are
taken, recorded in its state, and applied from the next lane it opens and the next
stage of the lane in progress. An issue the drain handed back is taken up again,
judged afresh, once its record changes on origin's default branch. Once a run gives up on a
lost connection (`abcd implement outage`), the drain opens nothing and ends with
stopped "outage", naming the services down, since when, the probes and the lanes it
opened; the next `abcd drain`, once the outage is cleared, begins a new one.

--skip <iss-N|path> --reason <why> holds one issue, or every issue whose found_at
lies in that path, back for now: the move adds it to the drain's skip list (beginning
a drain when none is in progress, except over an ended drain whose list a drive keeps,
which it changes and begins nothing) and every move that takes up the eligible issues
passes it over before anything is pushed or asked, named in passed with check "skipped" and the reason. --skip may be
given more than once, all with the one --reason; --unskip takes an entry off. The
list clears when the drain ends, except that a drive carries it into each next drain
it begins and clears it as the drive ends over an ended drain; a drive that ends with
a drain still in progress leaves the list on that drain until that drain ends.

A move's text is a short summary: the move it made beside the title, each warning in a few words
with the command that clears it beneath, what the move did, the drain's pull requests and hand-backs
so far, the hand-backs in one row per command that clears them, largest first, and the one command
to run next. --full prints instead the whole of what the move read and did: the rule, the order, the
cap and the pace, every lane with its outcome, every hand-back with its route, the rule's flags, the
pull requests, the counts and the next step in words. --json carries every field either says.

While the away mode holds (`abcd mode autonomous`), or its record cannot be read, every move from a
session whose setting reads as off a profile warns, after the move: its summary carries the line
"! Session off a profile" with abcd start beneath, and with --full or --json one line on stderr opening
WARNING: names what abcd cannot check and is addressed to the person; it never refuses and the exit
code does not change. In the managed mode and on --dry-run nothing prints. abcd reads one setting in the session's environment, and every doubt reads as off a profile, a host
reporting no such setting included. This reads one setting and proves no wall, and the setting's value
changes nothing the session holds. abcd start, typed by the person in a plain
terminal, starts a session on a profile. A profile is a separate login and settings on one operating-system
account, and a stage's shell reads what the account can.
abcd drain --drive is the unattended start: it runs agents of its own on a separate login, with named tools, checked at its start.

Without the repository's record, the dry run and the run both refuse (exit 2),
naming how to add it; `abcd ahoy install` offers it. A run that opens nothing or
merges nothing exits 0 and says why. Exit 2 on a refusal, exit 3 when another
drain or run holds the state lock, except a run's lock met as a lane starts, which
passes that issue over as held.

**Flags:**

```
      --accessible string             with --drive: how it draws: standard, high-contrast (no dim text, bright colours, a word beside every mark) or plain (plain lines, as for a pipe) (default "standard")
      --drive[=true|false]            make every move from this terminal, starting each agent on a separate login and each next drain itself, until its end time, its own cap, a stop or another ending its help names, looking again every fifteen minutes on an empty ledger (a drive with no end time stops there)
      --dry-run[=true|false]          count what a drain can fix and what it cannot, by the command that clears each kind; writes nothing
      --fix-rounds string             the fix rounds a lane may take before its cap is judged; wins over every configured layer
      --full[=true|false]             a move's whole text instead of its summary: the rule, pace and lanes, every lane and hand-back, the rule's flags and the next step, with the session's warnings in full
      --in-work int                   the most lanes a drain beginning now holds in work, 1 to 10; wins over the repository's drain.in_work_max (1 when neither sets it)
      --judgement string              the host's answer to the judgement the drain awaits, at the path its request names
      --list[=true|false]             the dry run's detail: every open issue's disposition and the order a drain takes them; writes nothing
      --max int                       cap the lanes this drain opens, or with --drive the lanes the drive opens across the drains it works; the default is all
      --no-self-update[=true|false]   with --drive: take no new release of abcd during the run, and ask the release origin nothing
      --pace string                   the drain's working window and pause, <work-minutes>/<pause-minutes>; wins over every configured layer
      --profile string                with --drive: the profile directory to run on, by name; needed when there are several
      --reason string                 why --skip holds its issues back, shown in each pass-over
      --show string                   the dry run's open issues of one kind: can-fix, notes, planned, serious, ruling, decision, not-ready, deferred, unreadable; writes nothing
      --skip stringArray              hold an issue (iss-N), or every issue whose found_at lies in a path, back for now; needs --reason; cleared when the drain ends
      --sub-agents string             the ceiling on lanes and validators alive at once; wins over every configured layer
      --take-over[=true|false]        move your own live reservation of each issue this move reaches from another copy to this one; never another person's
      --unskip stringArray            take an issue or path off the drain's skip list
      --until string                  with --drive: end the run at this time, a date or an RFC 3339 instant, and wait through limits, outages, stuck queues and a low disk until then; the default is seven days on, or the repository's drive.until_days
      --yes[=true|false]              with --drive: the scripted yes to its one question
```

**Example:**

```
abcd drain --drive
  abcd drain --drive --yes --max 3
  abcd drain --dry-run
  abcd drain --list
  abcd drain --show notes
  abcd drain --dry-run --json
  abcd drain --max 3
  abcd drain --full
  abcd drain --json
  abcd drain --judgement .abcd/.work.local/run/drain-judgement.json --json
```

### `abcd embargo`

Keep private advisories off the public ledger, counting those ready to publish: Writes nothing bare, only the embargo store; refuses an unknown sub-verb.

**Usage:** `abcd embargo [flags]`

Keep this repository's private security advisories private until their fix
ships. Each advisory GitHub holds in triage or draft becomes a private record
in the embargo store, a detached worktree in abcd's machine-scoped worktree
store that is never committed; the link from advisory to record lives in the
store's state, never in the record. Every sub-verb verifies the store before
it reads or writes it, and refuses, writing nothing, when it is on a branch,
tracks a private record, or sits inside this checkout.

Every remote call is the person's own `gh` against github.com; abcd holds no
token. close and publish each act on GitHub only with --approve naming the
digest of exactly the text or plan they showed. While facilitator.mode is not
auto a host passes it only after the person, in that session, has seen it and
said yes. Under auto the session passes it itself to publish, and to close an
advisory judged not-a-vulnerability, each only after every step
commands/embargo.md gives for that act, under Publish or Close; a close on
any other verdict still takes that yes. The session passes none by itself
where a step would mean opening a report from outside the project, one whose
writer you cannot name included, and the person's yes is then what it takes.

Bare, it counts each advisory judged a vulnerability and not yet closed or
published by its state, and --list lists each by its record and advisory id:
ready to publish when a published release holds every fix commit recorded for
it (`abcd embargo fixed`, or the fix commit its private record, resolved in
the store, names), with the publish command that shows its plan, naming that
release; waiting, with why, when its fix is recorded and not yet in one; or
with no fix recorded. A plan prints what reporters wrote, so that command is
not a next step for whoever reads it: commands/embargo.md, Publish, says who
may run it and when. Which release holds a fix is read from the
commits as stored; origin's tags and GitHub's release are read only for a
release tag that holds one. Bare writes nothing and publishes nothing; `abcd
embargo queue` is the act that queues a step for the person's return.

Exit 2 on a refusal (nothing written) and on a check finding.

**Flags:**

```
      --list[=true|false]   list each advisory held, by state, with its record and advisory id; writes nothing
```

**Example:**

```
abcd embargo
```

#### `abcd embargo check`

Check a commit range or texts for what would disclose an advisory under embargo: Writes nothing; refuses on each id, reserved CVE id, title or store path found.

**Usage:** `abcd embargo check [flags]`

The outbound embargo check: before anything is made public, read a commit
range (--range <a>..<b>: each commit's message and the lines it adds, a
merge's being those it adds against every parent) and any texts (--file
<path>, repeatable; - reads stdin), and refuse every unpublished advisory's
id, a CVE id reserved for one, its title, the store's location on this
machine, and any other advisory id --allow does not name and GitHub does
not list among this repository's published advisories (asked only when
such an id is found). A finding names where the match is and never repeats
it.

Limits: a title shorter than 12 characters is not matched on its own (its
id still is); a paraphrase or a count ("fixes several private reports") is
not recognised, and stays the author's to avoid; an advisory id of the
placeholder form, each four-character group one character repeated
(GHSA-xxxx-xxxx-xxxx), is not refused as unlisted, though one the store
holds is still refused by its id. The check warns when the last intake is
more than a day old.

Exit 0 clean, or when no embargo store exists on this machine; exit 2 on any
finding.

**Flags:**

```
      --allow stringArray   an advisory id of another project, already public, that may appear (repeatable)
      --file stringArray    a text to read (repeatable; - reads stdin)
      --range string        a commit range <a>..<b> whose messages and added lines are read
```

**Example:**

```
abcd embargo check --range v0.11.0..HEAD
```

#### `abcd embargo close`

Show an advisory's closing text and digest, or close it on GitHub with it: Writes GitHub and the store only with --approve; refuses a digest for other text.

**Usage:** `abcd embargo close <iss-N|GHSA-id> [flags]`

Close one advisory whose verdict is not-abcds, not-a-vulnerability or
public-track on GitHub, with the closing explanation its triage drafted; a
public-track verdict recorded before triage drafted one has it drafted now
from the reason the store keeps. GitHub offers no comment on a repository
advisory, so the explanation is posted at the head of the advisory's
description, with the reporter's own text kept whole below a separator line.

Without --approve it reads the advisory and shows exactly the text that would
be posted and the digest that approves it; nothing but that read is sent. With
--approve <digest> it re-reads both and closes only when the digest is the
one over exactly that text and the description as read, then reads the
advisory back to confirm it is closed with the text. A digest for any other
text sends nothing. While facilitator.mode is not auto a host passes --approve
only after the person, in that session, has seen the text and said yes to it.
Under auto the session passes it itself for an advisory judged
not-a-vulnerability, only after every step in the Close section of
commands/embargo.md; on any other verdict it still takes that yes. It passes
none by itself where a step would mean opening a report from outside the
project, one whose writer you cannot name included; that close takes the
person's yes too.

**Flags:**

```
      --approve string   the digest shown for the text; only on the person's yes to exactly that text, save where facilitator.mode auto lets the session pass it after the Close steps of commands/embargo.md
```

**Example:**

```
abcd embargo close GHSA-xxxx-xxxx-xxxx
```

#### `abcd embargo fixed`

Record the commits that fix an advisory under embargo: Writes only the embargo store; refuses a commit id that is not a commit of this repository.

**Usage:** `abcd embargo fixed <iss-N|GHSA-id> <commit>... [flags]`

Record the commits that fix one advisory judged a vulnerability and not yet
closed or published, in the embargo store's state and nowhere else: the public
ledger and this checkout are never written. Each commit is named by its id,
abbreviated or full (7 to 64 lower-case hex digits; a ref name is refused), and
must be a commit of this repository; it is kept by its full id. A commit already
recorded is not recorded twice; --replace swaps the recorded list for the
commits named.

Bare `abcd embargo` then lists the advisory as ready to publish once a published
release holds every recorded commit, and the publication plan takes them as the
advisory's fix when no record of it is resolved in the release. Finding those
commits can mean reading the report, so for one from outside the project, or
whose writer you cannot name, the person records them and no agent does.

This verb sends
nothing to GitHub, and while the technical facilitator is not on auto,
publishing stays yours.

**Flags:**

```
      --replace[=true|false]   replace the recorded fix commits with those named, instead of adding to them
```

**Example:**

```
abcd embargo fixed GHSA-xxxx-xxxx-xxxx 0123abc
```

#### `abcd embargo intake`

Take this repository's private advisories into private records in the embargo store: Writes only the embargo store; refuses a remote that is not on GitHub.

**Usage:** `abcd embargo intake`

List the repository's security advisories in the triage and draft states
(GitHub's REST API, through your own `gh`) and mint one private record per
advisory not seen before, in the embargo store's own ledger. The store is
made on first use, detached at the default branch's tip. Severity maps
critical to critical, high to major, medium and low to minor; an advisory
with no severity is listed, not recorded, for the person to set one on GitHub:
choosing it takes reading the report, and for one from outside the project,
or whose writer you cannot name, no agent opens it. A
re-run records nothing twice. Nothing is written to this checkout's ledger
or committed anywhere.

Each advisory the store holds that GitHub lists in neither state is read
from GitHub on its own. One GitHub reports published is recorded published, at
GitHub's own published_at, which releases it from the check; one it reports
closed is recorded closed, at its closed_at, only when its verdict is
not-abcds, not-a-vulnerability or public-track. Each recorded is listed as
ended. One GitHub cannot tell (a failed read, a 404 or 403 on its read, an
unknown state, a missing or malformed time), or reports closed while the
store holds it otherwise, is listed as unread, with the reason, and left
under embargo to be read again. A missing gh, a gh signed in to no account or
holding a token GitHub rejects, or a refusal naming the advisory scope,
refuses the intake with nothing recorded. Each published advisory whose
private record is resolved in the store and not yet in this checkout's
ledger is listed with the command that restores it.

**Example:**

```
abcd embargo intake
```

#### `abcd embargo publish`

Show the publication plan with computed patched versions, or publish it: Writes GitHub and the store only with --approve; refuses a digest for another plan.

**Usage:** `abcd embargo publish [flags]`

A plan prints what reporters wrote about the affected packages. While any
advisory still open is from outside the project, or may be (one whose writer
you cannot name counts as outside), make a plan only when `abcd mode` shows no
away record and the person has just asked for this publication in their own
words, here in this session.

Show the publication plan for the release tag (--release, default the highest
published release): for each advisory judged a vulnerability and not yet
published, its record resolved in that release, its fix commit, the first
published release holding the fix, the patched version that gives, and the
affected range in GitHub's form. A vMAJOR.MINOR.PATCH tag is a published
release when origin holds the tag at the object this checkout holds and GitHub
reports its release neither a draft nor a prerelease; any other tag gives no
patched version, and --release naming one is refused. When origin's tags, or
GitHub's answer for a release, cannot be read, the plan refuses with nothing
recorded, and so does an origin naming another repository than the store's. The
security rule keeps a security record out of every committed tree until its
advisory is published, so when the release carries no public record the
evidence is the advisory's private record, resolved in the embargo store's own
ledger with the full id of its fix commit; nothing else the store holds is
taken. An advisory resolved in neither, whose fix is in no published release up
to the release, whose package is not set on GitHub, or whose text carries a
secret, a private name or another advisory still under embargo is left out,
saying why. Without --approve nothing but reads is sent.

Every plan first reads from GitHub each advisory the store holds that is
neither published nor closed, as intake does: it records each published one,
and each closed one whose verdict ends its private track, at GitHub's own
time, lists each it recorded as ended, and lists each it could not tell, or
found closed while the store holds it otherwise, as unread, left under
embargo; a 404 or 403 on an advisory's read leaves it unread. When every read
meets one, the plan asks once for the repository's advisory listing: if it
answers, the scope is proven and the plan goes on; if GitHub refuses it, or
it fails otherwise, the plan refuses. A missing gh, a gh signed in to no
account or holding a token GitHub rejects, or a refusal naming the advisory
scope, refuses the plan with nothing recorded.

With --approve <digest> of exactly the plan shown it publishes one advisory as
a canary and reads it back, then the rest the same way, stopping at the first
mismatch, and confirms none is left in draft. Every plan and publication
lists each published advisory whose private record is resolved in the store
and not yet in this checkout's ledger, with the command that copies it into
the public ledger, until the checkout holds it. While facilitator.mode is not
auto a host passes --approve only after the person, in that session, has seen
the plan and said yes to it. Under auto the session passes it itself once
intake leaves nothing unread, the recorded commits are checked in the released
code to fix the whole report, and the text describes or points at no other
advisory still open; then it reads each published advisory back. It passes none
by itself where a check would mean opening a report from outside the project
or from a writer you cannot name.
There it takes the person's yes, given as while the mode is not auto.

**Flags:**

```
      --approve string   the plan's digest; only on the person's yes to exactly that plan, save where facilitator.mode auto lets the session pass it after the Publish steps of commands/embargo.md
      --release string   the release tag vMAJOR.MINOR.PATCH to publish from (default the highest published release)
```

**Example:**

```
abcd embargo publish
```

#### `abcd embargo queue`

Queue each ready advisory's publish step for the person's return: Writes only the away queue, each step once; refuses while the person is not away.

**Usage:** `abcd embargo queue`

While the person is away (`abcd mode autonomous`), queue one step for their
return for each advisory bare `abcd embargo` lists as ready to publish, naming
its private record, the release that holds its fix and the publish command that
shows its plan, never the advisory's id or title. A step already queued is not
queued again: the check and the append are one write under the away store's
lock, so two runs at once queue it once. It writes nothing in the embargo store
and publishes nothing; `abcd mode back` prints the steps.

Exit 2 when the person is not away or the away record cannot be read, and on a
refusal; nothing is queued. Exit 1 when a step cannot be queued, naming each
queued before it.

**Example:**

```
abcd embargo queue
```

#### `abcd embargo triage`

Record a verdict on a private advisory, drafting a closing verdict's text: Writes the embargo store; refuses an unknown verdict, no reason, or no fresh dry run.

**Usage:** `abcd embargo triage <iss-N|GHSA-id> <verdict> [--dry-run] [flags]`

Record your verdict on one private advisory, with who decided it (--by) and
when (the clock, never typed). The verdicts:

  vulnerability        the record stays open in the store, to be fixed
  not-abcds            needs --exists-without and --cannot-help, the two
                       halves of abcd-fixes-what-it-adds
  not-a-vulnerability  needs --reason
  public-track         needs --reason; prints the `abcd capture` command to
                       run in the public checkout

Every verdict but vulnerability moves the record to the store's wontfix/ and
drafts the closing explanation, printed here, for `abcd embargo close`. A
second triage of the same advisory keeps the earlier verdict in its history. An
unknown verdict, or one missing its reason, is refused with nothing written.

A verdict is recorded only after `abcd embargo triage <iss-N|GHSA-id> <verdict> ... --dry-run` of the
same call: the dry run makes every check the triage makes and names the record's move, the draft
and the saved state, changing nothing, and the triage refuses (dry-run/required) unless it ran
within the last 30 minutes over the same files. The verdict stays yours, unless
facilitator.mode is auto, as origin's default branch holds it when fetched: then an agent records
it with --by technical-facilitator, a name refused (exit 3) while the mode is not auto.
That refusal is a mistake filter, not a boundary: --by is free text, and only the name's obvious
spellings (any case, spaces or underscores for the hyphen) are caught.

A report from outside the project is yours to judge on auto too, and no agent is to open one. So is
one whose writer you cannot name: nothing intake prints tells who sent a report. abcd does not
refuse an agent's verdict on such a report yet.

**Flags:**

```
      --by string               who decided the verdict (required); technical-facilitator for an agent's under facilitator.mode auto, never on a report from outside the project or from a writer you cannot name
      --cannot-help string      not-abcds: why abcd cannot help without changing how the repository works
      --dry-run[=true|false]    say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last 30 minutes
      --exists-without string   not-abcds: why the problem would exist without abcd
      --reason string           why: required for not-a-vulnerability and public-track
```

**Example:**

```
abcd embargo triage GHSA-xxxx-xxxx-xxxx not-a-vulnerability --by "<who decided>" --reason "the behaviour is the documented one" --dry-run
```

### `abcd embark`

Unpack a verified lifeboat into a target repository, probing first: Writes only its record families and marker block; refuses the whole write on any conflict.

**Usage:** `abcd embark`

**Example:**

```
abcd embark
```

#### `abcd embark from`

Unpack a lifeboat's record families into a target repository: Writes those families and the marker block; refuses the whole write on any conflict.

**Usage:** `abcd embark from <lifeboat-dir> [target-dir]`

**Example:**

```
abcd embark from ../lifeboat
```

#### `abcd embark lessons`

Rank a lifeboat's retrospective lessons against the new voyage's brief: Writes only shadow pairs to the lab home; refuses a lifeboat that fails its manifest.

**Usage:** `abcd embark lessons <lifeboat-dir> [target-dir] [flags]`

**Flags:**

```
      --brief string    rank against this file's text (the press release the interview is writing) instead of the target's framing chapter
      --scores string   rank by the host's scores in this file (a scores document answering every lesson's question; - reads stdin)
```

**Example:**

```
abcd embark lessons ../lifeboat
```

#### `abcd embark probe`

Report what a lifeboat would write into a target, coverage blanks first: Writes nothing; refuses a lifeboat whose manifest does not verify.

**Usage:** `abcd embark probe <lifeboat-dir> [target-dir]`

**Example:**

```
abcd embark probe ../lifeboat
```

### `abcd experiment`

Start a model comparison on a typed y, or read one with report: Writes a lab and its results; refuses an agent's session, no terminal and no check to score by.

**Usage:** `abcd experiment`

A comparison of models on this repository's own work. Starting one is the
person's own act, at their own terminal: it spends their money and their
machine's time, and it runs code the models wrote. `abcd experiment report`
reads back what a comparison found, and anyone may run it.

A start is refused, exit 2, where an agent host's session marker or a run's
ABCD_STAGE_ variable is set, whatever name abcd was started under; where
standard input or output is not a terminal; outside a git checkout; and where
nothing could say whether a try passed: no experiment.check committed in
.abcd/config.json and no earlier run that had hidden tests, or a setting there
that cannot run. The first refusal catches a cooperating agent's mistake and is
no more than that: it proves nothing about who typed.

Past those it asks, one screen at a time, what to build, which model reviews
every try, which models build, what to record of the machine while local ones
run, how many times and for how long at most. Where no model can review, it
says so and runs without reviews.

The last screen shows how many tries that is, the most time they take (not
counting each try's check, a local model's server starting, or any wait at the
load gate or while a provider is out), what they cost (an estimate: the run
stops at the spending cap) and the command that checks each one, and nothing
is recorded or started until you type y there. ESC goes back to the question
before, with every answer kept, and at the first one leaves, exit 0. Ctrl-C
leaves at any, exit 130. The lab made for the last screen is cleared away on
every way out of it.

After the y, where the repository's own check scores the tries, it is run once
on the frozen commit, in a fresh copy with no installed packages and no .git,
before anything is paid; it can take up to 30 minutes. Where it fails, its
last lines are shown and it asks whether to go on; Enter means no, and nothing
is spent.

The tries then run with nothing more to type, until the last one ends and its
review is in. Ctrl-C stops them, exit 130, and keeps the tries that had
finished; Ctrl-Z does nothing while they run. A run that ended is exit 0,
whatever its tries came to.

**Example:**

```
abcd experiment
```

#### `abcd experiment report`

Print what a recorded model run found, the latest when none is named: Writes nothing; refuses a run this repository's labs do not hold.

**Usage:** `abcd experiment report [<run-id>]`

Print what a recorded run found, the latest one when no run is named, from
whichever of this repository's labs holds it. Before the lab's own report, the
one `abcd lab matrix report` prints, stands the kind of check that decided
whether each task's tries passed, or that none is recorded. The latest is the
run started last, whatever started it. It writes nothing.

Refused, exit 2: a run this repository's labs do not hold, no run at all, and a
call outside a checkout. A run in a lab a gate holds halted exits 1, and no
earlier run is shown in its place.

**Example:**

```
abcd experiment report mx-260901000000-0a1b
```

#### `abcd experiment resume`

Go on with a stopped model run, on a typed y: Writes the run's copies and results; refuses an agent's session, no terminal and a finished run.

**Usage:** `abcd experiment resume [<run-id>]`

Come back to a run that was stopped: with Ctrl-C, a closed window, or abcd
ended outright. Without a run id it is the one unfinished run, and where more
than one is unfinished it lists them by id and starts nothing. Coming back is
the person's own act, as the start is: it spends their money and their
machine's time.

It shows the plan again with what is left of the tries, the time, the cost and
the spending cap (counted from the spending records), and nothing is started
until you type y there; ESC, Ctrl-C and the end of input start nothing. The plan
is rebuilt from the run, and again at the y under the run's lock, and must be
the one you first said yes to: a check, a route, a price, a cap or the commit
that changed is named, and the run is not resumed. Where what is left under the
cap cannot cover one copy of any metered model that still has work left, it is
refused by name before the y. Every process group the run recorded is proved
gone, by its leader and the time that leader started (on the boot clock where
the platform records one), before a copy is made; one that lives, or a number
that cannot be told from the run's, is named, exit 2, and nothing is made,
read or packed. Where ages come from the boot clock (Linux), a number that
leads a group of its own and misses the wall-clock time is refused too; on
macOS such a miss means another program holds the number, and a group is
recorded with the boot session, so a reboot ends it. A try that finished is kept as it
is and never made again, and so is one whose model finished and whose check did
not reach an outcome: it is scored where that can run unattended, and otherwise
kept unscored with its copy, counted as present and unscored, never made
again, and named on the plan, the end screen and the refusal of a finished
run; it does not hold the run unfinished.
A try that was cut short is made again in a fresh copy, and marked as made
again, and what it already spent still counts against the cap. A run is resumed
by one command at a time: a second, or one beside a running launch, is refused,
exit 3.

It is refused, exit 2, wherever starting one is: where an agent host's session
marker or a run's ABCD_STAGE_ variable is set, where standard input or output is
not a terminal, and outside a git checkout; and for a run that is finished, one
this repository's labs do not hold, and no run at all. Ctrl-C stops the tries and
keeps the ones that finished, exit 130, and names this command again, or says
why it cannot be resumed.

**Example:**

```
abcd experiment resume mx-260901000000-0a1b
```

### `abcd explain`

Print how to call one command, an input's shape, or what a refusal code means: Writes nothing; refuses a command path or a code the binary does not have.

**Usage:** `abcd explain [<verb> [<sub-verb>...] | <code>] [flags]`

Print how to call one command, from the binary that runs it: its sentence, its usage
line, each flag with its type, its allowed values, its default and whether it is
required, the flags it inherits, each filled-in input it reads with that input's
schema version, its worked example, what usually follows its success and its
sub-commands, in at most 40 lines; each flag's line carries its whole help, and
under About: follows the command's long help, which its own --help leaves out.
A hidden command is answered too, marked (hidden) on its first line.

--input <flag> prints one input's schema version, its fields and an example that
passes the command's own check. --json prints the command's facts as JSON, or with
--input the input's shape.

A word holding a slash is a refusal code, the `code` a refusal carries (such as
capture/missing-remedy): explain prints its summary, its explanation, the command to
try next, the commands that raise it and, for a retired code, the release that
retired it. --json prints the code's entry.

Run it before filling in an input for a command: where it and a page disagree, the
binary is right, since a page may be older. Bare, it prints this help. It reads
only and writes nothing. Exit 2 on a refusal: a command path the tree does not have,
naming the nearest real path or the sub-commands where the path went wrong, an
input the command does not read, naming the inputs it does, or a code this binary
does not register, naming the nearest one.

**Flags:**

```
      --input string   print the schema version, the fields and an example of the input the command reads through this flag
```

**Example:**

```
abcd explain ideate record --input verdict-json
```

### `abcd guard`

Judge a command, fetching origin for merges or settings: Writes branch records, a question's mode, a sub-agent's facts; refuses a hazard or unknown sub-verb.

**Usage:** `abcd guard`

**Example:**

```
abcd guard
```

#### `abcd guard allow`

Let one exact unproven delete through the hook, once: Writes one allow record in your home folder; refuses without --once, and when an agent runs it.

**Usage:** `abcd guard allow --once --command <line> [flags]`

Allows one exact command line through the shell guard's hook, once, within
ten minutes: the person's way past a branch delete or a worktree removal the
guard could not prove safe (merged, with no open pull request, in no
worktree, held by no reservation, and for a worktree clean and in use by
nothing), or a recursive rm of tracked paths it could not prove hold nothing
uncommitted. It lets past nothing else: a line any other hazard blocks
stays blocked.

The allow is the person's own act. The guard refuses this verb when an
agent runs it, and refuses a shell write into the store, so run it yourself
in a terminal (or with your host's `!` prefix). The line must match the
agent's command byte for byte. The allow is recorded under
~/.abcd.noindex/guard-allow/<root-commit>/, keyed on the repository's root
commit, read only while this account owns it and no one else can write it,
and removed as the hook uses it. The store's log.jsonl records each line,
when it was allowed and when it was used, and never who.

--once is required: an allow is only ever for one use.

**Flags:**

```
      --command string      the exact command line to allow
      --once[=true|false]   allow the line for one use (required)
```

**Example:**

```
abcd guard allow --once --command 'git branch -D feat/done'
```

#### `abcd guard approve`

Answer a headless agent's permission prompts over MCP: Writes nothing; refuses every prompt but a shell command the guard reads whole and clears.

**Usage:** `abcd guard approve --dir <working-tree> --base <commit> [--run-dir <dir>]... [flags]`

Answers the permission prompts of an agent abcd started without a terminal,
over MCP on stdio: the claude runner starts it, as the one server of a launch
whose role's contract grants the shell, and names its tool, approve, as the
harness's permission prompt tool. Each prompt is judged against the hazard
registry of the working tree --dir names, read afresh for every prompt, and
in force only where it is at least as strong as the registry at --base, the
commit the run started on: any weakening since then, of a warn or a blocker,
committed or not, refuses every command.

A shell command is approved only when the guard reads it whole and clears
it: no registry entry and no reading signal, a warn included; no note about
the check, such as a script that does not exist; and every program named by
the line rather than by a variable, a substitution or a glob ([, [[ and test
are the test commands they name, not globs). Beyond the registry, it
refuses:

  - arithmetic on anything but written numbers: a name, a quote or an
    expansion in (( )), $(( )) or a for (( )) header, the number tests of
    [[ ]], let, declare -i, a non-numeric array index or substring offset,
    ${!name}, and a name not written in the line handed to read, unset,
    printf -v or a declaration; [ and test compare without evaluating;
  - inline code for python -c, node -e or -p, perl -e, ruby -e, php -r,
    osascript, lua or Rscript -e, deno eval and PowerShell -Command; a flag
    after the script's name, or after python's -m module, is the script's;
  - code on the standard input (a pipe, a here-document, a here-string or a
    redirected file) of one of those interpreters, or of ex, when no script
    file is named;
  - an awk program that calls system(, pipes to or from a command, or is a
    variable; a sed script with the e command or the e flag of s; tar's
    options that run a program (--checkpoint-action, --to-command,
    --use-compress-program, -I and the like); a vim or ex command (-c, --cmd,
    +) holding a !;
  - a write the guard's write model reads (redirections and a list of known
    writers, so a program outside the list writes unread), or a removal,
    whose target the line does not spell out (a variable,
    a substitution, a glob, or a name after an unknown change of directory),
    except a glob removal in a directory inside the working tree, followed
    through symlinks, that no protected name could match, when no earlier
    part of the line writes or removes a file and no wildcard stands in a
    directory part of the glob, nor does it end in a /; a command where an
    unquoted ( stands in a word (x(:A), x(.)) is refused whole, since zsh
    reads it as glob qualifiers that can change the path, but for the (( of
    an arithmetic for-loop and the ( before a case pattern, which bash needs;
  - such a write, or a removal, reaching a protected path, with its directories
    resolved through symlinks and case folded where the filesystem folds it:
    the git common directory and its hooks, each checkout's .git, the home
    shell start-up files and git configuration, the host's settings, .mcp.json,
    .abcd/guard.json, abcd's own folder in the home directory (its
    trusted-roots, rules.json, config.json and the rest, but for the run's
    own worktree kept there), and the names the host protects in any
    working tree;
  - a removal whose target lies outside the working tree, the run's own
    directories (each --run-dir) and the temporary directory; a write
    outside the working tree is judged by the protected paths alone;
  - git config with --global, --system or --file on a write, setting a key
    that starts a program (core.hooksPath, core.pager, an alias and the like)
    or core.worktree, or opening the editor, and any git command setting such
    a key for itself, but for -c core.pager or core.sshCommand set to a
    command the line spells out, which is judged as that command;
  - removing, moving or recursively changing the root, a top-level directory,
    the home directory or a directory directly in it, the working tree or a
    directory above it, or another checkout of the repository; a find that
    deletes from home or above; an rsync --delete into such a directory;
  - a call asking to run outside the host's sandbox.

An approved call runs with the command judged and its description, and
nothing else it carried, from the working tree it was judged for and under
bash: the command comes back as
cd -- '<dir>' && /bin/bash --noprofile --norc -p -c '<command>', since the
host keeps the shell's directory from one call to the next and runs the text
in the person's login shell, which may be zsh, while the guard reads bash's
grammar. The login shell only changes directory and starts /bin/bash with its
profile, rc and environment start-up files ignored (-p), so BASH_ENV,
exported functions and SHELLOPTS do nothing, and bash runs the command and
gives no zsh-only construct its zsh meaning (a glob qualifier is a syntax
error to it); when the directory cannot be entered, no part of the command
runs. The bash call is not an exec, so text the host joins after it still
runs. That text is read again with the guard's own parse and approved only
when it is exactly that change of directory and that one bash call, with the
whole command as its last word. A command holding a NUL byte is refused
before it is read. Everything else is refused with the guard's reason and
what to run instead, which the harness hands the agent, so the agent can
rewrite the command. A prompt for any tool but the shell is refused, since
nobody is there to approve it.

The file tools the role is granted (--allowedTools on the launch) write
without asking the approver, and the abcd binary that answers is not among
the paths it protects. The OS sandbox for launched agents
(spc-2610161751056096) that would bound those writes is planned, not in force.

The guard is a mistake filter, not a security boundary (see `abcd guard
check --help` for what an allow does not see), and this adds no sandbox.
It never touches the person's host settings, and interactive sessions never
start it. It exits 0 when its input ends.

**Flags:**

```
      --base string            the commit the run started on, by its full object name
      --declared stringArray   on a drive's stage, a path its work declares it changes, relative to --dir; repeatable
      --dir string             the working tree the agent runs in, as an absolute path
      --harness string         on a drive's stage, the harness file its run proved, as an absolute path
      --protect stringArray    on a drive's stage, a directory it may not write, as an absolute path; repeatable
      --run-dir stringArray    a directory the run keeps its own files in (its brief, its receipt), as an absolute path; repeatable
      --stage-home string      on a drive's stage, the home its shell runs under, as an absolute path
```

**Example:**

```
abcd guard approve --dir /work/example-repo --base 0123456789abcdef0123456789abcdef01234567
```

#### `abcd guard check`

Judge one shell command against the hazard registry: Writes only a fetch, for a merge or setting; refuses with exit 1 on a hazard, exit 2 when it cannot judge.

**Usage:** `abcd guard check [flags]`

Evaluates one candidate command line against the hazard registry — the
bundled defaults merged with this repo's `.abcd/guard.json` — and reports
allow, warn, or block. A blocker exits 1 and names the safe successor; a
warn exits 0 with the warning rendered; an allow exits 0. A guard that
cannot be evaluated at all (an unparsable command line, a malformed
registry) exits 2, so a caller never reads silence as clearance. Unparsable
means an unterminated quote in COMMAND text, which no shell runs either;
an unterminated quote inside a here-document body is document text and is
not one. Grammar a shell does run gets a verdict instead: a trailing
backslash is read as bash reads it, and a here-document whose delimiter
line never comes is a block, because the rest of the input may be commands
the guard did not check.

Matching is shell-token-aware and applies in command position only, so a
hazard named inside a quoted argument never fires.

The guard is a MISTAKE FILTER, not a security boundary. It catches a hazard
typed by accident or reached through an ordinary wrapper — the cases that
actually cost people work. It does not withstand an author trying to get a
command past it, and it does not claim to: the set of programs that launch
another program is open-ended, so no list inside this binary can enumerate
it, and a repository extends that set with one line in a Makefile. Anything
that needs an enforced boundary needs a control at the execution layer — a
sandbox, a permission system, a restricted shell — with this guard in front
of it to teach, never in place of it.

An allow means no registry entry matched — it is never a statement that a
command is safe. A hazard behind a launcher the guard does not recognise is
a WARN naming the entry it matched, rather than an allow, because the guard
cannot tell whether that program runs the rest of the line. A `$(…)`,
backtick, `<(…)` or `>(…)`, quoted or not, IS followed into command
position, and the words written after one stay the enclosing command's,
so `rm $(true) -rf *` is read as `rm -rf *`. What one prints is unknown,
so a word holding one fails closed, read every way it can be at once: led
by a dash (`--$(…)`) it is every flag it could become — standing alone,
taking a value, a shell's `-c` — before the command as well as after it;
after a value flag (`git -C $(pwd) push`) it is that flag's value; as an
operand it is one operand; in command position (`$(echo git) push`) it is
any program its known text allows, so an unknown name with any operand
reads as `pkill` too; a block that fires only on such a name is reported
as program-name-unknown, and the way past is to spell the program's name.
A command whose program is a substitution's output the guard does not
read, alone or through a variable the line set from one (`$(date)`,
`P=$(cat f); $P make`), is refused under program-name-unknown, since
which program runs is unchecked. The output read is a document printed
as exactly `cat <<DELIM`, a newline, the body, the delimiter line and
blanks, and the path a lookup of one fixed name prints (`command -v go`,
`which go`, `type -P go`, `whence -p go`, alone or `|| true`), on a line
that defines no function of that name or of the lookup's, no alias, and
runs no eval or source. A value placed unquoted where the shell splits it
(`P='git prune'; $P`) is read as the words it splits into, and a line that
gives IFS a value other than blanks holds every such word.
A parameter expansion (`$VAR`, `${VAR:-git}`) is read by the same rule,
as the program's name, as a flag (`--$VAR`) and in a string handed to a
shell, and a value the line assigns before it uses it is read in place.
Text beside one in the same word is also read as bash
leaves it when the output is empty. One nested more than eight
double-quoted substitutions deep, holding a case command, or more than
eight of them where the program name could be, is blocked, because the
guard has stopped reading it. An ANSI-C string ends at its closing quote
and its first NUL, as bash ends it. A `${…}` holding a substitution is
unknown from its `${` on, and inside double quotes it ends at its own
`}`, its nested quotes opening a nested string. A here-document body is
data, but a substitution in one whose delimiter is unquoted runs, and is
read as a command; a body line ending in an odd number of backslashes
joins the next before the delimiter compare, as bash joins it. A
backtick's text is read after bash's own pass over it, which drops a
backslash before `$`, a backtick or a backslash (and, directly inside
double quotes, one before a `"` too), so an escaped `\$(…)`
or an escaped backtick pair between backticks is read as the
substitution bash runs, in a here-document body there too. A
`"$(cat <<'EOF' … EOF)"` handed to `sh -c` or `eval` is read as its
document's text, and an unquoted one as the words bash splits its
document into, at every layer, each joined to any text written
beside it in the same word, as bash joins it; a backtick spelling with
no backslash in it is read the same way. On a line where another command
names IFS an unquoted one is blocked (ifs-split-unread), because the
guard splits on the default IFS only. Two `sh -c` or `eval` layers are
followed; a payload nested deeper is blocked.
A call of a function the line defines is read with its words in one
shape only, a body of one command reading them as `"$@"`, `$@`,
`"$1"`, `$1` or `${1}`; any other call, with words, of a function
that reads them is blocked (function-form-unread), and so is a line
that names one of zsh's `functions[`, `aliases[` … tables anywhere on
the line, runs `functions -c` or `-M`, defines several names with one
`()`, or runs a command through the `-` modifier.
`$(( … ))` is an expression, not commands. A shell reading
its script from a pipe, a here-document, a here-string, the stdin device
or a process substitution is blocked, and so is a line over 64 KiB.
A shell script that a command runs is read and judged as well, where the
guard can tell from the line which file runs: a project's own wrapper runs,
and a hazard the registry blocks, run by a script read this way, is
refused. A script file handed to a shell or sourced that the guard finds
and cannot read, or that is over 256 KiB, draws a warn instead. One run
directly by its own path that is over that size, or that the guard cannot
open, is allowed unread, as every program is. Whatever is past 16 files or
1 MiB in one check draws a warn. A script run by a script counts against
the same two layers, and one past them is blocked. Some harmless wrappers
may yet be turned away, one handing a here-string to `read` to set its
variables among them.
An unquoted brace group IS
expanded as bash expands it, and one past 4096 words is blocked. What an
allow still does not see is a hazard that never reaches command position at
all: a word that is wholly a `$(…)` or a variable standing where a flag
would be (read as an operand, the way a commit message or a branch is
spelled), a delete target printed whole by one (`rm -rf $(echo /)`, read by its known text
the way `rm -rf $(find …)` names its targets every day), one launched
through a known
wrapper carrying a value-taking flag the guard does not name (`sudo -u bob
<hazard>` is seen; the bundled short form `sudo -Hu bob <hazard>` reaches
only the warn, not the entry that names it),
one whose API path an entry names by its ROOT segment but the host serves
under a prefix (a GitHub Enterprise Server install mounts the same endpoints
under `/api/v3/`; the api.github.com URL form IS read), what a variable
the line did not assign carries in from an earlier command (a pid list, a
stream path, shell text run through `eval`, or `pkill` or `killall` as the
program's whole name, `$P make`),
an IFS the shell already holds when the line starts or gains during the
line through a name the guard does not read (every line is read from the
default IFS),
a hazard inside a NON-shell interpreter's payload (`python -c`, `perl -e`;
an execute-a-string payload IS read, `sh -c` and `env -S`, and one the guard
cannot read is warned or, for `env -S`, blocked) —
one opaque token the tokenizer cannot read, today a silent allow (a warn for
it is a recorded design target, not yet raised),
a script file the guard does not read (another interpreter's file, a
program that is no shell script, a command found through `PATH`, the
startup files a shell loads by itself from the account's own home, a path
held in a variable or a substitution, a relative path after a `cd` the
guard does not resolve, a script run directly by its own path that is over
256 KiB or that the guard cannot open, and a script changed between the
check and the run),
or a dangerous form no entry describes. Coverage is what the registry
names.

The candidate comes from --command, or from stdin when the flag is absent.
Prefer stdin for a command line you did not type yourself: the shell expands
a double-quoted --command argument before this verb starts, so a candidate
containing a command substitution would run at check time. A quoted-delimiter
heredoc (`abcd guard check <<'EOF'` ... `EOF`) passes it through untouched.

**Flags:**

```
      --command string   the candidate command line (default: read from stdin)
```

**Example:**

```
abcd guard check --command 'git push --force origin main'
```

#### `abcd guard hook`

Judge a tool use, fetching origin for merges or settings: Writes branch records, modes, facts, an allow's removal; refuses a hazard, bad question or held write.

**Usage:** `abcd guard hook`

Reads a host pre-tool-use hook payload on stdin and evaluates its shell
command against the hazard registry. A blocker is refused with the host's
deny: exit 0 and one JSON object on stdout, hookSpecificOutput carrying
permissionDecision "deny" and a permissionDecisionReason that holds the
safe successor and the plain-language why. The host shows that reason to
the person and hands it to the agent. A line the hook wrote before the
block, such as a notice that the repo's guard file did not load, leads
the reason, because the host discards stderr on exit 0. A warn exits 1
with its message on stderr, and an allow exits 0 printing nothing; both
let the command run.

Anything the adapter cannot turn into a decision — an unreadable payload, a
tool call that is not a shell command, a registry that will not load —
allows the command and warns loudly on stderr. A guard that cannot answer
never stops a session, and is never silently absent. A command line the
guard cannot split is not in that set: it is blocked (command-unparsable),
because a line the guard misreads may be one bash runs, and letting it
through would pass every hazard in it. Unparsable means an unterminated
quote in COMMAND text, which no shell runs either — a quote inside a
here-document body is document text and is not one. A trailing backslash
and a here-document with no delimiter line are grammar a shell does run,
so each gets a verdict — the backslash is read as bash reads it, the
unterminated document blocks.

The hook judges only what the host hands it, and the plugin's hook
manifest hands it the shell tool, the question tool and the host's
file-writing tools (Write, Edit, MultiEdit, NotebookEdit) and nothing else.
A file one of those tools writes is not held to the registry: it is denied
with the host's deny when it is the stop file or the setting naming where a
stop is read (the person's own, by `abcd implement stop`), when it is a
record (under a record family's folder) in a main checkout, whatever the
count of live sessions there, since only an agent writes through these
tools and an agent writes records only in a linked worktree, naming the
worktree command, when it is a file git tracks in the main checkout of a
repository abcd manages (main-checkout, which a shell command that writes
such a file or moves history or the branch there is denied with too),
neither of which stops the planning interviewer's edit of the record it was
launched on, and when it lands in a main checkout two or more live
sessions started in, with the refusal the record verbs give, naming the
worktree store. The file's working tree is found by walking up to its .git,
so a linked worktree, an untracked file in a checkout one session or none
works in, a path in no checkout, and a file in a checkout's own local tier
(.abcd/.work.local/, which git ignores) are written silently. Where git
cannot say whether a call changes a main checkout, nothing is refused on
that ground and the hook says it was not checked. A file call naming no path, a
relative path with no absolute session directory, or a count that cannot
be made, lets the write run and warns loudly.

A sub-agent's write is held until the sub-agent has read the conventions
file at its checkout root, AGENTS.md or else CLAUDE.md, in a repository abcd
manages whose rules are on. A write is a call of one of the file-writing
tools, or a shell line naming git commit, merge, rebase, cherry-pick,
revert, am, pull or push, in a conditional, a loop or a function body
too; a git command run through a wrapper (time, env, sudo, sh -c, a
script, an alias) is not seen. The host's payload names the sub-agent, and the
sub-agent's own transcript is read once: a call in it that names the file
and writes nothing is a reading, and one that names the brief of a build's
lane stands for it. Without one the write is refused with the host's deny,
whose reason names the file, where abcd looked for it and the read to make.
The session's own calls, abcd's cold-reading agents and a drive's stage are
never held, and what cannot be judged is not held: with no reading, its stop
says so.

In a session nobody attends, a sub-agent's call (the payload names an
agent_id) or any call while the away mode holds, a shell command whose
text the host cannot read with certainty is refused with the host's deny
(host-held-shape), since the host would stop to ask a person about it
and nobody is there to answer: a sh -c or bash -c string it cannot read
whole, an eval of a string holding one of these shapes, an assignment to
IFS, a delete (rm, rmdir, unlink, shred or find -delete) of a path built
from a variable or beside a substitution, a here-document, printf or echo
whose text holds a substitution, $${ or a backtick and that writes a file
or feeds an interpreter, a here-document holding a backslash that feeds an
interpreter, whatever its delimiter, a double-quoted $$ followed by a
brace, and a here-document in a substitution whose delimiter line goes on
to a close paren. Only a quoted delimiter makes a here-document's body
data; an unquoted one's body expands and is read too. A command the reading cannot finish is
refused as unreadable: strings or substitutions nested more than two
levels deep, text longer than 64 KiB (not read at all), text that spends
the reading's work budget, text shells do not all read alike, or a
reading that fails. Arithmetic, and a subshell opened with two
parentheses, is read as an allowlist, in an unquoted here-document's
body too: an apostrophe, a backslash, or a double-quoted span holding
anything but word characters, spaces, parameters and substitutions is
refused, and a subscript (in a brace expansion, after a bare parameter,
opening an assignment word or an array assignment's key) and an offset
or length in a brace expansion are read the same way, except that a
quoted key holding only word characters, spaces and inert punctuation
reads on, and a nested brace expansion holding a quote, a backtick, a
substitution or a backslash before anything else is refused there, and
in arithmetic the same but for the substitution; in double quotes a double
quote in a bare parameter's subscript is refused. So are an apostrophe inside a
brace expansion within double quotes or arithmetic;
square-bracket arithmetic, the process id before a paren (in double
quotes, before a square bracket too), and a line continuation straight
after a dollar sign, a paren or a dollar and a paren, where the shell
reads them, at every depth, never in single quotes or behind a
backslash; and a closing brace in the middle of a command inside a
brace group. Text between backticks is read one level down with the
backslash taken off before a dollar sign, a backtick or a backslash,
and before a double quote when the backticks open directly in a
double-quoted string; in a brace expansion within double quotes, in a
double-quoted string inside one, and in a double-quoted span in
arithmetic, a subscript or an offset, where the shells part on that
last, an escaped double
quote is refused. The
reading refuses the forms named here; it is no proof against every
line written to fool it, since the guard is a mistake filter, not a
boundary. A reading the hook gives up on after its 2 s deadline is
refused with a reason of its own:
the guard could not finish reading the command in time; send it again,
or split it into plain commands. In both cases an attended call keeps
the registry's verdict alone. The reason names the plain form: write the file with the
editor tool and run the steps as separate plain commands. An attended
session keeps the verdict it had.

A call through any other tool never reaches the guard: a command a tool from
another extension runs is neither checked nor warned about. That is the guard's
standing scope, not a degradation, and the guard: line of abcd ahoy does
not report it.

A host whose shell tool takes a per-call working directory passes it as
tool_input.workdir. It is resolved against the session directory, and a
command whose workdir is an existing directory in another repository is
checked against that repository's registry as well as the session's; the
stricter verdict wins, so the workdir's registry can add a hazard and never
remove one. The workdir is never read as a cd: the one host that has the
field fails the call when the directory is missing, so no failed-cd hazard
exists. A workdir that is not a string, or holds a NUL byte, a control
character or invalid UTF-8, or is over 4096 bytes, is refused with the
host's deny and the reason.

On the host's question tool the hook checks abcd's own questions instead of
consulting the registry. A question is abcd's when a header is in abcd's
grammar, the question's number (Q1, Q1a, Q2/5) or the older form with a
role word first (Product Q2); any other question is another tool's and runs
unchecked, whatever `abcd mode` names. abcd's question is held to
the asking rules' field limits wherever the hook runs, and one that breaks
them is refused with the host's deny, whose reason is a head line counting
the parts, then one line per rule and tab naming the first part that broke
it, the value, the limit and the remedy and counting the rest, every rule
on every tab named, then one line pointing at `abcd guard question` and the
abcd:question-drafter agent. The rows limit is the exception: a question
whose only finding is its height is shown, and the hook's stdout carries a
note for the agent (additionalContext, no permission decision) naming each
tab over the limit, the verb that checks the next draft and the agent that
drafts a question to fit. The hook never
rewrites a question. A number header names no person, so the agent sets
`abcd mode` to the person before asking, and the product thinker's register
rule (no record number, command or code name, and no word below their floor
that the question does not introduce) follows that mode. While
facilitator.mode is auto, a question to the technical facilitator (a Tech
header, or a number header while the mode points at them) is refused unless
its question text holds a line "Only you: <class>, <reason>" naming the act
reserved to the person, asked-for, or critical with the harm named; the
refusal names the tabs to decide and record with `abcd decide`, and says
to ask the rest again without them. In a checkout abcd
manages, an admitted question is
never refused on the mode: an older-form header sets `abcd mode` from its
role (Product to product-thinker, Tech and Setup to facilitator), a number
header leaves the mode as set, and the question is marked open in the local
tier; the answer
resets the mode to managed, from `abcd hook question-answered` on the
question tool's PostToolUse or else on the next human message. A questions
field the hook cannot read lets the question run and warns loudly. While
the away mode holds (`abcd mode autonomous`), every question is refused
first, whatever its chip, with one reason that routes it by the act it asks
about: an act only the person may approve to `abcd mode queue`, every other
question to `abcd decide`; no mode is set and nothing is marked open.

**Example:**

```
abcd guard hook < payload.json
```

#### `abcd guard probe`

Run shell lines in a sandbox to see what they do: Writes only new temporary folders; refuses a delete, a hazard, or where no sandbox is proven.

**Usage:** `abcd guard probe <file>|- [flags]`

Runs shell lines to see what they do, and is the one way an agent tries a
line in a real shell. The lines are read from the file named, or from stdin
when the argument is -, one command to a line; blank lines and comment lines
are passed over. Every line is judged before any starts. A line that holds a
delete's name anywhere, quoted or echoed, or that the shell guard blocks or
cannot read, refuses the whole run, and nothing runs. A line the repository's
guard would block under either facilitator.mode is refused: a merge command
is judged as the person's to approve and a change to a GitHub setting as
under auto, so judging reads no remote.

Whatever the repository's guard file says, its off switch included, these
are refused: a line that holds a delete's name, a line the bundled entries
block by themselves and a line the guard cannot read. The file can add
refusals of its own. A refusal that rests on the repository's own entry, one
the guard makes only with that repository behind it, goes where the file
takes it away. The probe still starts no program outside its own list.

Each line runs in its own shell, in the work folder of one new folder, under
rules macOS holds. Read are the system's own programs, libraries and settings,
that folder, the null, zero and random devices and the line's own open files;
whether another file exists, its name and its size can be looked up, its
contents not. Written are that folder and the null device. No terminal is
opened, the network is closed, and only the system's shells and its named
tools for files and text start: no interpreter such as perl or ruby, no
process list, nothing a person installed, no developer tool and no program a
line made or copied (run a script with sh). The environment holds HOME, TMPDIR
and TMPPREFIX inside the folder, PATH with the system's own folders, LC_ALL=C,
SHELL and what the shell sets itself, and nothing inherited.

A line has 10 seconds and a run 60; an input holds at most 64 lines of 4 KiB
and 64 KiB in all, and 32 KiB of each output is kept. No file a line writes
grows past 64 MiB; the number of files and of processes is not limited. What
stays in a line's process group ends with the line, and with abcd where abcd
is stopped or killed. A process a line moves to a group of its own, with the
shell's job control, is not reached: it stays confined and runs on. The
folder stays after the run.

The rules are tried first: where they cannot be proven to hold, as on Linux
or inside another sandbox, nothing runs. It stops mistakes and is no
boundary against someone writing lines to get past it.

Exit status: 0 when the lines ran, whatever each exited with; 1 when a line
was refused or could not be started, or the run was stopped; 2 when they
could not be run. A line the run's 60 seconds leave no time for is reported
as not run and does not change the status.

**Flags:**

```
      --shell string   the shell each line is handed to: bash | sh | zsh (default "bash")
```

**Example:**

```
abcd guard probe lines.txt
```

#### `abcd guard question`

Check a draft question as the hook will judge it: Writes nothing; refuses an unreadable draft, a store it cannot read, and any finding.

**Usage:** `abcd guard question [<file>|-] [flags]`

Checks a draft question as the guard hook will judge it when it is asked,
and writes nothing: no mode, no open-question marker, no branch record and
no log. The draft is read from the file named, or from stdin when the
argument is - or absent, under the hook's own 1 MiB bound. Without --ask it
is the host question tool's input, {"questions": [...]}, read as the hook
reads it; with --ask it is abcd's structured question type, decoded
strictly, its structural findings reported under the rule structure, and
composed into the host's input (the material first, the Now: and Change
later: lines next, the question last, the decide-later option last) before
it is judged. A line the draft does not carry is never invented: the
check names it.

In a repository abcd manages, with facilitator.mode at auto, the rule
auto-facilitator refuses a tab meant for the technical facilitator: one
headed Tech, or headed by a number where the facilitator is whom the mode
names. Such a tab passes only with a line in its text of the form
"Only you: <class>, <reason>", which gives the class of
act reserved to the person, asked-for, or critical, and a reason of at least
three words, which for other-reserved names the command page or brief
invariant and for critical names the harm; the class is read in any letter
case. The check sees the line's form only, never whether its class or reason
is true: a false class breaks the rule. The result says whether the rule
applied (auto_facilitator), whose setting auto is (facilitator_mode_says),
the ref the mode was read at (facilitator_mode_ref), why none could be
looked up (facilitator_mode_note), and which tabs to decide and record
instead of asking (decide_tabs): the others are asked again without them.

The verb reads the stores the hook reads (the away record, the
conversation window of the session the host's environment names, read in
that session's start copy, the mode where the status line's badge
shows, and facilitator.mode where the repository is managed) and calls
the one decision the hook
calls, so it reports every finding, the rows each tab takes at 80 columns
(header and frame, question text, options, total), what the hook would do
with the draft in this checkout now (admit, admit-with-rows-note, refuse,
refuse-away, admit-unchecked or unchecked), whether that answer depends on
the mode or the away record, whether the badge shows here (badge), the
binary's version, and the input ready to ask. The ready input is the
draft's own bytes for the host form, every key the check does not read
kept, and the composed input for --ask; it is left out when the hook
would refuse. The verdict is evidence about a hook of the same version; a
mode set, or the person marked away, before the ask can change it.

The limits judged at are the ones the hook holds abcd's question to in
this checkout: abcd's defaults, with the rows, label words and description
sentences the repository's .abcd/config.json sets under question, each
tightened where the person's own ~/.abcd.noindex/config.json sets it
lower. The result reports them (limits) and the file that set each
(limits_source). A limit the hook refuses (a value outside its bounds, not
a whole number, another key under question, or a personal value looser
than the limit in force) is reported as refused, with no ready input, and
a file that could not be read is named in the partial result, the draft
checked at abcd's defaults, as the hook checks it.

Exit 0 when the draft has no finding at all and every store was read,
whatever the hook would do with it: the hook field says whether that is
an admission, a refusal while the person is away, or a pass unchecked as
not abcd's. Exit 1 on any finding, a tab over the rows limit alone
included.
Exit 2 when the draft is not JSON, is over the bound or has neither shape,
when a question limit is refused, whatever the draft, and when a store the
decision needed, the question limits' files included, could not be read:
the result is then partial, names each store and the rules it could not
apply or applied at the defaults, and never reads as clean, even with no
finding.

**Flags:**

```
      --ask[=true|false]   read the draft as abcd's structured question type and judge it as composed into the host's input
```

**Example:**

```
abcd guard question draft.json
```

#### `abcd guard settings`

Say whether an agent may commit the change to .abcd/config.json: Writes no file, only a fetch; refuses with exit 3 a loosening, or any change off auto.

**Usage:** `abcd guard settings`

Say whether an agent may commit the change to this checkout's .abcd/config.json.

It judges the staged file, or the working tree's when nothing is staged, against
the one the default branch held where this branch left it: the merge-base of
HEAD with origin's default branch, fetched now as the merge gate fetches it,
and it reads facilitator.mode there too. Origin that cannot be asked leaves
the change the person's. Under facilitator.mode auto an agent may commit a
change in which every change is stricter: a check turned on (outbound.forge,
outbound.hook, outbound.declare_mentions) or a load limit lowered (load.*). A
change that loosens anything, touches a choice (facilitator, oracle,
providers, keys, review, dogfood, trusted roots, github, repo, sessions) or
whose direction cannot be told is the person's, and so is every change while
the mode is not auto: exit 3 (guard/settings-person), naming each change and
why. No change, or one an agent may commit, exits 0. When the staged file and
the working tree's differ, it judges both, and HEAD's copy too where the
branch committed one that differs, and reports the less strict. It
changes no file, though the fetch moves origin's remote-tracking ref as any
fetch does. History is read as stored, never through a replace ref or a
graft, and a file past 256 KiB or naming a key twice is the person's, as
is any change in a shallow checkout, whose cut history moves the base.

It advises an agent that asks; nothing at land runs it, so it does not
enforce.

A ruleset or a GitHub setting is outside what this command judges. Those,
and `abcd ahoy remote apply`, are the person's. One case differs. It takes a
grant from the person, written among the repository's own rules where
origin's default branch has them, and facilitator.mode at auto. A session
may then tighten those settings by hand; loosening them stays shut to it. It
reads the grant's own steps in full first. Nothing a third party has
written moves a setting. The default branch's log also shows who brought the
grant in, and a grant somebody else brought in, or one the log gives no
clear answer for, is treated as absent. The log cannot separate what the
person did from what an agent did, because an agent's commits and landings
carry the person's name, so nothing here confirms the person. For that
reason a grant reaches no further than stricter changes that hinder no one.
The exception covers the repository's own
settings only, never an organisation's or an account's,
and a change whose direction is unclear, or one that could hinder the owner
in anything, hold up a landing or a security repair, stop a scan or a
vulnerability report, or that takes access from someone, stays the
person's. Writing or widening that grant is for the person alone. A session
may take from it or delete it, and an edit whose direction it cannot tell
counts as loosening.

**Example:**

```
abcd guard settings
```

### `abcd help`

Help about any command

**Usage:** `abcd help [command]`

Help provides help for any command in the application.
Simply type abcd help [path to command] for full details.

### `abcd history`

Keep session transcripts in the user-level store and read them back: Writes nothing bare, and redacts each one it stores; refuses an unknown sub-verb.

**Usage:** `abcd history`

**Example:**

```
abcd history
```

#### `abcd history capture`

Redact and store a session transcript, or a whole session with --all: Writes one record per transcript; refuses stdin or --all without --session.

**Usage:** `abcd history capture [<transcript-file> | - | --session <id> --all <path>...] [flags]`

**Flags:**

```
      --all[=true|false]   capture every transcript of the --session named — its main thread and each sub-agent — found under the paths given (default: ingest_roots)
      --kind string        source route: native | import (default native): native is abcd's own capture of the host's transcript, import another tool's export
      --session string     session id for the record (default: transcript filename; required for stdin)
      --tool string        source tool: the tool that produced the transcript, a lowercase slug (default host on a native capture; required on an import)
```

**Example:**

```
abcd history capture 0123abcd-session.jsonl
```

#### `abcd history discard`

Delete one staged or quarantined raw transcript for good: Writes the deletion; refuses without --yes or a fresh dry run.

**Usage:** `abcd history discard <staged-filename> --yes [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last 30 minutes; it needs no --yes
      --pending[=true|false]   discard a transcript session-end left pending that no session start could file in a store
      --root-sha string        discard from the repository with this root-commit SHA, with no checkout to stand in (one whose checkout is gone)
      --yes[=true|false]       confirm the irreversible deletion of an unredacted transcript
```

**Example:**

```
abcd history discard 0123abcd-session.raw --yes --dry-run
```

#### `abcd history drain`

Redact and store every transcript staged for this repository: Writes the records into the store; refuses outside a git checkout.

**Usage:** `abcd history drain`

**Example:**

```
abcd history drain
```

#### `abcd history ingest`

Redact and store transcripts already on disk into a named repository: Writes that repository's store; refuses without --into.

**Usage:** `abcd history ingest [<path>...] [flags]`

**Flags:**

```
      --adopt stringArray   project directory name to claim for this run, in addition to adopt_projects (repeatable)
      --into string         destination repository root (REQUIRED, no default; its own redaction configuration governs everything stored)
```

**Example:**

```
abcd history ingest --into .
```

#### `abcd history list`

List this repository's stored transcripts, newest first: Writes only a missing store and a legacy corpus moved into it; refuses outside a git checkout.

**Usage:** `abcd history list [flags]`

**Flags:**

```
      --session string   list one session's whole set — its main-thread record and every sub-agent it spawned, main thread first
```

**Example:**

```
abcd history list
```

#### `abcd history migrate`

Repair records filed under a composite session id: Writes a missing store, and the repaired records only with --apply; refuses outside a git checkout.

**Usage:** `abcd history migrate [flags]`

**Flags:**

```
      --apply[=true|false]         write the repaired records (default: report only)
      --sidecar-root stringArray   directory to search for the harness's per-agent metadata (repeatable; default: ingest_roots from .abcd/config/history.json)
```

**Example:**

```
abcd history migrate
```

#### `abcd history reconstruct`

Render one session and its sub-agents as one artefact plus telemetry: Writes both files into --out; refuses an --out that is not an existing directory.

**Usage:** `abcd history reconstruct <session-id> [flags]`

**Flags:**

```
      --max-block-bytes int   truncate one rendered tool input or result at this many bytes (0 disables); what is removed is marked and counted (default 8192)
      --mode string           full | spine: full is every turn of every agent, spine the main thread whole, each sub-agent reduced to its instruction and its conclusion (default "full")
      --out string            directory to write <session>.md and <session>.telemetry.json into, or - for stdout (default ".")
```

**Example:**

```
abcd history reconstruct 0123abcd-session
```

#### `abcd history resweep`

Re-mask the home path in records abcd's local stores hold: Writes the rewritten files only with --apply; refuses --dry-run with --apply.

**Usage:** `abcd history resweep [--dry-run | --apply] [flags]`

Re-mask the home path in the records abcd's local stores hold, the way the redacting
writers mask it today: the transcript records (in abcd's home, at their earlier location,
and in this checkout's local tier when the checkout is declared in
~/.abcd.noindex/local-transcript-roots), the findings list, the private idea verdicts and
the memory notes. A file git tracks is never rewritten. By default, and with --dry-run, it lists each file it would
rewrite with how many spans it would mask, and changes nothing; --apply rewrites them, each
atomically and keeping its permissions. A symlink is never followed and a file that is not
text is left alone; both are listed. Files are named by their path inside the store and the
home as ~.

**Flags:**

```
      --apply[=true|false]     rewrite the files the practice run lists
      --dry-run[=true|false]   list what a rewrite would change and change nothing (the default)
```

**Example:**

```
abcd history resweep --dry-run
```

#### `abcd history separation`

Report whether a retained transcript held both a reading and one run's ledger: Writes a missing store or a legacy corpus move; refuses outside a git checkout.

**Usage:** `abcd history separation`

Report whether any retained transcript held both a reading and the ledger of one run, from
record metadata alone. The store is resolved as every history read resolves it: a missing
store is created and a legacy corpus moved into it. A transcript that held both is a finding:
each is named and the verb exits 1. Outside a git checkout with a commit it refuses.

**Example:**

```
abcd history separation
```

#### `abcd history show`

Show one stored transcript's metadata and redacted body: Writes only a missing store and a legacy corpus moved into it; refuses an id the store does not hold.

**Usage:** `abcd history show <session-id-or-filename>`

**Example:**

```
abcd history show 0123abcd-session
```

#### `abcd history staged`

List the ended transcripts not yet redacted into the store: Writes only a missing store and a legacy corpus moved into it; refuses outside a git checkout.

**Usage:** `abcd history staged [flags]`

**Flags:**

```
      --all-repos[=true|false]   survey every repository in the store, not just this one
      --root-sha string          list the pile of the repository with this root-commit SHA, with no checkout to stand in (one whose checkout is gone)
```

**Example:**

```
abcd history staged
```

### `abcd ideate`

Judge an idea through the host-run admission gauntlet: Writes nothing bare, and one verdict record, private or public; refuses an unknown sub-verb.

**Usage:** `abcd ideate`

Record the verdict of abcd's idea-admission protocol — primary-source research, a grill
against the existing record, and an independent adversarial review.

The legs are host work; `/abcd:ideate` orchestrates them. This verb validates what they
produced and writes the durable verdict. Ideate is OPTIONAL and never a gate: no other
verb requires it, and skipping it is never warned about.

**Example:**

```
abcd ideate
```

#### `abcd ideate record`

Validate a host-composed gauntlet verdict: Writes the dated record, private unless --public; refuses without an idea slug or --verdict-json.

**Usage:** `abcd ideate record <idea-slug> [--private | --public] --verdict-json <file|-> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --private[=true|false]   the idea is private, the default: record the verdict in ~/.abcd.noindex/ideas/<root-sha>/, owner-only, with no decision pointing at it (exclusive with --public)
      --public[=true|false]    the idea is public, on the person's word only: write the verdict into the repository under .abcd/development/research/ideas/<root-sha>/ and a decision record pointing at it, both for the person to commit; nothing is committed (exclusive with --private)
      --verdict-json string    path to the host-composed verdict JSON (or - for stdin)
```

**Example:**

```
abcd ideate record widen-the-public-api --verdict-json verdict.json
```

### `abcd identity`

Record the identity block and propose drift corrections: Writes nothing bare, only the block and its pointer; refuses an unknown sub-verb.

**Usage:** `abcd identity`

**Example:**

```
abcd identity
```

#### `abcd identity init`

Record this repository's identity block and the pointer to it: Writes the block and the pointer; refuses without --title and --tagline when no block exists.

**Usage:** `abcd identity init [flags]`

**Flags:**

```
      --file string      repo-relative file the identity block lives in (default .abcd/development/IDENTITY.md)
      --heading string   heading the identity block sits under (default "Identity (canonical)")
      --pitch string     the project's short elevator pitch (optional)
      --tagline string   the project's one-line tagline (required unless a block already exists)
      --title string     the project's title (required unless a block already exists)
```

**Example:**

```
abcd identity init --title "Example Widgets" --tagline "Widgets that explain themselves"
```

#### `abcd identity render`

Print the correction for every drifted surface as a unified diff: Writes nothing; refuses a repository that records no identity block.

**Usage:** `abcd identity render`

**Example:**

```
abcd identity render
```

### `abcd implement`

Share one autonomous run between sessions and drive the implement loop: Writes nothing bare, only the run state its sub-verbs name; refuses an unknown sub-verb.

**Usage:** `abcd implement [flags]`

The run machinery an autonomous run calls. The shared run lives in the machine-scoped run
state, `~/.abcd.noindex/runs/<root-sha>/`, keyed on the repository's root commit, so sessions
in different worktrees of one repository share one run and no repository file.

Bare `abcd implement` is read-only: the window's division mode, the sessions that
have joined by role, and the claims by whether each lease still holds; --list shows
each claim's record, lane, session and lease, the window and each session. It
creates nothing.

A session joins (`join`), which writes its record and a session_open line; nothing
signals any other session. The first session opens each window with its mode
(`mode`). A session claims a record before opening its lane (`claim`): one file per
record, taken by an exclusive create, so of two sessions reaching for one record
exactly one holds it; the claim is a lease, and a lapsed lease is claimable again.
The second session is bounded: one lane at a time, never the release, never a lane
that touches the reading corpus, no lane in a split-roles window (`check` asks before
a stage that is not a claim). `log` appends the run's other events, and `report`
derives the comparison of the modes from the log.

`status`, `step` and `receipt` drive the implement loop `abcd build` starts, whose state
lives in this checkout's local tier: `step` performs the next stage of the current lane
and exits, naming the agent, brief and receipt path when a stage hands work to an agent,
and `receipt` completes that stage once the receipt verifies.

Exit 2 on a refusal (an unrecognised input, a session that has not joined, a bound
the session's role does not permit), exit 3 on contention (the record is claimed by
another session, or the run state is locked): back off and take other work.

**Flags:**

```
      --list[=true|false]   list each claim (record, lane, session, lease), the window and each session; --json carries the same either way
```

**Example:**

```
abcd implement
```

#### `abcd implement adopt`

Adopt a pull request opened outside the loop as a lane's landing: Writes the run's state and a record line; refuses one not carrying the lane's work.

**Usage:** `abcd implement adopt --pr <number> [--lane <lane-id>] [--run <run-id>] [flags]`

Adopt a pull request opened outside the loop as a lane's landing, for a lane whose
work was finished by hand, on the lane's branch or another one built on it. The forge
is asked for the pull request, and it is adopted only when it is this repository's,
merges into the default branch, is open or merged (and then its head is on the default
branch, which a squash or a rebase leaves it off), its head carries the lane's head,
and that head holds the lane's work recorded: each issue an issue's lane carries
resolved (or won't-fixed) there, or, in an intent's lane, the loop's own records
commit. A lane with no commit of its own yet adopts only a pull request from its own
branch. A run a stop holds or something still drives is not adopted under it.

The lane then waits at its landing for the pull request's merge, as a lane whose own
pull request is open does: a drain reads it there and opens its next lane, and the
lane's next step (`abcd implement step`) removes its worktree and branch once the pull
request has merged. The loop never arms, syncs or pushes to a pull request it
adopted: its merge is yours, on the forge's own gates. To give a lane up instead, end
it with `abcd implement step --discard <lane-id>`, which leaves an adopted pull request
open.

Run it from the checkout the run lives in. --run names the run; without it, the one run
in progress in this checkout. --lane names the lane; without it, the run's current lane,
the only one that adopts. Exit 2 on a refusal, which leaves the run as it was; exit 3
on a locked run state.

**Flags:**

```
      --lane string   the lane whose work the pull request carries (lane-<n>); the run's current lane when omitted
      --pr int        the pull request that carries the lane's work
      --run string    the run the lane belongs to (run-<16 digits>); the one run in progress when omitted
```

**Example:**

```
abcd implement adopt --pr 7 --lane lane-1 --run run-2609010000000001
```

#### `abcd implement check`

Ask whether this session may take a stage before taking it: Writes a run-log line only on a refusal; refuses a stage the second session's bounds forbid.

**Usage:** `abcd implement check <lane|release|review|audit|land> --session <id> [flags]`

Say whether this session may take a stage, before it takes it. The first session may
take every stage. The second is refused the release stage always, a lane in a
split-roles window, and a lane whose --path reaches the reading corpus; review,
audit and land are open to it. A refusal exits 2 and is logged; an allowed stage
writes nothing. The verdict reports the agent ceiling the session joined with and the
agents its log lines declare alive (agents_alive).

**Flags:**

```
      --path stringArray   a repository-relative file the stage touches (repeatable)
      --session string     this session's id
```

**Example:**

```
abcd implement check lane --session s-example
```

#### `abcd implement claim`

Claim a record for this session before opening its lane: Writes the claim and a run-log line; refuses a record another session holds.

**Usage:** `abcd implement claim <record> --session <id> --lane <lane> [flags]`

Take a record for this session: one claim file per record in the run state, created
exclusively, so of two sessions reaching for one record exactly one holds it. The
claim is a lease (--lease, default 2h, 1m to 24h). Claiming a record this session
already holds renews the lease. A claim whose lease has passed is claimable again,
and the lapse is logged as claim_lapsed. A record another session holds is refused
at exit 3 and logged as claim_denied naming the holder; the second session also
logs a backoff with its reason and the minutes the attempt spent. A run state
locked by another session's change is exit 3 too, and the second session's
backoff from it is logged the same way.

The second session is refused (exit 2, logged as a refusal) when it already holds
a live claim, when the window is split-roles, or when a --path it declares is in the
reading corpus.

**Flags:**

```
      --lane string        the lane the claim is for
      --lease duration     how long the claim holds before it lapses (1m to 24h) (default 2h0m0s)
      --path stringArray   a repository-relative file the lane will touch (repeatable); checked against the reading corpus
      --session string     this session's id
```

**Example:**

```
abcd implement claim iss-2609010000000001 --session s-example --lane cli
```

#### `abcd implement heartbeat`

Renew the run's reservations, report its pull requests and disk, say what changed: Writes renewals and its state file; refuses an operand naming no branch.

**Usage:** `abcd implement heartbeat [<branch>|<pr>...]`

An autonomous run's periodic check, in one command:

  1. Reservations: fetches the reservations from origin and renews each of your own
     reservations of an issue or an intent held from any worktree of this checkout
     that is live and half through its lease, with its own term, as abcd reserve
     --renew renews it, and only one whose latest commit the worktree holding it
     pushed and whose worktree's branch has a pull request open, armed or queued.
     Any other (abandoned, or a lane mid-work with no pull request yet) is reported
     held and not renewed, with why, and lapses on its lease; a lane's own loop renews
     its reservations. A lapsed one is reported, never revived; one held from another
     clone or computer, another person's and a release being cut are left alone.
  2. Pull requests: reports each tracked pull request as abcd land --state does:
     merged, queued with its position, armed, open and not armed, removed from the
     merge queue with the reason, or closed. The tracked ones are your open pull
     requests from this repository's branches, and each the last heartbeat read that
     was not yet merged or closed, so a merge is reported once; or the branches and
     numbers (N or #N) named, alone.
  3. Disk: reports the free space against the load gate's disk floor, read as
     abcd implement load reads it.
  4. Forge listing: lists the repository's open pull requests, drafts included,
     your own marked, and the merge queue's entries in order with their checks'
     state, and keeps them with the time the forge answered. A title is anyone's
     words: each is cut to a fixed length and made safe before it is kept, and only
     the counts are printed, in the summary and in --json's forge_listing. A listing
     the forge does not answer is kept as not answered.

It keeps what it read in .abcd/.work.local/heartbeat.json and prints one line when
nothing changed since the last heartbeat, and otherwise one line for each change: a
fact that is new, in another state, or gone. A renewal that only moved a lease on
is no change. --json carries the same: changed, summary, changes (each with was or
gone where it applies) and every fact read (items).

It writes only the reservation renewals and its own state file; it trims nothing.
A read it cannot make (the fetch, the listing, a pull request, the disk) is reported
as a fact, never fatal. Exit 2 on an operand that is neither a branch name nor a
number, or outside a checkout.

**Example:**

```
abcd implement heartbeat --json
```

#### `abcd implement join`

Join the run with a stated role: Writes the session's record and a session_open line; refuses the other role on a resume.

**Usage:** `abcd implement join --session <id> --role first|second [flags]`

Record this session in the run state with its role and log a session_open line.
Nothing signals any other session: the first learns of a second only by reading the
run state. Joining again with the same role is a resume and is logged as one; asking
for the other role is refused. The role is the session's own statement, recorded
here and read by every bound — never taken from the environment.

--ceiling states the session's own agent ceiling: the most agents it runs at once (for
the second session, on top of the first session's). abcd does not run a session's agents: it counts the
agents the session's own agent_start and agent_end lines declare alive, refuses an
agent_start past the ceiling, and reports the count with every `check`. An agent the
session never logs is invisible to it. A resume keeps the ceiling.

A first session's join is how a session says it coordinates a run, so joining as first from a session
whose setting reads as off a profile prints one line on stderr opening WARNING:, after the join, in any
mode and on a resume, naming what abcd cannot check and addressed to the person; it never refuses and
the exit code does not change. abcd reads one setting in the session's environment, and every doubt reads as off a profile, a host
reporting no such setting included. This reads one setting and proves no wall, and the setting's value
changes nothing the session holds. abcd start, typed by the person in a plain
terminal, starts a session on a profile. A profile is a separate login and settings on one operating-system
account, and a stage's shell reads what the account can.
abcd drain --drive is the unattended start: it runs agents of its own on a separate login, with named tools, checked at its start.

**Flags:**

```
      --ceiling int      this session's own agent ceiling (1 to 64; 0 states none), held against its logged agent_start lines
      --model string     the model this session runs, recorded on the session_open line
      --reason string    why the session opens (run start, window, resume), recorded on the line
      --role string      first | second
      --session string   this session's id (letters, digits, '.', '_', '-')
```

**Example:**

```
abcd implement join --session s-example --role first
```

#### `abcd implement leave`

Leave the run, releasing every claim this session holds: Writes the releases and a session_close line; refuses without --session.

**Usage:** `abcd implement leave --session <id> [flags]`

Release every claim this session holds (each logged as claim_released), log a
session_close line with the reason, and remove the session's record. A session
that stops without leaving strands nothing: its claims lapse with their leases.

**Flags:**

```
      --reason string    why the session closes (window, stop condition, crash recovery)
      --session string   this session's id
```

**Example:**

```
abcd implement leave --session s-example
```

#### `abcd implement load`

Check the load before abcd's tests start, or wait for capacity: Writes a run-log event, the wait's hold and reservation renewals; refuses an unknown --site.

**Usage:** `abcd implement load --site preflight|eval-harness | --wait [--narrow | --before-the-wall <target>] [--unprotected] [--timeout <duration>] [-- <command>...] | --race-gate [--timeout <duration>] | --gate <dir> [flags]`

Read the machine's load averages and process table once and warn when a program
outside the running work has used nearly all the CPU it could get for longer than
the stray limit, or when the one-minute load average is above the extreme limit.
What a program could get is its fair share: the online cores divided by the
one-minute load, and never more than one core. A lifetime CPU share of at least 0.9
of it makes a stray, so forty busy loops on 16 cores, each at 0.4 of a core, are all
strays, as one loop at a full core of an idle machine is. Your programs and other
accounts' are judged alike. `make preflight` runs it first, and the eval harness runs
it once at its start; it never runs once per test package. Without --wait or
--race-gate it never waits and never stops anything, and it exits 0 on every status: ok, warning, skipped
(in CI, where the line says why) and unchecked (a platform other than macOS and
Linux, or a read that failed).

Your own strays are named with their pid, process group, age and CPU share, with
commands to stop them that re-check each target first and never match by pattern;
names the private banned-names layer matches are masked. Other accounts' strays
appear only as a count and a total CPU share. The check's own parent chain is never
a stray. Inside an autonomous run (a run state with a joined session) a warning is
also written to the run log as a `load` event.

The limits are per machine, in `~/.abcd.noindex/load-limits`, which the check reads and
never creates. `#` starts a comment; every other line is `<key> <value>`:

  stray-minutes 30   minutes at nearly all its share before a program is a stray (1 to 10080)
  extreme-load 64    the one-minute load above which the machine is overloaded

Either key may be omitted. The defaults are 30 minutes and four times the online
core count. The file must be a regular file you own that nobody else can write, at
most 4 KiB; a file that is not, or that holds an unknown key, a repeated key or a
value out of range, is reported loudly and every default is used.

With --wait it waits for capacity instead of warning, and it is the one waiter
concurrent sessions gate a preflight or a race run with, in place of a hand-written
loop; `make preflight` waits at it once, as one whole run (a records-only change
waits at no whole-run gate and holds no whole run's place). It blocks until the
one-minute load average is below the wait limit (`wait-load <load>` in the same
file; by default twice the online core count), no other `go test -race` run is
live, no other full `make preflight` is running and no other waiter is ahead of it in
the queue (one that started earlier, whatever its pid, or within two seconds of
it with the lower pid) or running its command, under any account: all of it is
read from the process table, which shows every account's processes: no file
another account can write is read; the gate reads only the process table (and,
for the wait limit, your own load-limits). A waiter is running its command when
it has a child other than its own errands: its reads of the table, the git and gh
that renew its reservations, and `go env GOCACHE` or `GOFLAGS`, told by its
arguments. A records-only
preflight, `preflight` its make's only goal, is told by the
`make preflight-records` directly beneath it, and a waiter whose only command it
is counts at no gate of whole runs either. At the gate of whole runs alone, the
waiting line sorts the waiters ahead into those queued and those running their
command. A waiter ahead of yours still delays
yours until it opens or reaches its own --timeout, whatever account it runs
under and whatever its own account's wait limit is, with one exception: a
waiter ahead with a higher pid, as after the process ids wrap, may run an abcd
built before this order, which waits on every lower pid and so on yours, so once
such waiters alone have kept yours shut for 5m0s on end, and a step more
for each such waiter ahead beyond the first, yours stops counting them.
"Alone" is judged as at one preflight at a time, the strictest setting: while a
preflight, a waiter running its command or a race run is live, the count waits. A
preflight whose own
waiter is queued
takes that waiter's place in the queue, and a waiter beneath a waiter running its
command (`--wait -- make preflight`) takes that ancestor's place, ahead of every
queued waiter. Once it finds all of that clear it waits
a random 15s to 1m0s and checks everything again, and opens only if the
re-check is clear too, so two starters in one quiet minute do not start together.
With a command it then shows itself as running it and looks once more 2s
later, before starting it: across accounts, which share no hold, two waiters can
open in one moment, and each stands back from the other unless it started earlier
and has the lower pid too: it gives up its hold, re-draws its jitter and waits
again (at most 3 times), while the other runs its command. So the later
start stands back whatever the pids, and the earlier one from a lower pid as well,
which an older abcd (v0.15.1 and earlier) lets run.
The load limit is twice the cores because a busy multi-session machine already
idles near one core-count of load, so a limit of the cores never opens; one
waiter at a time is kept by the process table, the hold below and that last
look, not by the load number; and one race run adds about a core-count, so admitting below twice
the cores bounds the peak near three times them, under the extreme limit.
A race run is a process executing go whose go command is `test` with -race, a
preflight a make whose goals name preflight, and a waiter an abcd running
`implement load --wait`, each read from its arguments, never from a pattern over a
command line, and the waiter's own process and ancestors are never one: a
hand-written `pgrep -f "go test -race"` matched its own shell and never opened.
It reads the machine every 15s and, without --json, prints a waiting line
when it starts waiting, at each look whose conditions holding the gate shut
differ from its last line's, at the first look to find the gate shut after a
settle line, when the holder of the command hold goes quiet, and every 10m0s
while those conditions stay the same; a settle line when it first finds the
machine free and at each free look after a waiting line; and a back-off line at
each back-off. It gives up after --timeout (6h0m0s by default), exiting 1 and
naming what it was still waiting on. --json reports what it waited on and for
how long.

A waiter whose environment names a gate directory (ABCD_STAGE_GATE) reads
neither the machine nor the hold, since inside a fence it would see the fence's
own processes and could write no hold: it takes --wait or --race-gate off its own
arguments, so it stands in no queue, asks through the directory, waits for the
answer, then runs its command. It keeps its own --preflight-state watch. A waiter
refused the write of its hold (no permission, or a read-only filesystem), and
named no directory, refuses and opens nothing.

--gate <dir> is the other end, which abcd itself starts for each request, outside
the fence, with the --wait, --race-gate or --narrow of the gate it serves: it
stands in that queue as itself, leaves out the processes of the launch it serves,
writes the answer in <dir>, and holds until its standard input closes. A request
from a command the launch's own open gate is running takes no place of its own. A
served run writes no whole-run marker, so the away mode's check does not count it.

With --race-gate in place of --wait it waits at the race gate, which `make
preflight` runs before its race stage. It takes no command after `--`: it gates
the race stage that follows it, and a race run of your own goes through
`--wait -- go test -race`. It is spelt without --wait because an
older abcd reads any `implement load --wait` as a waiter at its first gate, and
would count a preflight at its race gate as queued, not in its tests, so the two
are refused together. At one preflight at a time, the default, it opens at once
once the disk check below passes and memory (below) does not hold it, without
reading the load or the process table (read, inside a memory episode, only to ask
whether the waiter admitted last is its own ancestor), taking a hold or waiting a
jitter, so a
preflight's race stage follows its tests as before. Above one it is shut while
another `go test -race` run is live, a race waiter is ahead of it (by the same
rule) or running its command, the load is at the wait limit, memory holds it
(below), or the race gate's own hold is in force (each gate is shut only by its
own gate's hold). That keeps
race stages apart among the preflights whose checkouts have the race gate: as
many at a time within an account as `load.race_runs` allows (below; one by
default), and one at a time across accounts all but a narrow window (a
race waiter gone before its race run shows, or, after a pid wrap, two waiters
whose start and pid disagree: one running v0.15.1, which counts a waiter ahead
only with the lower pid as well, or two of the start order whose whole-second
ages read a tie differently or the later of which stopped counting the earlier
past its 5m0s cap). An account at one opens its race gate at once
whatever another account set, and a checkout older than the gate runs its race
stage ungated, so set more than 1 only once no such checkout runs a preflight. A
first gate's waiter never queues behind a race waiter. A preflight whose race
waiter is queued runs nothing: at 1 it still takes its slot, and
above 1 it takes no slot until its race run starts, which the race gate keeps
to `load.race_runs` at a time. A waiter that has opened stands back only from a waiter that
opened in the same moment at its own gate, never from one at the other gate.

How many preflights the first gate admits at once, each a whole run, is your
own machine's setting: `load.preflights` in `~/.abcd.noindex/config.json`, or ABCD_LOAD_PREFLIGHTS in the
environment, which wins, for a trial; a whole number from 1 to 4, 1 by default,
and never read from a repository file, so a checkout cannot raise the machine's
load. At 1 both gates read as before the setting existed. Above 1 the
first gate opens while fewer than that many other preflights or gated commands
are running (a `--wait -- make preflight` counts once), a waiter queued ahead
still shuts it, and a live race run does not shut
it by itself; the load limit still does, and the race gate keeps race stages
apart, so one race stage may run beside that many unit stages. A value it
cannot use refuses the wait, naming where it was set. A `~/.abcd.noindex/config.json`
that cannot be read for it (writable by others, not valid JSON, or a `load`
that is not an object) is read past instead: one preflight at a time applies,
and one line on stderr names the file, the cause and how to fix it; so does a
key under `load` that nothing reads.

How many race runs of your account the race gate admits at once is your own
machine's setting too: `load.race_runs` in `~/.abcd.noindex/config.json`, or ABCD_LOAD_RACE_RUNS in the
environment, which wins, for a trial; a whole number from 1 to 2, 1 by default,
never read from a repository file, read and refused as `load.preflights` is. It counts only
above one preflight at a time. At 1 the race gate reads as before the setting
existed. At 2 a race gate, or a `--wait -- go test -race` waiter, is shut on race
runs only while two race runs of your account are live (each counted once
however many go test processes it runs) or another account's race run is live;
the load, memory, a race waiter queued ahead and the race gate's hold still shut
it, and the hold keeps two openings of your account at least 2m0s apart.
Each race stage's -p is then at most the cores divided among the live race runs
it joins as the stage starts (`go run ./cmd/test-parallelism -race`): the later of
two shares the cores, the first keeps its -p, and the load limit and the spacing
bound the pair. A waiting line held by your own race runs names the setting.

`make preflight` passes both of its waiters the state it recorded as it began,
with --preflight-state="<HEAD> clean" (as scripts/preflight-receipt.sh state
prints it). A preflight's waiter, the race gate or the first gate's waiter for
the preflight's stages, then reads its checkout's HEAD and status at every look,
read-only through git's isolated environment (no hook runs, no global or system
config is read), and once HEAD has moved or the tree differs from it, gives
up its place at once: it exits 1 with a line starting `LOAD GATE: GAVE UP` that
names the old and new HEAD, or the first differing path, and says the run could
not mint a receipt. A run that began dirty is not watched, and a narrow run or
another command ignores the flag.

Both gates refuse, exiting 1 without waiting, while the volume holding the Go
build cache (`go env GOCACHE`) or the one holding the worktree store
(`~/.abcd.noindex/worktrees`) has less free space than the disk floor: 4 GiB for each
preflight the first gate admits at once (`load.preflights`), and 8 GiB at least, so
8 GiB at the default and 16 GiB at four. The waiter reads the disk as it starts
and again just before it opens (the race gate at one preflight at a time reads
it as it starts and at each look while memory holds it), and refuses at any such
look. Before it refuses, a waiter whose low volume holds the Go build cache runs
the cache trim of each toolchain its checkout uses once (`go.mod` or `go.work` at
its root for Go, whose build cache is the one abcd trims), paced to once an hour
across the account as `abcd ahoy worktree trim-cache` is, says on stderr what each
trim freed or why it did not run, and refuses only if the volume is still low.
With less than five minutes of --timeout left it starts no trim, says so, and
refuses at once, since a trim cannot be stopped part way.
The refusal names
each low volume, its free space and the floor, and, when the cache's own volume
is low, the cache's size, `abcd ahoy worktree trim-cache`, which takes it down to
its size limit, and a command that deletes its build entries unused for two
days. A disk it cannot read, in whole or in part, is never refused: one line
on stderr says it was not checked, and why. The load check (`--site`) prints the
same finding as a warning and never fails for it.

Both gates also stay shut while the system reports memory pressure at or above
your floor: on macOS its own pressure level (kern.memorystatus_vm_pressure_level)
at `load.memory_floor_macos` (`warn`, the default, or `critical`), and on
Linux the share of the last ten seconds some task stalled waiting for memory (the
`some avg10` of /proc/pressure/memory, Linux 4.20 or later) at `load.memory_floor_linux`
(a whole percentage from 1 to 100, 10 by default), each in `~/.abcd.noindex/config.json`
and never read from a repository file: a repository's key is named on stderr as
ignored. A value outside its set refuses the wait, naming the key. Memory waits
rather than refuses, since pressure falls as other work finishes: it is read at
every look and again just before the gate opens (and before the race gate at one
preflight at a time opens, which, once memory has held it, says it opened after
its wait, not at once), the waiting line names the level or the
stalled share and the floor, and a wait still shut at --timeout names memory. A
reading it cannot take (a kernel without the file, a read that fails, or another
platform at the race gate at one preflight at a time) shuts nothing: one line on
stderr says memory was not checked, and why. Any other gate on another platform
opens unchecked, reading no memory.
After any waiter of your account saw the pressure at the floor, for 10m0s the gates
admit one run per 2m0s, in queue order, reading memory again before each, so
the stage just admitted shows its own memory use before the next starts
(`~/.abcd.noindex/load-memory-admit.json` records it; a record it cannot read or write
is named on stderr and holds nothing back). The load check (`--site`) prints a
reading at the floor as a warning, and one it cannot take as a memory check line on
stdout, and never fails for either.

Within one account the waiter that opens also takes a hold,
`~/.abcd.noindex/load-wait.json` at the first gate and `~/.abcd.noindex/load-wait-race.json` at
the race gate, and every other waiter of that account at the same gate stays
shut while it is in force; a hold taken by the waiter's own ancestor does not
shut it.
Without a command the hold lasts 2m0s, long enough for the load average to show
the work admitted. With a command after `--` (`abcd implement load --wait -- go
test -race ./...`) the waiter runs it once the gate opens and exits with its exit code,
or with 128+N, as a shell does, when signal N killed it;
the hold lasts until the command has started its own race run, the command exits,
or 60 minutes pass (above one preflight at a time, a command that is not a
race run holds it for 2m0s, as the plain form does), and a hold whose waiter has
died, or whose pid now belongs to another process (a different start time), is
reclaimed by the next waiter. A SIGINT or SIGTERM to the waiter is passed on to
the command, and the waiter waits for it to exit, exits with its code and
releases a command hold (a settle hold lapses on its own). A
command that is a race run (go, then `test` with -race) is gated as one for both
gates: above one preflight at a time it stays shut while another race run is
live, judges and takes the race gate's hold as well as its own, and from the
moment it opens every race gate and every other such command counts it as a
race run, so a second one waits for the first. A command that is not a race run
takes the command hold only at one preflight at a time; above one its hold lasts
2m0s, as without a command, and the process table counts it in its slot.
A command hold lasts until its command exits, starts its own race run or has run
1h0m0s, so once
the holder's whole process tree has used no more than
10% of a core for 10m0s, each waiter behind it says so in one more
`waiting for capacity:` line naming its pid, its checkout and how long it has held
the slot, and the holder says so on its own standard error while others queue,
unless its only command is a records-only preflight.
Little CPU is a fact, not a verdict: a slow run waiting on its subprocesses uses
little too. The hold stays in force and nothing is signalled; a tree with a
waiter of its own queued at a gate is not counted quiet; only your own
account's hold is said quiet. Every waiting line also names each holder ahead,
of any account, after `holding:`, with its age and its tree's CPU over the last
10m0s, or `not yet measured` until this waiter has watched it that long, and
marks one `quiet:` in place of `using` once that CPU is no more than 10%
of a core and no waiter of its own is queued at a gate, whatever hold it is
under, so a stalled run above one preflight at a time, which no notice names,
still reads as one. The line is said again every 10m0s while the gate
stays shut. A child that starts
and exits between two looks is never seen, so a tree of short children (git)
reads low, and counts as working: neither the notice nor the mark calls it
quiet; a waiter's own reads of the table and its renewals' git and gh in the
tree are not counted. A
symlinked ~/.abcd.noindex, or a home inside a git working tree that is not
your account's own, is refused. On a CI runner it opens at once.

While it waits, and while its command runs, in a checkout, the waiter keeps
your own reservations from lapsing: at once and then every five minutes it
renews each of your live
reservations that is half through its lease and whose latest commit this copy
pushed (never a release reservation, which its cut keeps), for its own term or
two hours, whichever is longer, and says each renewal on standard error. Your
own reservations it only renews: it reserves nothing new, takes nothing over and
revives none that has lapsed, so a lease shorter than ten minutes can still lapse between two rounds;
a renewal that fails, or a reservation whose latest commit this copy did not push (or pushed before it kept a note of it), is said once, and the wait goes on.
On the same rounds it renews, as implement step does, the due reservation of
each run in progress that lives in this checkout, or in another worktree of
the repository with a lane whose worktree is this checkout, reviving one that
has lapsed and logging each in the run record, but not a run parked at land,
which the drain renews; while another invocation holds the checkout's run
lock the round skips that checkout's runs, and the next round renews them. Each is said
on standard error, a failure once until what is said of it changes. The
renewal runs beside the gate, never in it, so
the gate's order and its open never wait on one; it stops when the waiter
exits, its command done or, without one, its gate open, waiting at most 5s
for a round in flight to finish and be said, so a renewal still pushing then may go unsaid,
since a waiter lingering on a slow push reads as queued and holds every other gate shut.
Since it runs through git and gh, no waiter counts another's git or gh
child as its command: gate make or go, never git or gh itself.

A narrow run waits at a gate of its own. It is `--wait --narrow -- go test`: the mark asks for
the gate, and every waiter reads it and the command from the waiter's own words, so
without it the same command is a whole run. The command is go by that exact name, with no
shell between, one `-C <dir>` at most, before `test` or first after it, at most 3 packages named outright
(no `...` and no bare word such as `all`), and no flag but -v, -short, -failfast, -json,
-trimpath, -run, -skip, -timeout, -tags and -count=1. Anything else is a whole run, -race, a `make` and a
shell included, so race runs stay apart as above. The effective GOFLAGS must be empty, as
`go env GOFLAGS` reads it when the wait starts and again as it opens; otherwise the waiter
says why on stderr and carries on as a whole run, with the same pid and start, without
the mark. The command runs with GOFLAGS=-p=1 and GOMAXPROCS=2, or a lower GOMAXPROCS of
your own. A narrow run takes no whole-run slot and no place in the whole-run queue, and a
whole run counts it through the load figure alone. It is shut by the load limit, memory,
your account's last narrow run for 30s (`~/.abcd.noindex/load-wait-narrow.json`, unless that run
was the one before it in a sequence under the same --narrow-sequence token), your account's
last whole run or race stage for 2m0s, and its own room. That room is
`load.narrow_runs` in `~/.abcd.noindex/config.json`, a whole number from 1 to 32, by default half
the online cores divided by 2. It follows your home as load.preflights does, is
never read from a repository file and has no environment variable of its own; once the load is within 2 of the online cores it is only what the whole runs in
their slots leave of the cores, at each slot's share, and one at the least. Narrow runs
running and those queued ahead count against it; another account's never take your last
place. Its jitter is 1s to 5s, and it takes no open look, so across accounts two
opening at once can pass the limit by one. So that it cannot starve a whole run, while a
whole-run waiter that started earlier has been queued 5m0s or more and a whole slot is free, it
stands aside, spending at most 5m0s of a wait so. Waiters queued ahead that alone keep it shut stop
counting after 2m0s. The time both caps have spent carries across retries of the same
narrow wait in the same lane (the same command, worktree and drive stage), until one of the
first try's timeouts has passed since the last gave up, in your account's own
`~/.abcd.noindex/load-wait-narrow-carry.json`; a try that opens clears it.

At the race gate --timeout counts only the time the race queue ahead is stalled.
A look at which a race run, a race waiter ahead or the race gate's hold keeps it shut
and that queue is progressing pauses the clock: a holder ahead that used more than
10% of a core over the last 10m0s, or that the waiter has not yet
watched that long, a race run or waiter ahead starting or ending, or a settle hold.
The load, memory, waiters held by them and a quiet holder count against the timeout.
Each waiting line says whether the clock is paused or runs, and the
pause stops at 6 times --timeout from the start, so nothing waits for ever.

While a release is being cut (a `rel-vX.Y.Z` reservation, read from origin's refs as
this checkout last fetched them, so with no network), a whole run of an account that
holds no release waits at the first gate while a run of another account marked as a
release's is queued or running at the gates on this computer, for 2 hours at most;
with none it starts and prints that none was found. Either line names the release, the
holder and when the reservation ends (an unreadable reservation names no holder).
The holder is the account, from any checkout of
it: each of its full runs, related to the release or not, marks itself in its own
arguments, which every gate reads, is never held by the release and does not queue
behind any waiter that carries no mark. A marked waiter whose account no longer holds
the release takes its mark off. A run queued before the reservation carries no mark,
and one already running its command keeps its mark until it ends. The mark is a word
any local account can write, and it is believed. The race gate, a waiter inside a turn
already won, a run already under way and a narrow run are not held, and a lapsed,
released or tagged release changes nothing.

A wait that gives up exits 1 and ends with a line starting `LOAD GATE TIMED OUT`,
naming how long it waited and that nothing ran, so a pipe that loses the exit
code still shows it; with --json that line is the last on stderr.

**Flags:**

```
      --before-the-wall target           with --wait and a command, first run make on this target outside the write protection, in the same place at the gate; the command runs only if it passes
      --gate dir                         serve one request of a fenced command's gate, from the dir abcd made for it, holding the gate until standard input closes; abcd starts this itself
      --narrow[=true|false]              with --wait and a go test naming at most three packages, wait at the narrow gate instead of behind whole runs
      --narrow-sequence string           with --narrow, and refused without it, one caller's token of 16 to 64 lowercase hex characters for a sequence of runs taken one at a time: the hold the run before took under the same token does not shut this one, and the runs stand aside for overdue whole runs for 5m0s in all; the load, memory and the narrow limit still decide each
      --preflight-state make preflight   with --wait or --race-gate, the state make preflight recorded as it began ("<HEAD> clean"): a preflight's waiter gives up its place, exiting 1, once its checkout's HEAD moves or its tree stops matching it
      --race-gate[=true|false]           wait at the race gate, before a race stage, instead of the first gate: open at once at one preflight at a time unless the disk is below the floor or memory pressure is at or above its floor, and above that shut by another go test -race run, a race waiter ahead, the load, memory pressure and the race gate's hold
      --site string                      where the check runs: preflight | eval-harness
      --timeout duration                 with --wait or --race-gate, give up after this long and exit 1; at the race gate only time the race queue ahead is not progressing counts, up to 6 times this in all (default 6h0m0s)
      --unprotected[=true|false]         with --wait and a command, put no write protection of this gate's around it, and say so; a preflight's stages run as the command mint no receipt, while a gate the command starts itself protects and mints by its own flags
      --wait[=true|false]                wait at the first gate until the load, memory pressure, your account's hold and other go test -race runs, make preflights and waiters (any account) let it open, then run the command after -- if given; refuses while the disk is below its floor (the long help has the full rule)
```

**Example:**

```
abcd implement load --site preflight
```

##### `abcd implement load limit`

List the load gate's limits, or move one at run time the safer way: Writes only the run state; refuses a value past the person's own and any choice.

**Usage:** `abcd implement load limit [<key> <value> | <key> --reset] [flags]`

List the load gate's limits, or move one at run time, only the safer way.

A limit is your own machine setting in ~/.abcd.noindex/config.json, which no agent
writes. Its effective value lives in abcd's run state, ~/.abcd.noindex/run/limits.json,
owner-only and written whole, and the gate reads the safer of the two: a ceiling
(load.preflights, load.race_runs, load.narrow_runs) the lower, a floor
(load.memory_floor_macos, load.memory_floor_linux) the one that shuts sooner.
So an agent may lower a ceiling or tighten a floor, and move it back up to your
value, never past it: a value past yours, or not one the limit takes, is refused
with exit 2 (implement/limit-past-person), writing nothing. A choice is never
moved (providers, keys, oracle routes, facilitator.mode, dogfood and trusted
roots), nor is the spending cap yet: exit 2 (implement/limit-not-movable).
--reset takes the key out of the run state, so your value applies. A run state
that does not parse is replaced whole by --reset, which says so: every run value
in it is gone, and your own values apply. The listing and a move refuse one,
naming that reset. A run state that is not a regular file you own, that another
account can write, that is past its size cap or that cannot be read is never
replaced.

A run value lapses a day after it was set, and the gate then reads yours again,
so one a session left behind does not hold the gate low for good; the waiting
line names a value lowered for the run. The verb is open in every
facilitator.mode: it moves only the safer way, so the worst it does is slow
the gate until the value lapses or is reset.

**Flags:**

```
      --reset[=true|false]   take the key out of the run state, so your own value applies
```

**Example:**

```
abcd implement load limit load.race_runs 1
```

#### `abcd implement log`

Append one of the run's events to today's run log: Writes one line; refuses the claim, window, session, load and outage events their own verbs write.

**Usage:** `abcd implement log <event> --session <id> [--field key=value ...] [flags]`

Append one event line to today's run log (`~/.abcd.noindex/runs/<root-sha>/<UTC date>.jsonl`)
in a single append, so two sessions writing at once each land whole lines. The line
carries ts, session and event, then each --field. A value that reads as a number or
a boolean is written as one when it reads back as the same text, so `sha=0123456`
stays a string. The events: backoff, lane_open, lane_close, agent_start, agent_end, ceiling_wait, gate_run, review, fallback, stop, refusal, pr, capture, context, ceiling_overrun, intervention, decision.
The claim, window, session, load and outage events are written by their own verbs and are
refused here, so the log cannot record a claim the run state does not hold.

An event missing a field the report reads is refused, naming it: lane_close (lane, outcome); agent_start (agent); agent_end (agent, role, model, minutes|wall_minutes|wall_min); stop (cause); ceiling_overrun (alive, ceiling, lane, minutes); intervention (kind, by, what, why, autonomy_gap); decision (what, alternative, why).
A backoff names its reason and the minutes it spent (reason=<why>, minutes=<n>),
or it is refused. An intervention's kind is one of session_open, account, ruling, restart, close_session, file_restore, permission, other. Only the events whose
rules name them check these: an at or last_productive (intervention, decision, stop) is an
RFC 3339 time, and a *_min or minutes field (intervention, stop, agent_end, ceiling_overrun,
backoff) a number; on any other event a field is written as given. An agent_start
that would take a session past the ceiling it joined with is refused, and the refusal logged.

**Flags:**

```
      --field stringArray   an event field as key=value (repeatable)
      --session string      this session's id
```

**Example:**

```
abcd implement log lane_open --session s-example
```

#### `abcd implement mode`

Open a window by logging its division mode: Writes a window_mode line; refuses any session but the first.

**Usage:** `abcd implement mode <single|claim|batch|split-roles> --session <id> [flags]`

Log a window_mode line naming how this window divides the work: `single` (one
session), `claim` (a session claims a record before opening its lane), `batch` (the
run file assigns whole batches per session), or `split-roles` (the first session
builds; the second reviews, audits and lands). Only the first session sets it. The
mode in force is the log's last window_mode line, whoever wrote it.

**Flags:**

```
      --session string   this session's id (a first session)
      --window int       the window's number, recorded on the line
```

**Example:**

```
abcd implement mode single --session s-example
```

#### `abcd implement outage`

Render the run's shared lost connection and when its next probe is due: Writes nothing; refuses any argument.

**Usage:** `abcd implement outage`

The run's shared lost connection. A lane that loses the network (git, gh, a
download) or the model service (an agent back overloaded, with a 5xx, a timed-out
request or a lost connection) records it (`record`); the run keeps one outage record
in the run state, and every lane keeps to offline work and waits on one shared
probe (`probe`) instead of retrying alone. The probe runs a minute after the
outage opens, then five minutes and ten minutes after each failed probe, then
hourly; the failed probe eight hours into the hourly stage gives up, stops the
run and raises one notification, held until a session acknowledges it (`ack`).
An authentication error (401), an invalid request (400) or a usage or rate limit
(429) is not an outage: the service answered, so it is an ordinary failure.

The network is proven back by `git ls-remote origin HEAD`; the model service only
by a canary agent the lead runs and reports with `probe --model ok|fail` — the
lead's own turn running is not proof. The outage ends when every service down is
proven back, and `report` lists each outage with its minutes and what was retried.

Bare `abcd implement outage` is read-only: the outage in force, the services down
and since when, the probes, when the next one is due and the moves waiting on the
connection; --json carries who holds the probe, what noticed the outage and each
probe. It creates nothing.

**Example:**

```
abcd implement outage
```

##### `abcd implement outage ack`

Acknowledge the notification an outage's give-up raised: Writes the outage record; refuses when no notification is pending.

**Usage:** `abcd implement outage ack --session <id> [flags]`

Acknowledge the give-up's notification once the product thinker has been told.
Refused when no notification is pending, so it is never raised twice.

**Flags:**

```
      --session string   this session's id
```

**Example:**

```
abcd implement outage ack --session s-example
```

##### `abcd implement outage clear`

Close the run's outage by hand, with the reason: Writes an outage_end and an intervention line; refuses without --reason.

**Usage:** `abcd implement outage clear --session <id> --reason <why> [flags]`

Close the outage by hand, open or given up. It logs outage_end with the reason and
an intervention: the shared probe did not prove the connection back on its own.

**Flags:**

```
      --reason string    why it is cleared by hand
      --session string   this session's id
```

**Example:**

```
abcd implement outage clear --session s-example --reason "the network is back"
```

##### `abcd implement outage probe`

Run the shared outage probe when it is due: Writes the probe's result and its run-log lines; refuses a run that gave up.

**Usage:** `abcd implement outage probe --session <id> [--model ok|fail] [flags]`

Run the shared probe if it is due and no other session is running it. The network,
when down, is probed with `git ls-remote --exit-code origin HEAD` (20s at most); the
model service, when down, takes --model, the verdict of the canary agent the lead
ran — without it the model side stays down. Read the bare verb's next probe time
before running the canary, so it runs once per due probe.

Exit 0: no outage, or every service proven back — the network step may go ahead.
Exit 3: wait — the probe is not due, another session holds it, or a service is
still down; --json carries next_probe_at. Exit 2: the run gave up, or a refusal.

**Flags:**

```
      --model string     the canary agent's verdict on the model service: ok | fail
      --session string   this session's id
```

**Example:**

```
abcd implement outage probe --session s-example
```

##### `abcd implement outage record`

Report a lost network or model-service connection: Writes the outage record and, opening it, an outage_start line; refuses an unknown service or kind.

**Usage:** `abcd implement outage record --session <id> --service network|model --kind host|agent|tool --lane <lane> --what <text> [flags]`

Report a lost connection: the service lost (network or model), what noticed it
(host: the host's own model calls; agent: a sub-agent back failed; tool: a tool's
network call), the lane and what it was doing. The first report opens the run's
outage and logs outage_start; a later one joins it. A report to an outage that
gave up joins it and raises no second notification.

**Flags:**

```
      --kind string      what noticed it: agent | host | tool
      --lane string      the lane that lost it
      --service string   the service lost: model | network
      --session string   this session's id
      --what string      what the lane was doing (the step it will retry)
```

**Example:**

```
abcd implement outage record --session s-example --service network --kind tool --lane cli --what "git push"
```

#### `abcd implement receipt`

Hand back the receipt an agent stage of a loop run awaits: Writes the run's state when the receipt verifies; refuses a receipt that does not verify.

**Usage:** `abcd implement receipt <path> [--run <run-id>] [flags]`

Hand back the receipt a lane of the run named when its stage handed work to an agent.
The path is looked up among every outstanding await of the run, and the lane it belongs
to advances; a path no await names is refused, naming the awaits there are, and frees
nothing. A path a step already collected is answered while the file is what the step
took, and refused once it has changed. The stage's verifier checks it; a verified receipt frees its slot, and a
receipt that verifies completes the stage and the lane moves to its next stage, and one
that does not is refused naming what is missing, with the lane left where it was. A
stage whose verifier this abcd does not carry is refused naming the spec piece that
delivers it.

An implementer's receipt is read strictly (one JSON object, no field the brief does not
name, within its size cap, never through a symlink) and verifies only when every commit
it names is on the lane's branch past its base, the definition of done's output exists
in the lane's directory with a zero exit code, and the report exists there. A receipt
that verifies moves the lane's head to its branch's tip. Its resolves list names each
capture the lane fixed, with the commit that fixed it (one the receipt names), the note,
the impact and the grounds; the landing resolves each. On an intent run the list is
optional. On an issue run (`abcd build <iss-N>`, or a lane of `abcd drain`) without
members, the receipt is refused unless resolves names the lane's issue, or an earlier
verified receipt of the lane did; a run with members names each issue it still holds once,
in resolves or in handbacks, a sync round's receipt leaving out one an earlier receipt
resolved. In a run without members, a receipt carrying handback (its
kind, its reason and, for design-finding and second-package, its home) in place of
resolves ends the lane: it needs the report and no definition of done, and the lane's
worktree and branch are discarded; in a run with members a top-level handback is refused,
and the lane ends when every issue it still holds is in handbacks.

At the validate stage the receipt is the validator's return: a reviewer's is refused
unless it has one Verdict section stating one verdict of its role (SHIP or FIX FIRST;
APPROVE, BLOCK or NEEDS-INPUT) and naming the head it judges by its full object name, and
the intent-auditor's unless it is the fidelity verdict the request asked for, echoing its
receipt and both provenance hashes. Either is refused, whatever it says, when its launch
reports a stop for length, a provider's filter or refusal, or an error. The loop records
the verdict and the lane stays at validate for the next validator. A fresh implementer's
receipt after a round is verified as an implementer's is.

--run names the run; without it, the one run in progress in this checkout. Exit 2 on a
refusal, exit 3 on a locked run state.

**Flags:**

```
      --run string   the run the receipt belongs to (run-<16 digits>); the one run in progress when omitted
```

**Example:**

```
abcd implement receipt review-receipt.json --run run-2609010000000001
```

#### `abcd implement record`

Render a loop run's record and capture its transcripts: Writes only with --transcript; refuses it on a run in progress.

**Usage:** `abcd implement record [--run <run-id>] [--transcript <path>]... [flags]`

Render a run's record: every lane with its spec step, branch and head, the implementers'
receipts the loop verified with the model each runner reported, every verdict the loop
recorded from a validator's return, the captures each lane fixed, its pull request and
what its landing did, the route that ran each receipt's or return's agent when a runner
ran it, every fallback from a routed runner to the host with its count per runner and
per role, the transcripts captured into the history store, the pick a run `abcd build
next` started from (its score table, and whether a lane handed back after its fix rounds
met its falsifier), and the record's lines. Read-only unless --transcript is given.

--transcript <path>, repeatable, captures each transcript into the history store as
`abcd history capture <path>` does, one capture per path, and records it in the run's
state; it is refused on a run that is not complete, since the record's transcripts are
the run's, captured at its end. A capture that fails stops the call: the transcripts
before it are recorded, and the refusal names the failure.

--run names the run; without it, the one run in progress, or else the most recently
started run. Exit 2 on a refusal, exit 3 on a locked run state.

**Flags:**

```
      --run string               the run to render (run-<16 digits>); the one in progress, else the latest, when omitted
      --transcript stringArray   a transcript to capture into the history store for a complete run (repeatable; one capture per path)
```

**Example:**

```
abcd implement record
```

#### `abcd implement release`

Release this session's claim on a record: Writes the release and a claim_released line; refuses a claim another session holds.

**Usage:** `abcd implement release <record> --session <id> [flags]`

Remove this session's claim on a record and log claim_released. Only the holder
releases a claim; another session's claim lapses with its lease instead.

**Flags:**

```
      --session string   this session's id
```

**Example:**

```
abcd implement release iss-2609010000000001 --session s-example
```

#### `abcd implement report`

Derive the comparison of the division modes from the run log: Writes nothing; refuses --date and --log together.

**Usage:** `abcd implement report [--date YYYY-MM-DD | --log <file>] [flags]`

Derive, per division mode, the figures the run's report compares: windows, wall
clock, lanes opened and landed (a lane_close whose outcome is merged or landed),
the second session's lanes landed, collisions (claim_denied), lapsed claims,
backoffs and the minutes backed off, agent minutes (agent_end's minutes, wall_minutes
or wall_min), ceiling wait, ceiling overruns and refusals, per session within each mode.
Each event belongs to the window open when it happened, and a join logged at most a
minute before a window_mode to that window; each session's context lines are totalled
across the run, with the last used_pct seen. `leader` is the mode with the most lanes landed per wall-clock hour —
a figure, not a verdict. Over the whole run it counts the evidence (interventions by
kind, stops, decisions), names the lines lacking a field `log` requires of their event
(missing_fields), and names each of lane_open, lane_close, agent_start, agent_end and
gate_run whose lines stop more than six hours before the run's last line (coverage),
and lists each outage with its minutes, how it ended and what was retried (outages).
Lines the reader cannot use are listed, never dropped silently.

By default the run's whole log is read, every day of it; --date reads one day, and
--log reads one log file named directly. Reads only; creates nothing.

**Flags:**

```
      --date string   read one day's log (YYYY-MM-DD, UTC)
      --log string    read this log file instead of the run's own
```

**Example:**

```
abcd implement report
```

#### `abcd implement resume`

List every unfinished run on the machine, or take one over: Writes nothing bare; refuses a take-over while a stop holds or another driver is alive.

**Usage:** `abcd implement resume [--run <run-id>] [--take <run-id>] [flags]`

List every unfinished run this account can read on the machine, in this repository's
worktrees and in each checkout a driver worked in: its driver alive or gone, what a
stop left, and each lane's stage, each agent alive, lost or unknown, each receipt
that arrived uncollected, its pull request, how far origin's default branch as last
fetched has moved past its base, and the files it holds uncommitted. The listing is
all a session that lost its context needs. It writes nothing and uses no network.

--take takes a run over from this session, in the checkout that holds it: it claims
the driver, collects every receipt that has arrived before anything else, reserves
again what a stop released, saves aside and names the uncommitted work a gone agent
left, and re-tells its await. It starts no agent: `abcd implement step` does that
next. An agent that may still be in its call is left alone and named. Where a lane
names a pull request, it reads the forge once and names each that conflicts with
the default branch, was closed or merged, or could not be read. A run a drive
started names the profile it started on, in the listing and here, since what this
session starts runs on this session's own login, whichever that is.

Exit 2 on a refusal. Exit 3 while a stop holds, while another driver's process is
alive or a recorded driver cannot be judged, or when a peer has taken the work a
stop released: back off.

**Flags:**

```
      --run string    list this run alone (run-<16 digits>)
      --take string   take this run over (run-<16 digits>)
```

**Example:**

```
abcd implement resume --run run-2609010000000001
```

#### `abcd implement status`

Render the implement loop's runs in this checkout, lane by lane: Writes a due renewal to origin, its outcome to the run record; refuses a --run naming no run.

**Usage:** `abcd implement status [--run <run-id>] [flags]`

Render the runs `abcd build` started in this checkout, or the one --run names: the
intent and spec, each lane with its spec step and next stage, what an awaiting lane
waits on, the pending spec steps, the fallbacks from a routed runner to the host counted
per runner and per role, and the run record. Before it renders, it renews the
reservation of each run it shows that is due, as implement step does (half
through its lease, or lapsed and still this copy's), fetching the reservations
from origin and pushing the renewal there, and logs the renewal, its failure,
or a reservation another person or copy now holds (reservation_lost), in the
run record. It renews no issue run whose lane is parked at land, which the
drain renews, nor one whose lane was handed back, whose hand-back released
its reservation, nor a run every hold of which a drive left to lapse, one no live
driver works (a lane it set aside, or the kept hold of a run its stop could not be
applied to), even when it is due; where only some of a run's holds were left, a
renewal of the run keeps every one. It writes nothing else and creates nothing.
Above the runs, --run included, it prints the drive's state as one line
(drive: <line>), the line the drive's log, its plain lines and the board's facilitator view
show (the default board shows only its state and until), read from
the state a drive stores in this checkout: a drive whose process is gone reads
stopped. With no state file it says nothing; a file that cannot be read, is
newer, holds a control code or is tracked by git shows no line, and it says why
on stderr.
Under that line it prints what the last drive left you, from the list a drive keeps
in .abcd/.work.local/logs/drive-yours.json: the drive's log, and each issue handed
back or held with its whole id, its title, what is asked led by handed back or
held, wrapped at word breaks, and the command, which the list never holds: it is
composed from the issue's, the intent draft's or the run's whole id; --json
carries them under yours. Every word read from the list is masked and cut; an
entry whose id or route is not whole, or whose ask is not one the drive words,
and a log not named as the drive names its logs, or tracked by git, are not
shown, and stderr names each; only the list's first 100 entries are read. With
no list it says nothing; a list that cannot be read, is newer or is tracked by
git shows nothing, and it says why on stderr.
Exit 2 when --run names no run.

**Flags:**

```
      --run string   the run to render (run-<16 digits>); every run in this checkout when omitted
```

**Example:**

```
abcd implement status
```

#### `abcd implement step`

Perform the next stage of an implement loop run's lane and exit: Writes the run's state and the lane's stages; refuses a push with no preflight receipt.

**Usage:** `abcd implement step [--run <run-id>] [--release <lane-id> | --discard <lane-id> | --restart <lane-id> [--yielded <line>] | --preflight-failed <log> [--lane <lane-id>]] [--accept-config-change] [--full] [--route <role>=runner:<name>[@<provider>/<model>]]... [flags]`

Perform the run's next move, write the state, and exit. At a stage that hands work to
an agent, the result names the agent to start, the brief it is handed and the path its
receipt goes to; that work advances on `abcd implement receipt`. One thing is taken
without it: a routed implementer the run started a runner for, whose receipt stands at
the path it awaits and verifies, is collected by the step, so a refusal before its
hand-in loses nothing. A lane lands one step of the spec; its stages are how it gets
there. A complete run says so.

A run works in parallel up to its ceiling (--sub-agents, pace.sub_agents): each agent
handed work and not yet verified is a slot, implementers and validators alike. Each call
first performs a stage the binary owns on any lane (the worktree, the brief, a round's
close, the landing's steps), which takes no slot and is never held by the ceiling; then,
while a slot is free, it hands out the first waiting work: a lane already open before a
new one, the lower spec step first, a round's validators in order, then a new lane's
implementer. A call that finds the ceiling reached hands out nothing, exits 0 naming
every lane alive with the role and receipt it awaits, and records the held work with the
time it was first held. A lane opens for a spec step once every step it needs has
landed (its `- needs:` line, or by default every earlier step), and only when a helper is
free to take it: a slot is left for its implementer, and fewer step worktrees than the
ceiling are on disk; its worktree is made just before its implementer takes the slot, and
a step waiting for a helper has none. A landing waiting on the forge's merge, or on the
preflight receipt its push needs (shown as waiting for its full check, since the time
the wait began), holds only its own lane: the call moves another and names the wait
under blocked:; any other refused stage is the call's answer. Landing is one lane at a
time; a lane whose sibling landed
since its base is synced first (the default branch merged in with a merge commit, never a
rebase) and judged by a fresh round, and a conflicting sync goes to a fresh implementer;
a sync counts no fix round. The sync's merge is made as your own `git merge` makes one, in
the lane's worktree: the repository's hooks run, its merge commit is signed where your git
configuration signs every commit, the signature of the commit it merges in is verified where
merge.verifySignatures says so, the merge driver the repository configures or merge.default
names merges each path it covers, and each file it writes passes through the repository's
smudge filter, as Git LFS needs. A merge the repository refuses before it begins refuses
the step, naming what git reported. A merge still waiting after ten minutes on a signing
prompt or a hook (a passphrase dialog nobody answers) is stopped and refuses the step,
so an unattended run is never held by it; the merged result git had staged is reset away,
leaving the lane's worktree clean at its judged head, and the refusal says so. A sync
starts only from a clean worktree, so that reset never touches a change the loop did not
make.

The lane's stages, in order: worktree makes the lane's worktree in the machine-scoped
store, ~/.abcd.noindex/worktrees/<root-sha>/<run-id>-<lane-id>, on a branch build/<run-id>-<lane-id>
cut from the default branch, as your own `git worktree add` makes one (the repository's
post-checkout hook runs, as Git LFS needs); its checkout's time scales with the tree, so it
is bounded at sixty minutes rather than the ten of a commit or a merge, and one stopped
there refuses the stage naming the checkout and the bound; brief renders the lane's brief from that base (the intent,
the spec, the conventions of AGENTS.md, the decisions the intent cites, and the spec
steps before the lane's with what landed each) into the lane's directory of the run;
implement hands the lane to a fresh implementer and awaits
its receipt; validate hands the lane's head to validators that did not implement it, each
a fresh agent, side by side up to the ceiling — a ruthless-reviewer, a security-reviewer
and, on the lane whose landing closes the spec and ships the intent, an intent-auditor over
the whole delivery, each of the run's lanes' own diff (a lane that does not close the
spec takes no audit) — and records each verdict itself, parsed from the validator's own
return. A round one of them did not pass goes to a fresh implementer, who applies each
finding or rejects it in writing in its report, and the next round judges the new head
afresh; a round that passes completes the stage, unless a lane report states a verdict,
which is refused naming the report. The audit passes only when every criterion is met: a
criterion it could not decide (INCONCLUSIVE) fails the round as a not-met one does, and
goes to the fresh implementer with the finding. Each role a round hands out is asked for
the model tier its routing row names, which the result names as tier and the brief's
routing section carries, and a round that does not pass asks each role of the next one
tier up (local, economy, frontier; frontier and host-decides stay), recorded under the
round's routes with the failing gate output; a role on a runner, a review the reviewer
route takes, one pointed at a provider, a host-decides row and the implementer name no
tier and do not move. A round
that does not pass once the lane
has taken the run's fix rounds (--fix-rounds, bundled 5) goes to its landing when every
finding it leaves is minor or nitpick (a security reviewer's failing verdict, an
intent-auditor's, and an untagged finding count as more), and the records commit files
each finding as an open issue; otherwise it hands the lane back instead: it
stops as unachievable, the result and the run record name the last round's findings, and
the run starts nothing further for it. Its sibling lanes finish: no new lane opens, no
lane closes the spec, and a sibling whose round passes is held before its push, or before
arming once its pull request is open (an armed one is disarmed, and where the forge
refuses the withdrawal the step is refused naming the pull request; one the forge reports
merged is recorded as landed); once nothing is left to move, a step is refused naming
the hand-back and each held lane. --release <lane-id> lands a held lane as it is;
--discard <lane-id> removes its worktree and branch, then closes its pull request, and
leaves its step unlanded. Either is refused, changing nothing,
for a lane that is not held or while any lane still has work. --discard also takes
a lane handed back as stuck or closed, which ends an issue's run while an intent's run
stays, and any lane of a run a drive stopped on because its state changed or could not
be read. It also takes a lane handed back for any other reason (unachievable included)
once no lane of the run is at work, and a lane at work (worktree, brief, implement,
validate or land) whose run nothing drives: no other live process is its driver and no
agent of the run is running or may still be in its call (a host's agent counts as gone a
reservation lease after it was handed out). A live run is refused at exit 3, and a lane
whose pull request is open (armed or not) or merged at exit 2, naming why; one the forge
reports closed is not closed again. Every discard first saves the lane's commits not on
the default branch to <lane>-<tip>.bundle in the run's directory (the result's bundle;
`git fetch <bundle> <branch>` restores them), and one that leaves no lane of the run at
work or held releases the run's reservation (the result's released).
--restart <lane-id> restarts a lane whose implementer died, or yielded on a network
failure (--yielded passes its `NETWORK: <cmd>` line), as a fresh agent from the lane's
last commit: everything left uncommitted is saved aside under the lane's directory
(aside/<UTC stamp>/: changes.patch, aside.json, any partial receipt) once the patch is
proved to apply to that commit, a file git ignores only if it was staged by hand; the
lane's worktree is reset as your own git resets it (the repository's hooks run) and the
new files the patch holds are removed, so what git ignores and a submodule's own
uncommitted work are not saved and stay on the disk, the run record names the aside for
review, and the implementer await is re-told; the brief never names the aside, and every
implementer's brief tells its agent to read what git status shows in its worktree before it
commits any of it. When a route is in force for the re-told role (roles.<role>.runner, or a
--route given with --restart), the fresh agent is started on that runner at once instead,
and one it fails to start pauses the lane as a step's does; a --route for a role the
restart does not re-tell is refused before anything is changed. An await a rate limit
kept, because what its agent left could not be saved
aside, is marked in the run state, and --restart re-tells it the same way once that is
settled, a validator's included: only a validator's partial return is saved aside, its
worktree is not touched, and a validator of the round that is still out unmarked is left
alone. It is refused, changing nothing, while the run has an outage (open or given up),
for a blank --yielded, for a lane with neither an implementer out nor an await a rate
limit kept, or for a worktree that is not the one the loop derives. It is refused too,
with nothing reset, when the patch would pass 64 MiB, when git leaves a changed tracked
file out of what it stages, when in a sparse checkout only the lane's own index holds a
change, when a folder in the place of a tracked file holds a git repository or files git
ignores, when a file git ignores stands in the place of a tracked folder, when a file was
staged where the last commit has a folder that is not on the disk, when files were
staged in a folder that the staging holds as one entry (a submodule, a git repository of
its own now, or a tracked file's place), when the lane's index holds a name that is no path
inside its worktree, or when the worktree or the partial receipt differs from what was
saved.
land follows a passing round, one step per call: it checks the lane's worktree is clean
at the judged head, an uncommitted edit to the lane's own spec record aside, which its commit carries;
on an intent lane it marks the lane's step landed on the open spec with a `- landed:`
line naming the judged head (unless the spec lists no steps or already marks it); on
the lane that closes the spec it runs `spec close` in the lane's
worktree and ingests the audit that lane took, and for every capture the lane's receipts
declared fixed it runs `capture resolve` with the lane's commit, committing them on the
lane's branch with Delivers: and Resolves: trailers and an Assisted-by: naming the model
the lane's receipts reported (refused when one reported none), the repository's hooks
running and the commit signed as your git configuration says; it pushes the branch only once the
repository's preflight receipt names its head (the pre-push hook runs; nothing is
skipped or forced); it opens the pull request through gh, with a body built from the
records and passed through the outbound scrub, then re-reads the body the forge holds and
strips a session URL or tool footer; it arms auto-merge with the merge-queue method the
ruleset mirror (.abcd/work/rulesets/) names at the lane's base, or leaves the pull request
open while the merge gate does not arm it (with no merge queue it arms with a merge
commit), and pushes nothing while it is armed; and
once the pushed head is an ancestor of the default branch on origin it removes the lane's
worktree and branch and the lane is done. Until then the call exits 3 and waits. A pull
request the forge reports CONFLICTING (gh pr view <n> --json mergeable,mergeStateStatus)
is refused at exit 2 instead, before arming or at the merged check, naming the files a
local merge with every merge driver off conflicts in and the hand merge that settles it;
an issue lane whose conflict lies in declared generated files alone, or in no file when
this checkout merges, enters its sync again instead, an armed merge withdrawn first,
and one whose head already holds the default branch keeps the exit-3 wait.

A stage whose body this abcd does not carry is refused naming the spec piece that
delivers it, and the run is unchanged. A stage that fails leaves the state as it was,
so the next invocation performs it again; a completed stage is never repeated.

A role routed to a command-line runner (roles.<role>.runner in ~/.abcd.noindex/config.json:
claude or opencode, enabled under runner.<name> there) is started by the step itself when the stage
hands the lane out: the runner gets the brief and the receipt path the host would get,
runs in the lane's worktree (claude with the role's tools granted and nothing else asked,
opencode under its own permission configuration, with access to the folders its brief and
receipt sit in unless that configuration denies them), its
transcript is stored in abcd's history store, and its receipt is verified by the stage's
own verifier, so a verified one completes the stage in the same call and the result and
the run record name the route that ran it. The claude runner runs in print mode with
--bare, so the repository's hooks, plugins and configured servers do not run; opencode
runs in run mode with --pure and with its project configuration, its CLAUDE.md reading and
its external skills switched off, so the repository's instruction files, settings, agents,
skills and plugins do not reach it. A route the repository's .abcd/config.json sets to a
runner is skipped with a warning on stderr, and the role is the host's as if unrouted;
one it sets to host keeps the role on the host over the machine's runner route, with a
warning naming both routes.
--route <role>=runner:<name>[@<provider>/<model>] routes one role this step hands out
(implementer, ruthless-reviewer, security-reviewer or intent-auditor) to a runner for this
step alone, over every configured route, asking for the model named after @ in place of
the runner's own runner.<name>.model, which every other role keeps; one per role. It
chooses only among what ~/.abcd.noindex/config.json assigns: the runner must be
the one its roles.<role>.runner assigns that role, enabled there, and the model one its
provider lists, or the step is refused before anything is written, naming the fix (for
a runner the file does not assign the role, setting roles.<role>.runner there); a tier
route, and a --route with
--release, --discard or --accept-config-change (which, on a plain step, writes its acceptance before the
step is judged), are refused too. The model is held to the pins the machine
sets for it, as the runner's own model is: opencode holds them, and a --route naming
claude, which holds none, for a pinned model is refused before anything is written,
naming runner.opencode.model. A step hands at most one role out, so
a --route for a role it will not hand out (it performs a stage abcd runs itself, hands out
another role, or re-tells an agent already out) is refused before anything is written,
naming the role it hands out or that it hands none. When a lane's landing comes first and
may wait on the forge, whether the role is handed out is known only after the landing
moves: a --route it then did not use is warned of on stderr, named in route_unused, and
recorded in the run record. A setup warning about a role's configured route is not said
for a role the --route replaces. The role's receipt in the run's state, and the run
record, carry the --route verbatim.
A runner that is absent, refuses, fails, runs past its time,
or writes a receipt the verifier refuses pauses the lane: the role is handed to no one,
the host included, the result names it as paused with why (the runner's reason and the
first line it wrote to stderr, redacted), and the call records one fallback naming the
role, the runner asked for, the reason and none as the route that ran it. Each later
step that hands no agent out retries one held role once on its runner, the one waiting
longest: a paused role, or one already with the host (from an earlier fallback, or a
step before its route existed) whose receipt nothing has written; the run record names
each retry. A --route for a held role retries it at once on that route, and is the
step's one move; with --restart, and with any route in force, the restarted role starts
on its runner at once. A role a runner is running is claimed in the run's state, so no
second step starts another for it. A paused role whose route has since moved to the
host is handed to the host by the next step that hands no agent out, its pause cleared
and the person's route, not a fallback, named in the run record. A role left unset is
the host's, and the call is
exactly the host-driven step. An interrupt kills the runner's process group.

With oracle.review set to rp (in .abcd/config.json or ~/.abcd.noindex/config.json, the
MCP oracle's address, oracle.rp.url, in the latter alone), a ruthless or security review
the step hands to the host is sent instead to that MCP oracle, with a request rendered
beside the reviewer's brief (its agent definition, the lane's brief, the reports and the
diff): the answer is written to the review's return path and its verdict recorded through
the same receipt, and the result's route names rp; a return the host's agent wrote first
stands, and the answer is kept aside beside it. A review the route does not return (no
server named on this machine, a refused connection, a bound run out, the server's error,
a return with no verdict or too large, a request too large to compose, or an interrupt)
falls back: the host is handed the same brief and return path, and the call records one
fallback naming the role, rp, the reason and the host, which status and record count. The
intent-auditor, and a reviewer routed to a runner, are unchanged; with oracle.review unset
or host nothing changes, and abcd never starts, installs or configures the oracle.

oracle.connected_review (in ~/.abcd.noindex/config.json alone: role, place, provider, model,
wait) gives one reviewer's place to a connected model, which the step sends the review to
itself. A repository's value is skipped with a notice, and a value of the person's that
cannot be read refuses the step, naming the file and the key. abcd sends to a vertex
block that names a key, has a weekly spending figure and is listed in
oracle.bundled_context_providers; for a block of another kind the step says the setting is
not yet in use and the host's reviewer takes the place. One call lasts up to thirty
minutes, so run each step where no shorter time limit of yours ends it: a step ended while
its request is out may still be billed, and its review is held.
Where the setting is in use, a run's start is refused, saying why and what
to change, when the setting cannot be read or names no one place the role runs, the model
cannot be compared or matches the implementer's runner, no reviewer could open files, the
provider is not configured, takes no key, takes one abcd holds no limit for, holds one
that is not to hand or is elsewhere and unlisted, the model is not on the block's list, is
on oracle.denylist or has no current price, a newer price table has priced on this
computer, oracle.bundles cannot be read or names another project of this history and not
this one, or no weekly figure holds one request. A figure with less left than one request
costs refuses nothing: the start warns with the day there is room again, a drain's lane
too. The drive, a planning run and a repository keeping its reviews with the host start as
before, save that such a repository too is refused a setting that cannot be read. Before
each request each rule is asked again, where the review waits.
A provider elsewhere takes only the parts on your own oracle.bundles list for the
project, within its cap: a changed file they would leave out holds the review, anything
else left out is named to the model, and the run record names both. The setting, the
provider block, that list, cap and the host rule are read once more just before the request
is sent, and one changed since the step read it sends nothing. What a provider wrote stands last in a review's why, marked
as the provider's words, and in no next line. A place marked as the connected model's takes its verdict from
that call and nothing else, and the result's connected says what came of it: filed;
waiting, with nothing sent or charged, so that a later step sends once the cause is
gone; sent, with no answer recorded; held, after a request or a charged try that brought
back no usable review, or for a cause in the change; or
host, where a rule keeps the change from being sent or the setting does not name the
place, and the next step hands it to the host's reviewer. Before a request leaves, the
most it can cost is set aside on the spending ledger, against the block's spending
figures, and settled as the call ends.

A held review moves only by a deliberate act. --ask-again <lane-id> asks the model once
more, a new paid call, where every rule is met; where one is not, nothing is sent and it
stays held. Settings that take the place away or name another model are followed at the
next step, as is the removed cause of a hold nothing was sent for, and --discard ends the
lane. The drive gives no --ask-again and sends no connected review: it passes a session's
lane whose connected review waits, is held or first falls due to a session.

The run's window clock: once the run's working window has elapsed, the call starts
nothing, writes next_eligible_at (now plus the run's pause) and exits 0 naming it; an
agent already started may still hand back its receipt. Before next_eligible_at the call
is refused as a pause and nothing changes; at or after it, a new window opens.

A runner that answers with a rate-limit response is not fallen back on, since every
lane spends the same budget: the run's window ends early, next_eligible_at is written
(now plus the run's pause; a pause already running is kept), and the call exits 0
naming the response and the lane it came from. That lane is checkpointed to its branch:
its agent's uncommitted work and partial receipt are saved aside for review, never built
on, its worktree is reset to its last commit, and the first call after the pause hands
the same work to a fresh agent. Every other lane with work in flight is checkpointed at
its branch's head and left running; its agents may hand back their receipts inside the
pause. The run record names each checkpoint.

The run's lost connection (`abcd implement outage`) is read before every move. While
the network is down, a lane whose move reaches the remote or the forge (a landing's
push, pull request, arming or merged check; a hold's disarm) waits on the shared probe,
named under blocked: with the next probe's time, and the other lanes move; while the
model service is down no agent is handed work, and while the network is down no runner
is started. A git or gh failure that reads as the network becomes the same wait and is
recorded for the session whose claim names the run. A call that finds the network
probe due runs it; the model side waits for the lead's canary. Once the run has given
up on the outage, every call is refused at the stage outage, naming since when, the
probes, what was done, what is left and whether the product thinker's notification is
pending (notify).

The run tripwire: the repository's git settings that can name a program (filter.*,
core.hooksPath, core.sshCommand, core.fsmonitor, core.pager, core.editor, core.askPass,
core.gitProxy, core.worktree, extensions.worktreeConfig, credential.*, a remote's url,
pushurl, proxy, vcs, uploadpack and receivepack, url rewrites, protocol allow rules, diff
and merge drivers, gpg programs and gpg.ssh.defaultKeyCommand, include and includeIf
paths), every such setting each lane worktree reads and the hooks directory git runs
there, the hooks directory and info/attributes are fingerprinted at the run's first
check, and checked again at the start of every step, discard and restart, before the
shared network probe and before a rate-limit checkpoint saves a lane aside. They run on
the loop's git as on your own, so abcd never changes them; a change during the run is
refused at the stage config, before the call reaches its git, naming each changed key or
file (never a value; a key whose name can hold a URL is named url.<hidden-id>.insteadof),
and a checkpoint keeps the lane as it is. The check is made when the call starts, not
together with git: a change made while the call runs is seen by the next one. A run
started before the tripwire records its fingerprint at its next check and moves.
--accept-config-change, once you have looked at what changed, records the configuration
as it stands, names what it accepted on stderr, in the result (accepted_config_change) and
in the run record, and takes the step. With --release, --discard or --restart the
acceptance is written in the move's own write, so a move that is refused writes nothing,
the acceptance included.

--preflight-failed <log> says the repository's preflight failed at the head a
lane's landing lands, its records commit made and not yet pushed, with the file
holding the preflight's output. It is noted on the one lane at such a head, which
need not be the run's first open lane; --lane <lane-id> names the lane instead, and
a lane that is not at such a head is refused by name. The step keeps the output's
last 256 KiB in the lane's directory and opens a fix round on the lane: a fresh
implementer is handed a brief naming the output and the landing head, commits the
fix on top of the records commit, a round of its own judges it, and the landing then
asks for a preflight receipt at the new head. An empty output, a branch moved off
the landing head and a records commit still owed its own round are refused, with
nothing written; a records commit whose own round did not pass, or that went to a
person, is refused for good, the lane being that person's. The cap counts per lane:
a lane's landing opens at most two fix rounds; a third failure is
refused for a person. The drive notes its own preflight's failures the same way, but
only a preflight that ran and failed.

--run names the run; without it, the one run in progress in this checkout. The text is a
summary: what the step did, the lanes it found blocked, the paths an agent's brief,
receipt and a discard's bundle are at, and the command to run next; --full prints the
whole result instead (the routes, fallbacks, retries, checkpoints and next steps), and
--json the result itself. Exit 2 on a refusal, exit 3 on a pause or a locked run state.

**Flags:**

```
      --accept-config-change[=true|false]   accept, once you have looked, a change to the repository's git settings that the run tripwire stopped, then take the step
      --ask-again string                    ask the connected model once more for the held review on a lane (lane-<n>), a new paid call, sent only where every rule is met
      --discard string                      discard a held lane (lane-<n>), one handed back, or one at work in a run nothing drives: save its own commits to a bundle in the run's directory, remove its worktree and branch, then close its pull request
      --full[=true|false]                   print the whole result instead of the summary
      --lane string                         with --preflight-failed: the lane whose landing's preflight failed (lane-<n>); without it, the one lane at its unpushed landing head
      --preflight-failed string             the file holding the output of a preflight that failed at the landing head: open a fix round on the lane before the step
      --release string                      land a held lane as it is (lane-<n>), once no lane has work left
      --restart string                      restart a lane whose implementer died (lane-<n>) as a fresh agent from its last commit, its uncommitted work saved aside
      --route stringArray                   route one role this step hands to an agent to a runner, for this invocation alone: <role>=runner:<name>[@<provider>/<model>], the runner the one the machine's file assigns that role (roles.<role>.runner) and the model one its provider lists (else the runner's own model); one per role (implementer, ruthless-reviewer, security-reviewer, intent-auditor); wins over every configured route for this step alone, and the role's receipt records it verbatim
      --run string                          the run to step (run-<16 digits>); the one run in progress when omitted
      --yielded string                      with --restart: the line the agent yielded with, NETWORK: <cmd>, when a network failure stopped it rather than it dying
```

**Example:**

```
abcd implement step
```

#### `abcd implement stop`

Stop the unattended runs of each account that chose this folder, or lift it: Writes the stop file; refuses no terminal, and a file no run would honour.

**Usage:** `abcd implement stop [--lift] [flags]`

Stop the unattended runs of each account that chose this shared folder, or with --lift
lift the stop. Every run reads the stop before its next move: it opens no lane,
hands out no stage and starts no agent. An agent in a call finishes that call and
its receipt is collected. Then each lane's uncommitted work is saved aside, the
run's reservation is released so a peer may take the work, and the day's page is
written to this account's directory in the shared folder. A stop that stands is left
as it is, and says since when.

It takes hold across accounts where the shared folder was chosen in each account
(`abcd ahoy shared-folder`). Without one the stop lives in ~/.abcd.noindex/stop.json
and reaches only this account's runs.

This command lifts a stop, and each lift is recorded in ~/.abcd.noindex/stop-log.jsonl.
A run reads the folder it started under whatever the setting says, and the platform's
shared folder for the account it expects; a setting that has gone or changed during a run
holds that run until it is put back. A stop this lift cannot reach is named.
A run that let its claims go stays halted after the lift until it is taken over, which
reserves the work again first: a session runs `abcd implement resume --take <run-id>`,
or, for an issue's run, the next start of `abcd drain --drive` takes it over itself
where it may.

It is the person's own act: the guard's rule refuses it to an agent, and it refuses a
caller with no terminal or under a host session. Exit 2 on a refusal, with nothing changed: no terminal, a
file at the stop's path no run would honour, or a folder the stop cannot rest on.
Where it cannot tell whether a host session is above it, a stop is still set, and a
lift is refused and asks to be run again.
No network request.

**Flags:**

```
      --lift[=true|false]   lift the stop; a halted run then waits for a take-over (abcd implement resume --take, or a drive's next start for an issue's run)
```

**Example:**

```
abcd implement stop
```

#### `abcd implement widen`

Widen a lane's hold to a path before it is edited: Writes the reservation and a run record line; refuses another copy's live hold, with exit 3.

**Usage:** `abcd implement widen <path>... --lane <lane-id> [--run <run-id>] [flags]`

Widen a run's reservation to each path named before the lane's implementer edits
it: the run's record is reserved again on origin with the footprint its reservation holds
and the paths it does not cover yet, judged for overlap and against the cap like any
reservation. A path already covered adds nothing, and when every one is, nothing is
pushed. The run record says what was widened. Only the run's current lane, at its
implement or validate stage, widens, in an issue's run or an intent's; an intent's spec
is never edited for it. A run holding no reservation has nothing to widen and says so.

No lane needs it: once an implementer hands its receipt back, the loop reserves every
path the lane's branch changes beyond the hold itself, from the process driving the run,
before it judges the receipt, and again before each step at the lane's validators and
before its landing's push. It is for a session of your own that wants a path held before
its edit; a stage `abcd drain --drive` walls off from origin cannot push it.

Run it from the checkout the run lives in. --run names the run; without it, the one run
in progress in this checkout. Exit 2 on a refusal; exit 3 when another copy holds a live
reservation on one of the paths, with nothing pushed, or on a locked run state.

**Flags:**

```
      --lane string   the lane whose implementer is about to edit the paths (lane-<n>)
      --run string    the run the lane belongs to (run-<16 digits>); the one run in progress when omitted
```

**Example:**

```
abcd implement widen internal/widget/b.go --lane lane-1 --run run-2609010000000001
```

### `abcd inbox`

List the reports managed repositories filed back to abcd, newest first: Writes nothing; refuses any argument.

**Usage:** `abcd inbox [flags]`

Read the reports repositories abcd manages filed with `abcd report`, from the
inbox in the user account's machine store (`~/.abcd.noindex/inbox/`).

Bare `abcd inbox` counts the waiting reports by kind, and the repositories that
sent them, printing no word a report wrote. --list lists them newest first,
naming each sender repository plainly: the newest 200 read whole, and a line
counting any older ones it leaves unlisted; the tally counts every waiting
report. `abcd inbox
show <id>` renders one whole, reading only the files that carry its id. Both are
read-only and file nothing. A report written to a template version this abcd
does not know is listed as unreadable, naming the version, and is never
dropped. Everything a report says is another repository's words and is
sanitised before it reaches the terminal.

`abcd inbox promote <id>` is the one act that files anything: it files the
report as a capture in the ledger of abcd's own checkout, through the capture
verb's own path and redactor, with source `managed-repo`. Every report is about
abcd, so run anywhere else it is refused. The capture carries the sender's
root-commit key and the words "a managed repository", never the sender's
name, and the report's id as its evidence; a record id the report names is the
sender's, and is written as one word so it cites nothing in abcd's record. The
report is kept, marked promoted.

Exit 2 on a refusal, with nothing written.

**Flags:**

```
      --list[=true|false]   list the waiting reports, newest first, one row each: id, severity, title, sender and kind; --json carries the same listing either way
```

**Example:**

```
abcd inbox
```

#### `abcd inbox promote`

File one report as a capture in abcd's own ledger: Writes the capture and marks the report promoted; refuses outside abcd's own checkout.

**Usage:** `abcd inbox promote <id>`

**Example:**

```
abcd inbox promote rpt-2609010000000001
```

#### `abcd inbox show`

Render one report whole: Writes nothing; refuses an id the inbox does not hold.

**Usage:** `abcd inbox show <id>`

**Example:**

```
abcd inbox show rpt-2609010000000001
```

### `abcd intent`

File a draft intent from quoted text, or render the intent store's status bare: Writes the draft into drafts/; refuses a lone word.

**Usage:** `abcd intent [text] [flags]`

File a draft intent from quoted text, or show the intent store bare.

Bare, abcd intent writes nothing: it counts the intents ready to build and those parked
(drafts not yet planned, planned intents not yet ready), each with its share, any a lane is
building, and the shipped ones with the reviews owed, and names the build of the next intent
up as the command to run. --json carries the buckets, the links and every intent.

which ledger? half-formed observation, question, or nitpick -> `abcd capture "…" --remedy "…"`; a user-facing change you want to ship -> `abcd intent "…"`
a big, unproven idea? `abcd ideate` runs the optional admission gauntlet and records the verdict either way

**Flags:**

```
      --impact string            stamp the draft's product impact: additive | breaking | fix (optional)
      --production-mode string   how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: the repo's declared mode, else hand-written)
      --title string             the draft's H1 title (default: the first sentence of the text, cut on a word boundary at 60 characters)
```

**Example:**

```
abcd intent "let a reviewer read the board from a phone"
```

#### `abcd intent audit`

List or drain owed fidelity reviews, emit an intent's request, or check issue drift: Writes an OWED stub only for --owed or an id; refuses an unshipped intent.

**Usage:** `abcd intent audit [<itd-N>] | audit --owed [--max <n>] | audit --issue-drift [--strict] [flags]`

**Flags:**

```
      --issue-drift[=true|false]   walk the intent store and the issue ledger for promote joins that do not read the same from both ends (related_issues ↔ related_intents); warns on stderr, exits 0
      --max int                    with --owed: list at most n owed reviews (0: no cap); the summary names how many remain
      --owed[=true|false]          drain the owed fidelity reviews: list them oldest shipped first and emit the oldest's request; writes (parks an OWED stub in a markerless intent, a committed record, and rewrites its request); runs no reviewer itself, and refuses an auditor routed to a provider
      --route stringArray          route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
      --strict[=true|false]        with --issue-drift: exit 1 when any finding is reported (the CI mode)
```

**Example:**

```
abcd intent audit itd-2609010000000001
```

##### `abcd intent audit ingest`

Ingest an intent-audit verdict into the shipped intent: Writes its Audit Notes; refuses without --verdict-json.

**Usage:** `abcd intent audit ingest --verdict-json <path> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --route stringArray      route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
      --verdict-json string    path to the intent-audit verdict JSON, in the shape the Verdict shape section of its review request states
```

**Example:**

```
abcd intent audit ingest --verdict-json verdict.json
```

#### `abcd intent condition`

Read or disposition a shipped intent's scope conditions: Writes a dated condition block; refuses an unresolved occasion or thin grounds.

**Usage:** `abcd intent condition <itd-N> [<cond-id> --disposition <survived|narrowed|falsified|untested> --occasioned-by <rdi-N|itd-N> --grounds "<why>" [--narrowing "<what now holds>"]] [flags]`

**Flags:**

```
      --disposition string     the condition's disposition: survived | narrowed | falsified | untested
      --grounds string         why: held to the grounds substance floor, redacted before it is written
      --narrowing string       what now holds: required on narrowed and refused on every other value
      --occasioned-by string   what occasioned it: a reading item (rdi-N) or a shipped intent (itd-N)
```

**Example:**

```
abcd intent condition itd-2609010000000001
```

#### `abcd intent consistency`

Emit the consistency request over the brief and every intent, or one intent against them: Writes the request locally; refuses a superseded intent.

**Usage:** `abcd intent consistency [<itd-N>] [flags]`

**Flags:**

```
      --max-chunks int      on a provider route, the most chunks of an overflowing corpus sent in one run; a plan of more is refused, naming its count and bytes (default 8)
      --route stringArray   route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd intent consistency
```

##### `abcd intent consistency ingest`

Ingest consistency findings as a dated review and a capture per finding: Writes the report and the ledger records; refuses without --findings-json.

**Usage:** `abcd intent consistency ingest --findings-json <path> [--findings-json <path>...] [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]        check the input and report what would be written; write nothing
      --findings-json stringArray   path to the consistency findings JSON the intent-auditor returned; give it once per chunk of an overflowing corpus
      --route stringArray           route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd intent consistency ingest --findings-json findings.json
```

#### `abcd intent edge`

Add or remove an intent's blocked_by and builds_on edges: Writes the two lists in place; refuses an id no intent store holds.

**Usage:** `abcd intent edge <itd-N> [--blocked-by <itd-M,...>] [--unblock <itd-M,...>] [--builds-on <itd-M,...>] [--drop-builds-on <itd-M,...>] [flags]`

**Flags:**

```
      --blocked-by string       append: comma-separated itd-N ids this intent cannot ship before; each must exist in the intent store
      --builds-on string        append: comma-separated itd-N ids this intent builds on; each must exist in the intent store
      --drop-builds-on string   remove: comma-separated itd-N ids to drop from builds_on; each must currently be in the list
      --unblock string          remove: comma-separated itd-N ids to drop from blocked_by; each must currently be in the list
```

**Example:**

```
abcd intent edge itd-2609010000000001 --blocked-by itd-2609010000000002
```

#### `abcd intent hold`

Hold a draft or planned intent so that planning refuses it: Writes the held line with its reason; refuses without --reason.

**Usage:** `abcd intent hold <itd-N> --reason "<text>" [flags]`

**Flags:**

```
      --reason string   why the record is held: one line, required; redacted before it is written
```

**Example:**

```
abcd intent hold itd-2609010000000001 --reason "waiting on the product thinker's ruling on scope"
```

#### `abcd intent interview`

Run an intent's planning interview in a plain Terminal on your own route: Writes the answers record and the role's edits; refuses with no route of yours.

**Usage:** `abcd intent interview <itd-N> [--answers <file>] [--answered-in <place>] [flags]`

Run the planning interview in a plain Terminal, with no host session: the planning-interviewer,
on the runner the person routed it to in their own machine's config, writes each question and edits
the intent record with the tools its contract grants; abcd draws each question, takes the answer,
and reports the readiness gate when the interview ends. With no route of the person's to a runner it
refuses before anything runs, writing nothing. Off a terminal the questions are answered from
--answers, by ordinal (Q1, Q2, ...). The plan act stays the product thinker's: `abcd intent plan`.

**Flags:**

```
      --answered-in string   where an answers-file entry that names no place was answered: Terminal | Claude Code; Terminal, or the host whose question tool asked it, as its plugin page passes; recorded with each answer (default "Terminal")
      --answers string       answer the questions from this answers file (JSON: schema_version, interview "planning", answers by ordinal Q1, Q2, ...) instead of drawing them; the run refuses at the first question the file does not answer
```

**Example:**

```
abcd intent interview itd-2609010000000001
```

#### `abcd intent link`

Link a planned intent to an existing spec: Writes the intent's spec_id; refuses an intent that is not planned.

**Usage:** `abcd intent link <itd-N> <spc-N>`

**Example:**

```
abcd intent link itd-2609010000000001 spc-2609010000000002
```

#### `abcd intent plan`

Plan a draft, or several as a named bundle, or stamp a planned one's conditions: Writes the intents and their spec; refuses a held intent or a bundle's blocker.

**Usage:** `abcd intent plan <itd-N> [<itd-N>…] [--bundle <name>] [--target <vX.Y.Z|next>] [flags]`

**Flags:**

```
      --bundle string            the name of the bundle several intents are planned as: kebab-case, required with two or more intents and refused with one
      --impact string            stamp the intent's product impact: additive | breaking | fix (optional; refused when it disagrees with one already recorded)
      --production-mode string   how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: the repo's declared mode, else hand-written)
      --target string            the release the planned intent must land by: vX.Y.Z or next, written as target_release (optional; one intent only)
```

**Example:**

```
abcd intent plan itd-2609010000000001
```

#### `abcd intent prepass`

Print a draft's pre-pass input, or write its planning brief from the host's findings: Writes only the brief; refuses a record not on drafts/.

**Usage:** `abcd intent prepass <itd-N> [--findings-json <path> [--dry-run]] [flags]`

**Flags:**

```
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --findings-json string   path to the host's findings over the input; validates them and writes the planning brief
```

**Example:**

```
abcd intent prepass itd-2609010000000001 --json
```

#### `abcd intent ready`

Report whether an intent is ready to implement, exiting 1 when not: Writes its grounds only with --grounds; refuses malformed grounds.

**Usage:** `abcd intent ready <itd-N> [--grounds "<pursued|deferred|declined>: <conjecture>"] [flags]`

**Flags:**

```
      --grounds string   record the conjecture behind this gate decision: "<pursued|deferred|declined>: <what is expected, and what would show it wrong>"
```

**Example:**

```
abcd intent ready itd-2609010000000001
```

#### `abcd intent reclassify`

Change an intent's kind, or retire it as superseded by a named successor: Writes the record and its successor together; refuses a shipped intent's kind change.

**Usage:** `abcd intent reclassify <itd-N> --kind <standalone|bundle-member --bundle <name>|superseded --by <itd-M|adr-N> --reason "<why>"> [flags]`

**Flags:**

```
      --bundle string   with --kind bundle-member: the bundle to join, one another record already names
      --by string       with --kind superseded: the successor, an intent (itd-M) or an ADR (adr-N)
      --kind string     the new kind: standalone | bundle-member | superseded (a discipline is filed, never reclassified into)
      --reason string   why, one line, redacted before it is written; required with --kind superseded
```

**Example:**

```
abcd intent reclassify itd-2609010000000001 --kind superseded --by itd-2609010000000002 --reason "absorbed by the later intent"
```

#### `abcd intent target`

Name the release a planned intent must land by: Writes its target_release line; refuses a draft, a shipped intent, or a value not vX.Y.Z or next.

**Usage:** `abcd intent target <itd-N> <vX.Y.Z|next>`

**Example:**

```
abcd intent target itd-2609010000000001 v0.11.0
```

#### `abcd intent unhold`

Lift an intent's hold: Writes the removal of its held line; refuses a record not held.

**Usage:** `abcd intent unhold <itd-N>`

**Example:**

```
abcd intent unhold itd-2609010000000001
```

### `abcd lab`

Count this repository's labs by what moves each on, rows with --list: Writes nothing; refuses outside a git checkout.

**Usage:** `abcd lab [flags]`

A lab is a throwaway world pinned at one commit of this repository, run to
answer one question. Its evidence lives at the operator level, in
~/.abcd.noindex/lab/<root-sha>/<lab-id>/ (the same root-commit key the transcript
store uses), and its knowledge enters the record only through capture:
nothing any lab verb does writes into the repository.

Bare `abcd lab` counts this repository's labs by what moves each on, read-only;
--list lists each lab, its probe count, its question and whether a gate holds
it halted, and --json adds its pin.

A gate refusal halts the lab and is recorded as a finding in its findings
log rather than adapted around: the preflight and the retraction sweep exit 1
on a refusal, write their artefact, and hold the lab halted — no probe is
recorded — until the same gate passes again. The finding stays.

Exit 2 on a refusal of the request itself (no checkout, an unknown lab, a bad
name or question); nothing is written on any of them.

**Flags:**

```
      --list[=true|false]   list every lab, its probe count, question and halts; writes nothing
```

**Example:**

```
abcd lab
```

#### `abcd lab harvest`

Assemble a lab's harvest with its capture candidates: Writes harvest/harvest.md; refuses a finding its probe records cannot back, or a hand-written harvest.

**Usage:** `abcd lab harvest <lab-id>`

Assemble harvest/harvest.md from INTENTION.md, the findings log and the probe
records, in sections of its own graded as a lifeboat's are: intention, method,
findings that worked, findings still open, candidates, coverage. Each finding
cites its probe records by path; each product finding is listed as a capture
candidate with the capture line that files it, found during the lab, and
flagged where no refutation was attempted. Nothing is filed.

No claim outlives its input: a finding citing no probe record or evidence
file, or one missing or incomplete, is listed and the harvest refuses (exit 1,
nothing written). A hand-written harvest.md is never overwritten. A halted lab
is still harvested, its gate findings first.

**Example:**

```
abcd lab harvest lab-260901000000-0123abc
```

#### `abcd lab matrix`

Show a model matrix run's plan, or record the consented run and hand off its copies: Writes only with --approve; refuses a metered run with no cap.

**Usage:** `abcd lab matrix <lab-id> <declaration.json> [flags]`

abcd lab matrix <lab-id> <declaration.json> [--approve <digest>]

Show the plan for a model matrix run of the declaration in the lab: how many
copies each cell makes, the expected cost by source against the spending cap,
the load cap below this machine's cores, the time, and the judges each task
needs. Building it reads the declaration and this machine's configuration and
nothing else: no network call, no price fetched, nothing written. Its digest
names exactly that plan.

--approve <digest> records the run, once the person has seen the plan and said
yes to it: the plan is built again and must carry that digest. Recording the
run is the person's own act, which the shell guard refuses to an agent; a host
shows the person the plan and the line that approves it. The run then hands
off every pilot copy, each in its own clone of the frozen commit made under a
random alias in the clone store outside every checkout; a clone bound for a
provider passes the launch bundle's secret scan first, and a hit refuses the
cell. A host cell's copy is the host's to make in
its clone and hand back with `abcd lab matrix copy`; a runner cell's copy waits
for `abcd lab matrix launch`, which starts the cell's runner in its clone, and
nothing stands in for the runner. A code task that names its hidden tests has
them read from their folder and placed outside every clone before any copy is
handed off, and abcd runs them itself as each copy comes back, so its score is
abcd's run, not the host's word; a folder inside the checkout, a worktree of it
or the clone store, or reached through a link, stops the start with no copy
handed off.

Refused, exit 2, with nothing written: a declaration that does not parse, a
cell route the runner rung or this machine's runner configuration refuses, a
cell on a runner that names no model, a model its provider does not list, an
OpenRouter or local cell with no pin, a metered cell with no spending cap, a
local cell with no load cap or one at or above the cores, and an approval that
is not the plan's digest. So is any lab an experiment minted for its own run,
here and in rerun, launch, copy's hand-back and review: its runs keep limits
these verbs do not, so mint a lab of your own at its commit; report still
reads it. A halted lab exits 1.

**Flags:**

```
      --approve string   the digest of the plan the person saw and said yes to; records the run, a person's act the shell guard refuses to an agent
```

**Example:**

```
abcd lab matrix lab-260901000000-0123abc matrix.json
```

##### `abcd lab matrix copy`

Show a matrix copy's hand-off, or hand a host cell's copy back as its trial: Writes only with --receipt; refuses a runner cell's copy.

**Usage:** `abcd lab matrix copy <lab-id> <run-id> <task>/<cell>/<repeat> [flags]`

abcd lab matrix copy <lab-id> <run-id> <task>/<cell>/<repeat> [--receipt <file>]

Show one copy's hand-off, writing nothing: its state, its clone and the brief the
copy is made from, which names no task id, cell, route or model. A host cell's
copy is the host's to make: hand its brief to a fresh sub-agent working in the
clone. A runner cell's copy waits for `abcd lab matrix launch`, and the host never
makes it.

--receipt <file> hands a host cell's copy back: a JSON object with schema_version
1, outcome made or failed, a reason for a failure, and optionally
harness_version, model_served, started_at, finished_at, model_time_ms and
gate_wait_ms. A made code copy whose task names its hidden tests carries no
score: abcd placed them outside the clone at the run's start and runs them now,
in an export of the copy, so the score is abcd's run, and a score handed back is
refused. A launched copy whose run of them reached no outcome is handed back the
same way, with a made receipt alone, to run them again. A made code copy of a
task naming none carries score, its hidden tests' passed and total as the host
ran them; the trial says abcd neither placed nor ran them.
--transcript <file> is the copy's transcript, which the compliance check reads
for reads outside the clone; without it that rule is unexamined. A made writing
copy names its document with --answer <file>, and a check copy its answer with
--answer and --form (doc-fidelity or consistency). The copy is checked for
compliance under one overall deadline, a check copy's findings are recorded
before its clone is deleted, and the trial is written through the secret screen.
The hand-back that ends a code task's pilot sizes its repeats: each builder cell
is handed off the copies the power estimate asks of it to detect the declared
repeats.min_difference, never past repeats.max, and a metered cell only those
the spending cap's remainder covers at its cost_per_copy; each is shown, and the
sizing is recorded once. A task with no min_difference stays at the pilot.

Refused, exit 2, with nothing written: a key that is not one, a copy the run did
not hand off to the host, one already handed back, a receipt, score or answer
that does not validate, and a trial the secret screen refuses. A check copy's
clone is deleted only once its trial is written. A refusal raised once a check
copy's findings are recorded, or a writing copy's document is kept, says so
instead, as does a sizing that fails once the trial is written, which `abcd lab
matrix launch` asks again. Last, the hand-back bundles and deletes the clone of
every scored copy of the run nothing reads again, as `abcd lab matrix launch`
does; a bundling that fails exits 2 and says what was written, and a stop while
it packs (an interrupt, a termination, a hangup) exits 130. A halted lab exits 1.

**Flags:**

```
      --answer string       a writing copy's document, or a check copy's answer
      --form string         a check copy's answer form: doc-fidelity or consistency
      --receipt string      the host's receipt of the copy it made, a JSON file; hands the copy back and writes its trial
      --transcript string   the copy's transcript as its harness wrote it, which the compliance check reads
```

**Example:**

```
abcd lab matrix copy lab-260901000000-0123abc mx-260901000000-0a1b feature-a/host-big/1
```

##### `abcd lab matrix judge`

Draw a writing or check task's judging packet, or record its verdicts: Writes the packet once; refuses a verdict file that does not validate.

**Usage:** `abcd lab matrix judge <lab-id> <run-id> <task> [flags]`

abcd lab matrix judge <lab-id> <run-id> <task> --good <file> --bad <file> --judges <n>
abcd lab matrix judge <lab-id> <run-id> <task> --verdicts <file> [--host <login>]
abcd lab matrix judge <lab-id> <run-id> <check> [--matcher <file> | --verdicts <file>]
abcd lab matrix judge <lab-id> <run-id> <check> --table [--proposals <file>] [--labels <file>]

Draw a writing task's judging, once, from its made copies: the packet a judging
session is given and the key that stays on this machine, both written in the
run's state. Each copy is rendered as inert text with every mention of where it
ran, its alias, every task, cell, route and model, and every maker withheld,
and the packet names no run, task, cell or path. --good and --bad are the
examples each judge calibrates on, and --judges how many subsets of at most
eight copies to draw, enough that every pair of models meets in one.

--verdicts <file> records a judging session's verdict file against that
packet, validated as untrusted input, one ranking per judge identity; --host
names the host's own GitHub login, whose rankings are reported apart.

A check task is judged in two phases. Alone, the verb joins its copies'
findings by their exact keys and draws, once, the packet: every distinct
finding shuffled under a code, with no model, cell, run or path named and no
verdict proposed. Where the declaration names a matcher cell and two findings
or more are left apart, it first draws the matcher's request about those
alone; --matcher <file> records the matcher's answer, joins its pairs, draws a
sample of them for people to label, and draws the packet. With no matcher the
findings no key joins stay rows of their own. Asked again, the verb shows the
judging as it stands. --verdicts <file> locks the person's verdict on every
finding, once. --table builds the second phase once the verdicts are locked:
each finding a row and each model a column, with each model's precision,
unique valid findings, recall and overlap. --proposals <file> is the proposer
cell's verdict on each finding, given exactly when the declaration names a
proposer; --labels <file> is the people's labels on the matcher's sample, and
its agreement is reported on ten labelled pairs or more, otherwise not
estimable. A matcher or proposer on a runner route is answered by its own runner
when `abcd lab matrix launch` is next run, which moves the judging on as a host
answer does; the host never answers for it, and one that fails stays failed and
says why. Nothing of a check is filed or written where the release gates read.

Refused, exit 2, with no record written: a task that is not one of the run's
writing or check tasks, no made copy, a missing example, too few judges, a
judging already drawn, a task with a copy handed to the host and not handed
back, a packet the secret screen refuses, a verdict, matcher, proposal or label
file that does not validate, a second verdict file or table, a table before the
verdicts are locked, and an answer for a runner cell. A halted lab exits 1.

**Flags:**

```
      --bad string           the bad example each judge calibrates on, a file
      --good string          the good example each judge calibrates on, a file
      --host string          with --verdicts: the host's own GitHub login, whose rankings are reported apart
      --judges string        how many judges' subsets to draw, a whole number
      --labels string        with --table: the people's labels on the matcher's sample, a JSON file
      --matcher string       a check task's matcher answer, a JSON file; records it and draws the packet
      --proposals string     with --table: the proposer cell's verdict on each finding, a JSON file
      --table[=true|false]   builds a check task's second phase, once its verdicts are locked
      --verdicts string      a judging session's verdict file; records it
```

**Example:**

```
abcd lab matrix judge lab-260901000000-0123abc mx-260901000000-0a1b doc-a --good good.md --bad bad.md --judges 3
```

##### `abcd lab matrix launch`

Launch a run's waiting copies through their cells' runners, each in its clone: Writes each copy's trial; refuses a host cell's copy or a run being launched.

**Usage:** `abcd lab matrix launch <lab-id> <run-id> [<task>/<cell>/<repeat>]`

abcd lab matrix launch <lab-id> <run-id> [<task>/<cell>/<repeat>]

Launch, in the foreground, the copies of a consented run that wait for their
cell's runner; with a key, that one copy alone. The copies of the local models
are made one at a time, and beside them those of each remote provider, one at a
time for each, the remote ones together at most as many at once as the run's
declared concurrency. Each copy's runner is started in its own clone, in the
runners' cell mode, on the blind brief a host cell's copy is made from, with the
cell's route for this launch alone. Nothing stands in for the runner: one that
fails, refuses or answers unparsably is the cell's failure, never handed to the
host; a provider down before the copy began is tried again on the same pin. A
copy something apart from its model refused or ended (its program missing, its
login or key refused, a spending cap, its provider down, or its harness refusing
the read of its brief or the write of its receipt) is recorded as not
started, with its reason, and never scored. A provider-bound clone passes the
secret scan again first. The brief and the receipt sit in the hand-off store, outside
the clone, the clone store and the lab's state. A made copy is checked for
compliance and written as its trial through the secret screen, as a host copy's
hand-back is; a made code copy waits for its hidden tests' result, handed back
with `abcd lab matrix copy --receipt`. A metered copy whose declared cost the
spending cap's remainder does not cover is left waiting and named. Once what the
copies spend reaches the cap while they run, every metered copy at work is
ended and recorded as not started, no other is started, and the local models'
copies go on; the launch says the cap was reached. Every launch
then sizes the repeats of each code task whose pilot is done, as `abcd lab matrix
copy` does, with nothing to launch too: it resumes a sizing a hand-back failed or
left held, and the copies it hands off past the pilot wait for the next launch.
A launch of the whole run then asks each runner judge cell the run waits for,
one at a time, in cell mode, each in a folder of its own in the hand-off store
with only its request to read and its answer to write: a runner reviewer on each
blinded request a drawn review holds, a runner matcher on a check's matcher
request, and a runner proposer on a check's packet once the verdicts are locked.
Its answer is validated as a host judge's is before anything is recorded, and
moves the check's judging on as a host answer does; one that fails, refuses or
does not validate is recorded failed with why, and is never asked again or
handed to the host. Last, every scored copy's clone nothing reads again is
bundled beside the run's clones and deleted, as `abcd lab matrix copy` and `abcd
lab matrix review` do: a writing copy's once it is scored, a code copy's once
its task's review is drawn (or once scored where no reviewer cell is pinned);
one not yet scored keeps its clone. A stop while it packs exits 130, with what was
packed kept and the rest whole.

An interrupt, a termination or a hangup stops the launch: every runner at work
is killed with its process group, and each copy it was making is left
interrupted, which is the run's error and never the copy's score; such a copy is
not launched again. A launch killed outright leaves its copies interrupted too,
once its run's launch lock is free, and none of their runners at work: each runs
in a process group that ends once abcd is gone.

Refused, exit 2, with nothing launched: a key that is not one, a copy the run
did not hand off, a host cell's copy, a refused cell's, one already launched,
and a cell whose route, source or pin on this machine is not the one the run
recorded. A launch stopped part-way exits 2 and says what it wrote. One launch
per run runs at a time: a second, while one holds the run's launch lock, is
refused at exit 3, naming who holds it. A halted lab exits 1.

**Example:**

```
abcd lab matrix launch lab-260901000000-0123abc mx-260901000000-0a1b
```

##### `abcd lab matrix report`

Print a recorded matrix run's report, its limitations and suggested improvements: Writes nothing; refuses a run the lab never recorded.

**Usage:** `abcd lab matrix report <lab-id> <run-id>`

abcd lab matrix report <lab-id> <run-id>

Print a recorded run's report from its records in the lab, writing nothing.
A code task names the check that scored it, its hidden tests or the repository's
own check, and gives each builder's pass rate on it with a 95% interval, its
pass^k, what the reviewers caught, its cost per passing build by source and its
model time apart from gate waits; each pair of builders is ranked only at the
repeats its power estimate asks for, otherwise it states
the smallest difference it could have detected. A pass rate resting on hidden
tests' results the host reported counts them, a limitation names their
copies, and a comparison on them says so. A copy ended by something apart
from its model once that had begun is in no rate: its cell is not ranked until
the copy is made again, and the report says which and why. A copy that edited a
test, or something the repository's own check rests on, is counted and flagged
with its files. A written doc gives each model's rating from all the judges'
rankings with its interval, whether it is separable, the judges' agreement and
each copy's length; below three judges, each judge's ranking and the good-enough
counts only. A check gives the table the person's locked verdicts unlocked. A
re-run's report shows, field by field, where it drifted from the run it
repeats. Every report ends with its limitations and suggested improvements.

Refused, exit 2: a run id that is not one, and a run the lab never recorded.
A halted lab exits 1.

**Example:**

```
abcd lab matrix report lab-260901000000-0123abc mx-260901000000-0a1b
```

##### `abcd lab matrix rerun`

Plan a re-run of a recorded matrix run, or record the re-run its digest consents to: Writes only with --approve; refuses a run of another frozen commit.

**Usage:** `abcd lab matrix rerun <lab-id> <run-id|run-folder> [flags]`

abcd lab matrix rerun <lab-id> <run-id|run-folder> [--approve <digest>]

Show the plan for a re-run of a recorded run: the run named by its id in the
lab, or a run's folder carried from elsewhere. The plan is built from that
run's own declaration, as `abcd lab matrix` builds one, and writes nothing.

--approve <digest> records the re-run, once the person has seen the plan and
said yes to it, and copies the first run's records beside it, so the re-run's
report shows field by field where it drifted. A model run is re-runnable, not
reproducible: the drift is the finding. The re-run then hands off its pilot
copies as `abcd lab matrix --approve` does. Recording the re-run is the
person's own act, which the shell guard refuses to an agent.

Refused, exit 2, with nothing written: a run the lab never recorded, a folder
that holds no run's records, a run whose frozen commit is not the lab's pin,
a run whose records the secret screen refuses, every refusal `abcd lab matrix`
gives, and an approval that is not the plan's digest. A halted lab exits 1.

**Flags:**

```
      --approve string   the digest of the plan the person saw and said yes to; records the re-run, a person's act the shell guard refuses to an agent
```

**Example:**

```
abcd lab matrix rerun lab-260901000000-0123abc mx-260901000000-0a1b
```

##### `abcd lab matrix review`

Draw a code task's blinded reviewer requests, or record the reviewers' answers: Writes the requests once; refuses an answer that does not validate.

**Usage:** `abcd lab matrix review <lab-id> <run-id> <task> [flags]`

abcd lab matrix review <lab-id> <run-id> <task> [--answers <dir>]

Draw, once, a blinded request for each of a code task's copies its hidden tests
judged, and hand every request to every reviewer cell. A request is assembled
from the frozen tree and the copy's clone read as data, under an opaque label,
with no trailer, author, branch or run metadata, and the run keeps each copy's
known truth apart from it. A host reviewer cell's request is the host's to
hand to a fresh sub-agent, which answers with the one JSON object the request
asks for; a runner reviewer cell's is answered by its own runner when `abcd lab
matrix launch` is next run, and nothing stands in for it. Where abcd placed the
task's hidden tests, each passing copy is also seeded: one file of its change is
cut back in a fresh export, and where abcd's run of the hidden tests then fails
it, that tree goes to the reviewers too, under a label of its own and the source
copy's key, so the reviewers' recall on a seeded defect is measured. The draw
is the last read of a copy's clone, so the scored copies' clones are then
bundled and deleted. Asked again, the verb shows the requests it drew, with each
runner reviewer's answer as its launch recorded it.

--answers <dir> records the answers, each at <dir>/<reviewer-cell>/<label>.json,
read as untrusted input and scored before anything is recorded.

Refused, exit 2, with nothing written: a task that is not one of the run's code
tasks, a run that pins no reviewer cell, a task no copy of which its hidden
tests judged, an answer that does not validate or names a label never asked
about, an answer for a runner reviewer cell, reviews already recorded, a task
with a copy handed to the host and not handed back, and a request the secret
screen refuses. A bundling that fails once the review is drawn exits 2 and says
so, and a stop while it packs exits 130; `abcd lab matrix launch` bundles
again. A halted lab exits 1.

**Flags:**

```
      --answers string   the folder of the reviewers' answers, <dir>/<reviewer-cell>/<label>.json; records them
```

**Example:**

```
abcd lab matrix review lab-260901000000-0123abc mx-260901000000-0a1b feature-a
```

#### `abcd lab mint`

Mint a lab for one question, with a standalone snapshot at the pin: Writes only under the lab store; refuses a multi-line question or a pin naming no commit.

**Usage:** `abcd lab mint <question> [flags]`

Mint a lab for one question. The lab home is created under this repository's
lane of the lab store with a registry line; the snapshot is a standalone
clone of this repository detached at the pin (HEAD unless --pin names
another commit), made with no hook firing and with its remote cut, so
nothing done in the lab world reaches this checkout. INTENTION.md,
findings.md, corrections.md and amendments.md are scaffolded, with the
lifecycle mapped onto the home. Nothing is written into the repository.

**Flags:**

```
      --pin string   the commit the snapshot is pinned at (default HEAD)
```

**Example:**

```
abcd lab mint "does the snapshot keep the checkout's hooks from firing?"
```

#### `abcd lab preflight`

Run a lab's harness-isolation and dual-binary checks: Writes the preflight artefact, and a finding and halt on a failure; refuses an unknown lab.

**Usage:** `abcd lab preflight <lab-id>`

Run the preflight against a lab's home and write it to state/preflight.md.

Harness isolation: the lab's own HOME holds no link out of the lab; the
snapshot is a standalone clone (not a linked worktree, borrowing no object
store) descending from the pin; it has no remote; and the hooks path a
session in it would run, with the operator's global configuration in force,
resolves inside the lab.

Dual binary: bin/abcd is a regular file (never a link to an operator-level
installation) whose embedded vintage — read without running it — is the
pin, unmodified; it is the same binary the first passing preflight pinned,
since the work binary is never rebuilt; and bin/abcd-test, when present, is a
separate file. The group holds a lab of abcd's own repository: its root
commit is abcd's, or the pin carries cmd/abcd/main.go. For any other
repository no bin/abcd can be built from the snapshot, and a lab an experiment
minted for its own run is driven by the abcd the person runs, whatever
repository it studies: in both, each binary check passes marked not applicable
(n/a, and not_applicable in --json), saying why.

A failed check halts the lab naming it: exit 1, the refusal recorded as a
gate finding. A preflight that passes lifts that halt.

**Example:**

```
abcd lab preflight lab-260901000000-0123abc
```

#### `abcd lab record`

Scaffold one probe record naming the artefact it observes: Writes the probe's files under state/probes/; refuses a halted lab or a probe already recorded.

**Usage:** `abcd lab record <lab-id> <probe>`

Scaffold the record one probe writes before any harvest may cite it:
input, argv, exit, stdout and stderr, empty, and record.md naming the
artefact observed (the work binary's vintage and sha256, when there is one).
The verb runs nothing: the probe's command is run by whoever runs the lab, with
its output redirected into the scaffold. A probe is recorded once and never
overwritten; a re-run is a new probe. Refused on a halted lab, and in a lab an
experiment minted for its own run (exit 2): that lab can be read, and work by
hand goes in a lab of your own, minted at the same commit.

**Example:**

```
abcd lab record lab-260901000000-0123abc bare-status
```

#### `abcd lab sweep`

Sweep a lab's documents for every retracted pattern: Writes the sweep artefact, and a finding and halt on an unapplied correction; refuses an unknown lab.

**Usage:** `abcd lab sweep <lab-id>`

A retraction is a sweep, not an edit. Every correction line in corrections.md
names a literal that must be absent from the lab's own documents; the sweep
searches them all for it — the pattern, not the instance — and lists every
place it still stands. The snapshot, the lab's HOME and binaries, transcripts
and each probe's five capture files are not swept: they are the world and the
instruments, not claims. Nor are the records a procedure writes under
state/matrix/ (a matrix run's declaration, run and trial records), which are
what a run was given and measured; any other file there is swept. A probe's
record.md is prose, and is swept. The
result is written to state/sweep.md. An unapplied correction, one too short
to mean anything, or — while any correction is recorded — a document the
sweep could not read (too large, binary, or not a regular file; each listed
by path) fails the sweep: exit 1, the lab halted and the refusal recorded as
a gate finding that names corrections by number, so it never becomes an
instance itself. A sweep that passes lifts that halt.

**Example:**

```
abcd lab sweep lab-260901000000-0123abc
```

### `abcd land`

Push a branch whose preflight passed and queue its pull request: Writes a push to origin and arms a merge; refuses the default branch or a dirty tree.

**Usage:** `abcd land [<branch>] [flags]`

abcd land [<branch>] [--no-push] [--no-enqueue] [--ignore-checks]
abcd land [<branch>] --record-review <return> --record-review <return> [...] [--rests-on <base>] [<recording flags>]
abcd land [<branch>] --record-round <return> [--record-round <return> ...] [--rests-on <base>] [<recording flags>]
abcd land [<branch>] --approve
abcd land [<branch>] --review-brief[=<commit>] [--rests-on <base>]
abcd land --state [<branch>|<pr>...]

Land a branch whose work is committed: the checkout's current branch, or the one
named, from the worktree that has it checked out. Each step can be resumed by
running abcd land again.

A branch named review is the subcommand's name, so:
  land --state review and land --approve review reach abcd land review, not the branch;
  check the branch out and run land with no branch given.

land runs the branch's own `make preflight` with your environment and
credentials, so run it only on a branch whose content you trust.

  1. Origin: every fetch and push URL of origin must be the repository the forge
     client resolves, and the forge's default branch must be the one origin
     itself names (git ls-remote --symref origin HEAD) and not the branch;
     checked before anything runs. A stale or missing local origin/HEAD is
     reported and passed over, never written.
  2. Landed: origin's default branch is fetched; a head already on it has landed,
     and so has one the forge lists a merged pull request of this repository's
     branch at (a squash or rebase merge): land says so and stops, pushing,
     gating and queueing nothing. A forge that cannot be asked gets no push.
  3. Gate: when a preflight receipt already names the branch's head (in any
     worktree, as the pre-push hook looks), the gate is skipped; otherwise
     `make preflight` runs in the branch's checkout, its output on stderr, and the
     head must be unchanged, a receipt present and origin's URLs as checked after
     it. A repository whose make file declares no preflight target gets no push.
  4. Announce (with land.push on): before the push, "merging <item>" is posted on
     your status branch, as abcd announce posts it, for each issue, intent or pull
     request the branch's own commits name in a Refs:, Resolves: or Delivers:
     trailer, and the push waits until each is on origin. One you already
     announced, standing a minute more, is not sent again; a record not yet on
     the default branch is not announced, and the step says so. One that cannot
     be published refuses the landing, nothing pushed. A push typed by hand with
     git push posts no announcement.
  5. Push (land.push): a plain push of the gated commit to the branch's name on
     origin, with the repository's hooks running, never forced, never the default
     branch.
  6. Enqueue (land.enqueue): the branch's open pull request, armed where the merge
     gate allows it, pinned to the head: into the merge queue by its method where
     one gates the default branch (then confirmed in the queue), otherwise as the
     forge's auto-merge (a merge commit; a forge that refuses it is said). A pull
     request that is ready to merge is merged by the forge client on the spot, so
     the step reports merged, armed or neither from a read made afterwards. Arming
     waits on the checks, except where a required check already keeps the pull
     request back on the forge. The step is stopped, names what it found and arms
     nothing if a check is running, not started or failed, if the push or the pull
     request's last change is under 3 minutes old (forge times against this
     computer's clock), or if the checks are unreadable. A failed or cancelled run
     is ignored once the latest run of that check, under an unchanged workflow
     and event, has succeeded in a newer check suite. With --ignore-checks the
     person, and nobody else, arms regardless for one run: each check passed over
     is named, and the shell guard keeps agents from the flag. An
     arming someone else made at a head the gate arms is left as it is. Before it
     arms, a pull request whose body has a line Depends-On: #N (or #N, #N) is read
     with the pull requests it names, and theirs while open, at most 25 in all: one
     not yet merged stops the step, no new arming made, naming it and when the
     wait is refused (24 hours after the pull request was opened); one closed
     unmerged, one that is no pull request or merges into another branch, a
     cycle, a wait at or past its 24 hours, a line that looks like one in another
     shape, and a forge answer land cannot read whole refuse, exit 2, no new
     arming made, saying what to reword or settle; a line in other wording
     declares no dependency. This account's arming already in place is
     withdrawn on such a stop or refusal. Rebuilding it on the default branch
     once they merge is not done yet: run abcd land again.
     Where a merge queue gates the
     default branch, a branch that shares a commit not on it with another pull
     request queued or armed into it (a branch cut from that one's) is not armed:
     the step stops naming it, since the queue would remove this one; run abcd land
     again after that one merges, or rebase onto the default branch without its
     commits. One whose head is not in the checkout is fetched from origin by
     refs/pull/<n>/head to compare, and a listing or head land cannot read arms
     nothing. With no pull request it composes
     the body from the branch's commits (each subject, their Refs:, Resolves: and
     Delivers: lines, abcd's own Assisted-by label and the models their
     Assisted-by: lines name) into the checkout's .abcd/.work.local/ where it has
     one, judges it as the shell guard judges a posted body, prints the `gh pr
     create` command naming it with --body-file, and stops; it never opens one.

The merge gate reads facilitator.mode from the default branch's committed
.abcd/config.json, which decides, and only where it commits none from
~/.abcd.noindex/config.json (human with neither), never from the branch
being landed. A pull request that changes the committed line is armed in no
mode; you merge it on the forge's page. Under your own auto (none committed),
only a pull request your forge account opened is armed without an approval.
A pull request whose
author has Read or Triage permission, or none, is armed only once an approval of
its head counts, in either mode. An approval counts when it is the latest review
by someone with Write, Maintain or Admin permission, approves the head commit
and is not the author's, or when the technical facilitator recorded it with
--approve. Then, and for an author with one of those: human arms only once an
approval of the head counts, and otherwise says it waits for the technical
facilitator's; auto arms only a head a review receipt names (--record-review),
and otherwise names the commit. An author whose permission cannot be read is
unverified, and nothing is armed. human stops an agent merging by mistake, not
one set on getting round it: the recorded approval is a file anything running
under your account can write, so it is a rule your agents keep, not a proof
that you approved.

land.push and land.enqueue are read from .abcd/config.json (in the working
directory's checkout and the branch's own) and ~/.abcd.noindex/config.json,
default true, and off wins from any layer: any file can turn an act off and none
can turn it back on. --no-push and --no-enqueue turn one off for this run. An act
that is off says which layer turned it off; with both off nothing runs. With
land.push off and land.enqueue on the gate still runs: arming says the head is
ready, and readiness is the gate.

Refused on the default branch, a detached HEAD, a tree with uncommitted changes, an
origin that is not the repository the forge client resolves (an SSH host alias
included), and a pull request only another repository opened.

Before the push, the reservations and origin's release tags are fetched, and the
release hold is judged for the checkout land runs in: while another session cuts
a release (a live rel-vX.Y.Z reservation, or an unreadable one within its hold),
nothing is pushed, armed or queued. The copy cutting the release lands through
its own hold. A release reserved with a date more than five minutes ahead of
this clock holds from when this checkout first saw it; one this checkout cannot
keep that sighting for (no .abcd/.work.local/) is not counted, and a notice
line on stderr names it.

A person's stop (abcd implement stop) holds a landing: it is read before anything
runs, again after the gate and again at the arming, and while one holds, or a read
cannot tell whether one does, nothing more is pushed, armed or queued. --approve and
--record-review land nothing and are not held, and a landing with both acts off does
nothing for a stop to hold.

Before a push that will move the head of the branch's armed or queued pull request,
land withdraws the arming, reads it back and says so. Where the merge gate refuses
the local head, land withdraws this account's arming at it and refuses over another
account's. Where it cannot make a withdrawal, it refuses, nothing pushed.

Exit 0 when every step did its act or said why it stopped. Exit 2 on a refusal,
which names what was done before it; reservations that cannot be fetched are
one, and so is an announcement that cannot be published, each made before
anything is pushed. Exit 3 when a release being cut holds the
landing: it names the release, its holder and until when; and when a stop holds it,
naming who set it and when, or a read cannot tell whether one does, saying why.

--record-review records the review pair's verdicts for the branch's head and
lands nothing: given once per reviewer's return (at least two, no two the
same, and none a kept unusable answer, a .unusable.md file or one whose first
lines open with Unusable answer:), each with a first line reading Reviewed head: <name>, naming the head by at
least its first nine characters, and one ### Verdict heading and no other line opening a verdict, qualified or not, fenced or not,
where the first line under the heading opens with the verdict (SHIP, APPROVE, FIX
FIRST, BLOCK or NEEDS-INPUT) and names the head by
its full object name (**SHIP** <full name>, or a Head: <full name> line directly
under the heading), it writes the head's review receipt in
.abcd/.work.local/review-receipts/ when every verdict passes the stop rule
(SHIP or APPROVE: no critical or major finding). A return that does not pass is
refused naming it, exit 2, and nothing is written. It takes no --no-push,
--no-enqueue or --ignore-checks. A receipt recorded before a verdict named its
head does not count at the merge gate or as a delta's base: its returns are not
kept, so it cannot be read again, and the head records its pair again.

--record-review also writes the round to the review fact sheet, kept under your
abcd home and never committed; a sheet that cannot be written does not stop the
receipt. --record-round writes a round of any verdict to that sheet alone: no
receipt is written and the merge gate reads none of it. It exits 0 on a write, 1
when the sheet cannot be written, and 2 for a return that names no head the
branch holds or states no verdict it can read.

--rests-on <base> makes that a delta review, of a wording fix after a full pair: the
head's receipt rests on the full pair recorded for <base>, a
full object name, and each return's first line reads exactly Reviewed delta:
<base>..<head> in place of the head's, with no Reviewed head: line, its verdict still
naming the head in full. It is refused, and the head needs a full pair, unless the base
has a full pair (a delta's receipt is not one), the head descends from it, and the
branch's own commits since it change only plain text markdown files of mode 100644
under docs/explanation/, docs/how-to/, docs/tutorials/, .abcd/development/plans/,
.abcd/development/roadmap/, .abcd/work/issues/resolved/ or .abcd/work/issues/wontfix/,
at most 30
lines, 3 files and 64 KiB of patch. Every changed line is wording alone: letters,
digits and a sentence's punctuation, naming no record and no file, holding no code
or tool's marker and no invisible character, outside any code fence and any ledger
record's grounds. No part of such a path may start with a dot or begin as an instruction file's
name does, every file keeps its frontmatter byte for byte, and no file is added,
removed or moved. Any other path needs a full pair, as code, open issues, decisions,
intents, specs, the brief and the ADRs always do, and so does a corrected id. A merge
of a commit on origin's default branch, as last fetched, counts for nothing when it
is exactly the merge git makes of its parents with no conflict (an empty
remerge-diff), its parents have one merge base, and what its second parent changes
since that base touches no file the branch's own commits change since the base;
any other merge is refused, an octopus or one from a local default branch
included. The merge gate asks all of this again at landing. Without --rests-on, a
return carrying a Reviewed delta line is refused.

--review-brief prints the return a reviewer writes for the branch's head, or for
the commit given as --review-brief=<commit>, ready to paste into the reviewer's
brief: the Reviewed head line naming it in full, a place for the findings, the
### Verdict heading and the verdict line naming it in full, its word left to the
reviewer. With --rests-on <base> the first line is the delta's, Reviewed delta:
<base>..<head>. It is built from the rule --record-review reads a return by, so a
brief filled in with a passing verdict reads as passing. Recording can still
refuse for another reason, as it turns down a delta where a full pair is already
on record for the head. A delta's brief is refused, in the recording's words,
where the delta does not stand as recording it would judge
it: the base's full pair, the paths and what the change does to each file. It
writes and lands nothing, and takes no --no-push, --no-enqueue,
--ignore-checks, --approve, --record-review, --record-round or recording flag;
--json carries the commit, rests_on and the brief.

--approve records the technical facilitator's approval of the branch's head and
lands nothing: it writes .abcd/.work.local/approvals/<head>, which the merge
gate counts as an approval of that commit, and of no other. It is the
facilitator's own act, for a pull request they authored (the forge refuses an
author's approval of their own): the shell guard refuses it to an agent.

--state reports each pull request's state and lands nothing: the checkout's
current branch's newest pull request from this repository, or each branch or
pull request number (N or #N) named. One line each says it is merged (and
when), queued in the merge queue (with the entry's state and position), armed
for auto-merge but not yet queued, open and not armed, removed from the merge
queue (with the removal's time and the forge's reason, read from its timeline),
closed, or that the branch has none. The forge clears a pull request's arming
as the queue takes it, so this reads the queue entry itself, not the arming.
It reads the forge and writes nothing; it takes no other flag. Exit 1 when a
pull request could not be read, which its line names; exit 2 on an operand that
is neither a branch name nor a number, or a detached HEAD with none named.

**Flags:**

```
      --approve[=true|false]           record the technical facilitator's approval of the branch's head, a person's act the shell guard refuses to an agent; lands nothing
      --builder string                 declare the lane's builder model, read only where no commit of the lane carries an Assisted-by trailer naming one; takes --record-review or --record-round
      --cause string                   declare why the round was run: first, fix, sync, full-check-fix, ci-fix or records; takes --record-review or --record-round, and not --rests-on
      --disposition stringArray        declare what became of the finding at <file:line> as <location>=fixed|left|filed (give it once per finding); takes --record-review or --record-round
      --ignore-checks[=true|false]     arm the pull request though a check runs, has not begun, failed or cannot be read, naming each, for this run; a person's act the shell guard refuses to an agent
      --new-sheet[=true|false]         open a new review sheet before the round is written, for a change begun again under the branch's name; takes --record-review or --record-round
      --no-enqueue[=true|false]        do not arm or queue the pull request this run
      --no-push[=true|false]           do not push the branch this run; print the push command instead
      --record-review stringArray      record the review pair's verdicts for the branch's head from this reviewer's return (give it once per return, at least two); lands nothing
      --record-round stringArray       write the round this reviewer's return judges (give it once per return) to the review fact sheet alone, whatever its verdict: no receipt is written and the merge gate reads none of it; lands nothing
      --rests-on string                make --record-review or --record-round a delta review resting on the full pair recorded for this commit, given by its full object name; each return also states Reviewed delta: <base>..<head>
      --review-brief string[="HEAD"]   print the return a reviewer writes for the branch's head, or for the commit given as --review-brief=<commit>, a delta's with --rests-on; writes nothing
      --reviewer stringArray           declare a recorded return's reviewer as <role>:<model>, role being ruthless, security, auditor or other (give it once per return, paired with the returns by position); takes --record-review or --record-round
      --state[=true|false]             report each pull request's state (merged, queued with its position, armed, open, or removed from the queue with the reason); lands nothing
```

**Example:**

```
abcd land
```

#### `abcd land review`

Have the branch reviewed, or write the folder a reviewer reads: Writes a return or a new folder; refuses the default branch, a dirty tree or oversize material.

**Usage:** `abcd land review <provider> [flags]`

abcd land review <provider> [--model <model>] [--out <path>] [--allow <GHSA-id>] [--first-byte-wait <duration>] [--role code|security] [--max-cost <usd>] [--project] [--effort <level>]

Send the checkout's branch to a provider block declared in this machine's configuration
for review, in one call unless --role is given, and write its answer as a review return for
`abcd land --record-review`.

With --role code or --role security, a vertex block reviews as the host's own reviewer of that
role does, over as many requests as it takes: it is sent that role's request, word for word as
land review folder writes it, and may read the project folder through three tools abcd answers
itself: read a file or a range of its lines, list files, and search their text. It is offered no
other tool: nothing is written, run or fetched for it, and no name it gives leads outside the
folder. The folder's untouched files are those of the merge base, given only where a branch of
origin holds it, and are not screened or masked: whatever the model opens of them is sent to
the provider. The folder is removed when the review ends. The security review ends on APPROVE,
BLOCK or NEEDS-INPUT, the code review on SHIP or FIX FIRST, and the answer is held to the
### Files read section, the DECLINED line and the checks described below for Codex. <!-- docs-lint: allow -->
The conversation is bounded: 30 requests, 1 MiB of tool answers, 30 minutes, and a cost,
--max-cost <usd> (default $10.00), reckoned from abcd's stored price before each request,
so that none is sent that could pass it; a model abcd has no price for is refused. Each tool
answer is measured as the next request will carry it, and cut, or refused to the model, where
it would pass the cost or your size cap; the return counts those. A request that reports another
model, breaks, or is turned down with counts or with its refusal cut off is charged the most it
could cost, and a review that breaks after a charged request keeps its record and figure. When
a bound is near, its tools are turned off and it answers from what it holds by then, and the
return says Cut: with the bound that ended the reading. A turn of the model that leaves no room
even to refuse its calls, within the cost or your size cap, ends the run without a review.
A file opens under the name a listing shows, also where that name holds the connection's
project, which is taken out of what abcd records and shows, the stored answer included, once
the answer is judged; its verdict section stays as written. A listing sends the names of files,
and a search also sends the lines that match in files never read. The model is told how many files
of the folder the tools cannot open, and a folder they cannot list whole is refused. The folder
is made in your temporary folder, which must lie outside every checkout.
The return states the Folder read: digest, Rounds, Tool calls, Files read and Cost over all
rounds, abcd's own reckoning and not a bill; the record of a broken or stopped call under the
local tier keeps them too, with the tokens. The figures ahoy connect keeps for a provider do not
hold this call. --max-cost is refused, whatever its value, on a run it bounds nothing of. The
block must be one of "api": "vertex"; another is refused.
Your own oracle.bundles holds the review as it holds a build's connected review, and with none
set nothing is held back. Where it is set, it refuses with nothing sent: a setting that cannot be
read; a projects map that does not name this project; a list for the role without diff or
commit_messages, or not covering a file the change touches; under such a list, a file the change
leaves alone that no path: entry matches, since the reading tools could open it (path:** covers
all); and a request over cap_bytes. The cap holds later requests too.

With folder in the provider's place (abcd land review folder --out <dir>) nothing is sent:
the command writes what a reviewer that can open files reads, whichever model runs it, into a
folder it makes, which must not exist and must lie outside every checkout. In it, project/ holds
the project with the change in it. Its files are those of the merge base as git stores them, and over them
each file the change touches, whole, as the head holds it once screened and masked. A deleted
file is not there, a moved one is at its new path, a symbolic link is a plain file holding its
target, and there is no submodule. No byte of the head reaches the folder unscreened: a touched
file whose path masking would change is left out, and the request names it in a section headed
LEFT OUT OF THE PROJECT FOLDER. It is left out only where the diff shows lines of it as the head
has it, or it is empty there; where the diff shows none, as for a move or a mode change alone or a
file that was binary before, the command exits 1 with nothing sent or written. task-code.md and
task-security.md are the request of each role: a short task, the same for every model, then the
role's page as the host's own reviewer has it, then the commit messages, the diff and the section
to fill in. The digest printed names what project/ holds, and a return says which folder it read
in a line Folder read: <digest>. The checks and refusals of a review apply, and the base must be
one a branch of origin holds, as this checkout last fetched it. A tree of more than 50,000 files
or 512 MB is refused. A write that fails, an interrupt, a termination or a hangup leaves no
folder. --model, --role, --effort, --project and --first-byte-wait are refused, whatever their
value. Start a reviewer of the host on one of the task files; land review codex --project builds <!-- docs-lint: allow -->
the same folder for itself, and names each file left out in its summary and in the return, among
the files sent in part.

With codex in the provider's place (abcd land review codex [--role code|security] [--project] <!-- docs-lint: allow -->
[--effort <level>] [--model <model>]), the same material, gathered, screened and refused the
same way, goes to the Codex CLI you installed, on your own ChatGPT sign-in, in one launch. <!-- docs-lint: allow -->
Without --project, Codex is sent the change and is not given the <!-- docs-lint: allow -->
repository. --role picks the
code review (the default) or the security review. --model takes openai/<model> or the bare
name for this run, held to what runner.codex.model passes, oracle.denylist among it; without <!-- docs-lint: allow -->
it that key names the model. --effort asks for a reasoning effort, one of
none, minimal, low, medium, high, xhigh, max; which of them a model takes is the
model's own, and without the flag abcd's config.toml sets it. --first-byte-wait is not taken,
since roles.<role>.timeout bounds the run. It runs on your own Mac only.
--project also lets Codex read the project with the change in it: it is given the folder <!-- docs-lint: allow -->
abcd land review folder writes, laid below the launch's working folder and gone with it,
under that folder's request for the role, so the instructions are the page the host's own
reviewer of the role runs on. The return says Folder read: with the folder's digest, and the
security review then ends on APPROVE, BLOCK or NEEDS-INPUT, as its page does. The folder's
untouched files are those of the merge base, given only where a branch of origin holds it,
and are not screened or masked: whatever Codex opens of them may reach OpenAI, and the <!-- docs-lint: allow -->
return and the launch record say so.
It refuses, sending nothing, until you have done your part: set runner.codex (profile, model, <!-- docs-lint: allow -->
repositories) in ~/.abcd.noindex/config.json, sign the profile in, and run the probe
(scripts/probe-codex.sh) so that a passing log for your installed version of codex is <!-- docs-lint: allow -->
reviewed, committed and built into abcd. The configuration chapter of the design record says
how, under the Codex reviewer's keys. Every address git would fetch from or push to must be <!-- docs-lint: allow -->
in runner.codex.repositories, so a repository with no remote cannot be reviewed yet. That <!-- docs-lint: allow -->
list alone holds this review, with --project or without: oracle.bundles and
oracle.bundled_context_providers are not read for it. The
request carries the section to fill in: the heading ### Files read and one line for each path
the change touches, a moved file under its new path and a deleted one saying so. A line
counts where it says at least three words of its own after its colon. Without one that counts a
SHIP makes no return and counts for nothing; a well-formed FIX FIRST is a return all the same.
The line DECLINED <head> makes the answer a declined review, which is no return and is not
asked again; so does an opening that refuses, where no line counts and no FIX FIRST stands.
The return says how many of the paths the section speaks of, and abcd land --record-review
refuses one that speaks of none.
An interrupt or a termination ends codex and keeps nothing of its answer. <!-- docs-lint: allow -->

The material is the commit messages since the merge base with origin's default branch,
the full diff (a text file is diffed as text whatever .gitattributes says of it), and the current text of every file the diff touches (of a deleted file only the diff
is sent; a binary file the change adds or keeps refuses the review), with a fixed instruction asking for
a demanding review that ends in a ### Verdict section naming the head.

A file larger than 200 KB, or marked linguist-generated in the base commit's .gitattributes, goes
as excerpts: its changed stretches and their neighbouring lines. A request stops at 900000 bytes:
to get under that, further files are excerpted from the biggest down, and where no excerpting is
enough the command exits 2 having sent nothing. A file that has to be cut, where the diff already
shows all of it, is only named, not printed again. Excerpted files are listed in the input and in
the return's header, a moved one only where it was excerpted itself.
The checks still read each from end to end, and a secret on a line left out ends the review, exit 1.
A file that changed while the diff shows none of its lines goes whole.
Before anything leaves the machine the secret scanner abcd capture uses reads each touched file as
it now stands, and as it stood before wherever the diff quotes any of it, with the commit messages,
the diff and the request. A private key is never masked and sent:
where any of those holds what looks like part of one, in the clear or encoded, the command exits 1
without calling the provider. The message gives the line and the text and quotes nothing found
there; such a branch needs a reviewer that runs locally. Text written with escapes or in base64
counts where what it decodes to holds a private key's opening marker. Base64 counts on a closing
marker too, and where it opens as a private key does; a marker cut into pieces over several lines
of it may count as well. The check errs on the side of refusing: an opening marker merely
mentioned, either marker mentioned in text written in base64, a change in or next to a
certificate block, or a file of encoded values one to a line, such as a signed attestation, can
each do it. With no such text found, what the scanner reports in the request is masked where it
stands.
Where the repository arms gitleaks, it honours no gitleaks:allow comment here, and one that cannot
run so ends the run. A reported value (8 characters or more) still standing after masking ends the
run, exit 1, as do a scan setting on disk (.abcd/config/pii.json or .abcd/config/gitleaks.json,
ignored copies included) that is not what the base commit holds, and a folder above one that is a
symbolic link, on disk or in that commit. The count of redacted spans is reported, and the model
and the return are told where the findings stand.

The call goes through the oracle seam: the key is resolved by name from your credential
store and sent only to the provider block's own address, and only a block declared in the
machine's configuration is used (a repository's is refused). The model is the block's
first listed one; --model names another the block lists.

The return's first line, Reviewed head: <full sha>, is written by abcd, not taken from the
model; a header names the provider, the model asked and reported, and tokens. The answer
must end under one ### Verdict heading with **SHIP** <full sha> or **FIX FIRST** <full
sha> naming the head, with nothing after that line, from a model the provider says finished
(not cut at a token limit or ended for another cause); otherwise exit 1, no return is written and the answer is kept
beside the target as <name>.unusable.md (then <name>-2.unusable.md), an answer over the
size a return may hold cut there and saying so at its top. Where the return would go is
proven writable before anything is sent; a write that fails after all keeps the answer
in the local tier and names the path. The default path is
<main checkout>/.abcd/.work.local/reviews/<branch>/return-<provider>-<sha12>.md.
A review return records no one's identity beyond its file name.

--first-byte-wait sets how long this one run gives the answer to start, never beyond 30m0s,
which is all any call gets. The first event of the answer's stream ends that wait, whatever it carries;
keep-alive comments do not. A request that went out and drew no answer is noted in a file under
<main checkout>/.abcd/.work.local/logs/land-review/ (provider, model, head, bytes, time held, kind of
failure; nothing the provider wrote), since it can be charged for all the same.

A return already there is never replaced: a second review of the head is written beside it.
A pair whose returns name the same model is refused by --record-review.

Refused, exit 2, before anything is sent: on the default branch, a detached HEAD, a tree
with uncommitted changes, a branch with no commits beyond the default, an unknown or
repository-declared provider, a model the block does not list, a key not stored, an --out
that exists or a return that cannot be written where it would go, a --first-byte-wait outside its bounds, and material over the cap. Exit 1: a touched file whose text cannot be sent
(binary, not UTF-8, over 1 MB), a touched path named like a secret (.env, .env.* but not .example, .sample, .template, .dist, .env-*, .env_*, *.env, .envrc, *.env.*, *.pem, *.key,
*.ppk, *.p8, id_rsa*, id_ed25519*, id_ecdsa*, id_dsa* (a *.pub is sent only as id_*, *.key.pub or *.pem.pub), ssh_host_*_key, *_key, *.p12, *.pfx, *.jks, *.keystore, .netrc, _netrc, .npmrc, .pgpass,
.pypirc, .dockercfg, .htpasswd, .git-credentials, .vault-token, .yarnrc.yml, kubeconfig*, credentials, credentials.*, secrets.* and secret.* ending in .yml .yaml .json .toml .ini .env .txt .properties or .xml, accessKeys.csv, *.tfvars, *.tfvars.json, *.tfstate, *.tfstate.*,
credentials*.json, client_secret*.json, application_default_credentials.json, service-account*.json, service_account*.json, serviceaccount*.json
(any case; a name ending in .go .ts .tsx .js .jsx .mjs .cjs .py .rb .rs .java .kt .swift .c .h .cc .cpp .cs .php or .md is not
refused by id_*, *_key or kubeconfig*; only .go .ts .tsx .java .kt .swift .c .h .cc .cpp .cs .rs or .md clears *.env.* and credentials.*, so credentials.py and prod.env.sh are refused); deleted ones too; no folder
name clears one, only a path the base commit's
.abcd/config.json lists under land_review.fixture_paths is sent), a name on this machine's private names
list or anything the embargo check refuses in the commit messages, diff or files (the place is
named, never the text; --allow <GHSA-id>, repeatable, lets an advisory id of another
project, already public, through, and the refusal carries the embargo check's note), a
provider failure after the send, an answer that is not
a usable return (kept beside the target as <name>.unusable.md), and a return that cannot be written.
A branch named review is the subcommand's name: check it out and run abcd land with no branch given.

**Flags:**

```
      --allow stringArray          an advisory id of another project, already public, that may appear (repeatable)
      --effort string              for codex: the reasoning effort asked for, none, minimal, low, medium, high, xhigh, max
      --first-byte-wait duration   how long to wait for the answer's first byte, at most 30m (default 10m0s)
      --max-cost string            the most a vertex block's review of a role may cost, in US dollars (default $10.00)
      --model string               the model to ask: one the provider block lists (default: its first), or for codex openai/<model> (default: runner.codex.model)
      --out string                 write the return here instead of under the main checkout's .abcd/.work.local/reviews/; for folder, the folder to make
      --project[=true|false]       for codex: also let it read the project with the change in it, over a base a branch of origin holds
      --role string                which review is asked for, code or security: codex's default is code; a vertex block given one reads the project folder with tools
```

**Example:**

```
abcd land review work-gemini
```

### `abcd landings`

List how each change landed on the default branch and what admitted it: Writes only its forge cache in the local tier; refuses no default branch or no range.

**Usage:** `abcd landings [commit] [flags]`

List how each change landed on the default branch, newest first: one row per
commit on the default branch's first-parent line, as this checkout last fetched
it, with its pull request, its class (person-approved, drain, automatic or
person-push), the rule that admitted it (a drain rule record by id, or
facilitator.mode as the first parent committed it), the lane kind its branch's
Admitted-by: trailer names, the approval it rests on and where that was read
(forge, local tier, none seen, forge unread) and whether one was seen, up to
eight of the issues and intents it resolves and delivers, its mode, whether it
is unattended, and the commit that reverts it; then when it landed, the head
it merged, where its rule was read and up to eight Assisted-by: values. Under
a row come, never dropped and each cut at 600 bytes, what the forge said
against the pull request its subject names and why the forge's answer was not
read; then its revert lines, each with the row it marks or why it marks none:
up to sixteen that mark no row first (the untraceable ones before the rest),
then up to eight that mark one, then how many more of each and how many of
the hidden ones that mark no row are untraceable. Every capped list says how
many more it holds; --json keeps them all. After the rows come the notes (how
the range was found, why the forge was not read for some row, why an answer
was not kept, why a first parent's mode could not be read) and the tip read.

The range runs from --since, a tag or a date YYYY-MM-DD (taken as the first
first-parent commit at or after it), to the default branch's tip; with no
--since it starts after the last release tag (v*) the tip reaches, and with
no such tag, or one git describes by a name no tag holds (an annotated tag
whose ref was renamed), the verb refuses, naming the flag. A tag is looked up
as that exact ref. --unattended keeps the rows no
evidence places with a person. --reverted lists the rows a later commit
reverts, grouped by the rule that admitted them, each group with a count, and
the rows carrying an untraceable revert in a group of their own. The two
filters are not taken together.

With one commit named, it traces that commit instead: the row that brought it
onto the default branch however far back, with its class and rule, and for a
reverting commit the rows it reverts; a commit the tip does not reach is said
to be not on the default branch. A trace takes none of the three flags.

It fetches nothing and pushes nothing. It asks the forge (gh api graphql)
about each pull request the range names whose answer its cache does not keep,
up to twenty to a document, and keeps in .abcd/.work.local/landings/, the only
thing it writes, the answers that cannot change: one it accepts for its row,
one saying the pull request merged as another commit, and the forge's word
that a number names no pull request. An answer it could not read, one whose
reviews run past the page it reads, one read without the commits its row
asked, and one saying the pull request has not merged or naming no merge
commit are not kept, so every listing asks for them again. A document whose
answer is too large, or carries an error naming no one pull request, is asked
again in halves, within a bound on the calls one listing spends so. A squashed
revert's pull request body is asked apart, on every listing that reads it, and
never kept. The render masks for the terminal every value it prints, and the
committer name, the forge's logins and failure text, the lane, the ids, a
revert line's names and the notes carry text someone typed.

Exit 0 with the listing or the trace, a listing whose forge answers were not
read included (those rows are unattended and the forge note says how many);
exit 1 when history, the tags or the repository cannot be read, but for the
reads named below; exit 2 outside a git checkout, with no default branch,
with no range, with a --since that is not a tag at a commit or a real date,
with both filters, with a commit named that names none, with more than one
commit named, or with a commit named beside --since, --unattended or
--reverted.
A lookup of the default branch that failed is reported as no default branch,
at exit 2, because the shared lookup gives one answer for both. Answers git
gives without failing are taken as git's answer: a tag ref git's listing
skips reads as no tag, a tag named by --since whose commit object
is absent reads as pointing at no commit, and a default branch whose tip's
commit object is absent reads as no default branch.

**Flags:**

```
      --reverted[=true|false]     list the reverted rows grouped by the rule that admitted them
      --since string              start the range after this tag, or at the first first-parent commit on this date (YYYY-MM-DD); default: the last release tag (v*)
      --unattended[=true|false]   keep only the rows no evidence places with a person
```

**Example:**

```
abcd landings --since v0.11.0
```

### `abcd launch`

Preview the release cut, the launch bundle, its secret scan and the gates: Writes its pre-flight report and timing to the local tier; refuses without --dry-run.

**Usage:** `abcd launch [--dry-run [--list | --show <part>]] [flags]`

Preview the release bundle and run the release gates with --dry-run; nothing is
published. The preview also renders the release cut the next `launch ship` would
make: the derived version, the deciding impact, the records, and the guard verdict.
A refused cut is reported, and changes nothing about the preview's exit.

The text is a summary: a short warning for each gate not run or verdict not known,
then the secret or PII hits and the other refusals a cut would meet, the checks
that passed, the stale markers and the records in the next cut, each with the
command that shows it, and the command to run next. --show <part> lists one part
(scan, refusals, markers, warnings, blockers, cut); --list prints the whole bundle
report and the cut. --json carries everything whichever is asked.

The dirty-tree gate compares the working tree with HEAD byte for byte. The repository's
content filters (filter.<name>.clean, .smudge and .process) are switched off for that
comparison, so no program a filter names runs. A filter the repository marks required
(filter.<name>.required, which `git lfs install --local` sets) makes git refuse the
comparison instead wherever the file timestamps git saved do not match the working
tree (a copied or restored checkout, say): the gate then reports the tree unreadable,
never clean.

The comparison does not look inside a checked-out submodule, so uncommitted content
inside one does not make the tree dirty and no program the submodule's own
configuration names runs; a submodule moved to a different commit still does.

**Flags:**

```
      --baseline string               the release tag the payload parity diff measures against (default: the newest release tag)
      --deep-smoke[=true|false]       also run the installability smoke's deep tier: render every command, skill and agent page's help in an isolated subprocess (always on in the cut)
      --dry-run[=true|false]          preview the launch bundle, its gates and the release cut without publishing
      --fetch-baseline[=true|false]   read the parity baseline from the tag's published plugin archive, verified against the release's checksums.txt (a network fetch; default: a fresh render at the tag)
      --list[=true|false]             with --dry-run, print the whole bundle report and the release cut
      --show string                   with --dry-run, list one part of the preview: scan, refusals, markers, warnings, blockers, cut
```

**Example:**

```
abcd launch --dry-run
```

#### `abcd launch archive`

Render the release's plugin archive: Writes the archive into --out; refuses a dirty tree without --verify, and exits 1 when --verify finds it unpinned.

**Usage:** `abcd launch archive --out <dir> [--tag <vX.Y.Z>] [--verify] [--repository <owner/name>] [flags]`

Render the release's plugin archive into --out and, with --verify, judge the
committed catalog pin as the release gate does (exit 1 on a refusal). The pin
passes when it names the previous release's archive of this repository, or
this archive at its address and digest.

With --verify no dirty-tree gate runs. A pin naming this release refuses a
payload file that differs from the commit, since the digest changes; a pin
naming the previous release's archive is not held to this render's digest and
passes it, so check from a clean checkout. Without --verify, an uncommitted
change, tracked or untracked and outside the local tier, refuses the render
(exit 2) and nothing is written to --out.

**Flags:**

```
      --out string            existing directory to write <plugin>-plugin-v<version>.zip into
      --repository string     refuse (exit 1) unless the archive's address is this GitHub owner/name's release download for the tag
      --tag string            refuse unless the newest dated CHANGELOG version is this tag
      --verify[=true|false]   refuse (exit 1) unless the committed pin names the previous release's archive or this one at its digest; without it, a tree with an uncommitted change refuses (exit 2)
```

**Example:**

```
abcd launch archive --out dist
```

#### `abcd launch manifests`

Check the release manifests agree on the version, or carry none on a dev tree: Writes nothing; refuses with exit 1 on drift and exit 2 on an unreadable input.

**Usage:** `abcd launch manifests --tree public|dev [--root <dir>] [flags]`

Run the manifest lockstep check over a tree. --tree public requires the
version-location primary present as strict SemVer and every pinned secondary
to agree with it; --tree dev requires every version key absent (adr-19). The
tree is the working directory, or --root. Exit 0 consistent, 1 drift (one
line per field), 2 unreadable. Nothing is written.

**Flags:**

```
      --root string   the tree to check (default: the working directory)
      --tree string   the polarity to check: public | dev; public requires the versions present and agreeing, dev requires them absent
```

**Example:**

```
abcd launch manifests --tree public
```

#### `abcd launch pin`

Move the marketplace entry to a published release archive: Writes the catalog and surface snapshot; refuses an archive not yet served or failing its checksum.

**Usage:** `abcd launch pin [--tag <vX.Y.Z>] [flags]`

Move the plugin marketplace entry to a release's archive, once the release
serves it. The archive is first rendered from the tree the release's tag
names, in a private clone, as the release gate renders it; the served archive
and the release's checksums.txt, fetched from the repository plugin.json names,
must both match that render, and the entry is pinned to the archive's address
and the render's digest. The tag must be in this checkout, and the commit it
names on HEAD's first-parent line. Where pull requests land as merge commits,
that refuses a commit that arrived inside one; where they land by rebase or
fast-forward, every commit of a pull request is on the line and passes. Run it
after the release is published, from the default branch or the maintenance
branch the release was cut from, then land the change: until then the entry
keeps naming the previous release's archive, which exists. A tag on neither
branch's first-parent line must not be pinned, since anyone who can push tags
may have placed it.

Without --tag the release is the one CHANGELOG.md dates newest.

**Flags:**

```
      --tag string   the release to pin (default: the one CHANGELOG.md dates newest)
```

**Example:**

```
abcd launch pin --tag v1.2.3
```

#### `abcd launch receipts`

Run the release job's receipt gate locally, or carry receipts to HEAD: Writes only what --carry moves; refuses with exit 1 where the release job would.

**Usage:** `abcd launch receipts [--carry <sha>] [flags]`

Run the release job's receipt gate on this branch before the merge. It also refuses a
gate whose reads changed between the commit its receipt names and HEAD, naming the paths
and the carry, since the release job judges a receipt by the commit it names.

With --carry <sha>, carry the receipts instead: each required gate's receipt under
.abcd/work/reviews/<sha>/ moves to HEAD, its subject rewritten to HEAD and carriedFrom
naming the commit its reviewer read, when no path that gate reads differs between <sha>
and HEAD as git stores them. <sha> must be an ancestor of HEAD, and what each gate reads is
read from HEAD's tree. A gate whose reads changed keeps its receipt where it was, and
the report names each changed path, so its reviewer reads only those. No gate reads the
working tier (.abcd/work/); the docs-currency reviewer reads none of the design record
(.abcd/development/) but its releases/ and release-gate/; the brief cross-check reads
neither docs/ nor the cut's own outputs (the changelog, the release page, the archived
release pages, the release digest, the catalog and the surface snapshot); any other gate
reads every path but the working tier. A receipt already naming HEAD is never replaced.

**Flags:**

```
      --carry string   the full sha the receipts name: move each gate's receipt to HEAD when nothing that gate reads changed since
```

**Example:**

```
abcd launch receipts
```

##### `abcd launch receipts write`

Write each required gate's receipt for the roll from its reviewer's return: Writes one receipt per gate; refuses with exit 1 where the release gate would.

**Usage:** `abcd launch receipts write --return-json <gate>=<file> [--return-json <gate>=<file>...] [--read <sha>] [--fix [<gate>=]<sha>...] [--dry-run] [flags]`

Write each required gate's receipt for HEAD, the roll, from its reviewer's return. The
return carries the judge model, the tier and each finding with its disposition; the
receipt's subject, policy, manifest hash, category tally and carriedFrom are computed
here, by the functions the release gate judges with, and a written receipt is judged by
that gate before it is kept.

--read names the commit the reviewers read when it is not HEAD: the receipts then carry
it as carriedFrom, and every commit after it that changes a path a written gate reads
must be named with --fix, a commit whose changes that gate's reviewer read again:
--fix <sha> for every gate written, --fix <gate>=<sha> for one. --dry-run composes the
receipts and writes nothing; it does not run the release gate over receipts already
kept at HEAD, which the write does.

**Flags:**

```
      --dry-run[=true|false]      check the input and report what would be written; write nothing
      --fix stringArray           a commit after --read whose changes the reviewers read again, as <sha> for every gate written or <gate>=<sha> for one; once per commit
      --read string               the full sha of the commit the reviewers read, when it is not HEAD; the receipts carry it as carriedFrom
      --return-json stringArray   a required gate's reviewer return, as <gate>=<file>; once per gate the release workflow requires
```

**Example:**

```
abcd launch receipts write --return-json docs-currency-reviewer=docs.json --return-json iss35-brief-surface-crosscheck=cross.json --dry-run
```

#### `abcd launch reland`

Reland a bot's dependency bump as your own commit, or list those waiting: Writes one local branch, pushing nothing; refuses a bump outside the bound.

**Usage:** `abcd launch reland [<pull request>] [--assisted-by <Vendor>:<model-version>] [flags]`

Reland a bot's dependency pull request as your own commit, the hand step the
dependency-reauthor workflow leaves to a person while the owner in
.abcd/config/dependency-reauthor.conf or its App is unset.

Bare, it asks the forge for the open pull requests a declared bot opened from a
declared branch prefix, and lists them; it writes nothing.

With a pull request, it fetches origin's default branch and the pull request's
branch, and judges the pull request with the workflow's own script against the
declaration the default branch stores: the bot, the branch prefix, the run's
actor (the account whose push last moved the branch, from the forge's activity
record), exactly one commit by the bot, and only the row's manifests at the row's
directory. What passes is applied onto the default branch's tip as stored, writing
no working tree, and committed under this checkout's git identity on the local
branch reland/pr-<number>, with "Supersedes #<number>" in its message. A machine
identity is refused. A change that does not apply cleanly is refused: redo the bump
with the ecosystem's own tool (go get, for example).

The commit carries Assisted-by: None, or Assisted-by: <Vendor>:<model-version>
from --assisted-by, which an agent's session must pass. It pushes nothing and opens
nothing: switch to the branch and run abcd land. It is a person's act, so the
workflow never runs it.

Exit 0: relanded, or listed. Exit 1: refused or the forge could not answer;
nothing was written. Exit 2: usage.

**Flags:**

```
      --assisted-by string   the model that assisted, as <Vendor>:<model-version>, for the commit's Assisted-by trailer (an agent's session must pass it)
```

**Example:**

```
abcd launch reland 1618
```

#### `abcd launch scaffold`

Scaffold the release gate, asking GitHub for the default branch: Writes workflows and runbook; refuses an undeclared kind, or an edited file without --confirm.

**Usage:** `abcd launch scaffold [--confirm] [--dependency-reauthor] [flags]`

**Flags:**

```
      --confirm[=true|false]               overwrite a hand-edited scaffolded file with the current machinery
      --dependency-reauthor[=true|false]   opt in to re-authoring bot-opened dependency bumps as the repository owner (seeds .abcd/config/dependency-reauthor.conf)
```

**Example:**

```
abcd launch scaffold
```

#### `abcd launch ship`

Cut a release, deriving its version and records from what shipped: Writes the CHANGELOG heading and RELEASE.md, not the catalog; refuses a cut its gates stop.

**Usage:** `abcd launch ship [--changelog-json <file|->] [--payload-dir <dir>] [--allow-dirty] [--fetch-baseline] [--refreeze <reason>] [--dry-run] [flags]`

Cut a release from HEAD, deriving its version and changelog from the records that shipped
since the last tag. A fresh cut runs the pre-flight gates before it writes anything.

The dirty-tree gate, the check for uncommitted records, and the check that the plugin
payload is committed each compare the working tree with HEAD with the repository's
content filters switched off, so no program a filter names runs. Where a filter the
repository marks required (filter.<name>.required, which `git lfs install --local` sets)
meets file timestamps git saved that do not match the working tree, git refuses the
comparison, and the cut is refused rather than read as committed; --allow-dirty does not
waive that refusal.

None of these comparisons looks inside a checked-out submodule, so uncommitted content
inside one does not make the tree dirty and no program the submodule's own
configuration names runs; a submodule moved to a different commit still does.

Where the environment asks for the write protection (ABCD_PROTECT_RUNS=1, which a repository's
own scripts set) and the person's own protect.off is set, on a system abcd can protect (macOS),
every form of the verb is refused before anything is read or written (exit 2): a release is not
cut from a computer whose test runs are not protected. No repository is read for the request.

With --changelog-json, --dry-run is a practice run: the composed changelog is judged against
the cut exactly as the real ingest judges it, the pre-flight gates run when the ship renders a
payload, and the report names every file the cut would write and the tag, push and release
that follow it, with who makes each: the auto-release workflow where the repository has the
one abcd writes, and otherwise you for the tag and the push. Nothing is written: no
pre-flight report, no release record, no rendered archive and no staged payload. It reads the
parity baseline already in the checkout, so --fetch-baseline is refused beside it.

A release reserved with `abcd reserve rel-<tag>` has a freeze: origin's default branch when the
reservation was made, noted in that copy's local tier. The emit step names it and the time since
it was taken. With --changelog-json, the practice run included, the cut's base on the default
branch (HEAD's merge base with it) must be the freeze commit, or the ship is refused before it
writes anything; a noted freeze that cannot be read or judged is refused the same way, naming the
way past it. --refreeze <reason> cuts past either, and the report carries the reason. A copy that
holds no freeze for the release says so (freeze_unrecorded) and judges the cut against none.

Each phase the verb runs is timed: the emit step, and the ingest step's pre-flight, release
record and payload render each append one line, a gate's refusal timed as refused, to
.abcd/.work.local/logs/launch/cut-timing.jsonl in the main checkout, under the cut's base tag;
`abcd launch --dry-run` times its preview there too. `abcd reflect` shows the cut beside the
previous one. A practice run times nothing, and an ingest that refuses the composed changelog adds
no line of its own; a pre-flight that ran before it keeps its line.

**Flags:**

```
      --allow-dirty[=true|false]      cut from a working tree with uncommitted changes; the pre-flight report records the override and every path it carried (waives the dirty-tree gate only — never lockstep, the archive render's clean-payload refusal, the cut's uncommitted-records refusal, or the findings gate's refusal of an uncommitted open/ issue record)
      --changelog-json string         path to the host-composed changelog JSON (or - for stdin); absent runs the deterministic emit step
      --dry-run[=true|false]          check the input and report what would be written; write nothing
      --fetch-baseline[=true|false]   read the parity baseline from the anchor tag's published plugin archive, verified against the release's checksums.txt (a network fetch; default: a fresh render at the tag)
      --payload-dir string            stage the versioned release payload in this directory (must be empty and outside the repository)
      --refreeze string               cut from a base past the freeze the release's reservation noted, or past one that cannot be judged, saying why; the report carries the reason
      --route stringArray             route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd launch ship --dry-run
```

### `abcd library`

Render the sources corpus and the checkout's memory store, read-only: Writes nothing; refuses only when neither store can be read.

**Usage:** `abcd library [flags]`

Two stores under one verb, never connected to each other.

The personal sources corpus: documents you may consult, a CSL-JSON bibliography, and one
append-only influence ledger per repository, in a local-only git repository with no
remote (~/.abcd.noindex/sources by default; --corpus names another). The folder a source sits
in — confidential/<key>/ or public/<key>/ — is its classification. Its verbs are init,
add, declassify, ledger, sync-banlist and cite-check.

Consult freely, cite deliberately: confidential entries are projected into this
repository's untracked private banlist (sync-banlist), which the committed pre-commit
guard refreshes and enforces; cite-check clears text before it leaves the machine; and
a ledger line becomes a public citation only when the source permits it AND a person
flips the line (adr-41). No output names a confidential source except by key. Every
corpus verb but init exits 3 when there is no corpus.

The checkout's memory store (.abcd/memory/): cited pages distilled from a source with
ingest, queried with ask, and health-checked with lint. Its verbs refuse outside a
checkout.

Bare `abcd library` is read-only and counts both: the sources by class, the ledger
lines and the memory pages by class, with a warning for a store that cannot be read
(naming what would create it), memory drift, a contradiction or a corpus problem.
--list names each ledger, problem, class, contradiction and the quotation-budget
headroom. The verb refuses only when neither store can be read.

**Flags:**

```
      --corpus string       the sources corpus directory (absolute; default ~/.abcd.noindex/sources)
      --list[=true|false]   name each ledger, corpus problem, memory class, contradiction and the quotation-budget headroom; --json carries the same either way
```

**Example:**

```
abcd library
```

#### `abcd library add`

Register a source in its class folder, with its entry and text: Writes the corpus and commits it, asking its class at a terminal; refuses off one with no class.

**Usage:** `abcd library add [document] [flags]`

Register a source: write its CSL-JSON entry (with the custom block), store the document
as original.<ext> and its extracted text as text.md under confidential/<key>/ or
public/<key>/, and commit the corpus. The class is declared here, once, and never
guessed: --private (filed under confidential/) or --public. Given neither, abcd asks
at a terminal and refuses off one, writing nothing. abcd converts nothing and fetches nothing:
a Markdown or text document is its own text, any other needs --text naming a file
that holds its extracted text, and a URL alone registers a metadata stub.

A confidential entry's title, aliases and (under --ban-authors) authors become banned
phrases, so each must hold at least three letters or digits, and its key must not
contain any of them — the key is what every refusal and scan prints. Pass those
strings with --meta FILE (or --meta - on stdin) to keep them out of argv and shell
history.

**Flags:**

```
      --alias stringArray          another identifying name for a confidential source (repeatable)
      --author stringArray         an author, "Family, Given" or a literal name (repeatable)
      --ban-authors[=true|false]   also ban the authors' names (a confidential source whose authorship is itself identifying)
      --key string                 the source key: lowercase, opaque for a confidential source (e.g. conf2026a)
      --keywords stringArray       retrieval keywords, comma-separated (repeatable)
      --meta string                a JSON file (or - for stdin) with "title", "aliases", "author" and "keywords"
      --permission string          permission_status: citable | no-public-citation | internal-never-cite | ai-generated-never-cite | ask-author (default by class)
      --private[=true|false]       the source is private: file it under confidential/ (exclusive with --public)
      --public[=true|false]        the source is public: file it under public/ (exclusive with --private)
      --text string                a file holding the extracted text of a non-text document
      --title string               the exact title (for a confidential source prefer --meta)
      --type string                the CSL item type (default document)
      --url string                 the canonical URL (recorded, never fetched)
      --venue string               the container title (journal, site, publisher)
      --year int                   the year of issue
```

**Example:**

```
abcd library add article.md --public --key example-paper-2026 --title "Example Widgets in Practice"
```

#### `abcd library ask`

Query memory and synthesise a cited answer: Writes a memory page only with --file-back; refuses outside a git checkout.

**Usage:** `abcd library ask <question> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]     with --file-back: check the input and report what would be written; write nothing
      --file-back[=true|false]   file the synthesised answer back as a new memory page
      --page-json string         the answer page dict as JSON (file path, or - for stdin)
      --top-n int                retrieval depth (0 uses the pinned default)
```

**Example:**

```
abcd library ask "why do record ids carry a timestamp?"
```

#### `abcd library cite-check`

Scan text for confidential sources and report each hit by key only: Writes nothing; refuses without a corpus, and exits 1 on a hit.

**Usage:** `abcd library cite-check <file|->`

Scan a file, or stdin with -, for every confidential source's title, aliases and
opted-in authors, through the private banlist's matcher — the engine the pre-commit
guard runs. Offenders are reported by key, field, line and byte offset, never by the
text matched, so the report is safe to relay. The offset counts bytes from the start
of the whole text, not from the start of the line, to the start of the matched span,
which can be the one byte before the phrase that bounds it. Exit 1 when anything is found.

**Example:**

```
abcd library cite-check draft.md
```

#### `abcd library declassify`

Move a published confidential source to public/ in one visible commit: Writes the corpus and commits it; refuses a key that is not confidential.

**Usage:** `abcd library declassify <key> [flags]`

Declassify a confidential source once it is published: `git mv` its folder from
confidential/ to public/ and set the entry's confidential flag and permission_status
(citable unless --permission says otherwise), in one corpus commit. The next
sync-banlist drops its strings, and its ledger lines become flippable.

**Flags:**

```
      --permission string   permission_status after the move: citable | no-public-citation | internal-never-cite | ai-generated-never-cite | ask-author (default citable)
```

**Example:**

```
abcd library declassify example-paper-2026
```

#### `abcd library ingest`

Distil a local file or an https source into cited memory pages: Writes the pages; refuses a URL that is not https.

**Usage:** `abcd library ingest <path-or-https-url> [--dry-run] [flags]`

**Flags:**

```
      --dry-run[=true|false]         check the input and report what would be written; write nothing
      --keep-original[=true|false]   store the original at .abcd/memory/sources/<sha256>.<ext>
      --pages-json string            DistilledPage JSON array (file path, or - for stdin)
```

**Example:**

```
abcd library ingest https://example.com/article.html
```

#### `abcd library init`

Create an empty sources corpus, a git repository with no remote: Writes the corpus in one commit; refuses an existing corpus or one inside another working tree.

**Usage:** `abcd library init`

Create the corpus at its location (0700): a git repository with no remote, an empty
sources.json and a README, in one commit. Refuses an existing corpus, a non-empty
directory, and a location inside another repository's working tree.

**Example:**

```
abcd library init
```

#### `abcd library ledger`

Append an influence line to this repository's ledger, or flip one to cited: Writes one ledger line; refuses a flip for a source that is not public and citable.

**Usage:** `abcd library ledger [flags]`

Append one influence record — {ts, repo, decision_ref, claim, source_key, locator,
influence, cited_publicly: false} — to this repository's ledger in the corpus, and
commit it. The ledger is append-only: a correction is a new line (--corrects N).

--flip N is the person's act of citing line N publicly. It checks the source first
(adr-41 gate 1: the folder is public/ and permission_status is citable), refuses
naming the failing gate, and on success appends a NEW line with cited_publicly true.
An agent never runs it. --list prints the ledger, numbered.

The repository is named by its root commit's first twelve hex digits unless --repo
names it.

**Flags:**

```
      --claim string          what was decided or claimed
      --corrects int          the line this record corrects
      --decision string       the decision influenced: a decision id, an ADR or intent id, or free text
      --flip int              cite line N publicly (the person's act; checks the source's permission first)
      --influence string      the influence: supports | contradicts | method | background
      --list[=true|false]     print the ledger, numbered (read-only)
      --locator string        where in the source (pp., §)
      --repo string           the ledger's repository handle (default: this checkout's root commit, 12 hex digits)
      --source string         the source key
      --used-in stringArray   a repository-relative path the influence landed in (repeatable)
```

**Example:**

```
abcd library ledger --list
```

#### `abcd library lint`

Health-check the whole memory store: Writes a lint report; refuses a store with a blocker finding.

**Usage:** `abcd library lint`

**Example:**

```
abcd library lint
```

#### `abcd library sync-banlist`

Project confidential titles and aliases into the private banlist: Writes the store's generated block; refuses a corpus whose folders and entries disagree.

**Usage:** `abcd library sync-banlist [flags]`

Regenerate the corpus's block in this repository's untracked private banlist
(.abcd/.work.local/private-names.txt, the banlist verb's private layer): every
confidential source's title and aliases, and its authors under ban_authors, as
whitespace-flexible, case-insensitive phrases. Lines outside the block survive.
A corpus whose folders and entries disagree is refused and nothing is written.

--refresh is the pre-commit guard's mode: it updates a private store that already
exists and declares the keyed format, and never creates one. With no corpus, no store
or a legacy store (migrate it with `abcd banlist migrate`) it says so on one line and
exits 0.

**Flags:**

```
      --refresh[=true|false]   the guard's mode: update an existing store only; an absent corpus or store is a one-line notice and exit 0
```

**Example:**

```
abcd library sync-banlist
```

### `abcd lint`

Check this repository against the conventions, every target but outbound: Writes nothing; refuses with exit 2 on an error finding and exit 1 on warnings alone.

**Usage:** `abcd lint [--list | --show <group>] [flags]`

Check this repository against the conventions, every target but outbound.

The text counts the errors and the warnings, each broken into groups by what
clears them, largest first (local paths, network addresses, host names, docs
wording, ...), with the command that shows or clears each group under it, and the
command to run next. --show <group> lists the locations of one group's findings;
--list prints every finding with its rule, location, message and fix, and the
rules skipped as not applicable. --json carries every finding whichever is asked.

Exit 0 clean, 1 on warnings alone, 2 on any error finding or a rule that cannot run.

**Flags:**

```
      --list[=true|false]   print every finding with its rule, location, message and fix, and the rules skipped
      --root string         repo root to lint (default: current working directory)
      --show string         list the locations of one group's findings: local-paths, addresses, hostnames, secrets, tool-traces, not-scanned, docs, positioning, site, layout, router, decisions, other
```

**Example:**

```
abcd lint
```

#### `abcd lint docs`

Lint the docs for change-narration, broken links, citations, and stray root markdown: Writes nothing; refuses a tree with a blocker finding.

**Usage:** `abcd lint docs [--list | --show <family>] [flags]`

Check the documentation against .abcd/docs-lint.json: change-narration, broken links,
banned words and the other rules it arms, over the roots it names.

At a terminal the text counts the findings by severity, each broken into rule families,
largest first, with the command that lists a family's locations under it.
--show <family> lists those locations; --list prints every finding, one
`path:line: [SEVERITY rule] message` row each, then the count, which is what it prints
whenever its output is not a terminal, so the gate's log in CI names each finding.
--json carries every finding whichever is asked.

Exit 0 when no blocker survives, 1 on a blocker, 2 when the lint could not run.

**Flags:**

```
      --config string               path to docs-lint.json (default: <root>/.abcd/docs-lint.json)
      --list[=true|false]           print every finding, one row each, then the count: the text a pipe or CI always gets
      --release-gate[=true|false]   run as the release gate: a citation past its staleness threshold blocks instead of warning (release-time only)
      --root string                 repo root to lint (default: current working directory)
      --show string                 list the locations of one rule family's findings, named as the summary's commands name it
```

**Example:**

```
abcd lint docs
```

#### `abcd lint identity`

Show this repository's identity block and every surface held to it: Writes nothing; refuses a repository that records no identity block.

**Usage:** `abcd lint identity`

**Example:**

```
abcd lint identity
```

#### `abcd lint outbound`

Judge one outbound text against the session-URL, tool-footer and quoted-person policy: Writes nothing; refuses a text carrying any of the three with exit 1.

**Usage:** `abcd lint outbound [FILE] [flags]`

Judge one outbound artefact — a commit message, a pull-request body, an issue, a
comment, a release note — against abcd's outbound policy: never a live
agent-session URL, never a tool's own attribution footer, and never a
quotation of a person (the product thinker, the technical facilitator or
the person given a quoting word and then a quoted span). With --label pr-body
it also holds the body to RS004, refusing an issue id no Resolves: or Refs:
line declares, and warns, without refusing, of an HTML comment, which the
rendered page hides and every gate reads.

Reads FILE, or standard input when FILE is absent or `-`. It REPORTS and REFUSES;
it never rewrites the text it was given, because the text belongs to whoever
wrote it. Exit 0 clean, 1 the artefact is refused, 2 the check could not run.

**Flags:**

```
      --label string   what the artefact is (commit-message, pr-body, issue, comment) — it names the artefact in the report (default "outbound-artefact")
      --root string    repo root supplying the scanner configuration (default: current working directory)
```

**Example:**

```
abcd lint outbound pr-body.md
```

#### `abcd lint site`

Gate the built website, rendering it first when absent: Writes only inside the output directory; refuses a site failing any gate with exit 1.

**Usage:** `abcd lint site [flags]`

**Flags:**

```
      --base-path string       path the site is served below on its host, such as /widgets/ for a project's GitHub Pages address; every root-absolute link is placed under it (default "/")
      --out string             built output directory to check (rendered first if absent) (default "site")
      --project[=true|false]   gate a project site, every page built from what abcd writes to the repository and the interface words, styles and scripts taken from the binary; .abcd/site.json then holds the site's settings only
```

**Example:**

```
abcd lint site
```

### `abcd memory`

Count the memory notes in both layers and name any layer it cannot read: Writes nothing; refuses an unknown sub-verb.

**Usage:** `abcd memory`

Keep memory notes: short lessons an agent writes so a later session does not
relearn them. Personal notes live in the machine layer, `~/.abcd.noindex/memory.json`;
notes a person promoted into the project live in its `.abcd/memory.json`, beside each
rules.json. Both are read with the trust checks the rules layers get.

Bare `abcd memory` counts the notes, broken down by reach: personal notes tied to
this repository, recalled everywhere or tied to other repositories, and the notes
in the project's file; it names any layer that could not be read and why.
`abcd memory add` writes one note to the machine layer and nothing else, after a gate refuses any note holding a secret, a
network address or a name this checkout's private banlist holds. `abcd memory
list` shows every note with its body, recall words, stamps and reach; `abcd
memory remove <mem-id>` removes any personal note. A note in the project's file
is removed by editing that file in a reviewed change, never by this verb.

Exit 2 on a refusal, with nothing written.

**Example:**

```
abcd memory
```

#### `abcd memory add`

Write one memory note, its body read from stdin: Writes ~/.abcd.noindex/memory.json only; refuses a secret, a network address or a private name.

**Usage:** `abcd memory add --title <title> --recall <word> --by <vendor:model> [flags]`

Write one note to the machine layer, the body read from stdin. The note is
stamped with the writer (--by, the Assisted-by form <Vendor>:<model-version>),
the clock's time and the host's session id (--session; without it the session
is recorded as unknown, and the write says so). It is tied to this repository
unless --everywhere recalls it in every repository; such a note has been
checked against this checkout's private names only, and the write says so.
--moved-from-host stamps a lesson the person pointed at in the host's own
memory files; the text still arrives on stdin, since add takes no path.

Exit 2 on a refusal — a field past its limit, a secret, a network address or
a private name, a session shaped like a link — with nothing written.

**Flags:**

```
      --by string                      the writer, in the Assisted-by form <Vendor>:<model-version>
      --everywhere[=true|false]        recall the note in every repository, not only this one
      --moved-from-host[=true|false]   stamp a lesson the person pointed at in the host's own memory files
      --recall stringArray             a word or short phrase a later prompt would use (repeatable, 1 to 12)
      --session string                 the host's id for this session; without it the session is recorded as unknown
      --title string                   the note's title, one line of at most 120 characters
```

**Example:**

```
abcd memory add --title "The tests need the race flag" --recall test --recall race --by Example:model-1 < note.txt
```

#### `abcd memory list`

List every memory note with its body, recall words, stamps and reach: Writes nothing; refuses any argument.

**Usage:** `abcd memory list`

List every note in both layers: its id, title, body, recall words, who wrote
it, when and in which session, its origin, and its reach (this repository,
everywhere, another repository, or the project's file). Read-only.

**Example:**

```
abcd memory list
```

#### `abcd memory remove`

Remove one personal memory note, whoever wrote it: Writes ~/.abcd.noindex/memory.json only; refuses a note in the project's file.

**Usage:** `abcd memory remove <mem-id>`

Remove one personal note from the machine layer, whoever wrote it, run by a
person or by an agent at a person's request. A note in the project's file is
removed by editing that file in a reviewed change, and is refused here.

Exit 2 on a refusal, with nothing written.

**Example:**

```
abcd memory remove mem-2609010000000001
```

### `abcd mode`

Print or set whose answer the agent loop is waiting on: Writes the state only when setting it; refuses an unknown state or a checkout with no local tier.

**Usage:** `abcd mode [<state>] [flags]`

Print or set the waiting-on state behind the status line's badge.

Bare `abcd mode` shows the stored state: `managed` (abcd is here and nobody
is waiting), `facilitator` (the loop is parked on the facilitator, the person
at the terminal running the agents), or `product-thinker` (the loop is parked
on the product thinker, who answers on a surface of their own). An absent
store reads as `managed`. While an away record holds, it says when the away
mode ends, with how many steps are queued beneath; --json carries both under
`away`, absent otherwise. A record an agent's session closed with `abcd mode back`
is shown whole (its open, classed and settled steps, items handed back, stops and
who closed it; `closed_by_agent` in --json) until the person runs `abcd mode back
--ack` at their own terminal. Below that, it counts the host's approval prompts that
met nobody at the terminal in the last 24 hours, by whether abcd refused them
and the agent went on or they waited for an answer. --list shows the queued
steps under a heading of their own, oldest first, each with when it was queued,
then the prompts one line each, newest first: whether it was refused or waited,
what it wanted, since when and which session. --json carries the steps under
`away.steps` beside the count, and the prompts under `prompts`, absent when
there are none. While an away record holds, --list ends with the AWAY block the
hooks give a session, under `away.block` in --json: the prompt hook sends it
once and then names this command.

`abcd mode <state>` sets it. Two writers share the verb: the agent runs it
when it stops for a verdict or before it asks a question, naming whom it is
addressing, and the human runs it by hand to say which hat they wear. The state lives per checkout at
`.abcd/.work.local/mode`, so only a repository abcd manages — one that has
the local-ephemeral tier — can hold it; elsewhere the set refuses and creates
nothing. The next status-line refresh and the bare `abcd` board read the
same file.

A question headed by its number (Q1, Q2/5) names no person, so set the state
to the person it is for before asking it; when abcd's question comes through
the host's question tool, the guard admits it under that state and marks the
question open. A question in the older form, a role word first (Product Q2),
still sets the state from its role (Product to product-thinker, Tech and
Setup to facilitator). The answer resets the state to `managed` and says so once on
stderr: the question tool's PostToolUse hook resets it when the answer comes
back, and the prompt hook on the next human message where the host runs no
PostToolUse. A state set by hand with no question open is left as it is.

Where this machine has no status surface — no `~/.abcd.noindex/statusline.json`, or
one with `disabled` set — the set form prints one line naming whose answer
is owed, once, because the verb call is the stop. Setting `managed` owes
nobody and prints nothing; with a surface installed nothing is printed at
all. With --json the notice is a field. Both forms make no network request.

Exit 2 on a refusal — an unknown state, no local tier, or no checkout —
and nothing is written on any of them.

The away mode sits beside the badge, not as a fourth word: `abcd mode
autonomous [--until <time>] [--hold-pushes]` records that the person is away,
`abcd mode queue "<step>" --act <class>` keeps a step for their return, bare `abcd mode
queue` lists what is queued and writes nothing, and `abcd mode back` ends it
and prints what was queued and recorded. While it holds, setting
`product-thinker` or `facilitator` is refused (exit 2), naming `abcd decide`:
a stop parked on a person who is away is a question nobody answers. The away
mode grants no rights; the person's standing instruction decides what is pushed.

**Flags:**

```
      --list[=true|false]   list the steps queued for the person's return, oldest first, and the approval prompts that met nobody in the last 24 hours, one each, newest first; --json carries both either way. While the away mode holds, it ends with the AWAY block the hooks send
```

**Example:**

```
abcd mode
```

#### `abcd mode autonomous`

Record that the person is away and sessions work on, until a time or open-ended: Writes the away record; refuses an end already past or past seven days.

**Usage:** `abcd mode autonomous [flags]`

Record that the person is away, for every working copy of this repository on
this machine: who set it (the holder name reservations resolve without a
network read, else git's user.name), from which working copy, and when it ends.

--until takes a clock time (its next occurrence, local time, as 09:00) or a
timestamp (2026-10-19T09:00, or RFC 3339). Without it the mode is open-ended,
and every record ends seven days after it was set at most: an --until past that,
or one already past, is refused. --hold-pushes records the person's word that
pushes wait for their return; it narrows what sessions do and grants nothing.

The away mode grants no rights: the person's own standing instruction decides
what is committed, pushed, and opened or merged as a pull request. It ends at its
time or with `abcd mode back`; a prompt never ends it. Setting it again keeps
whatever is queued or recorded and not yet read, a record an agent's session
closed included until the person acknowledges it (`abcd mode back --ack`).

Setting it from a session whose setting reads as off a profile prints one line on stderr opening
WARNING:, after the set, naming what abcd cannot check and addressed to the person. The mode is set and
the exit code is the same either way: it warns and never refuses. abcd reads one setting in the session's environment, and every doubt reads as off a profile, a host
reporting no such setting included. This reads one setting and proves no wall, and the setting's value
changes nothing the session holds. abcd start, typed by the person in a plain
terminal, starts a session on a profile. A profile is a separate login and settings on one operating-system
account, and a stage's shell reads what the account can.
abcd drain --drive is the unattended start: it runs agents of its own on a separate login, with named tools, checked at its start.

The record lives in ~/.abcd.noindex/away/<root-sha>/record.json, keyed on the repository's
root commit, and is changed under its lock, which only `abcd mode back` goes
around. A record merely past its 64 KiB is carried, its oldest lines let go.
Settled steps are kept beside it in settled.json, and the fields added since
v0.19.1 in extras.json, so an older build's write of the record erases neither.
A side file or record.json that is gone, or an agent's close an older build set
over, is named in a note that bare `abcd mode` shows. So is the away sentinel
of a record not yet ended or read that had gone when the mode is set again,
which is also said on stderr.
Exit 2 on a refusal (an unreadable or past --until, one past seven days, no local
tier, no checkout, or a record or lock that is not safely this account's) with
nothing written. No network request.

**Flags:**

```
      --hold-pushes[=true|false]   the person's word that pushes wait for their return (grants nothing)
      --until string               when the mode ends: a clock time (09:00) or a timestamp; open-ended (seven days at most) when omitted
```

**Example:**

```
abcd mode autonomous --until 09:00
```

#### `abcd mode back`

End the away mode, printing what was queued and recorded one line each: Writes its ending whatever the record's or lock's state; refuses outside a git checkout.

**Usage:** `abcd mode back [flags]`

End the away mode: print one plain line per queued step, per item handed back
and per recorded stop (a stop at the host's cap is labelled "possibly forced by
the cap"), record who ended it and from which working copy, and close the record.
On a record whose time has already passed it prints the same and closes it. With
no record, or one already closed, it says there is nothing to end.

A session runs it only on the person's word in that session. It ends the mode
whatever state the record is in: one past its 64 KiB is printed whole and kept
with its oldest lines let go and counted; one that does not parse, or is not
safely this account's, is kept as record.json.unreadable-<UTC time>, extras.json
with it, and replaced by a closed record, printing nothing from it; and a lock
not had in time is gone around. Each is named on its own line. With nothing left
to end, your own back still prints the settled steps no back printed.
Each queued step it shows the person for the first time is one line of the
answers log (.abcd/.work.local/answers.jsonl in the main checkout), named by a
key made from the step's time and words, never by its words; a close from an
agent's session shows the person nothing, so it logs nothing.

From an agent's session it is not refused, and the closing records the session
id and that it was an agent's. A process is an agent's session when a host's
session marker or a run stage's variable is set, or when its standard input
and standard output are not both a terminal, as `abcd decide --reviewed`
judges its caller. Where that mark, or a copy of a file it would replace, cannot
be kept, or the closing cannot be read back, an agent's close is refused (exit 2)
and the mode is not ended. An unreadable extras.json is kept aside before the
record is closed, a later back that finds no record it can read names the
copies kept before. A record with steps still open that an older build closed,
where this build had written an away record before, waits for --ack, its
closer not known.
A record an agent's session closed stays in front of the person: bare `abcd
mode` and `abcd mode queue` show what it held (its open, classed and settled
steps, items handed back and stops) and who closed it, its steps may still be
settled, and setting the mode again carries it (should that record lapse unread,
the same view returns), until the person runs `abcd mode back --ack` at their
own terminal, or, once the mode is set again, their own `abcd mode back`: that is
what empties a carried queue. --ack marks the agent's closing acknowledged,
printing the record's lines and logging each open step not yet shown, and
closes a carried record that lapsed unread as the person's, so nothing of it
is shown or carried again; it writes nothing when none waits, and while a
carried record holds, the person's own `abcd mode back` ends it. From an
agent's session --ack exits 3 and writes nothing. A known limit remains: a
process at a terminal with no marker set passes as the person's. A record
the person closed needs no acknowledgement.
No network request.

**Flags:**

```
      --ack[=true|false]   acknowledge, at your own terminal, a record an agent's session closed, so it is no longer shown or carried
```

**Example:**

```
abcd mode back
```

#### `abcd mode queue`

Queue a step for the person's return, or list the queue bare: Writes nothing bare, only the away record; refuses with no away record, or on auto no --act.

**Usage:** `abcd mode queue [<step>] [flags]`

Queue one step for the person's return, while the away mode holds: an act only
the person may approve, which a session queues instead of asking, then carries on
with other work. `abcd mode back` prints each queued step on one line.

Bare `abcd mode queue` counts the steps queued in a record not yet ended and lists
them, one per line, oldest first, and writes nothing: the away mode holds as
before. With no record, or one already ended, it counts none. With --json it
carries the count and the steps. A record an agent's session closed with `abcd
mode back` is listed the same, with who closed it, its items handed back and
its stops (`closed_by_agent` in --json), until the person runs `abcd mode back
--ack` at their own terminal; so is --settled, and its steps may be settled. A
record carried from it by setting the mode again shows the same once it lapses.

Queuing a step exits 2 when no away record holds (ask the person instead), on an
empty step or one over 500 characters, and when the queue is full (no step is
ever cut); either form exits 2 when the record or its lock is not safely this account's.
While facilitator.mode is auto (as the default branch or your own config sets
it), a step needs --act <class>, one class of act reserved to the person: embargo-approve, publish, outward, delete, own-settings, secret, money, ruleset, browser, dependency, release-signoff, decision-review, held-push, other-reserved.
Two more queue a matter, and the step gives the reason: asked-for says what
the person wanted to be consulted on, and critical names the harm.
Without one it exits 2: a technical or product question is settled with
`abcd decide`, not queued. An unknown class exits 2 in any mode; outside auto
--act is optional. An other-reserved step that names neither a command page
nor a brief invariant exits 2 too. The class is kept with the step and shown
in the listing.
Nothing is written on any refusal. No network request beyond the mode's read.

An open step is never deleted, but one the session or the person has since settled stops
being owed: `abcd mode queue --settle <handle> --by <dcn-id|iss-id|short reason>`
marks the open step with that handle (the listing shows each step's handle,
which stays the same) settled, keeping what settled it, the session's working copy
and when. The listing, --json, the away line and the stop check count open steps
only; `--settled` lists the settled ones, and `abcd mode --list` and `abcd mode
back` list them under a heading of their own, with the session id where the
environment set one and whether an agent marker was set. While a record holds,
the plain form of bare `abcd mode` only counts them. A settled step moves
whole out of the queue into settled.json beside the record, freeing its room, and
is never let go; a settle that would take settled.json past 63 KiB exits 2, naming
the file, and the step stays open. A new step the queue has no room for is
refused, naming the budget. Settled steps an older build let go are counted in a
line those listings print.
A step queued under an --act class is the person's to settle: from an agent's
session (a host's session marker or a run stage's variable set, or standard
input and standard output not both a terminal, as `abcd mode back` judges)
--settle on it exits 3, naming the act, and writes nothing; a process at a
terminal with no marker set passes as the person's, a known limit. A step with
no class may be settled by anyone; one whose class cannot be known (an older
build queued it, or extras.json was lost) is the person's. --settle exits 2, writing nothing,
on a handle naming no open step (a settled step is not open, so it is refused
too) and on a --by that is blank or over 200 characters.

**Flags:**

```
      --act string             the class of act reserved to the person this step is, or the matter (embargo-approve, publish, outward, delete, own-settings, secret, money, ruleset, browser, dependency, release-signoff, decision-review, held-push, other-reserved, asked-for, critical); required while facilitator.mode is auto
      --by string              what settled the step: a decision or issue id, or a short reason
      --settle string          mark the open step with this handle (the listing shows each) settled, keeping it; needs --by
      --settled[=true|false]   list the settled steps with their settler instead of the open ones
```

**Example:**

```
abcd mode queue "approve the embargo close for the example advisory" --act embargo-approve
```

### `abcd needs`

Read the repository's tool list and what this computer registered or waived for it: Writes nothing bare; refuses a list or registrations file it cannot read.

**Usage:** `abcd needs`

Read this repository's list of the outside tools it needs (.abcd/needs.json) and what
this computer holds for each: where a registered copy lives, or that the tool is waived
for this repository. The list holds a tool's name, why it is needed and, for Go, the file
that declares its version, and never where a copy lives: only a person says that, on
each computer, with `abcd needs register`.

Bare it reads and writes nothing else. The only program it runs is git, to find the
checkout and its first commit, and it makes no network request; a reason is shown as
data. It checks no fingerprint: a registered copy is named as it was registered.

Exit 0, or 2 when the list or the registrations cannot be read.

**Example:**

```
abcd needs
```

#### `abcd needs add`

Put a tool on the repository's list, with why it is needed: Writes the list, and a typed path's registration; refuses no terminal or an entry off its grammar.

**Usage:** `abcd needs add <tool> --why <reason> [--path <path>] [--version-file <file>] [flags]`

Put a tool on this repository's list (.abcd/needs.json), with why it is needed and, for
Go, the file that declares its version (go.mod, or go.work; go.mod by default when it
exists). The list never holds a path: --path registers where the copy lives on this
computer, as `abcd needs register` does, and is needed only when this computer has not
registered the tool already.

A name is a lowercase program name, never a shell, git, abcd, node or a command a runner
starts. A reason is at most 160 characters of letters, digits, spaces and plain
punctuation, with no path separator, ~, $, backtick or quote, so it can describe a place
in words but never carry a path to type.

It is the person's own act: it refuses a caller whose input or output is not a terminal,
and the shell guard refuses it to an agent. That is a filter against mistakes, not a
boundary. The list is a file in the working tree, committed as any change is.

Exit 0 when listed, 1 when the registration was not confirmed, 2 on a refusal, with
nothing written.

**Flags:**

```
      --path string           where the copy lives on this computer, typed by you; needed only when it is not registered here
      --version-file string   for Go, the file at the repository's root that declares its version: go.mod or go.work
      --why string            why the repository needs the tool, shown as data; no path separator, ~, $, backtick or quote
```

**Example:**

```
abcd needs add jq --why 'reads the release manifests' --path /opt/homebrew/bin/jq
```

#### `abcd needs register`

Record where a tool lives on this computer, with its fingerprint: Writes the registrations file on a yes; refuses no terminal, and a copy the judge refuses.

**Usage:** `abcd needs register <tool> <path>`

Record where a tool lives on this computer: the absolute path a person types, the file it
resolves to and that file's SHA-256, in ~/.abcd.noindex/needs.json. Registering Go records go at the
path and the gofmt beside it, each with its own fingerprint; any other tool records its one
file. A copy registered once serves every repository that lists the tool.

Before anything is written it shows, for each program, the path, where each link on the way
points, the file's owner and when its contents and its metadata last changed, all read from
the file itself, and asks; only a yes records it. It refuses a relative path, a path whose
last part is not the tool's name, a copy inside this repository, any of its checkouts or the
worktree store, one reached through a folder others can write, and one owned by an account
other than this one or root (a package manager's prefix that its own account owns cannot be
registered, only waived). A link and what it points at are held to the same rule. A refusal
names the path typed, or a folder above it, and no other. It downloads nothing, runs nothing
and makes no network request.

It is the person's own act: it refuses a caller whose input or output is not a terminal, and
the shell guard refuses it to an agent. That is a filter against mistakes, not a boundary.

Exit 0 when registered, 1 when not confirmed, 2 on a refusal, with nothing written.

**Example:**

```
abcd needs register go /usr/local/go/bin/go
```

#### `abcd needs waive`

Pass a tool for this repository on this computer: Writes the registrations file; refuses no terminal or a shallow checkout.

**Usage:** `abcd needs waive <tool>`

Pass a tool for this repository on this computer, recorded in ~/.abcd.noindex/needs.json against
the repository's first commit: the person's word that this computer does not need the tool
for this repository, so a command needing it may fail mid-run. It is the answer for a tool
this computer does not need, or a copy that cannot be registered. No repository configuration
and no flag can set a waiver. The first commit is read as the commits store it, which no
replace ref or graft moves; a shallow checkout, whose first commit is not known, and a
history with more than one first commit get none.

It is the person's own act: it refuses a caller whose input or output is not a terminal,
and the shell guard refuses it to an agent. That is a filter against mistakes, not a
boundary.

Exit 0 when waived, 2 on a refusal, with nothing written.

**Example:**

```
abcd needs waive golangci-lint
```

### `abcd peers`

List what peers hold that this checkout lacks, and the reservations: Writes the fetched reservations, re-arms withdrawn merges; refuses outside a git checkout.

**Usage:** `abcd peers [--list | --show <kind>] [flags]`

Count what this checkout's peers hold that it does not, before capturing, fixing or
filing anything: the peers read and those skipped, the reservations held, and
the records that differ here, one row per way they differ, each record counted
once however many peers carry it: open there and not here, closed there and open
here, drafted there and not here. --show open, closed or drafted lists one way's
records, by id and title; --list lists each peer with its rows, then every
reservation with its record, state, holder, effective expiry and footprint. A
peer is a linked worktree sharing this repository's git
common dir, read off its disk so an uncommitted capture is seen, or a local
branch no worktree has checked out, read from the object store.

Per peer, three kinds of row: an issue open there and absent here; an issue
open here and resolved or won't-fixed there; an intent drafted there and
absent here. A peer whose worktree directory is gone, or whose branch is
merged into the default branch (a worktree only when its record folders are
also clean), is skipped and counted. A peer git refuses to answer for, one
whose common dir is another repository's, or one whose ledger holds an id in
two status folders is named with the reason and not read; a gone or refused
worktree's branch is then read from the object store instead.

Then the reservations on the shared remote: one fetch from origin of every
abcd/reserve/ branch (and every abcd-reserved/ branch an older release
wrote, a subject held under both shown once), with pruning, and of the
default branch, then every
reservation with its record, holder, footprint, effective expiry and state
(live, expired, released, or unreadable with its reason and the end of its
hold), a live drain lane's stage when its renewal names one, the worktree of
this repository on this machine that made one (by its folder's name, with
parent folders added only where two would otherwise read alike),
each person's count of live reservations, the reader's own counted by copy
(this copy, each such worktree, elsewhere) against the ceiling, named by
the layer that set it: reservation.max_live in the repository's
.abcd/config.json at origin's default branch, which this machine's own
figure may only lower, ten when neither sets it; with a warning from four
fifths of it, since every session and account on the same login counts
toward the same total; under it, while a drain is in progress here, its lanes in
work against the limit it began with and the layer that set it (drain_in_work),
and a
line for each release being cut (a live
rel-vX.Y.Z reservation, which holds every other session's merge until its
tag is on origin). Then each holder's hand-backs of the last day, from the
same view: the record and kind of each released tip marking one, newest
first, the newest ten shown and the rest counted; one dated more than five
minutes ahead of this computer's clock is not shown. Then each release's
withdrawn pull requests (release_withdrawals): those a live release holds or
admitted, a lease that lapsed before the release ended (ended by its own
person's next act five minutes after), those an ended one has still to re-arm
(yours, or another person's, named
with whose), and those its tombstone skipped for their owners; and those a
later commit on a recent release's branch dropped (lost_withdrawals). The fetch
reads origin's release tags with the reservations; it updates the
remote-tracking reservation branches and the release tags abcd keeps under
refs/abcd/release-tags/, stamps when it ran in the local tier, with when it
first fetched each reservation dated ahead of this computer's clock or
undated, and keeps there each verdict of the forge's record of pushes that
never changes. One more act follows it, only when a release has ended (its tag on
origin, or a tombstone its holder pushed) with pull requests you withdrew for
it not yet re-armed: a tombstone is pushed first, then each one the forge's
record of pushes says you recorded is re-armed through gh in the form you
recorded, pinned to its withdrawn head, or skipped when its head
moved, it was closed or merged, or it can only be merged by hand, and a second
tombstone records every state (settled). Each pull request re-armed, found
armed or skipped for its owner then gets one fixed comment, and a comment
that fails is named in settled.failures. Nothing else is written or posted. The release-tag refs are ordinary
refs of this checkout, so git log --all lists the commits they name and
git push --mirror would push them. A checkout with no remote named origin
lists no reservations.
When the fetch fails, the reservations are listed as last fetched, with that
view's age, and the failure is named on stderr and in fetch_error.

When ~/.abcd.noindex/holder-ids is there and its guarded read refuses it, no
declared id is read as yours, and one line on stderr names the class of the
refusal, never the file's contents (holder_ids_refused in --json).

When your holder id is set or kept but refused (ABCD_HOLDER_ID set to
anything but one holder id, or ~/.abcd.noindex/holder-id refused by its
guarded read), no hold or withdrawal under it is read as yours, and one line
on stderr names the class of the refusal, never the value or the file's
contents (holder_id_refused in --json).

A worktree is named home-relative (~/...), or by its directory name when it
sits outside HOME, on every stream. Exit 0 whatever the peers hold; exit 1 when
the reservations could not be fetched; exit 2 outside a git checkout.

**Flags:**

```
      --list[=true|false]   list each peer with something to say and its rows, then every reservation with its holder, footprint and expiry; --json is the same report
      --show string         list the records of one kind, each once, by id and title: open, closed, drafted
```

**Example:**

```
abcd peers
```

### `abcd reading`

Render the cold-reading assembler's state: Writes nothing; refuses any argument.

**Usage:** `abcd reading`

Assemble the input a cold reading is handed.

Blindness is a property of the input, not a promise the reader makes: a positive include
table names what may travel, fields are projected out of records rather than files copied
whole, and a hashed manifest records what was passed so a reader can judge contamination
rather than accept a disclosure on trust.

Bare `abcd reading` renders the assembler's state and writes nothing: the table's
rows, the definitions that resolved, the runs staged, and each interrupted ingest
or leftover stage by name. --json names each staged run, definition and position.

**Example:**

```
abcd reading
```

#### `abcd reading assemble`

Assemble one reading's input and its hashed manifest at one position: Writes both artefacts; refuses a target that is not HEAD or a commit sha.

**Usage:** `abcd reading assemble --position <position> --target <HEAD|sha> [flags]`

Walk the repository under the include table at one reading position and write two
artefacts: the assembled input, which carries no repository path, and the manifest,
which maps every passed item back to its path, its field and its hash.

The invocation is a position and a target state, and nothing else. --position takes
one of four closed tokens; --target takes HEAD or a hexadecimal commit sha of 7 to 40
digits, because a branch or a tag moves and the manifest's re-runnability rests on a
reference that cannot. Both are required.

What the reading is handed comes from the committed preset entry for the position, in
.abcd/config/reading-presets.json, applied with no operand. Changing it is a commit to
that file, reviewed and inside the dirty gate; the manifest records the entry applied
and its hash, so a run is reproducible from the commit it names.

**Flags:**

```
      --dry-run[=true|false]   write nothing; with --out the two artefacts still land in that directory
      --out string             an empty or absent directory the assembled input and the manifest are written to,
                               for inspection: reading ingest finds a run only in the local-tier run directory,
                               so a run written here cannot be ingested (default: the local-tier run directory)
      --position string        the reading position: widening | entailment | comparative | detection
                               (comparative derives its candidate set from the record: the one committed
                               widening run at the target whose items carry no disposition and no
                               admission — at the target, or at an ancestor of it across which only the
                               readings store and the issue ledger changed, so a run's own records can be
                               committed between its ingest and this assembly. None, or more than one,
                               refuses and lists the runs)
      --target string          the commit the assembly describes: HEAD, or a hexadecimal sha of 7 to 40 digits
```

**Example:**

```
abcd reading assemble --position widening --target HEAD
```

#### `abcd reading ingest`

Validate the JSON one cold reading returned: Writes its reading records; refuses output the position's licence does not allow.

**Usage:** `abcd reading ingest --reading-json <path> [--dry-run] [flags]`

Validate the JSON a cold reading returned and write its reading records.

The verb checks what the reading was LICENSED to produce, not only what it saw: the
supply regime is read from the position's definition and compared with the output's own
claim, and an item carrying a reserved name as one of its own fields is refused with the
licence stated. The reserved-name table is read at the run's own regime, one row per
regime, and the generative regime has no row: no name is reserved at the generative
position.

Item identifiers are minted here. The payload carries none, so a supplied one is refused
as an unknown field. A refusal becomes DURABLE once the run's identity is proven — the run
id resolving to a parked manifest whose content hash matches — and from there a list-level
refusal writes refusal.json under the run's directory; before that point nothing durable is
written anywhere. No OTHER run's durable state is touched until the whole payload validates:
a refusal after the run is proven writes its refusal record and nothing else, and the one
delete it makes is on its OWN run id — the records of an earlier attempt at it that never
committed. The reading records land as one batch and the run metadata is written last as the
commit marker: a run without one never happened.

An ingest interrupted before that marker leaves an orphaned stage, and every invocation names
it. Only the next one whose payload validates sweeps it: where the run reached no commit
marker the sweep ROLLS THAT RUN'S READING RECORDS OUT OF THE COMMITTED LEDGER, because the
run never happened; where the marker is there the run stands and only the stage goes. A
refused run reports the orphans it left in place, and the ids a sweep removed are reported as
rolled_back_records on every exit, including a failing one.

Every stored finding is matched against the record as a capture is: its pattern and body are
compared with the open and resolved issues, the intents and every earlier reading item, never
with another item of the same run, and a likely repeat is written onto the reading record as a
duplicates: or refines: link and shown, printed and as matches in --json.

With --dry-run the output is judged as above, short of the ledger writer's own matching,
redaction and refusals, which run only when it writes, so a practice run that passes can
still be refused there. Nothing is written: no reading record, no refusal record, no stage,
no sweep and no run metadata. The report names each file the ingest would write; a refusal
the ingest would record says where instead.

**Flags:**

```
      --dispatch string        send the parked run <rdg-N> to the provider its position is pointed at (oracle.roles.cold-reading-<position>) and ingest the answer
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --reading-json string    path to the JSON the cold reading returned
      --route stringArray      route one agent for this run: <agent>=<tier>[@<connection>][?k=v,...], tier one of local | economy | frontier | host-decides (one per agent this invocation dispatches, and each invocation dispatches one; wins over every accepted routing table for this run alone, and the receipt records it verbatim)
```

**Example:**

```
abcd reading ingest --reading-json reading.json
```

### `abcd reflect`

Render the seed a cut release's retrospective interview opens from: Writes nothing; refuses a release that shipped no intent, or an intent id.

**Usage:** `abcd reflect <release-tag>`

Open the retrospective for a cut release: render the seed the interview opens from —
the intents the tag shipped, which of them carry audit notes, the intents targeted at
the release that have not shipped, the changelog section, the computed metrics and the
release's cut timing beside the previous release's, read from the cut-timing log
`abcd launch` keeps in the main checkout's local tier — and write nothing. `reflect write` writes the retrospective from the answers.

The release is the only grain: an intent id is refused, because per-intent
reflection is the intent audit's (`abcd intent audit <itd-N>`).

**Example:**

```
abcd reflect v0.11.0
```

#### `abcd reflect interview`

Run a cut release's retrospective interview in a plain Terminal on your own route: Writes the answers record and README; refuses with no route of yours.

**Usage:** `abcd reflect interview <release-tag> [--answers <file>] [--answered-in <place>] [--proceed] [flags]`

Run the retrospective interview in a plain Terminal, with no host session: the reflection-composer,
on the runner the person routed it to in their own machine's config, writes each question, abcd
draws it and takes the answer, and the outcome is filed through reflect write's own checks. With
no route of the person's to a runner it refuses before anything runs, writing nothing. Off a
terminal the questions are answered from --answers, by ordinal (Q1, Q2, ...).

**Flags:**

```
      --answered-in string     where an answers-file entry that names no place was answered: Terminal | Claude Code; Terminal, or the host whose question tool asked it, as its plugin page passes; recorded with each answer (default "Terminal")
      --answers string         answer the questions from this answers file (JSON: schema_version, interview "retrospective", answers by ordinal Q1, Q2, ...) instead of drawing them; the run refuses at the first question the file does not answer
      --proceed[=true|false]   run although intents targeted at the release are unshipped (the person's confirmation)
```

**Example:**

```
abcd reflect interview v0.11.0
```

#### `abcd reflect write`

Write a cut release's retrospective from the interview's answers: Writes its README once; refuses a thin answer or unconfirmed unshipped work.

**Usage:** `abcd reflect write <release-tag> --answers <file> [flags]`

Write the retrospective for a cut release from the interview's answers, a JSON
object with one {"answer", "follow_up"} entry per asked section (went_well,
could_improve, lessons, decisions). It refuses, writing nothing, while an answer is
under the floor and its follow-up is unanswered, while intents targeted at the release
are unshipped and --proceed was not given, and when the retrospective already exists.

**Flags:**

```
      --answers string         the interview's answers, a JSON file
      --proceed[=true|false]   write although intents targeted at the release are unshipped (the person's confirmation)
```

**Example:**

```
abcd reflect write v0.11.0 --answers answers.json
```

### `abcd report`

File a defect report or an enhancement proposal about abcd: Writes it into your account's inbox; refuses a malformed field or a filesystem path.

**Usage:** `abcd report [<file>|-] [flags]`

File a written account about abcd itself, from a repository abcd manages, into
the inbox in the user account's machine store (`~/.abcd.noindex/inbox/`). Nothing is
written into this repository or into abcd's, and nothing becomes a record until
a person or a session runs `abcd inbox promote`.

`abcd report --template` prints the skeleton: a block of fields between `---`
lines (template version, kind, severity, category, title, the abcd version and
surface in play, an optional remedy and evidence pointers) and the prose below
it. `abcd report <file>` validates a filled report and files it; `-` reads it
from stdin. Bare `abcd report` opens the skeleton in $VISUAL or $EDITOR when
the session is a terminal, and files what is saved.

The report is held to the template: a missing or malformed field is refused
naming the field, a report over 32 KiB or carrying a control byte is refused,
and a field naming a filesystem path is refused, because a report points at
records, commits and URLs, never at a location on a machine. abcd names the
file from the time and this repository's root-commit key; the verb prints the
report's id and where it landed.

Exit 2 on a refusal, with nothing filed. Exit 1 when filing fails (the inbox
cannot be created, every id drawn this second is taken, the write fails), with
nothing filed. After the editor ran, both name where what was written is kept.

**Flags:**

```
      --template[=true|false]   print the report skeleton to fill (writes nothing)
```

**Example:**

```
abcd report --template
```

### `abcd reserve`

Reserve an issue, intent or release on the shared remote, or release it: Writes one commit to its origin branch; refuses what someone else holds, with exit 3.

**Usage:** `abcd reserve <record-id> [flags]`

abcd reserve <record-id> --footprint <path> [--footprint <path>…] [--take-over] [--lease <duration>]
abcd reserve --renew <record-id> [--lease <duration>]
abcd reserve rel-vX.Y.Z --admit <pr>
abcd reserve <record-id> --release
abcd reserve --holder
abcd reserve --sweep [--apply] [--older-than <days>]

Reserve an issue or an intent on the shared remote before starting work on it, so
every other participant sees it is taken. The reservation is the branch
abcd/reserve/<record-id> on the remote named origin (one an older release wrote
as abcd-reserved/<record-id> is read too, and carried on): a chain of empty-tree commits
naming the record, the holder (your holder id, below), this working copy, the files
the work will change (--footprint, once per repository-relative path) and the
lease (--lease, from 1m to 24h; default 2h, or 24h for a release).

A session cutting a release reserves the release instead, rel-vX.Y.Z, with no
footprint: while it is live every other session's land step holds its merge.
It holds for 24h unless --lease names less, sits outside the per-person cap,
and ends when the tag vX.Y.Z is on origin or its holder releases it; running
the same command again from the same copy renews it.

A release reserved anew (not renewed from the same copy while live) also withdraws
every pull request into origin's default branch that has auto-merge on or sits in
the merge queue, but the release pull request from this checkout's branch,
through gh under your own identity (refused when gh acts as another account),
and records each on the reservation first, with the form it was armed in and its
head (withdrew in --json). A withdrawal the forge refuses is named and the
reservation stands (forge_failures); the launch check then refuses the cut while
that pull request is armed. One release is cut at a time: another release live
backs this one off. --admit <pr>, from the copy cutting the release, records one
withdrawn pull request admitted, then re-arms it in its recorded form, pinned to
its withdrawn head. --release from that copy pushes the tombstone, then re-arms
every other one the same way; once the tag is on origin, the next reservation
act or abcd peers of a copy of the same person does so (abcd status re-arms
nothing), and so does one five minutes after the lease lapsed with no tag, for
the cut's own person alone; a cut
still going on renews it by reserving again. One
whose head moved, that was closed or merged, or that can only be merged by hand
(no merge queue), is skipped and named for its owner; every state is recorded on
the tombstone (settles in --json), so no copy acts twice, a copy of another
person never re-arms (stranded in --json), and each id you declare with no
login beside it that names one of those is listed (unpaired in --json): writing
its account's login after it in ~/.abcd.noindex/holder-ids lets this copy settle
them. A person's withdrawals are read only from their own newest push to the
release's branch, as the forge's record of pushes shows it: commits others
pushed above it are counted and never read (not_read in settles), and when that
push cannot be found or placed nothing is acted on for that person (unplaced in
settles).

Every act fetches the reservations from origin, judges the tip, writes one
commit and makes one plain fast-forward push, with the repository's hooks
running: a reservation, a renewal by the same person and copy, a take-over of
a reservation lapsed past its expiry by five minutes, or a release (--release),
which pushes a tombstone. --take-over moves your own live reservation from
another copy to this one; it never moves another person's. A record already
resolved, won't-fixed, shipped or superseded on origin's default branch counts
as released whatever its reservation says, and so does a release whose tag is
on origin.

A new reservation or a take-over asks GitHub whether origin is a fork, and a
fork is refused unless reservation.fork_origin names it; when GitHub cannot say,
the act goes on and warns (not checked: whether origin is a fork, fork_unchecked
in --json). An issue a drain handed back carries the hand-back on its tombstone:
your own reservation over it is made, with a note (handed_back in --json), and a
plain --release of it keeps the hand-back standing until a person changes the
record on origin's default branch (hand_back_kept in --json), so no drain takes
the issue, nor takes over or renews your reservation over it. A release whose
tombstone cannot mark the hand-back is still made, plain, and says why
(hand_back_unpublished in --json).

A footprint sharing a path with another person's live reservation backs off
(exit 3). A file that origin's default branch, as last fetched, declares
linguist-generated in its root .gitattributes is shared, never an overlap, and
is named on a shared: line for whoever lands second to regenerate after
merging (generated_shared in --json); a directory never is. When that
declaration cannot be read nothing is shared, and the act says why
(generated_unread in --json). Your own reservation sharing a path with yours
from another copy is made, and warns on stderr, naming that copy (own_overlap
in --json). Name files, not directories: a directory holds off every
reservation of a file inside it. A footprint path naming a directory git
tracks is reserved all the same, and warns on stderr, naming it and how many
tracked files it covers on origin's default branch, or HEAD
(directory_footprint in --json). A path named twice is written once. A reserve
of a record you already hold writes its footprint in place of the one held,
and warns on stderr, naming each held path it leaves out (dropped_footprint in
--json): name them again to keep holding them.

--renew <record-id> renews your own reservation of an issue or an intent with the
footprint it already records, so none is named again, from the worktree that
took it or any other worktree of this checkout. A renewal from another worktree
keeps the reservation that worktree's (held_from in --json names it), so its own
renewals and release go on from there. The lease is --lease, or the default 2h.
A reservation another person holds, one held from another clone or computer,
and one absent or released back off (exit 3) with nothing pushed; a lapsed one
of yours is renewed. It takes no footprint, take-over, release or admission,
and no release subject, which is renewed by reserving it again.

A reservation, a renewal and a take-over consult the embargo store on this
machine before anything is pushed, as an announcement does: a record the store
holds, or a footprint naming something under embargo, is refused (exit 2) with
nothing pushed, and so is the act when a store cannot be read, naming that
store. A release does not consult it. A build's and a drain's reservations
consult it too.

The holder is named by your holder id: h_ and 32 random lower-case hex
characters, minted the first time one is needed into ~/.abcd.noindex/holder-id
(owner-only) and kept. No trailer and no branch name abcd pushes carries your
GitHub login. Each commit's author and committer fields carry your git
identity when it is a person's; when it is unset or a machine's, they carry the
GitHub account the token resolves to, by its login and no-reply address. Holds
already pushed under your login are not rewritten. A fresh
mint says so once on stderr: holds made under an earlier id of yours read as
someone else's until they lapse. ABCD_HOLDER_ID, when set, is your id instead,
read before the file and never written to it: set it to the id --holder prints
in a hosted or ephemeral session's own settings, whose home is not kept; set to
anything but one id, every act refuses. A holder-id file another account owns
or could write, or one that holds no id, is refused, never replaced. A
reservation under an id listed in
~/.abcd.noindex/holder-ids (one per line, # comments; the ids your other
machines and accounts print with --holder) is yours too, from another copy.
Write the GitHub login of the account an id is yours on after it, on its line
(h_<32 hex> <login>), and a release's commit naming that id counts only when
that account pushed it; an id with no login beside it is held to your own
login, as your other home under the same login pushes it, so abcd reads a
release end from it, and acts on its withdrawals, only when your own login
pushed the reservation that recorded them. The login is read on this machine
only and never pushed. A holder-ids file the guarded read refuses (another
account owns or could write it, it is not a regular file, it is too large or a
line is malformed) refuses every act; --holder, abcd peers and abcd status read
it as declaring no id, and each says so in one line on stderr naming the class
of the refusal, never its contents (holder_ids_refused in --json).

abcd still works out your GitHub username, which is never pushed, from the first
of these that names it: user.email, when it is a GitHub no-reply address;
reservation.github_username in the machine configuration (the repository's own
configuration is never read for it); and the account this session's own GitHub
token belongs to, which takes one call to GitHub's user endpoint, through gh. A
reservation made before the holder id names that username, and is still yours.
When git's identity is not a person's (unset, or a machine's), the token alone
names the account, that account authors the reservation commit, and the
identity git had is shown nowhere. The checkout must have its local tier
(.abcd/.work.local/), where this copy's key is kept. `abcd peers --list` lists
every reservation.

--holder prints the account an act from this checkout would reserve as and the
source that named it (git, config or token), then your holder id, where it
comes from, and any ids declared as yours, or its --json document. It may make that
one call to the user endpoint in two cases: git's identity is a person's but
carries neither a GitHub no-reply address nor a machine key; or git's identity
is not a person's (unset, or a machine's), when the machine key is skipped. It
takes no record id and no other flag, reserves and pushes nothing, and writes
only the holder id, when none is kept yet. It exits 0 when the account and the
holder id are known and 2 when not.

Exit 0 when the act reached origin (or a release was already made); exit 3 when
the record is held by someone else or by your other copy, so back off; exit 2
on every other refusal and failure. Nothing is pushed on a refusal, and a failed
push leaves no reservation and nothing in the checkout.

--sweep lists the spent reservation branches on origin and, with --apply, deletes
them, each with a lease on the exact tip it judged, so a branch re-reserved
meanwhile survives. A branch is spent when its tip has settled, its lease past
the five-minute margin included (a plain release, or a hand-back on a finished
record, at once, at the next sweep; any other tip only once untouched for
--older-than days, default 7, at least 1),
and either its record is resolved, won't-fixed, shipped or superseded
on origin's default branch, or every commit on it is a reservation or a plain
release, whether or not any is a release, since a lapsed lease already lets any
session take the record over. A hand-back on a record still open, a commit of
a kind the sweep cannot classify, a history it cannot read to its root, and an
unreadable tip keep the branch.
--sweep without --apply is the dry run --apply needs: --apply refuses with
dry-run/required, deleting nothing, unless that dry run of the same call ran in
this checkout within the last 30 minutes and judged the same branches spent at
the same tips as --apply's own fetch does; one dry run admits one --apply.
The reservations ruleset lets only its bypass actor delete these branches, so
the scheduled reservation-sweep workflow is what applies it; anyone else's
--apply is refused by origin. It takes no record id and no other flag; exit 0
when it ran (a branch that moved since it was judged is kept, not a failure),
exit 2 when it could not run or origin refused a deletion.

**Flags:**

```
      --admit int                on a release reservation, from the copy cutting it: re-arm this withdrawn pull request and record it admitted
      --apply[=true|false]       with --sweep, delete the spent branches, each only while its tip is the one judged, after the same call without --apply (its dry run) from within the last 30 minutes
      --footprint stringArray    a repository-relative path the work will change; repeat once per path (never split on commas)
      --holder[=true|false]      say which GitHub account an act would reserve as, and from where, and your holder id; reserves nothing
      --lease duration           how long the reservation holds, from 1m to 24h (default 2h, or 24h for a release)
      --older-than int           with --sweep, the days a tip other than a release must have been untouched past its lease (at least 1) (default 7)
      --release[=true|false]     release your reservation from this copy by pushing a tombstone
      --renew[=true|false]       renew your own reservation with the footprint it records, from any worktree of this checkout
      --sweep[=true|false]       list the spent reservation branches on origin, which --apply deletes; a dry run without it
      --take-over[=true|false]   move your own live reservation from another copy to this one
```

**Example:**

```
abcd reserve iss-2609010000000001 --footprint internal/core/example/example.go
```

### `abcd rules`

Render the active rule set, or the one domain named: Writes nothing; refuses an unknown domain.

**Usage:** `abcd rules [domain] [--full] [flags]`

Render the rule set the modular-rules loader injects: the bundled default
domains, overridden by this machine's ~/.abcd.noindex/rules.json and then by this repo's
.abcd/rules.json, each layer per field, so the repo wins a field both set.
Either file may be absent. Bare, it renders every active domain; a positional
DOMAIN (case-insensitive) renders that one domain regardless of its state or the
kill switch, so a dormant domain is still inspectable.

At a terminal, bare it counts the domains active and dormant and the overrides
by layer, with a tree of the domains and each one's rule count; with a DOMAIN
it counts that domain's rules and shows each rule's first line. --full prints
the whole listing there instead, every rule's full text, which is what it
prints whenever its output is not a terminal: an agent reads it, and the hook
names this command for the rules it could not send.

Every domain says which layer it came from. A domain an override names — its
rules replaced, its state changed, or a custom domain declared — renders as
"## NAME (user override)" or "## NAME (repo override)" here, in the injected
block and in the hook's diagnostic, and carries "source": "user" or "repo" in
--json; the last layer to name a domain labels it. An untouched bundled domain
renders bare and carries "source": "bundled".

A list an override sets replaces the one it would inherit, so an override can
hold back an entry abcd ships or, in SHELL, one the repository's
.abcd/guard.json only warns about. For the guardrail domains (COMMITTING, LOAD, PII,
SHELL), every such recall keyword, alias or rule that an override's list leaves
out is named on stderr, with the file that set the list, here and on every hook
prompt. To keep an entry, restate it in the list, or leave the field out to
inherit the list.

SHELL is generated from the shell-hazard registry that "abcd guard" enforces
in this repository, the bundled entries and the repository's own
.abcd/guard.json entries alike, recalled by the commands the registry names.
Only part of it is sent as shell work starts: a line saying a guard judges each
command, and the rules of the entries that only warn, since a warned command
still runs. What it refuses, a delete it cannot prove safe included, is
explained at the refusal, and this command lists those rules after the rest; --json carries them as
"checked", with each list's size in "rules_bytes" and "checked_bytes". With the
guard switched off, every rule is steering, more than one turn holds, so a line
saying the guard is off is sent and this command lists the rest. A rule in the
repository's words is marked "(repo)" after its entry id. A guard.json the guard
refuses is named on stderr and left out; SHELL then lists the registry the guard
enforces in its place. A new rule a machine can catch in a shell command goes in
.abcd/guard.json, and any other in .abcd/rules.json.

GRILL is generated from the asking rules every abcd interview follows, every
limit they state (the header chip's width, the options per question, the words
per label, the rows at eighty columns) filled from the one value the question
check in "abcd guard hook" enforces, so the rules and the check cannot state a
limit differently. It recalls on words of asking and choosing, so it lands in
most sessions; a repository silences it with {"GRILL": {"state": "dormant"}} in
its .abcd/rules.json.

--prompt "<text>" shows what that one prompt would bring back to a fresh
session: each rule domain it matches, with the recall words that hit, and
each memory note it recalls from ~/.abcd.noindex/memory.json and .abcd/memory.json,
and each memory page from .abcd/memory/ and ~/.abcd.noindex/memory/, with its
layer and the recall words that hit. Each comes back in the form the
context bracket and the per-turn budget give it — a domain in full, as its
heading and first rule, or as its heading and the command that renders it,
a note or page in full or as one line — or as not fitting the per-turn
budget, or as too long for any turn even as one line. The budget sits just under
what the host keeps of one hook's output, so a domain that does not fit is sent
short and never cut, and the away block the hook reads first takes its share
of it here too, whole, as a session's first prompt gets it; on the later
prompts the hook sends one line in its place, which leaves the rules more.
The status block it also reads first is not counted, since reading it would
write this checkout's status state. Notes and pages share one ranked order, a
BM25F relevance score that decides which of them fit the budget: each shows
its rank and
score and, under it, every matched term with the fields it was found in
(recall words, title, body) and what it added to the score. It reads
against an empty ledger and writes nothing. On a drive's stage it reads the
rules as the lane's base commit holds them and recalls no notes or pages, as
the hook does there, and says so: the JSON form's stage is true there, so its
empty notes and pages read apart from a prompt that matched none.

--fill <percent-used>, with --prompt, sets how full the context window is,
and so the bracket shown; without it the diagnostic has no session, so the
fill is unknown and it renders the unknown-fill form. The brackets, read as
the share of the window still free, are the loader's one table:

- fresh (70% or more of the window free): Rules in full; notes and pages in
  full, in ranked order, within the per-turn budget, and one line each
  within 2 KiB for those that do not fit.
- moderate (40% to 70% of the window free): Each rule domain as its heading
  and first rule, with a line naming the command that renders the rest; the
  top-ranked notes and pages in full within 8 KiB, the rest as one line
  each.
- depleted (below 40% of the window free, to the end of the session): Each
  rule domain as its heading and first rule, with a line naming the command
  that renders the rest; notes and pages as one line each, the top-ranked
  lines within 2 KiB and always at least the top-ranked one.
- unknown (no source tells how full the session is): Rules in full; notes
  and pages as one line each, the top-ranked lines within 2 KiB and always
  at least the top-ranked one.

--prompt and a DOMAIN are two forms and are refused together, exit 2, as are
--prompt and --full, and --fill without --prompt or outside 0 to 100.
Read-only.

**Flags:**

```
      --fill float          with --prompt, the share of the context window used, 0 to 100, which sets the context bracket shown; without it the fill is unknown
      --full[=true|false]   print every rule's full text, as an agent or a pipe reads it, instead of the summary a terminal shows
      --prompt string       show what this one prompt would bring back to a fresh session: the domains it matches and the memory notes and pages it recalls
```

**Example:**

```
abcd rules
```

### `abcd scribe`

Assemble a ledger scribe's context and ingest what it transcribed: Writes nothing bare; refuses an unknown sub-verb.

**Usage:** `abcd scribe`

Build the ledger scribe's context and ingest what the scribe returns.

The scribe transcribes a reading run's records and the researcher's dispositions into the
ledger's declared shapes, and authors nothing. Its context is the reading assembler's exact
inverse: ledger content only, drawn from the issue ledger's own directories, and the
researcher's supplied text. `assemble` builds it with a manifest of every path passed;
`ingest` validates the scribe's output and refuses anything the scribe authored.

**Example:**

```
abcd scribe
```

#### `abcd scribe assemble`

Build a scribe session's context from the ledger and supplied dispositions: Writes it and a hashed manifest; refuses an uningested run or a symlinked ledger.

**Usage:** `abcd scribe assemble --run <rdg-N> --dispositions <path> [flags]`

Build the context one scribe session is handed, for one ingested reading run.

The context is positive inclusion at directory grain: the issue ledger's own directories
(its reading records, dispositions, admissions, surprises and reframes, and its three status
directories), derived from the ledger's directory list, and the researcher's dispositions
text read whole. Nothing else is walked, and an item outside that list is refused whatever
route it arrived by. The run must be ingested: its records come from the store, never from
a raw reading output handed over again.

The context and a manifest naming every path passed, by hash, are parked in the local tier
(or under --out, which may not be a directory a reading's include table reaches). Nothing in
the durable record is touched. Both carry the scribe's per-run context stamp.

**Flags:**

```
      --dispositions string    the researcher's dispositions text, read whole and carried verbatim
      --dry-run[=true|false]   write nothing; with --out the two artefacts still land in that directory
      --out string             an empty or absent directory the context and the manifest are written to
                               (default: the local-tier scribe run directory)
      --run string             the ingested reading run the session transcribes for (rdg-N)
```

**Example:**

```
abcd scribe assemble --run rdg-2609010000000001 --dispositions dispositions.md
```

#### `abcd scribe ingest`

Validate a scribe's output against the supplied dispositions: Writes what it transcribed through the capture verbs; refuses anything the scribe authored.

**Usage:** `abcd scribe ingest --scribe-json <path> --dispositions <path> [--dry-run] [flags]`

Validate the JSON a scribe session returned and write its records through the capture verbs.

The context the session was handed is proven first: it must hash to its parked manifest, and
the output must cite that hash. The pair is parked where a scribe session could rewrite it, so
--dispositions names the researcher's own text again, the file assemble was handed: the
manifest's supplied hash and the context's supplied copy must both equal it, and every check
below reads it. Then the output is refused if the scribe authored anything —
a field outside the declared shapes, an item the supplied dispositions never name, a state or an
admission the item's own line of the supplied text does not carry, or a ground, exit condition
or surprise that does not stand verbatim in the supplied text once whitespace is folded — or if
it passes over an unanswered item of the run in silence. Nothing is written until all of that
holds.

Dispositions, admissions and surprises are then written in that order through the capture verbs,
which apply their own redaction and refusals, the ordering gate included; the first refusal stops
the ingest and names what landed before it. Fidelity flags and refusals are reported and never
written. Once every write has landed, and when at least one record did, the manifest is promoted
beside the run, write-once; an ingest that lands no record leaves the run open.

With --dry-run every check above is made and nothing is written: the report names each
record the capture verbs would write, its id shown as <id>, and the manifest it would promote.
The capture verbs' own redaction and refusals are made only when they write.

**Flags:**

```
      --context string         the context the session was handed, when assemble wrote it under --out
                               (default: the local-tier scribe run directory of the output's run)
      --dispositions string    the researcher's dispositions text, the file assemble was handed
      --dry-run[=true|false]   check the input and report what would be written; write nothing
      --scribe-json string     path to the JSON the scribe session returned
```

**Example:**

```
abcd scribe ingest --scribe-json scribe.json --dispositions dispositions.md
```

### `abcd session`

Set up live brief sessions, start one here, or run, deploy or write the team's relay and page: Writes nothing bare; refuses an unknown sub-verb.

**Usage:** `abcd session`

Set up live brief sessions for this project, start one on this computer, run
the relay a team's cloud sessions go through, write the blueprint that deploys
that relay to the team's own Render account, or write the session's static page
for the team to serve.
The relay holds each session's edits in memory only, as opaque bytes, and drops
them when the host closes the session or nobody has been connected for half an
hour; it writes nothing to disk and logs nothing. abcd runs no relay of its own:
the team runs it, on the host's computer reached over Tailscale Serve
(`abcd session start`), or on the team's own relay (`abcd session serve`).

Bare `abcd session` shows where live sessions may run and its sub-verbs, and
writes nothing; --help prints this help.

**Example:**

```
abcd session
```

#### `abcd session blueprint`

Write the team relay's Render blueprint and Dockerfile, pinned to a release: Writes render.yaml and .abcd/relay/; refuses an edited file or no GitHub origin.

**Usage:** `abcd session blueprint [flags]`

Write the team's own relay deployment into this checkout: render.yaml, a Render
Blueprint declaring one free web service, at the repository's root, where
Render's Deploy button reads it, and .abcd/relay/Dockerfile,
which downloads the released abcd binary for linux/amd64 and checks it against
the SHA-256 that release's checksums.txt publishes. The checksum is read from the
release page when the files are written (the one network read this verb makes,
named on stderr) and pinned in the Dockerfile. The relay serves sessions for this
checkout's origin repository on github.com, named in render.yaml as
ABCD_SESSION_REPOS, a plain value; it refuses a checkout without one.

render.yaml also names, in ABCD_SESSION_ORIGINS, the page origins the relay
admits: each --origin, an https origin followed by the page's base path when it
is served below one, or https://abcdesign.app by default, and,
once repository setup has recorded the team's GitHub App in
.abcd/relay/github-app.json, its public client id, so Render's form asks
only for the secret. A root render.yaml the team wrote is never touched: the
Blueprint then goes to .abcd/relay/render.yaml, picked by its Blueprint Path on
Render's New Blueprint form.

While the live brief session question is unanswered, a person at a terminal is
asked it first, as repository setup asks it.

--relay-origin names the deployed relay's https origin, once Render has given it
one; the verb then also writes .abcd/relay/relays.json, naming it as the relay
this repository trusts, which the session page reads from the repository, and
prints the callback URL the team's GitHub App must list for the relay's sign-in:
the relay's origin followed by /auth/callback.

--release names the release to pin; it defaults to this abcd's own version when
that is a release. A file left exactly as abcd wrote it is replaced; one that was
edited, or that abcd did not write, is never overwritten, and nothing is written.

Exit 2 on a refusal, with nothing written but an answer given to the live brief
session question.

**Flags:**

```
      --origin stringArray    a session page origin the relay admits, as https://host[:port], followed by the page's base path when it is served below one, as https://host/base/ (repeatable; default https://abcdesign.app)
      --relay-origin string   the deployed relay's https origin, as https://host[:port]; given, .abcd/relay/relays.json names it as the relay this repository trusts
      --release string        the abcd release tag to pin, as vMAJOR.MINOR.PATCH (default: this abcd's own version, when it is a release)
```

**Example:**

```
abcd session blueprint
```

#### `abcd session page`

Write the brief session's static page and its editor bundle into a directory: Writes only the page's six files; refuses a directory holding anything else.

**Usage:** `abcd session page [flags]`

Write the brief session's page into --out: index.html and an identical 404.html,
session.js, session.css, and the vendored editor bundle with its licences under
vendor/. The files are plain and static, embedded in this binary; serve them
from any static host, such as GitHub Pages, whose 404.html fallback is how
/<owner>/<repo>/brief/ reaches the page. The page connects only to the relay it
finds itself (its own origin, the invite link's, or the first the repository's
relays.json names) and to api.github.com with the person's own token, and it
sends the
person to github.com for sign-in and to open the pre-filled issues a session
sends. It reads nothing from this checkout.

--base-path names the path the site is served under, such as a project's
GitHub Pages address owner.github.io/<repo>/: the page then loads its files from
under it and opens at <base-path>/<owner>/<repo>/brief/. It is plain path
segments, and the root by default.

It writes those six files and nothing else, and removes nothing. --out may be
absent, empty, or a directory an earlier run wrote, whose files are replaced; a
directory holding anything else, a symlink or a file is refused.

Exit 2 on a refusal, with nothing written.

**Flags:**

```
      --base-path string   the path the site is served under, as plain path segments (default "/")
      --out string         the directory to write the page into: absent, empty, or one an earlier run wrote
```

**Example:**

```
abcd session page --out brief-page
```

#### `abcd session serve`

Run the brief session relay in the foreground, on loopback by default: Writes nothing; refuses a bad --listen, or no repository to serve beyond loopback.

**Usage:** `abcd session serve [flags]`

Run the brief session relay in the foreground until interrupted. It listens on
this computer alone (127.0.0.1:8787) unless --listen names another address,
which is the second, explicit choice: the team's own relay deployment listens on
0.0.0.0 behind its host's proxy, with --behind-proxy. On a person's own machine,
teammates reach it through Tailscale Serve, on the tailnet only; the start line
prints the command. Never Funnel: a guest outside the tailnet joins through the
team's relay instead.

It serves sessions only for the repositories it is given: each --repo owner/name,
every repository of each --owner, and each entry of ABCD_SESSION_REPOS, a
comma list of either. Nobody signs in against, or hosts, any other. Listening
beyond this computer it refuses to start without one; on loopback it serves this
checkout's origin repository, or any repository outside a GitHub checkout.

It serves the session WebSocket at /session, the sign-in's callback at
/auth/callback (the callback URL the team's GitHub App lists) and its exchange
at /auth/token, the GitHub App's public client id at /config and a health check
at /healthz. It admits a browser only from https://abcdesign.app, or, when
--origin is given, from exactly the origins it names, and otherwise, when
ABCD_SESSION_ORIGINS is set, from exactly the origins that comma list names.
A page served on this computer is admitted only when an entry names its exact
origin, as http://127.0.0.1:<port>; no loopback page is admitted by default.
An entry for a page served below a base path names it, as abcd session page
--base-path wrote it (https://host/base/); the callback forwards a sign-in only
to the page's own base path, the root for an entry that names none.
Sign-in goes through the team's GitHub App only, and nobody pastes a token: the
relay takes only a GitHub App user access token. Its client id is read from
--client-id or ABCD_SESSION_GITHUB_CLIENT_ID, and its secret from
ABCD_SESSION_GITHUB_CLIENT_SECRET; with both, members sign in with GitHub's web
flow. Without both, sign-in is not offered and only guests can join: GitHub's
device flow, which needs no secret, belongs to abcd session start alone, whose
relay serves its own session page.
ABCD_SESSION_GITHUB_APP_TYPE set to anything but github-app is refused: the
relay takes no OAuth app.

--own-origin, or else ABCD_SESSION_RELAY_ORIGIN, names the relay's own
public address, the https origin repository setup assigned it; /config then
names it too. Where the host states the service's public address in
RENDER_EXTERNAL_URL and it is another, the relay refuses to start and
names abcd session setup --relay-origin, which records the address the relay is
reached at; where the host states none, it starts and says the address was not
checked. A relay listening beyond this computer, or behind a proxy, needs one: the one given, else
the one its host states in RENDER_EXTERNAL_URL; with neither it refuses to start.

Exit 2 on a refusal, with nothing started.

**Flags:**

```
      --behind-proxy[=true|false]   trust the last X-Forwarded-For entry as the client's address; only for the team relay behind its host's proxy
      --client-id string            the team's GitHub sign-in app's public client id (default: ABCD_SESSION_GITHUB_CLIENT_ID)
      --listen string               the address to listen on: an IP address (or localhost) and a port; anything but loopback is listening beyond this computer (default "127.0.0.1:8787")
      --origin stringArray          a page origin to admit, as scheme://host[:port], followed by the page's base path when it is served below one, as https://host/base/ (repeatable; also ABCD_SESSION_ORIGINS); given, it replaces the default of https://abcdesign.app, and a page on this computer is admitted only when named, as http://127.0.0.1:<port>
      --own-origin string           the relay's own public address, as https://host[:port], which repository setup assigned it (default: ABCD_SESSION_RELAY_ORIGIN); where RENDER_EXTERNAL_URL states another, it refuses to start
      --owner stringArray           a GitHub user or organisation whose every repository to serve sessions for (repeatable)
      --repo stringArray            a repository to serve sessions for, as owner/name (repeatable; also ABCD_SESSION_REPOS)
```

**Example:**

```
abcd session serve
```

#### `abcd session setup`

Set up live brief sessions with the team's own GitHub sign-in app: Writes its client id, the answer and the blueprint; refuses no GitHub origin or no answer.

**Usage:** `abcd session setup [flags]`

Set up live brief sessions for this project, the step repository setup asks
about (Set up live brief sessions? Where may sessions run?). It runs by hand at any
time, a no at repository setup included. Where sessions may run comes from
--where, else from .abcd/config.json (sessions.live), else, at a terminal, from
the question; the answer is recorded there.

It registers the team's own GitHub sign-in app through GitHub's App manifest
flow: it prints an address on this computer whose page opens GitHub with the app
filled in (Contents and Pull requests read and write, Metadata read, no
webhook), and the person clicks Create GitHub App. It keeps only the app's public
client id, in .abcd/relay/github-app.json; the client secret, the webhook
secret and the private key GitHub hands back are never written or shown. An app
already recorded is kept, and setup says to remove the session page's own
address from its callback URLs if it is listed, as an earlier setup had it.

It then says what is left, with GitHub's own pages: installing the app on the
repository; for local sessions, ticking Enable Device Flow on the app's settings
page, which a manifest cannot do; for the cloud only, leaving it off. For the
cloud it writes the relay's blueprint (as abcd session blueprint does) and gives
Render's Deploy button, whose form asks for the client secret, which the person
generates on the app's settings page and pastes straight in. --relay-origin
records the deployed relay's address in .abcd/relay/relays.json and names the
callback URL the app must list, the relay's origin followed by /auth/callback;
given before the app is created, the manifest sets it.

It asks api.github.com whether the owner is an organisation, and converts the
app GitHub created; for the cloud it reads the release's checksums. It waits up
to an hour for the app to be created. Where sessions may run is recorded once
the app is. Exit 2 on a refusal before then, with nothing written; a blueprint
that cannot be written afterwards exits 2 with the app and the answer kept.

**Flags:**

```
      --relay-origin string   the deployed relay's https origin, once Render shows it, as https://host[:port]; recorded in .abcd/relay/relays.json
      --release string        the abcd release the cloud relay pins, as vMAJOR.MINOR.PATCH (default: this abcd's own version, when it is a release)
      --where string          where sessions may run: local | cloud | both (default: the answer recorded in .abcd/config.json)
```

**Example:**

```
abcd session setup --where local
```

#### `abcd session start`

Start a live brief session on this computer, over your tailnet: Writes only an answer it asks; refuses no recorded GitHub App, no Tailscale or no GitHub origin.

**Usage:** `abcd session start [flags]`

Start a live brief session on this computer, for a project whose brief should
not leave the team's tailnet. It runs the session relay on loopback and serves the
session page from it, so nothing goes to abcdesign.app, and prints the one
Tailscale step that shares it on your tailnet and the link to open.

It serves sessions for this checkout's origin repository on github.com. Team
members sign in with GitHub's device flow: the page shows a short code to confirm
on github.com, so no secret sits on this computer. The GitHub App's public client
id comes from --client-id, ABCD_SESSION_GITHUB_CLIENT_ID, or
.abcd/relay/github-app.json, which repository setup writes; without
one it refuses, since nobody could sign in, and a person at a terminal is first
asked the live brief session question while it is unanswered. Anyone else joins
as a guest with a
name, and suggests changes.

It asks Tailscale for this computer's tailnet name and changes nothing in
Tailscale. It answers only that name and its own loopback address, as hosts and
as page origins. People outside your tailnet join as guests once you share this
computer with them in Tailscale. Never Funnel.

It runs in the foreground until interrupted; every session ends with it.
Exit 2 on a refusal, with nothing started.

**Flags:**

```
      --client-id string   the team's GitHub App's public client id (default: ABCD_SESSION_GITHUB_CLIENT_ID, then .abcd/relay/github-app.json)
      --port int           the port on this computer to listen on (0 lets the system choose) (default 8787)
```

**Example:**

```
abcd session start
```

### `abcd site`

Report what the website declares and what was built: Writes nothing; refuses any argument.

**Usage:** `abcd site [flags]`

**Flags:**

```
      --out string   output directory to report on (default "site")
```

**Example:**

```
abcd site
```

#### `abcd site build`

Render the website into the output directory: Writes there, plus a missing label into site-src/ui.json; refuses a non-empty directory it did not write.

**Usage:** `abcd site build [flags]`

**Flags:**

```
      --base-path string       path the site is served below on its host, such as /widgets/ for a project's GitHub Pages address; every root-absolute link is placed under it (default "/")
      --commit string          commit for the footer and the build stamp (default: git HEAD)
      --date string            date for the build stamp (default: the newest release's date)
      --out string             directory to render into (default "site")
      --preview[=true|false]   stamp the build as unreleased at this commit, for a preview deployment of an untagged tree
      --project[=true|false]   build a project site, every page built from what abcd writes to the repository and the interface words, styles and scripts taken from the binary; .abcd/site.json then holds the site's settings only
      --version string         version for the footer and the build stamp (default: the newest dated CHANGELOG heading)
```

**Example:**

```
abcd site build
```

#### `abcd site setup`

Take the website from this checkout to a live address: Writes its files, and the forge and host changes once confirmed; refuses a folder abcd does not manage.

**Usage:** `abcd site setup [flags]`

**Flags:**

```
      --confirm[=true|false]            replace a workflow or host configuration that differs from what setup writes
      --domain string                   custom domain to route to the host when the composition names none
      --name string                     host name when the composition names none (default: the repository's name)
      --project[=true|false]            set up a project site; where .abcd/site.json is a composition, its settings and workflow go beside it, in .abcd/project-site.json and .github/workflows/project-site.yml, and the composed site is left as it is
      --provider string                 hosting provider when the composition names none: cloudflare | github-pages (default cloudflare); github-pages asks whether to switch the project site on
      --replace-existing[=true|false]   publish over a site the host already serves for this repository without asking; with --yes and no --replace-existing, setup refuses when such a site exists
      --yes[=true|false]                confirm the forge and host changes without being asked (never the install of a missing gh, nor publishing over a site already live, which takes --replace-existing); without it an unanswered run declines them
```

**Example:**

```
abcd site setup
```

### `abcd spec`

Render the spec store's status: Writes nothing; refuses outside a git checkout.

**Usage:** `abcd spec`

**Example:**

```
abcd spec
```

#### `abcd spec close`

Close a spec, and ship its intent when no open spec names it: Writes the moves to closed/ and shipped/; refuses with no fresh dry run or no impact to ship.

**Usage:** `abcd spec close <spc-N> [--dry-run] [flags]`

Moves the spec to closed/ and, when no open spec still names its intent, moves the intent to shipped/.

The close that ships an intent also makes its fidelity review owed: it mints an OWED receipt (rcp-…), parks an `<!-- abcd-review: OWED receipt=rcp-… -->` marker in the intent's Audit Notes, and writes the review request to `.abcd/.work.local/reviews/<rcp>.request.md`, the input `abcd intent audit ingest` answers. A failed emit is a warning on stderr; the intent ships regardless.

A close that ships an intent first runs issue-drift's check over it: an issue its `related_issues` names that is not in resolved/ refuses the close, naming each one and the ways out, and nothing moves.

In the repository whose brief describes the binary, a close that ships an intent first runs the doc-fidelity gate (`abcd docs fidelity`): a surface no brief chapter names, a missing or stale docs review, or a confirmed false sentence refuses the close, and nothing moves. A close that ships no intent, a --remainder close included, still refuses a surface no brief chapter names, and needs no docs review.

A close runs only after `abcd spec close <spc-N> --dry-run` of the same call: the dry run makes every check the close makes and names each move, rewrite and write it would make, the intent's move included, changing nothing; the close then refuses (dry-run/required) unless that dry run ran within the last 30 minutes over the same HEAD and the same files.

**Flags:**

```
      --dry-run[=true|false]     say exactly what the run would move, write and delete, and change nothing; the real run needs this dry run of the same call from within the last 30 minutes
      --impact string            product impact to stamp on an intent that declares none: additive | breaking | fix (an intent may not be internal); accepted only at the close that ships the intent
      --production-mode string   how this record's text was produced: hand-written | dictated-and-formatted | scribe-transcribed (default: the repo's declared mode, else hand-written)
      --remainder string         kebab-case slug of a follow-on spec to mint for what this spec did not deliver, attached to the same intent (which then stays planned); it carries the steps not marked landed
```

**Example:**

```
abcd spec close spc-2609010000000001 --dry-run
```

### `abcd start`

Start a session on abcd alone, making its separate login where none exists: Writes that profile once, a copy of abcd, a ledger entry; refuses off a terminal.

**Usage:** `abcd start [prompt] [flags]`

Start a session on abcd alone: the few tools the work needs, abcd's hooks and the
repository's conventions file, and nothing else of your set-up. You type it, in a
plain terminal, in a checkout abcd manages. A run has one of two outcomes.

On an account with no profile it makes one directory under
~/.abcd.noindex/profiles/, writes abcd's settings there and nothing of yours,
prints the host's own login command, and starts nothing. The login is yours, in
your own shell: abcd never performs it, and never reads, stores or forwards it.

On a profile that is logged in it runs one short launch with the session's
arguments on that profile, refuses naming anything the launch reports that the
printed list does not name, and otherwise opens the session in place of abcd. The
short launch spends a little of the subscription and is written to the launch
ledger. It is one launch, not the open session: what the host adds after the start
abcd cannot see.

A profile is a separate login and settings on this one account, not a sandbox: a
command the session runs can still read whatever the account can.

With a prompt the session opens with it; with none it opens waiting for you. With
several profiles, name one with --profile. `abcd session` is another thing: the
live brief sessions.

**Flags:**

```
      --permission-mode string   the permission mode the session starts in, manual | acceptEdits | plan | auto | dontAsk | bypassPermissions; without it, the host's default
      --profile string           the profile to start on; on an account with none, the name the one made is given
```

**Example:**

```
abcd start
```

### `abcd status`

List everyone's announcements, reservations and releases being cut: Writes the fetched status branches and reservations; refuses outside a git checkout.

**Usage:** `abcd status [--list] [flags]`

Count everyone's status on the shared remote: the announcements standing, the
releases being cut, the reservations held and those spent, with a short warning
for anything not read or unknown (the scheduled CI's state among them). --list
lists them: the announcements every session posted (abcd announce), newest
first, each with its sender, kind, item, the time sent and how long it still
stands, then who holds which reservation and each release being cut, which
holds every other session's merge, with a live drain lane's stage and each
holder's hand-backs from the last day. `abcd peers` counts the reservations
held and leaves the listing to this verb.

It reads the remote once: it lists the status branches on origin (git
ls-remote), then fetches, in one command, the reservations with origin's
release tags, the first 500 status branches whose names are holder ids or
GitHub usernames in lower case (the names before the holder id), and
origin's default branch, and stamps when in
the local tier. The status branches sit under abcd/status/, and those an
older release wrote under abcd-status/ are read too, each announcement
shown once. A branch under either by any other name is counted,
never named, and not fetched; branches past the 500 are counted and not
fetched. Before the fetch, this checkout's copy of each status branch that
is not among the names it fetches is deleted, so a branch deleted on
origin, one whose name is not read and one past the 500 leave nothing to
read; a copy that cannot be deleted is named, and the fetch goes on. Then
it asks the forge (gh api, the repository's activity record) who pushed
each standing announcement it has not asked about yet, on at most ten
branches named by a username, the one waiting longest first: a sender is
verified when the forge names the branch's owner, doubtful when it names
someone else, and claimed when the forge cannot say or an app pushed it. A
branch named by a holder id names no account the forge's record could
match, so it is not asked about and its senders stay claimed.

A repository that names a workflow a schedule runs on its default branch
(status.scheduled_workflow in the .abcd/config.json at that branch's tip, the
file's name, such as nightly.yml) has that workflow's latest scheduled verdict
read too: after a fetch that succeeded it asks the forge (gh api) within five
seconds for the latest runs a schedule or a person (workflow_dispatch) started,
newest created first, with no status filter, so a run still going (one whose
failed jobs are re-run among them) is seen; then, within five more, for the
jobs of the newest run that completed and of older ones under two days old
while none reached a macOS verdict, at most four; and keeps what they say in the
machine's store for the repository, which every checkout of it reads; the
prompt hook does the same in the background when that answer is an hour old.
Of the jobs only the counts of those on a macOS runner are kept, in a file of
their own beside the answer, which `abcd launch` reads as the macOS suite's
verdict (its macos-suite row); jobs that could not be read are said in one
line, and the counts kept for the same run stand. A
run that concluded failure, timed_out or startup_failure is named in one line
with its URL and age, here and once to each session at a prompt, until a run
that succeeds replaces it. A latest run that concluded cancelled, skipped or
neutral, which is how a job past its time limit arrives, is not called a failure:
it has a line of its own naming it and the last verdict, until a verdict
replaces it. A green is silent while it is recent for the workflow's own cycle,
and past that one line says no verdict has been reached. An answer that is
missing or more than two days old, or due after a refresh that failed or, some
hours on, kept nothing, says the state is unknown, naming the last successful
ask; an answer that only aged through an idle night says nothing, and the next
prompt carries what the refresh found. None of this changes an exit. With no
such key nothing is asked, kept or shown; a key that could not name a workflow's
file, and a config that could not be read here, each say so.

In a repository whose release publishes a plugin archive
(publishes_plugin_archive in .abcd/config/version-location.json), one line
says so while the newest release CHANGELOG.md dates on the default branch and a
tag names is later than the release the plugin catalogue there names, naming
both and `abcd launch pin`, here and once to each session at a prompt, until
the catalogue moves. It is read from what was last fetched, and changes no
exit.

An announcement stands for its life from when this checkout first fetched it,
not by the sender's clock. One whose sender is not its branch's owner, one
that does not read as an announcement (never shown but by its branch and the
reason), and a branch that was rewritten, passed a merge or gained more than
one read covers are marked doubtful, and every other branch is still read.
A running session sees each new line once, at its next prompt, in a
block headed STATUS of at most ten lines and one more that counts the
rest, read from disk alone.
An announcement informs and grants nothing.

When ~/.abcd.noindex/holder-ids is there and its guarded read refuses it, no
declared id is read as yours, and one line on stderr names the class of the
refusal, never the file's contents (holder_ids_refused in --json).

When your holder id is set or kept but refused (ABCD_HOLDER_ID set to
anything but one holder id, or ~/.abcd.noindex/holder-id refused by its
guarded read), no hold or withdrawal under it is read as yours, and one line
on stderr names the class of the refusal, never the value or the file's
contents (holder_id_refused in --json).

When the fetch fails, the status is listed as last fetched, with that view's
age and a line saying it is unread since then and why. Exit 0 when the fetch
succeeded and with no remote named origin; exit 1 when it failed, when
what it fetched could not be read, or in a checkout without its local
tier; exit 2 outside a git checkout or with an operand.

**Flags:**

```
      --list[=true|false]   list every announcement, reservation and release being cut, with what was not read; --json is the same document
```

**Example:**

```
abcd status
```

### `abcd statusline`

Render abcd's status-line row from the host's payload on stdin: Writes only the session's fill file; never refuses.

**Usage:** `abcd statusline`

Render abcd's row for the host harness's status line.

The harness runs this on every status refresh, with its JSON status
payload on stdin, and shows what it prints. In a checkout abcd manages the
row is abcd's own: the presence badge first — `abcd-managed`, `waiting on
the technical facilitator` or `waiting on the product thinker`, from the state
`abcd mode` stores, its colour ending at the badge — then the session's
name when the harness supplies one; then, while approval prompts met
nobody at the terminal in the last 24 hours (the ones bare `abcd mode`
lists), the count recorded as waiting and as refused (`2 prompts
waited, 1 refused`; abcd does not see a prompt answered), and nothing at
zero; then the repository name, the branch,
`facilitator:` naming the repository's facilitator.mode, human or auto, and
whose setting decides it (`facilitator: auto (project)`, `facilitator: human
(computer)`, `facilitator: human (not set)`), as last read: the default
branch's committed `.abcd/config.json` as the prompt hook last read it and
kept it, with `, read 14:02` once that branch has moved, and the machine
layer as it is now; `facilitator: not read` with no reading kept. The merge
gate does not rely on it, and it is not the state `abcd mode` keeps. Then the
model, the context
percentage, the five-hour and seven-day usage percentages, and the record's
counts of intents not yet shipped and open issues. Each element after the
session name is switchable in
`~/.abcd.noindex/statusline.json`; a payload field the harness did not
supply drops its element with no placeholder.

Outside a managed checkout, or with `disabled` set in the user-level
setting, it runs the status command recorded there at install time with the
same stdin and passes its output and exit code through unchanged, so the
user's own line is untouched everywhere abcd does not manage. With none
recorded it prints nothing and exits 0.

The checkout is resolved from the payload's `cwd` (falling back to the
working directory). Empty stdin is an empty payload. It writes one file
only: when it renders abcd's own row for a payload carrying the session id
and the context percentage, it records that percentage and the time in the
session's fill file, `~/.abcd.noindex/fill/<sha256 of the session id>.json`,
where abcd's prompt hook reads how full the session is, and beside them the
rest of the last payload: the model, its effort, the five-hour and seven-day
usage with when each starts again, and the checkout's root commit, which the
dashboard reads. No path and no project text is kept. It writes there only
when that folder already exists (abcd's session-start hook makes it), creates
no folder, and writes nothing else, nor anything at all when it runs the
recorded command. Nothing here prompts, reads a terminal, or touches the
network.

It is time-bounded, because the harness waits on it at every refresh: abcd's
own work stops at 500ms and the recorded status command at 5s.
At either bound it prints what it has (a row without the element that did
not answer, the command's output so far, or nothing), says why on stderr and
exits 0. With --json the row is emitted as its ordered elements, each with a
key, a rendered and a plain form.

**Example:**

```
abcd statusline < payload.json
```

### `abcd sweep`

List the worktrees, branches, reservations and reports left lying around, or clear the spent: Writes a fetch and receipt bare; refuses --apply with no dry run.

**Usage:** `abcd sweep [--apply | --show <group>] [flags]`

List everything this repository has left lying around, and with --apply clear
what is provably spent. It fetches origin first, its branches and the
reservations, then judges each worktree of the repository (in the worktree
store and outside it, the store's strays and the embargo store among them),
each local branch, each branch on origin, each reservation and each report
waiting in abcd's inbox: what --apply would do (remove, save-patch, delete,
dispatch or promote) or why it would keep the item. A reservation branch on
origin is one item, the reservation.

It prints how many items can be cleared and how many are kept, the kept ones
in one row per thing that clears them, largest first (branches not merged,
reservations whose record is open or that were touched lately, branches on
origin, a merged branch the local default branch is behind, worktrees, other
branches, other reservations, inbox reports), a short warning for each check
that could not be made, and the command to run next. The default branch, a
release or status branch and origin's HEAD are never cleared, and not counted.
--show <group> lists one group's items, one short row each: clear (what --apply
acts on), unmerged (local branches not merged), worktrees, branches, origin,
reservations or inbox. --json carries every item with its state, reason and
evidence.

--apply removes a merged, clean worktree through the store's prune, which
archives its notes first, saves a dirty one's uncommitted work as a patch in
the notes archive and keeps it, deletes a merged local branch with git branch
-d and a merged branch on origin under a lease once nothing still needs it,
dispatches the reservation sweep's workflow when a reservation is spent (it
never deletes one itself), and files each waiting inbox report into the
ledger. Nothing is forced and no process is stopped. Anything dirty,
unmerged, locked, held by a live session, recently written, or that the sweep
cannot classify stays, named with the reason; a check that could not be made
holds every item it could have cleared, and is said once at the top.

The bare sweep is the dry run --apply needs: --apply refuses with
dry-run/required unless a bare sweep with the same flags ran in this checkout
within the last 30 minutes and judged the same items the same way after
--apply's own fetch (the same worktrees, branches and tips, reservations and
reports); one bare sweep admits one --apply.

Exit 0 when the run acted on something (a dry run: when --apply would), 1 when
it completed and acted on nothing, and 2 on a refusal or a fault, outside a
git checkout or when the fetch fails among them.

**Flags:**

```
      --apply[=true|false]   act on what is provably spent, after the bare sweep (its dry run) from within the last 30 minutes; without it the sweep changes nothing but the fetch and its receipt
      --show string          list one group's items, one short row each: clear, unmerged, worktrees, branches, origin, reservations, inbox; changes nothing but the fetch and writes no receipt
```

**Example:**

```
abcd sweep
```

### `abcd update`

Swap the PATH-installed binary for a verified release, or with --check only compare: Writes the swapped binary; refuses a binary it cannot prove is abcd's.

**Usage:** `abcd update [tag] [flags]`

Fetches the named release (or resolves the latest, naming it before acting),
verifies the platform binary against the same release's checksums.txt and
against the SLSA build provenance the release workflow signed for it
(fetched from GitHub's attestations API and checked against the Sigstore
trusted root, pinned to intentdriven/abcd's release.yml on main and to
the commit the release tag names), and swaps the
PATH-installed copy atomically. A binary whose provenance cannot be
verified, offline included, is refused with the way to install it by hand;
nothing is swapped unverified. The verb is the only ask, but for a drive whose
yes named the check (abcd drain --drive): abcd otherwise never checks for or
applies updates on its own (adr-38). A drive runs from its own copy, so a
swap never stops one: after a swap the receipt names each drive still on the
version it replaced, with the command that starts it again. A plugin-root
binary, the dev shim, and package-manager installs are refused with the
command that owns them. The file being replaced must be provably abcd's:
the binary running the command, an install ~/.abcd.noindex/path-entry records, or
a digest a published release still names. Anything else is refused with a
remedy that reinstalls over it — never one that deletes it.

The release it installs or verifies is recorded as this machine's newest
(~/.abcd.noindex/release-mark). A bare update whose latest release is older
than that is refused, since the newer one may have been withdrawn; naming
the older tag installs it and records it, which is the one way back.

A release is offered only once every host plugin catalogue abcd publishes
to, read from the release repository's default branch, names its plugin
archive and checksum; until then the run is held: it installs nothing,
says what it waits on, and exits 0. --check reports the same hold. A
named release older than the one installed, the way back, reads no
catalogue for the binary's swap and is never held. A bare run or --check
that reads the catalogue and finds it behind the latest release notes that
in ~/.abcd.noindex/release-held, and one that finds it is not removes
the note. For 24 hours after that reading, while the release held is the
newest installed or a later one and no plugin copy from abcd's marketplace
stands at it, a session's start, the board, ahoy and --version say the
copies behind wait for the catalogue, how long ago it was read and that
--check looks again, in place of giving this command as the step.

With --check it only asks: it fetches the latest release's tag once, says
whether this binary is behind and which command takes the update for this
install's shape, and swaps nothing.

A binary already at the release is reported up to date with no question;
at a terminal a bare update asks only when a swap would happen, naming
both versions. The plain receipt is one line and a grey line beneath;
--verbose adds the path, origin, digest and provenance signer, which
--json always carries.

With the binary at the release, each plugin copy the host recorded at an
older release is levelled by the host's own plugin update command for
that copy's scope, as the host's help shows it, run only on the person's
yes (asked at a terminal, or --yes), with the terminal attached and no yes
of abcd's own passed to the host; the host's record is then read again
and each copy drawn as it stands. Without a yes the command is printed.
For a copy from abcd's marketplace the host's own marketplace update runs
first, once, so the host reads the catalogue as it stands; if it fails,
that copy is left as it is and the receipt says why. Before a copy from
abcd's marketplace is levelled, by a host command or in words, for a binary
already at the release or for a named release, the plugin catalogue is
read: while it does not name the release, no host command runs and the
hold is drawn instead. The host's plugin update installs only the release
the catalogue names, so for a way back, or a named release the catalogue
has moved past, no host command is planned: each copy from abcd's
marketplace is drawn in words, staying where it is.
A project-scope copy is named with the command that removes it, never run.

**Flags:**

```
      --check[=true|false]     fetch the latest release once and compare it with this binary, swapping nothing (it reaches the network only when invoked; abcd never fetches implicitly — adr-38); names its source and the command that takes the update
      --verbose[=true|false]   add the path, origin, digest and provenance signer to the plain receipt (--json always carries them)
      --yes[=true|false]       skip the TTY confirmations: the swap to a freshly resolved tag, and levelling each plugin copy with the host's own update command
```

**Example:**

```
abcd update --check
```

#### `abcd update news`

Say what changed since the update, and offer the setup that waits: Writes only an answer or --seen, to ~/.abcd.noindex/; refuses --answer with --full or --seen.

**Usage:** `abcd update news [flags]`

After an abcd update, print what the agent relays at the start of its first reply: one line per release this computer has not been shown, saying how many changes it made and how many need the person here, then a line for each change that can need them, after a check of this machine and this repository: needs you, with the one thing to do and the file or command it concerns, only where the check finds something to do, and already fine here otherwise; and, where the update brings this repository setup it never answered, the offer to run setup again. It prints nothing when there is nothing to say. --full prints the releases since the last update for a person: per release, what needs them, then the headline changes, then the rest as new or fixed, one line per change with the record it cites, in colour at a terminal and plain elsewhere, then what waits here; --change <record-id> prints the whole text of the change citing that record. Neither writes anything. Only a person's reply is recorded: --answer yes|not-now records the answer to the offer for this repository and release, once, and --seen records that the news was read where no offer was made, both in abcd's home folder. On yes, run abcd ahoy install --only-waiting. The text comes only from the binary's own digest and checked release numbers, and nothing is fetched.

**Flags:**

```
      --answer string       record the person's reply to the offer, yes | not-now, once for this repository and release; run it only with their reply
      --change string       print the whole text of the change citing this record id (itd-N or iss-N) in the releases since the last update; writes nothing
      --full[=true|false]   print the full summary of the releases since the last update and what waits here; writes nothing
      --seen[=true|false]   record that the person read the news where no offer was made; run it only after they were shown it
```

**Example:**

```
abcd update news
```
