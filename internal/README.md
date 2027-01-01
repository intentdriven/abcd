# internal/

abcd's Go implementation. The organising rule is a **transport-agnostic core**:
all behaviour lives in `core/` as functions that take a structured request and
return a structured result, and the front doors under `surface/` only marshal
those results for their transport. This is what lets the CLI, the markdown
plugin surface, and a future MCP server share one engine.

## Package map

- **`core/`** — the engine. One package per capability; no stdout, prompt text,
  or transport coupling. The capability set is the subdirectory set — browse
  [`core/`](core/) for it rather than a list kept here, which drifts the moment a
  phase lands (adr-5, derive don't store). The bullets below cover the packages
  whose boundary is not obvious from the name.
- **`core/changelog/`** — release derivation. Holds `impact`, the one product
  judgement a record declares, and derives the next SemVer from the records that
  entered the terminal folders since the anchor tag. It owns the enum so the
  lints that GATE the judgement (`core/lint`), the ledger reader that VALIDATES
  it (`core/capture`), and the derivation that CONSUMES it cannot drift apart.
- **`core/frontmatter/`** — the one record-frontmatter reader, a line scanner
  rather than a YAML parser: the `---` delimiter rule, the top-level fields of
  the leading block (first key wins, a trailing comment stripped), the duplicate
  keys, and the scalar decoding every reader shares: `Unquote` is the one
  scalar decoder and `QuoteScalar` the encoder it mirrors, and `EmptinessOf` is
  the one blank-value judgement. A leaf importing only the standard library, because every
  record family's reader and writer (`core/capture`, `core/intent`, `core/spec`,
  `core/lint` and more) imports it, so a gate and the writer it judges read a
  field the same way.
- **`core/issueschema/`** — the issue record's required frontmatter properties,
  and nothing else. It is a leaf for the same reason `core/changelog` owns the
  impact enum: the ledger reader (`core/capture`) and the lint that gates the
  committed ledger (`core/lint`) must agree about what a well-formed record
  carries, and a record they disagree about is one that sits in the ledger unread
  by every surface. It is not inside `core/capture` because that package's own
  tests import `core/lint`, so a lint importing capture back is an import cycle.
- **`core/issuerecord/`** — the ledger reader's judgement of one file in a status
  directory: the guarded read, the frontmatter parse, the schema and the
  folder-and-filename invariants, and the stage that refused a record it skips.
  A leaf on the `core/issueschema` precedent: `core/capture` scans the ledger
  through it, and `core/lint`'s reader-parity leg asks the same judgement through
  `capture.ReadRefusal`, so the gate and the surfaces reach one verdict on one
  file rather than two validators agreeing.
- **`core/grounds/`** — the recorded-grounds vocabulary and its record form: the
  three values (`pursued`, `deferred`, `declined`), the `<token>: <text>` grammar,
  the substance floor that refuses a degenerate text, and the append-only
  `## Grounds` section both record families accumulate entries in. A leaf on the
  `core/issueschema` precedent, because three sites record grounds — the intent
  record writer (`core/intent`), the ledger writer (`core/capture`), and the
  committed-record gate that reads them back (`core/lint`) — and a vocabulary
  spelled three times is one the three can disagree about. It holds a FLOOR, not
  a judgement: whether a text names a conjecture rather than restating the
  decision is a review property, carried by the interview prompts on the plugin
  surface, and this package claims nothing about it.
- **`core/mdrecord/`** — the Markdown machinery a record BODY is read and written
  through: which lines are live markdown and which lie inside a fence or an HTML
  comment, where a section starts and stops, what a top-level bullet is, and
  where a trailing run of link-reference definitions ends. A leaf on the
  `core/grounds` precedent, because two record families carry the same
  constructs — the intent record's scope conditions and audit notes
  (`core/intent`), the issue record's grounds (`core/capture`) — and a body
  reader spelled twice is one the two can disagree about, which is how a bullet
  one writer appends becomes a bullet the other cannot find. It owns no heading's
  meaning: a caller supplies the pattern it is looking for.
- **`core/condition/`** — the scope-condition disposition vocabulary: the four
  values, the `cond-…` identity marker, the two block grammars a disposition is
  written under (the fidelity verdict's review marker and the condition verb's
  dated block), and the one reader that folds them into a condition's standing
  disposition. A leaf on the `core/grounds` precedent: two writers in
  `core/intent` and the record lint in `core/lint` read one vocabulary, and
  `core/intent`'s tests import `core/lint`, so a lint importing intent back is
  an import cycle. It imports `core/mdrecord` for the one notion of a section,
  and nothing else beyond the standard library.
- **`core/intentbundle/`** — the bundle's record vocabulary: the words a
  bundle's survivor states its bundle of one in. A leaf on the `core/condition`
  precedent: the writer (`abcd intent reclassify`, in `core/intent`) and the
  gate that accepts the one legitimate bundle of one (`record_schema`, in
  `core/lint`) read one phrase, and a lint importing intent back is an import
  cycle.
- **`core/readingitem/`** — the reading ledger's locator: a reading item or a
  disposition found by id across every run, symlink-refusing at each level, and
  the one occasion resolver the verbs that name an occasion share, each naming
  the families it admits. A leaf because `core/capture` imports `core/intent`
  and both need it; `core/capture` keeps its historical locator names as thin
  wrappers over it.
