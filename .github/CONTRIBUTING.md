# Contributing

abcd is a public project under active development. See [`AGENTS.md`](../AGENTS.md)
for build/test/checks and working conventions, and
[`.abcd/development/`](../.abcd/development/) for the design record.

## Licence

Contributions are accepted under the project's licence, inbound = outbound: by
submitting a change you agree it is licensed under the [MIT licence](../LICENSE)
like the rest of the project, and that you are entitled to submit it under that
licence. There is no CLA and no `Signed-off-by:` requirement — a plain
inbound = outbound statement is the whole of it.

## How changes land

- **Issue first.** External contributions start from an accepted issue: open one
  (or pick an open one) and get the product thinker's nod (the person who decides
  what abcd builds) before writing code. A pull request with no accepted issue
  behind it may be declined on scope alone —
  that is policy, not a judgement of the work.
- **Branch + PR** for substantive changes; CI gates the merge. Its `check` job
  runs in two steps.
  - **On your pull request, the quick checks.** The `make fmt-check` format
    gate, build, vet, the record-lint, issue-drift and docs-lint steps and the
    site-render gate; separate jobs run the reviews-charter and
    issue-resolution checks (RS001–RS007), `gitleaks`, `zizmor`, dependency
    review, `govulncheck`, the smoke harness and the cold-reading evals
    (`make evals-cold-reading`, which runs on every event). No unit or race
    test runs here: `ubuntu loop race` shows as skipped, and a passing
    `check (ubuntu-latest)` covers the quick checks alone, as its summary says.
  - **In the merge queue, the tests.** Before anything lands, the queue runs
    the plain and race-enabled tests on Linux on the merged result. A test that
    fails there takes the pull request out of the queue. `make preflight`
    (below) runs the tests on your own machine before you push.

  The suite runs on macOS nightly, on demand and on each release cut before
  anything is tagged (there a passed nightly or on-demand run of the same commit
  can stand in for a part, which then does not run again), race-enabled and split across parallel jobs that
  `check (macos-latest)` reports for outside a release: on a pull request and on
  a queue entry that context reports without running, and says so.
- **Merge queue.** Merging goes through the queue ("Merge when ready"): the
  required checks run against the actual merged result. The ruleset also
  requires a pull request to be current with `main` before its own checks
  count, deliberately (iss-172: it is what gates a duplicate record id minted
  by two checkouts), and auto-merge only enqueues a pull request whose checks
  count. So when `main` moves under an armed pull request it sits `BEHIND`
  outside the queue until its branch is updated. `scripts/pr-keep-current.sh`
  performs that update for every armed pull request, withdrawing its arming
  first. An update the forge refuses, as the script reads it, puts the arming back
  at the same head; one that moves the head leaves it for `abcd land` to arm once a
  review receipt names the new head (`--watch` repeats until none is armed). Run it after arming auto-merge, and after every merge that moves `main`. A pull request confined to `docs/`, `.abcd/development/`,
  `.abcd/work/`, the root prose files, and this guide and the security policy
  beside it in `.github/` stands the `zizmor`, `govulncheck`
  and smoke lanes down while it is in review; the queue run is not
  a pull-request event, so the full set gates the merge either way. CI does
  not run again on the push the merge makes to `main`; a nightly run checks
  `main` instead. When the queue drops an entry, a sweep cancels the CI runs
  still going for it, so they stop holding runners the live entries need.
- **Branch rulesets.** The applied branch rulesets are mirrored under
  [`.abcd/work/rulesets/`](../.abcd/work/rulesets/).
- **Volume cap.** At most three open pull requests per external author at a
  time — review attention is the scarce resource this protects.
