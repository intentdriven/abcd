---
name: lint
description: "Check this repository against the conventions, every target but outbound: Writes nothing; refuses with exit 2 on an error finding and exit 1 on warnings alone."
argument-hint: "[docs | outbound | site | identity]"
block: agents
user-invocable: false
---

# `/abcd:lint` repo-conformance check

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain lint`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Run the abcd binary's read-only conformance lint for the current repo and
present the result. Bare `lint` and every target but one perform **zero
writes**; `lint site` renders the site into its `--out` directory (default
`site` at the checkout's root, wherever it runs from; a relative `--out` is read
from the working directory) when that directory holds no `index.html`, and
leaves the render there. It reports gaps, it never fixes
them (remediation stays with `/abcd:ahoy install`, which prepares a repository
to the conventions).

`lint` is the one check, with targets. Bare, it runs every target that judges
the repository: the working conventions, the docs (`docs-currency`), the identity
(`identity-positioning`), the outbound policy over every committed file
(`privacy-hygiene`) and, in a repository that declares a site, the site's gates
(`site-gates`, rendered into a temporary directory outside the repository and
removed).
Each target also runs on its own, with its own report: `lint docs`, `lint
outbound`, `lint site` and `lint identity`, below. When the user names a target,
run that one.

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint --json
```

Then summarise the JSON for the user. Its shape is `{ "findings": [ … ],
"skipped": [ … ] }`:

- `findings` — each has a stable `ruleId`, a `severity` (`error` or `warn`), a
  `file` (omitted where a `site-gates` finding names no source span), a `line` on
  content-scanning findings only (`docs-currency`, `privacy-hygiene`,
  `identity-positioning` — path-presence findings omit the key entirely), a `message`, and a `fix`. Group them by severity: report
  `error` findings first (these fail conformance), then `warn` findings
  (advisory). For each, give the `file` (with `:line` when present), the
  `message`, and the `fix`.
- `skipped` — rule ids that did not apply to this repo (e.g. `docs-currency`
  when there is neither a `docs/` nor a `.abcd/docs-lint.json`). Mention them
  as "not applicable", not as failures.
