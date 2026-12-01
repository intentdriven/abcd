# `/abcd:site` — The Website as a Rendered Surface

A project website drifts from the project. The tagline on the landing page is a
version behind, the install snippet no longer matches the CLI, a statistic was
true last quarter. `/abcd:site` removes the drift by removing the second copy:
every sentence the site publishes is a span of a repository file, selected by path
and heading, and a gate refuses to publish text that is not
([adr-47](../../decisions/adrs/0047-abcdev-app-rendered-from-this-repository.md)).

What that costs the product thinker: a sentence that would improve the site has to be
written into `docs/` or the record, where it must also read true on the forge.
What it buys: the site cannot say anything the repository does not, and nobody has
to remember to update it.

The bare form is **strictly read-only**: it reports what the repository has
declared and what the output directory holds. The build is the render, and it writes
inside the directory it is given, and outside it only the missing-label completion
of the interface-string file (below). The check that gates a rendered tree is the site
target of the one lint ([`16-lint.md`](16-lint.md), itd-2609212130136102): it
renders first when the directory holds no `index.html` — the one write path
besides the build, confined to the same directory. Bare `abcd lint` runs the
same gates as its `site` rule, over a render in a temporary directory outside
the repository.

It answers a different question from `/abcd:launch`: `launch` prepares what a
release ships to users who install the binary; `site` prepares what a reader sees
who never installs anything. The cadence that connects them is
[adr-48](../../decisions/adrs/0048-website-deploys-on-release-not-on-merge.md)'s:
production renders from the tag, with the released bytes.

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
| `build` | — | shipped |
| `setup` | — | shipped |

## Setting up a managed repository's site

Setting up takes a repository abcd manages from the checkout to a live address
(itd-2609061543533170). It refuses a folder abcd does not manage, and works in
three stages, each reported whether or not the next one runs.

**The repository.** It writes the composition declaration, derived from the
recorded identity block and the documentation's front page (it refuses, naming
the step, where either is missing); the site's static inputs under `site-src/`,
copied from abcd's own; a workflow that renders the site from each published
release with abcd's checksum- and attestation-verified binary and deploys the
rendered archive from a second job; and the provider's host configuration. The
composition and the static inputs are the repository's own once they exist, so
a later run keeps them as they are, with one exception
([adr-2609301720596683](../../decisions/adrs/2609301720596683-abcd-adds-a-missing-site-label-to-an.md)):
an interface-string file that lacks a label the allowlist declares, because it
was written before the label existed, gains that label with abcd's own words
for it, and the run names each added label. Nothing the file already says is
rewritten. The workflow and the host configuration are
abcd's: a copy that differs refuses the whole run, with nothing written and
no remote change attempted, unless the run is told to replace it.

**The forge.** Two deployment environments, one for the render and one for the
deploy, each admitting only the default branch, created
through the forge's API as the person running the verb. A missing `gh` is
offered for install on the same terms as the remote apply's: explained, and
installed only on a yes typed at a terminal, never on the pre-given yes; a
declined offer leaves the environments uncreated, with the command in the
notes. The default branch is
the one the forge names for the repository, and it is also the branch the
workflow gates on; only when the forge cannot answer does the checkout's own
stand in, and the report's notes say so. An environment that
already exists is never rewritten, because the forge's environment write
replaces its whole protection set, required reviewers included: one on named
rules and no rule beyond the default branch's gains that rule if it lacks it,
and one that admits more, through its protection mode or a rule of its own such
as branch `*` or a tag rule, is reported `unrestricted`, with restricting it
named as a step ahead of any secret step. Every render and deploy runs on the
default branch: A release published by hand runs only a relay job, which starts
the workflow there with the release's tag. The render renders a release
only when the default branch holds its commit, and the deploy takes the host
configuration from the default branch, never from the release's tag.

**The host.** With a hosting credential on this machine, the provider adapter
creates the host, routes the custom domain to it and reports the live address.
Without one, the stage stops and says what remains (the `github-pages` provider needs none: it acts through the forge as the person running the verb): store the credential through the credential
walkthrough at `ahoy`, which verifies it with the provider's own account read
before it keeps it, and re-run, or create the host in the
provider's console.