- **Local gates.** `make preflight` runs the load check first (load-check, a
  warning, never a failure), then the same build, vet, test and race
  steps locally, together with the fmt-check format gate, the lint-reviews,
  lint-issues, record-lint, issue-drift,
  docs-lint, check-attribution (the identity and trailers of the branch's
  commits), secrets-check and vulncheck (CI's gitleaks and govulncheck scans,
  skipped loudly where they cannot run) and site-render gates and both tagged
  eval lanes (smoke,
  evals-cold-reading, about five seconds each — the untagged test step compiles
  neither) and the fenced lane (`fence`: the tests that run the installed
  sandbox runtime, run before the write protection goes up; it says it was
  skipped, and why, where no fence goes up). Every Go step it makes runs on the toolchain `go.mod` declares,
  which is the one CI runs, and the format gate runs that toolchain's gofmt
  (`make fmt` applies it); when the declared toolchain cannot be fetched,
  preflight refuses and names the skew rather than falling back to the `go` on
  PATH. Its test and race stages replay what Go's test cache holds for unchanged
  inputs, rerun what is declared or found reading past it, and report how many, and
  every test step CI runs passes `-count=1`. A test that reads what Go's test cache
  cannot see belongs on `.abcd/work/always-rerun-tests.txt`. The
  repository
  ships its hooks in [`.githooks/`](../.githooks/); they are per-machine opt-in,
  and how to arm them turns on the hooks directory git already runs in the
  clone, which `scripts/abcd.sh ahoy --json` reports as `banlist.hooks_path`:

  - `unarmed` — point git at the committed hooks, once per clone:

    ```bash
    git config core.hooksPath .githooks
    ```

  - `foreign` — a global or system hooks dispatcher is in force. Leave it
    alone: a local `core.hooksPath` would shadow it in this clone. Have the
    dispatcher call the hooks in `.githooks/` instead.
  - `armed` — nothing to do.

  Armed, they run the
  pre-commit name guard (it reads this machine's private banlist,
  `.abcd/.work.local/private-names.txt`, which `abcd banlist add --private`
  provisions; with no banlist it warns loudly and lets the commit through),
  the commit-msg outbound check (it refuses a live agent-session URL or a tool's attribution footer in a commit message, through
  this checkout's own `abcd lint outbound`, built from `./cmd/abcd`, and refuses the commit when it cannot run
  the check; in this repository it also refuses a message that names an issue id with no `Resolves:` or `Refs:`
  line declaring it, the message half of the RS004 gate, leaving merge commits to the range check)
  and the pre-push receipt check: a push of a commit the remote does
  not hold yet needs a passing `make preflight` run on that commit with nothing
  uncommitted beside it, and the hook checks the receipt that run mints rather
  than running the preflight while the push holds its connection open. The
  prepare-commit-msg hook writes the `Assisted-by:` trailer a revert or
  cherry-pick leaves out, from one command:
  `git -c abcd.assistedBy=<Vendor>:<model-version> revert|cherry-pick <sha>`.
  Unset, the key writes nothing; a standing `git config abcd.assistedBy` also
  stamps every `-m`/`-F` commit, every `--amend` and every cherry-pick, a false
  disclosure for work no model touched, so set it for the one command only.
- **Conventional-commit prefixes** (`feat`/`fix`/`docs`/`chore`/`refactor`/`test`/`ci`),
  no scopes; short title, body explains why.
- A user-facing change **resolves its issue or ships its intent in the same diff**;
  the CHANGELOG is derived at release from those record transitions, and
  `## [Unreleased]` stays empty (a hand-written entry blocks the next cut).
  Say which in a trailer: `Resolves: iss-N` for an issue the change fixes, and
  `Delivers: itd-N` for an intent the change **finishes** — not one it
  contributes to, since an intent that arrives across several pull requests is
  delivered by the last of them. The merge gate refuses either trailer when its
  record does not reach a terminal folder in the same change: for an intent,
  that means `abcd spec close <spc-N>` on every spec still open that names it.
  A close that ships an intent, and the release cut (`abcd launch ship`), each
  refuse until a docs review is saved for HEAD with `abcd docs fidelity record`
  (`commands/docs.md` says how). The review is labelled with the commit it
  read, so a cut made on `main` needs one recorded for the merge commit: run
  the reviewer after the merge.
- **Docs** are Diátaxis (one type per page, present tense); the design record lives
  under `.abcd/`, never in `docs/`. Prose follows the canonical
  [writing style guide](../docs/reference/writing-style.md).
- **New dependencies need the product thinker's explicit sign-off** before
  they land in `go.mod`.
- **Run the plugin from your checkout.** The marketplace lists one plugin, and
  its source is the latest release's pinned archive, so installing from the
  marketplace gives you the last cut release, never your working tree. There is
  no development entry in the catalog: to exercise the commands, agents and hooks
  you are changing, start a session with the checkout loaded as a plugin
  directory — in Claude Code, `claude --plugin-dir <path-to-your-checkout>`,
  which takes precedence over an installed copy of the same plugin for that
  session — and run `/reload-plugins` after an edit. Invoke the binary as
  `scripts/abcd.sh` from the checkout root, as `AGENTS.md` sets out: it builds
  the checkout's tree and keeps the binary's exit code, which `go run` does
  not, and a published binary is stale by construction in a source checkout.

## AI assistance and authorship

Development of abcd is assisted by an AI coding assistant. The convention
follows the Linux kernel's `Documentation/process/coding-assistants.rst`, which
independently reached the same design: an `Assisted-by:` trailer for
disclosure, and never an authorship assertion for a tool. The rules:

- **Human author of record.** The human contributor is the author of every change
  they submit and is responsible for all AI-assisted output — its correctness, its
  licensing, and its fit for the project. AI assistance never transfers that
  responsibility.