- **`core/sessionkind/`** — the per-run context stamp: the two session kinds
  (`reading`, `scribe`), the one grammar a stamp is rendered and recognised by
  (kind, reading run, and twelve hex digits of the context's sha256), and the
  bounded finder that picks every stamp out of a text (adr-2609021016275803). A
  leaf on the `core/grounds` precedent, because three packages read one token:
  `core/reading` stamps the bundle, `core/scribe` stamps the context, and
  `core/history` records the stamps a transcript carried and checks separation
  over them. History importing either assembler to learn the grammar would pull
  the assemblers into the transcript store, so the grammar lives here and each of
  them imports it.
- **`core/findings/`** — the list of findings a session and a landing are held
  to (spc-2611252115253843): one bounded JSON file per finding under
  `~/.abcd.noindex/findings/<root-sha>/`, in `open/`, `private/` or `settled/`,
  each read and written through `fsutil`'s home declaration scope, its text
  redacted by `core/capture`'s ledger redactor, and the record a settle names
  judged on the default branch (`Records`). The readings that put an entry
  there are the callers'.
- **`core/foldertools/`** — the three tools abcd answers itself for a connected
  model that reads a folder (itd-2612241131523235): read a file, list files and
  search their text, over one folder opened once. Every name a model gives is
  untrusted and is matched against the files listed at the opening, so a link or
  a path that leads out answers with an error; results are bounded and say where
  they are cut, and what was read is kept for the review's record. It writes
  nothing and runs nothing; `core/landreview` is its caller.
- **`core/session/`** — the brief session relay's engine
  (spc-2610141709430146): rooms, join codes, the member and guest roles, each
  room's update log held in memory only, guests' suggestions, the Yjs client
  ids credited to members, the limits and rates, and `blueprint`, which writes
  the team's own relay deployment under `.abcd/relay/`. It never parses the
  brief and never writes to disk; `surface/session` carries it over the wire.
- **`core/sessionlink/`** — the numbered requests a fenced session sends the
  abcd that started it, and the replies (spc-2612261243535264, "The parent and
  the requests"). A trust boundary: the kinds and each kind's fields are a
  closed list, no field names a file, a folder, a machine or a program, and a
  request file is read only where it is an ordinary file of bounded size with
  one link, parsed strictly. The session's fence may open `requests/` alone for
  writes; the outside never reads a reply back and keeps the answered numbers in
  memory. No verb calls it yet: the spec's later steps do.
- **`core/relink/`** — the one link-repoint primitive. A record's folder is its
  status, so every lifecycle transition is a rename, and a rename strands every
  relative link that named the file where it was. The verbs that move a record
  — `spec close` and `intent plan` (`core/intent`), `capture resolve` and
  `capture wontfix` (`core/capture`) — hand it the moves they made, and it
  rewrites every markdown link in the working tree that named an old path and
  reports each rewrite. A leaf on the `core/mdrecord` precedent: three record
  families move, and a repoint spelled per family is one that misses a link
  class the others catch.
- **`core/refusal/`** — the registry of refusal codes (itd-2610301428378830).
  One table holds each code (`<verb>/<reason>`, never a number), its one-line
  hint, its explanation and the command to try next; the front door reads the
  hint and the next command from it for the refusal envelope and `abcd explain
  <code>` prints the explanation. `Wrap` lets a core package name a code where
  it decides a refusal, and `CodeOf` finds it through any wrapping. It also
  encodes the ledger of codes the release guard in `core/changelog` reads at the
  last tag (adr-2610301638558260). A leaf: it imports nothing of abcd's.
- **`core/provenance/`** — the record's disclosure vocabulary: where an item came
  from (`origin`) and how its text was produced (`production_mode`), plus the one
  parser that reads and renders them. It is a leaf for the same reason
  `core/issueschema` and `core/changelog` are: the WRITERS that stamp the pair
  (`core/intent`, `core/spec`, `core/capture`) and the GATE that judges it
  (`core/lint`) must agree about what a legal value is, and two hand-kept copies
  of a closed set drift the moment one side gains a member. Both keys are
  single-line scalars — the reading pointer rides inside the `origin` value —
  because a nested mapping is invisible to `core/frontmatter`'s same-line scanner
  and would need a second record parser. It reads `core/issueschema` for the
  reading families' own spelling of their id prefixes and imports nothing else
  beyond the standard library; the arrow points one way, so the issue schema's
  allow-list carries the two key names as literals, pinned to this package's
  constants by a test here.
- **`core/writewall/`** — the write refusal the load gate puts around the
  command it starts where a repository asks (`ABCD_PROTECT_RUNS=1`), for the
  person's settings files and folders: the fixed list, the macOS Seatbelt
  adapter behind the `Wall` seam (none on a person's Linux computer), the wall a
  forge's runner puts around its test steps (that adapter on macOS, Landlock on
  Linux), and the proof run from inside the preflight's stages and, on a runner,
  before each test step (`cmd/write-proof`). Beside it, the confinement a
  probe runs a line under, which refuses all but reading the system's own places,
  starting named programs and writing one folder, and its proof.
- **`core/probe/`** — the run of shell lines `abcd guard probe` makes: the
  input's limits, the judging of every line before any starts (the guard's
  verdict and its delete reading), and each line in its own shell under
  `core/writewall`'s confinement.
- **`core/layered/`** — the one layered configuration resolver: a value comes
  from the invocation's flag, else the repository's file, else the machine's file
  under `~/.abcd.noindex/`, else the bundled default, and returns with the layer and the
  origin that supplied it. Any configuration more than one party may set reads
  through it (the routing table in `core/oracle`, and the pace, runner, review
  and match keys in `.abcd/config.json`), so the precedence, the guarded reads
  and the refusals are spelled once. `RootsFor` reads the repository layer from
  the root the rules loader resolves, so rules, guard and configuration never
  come from two directories. A present file it cannot read, or a key nobody
  claims inside a claimed namespace, is an error, never a quiet default.
- **`core/jsonstrict/`** — the one duplicate-key check for JSON a trust
  boundary reads: the rules overlay, the release-gate receipts, the layered
  configuration files and the reading presets all refuse a repeated object key
  through it before they unmarshal, rather than reading it last-wins. A repeat
  is judged the way `encoding/json` binds a key to a struct field, after
  unescaping and case-insensitively under Unicode simple folding, so a case twin
  counts; the refusal names both spellings and where they sit, and each caller
  phrases its own message from those fields.
- **`core/matrix/`** — a model-matrix run (itd-2610161733316518): one task done
  many times across a declared matrix of models from one frozen commit, merged
  nowhere. It holds the run's records — the declaration, decoded strictly
  through `core/jsonstrict`; the run record, which pins the frozen commit, the
  binary, the prompt and tool-definition hashes, the render template, the
  machine and the caps, and lists every field it could not pin with
  `core/oracle`'s reasons; and the trial record, which carries the runners' and
  routes' receipts unchanged — plus the export that maps a trial onto a Harbor
  trial result and an Inspect eval sample and back. A code copy is scored by its
  task's hidden tests or, in an experiment, by the repository's own check
  (`experiment.check`), either in an export of it. A check task's copies are
  compared, never filed: each copy's verdict is validated by the doc-fidelity
  recorder's own decoder (`docfidelity.ReportFindings`) without being saved
  where the release gates read, its findings are keyed by the one derivation
  (`record/findingkey`) and matched by exact key before a matcher model sees
  the rest, and the person judges them before any model's name or overlap is
  shown. A run is a lab procedure:
  it writes only under its lab's `state/matrix/`, through `lab.Procedure`, so
  it obeys the lab's halts and pins its binary through the lab's one hashing
  path (`lab.BinaryIdentity`). The run record and its declaration pass the
  repository's secret scanner (`adapter/scanner`) before they are written, and
  are written together or not at all (`lab.Procedure.WriteStates`). A writing
  task's copies are judged by people from a packet that names no model, its
  documents rendered as inert text, and the judging session's verdicts are read
  back as an untrusted file, refused whole when any part fails. An experiment's
  launch has `core/machineload`'s recorder read the machine beside its tries and
  keeps each reading, and draws and asks each task's review once its last try is
  in. `ReadFindings` is what such a run found, builder by builder.
- **`core/experiment/`** — the model comparison a person starts from one command
  (itd-2612141509467149): the answers its screens ask for as one plain value,
  checked, written as a `core/matrix` declaration, planned in a lab minted for
  it (`lab.MintExperiment`), which refuses hand work and is discarded where the
  experiment is not started (`lab.DiscardExperiment`), and on the digest the
  person said yes to recorded and launched, with the tries, the time ceiling
  and the cost reckoned beside the plan. Its launch ends
  each try at the time limit; the metrics and the thinking levels are written
  into the declaration, and nothing acts on them yet.
  What its steps may offer is the lab's own answer: each configured model asked
  of the plan's and the launch's checks in each role (`matrix.ModelOffers`), and
  the work ready in the records of the commit it freezes. `abcd experiment` is its
  front door, and `abcd experiment report` finds a run in any of the repository's
  labs and says which kind of check scored each task.
- **`core/sweep/`** — one sweep over everything a repository leaves lying
  around (itd-2610222214476887): its worktrees, local branches, merged branches
  on origin, reservation branches and waiting inbox reports, one row each with
  the action an applied run takes or the reason it keeps the item. `Run` fetches
  first, then composes the worktree store's list, merged judgement and prune,
  the reservation sweep's judgement and workflow, and the inbox's promote with
  its own liveness probe and patch salvage; it acts only on what is provably
  spent, forces nothing and stops no process. `abcd sweep` is its front door,
  and its delete prover is the shell guard's proof of a branch or worktree
  delete.
- **`core/surface/`** — the compatibility surface as DATA: the snapshot of every
  command, flag, and manifest entry a consumer binds to, and the diff that names
  what a release narrowed. It shares a word with the `surface/` front-door tier
  and nothing else — that tier is about transports, this package is about what
  those transports expose — so it is cobra-free like the rest of `core/`. The
  walk that reads the live command tree needs cobra and therefore lives in
  `surface/cli`, which hands its result in; the dependency never points back.
- **`core/parity/`** — the parity manifest (itd-22): every command, agent,
  skill, hook event and hook matcher token the reference host loads, read
  through `core/launch`'s install-surface resolver, beside the reference hook
  shim's four controls (`hook-control:*`, each naming the shim test that is its
  oracle) and the guard-health check (`health:guard`); each entry classed a
  control or a convenience. It is not `core/surface`, which snapshots the
  binary's commands and flags, nor `core/launch`'s parity diff, which compares
  a payload's files with the previous release's: it answers which functionality
  every supported host must carry. Derived on each call and never stored
  (adr-5).