- A target that refuses rather than reports checked nothing, and appears as one
  `error` finding of its rule whose `message` begins ``abcd lint <target>`
  refuses`` and quotes the refusal: a `.abcd/docs-lint.json` `roots` entry that
  does not exist, a configuration or registry that will not load, a site that
  will not render. Tell the user that target checked nothing until the refusal
  is fixed; never call the repo clean over it.

State the outcome plainly: if there are no findings the repo conforms; otherwise
lead with how many errors and warnings there are. The process exit code is the
Conftest tri-state — `0` clean, `1` warnings only, `2` any error — so
`abcd lint` can also gate a repo's CI.

In a terminal, `abcd lint` without `--json` draws a summary: the errors and the
warnings, each broken into groups by what clears them, largest first, with the
command that shows or clears each group on a grey line under it, and the one
command to run next:

      abcd lint

      ✗ Errors    150
         ├─ Local paths          89
         │  abcd lint --show local-paths
         └─ Network addresses    61
            abcd lint --show addresses
      ! Warnings   42
         ├─ Host names           40
         │  abcd lint --show hostnames
         └─ Docs wording          2
            abcd lint docs

      Run abcd lint --show local-paths

The privacy rule's findings are grouped by what the line carries; every other
rule is one group:

| `--show` | Group | Findings | Command under it |
|---|---|---|---|
| `local-paths` | Local paths | `privacy-hygiene`: an absolute local path | `abcd lint --show local-paths` |
| `addresses` | Network addresses | `privacy-hygiene`: an IPv4, IPv6 or MAC address | `abcd lint --show addresses` |
| `hostnames` | Host names | `privacy-hygiene`: a LAN or device hostname | `abcd lint --show hostnames` |
| `secrets` | Secrets | `privacy-hygiene`: a token, key or other secret | `abcd lint --show secrets` |
| `tool-traces` | Session links, footers | `privacy-hygiene`: a session URL or tool footer | `abcd lint --show tool-traces` |
| `not-scanned` | Not scanned | `privacy-hygiene`: a file or scanner that could not be read | `abcd lint --show not-scanned` |
| `docs` | Docs wording | `docs-currency` | `abcd lint docs` |
| `positioning` | Positioning | `identity-positioning` | `abcd lint identity` |
| `site` | Site | `site-gates` | `abcd lint site` |
| `layout` | Folder layout | `three-tier-layout` | `abcd lint --show layout` |
| `router` | Conventions file | `conventions-router` | `abcd ahoy install` |
| `decisions` | Decision records | `decision-durability` | `abcd ahoy install` |
| `other` | Other findings | any other rule | `abcd lint --show other` |

A group counting nothing is left out, and a clean run is one line, `✓ 0
findings`. `abcd lint --show <group>` lists the `file:line` of each finding in
one group; `abcd lint --list` prints every finding as `<glyph> [<ruleId>]
<file>:<line> — <message>` with its fix indented under it, then the rules
skipped as not applicable and a closing count. The summary is never wider than
52 columns; with no colour (a pipe, `NO_COLOR`, `TERM=dumb`) it is the same
text with no escapes. The exit code is the tri-state whichever is asked, and
`--json` is the same payload with or without `--list`; `--show` with `--json`,
`--show` with `--list`, and a `--show` naming no group refuse with exit 2.

## `lint outbound` — judge one piece of outbound text

The sub-verb judges a single artefact rather than the repo: a commit message, a
pull-request body, an issue, a comment, a release note. It applies abcd's
outbound policy — never a live agent-session URL, never a tool's own attribution
footer — and refuses a quotation of a person: the product thinker, the
technical facilitator, the person, the retired one-word title for either role
that older records still use, or PT or TF, given a
quoting word and then a quotation, opened by a curly opening double quotation
mark, or by a straight double or a single one after a space or punctuation and
before a character that is not a space. The text is judged a paragraph at a
time, its lines joined, so a quote wrapped over lines counts, and a long
paragraph is read whole in overlapping windows. Eight shapes count:

- a quoting word (said, wrote, asked, ruled, replied, answered, confirmed,
  agreed, put it, asked for, ruling, verbatim, word for word, in their, these
  or those own words) within 80 characters of the role in the same sentence,
  then a quotation, or a few words later a bracket that opens on one;
- a clear marker (verbatim, word for word, in their own words, as given) and
  a quotation anywhere after the role in the paragraph;
- the role's words or own words, then a quotation (in the product thinker's
  words);
- a line opening with their own words, then a quotation;
- a ruling of a date, then a comma, colon, semicolon or dash and a
  double-quoted span;
- a quotation followed by a verb of saying and the role, or by the role and
  its verb of saying, unless the role is asking for something (asked and then
  a preposition);
- a role used as a label, then a colon, an opening bracket or a dash, then a
  quotation, where the human and the user count as roles too and the article
  may be left off the product thinker, the technical facilitator and the
  retired title, unless the role follows a or an, or follows to or a verb of
  asking or showing (asks, shows, prompts, tells) with no other role earlier
  in the sentence;
- a role's replies or answers, then quoted items, on the same line or as the
  list items under a line that ends with them.

The finding names the line the quotation opens on. What a
person said is restated in your own plain words, keeping its meaning and
naming whose it was; a press release's persona quote, a role spoken to, an
on-screen label, a field and its quoted value, a list of quoted option labels
with no role before it, and a quoted phrase that ends in the role and its verb
of saying pass. It **reports and refuses; it never rewrites the text**,
because the text belongs to whoever wrote it.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint outbound --label pr-body ./body.md
```

It reads the file named as the positional, or standard input when there is none
(or when it is `-`). `--label` names the artefact in the report; `--root` picks
the repo whose `.abcd/config/pii.json` configures the scan (default: the current
directory).

With `--label pr-body` the body is also held to RS004, as CI's issue-resolution
gate holds a pull request: an issue id no `Resolves:` or `Refs:` line declares
is refused (`rs004:undeclared_issue_mention`, at the line it is first named).
An HTML comment outside a fenced block is a warning (`pr-body:html_comment`,
under `warnings` in `--json`) that does not change the exit code: the rendered
page hides it, and every gate reads it whole.

