---
name: docs
description: "Keep the citation baseline `abcd lint docs` enforces, and judge the brief against the binary: Writes nothing bare; refuses an unknown sub-verb."
argument-hint: "[cite refresh | cite confirm <url>... | fidelity [--report|--apply|--autonomous] [--intent <itd-N>]... | fidelity record --verdict-json <file|-> [--dry-run]]"
block: agents
user-invocable: false
---

# `/abcd:docs` documentation currency and citations

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain docs`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

One job lives here: `cite` maintains the committed citation baseline that the
docs lint enforces offline. The lint itself, which grades the documentation and
writes nothing, is `/abcd:lint docs` — run `abcd lint docs`.

## Bare — where the docs stand

`"${CLAUDE_PLUGIN_ROOT}/abcd" docs` reads, offline and writing nothing, the
citations current and owed (an owed one grouped under `abcd docs cite refresh`,
or `abcd lint docs` for a broken one) and the shipped surfaces the brief names,
with the saved docs review for HEAD on the line beneath. Its `Run` line names
the next command. `--help` prints the sub-verbs; `--json` prints the same help.

## `cite refresh` — the one verb that reaches the network

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs cite refresh --json
```

This fetches every cited URL once, bounded and without retries, and rewrites the
baseline. Report from the JSON:

- `cited`, `fetched`, `preserved` — how much was checked, and how many current
  human-verified receipts were left alone.
- `outcomes` — each URL's `status` (`ok`, `broken`, `blocked`, `preserved`),
  its `final_url`, and the `detail`. List every `broken` one: those are dead
  citations the gate will block on.
- `queue` — sources that refuse automated fetchers, and sources whose redirect
  chain leaves https for plaintext http, which the fetcher does not follow.
  Present these as a checklist
  with the `sites` that cite each one, and tell the user to open each link and
  confirm it.
- `dropped` — receipts removed because the docs no longer cite those addresses.

A `blocked` source is **not** recorded as broken and gets no invented entry: a
403 says the fetcher may not look, which is a different fact from the citation
being dead, and so is a redirect off https. Never suggest editing the baseline
by hand to clear one.

## `cite confirm` — closing the manual queue

Once the user has opened a queued link and seen the document, record it:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs cite confirm <url> [<url>...]
```

For a batch, or to record a redirect the user followed, pass a receipt file
instead:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs cite confirm --receipt receipts.json
```

```json
{
  "schema_version": 1,
  "confirmed": [
    {"url": "https://example.org/a", "final_url": "https://example.org/a-v2", "verified_on": "2026-07-20"}
  ]
}
```

Only URLs the documentation actually cites can be confirmed. The receipt records
**that** a human verified the citation and **when** — never how. Do not ask the
user for their method, and never record one: the schema has no field for it and
loading rejects unknown keys.

Ask the technical facilitator under a `Tech` chip (while the facilitator is on auto, with the line `Only you: other-reserved, commands/docs.md confirms on your word` in the question), and confirm only on their
word that they checked. An agent must never run `confirm` on its own initiative
to clear a red gate.

## `fidelity` — the brief describes every surface that ships