- **Commit as yourself.** The gate reads the git author AND committer of every
  commit in a pull request, merge commits included, and refuses a machine
  identity on any of six signals. Five apply to both roles: an assistant
  vendor's name standing alone (`Claude`, `Copilot`, `Gemini` and their kin,
  matched whole, so a human named Claudette passes); an assistant vendor's mail
  domain (`@anthropic.com`, `@openai.com`); the forge's own `[bot]` name suffix;
  a bot mailbox (`NNNN+name[bot]@users.noreply.github.com`, or
  `@dependabot.com`); and a trailing `bot`, `robot` or `automation` word ending
  the name or the mailbox's local part, standing alone or joined by `-` or `_`
  (`semantic-release-bot`, `ci_bot@`, and `Renovate Bot` at its default
  `bot@renovateapp.com`), so Talbot, `jean.bot@` and a person named `Jan Bot`
  pass.
  The sixth applies to the AUTHOR role only: **any** address
  whose mailbox begins `noreply@` or `donotreply@`, with or without hyphens and
  whatever the host, not just a vendor's. Your forge privacy address
  (`1234+you@users.noreply.github.com`) is yours and passes — the `[bot]` marker
  in the mailbox is what marks a machine, not the `users.noreply.github.com`
  host — and the forge's own `GitHub <noreply@github.com>` committer stamp on a
  web-UI merge passes too, which is why the sixth signal is author-only. Set
  `user.name` and `user.email` to a human before you commit; the assistant
  belongs in the trailer, never in the identity fields the contributor graph
  reads. Locally, the committed pre-commit hook refuses the same machine
  identities before the commit is made, and holds each commit to the identity
  you recorded on your own machine, if you have recorded one (`abcd ahoy
  install` offers it at a terminal, in `~/.abcd.noindex/identity.json`); nothing
  in the repository names who may commit to it. One machine is admitted: the
  dependency bot `.abcd/config/dependency-bot.conf` declares authors its own
  bump, with no trailer, when the commit has one parent and only modifies a
  declared ecosystem's manifest and lock files at the directory the bot's
  configuration declares. The gate reads that declaration as the base of the
  range holds it, so a row added in a pull request admits nothing until the
  pull request has landed, and a bot commit that edits the declaration is
  refused. Any other bot change, an Actions bump included, is
  landed by a human.
- **Disclosure by trailer, not co-authorship.** AI-assisted commits carry an
  `Assisted-by: <Agent>:<model-version>` trailer (the kernel format) —
  disclosure only. abcd never uses `Co-Authored-By:` for AI: it asserts an
  authorship the tool does not hold and inflates the contributor graph.
- **The trailer stands on its own line.** The gate matches the trailer anchored
  to a whole line, in the commit message and in the pull-request body alike — a
  trailer buried mid-sentence does not count as disclosure.
- **Wrote it yourself? Say so.** A change no AI assisted carries
  `Assisted-by: None` on its commit and in its pull-request body. Disclosure runs
  both ways: the gate refuses a silent omission because it cannot tell "no AI was
  involved" from "I forgot the trailer", so the human-only case states itself
  rather than being inferred. Never write a vendor trailer for work a model did
  not touch — a false disclosure is worse than none, and the reviewer reading the
  diff is the check on it.
- **abcd's own commits say so.** A commit abcd composes from record facts — the
  implement loop's pick commit and its sync merge — carries
  `Assisted-by: abcd:<version>`: abcd computed the text, no model wrote it, and a
  person ran the command, so neither a model's trailer nor `None` would be true.
  That makes three accepted forms, `<Vendor>:<model-version>`, `None` and
  `abcd:<version>`, each one fixed shape rather than free text. abcd writes the
  third itself, naming its release version or `dev`; never type it on a commit you
  or a model wrote.
- **No tool footer, and quote it in a fence when you need to.** A "generated with
  <tool>" footer names a tool outside the two credit surfaces this project
  sanctions (the README badge and `ACKNOWLEDGEMENTS.md`), so the gate refuses one
  in a commit message or a pull-request body — including the italic and bold forms
  a host appends by default. Writing *about* the rule is expressly allowed. In a
  pull-request body — which a forge renders as markdown — the check reads the
  document's own voice, so a banned form quoted inside a fenced code block is an
  example rather than a violation, and, the same way, a trailer that appears only
  inside a fence there does not count as your disclosure. A commit message is never
  rendered as markdown, so the gate reads it verbatim: a fenced footer in a commit
  message is refused exactly like a real one — quote the banned form mid-sentence
  instead of fencing it. Close your fences: in a pull-request body an unbalanced one
  is checked as ordinary prose, so a stray ``` cannot switch the gate off for
  everything below it.

## Security

Report vulnerabilities privately — see [`SECURITY.md`](SECURITY.md). Never open
a public issue for a security finding.

## Acknowledgements

[`ACKNOWLEDGEMENTS.md`](../ACKNOWLEDGEMENTS.md) credits the ideas, tools, and writing
behind abcd in three parts — development, inspirations, and references. Add an entry
**in the same change that lands it**: the PR that adopts an external pattern, cites
a source in an ADR, or integrates a tool. Adding it at the moment it lands is what
keeps the file from going stale — it is never reconstructed after the fact.
