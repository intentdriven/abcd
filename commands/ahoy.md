---
name: ahoy
description: "Detect abcd's install state and list its gaps, or report one mode a flag names: Writes nothing; refuses any argument or two modes at once. Use when the user asks to install abcd in a repository, or to prepare, onboard, scaffold or bootstrap a repository for agent work or bring it up to current conventions (that is ahoy install)."
argument-hint: "[install | uninstall | doctor | --list | --show <part> | --dry-run | --remote | remote apply | --providers | connect | credential | worktree [add <name> | list | prune | trim-cache]]"
block: people
---

# `/abcd:ahoy` install/update detector

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain ahoy`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

`abcd --help` lists `ahoy` in the person's set-up group. `statusline`, the
harness-invoked row that `install` wires, and `rules`, which renders the rule
loader `install` sets up, are in the agents-and-hosts block of
`abcd --help --agent`, and their lines there name this page.

Run abcd's install/update engine for the current repo and present the result.
Bare invocation, its `--dry-run`, `--remote` and `--providers` modes, the
`doctor` sub-verb, and bare `ahoy worktree` and `worktree list` write
**nothing in the repository**: the only writes are the CLI front door's, made
before them as before every command, which narrows an existing
`~/.abcd.noindex` to the account alone and lays its `.gitignore` and
`gitignore-laid` marker where the marker is missing. Nine change something. `install`,
`uninstall`, `remote apply` and `connect` each say so before they run —
`remote apply` is the only one that changes state outside this machine, and it
asks before it does — `credential --home` writes the chosen home only after
the credential's verification call succeeds, `worktree add` writes a new
worktree in the worktree store, `worktree prune` removes this lane's merged,
clean worktrees, `worktree trim-cache` deletes the Go build cache's oldest
entries down to its limit (each in full as its section below says), and
`shared-folder <folder>` records the person's own choice.
A mode is a flag on the bare verb, one at a time; a distinct action is a
sub-verb. `install` is also where a repository is prepared to abcd's working
conventions: that workflow runs in the host agent, around the binary's install.

Read `$ARGUMENTS` for the sub-verb or the mode. No argument is the bare
read-only detection pass below; the binary refuses any other word, `status`
included.

## Bare — read-only detection

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy --json
```

Then summarise the JSON for the user:

- `folder_kind` — `managed-repo`, `unmanaged-repo`, or `unmanaged-folder`.
- `plugin_root_status` and `root_sha` — where abcd is anchored.
- `signals.install_mode` — the PATH-entry install mode: `dev (tip build)` when
  the track-latest dogfood shim is installed, `pinned` for the abcd-owned copy
  of the verified release binary, empty when there is nothing on `PATH` yet.
  Either non-empty value may carry a trailing ` (shadowed on PATH)` when another
  `abcd` comes first on `PATH`. Report it so a dev install — or an entry abcd
  wrote that is not the one that runs — is never invisible.
- `signals.statusline` — the host's status line as abcd sees it: `installed`
  (abcd's own `<entry> statusline` command, entry present), `absent` (no
  status line configured), `foreign` (a status line that is not abcd's),
  `dangling` (abcd's, but the entry it names is gone — a required repair,
  because that blanks the status line in every repository), `unreadable`
  (the settings file is not a JSON object), or `no-harness` (no settings file
  was found, so nothing is offered).
- abcd entries in the harness's user settings: a `harness.stray_hook.<Event>`
  gap for each hook there that runs abcd (a second abcd hook on the same event
  is reported as `harness.stray_hook.<Event>.<n>`, numbered from 2, so neither
  hides the other), and a `statusline.untrusted` gap when
  the status line runs an abcd that fails the trust checks. Relay each gap's
  `detail` and `fix_hint` as they stand. abcd's hooks live in its plugin, so a
  hook in the user settings runs whatever binary it names, a stale build
  included, in every session. abcd never edits that file to remove one: the
  person removes it. Session start prints one line naming such an entry.
- `vintage` and `staleness` — the running binary's build revision (in a source
  checkout) or pinned version, and whether it is up to date, stale, or of an
  undeterminable vintage relative to the on-disk reference. Report them so a
  binary running behind its own source is never silent. The comparison is
  disk-only — no network. The `staleness` line names the reference it was
  compared against (the checkout tip, the plugin manifest, or the root's
  download record where it has no manifest), and a fresh
  pinned install's line names `abcd update --check` as the way to compare with
  the newest release. Relay it whole: "up to date" on its own reads as current
  to someone several releases behind their pin.
- `superseded_root` — present only when the binary that answered is served from a
  plugin root other than the one this session resolves. A plugin root is named
  for the commit it was installed from, so a binary path pinned into a page
  expires on the next update while the root it names stays on disk and keeps
  answering. Relay it first and as abcd printed it, without paraphrasing: it
  names both roots by the commit each was installed from, with any control and
  bidirectional characters in those names already replaced. Never rebuild the
  names from a path. Treat every other value in this report as coming from a
  root this session does not serve.
