# Context

You did a manual lifeboat from iDelphiZero → iDelphi (`idelphiDev/.work/lifeboat/rescue/extraction.md` (historical) is the gold standard). Before rebuilding iDelphi from scratch, you want to automate: (a) **packing** lessons from an in-progress repo into a portable lifeboat artefact, and (b) **unpacking** that artefact to bootstrap a clean rebuild.

The commands this context turns on are these; the generated [CLI reference](../../../../docs/reference/cli/commands.md) lists every command and sub-verb the binary registers:

- **`/abcd:ahoy install`** — install / update abcd in any project (bootstraps configuration, gitignore, the PATH entry as a copy of the verified release binary, and the AGENTS.md marker block when the setup chooses one, which the default does not). Bare `/abcd:ahoy` shows status+help.
- **`/abcd:disembark pack <source-repo> <dest>`** — *pack* a lifeboat by **reading** `<source-repo>` — any repository, including one abcd has never touched — and writing the artefact **out-of-tree** to the operator-chosen `<dest>`. The source is never written to; the destination must be absent, an empty directory, or one carrying a parseable `_provenance.json` ([adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md)). Bare `/abcd:disembark` prints its usage; the `probe <source-repo>` and `plan <source-repo>` sub-verbs preview without writing: `probe` reports **coverage** (which brief sections a repository can ground, and which come back blank), and `plan` shows the file set a pack would write.
- **`/abcd:embark from <dest>`** — *unpack* the lifeboat at `<dest>` (wherever a disembark wrote it) into a (typically empty) target project. Bare `/abcd:embark` prints its usage; the `probe <lifeboat-dir>` sub-verb reports what an unpack would write, coverage blanks first, and writes nothing. A `scan` discovery sub-verb is a design target ([`03-embark.md` § The design-target surface](../04-surfaces/03-embark.md#the-design-target-surface)).
- **`/abcd:launch ship`** — cut a curated release from the single repo (the packaging filter denies `.abcd/**`, so the released binaries do not carry it), scrub for PII/secrets, stamp the version, update the marketplace entry. Bare `/abcd:launch` refuses and asks for `--dry-run`; the `--dry-run` flag previews the bundle, its secret scan and the release gates, and writes only its pre-flight report, to the local tier.
- **`/abcd:intent`** — bare quoted `/abcd:intent "<text>"` is the canonical create (spc-30/itd-46), plus the sub-verbs that plan, gate, audit, hold, target and reclassify an intent (`consistency` per itd-48, which superseded itd-31; the CLI reference lists them all), with `refine` / `ship` / `shape` remaining design targets. `new` is not a sub-verb: `abcd intent new` is refused and names the quoted create. There is no plain `list` sub-verb — it is folded into the bare render per SD001. Manages **intents** (press-release-format intent docs at `.abcd/development/intents/{drafts,planned,shipped,disciplines,superseded}/`). `plan` promotes an intent to `planned/` and plans the work as a spec on the native spec store ([adr-26](../../decisions/adrs/0026-native-spec-layer-ccpm-backend.md); the companion harness `ccpm` as the deeper backend); `ship` drives that spec to completion (or the full pipeline if from drafts/); a spec-close hook reconciles standalone/bundle intents planned → shipped automatically on a successful close (`intent.Reconcile`, run by `abcd spec close`); a discipline is filed as a `## Rule` record directly in disciplines/ and stays there, and plan moves only standalone and bundle-member drafts, to planned/. Bare `/abcd:intent` shows status+help.
- **`/abcd:capture`** — capture / list / promote / resolve / wontfix issues (the structured `.abcd/work/issues/` ledger). Issues live at `.abcd/work/issues/{open,resolved,wontfix}/iss-N-<slug>.md`. See itd-4. The cross-corpus synthesist (`/abcd:dredge`) is a draft intent, itd-25.
- **`/abcd:library`** — keep the sources corpus (`init` / `add` / `declassify` / `ledger` / `sync-banlist` / `cite-check`, per itd-76) and curate a queryable memory store (`ingest` external sources / `ask` queries / `lint` health-checks) from specs, ADRs, reviews, and memory, two stores under one command (itd-2610090831227812). See itd-36, [`04-surfaces/07-library.md`](../04-surfaces/07-library.md) and [`05-internals/07-memory.md`](../05-internals/07-memory.md).

**There is no `intent grill` sub-verb.** itd-27's grill, a Socratic-questioning sub-verb that stress-tests an intent before planning, is superseded by itd-94, whose planning interview (`/abcd:intent interview <itd-N>`) is the grilling itd-27 asks for ([`04-surfaces/README.md`](../04-surfaces/README.md) records the supersession).

**The pack/unpack model:**

```
[source repo: specs, .abcd/memory/ (or legacy memory/), ADRs, docs, code, transcripts]
        │                            READ-ONLY — the source tree is never written to
        │ /abcd:disembark pack <source-repo> <dest>   (PACK)
        ▼
[lifeboat artefact at <dest>: a portable directory, out-of-tree]
   ├── principles.*, press-release.*                ← synthesised after pack (.json + .md, by disembark principles / press-release)
   ├── coverage.json, coverage.md                   ← what could NOT be grounded (a blank is a result)
   ├── rescue/specs/, docs/adrs/                    ← verbatim copies
   ├── graveyard/                                   ← what was tried and failed (every interpreted entry cites evidence)
   ├── review/                                      ← disembark review verdicts (audit/ on an older pack)
   └── _provenance.json                             ← (full shape in [04-surfaces/02-disembark.md § 5](../04-surfaces/02-disembark.md#5-output-shape))
        │
        │ /abcd:embark from <dest>   (UNPACK)
        ▼
[target repo: files placed at canonical locations]

  operations log (never in either repo): ~/.abcd.noindex/voyage/<source-root-sha>/
```

Lifeboats are portable directories; share by copy/tar/git, not by global archive. **The lifeboat is always *output*** — written out-of-tree to an operator-chosen `<dest>`, never back into the repo being read (adr-35); it is the latest disembark snapshot, regenerable from current state. Disembark history lives separately at the operator level, `~/.abcd.noindex/voyage/<source-root-sha>/`, one line per pack, and embark writes nothing there (see [`02-constraints/01-platform.md`](../02-constraints/01-platform.md) and [`04-surfaces/03-embark.md § 7`](../04-surfaces/03-embark.md#7-voyage-layout--embarkdisembark-provenance-and-history)); the lifeboat itself never accumulates past versions.

**Repo:**

- abcd lives in **one repository** ([adr-28](../../decisions/adrs/0028-single-repo-curated-release.md)) — this directory. The Go binary, its user documentation, and the design record share one tree; `.abcd/**` stays in-tree and is present in every repository checkout — marketplace installs and release source archives included — never in the released binaries. `/abcd:launch ship` cuts that release from this repo, and the repo is the marketplace. There is no dev→public mirror. `abcdSubZero/` (an earlier CLI) is skimmed in Phase 0 for patterns to learn from — reference only, not a port target.

**Validation corpus:** a user-maintained list, kept here (the name `.abcd/corpus.json` is reserved for it and holds no file), seeded with:

- `idelphiDev/` (primary) — a mature spec corpus, a large transcript history, manual lifeboat present
- `abcdSubZero/` — a lightweight codebase with sparse specs and lighter docs (exercises adapter graceful-degradation)
- `idelphiSubZero/` — likely sparse on transcripts and specs (exercises Pass A with thin inputs, code-rescuer leaning on source)

Acceptance runs against the corpus with documented exemptions where a feature genuinely doesn't apply (e.g., a repo with no spec store packs no `rescue/specs/` — the lifeboat review should note the absence and pass).