- **`core/site/`** — the website as a rendering of this repository (adr-47). It
  shares a word with nothing else here and is easy to mistake for a front door,
  so: it is a pure producer of files, transport-free like the rest of `core/`,
  and it writes only inside the output directory it is handed. It carries LAYOUT
  and no prose — every sentence it emits is a span of a repository file selected
  by `.abcd/site.json`, and the only words it may add are the closed allowlist in
  `site-src/ui.json`. The record graph it renders comes from `core/lint`'s own
  record scan (`LoadRecordGraph`), never a second parser; the dates come from one
  `git log` pass; the chart arrangements are computed here so the published pages
  need no layout engine and make no requests.
- **`core/mdrender/`** — the Markdown subset renderer the site publishes the
  repository's prose through, and `RefusalIn`, the one answer to what that
  subset refuses. It is a leaf apart from `core/site` because the writers of
  append-only record prose (`core/grounds`) ask it before they write, and
  `core/site` imports the record families they belong to.
- **`core/assistedby/`** — the label abcd declares on a commit it composes from
  record facts, `Assisted-by: abcd:<version>`, and the one Go home of the
  trailer's grammar, the model form `<Vendor>:<model-version>` included. It is a leaf because both of its readers need it and one imports the
  other: the implement loop writes the label and refuses a receipt claiming it,
  and `core/site`'s authorship tally counts it apart from assistance and `None`.
  Both also read the model form through it: the loop to judge a receipt's
  model, the site to chart one. The attribution gate decides the grammar in
  shell; a test ties the two. It also holds the gate's pull-request body check
  (`JudgeBody`, the body arm with its fence stripping), which the shell guard
  judges a body with before gh posts it and `core/landing` judges the body it
  composes with; a test runs the gate itself over the same corpus.