`spec close` and `launch ship` run this gate themselves; run it directly to see
what they will say:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs fidelity --json
```

Report `verdict.uncovered` (verbs, sub-verbs and agents no brief chapter names),
`verdict.review.status` (`match`, `none`, `stale`, `invalid`, `hold`,
`inconclusive`) and every line of `verdict.reasons`. Exit 1 is a refusal. Use
`--report` after a task: it states the same findings and refuses nothing.
`--intent <itd-N>` (repeatable) names the intents whose delivery is judged:
each reason opens with them, and `verdict.population` lists them.

When the review is `none` or `stale`, run the docs review for HEAD. Read the
brief chapters under `.abcd/development/brief/04-surfaces/` that describe what
the change delivered, check each sentence against the code, and compose:

```json
{"verificationResult": "PROMOTE", "judgeModel": "<pinned model id>", "tier": "full", "failing": []}
```

`judgeModel` is the pinned id of the model that judged, with its version or
date; the record verb refuses a bare family name and any id naming `latest`.

A sentence you **confirmed** false goes in `failing` with `"doc": "brief"`, its
`chapter` file name (`17-guard.md`; `04-surfaces/17-guard.md` and the path the
request lists name the same file, and any other path is refused), the `sentence` verbatim from one line of the chapter (at
most 2048 bytes; quote the part on one line when it wraps), the `evidence`
(file:line), a `disposition`, and, where you can, a drafted `replacement`; the
verdict is then `HOLD`, since the record verb refuses a `PROMOTE` naming one. A
false sentence in the public docs takes `"doc": "public"`: it is reported and
never refuses. Use `INCONCLUSIVE` when you cannot judge; never
`PROMOTE` from absent evidence. Save it:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs fidelity record --verdict-json verdict.json
```

Add `--dry-run` to check the verdict first: the receipt it would save (its path
and size) and the review the gate would read, or the refusal the real run would
give, in the same words and with the same exit 2; nothing is written. With
`--json` it adds `"dry_run": true`, `would_write` and `would_do` to the usual
result.

The binary labels the receipt with HEAD; a later commit that changes the tree
makes it stale, while one with the same tree (a revert back to it, an empty
commit) stands on the receipt, and the verb says so. When a
HOLD carries drafted replacements, `docs fidelity --apply` writes them into the
brief and flags each in `.abcd/work/brief-review-flags.json`: tell the user
which sentences changed, because the brief now carries sentences they did not
write until they read them. An edit the brief already carries is passed over,
so a second `--apply` writes nothing; a sentence that still stands outside its
replacement, so that it stands more than once, refuses the apply with exit 2 and
nothing is written. `--autonomous` does the same in an unattended run
and adds the reviewer's `request` to the JSON. If an applied sentence is then
tidied by hand before the commit, bring its flag's `replacement` to the wording
committed (the part on one line, where it wraps): the flag records what the user
must read, and record-lint refuses a flag whose replacement no line of its
chapter contains. The apply and the saved receipt are read and written only
inside the repository: a chapters directory, `.abcd/work` or local tier that
links out of it is refused before anything is written.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain docs` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd docs [flags]`
  - An example call is `abcd docs`.
  - What usually follows:
    - `abcd docs cite refresh`, to fetch every cited URL and refresh the baseline.
    - `abcd docs fidelity`, to judge the brief against the shipped surfaces.
- `abcd docs cite [flags]`
  - An example call is `abcd docs cite`.
  - What usually follows:
    - `abcd docs cite refresh`, to fetch every cited URL and refresh the baseline.
- `abcd docs cite confirm [url...] [flags]`
  - An example call is `abcd docs cite confirm https://example.com/article.html`.
  - What usually follows:
    - `abcd lint docs`, to check the docs against the confirmed baseline.
- `abcd docs cite refresh [flags]`
  - An example call is `abcd docs cite refresh`.
  - What usually follows:
    - `abcd docs cite confirm <url>`, for a URL the fetcher could not read that a person verified.
    - `abcd lint docs`, to check the docs against the refreshed baseline.
- `abcd docs fidelity [flags]`
  - An example call is `abcd docs fidelity`.
  - What usually follows:
    - `abcd docs fidelity record --verdict-json <file>`, once a docs review has been run for HEAD.
- `abcd docs fidelity record --verdict-json <file|-> [--dry-run] [flags]`
  - Reads `--verdict-json`, the docs review verdict, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain docs fidelity record --input verdict-json` prints its shape.
  - An example call is `abcd docs fidelity record --verdict-json verdict.json`.
  - What usually follows:
    - `abcd spec close <spc-N> --dry-run`, to see what closing the spec the review was owed for moves; then the same call without --dry-run.
    - `abcd launch ship --dry-run`, to preview the release cut the review clears.
<!-- /generated -->

**User input:** $ARGUMENTS
