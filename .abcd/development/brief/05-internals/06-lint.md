# Lint Contract

Canonical reference for the lint engine in `internal/core/lint` — the deterministic drift and currency gates abcd ships. It describes what the engine covers, the severity model (§2), and how the gates run in CI (§3).

## 1. Lint coverage

The lint engine lives in `internal/core/lint` (Go). It is driven by two armed, deterministic tree gates, each reading its own JSON rule config as the single source of truth for the armed rule set:

- **Record-currency** (`cmd/record-lint`, config `.abcd/record-lint.json`) lints the markdown design record under `.abcd/development/` for drift: frontmatter and schema shape (for the issue ledger, every record the ledger reader skips, reported in the reader's own words through `internal/core/issuerecord`), a principle's typed claims and the scope conditions its evidence inherits, resolvable cross-links, directory coverage, intent-lifecycle placement, retired or banned tokens, index-drift on generated regions, delivery-state agreement, citation currency, a local tier the history carries nothing of (`local_tier_untracked`: a file git tracks under `.abcd/.work.local/`, which every clone would check out and abcd would refuse to read as its own state), and record ids cited in record PROSE (`prose_citation_resolves`: an id written in a record's prose must name a record that exists, unless the author marks the line `<!-- record-lint: illustrative -->` or `<!-- record-lint: forward-looking -->`, or the id is carried by the ratcheting baseline `.abcd/prose-citations-baseline.json`; §1.1 says exactly what counts as prose). `make record-lint` runs it, and CI runs the same job on every pull request, every merge-queue entry and the nightly run.
- **Docs-currency** (`abcd lint docs`, config `.abcd/docs-lint.json`) lints `docs/` and the repo-root prose for change-narration (past-tense drift such as "previously" or "formerly"), broken relative links, stray root markdown, host-name leakage, British-spelling drift, em-dash-in-list-item punctuation, and citation health. `make docs-lint` runs it, and CI runs it on the Linux leg.

A rule's severity resolves from its config entry as `blocker` or `warn`; `info` is never a config choice but is set in code, for reports: `reading_outstanding`, the one rule pinned in `severityPinnedRules` (`internal/core/lint/config.go`), whose entry, when enabled, must say `info`, and the `prose_citation_pending` and `prose_citation_baseline_stale` findings the `prose_citation_resolves` check reports under their own ids (§1.1, §1.2); the severity model is §2. A rule is enabled, disabled, or re-severitied by editing its config entry, so the armed set is always the JSON config, never this document.

The engine carries no numbered code catalogue: rules are named, not numbered, and their definitions live in the two JSON configs above. Any literal enumeration of rules in the record belongs in a generated, gated region (an `index_drift`-style marked block that fails when it drifts from the config), never a hand-kept table — a hand-typed catalogue goes stale against the engine's own rules the moment a rule is added.

### 1.1 What `prose_citation_resolves` reads

The rule reads a record's free text, which is wider than its body and narrower than its bytes. Four boundaries an author meets:

- **Frontmatter free text is prose.** The whole document is read, minus the frontmatter lines whose key is one of the typed cross-reference fields `record_schema` already resolves (and the indented block under such a key). Everything else above the `---` — `deferral_reason`, `found_during`, `resolution`, a `kind_notes` sentence — is a sentence someone wrote, and an id inside one must resolve like any other. A YAML comment after the value carries the line marker where a value must stay verbatim: `found_during: "…" # <!-- record-lint: illustrative -->`.
- **A slug does not stop an id being an id.** `itd-160-dangling-….md` in a sentence cites `itd-160`. `links_resolve` judges markdown link *targets*, `[..](..)`, so a bare filename-shaped handle in prose reaches no other rule; treating the shape as a filename let an invented id go quiet under an appended slug. A placeholder written with a LETTER — `itd-N`, `spc-<id>`, `adr-NNNN` — is still not a citation and still needs no marker.
- **Only triple-backtick fences are code.** A `~~~` fence is not recognised, and neither is four-space indented code: an id inside either is read as prose and must resolve or carry a marker. The rule fails toward asking rather than toward silence, and this is the one place an author meets that.
- **Eleven stores are scanned, and the rest of the durable record with them; five families resolve.** The `record_stores` config names eleven roots so every record's prose is read, and the rule's `extra_roots` names `.abcd/development` whole, so the brief, the principles, the roadmap, the plans and the research notes are read for prose the same way — an entry is a directory or one file, and one that does not exist is refused. Only `adr`, `itd`, `iss`, `spc` and `dcn` are the cited-id grammar. An `rdi`, `dsp`, `rdg`, `adm`, `srp` or `rfm` id is not a citation to this rule and is checked by nothing here — those stores are in the list for the prose their files carry, not for their own ids.

The committed baseline `.abcd/prose-citations-baseline.json` carries the ids that predate the rule, one entry per id with a class and a note, and it ratchets down: an entry whose id resolves or that nothing cites any more is reported as spent (`prose_citation_baseline_stale`, `info`). An entry is a GLOBAL licence for its id, so a mention that can carry a line marker takes the marker instead.

### 1.2 A record still in review is cited by id

A record is cited by id, never in words, even when the record it cites is still in review: a decision written in one change often rests on a ruling recorded in another change not yet merged, and naming that ruling in a sentence instead drops the trace (iss-2611031731385043). So before the rule refuses an id this tree does not resolve, it asks whether an open pull request's branch on origin carries a record of that id. One that does is a **pending reference**, reported under its own rule id (`prose_citation_pending`, `info`) with the pull request, the branch and the record's path, and never refused: a pending reference holds nothing up when it is written, nor while its record is in review. The release cut is the gate (see the launch chapter's `unlanded-reference` refusal), so no marker is needed and none should be added.

- **How it asks.** `internal/core/pendingref` lists the open pull requests once per run, through the forge's REST pulls listing (`gh api`, which every forge token reads, where a proxy may refuse GraphQL), and reads the record stores in each head that is a branch of this repository (a fork's is not on origin) from the objects this clone already holds, by the resolver's own derivation (`recordid.NewResolverFromPaths`). It never fetches, so a lint has no side effect on the clone; CI's full-history checkout holds every branch, and its record-lint step carries the job's read-only token (`pull-requests: read`).
- **When it asks.** Only for the ids the tree does not resolve, the baseline does not carry and no marker excuses, all of them in one listing. A corpus whose every citation resolves never touches the network.
- **When it cannot answer.** No forge client, a forge that refuses or does not answer, a head this clone has not fetched, or a listing at its two-page limit: each is said in the refusal, which stands. An unread forge never turns a citation of nothing into an accepted one.
- **Who asks.** `cmd/record-lint` registers the lookup (`lint.SetPendingLookup`), and a writer that asks before it writes host prose into a record (`lint.UnresolvedProseCitationsInText`) gets the same answer, so it neither refuses what the gate accepts nor pushes the author to reword. A front door that registers nothing refuses every unresolved id, as before.

The forward-looking marker keeps its first meaning, a record not minted yet, and the cut reports every marker whose records have all reached the tree for removal (`stale_markers`), so the next reader can tell a pending citation from a dead one.

### 1.3 A rule that judges only the lines a change adds

`person_quote` refuses a record line that quotes a person (iss-2611291032489366). Text is judged a paragraph at a time: a run of lines up to a blank line, joined by a space, so a quote the writer wrapped over lines, or a role split across two, is judged whole; a list item, a heading, a table row and a code fence line each start a paragraph of their own, and a finding names the line and column its quotation opens at. The role is the product thinker, the technical facilitator, the person or the retired one-word title for either role that older records still use (docs-lint's `roles/retired-role-word` names it), with the definite article, or PT or TF. Eight shapes are refused. First, the role and, in the same sentence and within 80 characters, a quoting word, then a quotation; a quoting word is a past-tense verb of saying (said, wrote, asked, ruled, replied, answered, put it), asked for, ruling, or a marker (verbatim, word for word, in their, his, her, these or those own words). Second, a clear marker (verbatim, word for word, in their own words, as given) and a quotation, with the role anywhere earlier in the paragraph. Third, a possessive lead: the role's words or own words, then a quotation (in the product thinker's words, the technical facilitator's own words). Fourth, a line opening with their own words (or his, her, in their own words), after any list marker or emphasis, then a quotation. Fifth, a ruling of a date and, within 80 characters, a comma, colon, semicolon or dash and a double-quoted span (ruling CY2 of 2026-10-02, relayed by the interviewer, then the quotation), with no role needed since a ruling is a person's. Sixth, a quotation closed and followed by a verb of saying and the role, or by the role and its verb of saying, whatever words follow, except the role asking for something (asked and then a preposition); the closing mark must be followed by a space or punctuation before the role, so a mark followed straight by a letter, which opens a quotation (a call that prints the words the person said), is left clear. Seventh, a role used as a label, then a colon, an opening bracket or a dash, then a quotation (the product thinker and a colon, PT and a dash, then the quote); here the roles also take the human and the user, with the article, and the product thinker, the technical facilitator and the retired title without it, so a field named person or user stays clear, and a role after a or an (a persona's description) or after to or a verb of asking or showing, asks, shows, prompts or tells in any tense (a role shown something, such as a summary's words or a hook's prompt in brackets), is left clear, unless another role stands earlier in the same sentence within the 160 bytes before it, since one role asking or telling another quotes the first. Eighth, a role's replies or answers (the role's replies or answers, answers or replies from, of or by the role), then quoted items: on the same line through the same tail, or as the list items under a line that ends with them, blank lines and indented continuation lines included, until an unindented line that is not a list item; each item opening with a quotation, its code spans blanked, is refused, and a list of quoted option labels with no role before it passes. The quotation must follow its word closely, after nothing but punctuation, emphasis marks and at most one joining word (that, this, it, as follows, in full); its opening mark is enough, so a quotation of any length is caught. A curly opening double quotation mark opens one anywhere, and a straight double or a single one, straight or curly, opens one only after a space or punctuation and before a character that is not a space, so an apostrophe never does, and nor does the closing mark of a quoted phrase that ends in the role and its verb of saying (to write down what the person said, then the closing mark). Every repetition in the pattern is bounded, so no match runs past about 600 bytes, and a paragraph longer than 64 KiB is judged in 64 KiB windows each starting 4 KiB before the last ends: every match lies whole in some window, and no padding lets one past. The context checks read a fixed 64 bytes before a match, and code spans are paired by termsafe's `CodeSpanPairer`, which lists a paragraph's backtick runs once, so a paragraph costs time in line with its length, however many backtick runs in it never close. What a person said is restated in the writer's own plain words, naming whose it was. The record still holds quotes written before the rule, so the rule judges only the markdown lines a change adds under the record roots and its `extra_roots` (`.abcd/work`), read from `git diff -U0` over the range `-agent-diff` arms, each run of consecutive added lines judged a paragraph at a time as above; unarmed, it judges nothing. The pattern is `lint.PersonQuotes`, which `abcd lint outbound` reads too, so the record gate and the commit-message gate cannot disagree. A line carrying `abcd-lint:allow` passes and ends the paragraph before it, and a code span passes, even across lines, and so does a persona in a closed appositive with the role (a name and a comma before it, and a qualifier opening with a preposition or who and closed by a comma after it), a role spoken to (is asked) before a verb of saying, a present-tense scenario (Given the person writes), an interface label ahead of a role asking for something, an interface label after the words (the line keeps the words, then the label), a record's own words before the role's ruling, and a single-quoted flag or option name with no role near it. A clear marker after the role that introduces a quotation of a record's own text, not the role's words, is refused too; such a line takes the waiver.

## 2. Severity model

Three severities, resolved per rule:

| Severity | Meaning | Effect |
|---|---|---|
| `blocker` | The record or docs must not ship with this finding | Fails the gate: exit 1, CI fails (§3) |
| `warn` | Surfaced for attention, does not by itself mean the record is wrong | Reported, and never affects either tree gate's exit code: a run with warnings and no blocker exits 0 (§3) |
| `info` | Advisory only | Never affects the exit code |

Severity is a per-rule field in the owning JSON config (`.abcd/record-lint.json` or `.abcd/docs-lint.json`). Raising or lowering a rule's weight, or disabling it (`enabled: false`), is a config edit, never an engine change; the config is the authority for its gate's armed set and severities.

## 3. CI integration

Two gates are armed today; the finer-grained tiers below them are design targets, not yet built.

**Armed today.** Both run on every relevant change:

- **`make record-lint`** runs `cmd/record-lint` over the design record, and CI runs it on every pull request, every merge-queue entry and the nightly run of the default branch. It fails the build on any `blocker` finding.
- **`make docs-lint`** runs `abcd lint docs` over `docs/` and the repo root, and CI runs it on the Linux leg. It fails on change-narration in a doc body, a broken relative link, a stray root markdown file, or any other `blocker`-severity rule.

The two tree gates read git-tracked bytes through `internal/core/lint` and honour the severity model in §2. Each exits **blocker → 1, could not run → 2, otherwise 0**: any `blocker` finding exits 1, a lint that could not run (an unreadable config, an engine fault) exits 2, and every other run exits 0, warnings included (`cmd/record-lint`, and `abcd lint docs` in `internal/surface/cli`). The 2/1/0 tri-state, where a blocker exits 2 and a warning alone exits 1, belongs to bare `abcd lint` alone (`internal/core/repolint`), not to these two gates. So a CI job keyed on exit 2 for a blocker would pass a tree full of them: treat any non-zero exit as failure.

**Design targets (not yet built).** These tiers are planned; the record describes them as intent, not as present reality:

- **A staged-tier pre-commit hook** that lints only the files a commit stages and filters findings to the staged lines, so a pre-existing finding on an untouched line never blocks a commit.
- **A changed-lines PR tier** that lints only the lines a pull request changes against its merge base (never a blanket repo scan), so historical files are grandfathered and untouched legacy lines are never retroactively failed.
- **A full-corpus tier** for checks that can only be verified against the whole record (for example a promote back-link between an intent and its source issue, which needs both files in view).

Until those ship, the two armed gates above are the whole of CI's lint coverage: they run over the tracked record and docs on every CI run, not over a staged or changed-lines slice.

## 4. Output format

Each gate prints human-readable findings by default and machine-readable JSON on `--json`. A finding names its rule id, severity, the repo-relative file, the 1-based line, a message, and (where the rule offers one) a remediation fix. The run result carries the findings, the list of skipped rules, and the exit code (§3). The human render adds colour on a TTY; the JSON form is the stable contract for tooling that consumes gate output.

## 5. Adding or changing a lint rule

A rule is added, tuned, or retired by editing the JSON config that owns it — `.abcd/record-lint.json` for the record gate, `.abcd/docs-lint.json` for the docs gate — not by editing this document:

1. Add or amend the rule entry in the owning config, with its pattern or check, its `severity`, and (for a banned token) its message and allowed-context escapes.
2. If the rule needs logic the config shapes cannot express, extend the engine in `internal/core/lint` and wire the new check to a config key, so the armed set stays config-declared.
3. Watch the rule fail on a fixture before it passes, so the gate is evidence-backed rather than an enforcement claim.

The `documentation-auditor` agent (per `01-agents.md`) audits this contract on every disembark: a gate the record names must resolve to a live config entry or engine check.

## 6. Acceptance (the lint contract is itself acceptance-checked)

- **Given** the record names a lint gate, rule, or config, **when** the `documentation-auditor` runs at disembark, **then** the auditor fails if the named gate or rule does not resolve to a live entry in `.abcd/record-lint.json` / `.abcd/docs-lint.json` or a check in `internal/core/lint`.
- **Given** a rule's severity is changed in its config, **when** the owning gate runs, **then** the finding is emitted at the configured severity and the exit code follows that gate's grammar in §3.
- **Given** a planned lint tier that is not yet built (§3), **when** the record describes it, **then** it is written as intent — a design target — rather than in the present tense that would read as shipped.

## References

- `.abcd/record-lint.json`, `.abcd/docs-lint.json`: the armed rule configs — the single source of truth for what each gate checks and at what severity.
- `internal/core/lint`, `internal/core/repolint`: the Go lint engine, and the tri-state exit grammar of bare `abcd lint`.
- `05-prompt-quality.md`: the prompt-quality discipline this contract sits alongside.
- `01-agents.md`: the `documentation-auditor` that audits this contract.