- **`core/issuemention/`** — RS004's vocabulary: the issue ids a text names and
  the `Resolves:`/`Refs:` lines that declare its relation to them. It is a leaf
  because the shell guard (`core/guard`) judges a pull request's title and body
  with it, and `core/capture`, which reads history with it, imports the guard.
  scripts/check-issue-resolution.sh decides the rule; a test runs the gate over
  the same corpus.
- **`core/cite/`** — the live half of the citation gate: the bounded fetcher and
  the refresh that writes the committed baseline `core/lint` then enforces with
  zero network. It is the only place abcd dials out on behalf of documentation,
  and it holds the seam a specialist link checker would later slot into — the
  baseline schema and the lint rules are the contract, the fetcher is a
  replaceable producer.
- **`core/needs/`** — a repository's list of the outside tools it needs
  (`.abcd/needs.json`, itd-2611041815429986) and its strict grammar, the judge
  every copy of a program passes (the runner's admit rule, extracted, with the
  checks a registration is held to), and the home file that records, on the
  person's word alone, where each tool lives on this computer with its SHA-256,
  and each tool waived for one repository. It is not `core/tools/`: nothing
  here installs, runs or fetches anything. `abcd needs` is its front door, and
  the shell guard holds its three acts to the person.
- **`core/tools/`** — the explain-then-install mode (itd-63): the curated
  registry of the external tools abcd knows, the plain-language explanation a
  verb gives when one is missing, and the one place abcd runs a package
  manager. It is a trust boundary, and a mode rather than a surface: a verb
  hands `Install` a confirmation its front door supplies, and what runs is the
  registry's fixed argv, never composed from input, never a shell, never in CI,
  and never a program that resolves inside the repository.
- **`core/lifeboat/`** — the brief↔lifeboat contract. `mapping.go` is the single
  source of truth for which brief section a lifeboat fills from which source
  tier, and it is rendered into the brief's `00-meta.md` with a test asserting
  the two agree. The table is a *hypothesis*: `abcd disembark probe` measures the
  same sections against real repositories in the same `grounded`/`partial`/`blank`
  vocabulary, and the evidence is expected to revise it (adr-35, itd-88).
- **`core/reading/`** — the cold-reading input assembler (itd-183, spc-61). The name is
  about what a READING may see, not about file I/O: it holds the positive include
  table that decides, at field granularity, what travels into a reading's context,
  the projection that takes named fields out of a record rather than copying the
  file, and the hashed manifest that lets a reader check the result instead of
  trusting a disclosure. The bundle it emits carries no repository path — the key is
  an ordinal and the kind is a material class — and only the manifest maps a key back
  to a path, which is what makes the blindness structural rather than instructed
  (brief invariant 15). Its deny is `core/launch`'s shape, measured from each include
  row's own source downward, so a record family added later is excluded by
  construction. Record enumeration is `core/lint`'s `LoadRecordGraph`, never a second
  parser. The package assembles input and never runs a reading.
- **`core/scribe/`** — the ledger scribe's context assembler and output ingest
  (itd-2609020625402599, spc-2609020626045177): the reading assembler's inverse.
  It builds the scribe's context by positive inclusion from an allow list DERIVED
  from `core/issueschema`'s ledger directory list, refuses any item outside it by
  path prefix whatever route it arrived by, and parks the context with a hashed
  manifest in the local tier. Its ingest refuses a payload that authored anything
  and writes through `core/capture`'s own verbs, adding no validation path beyond
  the authoring refusal, then promotes the manifest beside the run through
  `core/reading`'s one durable-tier writer. It is not inside `core/reading`
  because the two contexts must never share a front door, and a package that
  built both would be one.
