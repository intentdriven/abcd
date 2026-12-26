# The Website — a Rendered Surface of the Record

> **One passage below is a design target; the rest describes what the binary
> and the workflows do.** `abcd site build` renders the whole site, `abcd
> lint site` gates it, and the deploy workflow rides the release chain — but
> abcdev.app still serves the MkDocs rendering of `docs/` at its root, and
> the first production deploy from a tag is what moves it. Both halves rest on
> [adr-47](../../decisions/adrs/0047-abcdev-app-rendered-from-this-repository.md)
> and [adr-48](../../decisions/adrs/0048-website-deploys-on-release-not-on-merge.md),
> with the [investigation cluster](../../research/abcdev-site/plan.md) and the
> composition rules' executable spec beside them. A shipping change removes
> the mark it lands.

**abcdev.app is a surface of this repository and of nothing else.** `/` is a
landing page for product thinkers, `/docs/` the MkDocs rendering of `docs/`
(SSG-agnostic; replaceable by a later ADR), and `/contributors/` and
`/references/` the contributors and references pages; the record explorer
(`/record/…`) is built by the project route onto the Pages address
`record.elsewhere` names (below) — every page rendered at
build time from repository text, structured data the repository already
maintains, and committed assets, under adr-47's single-source rule: no text
is written for the website, and the build fails on a text node it cannot
source. The record is **never bundled, rendered read-only** — the site is
the third publication surface adr-47 adds to adr-30's two trees, and the
adr-28 launch boundary is unchanged.

**Plumbing** — per this directory's rule, plumbing lives here and not in
intents:

- **`abcd site build`** walks `.abcd/site.json`, composes the landing page
  from repository text, and emits `record.json`: the record graph with each
  mirrored typed link collapsed once, body mentions deduplicated against it,
  counts by store, lifecycle and status, releases, authorship, the unresolved
  references measured against `.abcd/site-baseline.json`, and the two
  precomputed chart arrangements. It
  inlines committed SVG assets, copies rasters verbatim, and writes into
  its output directory (`site/` by default), plus any interface label
  missing from the repository's `ui.json`, added with abcd's default words;
  a project build writes nothing outside its output. The graph comes from the record-lint engine's own
  scan (`lint.LoadRecordGraph`) and the dates from one
  `git log --reverse --name-status` pass, so the record has one parser and
  history one read; the frontmatter-free principle store joins the graph from a
  directory read, because there is no frontmatter for the scan to see. The
  render is deterministic — sorted inputs, a fixed
  layout seed, coordinates published at drawing precision, no clock read
  beyond the injected build stamp — which is what lets `record.json` be an
  artifact nobody commits. Transport-agnostic core, front doors per adr-23;
  the composition rules' executable spec is `compose.py`/`build_data.py`
  under [`research/abcdev-site/`](../../research/abcdev-site/), ported rather
  than reinvented. Raster optimisation is a ledger-recorded dependency
  decision; the build never draws.
- **The explorer's pages** are rendered from that one export: `/record/` (stat
  tiles, a state bar per store, release cadence, latest decisions, record
  health, each visual with a table twin), `/record/<type>/<id>/` (frontmatter,
  the body verbatim, typed links phrased from that record's own side, and the
  forge links to the file and to its commit history), `/record/graph/` (the
  chart's stage and its list twin, driven by `site-src/record.js`, reading
  `?focus=<id>`), the genealogy (one static SVG emitted in Go, folded shut into
  the `/record/` dashboard rather than served as a page of its own),
  `/record/foundations/` (principles and disciplines as cards
  that list and link), `/contributors/` and `/references/`. The bibliography is
  rendered by a stdlib CSL-JSON formatter and numbered identically to
  `ACKNOWLEDGEMENTS.md`, with a build check that the two agree entry for entry.
  A reference whose target has left the tree renders as a dashed stub — on the
  record page, in record health and on the genealogy — never as a dead link and
  never as an arc to an invented position. A store that carries no frontmatter
  is marked `derived` in the export, so no page presents a file name or a git
  date as a field the record declared and no chart reads a lifecycle it never
  had. Every file the build serves matches a `site-src/headers` block — a
  document carrying a content policy, `nosniff` and a referrer policy, an asset
  carrying the two of those that govern a non-document — asserted over the whole
  emitted tree by a build test rather than by review. The Markdown subset carries what the
  record actually writes: nested lists, blockquotes with structure inside them,
  reference links, setext headings, rules, autolinks and CommonMark emphasis;
  anything still outside it is a build failure naming file and line.
