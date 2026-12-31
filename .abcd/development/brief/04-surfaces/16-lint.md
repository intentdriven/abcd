# `/abcd:lint` — Check Repo Conformance

Find out whether a repository actually follows the working conventions, without
changing anything and without reading the conventions yourself. One command
returns a graded list of what does not conform, each finding naming the file,
the reason and the fix, so the technical facilitator can decide what to repair and in what
order.

It is **read-only** but for one target: bare and every other target perform
zero writes, and the site target renders the site into its output directory when
that directory holds no `index.html`, and gates what it rendered
([`22-site.md`](22-site.md)). Remediation stays with the install's preparation
workflow ([`01-ahoy.md`](01-ahoy.md#preparing-a-repository-the-host-run-half-of-the-install))
and the technical facilitator. It answers a different
question from `/abcd:ahoy`: `ahoy` reports whether the *tool* is installed and
configured for a repo; `lint` reports whether the *repo* conforms. Two
questions, two verbs.

The verb applies rules about form, which adr-40's vocabulary names a lint;
`/abcd:audit` stays reserved for itd-16's hash-chain fidelity surface.

**One lint, with targets** (itd-2609212130136102). "Check this repository" has
one verb. Each target runs one check on its own, with its own report and exit
code, and the table below lists them: the docs-currency gate
([`10-docs.md`](10-docs.md)), the website's gates ([`22-site.md`](22-site.md)),
the identity report ([`19-identity.md`](19-identity.md)), and the judgement of
one piece of outbound text (below). Bare, the verb runs every target that
judges the repository, each as one rule of the set below: the docs through
`docs-currency`, the identity through `identity-positioning`, the outbound
policy over every committed file through `privacy-hygiene`, and the site
through `site-gates`. A target that refuses rather than reports (a docs-lint
`roots` entry that does not exist, a configuration or registry that will not
load, a site that will not render) checked nothing, so its rule raises one
`error` finding naming the target and quoting its refusal, and the bare run
exits 2 as the target alone does, never `0` over a check that never ran
(iss-2610100649479892). The outbound target alone stays out of the bare run,
because its subject is text the caller hands it, not the repository. The verbs
that WRITE stay under the docs, site and identity verbs: The citation
baseline, the doc-fidelity review's receipt and drafted edits, the site render
and setup, and the recording of the identity block.
Two judgements stay there too, outside the bare run: The docs verb's
doc-fidelity gate ([`10-docs.md`](10-docs.md)), and the identity verb's render,
which prints every drifted surface's correction and writes nothing
([`19-identity.md`](19-identity.md)). The docs and site verbs' former check
sub-verbs are unknown commands, and the identity verb, bare, counts the
surfaces in step with, adrift from and absent from its block, naming the render
when one is adrift; it lists its sub-verbs only outside a checkout, or where no
block is recorded or the block cannot be read.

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
| `docs` | lint | shipped |
| `identity` | lint | shipped |
| `outbound` | gate | shipped |
| `site` | gate | shipped |

The staged `chain` and `lifeboat` verbs belong to the **reserved** `/abcd:audit`
surface (itd-16's hash-chain fidelity checks, registered in
[`02-constraints/04-naming.md`](../02-constraints/04-naming.md)), not to the
conformance lint.

The site target is the `gate` bucket because its exit is the release job's
publish decision: `1` on any failed gate, `2` when the check could not run. The
docs target is a `lint` whose blocker findings fail the commit gate, and the
identity target a status render that exits `0` even when it reports drift.

The outbound check is the `gate` bucket rather than `lint`, and the distinction is
the one adr-40 draws: the parent REPORTS on a repository and leaves the decision
with a human, while this one is wired into CI to make a binary pass/fail decision
about a single artefact. Its subject differs too — the parent's subject is this
repository, the sub-verb's is a piece of text the caller hands it — which is why
it takes the root for the scanner configuration explicitly rather than inheriting
the parent's.

## The outbound-policy gate

The outbound policy (`scanner.OutboundPolicy`, AGENTS.md § Attribution and
acknowledgements) bans two shapes from public text: a live agent-session URL and a
tool's own "generated with" attribution footer. Every surface that judges that
class reads one definition — `scanner.HarnessLeakPatterns`. Some judge text that
is already committed or already stored (the store-before-commit redactors,
`abcd lint`'s `privacy-hygiene` rule, the record/docs `harness_leak` rule).
This verb is the one front door that judges a given text BEFORE it is public.
abcd's own paths run the same check (`scanner.CheckOutbound`) too: the shell
guard's `forge-text-outbound` rule judges a `gh pr` or `gh issue` command's text
before it posts, and the land pull-request body, the release ingest and the
claim's forge messages are judged before they are published; the implement
loop's land step scrubs its title and body before it posts and runs the check
over the body the forge then holds.

It refuses; it does not rewrite. `scanner.ScrubOutbound` is the rewrite direction
and remains without a front door by design (spc-45 scopes a forge client out): a
scrub is right for a routine sanitising text it is about to post, and wrong for
text a person already wrote. `scanner.CheckOutbound`, which backs this verb, has
no text return at all, so the door cannot become a rewriter by a later edit.

It reports only the harness-leak class, where the scrub masks everything the
scanner finds. Masking more than the policy names is free; REFUSING more than it
names is not — this runs as a required check over every commit message of every
pull request, so each extra class is a new way to go red on text that breaks no
stated rule, and a gate that reds on the innocent is a gate somebody switches off.

The verb adds one class of its own beside `scanner.CheckOutbound`'s, a stated
rule: no record and no commit message carries what a person said as a quotation
(iss-2611291032489366). The text is judged a paragraph at a time, its lines
joined, so a quote wrapped over lines is judged whole, and a paragraph longer
than 64 KiB is judged in overlapping windows. A `person:quotation` finding,
exit 1 at the line the quotation opens on, is any of eight shapes, the role
being the product thinker, the technical facilitator, the person, the
retired one-word title for either role (older records still use it) or PT or
TF, and a quotation opening with a curly opening double quotation mark, or
with a straight double or a single one after a space or punctuation and before
a character that is not a space:

- the role and, in the same sentence and within 80 characters, a quoting word
  (said, wrote, asked, ruled, replied, answered, confirmed, agreed, put it,
  asked for, ruling, verbatim, word for word, in their, these or those own
  words), then a quotation, or within 40 characters more of the clause an
  opening bracket with a quotation straight inside it;
- a clear marker (verbatim, word for word, in their own words, as given) and
  a quotation, with the role anywhere earlier in the paragraph;
- a possessive lead, the role's words or own words, then a quotation;
- a line opening with their own words, then a quotation;
- a ruling of a date and, within 80 characters, a comma, colon, semicolon or
  dash and a double-quoted span;
- a quotation followed by a verb of saying and the role, or by the role and
  its verb of saying, unless the role is asking for something (asked and then
  a preposition);
- a role used as a label, then a colon, an opening bracket or a dash, then a
  quotation, the roles here also taking the human and the user, and the
  product thinker, the technical facilitator and the retired title without
  their article (a role after a or an, a persona, or after to or a verb of
  asking or showing such as asks, shows, prompts or tells, a role shown
  something, is left clear, unless another role stands earlier in the
  sentence, since one role asking or telling another quotes the first);
- a role's replies or answers (the role's replies, answers from the role),
  then quoted items, on the same line or as the list items under a line that
  ends with them.

Its fix is to restate it in the writer's own plain words. The
pattern is `lint.PersonQuotes`, the one record-lint's `person_quote` rule
reads; the internals chapter on lint states its limits. A press release's
persona quote (said Iris, a product thinker), a persona in a closed appositive
with the role, a role spoken to, an on-screen label, a code span and a quoted
phrase that ends in the role and its verb of saying (the closing mark straight
after the verb opens nothing) pass, and so does a label such as a status
field and its quoted value, or a list of quoted option labels with no role
before it.

**Why it exists in Go rather than as a regex in the CI gate.** The footer half was
already gated by `scripts/check-attribution.sh`'s `GENERATED_RE`; the session-URL
half was gated nowhere at all, and one reached three commit messages and two
pull-request bodies of a managed public repo (iss-2609061438431625). It could not
follow the footer into the shell gate: the detector is a pattern plus an OPACITY
CLASSIFIER, and that classifier is a conjunction — a UUID, or a token carrying
both a digit and an upper-case letter, or a long lower-case hex run — which POSIX
ERE cannot express. The pattern without the classifier flags every page written
about session handling, including this repository's own research notes. The shell
gate therefore calls this verb, and there is still one definition of the class.

Exit codes are `0` clean, `1` the artefact is refused, `2` the check could not
run. That is deliberately NOT the parent's Conftest tri-state: both patterns are
hard-fail, so the middle rung has no meaning, and the distinction that matters to
a gate's caller is instead between a verdict and a check that never happened.

## What the answer looks like

The exit code is the decision, and it is Conftest's tri-state: `0` clean, `1`
warnings only, `2` any error. That is the shape a CI job can branch on without
parsing anything.

In its plain form, the verb prints a summary: the errors and the warnings,
each broken into groups by what clears them, largest first (the privacy rule's
findings split by what the line carries: local paths, network addresses, host
names, secrets, session links and footers, files not scanned; every other rule
one group), with the command that shows or clears each group under it and the
one command to run next. A narrowing flag lists one group's `file:line`
locations; the full listing is the doctor-style report: a severity glyph, the rule id,
`file:line`, the message, and the fix indented under it, closing on a count.
The JSON form emits `findings` and `skipped`. Each
finding carries a stable `ruleId`, a `severity` (`error` or `warn`), a `file`
(omitted where a `site-gates` finding names no source span), a `message`, a
`fix`, and a `policyInfo` rationale.

Two details a consumer needs. `line` is `omitempty` and tracks the individual
finding rather than the rule family: a finding that names a scanned line carries
it, and one that names a whole file carries none, so a consumer keys on the
field's presence and never on the rule id. And `skipped` names rules whose
enablement condition was not met (a docs rule in a repo with no `docs/`), so a
not-applicable rule reads as skipped rather than as passed or failed.

The verb can lint a repo other than the current working directory.


**No gate in this repository invokes bare `abcd lint`.** The v1 rule set backs
onboarding and runs when a human types it; wiring it into CI is a separate
decision, tracked as iss-2608231000561060. Three of its targets are gated:
the docs target runs in the `docs-lint` make target and in CI, the site target
in the `site-render` make target and in CI, and the outbound target in the
commit-msg hook, `scripts/check-attribution.sh` and CI's attribution workflow;
the identity target runs in no gate.

## The v1 rule set

| id | severity | checks |
|---|---|---|
| `three-tier-layout` | error | `.abcd/development/` and `.abcd/work/` present as directories on disk; `.abcd/.work.local/`, when present, gitignored, which is the rule's one committedness assertion; no local-tier artefacts (`NEXT.md`, `scratch/`, `logs/`, in any case) directly in one of the two shared tiers or at the `.abcd/` root, and no `NEXT.md` at any depth in a shared tier |
| `conventions-router` | error | `AGENTS.md` present at the repo root |
| `decision-durability` | warn | a committed `.abcd/work/decisions/` folder, one file per decision; a repository keeping only a frozen single `DECISIONS.md` log is warned that a new decision has no folder to go to, naming the install that lays one, and its log is never asked to change; decisions not living only in the gitignored layer |
| `docs-currency` | warn | reuses the docs-lint engine where `docs/` exists or `.abcd/docs-lint.json` does (its roots need not include `docs/`), and says so where it cannot: a repo with a `docs/` tree but no docs-lint configuration raises a warn against `.abcd/docs-lint.json`, and the docs target's refusal (a configuration that will not load, or one the engine refuses, such as a `roots` entry that does not exist) is an `error` finding against it, rather than passing quietly |
| `privacy-hygiene` | error (network-identifier findings mapped from a scanner `warn`/`info` land as `warn`, and so do the two not-scanned findings: a file over the cap, and one that could not be opened) | three leak classes on any tracked text line: absolute local paths in committed files, real network identifiers, and the harness-leak pair the outbound policy bans everywhere (a live agent-session URL, and a tool's own "generated with" footer). The fix names reserved documentation values (RFC 5737/3849/2606/7042, or a persona-derived device name), and an `abcd-lint:allow` line waiver is honoured (the `abcd-audit:allow` spelling too). Each line is read as written and in the scanner's decoded spellings of it (`scanner.DecodedViews`: its percent and JSON-escape views), so a home path, an address or a harness-leak shape written behind an escape in a JSON fixture, export or transcript is the finding its plain spelling is; the waiver is read on the line as written, and the record/docs `harness_leak` rule reads the same spellings. The network severities come from the merged scanner configuration, so a repo that raises one in `.abcd/config/pii.json` is honoured, and an override that cannot be read is itself an `error` finding saying the scan fell back to the built-in severities. A four-part dotted number is read as a section number, not an address, only where a section word or sign stands directly before it, its parts have one or two digits, and the number is followed by the end of the line, by a space (whatever comes after the space), or by closing punctuation and then one of those two; the rule sits in the shared network patterns, so every scan and redaction that runs them reads it the same way. Two findings report what was *not* read rather than a leak: a tracked text file over the 4 MiB scan cap, and one that could not be opened. Binary files are skipped silently. In a repository that armed gitleaks (`.abcd/config/gitleaks.json`), each line of a tracked text file gitleaks flags is an `error` finding naming the rule, never the value; an armed gitleaks with no binary installed, or a run that fails, is an `error` finding citing that config |
| `site-gates` | warn | where `.abcd/site.json` declares a site: renders it into a fresh temporary directory outside the repository, runs the website's gates over it (the site target's, [`22-site.md`](22-site.md)), and removes it, so the lint still writes nothing in the repository. Each gate failure is one finding, filed against the source span it names; a project site (`.abcd/site.json` in project mode) is gated on its own route; a composition that cannot be rendered is the site target's refusal, an `error` finding against `.abcd/site.json` rather than an aborted lint. Gate failures are warn, as `docs-currency` is, because the authoritative gate is the site target's exit 1 and re-raising it as an error would double-gate one check |
| `identity-positioning` | warn | every registered surface still carries the canonical identity block's tagline (and pitch, where required), and every registered surface can still be found: a surface whose locator matches nothing is its own finding, because drift there would go unseen. A registry or identity block that cannot be read is the identity target's refusal, an `error` finding whatever the family's severity, rather than a pass. Gated on `.abcd/positioning.json` being present on disk, and per-repo upgradeable to `error` (see [`19-identity.md`](19-identity.md)) |

## How it is built

The engine (`internal/core/repolint`) adapts its id/severity/where/fix/policy
vocabulary from repolinter's rule-object schema, with severities
`error|warn|off`. That is a different vocabulary from the record-lint engine's
(`internal/core/lint`) `blocker|warn`, and the difference is resolved at the
boundary of each rule that carries a foreign vocabulary in, so the engine itself
only ever sees one: `docs-currency` maps the record-lint findings it reuses, and
`identity-positioning` maps the positioning registry's `blocker` onto `error`,
which is why the table above can offer a per-repo upgrade.

The `abcd-lint:allow` / `abcd-audit:allow` line waiver is defined natively in
the privacy rule. Rules are declarative data behind a rule-loader seam, and
output is serialised behind a seam that makes a later SARIF export additive. No
new dependency.

## References

- Plugin command: [`commands/lint.md`](../../../../commands/lint.md)
- Design record: [`plans/2026-07-13-abcd-audit-verb.md`](../../plans/2026-07-13-abcd-audit-verb.md)
- Intent: [`itd-85`](../../intents/drafts/itd-85-audit-verb.md)
- Onboarding consumer: [`01-ahoy.md`](01-ahoy.md#preparing-a-repository-the-host-run-half-of-the-install)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd lint`

Sub-verbs: `abcd lint docs`, `abcd lint identity`, `abcd lint outbound`, `abcd lint site`.

| Flag | Type |
|---|---|
| `--list` | bool |
| `--root` | string |
| `--show` | string |

### `abcd lint docs`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--config` | string |
| `--list` | bool |
| `--release-gate` | bool |
| `--root` | string |
| `--show` | string |

### `abcd lint identity`

Sub-verbs: none.

Flags: none.

### `abcd lint outbound`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--label` | string |
| `--root` | string |

### `abcd lint site`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--base-path` | string |
| `--out` | string |
| `--project` | bool |

<!-- surface-appendix:end -->