- **`core/decide/`** — the ADR's WRITE side: `abcd decide --adr "<title>"`
  mints an `adr-<stamp>` through `core/recordid` and lays the ADR skeleton under
  `.abcd/development/decisions/adrs/`. It is the last record family to reach that
  seam (the 2026-09-01 ruling, the turn adr-45 ruling 3 deferred), and it adopts it
  the way every family before it did — by holding a `recordid.Minter` and naming its
  family tag, never by carrying an allocator of its own. The presence check that
  redraws a taken draw calls `recordid.ADRFileID`, the SAME derivation the read-side
  resolver reads a filename with, so the mint cannot re-issue an id a citation
  already resolves. It owns the id, the date, the filename and the four sections,
  and states nothing: the decision is a human's to write, so the record lands
  `proposed` and the skeleton carries questions rather than answers.
- **`core/decide/judge/`** — the decision adapter's one interface
  (itd-2609221009495079), apart from the ADR verb in spite of the shared name: a
  typed judgement, (state, question) → (value, probability), whose question is
  one of three kinds (choose, score, yes/no) and whose type is one of a closed
  registry. The host's judgement (`Host`, probability 1) and the decision model
  reached through `core/oracle`'s API call both implement it: the first
  candidate, a typed-decision model (`Adapter`), or the second, a small text
  model scored by the log-probability of its one-token answer
  (`LogprobAdapter`), for a model its provider block names in
  `logprob_models`. A
  `Router` reads `oracle.judgements.<type>` as `host`, `shadow:<provider>/<model>`
  or `<provider>/<model>`, which the oracle reader has already held to the
  provider's allowlist. In shadow the host decides and the pair is recorded in
  the newest lab home's `pairs.jsonl` (`core/lab`). Turned on, the adapter
  decides, and an adapter that cannot answer leaves the decision to the host
  with a receipt. Two steps call it: the drain's judgement before a lane opens
  (`eligibility-residual`, `core/implement/loop`) and embark's lesson ranking
  (`embark-lesson-ranking`, `core/lifeboat`); every other type stays on the
  host.
- **`core/decisions/`** — the decision records' folder, `.abcd/work/decisions/`:
  one `dcn-<id>-<slug>.md` file per decision (adr-2610110925465593). `RecordWith` is
  its one writer, behind `abcd decide "<text>"`: it mints through
  `core/recordid` and creates one file exclusively, touching no other path, so two
  branches that each record a decision merge with nothing to reconcile. `Parse`
  and `List` read the folder in id order, and `ReadListing` is bare
  `abcd decide`'s listing.
- **`core/glossary/`** — the brief glossary's index, derived. The term files under
  `.abcd/development/brief/glossary/` are the source of truth for what terms exist
  and in which bounded context; this package renders the directory tree and the
  term index its README carries, and a test in the same package holds the
  committed README to that render. It is a generator and a gate, not a validator:
  the frontmatter shape is specified by the glossary README, and the rule that
  READS a term's frontmatter for enforcement is `GL002` in `core/lint`.
- **`core/guard/`** — the shell-hazard registry. Bundled hazard entries (id,
  command-position pattern over shell tokens, blocker/warn tier, safe successor,
  plain-language why) plus the deterministic allow/warn/block decision a harness
  hook calls before a command runs. Matching is token-aware and command-position
  only, so a hazard named inside a quoted argument never fires; every bundled
  entry ships known-bad and known-good fixtures, and the admission gate test
  holds each one to its own corpus (100% true-negative floor, at least 40%
  known-good). An allow means no entry matched, never that a command is safe: a
  hazard reached another way — a string handed to an interpreter (`eval`,
  `sh -c`), a launcher outside the `wrappers` set, a launcher inside it carrying
  a value-taking flag `wrapperValueFlags` does not name, an `ArgPaths` root
  segment the host serves under a prefix (a GitHub Enterprise Server `/api/v3/`
  mount; `pathOf` normalises a `scheme://host` URL, not a mount point), a
  backtick substitution, or a form no entry describes — is not seen. Each limit
  is stated here and in
  the `abcd guard check` reference doc, never left implicit. `Load` reads the
  working tree, so a `disabled: true` takes effect before it is reviewed; the
  front door compensates by making a disabled registry loud rather than silent.
  Fail-open-loud on a broken guard belongs to the hook shim (`hooks/hooks.json`)
  and the `abcd guard hook` adapter, not here.
- **`core/dogfood/`** — which abcd binary a hook runs in a checkout the person
  opted in to dogfooding through `~/.abcd.noindex/dogfood-roots`
  (iss-2610070547057816), and the build it runs. The list is read through
  `fsutil.HomeDeclarationEntry`, each line naming a checkout, the https or ssh
  remote its reviewed branch lives on (a path, `file://`, `git://` or `http://`
  remote is refused, as one an agent or the network path can move), and that
  branch; a listed main checkout covers the
  worktrees it records. `Build`, run in the background, is the only caller of
  the network: it reads the branch's tip with `git ls-remote` against the
  declared remote, records it in the store under a lock, and builds that commit,
  its commit and trees re-hashed and its `git archive` export checked against
  them, into `~/.abcd.noindex/dogfood/<root-sha>/<commit>/`. `Resolve`, the
  hook's half, names a build only for the recorded tip; the checkout's refs and
  remote config never choose one. Every failure leaves the installed release
  running, said on stderr. The hook shims reach it through
  `hook dogfood-binary`.