Both remote stages write only after a confirmation that names each change, and
an unanswered run declines them. The deploy environment's secrets are never
set by abcd, because the value would pass through it: the verb reads which
secret names are present and prints the exact command for each one that is not.
The credential is read by name through the credential store and never written
into the repository or the report, which names only the credential's name. A second run over an unchanged repository and host
writes nothing and says so. Two providers ship, behind an adapter seam
([`05-internals/02-adapters.md`](../05-internals/02-adapters.md#hosting-providers)).

**A site already live.** A provider that acts through the forge is read before
anything is asked or written. Where the repository already publishes a site
there and does not yet hold the workflow setup writes, that site is someone's,
and setup publishes over it only on a yes to a question naming it, by its
address and how it is built: the workflow would replace it at the next release.
A no, or a run nobody answers, declines with nothing written and nothing remote
changed. The pre-given yes never answers it: a run that carries it refuses
before anything is asked or written, naming the site, unless the run is also
told to replace an existing site. That switch is the answer given in advance,
and publishes over the live site without asking.

## A project's own site

The second provider publishes a managed repository's site on the project's own
GitHub Pages, built by the project's own workflow at each release
(itd-2610091010348892). Such a site renders only what abcd already writes to the
repository, as its single source, as the product thinker ruled on 2026-10-15. A
project's hand-written documentation is read on GitHub, and nothing is written
for the website.

So setting one up writes two files and no more: the site's settings, holding
the publish switch and no composition, at `.abcd/site.json`, and the workflow,
at `.github/workflows/site.yml` (or, beside a composed site, the two files
named below). The interface words,
styles, scripts and content policy ship in the binary, and the workflow builds
and gates with the project flag, so the repository carries no site sources.
GitHub Pages serves no header a site declares, so each page carries its
content policy as an element in its head rather than in a `_headers` file, and
the gate holds every page to it. A policy in a page cannot refuse framing, and
`nosniff` has no in-page form, so a project site goes without those two.
The landing page is an about page derived in code, from four parts in this
order, each rendered only where the repository holds it: the identity block
(only when abcd writes the file it lives in: one under `.abcd/`, outside the
local tier),
the brief's opening (the first section of the brief skeleton,
`01-product/01-press-release.md`), the press releases of the newest shipped
intents whose audit was met, newest id first (a timestamped id carries when
abcd minted it, and an ordinal one sorts before every timestamped one), and the
release list in `CHANGELOG.md`. Without an
identity block the page is headed and titled by the repository's name on
GitHub. A repository holding none of the four is refused at setup and at build,
since its site would be empty. The repository's address and name come from the
origin remote alone, never from the package manifest, which is a person's file.
The record pages are built exactly as for any site, from the record's lint
configuration or, where a managed repository carries none, from abcd's standard
layout under `.abcd/development/`. The issue ledger is always read, so an
intent's typed link to an issue resolves, and an issue is published only where
the settings opt in with `"record": {"issue_ledger": true}`. The references
page and every picture are left out, because each comes from a person's own
files rather than from what abcd writes (pictures: iss-2610150529485165).

A project site shows nothing read from git history either, and its build does
not read it. Who wrote a commit, what model it declared, how many commits there
are and when any of them landed are git's record, not abcd's, so the
contributors page, the timeline, the health page's authorship checks and
record.json's authorship, history and per-record git dates are all left out,
and a record is dated by its own frontmatter alone.

The gate holds the line: on a project site, a rendered span whose source file
abcd does not write fails the site's gate, on every page, the record's own
included, and so does a site with no title.
Files under `.abcd/` (but the local tier) and `CHANGELOG.md` are abcd's; `docs/`,
`README.md` and every other file are not. The build and the gate name the route
explicitly, by the project flag, and refuse settings of the other shape: a
composed build of a project site's settings, and a project build whose settings
are a composition.

**Beside a composed site.** A repository can keep a composed site and a project
site at once, as abcd's own does (itd-2610142145236613): its documentation
composed for its own host, and its record built on the project route onto its
GitHub Pages. The two cannot share one file, so where `.abcd/site.json` holds a
composition, setting up a project site writes its settings to
`.abcd/project-site.json` and its workflow to
`.github/workflows/project-site.yml`, beside the composed site's own, and
leaves the composed site as it is. The project route, build and gate alike,
reads `.abcd/project-site.json` first, and refuses it unless it holds a project
site's settings; only where that file is absent does the route read
`.abcd/site.json`, and the refusal of a composition applies to that file then.
The composed route never reads the file beside it, so a composition is never
taken for a request for a project site: the route stays declared, never
inferred. abcd's own composed site is not a project site: it renders its
documentation and stays as it is, and its record's project site is kept beside
it.

**A record built elsewhere.** A composition can name the address its record is
built at instead, in `"record": {"elsewhere": {...}}`: an https directory URL,
the project route's Pages address for abcd's own. The declaration carries two
switches, each off until it is turned on, and each one committed change
(spc-2610142146250176). With both off, the site builds exactly what it built
before. Forwarding on, the build adds to the redirect map a 301 from each of the
record's addresses (`/record`, `/record/` and every page below it, and
`/record.json`) to the same path at that address; the host keeps the query
string. Narrowing on, the build writes none of the record's pages and no
`record.json`, every link it draws into the record names that address, and the
gate measures no reference ratchet, which the record's own site measures. The
contributors and references pages stay, as pages of the documentation site,
because the project route builds neither (dcn-2611201438402486). The record's
other keys stay as they are while narrowing is on, so turning it off restores
the record unchanged. A project site's settings name no such address. abcd's
own composition names its Pages address with both switches off; the cut-over
turns each on, in its order, on the person's word.