- **`abcd lint site`** runs ten independent gates over a rendered tree —
  the provenance audit over every rendered text node, the hero against the
  Identity block, docs-lint's banned tokens over composed text (the verbatim
  record rendering under `/record/` exempt, the attribution escape a
  verification against the trailers git carries), CLI-snippet drift against
  the generated reference, the `.abcd/site-baseline.json` ratchet, the
  static mobile checks over every page, the loop-figure labels, the base path
  of every root-absolute link, the link targets (every `/docs/` link on a
  rendered page, the verbatim record rendering included, and every redirect
  target names a file in the built output), and, on a project site, the
  content policy every page carries in its head, since GitHub Pages serves no
  header a site declares —
  and reports every failure, not the first. The rendered-overflow screenshot
  audit is CI's optional, non-gating job; static and rendered gates are
  complementary, and the audit's first run caught an overflow the static
  gate cannot see.
- **`abcd site setup`** lays the site into a repository abcd manages. A
  composed site gets the composition derived from the identity block and the
  documentation, the static inputs seeded from abcd's own `site-src/` (byte
  copies, held equal by a test), a render-on-release workflow whose action pins
  follow abcd's own site workflow by test, and the provider's host
  configuration. A project site, the one the `github-pages` provider sets up,
  gets the settings file and the workflow alone, since its words, styles and
  scripts come from the binary. Each is written through the launch scaffold's
  shared writer. The forge environments go
  through `gh` as the invoking person, and the host through the hosting
  adapter seam (`internal/adapter/hosting`, two providers: `cloudflare` and `github-pages`). The manifest's
  `pages` block is the closed page set's switches, resolved once and consulted
  by the explorer wherever it adds a page, a tab or a link.
- **The generic/specific boundary** of the verb family is governed by the
  itd-140 discipline: repo-agnostic input contract, genericity demonstrated
  on a sparse second instance before it is claimed, working-tier ledger
  publication opt-in only. This repository opts in through
  `.abcd/site.json`'s `record.issue_ledger` and `record.decisions`; the
  second publishes the decision records as the decision log page, kept off
  the relationship chart and the development page. Its `record.elsewhere`
  names the Pages address the project route builds the record onto, with the
  forwarding and narrowing switches of the cut-over (spc-2610142146250176).
  Here `narrow` is on and `forward` is off, by the person's ruling
  (dcn-2611211021237477, dcn-2611211223308175): abcdev.app builds the
  documentation, its landing page and the contributors and references pages,
  links the record at the Pages address, ships neither the chart's script
  nor a header block for a record path, and forwards none of the record's
  old addresses. The screenshots audit measures the record on a build of the
  project route, by the routes `site-src/audit/routes.json` names.
- **The README migration** — README's product narrative lives in
  `docs/explanation/{rationale,roles,artefacts,process}.md` and
  `docs/how-to/install.md`, and README is a contributor page keeping the
  install command, one line that pipes the release's `install.sh` into `sh`.
  README's install block is rendered from `site-src/install.sh.tmpl` between
  `install-command` markers, so a hand edit fails the build
  (iss-2609261423214723); a test holds README and install.md to exactly that
  command and the guide's hardened form of it, both rendered from the same
  template, and a test runs each form in a sandbox (iss-2610240827243654).

The user-facing capabilities ride on this plumbing as intents: itd-135 (the
landing page, umbrella), itd-136 (the record explorer pages), itd-137 (the
relationship chart and genealogy) and itd-138 (`install.sh`). A fifth,
itd-139 (the generic explorer demonstrated on a second instance), is
superseded by itd-2610032150577708; the gate adr-47 decision 6 puts in front
of any repo-agnostic claim still stands, and is the reason none is made here.
Deploy cadence and
trigger are adr-48's as amended: production is a reusable workflow the
release chain calls after the release job, which leaves the Release a draft
(a `release:` event never fires for releases the chain's own token creates).
The site's `render` attaches `site.tar.gz`, `publish` verifies every asset
and publishes the Release, and `deploy` moves abcdev.app, so a failed docs build
or render leaves the Release unpublished. Production is
checked out by resolved commit, rendered by the released, checksum-verified
and attestation-verified binary in a job with no deploy credential, and deployed
from the attested artifact by a job that runs no build code; every push to main
deploys a source-built preview stamped `unreleased · <commit>`; emergencies
redeploy by a `workflow_dispatch` run from `main` that names the release tag
to deploy (empty for the latest published release), so the site's bytes
always come from a tag, never from main's source. One job builds the docs
pages with `mkdocs build`, for the release and the preview alike; it reads the
repository only, and each takes its finished pages as an archive. The order
is fixed: `abcd site build` writes `site/` first and the docs pages are unpacked
into `site/docs/` second — the site build rewrites its output tree, so
reversing the order loses the docs render to the purge.