- **`core/ahoy/worktree/`** — the machine-scoped worktree store
  (itd-2609091014076309): it adds, lists and removes the worktrees under
  `~/.abcd.noindex/worktrees/` and writes the notes archive under
  `~/.abcd.noindex/notes/`. The one other worktree in a lane is the embargo
  store, which `core/embargo` makes itself and this package lists and never
  judges or removes. `LaneFor` keys a
  repository's lane on its root commit, one level maker makes and checks every
  level of both stores, `Add` makes a worktree in the lane, `List` and
  `ListAll` read the lanes and judge each worktree clean or dirty and merged or
  unmerged, and `Prune` reclaims what passes the proof of belonging after
  archiving its local tier through `core/history`'s redaction pass. It sits
  under `ahoy` because `ahoy` owns the machine's stores, yet it imports nothing
  from `ahoy`, so `core/implement/loop`, which makes every build lane through
  `LaneFor`, `Adopt` and `Add`, imports it with no cycle. What it cannot
  import is handed in: the forge client and the build loop's reader of held
  worktrees (`HeldReader`) come from the front door. It never prints;
  `surface/cli`'s `ahoy worktree` verbs lay out its rows. It also holds the Go
  build cache's trim, which prune and `ahoy worktree trim-cache` run.
- **`core/board/`** — the status board's one renderer (spc-2610031844142274):
  the product thinker's view and the facilitator's, each as text fitted or
  wrapped to the window or as a markdown list a host session pastes unchanged.
  It returns lines and never writes or reads the environment; the front door
  hands it the width, its own colour rungs and the locale, so it imports no
  terminal code. The view label is painted through `statusline.PaintRole`,
  and titles are fitted through `textwidth.Fit`.
- **`core/landings/`** — the reader of how each change landed
  (itd-2610301850454860): `List` classes every commit on the default branch's
  first-parent line in a range (`Resolve` names it from a tag or a date) by the
  approval, the committed facilitator mode and the lane's `Admitted-by:`
  trailer, asking the forge through `core/landing`'s client about each pull
  request whose answer its local-tier cache does not keep, and keeping only
  the answers that cannot change;
  `TraceCommit` follows one commit to the row that brought it, and
  `RevertedGroups` groups the rows a later commit reverts. It is a core package
  before it is a verb, since the spot-check reads it at landing time with no
  terminal to print to; `abcd landings` is its front door, and it fetches
  nothing.
- **`core/question/`** — what a question abcd puts to a person may contain
  (spc-2610030944505997). `Limits` and its one value `Default` are the only
  statement of the field limits in the tree: the question check, the GRILL rule
  text and the interview pages read them, so a limit changes in one edit.
  `CheckLimits` holds the field view (`Fields`, the four fields the host's
  question tool takes, one tab per question) to every rule at once and returns
  findings; it refuses and never rewrites. The binary's verb list reaches it as
  an input, so the core keeps no copy of the command tree, and its rows are
  measured through `textwidth`, never through `term`. It also holds the
  structured question both front doors use (`Ask`, spc-2610030911534855): its
  JSON shape, its structural check (`Check`), and `Ask.Fields`, the mapping onto
  the field view the limits are checked on. `AskingRules` writes the asking
  rules with every limit filled from a `Limits` value, numbers as words, and
  `AskingRecall` their recall terms: the rules loader generates the bundled
  GRILL domain from them, as it generates SHELL from the guard registry.
- **`core/banlist/`** — the two banned-names stores (itd-74, spc-20). The public
  layer is managed IN the docs-lint `banned_tokens` family under a `names/` id
  prefix: one banned-token primitive, and the prefix is the ownership boundary a
  removal respects. The private layer is the gitignored per-machine store, whose
  FIRST line declares its format — keyed (`KEY<space-or-tab>PATTERN`) or legacy (one
  whole-line pattern per line) — which the committed `.githooks/pre-commit` guard
  parses identically. Three shared fixture corpora under `testdata/` are read by both
  parsers, so their agreement on the keyed format, the legacy format, and every
  unusable line class is checked rather than assumed. Enforcement is NOT here: the
  hook is the private layer's enforcement point and `core/lint` the public one, so
  this package owns the stores, their formats, and their editing discipline. It does
  VALIDATE against each layer's own engine, though — a private pattern goes to `grep`
  on stdin, a public one through the linter's compile path — because a pattern checked
  against a third engine is stored as healthy while it matches nothing. Redaction is
  structural — the exported private entry type carries no pattern field, so no
  rendering can leak a value — and edits are surgical (a line for the private store,
  byte surgery on the located array for the config), never a whole-file re-marshal.
  Scaffolding is NOT here either: `core/ahoy` writes the five artefacts (the two
  committed guard hooks, the `.gitattributes` line keeping them at LF, the public
  family, and the gitignored stub) into a repo it configures, importing this package
  for the paths and for the one canonical statement of the private layer's reach.