## The page set

Every repository gets pages from the same closed set. Seven of them carry a
switch in the composition declaration's `pages` block: the landing page (`/`),
the record explorer (`/record/`), one page per record
(`/record/<type>/<id>/`), the relationship graph (`/record/graph/`), the
timeline (a panel on the explorer's own page, `/record/`), the glossary
(`/record/glossary/`, with a page per term beneath it) and the record health
page (`/record/health/`, its switch named `status`). The block switches pages off and cannot add one. A page
switched off takes its navigation entry and every link to it with it, and
switching the explorer off takes every explorer page. The landing page and the
record pages carry the site, so a declaration switching either off beneath the
explorer is refused.

The rest of the set has no switch of its own. Each is an explorer page, gone
when the explorer is switched off, and each is built only when it has
something to show:

- the foundations page (`/record/foundations/`), where the record keeps a
  principle or an intent that states a discipline;
- the development page (`/record/development/`), where the record publishes a
  record that moves, anything but a principle or a discipline;
- the decision log (`/record/decision-log/`), which is opt-in: it and a page per
  decision exist only where the settings carry `"record": {"decisions": true}`
  and the record holds a decision, as an issue's page exists only under
  `"record": {"issue_ledger": true}`;
- the contributors page (`/contributors/`), on every site but a project site;
- the references page (`/references/`), where the bibliography holds an entry,
  and never on a project site.

The record health page, `/record/health/`, takes no name from the word status,
which names `abcd status`, the view of announcements, reservations and release
cuts on the shared remote (dcn-2610271112330536). It opens with the
Now / Next / Later block the bare `abcd` board carries
([`08-abcd.md`](08-abcd.md)), rendered from the same read
(`internal/core/statusblock`): three panels, each row an intent's id linked to
its record page, its title, what places it there, and the release it targets
when it names one (the `status.target` label), with Next and the head
in the pick order the board reads them in. The site build reads the
implement loop's state file for Now's lane rows through the reader its front
door hands it, the loop's own, and a build with no state file, as a release
build has, shows Now as the head alone. The site build hands in no peers
check, so its head, unlike the board's, does not pass over an intent another
checkout on the building machine holds. The block keeps its internal name,
status: the `status` labels in `ui.json`, the page's `status` switch in the
`pages` block and the `statusblock` package that reads it, because the page
shows none of those names.

The documentation tree under `/docs/` is not among these pages: the docs build
writes it beside them. The composition declaration's `docs` block says it is
there, so the header's Docs entry and every link that reaches a documentation
page's route appear only when that block names the docs index. Without it, a
link to a documentation page goes to the forge's view of the file, like a link
to any other file the site has no page for.

## The single-source rule

No text is written for the website. The only words the generator may add are the
interface strings in its own allowlist file, plus numbers, dates, file names and
asset names.

Two mechanisms keep that from being a promise nobody can check. Every rendered
block carries a `data-src` attribute naming the file and heading it came from, so
each block names its own source in the markup. And the interface-string file is
decoded against a closed struct with unknown fields refused, so a word added there
which no field reads fails the build rather than reaching a reader unreviewed.
A label the struct declares and the file leaves blank fails the build by name. A
label the file does not carry at all, which is how a file written before that
label existed reads, is added to the file by the build and by setting up, with
the words abcd's own interface-string file gives it: each added label is named
on standard error, before the error when the build then fails, every byte
already in the file stays, and a file carrying a
key no field reads is left untouched and refused as before. The render the
site gate makes of an empty output directory writes only inside that directory,
so it never completes the file and refuses an incomplete one by name
([adr-2609301720596683](../../decisions/adrs/2609301720596683-abcd-adds-a-missing-site-label-to-an.md)).

Every picture is a committed asset under `docs/assets/img/`, referenced from a
docs page like any other image. SVGs are inlined so their colours follow the
reader's theme; rasters are copied verbatim. The build never draws.

## Behaviour

Bare, the verb reports what is declared and what the last build left. The build
renders into `./site`, and can stamp the render as an unreleased preview at this
commit; the lint's site target gates the rendered tree and exits 1 on findings.

Both write paths can be pointed at a different directory, and the bare board
reports on whichever directory it is pointed at.

The build stamp is injectable in all three of its parts — version, commit and date
— so a caller that knows better than the defaults can say so. That is what keeps
the render free of a clock read, and what lets a test pin the whole export byte for
byte. The preview stamp is for an untagged tree: it renders the word `unreleased`
with the commit in place of a version, the record export marks itself a preview,
and pinning a version alongside it refuses.

A build into a non-empty directory purges it only when the tree carries the build
marker a previous build of this repository wrote and git tracks nothing in it, and
refuses loudly otherwise. The build cannot remove a directory it did not write, so
a repository that commits its built site is refused and must be pointed at an
untracked output directory, and a tree with no root commit has no identity a marker
could name, so its non-empty output is emptied by hand. An output path with a
symlink at its leaf or at an ancestor inside the checkout, the repository root or a
directory containing it, and any directory holding `.git` are refused before
anything is read; the bare board reports the same refusal instead of counting
through it.

The build reads the repository and nothing else — no network at any point. Its
inputs are the composition declaration and the interface-string allowlist; the
record itself, read through the record-lint engine's own frontmatter scan so there
is one parser rather than two; the bibliography and the glossary through their own
parsers; one pass of git history; `CHANGELOG.md`; the two prose files whose
text the site publishes, which are the acknowledgements at the root behind the
references page and the authorship section of the contribution guide in `.github/`
behind the contributors page;
and `docs/` with its committed assets. It writes the landing page; the record
explorer, which is its own page (`/record/`), a page per record, and whichever
of the relationship graph (`/record/graph/`), the foundations page
(`/record/foundations/`), the development page (`/record/development/`), the
decision log (`/record/decision-log/`), the record health page (`/record/health/`) and
the glossary (`/record/glossary/`) the page set builds; the contributors page
(`/contributors/`) and the references page (`/references/`) where the page set
builds them; the machine-readable
record export, the install script from its committed template, the redirect and
header maps, the stylesheets and scripts, every referenced raster, and its own
build marker. The one write outside the output directory is the missing-label
completion of the interface-string file above, made only when a declared label
is absent. Nothing else, nowhere else.

One input reaches past the durable record into the working tier, and it is off
unless a repository asks for it. The composition declaration carries an
issue-ledger switch: turned on, the explorer publishes the issue records
alongside the record families the site always reads, and the bare board reports
in a line of its own whether the ledger is published. Left alone, it is not, so a
repository publishes its working tier only by deciding to.

The explorer includes a **glossary page set** and the term links that reach it: the
first use of a glossary term on a record page is a link to that term's entry, and
only the first. A use inside a code span, a heading, a link already there, or on
the term's own entry page is left exactly as the record wrote it. Both halves are
graceful absences: a repository that keeps no glossary gets no pages, no navigation
entry and no links.

## The gates

The lint's site target runs ten independent gates over a rendered tree and reports
every failure rather than the first: provenance, hero drift against the identity
block, banned tokens over composed text, `abcd …` snippets against the generated
CLI reference, the unresolved-reference ratchet, the static mobile checks, the
loop-figure labels, the base path of every root-absolute link, the link
targets (every `/docs/` link on a rendered page, the verbatim record rendering
included, and every redirect target names a
file in the built output), and, on a project site, the content policy each
page carries in its head. The ten are named once in the code that runs them, and the
check's report prints each name as it runs it, passing or failing.

Scope follows adr-47 decision 3 exactly. Composed surfaces are the landing page and
every manifest-selected span; the verbatim record rendering is exempt from the
composed-text gates, though the link targets, which judge where a link lands rather
than its words, read its `/docs/` links too; and the
attribution escape is a verification, so a name on the contributors page must match
a trailer, or a bot or tool author, that git actually carries. The page names no
person: the human authors are a count of people and of their commits
(adr-2610291037481588), so a person's name there fails the check. The externally-generated docs tree
is dropped from the page walk before any gate sees it, the mobile checks included,
so they say nothing about that subtree: its words are gated at the source by
docs-lint instead. In production the two trees share one output directory, so
"every page" means every page this build wrote.

The rendered-overflow screenshot audit is CI's optional, non-gating job. The static
gates here are what a browserless binary can assert, and the two are complementary
by design.

Two inputs are **declared deviations** from the generic input contract, recorded
here rather than argued away. The plugin manifest is this repository's package
manifest; a repo without one renders without the copyright line rather than
failing, and takes its forge links from the origin remote's github.com address
where it has one. The reference baseline is per-repo site configuration that the
health block counts against, which is the same opt-in shape as the composition
declaration itself: the record data proper stays record-format plus git plus the
changelog, and only the health measurement consults a configured ratchet.

The rendered `<title>` and `<meta name="description">` carry identity-block text
with no provenance attribute, because neither element holds visible text a
provenance walk would reach. The check special-cases both.

The render is **deterministic**: sorted inputs, a fixed layout seed, coordinates
published at the precision the chart draws them, and no clock read beyond the build
stamp the caller injects. Two builds of one tree are byte-identical, which is what
lets the record export be a build artefact nobody commits.

Three things are derived rather than decided. The featured quotation is the newest
shipped intent whose audit rollup records met criteria and none unmet, dated by the
day its file entered `shipped/`, with the id descending as the tie-break; an intent
whose press release is still, in its entirety, the minted seed template is skipped,
because the site would otherwise quote the placeholder back at the reader as the
project's own words. The Beta badge renders while the newest dated changelog
version's major is 0. The footer's version and commit are the build stamp.

Graceful absence throughout: no changelog omits the release badge, the release pill
and the releases list, and the build succeeds; no identity block omits the hero's
eyebrow, tagline, purpose and pitch, and the headline and lede that carry the page
stay. Where the block is there, the eyebrow and the page title are the block's
headline (its name and descriptor; with no descriptor, its name and title; with
neither, its title alone), the purpose sits under the tagline where the block has
one, and the header's brand is the block's name, or the title's first word where
it has none.

## The markdown subset

The renderer carries what the record actually writes: ATX and setext headings,
paragraphs, CommonMark emphasis and code spans, links, images, fenced code, pipe
tables, thematic breaks, nested lists, and blockquotes with structure inside them.
Anything else is a build error naming file and line, except an HTML comment, which is dropped as every reader drops it, and a link reference definition, which is consumed to resolve the links that name it. Passing an unknown construct
through unrendered publishes raw markdown to readers; dropping it publishes a hole.
A build that stops and says which line is the only outcome anybody can act on.

## The record export

The build derives one machine-readable file holding the record graph: nodes with
their lifecycle, title, dates and degree; typed links with each mirrored pair
collapsed once; body mentions deduplicated against those links; counts by store,
lifecycle and status; releases; authorship and assistance tallies, which count a
commit abcd composed from record facts (`Assisted-by: abcd:<version>`) apart from
both assistance and a declaration of none, never as a model; the unresolved
references measured against the committed baseline; the precomputed chart
arrangements; and a summary of the git walk the dates came from. It is a build
artefact and is never committed.

## References

- Plugin command: [`commands/site.md`](../../../../commands/site.md)
- Decisions: [`adr-47`](../../decisions/adrs/0047-abcdev-app-rendered-from-this-repository.md), [`adr-48`](../../decisions/adrs/0048-website-deploys-on-release-not-on-merge.md)
- Internals: [`05-internals/10-site.md`](../05-internals/10-site.md)
- Composition rules: [`research/abcdev-site/`](../../research/abcdev-site/)
- Release surface: [`04-launch.md`](04-launch.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd site`

Sub-verbs: `abcd site build`, `abcd site setup`.

| Flag | Type |
|---|---|
| `--out` | string |

### `abcd site build`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--base-path` | string |
| `--commit` | string |
| `--date` | string |
| `--out` | string |
| `--preview` | bool |
| `--project` | bool |
| `--version` | string |

### `abcd site setup`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--confirm` | bool |
| `--domain` | string |
| `--name` | string |
| `--project` | bool |
| `--provider` | string |
| `--replace-existing` | bool |
| `--yes` | bool |

<!-- surface-appendix:end -->