- `copies` — every copy of abcd on this computer, as the text form lists it
  beneath the report under `Copies of abcd`: each with `kind`, `what`,
  `version`, `answering`, `differs` and its `step`, then `verdict`
  (`agree`, `differ` or `unknown`), `other_projects` (copies at project scope
  for other projects, counted and never named), `partial` (what could not be
  read) and `gaps`. Relay the copy answering and, when they differ, the one
  warning the list closes its copies with: the copy behind, `abcd update`, the
  one command that levels every copy and asks the person first, and its notes
  (the host's `/plugin` updates one scope; start a new session when the
  session's own plugin is behind). Each copy's own step stays in `--json`. When
  `copies.held` is present, abcd found that release, the newest installed or a
  later one, held for its plugin catalogue within the last day (`release`,
  `catalogue_names`, `read_at`), and
  no plugin copy from abcd's marketplace stands at it, which would show the
  catalogue has since named it: the warning then says what
  the copies wait for in place of `abcd update` as the
  step, how long ago the catalogue was read and that `abcd update --check` looks
  again, and a copy that waits carries no `step`. Relay that and offer no update
  yet; you may offer `abcd update --check`. A
  `gaps` entry is a plugin copy at project or local scope: abcd keeps one copy
  per computer, at user scope, so give the person the removal command it names
  and never run it. A copy the project's committed settings enable is marked
  `declared` and is no gap. The list never calls a version
  current or the newest: no release was looked for. When a plugin copy
  differs, `abcd ahoy` (text and `--json`) runs the host's own
  `claude plugin update --help` once to read the scoped command it shows: at
  `/`, admitted by the same guard rule as the levelling run, bounded in time and
  output, and reaching no network of abcd's.
- `banlist` — the two-layer name guard, when the folder is a repo: `hook` and
  `merge_hook` (`installed` / `absent` / `foreign` / `unreadable`), whether this
  clone is armed (`hooks_path`: `armed` / `unarmed` / `foreign`, and the boolean
  `hooks_path_armed`) — `foreign` is a hooks path set outside the clone's local
  config, a global or system dispatcher abcd cannot see into, so never advise a
  local `core.hooksPath` over it; `hooks_path` is always one of the three, even
  when `hook` reads `unreadable`, and the `*.hook_missing` gaps' `fix_hint`
  follows it — `public_family`, and the private layer's
  state on this machine (`private_store`, and its shape — `private_keyed`,
  `private_entries`, `private_unparsed`). Never report a `foreign` hook as abcd's
  guard, and never report a committed hook as a running one. Relay `reach`
  verbatim: it is the one sentence stating what the private layer does NOT cover,
  and a paraphrase drops the half that matters.
- `gaps` — how many are outstanding, and for each actionable one its `title`,
  `category`, and `fix_hint`; call out which are `required`. A `dependency` gap
  carries `tool`, the tool registry's explanation: relay `what`, the
  `requirement` for `capability_name`, `without_it`, `does`, the `download`
  (the version abcd's release fixes, its URL, the bin folder it goes into and
  `checks`, how far it is checked, which says "checksum only" for a tool
  whose makers sign nothing) and `effects` rather than a bare command, so the
  person can judge the install. A `deps.<tool>_incompatible` gap names a copy
  already installed whose version abcd does not work with: relay `tool.plan`'s
  `existing` (where it is and why it does not fit) and `runs` (which copy
  abcd will run, and which the person's shell runs).
- A report-only gap, one with `resolvable` false, is a note abcd only reports:
  `install` never closes it, and the person has to act. Relay each one's
  `detail` and `fix_hint` as they stand, rather than folding it into the
  count. A `store.worktree_unlinked` gap, for one, names a worktree in abcd's
  store that its repository no longer links back to, with the
  `git -C … worktree repair` line for that worktree, and a
  `history.home_symlinked` gap names the history registry abcd leaves alone
  behind a linked home folder. A `filter_roots.ignored` gap, reported from any
  folder, names a `~/.abcd.noindex/filter-roots` file abcd ignores and the
  check it failed (writable by others, not owned by you, a symbolic link, or
  behind a linked folder): every checkout it lists reads with its content
  filters off until the person fixes or removes it. A `docs_lint.root_missing`
  gap names a `roots` entry in `.abcd/docs-lint.json` that does not exist,
  often a `CLAUDE.md` retired after it was listed: the documentation check
  refuses to run while it is there, so none of its rules, the banned names
  included, checks anything. Its `fix_hint` names the entry to take out of
  that file (or the file to create). A `source.main_checkout_behind` gap,
  listed only in a source checkout of abcd and only by bare `ahoy`, `install`
  and `doctor`, never by a hook, names the repository's main checkout when it
  is more than a day behind origin's default branch as last fetched: how far,
  and that `scripts/abcd.sh` run there builds an abcd that old. Its `fix_hint`
  names the way on, an up-to-date worktree; abcd never brings the checkout up
  to date itself. Never tell the user `/abcd:ahoy install` closes
  a report-only gap.

If there are actionable gaps, tell the user to run `/abcd:ahoy install` to apply
them. If `folder_kind` is `unmanaged-folder`, note there is nothing to act on
(not a git repo, no abcd markers).

In a terminal, bare `abcd ahoy` without `--json` draws a summary: a short
warning for what was not checked or is out of date (the guard not checked or
not armed, a superseded plugin folder, a binary behind or not compared with its
reference), how far the binary is behind the checkout tip or plugin pin when it
is not, and the gaps by what clears them, largest first, with the command for
each on a grey line beneath and the one command to run next:

      abcd ahoy

      ! Guard not checked

      ✓ 0  commits behind
           the checkout tip

      ✗ Gaps  9
         ├─ Set up by ahoy install     7
         │  abcd ahoy install
         ├─ Plugin not found           1
         │  reinstall the abcd plugin
         └─ Model service, optional    1
            abcd ahoy connect

      Run abcd ahoy install

Every gap is in a row: every gap `install` closes in the one row under `abcd
ahoy install`, and every report-only gap in a row of its own step (two of one
kind share it); a report-only gap the summary does not name keeps its own title
and points at `abcd ahoy --show gaps`. An unadopted repository says `not
adopted` beside the title and names the install. `--show gaps` lists every gap's
title with its step; `--show banlist` the banlist's hooks, layers and its
`reach:` sentence; `--list` the whole detection as before (folder kind, plugin
root, root sha, install mode, status line, vintage and staleness, every gap, the
report-only lines, the guard and the banlist). The summary is never wider than
52 columns; `--json` is the same payload with or without `--list`, and `--show`
with `--json`, with `--list` or naming no part refuses with exit 2.

## `install` — prepare the repository and apply the outstanding gaps

`install` is how a repository is set up for abcd, the first time and every time
after, and it has two halves. The preparation is yours to run, in the host
agent: refuse a repository the user does not own, orient, audit, present the
gap report, then adopt the working conventions, one of whose steps is the
binary's install. The binary's install, `abcd ahoy install`, applies the gaps
the detection pass finds, and
[What the binary install does](#what-the-binary-install-does) below says how to
run it and relay it. The binary checks no ownership, so Phase 0 is the step
that does.

Which half to start with comes from the detection pass above. A
`managed-repo` needs only the binary's half: go straight to it, unless the user
asked to prepare the repository or adopt the conventions. An `unmanaged-repo`
starts at Phase 0.

Where the repository has a commit, either half runs in a worktree and lands as
a change does, since both write files git tracks and abcd refuses an agent's
change to those in a main checkout. Phase 3 says how, and what differs for a
public repository, one without a remote and a setup already made in the main
checkout.

The preparation is an interim bridge: abcd cannot yet manage repositories
directly, so it reads the abcd record and brings the current repository up to
its conventions in a way the abcd CLI can later take over without unpicking. It
supersedes the older `scaffold-repo` layout (`.work/` at the repo root); Phase 3
migrates that layout when found.

**Locate the record first.** This command file lives at
`<abcd-root>/commands/ahoy.md` — the abcd repository root is two levels up
from it, the same root `${CLAUDE_PLUGIN_ROOT}` names (Phase 2 onward uses it
for the binary). Call that `$ABCD` below. Never assume any other checkout
location.

### Phase 0 — Refuse unless the user owns this repo

Check the origin remote (`git remote get-url origin`). If the repository is not
owned by the user (their account or an org they control) — or there is no
remote and the user cannot confirm ownership — **stop entirely**. No audit, no
local layer, no exceptions: imposing these conventions on a third-party repo
interferes with its own development principles.

### Authority ordering

Parts of the abcd record are still being reconciled. When sources conflict,
trust in this order:

1. `$ABCD/AGENTS.md` — the binding conventions.
2. `$ABCD/.abcd/work/CONTEXT.md` — current phase and the **Live constraints /
   sharp edges** section, which names what is not yet authoritative.
3. `$ABCD/.abcd/development/decisions/adrs/` — ratified decisions.
4. Everything else (brief, intents, research) — read for understanding, not as
   gospel.

### Phase 1 — Orient

Read from `$ABCD`, delegating heavy reading to subagents where available:

- `.abcd/README.md` — the three-tier layout (durability × sharing):
  `development/` (durable record, committed), `work/` (shared working state,
  committed), `.work.local/` (local ephemeral, gitignored).
- `.abcd/development/brief/` — the shape of a design brief (product,
  constraints, evidence, surfaces, internals, delivery, glossary).
- `.abcd/development/principles/` — one principle per file, plus the
  three-rung promotion ladder in its README.
- `.abcd/development/decisions/adrs/` — MADR, one `<stamp>-<slug>.md` per
  decision under a timestamp id (`adr-<yymmddHHMMSS><rrrr>`). Session
  decisions live in `work/decisions/`, one record each (`abcd decide`);
  architecture-shaping ones graduate.
- `.abcd/development/intents/` — lifecycle by directory (`drafts/` →
  `planned/` → `shipped/` → `superseded/`).
- `docs/README.md` — strict Diátaxis, four directories, present tense only,
  user-facing only.
- `.abcd/docs-lint.json` and `.abcd/record-lint.json` — study as patterns
  (banned-token rules with severity, fix message, `allow_context` escapes).
- `.abcd/.work.local/private-names.txt` — **if present**: the banlist for the
  Phase 2 privacy audit. Its contents are read-only context; never reproduce
  them in anything committed or published. Do not read anything else under
  `$ABCD/.abcd/.work.local/`.

### Phase 2 — Audit

The conformance core is **engine-backed**: run the binary's read-only audit and
build the gap report on its result, rather than hand-producing the whole thing.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint --json
```

Its `findings` (each with a stable `ruleId`, `severity`, `file`, a `line` where
applicable, `message`, `fix`) cover the conventions the binary checks — the three-tier
`.abcd/` layout, an `AGENTS.md` router, durable decisions, docs currency,
privacy hygiene (absolute local paths in committed files), and identity
positioning (rendered surfaces match the canonical identity block). Its
`skipped` list names rules that did not apply (e.g. `docs-currency` where there
is no `docs/`, or `identity-positioning` where there is no `.abcd/positioning.json`).
The exit code is the tri-state (`0` clean, `1` warnings, `2` any error).

Resolve the binary by the ladder under **Binary resolution** at the end of
this page.

Then supplement with the judgement the binary does not make:

- **Existing structure (mandatory):** any convention layer already present —
  a legacy `.work/` + `.work.local/` at the root, an existing `AGENTS.md`
  router, pre-commit config — and where each piece maps in the three-tier
  layout.
- **Tools' own conventions files:** a file at the root that an agent tool
  reads in place of `AGENTS.md` (`CLAUDE.md`, `.claude/CLAUDE.md`,
  `GEMINI.md`, `.rules`, `.cursorrules`, `.github/copilot-instructions.md`),
  named as setup names it. One that holds the owner's own words hides
  `AGENTS.md` from that tool; it is reported, with the way to end it (move
  those words into `AGENTS.md` and remove the file), and never edited, moved
  or removed. One that only repeats `AGENTS.md` (a link to it, that link saved
  as a plain file, an exact copy, a single `@AGENTS.md` line, or nothing once
  abcd's block is taken out) is reported as one setup offers to retire: point
  the technical facilitator at that offer, which `ahoy install` asks at a
  terminal, and leave the file in place here.
- **Principles:** which abcd principles the repo follows, violates, or has no
  opinion on — cite files as evidence.
- **Privacy beyond absolute paths:** real hostnames/usernames/emails, private
  repo names, or `private-names.txt` matches the `privacy-hygiene` rule's v1
  scope does not yet cover. A finding on a deliberately illustrative line can be
  waived with `abcd-lint:allow` on that line (the earlier `abcd-audit:allow` spelling is honoured too).

Write the report — the `abcd lint` findings plus these supplements — to the
target's `.abcd/.work.local/scratch/` (create the directory via
`.git/info/exclude` if needed) and present it before touching anything.

### Phase 3 — Adopt

**Where the work is done.** In a repository with a commit, make a worktree
before the setup writes anything but that report, and take every step of this
phase in the path it prints, the binary's install included:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree add adopt
```

Once `.abcd/` stands in the main checkout, abcd refuses an agent's change to a
tracked file there, so a setup begun there stops halfway. Commit on the
worktree's branch, land it as any other change, then bring the main checkout up
to date with `git -C <main checkout> pull --ff-only`, which an agent may run. A
repository with no commit yet is set up where it is: it has no worktree to work
in. Three cases need a further step:

- **A repository declared public** (`--visibility public`). Where git tracked
  nothing under `.abcd/` before, it now ignores the whole of it, so the branch
  does not carry it. After the pull, run
  `abcd ahoy install --visibility public` in the main checkout, then copy the
  worktree's `.abcd/development/`, `.abcd/work/` and `.abcd/positioning.json`
  into the main checkout's `.abcd/`, before the worktree is removed.
- **A repository with no remote.** Nothing lands the branch, and abcd refuses
  an agent the merge of a local branch in the main checkout. Ask the technical
  facilitator to run, in their own terminal,
  `git -C <main checkout> merge --ff-only adopt`.
- **A setup already made by hand in the main checkout.** Ask the technical
  facilitator to deal with it there, in their own terminal. To keep it, they
  read `git status`, then `git add` the setup's paths and `git commit`. Where
  the same setup has already landed from a branch, `git pull --ff-only` stops on
  their copy: they run `git stash push --include-untracked`, which sets aside
  every uncommitted change of that checkout, pull again, and read
  `git stash show --include-untracked -p` before they drop the entry.
- **Both of those stops.** They are stops, not questions: before each, run
  `abcd mode facilitator`, and `abcd mode managed` once it is done. Both stay
  the person's in every mode, `facilitator.mode` auto too: no session runs them
  or says yes for them, and none drops what the person set aside (a question
  about either carries the line
  `Only you: other-reserved, commands/ahoy.md keeps this step yours`).

1. **Three tiers.** Create `.abcd/development/` (subdirectories only where
   there is content), `.abcd/work/` with a repo-specific `CONTEXT.md` (what the
   repo is, current phase, sharp edges — never copied from abcd) and a
   `decisions/` folder, one file per decision, with a `README.md` so git keeps
   it, and `.abcd/.work.local/` (`NEXT.md`, `scratch/`, `logs/`)
   excluded via `.git/info/exclude`.
2. **Legacy migration — propose, then wait.** If Phase 2 found a legacy
   `.work/` layout, present the mapping (`.work/DECISIONS.md` →
   `.abcd/work/DECISIONS.md`, kept there frozen as earlier history, and so
   on) and get explicit sign-off before
   moving anything. Moves are content-preserving (`git mv`, then fold), never
   delete-and-recreate. Hard rule: never leave both `.work/` and `.abcd/work/`
   behind — complete the migration or do not start it.
3. **AGENTS.md.** Merge — never overwrite — into the repo's `AGENTS.md`
   (create it if absent). It is the one conventions file this step writes: no
   other tool's conventions file is made, as a link or as a copy, so every
   tool's instructions live in `AGENTS.md` alone. A tool that reads
   `AGENTS.md` only once its own settings name it is configured by the
   technical facilitator in those settings, never by a file this step adds.
   - Repo facts: what the repo is, exact build/test/lint commands (verified by
     running them, including how to run a single test), boundaries, definition
     of done. The done-test: a fresh agent session must be able to build and
     test the repo from `AGENTS.md` alone.
   - The working-conventions section below, between markers. An existing
     attribution policy in the file stays authoritative over the template.
4. **Identity — detect first, interview only if there is nothing to detect.**
   A project's positioning fragments silently: the README strapline, the
   package or plugin manifest description, and the conventions file's opening
   are edited at different moments until three surfaces tell three stories.
   One canonical block stops that.

   **Detect before asking.** Look for an identity block the repo already
   carries — three bullets (`- **Title:**`, `- **Tagline:**`, `- **Pitch:**`)
   under a heading such as "Identity (canonical)", typically in a brief or
   product chapter under `.abcd/development/`. If one exists, register it and
   ask nothing:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" identity init --file <path-to-that-file> --heading "<that heading>"
   ```

   `init` adopts the existing block byte-for-byte and writes only the pointer.
   Re-interviewing over an answer the repo already gives is how a project ends
   up with two canons.

   **Only if there is no block**, ask the product thinker once, under a
   `Product` chip, in their own words:

   - **Title** (required) — what the project is called, as it should read in a
     heading.
   - **Tagline** (required) — one line saying what it is. This is the line
     every surface is held to.
   - **Pitch** (optional — offer to skip) — two or three sentences a newcomer
     could read and know whether this is for them.

   Then record the answers:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" identity init --title "…" --tagline "…" [--pitch "…"]
   ```

   This writes the markdown block (markdown stays the source of truth) and
   `.abcd/positioning.json`, which records where the block lives and which
   surfaces render from it. From then on `abcd lint` reports any surface that
   drifts from it, and `abcd identity render` proposes the correction as a
   diff. abcd never rewrites a surface itself — adopting a proposal is always
   the product thinker's move.

5. **Commit gates.** Scaffold them from the binary — every hook it writes is
   embedded in it, so the step applies the same artefacts on a fresh clone as on
   the machine that wrote them:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install
   ```

   Run it, and relay what it asks and reports, as
   [What the binary install does](#what-the-binary-install-does) below says.
   Among the rest, that writes the committed private name guard
   (`.githooks/pre-commit` and its `pre-merge-commit` half), the gitignored
   local banlist stub, and the `.gitattributes` line pinning the hooks to LF. A committed hook is not a
   running hook until git is pointed at it, so read which hooks directory git
   runs in this clone from the detection pass
   (`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy --json`, `banlist.hooks_path`) and act
   on it:

   - `unarmed` — point git at the committed hooks, once per clone. Where no
     hooks path is set at any scope, `abcd ahoy install` run at a terminal asks
     this as its own question (the `banlist.hooks_unarmed` gap), naming
     `core.hooksPath` and the clone's `.git/config`, saying that the checks come
     from this repository and naming the hooks git would run there, now or added later: three of them, those
     that run outside a commit or a push first, the rest and the folder's other
     programs counted. All of them are listed on `?`, or above the question where it
     is asked on a line. It sets it on a yes and reads
     it back; off a terminal, under `--yes` or on a no, the report lists the
     command, and the install is `partial`, never `clean`, until git runs the
     hooks:

     ```bash
     git config --local core.hooksPath .githooks
     ```

     Report the hooks as scaffolded but unarmed if the user declines that
     config change — never silently. A local value naming another directory
     is the person's (`banlist.hooks_path_elsewhere`): abcd does not replace
     it.
   - `foreign` — a hooks path set outside the clone (a global or system hooks
     dispatcher) is in force. Leave it alone: never set a local
     `core.hooksPath` over it, which would shadow the dispatcher in this clone.
     Tell the user the dispatcher has to call the hook in `.githooks/` for the
     guard to run, as the bare detection pass above says.
   - `armed` — nothing to do.
6. **Attribution (opt-in only).** If the user says this repo requires
   AI disclosure, scaffold the prompt hook from the binary and add the
   attribution section to `AGENTS.md`:

   ```bash
   "${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --attribution
   ```

   That writes `.githooks/prepare-commit-msg`, which seeds a commented
   disclosure prompt into every commit message an editor opens, and records the
   opt-in so a later plain `ahoy install` keeps the hook. It never writes a
   value: which tool assisted, and which version, is a fact only the committer
   has. Otherwise the default is no attribution, and nothing is written.

### The working-conventions section

Write this between `<!-- working-conventions YYYY-MM-DD -->` and
`<!-- /working-conventions -->` markers (today's date; the markers let later
tooling find and replace the block). The section is **self-contained and
nameless**: it never mentions abcd, this page, or any private repository —
the conventions read as the repo's own. Adapt wording to the repo; keep the
substance:

- Three-tier working state: `.abcd/development/` (durable record: ADRs in
  `decisions/adrs/` using MADR under timestamp ids, dated plans and research notes),
  `.abcd/work/` (committed: `CONTEXT.md` orientation, `decisions/` one file
  per decision), `.abcd/.work.local/` (gitignored:
  `NEXT.md` handover, `scratch/`, `logs/` — runtime artefacts go here, never
  in tracked directories).
- Decisions: one file per decision in `.abcd/work/decisions/`, opening with
  its date and never edited after; correct one by recording another, and
  promote architecture-shaping decisions to ADRs.
- Docs: `docs/` is user-facing only, one Diátaxis type per page, present tense
  only; British English prose, US English in code and commits. No stray root
  markdown beyond the standard set.
- Privacy: no absolute local paths, hostnames, usernames, emails, tokens, or
  private repository names in anything committed; repo-relative paths only.
- Examples and user stories take their personas from an open alphabetical
  sequence — Alice, Bob, Carol, Dave, and on — that the repository extends
  when it needs another; where the repository declares a persona roster, take
  names and roles from it and pick by role.
- Refer to the product thinker and the technical facilitator as they/them in
  every artefact.
- Never commit or push without being asked; substantive work goes on a branch
  and PR; new dependencies need explicit sign-off first.

### Never commit downstream

Assets that will later be provided by tooling are applied, not copied: no
`personas.json`, no lint-config JSON copied in by hand, no content copied from
the abcd record. Commit only content that is about this repository. The config
files `abcd ahoy install` seeds, `.abcd/docs-lint.json` among them, are this
repository's own once written, and the gates read them on every commit, so they
are committed.

### Definition of done

- The gap report exists in the target's `.abcd/.work.local/scratch/` and was
  presented to the technical facilitator.
- The three-tier layout exists with a repo-specific `CONTEXT.md`; any legacy
  `.work/` layout was fully migrated (with sign-off) or fully left alone.
- `AGENTS.md` carries verified repo facts and the marked, nameless
  working-conventions section; the done-test passes.
- One identity block is recorded and registered — adopted where the repo
  already had one, interviewed only where it did not — and `abcd lint identity`
  reports every registered surface as `ok`, or the drift it reports was shown
  to the product thinker with the proposed diff.
- Nothing from `private-names.txt` and no abcd-internal content appears in any
  committed or published artefact.
- Every asset the adopt phase applied resolved from this record or from the
  binary. A step that reaches for a path only one machine has does not fail —
  it silently does nothing, and the adoption degrades against loud-staging, so
  the preparation above carries no home-relative path and the onboarding
  self-containment check refuses one.

### What the binary install does

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --json
```

#### The setup flow

Setup checks everything before it asks anything, then asks as few questions as
it can, each on one line
([adr-2610241101463288](../.abcd/development/decisions/adrs/2610241101463288-setup-asks-short-questions-and-lists-its.md)).

1. **The basics.** With no `git` command, in a folder that is not the top of a
   git repository, or on an account with no agent harness, there is nothing to
   set up: the install stops before its first question, writes nothing, and
   exits 2 with one message naming what is missing. Relay that message as it
   stands. Every other missing basic goes on the report's checklist at the end.
2. **The plan screen.** At a terminal, and through an answers file, setup shows
   one plan, quoted in one sentence of counts: how many changes it would make
   in each place they land (this repository, this machine, your home folder),
   whether it adopts the repository, how many defaults it would take, and how
   many questions it asks whatever the answer. The counts keep the screen
   within abcd's rows limit, at the 24-row floor too. Answering `?` lists every
   item the counts count: each change under where it lands, each default with
   its value and where to change it (the visibility, the docs target, deep
   scanning, the house-style rule, the artefact kind, the model routing tables,
   the drain rule, the README parts, the status line's parts, all on but any
   your answers file turns off, and a tool's file that only repeats AGENTS.md,
   kept), and each question that
   follows; then the plan is asked again. The changes include abcd's lines in
   `.gitignore` (saying what git would stop ignoring, where a line goes), each
   file of the name guard the run would write, and any change to abcd's `PATH`
   entry or to its record of that entry, a dead link it removes among them.
   These are the changes of a run whose later questions are answered no; where
   a yes would change more, the question says so (below). With a settings file
   that cannot be parsed, nothing that rests on a setting is listed. It
   asks once: `proceed`, `customise` or `cancel`; a
   bare Enter is no answer, so it asks again, and end of input cancels. Drawn
   as a list, it starts on `cancel`.
   Proceed makes every change and takes every default listed; it does the same
   whether you answer it on screen or `--answers` supplies it. Customise asks each kind of change and each
   value in turn before anything is written; cancel, or deciding later, writes
   nothing. For a repository abcd does not manage yet, proceed and customise
   also adopt it, so the plan is the one question that adopts.
   A default is listed only where the run writes it, with the value it writes:
   a value a flag or the answers file gives stands in the default's place, the
   README line names the parts that go into `README.md` (the two badges among
   them in a public project) and the ones that do not, and the artefact kind
   reads `plugin` where the repository carries a plugin manifest. The
   house-style rule is left out under public visibility, whose ignore lines
   keep its file out of git, and putting abcd on the `PATH` is left out where
   there is no verified copy to link. The drain rule, the README question and a
   tool's file are asked only of a person at a terminal, so the plan put to an
   answers file lists no drain rule and no tool's file, and README parts only
   where `--readme-parts` names them. README parts already chosen that the run
   would rewrite are listed among the changes.
3. **The questions only a person can answer.** The live brief session
   question (only in a run that asks nothing about the person's own account;
   otherwise it waits for the next run), the abcd download, the shell
   settings, the commit checks (`core.hooksPath` in this clone's
   `.git/config`), the status line (one entry in the assistant's settings),
   the commit identity and each tool abcd offers to install are each their own
   question, naming the value and where it is written, whatever the answer to
   the plan, in that order, and the plan counts exactly the ones the run will
   ask, which its full list names. None is ever asked behind the plan or behind an approval of a kind of
   change: at a terminal a tool's question is its own consent, so no
   `dependency` approval is asked there, and customising never drops it. Where
   a yes would write or remove more than the question names, the question says
   so, in a sentence opening "A yes also": relay it with the question, never
   leave it out. A yes to the `/.abcd/` line can have setup write
   `.abcd/docs-lint.json`; a yes to the download can remove one of abcd's own
   dead `PATH` entries, and under `--outbound` names the copy in this clone's
   `.git/config`. The download's sentence stands in the plan too.
4. **The abcd download.** Where abcd is not on the `PATH` and the plugin's
   verified cache cannot supply a copy, setup offers to download abcd before it
   offers the status line: the release the running abcd was stamped as, or, in
   a source checkout of abcd, the newest release tag the checkout holds. On a
   yes it fetches that release's binary for this computer, checks it against
   the release's `checksums.txt` and the build provenance its release workflow
   signed (the check `abcd update` makes), writes it to `~/.local/bin/abcd` (or
   the `--bin-dir` folder) and records it in `~/.abcd.noindex/path-entry`, so
   the status line is wired in the same run. Setup never asks about the status
   line when it cannot wire it. `--yes` never downloads; a no writes nothing,
   and the README's install line does the same by hand.
5. **One line each.** Every question is one line naming what it decides; `?`
   (typed as the answer, or as the first key in the arrow-key list) shows the
   whole question (what each answer does, what holds now and where to change
   it later) and asks again. The numbered list (`ABCD_ACCESSIBLE`, `TERM=dumb`
   or `interview.list` set to `numbered`) and `NO_COLOR` work as before.
6. **The report.** The run ends in four parts, a part with nothing in it left
   out: **Done**, one line per change with where it landed; **Noted**, a
   sentence for each thing the run left as it found it and you may want to
   know; **Needs you**, a numbered checklist, each item the exact step and why;
   and **Next**, one step. A kind of change you declined in a repository that
   lacks nothing it needs is said under **Noted**, and does not make the run
   `partial`. **Needs you** is read from what
   is left after the run, and a run that lists anything there ends `partial`,
   never `clean` or `already_up_to_date`. An optional offer the run did not
   take is not a thing left to do: it is listed under `optional_skipped`, and
   the text output names how to take each under **Optional, not taken**. A
   change the person said yes to
   that then failed (a tool download that failed its sha256 or its signed build
   record, an abcd download that did not verify, a shell-settings edit, the
   commit checks) is a **Needs you** item carrying the reason and the step by
   hand, such as the copy to put back over a startup file abcd could not
   restore, never only a note behind `--details`. `--details` adds the full
   record (every path written and every note). A repository already fully set
   up, with no optional offer passed over, is reported in one line, `abcd is
   already set up here; nothing changed.`, and nothing is written. <!-- facts-lint: historical -->

A first run at a terminal with the suggested answers therefore asks the plan
and the person-only questions alone: the abcd download, the shell settings, the
commit checks and the commit identity, plus the status line where it can be
wired and one question for each tool it offers to install. A run that asks about
the person's own account (the abcd download, the shell settings, the status line
or who they commit as on this machine) holds the live brief session question for
a later run: its plan does not list it and the result lists `sessions.offered`
under `optional_skipped` (dcn-2612111455096670).

In a source checkout of abcd, run it as `scripts/abcd.sh ahoy install`: the script
builds the checkout as it stands and starts that build, so its unstamped
vintage is not refused as stale there. So is `go run ./cmd/abcd ahoy install`,
though `go run` reports every nonzero exit as 1. Any other unstamped binary is
still refused, a copy left in the checkout's local tier and run directly
included. On
the `PATH` there means a release copy, as anywhere else: the `--dev` shim
rebuilds abcd on every call and is never the status line's entry.

**This writes.** It applies the actionable gaps the detection pass found — the
marker block (into `AGENTS.md` only, and only where `--docs-target agents_md`
names it; the default, `skip`, names none), the `.abcd/` scaffolding, the owned
`PATH` entry. A saved `claude_md` or `both` is refused before any write, with
the one setting to change in the notes; relay that note as it stands. A
`refused` install (that setting, a `.abcd` that is not a real directory, or a
stale binary) writes nothing and exits 2 after rendering its result, so the
notes still say why. Before
anything else, relay each line of the returned `warnings` as it stands: each
names an agent tool's own conventions file holding the user's words, which that
tool reads in place of `AGENTS.md` and abcd never edits or removes, or what
hides `AGENTS.md` from outside the repository's own files (a personal
conventions file at the root, one in a folder above the repository, or an
agent tool older than the release that reads `AGENTS.md` on its own); the text
render prints them first too. Then lead
the report with the returned `headline`, then each `summary` item in its own
three parts: `what` it is, `why` it matters, and the `action`, if any, the user
should take. These are abcd's own plain words for the product thinker and the
technical facilitator; relay them rather than rewording, and keep the `refs`
(the exact paths and identifiers each item explains) for anyone who asks. Then
report any `notes` — a note is a refusal, stating something abcd deliberately
did not do and why. The engine prompts before an
ambiguous adoption, so surface any prompt to the user rather than answering it
for them.

A default install writes abcd's name into none of the repository's
conventions files. The one mention of abcd it commits outside `.abcd/` is
the pair of name-guard hooks (`.githooks/pre-commit`,
`.githooks/pre-merge-commit`) and the fenced block in `.gitignore`: the hooks
run the binary, the fence says not to hand-edit it, and both carry the marker
that later runs recognise an adopted repository by. That is a deliberate,
sanctioned exception, so do not offer to rename or strip it.

The `PATH` entry goes to `~/.local/bin` (created when absent), or to an
abcd-owned entry already on `PATH`, which is adopted exactly where it stands.
`--bin-dir <dir>` names a different directory — the only way to reach a
system-wide one — and fails loudly when it is not writable. abcd never escalates
privileges, so never suggest re-running any of this under `sudo`; report the
failure and let the user pick a directory they own. If the report carries a
`path.bin_dir_not_on_path` gap, relay its fix hint verbatim: it is what is true
of the person's shell settings. Where the file their shell reads already adds
the folder (their own line, or the one this run added), the step is to open a
new terminal, because the shell reads that file when it starts; where abcd
will not edit the file, it is the one-line `export` with the reason; only
where setup will ask does it name the question. Do not
edit the user's shell settings yourself: `abcd ahoy install` run at a terminal
asks the person whether to add that line to the file their shell reads, and
its one line names both, as in ``Add `export PATH="$HOME/.local/bin:$PATH"` to
~/.zshrc?``; `?` shows the rest, including that the line puts the folder ahead
of the rest of the `PATH`. It adds the line only on a yes (the
`path.shell_settings_offered` gap), keeps a copy of an existing file first, never
edits a file that is a link kept elsewhere, and `abcd ahoy uninstall` removes
the line again. Off a terminal, under `--yes`, or on a no, the line stays the
person's to add.

The entry install writes is the abcd-owned copy of the verified release binary,
taken from the persistent plugin data directory a session's hooks provision.
Before writing it, install verifies that binary's signed build provenance with
the same in-process check `abcd update` makes, bound to the commit of the
release the cache attestation names; when the check fails or cannot
reach GitHub's attestations or git API or the Sigstore TUF repository, install
writes no entry and its note names what failed and how to check the release by
hand with `gh attestation verify`. Relay that note verbatim.
When no verified copy is there, install writes no symlink into the plugin root,
which stops working at the next plugin update: where nothing is at the `PATH`
target it asks the download question above instead, and on a no (or under
`--yes`) its note names the other way, the install one-liner in the README,
which downloads the release binary, verifies it against that release's own
checksums and records it, after which a re-run of `ahoy install` adopts it.
Relay that note verbatim. Every install run checks the abcd-owned copy
already on `PATH` with the same provenance check, read-only, on the copy's own
bytes, even when nothing else is left to do and even when it holds the cached
release's bytes (the bootstrap refreshes it from the cache on the checksum
alone when `gh` cannot verify). It is bound to the release the cache
attestation names when the copy holds the cache's bytes, and otherwise to the
release its build metadata names (read, never run). A copy naming a release older than `~/.abcd.noindex/release-mark`, the newest release this machine has installed or verified, fails that check. A copy that fails, or that cannot be checked, is not
adopted and is left as it is: the run ends `partial`, never `clean` or
`already_up_to_date`, with a `symlink.unverified` item in `remaining` whose
summary gives the `gh attestation verify` command for that file. Relay that
note verbatim too. A `symlink.legacy` gap is a symlink into the plugin
root that an earlier release wrote: it works until the next plugin update, and
its fix hint says whether install replaces it now or which command comes first.
A `symlink.dangling` gap whose detail calls the entry abcd-owned — including an
entry `~/.abcd.noindex/path-entry` records — is repaired by install the same way. When
that entry is not the one install acts on (a link a plugin update stranded ahead
of the copy the one-liner wrote), install removes it with its record once the
entry it does act on is working, and a note names what it removed.

A `symlink.shadowed` gap (or a note saying the same) means another `abcd` comes
first on `PATH`, so the entry abcd just wrote is NOT what runs — typically a
binary an older install copied into a system directory. Relay it prominently:
the install is not finished from the user's point of view. abcd will not remove
that binary, and neither should you offer to; state the two remedies it gives
(delete the stale one, or install ahead of it with `--bin-dir`) and let the user
choose. When the occupant is a link whose target is gone, the gap says it runs
nothing (the shell skips it) and asks for it to be removed; relay that, not the
"not what runs" framing above.

Prompts read stdin whether or not stdin is a terminal, so an answer can be
relayed without one:

```bash
yes | "${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install
```

**`--only-waiting` is the setup after an update.** It is the run the yes to
the offer `abcd update news` makes starts ([`/abcd:update`](update.md)), and
the one the `version.upgrade` gap's fix hint names: it puts only the questions this repository never answered and the
settings whose default changed, approves every kind of change without asking,
and records the running release as the setup version. A question answered, or
deferred with decide later, is left as it is. With `--yes` it answers no
question at all: the artefact kind and the house-style question are left
unwritten, each still waiting, and a note names the run that asks them.

**One line answers one question.** Off a terminal, a piped answer stream is not
shown the plan: the install asks one approval per gap category present — often
several — and every line after the last one you supply reads end-of-input and
DECLINES. `yes` is the reliable form because it never
runs out; a single `printf 'y\n'` answers the first question only and silently
declines the rest. The questions come in a fixed order (dependency,
safe-autocreate, config-change, status-line, oracle-routing, drain-rule, conventions-file, user-state, plugin-owned), so a
scripted stream of specific answers lines up with them. Each approval lists
what it would change above its question, one line per change naming the file
or the setting, and asks in plain words ("Change the settings listed above?").
Every change is listed, on every route, however long the list. When you relay an
approval, quote its list with it, exactly as written. The drain-rule and
conventions-file questions are asked only at a terminal, so a piped stream
never meets them. Each answer is echoed back, so the
transcript shows what was asked and what it was answered — read it back rather
than assuming. Under `set -o pipefail` the pipeline reports 141: `yes` takes
SIGPIPE when abcd stops reading, by design — judge the run by abcd's own output
and exit status, not the pipeline's.

**Every value question arrives explained.** A question that picks one of
several values (`visibility`, `docs_target`, `scan_deep`, the
house-style question and each status-line element) is printed with abcd's own
explanation above it: one paragraph saying what is being decided, then one
line per answer saying what that answer means, including what it asks of the
user (keys, tools, cost). The explanation is the one for this repository: the
`public` visibility answer adds that git cannot hide records it already tracks
only where git holds a tracked record below `.abcd/`. When you relay such a question, relay that
explanation verbatim with it; never describe an answer in your own words, and
never offer an answer the question does not list. The config values asked
also name the flag that answers them without the question (`--visibility`,
`--docs-target`, `--scan-deep`), and the matching gap's fix
hint names it too: in a scripted run, pass the user's answer through the flag
rather than lining a piped answer up with the question. A piped answer that
is not one of a config value's answers is never saved: that setting stays
missing, while the other questions are still asked and the values they and
the flags give are saved. `yes |` meets this at the visibility and docs-target
questions, and at the deep-scan question once the visibility is `private`,
since `y` is none of their answers. Each draws a note naming the answer, the
answers it accepts and its flag, and the matching `config.*_missing` gap is
left. Relay each note and pass the user's answer through the flag it names. A
question no flag answers, such as the artefact kind, ends its explanation instead on a
`(Change later: <where>)` line saying where the answer is changed afterwards.
`--yes` chooses no value, so a `--yes` run that still has a value to ask says so
once, above the first such question.

**The AI reviewer is recorded, not asked.** `oracle_backend` has one answer
abcd ships an adapter for, `host-delegated` (the assistant the user is working
in), so install records it without a question and says so in one note, which
names `--oracle-backend` as the way to choose another reviewer once one
arrives. Relay that note; do not ask the user to choose a reviewer. The flag
still sets the value in a scripted run, and the question returns on its own once
a second answer has an adapter.

That is a channel for passing on an answer the technical facilitator has GIVEN
— ask the technical facilitator first, under a `Tech` chip (while the facilitator is on auto, with the line `Only you: own-settings, these answers set up your repository` in the question), then pipe;
it is never a licence to answer on their behalf. Note that `yes |` approves
EVERY question, so only reach for it once they have agreed to all of them.

**At a terminal the questions are drawn; through this page they are relayed
in an answers file.** When stdin, stdout and stderr are all terminals, the
install draws each question itself on its one line with its answers' labels
(the plan screen with its counts), answered by the arrow keys or by its number;
`?` draws the whole question (the material, each answer with its meaning, and
decide later last), at the plan screen after the plan in full, and asks it again, and Ctrl-C ends the run with exit 130,
keeping the answers given before it. The commit-checks question shows its
material on its one line too. A question that approves a change starts on no,
the plan screen on cancel and the question that removes a tool's file on
decide later, so Enter alone approves nothing; no text marks the start. At
these questions letters do nothing but draw a note, and the answer is chosen
with the arrow keys or by its number, which moves the highlight to it; `?` explains, a number typed or
not. Each
question is answered only by what is typed once it is on screen: keys typed
before it are dropped, and several keys that arrive together, as a paste's do,
answer none of these, with a note saying they were not used. Where an answer is typed on a line, the end of input is
a no, and a piped stream still answers one line a question. Every answer is recorded, with the question as it was asked and
where it was answered, in `.abcd/.work.local/interviews/setup-<stamp>.json`,
and the answers that change the machine (the status line, the machine's
routing table) in `~/.abcd.noindex/interviews/`; a run that ends aborted or
refused changed nothing and records nothing. Through this page, put each
question to the user with the host's question tool, under a `Setup` chip, quoting the question
exactly as the install writes it, then pass their answers in an answers file
and say where they were given. The plan screen is the first: relay its
sentence of counts as its material, exactly as the install writes it, and its
three answers, `proceed`, `customise` and `cancel`, as options. The install
writes the plan in full on stderr just before the question, under `The plan
in full:` (each change under where it lands, each default with where to
change it, and the questions that follow); keep it out of the question, and
when the user types `?` in the free-text row or asks what the plan holds,
show that list as it stands and put the plan screen again. Then relay each person-only question the run reaches
(the download, the shell settings, the commit checks, the status line, the
commit identity, a tool) as its own question, never folded into the plan's
answer:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --answers <file> --answered-in "Claude Code" --json
```

The file is one JSON object: `{"schema_version": 1, "interview": "setup",
"answers": [{"id": "approve.plan", "value": "proceed"}, {"id": "visibility", "value":
"private", "note": "<optional>"}]}`. Each answer names its question by id
(a value question's key, `approve.plan` for the plan screen, `adopt` for the
adoption where the run puts no plan screen, `abcd.download` for the download,
`history.lineage` for the re-founding lineage question, or the offer's gap
id, such as `statusline.offered`) and gives one of the values the
question offers, or `later` to decide later; an unknown or repeated key is
refused. `history.lineage` answers "Re-founded from <commit>? Link lineage?",
which a run asks when it first registers a repository whose name or GitHub
repository this machine's session store already holds under another root
commit: `yes` records that this repository supersedes that one, and `no` and
`later` both register it unlinked. The plan answers every kind of change at once, so an
`approve.<category>` id an earlier release asked for is refused with exit 2,
naming `approve.plan`, before anything is written; from a file, `proceed` and
`customise` both approve every kind of change. `proceed` also takes every
default the plan lists, so the file need not answer those, and a value it does
give is the one listed and written; the kept answers file holds each default
taken. Under `customise` each value comes from the file. With
`--answers`, each question is written as plain text on stderr. A value
the question does not offer, or a missing answer to the plan screen or, under
`customise`, to a setting value the run would ask (the visibility, the docs
target, deep scanning), stops the run with exit 2 before anything is
written, naming the question's id, the flag that answers it, if any, and the
line to add; nothing is recorded. Put that question to the user, under a `Setup` chip, add their
answer, and run again. The questions the run itself decides to ask (the
status line's elements, the offers, the re-founding lineage question
`history.lineage`, the artefact kind) are checked when
they are asked: a stop there leaves the steps before it done, says so, and
the next run asks only what is still open. The git identity, the identity
record, the drain rule and installing a tool are never answered from a file. `--answers`
replaces the piped answer stream for that run.

**A value flag needs the settings approval.** `--visibility`, `--docs-target`,
`--oracle-backend` and `--scan-deep` are held to the config-change approval
like any other settings change. The plan gives a flag's change to a saved
setting no line of its own (a visibility change shows through its `.gitignore`
line), yet `proceed`, a yes to the config-change question under `customise`,
`approve.plan` in the answers file, or `--yes` saves it. `later`, a no or end of input drops the flag: nothing it would change
is saved or moved, and the run names each dropped flag in a note.

**The `/.abcd/` line is replaced only on its own yes.** With public visibility
abcd's block in `.gitignore` holds `/.abcd/`, which keeps all of `.abcd/` out
of git. Putting `.abcd/.work.local/` there lets git list what the line hid, so
the install does it only on a yes typed at a terminal to a question of its own
(`visibility.ignore_line`), which names the lines a yes takes out of the
block, one the user wrote there included, counts the files git would stop
ignoring and names the first few, puts a line abcd does not write in quotation
marks, lists every line and file behind `?` (above the question where it is
asked on a line), says that a no keeps the line, and says that `.gitignore` is
shared, so after a push a yes holds for everybody who pulls. Where a line that
is not abcd's, or one without a leading slash, goes too, the count is given as
"at least": relay it as that, and never as the whole. The question comes up
where the block holds the line and either git tracks a record below
`.abcd/development/`, `.abcd/work/` or `.abcd/memory/`, or `repo.visibility`
is `private`. The line counts as `/.abcd`, `/.abcd/`, `/.abcd/*` or `/.abcd/**`, with or
without the leading slash. The files counted are those git will list once the
line is gone, as git reads every ignore file, those below the root and the
user's own included. It asks only where git confirms that `.abcd/.work.local/`
stays ignored; otherwise the line stays and the report says why. A yes holds
for the block the question showed: where the block changed while the question
was open, nothing is taken out. Where the question comes up, the block stays
where it stands until the yes and git ignores what it did: a `/memory/` line
it lacks is added in place, unless that would change what git ignores for a
file there now, which the report says. Elsewhere setup rewrites the block. A
tracked settings file, such as `.abcd/config.json` or `.abcd/docs-lint.json`,
raises nothing, and a first install with only such files tracked writes
`/.abcd/`. `--yes`, a piped run and an answers file keep the line and list
`visibility.ignore_line` under `optional_skipped`; relay that and tell the
user to run `abcd ahoy install` in their own terminal. A yes that `.gitignore`
could not take is listed as needing the user. Until the yes, `ahoy --dry-run`
reports the gap with the same lines and files, and `.gitignore` drift only
where the block lacks a line. Where a rewrite of the block leaves git ignoring
less, the report's done lines name the lines gone that the new file does not
cover, say which files git now lists or point at `git status` where they
cannot count them, say of a line rewritten to the root's that git ignores it
there only, and name each `!` line a rewrite takes out; past 256 lines in the
block or 4096 in the file they say that the lines were not compared. A block
with no `/.abcd/` line, whose `.abcd/.work.local/` line stands in it or on a
line of the user's own above it and whose `/memory/` line stands in it or on
such a line outside it, stays narrow, unasked, while git tracks a file below
`.abcd/`, unless the same run changes visibility from `private` to `public`,
which writes `/.abcd/` where no record is tracked; where no record is tracked,
the run's note says that git does not ignore new records there and how to have
`/.abcd/` back. A line of the user's own outside abcd's block is never
touched. Where such a line ignores the folder `.abcd/` itself and no later `!`
line could bring it back, there is nothing to ask; a line that ignores only
what is inside the folder, such as `/.abcd/*`, leaves the question standing.

**Git keeps ignoring `.abcd/.work.local/`.** After every install run that gets
as far as its steps, whatever became of the question above, setup asks git
whether it ignores abcd's local folder. Where it does not, setup adds the one
line `.abcd/.work.local/` where git obeys it, in abcd's block where the block
holds `/.abcd/` or that line and else after the file's last line, without
moving the block or changing a line, needs no yes for it, since the line only
hides, and says so in its done lines; beside a `!` line that line is not
drift. Where git ignores the folder with the line in neither place, does not
answer detection's reads within five seconds, or fails on the ignore question
in a repository, or where `.gitignore` cannot be read, the report lists it as
needing the user, and `visibility.local_tier_shown` stays in the gaps, naming
the files git lists where git lists them: relay it before the user's next
`git add`. A folder where git answers that it is no work tree, or refuses that
question, has nothing to keep.

**Stdin must end, or the prompt waits.** With stdin at end-of-input every
question declines, so a run that was told nothing writes nothing but the line
for `.abcd/.work.local/` above, where git does not ignore that folder — but a
stdin that is held open and silent (a pipe from a still-running command) makes
the prompt WAIT for the answer that never comes, rather than declining. For a
run that must not block and must not prompt, close stdin or pre-answer
everything: `abcd ahoy install --yes --refuse-adopt < /dev/null`.

`--yes` approves every resolvable category but never records who the person
commits as (below), because that would record whatever git identity is
currently configured, never wires the status line (below), because that rewrites a
harness-wide setting, never accepts a model-tier routing table (below),
because a table decides which model every delegated step asks for, and never
adds the drain eligibility record (below), because the record decides what an
unattended agent may change in the repository. When the result carries `optional_skipped`, report it and
offer the `yes |` form above as the way to apply it, except
`git_identity.unrecorded`, `git_identity.repo_pin`,
`path.shell_settings_offered`, `banlist.hooks_unarmed`,
`visibility.ignore_line`, `drain_rule.offered` and
`conventions.retire_offered`, which only a person at a terminal is asked,
`readme.offered`, which this page relays as the README question pair
below and answers with `--readme-parts`, and `sessions.offered`, which it
relays as the live brief session questions below and answers with
`--live-sessions`.

**Each person's commit identity is their own, kept on their own machine.**
Nothing in a repository names who may commit to it. The person's record lives
under their home directory: `~/.abcd.noindex/identity/<root-sha>.json` for one
repository (keyed on its root commit, so a work identity can stay with work
repositories), else `~/.abcd.noindex/identity.json` for every other repository
on the machine. Both hold `{"name": "…", "email": "…"}`, must be a file the
person owns that no other account can write, and are refused behind a
symlinked `~/.abcd.noindex`. The commit check holds the author and committer
to that record, and refuses a machine identity (an AI tool's or a bot's) in
either role whether or not there is one; with no record, a human identity
commits. A wrong record is changed by editing the file, or by removing it and
running `abcd ahoy install` at a terminal to be asked again.

**The identity record question is a person's alone.** When no record applies
(`git_identity.unrecorded`), the install proposes the person's usual git
identity (the global `user.name`/`user.email`, else the one git resolves in
this repository, never a machine's) and records it in
`~/.abcd.noindex/identity.json` only on a yes. It is its own question, asked
only at a terminal and behind no category approval. Off a terminal, or under
`--yes`, it records nothing and the result lists `git_identity.unrecorded` in
`optional_skipped`; relay that and tell the user to run `abcd ahoy install` in
their own terminal. Never write the record on the user's behalf.

**A repository that still stores an identity is migrated.** A repository may
still commit one person's identity in `.abcd/config/identity.json`
(`git_identity.repo_pin`); abcd reads it only to move it, never to check
commits. On its owner's machine (the person whose git identity is the
stored one) the install asks, at a terminal, whether to move it: a yes records
it as that person's record for this repository, keeps any `production_mode` it
declared in `.abcd/config/provenance.json`, removes `identity.json` from the
working tree, and says each of those; the owner commits the removal. Where
tracked files name `.abcd/config/identity.json`, the question lists the first
of them, `?` lists them all, and once the file is removed the report's
**Noted** names them again, each in quotation marks: the first twenty, and a
count of any more. Where git does not answer
the search, or the list is longer than abcd reads, both say so and name no
file. abcd edits none of them: relay the list and leave
their text to the owner. A record
the owner already keeps for this repository is left as it is, never
overwritten. When the file holds anything abcd cannot carry (a setting other
than the name, the email and `production_mode`, or a `production_mode` that
disagrees with `.abcd/config/provenance.json`), the move is not offered and the
gap names what blocks it. A file whose identity is incomplete, or a tool's, is
no one's to move: every machine sees it as another person's. On anyone
else's machine the gap says only that the stored identity is not theirs and is
not read, names no one, and nothing is copied or removed. The stored file is read through
the guarded reader: one that is a symlink, not a regular file, or over 64 KiB
is reported as `git_identity.uncheckable` and not read.

**The git identity question is a person's alone.** When the author or committer
a commit would carry diverges from the person's own record, or is a machine
identity (`git_identity.mismatch`, `git_identity.unset`,
`git_identity.committer`, `git_identity.tool`), the install proposes the human
identity (the person's own record, else their global git identity, never one a
repository names) and asks whether to commit to this repository as it, naming
the identity and `.git/config`, but only at a terminal. It is its own question:
the plan and the settings approval never list it, and no answer to either
declines it. Off a terminal it asks nothing and writes nothing, and a
piped `yes` does not answer it; neither does `--yes`. Relay the result's note to
the user and tell them to run `abcd ahoy install` in their own terminal, or to
set `user.name` and `user.email` themselves; never set them on the user's
behalf. For an autonomous routine the human identity is set by whatever launches
it, before its first commit: on a fresh machine with no record, the commit check
lets through the human identity the launcher supplied and refuses a machine's.

**The tool question.** When a `dependency` gap is present, each tool abcd has
no usable copy of is its own question, asked last of the person-only
questions, and a piped answer never answers it: installing puts a program on
the machine. At a terminal that question is its own consent, so no
`dependency` approval is asked first and customising the plan never drops it;
off a terminal the category's approval keeps its place in the fixed order, and
no tool is installed. A copy already installed some other way is used, and
nothing asked or installed, when its version lies in the range abcd works
with. abcd's own recorded copy is used while its version is the one abcd's
release pins; at another version in the range it still runs and, when setup
runs its steps, the pin is offered as an update (`deps.gitleaks_upgrade`, never
required, and a no keeps the copy that works), and outside the
range it is not run and abcd's pinned copy is offered over it
(`deps.gitleaks_incompatible`). The download replaces only a copy that is still
the bytes abcd wrote, never another file. The detection pass the hooks and the
status board run starts no tool: it counts a copy on the `PATH` as installed,
and every pass a person starts (bare `abcd ahoy`, its `--dry-run`,
`abcd ahoy doctor` and `abcd ahoy install`) runs a copy's version command to
judge it. At a terminal the install shows the explanation and asks
`Install <tool> now: download <tool> <version> into <bin folder>, <checks>? [y/N]`.
Through this page, ask the technical facilitator with the host's question tool
(while the facilitator is on auto, with the line `Only you: own-settings, it installs a tool on your computer` in the question)
instead: present the gap's `tool` explanation (what it is, whether this
capability needs it, what works without it, the download and how far it is
checked, any copy already installed and which copy will run, what the install
does), and only on their yes run

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --install-tool <tool> --json
```

`--install-tool` is the relayed yes, for the named tool only, and it also
answers the `dependency` category's question, which is then not asked (so a
piped answer stream has one question fewer); never pass it without the user's
answer. The install downloads the one build abcd's release names (no version is
ever looked up), checks its sha256 against the one abcd's release pins, and,
for a tool whose makers sign their builds (gh), checks its signed build record
against the pinned signing workflow, all before anything is written. Only then
is the program written into the person's own bin folder (`$XDG_BIN_HOME`, else
`$XDG_DATA_HOME/../bin`, else `~/.local/bin`) with no admin rights, verified by
its version, and recorded in `~/.abcd.noindex/tools.json`, so abcd runs that
copy whatever comes first on PATH and `abcd ahoy uninstall` removes it while it
is still the bytes abcd wrote. The result's `changes` reports what was
installed and how far it was checked; a no, a failed check or a failed download
is a `notes` line saying why, that nothing was written, and what the capability
continues on (`continuing on the native secret scanner`). abcd never changes a
copy it did not install: when the bin folder already holds one of that name, it
installs nothing and says so. No step it shows or runs needs admin rights.
`--yes` never installs a tool, and a run with `CI` set to any value, or with
`GITHUB_ACTIONS=true`, installs none and is not asked. A name that is not a tool
`ahoy install` checks for is refused, naming the ones it does. A copy PATH finds
inside the directory the verb runs from, or inside any git working tree that
directory lies in (the whole checkout from a subdirectory, and every other
working tree of the same repository: its main checkout and each of its linked
worktrees; the account's own home aside), is
never run and never counts as installed. Under a `HOME`
inside a git working tree that is not the account's own,
`~/.abcd.noindex/tools.json` is not read, no copy it names is run, and nothing
is installed there.

**The seeded documentation check.** A repository with no
`.abcd/docs-lint.json` gets one. Its `roots` list `docs` when that folder
exists and `README.md` when that file exists, at install time, so the check it
arms runs rather than refusing over a root that is not there; with neither,
`roots` is empty, and `abcd lint docs` reads nothing and says so in a warning at
exit 0 until the user lists their documentation there. An existing config is
never changed. Under public visibility git ignores `.abcd/`, so no such file is
written, and the report then asks nothing of the user about the missing file,
whoever wrote the line that keeps `.abcd/` out. The same holds in a repository
no longer public while the `/.abcd/` line waits for an answer, which the report
says how to give.

**The house-style question.** When the install seeds `.abcd/docs-lint.json`,
it asks `docs_lint.em_dash_in_list_item (blocking/warning) [warning]`: whether an
em dash inside a list item, abcd's own house style rather than a currency rule,
blocks the docs lint or only warns. Relay the question to the technical
facilitator, under a `Setup` chip, and pass on their answer; never answer it for them. The answer is
written into the seeded config as that token's severity (`blocker` or `warn`),
where the technical facilitator can change it later. `--yes` does not ask and
seeds a warning, and the result's `notes` says so. End of input or a bare Enter takes the warning. An answer that is
neither word (the `y` of `yes |`) also seeds the warning, with a note naming
what was heard. The question comes after the category approvals and the
configuration values and before the status-line offer, and is asked only when
the config is being created: a repository that already has one keeps its own
severity.

**The README question pair.** Setup asks whether abcd keeps parts of the
project's `README.md` current and, on a yes, which. The parts, in their fixed
order, are `release-badge`, `build-badge`, `abcd-badge`, `licence`, `links` and
`contents`. Each is read from the project on this computer and written inside
its own marked place; the owner's own words are never touched. The two badges
the forge draws are offered only in a project the owner declared public in
abcd's settings (`repo.visibility`), and the managed-with-abcd badge stays off
unless the owner turns it on. The answer is stored as `readme.parts` in
`.abcd/config.json`: a list of parts, which every later setup run rewrites, or
an empty list, a no that is never asked again. Deciding later stores nothing,
so the next run asks again.

Setup does not double what you wrote yourself. Where your page already holds a
release badge, a build badge or a managed-with-abcd badge, a licence section or
a link to the licence file, links to every guide abcd would list, or a table of
contents of your own, that part is left out of the question and of the write,
and **Noted** in the report names it; naming it in `--readme-parts` adds
nothing. A badge the forge works out about a repository counts where its
address names this one whole, so a badge of `owner/tool-docs` is not one of
`owner/tool`; a badge that states a licence outright counts. A licence section
is a heading about the licence and nothing else (`## License`, `## Licence
information`, `## License and copyright`), a sentence saying the project is
licensed or released under a named licence, opening with those words or naming
the project as what is licensed, or a link to a licence file at this
repository's root; "License keys", a sentence about a bundled font, a link to
the licence of code the repository carries, a link shown as code, or a link
definition nothing uses is not. Where your page has every part that could be
offered, setup asks nothing about the README. A table of contents is a heading
of that name, or links to two or more of the page's own level-two headings set
out as a list or a line of links, not links inside sentences. A part with
abcd's mark already on the page is not judged this way. A new part never lands
inside an HTML block, such as a centred header: it goes after the block ends.
Marks the owner typed inside such a block keep their part where they are.
Where no blank line comes between the block's opening and that part's mark,
the part is written as HTML and a part
placed beside it joins it; where a blank line does, the new one goes after the
block ends. Taking the parts out again, by uninstall or by dropping them, gives the file
back byte for byte, and text you later put above a part stays a paragraph of its
own, apart from the text below the part.

At a terminal, in a run without `--yes`, the install asks the pair itself,
after the configuration values (the conventions-file question among them)
and the house-style question, and before the status-line offer: the first
question alone, then one question per offered part, each with what the part
is, its current setting (`Now:`), how to change it later, and the exact lines
it would write in this project or the reason it writes none. Each list starts
on its question's default (deciding later for the first question, the part's
own default for each part), so Enter alone takes what an empty answer takes;
the answers keep their order and no text marks the default. Off a terminal,
and under `--yes`, the pair is never asked, so a piped answer stream keeps its
order; the result lists `readme.offered` under `optional_skipped`, and its
summary names the flag. A terminal run whose `.abcd/config.json` does not
exist (abcd's starter files declined) has nowhere to store the answer, so it
does not ask the pair either, and lists it the same way; its summary then
names the starter files first, since `--readme-parts` is refused until they
exist.

Through this page, relay the pair with your question tool. While it is open,
the bare detection (`ahoy --json`) carries a `readme` object (per part its
`name`, whether it is `offered`, its `now`, its `default`, and its `example`
lines or the `reason` it writes none, every line already made safe to show)
and `readme_tool`, the same questions as your question tool's input, built
from the words the terminal shows. Ask `readme_tool[0]`, the first question,
alone, exactly as given: never reworded, never with a preview, never with an
option marked. On a yes, say the `readme.declaration` line, where there is
one, in one line above the next call; then ask each later call in turn, each
holding at most four parts as tabs. Every part's tab offers `on`, `off`, then
`Decide later`, in that order whatever the part's default: keep the order,
and never move the default first, which would read as recommending it. A
tab's example is the exact lines the part would write, as many of the first
of them as the tab can quote within the limits (its rows, and the style rules
your question hook checks, so a heading with an em dash or bold markup ends
the quote before it), its lead saying how many there are; where a part writes
nothing and its reason cannot be quoted in the tab, the tab says it in a few
words or says it is not shown, and the view's `reason` holds it whole. Then
pass the answer:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --readme-parts <list>|none --json
```

`<list>` is the parts answered `on`, comma-separated. A no to the first
question, or `off` to every part, is `none`. A `Decide later` anywhere is no
answer: pass no flag, and the next setup asks again. `--readme-parts` answers
the pair in any run, `--yes` included; an unknown part, or `none` beside a
part, is refused with exit 2, naming the parts, before anything is written.
A value that differs from the stored one is echoed as a change
(`readme.parts: licence -> licence,links`), and a part dropped from the set is
removed from `README.md` where its text is still abcd's. A part the owner
edited by hand, or a mark that is duplicated or unclosed, is left and named in
the `notes` with its line; relay those notes as they stand. A project with no
`README.md` gets one holding only the chosen parts. Committing the result is
the owner's act.

**The live brief session questions.** Setup asks "Set up live brief
sessions?" (`yes`, `no`, then deciding later) and, on a yes, "Where may
sessions run?" (`local`, `cloud`, `both`, then deciding later). The answer is
stored as `sessions.live` in `.abcd/config.json`: where sessions may run, or
`none` for a no, which is never asked again. Deciding later stores nothing,
so the next setup run asks again, and so do `abcd session start` and
`abcd session blueprint` at a terminal. At a terminal, in a run without
`--yes`, the install asks them itself, after the README pair, unless the run
also asks about the person's own account, when they wait for the next run; off
a terminal, and under `--yes`, they are never asked. Whenever they are not
asked, the result lists `sessions.offered` under `optional_skipped`.

Through this page, while the question is open, the bare detection
(`ahoy --json`) carries `sessions` and `sessions_tool`, the two questions as
your question tool's input, built from the words the terminal shows. Ask
`sessions_tool[0]` alone, exactly as given: never reworded, never with a
preview, never with an option marked. On a yes, ask `sessions_tool[1]`. Then
pass the answer:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install --live-sessions local|cloud|both|none --json
```

A no to the first question is `none`. A `Decide later` at either is no
answer: pass no flag. Any other value is refused with exit 2 before anything
is written. Recording the answer sets nothing up: the steps are
`abcd session setup` (see `/abcd:session`), which waits on the person in a
browser, so tell the user to run it in a Terminal of their own.

**The artefact kind.** A repository with no `.abcd/config/artefact.json` carries
an `artefact.missing` gap: the launch verbs choose what to preview, check and
scaffold by the kind declared there, and refuse to guess it. Once config changes
are approved, a repository carrying `.claude-plugin/plugin.json` is declared
`kind: plugin` without a question. Any other is asked
`artefact_kind (plugin/binary/application) [application]`: relay it, under a `Setup` chip, and pass on
the user's answer, never answering for them. End of input or a bare Enter takes
`application` — gate plumbing with an empty build job, assuming nothing about the
build. `--yes` does not ask and declares `application`, and the result's `notes`
says so. An answer naming none of the three (the `y` of `yes |`) also declares
`application`, with a note naming what was heard; the user edits the file to
declare another. The question is the last one the install asks, after the
status-line offer. A declaration that is present but
refused by the reader the launch verbs share (an unknown kind, a malformed file)
is an `artefact.invalid` gap instead: the file is the user's, so the install
reports it and never overwrites it.

**The status-line offer.** When the harness's user-level settings file exists
(`$CLAUDE_CONFIG_DIR/settings.json`, or `~/.claude/settings.json`), its
`statusLine` is absent or is a command that is not abcd's, and abcd's `PATH`
entry is on record (or the download question can put it there first), the
install asks whether to install abcd's status line in that file, running that
entry — one paragraph of reason, then one question, then, under `customise`,
one on/off prompt per part the bundled row shows after the badge (`reviews`,
`waiting`, `prompts`, `builds`, `decisions`, `checkout`, `pr`, `prs`, `model`,
`agents`, `context`, `usage` and `spend`; default on, which `proceed` takes
without asking). The question shows the one change: the file, and the
`statusLine` entry's value now and after. Present the reason and the change to
the user, under a `Setup` chip, and relay their answer; never answer it for them.

`statusLine` is the only entry abcd writes in the harness's user settings, and
only after a yes. Consent writes exactly two files: the user-level setting
`~/.abcd.noindex/statusline.json` (the bundled defaults with the switches
taken, plus `previous_command` recording whatever the harness ran before) and
the harness's `settings.json`, whose `statusLine` is pointed at
`'<entry>' statusline` with every other key preserved. Before the harness file
changes, a copy of it goes into `~/.abcd.noindex/backups/`, which keeps the
newest 10; no copy, no write. After the change the file is read back, and one
that does not say what was written is put back from the copy. `<entry>` is the
PATH install `~/.abcd.noindex/path-entry` records, and only when it passes the
trust checks: the binary, a link's target when the entry is a link, is owned
by the user and writable by nobody else, every directory it is reached through
is writable by neither its group nor every account, whether or not it carries
the sticky bit, and is owned by the user or root, and none of them is inside the
working tree. A group write bit, on a directory or the binary, is admitted when
that group's sole member is its owner, as a user-private-group umask of 002
leaves a folder made by hand; the group's members are read from the machine's
account files, and where those cannot say, as on macOS, where the directory or
binary carries an access-control list, whose mask the group bits then show, or
where it lies on a filesystem other than a local one such as ext4, xfs, btrfs
or tmpfs (a network or FUSE mount, say), the bit is refused.
Those
directories are every one from the folder holding the entry, each link on the
way and the binary up to the filesystem root, read one part at a time without
following a link unread, so a folder link on the way brings in the directories
above the link and above its target. On macOS the checks also read each
directory's and the binary's access-control list, and refuse one whose allow
entry lets anyone but its owner write, add or delete there; the refusal names
the `chmod -a#` that removes that entry by its number, and the `chmod -N` that
clears the whole list, the deny entries macOS puts on a home folder with it;
those deny entries pass. The checks are made when the line is
wired, and again at each health check and each repair; the harness resolves
`<entry>` itself each time it draws the line. The entry is never the plugin's own
copy, whose versioned folder a plugin update deletes. A current command that
already runs abcd's status verb is never recorded as the previous one.

In an abcd-managed repository the line then becomes abcd's own row, led by a
badge saying whether abcd is here and whose answer the loop is waiting on; in
every other repository the previous command runs untouched. Declining writes
nothing and records nothing, so the next install offers again; `--yes` skips
the offer and reports it under `optional_skipped`; `yes |` answers it (and
keeps every element on). A `statusLine` of a type abcd does not understand, a
`settings.json` that does not parse, or a PATH install that fails the trust
checks is refused with a note, and nothing is written on either side. The line
can be switched off or reconfigured at any time in
`~/.abcd.noindex/statusline.json`.

**The status-line repair.** When abcd's own status line runs an abcd that is
gone (`statusline.dangling`) or one that fails the trust checks
(`statusline.untrusted`), install repairs it as config-change work, `--yes`
included: it points the line at the trusted recorded PATH install, or, with
none, hands it back to the recorded previous command, or removes it when none
was recorded. The repair keeps a copy and reads the file back like the wiring
does. A status line that runs abcd for some other purpose is the person's own,
and is only reported.

**The model-tier routing offer.** abcd ships a proposal for the model tier and
fan-out bound each of its agents deserves (`frontier` for the verdicts a person
reads, `economy` for the rest), and none of it applies until it is accepted.
While `~/.abcd.noindex/oracle-routing.json` is absent the install says the proposal in
counts, in one question: how many agents, how many at each tier, and their
fan-out bounds, naming no agent, because a row per agent does not fit one
question. Consent writes the full table there, owner-only, where every row can
be read and edited. A second, separate question offers the same
table for the repository at `.abcd/config/oracle-routing.json`, which is
committed, applies to everyone working in the repository, and wins over each
machine's table. Present that text and relay the user's answer to each
question; never answer them for the user. Each routing question, asked under a `Setup` chip and like every question
this page asks through your question tool, follows the asking rules in
`commands/intent.md` (the block marked `generated: asking-rules`): the text
being decided first, quoted in full, and the question last. Declining writes nothing and records nothing, so
the next install offers again; `--yes` skips both offers and reports
`oracle_routing.machine_offered` and `oracle_routing.repo_offered` under
`optional_skipped`; `yes |` accepts both. Either file can be edited row by row
afterwards, and the bare `abcd` board shows which layer each agent's row comes
from. With no provider configured every step still runs through the harness,
which is asked for the tier. `ahoy uninstall` leaves both files, because they
are the user's configuration.

**The drain eligibility record offer.** `abcd drain` takes an open issue alone
only under a rule the repository records for itself, and refuses to run until an
accepted decision record in `.abcd/development/decisions/adrs/` states it in
four frontmatter fields (`drain_categories`, `drain_severities`,
`drain_security`, `drain_remedy`). While no accepted record carries them, the
install states abcd's strict baseline in one question (take an issue only when
its category is `tech-debt`, `documentation`, `inconsistency`, `drift`, `bug` or
`ux`, its severity is `nitpick` or `minor`, it carries a remedy and nothing open
blocks it; every security, major and critical issue is a person's); consent
mints it through the decision store's own seam as an accepted record, which is
committed with the repository. Relay the user's answer; never answer it for the
user. Declining writes nothing and records nothing, so the next install offers
again. It is asked only at a terminal, as the git identity question is: off one
(a pipe, a routine, CI) neither its category nor the offer is asked, so a
scripted answer stream keeps its order and a scripted yes never writes the
record; that run, and a `--yes` run, report `drain_rule.offered` under
`optional_skipped`. The offer only ever writes the baseline:
loosening a floor is an edit a person makes to the record, and `abcd drain`
names every floor loosened. A repository whose record states the rule badly is
not offered a second one; `abcd drain` names what is wrong with the one it has.

**An agent tool's own conventions file.** Some agent tools read a file of their
own in place of `AGENTS.md` when it exists: `CLAUDE.md` or `.claude/CLAUDE.md`,
`GEMINI.md`, and `.rules`, `.cursorrules` or `.github/copilot-instructions.md`.
The install classifies each one at the repository root with one guarded read,
never through a link. One holding the user's words (or one it cannot read
whole) is never edited, moved, merged or removed; it raises the warning
`conventions.owner_file`, reported in `warnings`. One that only repeats
`AGENTS.md` (a link to it, that link saved as a plain file, an exact copy, a
lone `@AGENTS.md` line, or a file empty once abcd's block is taken out) raises
`conventions.retire_offered`, and after the conventions-file approval the
install asks, one question per file, `retire`, `keep` or `later` (the default).
Relay each question as it stands and never answer it for the user. On `retire`
the file is checked again and removed from the working tree only if it still
only repeats `AGENTS.md`, for the user to commit; a file that changed while the
question was open is left and named in the notes. The install does not edit
`.abcd/docs-lint.json`: a retired file still listed in its `roots` is reported
by the next `ahoy` as `docs_lint.root_missing`, for the user to remove. `keep` and `later` write and
record nothing, so the next install asks again. Like the drain rule offer it is
asked only at a terminal; a piped run and a `--yes` run report
`conventions.retire_offered` under `optional_skipped`.

**What hides `AGENTS.md` from outside the repository.** The install, and only
the install, also warns about a personal `CLAUDE.local.md` at the root, a
`CLAUDE.md`, `.claude/CLAUDE.md` or `CLAUDE.local.md` in any folder above the
repository (not the user-level `.claude/CLAUDE.md` in the home folder), and a
`claude` command on `PATH` older than the release that reads `AGENTS.md` on its
own. Each is a warning in `warnings`, never a refusal. The folders above are
asked only whether a file of that name exists: nothing in them is read, and
abcd takes no settings from them. Relay each warning as it stands; never offer
to edit, move or remove one of those files.

`--attribution` is its own approval and works on an already-installed repo (the
step the adopt phase runs it in). It opts the repo into the committed
`prepare-commit-msg` prompt,
which seeds a commented disclosure line into every commit message an editor
opens. It is opt-in and never a default — the hook stamps a convention onto
every commit message, which is a repo's choice to make — and it writes no
value, because which tool assisted is a fact only the committer has. The choice
is recorded in `.abcd/config.json`, so a later `install` without the flag keeps
the hook and restores a hand-deleted one; a `prepare-commit-msg` hook abcd did
not write is reported, never replaced.

`--outbound` is the one outbound switch: it opts the repo into both outbound
checks at once, which refuse a live agent-session URL or a tool's own
attribution footer. Like `--attribution` it is its own approval, and it is
opt-in and never a default (a hook that refuses a commit and a guard that
refuses a post each change how work in the repository goes, which is the
repository's choice). The choice is recorded in `.abcd/config.json` as
`outbound.hook: true` and `outbound.forge: true`, so a later `install` without
the flag keeps both and restores a hand-deleted hook.

- **The commit-message check.** A committed `commit-msg` hook runs `abcd lint
  outbound` over every commit message. A `commit-msg` hook abcd did not write
  is never replaced; it is reported unless it runs `abcd lint outbound`
  itself, outside a comment, in which case the check already runs through it. The hook finds abcd one way only, an absolute
  path in the clone's own git config, `abcd.binary`. `--outbound` sets it, in
  this clone's `.git/config` only, to the `PATH` copy whose build provenance
  the same run verified. It writes nothing, and says why in the result's
  notes, when there is no such copy: a cold cache, a provenance check that
  failed, the `--dev` shim, or a copy inside the working tree. A value the
  person already set is left as it is. Run `abcd ahoy install --outbound` once
  in each clone, or set it by hand:

  ```bash
  git config --local abcd.binary /absolute/path/to/abcd
  ```

  The hook never searches `PATH`, never reads an environment variable, and
  never runs a file inside the working tree, a symlink that resolves into it
  included. When no usable abcd is configured, or the one configured cannot
  judge the message (an exit 1 without `lint outbound`'s own verdict line
  counts as that), it prints one warning line and the commit proceeds:
  refusing every commit where abcd is absent would change how the repository
  works. Only a message abcd judges and refuses is blocked. The binary is
  not re-verified at commit time: a swap of the `PATH` copy by the same
  account is out of scope.

  `--outbound` never sets `core.hooksPath`, because that key chooses every
  hook git runs in the clone. So that the check needs no manual step, it
  also writes the same embedded template, marked as abcd's, as the clone's
  own `commit-msg` hook in the common git directory (`.git/hooks/commit-msg`
  in a plain clone, shared by every worktree), where no `core.hooksPath` is
  set at any scope and nothing is at that path. That copy finds abcd through
  `abcd.binary` like the committed one and never runs or calls the committed
  copy. Where `core.hooksPath` is set (the empty value included: git then
  runs no hook from `.git/hooks`), or a `commit-msg` hook abcd did not write
  is already there, it leaves that hook alone and saves the same template as
  `hooks/abcd-commit-msg` in the common git directory instead, a name git
  never runs; one note says the check is not wired, why, and the line to add
  to the hook git runs, which calls that copy:

  ```bash
  h="$(git rev-parse --git-common-dir 2>/dev/null || true)/hooks/abcd-commit-msg"; if [ -x "$h" ]; then "$h" "$1" || exit 1; fi
  ```

  So the chained check is the template itself and fails open as it does: a
  missing copy, a missing binary or an abcd that cannot judge the message
  lets the commit through, and only abcd's own refusal blocks it. A hooks
  path whose `commit-msg` already runs the check draws no note. A rerun
  leaves a current copy as it is and refreshes one only when it is byte for
  byte a template an earlier abcd wrote; a marked copy the person edited is
  left as it is, and a note says so. A plain `install` never writes either
  copy.
- **The forge-text check.** The title, body and body file a posting `gh pr` or
  `gh issue` command (create, new, edit, comment) hands the forge are judged
  against the same outbound policy before the command runs, and a live
  agent-session URL or a tool attribution footer in them is refused
  (`forge-text-outbound`, in `commands/guard.md`). A pull request's body
  (`gh pr create`, `new` or `edit`) is also held to the disclosure the
  bundled `COMMITTING` rule asks of it: one `Assisted-by:` line in an accepted
  form, and no `Co-authored-by:` line (`forge-text-disclosure`). This half writes no hook and
  needs no `abcd.binary`: the guard is the abcd already running in the session,
  so there is no binary to find and none to be missing. The guard reads
  `outbound.forge` alone; remove both keys, or set them to `false`, to turn
  the switch off.

`--outbound-hook` and `--outbound-forge`, which each turned on one half, are
retired: either is refused at exit 2 with a message naming `--outbound`, and
nothing is written. A repository that recorded only one half under them is
reported as `outbound.half_on`, and the next `install` completes it under the
settings approval: it records the other key and, where only the forge-text half
was on, writes the hook, unless a `commit-msg` hook abcd did not write is
already at `.githooks/commit-msg`, which the gap and the result's notes then
name. Completing it never writes `abcd.binary` or the clone's own hook; only an
explicit `--outbound` does. Only a key that is absent is completed: a key the
repository set to `false` is its choice, left as it is, and reported as the
advisory `outbound.half_chosen`, which no install resolves.

For dogfooding abcd itself, `abcd ahoy install --dev` installs a track-latest
shim instead of the pinned owned copy: the `PATH` entry rebuilds abcd from
the source tip on every call and fails loudly on a broken build. Re-running
`abcd ahoy install` without `--dev` switches back to the pinned owned copy.

## `uninstall` — reversible marker-only removal

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy uninstall --json
```

**This writes.** It removes the BEGIN/END marker block and abcd's own `PATH`
entry — the owned copy (or a legacy pinned symlink), found wherever it sits on
`PATH`, along with its provenance record; a dangling link that record names is
removed with it even when no plugin root resolves any more — and leaves
`.abcd/` intact, so the
repo's record survives. The persistent download cache is left to the harness's
own uninstall to delete. Uninstall also takes out the `PATH` line `abcd ahoy
install` added to the person's shell settings and nothing else in that file,
and deletes a file setup created for the line once nothing else is in it.
Report
`marker.removed`, the `readme` receipt, the entry note and `shell_path`: whether
that line was taken out (`removed`) and its `note`, relayed as given. The `readme` receipt lists the parts it `removed` from
`README.md`, each whose text was still abcd's; the parts it `left`, each with
its `reason` (edited by hand, or a mark duplicated or unclosed) and its
`line`; whether it `deleted` a `README.md` abcd itself created once nothing
was left in it; and its `note`, the receipt in words ("links removed; licence
edited by hand, left"), which the text render prints as its `readme:` line. An
owner's `README.md` that holds no abcd part is never written. The
receipt's `symlink.target` is already rendered in tilde form, so relay it as
given rather than expanding it. When the harness's `statusLine` is abcd's, it
is handed back to the command recorded in `~/.abcd.noindex/statusline.json` before
abcd took the row — or removed, when none was recorded — and the receipt's
`status_line` says which, naming the copy of the file kept in
`~/.abcd.noindex/backups/` first; a status line that is not abcd's is left
alone, and `~/.abcd.noindex/statusline.json` itself stays, because it is the
user's configuration. Run `uninstall` before removing abcd: a status line left
pointing at a removed abcd is blank in every repository. It also removes each
tool copy abcd installed, by the record in `~/.abcd.noindex/tools.json`, while
it is still the bytes abcd wrote: report `tools`, one entry per recorded copy
with its `path` (tilde form) and `note` (removed, already gone, or changed since
and left untouched), and `tools_note` when the record could not be read. A copy
of the same tool installed any other way was never recorded and is never
touched. It never touches
`hooks.json`. An entry that was
installed with `--bin-dir` into a directory outside `PATH` cannot be found by a
`PATH` scan — pass the same `--bin-dir <dir>` to `uninstall` to remove it.

## `doctor` — the full read-only report

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy doctor --json
```

Runs the same detection pass plus a read-only audit sweep and reports **every**
gap, including user-scope state the bare render leaves out. Writes nothing.
Report the folder kind, the detection-gap count, and the audit-gap count, then
the per-gap detail from the JSON. This is the sub-verb to reach for when the bare
render says a repo is healthy and the user's experience says otherwise.

## `--remote` — the repo's GitHub settings against abcd's baseline

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy --remote --json
```

Audits the repository this checkout's own origin remote names against abcd's
settings baseline, and says what an apply would change. It writes nothing on
the remote and nothing committed; its one write is the CI limits' reading kept
in the gitignored local tier (below). The baseline follows GitHub's own hardening guidance
and the OpenSSF Scorecard checks:

- security: secret scanning, push protection, Dependabot alerts and Dependabot security updates on;
- repository: branches deleted after merge, the wiki and projects off;
- default branch: no deletion, no force-push, the checks every pull request's workflows report, and a code owner's review;
- release tags `v*`: no deletion, update or force-move;
- abcd's own branches, all in one folder `abcd/`: the spot-check's store
  `abcd/spotcheck`, the reservations `abcd/reserve/**` and the status branches
  `abcd/status/**`, each with no deletion and no forced push
  (`spotcheck_branch`, `reserve_branches`, `status_branches`), read from
  GitHub's effective rules for a branch of each, so a ruleset of any name that
  already blocks both counts;
- a CODEOWNERS file covering the publish surface that exists in the tree (`.github/`, `.githooks/`, `.abcd/` config, build files);
- Actions: actions pinned to a commit SHA, or an allow-list, and a read-only workflow token that cannot approve pull requests.

Each setting is one finding with its current value, its target and a state:

| State | Meaning |
|---|---|
| `ok` | At its target. |
| `differs` | The apply can set it. |
| `advisory` | Reported and never applied, with the reason: applying it could break a repository that works today, or it is not abcd's to change. |
| `owed` | The plan or the visibility does not offer it yet. It applies once the repository is public. |
| `kept` | The repository asked abcd to leave it alone. |
| `unknown` | abcd could not read it. It is never reported as off, and never applied. |

The audit also reports the real visibility beside the one `.abcd/config.json`
declares, and the owner's plan where the sign-in can see it. A visibility
mismatch is advisory: no command of abcd's changes a repository's visibility.

Only checks that every pull request reports are required. A workflow that runs
only when some paths change, one with a `branches-ignore` filter or a
`branches` filter that leaves the default branch out, one whose `types:` filter
leaves out a pull request's opening, its reopening or a push to it, one whose trigger holds a form
abcd does not read (a merge key, a key that is not plain or not one of GitHub's five
filters, or a filter that is not a list), and, under a merge queue,
one that does not run on the queue, are left out and named: a form abcd does
not read leaves a check out, never makes it required. A required check that no workflow is known to report is
named too, because a pull request waits on it until it reports. A repository
with no CI is given no required check. A matrix job abcd cannot tell every run
reports is left out and named as well, since a skipped matrix job never reports
the names its values give; if every pull request does report it, name it in
`github.required_checks`. A workflow file abcd cannot read whole (one that does
not parse, defines a key twice, is too large or refused as a link, past the limits
abcd reads a file within, more files than abcd reads, or jobs GitHub would refuse)
proposes no required check at all and reads as unknown, naming the file: a shorter
list would read as the answer. A workflow named like a file `abcd launch scaffold`
writes counts no check, and is named when it runs on a pull request, since it may be
the repository's own CI.

Each required check is pinned to the app that reports it, so a status set by
anyone else does not satisfy it. abcd reads the check runs and commit statuses
on the default branch's three newest commits and the three newest pull
requests' heads, and pins a check to the one app it saw report it, by the id
GitHub's answer names. A check two apps report, or a commit status reports,
stays required from any source, since pinning it would refuse a report the
repository relies on. So does a check no recent run reported. Each is named in
the audit's notes. A read that fails, or a page of runs or statuses cut short,
pins nothing. A check already required from any source that abcd would pin
differs: pinning it is a tightening, applied only on the yes. A check already
pinned to an app keeps its source, and if recent runs report it from another
app, the notes say so.

Requiring SHA pinning is offered only when every `uses:` in the workflows is
already pinned to a commit. Making the workflow token read-only is offered only
when the token is already read-only or every workflow declares its own
`permissions:`. Otherwise each is advisory and says what to change first. A
workflow file abcd could not read, and a local action (`uses: ./…`) whose own
steps it does not read, hold SHA pinning at advisory, named in the note. They
hold the workflow token at advisory only while its default is still write: a
default that is already read-only has nothing left to stop.

These three are read from this checkout's workflow files but apply to the
default branch, so abcd first compares the files with the default branch's on
GitHub, file by file (a checkout with CRLF line endings matches its LF
blob). Where any differ (a feature branch, or an uncommitted edit), the required checks, SHA pinning and the workflow token are advisory,
naming the files, and the apply sets none of them: a check only a feature
branch reports would hold every pull request into the default branch. Checks
the repository names in `github.required_checks` are its own and are not held.
The organization's Actions policy is read where the sign-in can read it, which
needs an org owner with the `admin:org` scope, and is never written. A missing
CODEOWNERS file is advisory, and abcd does not write it: whether a managed
repository keeps one is not yet decided.

A repository sets its own exceptions in `.abcd/config.json`, reviewed like the
rest of that file:

```json
{
  "github": {
    "keep": ["has_wiki"],
    "required_checks": ["build", "lint"],
    "app_id": 123456
  }
}
```

`keep` lists the settings abcd leaves exactly as they are, by the keys the audit
prints. `required_checks` replaces the checks taken from the workflows.
`app_id` declares the repository's own abcd GitHub App by its numeric id: the
one bypass of the reserve branches' ruleset, which the reservation sweep
deletes spent reservations with. With none declared, `reserve_branches` is
owed rather than applied without its bypass or without its deletion rule. A key
abcd does not know refuses the whole run and names the key, so a typo can never
quietly keep nothing. A repo that sets `scan.native_secret_scanning` to `false`
has its two secret-scanning toggles kept. The rest of the baseline is still
audited.

### The CI time limits

The same read measures the repository's test jobs against their time limits
(iss-2612060929398072). It reads the workflow `.abcd/config.json` names as
`status.scheduled_workflow`, and takes each job with a `timeout-minutes` above
ten minutes as a test job. A job that runs under the job clock's watchdog meets
the watchdog first, at its cap less the workflow's
`ABCD_CI_WATCHDOG_MARGIN_MINUTES`; any other job meets its cap. It asks the
forge for the passed runs of the last 28 days that the merge queue, the
schedule or a dispatch on the default branch started, and reads each job's
start and end. A failed or cancelled run, and a pull-request run, never count.

Each test job prints one `ci limit:` line: its first limit's setting, the runs
counted, the slowest and the margin left above it, and, from five runs on, the
trend a week and the date the trend reaches the setting. The warning holds when
that date falls within 14 days, or when the slowest run already stands above
nine tenths of the setting. Under a warning a `next:` line names the move:
speed work first (a shard, or a job of its own), then the raise the envelope
allows, or that only speed work remains.

The envelope is `.abcd/work/rulesets/ci-limits-envelope.json`, a file the person
sets beside the ruleset mirror. It names a ceiling for the merge queue's check
timeout, at most 120 minutes, ceilings for the job caps under it, and the margin
rule (`queue_over_job_minutes`, `room_minutes`). With no envelope the warning
still shows and no raise is proposed. A raise restores the room at the
horizon's end, is rounded up to five minutes, is cut at the ceiling, and is only
printed: nothing here applies it, and abcd never writes the envelope. With no
forge, no sign-in or no passed runs, one `ci limits:` line says so. `--json`
carries the reading under `ci_limits`. A `ci rule:` line prints the window,
horizon, fraction and queue ceiling in force and whether they come from the
defaults or the envelope, and a line says when the forge held more passed runs
than one reading pages through, so the oldest of the window went unread. A
matrix job's legs in one run count as one run, measured by the slowest leg. The
reading is kept in the local tier, readable by its owner alone, and the bare
board shows one `ci limits:` line from it while a warning holds.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy remote apply --json
```

**This writes, and it is the one `ahoy` verb that changes state outside this
machine.** It applies every `differs` finding and nothing else, in the order
GitHub requires: secret scanning before push protection, and Dependabot alerts
before security updates. Then come the repository's flags, abcd's own rulesets,
the Actions policy and the workflow token. The rulesets are
`abcd: default branch`, `abcd: code-owner review`, `abcd: release tags`,
`abcd: spotcheck branch`, `abcd: reserve branches` and `abcd: status branches`.
abcd finds them again by name among the repository's own rulesets, never one
inherited from the organization, and never edits a ruleset of another name. None
of them is created with a bypass actor but `abcd: reserve branches`, whose one
bypass is the declared App (`github.app_id`); an existing one is never given
a bypass it lacks. Updating one adds what the baseline asks
for to what it already holds and removes nothing: its other rules, parameters,
refs and bypass actors stay, so an update never loosens it. A ruleset abcd
cannot read whole (its bypass list, rules or conditions missing or malformed),
one whose target is not the one abcd's ruleset of that name has, and one that
excludes refs are not updated, and nothing of them changes. A repository with a
hundred rulesets or more is refused, because abcd reads one page of them.
Push protection waits for secret scanning, and Dependabot security updates for
Dependabot alerts: while the first is off and the apply will not turn it on
(it is kept, owed or unknown), the second is advisory, because GitHub refuses
it. A first setting that is on, kept or not, never holds the second. Rules from several rulesets add up on GitHub, so a ruleset the repository
already has keeps working beside abcd's.

After every step succeeds, the apply writes two mirrors. The desired state goes
into `.abcd/work/rulesets/repo-settings.json`, and each ruleset it applied goes
beside it as `abcd-<name>.json`. The mirror records the intent in the tree, so a
reviewer reads it there rather than in a web console. The settings mirror has two blocks, and a
third while anything is owed:

- `managed`: what abcd holds the repository to;
- `observed`: the merge settings it only records;
- `owed`: the settings the plan or the visibility does not offer yet, written
  only while there is one.

No file the apply writes names a person. A repository owned by a person is
recorded by its name alone, and a bypass actor by its type and id.

Never run it unasked. Four gates stand before any change leaves the machine, and
each refuses rather than guesses:

- the folder must be a repo abcd manages;
- the repository must be the one this checkout's own origin names (no other repository can be addressed, and a name that is not a plain GitHub name is refused before it reaches an API path);
- the repo's `github` block must read cleanly;
- the caller must CONFIRM the specific settings named.

The confirmation is the fourth gate, not a formality: an unanswered run
declines and changes nothing, so present the question and the repository it
names to the technical facilitator, under a `Tech` chip (while the facilitator
is on auto, with the line `Only you: ruleset, it changes this repository's
forge settings` in the question), before answering it. `--yes` says yes in
advance, and it is the technical facilitator's word to give — never pass it on
their behalf. That holds under `facilitator.mode` auto too: abcd cannot yet
tell which way a ruleset change goes, so the apply stays the person's in every
mode. Nothing on this page grants an agent any change to GitHub's settings.
Only a grant the person has made in a repository's rules, as origin's default
branch holds them, can do that, under auto and for changes that only tighten
them (dcn-2612251508296335). The guard's GitHub settings rule holds under a
grant too, and refuses some of those. A change to the committed `.abcd/config.json` is
judged by `abcd guard settings` instead. A run that changed nothing exits
NON-ZERO (`refused` exits 2, as a refused install does; `aborted` exits 1), so
a failed invocation is never mistaken for a write that landed. A run with
nothing to change exits clean.

The API host is pinned to github.com on every request. `gh` would otherwise take
it from `GH_HOST` or from whichever host the caller is authenticated to, which
would send this verb's authenticated write to a machine the origin URL never
named.

The call goes through the GitHub CLI (`gh`), so the write is made by the user's
own authenticated identity and abcd never holds a token. If `gh` is absent, the
verb explains it from the tool registry (what it is, that these verbs require
it, the checked download and what that install does) and offers to install
it, downloading it only on a yes typed at a terminal. `--yes` never answers
that offer, and neither does a piped answer, so through this page the offer is
declined: the verb refuses, and its notes carry the explanation and the
by-hand download (its URL, the sha256 to check, and where the program goes).
Relay them; the install is the user's to run, by hand or by running the verb at
a terminal. `ahoy --remote` never offers the install, since it writes nothing,
and names this verb as the one that does. It is idempotent — a repository already in the desired
state takes no write, and a re-run rewrites nothing in the tree — and it stops
at the first failed step rather than attempting one that cannot succeed, naming
what had already landed. Relay `status`, the resolved `repo`, every finding that
is not `ok`, every `change`, and every `note`: a note is a thing abcd
deliberately did not do, and the reason.

## `shared-folder` — the option that lets a stop cross accounts

For a person who runs abcd unattended on a second account of their computer. During
an install, offer it once, as one question under a `Setup` chip, with what bare
`abcd ahoy shared-folder` prints quoted in it: what the folder is for, that every
account on the machine reads it, and that it is meant for a machine no other person
shares. Declining is not running it, and every other part of abcd works without it;
a stop then reaches only runs in the person's own account, and `abcd ahoy` says so
on its `shared` line.

The choice is the person's own act, and the guard refuses it to an agent. Hand them
the line, to type in each account that takes part, naming the account they stop
from: `abcd ahoy shared-folder /Users/Shared --person <account>`.

The folder must be a real directory owned by root or the person, and one other
accounts can write must carry the sticky bit; each parent above it is held to the same
rule. The choice does not move while a stop stands in the folder: lift it first. `/Users/Shared` on macOS and `/var/tmp`
on Linux both qualify. In the person's own account the verb makes the directory
the stop lives in, named by their account's number. On Linux an age cleaner may remove
what has stood in a temporary tree for weeks, a stop included (`systemd-tmpfiles` ages
`/var/tmp` by default); a folder an administrator makes elsewhere avoids that. If setup says the directory for this
account's number already stands and is not its own, choose a folder of your own that others
cannot write, in each account, or have an administrator remove that entry.

## `--providers` and `connect` — the optional model provider

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy --providers --json
```

Explains the optional OpenAI-compatible provider adapter and writes nothing. An
aggregator (OpenRouter, for one) serves many vendors' models behind one address
and one key, and a local OpenAI-compatible server is reached the same way. abcd
would use one for decision models and cheap judgements pointed at it by name,
and only for the models a provider's list names: a model the person does not
list, a frontier model included, is never asked for, and the record shows what
answered; abcd bundles no vendor denylist. Everything works without one: with no provider configured, every
delegated step runs on the host. Relay `explanation`, each of
`providers` with its `key_state` (`set`, `not set`, `none`, or a refusal; never
the key), `key_home` (the home it resolves from) and, where it has spending
figures, those figures with the `limits_note`, `key_variable` and `prices` the
setup's own JSON gives (below), the `denylist` (the `oracle.denylist` entries the configuration writes, empty when none is), the `routes`, every line of `diagnostics`, and the
`key_homes` prose verbatim: it recommends the platform keychain in prose, and
the choice stays the person's, so never present one home as the marked option.
Relay `dispatch` too: a delegating verb whose agent's `oracle.roles` entry
points at a provider sends the step there itself and ingests the answer, and
every other step runs on the host. A provider whose block names a key takes
only the self-contained agents, the four cold-reading positions (ruling DR5 of
2026-09-29); every other agent pointed at one is refused before any call. One
request is admitted beside them: a build's connected review, which the person's
own `oracle.connected_review` gives to a Vertex block, and which sends the
change's files (`/abcd:implement` says when it is sent and what it takes). It can
take many minutes, so a session runs the step that sends it where its host's
command time limit does not end it. The
audit of one intent is sent to no provider, keyed or not, because its request
does not carry the delivered code; it runs on the host with `--route
intent-auditor=host-decides`.
`oracle.bundled_context_providers` in `~/.abcd.noindex/config.json` is the person's
override, naming providers that may take bundled-context requests; it is read
from the machine alone, and a repository declaring it is refused. It decides
whether a build's connected review may be sent: a Vertex provider it does not
list is sent none. Listing `codex` there is what lets a build send the Codex
reviewer a change. It admits no other file-reading agent yet.

The bare board names the same adapter as an optional gap
(`oracle_api.none_configured`) while none is configured, and a configuration the
adapter refuses as `oracle_api.config_refused`, naming the file and the key.
A route the configuration read skips (a repository's route to a provider that
holds a key, a repository's route that is not `<provider>/<model>` or whose
name is not a plain lower-case name, a repository's route to a model a provider
holding no key does not list, a repository's judgement route that turns a type
on, which only `~/.abcd.noindex/config.json` may set, a route to a provider this
machine has not configured, or a role outside the roster) is the optional gap `oracle_api.route_skipped`, its
`detail` one line per skipped route; relay each line. A skipped
repository route never displaces the machine's: where `~/.abcd.noindex/config.json`
routes the same name, that route applies.
Declining is not running `connect`, and it changes nothing.

### The guided path: `connect --guide`

When the person wants to connect a service from this session, guide them
rather than asking for every value. The guide works the values out one
question a turn, writes nothing, never asks for the key, and ends by printing
the one command for the person to paste into a terminal on this machine. It
never runs that command, and no flag makes it: `--guide` with `--home`,
`--model`, `--key`, `--env`, `--file` or `--field` is refused.

Start it, with the provider's name and the address when the person has given
them (both are optional; the guide asks for the address and names the provider
after the host):

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy connect [<provider>] --guide [--base-url <url>] --json
```

Each run prints one turn. A turn carries `ask`, the question, and `tool`,
the same question as your question tool's input: ask it through your question
tool exactly as `tool` gives it, one question a turn, never reworded, never
with a preview and never with an option marked. A question with a typed part
(`ask.questions[0].typed`) takes the person's own text in the tool's row for
typing; where it lists too few options for the tool, `tool` carries one more,
"Type my own answer", which only points at that row. Then pass the answer
back, the turn's `resume` member unchanged on stdin and the answer as the tool
returned it (an option's label, or the text typed). The `resume` member goes
in a quoted heredoc, never as an argument: it carries the models the service
listed, up to 32 KiB of their names, and the count of any it does not carry.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy connect --guide --resume - --answer '<answer>' --json <<'RESUME'
<resume JSON>
RESUME
```

Do no other bookkeeping: the guide replays every answer from the first
question each turn, refuses (exit 2, naming the question) an answer a
question does not take or a `resume` that was edited, and asks a typed
question again, saying why, when the text cannot be used.

The questions, in order: the address, when none was given; whether to look
up the models the service lists, showing the scheme and host first (only a yes
sends one request, carrying no key, following no redirect, and giving up after
ten seconds); the model, offering the models the person's other connections
already use that the service lists, at most three, and narrowing the list as
they type part of a name, with no second request (when the service lists more
models than the guide carries and a part matches none carried, it asks for the
model's full name); where the service publishes
no list, or the person declines the look-up, a typed model name and the reason;
whether the service takes a key; where the key lives, offering the three
homes and never a key the person saved in the system keychain by hand; and,
for an environment variable, its name, offering at most three variables whose
names end in `_API_KEY`, never their values. A service that lists its models
only for a key skips the model question and the key question: the command
then has no `--model`,
`done.picks_in_terminal` is true, and the person picks in the terminal once
the command has the key.

A turn carrying `stopped` is the person's decide later: relay it verbatim,
and keep `resume` to pick up there. A turn carrying `done` is the end: relay
`done.command` on a line of its own and every line of `done.writes` verbatim,
the paths the command writes, then tell the person to paste the command into a
terminal on this machine, where it asks for the key on hidden input when the
home stores one. **Never ask for the key, never pass it, and never run the
command for the person.**

### By hand

The setup is `abcd ahoy connect <provider> --base-url <url> --model <model>
[--model <model>…] --home <home> [--key <name>] [--stream-usage=false]`, or, for
Gemini on Vertex AI, `--api vertex --project <project>` in place of `--base-url`
(below). **This writes, under
`~/.abcd.noindex/` and, for the keychain home, into the platform keychain.** Ask the
technical facilitator which home through your question tool, under a `Tech`
chip (while the facilitator is on auto, with the line `Only you: secret, it chooses where your key is kept` in the question), after relaying `key_homes`, and offer the three without
marking one: `external` takes `--env <VARIABLE>` or
`--file ~/<file>.json --field <dotted.field>` (abcd keeps only where the key
is); `abcd` and `keychain` take the key piped in on stdin from a file or a
variable, or, when the person runs the command in a terminal, pasted on hidden
input. A `--env` that is not a variable's name (letters, digits and `_`, no
leading digit, at most 128), or a `--file` that is not a plain path written from
`~/`, an empty one among them, ends the call before anything is asked, sent or
written, with exit code 2. The setup's key step is titled "Paste the key for <provider>" with the
grey hint "Paste the key, then Enter. It is never shown."; with `--json` at a
terminal, which runs no setup screens, abcd prints one line on stderr instead,
"Paste the key for <provider>, then Enter. It is never shown.". Either way it
reads the key with echo off. White space a
paste or a pipe carries at either end of the key is trimmed, and one grey line
says so; white space inside the key is still refused. An empty paste is
refused as an empty pipe is. At a terminal, with the keychain chosen and an
item already saved there under the credential's name (a setup whose
configuration was removed by hand leaves one), the key step is a choice:
"Use the key saved as <name> (sent to <host>)", naming the host the key will
go to, or "Paste a new key", which the list opens on. A host too long for the
window is drawn whole, broken across rows, never cut short of its end, and so
is a long address in the tree above. The saved key is used
only when the person picks it. A credential another configured provider's
block reads is never offered. Off a terminal, and with `--json`, a saved key
is never reused: the key comes on stdin. A new key that would replace the
saved one asks "Replace the key saved as <name>? (y/N)" before anything is
sent, and so does a saved key the service refuses (HTTP 401 or 403). Only a
yes at the person's own terminal lets the verified new key replace the item;
a no ends the run, naming `abcd ahoy credential <name>`, which says where
the key lives and how to change it. It verifies the provider with a call to the first model listed,
asked once more on the usage refusal below, and only when the verification succeeds keeps the key in that home and writes the
provider block (the base URL, the key's name and the models, the allowlist)
into `~/.abcd.noindex/config.json`. Nothing goes into the repository or the harness's
settings, and a failed verification writes nothing. The verification call
asks the server for usage in the stream (`stream_options.include_usage`);
a server that refuses that request with HTTP 400 or 422 is asked once more
without it, and when that succeeds the block is written with
`stream_usage: false` (its calls then go without the field) and the result
says so in `stream_usage_note`: relay that line. `--stream-usage=false`
writes that setting outright, for a server known to refuse the field, and
the verification is then asked once, as given. The block it writes pins no
model and reads nothing back: a pin to one OpenRouter provider (`pins`,
iss-2610161734413178) and `read_generation: true` (OpenRouter's record of
what served each call, one extra request per call, made only because the
person turned it on) are added to the block by hand afterwards, on an
OpenRouter block alone, as the configuration chapter of the brief describes,
and a configured provider's verification sends the first listed model's pin
when it has one. Nor does it mark a model for scoring by log-probability:
`logprob_models` (a list of models from the block's own `models`, none by
default) is added by hand too, on any block, and a judgement routed to a
model it names is asked as the decision adapter's second candidate, which
reads each option's one-token answer by its log-probability. A model the
block does not list, or one named twice, is refused when the configuration
is read. A block on this machine takes a local pin there instead
(the runtime, its version, the weights' digest, quantisation, context length
and KV-cache type, and on llama.cpp the GGUF file's name, since llama-server
reports no digest, iss-2610161734428291), which probes the server before the
route is used. No runtime reports the KV-cache type, so the refusal of a q4
cache on llama-server rests on the pin's declaration, and the record lists
the served cache type as not verified. The verification never reads the generation record back,
even when the block says `read_generation: true`: that would be one more
request for an answer the verification discards. A role
routed through opencode is refused while the person's environment sets
`OPENCODE_CONFIG`, `OPENCODE_CONFIG_DIR`, `OPENCODE_CONFIG_CONTENT`,
`OPENCODE_PERMISSION`, `OPENCODE_TEST_HOME`,
`OPENCODE_TEST_MANAGED_CONFIG_DIR`, `OPENCODE_MODELS_PATH`,
`OPENCODE_MODELS_URL`, `OPENCODE_AUTH_CONTENT`, `OPENCODE_DB`,
`OPENCODE_TUI_CONFIG`, `OPENCODE_PLUGIN_META_FILE`, `ANTHROPIC_BASE_URL`,
`OPENAI_BASE_URL`, `NEON_AI_GATEWAY_BASE_URL` or
`OPENCODE_REPO_CLONE_GITHUB_BASE_URL`, pinned or not: opencode is started with
none of yours set, so a role runs under the configuration in your home and one
abcd writes for the run, which gives it access to the folders its own brief and
receipt sit in and is deleted after it. Where your own opencode rules deny one
of those folders, or still do not allow it once that access is written, the run
is refused before it starts.
`HOME` and the `XDG_*` variables pass through as your environment holds them;
the guard refuses a line that sets `XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
`XDG_STATE_HOME` or `XDG_CACHE_HOME` for an abcd command that starts a runner
(`abcd-runner-xdg-home-*`) or for opencode itself
(`agent-launch-opencode-xdg-env`), so set them in your own profile.
Unset it for abcd's runs and keep what it
carries in opencode's own configuration in your home; a gateway named by
`ANTHROPIC_BASE_URL`, `OPENAI_BASE_URL` or `NEON_AI_GATEWAY_BASE_URL` moves there as
`provider.<id>.options.baseURL`. `~/.opencode/opencode.json` is not refused, so a
routing entry for that model there can override the pin, which is one reason
the pin is recorded as not verified on that path, and so are a local pin's
weights, quantisation, runtime version and context, though the probe checked
them. The claude runner holds no pin, so a role routed through it to a pinned
model is refused before it starts: route the role through opencode, or remove
the pin. A `~/.abcd.noindex` that is a
symlink (into a dotfiles checkout, say) is refused with nothing written, in
any home, naming the link: the key would otherwise land wherever it points.
A `--file` pointer is refused, naming the link, when any directory between the
home and the tool's file is a symlink, wherever it leads (a `~/.config` linked
elsewhere, say); `--env` stays open.
`--home none` sets up a server that takes no key.

`--api vertex` sets up Gemini on Vertex AI, reached with a Vertex API key:
`abcd ahoy connect <provider> --api vertex --project <project> [--location
<location>] --model <model> --home <home>`. The address is derived from the
project and the location, `global` unless named: Vertex's global address for
`global`, and the location's regional address otherwise. The project id is 6
to 30 lower case letters, digits and `-`, a letter first and no `-` last; a multi-region
location (`us`, `eu`) is refused: set it up with `--api vertex --base-url
https://aiplatform.<us|eu>.rep.googleapis.com/v1/projects/<p>/locations/<loc>`
in place of `--project` and `--location`, which keeps the verification call. A
gateway in front of Vertex is given with `--base-url` in place of `--project`
and `--location`, never beside them, and must be of a Vertex address's shape.
Vertex's express mode documents no model list for an API key: its reference
(https://docs.cloud.google.com/vertex-ai/generative-ai/docs/start/express-mode/vertex-ai-express-mode-api-reference)
names `generateContent`, `streamGenerateContent` and `countTokens` and nothing
that lists models. So at a terminal the model is typed, under one grey line
that says the service lists no models for a key, and off a terminal `--model`
is required and refused before the key is asked; `--home none`,
`--stream-usage` and `--guide` are refused. The key is read and kept exactly
as above; the one verification call asks the first model for sixteen tokens,
and the block is written with `"api": "vertex"` only when it succeeds. Relay
the `api` and the derived `base_url` beside the rest of the result. The
verification proves only that the address and the key answered; whether a key
works for every model and location the person means to use is theirs to
check. The `--providers` board shows such a block with `(api vertex)` after its
name; an OpenAI-compatible block carries no mark.

Run in a terminal (stdin, stdout and stderr all terminals), the command asks
only for what its flags leave out, in this order: the kind of service, its
name, the project and location (Vertex) or the address (OpenAI-compatible),
where the key lives, the key, the model, and what the provider is used for.
Every screen draws the answers so far as a grey tree above the question, a
value a flag gave with the flag beside it, and the step being asked in blue. A
choice is the arrow-key list (↑↓ to move, ENTER to choose, typing to narrow,
and a row to type another value), a text a typed line, the key hidden. ESC
goes back to the step asked before, the later answers kept; at the first step
asked it cancels, and nothing is written. Ctrl-C at any step exits 130. ESC
alone at the key paste goes back too. Escape sequences and control keys at the paste (an arrow key, the
markers a terminal's bracketed-paste mode puts round a paste) are dropped, and
Ctrl-U clears what was pasted. Going back past a verification that stored the
key (ESC at the uses step, then further) takes back the provider block; a
cancel or an interrupt after that says the key stays stored under its name and
names `abcd ahoy credential <name>`, which says where it lives and how to
change it. An answer changed after going back clears the answers that rested on
it: a new kind of service asks again for its address or its project and
location, where the key lives, the variable, the key and the model; a new
key home asks again for the variable and the key; a new name asks again for
the key; a new address, project or location asks again for the key and
for the model. Keys typed ahead are dropped as
each question appears, and ENTER is ignored for its first 300 ms (at a
question of a few answers with none to type, every key but ESC and Ctrl-C is),
so a burst of ENTERs answers one question, not several; a note says when a key
was not used.

With no `--model`, the command lists the service's models with the key it
holds (the pasted key, the value the `external` pointer names, or none for
`--home none`) under a spinner. The list is one request to the service's model
list, which follows no redirect and gives up after ten seconds. Only the names
abcd accepts as model identifiers are offered, and of those only the ones that
produce text where the list says (`architecture.output_modalities`). The list
opens on the five newest, by the list's `created` date where it gives one,
else by the version numbers in the names, else in the service's order, with a
last row, "All models (N)…", that opens the whole list. The model picked is
verified with one real completion before anything is written; a list is never
taken as the verification. A list that cannot be read, a list with no usable
name, decide later, and a completion that fails each write nothing and say
which; Ctrl-C at the list exits 130 with nothing written. Off a terminal, a run
with no `--model` is refused, naming both ways on: `--model`, or running the
command in a terminal to pick there.

At a terminal, a verification the service refuses for its model (HTTP 404)
says the model is not available there and asks for another, the key and every
other answer kept, the other `--model` names among them; one refused for its key
(HTTP 401 or 403, or Vertex's 400 `API_KEY_INVALID`), at the model list or at
the verification, asks for the key again, the rest kept, every model named
included. Each such line has the service's own reason, if it
gave one, in grey beneath it. Off a terminal either refusal ends the run,
naming the model and the address asked, and nothing is written.

A setup does not write providers, routes or limits that the read of the
provider configuration would refuse. Before the key is asked for, and again
before any call, abcd reads `~/.abcd.noindex/config.json` as it would stand,
both on its own and with the repository's settings, and where either read
refuses it the setup ends with exit 2 and nothing written. The usual case is a
route left in that file after its provider's block was taken out, naming a model
the new block would not list. The refusal names each such route by its key and
its model, in the text and in the `--json` error alike, and no route is changed
or removed: a route is the person's own. The ways on it offers are to take those
routes out of the file by hand and connect again, or, where the new block can
list those models, to name them too (`--model` once for each, after the one to
verify). A route added to the file while the call was out is refused the same
way at the write, and the refusal says whether the key was stored. A file
already in that state is refused by every command that reads the providers,
`--use` among them, which asks nothing first. That refusal names every such
route and the hand edits that clear it: point each at a listed model or remove
it, or, where the block can list them, add the models to
`oracle.api.<provider>.models`. Relay it; never edit that file yourself. The
`runner` settings of the same file are read separately, and a setup does not
check them.

A home that can keep nothing is refused at the same point, with no key read and
nothing sent: no home, a home inside a git working tree that is not
the person's own, a `~/.abcd.noindex` that is a symlink, cannot be written or can
be written by others, a lock file there that this account cannot open, and the
refusals of the chosen key home below (`credential`). Those among them that turn
on the key's value come before the verification call; where the model is picked
from a list, that list has been asked for with the key by then.

After the verification, the command asks "What should <provider> do?", a list
where SPACE ticks a use and ENTER is done (nothing ticked is nothing yet):
cold readings (`oracle.roles.cold-reading-*`), release notes
(`oracle.roles.release-changelog-composer`) and the drain's checks
(`oracle.judgements.eligibility-residual`). Each use ticked sets its routes in
`~/.abcd.noindex/config.json` to `<provider>/<model>`; a use left unticked
loses the routes that pointed at this provider. A provider that holds a key is
offered only the uses its routes can take: a keyed route takes only
self-contained agents, so release notes are offered to a provider set up with
`--home none` alone. No provider is offered intent audits, because an audit's
request does not carry the delivered code; an `oracle.roles.intent-auditor`
route to this provider is removed here like any other use left unticked. That
route also serves the consistency pass (`intent consistency`): it is set by
hand, and goes when uses are chosen for this provider. The end screen says the
provider is ready, which model answered and how fast, each route it removed,
one line per use, and the `--use` command that changes them; ESC there goes back to the uses, the ticks
kept, and the file always matches the screen the run ends on. ESC at the uses
step takes back the block this run wrote and the routes its uses step wrote,
leaving every other route, and returns to the model, or to the
step asked before it, with the ticks kept for when the uses are asked again.
`--use <list>` (`readings`, `notes`, `drain`, comma-separated;
`none` clears them) answers the step without asking, and on a provider already
configured changes only its uses: no key is asked and no call is made. Which
work goes to a provider is the person's own choice, so `--use` is refused off
a terminal, with exit 2 and nothing written. **Never run `--use`
yourself**; give the person the command to run in their own
terminal. A use a provider holding a key cannot take is refused before the key
is read or any call made.

For a metered account (one that holds a key, or a Vertex block) the command
also asks "What may <provider> spend in a week?": a typed amount in US dollars,
a row for no weekly limit, and, on a block that has one, a row that keeps the
figure it has. Going back to the provider's name or kind and giving
another asks the week again. The answer is kept only in the person's own
`~/.abcd.noindex/config.json`, as `spending.<provider>.weekly_limit_usd`, and
never in a file of any repository; a repository's configuration that carries a
`spending` block is refused, naming the person's own file. Beside the week's
figure stand `daily_limit_usd`, `monthly_limit_usd` and `run_limit_usd`, the
last being the most one run may spend. The day, the week (from Monday) and the
month each turn at 00:00 UTC.

A weekly figure that stands inside the provider's own block
(`oracle.api.<provider>.weekly_limit_usd`) is read too. The lower of the two
applies, and every write of the weekly limit takes that one out in the same
write; keeping the figure writes nothing. A figure that is no positive amount in
US dollars, at most 100000, is named with the reason (`unusable_limits` in the
JSON) and stands for no figure, and the providers still load. Where the week's
figure is one of these, the question opens on "Leave it as it is", which writes
nothing, and offers no figure in its place: the person chooses the other row or
types an amount.

A member of a provider's entry that abcd does not know, and an entry that is no
object, leave none of its figures usable. No command puts either right, so every
flag that sets a figure, and the question, is refused with exit 2 and nothing
written, naming what the person takes out of `~/.abcd.noindex/config.json` by
hand.

There is no default limit, for a Vertex account or any other: the row for no
figure is "No weekly limit", which sets no figure
(choosing it over a weekly figure already kept removes that figure and writes the
file), and the screens say that no weekly limit is set: of a Vertex account with a
key, that a build's connected review is not sent and no other call is held to a
limit yet, and of any other, that calls are not held to a limit yet. A server
that takes no key spends nothing and takes no limit: a figure given with
`--home none` is refused, and `default`, which is no figure, is not.

**One call is held to a limit: a build's connected review** (`/abcd:implement`),
which goes to a Vertex account with a key. Beside each day, week and month figure
of such an account the screens say that it holds a build's connected review and
no other call yet; beside any other account's, that it is kept and not yet
enforced. The figure counts those reviews alone, in this account's own ledger, so
two accounts, or two computers, on one key can each spend up to it. Beside the figure for one run they say that it is read and no call is
held by it yet. A Vertex
account's screens have the line for one run whether or not a figure is set, and
also give, for each of the account's models, whether it is a fixed version or a
preview, the day its own price was read (the oldest day one of its entry's pages
was read) and the last day abcd has a price for it. Where the key is kept in an
environment variable the screens name the variable, never its value. A figure is
shown with every decimal it has, and two at least. The JSON says the same:
`weekly_limit` (`usd`, absent where no weekly limit is set, and `setting`),
`daily_limit_usd`, `monthly_limit_usd` and `run_limit_usd` where set,
`limits_note`, `key_variable`, and `prices` (`models`, each with its `model`,
`preview`, `read` and `last_day`, or `no_price` with the reason). A run that
only changes limits gives `provider` and `weekly_limit_usd` (null where none is
set) in place of `weekly_limit`, and `wrote`, the files it changed, empty
where nothing did.

`abcd ahoy connect <provider>` with nothing else, run at a terminal on a block
already connected that can spend money (one that holds a key, or a Vertex block),
asks the week's question again, offering the figure it has, and changes only the
limit: no key is asked and no call is made. On a block that takes no key it is
refused as already configured. `--daily-limit`,
`--weekly-limit`, `--monthly-limit` and `--run-limit` each set a figure without
asking, on a new block or one already configured. Each takes an amount in US
dollars, or `default` to take the figure out, which leaves that limit unset.

Limits can stand under a name no provider has, after a block is renamed or
removed by hand. `abcd ahoy connect <name> --limits-to <provider>` moves them to
a configured provider that has none of its own, and is refused onto one that has;
`abcd ahoy connect <name> --clear-limits` takes them out. Each takes that name
and no other flag, and starts no setup. The JSON of both has `entry` and `wrote`;
a move's also has `moved_to` and, for the provider moved to, everything a run that
only changes limits gives.

A new provider set up under such a name does not take the limits over unseen. At
a terminal, `--json` included, the figures are shown, with what each limit flag
given then changes, the environment variable the setup takes the key from, and,
for each model already named on a Vertex account, the lines on its price given
above; the person is then asked whether the figures hold for it, before the key is
read or any call made; a no ends the setup. Off a terminal the setup is refused.
Both are exit 2 with nothing written,
naming the entry and the two flags above.

What a provider may spend is the person's own choice, so every one of these flags
is refused off a terminal with exit 2 and nothing written, like `--use`. **Never
run one yourself**; give the person the command.

What reads the limits is `internal/core/spendlimit`. Its ledger is a folder of
owner-only files under `~/.abcd.noindex/spend/`, one for each key, named by a
digest and never by the key, so two providers that hold one key share a file.
That holds for a Vertex provider at one of Google's own addresses; every other
provider has a file under its own name, and nothing made from its key is written.
The ledger is built to hold the most a call can cost against the day, the week and the month
before the call starts, and to put its priced cost in that place when it ends.
One call reserves on it, a build's connected review, so that call is refused at a
figure; nothing else calls it yet, so no other call is held. The guard refuses an edit of the ledger by a shell line or a file tool
(`spend-store-write`), and a ledger file with another hard link is refused when
read, its remedy the person's.

The prices come from a rate table built into abcd
(`internal/core/spendlimit/rates.json`), copied from the provider's own public
pages with the day each was read. A fixed version's entry prices for 90 days
after its reading and a preview's for 30. A model with no entry, or one past its
last day, has no price.

The key is read from stdin, or taken from the keychain when the person picks
the saved key at their terminal, and nowhere else: piped, or at a terminal on
hidden input, never echoed. Ctrl-C during the paste exits 130, the terminal restored
and nothing written. **Never ask the person for the key and never pass it
yourself**: it would enter this conversation. Give them the command to run in
their own terminal, where they paste the key on hidden input or pipe it in from
a file or a variable they hold, and relay the result — `verified` (the provider, the model asked for, the model
it reported and the credential's name), `answered_ms`, `stream_usage` and `stream_usage_note` when present, each `wrote` path,
`uses_set` when a use was written, and `dispatch`. A
route the configuration read skips is named on stderr, in the text and the JSON
form alike, and the setup stands: relay that line too.

## `credential` — the credential store's walkthrough

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy credential --json
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy credential <name> --json
```

Every external credential abcd holds lives in one store, in the home the person
chooses once per credential. Bare, the sub-verb lists each credential an
adapter reads (`hosting.cloudflare` for the site setup, each configured
provider's key) with its `state` (`set`, `not set`, or a refusal) and `home`;
never a value. A route the configuration read skips (any of the kinds the
`--providers` section above lists under `oracle_api.route_skipped`) is named on
stderr and the listing goes on: relay
that line too, as with a name that is a provider's credential, whose read of
the configuration names it the same way. With a name it explains that credential and writes nothing:
relay `unlocks`, `without_it`, then `homes_prose` verbatim (it recommends the
platform keychain in the prose; never present one home as the marked option),
then the `homes` and the `setup` command for each.

The walkthrough is `abcd ahoy credential <name> --home <home>`, with the same
three homes as `connect`: `external` with `--env`, or `--file` and `--field`;
`abcd` and `keychain` with the value piped in on stdin. **This writes the
chosen home only after the reading adapter's own verification call succeeds**
(the provider's one short exchange, the hosting provider's account read). Ask the
technical facilitator for the home through your question tool, under a `Tech`
chip (while the facilitator is on auto, with the line `Only you: secret, it chooses where your key is kept` in the question); never ask for the value, and never pass it yourself: give
the person the command to run in their own shell and relay `name`, `home`,
`verified` and each `wrote` entry. A name another home already holds, or a
different value for a name already kept, is refused: abcd never replaces a
stored secret. Every home is refused, and nothing written, when
`~/.abcd.noindex` is a symlink; the abcd home alone is refused when
`~/.abcd.noindex` lies inside a git working tree (the keychain and an external
home stay open there), and a platform with no keychain tool refuses the
keychain home and names the other two. Each of these, a value too long for the
macOS keychain, and a keychain item already holding another value are refused
before the verification call, so no call is made for a credential that cannot
be stored. What the home alone decides (a symlink, a folder or lock that cannot
be written or that others can write, no keychain tool, the name held in another
home) is refused before the value is read from stdin.

## `worktree` — a checkout of its own in the worktree store

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree add <name> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree list --json
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree list --all --json
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree prune --dry-run --json
```

**The host-run step.** When you need an isolated checkout, for a lane, a
subagent or a peer session, run `abcd ahoy worktree add <name>` and work in the
path it prints. Do not use the place your host would put a worktree by default,
and do not make one beside the checkout or inside it. The store is
`~/.abcd.noindex/worktrees/<root-sha>/<name>/`, keyed on the full object name of
the repository's root commit, and this verb is how a worktree gets there.
`add` and `prune` write; say so before you run them. `list` writes nothing.

`add` makes the worktree in this repository's lane of the store. The name is
one plain path segment of letters, digits, `.`, `_` and `-`, not led by `-` or
`.`, with no `..`, and not `embargo`, which abcd's embargo store holds in the
same lane. Without `--branch` it makes a new branch named `<name>`, cut from the
default branch; when a branch of that name already exists it refuses and names
`--branch <name>` as the way to check that branch out. `--branch <branch>`
checks out an existing local branch and makes no new one. A branch named
`abcd`, `abcd/reserve` or `abcd/status`, in any case, is refused: it cannot
stand beside the `abcd/` folder abcd keeps its own branches in on the shared
remote, and the committed pre-push hook refuses a push that writes one. git checks the tree
out as it does for the person, so the repository's content filters and checkout
hook run, and a checkout still running after 60 minutes is stopped. The new
directory is made private to the account (`0700`) and gets its local tier,
`.abcd/.work.local/`. Text output is the path alone, with the home shown as
`~`; `--json` gives `name`, `branch` and `path`. A refusal made before git runs
writes nothing: a name that is not a plain segment, a path already occupied, a
repository with no commits, or a store level that is a symbolic link, belongs to
another account or that others can write. If git made the worktree and the
checkout hook then failed, the refusal says the worktree stands. Once the
worktree stands, `add` records its branch, made or checked out, in the away
mode's list of the branches this session created, with the host session its
environment names, so the stop check counts that branch's unfinished work as
this session's. A record it cannot write leaves one line on stderr and the
worktree stands. It exits 0 on success and 2 on a refusal or fault.

`list`, and bare `abcd ahoy worktree`, show one row for each worktree git reports
for the repository, the main checkout excepted, and one for each directory in the
lane git does not list. A row gives the name, the branch (`detached` for a
detached HEAD), `clean` or `dirty`, `merged` or `unmerged` with how a merged
branch was judged (`forge`, `ancestry` or `content`), where it sits (`store` for
the lane, `outside` for anywhere else, `sibling` for the embargo store), and
the path. A store path is shown under `~` so you can `cd` into it; an outside
path is shown under `~` when it is in the home and by its last name otherwise.
Clean means `git status` reports nothing, untracked files included, so the
ignored local tier never makes a tree dirty. A row that fails the proof of
belonging below shows its reason in place of the clean and merged columns:
"checkout not found; run `git worktree repair` from the checkout", "directory
gone; git still lists it", "not a worktree of this repository", or that its
common directory is another checkout's. A worktree a fenced launch holds says
"in a fenced launch; its state is unknown until the launch ends": the agent in
it can write the git directory its `.git` file names, so abcd starts no git
there, takes the branch from the checkout's own list of worktrees, and `prune`
keeps it. One whose `.git` file cannot be read is kept the same way and says
so. Do not run git in either yourself. A directory in the store whose name
abbreviates this repository's root commit is "not a lane": its row names the
full-key lane and says its worktrees are retired by hand with
`git worktree remove`. git's lock and prune reasons follow the row. `--json`
gives `lane` and the rows under `worktrees`.

`list --all` walks every directory under `~/.abcd.noindex/worktrees/` and runs
from any folder. Each lane is shown under its repository's name where its root
commit is registered in `~/.abcd.noindex/history/index.json`, and under its
root commit where it is not (`label` then repeats `key`). The registry is read
from the same home as the lanes, so inside a walled stage both are the
person's. An absent registry leaves every lane under its root commit; one that
is there but cannot be read, or is refused, does the same and adds one `note:`
line (`forge_note` in the JSON form) saying so, without naming a path. Neither
stops the listing. A lane's worktrees are judged from the checkout each one's
own `.git` file names, never from the path the registry recorded. A lane whose
every worktree names a checkout that is gone shows as "checkout not found".
`--json` gives `store` and `lanes`, each lane with `key`, `label`, `path`,
`reason` and `worktrees`.

**The forge read.** `list` and `prune` each go to the forge through the person's
own `gh`, with two read-only `gh pr list` calls a run: one for pull requests in
every state, one for the open ones. `list --all` does the same for each
checkout that the worktrees of its lanes name. Both verbs include those reads by
design. `list` and `prune` spend at most ten minutes judging which branches are
merged; a worktree they do not get to is marked not judged, and kept. The ten
minutes do not cut off the read of a worktree's status, which has no limit of
its own, so in a large repository a run can take longer.

A branch is merged on any one of four grounds. Its pull request merged into the
default branch with the local tip as its head commit. Or its tip is an ancestor
of the default branch, and it holds a commit of its own. Or each of its commits
has landed there as a commit of its own (a rebase merge), which a branch with a
merge commit cannot show. Or its whole change has landed as one commit there (a
squash merge).

The last two are judged by content. A patch id only picks the commit to try.
abcd replays the change on that commit's parent and counts it as landed only
when the result is exactly that commit's tree, so white space counts, and so
does the place in a file where an edit was made. For a squash, that commit meets
one more test. From each earlier state in turn it must already hold the net
change from that state to the tip, the states being the branch's own commits the
default branch lacks and the default branch's commits it began at or merged. So a
branch that added something and later took it out stays, where the default
branch took only the addition. Where taking a change back leaves that commit as
it is, what was taken back need not be on the default branch at all, and can go
with the branch: work the branch added and itself took back again, and work it
merged from another branch and did not keep (a merge that kept only its own
side). Where it touches lines the default branch has since changed in its own
way, the replay conflicts and the branch is kept, although everything it ends
with has landed. The replay ignores
the repository's merge drivers, so a change that needed one to land is kept. It
takes git 2.40 or later; an older git calls nothing merged by content, and the
forge's record and ancestry work as before. Content also needs the whole history
and one best common ancestor: in a shallow repository, or where the two branches
have several, it shows nothing and the branch is kept.

Each of these reads history as git stores it, with
no replace ref, graft file or commit-graph in force. A branch that was cut and
never committed to is not merged, so a worktree just added is never reclaimed.
When no forge answers (no `gh`, no login, no GitHub remote, or no answer in
time) the verbs judge from git alone and say so once, on a `note:` line or in
`forge_note`.

`prune` reclaims the lane's merged, clean worktrees and gives each worktree one
row: `reclaimed`, `quiet`, or `kept` with its reason. It removes only a worktree
that passes the store's proof of belonging: git lists it from this checkout, its
real path is directly inside this repository's lane, and its own common
directory is this checkout's. It keeps, and says why, a worktree outside the
store (never touched), one that fails the proof, one git has locked, the one
prune runs from, one a build loop run that has not finished holds, one another
account owns, a dirty one, an unmerged one, one whose notes could not be
archived, and one holding work no status lists.

`prune` checks for two kinds of work no status lists. A file marked
skip-worktree or assume-unchanged is one git is told not to look at: its edits show in no status,
so a worktree reads clean with them and `git worktree remove` deletes them. A
submodule's own uncommitted files are not read either, and a linked worktree
keeps each submodule's repository in its own git directory, so a commit held
only there goes with the worktree; git refuses to remove such a worktree unless
it is forced. Immediately before each removal, and in the dry run for each
worktree it would reclaim, `prune` reads that worktree (one git call; none for a
worktree it only lists) and keeps it, the row's `kept_for_unseen_work` saying
in a few words what was found, when a flagged file stands on disk, when a
submodule is checked out in it, when its git directory still holds a `modules`
folder (a submodule that was checked out there and no longer is), or when this
cannot be read in full within two minutes. A file a sparse checkout leaves off
the disk holds no edit, and a submodule never checked out holds nothing; neither
keeps a worktree. A fenced launch that takes the worktree before this read keeps
it too, the reason and `kept_for_unseen_work` then saying what a listing says of
such a worktree.

It does not check for a change that the repository's own clean filter takes away.
git can read such a file as unchanged while the change is still in it, and
`git worktree remove` then deletes it, with or without abcd.

For flagged files the reason names the first five, quoted, and counts the rest;
`git ls-files -v` in the worktree marks all of them, `S` for skip-worktree and a
lower-case letter for assume-unchanged. Clear each flag with its own command
(`git update-index --no-skip-worktree -- '<file>'`, `git update-index
--no-assume-unchanged -- '<file>'`). Then, from every file `git status` shows,
copy what is worth keeping to a place outside the worktree. Once all those
copies are made, put each file back with `git --literal-pathspecs restore --
'<file>'`: without that option git reads a name such as `[a].ts` as a pattern
and restores `a.ts` too. Do not commit one only to get past this: it may be
flagged so that it is never committed, and a new commit leaves the branch
unmerged.

A repository with `core.ignoreStat` set has git mark the files it writes
assume-unchanged, so every new worktree there is kept. Whether to turn the
setting off is for the repository's owner to decide, because one value in the
repository's own config governs all its checkouts at once: an agent puts the
question to them, under a `Tech` chip (while the facilitator is on auto, with
the line `Only you: own-settings, it changes how git treats your repository` in
the question), and changes nothing. With it off, those flags clear together
with `git ls-files -z | git update-index -z --no-assume-unchanged --stdin`.

For a submodule, the reason names each working tree (the first five, and counts
the rest) and the `modules` folder, whichever are there. Copy the worktree's
folder, and that `modules` folder where one is named, whole, to a place outside
the worktree and its git directory. Copy rather than list branches: a commit can
be held by a reflog or an older stash entry alone, or in a nested submodule's
repository. abcd leaves such a worktree to a person, who, once those copies are
made, runs `git worktree remove --force` from their own terminal.

Before it removes a worktree it copies the worktree's
`.abcd/.work.local/`, redacted, to
`~/.abcd.noindex/notes/<root-sha>/<UTC time>-<name>/` beside a `manifest.json`,
and the row names that entry; a file the redaction cannot vouch for (not text,
over 4 MiB, or a secret it cannot mask), or a tier over 64 MiB in all once
redacted, fails the archive and keeps the worktree. abcd's own files there,
which it makes again when needed, are left out of the archive and go with the worktree: the binary `scripts/abcd.sh`
builds into `bin/`, and the generated-set cache the reservation views keep at
`reservation/generated`. Each is known by its path and by what it holds, so a
note you write at either path is archived. It then runs `git worktree remove` without `--force`, so git checks
the tree and the lock again and refuses a tree that changed. Files git ignores
outside the local tier go with the worktree and are not archived, so a
`reclaimed` or `would reclaim` row, a merged worktree's included, names them:
how many and the first few, or that they could not be listed (a listing that
fails says so and does not stop the removal; you decide). With `--json` the
row carries them as `ignored`. `prune` never
deletes a branch and never runs the repository-wide `git worktree prune`. After
it removes a worktree it trims the Go build cache, as `worktree trim-cache`
below does, and a trim that fails never fails the prune.

An unmerged worktree is `quiet` when its last activity is older than the quiet
window and no pull request for its branch is open; one on a detached HEAD never
is. If the forge replied at all but the open ones are not known for certain
(that call failed, its answer does not parse, or its list is full), no worktree
counts as quiet. The window is `worktrees.quiet_days` in the repository's
`.abcd/config.json` or in `~/.abcd.noindex/config.json`, 14 days by default, and
a misspelt key or a value below 1 is refused. A quiet row carries a dossier:
its uncommitted changes first, then the ignored paths outside the local tier that a removal would
delete, the branch's commits not on the default branch, the diff summary, the
record ids they cite, the last activity and a next step. A quiet worktree stays
unless it is named with `--yes <name>` (repeatable), and a named one goes
through the same archive and refusals as a merged one, so a dirty one still
stays. Relay each dossier and pass `--yes` only for a worktree the person names
(a question to the technical facilitator on auto carries the line
`Only you: delete, it removes a worktree of yours`).
Every `--yes` name is checked before anything is removed: a name the lane does
not hold refuses the whole run, and a name that is not quiet this run is kept
with the reason.

`prune` exits 0 when it reclaimed at least one worktree, 1 when the run finished
and reclaimed nothing (an empty lane included), and 2 on a refusal or fault: a
store level it cannot trust, a quiet window the configuration refuses, or a
`--yes` name the lane does not hold. `--dry-run` archives, removes and trims
nothing, shows `would reclaim` in place of `reclaimed`, and exits as the real
run would.

**The dry run comes first, every time.** A real `prune` stands on a
`--dry-run` of the same call (the same `--yes` names): the dry run leaves one
receipt in the checkout's local tier (`.abcd/.work.local/dry-runs/`), keyed on
the checkout's HEAD and on each worktree it would reclaim (its name, branch,
place, notes and the ignored files that go with it), and its JSON carries
`real_run` (the `command` it admits and the instant `before` which it must
run). Show the user the rows before running the prune. The prune judges every
worktree again and refuses with `dry-run/required` (exit 2, nothing archived
or removed) when no dry run of that call is on record, when it is older than
30 minutes, or when what it would reclaim differs from what the dry run
listed, naming which; it consumes the receipt, so the next prune needs a dry
run of its own. `--json` is not part of the call. Admitted, it reclaims only
the worktrees the dry run listed, each judged again just before its removal:
one that becomes reclaimable while it runs, or a listed one whose branch,
place, notes or ignored files changed since, is kept, its reason naming the
dry run. `--json` gives `lane`, `dry_run`, `rows` (each with `name`,
`branch`, `path`, `where`, `outcome`, `reason`, `notes`, `archive` and
`dossier`), `forge_note` and `cache_trim`.

The `/abcd` board's `worktrees` line counts the worktrees in this repository's
lane, how many can be cleared and, where there are any, how many are in a
fenced launch, from the scan the board already runs and without asking the
forge. The second number is an estimate; the rows `prune`
reports are what was cleared.

## `worktree trim-cache` — keep the Go build cache under its limit

Deletes the oldest entries of the Go build cache until the rest fit its limit:
`load.go_cache_limit_gib` in `~/.abcd.noindex/config.json`, a whole number of GiB
from 1 to 1048576, 100 by default, and never read from a repository. A value it
cannot use, a file it cannot read, or a key under `load` that nothing reads (a
misspelt one among them) deletes nothing and says why.

Every entry used in the last 3 hours stays whatever the limit: Go refreshes an
entry's time at most hourly, so an entry whose time is under 4 hours old stays. If
those alone exceed the limit they stay and the line says so. A cache under its limit
loses nothing, however old its entries. The limit counts entries alone, so the fuzz
corpora are neither removed nor counted.

It acts only on the directory `go env GOCACHE` reports, asked of a go `PATH` finds
outside the working tree the prune runs from (a go inside it is never run, and
nothing is trimmed), and only when that is a real
directory this account owns, has a Go build cache's shape and is not the home or
above it; inside, only regular files named `<hex>-a` or `<hex>-d` in a subdirectory
named by two hex digits. A build that looks up an entry already gone finds a miss
and rebuilds, and an entry a build used since the walk stays, since each one is read
again just before it goes; a build that looks one up in the instant between that
read and the unlink can still fail to open it, and a rerun rebuilds it. Judge
it by the cache's size, never by free disk: a local snapshot can hold what it deleted.

`ahoy worktree prune` runs the same trim when it removes a worktree, and the load
gate runs it once, inline, before it refuses a waiter at the disk floor, under the
same hourly pacing (`commands/implement.md`). The build loop
runs this verb detached whenever it makes a lane, for a build and a drain alike, at
most once an hour across the account (`~/.abcd.noindex/go-cache-trim.json`), and the
lane does not wait for it. That run starts in an empty directory of its own,
`~/.abcd.noindex/go-cache-trim.d/`, so a go installed under the home is asked, and
its go is held outside the checkout the lane was opened from and the lane's own
worktree as well (a go in either's working trees is never run), which the lane
hands it as `--lane-checkout`, once for each, a hidden flag that is the lane's own
and takes only an absolute path; a lane that names none, or one that is no
absolute path, starts no run and records the skip. What a detached run could not do (skipped, an entry it
could not remove, still over the limit, or never finished) is said on stderr by the
next lane that starts one; nothing stops the lane. `--dry-run` deletes and records
nothing. It exits 0 when the cache was walked with nothing refused, and 1 when it was
skipped or an entry could not be read or removed.

## `--dry-run` — the canonical detection envelope

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy --dry-run
```

Renders the canonical `DetectionResult` JSON envelope and writes nothing — the
same pass `install` would apply, shown rather than applied. `--dry-run` always
emits JSON, so it needs no `--json` flag. Use it when the user wants to see
exactly what an install would do before letting it run.

## `rules --prompt` — what one prompt brings back

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" rules --prompt "<text>" --json
"${CLAUDE_PLUGIN_ROOT}/abcd" rules --prompt "<text>" --fill <percent-used> --json
```

Shows what the rule loader `install` sets up would bring back for that one
prompt in a fresh session, and writes nothing. `bracket` names the context
bracket it renders in and how it was chosen: the loader sends less as a
session's context window fills, from one table read as the share of the
window still free — `fresh` (70% or more free) sends rules and notes and
pages in full, with one line each within 2 KiB for notes and pages that do not
fit; `moderate` (40% to 70%) sends each rule domain as its heading
and first rule with a line naming `abcd rules <DOMAIN>` for the rest, and the
top-ranked notes and pages in full within 8 KiB and the rest as one line
each; `depleted` (below 40%) shrinks rules the same way and sends notes and
pages as one line each, the top-ranked within 2 KiB and always at least the
top-ranked one; and `unknown`, when nothing tells how full the session is,
keeps rules in full and sends notes and pages as one line each. Whatever the
bracket, the turn's budget holds: a domain that does not fit goes `shrunk` or,
with no room for its first rule, `pointer`. The away block the hook reads
first takes its share of that budget here too, whole, as on a session's first
prompt (later prompts carry one line in its place, which leaves the rules more); the status block it also
reads first is not counted, since reading it would write this checkout's
status state. On a drive's stage it reads the rules as the lane's base commit
holds them and recalls no notes or pages, as the hook does there, and `stage`
is `true`: there an empty `notes` and `pages` mean nothing was recalled, not
that nothing matched; elsewhere `stage` is `false`. Without
`--fill` the diagnostic has no session, so its `bracket` is `unknown` (its
`source` too) and it renders that form; `--fill <percent-used>` (0 to 100)
renders the bracket that fill falls in, with `source` `flag`. `describe` is
the table's own words for the row. `domains` lists each rule
domain the prompt matches, with the recall words that hit (`hits`, or
`*NAME` for a star activation); `notes` lists each memory note it recalls
from `~/.abcd.noindex/memory.json` or the project's `.abcd/memory.json`, with
its `layer` (`machine` or `project`) and the recall words that hit; `pages`
lists each memory page it recalls from the project's `.abcd/memory/` or
`~/.abcd.noindex/memory/`, by its `key` (`page:<filename>`, the name the
hook's envelope gives it), with its `filename`, `title`, `layer` and the
recall words that hit. A page comes back only when its frontmatter declares
a `recall:` list, and a page in the project's store suppresses the machine's
page of the same name. Notes and pages share one ranked order: each carries
its `rank` (1 first), its BM25F relevance `score`, and `terms`, each matched
term with how often it was found in the item's `recall` words, `title` and
`body` and its `contribution` to the score; the ranking decides which items
fit the budget. Each domain, note and page carries a `form`: `full`;
`shrunk` for a domain sent as its heading and first rule; `pointer` for one
sent as its heading and the command that renders it, its first rule not fitting;
`one-line` for a note or page sent as its key and title alone; `over-budget`
when it would not fit the per-turn budget and would come back on a later prompt
instead; or `too-large` when not even its one line fits any turn. `disabled` is true under the kill switch, and then nothing comes
back; `unreadable` names a `memory.json`, page store or page that could not
be read, why, and its `kind` (`note` or `page`). Use it when someone asks why
a rule, a note or a page did, or did not, come back on a prompt. A
positional DOMAIN with `--prompt` is refused, exit 2: `rules <DOMAIN>`
renders one domain's rules instead; so is `--fill` without `--prompt`, or
outside 0 to 100.

## Scoping note: `--identity` is CLI-only

`abcd ahoy --identity` exits non-zero when git has no author identity
configured, or when the author or the committer a commit would carry diverges
from the identity the person recorded on their machine, or is a machine
identity. It exists to be wired into a pre-commit hook or CI, where
its exit code is the whole point, so it stays a bare-CLI entrypoint rather than a
plugin mode; report it only if a user asks how the identity gate fails
closed.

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

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain ahoy` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd ahoy [--list | --show <part>] [flags]`
  - An example call is `abcd ahoy`.
  - What usually follows:
    - `abcd ahoy install`, when it lists an install gap.
    - `abcd ahoy doctor`, to see every gap, user-scope state included.
- `abcd ahoy connect [<provider>] [flags]`
  - An example call is `abcd ahoy connect local --base-url http://127.0.0.1:8080/v1 --model example-model --home none`.
  - What usually follows:
    - `abcd ahoy credential`, to list the credentials abcd now reads.
    - `abcd ahoy doctor`, to check nothing else is missing.
- `abcd ahoy credential [<name>] [flags]`
  - An example call is `abcd ahoy credential`.
  - What usually follows:
    - `abcd ahoy connect <provider>`, to configure the provider the credential is for.
- `abcd ahoy doctor [flags]`
  - An example call is `abcd ahoy doctor`.
  - What usually follows:
    - `abcd ahoy install`, when it reports a gap install can apply.
- `abcd ahoy install [flags]`
  - Reads `--answers`, the interview answers.
  - An example call is `abcd ahoy install`.
  - What usually follows:
    - `abcd ahoy doctor`, to confirm no gap is left.
    - `abcd`, to read the board of the repository just set up.
- `abcd ahoy remote [flags]`
  - An example call is `abcd ahoy remote`.
  - What usually follows:
    - `abcd ahoy remote apply`, when a GitHub setting differs from the baseline.
- `abcd ahoy remote apply [flags]`
  - An example call is `abcd ahoy remote apply`.
  - What usually follows:
    - `abcd ahoy --remote`, to confirm no setting differs any more.
- `abcd ahoy shared-folder [<folder>] [--person <account>] [flags]`
  - An example call is `abcd ahoy shared-folder /Users/Shared`.
  - What usually follows:
    - `abcd implement stop`, only when the person says yes, and run by them from their own account, to stop the unattended runs of every account that chose the folder.
- `abcd ahoy uninstall [flags]`
  - An example call is `abcd ahoy uninstall`.
  - Nothing usually follows: abcd is gone from the repository, so no abcd command usually follows.
- `abcd ahoy worktree [flags]`
  - An example call is `abcd ahoy worktree`.
  - What usually follows:
    - `abcd ahoy worktree add <name>`, to start a second session's work in a worktree of its own.
    - `abcd ahoy worktree prune --dry-run`, to see which merged, clean worktrees can be reclaimed.
- `abcd ahoy worktree add <name> [flags]`
  - An example call is `abcd ahoy worktree add example-lane`.
  - What usually follows:
    - `abcd reserve <record-id> --footprint <path>`, before working a record in the new worktree.
- `abcd ahoy worktree list [flags]`
  - An example call is `abcd ahoy worktree list`.
  - What usually follows:
    - `abcd ahoy worktree prune --dry-run`, to see which merged, clean worktrees can be reclaimed.
- `abcd ahoy worktree prune [flags]`
  - An example call is `abcd ahoy worktree prune --dry-run`.
  - What usually follows:
    - `abcd ahoy worktree prune`, after a --dry-run of the same call, to reclaim what it listed.
    - `abcd ahoy worktree list`, to see the worktrees left.
- `abcd ahoy worktree trim-cache [flags]`
  - An example call is `abcd ahoy worktree trim-cache --dry-run`.
  - What usually follows:
    - `abcd ahoy worktree trim-cache`, after a --dry-run, to delete what it listed.
<!-- /generated -->

**User input:** $ARGUMENTS