- **`adapter/modelapi/`** — the model-API seam (itd-2612081243126597,
  adr-2612081302311943), on `adapter/hosting`'s pattern and not the planned
  `adapter/oracle/` below: the one interface a single-call step reaches a model
  through (`Client`, whose one method `Complete` sends a brief and returns the
  answer the output contract admits), the neutral types (brief, request,
  result, usage, call options, the `ErrNoAnswer` and `ErrUnreachable`
  sentinels), and what every protocol's network path shares: the key scrub,
  the redirect-refusing client, the call limits, the wording of a call that
  ended without an answer, and the pinned base URL. `core/oracle/kinds.go` is
  the kind registry that opens a protocol's client behind it, while the trust
  rules stay in `core/oracle`'s configuration read. It makes no call of its own.
- **`adapter/repoprompt/`** — the RepoPrompt reviewer route (itd-6): a client of
  MCP's Streamable HTTP transport, spoken with the standard library, that sends
  one review request to the MCP server the person names on their own machine
  (`oracle.rp.url`, loopback only) and returns the text it answered. It
  connects and nothing else: it starts no process and reads no file, which a
  test holds its imports to. `mcptest/` is the MCP server its tests, and the
  loop's, run against on the loopback address.
- **`adapter/scanner/`** — the secret/PII seam, and the first adapter seam to
  ship. Its native implementation is pure Go with no external dependency: a
  bundled secret-pattern set plus the probed machine identity, layered with an
  optional per-repo `.abcd/config/pii.json` override that may raise a severity
  but never lower one past the floor. A bundled rule is raised by its pattern
  name, its regex and kind staying the bundled ones: `{"patterns":
  {"sk_key_generic": {"severity": "hard_fail"}}}` makes the plain `sk-` key rule,
  which warns by default, fail `launch` on a committed key. A pattern's `kind`
  carries a consequence of its own: a custom pattern whose kind begins `token:`
  is a secret at any severity, so even at warn it joins the glued sweep and
  every write-time backstop refuses a span of it that redaction did not mask.
  The scanner fails closed — an override that cannot
  be read, parsed, or compiled marks the scanner unavailable rather than letting
  a caller sanitise with a silently weakened pattern set — and redaction masks by
  byte span, so two secrets on one line cannot leak each other through the
  snippet they share. `core/launch` consumes it before a bundle is published;
  external scanners stay config-selected plug-ins behind the same seam.