The exit code is the verdict, and it is **not** the parent verb's Conftest
tri-state: `0` the artefact is clean, `1` the artefact is refused, `2` the check
could not run (an unreadable or empty artefact, a degraded scanner config, or a
legacy `~/.abcd` standing beside abcd's home, which stops every verb). Both
patterns are hard-fail, so the tri-state's advisory middle rung has no meaning
here; a caller that branches on non-zero is right either way, and one that
distinguishes must not read "the gate was broken" as a verdict on the text.

With `--json` it emits one document: `label`, `findings` (each with a `kind` of
`harness:session_url`, `harness:attribution_footer` or `person:quotation`, a
`line`, a `column` and a `suggested_fix`), and the `policy` text. The matched span is masked in both
renderings — a CI log on a public repository is public text, so the gate must not
republish the leak it is reporting. A refusal arrives as the exit status alone;
there is no second error envelope on top of the report.

This is the check abcd's own CI runs over every commit message in a pull
request's range and over the pull-request body
(`scripts/check-attribution.sh`).

## `lint docs` — the docs-currency gate (zero writes, zero network)

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint docs --json
```

Then summarise the JSON for the user:

- `nothing_checked` and `warning` — when `nothing_checked` is `true` the lint
  checked nothing and still exited 0: relay `warning` (it says why), tell the
  user nothing was checked, never that the docs are clean, and point them at
  `.abcd/docs-lint.json`. The same warning is printed on stderr.
- `checks` — how many checks the configuration armed (banned tokens plus enabled
  rules). `0` means no rule ran.
- `documents` — how many markdown documents the configured roots hold for the
  per-document rules. `0` means those rules read nothing: the roots are empty or
  hold no markdown.
- `pruned` — the gitignored paths under the roots the lint did not read (a
  cached clone, a build output); a gitignored path is not the repository's
  documentation. Name them, so the user knows the tree was smaller than the
  roots. Absent when nothing was pruned.
- `blockers` — how many blocker findings exist; any blocker fails the gate.
- `findings` — for each, its `File`, `Line`, `RuleID`, `Severity`, and
  `Message`; group them so the user sees what to fix.

The lint enforces present-tense docs: unambiguous change-narration (`previously`,
`formerly`, `renamed from`, `has been replaced`, `we switched`, `to be
implemented`) blocks, while phrases that also describe present state
(`deprecated`, `no longer`, `migrated from`) warn advisorily rather than block.
It also checks that relative links resolve and that no stray markdown sits at the
repo root (it belongs under `docs/`). A file whose links resolve only from
somewhere else, such as a tool-mandated mirror of a root file, is excused from
the link check by listing it in the `links_resolve` rule's `exempt` globs in
`.abcd/docs-lint.json`; `exempt_paths` does not reach the link check. Where
`.abcd/docs-lint.json` arms it (`rules.link_anchors`, which the configuration
`ahoy install` seeds does not), a link's `#fragment` is checked against the
target page's headings by the `link_anchors` rule, which warns rather than
blocks and takes its own `exempt` globs. Point the user at the offending file and
line for each finding, and note whether it is a blocker or a warning.

Where a repo arms them, the citation rules add: footnote markers and definitions
in bijection, every crosswalk table row carrying a footnote, well-formed URLs and
DOIs, refused source domains, and the committed baseline — no cited URL without a
receipt, none recorded broken, none whose recorded final address has drifted from
what the page cites, and a staleness warning past 180 days. Every one of these
reads committed files only; nothing dials out.

The link checks, the footnote and URL rules, and the record lint's
forbidden-synonym check skip a link, footnote or word inside an inline code
span that opens and closes on one line. Below a line that leaves a backtick
open, to the next blank line, the page may pair that backtick with one further
down, so there a use that can report something (a link, a word, a footnote
marker or definition, a cited URL) reads each line both whole, spans included,
and alone, and reports what either reading finds; the line that leaves the
backtick open keeps its spans. These uses, which can make a finding go away,
read each line alone, on every line: a marker that makes a definition count as
referenced, a definition that makes a marker count as defined, a marker that
makes a crosswalk table row count as cited, and a hand receipt for a cited
address, so `abcd docs cite confirm` refuses a URL cited only inside such a
span. The forbidden-synonym check's allow context, and a target page's headings
and anchors, are read from the line as written, as before.

`--release-gate` runs the same lint with one difference: a citation past the
365-day threshold blocks instead of warning. It is for release machinery only —
an ordinary commit is never blocked by the calendar.

In a terminal, `abcd lint docs` without `--json` draws a summary, as bare `abcd
lint` does: the blockers and the warnings (and any notes), each broken into rule
families, largest first (the part of a rule id before its slash:
`present_tense/no-longer` is in `present_tense`), with the command that lists a
family's locations on a grey line under it, and the one command to run next:

      abcd lint docs

      ✗ Blockers  3
         ├─ Links resolve      2
         │  abcd lint docs --show links_resolve
         └─ Stray root docs    1
            abcd lint docs --show stray_root_docs
      ! Warnings  3
         ├─ Present tense      2
         │  abcd lint docs --show present_tense
         └─ Harness            1
            abcd lint docs --show harness

      Run abcd lint docs --show links_resolve

A clean run is `✓ 0 findings` over the number of documents read; a
configuration that arms nothing, roots that hold no document, and skipped
gitignored paths are each a short warning. `--show <family>` lists the
`file:line` of each finding in one family. `--list` prints every finding as
`<file>:<line>: [<SEVERITY> <rule>] <message>` and then the count line, which is
what the verb prints whenever its output is not a terminal, so the gate's log
in CI and in `make docs-lint` names every finding as it always has. `--list`
and `--show` are refused together, and `--show` beside `--json` (exit 2). The
exit code is the gate's whichever is drawn.

If `nothing_checked` is `false` and `blockers` is zero, the docs are
currency-clean.

## `lint site` — say whether what the site build rendered may be published

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint site --out site
```

reads the built output directory and the repository it came from, and runs ten
independent gates. Each reports EVERY failure it finds rather than the first, so
one run is one review round. An output directory with no `index.html` is
rendered first: a caller who has not built yet is asking the same question as
one who has. It writes nothing except that render, and reaches no network.

- `provenance` — every visible word on a composed surface sits inside an element
  whose `data-src` names a repository span that RESOLVES (the file exists, and
  the heading anchor exists in it), or is an interface string, a number, a date,
  a file name or an asset name. The `<title>` and `<meta name="description">`
  carry Identity text with no attribute to name it, and are checked against the
  Identity block rather than skipped; a page that names itself reads
  `<page> · <project>`, and both halves are held up. With `--project` (a
  project site, built by `abcd site build --project`), every `data-src` on
  every page, the record's own pages included, must also name a file abcd
  writes: anything under `.abcd/` but the local tier, or `CHANGELOG.md`. A
  span from `docs/`, `README.md` or any other file a person wrote fails, and
  the interface strings are the binary's own. A project site with no title,
  because it has neither an identity block abcd wrote nor a GitHub origin to
  name it, fails here too. A gate whose `--project` and `.abcd/site.json`
  disagree is refused, both ways.
- `hero` — the rendered hero's eyebrow (the headline: the name and its
  descriptor; with no descriptor, the name and the title; with neither a
  descriptor nor a name, the title alone), tagline, purpose and pitch equal
  the Identity block, read through the same parser the positioning surfaces
  use.
- `banned-tokens` — the documentation lint's banned tokens, over the text every
  composed surface publishes, whichever tree the span came from. The escape is
  read source-side: a token is exempt where the source line it was selected from
  declares it legitimate. Credit is the one place naming a tool is the sanctioned
  use, so a span selected from the acknowledgement file, and the attribution
  page's own authorship data, are exempt from the naming bans — never from
  provenance, which still matches every name against the history that carries it.
- `snippets` — every `abcd …` command the site shows names a command the
  generated CLI reference documents, with flags that reference documents for it.
- `baseline` — an unresolved cross-reference outside the committed ratchet
  fails; a ratchet entry whose reference now resolves is reported as shrinkable
  and fails nothing. Growing is refused, shrinking is invited.
- `mobile` — over every page this build writes, the record rendering included
  (the `/docs/` tree is the documentation generator's own output and is dropped
  before any gate walks it, so no gate here examines it): the viewport
  meta, an overflow container above every table and command block, a max-width
  rule for images in the linked stylesheet (resolved from the served root, which
  is where a root-absolute href points), no picture wider than the content
  column, and no inline fixed width above 390 px. The rendered-overflow audit
  needs a browser and runs in CI.
- `figure-labels` — every text label in a lifted diagram is a phrase on the page
  it illustrates, where the manifest asks for it.
- `base-path` — every root-absolute link a page carries sits under the path
  the site is served below, given with `--base-path` (`/widgets/` for a site
  served at `owner.github.io/widgets/`); the stylesheet the `mobile` gate reads
  is resolved against the same path. At the default, `/`, every root-absolute
  link is inside the site and the gate has nothing to find.
- `link-targets` — every `/docs/` link on a rendered page, the record pages
  under `/record/` included, and every target in the redirect map
  (`site-src/redirects`, served as `_redirects`), names a
  file in the output directory: the path itself, or a directory URL's
  `index.html`. The `/docs/` tree is the documentation generator's, so its half
  is judged only once that tree is in the output; in an output with no `docs/`
  directory those targets are counted in a note and fail nothing. A redirect to
  an absolute URL, or one with a placeholder or wildcard, is not judged.
- `content-policy` — with `--project` only, since a composed site's host
  serves its policy as a header: every page carries exactly one
  `<meta http-equiv="Content-Security-Policy">` in its head, ahead of every
  stylesheet and script it loads, holding the policy abcd's headers file gives
  its route (`/` for the about page, `/record/*` for the record). GitHub Pages
  serves no header a site declares, so a project build writes no `_headers`
  and each page carries its policy itself. A policy in a page cannot refuse
  framing, so `frame-ancestors` is left out of it, and the `nosniff` header has
  no in-page form: a project site on GitHub Pages goes without both. The
  referrer policy the headers declare, `strict-origin-when-cross-origin`, is
  what browsers apply when none is served.

Report the gates that passed, then every finding under the gate that raised it,
each with the file and the `data-src` span a reader's next edit goes to. Exit is
`0` when nothing failed, `1` when something did, and `2` when the check could
not run at all (no composition manifest, an unreadable input). A shrinkable
baseline entry, and the count of `/docs/` targets an output without its docs
tree could not judge, are printed as notes and do not change the exit code.

The fix for a finding is always at its SOURCE — the page, the record, the
manifest or the stylesheet — never in the generated output, which the next build
overwrites.

## `lint identity` — what this repo says about itself

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" lint identity --json
```

emits `{ "block": …, "severity": …, "surfaces": [ … ] }`:

- `block` — the canonical `title` and `tagline`, the optional `name`,
  `descriptor`, `purpose`, `pitch`, and `listing`, and the `file` and `line`
  they are recorded at.
- `severity` — the family's weight, `warn` (the default) or `blocker`.
- `surfaces` — one entry per registered surface: its `id`, the `file` and `line`
  checked, and a `status` of `ok`, `drifted`, `absent` (no such file in this
  repo — not a fault), or `unlocatable` (the file is there but the locator
  matches nothing, so drift would go unseen). A `drifted` entry carries `found`
  (the exact text the surface says), `missing` (which block fields it no longer
  carries), and `canonical` (what the block says it should). A surface whose
  quoted string does not decode in its format is `drifted` with a `reason`
  saying so instead of a `missing` list: its words are never compared, so it
  never reads `ok`.

Report the block first, then any surface that is not `ok`, naming the file, the
line, what it says, and what the block says. It exits `0` even when it reports
drift: this form is a status render, and the gate is bare `abcd lint`. In a
repository with no `.abcd/positioning.json` it refuses with exit 2 and names
`abcd identity init`; relay that as the answer, never as an empty report. A
registry or block it cannot read also exits 2. The proposed correction and the
recording of the block are `/abcd:identity`.

A `privacy-hygiene` finding on a deliberately illustrative line can be waived by
adding `abcd-lint:allow` on that line (the earlier `abcd-audit:allow` spelling is
honoured too). No other rule honours that marker: a `docs-currency` finding takes
the docs-lint engine's own `<!-- docs-lint: allow -->` escape, and the remaining
rules have no line waiver — resolve what they report.

In a repository that armed gitleaks in `.abcd/config/gitleaks.json`,
`privacy-hygiene` also reports each line of a tracked text file that gitleaks
flags, naming the gitleaks rule and never the value. Armed with no gitleaks
binary installed, or with a gitleaks run that fails, it is an error finding
citing that config: install gitleaks, or set `enabled` to `false`.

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
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain lint` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd lint [--list | --show <group>] [flags]`
  - An example call is `abcd lint`.
  - What usually follows:
    - `abcd lint docs`, to read the docs findings alone.
    - `abcd land`, once nothing is left to fix.
- `abcd lint docs [--list | --show <family>] [flags]`
  - An example call is `abcd lint docs`.
  - What usually follows:
    - `abcd docs cite refresh`, when a citation finding names a stale baseline.
- `abcd lint identity [flags]`
  - An example call is `abcd lint identity`.
  - What usually follows:
    - `abcd identity render`, to see the correction for a drifted surface.
- `abcd lint outbound [FILE] [flags]`
  - An example call is `abcd lint outbound pr-body.md`.
  - Nothing usually follows: a clean text is posted where it was written for; no abcd command follows it.
- `abcd lint site [flags]`
  - An example call is `abcd lint site`.
  - What usually follows:
    - `abcd site build`, to render the website again after a fix.
<!-- /generated -->

**User input:** $ARGUMENTS
