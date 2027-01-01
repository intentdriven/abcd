# Acknowledgements

abcd stands on ideas, tools, and writing from many sources. This file records them
in three parts: the **development** that built abcd, the **inspirations** that
shaped its design, and the **references** it draws on. Each entry is added in the
same change that lands what it records — the pull request that adopts a pattern,
cites a source in an ADR, or integrates a tool — so the list grows with the work
rather than being reconstructed later. Runtime dependencies are not listed here;
they live in `go.mod` and the licence notices they carry.

## Development

Development of abcd has been assisted by Claude Code (Anthropic). Per-commit
disclosure uses an `Assisted-by:` trailer; the human contributor is the author of
record and is responsible for all AI-assisted output — its correctness, licensing,
and fit for the project. See [`CONTRIBUTING.md`](.github/CONTRIBUTING.md).

External reports sharpen the record, and fix commits credit their reporters with
a `Reported-by:` trailer. A contributor
reported the README's undocumented git requirement and proposed the route-scoped
shape of the Requirements section the README carries
([#496](https://github.com/intentdriven/abcd/issues/496)), and surfaced the
failed-provisioning fallback whose guidance framed Go as a requirement it is not
([#494](https://github.com/intentdriven/abcd/issues/494)).

## Inspirations

Ideas and methodologies that shaped the design — not code abcd depends on.

- **"Redesigning source control at Anthropic" (Anthropic engineering, 2026-10-13,
  <https://www.anthropic.com/engineering/redesigning-source-control>)** — two
  observations from its account of agent-scale development, each reframed by an
  ideate run of 2026-10-14 before adoption: that an adversarial review can turn
  "overly defensive" and add validation and complexity no constraint requires,
  which became the rule that a reviewer's extra check names what it protects
  (itd-2610141646463379); and its "superfan" agents that each watch one
  component, which became a cheap event watcher that wakes an agent only when
  something needs action (itd-2610141646469491).
- **The International Code of Signals (International Maritime Organization)** —
  the maritime flag alphabet whose Alfa, Bravo, Charlie and Delta are encoded
  pixel-for-pixel as abcd's logo (itd-133, `internal/livery`): the halved
  white-and-blue swallowtail, the all-red swallowtail, the five-stripe and the
  three-band flags. The full-size logo is held to the standard's geometry by
  test; the compact variant declares itself an approximation rather than
  claiming a fidelity three rows cannot carry.
- **The Reproducible Builds project (<https://reproducible-builds.org>)** — the
  practice of making a build's output a pure function of its source, by fixing
  every input a build would otherwise pick up from the machine: entry order,
  timestamps, file modes. The release's plugin archive follows it
  (`internal/core/launch/archive.go`: sorted entries, one fixed timestamp,
  normalised modes, stored uncompressed), because its digest is committed by the
  ship and must be reproduced from the tagged commit before the release can
  publish (adr-2609231048308186).
- **The Now / Next / Later view (Janna Bastow, ProdPad)** — the undated
  view of product sequence in three horizons, offered as the field's
  replacement for a dated plan. abcd renders it rather than keeping it
  (adr-2609212115255771, itd-2609212103568351, `internal/core/statusblock`):
  the bare board and the site's record health page compute Now from the build's lanes
  and the pick's head, Next from the readiness gate and Later from the rest of
  the shelves, so the three horizons are a report of the record and no one
  maintains them.
- **The grouped command lists of kubectl and Terraform** — kubectl's help lists
  its commands under labelled sections (beginner, intermediate, deploy, cluster
  management) and Terraform's separates its main commands from all the others.
  abcd's help takes the same shape (itd-146, `internal/surface/cli/helpgroups.go`):
  the person's verbs under five labelled groups, and the verbs agents and hosts
  call in a second block behind one flag. The mechanism is the command groups
  of the CLI framework abcd already uses, so the pattern arrives with no new
  dependency.
- **The Command Line Interface Guidelines (<https://clig.dev>)** — their advice
  that a command's help opens with a concise description of what the command
  does. abcd holds that line to one form (itd-2609212113220149,
  `internal/core/surface/sentences.go`): what the verb does, what it writes, and
  when it refuses, declared once and rendered on the command list, the verb's
  `--help` and its plugin page, so the line an agent chooses a verb by answers
  the questions it asks before the call. Their standard flag names and their
  advice to warn before removing a spelling shape the verb consolidation
  (itd-2609212130136102): the version is the root's `--version`, a mode of one
  action is a flag rather than a sub-verb, and every moved spelling answers
  with its successor for one release before it goes.
- **The NO_COLOR convention (<https://no-color.org>)** — the environment
  variable that asks a program to emit no colour, and specifically its rule
  that the variable counts when *present and not empty*, whatever its value.
  That rule is what abcd's colour ladder implements (itd-112,
  `internal/term`), and the precedence test pins the empty-string case that a
  presence-only reading would get wrong.
- **golang.org/x/term (The Go Authors, BSD-3-Clause)** — the terminal package
  abcd reads a window's size through (`internal/term`), so a question drawn in
  a plain Terminal is laid out at the width the person sees
  (itd-2610030810370060). It is named here rather than in `go.mod` alone,
  because the intent's decision 5 adopted it by name, a sign-off the record
  keeps.
- **Sigstore (sigstore-go, The Sigstore Authors, Apache-2.0,
  <https://github.com/sigstore/sigstore-go>)** — the library `abcd update`
  verifies a release's build provenance through before it swaps the binary
  (`internal/core/update/provenance.go`): the SLSA provenance the release
  workflow signs is checked against the Sigstore public-good trusted root, with
  the signer pinned to abcd's release workflow and the statement naming the
  downloaded bytes. Like golang.org/x/term it is named here rather than in
  `go.mod` alone, because the product thinker signed it and its transitive
  modules off by name ([dcn-2610140000000002](.abcd/work/decisions/dcn-2610140000000002-the-product-thinker-signed-off-on-github.md), 2026-10-14).
- **"20 Must-Know Agentic AI Terms" (Andreas Horn, LinkedIn, 2026)** — the
  practitioner term list whose assessment seeded the terminology crosswalk
  (itd-100, `docs/reference/terminology.md`). Credited as the prompt, not a
  source: every crosswalk citation is to a primary anchor, and the crosswalk's
  admission rule (no single-author coinages, no aggregators) was formulated in
  reaction to it. The post's URL was not recoverable when this entry was
  completed; the credit stands on title, author, platform and year.
- **"AI puts people in a moral crumple zone" (Sylvain Bangma, LinkedIn, 2026,
  <https://www.linkedin.com/posts/sylvain-bangma_ai-puts-people-in-a-moral-crumple-zone-share-7498728574032494592-CnjG>)**
  — the three conditions that hollow out a human in the loop: no transparency
  into what the automation did, no authority to change anything, and a drive
  for efficiency. abcd adopts them as a standing test rather than a metaphor
  (rfc-3), which is what turns Elish's diagnosis into something a design can be
  measured against. The post arrives independently at tiered routing, where
  higher-stakes work goes to people and lower-stakes work to automation, which
  is the shape of abcd's verification ladder (itd-173).
- **Agentic Context Engineering (ACE)** — the append-only-delta model of a
  self-improving instruction record, and the two failure modes it names —
  *brevity bias* and *context collapse* — which itd-81 cites to strike itd-5's
  "shorter by >10%" prompt tiebreak.
- **Amazon "Working Backwards"** — the press-release format of abcd's intents.
- **Apple's Keychain and its `security` command (Apple)** — the macOS home of
  the credential store's keychain home: an item per credential under the
  service name `abcd`, added through the command's interactive mode with the
  value as hex on stdin so it never reaches an argument, and read back with
  `find-generic-password -w` (itd-2609221017023290).
- **Architecture Decision Records (MADR)** — the shape of the decision record.
- **CARL (Context Augmentation & Reinforcement Layer, Christopher Kahler,
  MIT)** — the just-in-time rule-injection mechanism (a prompt hook, a JSON
  rule source, recall keywords, dedup, down to the `*<DOMAIN>` star-command)
  that abcd's rules loader re-implements natively with plugin-bundled
  defaults (itd-3, `internal/core/rules`). The record's own comparison is
  "structurally identical": the pattern is adopted, the tool never depended
  on. <https://github.com/ChristopherKahler/carl>
- **ccpm (Claude Code PM, Automaze)** — the markdown spec/task conventions
  (PRD → epic → issue, directory-as-store) that abcd's native spec layer is
  convention-compatible with, and the designated deeper backend of the spec
  seam (ADR-24, ADR-26). <https://github.com/automazeio/ccpm>
- **Citation Style Language (CSL-JSON)** — the bibliography format of the
  confidential-sources design (itd-76), whose reserved `custom` field carries
  the confidentiality metadata.
- **Claude Code's permission and sandboxing model** — the posture adr-42 adopts
  for `abcd guard`: an argument-constraining command pattern is documented as
  fragile agent steering rather than a boundary, an unsound pattern is refused
  outright instead of shipped, and the enforcing control sits at the execution
  layer.
  <https://code.claude.com/docs/en/permissions>
- **Claude Code's plugin manifest reference (Anthropic)** — the fact
  adr-2610050711287503 rests on: a plugin's settings honour only `agent` and
  `subagentStatusLine`, so the status line is the one entry abcd writes into
  the person's user settings, and only with consent, while every hook abcd
  needs lives in the plugin's own `hooks/hooks.json`.
  <https://code.claude.com/docs/en/plugins-reference>
- **Claude Code's print mode (Anthropic)** — the first command-line runner a
  delegated role can be routed through (itd-2609201916056194,
  `internal/core/runner`): print mode with `--bare`, so a target repository's
  hooks, plugins and configured servers do not run, the stream-json event stream
  as the transcript, and `--permission-mode dontAsk` with the role's tools
  allowed, since no one is there to answer a prompt; a launch that grants the
  shell instead names `--permission-prompt-tool`, served over MCP by
  `abcd guard approve` from an inline `--mcp-config`, so the guard answers its
  prompts (iss-2610161612203555), the answer in the allow/deny shape the Agent
  SDK's approval docs give.
  <https://code.claude.com/docs/en/headless>,
  <https://code.claude.com/docs/en/agent-sdk/user-input>
- **Configuration layering in git, Cargo, VS Code, Claude Code, ESLint and
  Terraform** — the grounds for adr-2611011332427073's single precedence rule
  (bundled, home, repository, the person's gitignored per-repository file,
  invocation) and its three per-key exemptions: git's
  protected-configuration-only `safe.directory`, VS Code's user-only machine
  and application scopes, Claude Code's deny-from-any-scope rule, Terraform's
  per-user CLI credentials, and ESLint's removal of personal configuration in
  v8.0.0 as the case against a personal layer beating the project.
  <https://git-scm.com/docs/git-config>,
  <https://doc.rust-lang.org/cargo/reference/config.html>,
  <https://code.visualstudio.com/docs/configure/settings>,
  <https://code.claude.com/docs/en/settings>,
  <https://eslint.org/docs/v8.x/use/configure/configuration-files>,
  <https://developer.hashicorp.com/terraform/cli/config/config-file>
- **Go's plugin package, GitHub CLI extensions, HashiCorp go-plugin, SLSA
  and VS Code workspace trust** — the grounds for adr-2611011813195749
  (no code that writes records is loaded at run time; abcd is extended at
  pinned capability seams) and adr-2611011813190527 (a repository declares a
  sequence's shape, never a widening flag): the plugin package's exact-build
  rule, the absence of provenance checks for PATH-discovered extensions, an
  RPC handshake that is no security measure, provenance that covers only a
  build's own artefacts, and tasks that never run automatically in an
  untrusted workspace.
  <https://pkg.go.dev/plugin>,
  <https://cli.github.com/manual/gh_extension>,
  <https://github.com/hashicorp/go-plugin>,
  <https://slsa.dev/spec/v1.0/threats>,
  <https://code.visualstudio.com/docs/editing/workspaces/workspace-trust>
- **Cloudflare Workers and its v4 API (Cloudflare)** — the host the one
  provider behind `abcd site setup`'s hosting seam targets: an assets-only
  Worker deployed by the pinned `wrangler-action`, created, routed and
  addressed through the Workers, domains and subdomain endpoints
  (itd-2609061543533170). <https://developers.cloudflare.com/api/>
- **Conftest (Open Policy Agent)** — the severity→exit-code convention (`0`
  clean / `1` warnings / `2` any error) the `abcd lint` verb adopts for its
  tri-state exit, taken as vocabulary without adopting the Rego engine (itd-85).
- **CriticGPT (OpenAI)** — the injected-bug construction behind itd-81's
  calibration corpus: natural defects are unlabelled, so ground truth is
  manufactured by reintroducing defects whose class is already known.
- **Cursor's terminal command controls** — the decisive negative precedent
  behind adr-42: a shipped command denylist bypassed via `bash -c`, subshells
  and base64, replaced by an allowlist, which was then bypassed by poisoning an
  allowed command's environment, published as GHSA-82wg-qcm4-fp2w /
  CVE-2026-22708 (identifiers as recorded during the iss-272 investigation; the
  advisory host was unreachable when this entry was written). abcd takes the
  lesson, not the mechanism.
  <https://cursor.com/security>
- **DITA subject scheme maps** — the controlled-vocabulary pattern behind the
  persona registry: a field's legal values live in a dedicated registry file
  and a processor flags unbound values (the `persona_registry` lint rule).
- **Diátaxis (Daniele Procida, CC-BY-SA 4.0)** — the four-type model behind
  the user documentation, and the orientation phrasing the docs folder pages
  adapt in their one-line descriptions — which is why this entry carries the
  author and the licence, not only the idea. <https://diataxis.fr>
- **Dieter Rams's "Weniger, aber besser"** — the less-but-better maxim
  adopted as a guiding principle
  (`.abcd/development/principles/less-but-better.md`): reach for the
  subtraction first.
- **Domain-Driven Design (bounded contexts)** — the surface boundaries.
- **Doorstop** — the suspect-link fingerprint mechanism adopted for intent
  dependency edges (itd-78), and the store-one-direction/derive-the-reverse
  link model the edge schema follows (shared with OpenFastTrace and
  Sphinx-Needs).
- **GEPA (reflective prompt evolution)** — the score → reflect-on-failing-traces
  → minimal-delta → re-score loop that itd-81 adopts as a human-approved manual
  procedure rather than as a library dependency.
- **GitHub Apps' documented installation-token flow** — a JSON Web Token signed
  RS256 with the App's private key, exchanged for an installation access token
  scoped to one repository's contents and revoked after use, which
  the scaffolded dependency-reauthor script and the reservation sweep perform
  with openssl, curl and jq rather than through an added action
  (itd-2609221842494980).
  <https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app>
- **Go's embedded build info (`runtime/debug.BuildInfo` VCS stamping)** — the
  source of the running binary's vintage that itd-111's staleness detection
  reads (build revision and the `vcs.modified` dirty flag), with its documented
  stamping holes driving the first-class *unknown* outcome.
- **Google's Vertex AI REST reference (generateContent and
  streamGenerateContent)** — the protocol the vertex kind's adapter speaks
  (`internal/adapter/vertexai`): the system instruction and user content a
  host's brief is rendered into, the `generationConfig` fields a row may set,
  the server-sent events of `streamGenerateContent` with `alt=sse` read back
  until a finish reason, the express-mode `x-goog-api-key` header the key
  travels in, and the AIP-193 error envelope quoted from a failed call
  (adr-2612081302311943, itd-2612081243126597).
  <https://docs.cloud.google.com/vertex-ai/generative-ai/docs/reference/rest/v1/projects.locations.publishers.models/streamGenerateContent>
  <https://google.aip.dev/193>
- **GTFOBins** — the `shell` / `command` function taxonomy, which names the
  class `abcd guard` is exposed to (a binary that spawns a shell or runs a
  command) and, by its privilege-escalation inclusion criterion, demonstrates
  that no curated list covers abcd's threat: `nice`, `setsid`, `stdbuf` grant no
  privilege and are perfect bypasses (adr-42). <https://gtfobins.github.io>
- **gitleaks (Zachary Rice, MIT)** — the canonical aws-access-token prefix
  family the launch scanner's AWS rule deliberately narrows (self-declared
  at `internal/adapter/scanner/patterns.go`), the openai-api-key rule whose
  legacy shape and sk-admin- prefix the scanner adopts beside it
  (iss-2610040202190813, iss-2610040452174484), the prefix-anchored vendor
  rules (npm, GitLab, Hugging Face, DigitalOcean, Vault, Shopify, PyPI,
  SendGrid, Slack webhooks) whose shapes its native set follows, and the
  full-history secret scan CI runs as the authoritative backstop behind
  abcd's own fast pre-push pass; and the scanner a repository opts into with
  `.abcd/config/gitleaks.json`, which abcd runs beside its native scanner in
  every scan it makes (iss-2608291814575788). <https://github.com/gitleaks/gitleaks>
- **Homebrew's auto-update-on-use and the `update-notifier` pattern (npm)** — the
  UX grammar itd-111 keeps (cached comparison, a gentle nudge, a one-command
  fix) while rejecting their implicit background network check: abcd implements
  the same grammar over disk-only sources, and the network answers only an
  explicit `--check` (adr-38).
- **Homebrew (BSD-2-Clause)** — the package manager the tool registry's install
  steps run (`brew install <formula>`, on macOS and on Linux), chosen as the one
  manager with a single fixed command on both supported platforms, so an
  explained install is an argv abcd can show exactly and run only on a yes
  (itd-63). <https://brew.sh>
- **git's editor hand-off (`GIT_EDITOR`, then `$VISUAL`, then `$EDITOR`)** — the
  order and the shape bare `abcd report` follows to open the report skeleton:
  `$VISUAL` before `$EDITOR`, run through the shell so the setting may carry
  arguments, with the file passed as a positional parameter rather than spliced
  into the command (itd-2609221656361680).
- **git's "behind upstream" notice** — the disk-only precedent itd-111 follows:
  a comparison against locally cached refs, refreshed only by an explicit fetch,
  never a background poll.
- **Karpathy's LLM-wiki gist (Andrej Karpathy, 2026)** — the three-layer
  raw-sources → wiki → schema pattern the `.abcd/memory/` substrate is
  structured on (itd-36, brief `05-internals/07-memory`), and the
  no-accumulation critique of query-time retrieval it answers. The gist
  declares itself "designed to be copy pasted to your own LLM Agent".
  <https://gist.github.com/karpathy/442a6bf555914893e9891c11519de94f>
- **Leases (Cary G. Gray and David R. Cheriton, 1989)** — the time-bounded
  grant a holder must renew or lose, which is how `abcd implement claim` makes
  a record the unit of exclusion between two sessions without a lock manager:
  the claim is a lease, and a session that dies holding one strands nothing
  once it has passed (itd-2609221656373558). "Leases: an efficient
  fault-tolerant mechanism for distributed file cache consistency", SOSP 1989.
  <https://doi.org/10.1145/74850.74870>
- **Lease breaks and delegation recalls (Microsoft's SMB2 protocol
  specification, MS-SMB2 2.2.23.2 and 2.2.24.2; RFC 8881, NFSv4.1, § 20.2
  CB_RECALL and § 18.6 DELEGRETURN), with Git LFS's locking API as the
  contrast** — the holder is asked to give way and itself chooses a narrower
  state or returns what it holds, which is the shape of the request to release
  or narrow a reservation (itd-2612092137574573, adr-2612092147248131); unlike
  both protocols abcd has no server to revoke a holder that does not answer,
  and unlike Git LFS's forced unlock nobody but the holder releases a hold.
  <https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-smb2/048aae06-3421-418b-85b3-0f7605749596>
  <https://www.rfc-editor.org/rfc/rfc8881.html>
  <https://github.com/git-lfs/git-lfs/blob/main/docs/api/locking.md>
- **Keeping untrusted text away from an agent as free text (CaMeL, arXiv
  2503.18813; design patterns for securing agents against prompt injection,
  arXiv 2506.08837)** — what a peer pushes reaches an agent only as fixed
  fields judged against the reader's own view, and a request to release a hold
  shows only paths the reader can vouch for: the holder's own footprint and
  entries of the default branch (itd-2609151838312703, itd-2612092137574573,
  adr-2612092147248131).
  <https://arxiv.org/abs/2503.18813>
  <https://arxiv.org/abs/2506.08837>
- **libsecret's `secret-tool` (GNOME, LGPL)** — the Linux home of the
  credential store's keychain home, reached through the freedesktop secret
  service: `store` reads the value from stdin and `lookup` prints it, each
  item keyed by service `abcd` and the credential's name
  (itd-2609221017023290).
- **The Linux kernel's coding-assistants policy** — the `Assisted-by:` attribution
  model abcd adopts for AI-assisted commits.
- **mattpocock/skills (Matt Pocock, MIT)** — four adaptations: the
  glossary-file format (each term a frontmattered Markdown file with aliases
  and forbidden synonyms) behind the brief's terminology glossary; the
  "grill me" frontier-questioning pattern — an interview that advances by
  asking only what the answers so far cannot settle — adapted as the frontier
  rounds of the brief-creation interview (itd-142); the three-clause ADR
  admission test (hard-to-reverse, surprising-without-context, real
  trade-off) adopted as adr-7's decision gate; and the `to-prd` PRD section
  shape itd-27's silent synthesis phase follows.
  <https://github.com/mattpocock/skills>
- **The Model Context Protocol** — the protocol the RepoPrompt reviewer route
  speaks (`internal/adapter/repoprompt`, itd-6): its Streamable HTTP
  transport, spoken with the standard library alone (JSON-RPC 2.0 over POST,
  an answer as one JSON body or as server-sent events, the `Mcp-Session-Id`
  and `MCP-Protocol-Version` headers), and the initialize, `tools/list` and
  `tools/call` exchanges one review takes.
  <https://modelcontextprotocol.io/specification/2025-06-18/basic/transports>
- **The MCP conformance framework** — the model for itd-22's host parity
  report and conformance checks (adr-2612090323109607): requirements stated
  per revision, checks marked required or informative and reported apart, and
  a baseline of known gaps scoped to individual checks, which the ADR keeps
  only for degradations that each name an open issue and refuses for a
  missing function on a supported host.
  <https://github.com/modelcontextprotocol/conformance>
- **GitLab's documentation-testing severity policy** — the warn-then-promote
  discipline the writing-style guide's preamble adopts: deterministic prose
  checks may block, heuristics stay advisory, and a rule is promoted to
  blocking only after every existing occurrence in the corpus is fixed.
- **kapa.ai's "Writing documentation for AI" guidance** — the position that
  documentation which works for AI is well-structured human documentation
  (analogised to screen-reader accessibility), which seeded the
  audience-by-placement ratification (adr-53) and the guide's
  self-contained-sections rule.
  <https://docs.kapa.ai/improving/writing-best-practices>
- **opencode (SST)** — the second command-line runner a delegated role can be
  routed through (itd-2609201916056194, `internal/core/runner`): run mode with
  JSON events and `--pure`, so no external plugin the repository configures
  runs, and the environment switches that keep the repository's project
  configuration, `CLAUDE.md` and skills out of the run (ruling OC1); the
  project-configuration switch is read from its source, which documents what
  the published pages do not. <https://opencode.ai/docs/cli/>
  <https://github.com/anomalyco/opencode>
- **OpenAI's Chat Completions API** — the protocol the OpenAI-compatible API
  adapter speaks (`internal/adapter/openaiapi`): the system and user messages a
  host's brief is rendered into, the sampling fields a row may set, and the
  `choices[0].message` answer read back, so any provider speaking it is
  configuration and never code (itd-2609081951381895).
  <https://platform.openai.com/docs/api-reference/chat>
- **OpenAI Codex's sandbox/approval split** — the vocabulary adr-42 borrows for
  naming what a parse layer is: the OS-enforced sandbox is the boundary, the
  approval policy is "a workflow choice layered on top of" it, and the pattern
  engine carries no threat model.
  <https://github.com/openai/codex>
- **OpenRouter** — the first aggregator the API adapter reaches, one
  OpenAI-compatible address and one key serving many vendors' models, whose
  reach is the reason adr-2609221009491186 makes every provider default-deny by
  model, its allowlist alone deciding under adr-2609300107513982
  (itd-2609081951381895).
  <https://openrouter.ai/docs>
- **llama.cpp (ggml-org)** — the running counts its server tells of the tokens
  it has written and the time it took, which an experiment's run reads a local
  model's speed from. Read as behaviour from the server's source; nothing is
  copied. <https://github.com/ggml-org/llama.cpp/tree/master/tools/server>
- **PAUL (Plan-Apply-Unify Loop, Christopher Kahler, MIT)** — the
  mandatory-closure loop discipline whose four escalation states itd-1
  lifts into the intent lifecycle, alongside acceptance-criteria-first
  development. The patterns are adopted into abcd's own primitives; the
  tool is never depended on, since two scaffolders fighting over a
  project's structure would be the wrong outcome.
  <https://github.com/ChristopherKahler/paul>
- **Priority inheritance (real-time scheduling)** — the derived-priority rule
  of the intent dependency graph (itd-78): a minor blocker of a major intent
  computes to major.
- **repolinter** — the declarative rule-object schema (`id` / `severity` /
  `where` / `fix` / `policyInfo`) the `abcd lint` rule model adapts as data,
  separate from the evaluator (itd-85). The tool itself is archived and is not a
  dependency.
- **RepoPrompt** — the reviewer the opt-in `oracle.review = rp` route sends a
  build lane's ruthless and security reviews to, over the MCP server the person
  runs on their own machine (itd-6, `internal/adapter/repoprompt`): RepoPrompt
  answers with whichever model the person configured in it, and abcd never
  starts, installs or configures it. <https://repoprompt.com>
- **The Rust RFC process** — the required "Prior Art" section on intents.
- **signulll's post on product thinkers (<https://x.com/signulll/status/2030404483897815089>)** —
  the *product thinker* framing: the person who holds a product's why, who it
  is for and what it should do, without needing to command the how of the
  code. It names the first of abcd's two roles, defined in the glossary
  (`core/product-thinker`) and the roles page, and credited in
  `docs/explanation/rationale.md`.
- **SpecStory** — the hosted session-transcript capture the native history
  store replaced (adr-29), and the named opt-in cloud backend of the history
  seam; the `specstory-import` provenance kind keeps transcripts it captured
  importable. The relationship mirrors ccpm's on the spec seam: a designated
  deeper backend, never a dependency. <https://specstory.com>
- **sudo's `NOEXEC` tag and the sudoers(5) shell-escape statement** — thirty
  years of the same job, and the normative form of adr-42's conclusion:
  restricting users to programs that offer no shell escape "is often
  unworkable", so the answer is an execution-layer control that revokes the
  capability, not a list of the programs that hold it.
  <https://manpages.ubuntu.com/manpages/noble/en/man5/sudoers.5.html>
- **Tailscale (Tailscale Inc.)** — the private network the dashboard is
  reached through (itd-2610032150577708): it listens on the computer's own
  Tailscale addresses and asks Tailscale's own `whois` lookup who each
  connecting device is, through the `tailscale` command as an adapter
  (`internal/adapter/tailscale`), never bundled and never configured by abcd.
  <https://tailscale.com>
- **Go's cross-origin protection (`net/http.CrossOriginProtection`, The Go
  Authors, BSD-3-Clause)** — the header-based request-forgery check the
  dashboard's writes pass through: over plain HTTP it judges a request's
  Origin against its Host, with no token to keep.
  <https://pkg.go.dev/net/http#CrossOriginProtection>
- **Figure 1 of a published paper, not named in the record**: the
  dashboard's flow view (itd-2610032150577708, decision 70) adapts the
  figure's shape, not its drawing: the product brief over intention,
  specification and implementation, the checks beneath them, the outcome
  along the foot, and the loops that send work back. The paper reaches the
  record through a private list of the product thinker's, and a private
  source is not named in a public file without its owner's word, so this
  entry credits the figure without naming the paper (dcn-2612021747554616)
  and names it once the product thinker says it may be public. The
  dashboard draws the flow without a caption (decision 76).
- **go.yaml.in/yaml (The YAML Project, MIT and Apache-2.0,
  <https://github.com/yaml/go-yaml>)** — the parser the scaffold reads a
  workflow's jobs with (`internal/core/launch/scaffold`). The release binary
  already held it through its signature-verification dependencies, so importing
  it directly adds no module.
- **coder/websocket (Coder, ISC, <https://github.com/coder/websocket>)** —
  the WebSocket library the brief session's relay speaks through
  (`internal/surface/session`, spc-2610141709430146 step 1): one module with
  no dependencies of its own. Like golang.org/x/term it is named here rather
  than in `go.mod` alone, because the product thinker approved it by name as
  the one dependency the relay adds.
- **The rascals demo repository's join pattern** — the precedent for how a
  person joins a brief session and how a team runs its relay
  (itd-2610091016262335, adr-2610091016270711): a six-character code from a
  31-symbol alphabet with the look-alike characters left out, drawn from a
  cryptographic source; wrong codes limited per address, an IPv6 visitor
  counted by its /64, and the forwarded address trusted only behind a
  declared proxy; and one free Render web service, deployed from a Blueprint
  with its secret unsynced, serving every room. `internal/core/session` and
  `abcd session blueprint` follow it.
- **Yjs, y-protocols and y-codemirror.next (Kevin Jahns and contributors,
  MIT), CodeMirror 6 (Marijn Haverbeke and others, MIT) and
  qrcode-generator (Kazuhiko Arase, MIT)** — the brief session page's shared
  document, presence, Markdown editor and QR code
  (`abcd session page`, spc-2610141709430146 step 3), vendored as one
  provenance-pinned bundle the binary embeds (adr-2610141949110653); every
  bundled package and its licence is listed in
  `internal/surface/session/web/vendor/`. <https://yjs.dev>
  <https://codemirror.net> <https://github.com/kazuhikoarase/qrcode-generator>
- **The W3C Web Annotation Data Model's TextQuoteSelector** — the shape of a
  guest's suggestion on the session page: the quoted passage with up to 32
  characters of context either side, the fallback a team member's page
  locates the passage by when the suggestion's relative positions no longer
  resolve. <https://www.w3.org/TR/annotation-model/#text-quote-selector>
- **PKCE (RFC 7636), the IETF's OAuth 2.0 for Browser-Based Applications and
  the OAuth 2.0 Security Best Current Practice (RFC 9700)** — the session
  page's GitHub sign-in: an S256 challenge and a random state held in session
  storage across the redirect, with the code exchanged by the team's relay as
  the token-mediating backend, and the redirect bound to the relay's own
  registered callback, so the code reaches only a destination GitHub binds
  (adr-2610161400542916's amendment).
  <https://www.rfc-editor.org/rfc/rfc7636>
  <https://datatracker.ietf.org/doc/draft-ietf-oauth-browser-based-apps/>
  <https://www.rfc-editor.org/rfc/rfc9700>
- **TruffleHog (Truffle Security)** — the optional deeper secret scanner the
  `scan.deep` recommendation keys on when the binary is present
  (`internal/core/ahoy`); integrated as an opt-in engine, never bundled.
  <https://github.com/trufflesecurity/trufflehog>
- **Shape Up (Ryan Singer, Basecamp, 2019, <https://basecamp.com/shapeup>)
  and the Kubernetes enhancement proposals' graduation criteria
  (<https://github.com/kubernetes/enhancements>)** — the two precedents for
  keeping the pieces of a piece of work inside its own record rather than in a
  child record family: Shape Up's scopes live in the pitch, and a KEP's
  graduation criteria in the proposal. abcd's steps follow them
  (adr-2609212115255771, decision 4; itd-2609212103565953): a spec lists its
  steps under a `## Steps` section (`internal/core/spec/steps.go`), and a
  remainder carries forward the steps not yet landed.
- **Inverse document frequency (Karen Spärck Jones, "A statistical
  interpretation of term specificity and its application in retrieval",
  *Journal of Documentation* 28, 1 (1972), 11–21,
  [doi:10.1108/eb026526](https://doi.org/10.1108/eb026526))** — the idea that a
  term few documents carry says more about a document than one most of them
  carry. The filing-time match weights every shared term by it
  (itd-2609212137116617, `internal/core/record/match`), so the words common to
  the whole record do not make two unrelated findings look alike. Linear's
  similar-issue detection, advisory and at issue creation (cited in itd-84),
  is the precedent for running the match at filing and never refusing on it.
- **AGENTS.md (Agentic AI Foundation, under the Linux Foundation,
  <https://agents.md>)** — the open, host-agnostic format for a repository's
  instructions to coding agents: one Markdown file at the root that any agent
  reads. abcd adopts it as its conventions router: the `conventions-router`
  lint rule (`internal/core/repolint/rule_router.go`) requires one at a
  repository's root, `abcd ahoy` can write abcd's conventions section into it
  (`internal/core/ahoy/marker.go`), and a host-named instructions file is kept
  only as a bridge to it.
- **Inspect AI (UK AI Security Institute, <https://inspect.aisi.org.uk>) and
  Harbor (the Terminal-Bench harness, <https://github.com/harbor-framework/harbor>)**
  — two evaluation harnesses whose per-trial records a model-matrix run's trial
  record maps onto field by field, and back (itd-2610161733316518,
  `internal/core/matrix/export.go`), so a later move to either replaces only the
  scheduler. The mapping is pinned to the sources read on 2026-10-23: Inspect's
  `EvalSample` (log version 2) at
  [`UKGovernmentBEIS/inspect_ai@157980923b29`](https://github.com/UKGovernmentBEIS/inspect_ai/blob/157980923b2993d2496a8d150c81f32465f15991/src/inspect_ai/log/_log.py)
  and Harbor's `TrialResult` (0.24.0) at
  [`harbor-framework/harbor@d0fe0b24703f`](https://github.com/harbor-framework/harbor/blob/d0fe0b24703f4e53806be5cb3b5e07d622aebbfa/src/harbor/models/trial/result.py).
  abcd runs neither and depends on neither.
- **Audit sampling and its evidence: ISA 530 (IAASB,
  <https://www.ifac.org/system/files/publications/files/A028%202012%20IAASB%20Handbook%20ISA%20530.pdf>);
  the selective labels problem (Lakkaraju et al., KDD 2017,
  <https://www.cs.cornell.edu/home/kleinber/kdd17-selective.pdf>); the rule of
  three (Hanley and Lippman-Hand, *JAMA* 1983, as restated by Newman, *JAMA*
  1995, <https://jamanetwork.com/journals/jama/article-abstract/389714>);
  automation bias (Parasuraman and Manzey, *Human Factors* 2010,
  <https://pubmed.ncbi.nlm.nih.gov/21077562/>; Singh et al., FSE 2026,
  <https://susi.usi.ch/usi/documents/336576>); studies of agent pull requests
  and automated review (Oukay et al., MSR 2026,
  <https://2026.msrconf.org/details/msr-2026-mining-challenge/27/>; Ehsani et
  al., <https://arxiv.org/html/2601.15195>; CR-Bench,
  <https://arxiv.org/html/2603.11078v1>); the NIST AI Risk Management
  Framework (<https://nvlpubs.nist.gov/nistpubs/ai/NIST.AI.100-1.pdf>); and
  Google's postmortem practice (*Site Reliability Engineering*, ch. 15,
  <https://sre.google/sre-book/postmortem-culture/>)** — the grounds for a
  person spot-checking what agents changed with no person reading it
  (itd-2610301750162657): a sample no agent can steer, drawn across every
  group the rule sorts, read before the automated verdict, honest about what a
  clean read rules out, and each finding turned into a person's change to the
  rule. The evidence is
  `.abcd/development/research/notes/2026-10-30-spot-check-unattended-changes-sota.md`.
- **drand and its quicknet chain (the League of Entropy,
  <https://drand.love>) and CIRCL (Cloudflare, BSD-3-Clause,
  <https://github.com/cloudflare/circl>)** — the public randomness the
  spot-check draws by, and the library it checks each round with
  (`internal/core/spotcheck/beacon.go`, itd-2610301750162657): one round of
  the quicknet chain is fetched over HTTPS, its BLS signature verified against
  the chain's pinned public key through CIRCL's `sign/bls`, and the round's
  randomness keys the draw, so no agent can choose which items a person
  reads. CIRCL is named here rather than in `go.mod` alone because the intent
  adopted it by name
  (`.abcd/development/research/notes/2026-10-31-drand-beacon-verification-sota.md`).
- **Safe-fix tiers in linters (Ruff, <https://docs.astral.sh/ruff/linter/>;
  ESLint, <https://eslint.org/docs/latest/extend/custom-rules>) and the
  static-analysis lessons of Google (Sadowski et al., "Lessons from Building
  Static Analysis Tools at Google", *Communications of the ACM* 61, 4 (2018))
  and Facebook (Distefano et al., "Scaling Static Analyses at Facebook",
  *Communications of the ACM* 62, 8 (2019))** — the evidence that a finding
  fixed where it is found gets fixed while a filed one mostly does not, and the
  test for which fixes need no decision: one that keeps the meaning. The
  fix-in-place discipline (itd-2610271130017437) follows them; the evidence is
  `.abcd/development/research/notes/2026-10-27-fix-in-place-or-file-sota.md`.
- **Evidence on how agents learn and use a tool: SWE-agent's ablations (Yang
  et al., 2024, <https://arxiv.org/abs/2405.15793>); troubleshooting
  documents for tool-call repair (Tsay et al., 2025,
  <https://arxiv.org/abs/2510.17874>); augmented tool descriptions (Hasan et
  al., 2026, <https://arxiv.org/abs/2602.14878>); and context files (Gloaguen
  et al., 2026, <https://arxiv.org/abs/2602.11988>). Practice from
  `kubectl explain` (<https://kubernetes.io/docs/reference/kubectl/generated/kubectl_explain/>),
  rustc's error codes and `rustc --explain`
  (<https://doc.rust-lang.org/error_codes/error-index.html>), the Model
  Context Protocol's handling of input-validation errors (specification
  2025-11-25, <https://modelcontextprotocol.io/specification/2025-11-25>), and
  clap's retirement of its YAML builder
  (<https://github.com/clap-rs/clap/issues/3087>)** — the grounds for an agent
  learning a command from the running program (itd-2610301346085246), for
  refusals that carry a code and the next command (itd-2610301428378830) and
  for a practice run before a write (itd-2610301428390406): a short answer
  from the binary over a long page, fix-oriented guidance over reference text,
  and command facts held in code rather than in a hand-edited data file.
- **Living documentation
  (Cyrille Martraire, <https://speakerdeck.com/cyriux/leaving-documentation-or-living-documentation>);
  spec-driven tools as reviewed by Birgitta Böckeler
  (<https://martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html>);
  outdated references in documentation (Tan, Wagner and Treude,
  <https://arxiv.org/abs/2212.01479>); Stripe's Markdoc
  (<https://stripe.dev/blog/markdoc>); MDN's merger of its curriculum into its
  learning area (<https://developer.mozilla.org/en-US/blog/curriculum-learn-web-development>);
  the Rust Reference's tested examples
  (<https://rust-lang.github.io/reference/dev-guide/print.html>); Exercism's
  configlet (<https://exercism.org/docs/building/configlet>); Mattermost's
  docs-impact labels
  (<https://docs.mattermost.com/developers/contribute/more-info/getting-started/labels>);
  the Kubernetes release docs handbook
  (<https://github.com/kubernetes/sig-release/blob/master/release-team/role-handbooks/docs/README.md>);
  and Charm's vhs-action (<https://github.com/charmbracelet/vhs-action>)** —
  with the Diátaxis framework credited above, the grounds for rendering each documentation page from its one home
  (itd-2611011151475128), catching a hand edit and offering it back to its
  source (itd-2611011151512956) and a second authored surface for how-to
  guides and learning material (itd-2611011239589823): explanation authored in
  the design record, reference generated, how-to and tutorial pages written by
  people with their steps run as tests, one site with separate owners, and a
  docs-impact mark on every change that alters behaviour. The evidence is
  `.abcd/development/research/notes/2026-11-01-documentation-sources-sota.md`.
- **direnv and mise's approval of a file by its contents
  (<https://mise.jdx.dev/paranoid.html>), Santa's hash rules
  (<https://northpole.dev/features/binary-authorization/>), Invariant's tool
  pinning
  (<https://invariantlabs.ai/blog/mcp-security-notification-tool-poisoning-attacks>)
  and Codex's named host executables
  (<https://raw.githubusercontent.com/openai/codex/main/codex-rs/execpolicy/README.md>)**
  — the grounds for adr-2611041815445203's approval of a repository's tool by
  path and fingerprint, and for putting only that file first on PATH. The
  evidence is
  `.abcd/development/research/notes/2026-11-04-repository-tools-on-path-sota.md`.
- **The auditor's modified opinion (ISA 705 (Revised), IAASB,
  <https://www.ifac.org/_flysystem/azure-private/publications/files/ISA-705-Revised_0.pdf>);
  SARIF 2.1.0's notifications (OASIS,
  <https://docs.oasis-open.org/sarif/sarif/v2.1.0/os/sarif-v2.1.0-os.html>);
  the assessment report of OWASP ASVS 5.0
  (<https://raw.githubusercontent.com/OWASP/ASVS/master/5.0/en/0x04-Assessment_and_Certification.md>);
  E. W. Dijkstra's "The Humble Programmer" (EWD340,
  <https://www.cs.utexas.edu/~EWD/transcriptions/EWD03xx/EWD340.html>);
  Cemri and others, "Why Do Multi-Agent LLM Systems Fail?"
  (<https://arxiv.org/abs/2503.13657>), for how often agents verify too
  little or wrongly; the
  skip reporting of pytest (<https://docs.pytest.org/en/stable/how-to/skipping.html>)
  and Semgrep, read from its source
  (<https://raw.githubusercontent.com/semgrep/semgrep/develop/cli/src/semgrep/output.py>);
  the narrowly
  named check flags of restic
  (<https://restic.readthedocs.io/en/stable/045_working_with_repos.html>), git
  fsck (<https://git-scm.com/docs/git-fsck>) and rsync
  (<https://download.samba.org/pub/rsync/rsync.1>); the warning options of
  GCC (<https://gcc.gnu.org/onlinedocs/gcc/Warning-Options.html>) and the
  strict flag of mypy
  (<https://mypy.readthedocs.io/en/stable/command_line.html>), for where a
  general switch leads; a benchmark of model code review
  (<https://arxiv.org/abs/2509.01494>), for what more than one review adds;
  OSCAL's assessment results (NIST,
  <https://pages.nist.gov/OSCAL/learn/concepts/layer/assessment/assessment-results/>);
  and OpenTelemetry's conventions for generative models
  (<https://opentelemetry.io/docs/specs/semconv/registry/attributes/gen-ai/>)**
  — the grounds for a result that says how far it looked
  (itd-2611211024360819) and for the stance against a general switch for
  looking harder (`.abcd/development/principles/no-general-depth-switch.md`):
  a check that could not be made changes what the result says and is given
  with its reason, skipped work is reported as a count for each reason, and a
  costly check gets a flag named for what it adds. The evidence is
  `.abcd/development/research/notes/2026-11-21-result-coverage-statement-sota.md`
  and the ideate verdict
  `.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-11-21-ideate-thorough-flag-on-verbs.md`.
- **Unicode emoji data, version 15.0.0 (Unicode, Inc., Unicode License v3,
  <https://unicode.org/Public/15.0.0/ucd/emoji/emoji-data.txt>)** — the
  Extended_Pictographic property, whose ranges, merged where contiguous, are
  the table `internal/textwidth/pictographic.go` holds: the runes after which
  the emoji selector U+FE0F widens a narrow rune to two columns
  (dcn-2612030049365587).
- **rivo/uniseg (Oliver Kuederle, MIT, <https://github.com/rivo/uniseg>)** —
  the generated grapheme property table of its v0.4.7, taken from the same
  Unicode 15.0.0 file, from which the merged Extended_Pictographic ranges of
  `internal/textwidth/pictographic.go` were read, and against which that
  table was checked range for range. It is not a dependency of abcd.
- **virtualenv (the PyPA virtualenv developers, MIT,
  <https://github.com/pypa/virtualenv>) and uv (Astral, MIT or Apache-2.0,
  <https://github.com/astral-sh/uv>)** — every distinct bash activate
  template virtualenv released from 20.38.0 to 21.17.5 and uv from 0.4.0 to
  0.13.15, kept unfilled with their licences in
  `internal/core/guard/stockactivate/`, against which the shell guard reads a
  sourced activate script as the tool wrote it
  (`internal/core/guard/sourced_stock.go`). Neither is a dependency of abcd.
- **Tae-Eun Song's study of when a second model helps review
  (<https://arxiv.org/abs/2610.01471>); Xiang, Zhang, Zhang and Xu's study
  of cross-model code review (<https://arxiv.org/abs/2607.21656>); and
  Panickssery, Bowman and Feng, "LLM Evaluators Recognize and Favor Their Own
  Generations" (<https://arxiv.org/abs/2404.13076>)** — the evidence that
  choosing a reviewer by vendor is weak and runs both ways, while a model
  favours its own output, on which the stance that agent roles name a need
  and never a vendor rests
  (`.abcd/development/principles/roles-name-a-need-not-a-vendor.md`).
- **The published approval rules of three forges** — Gerrit's copying of votes by
  kind of change, GitHub's dismissal of stale approvals and GitLab's reading of
  patch ids, each tying an approval to content more than to one commit; read
  when weighing whether a finished review can count after a merge, and set aside
  because each is judged on the forge (adr-2612261029461163).
  <https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/config-labels.txt>,
  <https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches>,
  <https://docs.gitlab.com/user/project/merge_requests/approvals/settings/>
- **sandbox-runtime (`@anthropic-ai/sandbox-runtime`, Anthropic PBC,
  Apache-2.0, <https://github.com/anthropics/sandbox-runtime>)** — the program
  the adapter of abcd's fence seam puts a fence up with, through the package's
  library (`internal/core/fence/srt`, step 7 of spc-2610161751056096). The
  person installs it; abcd ships none of it, and nothing launches through the
  adapter yet.
- **Pre-registered trial outcomes and requirements baselines** — the idea that
  what was promised is kept in its first wording and every change to it is
  declared against that copy (itd-2612311747126330). Goldacre et al., "COMPare:
  a prospective cohort study correcting and monitoring 58 misreported trials in
  real time", *Trials* 20, 118 (2019), found that a reporting standard asking for
  declared changes did not secure them.
  <https://doi.org/10.1186/s13063-019-3173-2>
  NASA Software Engineering Handbook, SWE-053, Manage Requirements Changes.
  <https://swehb.nasa.gov/spaces/SWEHBVC/pages/50888907/SWE-053+-+Manage+Requirements+Changes>

## References & sources

CSL-JSON: [`.abcd/development/research/references.csl.json`](.abcd/development/research/references.csl.json)

1. Lisanne Bainbridge. 1983. Ironies of automation. *Automatica* 19, 6 (1983),
   775–779. [doi:10.1016/0005-1098(83)90046-8](https://doi.org/10.1016/0005-1098%2883%2990046-8)
2. Shraddha Barke, Michael B. James, and Nadia Polikarpova. 2023. Grounded
   Copilot: How programmers interact with code-generating models. *Proceedings
   of the ACM on Programming Languages* 7, OOPSLA1 (2023), 85–111.
   [doi:10.1145/3586030](https://doi.org/10.1145/3586030)
3. Joel Becker, Nate Rush, Elizabeth Barnes, and David Rein. 2025. Measuring
   the impact of early-2025 AI on experienced open-source developer
   productivity. METR. [arXiv:2507.09089](https://arxiv.org/abs/2507.09089)
4. Colin Bryar and Bill Carr. 2021. *Working Backwards: Insights, Stories, and
   Secrets from Inside Amazon*. St. Martin's Press, New York.
   <https://openlibrary.org/works/OL20924654W>
5. Parmit K. Chilana, Rishabh Singh, and Philip J. Guo. 2016. Understanding
   conversational programmers: A perspective from the software industry. In
   *Proceedings of the 2016 CHI Conference on Human Factors in Computing
   Systems (CHI '16)*, 1462–1472. [doi:10.1145/2858036.2858323](https://doi.org/10.1145/2858036.2858323)
6. Fabrizio Dell'Acqua, Edward McFowland III, Ethan R. Mollick, Hila
   Lifshitz-Assaf, Katherine Kellogg, Saran Rajendran, Lisa Krayer, François
   Candelon, and Karim R. Lakhani. 2023. Navigating the jagged technological
   frontier: Field experimental evidence of the effects of AI on knowledge
   worker productivity and quality. Harvard Business School Working Paper
   24-013. [doi:10.2139/ssrn.4573321](https://doi.org/10.2139/ssrn.4573321)
7. Eric Evans. 2003. *Domain-Driven Design: Tackling Complexity in the Heart
   of Software*. Addison-Wesley, Boston.
   <https://openlibrary.org/works/OL4464385W>
8. Ahmed Fawzy, Amjed Tahir, and Kelly Blincoe. 2026. Vibe coding in practice:
   Motivations, challenges, and a future outlook — a grey literature review.
   In *Proceedings of the 48th International Conference on Software
   Engineering: Software Engineering in Practice (ICSE-SEIP 2026)*, 212–223.
   [doi:10.1145/3786583.3786866](https://doi.org/10.1145/3786583.3786866)
9. Alan R. Hevner, Salvatore T. March, Jinsoo Park, and Sudha Ram. 2004.
   Design science in information systems research. *MIS Quarterly* 28, 1
   (2004), 75–105. [doi:10.2307/25148625](https://doi.org/10.2307/25148625)
10. Ken Huang. 2025. *Secure Vibe Coding Guide*. Cloud Security Alliance.
   <https://cloudsecurityalliance.org/blog/2025/04/09/secure-vibe-coding-guide>
11. Andrej Karpathy. 2023. The hottest new programming language is English.
    Post on X (24 January 2023).
    <https://x.com/karpathy/status/1617979122625712128>
12. Andrej Karpathy. 2025. Post coining the term "vibe coding". X (February
    2025). <https://x.com/karpathy/status/1886192184808149383>
13. Andrej Karpathy. 2026. Post proposing the term "agentic engineering". X
    (February 2026). <https://x.com/karpathy/status/2019137879310836075>
14. Amy J. Ko et al. 2011. The state of the art in end-user software
    engineering. *ACM Computing Surveys* 43, 3 (2011), 21:1–21:44.
    [doi:10.1145/1922649.1922658](https://doi.org/10.1145/1922649.1922658)
15. Oliver Kopp, Anita Armbruster, and Olaf Zimmermann. 2018. Markdown
    architectural decision records: Format and tool support. In *Proceedings
    of the 10th ZEUS Workshop* (CEUR-WS Vol. 2072).
    <https://ceur-ws.org/Vol-2072/paper9.pdf>
16. Alistair Mavin, Philip Wilkinson, Adrian Harwood, and Mark Novak. 2009.
    Easy approach to requirements syntax (EARS). In *Proceedings of the 17th
    IEEE International Requirements Engineering Conference (RE '09)*, 317–322.
    [doi:10.1109/RE.2009.9](https://doi.org/10.1109/RE.2009.9)
17. Bonnie A. Nardi. 1993. *A Small Matter of Programming: Perspectives on End
    User Computing*. MIT Press, Cambridge, MA.
    <https://openlibrary.org/works/OL1923390W>
18. Peter Naur. 1985. Programming as theory building. *Microprocessing and
    Microprogramming* 15, 5 (1985), 253–261.
    [doi:10.1016/0165-6074(85)90032-8](https://doi.org/10.1016/0165-6074%2885%2990032-8)
19. Michael Nygard. 2011. Documenting architecture decisions. Cognitect blog
    (15 November 2011).
    <https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions>
20. OpenBSD Project. `safe_path()` in `misc.c`, *OpenSSH*. Its walk from a
    file up to the filesystem root, each directory owned by the user or root
    and writable by neither its group nor others, is the one the status-line
    trust check and the hook shims' `PATH` rung follow.
    <https://github.com/openssh/openssh-portable/blob/master/misc.c>
21. Aaron Parecki, Philippe De Ryck, and David Waite. 2026. OAuth 2.0 for
    Browser-Based Applications. IETF OAuth Working Group,
    draft-ietf-oauth-browser-based-apps-27 (August 2026), since published as
    RFC 10017 (BCP 212). Its token-mediating backend pattern (section 6.2) is
    the one the brief session relay's sign-in exchange follows: the page holds
    the PKCE verifier and receives the token, and the relay adds the client
    secret and makes the exchange (spc-2610141709430146).
    <https://datatracker.ietf.org/doc/draft-ietf-oauth-browser-based-apps/27/>
22. Hammond Pearce, Baleegh Ahmad, Benjamin Tan, Brendan Dolan-Gavitt, and
    Ramesh Karri. 2022. Asleep at the keyboard? Assessing the security of
    GitHub Copilot's code contributions. In *Proceedings of the 43rd IEEE
    Symposium on Security and Privacy (S&P 2022)*, 754–768.
    [arXiv:2108.09293](https://arxiv.org/abs/2108.09293)
23. Neil Perry, Megha Srivastava, Deepak Kumar, and Dan Boneh. 2023. Do users
    write more insecure code with AI assistants? In *Proceedings of the 2023
    ACM SIGSAC Conference on Computer and Communications Security (CCS '23)*,
    2785–2799. [doi:10.1145/3576915.3623157](https://doi.org/10.1145/3576915.3623157)
24. Ranjan Sapkota, Konstantinos I. Roumeliotis, and Manoj Karkee. 2025. Vibe
    coding vs. agentic coding: Fundamentals and practical implications of
    agentic AI. [arXiv:2505.19443](https://arxiv.org/abs/2505.19443)
25. Advait Sarkar, Andrew D. Gordon, Carina Negreanu, Christian Poelitz, Sruti
    Srinivasa Ragavan, and Ben Zorn. 2022. What is it like to program with
    artificial intelligence? In *Proceedings of the 33rd Annual Conference of
    the Psychology of Programming Interest Group (PPIG 2022)*. [arXiv:2208.06213](https://arxiv.org/abs/2208.06213)
26. Christopher Scaffidi, Mary Shaw, and Brad A. Myers. 2005. Estimating the
    numbers of end users and end user programmers. In *Proceedings of the 2005
    IEEE Symposium on Visual Languages and Human-Centric Computing (VL/HCC
    '05)*, 207–214. [doi:10.1109/VLHCC.2005.34](https://doi.org/10.1109/VLHCC.2005.34)
27. Donald A. Schön. 1983. *The Reflective Practitioner: How Professionals
    Think in Action*. Basic Books, New York.
    <https://openlibrary.org/works/OL3466056W>
28. Shivani Shukla, Himanshu Joshi, and Romilla Syed. 2025. Security
    degradation in iterative
    AI code generation — a systematic analysis of the paradox. In *Proceedings
    of the 2025 IEEE International Symposium on Technology and Society (ISTAS
    2025)*. [arXiv:2506.11022](https://arxiv.org/abs/2506.11022)
29. Sudo Project. `sudo_secure_path()` in `lib/util/secure_path.c` and
    `sudo_edit_open_nonwritable()` in `src/edit_open.c`, *sudo*. Their owner
    and mode reading of a path, one part at a time from the root, is the one
    the same walk makes. <https://github.com/sudo-project/sudo>
30. U.S. Copyright Office. 2025. *Copyright and Artificial Intelligence,
    Part 2: Copyrightability*. <https://www.copyright.gov/ai/>
31. Gerald M. Weinberg. 1971. *The Psychology of Computer Programming*. Van
    Nostrand Reinhold, New York.
    <https://openlibrary.org/works/OL1958820W>
32. Songwen Zhao, Danqing Wang, Kexun Zhang, Jiaxuan Luo, Zhuo Li, and Lei Li.
    2025. Is vibe coding safe? Benchmarking vulnerability of agent-generated
    code in real-world tasks. [arXiv:2512.03262](https://arxiv.org/abs/2512.03262)