- **`adapter/vertexai/`** — the `vertex` kind's wire (itd-2612081243126597):
  one client over Vertex AI's streamed generateContent, for a person whose
  organisation hands out Vertex API keys. It implements `adapter/modelapi`'s
  `Client` through the seam's shared wire, sends the key in `x-goog-api-key`
  alone to a pinned base of one of Vertex's two path shapes. Of the optional
  capabilities it has one, `modelapi.Converser` (a conversation in which the
  caller answers the model's tool calls), and no model listing, local probe,
  generation readback or log probabilities. It imports the standard library,
  `modelapi` and `termsafe`, never another adapter.
- **`abcdhome/`** — the one place the user-level home's name is spelled: the
  folder abcd keeps in the person's home directory for its machine-scoped
  records and stores, `~/.abcd.noindex`. `Check` is the stop: while the old
  `~/.abcd` stands it reports the line every entry point says, from `cli.Run`
  to the hooks' shell wrapper, before anything writes. `Rel` gives the slash path the `fsutil` home-scope
  primitives take, so every reader keeps their guards; `Path` joins it under a
  home directory; `Display` gives the `~/`-form a message names it by. A leaf
  importing only the standard library and `shellquote/`, outside `core/` because the spellings
  sit in `core/`, `surface/cli` and `cmd/` alike. Its boundary test holds every
  other package to it (a literal naming the home, or a home value joined with a
  `.abcd`-led string), and leaves a repository's own `.abcd/` alone; a second
  test holds that no code names the computer's search settings
  (adr-2610030720195401).
- **`abcdrepo/`** — abcd's own repository's identity, its root commit, and the
  one "looks like abcd's source tree" layout check (`cmd/abcd/main.go`), read
  by every verb that behaves differently in abcd's own checkout or a copy of it
  (the report inbox's promotion and a lab's dual-binary gate read the root
  commit; the stale-binary remedy reads the layout). A
  standard-library leaf, so a light package reads it without importing the
  package that holds the rule it serves.
- **`shellquote/`** — the one POSIX-shell quoting primitive: `Single` is a
  value as one single-quoted word, an embedded quote closed, escaped and
  reopened, for every command abcd prints for a person to paste or writes into
  a script. A standard-library leaf outside `core/` so `abcdhome/` can use it;
  `TestOnlySingleQuotesForTheShell` refuses a private copy anywhere else.
- **`procgroup/`** — the one way a command is bounded together with what it
  starts: `Bound` makes it lead its own process group and makes its context's
  end kill that group through the pid its own handle holds, never by a
  pattern; `Lead` and `Kill` are the same two halves for a caller that keeps
  its own timer and select. The `abcd land` preflight and the status line's
  previous command use `Bound`; the runner's launcher and the tool installer
  use `Lead` and `Kill`. `Supervise` and `SuperviseArgs` give a group a leader
  that ends it with no word from abcd, once abcd is gone or a backstop passes: a
  model-matrix cell's harness, its hidden tests and a local model's server run
  under one, and `OnGroup` tells the run of each so its records name it.
  `RunToEOF` reads a command's output to EOF before
  it is waited for, so a command that answered is never reported as a wait
  that ran out (exec times its own copy from the command's exit): gitutil's
  context-bound runners, the forge clients, lsof, tailscale and the status
  line's previous command read through it.
- **`textwidth/`** — the one display-width measure, word wrap, fit to width
  and break by width (East Asian wide runes count two, the first two marks on
  a rune none and any other mark one, every other rune one, and the emoji
  selector the column an emoji picture adds; `WideColumns` counts an ambiguous
  rune two, for a terminal that draws them wide), a pure leaf with no
  terminal I/O. It sits outside
  `core/` and `term/` so the banner and the core's question row estimate measure
  text the same way without the core importing raw-mode terminal code.
- **`testtiming/`** — the one way a test judges how long something took
  (iss-2612022218392055): a `Bound` holds a measured run to a ratio of a
  reference measured in the same run, plus an allowance for a part a timer
  bounds, never under a floor, so a slow or loaded runner slows both alike;
  `Report` logs a measured time on every run, into CI's job summary too, so a
  time near its bound shows before it fails (iss-2612130829585719);
  `CutShort` judges a run a context or a kill ends against the work it ended;
  `CPU` is the process's CPU clock a cost is read off; `Await` waits for a
  sign that work elsewhere reached a point, for as long as `Patience` allows,
  a share of the time the test binary has left, never a fixed sleep, and
  `AwaitWithin` for a sign a fault would also give later, within a share of
  that fault's time. Imported only by tests; a standard-library leaf.
- **`surface/cli/`** — the default front door: a Cobra command tree that calls
  `core` and formats results as text or `--json`. Holds no business logic.
- **`surface/cli/ask/`** — the drawing of a question in a plain Terminal
  (spc-2610030911534855): the pure layout from a `question.Ask` to lines at a
  width and a colour rung, and the sanitising every part passes first. The
  width comes from `term.Size`; text is measured and wrapped through
  `textwidth`. One loop holds every drawn list in raw mode with the cursor
  hidden: a question's numbered list, and the plain list of `MultiSelect`,
  whose rows may come from outside and are masked as they are painted.
- **`surface/cli/drivescreen/`** — the drawing of `abcd drain --drive`
  (spc-2611251805244246): the model of a drive built from the loop's events
  and states as values of its own, and from it the start, the board and its
  views, the stop question, the outcomes, the closing summary and the plain lines, at a
  frame's width, look and colour rung, and `Live`, which redraws one region in
  place. It reads no environment, clock or file descriptor and imports nothing
  of the loop; `surface/cli`'s `driveScreen` maps the loop's values onto it and
  writes what it draws.
- **`surface/cli/summary/`** — the CLI's one summary renderer: a command's
  plain output as a title block, short warnings, facts (a count, then its
  noun), headline counts and a tree of groups, each line with an optional grey
  sub-line beneath it (the command that clears it, or context), and the one
  command to run next. Pure, like `ask`: a typed model and a frame (width,
  colour rung, locale) in, lines out, every string through `termsafe`, painted
  through the one palette (`term.Role`, on the colour ladder), ASCII glyphs
  without a UTF-8 locale, and cut with an ellipsis rather than wrapped: never
  wider than 52 columns, nor than the table it draws. One number per line:
  each fact, headline and row carries exactly one count, and context goes on
  its own grey line, never beside a value.
  `surface/cli`'s `summaryFrame` reads the frame; the drain dry run is its
  first user.
- **`surface/session/`** — the relay's HTTP front door, behind `abcd session
  serve`: the WebSocket at `/session` speaking `core/session`'s messages, the
  web sign-in's callback at `/auth/callback` and its exchange at
  `/auth/token` that adds the team's secret, `/config`,
  `/healthz`, and the origin and forwarded-address checks.
- **`surface/session/web/`** — the static session page `abcd session page
  --out` writes, embedded in the binary: the HTML, the page script, the
  stylesheet and the vendored, provenance-pinned editor bundle. The page joins
  a relay, edits the brief live, and sends the session back to GitHub as
  pre-filled issues or one pull request with the person's own token. No Node
  toolchain enters the repository (adr-47), so its tests are Go tests that pin
  the script's structure.
- **`surface/mcp/`** *(later)* — an additive front door exposing the same core
  verbs as `mcp:abcd:*` tools. Added once a surface is worth exposing; no core
  rework required because the core is transport-agnostic.

## Planned seams (added when a phase consumes them, never as dead scaffolding)

Per the project rule "wired or it isn't done," the remaining pluggable adapter
seams are introduced by the phase that first uses them, not pre-emptively. The
list is gated rather than trusted: the `index_drift` record-lint rule holds every
path in the marked region to being absent from the tree, so a seam that ships
cannot go on being described here as planned.

<!-- index: planned-seams -->
- **`adapter/oracle/`** — LLM review. Native default = host-delegated (the host
  runs subagents); opt-in plug-ins: claude CLI, Anthropic API, MCP oracle.
- **`adapter/history/`** — transcripts. Native default = redacted local store;
  opt-in: private companion/remote, specstory cloud.
- **`adapter/spec/`** — spec/task store. Native minimal default; opt-in: the companion harness
  `ccpm` at the convention level.
- **`adapter/run/`** — autonomous run. Native thin loop fallback; host backends:
  Claude Workflows, the companion harness's agent loop.
- **`registry/`, `config/`** — declarative wiring of chosen adapters.
<!-- /index -->

The full rationale is in the plan and the design record under
`.abcd/development/`.
